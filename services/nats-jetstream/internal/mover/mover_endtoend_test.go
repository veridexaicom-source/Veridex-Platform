package mover

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	"github.com/veridexaicom-source/veridex-platform/services/nats-jetstream/internal/declarations"
)

func advSrvUsers(t *testing.T, in []declarations.NATSUser) []*server.User {
	out := make([]*server.User, 0, len(in))
	for _, u := range in {
		out = append(out, &server.User{
			Username: u.User, Password: "p",
			Permissions: &server.Permissions{
				Publish:   &server.SubjectPermission{Allow: u.Permissions.Publish.Allow},
				Subscribe: &server.SubjectPermission{Allow: u.Permissions.Subscribe.Allow},
			},
		})
	}
	return out
}

// TestMoverEndToEnd runs the mover's real code path as the generated
// deadletter-mover user against a real server, with a real max_deliveries
// advisory produced by the server.
func TestMoverEndToEnd(t *testing.T) {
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
	t.Logf("mover publish allow: %v", users[1].Permissions.Publish.Allow)

	su := advSrvUsers(t, users)
	su = append(su, &server.User{Username: "admin", Password: "p", Permissions: &server.Permissions{
		Publish: &server.SubjectPermission{Allow: []string{">"}}, Subscribe: &server.SubjectPermission{Allow: []string{">"}},
	}})
	opts := &server.Options{JetStream: true, StoreDir: t.TempDir(), Host: "127.0.0.1", Port: -1, Users: su}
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

	// admin creates streams (replicas forced to 1) and consumers
	admin, err := nats.Connect(s.ClientURL(), nats.UserInfo("admin", "p"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	ajs, _ := admin.JetStream(nats.MaxWait(5 * time.Second))
	for i := range streams {
		if _, err := ajs.AddStream(&streams[i]); err != nil {
			t.Fatalf("add stream %s: %v", streams[i].Name, err)
		}
	}
	for i := range consumers {
		if _, err := ajs.AddConsumer(consumers[i].Stream, &consumers[i].ConsumerConfig); err != nil {
			t.Fatalf("add consumer: %v", err)
		}
	}

	// A consumer on DOCUMENT with max_deliver 1 that never acks -> advisory.
	_, err = ajs.AddConsumer("DOCUMENT", &nats.ConsumerConfig{
		Durable: "victim", DeliverPolicy: nats.DeliverAllPolicy, AckPolicy: nats.AckExplicitPolicy,
		AckWait: time.Second, MaxDeliver: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ajs.Publish("veridex.document.document.quarantined", []byte("payload")); err != nil {
		t.Fatal(err)
	}
	vsub, err := ajs.PullSubscribe("", "victim", nats.BindStream("DOCUMENT"))
	if err != nil {
		t.Fatal(err)
	}
	msgs, err := vsub.Fetch(1, nats.MaxWait(3*time.Second))
	if err != nil || len(msgs) == 0 {
		t.Fatalf("victim fetch: %v %d", err, len(msgs))
	}
	// do not ack; wait for ack_wait to expire and the advisory to fire
	time.Sleep(3 * time.Second)

	ainfo, err := ajs.StreamInfo("ADVISORIES")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ADVISORIES msgs=%d", ainfo.State.Msgs)
	if ainfo.State.Msgs == 0 {
		t.Fatalf("real max_deliveries advisory never landed in ADVISORIES")
	}

	// Now run the mover as the deadletter-mover user.
	mc, err := nats.Connect(s.ClientURL(), nats.UserInfo("deadletter-mover", "p"), nats.CustomInboxPrefix("_INBOX_deadletter-mover"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mc.Close)
	mjs, err := mc.JetStream(nats.MaxWait(5 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	sub, err := mjs.PullSubscribe("", "deadletter-mover", nats.BindStream("ADVISORIES"))
	if err != nil {
		t.Fatalf("MOVER CANNOT BIND: %v", err)
	}
	got, err := sub.Fetch(32, nats.MaxWait(3*time.Second))
	if err != nil {
		t.Fatalf("MOVER CANNOT FETCH: %v", err)
	}
	t.Logf("mover fetched %d advisories", len(got))
	for _, g := range got {
		var raw map[string]any
		_ = json.Unmarshal(g.Data, &raw)
		t.Logf("RAW ADVISORY DATA=%s decoded=%v subject=%s", string(g.Data), raw, g.Subject)
		t.Logf("coded advisoryTypeMaxDeliveries=%q matchesPayloadType=%v", advisoryTypeMaxDeliveries, raw["type"] == advisoryTypeMaxDeliveries)
	}
	names := make([]string, 0, len(streams))
	for _, s := range streams {
		names = append(names, s.Name)
	}
	m := New(mjs, nil, names)
	for _, g := range got {
		if err := m.handle(context.Background(), g); err != nil {
			t.Fatalf("HANDLE FAILED: %v", err)
		}
		if err := g.Ack(); err != nil {
			t.Fatalf("ack: %v", err)
		}
	}
	dl, err := ajs.StreamInfo("DEADLETTER")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("DEADLETTER msgs=%d", dl.State.Msgs)
	if dl.State.Msgs == 0 {
		t.Fatalf("nothing reached DEADLETTER")
	}
	m0, err := ajs.GetMsg("DEADLETTER", 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("DL subject=%s data=%q hdr=%v", m0.Subject, string(m0.Data), m0.Header)
}
