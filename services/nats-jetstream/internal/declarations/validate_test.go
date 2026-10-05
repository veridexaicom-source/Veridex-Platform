package declarations

import (
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

func TestValidateStreams(t *testing.T) {
	doc := nats.StreamConfig{
		Name: "DOCUMENT", Subjects: []string{"veridex.document.>"},
		Retention: nats.LimitsPolicy, Storage: nats.FileStorage,
		Replicas: 3, MaxAge: 7 * 24 * time.Hour, MaxBytes: 1 << 30,
		Duplicates: 2 * time.Minute, Discard: nats.DiscardOld,
	}
	file := doc
	file.Name = "FILE"
	file.Subjects = []string{"veridex.file.>"}

	t.Run("valid", func(t *testing.T) {
		if err := ValidateStreams([]nats.StreamConfig{doc, file}); err != nil {
			t.Fatalf("expected valid, got %v", err)
		}
	})
	t.Run("duplicate name", func(t *testing.T) {
		err := ValidateStreams([]nats.StreamConfig{doc, doc})
		if err == nil {
			t.Fatal("expected duplicate-name error")
		}
	})
	t.Run("subject overlap", func(t *testing.T) {
		overlapping := doc
		overlapping.Name = "OTHER"
		overlapping.Subjects = []string{"veridex.>"}
		err := ValidateStreams([]nats.StreamConfig{doc, overlapping})
		if err == nil {
			t.Fatal("expected subject-overlap error")
		}
	})
	t.Run("budget exceeded", func(t *testing.T) {
		huge := doc
		huge.Name = "HUGE"
		huge.Subjects = []string{"veridex.huge.>"}
		huge.MaxBytes = MaxFileStoreBytes // doc already adds 1GiB, so total > budget
		err := ValidateStreams([]nats.StreamConfig{doc, huge})
		if err == nil {
			t.Fatal("expected budget error")
		}
	})
	t.Run("invalid subject", func(t *testing.T) {
		bad := doc
		bad.Name = "BAD"
		bad.Subjects = []string{"veridex..bad"}
		if err := ValidateStreams([]nats.StreamConfig{bad}); err == nil {
			t.Fatal("expected invalid-subject error")
		}
	})
}

func TestValidateConsumers(t *testing.T) {
	doc := nats.StreamConfig{Name: "DOCUMENT", Subjects: []string{"veridex.document.>"}}

	valid := ConsumerDecl{
		Stream: "DOCUMENT",
		ConsumerConfig: nats.ConsumerConfig{
			Durable:       "quarantine",
			DeliverPolicy: nats.DeliverAllPolicy,
			AckPolicy:     nats.AckExplicitPolicy,
			AckWait:       30 * time.Second,
			FilterSubject: "veridex.document.document.quarantined",
			MaxDeliver:    5,
		},
	}

	t.Run("valid", func(t *testing.T) {
		if err := ValidateConsumers([]ConsumerDecl{valid}, []nats.StreamConfig{doc}); err != nil {
			t.Fatalf("expected valid, got %v", err)
		}
	})
	t.Run("unknown stream", func(t *testing.T) {
		bad := valid
		bad.Stream = "NOPE"
		if err := ValidateConsumers([]ConsumerDecl{bad}, []nats.StreamConfig{doc}); err == nil {
			t.Fatal("expected unknown-stream error")
		}
	})
	t.Run("filter not covered", func(t *testing.T) {
		bad := valid
		bad.FilterSubject = "veridex.other.>"
		if err := ValidateConsumers([]ConsumerDecl{bad}, []nats.StreamConfig{doc}); err == nil {
			t.Fatal("expected not-covered error")
		}
	})
	t.Run("explicit ack without ack_wait", func(t *testing.T) {
		bad := valid
		bad.AckWait = 0
		if err := ValidateConsumers([]ConsumerDecl{bad}, []nats.StreamConfig{doc}); err == nil {
			t.Fatal("expected ack_wait error")
		}
	})
}

// TestValidateCommittedDeclarations is the CI lint: it loads the declarations
// committed in Git and fails if any of them is invalid or busts the budget.
func TestValidateCommittedDeclarations(t *testing.T) {
	streams, err := LoadStreams("../../declarations/streams")
	if err != nil {
		t.Fatalf("load committed streams: %v", err)
	}
	if err := ValidateStreams(streams); err != nil {
		t.Fatalf("committed stream declarations invalid: %v", err)
	}
	consumers, err := LoadConsumers("../../declarations/consumers")
	if err != nil {
		t.Fatalf("load committed consumers: %v", err)
	}
	if err := ValidateConsumers(consumers, streams); err != nil {
		t.Fatalf("committed consumer declarations invalid: %v", err)
	}
	users, err := LoadUsers("../../declarations/users")
	if err != nil {
		t.Fatalf("load committed users: %v", err)
	}
	if _, _, err := GenerateUsers(streams, consumers, users); err != nil {
		t.Fatalf("committed user declarations invalid: %v", err)
	}
}
