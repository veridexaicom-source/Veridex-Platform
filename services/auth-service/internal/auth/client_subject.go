package auth

import "net"

// ClientSubject is the key for per-source limits (rate limits, the login
// lockout's per-source tier). IPv6 clients are grouped by /64: an ordinary
// allocation gives one customer at least a /64, so a per-address key would
// hand them ~1.8e19 fresh allowances.
func ClientSubject(remoteAddr string) string {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return host
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}
