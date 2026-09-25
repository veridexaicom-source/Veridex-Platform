package middleware

import (
	"net"
	"net/http"
	"strings"
)

// ClientIP replaces chi's RealIP. RealIP believes True-Client-IP,
// X-Real-IP and X-Forwarded-For from any sender, so a client could pick a
// new "IP" per request, walk straight past every per-IP rate limit, and
// write whatever address it liked into sessions and audit rows.
//
// Here forwarding headers count only when the direct peer is a trusted
// proxy (Traefik). X-Forwarded-For is read right to left, skipping trusted
// proxies; the first address that is not a trusted proxy is the client.
// Entries further left were supplied by the client and are ignored.
// True-Client-IP and X-Real-IP are never used. With no trusted proxies
// configured, the TCP peer is the client.
func ClientIP(trusted []*net.IPNet) func(http.Handler) http.Handler {
	isTrusted := func(ip net.IP) bool {
		for _, n := range trusted {
			if n.Contains(ip) {
				return true
			}
		}
		return false
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peer := r.RemoteAddr
			if host, _, err := net.SplitHostPort(peer); err == nil {
				peer = host
			}
			client := peer

			if peerIP := net.ParseIP(peer); peerIP != nil && isTrusted(peerIP) {
				hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
				for i := len(hops) - 1; i >= 0; i-- {
					ip := net.ParseIP(strings.TrimSpace(hops[i]))
					if ip == nil {
						// A malformed hop means the chain cannot be trusted
						// past this point.
						break
					}
					client = ip.String()
					if !isTrusted(ip) {
						break
					}
				}
			}

			r.RemoteAddr = client
			next.ServeHTTP(w, r)
		})
	}
}
