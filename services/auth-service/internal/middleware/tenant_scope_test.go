package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type scopeKey struct{}

// recordTenant stands in for store.WithTenant.
func recordTenant(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, scopeKey{}, id)
}

func runTenantScope(t *testing.T, ctx context.Context) (uuid.UUID, bool) {
	t.Helper()
	var got uuid.UUID
	var scoped bool
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got, scoped = r.Context().Value(scopeKey{}).(uuid.UUID)
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	TenantScope(recordTenant)(next).ServeHTTP(httptest.NewRecorder(), req)
	return got, scoped
}

func TestTenantScope(t *testing.T) {
	jwtTenant, scimTenant := uuid.New(), uuid.New()
	withClaims := func(tenantID string) context.Context {
		return context.WithValue(context.Background(), CtxKeyUser, &UserClaims{TenantID: tenantID})
	}
	for _, tc := range []struct {
		name   string
		ctx    context.Context
		want   uuid.UUID
		scoped bool
	}{
		{"JWT tenant claim", withClaims(jwtTenant.String()), jwtTenant, true},
		{"System tenant claim is a real tenant", withClaims(uuid.Nil.String()), uuid.Nil, true},
		{"SCIM tenant", context.WithValue(context.Background(), CtxKeySCIMTenant, scimTenant), scimTenant, true},
		{"SCIM tenant wins over claims", context.WithValue(withClaims(jwtTenant.String()), CtxKeySCIMTenant, scimTenant), scimTenant, true},
		{"no claims: unscoped", context.Background(), uuid.Nil, false},
		{"empty tenant claim: unscoped", withClaims(""), uuid.Nil, false},
		{"unparseable tenant claim: unscoped", withClaims("not-a-uuid"), uuid.Nil, false},
	} {
		got, scoped := runTenantScope(t, tc.ctx)
		if scoped != tc.scoped || got != tc.want {
			t.Errorf("%s: scoped=%v tenant=%v, want scoped=%v tenant=%v", tc.name, scoped, got, tc.scoped, tc.want)
		}
	}
}
