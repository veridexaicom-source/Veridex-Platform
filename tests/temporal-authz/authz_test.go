// Package authz checks Temporal's real authorization (go.temporal.io/server
// v1.31.2, the deployed version) against auth-service's real tokens
// (client-auth plan TA-3 PR 2).
//
// The authorization config is read from the RENDERED
// kubernetes/platform/workflow/temporal/temporal.yaml; only the JWKS URL is
// pointed at a local server that serves auth-service's JWKS. Each call goes
// through Temporal's own gRPC interceptor (headers -> audience -> claim
// mapper -> default authorizer), as on the frontend.
//
// Fixtures come from auth-service's own code: see run.sh.
package authz

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.temporal.io/api/operatorservice/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/server/common/authorization"
	"go.temporal.io/server/common/config"
	"go.temporal.io/server/common/dynamicconfig"
	"go.temporal.io/server/common/log"
	"go.temporal.io/server/common/metrics"
	"go.temporal.io/server/common/namespace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"gopkg.in/yaml.v3"
)

const wantJWKS = "http://auth-service.veridex-auth.svc.cluster.local:8080/.well-known/jwks.json"

type fixtures struct {
	JWKS   json.RawMessage   `json:"jwks"`
	Tokens map[string]string `json:"tokens"`
}

type anyNamespace struct{}

func (anyNamespace) Exists(namespace.Name) error { return nil }

// renderedAuthorization returns global.authorization from the rendered
// server config, exactly as Argo CD deploys it.
func renderedAuthorization(t *testing.T) config.Authorization {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "kubernetes", "platform", "workflow", "temporal", "temporal.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var tmpl string
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	for {
		var doc struct {
			Kind     string                `yaml:"kind"`
			Metadata struct{ Name string } `yaml:"metadata"`
			Data     map[string]string     `yaml:"data"`
		}
		if err := dec.Decode(&doc); err != nil {
			break
		}
		if doc.Kind == "ConfigMap" && doc.Metadata.Name == "temporal-config" {
			tmpl = doc.Data["config_template.yaml"]
		}
	}
	if tmpl == "" {
		t.Fatal("ConfigMap temporal-config not found in the rendered manifest")
	}
	lines := strings.Split(tmpl, "\n")
	head := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "authorization:" {
			if head >= 0 {
				t.Fatal("more than one authorization block")
			}
			head = i
		}
	}
	if head < 0 {
		t.Fatal("rendered config has no authorization block")
	}
	indent := len(lines[head]) - len(strings.TrimLeft(lines[head], " "))
	var body []string
	for _, l := range lines[head+1:] {
		if strings.TrimSpace(l) != "" && len(l)-len(strings.TrimLeft(l, " ")) <= indent {
			break
		}
		body = append(body, l)
	}
	var wrapped struct {
		A config.Authorization `yaml:"a"`
	}
	if err := yaml.Unmarshal([]byte("a:\n"+strings.Join(body, "\n")), &wrapped); err != nil {
		t.Fatal(err)
	}
	return wrapped.A
}

