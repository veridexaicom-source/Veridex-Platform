package handler

// T1a plan D2: how auth-service starts the tenant lifecycle workflows.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type fakeRun struct{ id string }

func (r fakeRun) GetID() string                          { return r.id }
func (r fakeRun) GetRunID() string                       { return "run-1" }
func (r fakeRun) Get(context.Context, interface{}) error { return nil }
func (r fakeRun) GetWithOptions(context.Context, interface{}, client.WorkflowRunGetOptions) error {
	return nil
}

// fakeStarter records the start and returns err.
type fakeStarter struct {
	err      error
	opts     client.StartWorkflowOptions
	workflow interface{}
	input    []byte
	calls    int
}

func (f *fakeStarter) ExecuteWorkflow(_ context.Context, o client.StartWorkflowOptions, wf interface{}, args ...interface{}) (client.WorkflowRun, error) {
	f.calls++
	f.opts, f.workflow = o, wf
	if len(args) == 1 {
		f.input, _ = json.Marshal(args[0])
	}
	if f.err != nil {
		return nil, f.err
	}
	return fakeRun{id: o.ID}, nil
}

type fakeAudit struct{ entries []model.AuditEntry }

func (a *fakeAudit) Log(_ context.Context, e model.AuditEntry) string {
	a.entries = append(a.entries, e)
	return ""
}

var (
	knownTenant = uuid.MustParse("6f1c2a7e-0b4d-4c3a-9e2f-1a2b3c4d5e6f")
	adminID     = uuid.MustParse("0d9e8f7a-6b5c-4d3e-8f2a-9b8c7d6e5f4a")
)

func offboardRequest(t *testing.T, h *AdminTenantOffboardHandler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/tenants/"+knownTenant.String()+"/offboard", strings.NewReader(body))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", knownTenant.String())
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
	ctx = context.WithValue(ctx, middleware.CtxKeyUser, &middleware.UserClaims{UserID: adminID.String()})
	rec := httptest.NewRecorder()
	h.Offboard(rec, req.WithContext(ctx))
	return rec
}

// The IDs are a contract with the lifecycle worker: pinned for a known
// tenant, here and in the worker's own test.
func TestLifecycleWorkflowIDsArePinned(t *testing.T) {
	if got := TenantOffboardingWorkflowID(knownTenant); got != "tenant-offboard-6f1c2a7e-0b4d-4c3a-9e2f-1a2b3c4d5e6f" {
		t.Errorf("offboarding ID %q", got)
	}
	if got := TenantProvisioningWorkflowID(knownTenant); got != "tenant-provision-v1-6f1c2a7e-0b4d-4c3a-9e2f-1a2b3c4d5e6f" {
		t.Errorf("provisioning ID %q", got)
	}
}

