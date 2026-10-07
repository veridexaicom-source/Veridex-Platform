package outbox

// Relay (plan D4, section 8.4): publishes a service's outbox rows to NATS
// JetStream as that service's own NATS user.
//
//   - Lease claim in one short transaction: fresh rows first, then a capped
//     retry share; attempt_count + 1 and next_attempt_at = now + lease.
//   - Publish outside any transaction, asynchronously, on the relay's own
//     connection and JetStream context with a per-message ack timeout.
//   - One result goroutine marks rows in short batched statements: an ack,
//     or an ack flagged Duplicate, sets published_at; a failure records the
//     error class and a capped backoff.
//   - A per-subject circuit breaker stops one refused event type from
//     delaying every other event. It never touches the delayed rows.
//
// The database guard trigger and policies hold whatever this code does.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// RelayConfig configures a Relay. Zero durations and counts take the plan's
// defaults; tests shorten them.
type RelayConfig struct {
	// DB connects as the service's relay role (<service>_outbox_relay).
	DB *pgxpool.Pool
	// NATSURL, NATSUser and NATSPassword are the relay's own NATS login. The
	// relay opens its own connection; it never shares one.
	NATSURL      string
	NATSUser     string
	NATSPassword string
	// NATSOptions adds connection options such as the CA (nats.RootCAs).
	NATSOptions []nats.Option
	Logger      *slog.Logger

	AckTimeout       time.Duration // per message; default 5 s
	Lease            time.Duration // default 30 s
	FreshBatch       int           // default 100
	RetryBatch       int           // default 20
	MaxInFlight      int           // default 500
	Idle             time.Duration // wait when a claim was not full; default 1 s
	BackoffCap       time.Duration // default 60 s
	BackoffJitter    time.Duration // default 10 s
	BreakerThreshold int           // consecutive failures to open; default 20
	BreakerOpen      time.Duration // default 30 s
	FlushEvery       time.Duration // result batching; default 100 ms
}

func (c *RelayConfig) defaults() error {
	if c.DB == nil || c.NATSURL == "" || c.NATSUser == "" {
		return errors.New("outbox: relay needs DB, NATSURL and NATSUser")
	}
	set := func(d *time.Duration, v time.Duration) {
		if *d == 0 {
			*d = v
		}
	}
	seti := func(i *int, v int) {
		if *i == 0 {
			*i = v
		}
	}
	set(&c.AckTimeout, 5*time.Second)
	set(&c.Lease, 30*time.Second)
	seti(&c.FreshBatch, 100)
	seti(&c.RetryBatch, 20)
	seti(&c.MaxInFlight, 500)
	set(&c.Idle, time.Second)
	set(&c.BackoffCap, 60*time.Second)
	set(&c.BackoffJitter, 10*time.Second)
	seti(&c.BreakerThreshold, 20)
	set(&c.BreakerOpen, 30*time.Second)
	set(&c.FlushEvery, 100*time.Millisecond)
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	// The guard trigger refuses next_attempt_at more than 2 minutes ahead.
	if c.Lease > 2*time.Minute || c.BackoffCap+c.BackoffJitter > 2*time.Minute {
		return errors.New("outbox: lease and backoff must stay within 2 minutes (guard trigger)")
	}
	if c.AckTimeout <= 0 {
		return errors.New("outbox: AckTimeout must be positive")
	}
	return nil
}

// RelayStats are cumulative counters; D6 exports them as metrics.
type RelayStats struct {
	Attempts             int64 // publishes started
	Published            int64 // acked (including Duplicate)
	Duplicates           int64 // acked with Duplicate
	Timeouts             int64
	NoStream             int64
	NATSErrors           int64
	PermissionViolations int64 // from the connection's error handler
	PendingMismatches    int64
	FlushErrors          int64 // result writes that failed; rows retry after the lease
	BreakerOpens         int64
}

