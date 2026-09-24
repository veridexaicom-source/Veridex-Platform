package main

// Subcommand `marker` serves the Temporal database restore test
// (G14-TR, tools/gate14-data-harness -checks tr). It starts ONE marker
// workflow and exits as soon as the start is acknowledged:
//
//	gate14-temporal-worker marker -nonce <nonce> -tag A|B -ca <ca.crt>
//
// The workflow id is g14-tr-<nonce>-<tag>. No worker ever polls its task
// queue, so the execution sits in Temporal's persistence (the rows the
// restore test looks for in `current_executions` and `executions`) until
// its 10 min execution timeout closes it; the gate14 namespace's retention
// then removes it. Starting it is the only thing this subcommand does.
//
// Output is the data harness's worker protocol: one `G14RESULT <json>` line,
// or one `G14ERROR <json>` line and exit 1. TLS is mandatory: the frontend
// is verified against the given CA, and there is no plaintext mode.

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"time"

	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
	sdklog "go.temporal.io/sdk/log"
)

const (
	markerWorkflowType = "G14RestoreMarker"
	markerTimeout      = 10 * time.Minute
)

var markerTagRE = regexp.MustCompile(`^[AB]$`)

type markerConfig struct {
	address, namespace, nonce, tag, caFile, serverName string
}

// markerResult is the G14RESULT payload.
type markerResult struct {
	TLS        markerTLS `json:"tls"`
	WorkflowID string    `json:"workflow_id"`
	RunID      string    `json:"run_id"`
	Namespace  string    `json:"namespace"`
}

type markerTLS struct {
	Version  string `json:"version"`
	Verified bool   `json:"verified"`
}

func markerID(nonce, tag string) string { return "g14-tr-" + nonce + "-" + tag }

func parseMarkerConfig(args []string, getenv func(string) string) (markerConfig, error) {
	cfg := markerConfig{serverName: getenv("TEMPORAL_TLS_SERVER_NAME")}
	fs := flag.NewFlagSet("gate14-temporal-worker marker", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&cfg.address, "address", "temporal-frontend.veridex-messaging.svc:7233", "Temporal frontend host:port")
	fs.StringVar(&cfg.namespace, "namespace", "gate14", "Temporal namespace (the Gate 14 test namespace)")
	fs.StringVar(&cfg.nonce, "nonce", "", "the harness's run nonce (required)")
	fs.StringVar(&cfg.tag, "tag", "", "A or B (required)")
	fs.StringVar(&cfg.caFile, "ca", getenv("TEMPORAL_TLS_CA_FILE"), "CA that signed the frontend certificate (required)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	switch {
	case fs.NArg() > 0:
		return cfg, fmt.Errorf("unexpected arguments %q", fs.Args())
	case !nonceRE.MatchString(cfg.nonce):
		return cfg, fmt.Errorf("-nonce %q is not <YYYYMMDDTHHMMSSZ>-<8 hex>", cfg.nonce)
	case !markerTagRE.MatchString(cfg.tag):
		return cfg, fmt.Errorf("-tag %q must be A or B", cfg.tag)
	case cfg.caFile == "":
		return cfg, errors.New("-ca is required: a marker is never started without a verified TLS connection")
	}
	return cfg, nil
}

// startMarker starts the marker workflow. A nil tc dials without TLS and is
// used only by the dev-server integration test; runMarker never passes nil.
func startMarker(ctx context.Context, cfg markerConfig, tc *tls.Config, log *slog.Logger) (markerResult, error) {
	id := markerID(cfg.nonce, cfg.tag)
	res := markerResult{WorkflowID: id, Namespace: cfg.namespace}
	c, err := client.Dial(client.Options{
		HostPort:          cfg.address,
		Namespace:         cfg.namespace,
		ConnectionOptions: client.ConnectionOptions{TLS: tc},
		Logger:            sdklog.NewStructuredLogger(log),
	})
	if err != nil {
		return res, fmt.Errorf("dial %s: %w", cfg.address, err)
	}
	defer c.Close()
	run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:                       id,
		TaskQueue:                "g14-tr-" + cfg.nonce,
		WorkflowExecutionTimeout: markerTimeout,
		WorkflowIDReusePolicy:    enumspb.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
		WorkflowIDConflictPolicy: enumspb.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
		// Same reason as in check(): never report an earlier run as new.
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, markerWorkflowType, cfg.nonce)
	if err != nil {
		return res, fmt.Errorf("start marker workflow %s: %w", id, err)
	}
	res.RunID = run.GetRunID()
	if tc != nil {
		// tlsConfig pins MinVersion to 1.3 and verifies against the CA only,
		// so a completed start is a verified TLS 1.3 connection.
		res.TLS = markerTLS{Version: "TLS 1.3", Verified: true}
	}
	return res, nil
}

func runMarker(args []string, stdout io.Writer) int {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	fail := func(err error) int {
		b, _ := json.Marshal(map[string]string{"error": err.Error()})
		fmt.Fprintf(stdout, "G14ERROR %s\n", b)
		return 1
	}
	cfg, err := parseMarkerConfig(args, os.Getenv)
	if err != nil {
		return fail(err)
	}
	tc, err := tlsConfig(config{caFile: cfg.caFile, serverName: cfg.serverName})
	if err != nil {
		return fail(fmt.Errorf("tls: %w", err))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	res, err := startMarker(ctx, cfg, tc, log)
	if err != nil {
		return fail(err)
	}
	log.Info("MARKER_STARTED", "workflow_id", res.WorkflowID, "run_id", res.RunID)
	b, err := json.Marshal(res)
	if err != nil {
		return fail(err)
	}
	fmt.Fprintf(stdout, "G14RESULT %s\n", b)
	return 0
}
