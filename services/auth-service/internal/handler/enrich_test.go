package handler

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
)

type fakeRevocation struct{ jti, user string }

func (f fakeRevocation) IsRevoked(_ context.Context, jti string) (bool, error) {
	return jti == f.jti, nil
}
func (f fakeRevocation) IsUserRevoked(_ context.Context, userID string, _ int64) (bool, error) {
	return userID == f.user, nil
}

func (f fakeRevocation) Loaded(context.Context) (bool, error) { return true, nil }

func signingKeyPair(t *testing.T) (jwk.Key, jwk.Set) {
	t.Helper()
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	priv, _ := jwk.FromRaw(raw)
	priv.Set(jwk.AlgorithmKey, jwa.RS256)
	jwk.AssignKeyID(priv)
	set, err := auth.BuildPublicKeySet(priv, "", "")
	if err != nil {
		t.Fatal(err)
	}
	return priv, set
}

func mint(t *testing.T, key jwk.Key, sub, jti string, exp time.Time) string {
	t.Helper()
	tok, _ := jwt.NewBuilder().Subject(sub).Issuer("iss").Audience([]string{"aud"}).
		JwtID(jti).IssuedAt(time.Now().Add(-time.Minute)).Expiration(exp).
		Claim("tenant_id", "00000000-0000-0000-0000-000000000001").Build()
	b, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256, key))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func enrich(h *TokenHandler, token string) (int, map[string]any) {
	rec := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{"token": token})
	h.Enrich(rec, httptest.NewRequest(http.MethodPost, "/v1/token/enrich", strings.NewReader(string(body))))
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// The source platform returned {"valid": true} for any string. Every one
// of these must now come back invalid.
func TestEnrich_RejectsWhatItUsedToVouchFor(t *testing.T) {
	key, set := signingKeyPair(t)
	otherKey, _ := signingKeyPair(t)
	mgr := auth.NewJWKSManager("http://unused")
	mgr.SetKeySetForTesting(set)
	h := NewTokenHandler(nil).WithIntrospection(auth.NewJWTService(mgr, "aud", "iss"),
		fakeRevocation{jti: "revoked-jti", user: "revoked-user"})

	good := mint(t, key, "user-1", "jti-1", time.Now().Add(time.Minute))
	status, out := enrich(h, good)
	if status != http.StatusOK || out["valid"] != true || out["sub"] != "user-1" {
		t.Fatalf("genuine token: %d %v", status, out)
	}
	if _, echoed := out["token"]; echoed {
		t.Fatal("response echoes the token back")
	}

	forgeries := map[string]string{
		"arbitrary string":      "not-a-jwt",
		"alg none":              "eyJhbGciOiJub25lIn0.eyJzdWIiOiJ4In0.",
		"signed by unknown key": mint(t, otherKey, "user-1", "jti-2", time.Now().Add(time.Minute)),
		"expired":               mint(t, key, "user-1", "jti-3", time.Now().Add(-time.Minute)),
		"revoked jti":           mint(t, key, "user-1", "revoked-jti", time.Now().Add(time.Minute)),
		"user revoked (logout)": mint(t, key, "revoked-user", "jti-4", time.Now().Add(time.Minute)),
		"tampered payload":      good[:strings.LastIndex(good, ".")-2] + "xx" + good[strings.LastIndex(good, "."):],
	}
	for name, tok := range forgeries {
		status, out := enrich(h, tok)
		if status != http.StatusOK || out["valid"] != false || out["sub"] != nil {
			t.Errorf("%s: %d %v, want 200 {valid:false} with no claims", name, status, out)
		}
	}
}

// Without a validator wired it must refuse, never fall back to "valid".
func TestEnrich_UnconfiguredRefuses(t *testing.T) {
	status, out := enrich(NewTokenHandler(nil), "anything")
	if status != http.StatusServiceUnavailable || out["valid"] == true {
		t.Fatalf("unconfigured: %d %v, want 503", status, out)
	}
}
