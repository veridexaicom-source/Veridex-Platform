package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
)

func TestInvalidTokenResponsesDoNotLeakWhy(t *testing.T) {
	key, set := signingKeyPair(t)
	otherKey, _ := signingKeyPair(t)
	mgr := auth.NewJWKSManager("http://unused")
	mgr.SetKeySetForTesting(set)
	jwtSvc := auth.NewJWTService(mgr, "aud", "iss")

	tokens := map[string]string{
		"expired":               mint(t, key, "u", "j1", time.Now().Add(-time.Minute)),
		"signed by unknown key": mint(t, otherKey, "u", "j2", time.Now().Add(time.Minute)),
		"garbage":               "abc.def.ghi",
	}

	fa := NewForwardAuthHandler(jwtSvc, nil, nil, &noopRevocationChecker{})
	protected := middleware.JWTValidation(jwtSvc)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Every kind of bad token must get a byte-identical 401, so nothing in
	// the response distinguishes "expired" from "forged" from "garbage".
	bodies := map[string]map[string]string{"forward-auth": {}, "jwt-middleware": {}}
	for name, tok := range tokens {
		req := httptest.NewRequest(http.MethodGet, "/v1/auth/forward", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		fa.Handle(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("forward-auth/%s: %d", name, rec.Code)
		}
		bodies["forward-auth"][name] = rec.Body.String()

		req = httptest.NewRequest(http.MethodGet, "/v1/user/info", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec = httptest.NewRecorder()
		protected.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("jwt-middleware/%s: %d", name, rec.Code)
		}
		bodies["jwt-middleware"][name] = rec.Body.String()
	}
	for path, byCause := range bodies {
		var first string
		for cause, body := range byCause {
			if first == "" {
				first = body
				continue
			}
			if body != first {
				t.Errorf("%s: response for %q differs from other causes:\n%s\nvs\n%s", path, cause, body, first)
			}
		}
	}
}