func loadFixtures(t *testing.T) fixtures {
	t.Helper()
	dir := os.Getenv("TEMPORAL_AUTHZ_FIXTURE_DIR")
	if dir == "" {
		t.Skip("run through tests/temporal-authz/run.sh, which writes the fixtures")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "fixtures.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f fixtures
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

type harness struct {
	icpt *authorization.Interceptor
}

func newHarness(t *testing.T, cfg config.Authorization) *harness {
	t.Helper()
	logger := log.NewNoopLogger()
	cm, err := authorization.GetClaimMapperFromConfig(&cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	az, err := authorization.GetAuthorizerFromConfig(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	aud, err := authorization.GetAudienceMapperFromConfig(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	f := func() bool { return false }
	return &harness{icpt: authorization.NewInterceptor(cm, az, metrics.NoopMetricsHandler, logger, anyNamespace{}, aud,
		cfg.AuthHeaderName, cfg.AuthExtraHeaderName, f, f, dynamicconfig.BoolPropertyFnWithNamespaceFilter(func(string) bool { return false }), f)}
}

// call returns true when the interceptor lets the request through.
func (h *harness) call(token, method string, req any) bool {
	ctx := context.Background()
	if token != "" {
		ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("authorization", "Bearer "+token))
	}
	reached := false
	_, err := h.icpt.Intercept(ctx, req, &grpc.UnaryServerInfo{FullMethod: method}, func(context.Context, any) (any, error) {
		reached = true
		return nil, nil
	})
	return err == nil && reached
}

const (
	wf = "/temporal.api.workflowservice.v1.WorkflowService/"
	op = "/temporal.api.operatorservice.v1.OperatorService/"
)

type tc struct {
	name, token, method string
	req                 any
	allow               bool
}

func cases(tok map[string]string) []tc {
	ns := func(n string) *workflowservice.DescribeNamespaceRequest {
		return &workflowservice.DescribeNamespaceRequest{Namespace: n}
	}
	return []tc{
		// The heartbeat worker: veridex:write.
		{"worker polls workflow tasks in veridex", tok["worker"], wf + "PollWorkflowTaskQueue", &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}, true},
		{"worker polls activity tasks in veridex", tok["worker"], wf + "PollActivityTaskQueue", &workflowservice.PollActivityTaskQueueRequest{Namespace: "veridex"}, true},
		{"worker completes a workflow task", tok["worker"], wf + "RespondWorkflowTaskCompleted", &workflowservice.RespondWorkflowTaskCompletedRequest{Namespace: "veridex"}, true},
		{"worker starts its HeartbeatWorkflow", tok["worker"], wf + "StartWorkflowExecution", &workflowservice.StartWorkflowExecutionRequest{Namespace: "veridex"}, true},
		{"worker describes veridex", tok["worker"], wf + "DescribeNamespace", ns("veridex"), true},
		{"worker cannot register a namespace", tok["worker"], wf + "RegisterNamespace", &workflowservice.RegisterNamespaceRequest{Namespace: "veridex"}, false},
		{"worker cannot touch gate14", tok["worker"], wf + "StartWorkflowExecution", &workflowservice.StartWorkflowExecutionRequest{Namespace: "gate14"}, false},
		{"worker cannot list namespaces (cluster scope)", tok["worker"], wf + "ListNamespaces", &workflowservice.ListNamespacesRequest{}, false},
		{"worker cannot add search attributes (operator)", tok["worker"], op + "AddSearchAttributes", &operatorservice.AddSearchAttributesRequest{Namespace: "veridex"}, false},
		// The namespace Sync hook: veridex:admin.
		{"namespace Job describes veridex", tok["namespace_init"], wf + "DescribeNamespace", ns("veridex"), true},
		{"namespace Job registers veridex", tok["namespace_init"], wf + "RegisterNamespace", &workflowservice.RegisterNamespaceRequest{Namespace: "veridex"}, true},
		{"namespace Job cannot touch gate14", tok["namespace_init"], wf + "DescribeNamespace", ns("gate14"), false},
		// The web UI: temporal-system:read.
		{"UI lists namespaces", tok["web"], wf + "ListNamespaces", &workflowservice.ListNamespacesRequest{}, true},
		{"UI gets cluster info", tok["web"], wf + "GetClusterInfo", &workflowservice.GetClusterInfoRequest{}, true},
		{"UI lists workflows in veridex", tok["web"], wf + "ListWorkflowExecutions", &workflowservice.ListWorkflowExecutionsRequest{Namespace: "veridex"}, true},
		{"UI describes veridex", tok["web"], wf + "DescribeNamespace", ns("veridex"), true},
		{"UI cannot start a workflow", tok["web"], wf + "StartWorkflowExecution", &workflowservice.StartWorkflowExecutionRequest{Namespace: "veridex"}, false},
		{"UI cannot terminate a workflow", tok["web"], wf + "TerminateWorkflowExecution", &workflowservice.TerminateWorkflowExecutionRequest{Namespace: "veridex"}, false},
		{"UI cannot signal a workflow", tok["web"], wf + "SignalWorkflowExecution", &workflowservice.SignalWorkflowExecutionRequest{Namespace: "veridex"}, false},
		{"UI cannot register a namespace", tok["web"], wf + "RegisterNamespace", &workflowservice.RegisterNamespaceRequest{Namespace: "x"}, false},
		{"UI cannot poll tasks", tok["web"], wf + "PollWorkflowTaskQueue", &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}, false},
		// The tenant lifecycle worker (T1a D1): veridex:write.
		{"lifecycle polls workflow tasks in veridex", tok["lifecycle"], wf + "PollWorkflowTaskQueue", &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}, true},
		{"lifecycle polls activity tasks in veridex", tok["lifecycle"], wf + "PollActivityTaskQueue", &workflowservice.PollActivityTaskQueueRequest{Namespace: "veridex"}, true},
		{"lifecycle starts TenantProvisioning (reconcile)", tok["lifecycle"], wf + "StartWorkflowExecution", &workflowservice.StartWorkflowExecutionRequest{Namespace: "veridex"}, true},
		{"lifecycle creates the reconcile Schedule", tok["lifecycle"], wf + "CreateSchedule", &workflowservice.CreateScheduleRequest{Namespace: "veridex"}, true},
		{"lifecycle describes the reconcile Schedule", tok["lifecycle"], wf + "DescribeSchedule", &workflowservice.DescribeScheduleRequest{Namespace: "veridex"}, true},
		{"lifecycle cannot register a namespace", tok["lifecycle"], wf + "RegisterNamespace", &workflowservice.RegisterNamespaceRequest{Namespace: "veridex"}, false},
		{"lifecycle cannot update the namespace", tok["lifecycle"], wf + "UpdateNamespace", &workflowservice.UpdateNamespaceRequest{Namespace: "veridex"}, false},
		{"lifecycle cannot touch gate14", tok["lifecycle"], wf + "StartWorkflowExecution", &workflowservice.StartWorkflowExecutionRequest{Namespace: "gate14"}, false},
		{"lifecycle cannot add search attributes (operator)", tok["lifecycle"], op + "AddSearchAttributes", &operatorservice.AddSearchAttributesRequest{Namespace: "veridex"}, false},
		// auth-service itself, minted in-process (T1a D1/D2): veridex:write.
		{"auth-service starts a tenant workflow", tok["auth_service"], wf + "StartWorkflowExecution", &workflowservice.StartWorkflowExecutionRequest{Namespace: "veridex"}, true},
		{"auth-service describes a workflow", tok["auth_service"], wf + "DescribeWorkflowExecution", &workflowservice.DescribeWorkflowExecutionRequest{Namespace: "veridex"}, true},
		{"auth-service cannot register a namespace", tok["auth_service"], wf + "RegisterNamespace", &workflowservice.RegisterNamespaceRequest{Namespace: "veridex"}, false},
		{"auth-service cannot update the namespace", tok["auth_service"], wf + "UpdateNamespace", &workflowservice.UpdateNamespaceRequest{Namespace: "veridex"}, false},
		{"auth-service cannot touch gate14", tok["auth_service"], wf + "StartWorkflowExecution", &workflowservice.StartWorkflowExecutionRequest{Namespace: "gate14"}, false},
		{"auth-service cannot list namespaces (cluster scope)", tok["auth_service"], wf + "ListNamespaces", &workflowservice.ListNamespacesRequest{}, false},
		// Rotation overlap: a token signed by the previous, still published key.
		{"previous published key accepted", tok["previous_key"], wf + "PollWorkflowTaskQueue", &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}, true},
		// Refusals.
		{"no token: describe refused", "", wf + "DescribeNamespace", ns("veridex"), false},
		{"no token: start refused", "", wf + "StartWorkflowExecution", &workflowservice.StartWorkflowExecutionRequest{Namespace: "veridex"}, false},
		{"no token: GetSystemInfo allowed (health)", "", wf + "GetSystemInfo", &workflowservice.GetSystemInfoRequest{}, true},
		{"wrong audience refused", tok["wrong_aud"], wf + "PollWorkflowTaskQueue", &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}, false},
		{"expired token refused", tok["expired"], wf + "PollWorkflowTaskQueue", &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}, false},
		{"unpublished key refused", tok["rogue_key"], wf + "PollWorkflowTaskQueue", &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}, false},
		{"tampered payload refused", tok["tampered"], wf + "PollWorkflowTaskQueue", &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}, false},
		{"garbage token refused", "not.a.jwt", wf + "DescribeNamespace", ns("veridex"), false},
	}
}

