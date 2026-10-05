// Command mover runs the dead-letter mover: it consumes the ADVISORIES stream
// and copies dead-lettered messages to DEADLETTER. It is meant to run as a
// Deployment in veridex-workers.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/declarations"
	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/mover"
	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/natsconnect"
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
	names := make([]string, 0, len(streams))
	for _, s := range streams {
		names = append(names, s.Name)
	}

	nc, js, err := natsconnect.ConnectFromEnv()
	if err != nil {
		log.Error("connect", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	m := mover.New(js, log, names)
	if err := m.Run(ctx); err != nil && ctx.Err() == nil {
		log.Error("mover stopped", "error", err)
		os.Exit(1)
	}
	log.Info("mover stopped")
}
