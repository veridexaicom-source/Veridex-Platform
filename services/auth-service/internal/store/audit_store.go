package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
)

type AuditStore struct {
	pool *pgxpool.Pool
}

func NewAuditStore(pool *pgxpool.Pool) *AuditStore {
	return &AuditStore{pool: pool}
}

// WithChainLock runs fn inside one transaction, serialized cluster-wide by
// locking the single row of audit_chain_head (migration 016) via
// SELECT ... FOR UPDATE. This is the fix for a real, confirmed defect: with
// >1 auth-service replica, the tail used to be found by querying audit_logs
// itself (ORDER BY created_at DESC, id DESC LIMIT 1) -- under real
// concurrent writers, created_at (microsecond-truncated before hashing)
// collides often enough that the id DESC tiebreak, a random UUID unrelated
// to write order, could pick the wrong row. An earlier version of this fix
// serialized writers correctly with a Postgres advisory lock but still ran
// that same ambiguous query inside it, so two transactions could still be
// handed the same wrong tail and both chain onto it -- confirmed live via
// CI on PR #193's concurrent-writer test (two rows sharing one prev_hash).
//
// Tracking the tail explicitly in audit_chain_head removes the ambiguity at
// its root: there is nothing to infer from audit_logs's contents anymore.
// FOR UPDATE gives the same transaction-scoped mutual exclusion the
// advisory lock did (auto-released on commit/rollback/connection loss), and
// this is O(1) regardless of how large audit_logs grows, since it never
// scans that table at all.
//
// fn receives the true, up-to-the-moment tail and an insert function bound
// to this transaction, and must return the new tail after chaining its
// batch onto it -- WithChainLock persists that value back into
// audit_chain_head before committing.
//
// lock_timeout bounds a genuinely new failure mode this introduces (blocking
// on another writer's lock) that didn't exist when writers never
// coordinated at all: a pathologically stuck holder fails this transaction
// after 10s with a clear Postgres error, rather than hanging forever. Normal
// flushes hold the lock for milliseconds.
func (s *AuditStore) WithChainLock(ctx context.Context, fn func(tail string, insert func(model.AuditEntry) error) (string, error)) error {
	tx, err := db(ctx, s.pool).Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin audit chain transaction: %w", err)
	}
	defer tx.Rollback(ctx) // no-op once Commit has succeeded below

	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '10s'`); err != nil {
		return fmt.Errorf("set audit chain lock_timeout: %w", err)
	}

	var tail string
	if err := tx.QueryRow(ctx,
		`SELECT current_hash FROM audit_chain_head WHERE id = true FOR UPDATE`,
	).Scan(&tail); err != nil {
		return fmt.Errorf("lock audit chain head: %w", err)
	}

	insert := func(entry model.AuditEntry) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO audit_logs (id, tenant_id, user_id, action, resource_type, resource_id,
			                        metadata, prev_hash, current_hash, hmac_signature, created_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			entry.ID, entry.TenantID, entry.UserID, entry.Action, entry.ResourceType,
			entry.ResourceID, entry.Metadata, entry.PrevHash, entry.CurrentHash,
			entry.HMACSignature, entry.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("insert audit entry: %w", err)
		}
		return nil
	}

	newTail, err := fn(tail, insert)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx,
		`UPDATE audit_chain_head SET current_hash = $1, updated_at = now() WHERE id = true`, newTail,
	); err != nil {
		return fmt.Errorf("update audit chain head: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit audit chain transaction: %w", err)
	}
	return nil
}

func (s *AuditStore) Query(ctx context.Context, q model.AuditQuery) ([]model.AuditEntry, *model.Pagination, error) {
	query := `SELECT id, tenant_id, user_id, action, resource_type, resource_id,
	                 metadata, prev_hash, current_hash, hmac_signature, created_at
	          FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if q.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, *q.UserID)
		argIdx++
	}
	if q.TenantID != nil {
		query += fmt.Sprintf(" AND tenant_id = $%d", argIdx)
		args = append(args, *q.TenantID)
		argIdx++
	}
	if q.Action != "" {
		query += fmt.Sprintf(" AND action = $%d", argIdx)
		args = append(args, q.Action)
		argIdx++
	}
	if q.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *q.DateFrom)
		argIdx++
	}
	if q.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *q.DateTo)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	limit := 50
	if q.Limit > 0 && q.Limit <= 200 {
		limit = q.Limit
	}
	query += fmt.Sprintf(" LIMIT $%d", argIdx)
	args = append(args, limit)
	argIdx++

	if q.Cursor != "" {
		query += fmt.Sprintf(" AND created_at < $%d", argIdx)
		args = append(args, q.Cursor)
	}

	rows, err := db(ctx, s.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query audit log: %w", err)
	}
	defer rows.Close()

	var entries []model.AuditEntry
	for rows.Next() {
		var e model.AuditEntry
		err := rows.Scan(
			&e.ID, &e.TenantID, &e.UserID, &e.Action, &e.ResourceType, &e.ResourceID,
			&e.Metadata, &e.PrevHash, &e.CurrentHash, &e.HMACSignature, &e.CreatedAt,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to scan audit entry: %w", err)
		}
		entries = append(entries, e)
	}

	hasMore := len(entries) == limit

	var nextCursor string
	if hasMore && len(entries) > 0 {
		nextCursor = entries[len(entries)-1].CreatedAt.Format(time.RFC3339Nano)
	}

	return entries, &model.Pagination{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	}, nil
}

