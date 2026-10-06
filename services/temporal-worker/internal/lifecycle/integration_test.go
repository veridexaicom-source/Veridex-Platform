//go:build integration

// T1a plan D5 / EG3, EG4: the lifecycle workflows on a real Temporal dev
// server, against a fake auth-service that enforces the real state rules
// (grace period, re-activation, idempotent transitions).
//
//	go test -tags integration -run Integration ./internal/lifecycle/
//
// With UPDATE_HISTORY=1 it also writes testdata/lifecycle-<revision>-*.json,
// the recorded histories replay_test.go replays. Never overwrite a released
// revision's files: bump revision instead.
package lifecycle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	enumspb "go.temporal.io/api/enums/v1"
	historypb "go.temporal.io/api/history/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/worker"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/queues"
)

// Keep in step with heartbeat's devServerCLIVersion and the CI pin.
const devServerCLIVersion = "v1.9.1"

const revision = "v1"

// testGrace is the grace period the integration runs use (seconds, not 30
// days); testBounds sets the workflow's bounds to match. replay_test.go
// uses the same bounds for the recorded histories.
const testGrace = 2 * time.Second

func testBounds(t *testing.T) {
	t.Helper()
	oldMin, oldMargin := minGracePeriod, graceMargin
	minGracePeriod, graceMargin = time.Second, time.Second
	t.Cleanup(func() { minGracePeriod, graceMargin = oldMin, oldMargin })
}

// auth is a fake auth-service: tenant states with auth-service's rules, a
// purge that records each anonymized user once, and an optional crash
// after the purge commits (the effect lands, the reply is lost).
type auth struct {
	mu           sync.Mutex
	state        map[uuid.UUID]string
	graceEnd     map[uuid.UUID]time.Time
	members      map[uuid.UUID]int
	anonymized   map[uuid.UUID]int // tenant -> users anonymized (distinct)
	purgeCalls   map[uuid.UUID]int
	failPurgeOnc map[uuid.UUID]bool
	token        string
}

func newAuth(token string) *auth {
	return &auth{state: map[uuid.UUID]string{}, graceEnd: map[uuid.UUID]time.Time{}, members: map[uuid.UUID]int{},
		anonymized: map[uuid.UUID]int{}, purgeCalls: map[uuid.UUID]int{}, failPurgeOnc: map[uuid.UUID]bool{}, token: token}
}

func (a *auth) set(id uuid.UUID, state string, members int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state[id], a.members[id] = state, members
}

func (a *auth) get(id uuid.UUID) (string, int, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state[id], a.anonymized[id], a.purgeCalls[id]
}

func problem(w http.ResponseWriter, status int, title string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"title": title})
}

