package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// Unit 52 D11 (gate ledger O35, plan EG15): ForwardAuth fails closed when
// revocation state cannot be read, and bounds the client's X-Request-ID.

type stubRevocation struct {
	jtiRevoked, userRevoked bool
	jtiErr, userErr         error
	notLoaded               bool
	loadedErr               error
}

func (f *stubRevocation) Loaded(context.Context) (bool, error) {
	return !f.notLoaded, f.loadedErr
}

func (f *stubRevocation) IsRevoked(context.Context, string) (bool, error) {
	return f.jtiRevoked, f.jtiErr
}

func (f *stubRevocation) IsUserRevoked(context.Context, string, int64) (bool, error) {
	return f.userRevoked, f.userErr
}

type stubRBAC struct{}

func (stubRBAC) GetPermissions(context.Context, uuid.UUID) ([]model.Permission, error) {
	return nil, nil
}

type stubAudit struct{ entries []model.AuditEntry }

func (a *stubAudit) Log(_ context.Context, e model.AuditEntry) string {
	a.entries = append(a.entries, e)
	return ""
}

func forwardAuthFixture(t *testing.T, rev revocationChecker) (*ForwardAuthHandler, *stubAudit, string) {
	t.Helper()
	key, set := signingKeyPair(t)
	mgr := auth.NewJWKSManager("http://unused")
	mgr.SetKeySetForTesting(set)
	audit := &stubAudit{}
	h := NewForwardAuthHandler(auth.NewJWTService(mgr, "aud", "iss"), stubRBAC{}, audit, rev)
	return h, audit, mint(t, key, uuid.NewString(), uuid.NewString(), time.Now().Add(time.Minute))
}

func callForwardAuth(h *ForwardAuthHandler, token string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/forward", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.Handle(rec, req)
	return rec
}

func TestForwardAuthFailsClosedWhenRevocationUnreadable(t *testing.T) {
	redisDown := errors.New("dial tcp: connection refused")
	cases := map[string]*stubRevocation{
		"jti check errors":  {jtiErr: redisDown},
		"user check errors": {userErr: redisDown},
		// What IsUserRevoked returns for a cutoff value that does not parse.
		"malformed cutoff": {userErr: errors.New(`strconv.ParseInt: parsing "x": invalid syntax`)},
		// An error must deny even if the checker also (wrongly) says "not revoked".
		"error with a false verdict": {jtiErr: redisDown, jtiRevoked: false},
		// D17: Redis restarted or was flushed and has not been rebuilt.
		"marker missing":      {notLoaded: true},
		"marker check errors": {loadedErr: redisDown},
	}
	for name, rev := range cases {
		t.Run(name, func(t *testing.T) {
			h, audit, token := forwardAuthFixture(t, rev)
			rec := callForwardAuth(h, token, nil)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status %d, want 503", rec.Code)
			}
			if !strings.Contains(rec.Body.String(), "revocation-unavailable") {
				t.Errorf("body %q does not name revocation-unavailable", rec.Body.String())
			}
			if rec.Header().Get("X-User-ID") != "" || rec.Header().Get("X-Tenant-ID") != "" {
				t.Error("identity headers set on a denied request")
			}
			if strings.Contains(rec.Body.String(), "connection refused") || strings.Contains(rec.Body.String(), "ParseInt") {
				t.Error("the cause leaked into the response body")
			}
			if len(audit.entries) != 0 {
				t.Error("a denied request wrote a forward_auth audit row")
			}
		})
	}
}

func TestForwardAuthRevokedTokensGet401(t *testing.T) {
	for name, rev := range map[string]*stubRevocation{
		"jti revoked":  {jtiRevoked: true},
		"user revoked": {userRevoked: true},
	} {
		t.Run(name, func(t *testing.T) {
			h, _, token := forwardAuthFixture(t, rev)
			rec := callForwardAuth(h, token, nil)
			if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "token-revoked") {
				t.Fatalf("status %d body %q, want 401 token-revoked", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestForwardAuthAdmitsWhenRevocationReadable(t *testing.T) {
	h, audit, token := forwardAuthFixture(t, &stubRevocation{})
	rec := callForwardAuth(h, token, nil)
	if rec.Code != http.StatusOK || rec.Header().Get("X-User-ID") == "" {
		t.Fatalf("status %d, X-User-ID %q", rec.Code, rec.Header().Get("X-User-ID"))
	}
	if len(audit.entries) != 1 {
		t.Fatalf("%d audit entries, want 1", len(audit.entries))
	}
}

func TestForwardAuthBoundsRequestID(t *testing.T) {
	keep := []string{"abc-123", "0b6c1a5e-8a7d-4b55-9c55-1f1b2f3c4d5e", strings.Repeat("a", 64)}
	replace := []string{
		strings.Repeat("a", 65),
		"has space",
		"semi;colon",
		"under_score",
		"ünïcode",
		"<script>",
	}
	for _, id := range keep {
		h, audit, token := forwardAuthFixture(t, &stubRevocation{})
		rec := callForwardAuth(h, token, map[string]string{"X-Request-ID": id})
		if got := rec.Header().Get("X-Request-ID"); got != id {
			t.Errorf("valid id %q replaced by %q", id, got)
		}
		if got := audit.entries[0].Metadata["request_id"]; got != id {
			t.Errorf("audit request_id %v, want %q", got, id)
		}
	}
	for _, id := range replace {
		h, audit, token := forwardAuthFixture(t, &stubRevocation{})
		rec := callForwardAuth(h, token, map[string]string{"X-Request-ID": id})
		got := rec.Header().Get("X-Request-ID")
		if got == id {
			t.Errorf("invalid id %q passed through", id)
		}
		if _, err := uuid.Parse(got); err != nil {
			t.Errorf("replacement for %q is not a UUID: %q", id, got)
		}
		if audit.entries[0].Metadata["request_id"] != got {
			t.Errorf("audit request_id differs from the header for %q", id)
		}
	}
}
