package reconciler

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/declarations"
)

func toServerUsers(t *testing.T, in []declarations.NATSUser) []*server.User {
	out := make([]*server.User, 0, len(in))
	for _, u := range in {
		out = append(out, &server.User{
			Username: u.User,
			Password: "p",
			Permissions: &server.Permissions{
				Publish:   &server.SubjectPermission{Allow: u.Permissions.Publish.Allow},
				Subscribe: &server.SubjectPermission{Allow: u.Permissions.Subscribe.Allow},
			},
		})
	}
	return out
}

// ZzAdvGeneratedPermissions is the adversarial check the branch is missing:
// run the reconciler AS the generated "reconciler" user, with the committed
// declarations, against a real server.
func TestGeneratedPermissions(t *testing.T) {
	streams, err := declarations.LoadStreams("../../declarations/streams")
	if err != nil {
		t.Fatal(err)
	}
	for i := range streams {
		streams[i].Replicas = 1
	}
	consumers, err := declarations.LoadConsumers("../../declarations/consumers")
	if err != nil {
		t.Fatal(err)
	}
	// A filtered consumer: scope §2.4 REQUIRES the narrowest filter.
	consumers = append(consumers, declarations.ConsumerDecl{
		Stream: "DOCUMENT",
		ConsumerConfig: nats.ConsumerConfig{
			Durable: "quarantine", DeliverPolicy: nats.DeliverAllPolicy,
			AckPolicy: nats.AckExplicitPolicy, AckWait: 30 * time.Second,
			MaxDeliver: 5, FilterSubject: "veridex.document.document.quarantined",
		},
	})
	if err := declarations.ValidateConsumers(consumers, streams); err != nil {
		t.Fatalf("declarations rejected: %v", err)
	}
	users, _, err := declarations.GenerateUsers(streams, consumers, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("generated reconciler publish allow: %v", users[0].Permissions.Publish.Allow)

	opts := &server.Options{JetStream: true, StoreDir: t.TempDir(), Host: "127.0.0.1", Port: -1, Users: toServerUsers(t, users)}
	s, err := server.NewServer(opts)
	if err != nil {
		t.Fatal(err)
	}
	go s.Start()
	if !s.ReadyForConnections(10 * time.Second) {
		s.Shutdown()
		t.Fatal("not ready")
	}
	t.Cleanup(s.Shutdown)

	nc, err := nats.Connect(s.ClientURL(), nats.UserInfo("reconciler", "p"), nats.CustomInboxPrefix("_INBOX_reconciler"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	js, err := nc.JetStream(nats.MaxWait(5 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	r := New(js, nil)
	if err := r.Reconcile(context.Background(), streams, consumers); err != nil {
		t.Fatalf("RECONCILE FAILED AS GENERATED USER: %v", err)
	}
}
