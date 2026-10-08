package outbox

// Relay tests (plan D4; gates EG2, EG3, EG4, EG6, EG7 and parked-row
// handling) against real PostgreSQL 18 (OUTBOX_TEST_DATABASE_URL, as in
// db_test.go) and an embedded nats-server 2.14.7. The relay logs in as a
// generated-style user: it may publish only its own subjects and subscribe
// only to its own inbox.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const relayUser = "outbox-relay-t"

type natsEnv struct {
	url   string
	admin jetstream.JetStream
}

func newNATS(t *testing.T) *natsEnv { return newNATSDup(t, 2*time.Minute) }

// newNATSDup starts the server; DOCUMENT gets the given duplicate window and
// a 1 h max_age (a duplicate window may not exceed max_age).
func newNATSDup(t *testing.T, dup time.Duration) *natsEnv {
	t.Helper()
	opts := &server.Options{
		JetStream: true, StoreDir: t.TempDir(), Host: "127.0.0.1", Port: -1,
		Users: []*server.User{
			{Username: "admin", Password: "p"},
			{Username: relayUser, Password: "p", Permissions: &server.Permissions{
				// Like a generated per-service user: its own event subjects
				// (veridex.refused.> deliberately missing), its own inbox.
				Publish:   &server.SubjectPermission{Allow: []string{"veridex.document.>", "veridex.nostream.>"}},
				Subscribe: &server.SubjectPermission{Allow: []string{"_INBOX_" + relayUser + ".>"}},
			}},
		},
	}
	s, err := server.NewServer(opts)
	if err != nil {
		t.Fatal(err)
	}
	go s.Start()
	if !s.ReadyForConnections(10 * time.Second) {
		s.Shutdown()
		t.Fatal("nats-server not ready")
	}
	t.Cleanup(s.Shutdown)
	nc, err := nats.Connect(s.ClientURL(), nats.UserInfo("admin", "p"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for name, subj := range map[string]string{"DOCUMENT": "veridex.document.>", "REFUSED": "veridex.refused.>"} {
		if _, err := js.CreateStream(ctx, jetstream.StreamConfig{Name: name, Subjects: []string{subj}, Duplicates: dup, MaxAge: time.Hour, Storage: jetstream.FileStorage}); err != nil {
			t.Fatal(err)
		}
	}
	return &natsEnv{url: s.ClientURL(), admin: js}
}

// relayPool connects to the test database as the relay role.
func (e *dbEnv) relayPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(e.url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, "SET ROLE "+e.roles.Relay)
		return err
	}
	p, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

// insertRows adds n rows on veridex.<aggregate>.x as the owner (fast bulk
// insert; the app policy's time bound does not apply to the owner).
func (e *dbEnv) insertRows(t *testing.T, aggregate string, n int) {
	t.Helper()
	sql := fmt.Sprintf(`SET ROLE %s;
INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data)
SELECT uuidv7(), gen_random_uuid(), '%s', gen_random_uuid(), 'x', 'veridex.%s.x', jsonb_build_object('n', g)
FROM generate_series(1, %d) g;
RESET ROLE;`, e.owner, aggregate, aggregate, n)
	if _, err := e.conn.Exec(context.Background(), sql); err != nil {
		t.Fatal(err)
	}
}

func (e *dbEnv) count(t *testing.T, where string) int {
	t.Helper()
	var n int
	if err := e.conn.QueryRow(context.Background(), "SELECT count(*) FROM public.outbox WHERE "+where).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func (e *dbEnv) newRelay(t *testing.T, n *natsEnv, tweak func(*RelayConfig)) *Relay {
	t.Helper()
	cfg := RelayConfig{
		DB: e.relayPool(t), NATSURL: n.url, NATSUser: relayUser, NATSPassword: "p", Logger: quietLogger(),
		Lease: time.Second, BackoffCap: time.Second, BackoffJitter: 500 * time.Millisecond, Idle: 50 * time.Millisecond,
	}
	if tweak != nil {
		tweak(&cfg)
	}
	r, err := NewRelay(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// runUntil runs relays until cond holds or the deadline passes, then stops
// them cleanly.
func runUntil(t *testing.T, deadline time.Duration, cond func() bool, relays ...*Relay) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{}, len(relays))
	for _, r := range relays {
		go func(r *Relay) { _ = r.Run(ctx); done <- struct{}{} }(r)
	}
	end := time.Now().Add(deadline)
	for !cond() {
		if time.Now().After(end) {
			cancel()
			for range relays {
				<-done
			}
			t.Fatalf("condition not met within %s", deadline)
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	for range relays {
		<-done
	}
}

// streamIDs returns every Nats-Msg-Id in a stream and the message count.
func (n *natsEnv) streamIDs(t *testing.T, stream string) (map[string]int, int) {
	t.Helper()
	ctx := context.Background()
	s, err := n.admin.Stream(ctx, stream)
	if err != nil {
		t.Fatal(err)
	}
	info, err := s.Info(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]int{}
	total := int(info.State.Msgs)
	if total == 0 {
		return ids, 0
	}
	c, err := s.OrderedConsumer(ctx, jetstream.OrderedConsumerConfig{})
	if err != nil {
		t.Fatal(err)
	}
	for read := 0; read < total; {
		batch, err := c.Fetch(1000, jetstream.FetchMaxWait(5*time.Second))
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		for m := range batch.Messages() {
			ids[m.Headers().Get(nats.MsgIdHdr)]++
			got++
		}
		if got == 0 {
			t.Fatalf("read %d of %d messages", read, total)
		}
		read += got
	}
	return ids, total
}

// EG2: every committed row is published at least once, across 20 crashes.
// Every retry lands inside the duplicate window, so the stream also holds
// exactly one copy per id.
func TestRelayPublishesAllAcrossCrashes(t *testing.T) {
	e := newDBEnv(t)
	n := newNATS(t)
	e.insertRows(t, "document", 10000)
	for i := 0; i < 20; i++ {
		r := e.newRelay(t, n, nil)
		r.crashOnStop = true
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { _ = r.Run(ctx); close(done) }()
		time.Sleep(time.Duration(20+rand.IntN(150)) * time.Millisecond)
		cancel()
		<-done
	}
	r := e.newRelay(t, n, nil)
	runUntil(t, 2*time.Minute, func() bool { return e.count(t, "published_at IS NULL") == 0 }, r)

	ids, total := n.streamIDs(t, "DOCUMENT")
	if len(ids) != 10000 || total != 10000 {
		t.Fatalf("stream: %d distinct ids, %d messages; want 10000 and 10000", len(ids), total)
	}
	var dbIDs []string
	rows, err := e.conn.Query(context.Background(), "SELECT id::text FROM public.outbox")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var s string
		_ = rows.Scan(&s)
		dbIDs = append(dbIDs, s)
	}
	rows.Close()
	for _, id := range dbIDs {
		if ids[id] != 1 {
			t.Fatalf("id %s appears %d times in the stream", id, ids[id])
		}
	}
}

// The envelope matches the row exactly.
func TestRelayEnvelope(t *testing.T) {
	e := newDBEnv(t)
	n := newNATS(t)
	tenant := uuid.New()
	id := e.writeRow(t, tenant)
	r := e.newRelay(t, n, nil)
	runUntil(t, 30*time.Second, func() bool { return e.count(t, "published_at IS NULL") == 0 }, r)

	s, _ := n.admin.Stream(context.Background(), "DOCUMENT")
	raw, err := s.GetLastMsgForSubject(context.Background(), "veridex.document.document.quarantined")
	if err != nil {
		t.Fatal(err)
	}
	if raw.Header.Get(nats.MsgIdHdr) != id.String() || raw.Header.Get("Veridex-Tenant-Id") != tenant.String() || raw.Header.Get("Veridex-Envelope-Version") != "1" {
		t.Fatalf("headers %v", raw.Header)
	}
	var env map[string]any
	if err := json.Unmarshal(raw.Data, &env); err != nil {
		t.Fatal(err)
	}
	var occurred time.Time
	var aggID uuid.UUID
	if err := e.conn.QueryRow(context.Background(), "SELECT occurred_at, aggregate_id FROM public.outbox WHERE id = $1", id).Scan(&occurred, &aggID); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"envelope_version": float64(1), "id": id.String(), "tenant_id": tenant.String(), "aggregate_type": "document",
		"aggregate_id": aggID.String(), "event_type": "document.quarantined", "occurred_at": occurred.UTC().Format(time.RFC3339Nano),
	}
	for k, v := range want {
		if env[k] != v {
			t.Errorf("envelope %s = %v, want %v", k, env[k], v)
		}
	}
	if d, ok := env["data"].(map[string]any); !ok || d["level"] != "internal" {
		t.Errorf("envelope data %v", env["data"])
	}
}

// EG3: a stored publish whose ack was lost is recognised by its Nats-Msg-Id
// and marked published through a Duplicate ack, with no second copy.
func TestRelayDuplicateAck(t *testing.T) {
	e := newDBEnv(t)
	n := newNATS(t)
	e.insertRows(t, "document", 50)
	rows, err := e.conn.Query(context.Background(), "SELECT id::text FROM public.outbox")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for rows.Next() {
		var s string
		_ = rows.Scan(&s)
		ids = append(ids, s)
	}
	rows.Close()
	for _, id := range ids {
		if _, err := n.admin.Publish(context.Background(), "veridex.document.x", []byte("pre"), jetstream.WithMsgID(id)); err != nil {
			t.Fatal(err)
		}
	}
	r := e.newRelay(t, n, nil)
	runUntil(t, 30*time.Second, func() bool { return e.count(t, "published_at IS NULL") == 0 }, r)
	if st := r.Stats(); st.Duplicates != 50 {
		t.Errorf("duplicate acks %d, want 50", st.Duplicates)
	}
	if _, total := n.streamIDs(t, "DOCUMENT"); total != 50 {
		t.Errorf("stream holds %d messages, want 50", total)
	}
}

// EG4: two relays on one table never publish the same row in a run with no
// crash and no timeout, and skip none.
func TestRelayTwoRelaysNoDoubles(t *testing.T) {
	e := newDBEnv(t)
	n := newNATS(t)
	e.insertRows(t, "document", 10000)
	a, b := e.newRelay(t, n, nil), e.newRelay(t, n, nil)
	runUntil(t, 2*time.Minute, func() bool { return e.count(t, "published_at IS NULL") == 0 }, a, b)
	sa, sb := a.Stats(), b.Stats()
	if sa.Attempts+sb.Attempts != 10000 {
		t.Errorf("publish attempts %d + %d, want 10000 in total", sa.Attempts, sb.Attempts)
	}
	if sa.Duplicates+sb.Duplicates != 0 || sa.Timeouts+sb.Timeouts != 0 {
		t.Errorf("duplicates %d, timeouts %d; want 0", sa.Duplicates+sb.Duplicates, sa.Timeouts+sb.Timeouts)
	}
	if sa.Attempts == 0 || sb.Attempts == 0 {
		t.Logf("note: one relay did all the work (a=%d b=%d)", sa.Attempts, sb.Attempts)
	}
	if ids, total := n.streamIDs(t, "DOCUMENT"); len(ids) != 10000 || total != 10000 {
		t.Errorf("stream: %d ids, %d messages", len(ids), total)
	}
}

// EG6: a subject with no stream never loses a row; it publishes once the
// stream exists.
func TestRelayMissingStream(t *testing.T) {
	e := newDBEnv(t)
	n := newNATS(t)
	e.insertRows(t, "nostream", 30)
	r := e.newRelay(t, n, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = r.Run(ctx); close(done) }()
	deadline := time.Now().Add(30 * time.Second)
	for e.count(t, "last_error_class = 'no_stream'") < 30 {
		if time.Now().After(deadline) {
			cancel()
			<-done
			t.Fatalf("rows with class no_stream: %d, want 30", e.count(t, "last_error_class = 'no_stream'"))
		}
		time.Sleep(100 * time.Millisecond)
	}
	if got := e.count(t, "published_at IS NOT NULL"); got != 0 {
		t.Fatalf("%d rows marked published with no stream", got)
	}
	if _, err := n.admin.CreateStream(context.Background(), jetstream.StreamConfig{Name: "NOSTREAM", Subjects: []string{"veridex.nostream.>"}, Duplicates: 2 * time.Minute}); err != nil {
		t.Fatal(err)
	}
	for e.count(t, "published_at IS NULL") > 0 {
		if time.Now().After(deadline.Add(60 * time.Second)) {
			cancel()
			<-done
			t.Fatalf("%d rows still unpublished after the stream was added", e.count(t, "published_at IS NULL"))
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	<-done
	if r.Stats().NoStream == 0 {
		t.Error("no_stream not counted")
	}
	if _, total := n.streamIDs(t, "NOSTREAM"); total != 30 {
		t.Errorf("NOSTREAM holds %d, want 30", total)
	}
}

// EG7: refused publishes neither stall the publisher nor starve good rows.
// More than 4,000 rows on a subject the relay user may not publish, inserted
// first, then 100 good rows. Production timeouts and breaker settings.
func TestRelayRefusedDoesNotStarve(t *testing.T) {
	e := newDBEnv(t)
	n := newNATS(t)
	e.insertRows(t, "refused", 4100)
	time.Sleep(10 * time.Millisecond)
	e.insertRows(t, "document", 100)
	r := e.newRelay(t, n, func(c *RelayConfig) {
		c.AckTimeout, c.Lease, c.BackoffCap, c.BackoffJitter, c.Idle = 0, 0, 0, 0, 0 // plan defaults
	})
	start := time.Now()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = r.Run(ctx); close(done) }()
	for e.count(t, "subject = 'veridex.document.x' AND published_at IS NULL") > 0 {
		if time.Since(start) > 30*time.Second {
			cancel()
			<-done
			t.Fatalf("good rows not published within 30 s: %d left; stats %+v", e.count(t, "subject = 'veridex.document.x' AND published_at IS NULL"), r.Stats())
		}
		time.Sleep(100 * time.Millisecond)
	}
	took := time.Since(start)
	// Let the first wave of refused publishes time out and be recorded.
	time.Sleep(7 * time.Second)
	open := r.OpenBreakers()
	cancel()
	<-done
	st := r.Stats()
	t.Logf("good rows published in %s; stats %+v; open breakers %v", took, st, open)
	if got := e.count(t, "subject = 'veridex.refused.x' AND published_at IS NOT NULL"); got != 0 {
		t.Errorf("%d refused rows marked published", got)
	}
	if e.count(t, "subject = 'veridex.refused.x' AND last_error_class = 'timeout'") == 0 {
		t.Error("no refused row recorded with class timeout")
	}
	if st.PermissionViolations == 0 {
		t.Error("permission violations not counted")
	}
	if st.PendingMismatches != 0 {
		t.Errorf("pending mismatches %d", st.PendingMismatches)
	}
	if st.BreakerOpens == 0 || len(open) != 1 || open[0] != "veridex.refused.x" {
		t.Errorf("breaker: opens %d, open %v; want veridex.refused.x open", st.BreakerOpens, open)
	}
}

// Parked rows are never claimed.
func TestRelaySkipsParkedRows(t *testing.T) {
	e := newDBEnv(t)
	n := newNATS(t)
	id := e.writeRow(t, uuid.New())
	if err := e.as(t, e.alice, e.roles.Operator, uuid.Nil, true, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), "SELECT public.outbox_park($1, 'hold', 'INC-2')", id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	e.insertRows(t, "document", 5)
	r := e.newRelay(t, n, nil)
	runUntil(t, 30*time.Second, func() bool { return e.count(t, "published_at IS NULL AND parked_at IS NULL") == 0 }, r)
	if e.count(t, fmt.Sprintf("id = '%s' AND published_at IS NULL AND attempt_count = 0", id)) != 1 {
		t.Error("the parked row was claimed or published")
	}
}

func TestRelayConfigGuard(t *testing.T) {
	for _, c := range []RelayConfig{
		{},
		{DB: &pgxpool.Pool{}, NATSURL: "x"},
		{DB: &pgxpool.Pool{}, NATSURL: "x", NATSUser: "u", Lease: 3 * time.Minute},
		{DB: &pgxpool.Pool{}, NATSURL: "x", NATSUser: "u", BackoffCap: 2 * time.Minute, BackoffJitter: time.Second},
	} {
		if err := c.defaults(); err == nil {
			t.Errorf("config %+v accepted", c)
		}
	}
}
