// Command gate14-c5-harness runs acceptance check G14-C5 ("Temporal workflow
// completes after component restart",
// docs/evidence/gates/gate-14/acceptance-spec.md) end to end, from an
// operator machine:
//
//  1. Target identity: reads the kube-system namespace UID. Anything but the
//     ledger's cluster is FAIL "wrong cluster" and nothing is created.
//  2. Creates the test worker Job from tools/gate14-temporal-worker/job.yaml
//     with a fresh run nonce and a digest-pinned image.
//  3. Waits for the worker's TIMER_STARTED log line, then deletes the
//     history pods and waits until replacements are Ready, then matching,
//     then frontend.
//  4. Waits for the Job, reads the worker's evidence line, and judges:
//     PASS only if the worker's verdict is PASS (which requires verified TLS)
//     AND every deletion was issued, in order, while the timer was pending.
//  5. Writes the evidence file (skill section 5 header + unedited output)
//     and deletes the Job.
//
// Mutating: it creates a Job and deletes Temporal Server pods. It refuses
// to create anything without -allow-disruption, which records that the
// owner authorized this specific run (skill section 6). The default
// read-only kubeconfig cannot run it; -kubeconfig must be named explicitly.
//
// Exit status: 0 PASS, 1 FAIL or error, 2 BLOCKED.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

type config struct {
	kubeconfig      string
	context         string
	image           string
	template        string
	outDir          string
	repoCommit      string
	planCommit      string
	planSHA256      string
	capturedBy      string
	allowDisruption bool
}

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate14-c5-harness:", err)
		return 1
	}
	tmpl, err := os.ReadFile(cfg.template)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate14-c5-harness: read job template:", err)
		return 1
	}
	c, err := newKubeCluster(cfg.kubeconfig, cfg.context, "veridex-messaging")
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate14-c5-harness:", err)
		return 1
	}
	nonce, err := newNonce(time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate14-c5-harness:", err)
		return 1
	}

	// An interrupt cancels the check but still lets it clean up and write
	// its evidence: a half-run disruption must not go unrecorded.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	start := time.Now()
	o := runC5(ctx, c, tmpl, nonce, cfg.image, cfg.allowDisruption)
	exit := map[string]int{"PASS": 0, "FAIL": 1, "BLOCKED": 2}[o.Result]

	fmt.Printf("G14-C5 %s (nonce %s, %s)\n", o.Result, nonce, time.Since(start).Round(time.Second))
	if cfg.outDir != "" {
		path := filepath.Join(cfg.outDir, "g14-c5-"+strings.ToLower(nonce)+".txt")
		if err := os.WriteFile(path, []byte(evidenceFile(cfg, o, nonce, exit, time.Now())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "gate14-c5-harness: write evidence:", err)
			return 1
		}
		fmt.Println("evidence:", path)
	}
	return exit
}

func parseFlags(args []string) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("gate14-c5-harness", flag.ContinueOnError)
	fs.StringVar(&cfg.kubeconfig, "kubeconfig", "", "kubeconfig with create/delete rights in veridex-messaging (required; the default read-only one cannot run this)")
	fs.StringVar(&cfg.context, "context", "", "kubeconfig context (default: current-context)")
	fs.StringVar(&cfg.image, "image", "", "worker image by digest, ghcr.io/…@sha256:… (required)")
	fs.StringVar(&cfg.template, "job-template", "tools/gate14-temporal-worker/job.yaml", "worker Job template")
	fs.StringVar(&cfg.outDir, "out", "", "directory for the evidence file (required)")
	fs.StringVar(&cfg.repoCommit, "repo-commit", "", "commit the tested state was built from (required)")
	fs.StringVar(&cfg.planCommit, "plan-commit", "", "plan commit, recorded in the evidence")
	fs.StringVar(&cfg.planSHA256, "plan-sha256", "", "plan sha256, recorded in the evidence")
	fs.StringVar(&cfg.capturedBy, "captured-by", "agent", "agent or operator-captured")
	fs.BoolVar(&cfg.allowDisruption, "allow-disruption", false, "the owner authorized THIS run: create the Job and delete Temporal Server pods")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	var missing []string
	for name, v := range map[string]string{"-kubeconfig": cfg.kubeconfig, "-image": cfg.image, "-out": cfg.outDir, "-repo-commit": cfg.repoCommit} {
		if v == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return cfg, fmt.Errorf("required: %s", strings.Join(missing, ", "))
	}
	if cfg.capturedBy != "agent" && cfg.capturedBy != "operator-captured" {
		return cfg, errors.New("-captured-by must be agent or operator-captured")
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

// evidenceFile renders the skill section 5 header and the unedited output.
// The kubeconfig is named by file name only, never its contents.
func evidenceFile(cfg config, o outcome, nonce string, exit int, now time.Time) string {
	lim := "none identified"
	if len(o.Limitations) > 0 {
		lim = strings.Join(o.Limitations, "; ")
	}
	cmd := fmt.Sprintf("gate14-c5-harness -kubeconfig <%s> -image %s -job-template %s -out %s -repo-commit %s",
		filepath.Base(cfg.kubeconfig), cfg.image, cfg.template, cfg.outDir, cfg.repoCommit)
	if cfg.allowDisruption {
		cmd += " -allow-disruption"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "gate: 14\n")
	fmt.Fprintf(&b, "check: G14-C5\n")
	fmt.Fprintf(&b, "captured_utc: %s\n", now.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "repo_commit: %s\n", orUnknown(cfg.repoCommit))
	fmt.Fprintf(&b, "plan_commit: %s\n", orUnknown(cfg.planCommit))
	fmt.Fprintf(&b, "plan_sha256: %s\n", orUnknown(cfg.planSHA256))
	fmt.Fprintf(&b, "target_identity: %s\n", orUnknown(o.Identity))
	fmt.Fprintf(&b, "captured_by: %s\n", cfg.capturedBy)
	fmt.Fprintf(&b, "command: %s\n", cmd)
	fmt.Fprintf(&b, "exit_status: %d\n", exit)
	fmt.Fprintf(&b, "proof_class: live\n")
	fmt.Fprintf(&b, "result: %s\n", o.Result)
	fmt.Fprintf(&b, "limitations: %s\n", lim)
	fmt.Fprintf(&b, "run_nonce: %s\n", nonce)
	fmt.Fprintf(&b, "\nTemporal workflow completes after component restart\n\n--- harness ---\n")
	for _, l := range o.Log {
		fmt.Fprintln(&b, l)
	}
	fmt.Fprintf(&b, "\n--- worker pod log (unedited) ---\n%s", o.WorkerLog)
	return b.String()
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "UNKNOWN"
	}
	return s
}