// Relay publishes outbox rows. Create with NewRelay, run with Run.
type Relay struct {
	cfg   RelayConfig
	nc    *nats.Conn
	js    jetstream.JetStream
	stats struct {
		attempts, published, duplicates, timeouts, noStream, natsErrors,
		permViolations, pendingMismatch, flushErrors, breakerOpens atomic.Int64
	}
	inFlight atomic.Int64
	results  chan result
	breakers *breakers

	// crashOnStop makes Run return without draining or flushing; tests use
	// it to simulate a killed process.
	crashOnStop bool
}

type claimed struct {
	id            uuid.UUID
	tenantID      uuid.UUID
	aggregateType string
	aggregateID   uuid.UUID
	eventType     string
	subject       string
	data          []byte
	occurredAt    time.Time
	attemptCount  int
}

type result struct {
	id      uuid.UUID
	subject string
	attempt int
	ok      bool
	dup     bool
	class   string // timeout, no_stream, nats_error, unknown
	err     string
}

// NewRelay validates the configuration and opens the relay's own NATS
// connection and JetStream context.
func NewRelay(cfg RelayConfig) (*Relay, error) {
	if err := cfg.defaults(); err != nil {
		return nil, err
	}
	r := &Relay{cfg: cfg, results: make(chan result, cfg.MaxInFlight*2), breakers: newBreakers(cfg.BreakerThreshold, cfg.BreakerOpen)}
	opts := append([]nats.Option{
		nats.Name("outbox-relay-" + cfg.NATSUser),
		nats.UserInfo(cfg.NATSUser, cfg.NATSPassword),
		// The generated users may subscribe only to their own inbox.
		nats.CustomInboxPrefix("_INBOX_" + cfg.NATSUser),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			if errors.Is(err, nats.ErrPermissionViolation) {
				r.stats.permViolations.Add(1)
			}
			cfg.Logger.Warn("outbox relay: NATS async error", "error", err)
		}),
	}, cfg.NATSOptions...)
	nc, err := nats.Connect(cfg.NATSURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("outbox: connect NATS: %w", err)
	}
	js, err := jetstream.New(nc,
		jetstream.WithPublishAsyncTimeout(cfg.AckTimeout),
		jetstream.WithPublishAsyncMaxPending(cfg.MaxInFlight*2),
	)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("outbox: JetStream: %w", err)
	}
	r.nc, r.js = nc, js
	return r, nil
}

// Stats returns a snapshot of the counters.
func (r *Relay) Stats() RelayStats {
	return RelayStats{
		Attempts: r.stats.attempts.Load(), Published: r.stats.published.Load(), Duplicates: r.stats.duplicates.Load(),
		Timeouts: r.stats.timeouts.Load(), NoStream: r.stats.noStream.Load(), NATSErrors: r.stats.natsErrors.Load(),
		PermissionViolations: r.stats.permViolations.Load(), PendingMismatches: r.stats.pendingMismatch.Load(),
		FlushErrors: r.stats.flushErrors.Load(), BreakerOpens: r.stats.breakerOpens.Load(),
	}
}

// OpenBreakers lists subjects whose breaker is open or probing.
func (r *Relay) OpenBreakers() []string { return r.breakers.notClosed(time.Now()) }

// Run claims, publishes and marks rows until ctx is cancelled. On a normal
// stop it waits for in-flight publishes (at most one ack timeout), writes
// their results and closes its NATS connection. Rows it leased but could not
// mark are claimed again after the lease.
func (r *Relay) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	flushCtx, stopFlush := context.WithCancel(context.Background())
	wg.Add(1)
	go func() { defer wg.Done(); r.resultLoop(flushCtx) }()

	err := r.claimLoop(ctx)

	if r.crashOnStop {
		stopFlush()
		r.nc.Close()
		wg.Wait()
		return err
	}
	deadline := time.Now().Add(r.cfg.AckTimeout + time.Second)
	for r.inFlight.Load() > 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(2 * r.cfg.FlushEvery)
	stopFlush()
	wg.Wait()
	r.nc.Close()
	return err
}