func (a *auth) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+a.token {
		problem(w, http.StatusUnauthorized, "invalid-workload-token")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if r.URL.Path == "/internal/v1/tenants/active-ids" {
		ids := []string{}
		for id, s := range a.state {
			if s == "active" {
				ids = append(ids, id.String())
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tenant_ids": ids})
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/internal/v1/tenants/"), "/")
	id, err := uuid.Parse(parts[0])
	if err != nil || len(parts) != 2 {
		problem(w, http.StatusBadRequest, "invalid-id")
		return
	}
	switch parts[1] {
	case "export":
		_ = json.NewEncoder(w).Encode(map[string]any{"checksum": "sum-" + id.String()[:8], "member_count": a.members[id]})
	case "transitions":
		var req struct {
			ToState string `json:"to_state"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		from := a.state[id]
		switch {
		case from == req.ToState: // EnsureState: already there
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"unchanged":true}`))
			return
		case from == "active" && req.ToState == "suspended":
			a.graceEnd[id] = time.Now().Add(testGrace)
		case from == "suspended" && req.ToState == "active":
		case from == "suspended" && req.ToState == "deprovisioned" && !time.Now().Before(a.graceEnd[id]):
		default:
			problem(w, http.StatusConflict, "transition-rejected")
			return
		}
		a.state[id] = req.ToState
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{}`))
	case "purge":
		a.purgeCalls[id]++
		a.anonymized[id] = a.members[id] // anonymizing is idempotent
		if a.failPurgeOnc[id] {
			a.failPurgeOnc[id] = false
			problem(w, http.StatusInternalServerError, "purge-failed") // committed, reply lost
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"purged_count": a.members[id]})
	default:
		problem(w, http.StatusNotFound, "not-found")
	}
}

func devServer(ctx context.Context, t *testing.T) *testsuite.DevServer {
	t.Helper()
	existing := os.Getenv("TEMPORAL_DEV_SERVER")
	if existing == "" && os.Getenv("CI") != "" {
		t.Fatal("TEMPORAL_DEV_SERVER is unset: CI must use the checksum-verified CLI")
	}
	if existing != "" {
		out, err := exec.Command(existing, "--version").CombinedOutput()
		if want := strings.TrimPrefix(devServerCLIVersion, "v"); err != nil || !strings.Contains(string(out), "version "+want+" ") {
			t.Fatalf("TEMPORAL_DEV_SERVER is %q (err %v), want CLI %s", strings.TrimSpace(string(out)), err, want)
		}
	}
	srv, err := testsuite.StartDevServer(ctx, testsuite.DevServerOptions{
		ExistingPath:   existing,
		CachedDownload: testsuite.CachedDownload{Version: devServerCLIVersion},
		ClientOptions:  &client.Options{Namespace: "veridex"},
		LogLevel:       "error",
	})
	if err != nil {
		t.Fatal(err)
	}
	return srv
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

func TestIntegrationTenantLifecycle(t *testing.T) {
	testBounds(t)
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	srv := devServer(ctx, t)
	defer srv.Stop()
	c, err := client.Dial(client.Options{HostPort: srv.FrontendHostPort(), Namespace: "veridex", Identity: "integration-test-client"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	fake := newAuth("lifecycle-token")
	authSrv := httptest.NewServer(fake)
	defer authSrv.Close()
	tokFile := filepath.Join(t.TempDir(), "token")
	_ = os.WriteFile(tokFile, []byte("lifecycle-token"), 0o600)
	acts, err := NewActivities(authSrv.URL, tokFile, &http.Client{Timeout: 5 * time.Second}, c, queues.Lifecycle, prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	w := worker.New(c, queues.Lifecycle, worker.Options{WorkerStopTimeout: time.Second, Identity: "integration-test-worker"})
	Register(w, acts)
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	// Fixed tenant IDs keep the recorded histories stable.
	offboarded := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	cancelled := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	provisioned := uuid.MustParse("33333333-3333-4333-8333-333333333333")
	missed := uuid.MustParse("44444444-4444-4444-8444-444444444444")
	lateActive := uuid.MustParse("55555555-5555-4555-8555-555555555555")
	fake.set(offboarded, "active", 3)
	fake.set(cancelled, "active", 2)
	fake.set(provisioned, "active", 1)
	fake.set(missed, "active", 1)
	fake.set(lateActive, "suspended", 1) // not active yet
	// The System tenant (nil UUID) is listed as active, as auth-service
	// lists it; the reconcile must skip it (seen live 2026-10-06).
	fake.set(SystemTenantID, "active", 0)

	start := func(id string, wf string, in any, opts client.StartWorkflowOptions) client.WorkflowRun {
		t.Helper()
		opts.ID, opts.TaskQueue = id, queues.Lifecycle
		run, err := c.ExecuteWorkflow(ctx, opts, wf, in)
		if err != nil {
			t.Fatalf("start %s: %v", id, err)
		}
		return run
	}
	offStart := client.StartWorkflowOptions{
		WorkflowIDReusePolicy: enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY, WorkflowExecutionErrorWhenAlreadyStarted: true,
	}

	t.Run("offboarding completes once, the purge survives a lost reply", func(t *testing.T) {
		fake.mu.Lock()
		fake.failPurgeOnc[offboarded] = true
		fake.mu.Unlock()
		in := OffboardingInput{TenantID: offboarded, RequestedBy: admin, GracePeriod: testGrace}
		run := start(OffboardingWorkflowID(offboarded), WorkflowOffboarding, in, offStart)
		// A second offboarding while the first runs is refused.
		if _, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{ID: OffboardingWorkflowID(offboarded), TaskQueue: queues.Lifecycle,
			WorkflowIDReusePolicy: offStart.WorkflowIDReusePolicy, WorkflowExecutionErrorWhenAlreadyStarted: true}, WorkflowOffboarding, in); !isAlreadyStarted(err) {
			t.Errorf("second offboarding: %v", err)
		}
		var out OffboardingOutput
		if err := run.Get(ctx, &out); err != nil {
			t.Fatalf("offboarding: %v", err)
		}
		state, anonymized, calls := fake.get(offboarded)
		if state != "deprovisioned" || anonymized != 3 || calls != 2 || out.PurgedMembers != 3 || out.ExportedMembers != 3 {
			t.Errorf("state %s anonymized %d purge calls %d output %+v", state, anonymized, calls, out)
		}
		recordHistory(ctx, t, c, OffboardingWorkflowID(offboarded), run.GetRunID(), "offboarding")
		// A completed offboarding is never repeated under the same ID.
		if _, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{ID: OffboardingWorkflowID(offboarded), TaskQueue: queues.Lifecycle,
			WorkflowIDReusePolicy: offStart.WorkflowIDReusePolicy, WorkflowExecutionErrorWhenAlreadyStarted: true}, WorkflowOffboarding, in); !isAlreadyStarted(err) {
			t.Errorf("offboarding after completion: %v", err)
		}
	})

	t.Run("re-activation during the grace period: no deprovision, no purge", func(t *testing.T) {
		run := start(OffboardingWorkflowID(cancelled), WorkflowOffboarding,
			OffboardingInput{TenantID: cancelled, RequestedBy: admin, GracePeriod: testGrace}, offStart)
		waitFor(t, "suspension", 30*time.Second, func() bool { s, _, _ := fake.get(cancelled); return s == "suspended" })
		fake.set(cancelled, "active", 2) // an admin re-activates
		if err := run.Get(ctx, nil); err == nil {
			t.Fatal("the run completed after a re-activation")
		}
		if state, anonymized, calls := fake.get(cancelled); state != "active" || anonymized != 0 || calls != 0 {
			t.Errorf("state %s anonymized %d purge calls %d", state, anonymized, calls)
		}
		recordHistory(ctx, t, c, OffboardingWorkflowID(cancelled), run.GetRunID(), "offboarding-cancelled")
	})

	t.Run("provisioning, the reconcile backstop, and a failed run restarted", func(t *testing.T) {
		pstart := ProvisioningStartOptions(provisioned, queues.Lifecycle)
		run := start(pstart.ID, WorkflowProvisioning, ProvisioningInput{TenantID: provisioned}, pstart)
		if err := run.Get(ctx, nil); err != nil {
			t.Fatalf("provisioning: %v", err)
		}
		recordHistory(ctx, t, c, pstart.ID, run.GetRunID(), "provisioning")

		// lateActive: its first provisioning fails (not active yet).
		lstart := ProvisioningStartOptions(lateActive, queues.Lifecycle)
		if err := start(lstart.ID, WorkflowProvisioning, ProvisioningInput{TenantID: lateActive}, lstart).Get(ctx, nil); err == nil {
			t.Fatal("provisioning of an inactive tenant completed")
		}
		fake.set(lateActive, "active", 1)

		// One reconcile: `missed` never had a start, `lateActive` failed,
		// `provisioned` completed. Expect two starts and one existing.
		rrun := start(ReconcileWorkflowID+"-test", WorkflowReconcile, nil, client.StartWorkflowOptions{})
		var out ReconcileOutput
		if err := rrun.Get(ctx, &out); err != nil {
			t.Fatalf("reconcile: %v", err)
		}
		// `cancelled` is active again (re-activated above), so it is
		// provisioned too: four active tenants, three started, one existing.
		if out.ActiveTenants != 5 || out.Started != 3 || out.Existing != 1 {
			t.Errorf("reconcile output %+v", out)
		}
		for _, id := range []uuid.UUID{missed, lateActive, cancelled} {
			if err := c.GetWorkflow(ctx, ProvisioningWorkflowID(id), "").Get(ctx, nil); err != nil {
				t.Errorf("provisioning of %s after the reconcile: %v", id, err)
			}
		}
		recordHistory(ctx, t, c, ReconcileWorkflowID+"-test", rrun.GetRunID(), "reconcile")
		// No provisioning run was ever started for the System tenant.
		if _, err := c.DescribeWorkflowExecution(ctx, ProvisioningWorkflowID(SystemTenantID), ""); err == nil {
			t.Error("a provisioning run was started for the System tenant")
		} else if !isNotFound(err) {
			t.Errorf("describe System tenant run: %v", err)
		}

		// A second reconcile changes nothing.
		var again ReconcileOutput
		if err := start(ReconcileWorkflowID+"-test-2", WorkflowReconcile, nil, client.StartWorkflowOptions{}).Get(ctx, &again); err != nil || again.Started != 0 || again.Existing != 4 || again.ActiveTenants != 5 {
			t.Errorf("second reconcile %+v %v", again, err)
		}
	})

	t.Run("the hourly Schedule is created once", func(t *testing.T) {
		created, err := EnsureSchedule(ctx, c.ScheduleClient())
		if err != nil || !created {
			t.Fatalf("first ensure: created=%v %v", created, err)
		}
		created, err = EnsureSchedule(ctx, c.ScheduleClient())
		if err != nil || created {
			t.Fatalf("second ensure: created=%v %v", created, err)
		}
		d, err := c.ScheduleClient().GetHandle(ctx, ReconcileScheduleID).Describe(ctx)
		if err != nil {
			t.Fatal(err)
		}
		iv := d.Schedule.Spec.Intervals
		act, _ := d.Schedule.Action.(*client.ScheduleWorkflowAction)
		if len(iv) != 1 || iv[0].Every != time.Hour || d.Schedule.Policy.Overlap != enumspb.SCHEDULE_OVERLAP_POLICY_SKIP ||
			act == nil || act.TaskQueue != queues.Lifecycle {
			t.Errorf("schedule %+v action %+v", d.Schedule.Spec, d.Schedule.Action)
		}
	})
}

func isNotFound(err error) bool {
	var nf *serviceerror.NotFound
	return errors.As(err, &nf)
}

func isAlreadyStarted(err error) bool {
	var s *serviceerror.WorkflowExecutionAlreadyStarted
	return errors.As(err, &s)
}

// recordHistory replays the run against the current code and, with
// UPDATE_HISTORY=1, writes it to testdata.
func recordHistory(ctx context.Context, t *testing.T, c client.Client, id, runID, name string) {
	t.Helper()
	var events []*historypb.HistoryEvent
	it := c.GetWorkflowHistory(ctx, id, runID, false, enumspb.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	for it.HasNext() {
		e, err := it.Next()
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, e)
	}
	if err := newReplayer().ReplayWorkflowHistory(nil, &historypb.History{Events: events}); err != nil {
		t.Errorf("%s: replay failed (non-deterministic): %v", name, err)
	}
	if os.Getenv("UPDATE_HISTORY") != "1" || t.Failed() {
		return
	}
	b, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(&historypb.History{Events: events})
	if err != nil {
		t.Fatal(err)
	}
	if host, err := os.Hostname(); err == nil && host != "" {
		b = bytes.ReplaceAll(b, []byte(host), []byte("test-host"))
	}
	path := "testdata/lifecycle-" + revision + "-" + name + "-history.json"
	if bytes.Contains(b, []byte("@")) {
		t.Fatalf("%s would contain a process identity (pid@host); set a fixed Identity", path)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		t.Fatalf("%v (recorded histories are append-only; bump revision)", err)
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\n')); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s (%d events)", path, len(events))
}
