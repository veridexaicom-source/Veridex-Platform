package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type failingResolver struct{ err error }

func (f failingResolver) ResolveTenant(context.Context, string) (uuid.UUID, error) {
	return uuid.Nil, f.err
}

// A database failure during SCIM token lookup must not reach the caller.
func TestSCIMAuth_DoesNotLeakResolverError(t *testing.T) {
	h := SCIMAuth(failingResolver{errors.New(`resolve scim token: pq: relation "scim_tokens" does not exist`)})(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	req := httptest.NewRequest(http.MethodGet, "/scim/v2/Users/x", nil)
	req.Header.Set("Authorization", "Bearer scim_whatever")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
	for _, leak := range []string{"scim_tokens", "relation", "pq:", "resolve"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Fatalf("response leaks %q: %s", leak, rec.Body)
		}
	}
}
