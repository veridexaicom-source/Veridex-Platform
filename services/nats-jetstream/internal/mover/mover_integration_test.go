package mover

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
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

func connectJS(t *testing.T, url string) nats.JetStreamContext {
	t.Helper()
	nc, err := nats.Connect(url)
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

// TestHandleCopiesToDeadletter verifies the mover copies an original message to
// DEADLETTER with the right subject, headers and an idempotent Nats-Msg-Id.
func TestHandleCopiesToDeadletter(t *testing.T) {
	s := startJetStream(t)
	js := connectJS(t, s.ClientURL())

	for _, sc := range []nats.StreamConfig{
		{Name: "ADVISORIES", Subjects: []string{"$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.>", "$JS.EVENT.ADVISORY.CONSUMER.MSG_TERMINATED.>"}, Retention: nats.LimitsPolicy, Storage: nats.FileStorage, Discard: nats.DiscardOld, MaxAge: time.Hour},
		{Name: "DEADLETTER", Subjects: []string{"veridex.deadletter.>"}, Retention: nats.LimitsPolicy, Storage: nats.FileStorage, Discard: nats.DiscardOld, MaxAge: time.Hour},
		{Name: "SOURCE", Subjects: []string{"veridex.src.>"}, Retention: nats.LimitsPolicy, Storage: nats.FileStorage, Discard: nats.DiscardOld, MaxAge: time.Hour},
	} {
		if _, err := js.AddStream(&sc); err != nil {
			t.Fatalf("add stream %s: %v", sc.Name, err)
		}
	}

	ack, err := js.Publish("veridex.src.uploaded", []byte("hello"))
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	seq := ack.Sequence

	adv := advisory{Type: advisoryTypeMaxDeliveries, Stream: "SOURCE", Consumer: "c", StreamSeq: seq, Reason: "max deliveries"}
	data, err := json.Marshal(adv)
	if err != nil {
		t.Fatalf("marshal advisory: %v", err)
	}
	msg := &nats.Msg{Subject: "$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.SOURCE.c", Data: data}

	m := New(js, nil, []string{"SOURCE", "DEADLETTER", "ADVISORIES"})
	if err := m.handle(context.Background(), msg); err != nil {
		t.Fatalf("handle: %v", err)
	}

	orig, err := js.GetMsg("DEADLETTER", 1)
	if err != nil {
		t.Fatalf("deadletter get: %v", err)
	}
	if string(orig.Data) != "hello" {
		t.Fatalf("deadletter data = %q", orig.Data)
	}
	if orig.Subject != "veridex.deadletter.SOURCE."+strconv.FormatUint(seq, 10) {
		t.Fatalf("deadletter subject = %q", orig.Subject)
	}
	if orig.Header.Get("X-Original-Stream") != "SOURCE" {
		t.Fatalf("X-Original-Stream = %q", orig.Header.Get("X-Original-Stream"))
	}
	if orig.Header.Get("Nats-Msg-Id") == "" {
		t.Fatal("deadletter copy missing Nats-Msg-Id (not idempotent)")
	}

	// A second handle of the same advisory must be idempotent: the duplicate
	// window drops the re-publish, so the DEADLETTER stream still has one msg.
	if err := m.handle(context.Background(), msg); err != nil {
		t.Fatalf("second handle: %v", err)
	}
	si, _ := js.StreamInfo("DEADLETTER")
	if si.State.Msgs != 1 {
		t.Fatalf("DEADLETTER msgs = %d, want 1 (idempotency failed)", si.State.Msgs)
	}
}