func TestOffboardStartsOneRunWithIdentifiersOnly(t *testing.T) {
	s, audit := &fakeStarter{}, &fakeAudit{}
	h := NewAdminTenantOffboardHandler("temporal-worker-lifecycle", 720*time.Hour)
	h.Temporal, h.Audit = s, audit
	rec := offboardRequest(t, h, `{"reason":"customer asked: jane.doe@example.com"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	o := s.opts
	if o.ID != TenantOffboardingWorkflowID(knownTenant) || o.TaskQueue != "temporal-worker-lifecycle" || s.workflow != "TenantOffboardingWorkflow" {
		t.Errorf("start options %+v workflow %v", o, s.workflow)
	}
	if o.WorkflowIDReusePolicy != enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY || !o.WorkflowExecutionErrorWhenAlreadyStarted {
		t.Errorf("reuse policy %v, error-when-started %v", o.WorkflowIDReusePolicy, o.WorkflowExecutionErrorWhenAlreadyStarted)
	}
	// Invariant 5: the input is identifiers only. The reason must not reach
	// workflow history in any field.
	var in map[string]any
	if err := json.Unmarshal(s.input, &in); err != nil {
		t.Fatal(err)
	}
	if len(in) != 3 || in["tenant_id"] != knownTenant.String() || in["requested_by"] != adminID.String() || in["grace_period"] != float64(720*time.Hour) {
		t.Errorf("workflow input %s", s.input)
	}
	if strings.Contains(string(s.input), "jane") || strings.Contains(string(s.input), "reason") {
		t.Errorf("the reason leaked into the workflow input: %s", s.input)
	}
	// The reason goes to the audit chain instead.
	if len(audit.entries) != 1 || audit.entries[0].Action != "admin.tenant.offboard" ||
		audit.entries[0].Metadata["reason"] != "customer asked: jane.doe@example.com" || *audit.entries[0].UserID != adminID {
		t.Errorf("audit %+v", audit.entries)
	}
}

func TestOffboardRefusesASecondRun(t *testing.T) {
	s, audit := &fakeStarter{err: serviceerror.NewWorkflowExecutionAlreadyStarted("started", "", "run-0")}, &fakeAudit{}
	h := NewAdminTenantOffboardHandler("q", time.Hour)
	h.Temporal, h.Audit = s, audit
	if rec := offboardRequest(t, h, ``); rec.Code != http.StatusConflict {
		t.Errorf("status %d, want 409", rec.Code)
	}
	if len(audit.entries) != 0 {
		t.Error("a refused start was audited as a start")
	}
}

func TestOffboardFailuresHideTemporalErrors(t *testing.T) {
	s := &fakeStarter{err: errors.New("dial tcp 10.0.0.1:7233: secret internal detail")}
	h := NewAdminTenantOffboardHandler("q", time.Hour)
	h.Temporal = s
	rec := offboardRequest(t, h, ``)
	if rec.Code != http.StatusServiceUnavailable || strings.Contains(rec.Body.String(), "secret internal detail") {
		t.Errorf("status %d body %s", rec.Code, rec.Body)
	}
	h.Temporal = nil
	if rec := offboardRequest(t, h, ``); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("no client: status %d, want 503", rec.Code)
	}
}

func TestOffboardRefusesTheSystemTenant(t *testing.T) {
	s := &fakeStarter{}
	h := NewAdminTenantOffboardHandler("q", time.Hour)
	h.Temporal = s
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/tenants/"+uuid.Nil.String()+"/offboard", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.Nil.String())
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
	ctx = context.WithValue(ctx, middleware.CtxKeyUser, &middleware.UserClaims{UserID: adminID.String()})
	rec := httptest.NewRecorder()
	h.Offboard(rec, req.WithContext(ctx))
	if rec.Code != http.StatusBadRequest || s.calls != 0 {
		t.Errorf("status %d, %d starts; want 400 and none", rec.Code, s.calls)
	}
}

func TestProvisioningStart(t *testing.T) {
	for _, c := range []struct {
		name string
		err  error
	}{
		{"started", nil},
		{"already started is fine", serviceerror.NewWorkflowExecutionAlreadyStarted("started", "", "run-0")},
		{"failure is logged, never raised", errors.New("unavailable")},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &fakeStarter{err: c.err}
			h := &AdminTenantHandler{Temporal: s, TaskQueue: "temporal-worker-lifecycle"}
			h.startProvisioning(context.Background(), knownTenant) // must not panic or propagate
			o := s.opts
			if s.calls != 1 || o.ID != TenantProvisioningWorkflowID(knownTenant) || o.TaskQueue != "temporal-worker-lifecycle" || s.workflow != "TenantProvisioningWorkflow" {
				t.Errorf("calls %d options %+v workflow %v", s.calls, o, s.workflow)
			}
			if o.WorkflowIDReusePolicy != enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY || !o.WorkflowExecutionErrorWhenAlreadyStarted {
				t.Errorf("reuse policy %v, error-when-started %v", o.WorkflowIDReusePolicy, o.WorkflowExecutionErrorWhenAlreadyStarted)
			}
			if string(s.input) != `{"tenant_id":"`+knownTenant.String()+`"}` {
				t.Errorf("input %s", s.input)
			}
		})
	}
	// No client: nothing to call, nothing to fail.
	(&AdminTenantHandler{}).startProvisioning(context.Background(), knownTenant)
}
