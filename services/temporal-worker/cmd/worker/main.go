// Command worker is the Temporal worker host for veridex-workers (scope §2.3
// phase T0, worker plan D4). It polls the temporal-worker-liveness queue,
// keeps the HeartbeatWorkflow chain running, and serves /healthz, /readyz
// and /metrics.
//
// Configuration is read from the environment (internal/config). On SIGTERM
// it stops polling and lets running activities finish for up to
// WORKER_STOP_TIMEOUT before exiting.
package main

import (
	"context"
	"errors"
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
	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/queues"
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
	if tc == nil {
		log.Warn("connecting to Temporal WITHOUT TLS (TEMPORAL_ALLOW_PLAINTEXT=true)")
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

	c, err := client.DialContext(ctx, client.Options{
		HostPort:          cfg.Address,
		Namespace:         cfg.Namespace,
		ConnectionOptions: client.ConnectionOptions{TLS: tc},
		Logger:            sdklog.NewStructuredLogger(log),
	})
	if err != nil {
		return err
	}
	defer c.Close()

	pub, err := heartbeat.NewPublisher(prometheus.DefaultRegisterer)
	if err != nil {
		return err
	}
	w := worker.New(c, queues.Liveness, worker.Options{WorkerStopTimeout: cfg.StopTimeout})
	heartbeat.Register(w, heartbeat.NewRecorder(log), pub)
	if err := w.Start(); err != nil {
		return err
	}
	defer w.Stop() // waits up to StopTimeout for running activities
	ready.Store(true)
	log.Info("worker started", "address", cfg.Address, "namespace", cfg.Namespace, "task_queue", queues.Liveness)

	go ensureHeartbeat(ctx, c, cfg.HeartbeatInterval, log)

	select {
	case <-ctx.Done():
		log.Info("stopping: signal received")
	case err := <-srvErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}
	ready.Store(false)
	return nil
}

// ensureHeartbeat starts the heartbeat chain, retrying until it succeeds or
// the process stops. Every replica runs it; a running chain is reused.
func ensureHeartbeat(ctx context.Context, c client.Client, interval time.Duration, log *slog.Logger) {
	for {
		runID, err := heartbeat.EnsureRunning(ctx, c, interval)
		if err == nil {
			log.Info("heartbeat chain running", "workflow_id", heartbeat.WorkflowID, "run_id", runID)
			return
		}
		log.Error("heartbeat chain not started; retrying", "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
	}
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
