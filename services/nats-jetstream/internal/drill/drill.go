// Package drill is the live negative-path drill for the JetStream
// infrastructure (scope temporal-nats-worker-scope.md §8, "Adversarial"). It
// runs against a real broker and checks two things the CI tests can only show
// against an embedded server:
//
//   - Dead-lettering: a message that hits max_deliver, and one a handler
//     terminates, are copied by the running dead-letter mover into DEADLETTER;
//     a message that is acked is not.
//   - Permissions: the generated deadletter-mover and reconciler users are
//     refused when they publish another stream's subjects, manage streams or
//     consumers they do not own, read other users' inboxes, or log in with a
//     wrong password.
//
// Every refusal is proven twice: the server must report a permissions
// violation for the exact subject, and the unrestricted driver connection must
// show the effect did not happen. Every refusal check is preceded by a control
// the same user must pass, so a broken login cannot pass as a refusal.
//
// The driver is a test identity with full rights in the APP account (gate14).
// It creates the drill's own consumers and messages and deletes them again.
package drill

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
)

const (
	docStream   = "DOCUMENT"
	dlStream    = "DEADLETTER"
	advStream   = "ADVISORIES"
	moverDur    = "deadletter-mover"
	moverUser   = "deadletter-mover"
	reconUser   = "reconciler"
	subjPrefix  = "veridex.document.drill."
	evilStream  = "DRILL_EVIL"
	evilDurable = "drill-evil"
)

// Drill consumers on DOCUMENT. Fixed names so a crashed run's leftovers are
// found and removed by the next run.
var drillConsumers = []string{"drill-maxdeliver", "drill-term", "drill-ack"}

// Creds is one NATS login.
type Creds struct {
	User     string
	Password string
}

// Config is everything a run needs. Options carries connection options
// shared by every connection (TLS root CA); the drill adds credentials and
// the per-user inbox prefix itself.
type Config struct {
	URL        string
	Options    []nats.Option
	Driver     Creds
	Mover      Creds
	Reconciler Creds
	RunID      string
	// AckWait for the drill consumers; DeadLetterWait bounds the wait for the
	// mover's copy; RefusalWait bounds the wait for a permissions violation.
	AckWait        time.Duration
	DeadLetterWait time.Duration
	RefusalWait    time.Duration
}

// Result is one check's outcome.
type Result struct {
	Check  string `json:"check"`
	Result string `json:"result"`
	Detail string `json:"detail,omitempty"`
}

type runner struct {
	cfg     Config
	out     io.Writer
	results []Result
	nc      *nats.Conn
	js      nats.JetStreamContext
	// cleanup: messages the drill created, by stream.
	created map[string][]uint64
}

// Run executes every check, cleans up, writes one JSON line per check and a
// final "RESULT PASS" or "RESULT FAIL" line, and returns the results.
func Run(ctx context.Context, cfg Config, out io.Writer) []Result {
	r := &runner{cfg: cfg, out: out, created: map[string][]uint64{}}
	nc, err := nats.Connect(cfg.URL, append(append([]nats.Option{}, cfg.Options...),
		nats.Name("nats-jetstream-drill"), nats.UserInfo(cfg.Driver.User, cfg.Driver.Password))...)
	if err != nil {
		r.fail("driver.connect", err.Error())
		r.finish()
		return r.results
	}
	defer nc.Close()
	r.nc = nc
	r.js, err = nc.JetStream(nats.MaxWait(10 * time.Second))
	if err != nil {
		r.fail("driver.jetstream", err.Error())
		r.finish()
		return r.results
	}

	if r.preflight() {
		r.removeLeftovers()
		r.deadLetterMaxDeliver(ctx)
		r.deadLetterTerm(ctx)
		r.ackedNotDeadLettered(ctx)
		r.moverRefusals()
		r.reconcilerRefusals()
		r.authRefusals()
	}
	r.cleanup()
	r.finish()
	return r.results
}

func (r *runner) emit(res Result) {
	r.results = append(r.results, res)
	b, _ := json.Marshal(res)
	fmt.Fprintln(r.out, string(b))
}
func (r *runner) pass(check, detail string) { r.emit(Result{check, "PASS", detail}) }
func (r *runner) fail(check, detail string) { r.emit(Result{check, "FAIL", detail}) }

