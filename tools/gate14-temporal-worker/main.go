// Command gate14-temporal-worker is the G14-C5 test worker
// (docs/evidence/gates/gate-14/acceptance-spec.md, "Temporal workflow
// completes after component restart"). It runs as a Job in veridex-messaging
// for the duration of the check (job.yaml), and in one process it:
//
//  1. starts a worker on the run's own task queue, g14-c5-<nonce>;
//  2. starts workflow g14-c5-<nonce> (C5Workflow: activity 1, a 120 s durable
//     timer, activities 2 and 3);
//  3. logs TIMER_STARTED when the timer is pending — the operator's window to
//     delete the history, then matching, then frontend pods;
//  4. waits for the workflow to close, riding through frontend restarts;
//  5. reads the event history, applies C5's PASS criteria (verdict.go) and
//     prints one JSON evidence line on stdout.
//
// It deletes nothing. The disruption is the operator's step, run with its
// own authorization; this process has no Kubernetes API access at all.
//
// TLS. The spec's common rules require the server certificate to be verified
// against the service's own CA, and forbid a PASS otherwise. The CA file is
// read from TEMPORAL_TLS_CA_FILE (server name override:
// TEMPORAL_TLS_SERVER_NAME). Without it the process refuses to run unless
// -allow-plaintext is passed, and a plaintext run reports NOT_EVIDENCE at
// best, never PASS. As of 2026-09-23 the frontend serves plaintext only.
//
// Exit status: 0 PASS, 3 NOT_EVIDENCE, 1 FAIL or any error.
//
// The `marker` subcommand (marker.go) serves the Temporal database restore
// test instead; it starts one marker workflow and exits.
package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"regexp"
	"syscall"
	"time"

	enumspb "go.temporal.io/api/enums/v1"
	historypb "go.temporal.io/api/history/v1"
	"go.temporal.io/sdk/client"
	sdklog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
)