func TestRenderedConfigIsTheReviewedOne(t *testing.T) {
	cfg := renderedAuthorization(t)
	if cfg.Authorizer != "default" || cfg.ClaimMapper != "default" || cfg.Audience != "temporal-frontend" ||
		cfg.PermissionsClaimName != "permissions" || cfg.JWTKeyProvider.RefreshInterval != time.Minute ||
		len(cfg.JWTKeyProvider.KeySourceURIs) != 1 || cfg.JWTKeyProvider.KeySourceURIs[0] != wantJWKS {
		t.Fatalf("rendered authorization differs from the reviewed one: %+v", cfg)
	}
}

func TestAuthorizationMatrix(t *testing.T) {
	f := loadFixtures(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/jwk-set+json")
		_, _ = w.Write(f.JWKS)
	}))
	defer srv.Close()
	cfg := renderedAuthorization(t)
	cfg.JWTKeyProvider.KeySourceURIs = []string{srv.URL}
	h := newHarness(t, cfg)
	for _, c := range cases(f.Tokens) {
		if c.token == "" && strings.Contains(c.name, "token") == false {
			t.Fatalf("fixture missing for %q", c.name)
		}
		if got := h.call(c.token, c.method, c.req); got != c.allow {
			t.Errorf("%s: allowed=%v, want %v", c.name, got, c.allow)
		}
	}
}

