package middleware

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func resolveClientIP(t *testing.T, trusted []string, peer string, headers map[string][]string) string {
	t.Helper()
	var nets []*net.IPNet
	for _, c := range trusted {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			t.Fatal(err)
		}
		nets = append(nets, n)
	}
	var got string
	h := ClientIP(nets)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = peer + ":51234"
	for k, vs := range headers {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	h.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

const traefikPod = "10.44.3.17"

var podCIDR = []string{"10.44.0.0/16"}

func TestClientIP(t *testing.T) {
	cases := []struct {
		name    string
		trusted []string
		peer    string
		headers map[string][]string
		want    string
	}{
		{
			name: "direct client, no headers",
			peer: "198.51.100.4", want: "198.51.100.4",
		},
		{
			// The bypass chi's RealIP allowed: a fresh value per request
			// resets every per-IP limit.
			name:    "True-Client-IP is never believed",
			trusted: podCIDR, peer: traefikPod,
			headers: map[string][]string{"True-Client-Ip": {"1.2.3.4"}, "X-Forwarded-For": {"198.51.100.4"}},
			want:    "198.51.100.4",
		},
		{
			name:    "X-Real-IP is never believed",
			trusted: podCIDR, peer: traefikPod,
			headers: map[string][]string{"X-Real-Ip": {"1.2.3.4"}},
			want:    traefikPod,
		},
		{
			name:    "headers from an untrusted peer are ignored",
			trusted: podCIDR, peer: "198.51.100.4",
			headers: map[string][]string{"X-Forwarded-For": {"1.2.3.4"}, "True-Client-Ip": {"5.6.7.8"}},
			want:    "198.51.100.4",
		},
		{
			name: "no trusted proxies configured: headers ignored",
			peer: traefikPod, headers: map[string][]string{"X-Forwarded-For": {"1.2.3.4"}},
			want: traefikPod,
		},
		{
			name:    "via Traefik: the address Traefik appended wins",
			trusted: podCIDR, peer: traefikPod,
			headers: map[string][]string{"X-Forwarded-For": {"198.51.100.4"}},
			want:    "198.51.100.4",
		},
		{
			// Client sends its own X-Forwarded-For; Traefik appends the real
			// address on the right. Left entries are attacker-chosen.
			name:    "client-prepended hops are ignored",
			trusted: podCIDR, peer: traefikPod,
			headers: map[string][]string{"X-Forwarded-For": {"1.1.1.1, 2.2.2.2, 198.51.100.4"}},
			want:    "198.51.100.4",
		},
		{
			name:    "split across multiple header lines",
			trusted: podCIDR, peer: traefikPod,
			headers: map[string][]string{"X-Forwarded-For": {"1.1.1.1", "198.51.100.4"}},
			want:    "198.51.100.4",
		},
		{
			name:    "chained trusted proxies are skipped",
			trusted: podCIDR, peer: traefikPod,
			headers: map[string][]string{"X-Forwarded-For": {"198.51.100.4, 10.44.9.9"}},
			want:    "198.51.100.4",
		},
		{
			name:    "malformed hop stops the walk",
			trusted: podCIDR, peer: traefikPod,
			headers: map[string][]string{"X-Forwarded-For": {"1.1.1.1, not-an-ip"}},
			want:    traefikPod,
		},
		{
			name:    "IPv6 client",
			trusted: podCIDR, peer: traefikPod,
			headers: map[string][]string{"X-Forwarded-For": {"2001:db8::1"}},
			want:    "2001:db8::1",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resolveClientIP(t, c.trusted, c.peer, c.headers); got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}
