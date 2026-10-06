// Package oidcidp is an in-process OIDC identity provider for tests. It
// serves discovery, JWKS and a token endpoint over TLS, and its token
// endpoint enforces what a real confidential-client IdP enforces: the
// registered client_id and client_secret, a one-time code, and the PKCE
// verifier. Every client secret it is sent is recorded, so a test can prove
// which secret auth-service actually used.
//
// It is test support only. Nothing outside tests imports it.
package oidcidp

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// IdP is one identity provider with one registered client.
type IdP struct {
	ClientID     string
	ClientSecret string

	// Claims, when set, edits the ID token claims just before signing, so a
	// test can send what a real IdP never would (no nonce, a wrong nonce,
	// email_verified false). By default the token echoes the authorization
	// request's nonce and asserts email_verified true.
	Claims func(c map[string]any)

	// SignWithForeignKey signs ID tokens with a key the JWKS does not
	// publish, as a token forged or minted elsewhere would be.
	SignWithForeignKey bool

	srv *httptest.Server
	key *rsa.PrivateKey

	mu       sync.Mutex
	codes    map[string]grant
	received []string // client secrets presented to /token, in order
}

type grant struct {
	challenge string
	email     string
	audience  string
	nonce     string
}

// New starts an IdP. Close it when done.
func New(clientID, clientSecret string) (*IdP, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	idp := &IdP{ClientID: clientID, ClientSecret: clientSecret, key: key, codes: map[string]grant{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", idp.discovery)
	mux.HandleFunc("/jwks", idp.jwks)
	mux.HandleFunc("/token", idp.token)
	idp.srv = httptest.NewTLSServer(mux)
	return idp, nil
}

// Issuer is the https URL a provider config stores as issuer.
func (i *IdP) Issuer() string { return i.srv.URL }

// Context returns ctx carrying an HTTP client that trusts this IdP's TLS
// certificate; go-oidc and oauth2 both use it.
func (i *IdP) Context(ctx context.Context) context.Context {
	return oidc.ClientContext(ctx, i.srv.Client())
}

func (i *IdP) Close() { i.srv.Close() }

// Authorize plays the user signing in: it takes the redirect URL
// auth-service built, checks it names this IdP's client, and returns a code
// for email bound to the URL's PKCE challenge.
func (i *IdP) Authorize(authURL, email string) (code, state string, err error) {
	u, err := url.Parse(authURL)
	if err != nil {
		return "", "", err
	}
	q := u.Query()
	if q.Get("client_id") != i.ClientID {
		return "", "", fmt.Errorf("authorize: client_id %q is not registered", q.Get("client_id"))
	}
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		return "", "", fmt.Errorf("authorize: no S256 PKCE challenge")
	}
	code = randString()
	i.mu.Lock()
	i.codes[code] = grant{challenge: q.Get("code_challenge"), email: email, audience: i.ClientID, nonce: q.Get("nonce")}
	i.mu.Unlock()
	return code, q.Get("state"), nil
}

// ReceivedSecrets returns every client secret /token was sent.
func (i *IdP) ReceivedSecrets() []string {
	i.mu.Lock()
	defer i.mu.Unlock()
	return append([]string(nil), i.received...)
}

func (i *IdP) discovery(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                i.srv.URL,
		"authorization_endpoint":                i.srv.URL + "/authorize",
		"token_endpoint":                        i.srv.URL + "/token",
		"jwks_uri":                              i.srv.URL + "/jwks",
		"response_types_supported":              []string{"code"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post"},
	})
}

func (i *IdP) jwks(w http.ResponseWriter, _ *http.Request) {
	pub := i.key.PublicKey
	writeJSON(w, http.StatusOK, map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "k1",
		"n": b64(pub.N.Bytes()), "e": b64(big.NewInt(int64(pub.E)).Bytes()),
	}}})
}

func (i *IdP) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return
	}
	id, secret, basic := r.BasicAuth()
	if basic {
		// RFC 6749 2.3.1: basic credentials are form-urlencoded first.
		id, _ = url.QueryUnescape(id)
		secret, _ = url.QueryUnescape(secret)
	} else {
		id, secret = r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
	}
	i.mu.Lock()
	i.received = append(i.received, secret)
	g, ok := i.codes[r.PostForm.Get("code")]
	if id == i.ClientID && secret == i.ClientSecret {
		delete(i.codes, r.PostForm.Get("code")) // one use, only once the client is authenticated
	}
	i.mu.Unlock()

	if id != i.ClientID || secret != i.ClientSecret {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}
	sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
	if !ok || r.PostForm.Get("grant_type") != "authorization_code" || b64(sum[:]) != g.challenge {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	now := time.Now()
	claims := map[string]any{
		"iss": i.srv.URL, "sub": "sub-" + g.email, "aud": g.audience, "email": g.email, "name": "OIDC Test User",
		"email_verified": true, "iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(),
	}
	if g.nonce != "" {
		claims["nonce"] = g.nonce
	}
	if i.Claims != nil {
		i.Claims(claims)
	}
	idToken, err := i.sign(claims)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server_error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": randString(), "token_type": "Bearer", "expires_in": 300, "id_token": idToken,
	})
}

func (i *IdP) sign(claims map[string]any) (string, error) {
	h, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": "k1"})
	c, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	input := b64(h) + "." + b64(c)
	sum := sha256.Sum256([]byte(input))
	key := i.key
	if i.SignWithForeignKey {
		if key, err = rsa.GenerateKey(rand.Reader, 2048); err != nil {
			return "", err
		}
	}
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return input + "." + b64(sig), nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func randString() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return b64(b)
}
