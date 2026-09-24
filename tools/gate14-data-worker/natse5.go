package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// G14-E5 NATS recovery test parameters, fixed by the acceptance spec.
const (
	e5Rate      = 20               // messages per second
	e5AfterLoss = 60 * time.Second // keep publishing after the leader is gone
	e5Retry     = 30 * time.Second // retry each unacked publish for up to this
	e5NewLeader = 30 * time.Second // PASS: a new leader within this
	e5Rejoin    = 5 * time.Minute  // PASS: 3 current replicas within this
	// The one line, besides the result, that the harness acts on: it deletes
	// the pod of the server named on it.
	e5LeaderPrefix = "G14E5LEADER "
	e5MaxListed    = 50 // ids listed per category in the result; counts are exact
)

// Procedure choices the spec leaves open. Tests shorten leaderWait only;
// every PASS threshold above is a constant.
var e5Proc = struct {
	formWait, warmup, leaderWait, attempt, backoff, poll, consume time.Duration
}{
	formWait:   30 * time.Second,       // stream must show 3 current replicas before anything else
	warmup:     10 * time.Second,       // publish this long before naming the leader
	leaderWait: 90 * time.Second,       // stop waiting for a new leader after this
	attempt:    3 * time.Second,        // one publish attempt
	backoff:    250 * time.Millisecond, // between attempts of one message
	poll:       500 * time.Millisecond, // stream info poll
	consume:    60 * time.Second,       // bound on reading the stream back
}

// progressOut receives the leader line while the step runs; the result
// line still goes through dispatch. Tests replace it.
var progressOut io.Writer = os.Stdout

type e5Obs struct {
	at       time.Time
	AtMS     int64         `json:"at_ms"` // since the leader line; negative before it
	Leader   string        `json:"leader"`
	Replicas []replicaView `json:"replicas,omitempty"`
	Error    string        `json:"error,omitempty"`
}

func (o e5Obs) summary() string {
	if o.Error != "" {
		return "error: " + o.Error
	}
	return fmt.Sprint(o.Leader, o.Replicas)
}

// rejoined: a leader, two followers, all current and online, on three
// distinct servers of which one is the deleted peer.
func (o e5Obs) rejoined(old string) bool {
	if o.Error != "" || o.Leader == "" || len(o.Replicas) != 2 {
		return false
	}
	names := map[string]bool{o.Leader: true}
	for _, r := range o.Replicas {
		if !r.Current || r.Offline {
			return false
		}
		names[r.Name] = true
	}
	return len(names) == 3 && names[old]
}

// down: a leader answered and the peer is neither it nor a current,
// online follower.
func (o e5Obs) down(peer string) bool {
	if o.Error != "" || o.Leader == "" || o.Leader == peer {
		return false
	}
	for _, r := range o.Replicas {
		if r.Name == peer && r.Current && !r.Offline {
			return false
		}
	}
	return true
}

type e5Result struct {
	TLS           tlsInfo      `json:"tls"`
	Health        []peerHealth `json:"healthz"`
	Stream        string       `json:"stream"`
	Subject       string       `json:"subject"`
	ConfigReplica int          `json:"config_replicas"`
	ClusterStart  clusterView  `json:"cluster_at_start"`
	ClusterEnd    clusterView  `json:"cluster_at_end"`

	OldLeader    string `json:"old_leader"`
	AnnouncedUTC string `json:"announced_utc"` // worker clock
	NewLeader    string `json:"new_leader"`
	NewLeaderMS  int64  `json:"new_leader_ms"` // since the leader line; -1 never
	DownMS       int64  `json:"down_ms"`       // deleted peer first seen down; -1 never (informational)
	RejoinMS     int64  `json:"rejoin_ms"`     // since the leader line; -1 never
	PublishEndMS int64  `json:"publish_end_ms"`
	EndMS        int64  `json:"end_ms"`       // final stream observation
	EndRejoined  bool   `json:"end_rejoined"` // the final observation shows the peer back

	Published           int      `json:"published"`
	AckedDistinct       int      `json:"acked_distinct"`
	AckedAfterNewLeader int      `json:"acked_after_new_leader"`
	PubDuplicates       int      `json:"pub_duplicates"`
	Retried             int      `json:"retried"`
	MaxAttempts         int      `json:"max_attempts"`
	Unacked             int      `json:"unacked"`
	UnackedIDs          []string `json:"unacked_ids,omitempty"`
	LastErrors          []string `json:"last_errors,omitempty"`

	LastSeq           uint64   `json:"last_seq"`
	StreamMsgs        uint64   `json:"stream_msgs"`
	Delivered         int      `json:"delivered"`
	DeliveredDistinct int      `json:"delivered_distinct"`
	Missing           int      `json:"missing"`
	MissingIDs        []string `json:"missing_ids,omitempty"`
	StoredNotAcked    int      `json:"stored_not_acked"`

	Timeline      []e5Obs       `json:"timeline"` // stream info, changes only
	StreamDeleted bool          `json:"stream_deleted"`
	DeleteError   string        `json:"delete_error,omitempty"`
	Checks        []namedResult `json:"checks"`
	Pass          bool          `json:"pass"`
}

