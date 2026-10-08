package outbox

// Plan D5 (EG9), D9 (EG11) and D14 (EG15, EG17).

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/veridexaicom-source/veridex-platform/packages/go/outbox/internal/fixtureconsumer"
)

// ---- D5 retention (EG9) ----

func TestRetentionSweep(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	ins := func(n int, occurredAgo, publishedAgo, parked string) {
		t.Helper()
		pub := "NULL"
		if publishedAgo != "" {
			pub = "clock_timestamp() - interval '" + publishedAgo + "'"
		}
		park := "NULL"
		if parked != "" {
			park = "clock_timestamp()"
		}
		sql := `SET ROLE ` + e.owner + `;
INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data, occurred_at, published_at, parked_at)
SELECT uuidv7(-interval '` + occurredAgo + `'), gen_random_uuid(), 'document', gen_random_uuid(), 'x', 'veridex.document.x', '{}',
       clock_timestamp() - interval '` + occurredAgo + `', ` + pub + `, ` + park + `
FROM generate_series(1, ` + strconv.Itoa(n) + `);
RESET ROLE;`
		if _, err := e.conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	ins(5, "9 days", "8 days", "")     // past retention: deleted
	ins(3, "7 days", "6 days", "")     // published, inside retention: kept
	ins(2, "9 days", "", "")           // unpublished, old: kept
	ins(2, "9 days", "", "parked")     // parked, old: kept
	ins(1, "1 minute", "1 second", "") // just published: kept

	pool := e.relayPool(t)
	n, err := SweepOnce(ctx, pool, 2) // batch smaller than the backlog
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("deleted %d, want 5", n)
	}
	if got := e.count(t, "true"); got != 8 {
		t.Fatalf("%d rows left, want 8", got)
	}
	if e.count(t, "published_at IS NULL") != 4 {
		t.Fatal("an unpublished or parked row was deleted")
	}
	if n, err := SweepOnce(ctx, pool, 100); err != nil || n != 0 {
		t.Fatalf("second sweep deleted %d (%v), want 0", n, err)
	}

	// RunRetention sweeps at once and stops with its context.
	ins(1, "10 days", "9 days", "")
	rctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { RunRetention(rctx, pool, time.Hour, quietLogger()); close(done) }()
	deadline := time.Now().Add(10 * time.Second)
	for e.count(t, "published_at < clock_timestamp() - interval '7 days'") > 0 {
		if time.Now().After(deadline) {
			t.Fatal("RunRetention did not sweep at start")
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	<-done
}

// ---- D9 subject and permission check (EG11) ----

func TestSubjectMatches(t *testing.T) {
	cases := []struct {
		pattern, subject string
		want             bool
	}{
		{"veridex.document.>", "veridex.document.document.quarantined", true},
		{"veridex.document.>", "veridex.document", false},
		{"veridex.document.>", "veridex.documents.x", false},
		{"veridex.*.x", "veridex.document.x", true},
		{"veridex.*.x", "veridex.document.y.x", false},
		{"veridex.document.document.quarantined", "veridex.document.document.quarantined", true},
		{"veridex.document.document.quarantined", "veridex.document.document", false},
		{">", "veridex.a", true},
	}
	for _, c := range cases {
		if got := subjectMatches(c.pattern, c.subject); got != c.want {
			t.Errorf("match(%q, %q) = %v, want %v", c.pattern, c.subject, got, c.want)
		}
	}
}

func TestCheckSubjects(t *testing.T) {
	streams := []StreamDecl{{Name: "DOCUMENT", Subjects: []string{"veridex.document.>"}}, {Name: "FILE", Subjects: []string{"veridex.file.>"}}}
	users := []UserDecl{
		{User: "svc", Publish: []string{"veridex.document.document.quarantined", "veridex.file.file.created"}},
		{User: "other", Publish: []string{"veridex.file.file.deleted"}},
	}
	good := []string{"veridex.document.document.quarantined", "veridex.file.file.created"}
	if err := CheckSubjects(good, "svc", streams, users); err != nil {
		t.Fatalf("good fixture failed: %v", err)
	}
	bad := map[string]struct {
		subjects []string
		user     string
		streams  []StreamDecl
		users    []UserDecl
		reason   string
	}{
		"missing stream":   {[]string{"veridex.nothing.x"}, "svc", streams, append(users, UserDecl{User: "x"}), "no declared stream"},
		"overlap":          {good, "svc", append(streams, StreamDecl{Name: "DUP", Subjects: []string{"veridex.document.document.>"}}), users, "held by 2 streams"},
		"not in user":      {[]string{"veridex.document.document.uploaded"}, "svc", streams, users, "not in user"},
		"in two users":     {good, "svc", streams, append(users, UserDecl{User: "greedy", Publish: []string{"veridex.document.>"}}), `also publishable by user "greedy"`},
		"undeclared user":  {good, "nobody", streams, users, "is not declared"},
		"wildcard subject": {[]string{"veridex.document.>"}, "svc", streams, users, "not a concrete"},
	}
	for name, c := range bad {
		err := CheckSubjects(c.subjects, c.user, c.streams, c.users)
		if err == nil || !strings.Contains(err.Error(), c.reason) {
			t.Errorf("%s: want error containing %q, got %v", name, c.reason, err)
		}
	}
}

const repoDeclarations = "../../../services/nats-jetstream/declarations"

// The committed declarations parse, and the one declared publishing user
// passes for its own subject.
func TestCheckSubjectsRealDeclarations(t *testing.T) {
	streams, users, err := LoadDeclarations(repoDeclarations)
	if err != nil {
		t.Fatal(err)
	}
	if len(streams) < 8 {
		t.Fatalf("loaded %d streams", len(streams))
	}
	if err := CheckSubjects([]string{"veridex.deadletter.DOCUMENT.1"}, "deadletter-mover", streams, users); err != nil {
		t.Fatalf("deadletter-mover: %v", err)
	}
	if err := CheckSubjects([]string{"veridex.document.document.quarantined"}, "deadletter-mover", streams, users); err == nil {
		t.Fatal("deadletter-mover may not publish document events")
	}
}

// The CLI's exit codes: 0 good, 1 violation, 2 usage.
func TestCheckSubjectsCLI(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "check-subjects")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, "./cmd/check-subjects").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	run := func(args ...string) int {
		cmd := exec.Command(bin, args...)
		err := cmd.Run()
		if cmd.ProcessState == nil {
			t.Fatalf("could not start %s: %v", bin, err)
		}
		return cmd.ProcessState.ExitCode()
	}
	good := write("good.txt", "# comment\nveridex.deadletter.DOCUMENT.1\n")
	bad := write("bad.txt", "veridex.document.document.quarantined\n")
	empty := write("empty.txt", "\n")
	if c := run("-declarations", repoDeclarations, "-user", "deadletter-mover", "-subjects", good); c != 0 {
		t.Errorf("good: exit %d", c)
	}
	if c := run("-declarations", repoDeclarations, "-user", "deadletter-mover", "-subjects", bad); c != 1 {
		t.Errorf("violation: exit %d, want 1", c)
	}
	if c := run("-declarations", repoDeclarations, "-user", "deadletter-mover", "-subjects", empty); c != 2 {
		t.Errorf("empty file: exit %d, want 2", c)
	}
	if c := run("-declarations", repoDeclarations, "-subjects", good); c != 2 {
		t.Errorf("no user: exit %d, want 2", c)
	}
}

