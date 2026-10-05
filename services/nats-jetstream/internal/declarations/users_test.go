package declarations

import (
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

func TestGenerateUsers(t *testing.T) {
	streams := []nats.StreamConfig{
		{Name: "DOCUMENT", Subjects: []string{"veridex.document.>"}},
		{Name: "DEADLETTER", Subjects: []string{"veridex.deadletter.>"}},
	}
	consumers := []ConsumerDecl{
		{Stream: "DEADLETTER", ConsumerConfig: nats.ConsumerConfig{Durable: "operator-replay", AckPolicy: nats.AckExplicitPolicy, AckWait: 30 * time.Second}},
	}
	declared := []UserDecl{
		{User: "deadletter-mover", Publish: []string{"veridex.deadletter.>"}, Subscribe: []string{"_INBOX_deadletter-mover.>"}},
	}

	users, keys, err := GenerateUsers(streams, consumers, declared)
	if err != nil {
		t.Fatalf("GenerateUsers: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("want 2 users (reconciler + declared), got %d", len(users))
	}
	if users[0].User != ReconcilerUser {
		t.Fatalf("first user must be the reconciler, got %q", users[0].User)
	}
	if users[0].Password != "$NATS_RECONCILER_PASSWORD" {
		t.Fatalf("reconciler password ref = %q", users[0].Password)
	}
	// The reconciler must be able to create the DOCUMENT stream.
	if !contains(users[0].Permissions.Publish.Allow, "$JS.API.STREAM.CREATE.DOCUMENT") {
		t.Fatal("reconciler publish list missing STREAM.CREATE.DOCUMENT")
	}
	if users[1].User != "deadletter-mover" || users[1].Password != "$NATS_DEADLETTER_MOVER_PASSWORD" {
		t.Fatalf("declared user wrong: %+v", users[1])
	}
	if len(keys) != 2 || keys[0] != "reconciler-password" || keys[1] != "deadletter-mover-password" {
		t.Fatalf("secret keys wrong: %v", keys)
	}
}

func TestValidateUsers(t *testing.T) {
	streams := []nats.StreamConfig{{Name: "DOCUMENT", Subjects: []string{"veridex.document.>"}}}

	t.Run("reserved name", func(t *testing.T) {
		err := ValidateUsers([]UserDecl{{User: "reconciler"}}, streams)
		if err == nil {
			t.Fatal("expected reserved-name error")
		}
	})
	t.Run("publish not covered", func(t *testing.T) {
		err := ValidateUsers([]UserDecl{{User: "svc", Publish: []string{"veridex.other.>"}}}, streams)
		if err == nil {
			t.Fatal("expected not-covered error")
		}
	})
	t.Run("foreign inbox", func(t *testing.T) {
		err := ValidateUsers([]UserDecl{{User: "svc", Publish: []string{"veridex.document.>"}, Subscribe: []string{"_INBOX_other.>"}}}, streams)
		if err == nil {
			t.Fatal("expected foreign-inbox error")
		}
	})
	t.Run("valid", func(t *testing.T) {
		err := ValidateUsers([]UserDecl{{User: "svc", Publish: []string{"veridex.document.>"}, Subscribe: []string{"_INBOX_svc.>"}}}, streams)
		if err != nil {
			t.Fatalf("expected valid, got %v", err)
		}
	})
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
