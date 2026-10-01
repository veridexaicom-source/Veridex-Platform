//go:build integration

// Runs the heartbeat chain on a local Temporal dev server (Temporal CLI,
// pinned below): real histories, real Continue-As-New, a worker lost in the
// middle of an activity, and a restart after the chain is terminated.
//
//	go test -tags integration -run Integration -count=1 -timeout 10m ./internal/heartbeat
//
// With UPDATE_HISTORY=1 it also writes testdata/heartbeat-<revision>-*.json,
// the recorded histories replay_test.go replays. Bump revision with every
// GetVersion change, and never overwrite an earlier revision's files.
//
// This is not cluster evidence: no TLS, no network policy, one process.
package heartbeat

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	enumspb "go.temporal.io/api/enums/v1"
	historypb "go.temporal.io/api/history/v1"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/queues"
)

const devServerCLIVersion = "v1.9.1"

// revision names the workflow revision this code is; see UPDATE_HISTORY.
const revision = "v2"

// effects records every tick an activity applied, across workers.
type effects struct {
	mu      sync.Mutex
	applied []Tick
	rec     *Recorder
}

func (e *effects) record(ctx context.Context, tick Tick) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	before, had := e.rec.Last()
	if err := e.rec.RecordHeartbeat(ctx, tick); err != nil {
		return err
	}
	if after, _ := e.rec.Last(); !had || after != before {
		e.applied = append(e.applied, tick)
	}
	return nil
}

func (e *effects) snapshot() []Tick {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]Tick(nil), e.applied...)
}

func startWorker(t *testing.T, c client.Client, act func(context.Context, Tick) error, pub *Publisher) worker.Worker {
	t.Helper()
	w := worker.New(c, queues.Liveness, worker.Options{WorkerStopTimeout: time.Second, Identity: "integration-test-worker"})
	w.RegisterWorkflowWithOptions(Workflow, workflow.RegisterOptions{Name: WorkflowName})
	w.RegisterActivityWithOptions(act, activity.RegisterOptions{Name: ActivityRecordHeartbeat})
	w.RegisterActivityWithOptions(pub.PublishHeartbeatMetric, activity.RegisterOptions{Name: ActivityPublishHeartbeatMetric})
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	return w
}