func runNATSE5(ctx context.Context, args []string) (any, error) {
	var n natsFlags
	var nonce, peers string
	fs := flag.NewFlagSet("nats-e5", flag.ContinueOnError)
	n.register(fs)
	fs.StringVar(&nonce, "nonce", "", "run nonce")
	fs.StringVar(&peers, "peers", "", "comma-separated host:port of every peer's HTTPS monitoring endpoint")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if err := checkNonce(nonce); err != nil {
		return nil, err
	}
	if peers == "" {
		return nil, errors.New("required: -peers")
	}
	health, err := checkHealthz(ctx, n.ca, strings.Split(peers, ","))
	if err != nil {
		return nil, err
	}
	for _, h := range health {
		if !h.OK {
			return nil, fmt.Errorf("precondition: %s not healthy (status %d, %s%s)", h.URL, h.Status, h.Body, h.Error)
		}
	}
	// The server this connection is on may be the one deleted: keep
	// reconnecting for as long as the step runs.
	nc, info, err := natsConnect(n, nats.MaxReconnects(-1), nats.ReconnectWait(500*time.Millisecond))
	if err != nil {
		return nil, err
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	res := &e5Result{
		TLS:     *info,
		Health:  health,
		Stream:  "G14_E5_" + strings.ReplaceAll(nonce, "-", "_"),
		Subject: "g14.e5." + nonce,
	}
	return runE5(ctx, js, res, nonce, func(leader string) {
		fmt.Fprintln(progressOut, e5LeaderPrefix+leader)
	})
}

type e5Msg struct {
	id        string
	first     time.Time
	acked     bool
	ackAt     time.Time
	seq       uint64
	duplicate bool
	attempts  int
	lastErr   string
}

// runE5 is steps 1-3 of the NATS recovery test, the read-back and the
// stream deletion afterwards. announce names the stream leader once; the
// caller (the harness, through the log) deletes that server.
func runE5(ctx context.Context, js jetstream.JetStream, res *e5Result, nonce string, announce func(string)) (*e5Result, error) {
	res.NewLeaderMS, res.DownMS, res.RejoinMS = -1, -1, -1
	cctx, cancel := apiCtx(ctx)
	defer cancel()
	s, err := js.CreateStream(cctx, jetstream.StreamConfig{
		Name:     res.Stream,
		Subjects: []string{res.Subject + ".>"},
		Replicas: 3,
		Storage:  jetstream.FileStorage,
		// Longer than any retry, so a retried publish is deduplicated.
		Duplicates: 2 * time.Minute,
	})
	if err != nil {
		return nil, fmt.Errorf("create stream %s: %w", res.Stream, err)
	}
	defer func() {
		dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := js.DeleteStream(dctx, res.Stream); err != nil {
			res.DeleteError = err.Error()
		} else {
			res.StreamDeleted = true
		}
	}()

	// Nothing is disrupted until the stream has formed on three servers.
	var start e5Obs
	formed := time.Now().Add(e5Proc.formWait)
	for {
		start = e5Observe(ctx, s)
		if start.rejoined(start.Leader) {
			break
		}
		if time.Now().After(formed) {
			return nil, fmt.Errorf("precondition: stream %s did not show a leader and 2 current replicas within %s (last: %s)", res.Stream, e5Proc.formWait, start.summary())
		}
		if err := sleepCtx(ctx, e5Proc.poll); err != nil {
			return nil, err
		}
	}
	res.ConfigReplica = s.CachedInfo().Config.Replicas
	res.ClusterStart = clusterView{Leader: start.Leader, Replicas: start.Replicas}

	mon := &e5Monitor{}
	mctx, stopMon := context.WithCancel(ctx)
	defer stopMon()
	go mon.run(mctx, s)

	// Step 1: publish continuously, each message retried for up to 30 s.
	var (
		mu   sync.Mutex
		msgs []*e5Msg
		wg   sync.WaitGroup
	)
	subject := res.Subject + ".m"
	stopPub := make(chan struct{})
	pubDone := make(chan struct{})
	go func() {
		defer close(pubDone)
		tick := time.NewTicker(time.Second / e5Rate)
		defer tick.Stop()
		for i := 1; ; i++ {
			select {
			case <-stopPub:
				return
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			m := &e5Msg{id: fmt.Sprintf("%s-%06d", nonce, i), first: time.Now()}
			mu.Lock()
			msgs = append(msgs, m)
			mu.Unlock()
			wg.Add(1)
			go func() {
				defer wg.Done()
				e5Publish(ctx, js, res.Stream, subject, m)
			}()
		}
	}()

	if err := sleepCtx(ctx, e5Proc.warmup); err != nil {
		close(stopPub)
		<-pubDone
		wg.Wait()
		return nil, err
	}

	// Step 2: name the leader; the harness deletes its pod.
	latest := mon.latest()
	if latest.Leader == "" || time.Since(latest.at) > 5*time.Second {
		close(stopPub)
		<-pubDone
		wg.Wait()
		return nil, fmt.Errorf("precondition: no current stream leader to name (last: %s)", latest.summary())
	}
	res.OldLeader = latest.Leader
	t0 := time.Now()
	res.AnnouncedUTC = t0.UTC().Format(time.RFC3339Nano)
	announce(res.OldLeader)

	// Step 3: keep publishing for 60 s after a new leader is seen. The new
	// leader can only follow the deletion, so this is at least 60 s after it.
	isNew := func(o e5Obs) bool { return o.Error == "" && o.Leader != "" && o.Leader != res.OldLeader }
	var newAt time.Time
	for {
		if o, ok := mon.firstAfter(t0, isNew); ok {
			newAt = o.at
			res.NewLeader = o.Leader
			res.NewLeaderMS = o.at.Sub(t0).Milliseconds()
			break
		}
		if time.Since(t0) > e5Proc.leaderWait {
			break
		}
		if sleepCtx(ctx, e5Proc.poll) != nil {
			break
		}
	}
	if !newAt.IsZero() {
		_ = sleepCtx(ctx, time.Until(newAt.Add(e5AfterLoss)))
	}
	close(stopPub)
	<-pubDone
	res.PublishEndMS = time.Since(t0).Milliseconds()
	wg.Wait() // every message has been acked or has used its 30 s

	// Rejoin: the deleted peer back and all three current, within 5 min,
	// timed from the first observation that shows it once a new leader
	// answers. The peer may restart before the election ends, so it is not
	// always seen down (DownMS is reported, not required). The final
	// observation must still show it back, and the harness checks that its
	// pod was replaced and is Ready: a stale "current" cannot pass.
	if !newAt.IsZero() {
		back := func(o e5Obs) bool { return !o.at.Before(newAt) && o.rejoined(res.OldLeader) }
		for {
			if o, ok := mon.firstAfter(t0, back); ok {
				res.RejoinMS = o.at.Sub(t0).Milliseconds()
				break
			}
			if time.Since(t0) > e5Rejoin || sleepCtx(ctx, e5Proc.poll) != nil {
				break
			}
		}
		if d, ok := mon.firstAfter(t0, func(o e5Obs) bool { return o.down(res.OldLeader) }); ok {
			res.DownMS = d.at.Sub(t0).Milliseconds()
		}
	}
	stopMon()
	end := e5Observe(ctx, s)
	res.ClusterEnd = clusterView{Leader: end.Leader, Replicas: end.Replicas}
	res.EndMS = end.at.Sub(t0).Milliseconds()
	res.EndRejoined = res.OldLeader != "" && end.rejoined(res.OldLeader)
	res.Timeline = mon.transitions(t0)

	ictx, cancel2 := apiCtx(ctx)
	defer cancel2()
	si, err := s.Info(ictx)
	if err != nil {
		return nil, fmt.Errorf("stream info after the test: %w", err)
	}
	res.LastSeq, res.StreamMsgs = si.State.LastSeq, si.State.Msgs

	acked := map[string]bool{}
	var unacked []string
	errs := map[string]bool{}
	for _, m := range msgs {
		res.Published++
		res.MaxAttempts = max(res.MaxAttempts, m.attempts)
		if m.attempts > 1 {
			res.Retried++
		}
		if m.lastErr != "" {
			errs[m.lastErr] = true
		}
		if !m.acked {
			unacked = append(unacked, m.id)
			continue
		}
		acked[m.id] = true
		if m.duplicate {
			res.PubDuplicates++
		}
		if !newAt.IsZero() && m.ackAt.After(newAt) {
			res.AckedAfterNewLeader++
		}
	}
	res.AckedDistinct, res.Unacked, res.UnackedIDs = len(acked), len(unacked), capList(unacked)
	res.LastErrors = capList(sortedKeys(errs))

	delivered, n, err := e5ReadBack(ctx, s, res.LastSeq)
	if err != nil {
		return nil, fmt.Errorf("read back with a fresh consumer: %w", err)
	}
	res.Delivered, res.DeliveredDistinct = n, len(delivered)
	var miss []string
	for id := range acked {
		if !delivered[id] {
			miss = append(miss, id)
		}
	}
	sort.Strings(miss)
	res.Missing, res.MissingIDs = len(miss), capList(miss)
	for id := range delivered {
		if !acked[id] {
			res.StoredNotAcked++
		}
	}

	res.Checks = judgeE5(res)
	res.Pass = allPass(res.Checks)
	return res, nil
}

// e5Publish sends one message, retrying the same Nats-Msg-Id until it is
// acked or 30 s have passed since its first attempt.
func e5Publish(ctx context.Context, js jetstream.JetStream, stream, subject string, m *e5Msg) {
	deadline := m.first.Add(e5Retry)
	for {
		left := time.Until(deadline)
		if left <= 0 || ctx.Err() != nil {
			return
		}
		actx, cancel := context.WithTimeout(ctx, min(left, e5Proc.attempt))
		m.attempts++
		ack, err := js.Publish(actx, subject, []byte(m.id), jetstream.WithMsgID(m.id), jetstream.WithExpectStream(stream))
		cancel()
		if err == nil {
			m.acked, m.ackAt, m.seq, m.duplicate = true, time.Now(), ack.Sequence, ack.Duplicate
			return
		}
		m.lastErr = err.Error()
		if sleepCtx(ctx, min(e5Proc.backoff, time.Until(deadline))) != nil {
			return
		}
	}
}

// e5ReadBack reads the whole stream through a new ordered consumer and
// returns the distinct Nats-Msg-Ids delivered and the delivery count.
func e5ReadBack(ctx context.Context, s jetstream.Stream, lastSeq uint64) (map[string]bool, int, error) {
	ids := map[string]bool{}
	if lastSeq == 0 {
		return ids, 0, nil
	}
	cctx, cancel := apiCtx(ctx)
	defer cancel()
	cons, err := s.OrderedConsumer(cctx, jetstream.OrderedConsumerConfig{})
	if err != nil {
		return nil, 0, err
	}
	deadline := time.Now().Add(e5Proc.consume)
	var top uint64
	n := 0
	for top < lastSeq {
		left := time.Until(deadline)
		if left <= 0 {
			return ids, n, fmt.Errorf("read up to sequence %d of %d in %s", top, lastSeq, e5Proc.consume)
		}
		batch, err := cons.Fetch(500, jetstream.FetchMaxWait(min(left, 5*time.Second)))
		if err != nil {
			return ids, n, err
		}
		for m := range batch.Messages() {
			md, err := m.Metadata()
			if err != nil {
				return ids, n, err
			}
			n++
			ids[m.Headers().Get(jetstream.MsgIDHeader)] = true
			top = max(top, md.Sequence.Stream)
		}
		if err := batch.Error(); err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, nats.ErrTimeout) {
			return ids, n, err
		}
	}
	return ids, n, nil
}

// judgeE5 applies the four NATS recovery PASS clauses, one result each.
func judgeE5(r *e5Result) []namedResult {
	return []namedResult{
		{
			Name: "no data loss: every acked message is delivered to a fresh consumer",
			// No ack at all would pass vacuously; that is not evidence.
			Pass: r.AckedDistinct > 0 && r.Missing == 0,
			Detail: fmt.Sprintf("published=%d acked_distinct=%d unacked=%d delivered=%d delivered_distinct=%d missing=%d stored_not_acked=%d acked_after_new_leader=%d",
				r.Published, r.AckedDistinct, r.Unacked, r.Delivered, r.DeliveredDistinct, r.Missing, r.StoredNotAcked, r.AckedAfterNewLeader),
		},
		{
			Name:   "leadership: a new leader within 30 s",
			Pass:   r.NewLeader != "" && r.NewLeader != r.OldLeader && r.NewLeaderMS >= 0 && r.NewLeaderMS <= e5NewLeader.Milliseconds(),
			Detail: fmt.Sprintf("old=%s new=%s after=%s (from the leader line, which precedes the deletion)", r.OldLeader, orNone(r.NewLeader), msOrNever(r.NewLeaderMS)),
		},
		{
			Name:   "rejoin: the deleted peer back and 3 current replicas within 5 min",
			Pass:   r.RejoinMS >= 0 && r.RejoinMS <= e5Rejoin.Milliseconds() && r.EndRejoined,
			Detail: fmt.Sprintf("deleted=%s seen_down=%s back=%s still_back_at_end=%v (at %s) end=%v", r.OldLeader, msOrNever(r.DownMS), msOrNever(r.RejoinMS), r.EndRejoined, msOrNever(r.EndMS), r.ClusterEnd),
		},
		{
			Name:   "sequence: last_seq equals distinct acked Nats-Msg-Ids",
			Pass:   r.LastSeq == uint64(r.AckedDistinct),
			Detail: fmt.Sprintf("last_seq=%d acked_distinct=%d stream_msgs=%d", r.LastSeq, r.AckedDistinct, r.StreamMsgs),
		},
	}
}

// e5Monitor polls stream info for the whole test and keeps every answer.
type e5Monitor struct {
	mu  sync.Mutex
	obs []e5Obs
}

func (m *e5Monitor) run(ctx context.Context, s jetstream.Stream) {
	for ctx.Err() == nil {
		o := e5Observe(ctx, s)
		if ctx.Err() != nil {
			return
		}
		m.mu.Lock()
		m.obs = append(m.obs, o)
		m.mu.Unlock()
		_ = sleepCtx(ctx, e5Proc.poll)
	}
}

func (m *e5Monitor) latest() e5Obs {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.obs) == 0 {
		return e5Obs{Error: "no observation yet"}
	}
	return m.obs[len(m.obs)-1]
}

