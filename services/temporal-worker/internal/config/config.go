// Package config reads the worker's settings from the environment. This is a
// long-running service, so it takes no flags (worker plan D4).
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/heartbeat"
)

// Config is the worker's whole configuration.
type Config struct {
	// Address is the Temporal frontend host:port.
	Address string
	// Namespace is the Temporal namespace (scope §2.2: "veridex").
	Namespace string
	// CAFile is the PEM CA the frontend certificate must chain to. Required:
	// the worker never connects without TLS (gate ledger O21, condition 4).
	CAFile string
	// ServerName overrides the name checked on the frontend certificate.
	ServerName string
	// HTTPAddr serves /healthz, /readyz and /metrics.
	HTTPAddr string
	// HeartbeatInterval is the interval a newly started HeartbeatWorkflow
	// ticks at. A running chain keeps its own interval (change it with the
	// reconfigure-interval signal).
	HeartbeatInterval time.Duration
	// StopTimeout is how long a stopping worker lets running activities
	// finish. The pod's terminationGracePeriodSeconds must exceed it.
	StopTimeout time.Duration
	// AuthTokenURL is auth-service's POST /v1/workload/temporal-token
	// (Temporal client-auth plan TA-2, D9). Empty: the worker sends no
	// Temporal token (today's behaviour). Set: every gRPC call carries one.
	AuthTokenURL string
	// AuthSATokenFile is the pod's projected ServiceAccount token (audience
	// veridex-auth) presented to auth-service. Used only with AuthTokenURL.
	AuthSATokenFile string
}

// Defaults, used when a variable is unset.
const (
	DefaultAddress           = "temporal-frontend.veridex-messaging.svc:7233"
	DefaultNamespace         = "veridex"
	DefaultHTTPAddr          = ":9090"
	DefaultHeartbeatInterval = time.Minute
	DefaultStopTimeout       = 30 * time.Second
	DefaultAuthSATokenFile   = "/var/run/secrets/veridex-auth/token"
)

// Load builds a Config from getenv and rejects inconsistent settings.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Address:    or(getenv("TEMPORAL_ADDRESS"), DefaultAddress),
		Namespace:  or(getenv("TEMPORAL_NAMESPACE"), DefaultNamespace),
		CAFile:     getenv("TEMPORAL_TLS_CA_FILE"),
		ServerName: getenv("TEMPORAL_TLS_SERVER_NAME"),
		HTTPAddr:   or(getenv("HTTP_ADDR"), DefaultHTTPAddr),

		AuthTokenURL:    getenv("TEMPORAL_AUTH_TOKEN_URL"),
		AuthSATokenFile: or(getenv("TEMPORAL_AUTH_SA_TOKEN_FILE"), DefaultAuthSATokenFile),
	}
	if err := checkAuthTokenURL(cfg.AuthTokenURL); err != nil {
		return cfg, err
	}
	// The plaintext opt-in was removed (O21 condition 4). A manifest that still
	// sets it is refused, so it cannot be mistaken for a working opt-out.
	if v := getenv("TEMPORAL_ALLOW_PLAINTEXT"); v != "" {
		return cfg, fmt.Errorf("TEMPORAL_ALLOW_PLAINTEXT=%q is not supported: the worker always uses TLS", v)
	}
	var err error
	if cfg.HeartbeatInterval, err = parseDuration(getenv, "HEARTBEAT_INTERVAL", DefaultHeartbeatInterval); err != nil {
		return cfg, err
	}
	if cfg.StopTimeout, err = parseDuration(getenv, "WORKER_STOP_TIMEOUT", DefaultStopTimeout); err != nil {
		return cfg, err
	}
	switch {
	case cfg.CAFile == "":
		return cfg, errors.New("TEMPORAL_TLS_CA_FILE is required: the worker always uses TLS")
	case cfg.StopTimeout <= 0:
		return cfg, errors.New("WORKER_STOP_TIMEOUT must be positive")
	case cfg.HeartbeatInterval < heartbeat.MinInterval || cfg.HeartbeatInterval > heartbeat.MaxInterval:
		// The workflow rejects it too, but only after the worker reports
		// ready; refuse here so a bad value stops the pod instead.
		return cfg, fmt.Errorf("HEARTBEAT_INTERVAL=%s is outside %s to %s", cfg.HeartbeatInterval, heartbeat.MinInterval, heartbeat.MaxInterval)
	}
	return cfg, nil
}

// checkAuthTokenURL allows https anywhere, and plain http only to an
// in-cluster Service name (auth-service serves plain HTTP on :8080 today,
// threat model TM-9), so a typo cannot send the projected token off-cluster
// unencrypted.
func checkAuthTokenURL(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("TEMPORAL_AUTH_TOKEN_URL=%q is not a plain absolute URL", raw)
	}
	switch host := u.Hostname(); {
	case u.Scheme == "https":
	case u.Scheme == "http" && (strings.HasSuffix(host, ".svc") || strings.HasSuffix(host, ".svc.cluster.local")):
	default:
		return fmt.Errorf("TEMPORAL_AUTH_TOKEN_URL=%q must be https, or http to an in-cluster .svc name", raw)
	}
	return nil
}

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func parseDuration(getenv func(string) string, key string, def time.Duration) (time.Duration, error) {
	v := getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s=%q: %w", key, v, err)
	}
	return d, nil
}