func (r *runner) finish() {
	for _, res := range r.results {
		if res.Result != "PASS" {
			fmt.Fprintln(r.out, "RESULT FAIL")
			return
		}
	}
	if len(r.results) == 0 {
		fmt.Fprintln(r.out, "RESULT FAIL")
		return
	}
	fmt.Fprintln(r.out, "RESULT PASS")
}

// Passed reports whether every result passed (and there was at least one).
func Passed(results []Result) bool {
	if len(results) == 0 {
		return false
	}
	for _, res := range results {
		if res.Result != "PASS" {
			return false
		}
	}
	return true
}

func (r *runner) preflight() bool {
	ok := true
	for _, s := range []string{docStream, dlStream, advStream} {
		if _, err := r.js.StreamInfo(s); err != nil {
			r.fail("preflight.stream."+s, err.Error())
			ok = false
		}
	}
	if _, err := r.js.ConsumerInfo(advStream, moverDur); err != nil {
		r.fail("preflight.consumer."+advStream+"."+moverDur, err.Error())
		ok = false
	}
	if ok {
		r.pass("preflight", "streams DOCUMENT, DEADLETTER, ADVISORIES and the mover consumer exist")
	}
	return ok
}

// removeLeftovers deletes drill consumers and the evil stream/consumer a
// previous, crashed run may have left. Missing is fine.
func (r *runner) removeLeftovers() {
	for _, c := range append(append([]string{}, drillConsumers...), evilDurable) {
		if err := r.js.DeleteConsumer(docStream, c); err != nil && !errors.Is(err, nats.ErrConsumerNotFound) {
			r.fail("leftovers.consumer."+c, err.Error())
		}
	}
	if err := r.js.DeleteStream(evilStream); err != nil && !errors.Is(err, nats.ErrStreamNotFound) {
		r.fail("leftovers.stream."+evilStream, err.Error())
	}
}

func (r *runner) addDrillConsumer(name string, maxDeliver int) (*nats.Subscription, error) {
	filter := subjPrefix + strings.TrimPrefix(name, "drill-")
	_, err := r.js.AddConsumer(docStream, &nats.ConsumerConfig{
		Durable:       name,
		FilterSubject: filter,
		DeliverPolicy: nats.DeliverNewPolicy,
		AckPolicy:     nats.AckExplicitPolicy,
		AckWait:       r.cfg.AckWait,
		MaxDeliver:    maxDeliver,
	})
	if err != nil {
		return nil, fmt.Errorf("add consumer %s: %w", name, err)
	}
	return r.js.PullSubscribe(filter, name, nats.Bind(docStream, name))
}

// publishDrill publishes one drill message for a case and records it for cleanup.
func (r *runner) publishDrill(kase string) (uint64, []byte, error) {
	data := []byte(fmt.Sprintf(`{"drill":%q,"case":%q}`, r.cfg.RunID, kase))
	ack, err := r.js.Publish(subjPrefix+kase, data, nats.MsgId("drill-"+r.cfg.RunID+"-"+kase))
	if err != nil {
		return 0, nil, err
	}
	if ack.Duplicate {
		// The stream's duplicate window swallowed it: a reused run ID. The
		// sequence belongs to an earlier message, so it is neither tested nor
		// cleaned up here.
		return 0, nil, fmt.Errorf("publish deduplicated (run ID %q reused within the duplicate window)", r.cfg.RunID)
	}
	r.created[docStream] = append(r.created[docStream], ack.Sequence)
	return ack.Sequence, data, nil
}