// nonceRE is the spec's run nonce: a UTC timestamp plus 8 random hex characters.
var nonceRE = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}Z-[0-9a-f]{8}$`)

type config struct {
	address        string
	namespace      string
	nonce          string
	allowPlaintext bool
	caFile         string
	serverName     string
}

// evidence is the one JSON line this process prints on stdout.
type evidence struct {
	Check       string   `json:"check"`
	Verdict     string   `json:"verdict"`
	Failures    []string `json:"failures"`
	Nonce       string   `json:"nonce"`
	Namespace   string   `json:"namespace"`
	Address     string   `json:"address"`
	WorkflowID  string   `json:"workflow_id"`
	RunID       string   `json:"run_id"`
	TaskQueue   string   `json:"task_queue"`
	TLS         string   `json:"tls"`
	SDKVersion  string   `json:"sdk_version"`
	Result      string   `json:"result"`
	Expected    string   `json:"expected"`
	History     summary  `json:"history"`
	Unconfirmed []string `json:"unconfirmed"`
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "marker" {
		os.Exit(runMarker(os.Args[2:], os.Stdout))
	}
	os.Exit(run())
}

func run() int {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	cfg, err := parseConfig(os.Args[1:], os.Getenv)
	if err != nil {
		log.Error("configuration", "error", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ev, err := check(ctx, cfg, log)
	if err != nil {
		log.Error("check did not complete", "error", err)
		return 1
	}
	if err := json.NewEncoder(os.Stdout).Encode(ev); err != nil {
		log.Error("write evidence", "error", err)
		return 1
	}
	switch ev.Verdict {
	case verdictPass:
		return 0
	case verdictNotEvidence:
		return 3
	default:
		return 1
	}
}

func parseConfig(args []string, getenv func(string) string) (config, error) {
	cfg := config{caFile: getenv("TEMPORAL_TLS_CA_FILE"), serverName: getenv("TEMPORAL_TLS_SERVER_NAME")}
	fs := flag.NewFlagSet("gate14-temporal-worker", flag.ContinueOnError)
	fs.StringVar(&cfg.address, "address", "temporal-frontend.veridex-messaging.svc:7233", "Temporal frontend host:port")
	fs.StringVar(&cfg.namespace, "namespace", "gate14", "Temporal namespace (the Gate 14 test namespace)")
	fs.StringVar(&cfg.nonce, "nonce", "", "run nonce (UTC timestamp + 8 hex); generated when empty")
	fs.BoolVar(&cfg.allowPlaintext, "allow-plaintext", false, "connect without TLS; the run can then be NOT_EVIDENCE at best")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if fs.NArg() > 0 {
		return cfg, fmt.Errorf("unexpected arguments %q", fs.Args())
	}
	if cfg.nonce == "" {
		n, err := newNonce(time.Now())
		if err != nil {
			return cfg, err
		}
		cfg.nonce = n
	}
	if !nonceRE.MatchString(cfg.nonce) {
		return cfg, fmt.Errorf("nonce %q is not <YYYYMMDDTHHMMSSZ>-<8 hex>", cfg.nonce)
	}
	if cfg.caFile == "" && !cfg.allowPlaintext {
		return cfg, errors.New("TEMPORAL_TLS_CA_FILE is unset; pass -allow-plaintext to run without TLS (result cannot be PASS)")
	}
	if cfg.caFile != "" && cfg.allowPlaintext {
		return cfg, errors.New("-allow-plaintext conflicts with TEMPORAL_TLS_CA_FILE")
	}
	return cfg, nil
}

func newNonce(now time.Time) (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return now.UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b), nil
}

// tlsConfig verifies the frontend against the given CA only — never the
// system roots, never InsecureSkipVerify.
func tlsConfig(cfg config) (*tls.Config, error) {
	if cfg.caFile == "" {
		return nil, nil
	}
	pem, err := os.ReadFile(cfg.caFile)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("%s holds no PEM certificate", cfg.caFile)
	}
	return &tls.Config{RootCAs: pool, ServerName: cfg.serverName, MinVersion: tls.VersionTLS13}, nil
}

func check(ctx context.Context, cfg config, log *slog.Logger) (evidence, error) {
	id := "g14-c5-" + cfg.nonce
	ev := evidence{
		Check: "G14-C5", Nonce: cfg.nonce, Namespace: cfg.namespace, Address: cfg.address,
		WorkflowID: id, TaskQueue: id, TLS: "plaintext", SDKVersion: temporal.SDKVersion,
		Expected: expectedResult(cfg.nonce),
		// What this process cannot see. The evidence file must add these
		// from the operator side before the check can be PASS.
		Unconfirmed: []string{
			"target identity (kube-system UID)",
			"history, matching and frontend pods deleted in that order while the timer was pending, each Ready before the next",
		},
	}
	tc, err := tlsConfig(cfg)
	if err != nil {
		return ev, fmt.Errorf("tls: %w", err)
	}
	if tc != nil {
		ev.TLS = "verified:" + cfg.caFile
	}

	c, err := client.Dial(client.Options{
		HostPort:          cfg.address,
		Namespace:         cfg.namespace,
		ConnectionOptions: client.ConnectionOptions{TLS: tc},
		Logger:            sdklog.NewStructuredLogger(log),
	})
	if err != nil {
		return ev, fmt.Errorf("dial %s: %w", cfg.address, err)
	}
	defer c.Close()

	w := worker.New(c, id, worker.Options{})
	w.RegisterWorkflow(C5Workflow)
	w.RegisterActivity(Step1)
	w.RegisterActivity(Step2)
	w.RegisterActivity(Step3)
	if err := w.Start(); err != nil {
		return ev, fmt.Errorf("start worker: %w", err)
	}
	defer w.Stop()

	run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        id,
		TaskQueue: id,
		// The criterion's own limit; exceeding it closes the workflow as
		// TimedOut, which the verdict fails.
		WorkflowExecutionTimeout: maxDuration,
		// A nonce is used once. A second start with it is a harness error.
		WorkflowIDReusePolicy:    enumspb.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
		WorkflowIDConflictPolicy: enumspb.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
		// Without this the SDK answers a rejected duplicate start by quietly
		// returning the EARLIER run, and this process would report that
		// run's history as a new result (caught by the integration test).
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, C5Workflow, cfg.nonce)
	if err != nil {
		return ev, fmt.Errorf("start workflow %s: %w", id, err)
	}
	ev.RunID = run.GetRunID()
	log.Info("WORKFLOW_STARTED", "workflow_id", id, "run_id", ev.RunID)

	go announceTimer(ctx, c, id, ev.RunID, log)

	// Bounded by the criterion's limit plus a margin to read the history.
	waitCtx, cancel := context.WithTimeout(ctx, maxDuration+time.Minute)
	defer cancel()
	result, err := waitForClose(waitCtx, c, run, log)
	if err != nil {
		return ev, err
	}
	ev.Result = result

	events, err := readHistory(waitCtx, c, id, ev.RunID)
	if err != nil {
		return ev, fmt.Errorf("read history: %w", err)
	}
	ev.History, ev.Failures = evaluate(events, result, cfg.nonce)
	if ev.Failures == nil {
		ev.Failures = []string{}
	}
	ev.Verdict = verdictFor(ev.Failures, tc != nil)
	return ev, nil
}

// announceTimer logs TIMER_STARTED with the fire time, so whoever performs
// the disruption knows the window. Informational only: the verdict reads the
// timer from history, so a watcher cut off by a frontend restart loses nothing.
func announceTimer(ctx context.Context, c client.Client, id, runID string, log *slog.Logger) {
	it := c.GetWorkflowHistory(ctx, id, runID, true, enumspb.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	for it.HasNext() {
		e, err := it.Next()
		if err != nil {
			log.Warn("timer watcher stopped", "error", err)
			return
		}
		if e.GetEventType() == enumspb.EVENT_TYPE_TIMER_STARTED {
			at := e.GetEventTime().AsTime()
			log.Info("TIMER_STARTED", "at", at, "fires_at", at.Add(timerDuration))
			return
		}
	}
}

// waitForClose returns the workflow's result once it has closed. A Get that
// fails while the workflow is still running — the frontend restarting under
// the long poll — is retried; a closed workflow's error is returned as its
// result "" so the verdict, not this function, judges it from history.
func waitForClose(ctx context.Context, c client.Client, run client.WorkflowRun, log *slog.Logger) (string, error) {
	for {
		var result string
		err := run.Get(ctx, &result)
		if err == nil {
			return result, nil
		}
		desc, derr := c.DescribeWorkflowExecution(ctx, run.GetID(), run.GetRunID())
		switch {
		case derr == nil && desc.GetWorkflowExecutionInfo().GetStatus() != enumspb.WORKFLOW_EXECUTION_STATUS_RUNNING:
			log.Warn("workflow closed without a result", "status", desc.GetWorkflowExecutionInfo().GetStatus().String(), "error", err)
			return "", nil
		case ctx.Err() != nil:
			return "", fmt.Errorf("workflow did not close in time: %w", ctx.Err())
		}
		log.Warn("result wait interrupted; retrying", "error", err, "describe_error", derr)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

func readHistory(ctx context.Context, c client.Client, id, runID string) ([]*historypb.HistoryEvent, error) {
	var events []*historypb.HistoryEvent
	it := c.GetWorkflowHistory(ctx, id, runID, false, enumspb.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	for it.HasNext() {
		e, err := it.Next()
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}
