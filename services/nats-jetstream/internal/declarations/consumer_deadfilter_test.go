package declarations

import (
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

// TestDeadFilter: a consumer filter the validator ACCEPTS (false-positive
// subset) — does the server reject it, or accept it and starve?
func TestDeadFilter(t *testing.T) {
	opts := &server.Options{JetStream: true, StoreDir: t.TempDir(), Host: "127.0.0.1", Port: -1}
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
	nc, err := nats.Connect(s.ClientURL())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	js, _ := nc.JetStream(nats.MaxWait(5 * time.Second))

	streams := []nats.StreamConfig{{Name: "DOCUMENT", Subjects: []string{"veridex.document.>"}, Storage: nats.FileStorage}}
	if _, err := js.AddStream(&streams[0]); err != nil {
		t.Fatal(err)
	}
	c := ConsumerDecl{Stream: "DOCUMENT", ConsumerConfig: nats.ConsumerConfig{
		Durable: "deadfilter", DeliverPolicy: nats.DeliverAllPolicy, AckPolicy: nats.AckExplicitPolicy,
		AckWait: 30 * time.Second, MaxDeliver: 5, FilterSubject: "veridex.document",
	}}
	if err := ValidateConsumers([]ConsumerDecl{c}, streams); err != nil {
		t.Logf("VALIDATOR REJECTED: %v", err)
		return
	}
	t.Logf("VALIDATOR ACCEPTED filter %q against stream subject %q (server says subset=%v)",
		c.FilterSubject, streams[0].Subjects[0], server.SubjectMatchesFilter(c.FilterSubject, streams[0].Subjects[0]))
	if _, err := js.AddConsumer(c.Stream, &c.ConsumerConfig); err != nil {
		t.Logf("SERVER REJECTED: %v", err)
		return
	}
	t.Logf("SERVER ACCEPTED the dead filter; publishing a real event now")
	if _, err := js.Publish("veridex.document.document.quarantined", []byte("x")); err != nil {
		t.Fatal(err)
	}
	sub, err := js.PullSubscribe("", "deadfilter", nats.BindStream("DOCUMENT"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := sub.Fetch(1, nats.MaxWait(3*time.Second))
	t.Logf("consumer with filter %q received %d messages (err=%v) -> SILENT STARVATION", c.FilterSubject, len(got), err)
}
