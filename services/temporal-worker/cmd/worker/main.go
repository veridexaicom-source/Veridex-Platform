// Command worker is the Temporal worker host for veridex-workers (scope §2.3
// phase T0, worker plan D4). WORKER_QUEUE_GROUP picks its work: "liveness"
// (default) polls temporal-worker-liveness and keeps the HeartbeatWorkflow
// chain running; "lifecycle" polls temporal-worker-lifecycle and keeps the
// tenant provisioning reconcile Schedule (T1a plan D4, D9). Either way it
// serves /healthz, /readyz and /metrics.
//
// Configuration is read from the environment (internal/config). On SIGTERM
// it stops polling and lets running activities finish for up to
// WORKER_STOP_TIMEOUT before exiting. If the worker hits a fatal error (it
// can no longer poll), the process exits non-zero.
//
// "scope" in this module means docs/Engineering Documents/temporal-nats-worker-scope.md;
// "worker plan" means docs/Engineering Documents/temporal-worker-service-plan.md.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.temporal.io/sdk/client"
	sdklog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/worker"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/config"
	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/heartbeat"
	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/lifecycle"
	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/queues"
	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/temporalauth"
	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/temporalclient"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	tc, err := temporalclient.TLSConfig(cfg.CAFile, cfg.ServerName)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var ready atomic.Bool
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: handler(&ready), ReadHeaderTimeout: 5 * time.Second}
	srvErr := make(chan error, 1)
	go func() { srvErr <- srv.ListenAndServe() }()
	defer func() {
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()

	opts, err := clientOptions(cfg, tc, log, prometheus.DefaultRegisterer)
	if err != nil {
		return err
	}
	c, err := client.DialContext(ctx, opts)
	if err != nil {
		return err
	}
	defer c.Close()

	// The SDK calls OnFatalError at most once, then stops the worker itself.
	// Its Stop is not safe to call concurrently, so on that path run must
	// not call w.Stop again.
	fatal := make(chan error, 1)
	queue := queues.Liveness
	if cfg.QueueGroup == config.GroupLifecycle {
		queue = queues.Lifecycle
	}
	w := worker.New(c, queue, worker.Options{
		WorkerStopTimeout: cfg.StopTimeout,
		OnFatalError:      func(err error) { fatal <- err },
	})
	switch cfg.QueueGroup {
	case config.GroupLifecycle:
		acts, err := lifecycle.NewActivities(cfg.AuthServiceURL, cfg.AuthSATokenFile,
			&http.Client{Timeout: lifecycleHTTPTimeout}, c, queues.Lifecycle, prometheus.DefaultRegisterer)
		if err != nil {
			return err
		}
		lifecycle.Register(w, acts)
	default:
		pub, err := heartbeat.NewPublisher(prometheus.DefaultRegisterer)
		if err != nil {
			return err
		}
		heartbeat.Register(w, heartbeat.NewRecorder(log), pub)
	}
	if err := w.Start(); err != nil {
		return err
	}
	ready.Store(true)
	log.Info("worker started", "address", cfg.Address, "namespace", cfg.Namespace, "task_queue", queue, "queue_group", cfg.QueueGroup)

	if cfg.QueueGroup == config.GroupLifecycle {
		go lifecycle.KeepSchedule(ctx, c.ScheduleClient(), scheduleRecheck, log)
	} else {
		go heartbeat.KeepRunning(ctx, c, cfg.HeartbeatInterval, heartbeatRecheck, log)
	}

	return serve(ctx, log, &ready, w, srvErr, fatal)
}

// lifecycleHTTPTimeout bounds one call to auth-service; it stays under the
// activities' 30s start-to-close timeout.
const lifecycleHTTPTimeout = 20 * time.Second

// scheduleRecheck is how often a lifecycle replica checks that the
// reconcile Schedule exists, and re-creates it if it was deleted.
const scheduleRecheck = 10 * time.Minute

// clientOptions builds the Temporal client options. With
// TEMPORAL_AUTH_TOKEN_URL set, every call carries a Temporal token from
// auth-service (Temporal client-auth plan TA-2, D9); without it, none does.
func clientOptions(cfg config.Config, tc *tls.Config, log *slog.Logger, reg prometheus.Registerer) (client.Options, error) {
	opts := client.Options{
		HostPort:          cfg.Address,
		Namespace:         cfg.Namespace,
		ConnectionOptions: client.ConnectionOptions{TLS: tc},
		Logger:            sdklog.NewStructuredLogger(log),
	}
	if cfg.AuthTokenURL == "" {
		return opts, nil
	}
	p, err := temporalauth.New(temporalauth.Config{URL: cfg.AuthTokenURL, TokenFile: cfg.AuthSATokenFile}, reg)
	if err != nil {
		return opts, err
	}
	opts.HeadersProvider = p
	log.Info("temporal token provider enabled", "token_url", cfg.AuthTokenURL)
	return opts, nil
}

// heartbeatRecheck is how often each replica checks that the heartbeat chain
// is still running, and restarts it if it ended (terminated or failed).
const heartbeatRecheck = 5 * time.Minute

// serve waits for a stop signal, an HTTP server error or a fatal worker
// error, then marks the process not ready and stops the worker.
//
// After a fatal error the SDK stops the worker itself, and its Stop is not
// safe to call concurrently, so serve then does not call w.Stop. A fatal
// error that lands while serve is already in w.Stop can still race the SDK's
// Stop, and the loser panics ("close of closed channel", exit 2) during an
// exit that was already under way; the check just before w.Stop makes that
// window small, not zero.
func serve(ctx context.Context, log *slog.Logger, ready *atomic.Bool, w interface{ Stop() }, srvErr, fatal <-chan error) error {
	var err error
	select {
	case <-ctx.Done():
		log.Info("stopping: signal received")
	case e := <-srvErr:
		if !errors.Is(e, http.ErrServerClosed) {
			err = e
		}
	case e := <-fatal:
		// The worker no longer polls: exit so the pod restarts, instead of
		// staying ready while doing nothing.
		ready.Store(false)
		return fmt.Errorf("temporal worker stopped: %w", e)
	}
	ready.Store(false)
	select {
	case e := <-fatal:
		return errors.Join(err, fmt.Errorf("temporal worker stopped: %w", e))
	default:
	}
	w.Stop() // waits up to StopTimeout for running activities
	return err
}

func handler(ready *atomic.Bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if ready.Load() {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	mux.Handle("GET /metrics", promhttp.Handler())
	return mux
}
