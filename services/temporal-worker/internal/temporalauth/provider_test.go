package temporalauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"go.temporal.io/api/serviceerror"
)

const saToken = "projected-sa-SECRET"

// authService plays auth-service: it answers with reply(n) for the n-th call
// (1-based) and records the bearer each call carried.
type authService struct {
	srv     *httptest.Server
	calls   atomic.Int32
	mu      sync.Mutex
	bearers []string
	reply   func(n int32, w http.ResponseWriter)
}

func newAuthService(t *testing.T) *authService {
	t.Helper()
	a := &authService{reply: func(n int32, w http.ResponseWriter) {
		fmt.Fprintf(w, `{"access_token":"temporal-SECRET-%d","token_type":"Bearer","expires_in":300}`, n)
	}}
	a.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := a.calls.Add(1)
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		a.mu.Lock()
		a.bearers = append(a.bearers, r.Header.Get("Authorization"))
		reply := a.reply
		a.mu.Unlock()
		reply(n, w)
	}))
	t.Cleanup(a.srv.Close)
	return a
}

func (a *authService) setReply(f func(int32, http.ResponseWriter)) {
	a.mu.Lock()
	a.reply = f
	a.mu.Unlock()
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newProvider(t *testing.T, a *authService) (*Provider, *clock, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte(saToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := New(Config{URL: a.srv.URL + "/v1/workload/temporal-token", TokenFile: file}, prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	c := &clock{t: time.Unix(1_800_000_000, 0)}
	p.now = c.now
	return p, c, file
}

func header(t *testing.T, p *Provider) (string, error) {
	t.Helper()
	h, err := p.GetHeaders(context.Background())
	p.settle() // let a background refresh it started finish
	if err != nil {
		return "", err
	}
	if len(h) != 1 {
		t.Fatalf("headers %v, want only authorization", h)
	}
	return h["authorization"], nil
}

func TestExchangesTheProjectedTokenAndCaches(t *testing.T) {
	a := newAuthService(t)
	p, c, _ := newProvider(t, a)
	for i := 0; i < 3; i++ {
		got, err := header(t, p)
		if err != nil || got != "Bearer temporal-SECRET-1" {
			t.Fatalf("header %q, err %v", got, err)
		}
		c.advance(time.Minute)
	}
	if a.calls.Load() != 1 || a.bearers[0] != "Bearer "+saToken {
		t.Errorf("calls %d, bearers %v", a.calls.Load(), a.bearers)
	}
	if v := testutil.ToFloat64(p.expiresG); v != float64(time.Unix(1_800_000_000, 0).Add(5*time.Minute).Unix()) {
		t.Errorf("expiry gauge %v", v)
	}
}

// Refresh starts at half the lifetime, and the kubelet's rotated projected
// token is the one presented.
func TestRefreshesAtHalfLifeWithTheRotatedProjectedToken(t *testing.T) {
	a := newAuthService(t)
	p, c, file := newProvider(t, a)
	if _, err := header(t, p); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("rotated-sa"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.advance(149 * time.Second)
	if got, _ := header(t, p); got != "Bearer temporal-SECRET-1" || a.calls.Load() != 1 {
		t.Fatalf("refreshed too early: %q after %d calls", got, a.calls.Load())
	}
	c.advance(time.Second)
	// Due: the current token is returned at once and the refresh runs in the
	// background; the next call carries the new token.
	if got, _ := header(t, p); got != "Bearer temporal-SECRET-1" {
		t.Fatalf("a due refresh delayed or replaced the current token: %q", got)
	}
	if got, _ := header(t, p); got != "Bearer temporal-SECRET-2" {
		t.Fatalf("not refreshed at half life: %q", got)
	}
	if a.bearers[1] != "Bearer rotated-sa" {
		t.Errorf("presented %q, want the rotated projected token", a.bearers[1])
	}
}

// TM-11: an auth-service outage shorter than the remaining lifetime costs
// nothing; retries are spaced; once the token expires, calls fail with
// Unavailable (retried by the SDK), never go out without a token.
func TestOutageKeepsTheCurrentTokenThenFailsClosed(t *testing.T) {
	a := newAuthService(t)
	p, c, _ := newProvider(t, a)
	if _, err := header(t, p); err != nil {
		t.Fatal(err)
	}
	a.setReply(func(_ int32, w http.ResponseWriter) {
		http.Error(w, `{"title":"workload-identity-unavailable"}`, http.StatusServiceUnavailable)
	})
	c.advance(150 * time.Second)
	for i := 0; i < 10; i++ {
		if got, err := header(t, p); err != nil || got != "Bearer temporal-SECRET-1" {
			t.Fatalf("lost the still-valid token during the outage: %q %v", got, err)
		}
	}
	if a.calls.Load() != 2 {
		t.Errorf("%d calls to auth-service, want 2 (retries spaced by %s)", a.calls.Load(), retryAfter)
	}
	c.advance(retryAfter)
	_, _ = header(t, p)
	if a.calls.Load() != 3 {
		t.Errorf("no retry after %s", retryAfter)
	}
	if testutil.ToFloat64(p.failures) != 2 {
		t.Errorf("failures counted %v, want 2", testutil.ToFloat64(p.failures))
	}
	c.advance(5 * time.Minute)
	_, err := header(t, p)
	var unavailable *serviceerror.Unavailable
	if !errors.As(err, &unavailable) {
		t.Fatalf("expired token during outage: err %v, want Unavailable", err)
	}
	// Inside the retry wait, with the token expired: still refused, and
	// auth-service is not called again.
	before := a.calls.Load()
	c.advance(time.Second)
	if h, err := p.GetHeaders(context.Background()); !errors.As(err, &unavailable) || h != nil {
		t.Fatalf("during the retry wait an expired token gave headers %v, err %v", h, err)
	}
	if a.calls.Load() != before {
		t.Error("auth-service called inside the retry wait")
	}
	// Recovery.
	a.setReply(func(n int32, w http.ResponseWriter) {
		fmt.Fprintf(w, `{"access_token":"temporal-SECRET-%d","token_type":"Bearer","expires_in":300}`, n)
	})
	c.advance(retryAfter)
	if got, err := header(t, p); err != nil || !strings.HasPrefix(got, "Bearer temporal-SECRET-") {
		t.Fatalf("not recovered: %q %v", got, err)
	}
}

func TestRefusesUnusableResponses(t *testing.T) {
	for name, body := range map[string]string{
		"401":               "",
		"not json":          "<html>",
		"empty token":       `{"access_token":"","token_type":"Bearer","expires_in":300}`,
		"not a bearer":      `{"access_token":"x","token_type":"MAC","expires_in":300}`,
		"header injection":  `{"access_token":"x\r\nX-Evil: 1","token_type":"Bearer","expires_in":300}`,
		"two tokens":        `{"access_token":"x y","token_type":"Bearer","expires_in":300}`,
		"no lifetime":       `{"access_token":"x","token_type":"Bearer"}`,
		"negative lifetime": `{"access_token":"x","token_type":"Bearer","expires_in":-5}`,
		"too short to use":  `{"access_token":"x","token_type":"Bearer","expires_in":20}`,
	} {
		t.Run(name, func(t *testing.T) {
			a := newAuthService(t)
			a.setReply(func(_ int32, w http.ResponseWriter) {
				if body == "" {
					http.Error(w, `{"title":"invalid-workload-token","detail":"projected-sa-SECRET"}`, http.StatusUnauthorized)
					return
				}
				fmt.Fprint(w, body)
			})
			p, _, _ := newProvider(t, a)
			_, err := header(t, p)
			var unavailable *serviceerror.Unavailable
			if !errors.As(err, &unavailable) {
				t.Fatalf("accepted: err %v", err)
			}
			if strings.Contains(err.Error(), "SECRET") {
				t.Errorf("error carries a token: %v", err)
			}
		})
	}
}

// Only a 200 is a token, whatever the body says.
func TestNon200IsNeverAToken(t *testing.T) {
	for _, code := range []int{201, 203, 302, 500} {
		a := newAuthService(t)
		a.setReply(func(_ int32, w http.ResponseWriter) {
			w.WriteHeader(code)
			fmt.Fprint(w, `{"access_token":"x","token_type":"Bearer","expires_in":300}`)
		})
		p, _, _ := newProvider(t, a)
		if h, err := p.GetHeaders(context.Background()); err == nil {
			t.Errorf("status %d gave headers %v", code, h)
		}
	}
}

func TestLifetimeIsCapped(t *testing.T) {
	a := newAuthService(t)
	a.setReply(func(_ int32, w http.ResponseWriter) {
		fmt.Fprint(w, `{"access_token":"x","token_type":"Bearer","expires_in":999999999}`)
	})
	p, c, _ := newProvider(t, a)
	start := c.now()
	if _, err := header(t, p); err != nil {
		t.Fatal(err)
	}
	if !p.expiry.Equal(start.Add(maxLifetime-expirySlack)) || !p.refreshAt.Equal(start.Add(maxLifetime/2)) {
		t.Errorf("expiry %s refreshAt %s: lifetime not capped at %s", p.expiry.Sub(start), p.refreshAt.Sub(start), maxLifetime)
	}
}

func TestMissingProjectedTokenFailsClosed(t *testing.T) {
	a := newAuthService(t)
	p, _, file := newProvider(t, a)
	if err := os.WriteFile(file, []byte("  \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := header(t, p); err == nil || a.calls.Load() != 0 {
		t.Fatalf("err %v, calls %d: an empty projected token must not be sent", err, a.calls.Load())
	}
	_ = os.Remove(file)
	p.nextTry = time.Time{}
	if _, err := header(t, p); err == nil || a.calls.Load() != 0 {
		t.Fatalf("err %v, calls %d with no projected token", err, a.calls.Load())
	}
}

// A call whose context is cancelled gives up, but the exchange it started
// completes for everyone else.
func TestCancelledCallDoesNotAbortTheExchange(t *testing.T) {
	a := newAuthService(t)
	release := make(chan struct{})
	a.setReply(func(n int32, w http.ResponseWriter) {
		<-release
		fmt.Fprintf(w, `{"access_token":"temporal-SECRET-%d","token_type":"Bearer","expires_in":300}`, n)
	})
	p, _, _ := newProvider(t, a)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := p.GetHeaders(ctx); err == nil {
		t.Fatal("a cancelled call got headers before any token existed")
	}
	close(release)
	if got, err := header(t, p); err != nil || got != "Bearer temporal-SECRET-1" || a.calls.Load() != 1 {
		t.Fatalf("exchange aborted by the cancelled call: %q %v, %d calls", got, err, a.calls.Load())
	}
}

// TM-11: a hung auth-service never delays a call while the token is valid.
func TestHungAuthServiceDoesNotDelayCalls(t *testing.T) {
	a := newAuthService(t)
	p, c, _ := newProvider(t, a)
	if _, err := header(t, p); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	defer close(release)
	a.setReply(func(_ int32, w http.ResponseWriter) { <-release })
	c.advance(200 * time.Second) // due for refresh, still valid
	start := time.Now()
	for i := 0; i < 20; i++ {
		if _, err := p.GetHeaders(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("20 calls took %s while auth-service hung", d)
	}
	// The background request reaches the server asynchronously.
	for deadline := time.Now().Add(2 * time.Second); a.calls.Load() < 2 && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	for i := 0; i < 20; i++ {
		_, _ = p.GetHeaders(context.Background())
	}
	if a.calls.Load() != 2 {
		t.Errorf("%d exchanges, want 2 (one in flight, not one per call)", a.calls.Load())
	}
}

// With no token, concurrent calls share one exchange.
func TestConcurrentCallsShareOneExchange(t *testing.T) {
	a := newAuthService(t)
	a.setReply(func(n int32, w http.ResponseWriter) {
		time.Sleep(50 * time.Millisecond)
		fmt.Fprintf(w, `{"access_token":"temporal-SECRET-%d","token_type":"Bearer","expires_in":300}`, n)
	})
	p, _, _ := newProvider(t, a)
	var wg sync.WaitGroup
	var bad atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if h, err := p.GetHeaders(context.Background()); err != nil || h["authorization"] != "Bearer temporal-SECRET-1" {
				bad.Add(1)
			}
		}()
	}
	wg.Wait()
	if a.calls.Load() != 1 || bad.Load() != 0 {
		t.Errorf("%d exchanges for 20 concurrent calls, %d without the token", a.calls.Load(), bad.Load())
	}
}

// The projected token goes to the configured URL only: a redirect is not
// followed.
func TestRedirectIsNotFollowed(t *testing.T) {
	var elsewhere atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		elsewhere.Add(1)
		fmt.Fprint(w, `{"access_token":"x","token_type":"Bearer","expires_in":300}`)
	}))
	defer other.Close()
	a := newAuthService(t)
	a.setReply(func(_ int32, w http.ResponseWriter) {
		w.Header().Set("Location", other.URL)
		w.WriteHeader(http.StatusTemporaryRedirect)
	})
	p, _, _ := newProvider(t, a)
	if _, err := header(t, p); err == nil || elsewhere.Load() != 0 {
		t.Fatalf("redirect followed: err %v, %d calls elsewhere", err, elsewhere.Load())
	}
}

func TestConfigIsRequired(t *testing.T) {
	for _, c := range []Config{{}, {URL: "http://x.svc"}, {TokenFile: "/t"}} {
		if _, err := New(c, prometheus.NewRegistry()); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
}