// ---- D14 idempotent fixture consumer (EG15, EG17) ----

// fixturePool creates the fixture tables and returns a pool for the
// consumer (the fixture runs as the test superuser; a real consumer uses its
// own service role).
func (e *dbEnv) fixturePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if _, err := e.conn.Exec(context.Background(), fixtureconsumer.Schema); err != nil {
		t.Fatal(err)
	}
	p, err := pgxpool.New(context.Background(), e.url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

// EG15: at-least-once delivery plus idempotent effects. Relay crashes,
// unacknowledged deliveries and a full replay all reach the consumer; each
// event's effect is applied exactly once.
func TestIdempotentConsumer(t *testing.T) {
	e := newDBEnv(t)
	n := newNATS(t)
	ctx := context.Background()
	const rows = 2000
	e.insertRows(t, "document", rows)
	for i := 0; i < 5; i++ { // crash a few times mid-publish
		r := e.newRelay(t, n, nil)
		r.crashOnStop = true
		cctx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { _ = r.Run(cctx); close(done) }()
		time.Sleep(30 * time.Millisecond)
		cancel()
		<-done
	}
	runUntil(t, time.Minute, func() bool { return e.count(t, "published_at IS NULL") == 0 }, e.newRelay(t, n, nil))

	db := e.fixturePool(t)
	s, err := n.admin.Stream(ctx, "DOCUMENT")
	if err != nil {
		t.Fatal(err)
	}
	cons, err := s.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{Durable: "fixture", AckPolicy: jetstream.AckExplicitPolicy, AckWait: time.Second, DeliverPolicy: jetstream.DeliverAllPolicy})
	if err != nil {
		t.Fatal(err)
	}
	// First pass: leave every third message unacknowledged (after its effect
	// committed), so it is redelivered.
	first, err := fixtureconsumer.Drain(ctx, db, cons, 2*time.Second, func(m jetstream.Msg) bool {
		md, _ := m.Metadata()
		return md != nil && md.NumDelivered == 1 && md.Sequence.Stream%3 == 0
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(1500 * time.Millisecond) // past AckWait
	second, err := fixtureconsumer.Drain(ctx, db, cons, 2*time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Forced replay of the whole stream through a new consumer.
	replay, err := s.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{Durable: "replay", AckPolicy: jetstream.AckExplicitPolicy, DeliverPolicy: jetstream.DeliverAllPolicy})
	if err != nil {
		t.Fatal(err)
	}
	third, err := fixtureconsumer.Drain(ctx, db, replay, 2*time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("first %+v second %+v replay %+v", first, second, third)
	// Unacknowledged messages come back after AckWait, during the first drain
	// or the second; either way each must arrive as a duplicate.
	if first.Unacked == 0 || first.Duplicates+second.Duplicates < first.Unacked || third.Duplicates != rows {
		t.Fatalf("redelivery/replay did not happen as designed")
	}
	var effects, multi, matched int
	if err := db.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM public.fixture_effects),
		(SELECT count(*) FROM (SELECT event_id FROM public.fixture_effects GROUP BY event_id HAVING count(*) > 1) x),
		(SELECT count(*) FROM public.fixture_effects f JOIN public.outbox o ON o.id = f.event_id)`).Scan(&effects, &multi, &matched); err != nil {
		t.Fatal(err)
	}
	if effects != rows || multi != 0 || matched != rows {
		t.Fatalf("effects %d (want %d), events with more than one effect %d, effects matching outbox rows %d", effects, rows, multi, matched)
	}
}

// EG17: a copy stored outside the duplicate window is absorbed by the
// consumer. The test stream has a 2 s window and a 1 h max_age.
func TestCopyOutsideWindowAbsorbed(t *testing.T) {
	e := newDBEnv(t)
	n := newNATSDup(t, 2*time.Second)
	ctx := context.Background()
	s, err := n.admin.Stream(ctx, "DOCUMENT")
	if err != nil {
		t.Fatalf("stream with a 2 s duplicate window was not created: %v", err)
	}
	info, _ := s.Info(ctx)
	if info.Config.Duplicates != 2*time.Second || info.Config.MaxAge != time.Hour {
		t.Fatalf("stream config dup=%s max_age=%s", info.Config.Duplicates, info.Config.MaxAge)
	}
	id := e.writeRow(t, uuid.New())
	// A stored publish whose ack was lost, from before the relay's attempt.
	body, _ := json.Marshal(map[string]any{"envelope_version": 1, "id": id.String(), "aggregate_id": uuid.New().String()})
	msg := &nats.Msg{Subject: "veridex.document.document.quarantined", Data: body, Header: nats.Header{}}
	msg.Header.Set(nats.MsgIdHdr, id.String())
	if _, err := n.admin.PublishMsg(ctx, msg); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second) // past the 2 s window
	runUntil(t, 30*time.Second, func() bool { return e.count(t, "published_at IS NULL") == 0 }, e.newRelay(t, n, nil))
	ids, total := n.streamIDs(t, "DOCUMENT")
	if total != 2 || ids[id.String()] != 2 {
		t.Fatalf("stream: %d messages, %d copies of the id; want 2 and 2 (restated invariant 4)", total, ids[id.String()])
	}
	db := e.fixturePool(t)
	cons, err := s.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{Durable: "fixture", AckPolicy: jetstream.AckExplicitPolicy, DeliverPolicy: jetstream.DeliverAllPolicy})
	if err != nil {
		t.Fatal(err)
	}
	st, err := fixtureconsumer.Drain(ctx, db, cons, 2*time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	if st.Applied != 1 || st.Duplicates != 1 {
		t.Fatalf("consumer applied %d, duplicates %d; want 1 and 1", st.Applied, st.Duplicates)
	}
}
