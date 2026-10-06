// Command reconcile applies the committed stream and consumer declarations to
// a NATS JetStream cluster. It is meant to run as a CronJob in veridex-messaging.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/declarations"
	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/natsconnect"
	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/reconciler"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	dir := os.Getenv("DECLARATIONS_DIR")
	if dir == "" {
		dir = "declarations"
	}

	streams, err := declarations.LoadStreams(dir + "/streams")
	if err != nil {
		log.Error("load streams", "error", err)
		os.Exit(1)
	}
	if err := declarations.ValidateStreams(streams); err != nil {
		log.Error("invalid stream declarations", "error", err)
		os.Exit(1)
	}

	consumers, err := declarations.LoadConsumers(dir + "/consumers")
	if err != nil {
		log.Error("load consumers", "error", err)
		os.Exit(1)
	}
	if err := declarations.ValidateConsumers(consumers, streams); err != nil {
		log.Error("invalid consumer declarations", "error", err)
		os.Exit(1)
	}

	nc, js, err := natsconnect.ConnectFromEnv()
	if err != nil {
		log.Error("connect", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	r := reconciler.New(js, log)
	if err := r.Reconcile(ctx, streams, consumers); err != nil {
		log.Error("reconcile failed", "error", err)
		os.Exit(1)
	}
	log.Info("reconcile complete", "streams", len(streams), "consumers", len(consumers))
}
