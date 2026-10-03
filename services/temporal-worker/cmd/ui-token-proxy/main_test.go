package main

import "testing"

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

const tokenURL = "http://auth-service.veridex-auth.svc.cluster.local:8080/v1/workload/temporal-token"

func TestLoadDefaults(t *testing.T) {
	s, err := load(env(map[string]string{"TEMPORAL_AUTH_TOKEN_URL": tokenURL}))
	if err != nil {
		t.Fatal(err)
	}
	if s.listen != ":8080" || s.upstream.String() != "http://127.0.0.1:8081" || s.tokenFile != "/var/run/secrets/veridex-auth/token" {
		t.Errorf("defaults: %+v", s)
	}
}

func TestLoadRefuses(t *testing.T) {
	for name, m := range map[string]map[string]string{
		"no token URL":           {},
		"off-cluster plain http": {"TEMPORAL_AUTH_TOKEN_URL": "http://auth.example.com/v1/workload/temporal-token"},
		"remote upstream":        {"TEMPORAL_AUTH_TOKEN_URL": tokenURL, "UI_PROXY_UPSTREAM": "http://temporal-web:8080"},
		"https upstream":         {"TEMPORAL_AUTH_TOKEN_URL": tokenURL, "UI_PROXY_UPSTREAM": "https://127.0.0.1:8081"},
		"upstream with path":     {"TEMPORAL_AUTH_TOKEN_URL": tokenURL, "UI_PROXY_UPSTREAM": "http://127.0.0.1:8081/x"},
		"upstream without port":  {"TEMPORAL_AUTH_TOKEN_URL": tokenURL, "UI_PROXY_UPSTREAM": "http://127.0.0.1"},
		"lookalike host":         {"TEMPORAL_AUTH_TOKEN_URL": tokenURL, "UI_PROXY_UPSTREAM": "http://127.0.0.1.evil.example:8081"},
	} {
		if _, err := load(env(m)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
