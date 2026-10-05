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
	// veridex-auth) presented to auth-service: for Temporal tokens, and in
	// the lifecycle group also on auth-service's tenant lifecycle routes.
	AuthSATokenFile string
	// QueueGroup picks what this Deployment runs (T1a plan D4; scope
	// section 2.5, one Deployment per queue group): GroupLiveness (the T0
	// heartbeat) or GroupLifecycle (tenant lifecycle). Never both.
	QueueGroup string
	// AuthServiceURL is auth-service's base URL for the lifecycle
	// activities. Required in the lifecycle group, unused otherwise.
	AuthServiceURL string
}

// Queue groups.
const (
	GroupLiveness  = "liveness"
	GroupLifecycle = "lifecycle"
)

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
		QueueGroup:      or(getenv("WORKER_QUEUE_GROUP"), GroupLiveness),
		AuthServiceURL:  getenv("AUTH_SERVICE_URL"),
	}
	if err := CheckAuthTokenURL(cfg.AuthTokenURL); err != nil {
		return cfg, err
	}
	switch cfg.QueueGroup {
	case GroupLiveness:
	case GroupLifecycle:
		// Tenant lifecycle work never runs unauthenticated: it needs a
		// Temporal token and auth-service's lifecycle routes.
		if cfg.AuthTokenURL == "" {
			return cfg, errors.New("WORKER_QUEUE_GROUP=lifecycle needs TEMPORAL_AUTH_TOKEN_URL")
		}
		if cfg.AuthServiceURL == "" {
			return cfg, errors.New("WORKER_QUEUE_GROUP=lifecycle needs AUTH_SERVICE_URL")
		}
		if err := checkInClusterURL("AUTH_SERVICE_URL", cfg.AuthServiceURL); err != nil {
			return cfg, err
		}
	default:
		return cfg, fmt.Errorf("WORKER_QUEUE_GROUP=%q: want %q or %q", cfg.QueueGroup, GroupLiveness, GroupLifecycle)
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

// CheckAuthTokenURL allows https anywhere, and plain http only to an
// in-cluster Service name (auth-service serves plain HTTP on :8080 today,
// threat model TM-9), so a typo cannot send the projected token off-cluster
// unencrypted.
func CheckAuthTokenURL(raw string) error {
	if raw == "" {
		return nil
	}
	return checkInClusterURL("TEMPORAL_AUTH_TOKEN_URL", raw)
}

// checkInClusterURL applies CheckAuthTokenURL's rule to any URL that the
// projected token is sent to.
func checkInClusterURL(key, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("%s=%q is not a plain absolute URL", key, raw)
	}
	switch host := u.Hostname(); {
	case u.Scheme == "https":
	case u.Scheme == "http" && (strings.HasSuffix(host, ".svc") || strings.HasSuffix(host, ".svc.cluster.local")):
	default:
		return fmt.Errorf("%s=%q must be https, or http to an in-cluster .svc name", key, raw)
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
