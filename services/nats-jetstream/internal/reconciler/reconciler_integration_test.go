package reconciler

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/declarations"
)

func startJetStream(t *testing.T) *server.Server {
	t.Helper()
	opts := &server.Options{JetStream: true, StoreDir: t.TempDir(), Host: "127.0.0.1", Port: -1}
	s, err := server.NewServer(opts)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	go s.Start()
	if !s.ReadyForConnections(10 * time.Second) {
		s.Shutdown()
		t.Fatal("server not ready")
	}
	t.Cleanup(s.Shutdown)
	return s
}

func connectJS(t *testing.T, url string, opts ...nats.Option) nats.JetStreamContext {
	t.Helper()
	nc, err := nats.Connect(url, opts...)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(nc.Close)
	js, err := nc.JetStream(nats.MaxWait(10 * time.Second))
	if err != nil {
		t.Fatalf("jetstream: %v", err)
	}
	return js
}

// TestReconcileCreateIdempotentDriftNeverDelete exercises the reconciler's core
// contract against a real embedded NATS 2.14.7 JetStream server.
func TestReconcileCreateIdempotentDriftNeverDelete(t *testing.T) {
	s := startJetStream(t)
	js := connectJS(t, s.ClientURL())

	streams := []nats.StreamConfig{{
		Name: "DOCUMENT", Subjects: []string{"veridex.document.>"},
		Retention: nats.LimitsPolicy, Storage: nats.FileStorage, Replicas: 1,
		MaxAge: 7 * 24 * time.Hour, MaxBytes: 1 << 30,
		Duplicates: 2 * time.Minute, Discard: nats.DiscardOld,
	}}
	consumers := []declarations.ConsumerDecl{{
		Stream: "DOCUMENT",
		ConsumerConfig: nats.ConsumerConfig{
			Durable: "quarantine", DeliverPolicy: nats.DeliverAllPolicy,
			AckPolicy: nats.AckExplicitPolicy, AckWait: 30 * time.Second,
			MaxDeliver: 5, FilterSubject: "veridex.document.document.quarantined",
		},
	}}

	r := New(js, nil)
	ctx := context.Background()

	if err := r.Reconcile(ctx, streams, consumers); err != nil {
		t.Fatalf("first reconcile: %v", err)
	}
	if err := r.Reconcile(ctx, streams, consumers); err != nil {
		t.Fatalf("second reconcile (must be idempotent): %v", err)
	}
	if _, err := js.StreamInfo("DOCUMENT"); err != nil {
		t.Fatalf("stream not created: %v", err)
	}
	if _, err := js.ConsumerInfo("DOCUMENT", "quarantine"); err != nil {
		t.Fatalf("consumer not created: %v", err)
	}

	// Editable-field drift is updated in place.
	drifted := append([]nats.StreamConfig{}, streams...)
	drifted[0].MaxBytes = 2 << 30
	if err := r.Reconcile(ctx, drifted, consumers); err != nil {
		t.Fatalf("drift reconcile: %v", err)
	}
	si, _ := js.StreamInfo("DOCUMENT")
	if si.Config.MaxBytes != 2<<30 {
		t.Fatalf("max_bytes not updated: got %d", si.Config.MaxBytes)
	}

	// Storage drift fails loudly and must NOT delete the stream.
	bad := append([]nats.StreamConfig{}, drifted...)
	bad[0].Storage = nats.MemoryStorage
	if err := r.Reconcile(ctx, bad, consumers); err == nil {
		t.Fatal("expected storage-drift error")
	}
	if _, err := js.StreamInfo("DOCUMENT"); err != nil {
		t.Fatalf("stream deleted after failed reconcile: %v", err)
	}
}

// TestPermissionBypassRefused is the adversarial check: a user without stream
// management rights is refused when it tries to create a stream.
func TestPermissionBypassRefused(t *testing.T) {
	opts := &server.Options{
		JetStream: true,
		StoreDir:  t.TempDir(),
		Host:      "127.0.0.1",
		Port:      -1,
		Users: []*server.User{
			{Username: "reconciler", Password: "p", Permissions: &server.Permissions{
				Publish:   &server.SubjectPermission{Allow: []string{"$JS.API.>", "$JS.ACK.>"}},
				Subscribe: &server.SubjectPermission{Allow: []string{"_INBOX_reconciler.>"}},
			}},
			{Username: "svc", Password: "p", Permissions: &server.Permissions{
				Publish:   &server.SubjectPermission{Allow: []string{"veridex.document.>"}},
				Subscribe: &server.SubjectPermission{Allow: []string{"_INBOX_svc.>"}},
			}},
		},
	}
	s, err := server.NewServer(opts)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	go s.Start()
	if !s.ReadyForConnections(10 * time.Second) {
		s.Shutdown()
		t.Fatal("server not ready")
	}
	t.Cleanup(s.Shutdown)

	// The service user cannot create a stream: its publish rights are only
	// veridex.document.>, so the stream-create API subject is refused and the
	// request gets no reply (times out).
	svcConn, err := nats.Connect(s.ClientURL(), nats.UserInfo("svc", "p"), nats.CustomInboxPrefix("_INBOX_svc"))
	if err != nil {
		t.Fatalf("svc connect: %v", err)
	}
	t.Cleanup(svcConn.Close)
	streamJSON := []byte(`{"name":"EVIL","subjects":["veridex.evil.>"],"storage":"file"}`)
	if _, err := svcConn.Request("$JS.API.STREAM.CREATE.EVIL", streamJSON, 2*time.Second); err == nil {
		t.Fatal("service user unexpectedly created a stream")
	}

	// The reconciler user can.
	recJS := connectJS(t, s.ClientURL(), nats.UserInfo("reconciler", "p"), nats.CustomInboxPrefix("_INBOX_reconciler"))
	if _, err := recJS.AddStream(&nats.StreamConfig{Name: "OK", Subjects: []string{"veridex.ok.>"}, Storage: nats.FileStorage}); err != nil {
		t.Fatalf("reconciler user could not create a stream: %v", err)
	}
}