// HashExists reports whether some row in audit_logs has the given
// current_hash. VerifyChain uses this to confirm a window's chain anchor is
// real -- a check anchored on hash identity, never on created_at ordering.
//
// Replaces the former GetLatestHashBefore (removed 2026-09-01), which found
// the window anchor via `ORDER BY created_at DESC, id DESC LIMIT 1` -- the
// exact query pattern migration 016's own comment documents as unreliable
// under concurrent writers and already eliminated from the write path for
// that reason (see WithChainLock's own comment above). It was never
// eliminated here: AuditService.enqueue stamps created_at at buffer-enqueue
// time, not at flush/chain-order time, so two entries can flush (and so
// chain) in the opposite order their created_at values suggest. A verify
// window computed from that same unreliable ordering inherited the bug --
// confirmed live 2026-09-01 (auth-service's audit-chain-verify CronJob
// reporting "0 of N reachable" against a fully intact chain, 2 replicas).
// VerifyChain now derives the anchor from the window's own PrevHash/
// CurrentHash links (unaffected by timestamps) and uses this purely to
// confirm that derived hash actually exists, not to locate it.
func (s *AuditStore) HashExists(ctx context.Context, hash string) (bool, error) {
	if s.pool == nil {
		return false, fmt.Errorf("audit store has no database pool")
	}
	var exists bool
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM audit_logs WHERE current_hash = $1)`, hash,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check audit hash existence: %w", err)
	}
	return exists, nil
}

func (s *AuditStore) GetRange(ctx context.Context, from, to time.Time) ([]model.AuditEntry, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, tenant_id, user_id, action, resource_type, resource_id,
		        metadata, prev_hash, current_hash, hmac_signature, created_at
		 FROM audit_logs WHERE created_at >= $1 AND created_at <= $2
		 ORDER BY created_at`, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get audit range: %w", err)
	}
	defer rows.Close()

	var entries []model.AuditEntry
	for rows.Next() {
		var e model.AuditEntry
		err := rows.Scan(
			&e.ID, &e.TenantID, &e.UserID, &e.Action, &e.ResourceType, &e.ResourceID,
			&e.Metadata, &e.PrevHash, &e.CurrentHash, &e.HMACSignature, &e.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit entry: %w", err)
		}
		entries = append(entries, e)
	}

	return entries, nil
}
