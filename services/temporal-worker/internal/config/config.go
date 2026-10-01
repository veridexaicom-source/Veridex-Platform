// Package config reads the worker's settings from the environment. This is a
// long-running service, so it takes no flags (worker plan D4).
package config

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/heartbeat"
)

// Config is the worker's whole configuration.
type Config struct {
	// Address is the Temporal frontend host:port.
	Address string
	// Namespace is the Temporal namespace (scope §2.2: "veridex").
	Namespace string
	// CAFile is the PEM CA the frontend certificate must chain to. Empty only
	// with AllowPlaintext.
	CAFile string
	// ServerName overrides the name checked on the frontend certificate.
	ServerName string
	// AllowPlaintext is the explicit, logged opt-in to connect without TLS.
	AllowPlaintext bool
	// HTTPAddr serves /healthz, /readyz and /metrics.
	HTTPAddr string
	// HeartbeatInterval is the interval a newly started HeartbeatWorkflow
	// ticks at. A running chain keeps its own interval (change it with the
	// reconfigure-interval signal).
	HeartbeatInterval time.Duration
	// StopTimeout is how long a stopping worker lets running activities
	// finish. The pod's terminationGracePeriodSeconds must exceed it.
	StopTimeout time.Duration
}

// Defaults, used when a variable is unset.
const (
	DefaultAddress           = "temporal-frontend.veridex-messaging.svc:7233"
	DefaultNamespace         = "veridex"
	DefaultHTTPAddr          = ":9090"
	DefaultHeartbeatInterval = time.Minute
	DefaultStopTimeout       = 30 * time.Second
)

// Load builds a Config from getenv and rejects inconsistent settings.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Address:    or(getenv("TEMPORAL_ADDRESS"), DefaultAddress),
		Namespace:  or(getenv("TEMPORAL_NAMESPACE"), DefaultNamespace),
		CAFile:     getenv("TEMPORAL_TLS_CA_FILE"),
		ServerName: getenv("TEMPORAL_TLS_SERVER_NAME"),
		HTTPAddr:   or(getenv("HTTP_ADDR"), DefaultHTTPAddr),
	}
	var err error
	if cfg.AllowPlaintext, err = parseBool(getenv, "TEMPORAL_ALLOW_PLAINTEXT"); err != nil {
		return cfg, err
	}
	if cfg.HeartbeatInterval, err = parseDuration(getenv, "HEARTBEAT_INTERVAL", DefaultHeartbeatInterval); err != nil {
		return cfg, err
	}
	if cfg.StopTimeout, err = parseDuration(getenv, "WORKER_STOP_TIMEOUT", DefaultStopTimeout); err != nil {
		return cfg, err
	}
	switch {
	case cfg.CAFile == "" && !cfg.AllowPlaintext:
		return cfg, errors.New("TEMPORAL_TLS_CA_FILE is unset; set TEMPORAL_ALLOW_PLAINTEXT=true to connect without TLS")
	case cfg.CAFile != "" && cfg.AllowPlaintext:
		return cfg, errors.New("TEMPORAL_ALLOW_PLAINTEXT=true conflicts with TEMPORAL_TLS_CA_FILE")
	case cfg.ServerName != "" && cfg.CAFile == "":
		return cfg, errors.New("TEMPORAL_TLS_SERVER_NAME is set without TEMPORAL_TLS_CA_FILE")
	case cfg.StopTimeout <= 0:
		return cfg, errors.New("WORKER_STOP_TIMEOUT must be positive")
	case cfg.HeartbeatInterval < heartbeat.MinInterval || cfg.HeartbeatInterval > heartbeat.MaxInterval:
		// The workflow rejects it too, but only after the worker reports
		// ready; refuse here so a bad value stops the pod instead.
		return cfg, fmt.Errorf("HEARTBEAT_INTERVAL=%s is outside %s to %s", cfg.HeartbeatInterval, heartbeat.MinInterval, heartbeat.MaxInterval)
	}
	return cfg, nil
}

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func parseBool(getenv func(string) string, key string) (bool, error) {
	v := getenv(key)
	if v == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s=%q: %w", key, v, err)
	}
	return b, nil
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
