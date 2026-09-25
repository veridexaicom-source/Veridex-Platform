package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Admin-chosen passwords get the same policy as self-chosen ones. The check
// runs before the service is touched, so a handler with no service is
// enough: reaching the service would panic.
func TestAdminCreateUser_RejectsWeakPassword(t *testing.T) {
	h := NewAdminUserHandler(nil, nil, nil, nil)
	for _, pw := range []string{"password", "12345678", "short1A"} {
		body := `{"tenant_id":"` + uuid.NewString() + `","email":"x@example.com","password":"` + pw + `"}`
		rec := httptest.NewRecorder()
		h.Create(rec, httptest.NewRequest(http.MethodPost, "/v1/admin/users", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "weak-password") {
			t.Errorf("%q: %d %s, want 400 weak-password", pw, rec.Code, rec.Body)
		}
	}
}
