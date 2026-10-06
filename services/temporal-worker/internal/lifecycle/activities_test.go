package lifecycle

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

// fakeAuth stands in for auth-service's lifecycle routes.
type fakeAuth struct {
	mu       sync.Mutex
	requests []string // "METHOD path bearer body"
	status   int
	reply    string
}

func (f *fakeAuth) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization")+" "+string(b))
	status, reply := f.status, f.reply
	f.mu.Unlock()
	if status == 0 {
		status = http.StatusOK
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, reply)
}

func (f *fakeAuth) last() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests[len(f.requests)-1]
}

func newActs(t *testing.T, auth http.Handler, starter Starter) (*Activities, string) {
	t.Helper()
	srv := httptest.NewServer(auth)
	t.Cleanup(srv.Close)
	tok := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(tok, []byte("projected-token-1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := NewActivities(srv.URL+"/", tok, &http.Client{Timeout: 5 * time.Second}, starter, "temporal-worker-lifecycle", prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	return a, tok
}

func final(err error) bool {
	var app *temporal.ApplicationError
	return errors.As(err, &app) && app.NonRetryable()
}

func TestActivitiesCallTheLifecycleRoutes(t *testing.T) {
	f := &fakeAuth{}
	a, tok := newActs(t, f, nil)
	ctx := context.Background()

	f.reply = `{"tenant_id":"x","checksum":"c0ffee","member_count":7}`
	exp, err := a.ExportTenantData(ctx, tenant)
	if err != nil || exp != (ExportResult{Checksum: "c0ffee", MemberCount: 7}) {
		t.Fatalf("export %+v %v", exp, err)
	}
	if got := f.last(); got != "POST /internal/v1/tenants/"+tenant.String()+"/export Bearer projected-token-1 " {
		t.Errorf("export request %q", got)
	}

	f.reply, f.status = `{"unchanged":true}`, http.StatusOK
	if err := a.TransitionTenantState(ctx, TransitionInput{TenantID: tenant, ToState: "suspended", Reason: ReasonOffboarding, ActorUserID: admin}); err != nil {
		t.Fatalf("transition: %v", err)
	}
	parts := strings.SplitN(f.last(), " ", 5) // method, path, "Bearer", token, body
	if parts[1] != "/internal/v1/tenants/"+tenant.String()+"/transitions" {
		t.Errorf("transition path %q", parts[1])
	}
	var body map[string]string
	if err := json.Unmarshal([]byte(parts[4]), &body); err != nil || len(body) != 3 ||
		body["to_state"] != "suspended" || body["reason"] != ReasonOffboarding || body["actor_user_id"] != admin.String() {
		t.Errorf("transition body %q", parts[4])
	}

	// The kubelet rotates the token file; each call reads it fresh.
	_ = os.WriteFile(tok, []byte("projected-token-2"), 0o600)
	f.reply, f.status = `{"purged_count":3}`, http.StatusOK
	if p, err := a.PurgeTenantData(ctx, tenant); err != nil || p.PurgedCount != 3 {
		t.Fatalf("purge %+v %v", p, err)
	}
	if got := f.last(); !strings.HasPrefix(got, "POST /internal/v1/tenants/"+tenant.String()+"/purge Bearer projected-token-2") {
		t.Errorf("purge request %q", got)
	}

	other := uuid.New()
	f.reply = `{"tenant_ids":["` + other.String() + `","` + tenant.String() + `"]}`
	ids, err := a.ListActiveTenantIDs(ctx)
	if err != nil || len(ids) != 2 || ids[1] != tenant || !strings.HasPrefix(f.last(), "GET /internal/v1/tenants/active-ids") {
		t.Fatalf("list %v %v %q", ids, err, f.last())
	}
	if err := a.CheckTenantActive(ctx, tenant); err != nil {
		t.Errorf("active tenant: %v", err)
	}
	if err := a.CheckTenantActive(ctx, uuid.New()); !final(err) {
		t.Errorf("inactive tenant must be a final error, got %v", err)
	}
}

// A refusal a retry cannot change is final; everything else retries. Only
// status and problem title reach the error, never the detail or the token.
func TestActivityErrors(t *testing.T) {
	f := &fakeAuth{}
	a, _ := newActs(t, f, nil)
	for _, c := range []struct {
		status int
		final  bool
	}{
		{http.StatusBadRequest, true}, {http.StatusNotFound, true}, {http.StatusConflict, true}, {http.StatusUnprocessableEntity, true},
		{http.StatusUnauthorized, false}, {http.StatusForbidden, false}, {http.StatusTooManyRequests, false},
		{http.StatusInternalServerError, false}, {http.StatusServiceUnavailable, false},
	} {
		f.status = c.status
		f.reply = `{"title":"transition-rejected","detail":"secret internal detail about tenant names"}`
		err := a.TransitionTenantState(context.Background(), TransitionInput{TenantID: tenant, ToState: "deprovisioned", ActorUserID: admin})
		if err == nil || final(err) != c.final {
			t.Errorf("%d: err %v final=%v, want final=%v", c.status, err, final(err), c.final)
			continue
		}
		if msg := err.Error(); strings.Contains(msg, "secret internal detail") || strings.Contains(msg, "projected-token") || !strings.Contains(msg, "transition-rejected") {
			t.Errorf("%d: error %q", c.status, msg)
		}
	}

	f.status, f.reply = http.StatusOK, strings.Repeat("x", maxResponse+10)
	if _, err := a.ExportTenantData(context.Background(), tenant); err == nil || final(err) {
		t.Errorf("oversize reply: %v", err)
	}
	f.reply = `not json`
	if _, err := a.ExportTenantData(context.Background(), tenant); err == nil {
		t.Error("undecodable reply accepted")
	}
}

func TestActivitiesNeedTheTokenFile(t *testing.T) {
	a, tok := newActs(t, &fakeAuth{}, nil)
	_ = os.Remove(tok)
	if _, err := a.ExportTenantData(context.Background(), tenant); err == nil || final(err) {
		t.Errorf("missing token file: %v (must retry: the kubelet may still be writing it)", err)
	}
}

type fakeStarter struct {
	err   map[uuid.UUID]error
	opts  []client.StartWorkflowOptions
	input []ProvisioningInput
}

func (f *fakeStarter) ExecuteWorkflow(_ context.Context, o client.StartWorkflowOptions, wf interface{}, args ...interface{}) (client.WorkflowRun, error) {
	f.opts = append(f.opts, o)
	if wf != WorkflowProvisioning || len(args) != 1 {
		return nil, errors.New("unexpected start")
	}
	in := args[0].(ProvisioningInput)
	f.input = append(f.input, in)
	return nil, f.err[in.TenantID]
}

func TestEnsureProvisioningStarted(t *testing.T) {
	a1, a2, a3 := uuid.New(), uuid.New(), uuid.New()
	s := &fakeStarter{err: map[uuid.UUID]error{a2: serviceerror.NewWorkflowExecutionAlreadyStarted("started", "", "r")}}
	a, _ := newActs(t, &fakeAuth{}, s)
	var suite testsuiteActivity
	res, err := suite.run(t, a.EnsureProvisioningStarted, []uuid.UUID{a1, a2, a3})
	if err != nil || res != (EnsureResult{Started: 2, Existing: 1}) {
		t.Fatalf("result %+v err %v", res, err)
	}
	for i, o := range s.opts {
		id := s.input[i].TenantID
		if o.ID != ProvisioningWorkflowID(id) || o.TaskQueue != "temporal-worker-lifecycle" ||
			o.WorkflowIDReusePolicy != enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY || !o.WorkflowExecutionErrorWhenAlreadyStarted {
			t.Errorf("start %d options %+v", i, o)
		}
	}
	// Any other failure fails the activity so it retries; the tenants it
	// already started then count as existing.
	s2 := &fakeStarter{err: map[uuid.UUID]error{a2: errors.New("frontend unavailable")}}
	a.Temporal = s2
	if _, err := suite.run(t, a.EnsureProvisioningStarted, []uuid.UUID{a1, a2, a3}); err == nil {
		t.Error("a failed start was swallowed")
	}
}

// The System tenant (nil UUID) is listed as active by auth-service but is
// never provisioned: a run for it fails, and a failed run would be
// restarted every hour.
func TestEnsureProvisioningSkipsTheSystemTenant(t *testing.T) {
	a1 := uuid.New()
	s := &fakeStarter{}
	a, _ := newActs(t, &fakeAuth{}, s)
	var suite testsuiteActivity
	res, err := suite.run(t, a.EnsureProvisioningStarted, []uuid.UUID{SystemTenantID, a1})
	if err != nil || res != (EnsureResult{Started: 1, Skipped: 1}) {
		t.Fatalf("result %+v err %v", res, err)
	}
	if len(s.input) != 1 || s.input[0].TenantID != a1 {
		t.Errorf("started %+v, want only %s", s.input, a1)
	}
}

func TestRecordReconcileSuccess(t *testing.T) {
	a, _ := newActs(t, &fakeAuth{}, nil)
	a.now = func() time.Time { return time.Unix(1_700_000_000, 0) }
	if err := a.RecordReconcileSuccess(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := testutil.ToFloat64(a.gauge); got != 1_700_000_000 {
		t.Errorf("gauge %v", got)
	}
}

// testsuiteActivity runs an activity in the SDK's test activity
// environment, which gives it a real activity context (RecordHeartbeat).
type testsuiteActivity struct{ testsuite.WorkflowTestSuite }

func (s *testsuiteActivity) run(t *testing.T, fn func(context.Context, []uuid.UUID) (EnsureResult, error), ids []uuid.UUID) (EnsureResult, error) {
	t.Helper()
	env := s.NewTestActivityEnvironment()
	env.RegisterActivityWithOptions(fn, activity.RegisterOptions{Name: ActivityEnsureProvisioning})
	v, err := env.ExecuteActivity(ActivityEnsureProvisioning, ids)
	if err != nil {
		return EnsureResult{}, err
	}
	var res EnsureResult
	return res, v.Get(&res)
}