// The failure mode in the build plan: JWKS unreachable while the frontend
// starts. Every token is refused until a refresh succeeds, then accepted
// without a restart. The interval is shortened from the rendered 1m.
func TestJWKSDownAtStartThenRecovers(t *testing.T) {
	f := loadFixtures(t)
	var up atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !up.Load() {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write(f.JWKS)
	}))
	defer srv.Close()
	cfg := renderedAuthorization(t)
	cfg.JWTKeyProvider.KeySourceURIs = []string{srv.URL}
	cfg.JWTKeyProvider.RefreshInterval = 200 * time.Millisecond
	h := newHarness(t, cfg)
	poll := &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}
	if h.call(f.Tokens["worker"], wf+"PollWorkflowTaskQueue", poll) {
		t.Fatal("a token was accepted with no keys loaded")
	}
	up.Store(true)
	deadline := time.Now().Add(5 * time.Second)
	for !h.call(f.Tokens["worker"], wf+"PollWorkflowTaskQueue", poll) {
		if time.Now().After(deadline) {
			t.Fatal("the worker token was still refused 5s after JWKS came back")
		}
		time.Sleep(50 * time.Millisecond)
	}
	// A failed refresh keeps the keys it has.
	up.Store(false)
	time.Sleep(600 * time.Millisecond)
	if !h.call(f.Tokens["worker"], wf+"PollWorkflowTaskQueue", poll) {
		t.Fatal("keys were dropped after a failed refresh")
	}
}

// Control for the wrong-audience case: with the audience cleared, the same
// token is accepted, so it is the rendered `audience` that refuses it.
func TestAudienceIsWhatRefusesWrongAudience(t *testing.T) {
	f := loadFixtures(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(f.JWKS) }))
	defer srv.Close()
	cfg := renderedAuthorization(t)
	cfg.JWTKeyProvider.KeySourceURIs = []string{srv.URL}
	poll := &workflowservice.PollWorkflowTaskQueueRequest{Namespace: "veridex"}
	if newHarness(t, cfg).call(f.Tokens["wrong_aud"], wf+"PollWorkflowTaskQueue", poll) {
		t.Fatal("wrong-audience token accepted with the rendered audience")
	}
	cfg.Audience = ""
	if !newHarness(t, cfg).call(f.Tokens["wrong_aud"], wf+"PollWorkflowTaskQueue", poll) {
		t.Fatal("control failed: without an audience the token should be accepted; the refusal comes from elsewhere")
	}
}
