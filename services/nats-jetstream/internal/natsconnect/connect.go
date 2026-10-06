// Package natsconnect builds a NATS connection and JetStream context from the
// process environment. TLS is selected by the tls:// scheme in NATS_URL; a
// NATS_CA_FILE pins the trust root when the cluster certs are not in the
// system pool.
package natsconnect

import (
	"fmt"
	"os"
	"time"

	"github.com/nats-io/nats.go"
)

// ConnectFromEnv returns a connected NATS client and its JetStream context.
func ConnectFromEnv() (*nats.Conn, nats.JetStreamContext, error) {
	url := os.Getenv("NATS_URL")
	if url == "" {
		return nil, nil, fmt.Errorf("NATS_URL is required (comma-separated list ok)")
	}
	user := os.Getenv("NATS_USER")
	password := os.Getenv("NATS_PASSWORD")
	if user == "" || password == "" {
		return nil, nil, fmt.Errorf("NATS_USER and NATS_PASSWORD are required")
	}

	var opts []nats.Option
	// The reply inbox must be this user's own prefix: the generated permissions
	// allow subscribing only to _INBOX_<user>.> so a user cannot read another
	// user's request replies (scope Example 2).
	opts = append(opts, nats.Name("nats-jetstream"), nats.UserInfo(user, password), nats.CustomInboxPrefix("_INBOX_"+user))
	if caFile := os.Getenv("NATS_CA_FILE"); caFile != "" {
		opts = append(opts, nats.RootCAs(caFile))
	}

	nc, err := nats.Connect(url, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("connect NATS: %w", err)
	}
	js, err := nc.JetStream(nats.MaxWait(30 * time.Second))
	if err != nil {
		nc.Close()
		return nil, nil, fmt.Errorf("JetStream: %w", err)
	}
	return nc, js, nil
}