func (r *Relay) claimLoop(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return nil
		}
		room := r.cfg.MaxInFlight - int(r.inFlight.Load())
		if room <= 0 {
			if !sleepCtx(ctx, 10*time.Millisecond) {
				return nil
			}
			continue
		}
		now := time.Now()
		blocked, probes := r.breakers.state(now)
		fresh, retry := min(r.cfg.FreshBatch, room), min(r.cfg.RetryBatch, room)
		rows, err := r.claim(ctx, blocked, fresh, retry)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			r.cfg.Logger.Error("outbox relay: claim", "error", err)
			if !sleepCtx(ctx, r.cfg.Idle) {
				return nil
			}
			continue
		}
		for _, subject := range probes {
			p, err := r.claimProbe(ctx, subject)
			if err != nil {
				r.cfg.Logger.Error("outbox relay: probe claim", "subject", subject, "error", err)
				r.breakers.probeDone(subject, false, time.Now())
				continue
			}
			if p == nil { // nothing left to probe for this subject
				r.breakers.probeDone(subject, true, time.Now())
				continue
			}
			rows = append(rows, *p)
		}
		for i := range rows {
			r.publish(rows[i])
		}
		if pending := r.js.PublishAsyncPending(); int64(pending) > r.inFlight.Load() {
			r.stats.pendingMismatch.Add(1)
			r.cfg.Logger.Error("outbox relay: pending acks exceed in-flight count", "pending", pending, "in_flight", r.inFlight.Load())
		}
		if len(rows) < fresh+retry || len(rows) == 0 {
			if !sleepCtx(ctx, r.cfg.Idle) {
				return nil
			}
		}
	}
}

const claimSQL = `
WITH fresh AS (
    SELECT id FROM public.outbox
    WHERE published_at IS NULL AND parked_at IS NULL AND next_attempt_at <= clock_timestamp()
      AND attempt_count = 0 AND NOT (subject = ANY($1::text[]))
    ORDER BY next_attempt_at, id LIMIT $2 FOR UPDATE SKIP LOCKED
), retry AS (
    SELECT id FROM public.outbox
    WHERE published_at IS NULL AND parked_at IS NULL AND next_attempt_at <= clock_timestamp()
      AND attempt_count > 0 AND NOT (subject = ANY($1::text[]))
    ORDER BY next_attempt_at, id LIMIT $3 FOR UPDATE SKIP LOCKED
)
UPDATE public.outbox o
SET attempt_count = o.attempt_count + 1,
    next_attempt_at = clock_timestamp() + make_interval(secs => $4::float8)
WHERE o.id IN (SELECT id FROM fresh UNION ALL SELECT id FROM retry)
RETURNING o.id, o.tenant_id, o.aggregate_type, o.aggregate_id, o.event_type, o.subject, o.data, o.occurred_at, o.attempt_count`

const probeSQL = `
WITH p AS (
    SELECT id FROM public.outbox
    WHERE published_at IS NULL AND parked_at IS NULL AND next_attempt_at <= clock_timestamp() AND subject = $1
    ORDER BY next_attempt_at, id LIMIT 1 FOR UPDATE SKIP LOCKED
)
UPDATE public.outbox o
SET attempt_count = o.attempt_count + 1,
    next_attempt_at = clock_timestamp() + make_interval(secs => $2::float8)
WHERE o.id IN (SELECT id FROM p)
RETURNING o.id, o.tenant_id, o.aggregate_type, o.aggregate_id, o.event_type, o.subject, o.data, o.occurred_at, o.attempt_count`

func (r *Relay) claim(ctx context.Context, blocked []string, fresh, retry int) ([]claimed, error) {
	if blocked == nil {
		blocked = []string{}
	}
	return r.query(ctx, claimSQL, blocked, fresh, retry, r.cfg.Lease.Seconds())
}

