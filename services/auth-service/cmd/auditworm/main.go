// Command auditworm anchors the auth audit hash chain in the Object-Locked
// WORM bucket and verifies the chain against those anchors
// (docs/architecture/auth-audit-design.md section 5). It runs as two
// CronJobs from the auth-service image, holds its own bucket key, and has no
// database credentials: it reaches the chain only through auth-service's
// /internal/v1 routes.
//
//	auditworm anchor   take a checkpoint, copy every unconfirmed one to the
//	                   bucket, confirm each (writer key)
//	auditworm verify   read every anchor back from the bucket and have the
//	                   service verify the whole chain against them (reader key)
//
// Exit status is non-zero on any failure, so the Job fails and alerts.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/wormjob"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "anchor" && os.Args[1] != "verify") {
		fmt.Fprintln(os.Stderr, "usage: auditworm anchor|verify")
		os.Exit(2)
	}
	cfg, err := wormjob.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "auditworm:", err)
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Minute)
	defer cancel()
	if os.Args[1] == "anchor" {
		err = wormjob.Anchor(ctx, cfg)
	} else {
		err = wormjob.Verify(ctx, cfg)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "auditworm:", err)
		os.Exit(1)
	}
}
