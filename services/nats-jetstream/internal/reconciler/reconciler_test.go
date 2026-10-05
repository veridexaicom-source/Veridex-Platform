package reconciler

import (
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

func TestStreamDrifted(t *testing.T) {
	base := nats.StreamConfig{
		Name: "DOCUMENT", Subjects: []string{"veridex.document.>"},
		Retention: nats.LimitsPolicy, Storage: nats.FileStorage,
		Replicas: 3, MaxAge: 7 * 24 * time.Hour, MaxBytes: 1 << 30,
		Duplicates: 2 * time.Minute, Discard: nats.DiscardOld,
	}

	if streamDrifted(base, base) {
		t.Fatal("identical config must not drift")
	}
	drifted := base
	drifted.Subjects = []string{"veridex.entity.>"}
	if !streamDrifted(base, drifted) {
		t.Fatal("subject change must drift")
	}
	drifted = base
	drifted.MaxBytes = 2 << 30
	if !streamDrifted(base, drifted) {
		t.Fatal("max_bytes change must drift")
	}
}

func TestConsumerDrifted(t *testing.T) {
	base := nats.ConsumerConfig{
		Durable: "c", DeliverPolicy: nats.DeliverNewPolicy,
		AckPolicy: nats.AckExplicitPolicy, AckWait: 30 * time.Second,
		MaxDeliver: -1, ReplayPolicy: nats.ReplayInstantPolicy,
	}
	if consumerDrifted(base, base) {
		t.Fatal("identical config must not drift")
	}
	drifted := base
	drifted.MaxDeliver = 5
	if !consumerDrifted(base, drifted) {
		t.Fatal("max_deliver change must drift")
	}
	drifted = base
	drifted.AckWait = 60 * time.Second
	if !consumerDrifted(base, drifted) {
		t.Fatal("ack_wait change must drift")
	}
}
