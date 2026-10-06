package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeChecker struct {
	jtiRevoked, userRevoked, loaded bool
	jtiErr, userErr, loadedErr      error
	gotIssuedAt                     int64
}

func (f *fakeChecker) IsRevoked(context.Context, string) (bool, error) { return f.jtiRevoked, f.jtiErr }
func (f *fakeChecker) IsUserRevoked(_ context.Context, _ string, iat int64) (bool, error) {
	f.gotIssuedAt = iat
	return f.userRevoked, f.userErr
}
func (f *fakeChecker) Loaded(context.Context) (bool, error) { return f.loaded, f.loadedErr }

func runCheck(c RevocationChecker, claims *UserClaims) (code int, reached bool) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { reached = true; w.WriteHeader(http.StatusOK) })
	req := httptest.NewRequest(http.MethodGet, "/v1/x", nil)
	if claims != nil {
		req = req.WithContext(context.WithValue(req.Context(), CtxKeyUser, claims))
	}
	rec := httptest.NewRecorder()
	RevocationCheck(c)(next).ServeHTTP(rec, req)
	return rec.Code, reached
}

func TestRevocationCheck(t *testing.T) {
	claims := &UserClaims{UserID: "u1", JTI: "j1", IssuedAt: 1700000000}
	boom := errors.New("redis down")
	cases := []struct {
		name   string
		c      *fakeChecker
		claims *UserClaims
		want   int
	}{
		{"clean token passes", &fakeChecker{loaded: true}, claims, http.StatusOK},
		{"revoked JTI", &fakeChecker{jtiRevoked: true, loaded: true}, claims, http.StatusUnauthorized},
		{"user cutoff covers the token", &fakeChecker{userRevoked: true, loaded: true}, claims, http.StatusUnauthorized},
		{"JTI lookup fails: fail closed", &fakeChecker{jtiErr: boom, loaded: true}, claims, http.StatusServiceUnavailable},
		{"user lookup fails: fail closed", &fakeChecker{userErr: boom, loaded: true}, claims, http.StatusServiceUnavailable},
		{"marker missing after a Redis restart: fail closed", &fakeChecker{loaded: false}, claims, http.StatusServiceUnavailable},
		{"marker lookup fails: fail closed", &fakeChecker{loadedErr: boom}, claims, http.StatusServiceUnavailable},
		{"no claims: refused", &fakeChecker{loaded: true}, nil, http.StatusUnauthorized},
		{"token without JTI still checked against the user cutoff", &fakeChecker{userRevoked: true, loaded: true}, &UserClaims{UserID: "u1", IssuedAt: 1}, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, reached := runCheck(tc.c, tc.claims)
			if code != tc.want {
				t.Fatalf("status %d, want %d", code, tc.want)
			}
			if reached != (tc.want == http.StatusOK) {
				t.Fatalf("handler reached = %v with status %d", reached, code)
			}
		})
	}
}

func TestRevocationCheckPassesTheTokensIssueTime(t *testing.T) {
	f := &fakeChecker{loaded: true}
	runCheck(f, &UserClaims{UserID: "u1", IssuedAt: 1712345678})
	if f.gotIssuedAt != 1712345678 {
		t.Fatalf("IsUserRevoked got iat %d, want the token's", f.gotIssuedAt)
	}
}

func TestRevocationCheckNilCheckerPassesThrough(t *testing.T) {
	code, reached := runCheck(nil, &UserClaims{UserID: "u1"})
	if code != http.StatusOK || !reached {
		t.Fatalf("nil checker: status %d reached %v", code, reached)
	}
}
