package handler

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// mfaVerificationTotal covers every second-factor verification attempt
// during login (TOTP, recovery code, WebAuthn), labeled by method and
// outcome. Filtering on labels gives the same signals as separate
// mfa_login_success_total/mfa_login_failure_total/webauthn_login_total/
// totp_login_total/recovery_code_used_total counters would, without
// maintaining five near-duplicate metrics for one concept.
var mfaVerificationTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "auth_mfa_verification_total",
		Help: "Total MFA login verification attempts by method and result",
	},
	[]string{"method", "result"},
)

func recordMFAVerification(method string, success bool) {
	result := "failure"
	if success {
		result = "success"
	}
	mfaVerificationTotal.WithLabelValues(method, result).Inc()
}
