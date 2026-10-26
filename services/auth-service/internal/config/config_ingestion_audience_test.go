package config

import (
	"strings"
	"testing"
)

// AUTH-D98 build review S3: "ingestion" is the audience only the token
// exchange mints. If AUDIENCE, TEMPORAL_TOKEN_AUDIENCE or
// WORKLOAD_IDENTITY_AUDIENCE were set to it, ValidateToken (or the Temporal
// or workload verifier) would accept ingestion tokens, so the service must
// refuse to start. Checked with the workload identity path both off and on,
// and with surrounding spaces.
//
// Mutation: delete the "reserved for the ingestion token exchange" loop in
// Load. Every case below then loads without error, with workload identity
// off and on (verified by mutation, 2026-10-26).
//
// Written by the independent gate-test implementer for plan AUTH-D98, not
// by the builder.
func TestLoad_RefusesIngestionAudience(t *testing.T) {
	for _, key := range []string{"AUDIENCE", "TEMPORAL_TOKEN_AUDIENCE", "WORKLOAD_IDENTITY_AUDIENCE"} {
		for _, val := range []string{"ingestion", " ingestion "} {
			for _, wi := range []bool{false, true} {
				name := key + "=" + val
				if wi {
					name += "/workload-identity-on"
				}
				t.Run(name, func(t *testing.T) {
					requiredEnv(t)
					if wi {
						t.Setenv("WORKLOAD_IDENTITY_JWKS_URL", "https://kubernetes.default.svc/openid/v1/jwks")
					}
					t.Setenv(key, val)
					_, err := Load()
					if err == nil {
						t.Fatalf("started with %s=%q", key, val)
					}
					if !strings.Contains(err.Error(), key) || !strings.Contains(err.Error(), "ingestion") {
						t.Fatalf("error %q does not name %s and the reserved ingestion audience", err, key)
					}
				})
			}
		}
	}
	// Positive control: the defaults and a lookalike value still load.
	t.Run("not ingestion", func(t *testing.T) {
		requiredEnv(t)
		t.Setenv("AUDIENCE", "ingestion-api")
		if _, err := Load(); err != nil {
			t.Fatalf("valid config refused: %v", err)
		}
	})
}
