// Command drill runs the live negative-path drill (internal/drill) once and
// exits 0 only if every check passed. It is meant to run as a one-off Job in
// veridex-messaging; the results are its log.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/drill"
)

func main() {
	need := func(k string) string {
		v := os.Getenv(k)
		if v == "" {
			fmt.Fprintf(os.Stderr, "%s is required\n", k)
			fmt.Println("RESULT FAIL")
			os.Exit(2)
		}
		return v
	}
	url := need("NATS_URL")
	var opts []nats.Option
	if ca := os.Getenv("NATS_CA_FILE"); ca != "" {
		opts = append(opts, nats.RootCAs(ca))
	}
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	cfg := drill.Config{
		URL:            url,
		Options:        opts,
		Driver:         drill.Creds{User: need("DRILL_DRIVER_USER"), Password: need("DRILL_DRIVER_PASSWORD")},
		Mover:          drill.Creds{User: "deadletter-mover", Password: need("NATS_DEADLETTER_MOVER_PASSWORD")},
		Reconciler:     drill.Creds{User: "reconciler", Password: need("NATS_RECONCILER_PASSWORD")},
		RunID:          time.Now().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b),
		AckWait:        2 * time.Second,
		DeadLetterWait: 60 * time.Second,
		RefusalWait:    3 * time.Second,
	}
	fmt.Printf("{\"run_id\":%q,\"url\":%q}\n", cfg.RunID, url)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	if !drill.Passed(drill.Run(ctx, cfg, os.Stdout)) {
		os.Exit(1)
	}
}
