package lifecycle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

// Activity names.
const (
	ActivityExport             = "ExportTenantData"
	ActivityTransition         = "TransitionTenantState"
	ActivityPurge              = "PurgeTenantData"
	ActivityCheckTenantActive  = "CheckTenantActive"
	ActivityListActiveTenants  = "ListActiveTenantIDs"
	ActivityEnsureProvisioning = "EnsureProvisioningStarted"
	ActivityRecordReconcile    = "RecordReconcileSuccess"
)

// MetricReconcileSuccess is the reconcile-freshness gauge (plan section 10):
// the time of this process's last completed reconcile. The alert takes the
// max across replicas.
const MetricReconcileSuccess = "veridex_tenant_reconcile_last_success_timestamp_seconds"

// maxResponse bounds what an auth-service reply may cost to read.
const maxResponse = 1 << 20

// Starter is the part of the Temporal client EnsureProvisioningStarted uses.
type Starter interface {
	ExecuteWorkflow(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error)
}

// Activities call auth-service's tenant lifecycle routes as the lifecycle
// worker (its projected ServiceAccount token, audience veridex-auth: T1a plan
// D3), and start provisioning runs through the worker's Temporal client.
type Activities struct {
	AuthURL   string       // e.g. http://auth-service.veridex-auth.svc.cluster.local:8080
	TokenFile string       // the pod's projected token, read fresh per call (kubelet rotates it)
	HTTP      *http.Client // with a timeout
	Temporal  Starter
	TaskQueue string
	now       func() time.Time
	gauge     prometheus.Gauge
}

// NewActivities registers the reconcile gauge with reg.
func NewActivities(authURL, tokenFile string, httpc *http.Client, temporal Starter, taskQueue string, reg prometheus.Registerer) (*Activities, error) {
	g := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: MetricReconcileSuccess,
		Help: "Unix time of the last TenantProvisioningReconcile run this worker completed.",
	})
	if err := reg.Register(g); err != nil {
		return nil, err
	}
	return &Activities{
		AuthURL: strings.TrimRight(authURL, "/"), TokenFile: tokenFile, HTTP: httpc,
		Temporal: temporal, TaskQueue: taskQueue, now: time.Now, gauge: g,
	}, nil
}

// ExportResult is auth-service's export answer.
type ExportResult struct {
	Checksum    string `json:"checksum"`
	MemberCount int    `json:"member_count"`
}

// PurgeResult is auth-service's purge answer.
type PurgeResult struct {
	PurgedCount int `json:"purged_count"`
}

// TransitionInput asks auth-service to put a tenant in a state. Reason is
// one of the fixed codes in workflows.go.
type TransitionInput struct {
	TenantID    uuid.UUID `json:"tenant_id"`
	ToState     string    `json:"to_state"`
	Reason      string    `json:"reason"`
	ActorUserID uuid.UUID `json:"actor_user_id"`
}

// EnsureResult counts what EnsureProvisioningStarted did.
type EnsureResult struct {
	Started  int `json:"started"`
	Existing int `json:"existing"`
	Skipped  int `json:"skipped,omitempty"`
}

// SystemTenantID is the platform's own System tenant: migration 004 seeds it
// with the nil UUID (auth-service store.WithTenant). It is the platform, not
// a customer or test tenant, so it is never provisioned or offboarded; the
// workflows refuse it as "no tenant" (tenant_id required).
var SystemTenantID = uuid.Nil

func (a *Activities) ExportTenantData(ctx context.Context, tenantID uuid.UUID) (ExportResult, error) {
	var out ExportResult
	err := a.call(ctx, http.MethodPost, "/internal/v1/tenants/"+tenantID.String()+"/export", nil, &out)
	return out, err
}

// TransitionTenantState is idempotent: auth-service answers 200 when the
// tenant is already in the state (EnsureState) and 409 when the
// transition is refused, which is final.
func (a *Activities) TransitionTenantState(ctx context.Context, in TransitionInput) error {
	body := map[string]string{"to_state": in.ToState, "reason": in.Reason, "actor_user_id": in.ActorUserID.String()}
	return a.call(ctx, http.MethodPost, "/internal/v1/tenants/"+in.TenantID.String()+"/transitions", body, nil)
}

// PurgeTenantData anonymizes the tenant's users; repeating it is harmless.
func (a *Activities) PurgeTenantData(ctx context.Context, tenantID uuid.UUID) (PurgeResult, error) {
	var out PurgeResult
	err := a.call(ctx, http.MethodPost, "/internal/v1/tenants/"+tenantID.String()+"/purge", nil, &out)
	return out, err
}

