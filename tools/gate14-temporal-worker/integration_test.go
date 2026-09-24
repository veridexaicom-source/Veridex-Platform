//go:build integration

// Runs the whole check against a local Temporal dev server (Temporal CLI,
// pinned below) so the verdict is exercised on a real server's history, not
// only on hand-built ones, and replays that history to prove the workflow is
// deterministic. Takes a little over the 120 s timer.
//
//	go test -tags integration -run Integration -timeout 10m .
//
// This is not G14-C5 evidence: no cluster, no disruption, no TLS.
package main

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	historypb "go.temporal.io/api/history/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/worker"
)

const devServerCLIVersion = "v1.9.1"

func TestIntegrationCheckAgainstDevServer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	srv, err := testsuite.StartDevServer(ctx, testsuite.DevServerOptions{
		CachedDownload: testsuite.CachedDownload{Version: devServerCLIVersion},
		ClientOptions:  &client.Options{Namespace: "gate14"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	cfg := config{address: srv.FrontendHostPort(), namespace: "gate14", nonce: testNonce, allowPlaintext: true}
	ev, err := check(ctx, cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	if len(ev.Failures) != 0 {
		t.Fatalf("criteria failed on a real history: %v", ev.Failures)
	}
	// Plaintext can never be PASS.
	if ev.Verdict != verdictNotEvidence {
		t.Errorf("verdict %s, want NOT_EVIDENCE", ev.Verdict)
	}
	if got := ev.History.TimerFired.Sub(ev.History.TimerStarted); got < timerDuration {
		t.Errorf("timer fired after %s, want at least %s", got, timerDuration)
	}

	c := srv.Client()
	hist, err := readHistory(ctx, c, ev.WorkflowID, ev.RunID)
	if err != nil {
		t.Fatal(err)
	}
	// A second start with the same nonce must be refused.
	if _, err := check(ctx, cfg, log); err == nil {
		t.Error("a second run with the same nonce was accepted")
	}

	// The restore test's marker: started, persisted, left running with no
	// poller, and never started twice under one id.
	mcfg := markerConfig{address: srv.FrontendHostPort(), namespace: "gate14", nonce: testNonce, tag: "A"}
	m, err := startMarker(ctx, mcfg, nil, log)
	if err != nil {
		t.Fatal(err)
	}
	if m.WorkflowID != markerID(testNonce, "A") || m.RunID == "" || m.TLS.Verified {
		t.Errorf("marker result %+v", m)
	}
	desc, err := c.DescribeWorkflowExecution(ctx, m.WorkflowID, m.RunID)
	if err != nil {
		t.Fatalf("marker not persisted: %v", err)
	}
	if st := desc.GetWorkflowExecutionInfo().GetStatus().String(); st != "Running" {
		t.Errorf("marker status %s, want Running", st)
	}
	if _, err := startMarker(ctx, mcfg, nil, log); err == nil {
		t.Error("a second marker with the same nonce and tag was accepted")
	}

	r := worker.NewWorkflowReplayer()
	r.RegisterWorkflow(C5Workflow)
	if err := r.ReplayWorkflowHistory(nil, &historypb.History{Events: hist}); err != nil {
		t.Errorf("replay of the recorded history failed (non-deterministic workflow): %v", err)
	}
}
