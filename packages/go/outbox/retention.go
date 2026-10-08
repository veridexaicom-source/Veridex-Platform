package outbox

// Retention sweep (plan D5): deletes published rows older than 7 days, in
// batches, as the relay role. The database's delete policy allows nothing
// else, so a wrong query here can at worst delete nothing; it can never touch
// an unpublished or parked row.

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// Execer is the subset of pgx the sweep needs (a pool logged in as the relay
// role).
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

const sweepSQL = `DELETE FROM public.outbox WHERE id IN (
    SELECT id FROM public.outbox
    WHERE published_at IS NOT NULL AND published_at < clock_timestamp() - interval '7 days'
    ORDER BY published_at LIMIT $1)`

// SweepOnce deletes published rows past retention in batches until none are
// left, and returns how many it deleted.
func SweepOnce(ctx context.Context, db Execer, batch int) (int64, error) {
	if batch <= 0 {
		batch = 1000
	}
	var total int64
	for {
		tag, err := db.Exec(ctx, sweepSQL, batch)
		if err != nil {
			return total, err
		}
		total += tag.RowsAffected()
		if tag.RowsAffected() < int64(batch) || ctx.Err() != nil {
			return total, ctx.Err()
		}
	}
}

// RunRetention sweeps at once and then every interval (default 1 h) until ctx
// is cancelled. A failed sweep is logged and retried at the next interval.
func RunRetention(ctx context.Context, db Execer, every time.Duration, log *slog.Logger) {
	if every <= 0 {
		every = time.Hour
	}
	if log == nil {
		log = slog.Default()
	}
	for {
		n, err := SweepOnce(ctx, db, 1000)
		if err != nil && ctx.Err() == nil {
			log.Error("outbox retention: sweep failed; retrying next interval", "deleted", n, "error", err)
		} else if n > 0 {
			log.Info("outbox retention: deleted published rows past retention", "deleted", n)
		}
		if !sleepCtx(ctx, every) {
			return
		}
	}
}
