package config

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestParseCIDRs(t *testing.T) {
	nets, err := ParseCIDRs(" 10.44.0.0/16 , fd00::/8,")
	if err != nil || len(nets) != 2 {
		t.Fatalf("got %v, %v", nets, err)
	}
	if nets, err := ParseCIDRs(""); err != nil || len(nets) != 0 {
		t.Fatalf("empty: got %v, %v", nets, err)
	}
	// A typo must stop the service, not silently trust fewer (or more)
	// networks than intended.
	for _, bad := range []string{"10.44.0.0", "10.44.0.0/33", "10.44.0.0/16,oops"} {
		if _, err := ParseCIDRs(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// requiredEnv is the minimum environment Load needs; tests override keys.
func requiredEnv(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{
		"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://x",
		"AUDIENCE": "a", "ISSUER": "i", "AUDIT_HMAC_KEY": "k", "JWT_PRIVATE_KEY_PEM": "p",
		"SMTP_FROM_ADDRESS": "f@x", "SMTP_FROM_NAME": "n", "PASSWORD_RESET_BASE_URL": "https://x",
		"MFA_ENCRYPTION_KEY_HEX": "00", "MFA_ISSUER": "m", "WEBAUTHN_RPID": "x",
		"WEBAUTHN_RP_DISPLAY_NAME": "x", "WEBAUTHN_RP_ORIGIN": "https://x",
		"INTERNAL_SERVICE_API_KEY": "k", "RAG_ORCHESTRATOR_URL": "http://x",
		"RAG_ORCHESTRATOR_API_KEY": "k", "PUBLIC_BASE_URL": "https://x",
	} {
		t.Setenv(k, v)
	}
}

func TestLoad_RejectsUnsafeValues(t *testing.T) {
	cases := map[string]struct{ key, val, wantErr string }{
		"zero attempts locks everyone": {"LOGIN_MAX_ATTEMPTS", "0", "LOGIN_MAX_ATTEMPTS"},
		"sub-second window":            {"LOGIN_ATTEMPT_WINDOW", "10ms", "LOGIN_ATTEMPT_WINDOW"},
		"bad proxy CIDR":               {"TRUSTED_PROXY_CIDRS", "10.44.0.0", "TRUSTED_PROXY_CIDRS"},
		"zero MFA attempts":            {"MFA_MAX_ATTEMPTS", "0", "MFA_MAX_ATTEMPTS"},
		"sub-second MFA window":        {"MFA_ATTEMPT_WINDOW", "1ms", "MFA_ATTEMPT_WINDOW"},
		"zero reset cap":               {"RESET_MAX_REQUESTS", "0", "RESET_MAX_REQUESTS"},
		"zero verify concurrency":      {"LOGIN_VERIFY_CONCURRENCY", "0", "LOGIN_VERIFY_CONCURRENCY"},
		"non-positive verify wait":     {"LOGIN_VERIFY_WAIT", "0s", "LOGIN_VERIFY_WAIT"},
		"zero reauth attempts":         {"REAUTH_MAX_ATTEMPTS", "0", "REAUTH_MAX_ATTEMPTS"},
		"account cap below per-source": {"LOGIN_ACCOUNT_MAX_ATTEMPTS", "5", "LOGIN_ACCOUNT_MAX_ATTEMPTS"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			requiredEnv(t)
			t.Setenv(c.key, c.val)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("got %v, want error mentioning %s", err, c.wantErr)
			}
		})
	}
}

// The old defaults pointed at another deployment's domain. Each of these
// must now be set explicitly or the service refuses to start. Blank counts
// as unset: envconfig alone accepts VAR="" for a required key, which for
// AUDIT_HMAC_KEY would mean a forgeable audit chain.
func TestLoad_DeploymentValuesHaveNoDefault(t *testing.T) {
	for _, key := range []string{
		"ISSUER", "PUBLIC_BASE_URL", "PASSWORD_RESET_BASE_URL", "SMTP_FROM_ADDRESS",
		"WEBAUTHN_RPID", "WEBAUTHN_RP_ORIGIN", "RAG_ORCHESTRATOR_URL",
		"AUDIT_HMAC_KEY", "JWT_PRIVATE_KEY_PEM", "INTERNAL_SERVICE_API_KEY",
	} {
		for _, blank := range []string{"", "   "} {
			t.Run(key+"="+strconv.Quote(blank), func(t *testing.T) {
				requiredEnv(t)
				t.Setenv(key, blank)
				if _, err := Load(); err == nil {
					t.Fatalf("started with %s=%q", key, blank)
				}
			})
		}
		t.Run(key+" absent", func(t *testing.T) {
			requiredEnv(t)
			os.Unsetenv(key)
			if _, err := Load(); err == nil {
				t.Fatalf("started with %s absent", key)
			}
		})
	}
}

func TestLoad_Defaults(t *testing.T) {
	requiredEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TokenTTL.Minutes() != 15 {
		t.Errorf("TOKEN_TTL default %v, want 15m", cfg.TokenTTL)
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("trusts proxies by default: %v", cfg.TrustedProxies)
	}
	if cfg.WorkloadIdentityEnabled() {
		t.Error("the Temporal token endpoint is on by default")
	}
}

// TA-2 D8: once enabled, the three audiences must be distinct and the JWKS
// must be fetched over TLS.
func TestLoad_WorkloadIdentityGuards(t *testing.T) {
	cases := map[string]map[string]string{
		"plain http jwks":                 {"WORKLOAD_IDENTITY_JWKS_URL": "http://10.2.1.10:6443/openid/v1/jwks"},
		"temporal audience blank":         {"TEMPORAL_TOKEN_AUDIENCE": " "},
		"temporal audience = AUDIENCE":    {"TEMPORAL_TOKEN_AUDIENCE": "a"},
		"temporal audience = SA audience": {"TEMPORAL_TOKEN_AUDIENCE": "veridex-auth"},
		"SA audience = AUDIENCE":          {"WORKLOAD_IDENTITY_AUDIENCE": "a"},
		"SA audience blank":               {"WORKLOAD_IDENTITY_AUDIENCE": ""},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			requiredEnv(t)
			t.Setenv("WORKLOAD_IDENTITY_JWKS_URL", "https://kubernetes.default.svc/openid/v1/jwks")
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil {
				t.Fatalf("started with %v", env)
			}
		})
	}
	t.Run("valid", func(t *testing.T) {
		requiredEnv(t)
		t.Setenv("WORKLOAD_IDENTITY_JWKS_URL", "https://kubernetes.default.svc/openid/v1/jwks")
		cfg, err := Load()
		if err != nil || !cfg.WorkloadIdentityEnabled() {
			t.Fatalf("valid config refused: %v", err)
		}
	})
}