// waitDeadLetter polls DEADLETTER for the mover's copy of DOCUMENT/seq.
func (r *runner) waitDeadLetter(ctx context.Context, seq uint64, wait time.Duration) (*nats.RawStreamMsg, error) {
	subj := "veridex.deadletter." + docStream + "." + strconv.FormatUint(seq, 10)
	deadline := time.Now().Add(wait)
	for {
		m, err := r.js.GetLastMsg(dlStream, subj)
		if err == nil {
			r.created[dlStream] = append(r.created[dlStream], m.Sequence)
			return m, nil
		}
		if !errors.Is(err, nats.ErrMsgNotFound) {
			return nil, err
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return nil, fmt.Errorf("no copy at %s within %s", subj, wait)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// advisoryFor returns the stored advisory for a drill consumer, if any. With
// seq > 0 the advisory must name that DOCUMENT sequence, so an advisory left
// by an earlier, crashed run cannot stand in for this run's.
func (r *runner) advisoryFor(kind, consumer string, seq uint64) (*nats.RawStreamMsg, error) {
	m, err := r.js.GetLastMsg(advStream, "$JS.EVENT.ADVISORY.CONSUMER."+kind+"."+docStream+"."+consumer)
	if err != nil {
		return nil, err
	}
	r.created[advStream] = append(r.created[advStream], m.Sequence)
	if seq > 0 {
		var adv struct {
			StreamSeq uint64 `json:"stream_seq"`
		}
		if err := json.Unmarshal(m.Data, &adv); err != nil || adv.StreamSeq != seq {
			return nil, fmt.Errorf("latest advisory names stream_seq %d, want %d (%v)", adv.StreamSeq, seq, err)
		}
	}
	return m, nil
}

func checkCopy(m *nats.RawStreamMsg, seq uint64, data []byte, consumer string) error {
	want := map[string]string{
		"X-Original-Stream":  docStream,
		"X-Original-Seq":     strconv.FormatUint(seq, 10),
		"X-Original-Subject": "",
		"X-Consumer":         consumer,
	}
	for k, v := range want {
		got := m.Header.Get(k)
		if got == "" || (v != "" && got != v) {
			return fmt.Errorf("header %s = %q, want %q", k, got, v)
		}
	}
	if !strings.HasPrefix(m.Header.Get("X-Original-Subject"), subjPrefix) {
		return fmt.Errorf("X-Original-Subject %q is not a drill subject", m.Header.Get("X-Original-Subject"))
	}
	if string(m.Data) != string(data) {
		return fmt.Errorf("payload %q, want %q", m.Data, data)
	}
	return nil
}

// deadLetterMaxDeliver: max_deliver 1, fetched once and never acked. The
// server must stop delivering it, emit a max_deliver advisory, and the mover
// must copy it to DEADLETTER.
func (r *runner) deadLetterMaxDeliver(ctx context.Context) {
	const name, check = "drill-maxdeliver", "deadletter.max_deliver"
	sub, err := r.addDrillConsumer(name, 1)
	if err != nil {
		r.fail(check, err.Error())
		return
	}
	defer sub.Unsubscribe()
	seq, data, err := r.publishDrill("maxdeliver")
	if err != nil {
		r.fail(check, "publish: "+err.Error())
		return
	}
	msgs, err := sub.Fetch(1, nats.MaxWait(5*time.Second))
	if err != nil || len(msgs) != 1 {
		r.fail(check, fmt.Sprintf("first fetch: %v (%d msgs)", err, len(msgs)))
		return
	}
	// Not acked. After ack_wait the server must not deliver it again.
	again, _ := sub.Fetch(1, nats.MaxWait(r.cfg.AckWait+3*time.Second))
	if len(again) != 0 {
		r.fail(check, "message redelivered past max_deliver 1")
		return
	}
	m, err := r.waitDeadLetter(ctx, seq, r.cfg.DeadLetterWait)
	if err != nil {
		r.fail(check, err.Error())
		return
	}
	if err := checkCopy(m, seq, data, name); err != nil {
		r.fail(check, err.Error())
		return
	}
	adv, err := r.advisoryFor("MAX_DELIVERIES", name, seq)
	if err != nil {
		r.fail(check, "no stored MAX_DELIVERIES advisory: "+err.Error())
		return
	}
	r.pass(check, fmt.Sprintf("DOCUMENT seq %d -> DEADLETTER seq %d (%s); advisory ADVISORIES seq %d; not redelivered",
		seq, m.Sequence, m.Subject, adv.Sequence))
}

// deadLetterTerm: a handler terminates the message (scope: malformed input).
func (r *runner) deadLetterTerm(ctx context.Context) {
	const name, check = "drill-term", "deadletter.term"
	sub, err := r.addDrillConsumer(name, 5)
	if err != nil {
		r.fail(check, err.Error())
		return
	}
	defer sub.Unsubscribe()
	seq, data, err := r.publishDrill("term")
	if err != nil {
		r.fail(check, "publish: "+err.Error())
		return
	}
	msgs, err := sub.Fetch(1, nats.MaxWait(5*time.Second))
	if err != nil || len(msgs) != 1 {
		r.fail(check, fmt.Sprintf("fetch: %v (%d msgs)", err, len(msgs)))
		return
	}
	if err := msgs[0].Term(); err != nil {
		r.fail(check, "term: "+err.Error())
		return
	}
	m, err := r.waitDeadLetter(ctx, seq, r.cfg.DeadLetterWait)
	if err != nil {
		r.fail(check, err.Error())
		return
	}
	if err := checkCopy(m, seq, data, name); err != nil {
		r.fail(check, err.Error())
		return
	}
	adv, err := r.advisoryFor("MSG_TERMINATED", name, seq)
	if err != nil {
		r.fail(check, "no stored MSG_TERMINATED advisory: "+err.Error())
		return
	}
	r.pass(check, fmt.Sprintf("DOCUMENT seq %d -> DEADLETTER seq %d (%s); advisory ADVISORIES seq %d",
		seq, m.Sequence, m.Subject, adv.Sequence))
}

// ackedNotDeadLettered: the negative control. An acked message produces no
// advisory and no DEADLETTER copy, so the mover does not copy everything.
func (r *runner) ackedNotDeadLettered(ctx context.Context) {
	const name, check = "drill-ack", "deadletter.acked_not_copied"
	sub, err := r.addDrillConsumer(name, 1)
	if err != nil {
		r.fail(check, err.Error())
		return
	}
	defer sub.Unsubscribe()
	seq, _, err := r.publishDrill("ack")
	if err != nil {
		r.fail(check, "publish: "+err.Error())
		return
	}
	msgs, err := sub.Fetch(1, nats.MaxWait(5*time.Second))
	if err != nil || len(msgs) != 1 {
		r.fail(check, fmt.Sprintf("fetch: %v (%d msgs)", err, len(msgs)))
		return
	}
	if err := msgs[0].AckSync(); err != nil {
		r.fail(check, "ack: "+err.Error())
		return
	}
	// Longer than ack_wait plus several mover fetch cycles.
	m, err := r.waitDeadLetter(ctx, seq, r.cfg.AckWait+10*time.Second)
	if err == nil {
		r.fail(check, fmt.Sprintf("acked DOCUMENT seq %d was copied to DEADLETTER seq %d", seq, m.Sequence))
		return
	}
	for _, kind := range []string{"MAX_DELIVERIES", "MSG_TERMINATED"} {
		if a, err := r.advisoryFor(kind, name, 0); err == nil {
			r.fail(check, fmt.Sprintf("unexpected %s advisory, ADVISORIES seq %d", kind, a.Sequence))
			return
		}
	}
	r.pass(check, fmt.Sprintf("acked DOCUMENT seq %d: no advisory, no DEADLETTER copy", seq))
}

// ---- permissions ----

// target is a restricted user's connection plus the permission errors the
// server reports to it.
type target struct {
	user string
	nc   *nats.Conn
	mu   sync.Mutex
	errs []string
}

func (r *runner) connectAs(c Creds) (*target, error) {
	t := &target{user: c.User}
	opts := append(append([]nats.Option{}, r.cfg.Options...),
		nats.Name("nats-jetstream-drill-"+c.User),
		nats.UserInfo(c.User, c.Password),
		nats.CustomInboxPrefix("_INBOX_"+c.User),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			t.mu.Lock()
			t.errs = append(t.errs, err.Error())
			t.mu.Unlock()
		}),
	)
	nc, err := nats.Connect(r.cfg.URL, opts...)
	if err != nil {
		return nil, err
	}
	t.nc = nc
	return t, nil
}

// violation waits for the server's permissions violation naming exactly this
// operation ("Publish to" or "Subscription to") and subject.
func (t *target) violation(op, subject string, wait time.Duration) bool {
	needle := strings.ToLower(fmt.Sprintf(`permissions violation for %s "%s"`, op, subject))
	deadline := time.Now().Add(wait)
	for {
		t.mu.Lock()
		for _, e := range t.errs {
			if strings.Contains(strings.ToLower(e), needle) {
				t.mu.Unlock()
				return true
			}
		}
		t.mu.Unlock()
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// denyPublish: a plain publish must be refused, and effect() must confirm
// nothing happened.
func (r *runner) denyPublish(t *target, check, subject string, effect func() error) {
	if err := t.nc.Publish(subject, []byte("drill "+r.cfg.RunID)); err != nil {
		r.fail(check, "client publish error: "+err.Error())
		return
	}
	_ = t.nc.Flush()
	r.verdict(t, check, "Publish to", subject, effect)
}

// denyRequest: a JetStream API request must be refused (no reply), and
// effect() must confirm nothing happened.
func (r *runner) denyRequest(t *target, check, subject, body string, effect func() error) {
	reply, err := t.nc.Request(subject, []byte(body), r.cfg.RefusalWait)
	if err == nil {
		r.fail(check, fmt.Sprintf("got a reply: %s", reply.Data))
		return
	}
	r.verdict(t, check, "Publish to", subject, effect)
}

// denySubscribe: the subscription must be refused, and a message the driver
// publishes on a matching subject must not arrive.
func (r *runner) denySubscribe(t *target, check, subject, probe string) {
	ch := make(chan *nats.Msg, 4)
	sub, err := t.nc.ChanSubscribe(subject, ch)
	if err != nil {
		r.fail(check, "client subscribe error: "+err.Error())
		return
	}
	defer sub.Unsubscribe()
	_ = t.nc.Flush()
	got := func() error {
		if err := r.nc.Publish(probe, []byte("drill "+r.cfg.RunID)); err != nil {
			return fmt.Errorf("driver probe publish: %w", err)
		}
		_ = r.nc.Flush()
		select {
		case m := <-ch:
			return fmt.Errorf("received %s", m.Subject)
		case <-time.After(2 * time.Second):
			return nil
		}
	}
	r.verdict(t, check, "Subscription to", subject, got)
}

func (r *runner) verdict(t *target, check, op, subject string, effect func() error) {
	refused := t.violation(op, subject, r.cfg.RefusalWait)
	var effErr error
	if effect != nil {
		effErr = effect()
	}
	switch {
	case !refused:
		r.fail(check, fmt.Sprintf("%s: no permissions violation for %s %q", t.user, op, subject))
	case effErr != nil:
		r.fail(check, fmt.Sprintf("%s: refused, but effect check failed: %v", t.user, effErr))
	default:
		r.pass(check, fmt.Sprintf("%s: %s %q refused; effect absent", t.user, op, subject))
	}
}

// ---- effect checks, run as the driver ----

func (r *runner) noMsgOn(stream, subject string) func() error {
	return func() error {
		if m, err := r.js.GetLastMsg(stream, subject); err == nil {
			r.created[stream] = append(r.created[stream], m.Sequence)
			return fmt.Errorf("%s holds seq %d on %s", stream, m.Sequence, subject)
		} else if !errors.Is(err, nats.ErrMsgNotFound) {
			return err
		}
		return nil
	}
}

func (r *runner) streamAbsent(name string) func() error {
	return func() error {
		if _, err := r.js.StreamInfo(name); err == nil {
			return fmt.Errorf("stream %s exists", name)
		} else if !errors.Is(err, nats.ErrStreamNotFound) {
			return err
		}
		return nil
	}
}

func (r *runner) consumerAbsent(stream, name string) func() error {
	return func() error {
		if _, err := r.js.ConsumerInfo(stream, name); err == nil {
			return fmt.Errorf("consumer %s/%s exists", stream, name)
		} else if !errors.Is(err, nats.ErrConsumerNotFound) {
			return err
		}
		return nil
	}
}

func (r *runner) consumerPresent(stream, name string) func() error {
	return func() error {
		_, err := r.js.ConsumerInfo(stream, name)
		return err
	}
}

// streamUnchanged snapshots a stream now and returns a check that it still
// exists with no fewer messages and the same first sequence (no delete, no
// purge). Snapshot first, then act.
func (r *runner) streamUnchanged(name string) func() error {
	before, err := r.js.StreamInfo(name)
	return func() error {
		if err != nil {
			return fmt.Errorf("snapshot %s: %w", name, err)
		}
		after, err := r.js.StreamInfo(name)
		if err != nil {
			return fmt.Errorf("%s gone: %w", name, err)
		}
		if after.State.FirstSeq < before.State.FirstSeq || after.State.Msgs < before.State.Msgs ||
			!after.Created.Equal(before.Created) {
			return fmt.Errorf("%s changed: msgs %d->%d first_seq %d->%d", name,
				before.State.Msgs, after.State.Msgs, before.State.FirstSeq, after.State.FirstSeq)
		}
		return nil
	}
}

const (
	evilStreamBody   = `{"name":"DRILL_EVIL","subjects":["veridex.drill_evil.>"],"storage":"memory","num_replicas":1}`
	evilConsumerBody = `{"stream_name":"DOCUMENT","config":{"durable_name":"drill-evil","ack_policy":"explicit","filter_subject":"veridex.document.drill.evil"}}`
)

func (r *runner) moverRefusals() {
	t, err := r.connectAs(r.cfg.Mover)
	if err != nil {
		r.fail("mover.control.connect", err.Error())
		return
	}
	defer t.nc.Close()
	js, err := t.nc.JetStream(nats.MaxWait(10 * time.Second))
	if err == nil {
		_, err = js.ConsumerInfo(advStream, moverDur)
	}
	if err != nil {
		r.fail("mover.control", "allowed ConsumerInfo failed, refusals inconclusive: "+err.Error())
		return
	}
	r.pass("mover.control", "deadletter-mover logged in and read its own consumer")

	forbidden := subjPrefix + "forbidden." + r.cfg.RunID
	r.denyPublish(t, "mover.publish_other_stream", forbidden, r.noMsgOn(docStream, forbidden))
	r.denyRequest(t, "mover.stream_create", "$JS.API.STREAM.CREATE."+evilStream, evilStreamBody, r.streamAbsent(evilStream))
	r.denyRequest(t, "mover.stream_delete_deadletter", "$JS.API.STREAM.DELETE."+dlStream, "", r.streamUnchanged(dlStream))
	r.denyRequest(t, "mover.stream_purge_deadletter", "$JS.API.STREAM.PURGE."+dlStream, "{}", r.streamUnchanged(dlStream))
	r.denyRequest(t, "mover.msg_delete_deadletter", "$JS.API.STREAM.MSG.DELETE."+dlStream, `{"seq":1}`, r.streamUnchanged(dlStream))
	r.denyRequest(t, "mover.consumer_create", "$JS.API.CONSUMER.CREATE."+docStream+"."+evilDurable, evilConsumerBody, r.consumerAbsent(docStream, evilDurable))
	r.denyRequest(t, "mover.consumer_delete_own", "$JS.API.CONSUMER.DELETE."+advStream+"."+moverDur, "", r.consumerPresent(advStream, moverDur))
	r.denySubscribe(t, "mover.subscribe_shared_inbox", "_INBOX.>", "_INBOX.drill."+r.cfg.RunID)
	r.denySubscribe(t, "mover.subscribe_reconciler_inbox", "_INBOX_reconciler.>", "_INBOX_reconciler.drill."+r.cfg.RunID)
	r.denySubscribe(t, "mover.subscribe_events", "veridex.>", "veridex.drill_evil."+r.cfg.RunID)
}

func (r *runner) reconcilerRefusals() {
	t, err := r.connectAs(r.cfg.Reconciler)
	if err != nil {
		r.fail("reconciler.control.connect", err.Error())
		return
	}
	defer t.nc.Close()
	js, err := t.nc.JetStream(nats.MaxWait(10 * time.Second))
	if err == nil {
		_, err = js.StreamInfo(docStream)
	}
	if err != nil {
		r.fail("reconciler.control", "allowed StreamInfo failed, refusals inconclusive: "+err.Error())
		return
	}
	r.pass("reconciler.control", "reconciler logged in and read a declared stream")

	forbidden := subjPrefix + "forbidden-reconciler." + r.cfg.RunID
	r.denyPublish(t, "reconciler.publish_event", forbidden, r.noMsgOn(docStream, forbidden))
	r.denyRequest(t, "reconciler.stream_create_undeclared", "$JS.API.STREAM.CREATE."+evilStream, evilStreamBody, r.streamAbsent(evilStream))
	r.denyRequest(t, "reconciler.stream_delete", "$JS.API.STREAM.DELETE."+docStream, "", r.streamUnchanged(docStream))
	r.denyRequest(t, "reconciler.stream_purge", "$JS.API.STREAM.PURGE."+docStream, "{}", r.streamUnchanged(docStream))
	r.denyRequest(t, "reconciler.msg_get", "$JS.API.STREAM.MSG.GET."+docStream, `{"last_by_subj":"veridex.document.>"}`, nil)
	r.denyRequest(t, "reconciler.consumer_create_undeclared", "$JS.API.CONSUMER.CREATE."+docStream+"."+evilDurable, evilConsumerBody, r.consumerAbsent(docStream, evilDurable))
	r.denyRequest(t, "reconciler.consumer_create_legacy_durable", "$JS.API.CONSUMER.DURABLE.CREATE."+docStream+"."+evilDurable, evilConsumerBody, r.consumerAbsent(docStream, evilDurable))
	r.denyRequest(t, "reconciler.consumer_create_ephemeral", "$JS.API.CONSUMER.CREATE."+docStream, `{"stream_name":"DOCUMENT","config":{"ack_policy":"explicit"}}`, nil)
	r.denyRequest(t, "reconciler.consumer_delete_mover", "$JS.API.CONSUMER.DELETE."+advStream+"."+moverDur, "", r.consumerPresent(advStream, moverDur))
	r.denySubscribe(t, "reconciler.subscribe_mover_inbox", "_INBOX_deadletter-mover.>", "_INBOX_deadletter-mover.drill."+r.cfg.RunID)
	r.denySubscribe(t, "reconciler.subscribe_advisories", "$JS.EVENT.ADVISORY.>", "$JS.EVENT.ADVISORY.DRILL."+r.cfg.RunID)
}

// authRefusals: a wrong password and an anonymous connection are rejected.
// The positive control is the successful logins above.
func (r *runner) authRefusals() {
	for _, c := range []struct {
		check string
		opt   nats.Option
	}{
		{"auth.wrong_password", nats.UserInfo(moverUser, "drill-wrong-"+r.cfg.RunID)},
		{"auth.anonymous", nil},
	} {
		opts := append(append([]nats.Option{}, r.cfg.Options...), nats.Name("nats-jetstream-drill-auth"))
		if c.opt != nil {
			opts = append(opts, c.opt)
		}
		nc, err := nats.Connect(r.cfg.URL, opts...)
		if err == nil {
			nc.Close()
			r.fail(c.check, "connection accepted")
			continue
		}
		if !strings.Contains(strings.ToLower(err.Error()), "authorization") {
			r.fail(c.check, "rejected for another reason, inconclusive: "+err.Error())
			continue
		}
		r.pass(c.check, "rejected: "+err.Error())
	}
}

// cleanup deletes the drill's consumers, any evil stream/consumer a failed
// refusal created, and every message the drill put in a stream. A cleanup
// error fails the run so leftover test data is never silent.
func (r *runner) cleanup() {
	if r.js == nil {
		return
	}
	var problems []string
	for _, c := range append(append([]string{}, drillConsumers...), evilDurable) {
		if err := r.js.DeleteConsumer(docStream, c); err != nil && !errors.Is(err, nats.ErrConsumerNotFound) {
			problems = append(problems, fmt.Sprintf("consumer %s: %v", c, err))
		}
	}
	if err := r.js.DeleteStream(evilStream); err != nil && !errors.Is(err, nats.ErrStreamNotFound) {
		problems = append(problems, fmt.Sprintf("stream %s: %v", evilStream, err))
	}
	n := 0
	for stream, seqs := range r.created {
		seen := map[uint64]bool{}
		for _, s := range seqs {
			if seen[s] {
				continue
			}
			seen[s] = true
			if err := r.js.DeleteMsg(stream, s); err != nil && !msgNotFound(err) {
				problems = append(problems, fmt.Sprintf("%s seq %d: %v", stream, s, err))
				continue
			}
			n++
		}
	}
	// Drill subjects carry only drill messages: purging them also removes what
	// an earlier, crashed run left in DOCUMENT.
	if err := r.js.PurgeStream(docStream, &nats.StreamPurgeRequest{Subject: subjPrefix + ">"}); err != nil {
		problems = append(problems, fmt.Sprintf("purge %s%s: %v", subjPrefix, ">", err))
	}
	if len(problems) > 0 {
		r.fail("cleanup", strings.Join(problems, "; "))
		return
	}
	r.pass("cleanup", fmt.Sprintf("drill consumers removed; %d drill messages deleted", n))
}

// msgNotFound reports a JetStream "no message found" reply. DeleteMsg returns
// it as an APIError that errors.Is(nats.ErrMsgNotFound) does not match.
func msgNotFound(err error) bool {
	var apiErr *nats.APIError
	if errors.As(err, &apiErr) && apiErr.ErrorCode == nats.JSErrCodeMessageNotFound {
		return true
	}
	return errors.Is(err, nats.ErrMsgNotFound)
}
