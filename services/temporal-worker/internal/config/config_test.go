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
	} {
		if _, err := Load(env(kv)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