func (a *Activities) ListActiveTenantIDs(ctx context.Context) ([]uuid.UUID, error) {
	var out struct {
		TenantIDs []uuid.UUID `json:"tenant_ids"`
	}
	if err := a.call(ctx, http.MethodGet, "/internal/v1/tenants/active-ids", nil, &out); err != nil {
		return nil, err
	}
	return out.TenantIDs, nil
}

// CheckTenantActive is provisioning v1's guard: a tenant that is not
// active is a final error, so the run fails and alerts instead of
// provisioning a tenant that does not exist.
func (a *Activities) CheckTenantActive(ctx context.Context, tenantID uuid.UUID) error {
	ids, err := a.ListActiveTenantIDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if id == tenantID {
			return nil
		}
	}
	return temporal.NewNonRetryableApplicationError("tenant "+tenantID.String()+" is not active", "TenantNotActive", nil)
}

// EnsureProvisioningStarted starts provisioning for each tenant that has no
// running or completed run of the current version. A run already started
// counts as existing; a failed one is started again
// (ALLOW_DUPLICATE_FAILED_ONLY). On an error the activity retries, and the
// tenants it already started then count as existing.
//
// The System tenant (SystemTenantID) is skipped: auth-service lists it as
// active, but a run for it would fail, and being failed it would be started
// again every hour (seen live 2026-10-06 05:00Z). Skipping here, not in the
// workflow, changes no workflow command, so recorded histories replay.
func (a *Activities) EnsureProvisioningStarted(ctx context.Context, ids []uuid.UUID) (EnsureResult, error) {
	var res EnsureResult
	for i, id := range ids {
		if id == SystemTenantID {
			res.Skipped++
			continue
		}
		_, err := a.Temporal.ExecuteWorkflow(ctx, ProvisioningStartOptions(id, a.TaskQueue), WorkflowProvisioning, ProvisioningInput{TenantID: id})
		var started *serviceerror.WorkflowExecutionAlreadyStarted
		switch {
		case errors.As(err, &started):
			res.Existing++
		case err != nil:
			return res, fmt.Errorf("start provisioning for %s: %w", id, err)
		default:
			res.Started++
		}
		activity.RecordHeartbeat(ctx, i)
	}
	return res, nil
}

// ProvisioningStartOptions are the options auth-service uses too.
func ProvisioningStartOptions(tenantID uuid.UUID, taskQueue string) client.StartWorkflowOptions {
	return client.StartWorkflowOptions{
		ID:                                       ProvisioningWorkflowID(tenantID),
		TaskQueue:                                taskQueue,
		WorkflowIDReusePolicy:                    enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}
}

// RecordReconcileSuccess marks a completed reconcile for the freshness alert.
func (a *Activities) RecordReconcileSuccess(context.Context) error {
	a.gauge.Set(float64(a.now().UnixNano()) / 1e9)
	return nil
}

// call sends one request to auth-service. 2xx decodes into out. A refusal
// that a retry cannot change (400, 404, 409, 422) is final; everything
// else (401/403 while keys or tokens catch up, 429, 5xx, network) retries.
// Only the status and the problem title are reported: never a body, never
// the token.
func (a *Activities) call(ctx context.Context, method, path string, body, out any) error {
	tok, err := os.ReadFile(a.TokenFile)
	if err != nil {
		return fmt.Errorf("read workload token: %w", err)
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return temporal.NewNonRetryableApplicationError("encode request", "InvalidInput", err)
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.AuthURL+path, rdr)
	if err != nil {
		return temporal.NewNonRetryableApplicationError("build request", "InvalidInput", err)
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(tok)))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return fmt.Errorf("%s %s: read reply: %w", method, path, err)
	}
	if len(data) > maxResponse {
		return fmt.Errorf("%s %s: reply over %d bytes", method, path, maxResponse)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("%s %s: decode reply: %w", method, path, err)
		}
		return nil
	}
	var problem struct{ Title string }
	_ = json.Unmarshal(data, &problem)
	msg := fmt.Sprintf("%s %s: auth-service answered %d %s", method, path, resp.StatusCode, problem.Title)
	switch resp.StatusCode {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity:
		return temporal.NewNonRetryableApplicationError(msg, "AuthServiceRefused", nil)
	}
	return errors.New(msg)
}
