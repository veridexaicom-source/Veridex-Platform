package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

const (
	goodSAToken  = "projected.sa.token-SECRET"
	mintedToken  = "minted.temporal.token-SECRET"
	temporalAud  = "temporal-frontend"
	heartbeatKey = "veridex-workers/temporal-worker"
)

type fakeVerifier struct {
	tokens map[string]workloadidentity.Identity
	down   bool
	calls  int
}

func (f *fakeVerifier) Verify(_ context.Context, raw string) (workloadidentity.Identity, error) {
	f.calls++
	if f.down {
		return workloadidentity.Identity{}, fmt.Errorf("%w: connection refused", workloadidentity.ErrKeysUnavailable)
	}
	if id, ok := f.tokens[raw]; ok {
		return id, nil
	}
	return workloadidentity.Identity{}, fmt.Errorf("%w: unknown signing key", workloadidentity.ErrInvalidToken)
}

type fakeMinter struct {
	calls    int
	audience string
	id       workloadidentity.Identity
	fail     bool
}

func (f *fakeMinter) MintTemporalToken(id workloadidentity.Identity, audience string) (string, int, string, []string, error) {
	f.calls++
	f.id, f.audience = id, audience
	if f.fail {
		return "", 0, "", nil, errors.New("signing key unavailable")
	}
	return mintedToken, 300, "jti-1", []string{"veridex:worker"}, nil
}

func newWorkloadHandler(t *testing.T) (*WorkloadTemporalTokenHandler, *fakeVerifier, *fakeMinter, *bytes.Buffer) {
	t.Helper()
	logs := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	v := &fakeVerifier{tokens: map[string]workloadidentity.Identity{
		goodSAToken:         {Namespace: "veridex-workers", ServiceAccount: "temporal-worker"},
		"default-sa-token":  {Namespace: "veridex-workers", ServiceAccount: "default"},
		"other-ns-sa-token": {Namespace: "veridex-auth", ServiceAccount: "temporal-worker"},
	}}
	m := &fakeMinter{}
	return NewWorkloadTemporalTokenHandler(v, m, temporalAud), v, m, logs
}

func post(h *WorkloadTemporalTokenHandler, authz string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/workload/temporal-token", nil)
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	rec := httptest.NewRecorder()
	h.Mint(rec, req)
	return rec
}

func TestWorkloadTokenMintsForTheAllowlistedWorker(t *testing.T) {
	h, _, m, logs := newWorkloadHandler(t)
	rec := post(h, "Bearer "+goodSAToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var resp temporalTokenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.AccessToken != mintedToken || resp.TokenType != "Bearer" || resp.ExpiresIn != 300 {
		t.Errorf("response %+v", resp)
	}
	if m.audience != temporalAud || m.id.Key() != heartbeatKey {
		t.Errorf("minted for %s audience %q", m.id.Key(), m.audience)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("token response must not be cacheable")
	}
	if !strings.Contains(logs.String(), "temporal token minted") || !strings.Contains(logs.String(), heartbeatKey) {
		t.Errorf("mint not audit-logged: %s", logs)
	}
	if strings.Contains(logs.String(), "SECRET") {
		t.Errorf("a token value reached the log: %s", logs)
	}
}

func TestWorkloadTokenRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, authz string
		status      int
		verified    bool // whether the verifier should have been consulted
	}{
		{"no header", "", http.StatusUnauthorized, false},
		{"basic scheme", "Basic " + goodSAToken, http.StatusUnauthorized, false},
		{"bearer only", "Bearer ", http.StatusUnauthorized, false},
		{"two tokens", "Bearer " + goodSAToken + " " + goodSAToken, http.StatusUnauthorized, false},
		{"forged", "Bearer forged-SECRET", http.StatusUnauthorized, true},
		{"genuine but not allowlisted", "Bearer default-sa-token", http.StatusForbidden, true},
		{"right SA name, wrong namespace", "Bearer other-ns-sa-token", http.StatusForbidden, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, v, m, logs := newWorkloadHandler(t)
			rec := post(h, tc.authz)
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d", rec.Code, tc.status)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
				t.Errorf("content-type %q", ct)
			}
			if m.calls != 0 {
				t.Error("a refused request reached the minter")
			}
			if (v.calls > 0) != tc.verified {
				t.Errorf("verifier calls %d", v.calls)
			}
			if strings.Contains(rec.Body.String(), "SECRET") || strings.Contains(rec.Body.String(), "forged") {
				t.Errorf("refusal echoes token or reason: %s", rec.Body)
			}
			if strings.Contains(logs.String(), "SECRET") {
				t.Errorf("a token value reached the log: %s", logs)
			}
		})
	}
}

func TestWorkloadTokenMintFailureIs500(t *testing.T) {
	h, _, m, _ := newWorkloadHandler(t)
	m.fail = true
	if rec := post(h, "Bearer "+goodSAToken); rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestWorkloadKeysOutageIs503(t *testing.T) {
	h, v, m, _ := newWorkloadHandler(t)
	v.down = true
	if rec := post(h, "Bearer "+goodSAToken); rec.Code != http.StatusServiceUnavailable || m.calls != 0 {
		t.Fatalf("status %d, mints %d", rec.Code, m.calls)
	}
}

func TestBearerSchemeIsCaseInsensitive(t *testing.T) {
	h, _, _, _ := newWorkloadHandler(t)
	if rec := post(h, "bearer "+goodSAToken); rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}