func waitFor(t *testing.T, what string, limit time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestIntegrationHeartbeatChain(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	srv, err := testsuite.StartDevServer(ctx, testsuite.DevServerOptions{
		CachedDownload: testsuite.CachedDownload{Version: devServerCLIVersion},
		ClientOptions:  &client.Options{Namespace: "veridex"},
		LogLevel:       "error",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()
	// Fixed identities keep the host name out of the recorded histories.
	c, err := client.Dial(client.Options{HostPort: srv.FrontendHostPort(), Namespace: "veridex", Identity: "integration-test-client"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	eff := &effects{rec: NewRecorder(quiet)}
	pub, err := NewPublisher(prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}

	// Worker 1 hangs on seq 4 as if its process died mid-activity: the effect
	// is not applied and the completion never arrives.
	hang, holding := make(chan struct{}), make(chan struct{})
	var once sync.Once
	w1 := startWorker(t, c, func(ctx context.Context, tick Tick) error {
		if tick.Seq == 4 {
			once.Do(func() { close(holding) })
			<-hang
			return errors.New("worker 1 is gone")
		}
		return eff.record(ctx, tick)
	}, pub)

	first, err := c.ExecuteWorkflow(ctx, StartOptions(), WorkflowName, Input{Interval: time.Second, TicksPerRun: 3})
	if err != nil {
		t.Fatal(err)
	}
	// A second start while the chain runs returns that chain (USE_EXISTING).
	again, err := EnsureRunning(ctx, c, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if again != first.GetRunID() {
		t.Errorf("second start gave run %s, want the running %s", again, first.GetRunID())
	}

	// Seq 4 is dispatched to worker 1 and lost with it. Worker 2 takes over
	// after the 10 s start-to-close timeout.
	select {
	case <-holding:
	case <-time.After(time.Minute):
		t.Fatal("worker 1 never received seq 4")
	}
	w1.Stop()
	close(hang)
	var seq4Attempt atomic.Int32
	w2 := startWorker(t, c, func(ctx context.Context, tick Tick) error {
		if tick.Seq == 4 {
			seq4Attempt.Store(activity.GetInfo(ctx).Attempt)
		}
		return eff.record(ctx, tick)
	}, pub)
	defer w2.Stop()

	// Change the interval mid-chain; it must survive Continue-As-New.
	if err := c.SignalWorkflow(ctx, WorkflowID, "", SignalInterval, Reconfigure{Interval: 2 * time.Second}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "seq 9", 2*time.Minute, func() bool { last, _ := eff.rec.Last(); return last.Seq >= 9 })

	// v2: every run records its version marker and publishes the newest tick.
	if last, _ := eff.rec.Last(); testutil.ToFloat64(pub.gauge) < float64(last.At.Add(-5*time.Second).Unix()) {
		t.Errorf("gauge %f lags the newest tick %s", testutil.ToFloat64(pub.gauge), last.At)
	}
	if seq4Attempt.Load() < 2 {
		t.Errorf("seq 4 ran on worker 2 as attempt %d; want a retry (>= 2) after worker 1 was lost", seq4Attempt.Load())
	}
	applied := eff.snapshot()
	chain := applied[0].Chain
	if chain == "" || chain != first.GetRunID() {
		t.Errorf("chain %q, want the first run ID %s", chain, first.GetRunID())
	}
	for i, tk := range applied {
		if tk.Seq != int64(i) || tk.Chain != chain || tk.Generation != int64(i/3) {
			t.Fatalf("effects not exactly once, in order: tick %d = %+v (all %+v)", i, tk, applied)
		}
	}

	// History of the first run: three ticks, then Continue-As-New.
	hist := readHistory(ctx, t, c, first.GetRunID())
	if last := hist[len(hist)-1]; last.GetEventType() != enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_CONTINUED_AS_NEW {
		t.Errorf("first run ended with %s", last.GetEventType())
	}
	if !hasEvent(hist, enumspb.EVENT_TYPE_MARKER_RECORDED) {
		t.Error("first run recorded no version marker")
	}
	replay(t, hist)
	// The second run holds the lost activity's timeout and retry, the signal
	// and the timer it cancelled.
	second := hist[len(hist)-1].GetWorkflowExecutionContinuedAsNewEventAttributes().GetNewExecutionRunId()
	hist2 := readHistory(ctx, t, c, second)
	// A retried activity writes no event per attempt; its started event
	// carries the final attempt number.
	retried := false
	for _, e := range hist2 {
		if e.GetActivityTaskStartedEventAttributes().GetAttempt() >= 2 {
			retried = true
		}
	}
	if !retried {
		t.Error("second run shows no retried activity")
	}
	for _, want := range []enumspb.EventType{
		enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_SIGNALED,
		enumspb.EVENT_TYPE_TIMER_CANCELED,
		enumspb.EVENT_TYPE_WORKFLOW_EXECUTION_CONTINUED_AS_NEW,
	} {
		if !hasEvent(hist2, want) {
			t.Errorf("second run has no %s event", want)
		}
	}
	replay(t, hist2)
	if os.Getenv("UPDATE_HISTORY") == "1" {
		writeHistory(t, "testdata/heartbeat-"+revision+"-history.json", hist)
		writeHistory(t, "testdata/heartbeat-"+revision+"-signal-retry-history.json", hist2)
	}

	// The current run carries the signalled interval.
	desc, err := c.DescribeWorkflowExecution(ctx, WorkflowID, "")
	if err != nil {
		t.Fatal(err)
	}
	cur := desc.GetWorkflowExecutionInfo()
	if cur.GetStatus() != enumspb.WORKFLOW_EXECUTION_STATUS_RUNNING || cur.GetExecution().GetRunId() == first.GetRunID() {
		t.Fatalf("current run %s status %s", cur.GetExecution().GetRunId(), cur.GetStatus())
	}

	// A terminated chain can be started again, as a new chain.
	if err := c.TerminateWorkflow(ctx, WorkflowID, "", "integration test"); err != nil {
		t.Fatal(err)
	}
	restarted, err := EnsureRunning(ctx, c, time.Second)
	if err != nil {
		t.Fatalf("restart after terminate: %v", err)
	}
	waitFor(t, "a tick of the new chain", time.Minute, func() bool {
		last, _ := eff.rec.Last()
		return last.Chain == restarted && last.Seq == 0
	})
}

func readHistory(ctx context.Context, t *testing.T, c client.Client, runID string) []*historypb.HistoryEvent {
	t.Helper()
	var events []*historypb.HistoryEvent
	it := c.GetWorkflowHistory(ctx, WorkflowID, runID, false, enumspb.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	for it.HasNext() {
		e, err := it.Next()
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, e)
	}
	return events
}

func hasEvent(events []*historypb.HistoryEvent, typ enumspb.EventType) bool {
	for _, e := range events {
		if e.GetEventType() == typ {
			return true
		}
	}
	return false
}

func replay(t *testing.T, events []*historypb.HistoryEvent) {
	t.Helper()
	r := worker.NewWorkflowReplayer()
	r.RegisterWorkflowWithOptions(Workflow, workflow.RegisterOptions{Name: WorkflowName})
	if err := r.ReplayWorkflowHistory(nil, &historypb.History{Events: events}); err != nil {
		t.Errorf("replay failed (non-deterministic workflow): %v", err)
	}
}

func writeHistory(t *testing.T, path string, events []*historypb.HistoryEvent) {
	t.Helper()
	b, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(&historypb.History{Events: events})
	if err != nil {
		t.Fatal(err)
	}
	// Sticky task queue names embed the host name; replay ignores them.
	if host, err := os.Hostname(); err == nil && host != "" {
		b = bytes.ReplaceAll(b, []byte(host), []byte("test-host"))
	}
	if bytes.Contains(b, []byte("@")) {
		t.Fatalf("%s would contain a process identity (pid@host); set a fixed Identity", path)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s (%d events)", path, len(events))
}