func (m *e5Monitor) firstAfter(t time.Time, pred func(e5Obs) bool) (e5Obs, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.obs {
		if o.at.After(t) && pred(o) {
			return o, true
		}
	}
	return e5Obs{}, false
}

// transitions keeps each observation that differs from the one before.
func (m *e5Monitor) transitions(t0 time.Time) []e5Obs {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []e5Obs
	prev := ""
	for _, o := range m.obs {
		if s := o.summary(); s != prev {
			o.AtMS = o.at.Sub(t0).Milliseconds()
			out = append(out, o)
			prev = s
		}
	}
	return out
}

// e5Observe is one bounded stream info request.
func e5Observe(ctx context.Context, s jetstream.Stream) e5Obs {
	ictx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	si, err := s.Info(ictx)
	o := e5Obs{at: time.Now()}
	if err != nil {
		o.Error = err.Error()
		return o
	}
	v := viewCluster(si.Cluster)
	o.Leader, o.Replicas = v.Leader, v.Replicas
	sort.Slice(o.Replicas, func(i, j int) bool { return o.Replicas[i].Name < o.Replicas[j].Name })
	return o
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func capList(s []string) []string {
	if len(s) > e5MaxListed {
		return s[:e5MaxListed]
	}
	return s
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func orNone(s string) string {
	if s == "" {
		return "<none>"
	}
	return s
}

func msOrNever(ms int64) string {
	if ms < 0 {
		return "never"
	}
	return (time.Duration(ms) * time.Millisecond).String()
}