// T1a plan D2: the Temporal client's names follow the worker scope, and a
// half-configured client stops the boot instead of failing the first call.
func TestLoad_TemporalClient(t *testing.T) {
	requiredEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TemporalHost != "" || cfg.TemporalNamespace != "veridex" || cfg.TemporalTaskQueue != "temporal-worker-lifecycle" {
		t.Errorf("defaults host %q namespace %q queue %q", cfg.TemporalHost, cfg.TemporalNamespace, cfg.TemporalTaskQueue)
	}
	host := map[string]string{"TEMPORAL_HOST": "temporal-frontend.veridex-messaging.svc:7233", "TEMPORAL_CA_FILE": "/etc/temporal-ca/ca.crt"}
	for name, env := range map[string]map[string]string{
		"no CA (plaintext)":               {"TEMPORAL_CA_FILE": " "},
		"blank namespace":                 {"TEMPORAL_NAMESPACE": " "},
		"blank task queue":                {"TEMPORAL_TASK_QUEUE": ""},
		"temporal audience = AUDIENCE":    {"TEMPORAL_TOKEN_AUDIENCE": "a"},
		"temporal audience = SA audience": {"TEMPORAL_TOKEN_AUDIENCE": "veridex-auth"},
		"temporal audience blank":         {"TEMPORAL_TOKEN_AUDIENCE": ""},
	} {
		t.Run(name, func(t *testing.T) {
			requiredEnv(t)
			for k, v := range host {
				t.Setenv(k, v)
			}
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil {
				t.Fatalf("started with %v", env)
			}
		})
	}
	t.Run("valid", func(t *testing.T) {
		requiredEnv(t)
		for k, v := range host {
			t.Setenv(k, v)
		}
		if _, err := Load(); err != nil {
			t.Fatalf("valid config refused: %v", err)
		}
	})
}
