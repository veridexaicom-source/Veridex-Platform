package drill

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/declarations"
	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/mover"
)

// env is an embedded server holding the committed declarations (replicas
// forced to 1), the generated users, and a gate14-like driver with full
// rights. mutate may loosen a generated user to prove the drill notices.
type env struct {
	url     string
	streams []nats.StreamConfig
}

func newEnv(t *testing.T, mutate func(u *server.User)) *env {
	t.Helper()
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
	declared, err := declarations.LoadUsers("../../declarations/users")
	if err != nil {
		t.Fatal(err)
	}
	users, _, err := declarations.GenerateUsers(streams, consumers, declared)
	if err != nil {
		t.Fatal(err)
	}
	var su []*server.User
	for _, u := range users {
		x := &server.User{Username: u.User, Password: "p", Permissions: &server.Permissions{
			Publish:   &server.SubjectPermission{Allow: u.Permissions.Publish.Allow},
			Subscribe: &server.SubjectPermission{Allow: u.Permissions.Subscribe.Allow},
		}}
		if mutate != nil {
			mutate(x)
		}
		su = append(su, x)
	}
	// No Permissions: like gate14 in the live APP account.
	su = append(su, &server.User{Username: "driver", Password: "p"})
	s, err := server.NewServer(&server.Options{JetStream: true, StoreDir: t.TempDir(), Host: "127.0.0.1", Port: -1, Users: su})
	if err != nil {
		t.Fatal(err)
	}
	go s.Start()
	if !s.ReadyForConnections(10 * time.Second) {
		s.Shutdown()
		t.Fatal("not ready")
	}
	t.Cleanup(s.Shutdown)

	nc, err := nats.Connect(s.ClientURL(), nats.UserInfo("driver", "p"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	js, _ := nc.JetStream(nats.MaxWait(5 * time.Second))
	for i := range streams {
		if _, err := js.AddStream(&streams[i]); err != nil {
			t.Fatalf("add stream %s: %v", streams[i].Name, err)
		}
	}
	for i := range consumers {
		if _, err := js.AddConsumer(consumers[i].Stream, &consumers[i].ConsumerConfig); err != nil {
			t.Fatalf("add consumer: %v", err)
		}
	}
	return &env{url: s.ClientURL(), streams: streams}
}

// startMover runs the real mover as the generated deadletter-mover user.
func (e *env) startMover(t *testing.T) {
	t.Helper()
	nc, err := nats.Connect(e.url, nats.UserInfo("deadletter-mover", "p"), nats.CustomInboxPrefix("_INBOX_deadletter-mover"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	js, err := nc.JetStream(nats.MaxWait(5 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(e.streams))
	for _, s := range e.streams {
		names = append(names, s.Name)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = mover.New(js, nil, names).Run(ctx) }()
}

func (e *env) run(t *testing.T, runID string) ([]Result, string) {
	t.Helper()
	var out bytes.Buffer
	res := Run(context.Background(), Config{
		URL:            e.url,
		Driver:         Creds{"driver", "p"},
		Mover:          Creds{"deadletter-mover", "p"},
		Reconciler:     Creds{"reconciler", "p"},
		RunID:          runID,
		AckWait:        time.Second,
		DeadLetterWait: 15 * time.Second,
		RefusalWait:    2 * time.Second,
	}, &out)
	t.Log(out.String())
	return res, out.String()
}

func byCheck(res []Result) map[string]Result {
	m := map[string]Result{}
	for _, r := range res {
		m[r.Check] = r
	}
	return m
}

// The committed declarations, generated users and real mover pass every check,
// and the drill leaves nothing behind.
func TestDrillPassesAgainstGeneratedUsers(t *testing.T) {
	e := newEnv(t, nil)
	e.startMover(t)
	res, out := e.run(t, "first")
	if !Passed(res) || !strings.HasSuffix(strings.TrimSpace(out), "RESULT PASS") {
		t.Fatal("drill failed against the committed declarations")
	}
	want := []string{
		"preflight", "deadletter.max_deliver", "deadletter.term", "deadletter.acked_not_copied",
		"mover.control", "mover.publish_other_stream", "mover.stream_create", "mover.stream_delete_deadletter",
		"mover.stream_purge_deadletter", "mover.msg_delete_deadletter", "mover.consumer_create",
		"mover.consumer_delete_own", "mover.subscribe_shared_inbox", "mover.subscribe_reconciler_inbox",
		"mover.subscribe_events", "reconciler.control", "reconciler.publish_event",
		"reconciler.stream_create_undeclared", "reconciler.stream_delete", "reconciler.stream_purge",
		"reconciler.msg_get", "reconciler.consumer_create_undeclared", "reconciler.consumer_create_legacy_durable",
		"reconciler.consumer_create_ephemeral", "reconciler.consumer_delete_mover",
		"reconciler.subscribe_mover_inbox", "reconciler.subscribe_advisories",
		"auth.wrong_password", "auth.anonymous", "cleanup",
	}
	got := byCheck(res)
	for _, w := range want {
		if got[w].Result != "PASS" {
			t.Errorf("check %s missing or not PASS: %+v", w, got[w])
		}
	}

	// Nothing left behind: drill consumers gone, DOCUMENT/DEADLETTER/ADVISORIES empty.
	nc, err := nats.Connect(e.url, nats.UserInfo("driver", "p"))
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	js, _ := nc.JetStream()
	for _, c := range append(drillConsumers, evilDurable) {
		if _, err := js.ConsumerInfo(docStream, c); err == nil {
			t.Errorf("consumer %s left behind", c)
		}
	}
	for _, s := range []string{docStream, dlStream, advStream} {
		si, err := js.StreamInfo(s)
		if err != nil {
			t.Fatal(err)
		}
		if si.State.Msgs != 0 {
			t.Errorf("%s holds %d messages after cleanup", s, si.State.Msgs)
		}
	}
	// A second run passes too (stale-consumer removal, fresh msg ids).
	if res2, _ := e.run(t, "second"); !Passed(res2) {
		t.Fatal("second run failed")
	}
	// Reusing a run ID inside the duplicate window must fail, not pass on an
	// old sequence.
	res3, _ := e.run(t, "second")
	if Passed(res3) || byCheck(res3)["deadletter.max_deliver"].Result != "FAIL" {
		t.Fatal("reused run ID was not caught")
	}
}

// With no mover running, both dead-letter checks must fail, never pass.
func TestDrillFailsWithoutMover(t *testing.T) {
	e := newEnv(t, nil)
	res, out := e.run(t, "nomover")
	got := byCheck(res)
	for _, c := range []string{"deadletter.max_deliver", "deadletter.term"} {
		if got[c].Result != "FAIL" {
			t.Errorf("%s = %+v without a mover, want FAIL", c, got[c])
		}
	}
	if got["deadletter.acked_not_copied"].Result != "PASS" {
		t.Errorf("acked control should still pass: %+v", got["deadletter.acked_not_copied"])
	}
	if Passed(res) || !strings.HasSuffix(strings.TrimSpace(out), "RESULT FAIL") {
		t.Fatal("overall result must be FAIL")
	}
}

// Loosened users: every refusal that the loosening permits must FAIL, and the
// drill must still clean up what the "attack" created.
func TestDrillFailsWhenPermissionsLoose(t *testing.T) {
	e := newEnv(t, func(u *server.User) {
		if u.Username == "deadletter-mover" || u.Username == "reconciler" {
			u.Permissions.Publish.Allow = append(u.Permissions.Publish.Allow, ">")
			u.Permissions.Subscribe.Allow = append(u.Permissions.Subscribe.Allow, ">")
		}
	})
	e.startMover(t)
	res, _ := e.run(t, "loose")
	got := byCheck(res)
	for _, c := range []string{
		"mover.publish_other_stream", "mover.stream_create", "mover.stream_delete_deadletter",
		"mover.consumer_create", "mover.subscribe_shared_inbox", "mover.subscribe_reconciler_inbox",
		"mover.subscribe_events", "reconciler.publish_event", "reconciler.stream_create_undeclared",
		"reconciler.consumer_create_undeclared", "reconciler.consumer_delete_mover",
		"reconciler.subscribe_mover_inbox", "reconciler.subscribe_advisories",
	} {
		if got[c].Result != "FAIL" {
			t.Errorf("%s = %+v with loosened permissions, want FAIL", c, got[c])
		}
	}
	if Passed(res) {
		t.Fatal("overall result must be FAIL")
	}
}

// A wrong mover password must make the mover control fail, not let the
// refusal checks pass on a dead connection.
func TestDrillControlCatchesBadLogin(t *testing.T) {
	e := newEnv(t, nil)
	e.startMover(t)
	var out bytes.Buffer
	res := Run(context.Background(), Config{
		URL: e.url, Driver: Creds{"driver", "p"}, Mover: Creds{"deadletter-mover", "wrong"},
		Reconciler: Creds{"reconciler", "p"}, RunID: "badlogin",
		AckWait: time.Second, DeadLetterWait: 15 * time.Second, RefusalWait: 2 * time.Second,
	}, &out)
	got := byCheck(res)
	if got["mover.control.connect"].Result != "FAIL" {
		t.Fatalf("bad mover login not caught: %s", out.String())
	}
	for _, r := range res {
		if strings.HasPrefix(r.Check, "mover.") && r.Check != "mover.control.connect" {
			t.Errorf("mover refusal check ran on a failed login: %+v", r)
		}
	}
	if Passed(res) {
		t.Fatal("overall result must be FAIL")
	}
}
