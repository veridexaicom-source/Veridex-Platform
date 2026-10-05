package config

import (
	"strings"
	"testing"
	"time"
)

func env(kv map[string]string) func(string) string { return func(k string) string { return kv[k] } }

func TestDefaultsRequireTLS(t *testing.T) {
	if _, err := Load(env(nil)); err == nil || !strings.Contains(err.Error(), "TEMPORAL_TLS_CA_FILE") {
		t.Fatalf("want refusal without CA, got %v", err)
	}
	cfg, err := Load(env(map[string]string{"TEMPORAL_TLS_CA_FILE": "/ca.crt"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address != DefaultAddress || cfg.Namespace != "veridex" || cfg.HeartbeatInterval != time.Minute ||
		cfg.StopTimeout != 30*time.Second || cfg.HTTPAddr != ":9090" {
		t.Errorf("defaults %+v", cfg)
	}
}

func TestAcceptsIntervalBounds(t *testing.T) {
	for _, v := range []string{"1s", "1h"} {
		if _, err := Load(env(map[string]string{"TEMPORAL_TLS_CA_FILE": "/ca", "HEARTBEAT_INTERVAL": v})); err != nil {
			t.Errorf("HEARTBEAT_INTERVAL=%s rejected: %v", v, err)
		}
	}
}

func TestRejectsInconsistentOrMalformedSettings(t *testing.T) {
	for name, kv := range map[string]map[string]string{
		// O21 condition 4: no setting, in any form, turns TLS off.
		"plaintext without CA":     {"TEMPORAL_ALLOW_PLAINTEXT": "true"},
		"plaintext with CA":        {"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_ALLOW_PLAINTEXT": "true"},
		"plaintext explicit false": {"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_ALLOW_PLAINTEXT": "false"},
		"plaintext 1":              {"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_ALLOW_PLAINTEXT": "1"},
		"server name without CA":   {"TEMPORAL_TLS_SERVER_NAME": "x"},
		"empty CA, plaintext":      {"TEMPORAL_TLS_CA_FILE": "", "TEMPORAL_ALLOW_PLAINTEXT": "TRUE"},
		"bad interval":             {"TEMPORAL_TLS_CA_FILE": "/ca", "HEARTBEAT_INTERVAL": "60"},
		"interval below 1s":        {"TEMPORAL_TLS_CA_FILE": "/ca", "HEARTBEAT_INTERVAL": "999ms"},
		"interval above 1h":        {"TEMPORAL_TLS_CA_FILE": "/ca", "HEARTBEAT_INTERVAL": "1h0m1s"},
		"zero interval":            {"TEMPORAL_TLS_CA_FILE": "/ca", "HEARTBEAT_INTERVAL": "0s"},
		"negative interval":        {"TEMPORAL_TLS_CA_FILE": "/ca", "HEARTBEAT_INTERVAL": "-1m"},
		"zero stop timeout":        {"TEMPORAL_TLS_CA_FILE": "/ca", "WORKER_STOP_TIMEOUT": "0s"},
		"negative stop timeout":    {"TEMPORAL_TLS_CA_FILE": "/ca", "WORKER_STOP_TIMEOUT": "-5s"},
		// TA-2 D9: the projected token never leaves the cluster unencrypted.
		"token url plain http off-cluster": {"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_AUTH_TOKEN_URL": "http://auth.example.com/v1/workload/temporal-token"},
		"token url svc lookalike":          {"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_AUTH_TOKEN_URL": "http://auth-service.veridex-auth.svc.evil.com/v1/workload/temporal-token"},
		"token url no scheme":              {"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_AUTH_TOKEN_URL": "auth-service.veridex-auth.svc:8080/v1/workload/temporal-token"},
		"token url with userinfo":          {"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_AUTH_TOKEN_URL": "https://u:p@auth.example.com/x"},
		"token url ftp":                    {"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_AUTH_TOKEN_URL": "ftp://auth-service.veridex-auth.svc/x"},
	} {
		if _, err := Load(env(kv)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestTokenProviderOffByDefault(t *testing.T) {
	cfg, err := Load(env(map[string]string{"TEMPORAL_TLS_CA_FILE": "/ca"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AuthTokenURL != "" {
		t.Errorf("token provider on by default: %q", cfg.AuthTokenURL)
	}
	for _, u := range []string{
		"http://auth-service.veridex-auth.svc:8080/v1/workload/temporal-token",
		"http://auth-service.veridex-auth.svc.cluster.local:8080/v1/workload/temporal-token",
		"https://auth.example.com/v1/workload/temporal-token",
	} {
		if _, err := Load(env(map[string]string{"TEMPORAL_TLS_CA_FILE": "/ca", "TEMPORAL_AUTH_TOKEN_URL": u})); err != nil {
			t.Errorf("%s refused: %v", u, err)
		}
	}
}

// T1a plan D4: the queue group. Liveness stays the default, so the existing
// Deployment is unchanged; lifecycle never runs without tokens or with a
// URL that would send the projected token off-cluster in the clear.
func TestQueueGroup(t *testing.T) {
	cfg, err := Load(env(map[string]string{"TEMPORAL_TLS_CA_FILE": "/ca"}))
	if err != nil || cfg.QueueGroup != GroupLiveness {
		t.Fatalf("default group %q, %v", cfg.QueueGroup, err)
	}
	lifecycle := map[string]string{
		"TEMPORAL_TLS_CA_FILE":    "/ca",
		"WORKER_QUEUE_GROUP":      "lifecycle",
		"TEMPORAL_AUTH_TOKEN_URL": "http://auth-service.veridex-auth.svc.cluster.local:8080/v1/workload/temporal-token",
		"AUTH_SERVICE_URL":        "http://auth-service.veridex-auth.svc.cluster.local:8080",
	}
	if cfg, err := Load(env(lifecycle)); err != nil || cfg.QueueGroup != GroupLifecycle || cfg.AuthServiceURL == "" {
		t.Fatalf("valid lifecycle config refused: %v", err)
	}
	for name, change := range map[string]map[string]string{
		"unknown group":          {"WORKER_QUEUE_GROUP": "everything"},
		"no Temporal token":      {"TEMPORAL_AUTH_TOKEN_URL": ""},
		"no auth-service URL":    {"AUTH_SERVICE_URL": ""},
		"plain http off-cluster": {"AUTH_SERVICE_URL": "http://auth.example.com"},
		"credentials in the URL": {"AUTH_SERVICE_URL": "https://u:p@auth-service.veridex-auth.svc"},
		"a query string":         {"AUTH_SERVICE_URL": "http://auth-service.veridex-auth.svc?x=1"},
		"not a URL":              {"AUTH_SERVICE_URL": "auth-service"},
	} {
		t.Run(name, func(t *testing.T) {
			kv := map[string]string{}
			for k, v := range lifecycle {
				kv[k] = v
			}
			for k, v := range change {
				kv[k] = v
			}
			if _, err := Load(env(kv)); err == nil {
				t.Errorf("accepted %v", change)
			}
		})
	}
}
