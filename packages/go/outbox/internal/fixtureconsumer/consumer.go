// Package fixtureconsumer is the idempotent consumer fixture (plan D14,
// scope Example 3). It proves at-least-once delivery plus idempotent effects
// (EG15) and that copies outside the stream's duplicate window are absorbed
// (EG17). It is a test fixture, not a production consumer: real consumers
// belong to each consuming service, and should follow the same pattern:
// the processed-event marker and the effect commit in one transaction, and
// the message is acknowledged only after that commit.
package fixtureconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Schema creates the fixture's marker and effect tables.
const Schema = `
CREATE TABLE IF NOT EXISTS public.fixture_processed_events (
    event_id uuid PRIMARY KEY,
    processed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE IF NOT EXISTS public.fixture_effects (
    event_id uuid NOT NULL,
    aggregate_id uuid NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT clock_timestamp()
);`

type envelope struct {
	ID          uuid.UUID `json:"id"`
	AggregateID uuid.UUID `json:"aggregate_id"`
}

// Outcome of handling one message.
type Outcome int

const (
	Applied   Outcome = iota + 1 // effect applied, marker written
	Duplicate                    // marker already present; no effect
	Malformed                    // not an envelope; terminated
)

// Handle applies one message idempotently and acknowledges it only after the
// marker and the effect have committed together. If ackAfter is false it
// skips the ack (to force a redelivery in tests).
func Handle(ctx context.Context, db *pgxpool.Pool, msg jetstream.Msg, ackAfter bool) (Outcome, error) {
	var ev envelope
	if err := json.Unmarshal(msg.Data(), &ev); err != nil || ev.ID == uuid.Nil {
		_ = msg.Term()
		return Malformed, nil
	}
	outcome := Duplicate
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO public.fixture_processed_events (event_id) VALUES ($1) ON CONFLICT (event_id) DO NOTHING`, ev.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil // seen before: nothing to do
		}
		if _, err := tx.Exec(ctx, `INSERT INTO public.fixture_effects (event_id, aggregate_id) VALUES ($1, $2)`, ev.ID, ev.AggregateID); err != nil {
			return err
		}
		outcome = Applied
		return nil
	})
	if err != nil {
		_ = msg.NakWithDelay(time.Second)
		return 0, fmt.Errorf("fixtureconsumer: %w", err)
	}
	if ackAfter {
		if err := msg.Ack(); err != nil {
			return outcome, fmt.Errorf("fixtureconsumer: ack: %w", err)
		}
	}
	return outcome, nil
}

// Stats counts outcomes.
type Stats struct{ Applied, Duplicates, Malformed, Unacked int }

// Drain fetches and handles messages until none arrive for idle. A message
// is acknowledged unless skipAck(msg) returns true (tests use that to force a
// redelivery).
func Drain(ctx context.Context, db *pgxpool.Pool, c jetstream.Consumer, idle time.Duration, skipAck func(jetstream.Msg) bool) (Stats, error) {
	var st Stats
	for {
		batch, err := c.Fetch(200, jetstream.FetchMaxWait(idle))
		if err != nil {
			return st, err
		}
		got := 0
		for m := range batch.Messages() {
			got++
			ack := skipAck == nil || !skipAck(m)
			out, err := Handle(ctx, db, m, ack)
			if err != nil {
				return st, err
			}
			switch out {
			case Applied:
				st.Applied++
			case Duplicate:
				st.Duplicates++
			case Malformed:
				st.Malformed++
			}
			if !ack {
				st.Unacked++
			}
		}
		if got == 0 {
			// Idle: nothing arrived within the wait. A fetch that ends empty
			// reports a timeout-style error here, which is the normal end.
			return st, nil
		}
		if err := batch.Error(); err != nil && !errors.Is(err, jetstream.ErrNoMessages) && !errors.Is(err, nats.ErrTimeout) {
			return st, err
		}
	}
}