func (r *Relay) claimProbe(ctx context.Context, subject string) (*claimed, error) {
	rows, err := r.query(ctx, probeSQL, subject, r.cfg.Lease.Seconds())
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// query runs one claim statement; it commits on its own (no open transaction
// survives the call).
func (r *Relay) query(ctx context.Context, sql string, args ...any) ([]claimed, error) {
	rows, err := r.cfg.DB.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []claimed
	for rows.Next() {
		var c claimed
		if err := rows.Scan(&c.id, &c.tenantID, &c.aggregateType, &c.aggregateID, &c.eventType, &c.subject, &c.data, &c.occurredAt, &c.attemptCount); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type envelope struct {
	EnvelopeVersion int             `json:"envelope_version"`
	ID              string          `json:"id"`
	TenantID        string          `json:"tenant_id"`
	AggregateType   string          `json:"aggregate_type"`
	AggregateID     string          `json:"aggregate_id"`
	EventType       string          `json:"event_type"`
	OccurredAt      string          `json:"occurred_at"`
	Data            json.RawMessage `json:"data"`
}

func (r *Relay) publish(c claimed) {
	body, err := json.Marshal(envelope{
		EnvelopeVersion: 1, ID: c.id.String(), TenantID: c.tenantID.String(), AggregateType: c.aggregateType,
		AggregateID: c.aggregateID.String(), EventType: c.eventType,
		OccurredAt: c.occurredAt.UTC().Format(time.RFC3339Nano), Data: c.data,
	})
	if err != nil {
		r.results <- result{id: c.id, subject: c.subject, attempt: c.attemptCount, class: "unknown", err: "encode envelope: " + err.Error()}
		return
	}
	msg := &nats.Msg{Subject: c.subject, Data: body, Header: nats.Header{}}
	msg.Header.Set(nats.MsgIdHdr, c.id.String())
	msg.Header.Set("Veridex-Tenant-Id", c.tenantID.String())
	msg.Header.Set("Veridex-Envelope-Version", "1")

	r.stats.attempts.Add(1)
	r.inFlight.Add(1)
	fut, err := r.js.PublishMsgAsync(msg)
	if err != nil {
		r.inFlight.Add(-1)
		r.results <- r.failure(c, err)
		return
	}
	go func() {
		defer r.inFlight.Add(-1)
		select {
		case ack := <-fut.Ok():
			r.results <- result{id: c.id, subject: c.subject, attempt: c.attemptCount, ok: true, dup: ack.Duplicate}
		case err := <-fut.Err():
			r.results <- r.failure(c, err)
		}
	}()
}

func (r *Relay) failure(c claimed, err error) result {
	class := "nats_error"
	switch {
	case errors.Is(err, jetstream.ErrAsyncPublishTimeout):
		class = "timeout"
	case errors.Is(err, jetstream.ErrNoStreamResponse):
		class = "no_stream"
	case err == nil:
		class = "unknown"
	}
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	if len(msg) > 1000 {
		msg = msg[:1000]
	}
	return result{id: c.id, subject: c.subject, attempt: c.attemptCount, class: class, err: msg}
}

// backoff is min(2^attempt s, cap) plus jitter in [0, jitter).
func (r *Relay) backoff(attempt int) float64 {
	d := math.Min(math.Pow(2, float64(attempt)), r.cfg.BackoffCap.Seconds())
	return d + rand.Float64()*r.cfg.BackoffJitter.Seconds()
}

func (r *Relay) resultLoop(ctx context.Context) {
	tick := time.NewTicker(r.cfg.FlushEvery)
	defer tick.Stop()
	var batch []result
	flush := func() {
		if len(batch) == 0 {
			return
		}
		r.flush(batch)
		batch = batch[:0]
	}
	for {
		select {
		case res := <-r.results:
			r.account(res)
			batch = append(batch, res)
			if len(batch) >= 200 {
				flush()
			}
		case <-tick.C:
			flush()
		case <-ctx.Done():
			if !r.crashOnStop {
			drain:
				for {
					select {
					case res := <-r.results:
						r.account(res)
						batch = append(batch, res)
					default:
						break drain
					}
				}
				flush()
			}
			return
		}
	}
}

func (r *Relay) account(res result) {
	now := time.Now()
	if res.ok {
		r.stats.published.Add(1)
		if res.dup {
			r.stats.duplicates.Add(1)
		}
		r.breakers.success(res.subject)
		return
	}
	switch res.class {
	case "timeout":
		r.stats.timeouts.Add(1)
	case "no_stream":
		r.stats.noStream.Add(1)
	default:
		r.stats.natsErrors.Add(1)
	}
	if r.breakers.failure(res.subject, now) {
		r.stats.breakerOpens.Add(1)
		r.cfg.Logger.Warn("outbox relay: breaker open", "subject", res.subject, "for", r.cfg.BreakerOpen)
	}
}

const markPublishedSQL = `UPDATE public.outbox SET published_at = clock_timestamp() WHERE id = ANY($1::uuid[]) AND published_at IS NULL`

const markFailedSQL = `
UPDATE public.outbox o
SET last_error_class = u.cls, last_error = u.err,
    next_attempt_at = clock_timestamp() + make_interval(secs => u.delay)
FROM unnest($1::uuid[], $2::text[], $3::text[], $4::float8[]) AS u(id, cls, err, delay)
WHERE o.id = u.id AND o.published_at IS NULL`

// flush writes one batch of results in short autocommit statements. A failed
// write is counted and logged; those rows are claimed again after the lease.
func (r *Relay) flush(batch []result) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var okIDs, failIDs []uuid.UUID
	var classes, errs []string
	var delays []float64
	for _, res := range batch {
		if res.ok {
			okIDs = append(okIDs, res.id)
			continue
		}
		failIDs = append(failIDs, res.id)
		classes = append(classes, res.class)
		errs = append(errs, res.err)
		delays = append(delays, r.backoff(res.attempt))
	}
	if len(okIDs) > 0 {
		if _, err := r.cfg.DB.Exec(ctx, markPublishedSQL, okIDs); err != nil {
			r.stats.flushErrors.Add(1)
			r.cfg.Logger.Error("outbox relay: mark published", "rows", len(okIDs), "error", err)
		}
	}
	if len(failIDs) > 0 {
		if _, err := r.cfg.DB.Exec(ctx, markFailedSQL, failIDs, classes, errs, delays); err != nil {
			r.stats.flushErrors.Add(1)
			r.cfg.Logger.Error("outbox relay: record failures", "rows", len(failIDs), "error", err)
		}
	}
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// ---- per-subject circuit breaker ----

type breakerState struct {
	failures  int
	openUntil time.Time
	probing   bool
}

type breakers struct {
	mu        sync.Mutex
	threshold int
	open      time.Duration
	m         map[string]*breakerState
}

func newBreakers(threshold int, open time.Duration) *breakers {
	return &breakers{threshold: threshold, open: open, m: map[string]*breakerState{}}
}

// state returns subjects to exclude from normal claims and subjects due a
// single-row probe (marking them probing).
func (b *breakers) state(now time.Time) (blocked, probes []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for s, st := range b.m {
		if st.openUntil.IsZero() {
			continue
		}
		blocked = append(blocked, s)
		if !st.probing && !now.Before(st.openUntil) {
			st.probing = true
			probes = append(probes, s)
		}
	}
	return blocked, probes
}

func (b *breakers) success(subject string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.m, subject)
}

// failure records a failure and reports whether the breaker just opened.
func (b *breakers) failure(subject string, now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	st := b.m[subject]
	if st == nil {
		st = &breakerState{}
		b.m[subject] = st
	}
	if st.probing { // the probe failed: stay open
		st.probing = false
		st.openUntil = now.Add(b.open)
		return false
	}
	st.failures++
	if st.openUntil.IsZero() && st.failures >= b.threshold {
		st.openUntil = now.Add(b.open)
		return true
	}
	return false
}

// probeDone ends a probe that published nothing (no row, or a claim error).
func (b *breakers) probeDone(subject string, nothingLeft bool, now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	st := b.m[subject]
	if st == nil {
		return
	}
	if nothingLeft {
		delete(b.m, subject)
		return
	}
	st.probing = false
	st.openUntil = now.Add(b.open)
}

func (b *breakers) notClosed(now time.Time) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for s, st := range b.m {
		if !st.openUntil.IsZero() {
			out = append(out, s)
		}
	}
	return out
}
