package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// Checkpoint takes a checkpoint of the chain head under the chain lock
// (migration 038), so no flush can move the head between reading it and
// counting rows. sign turns the new checkpoint's fields into its
// checkpoint_hash and HMAC; it receives the previous checkpoint's hash ("" for
// the first). ctx must be platform-scoped.
func (s *AuditStore) Checkpoint(ctx context.Context, sign func(c *model.AuditCheckpoint)) (*model.AuditCheckpoint, error) {
	if s.pool == nil {
		return nil, errNoPool
	}
	var cp model.AuditCheckpoint
	err := s.withChainTx(ctx, func(tx pgx.Tx, tail string, _ func(model.AuditEntry) error) (string, error) {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM audit_logs`).Scan(&cp.RowCount); err != nil {
			return tail, fmt.Errorf("count audit rows: %w", err)
		}
		err := tx.QueryRow(ctx,
			`SELECT checkpoint_hash FROM audit_checkpoints ORDER BY seq DESC LIMIT 1`).Scan(&cp.PrevCheckpointHash)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return tail, fmt.Errorf("read previous checkpoint: %w", err)
		}
		cp.HeadHash = tail
		cp.CreatedAt = time.Now().UTC().Truncate(time.Microsecond)
		sign(&cp)
		if err := tx.QueryRow(ctx,
			`INSERT INTO audit_checkpoints (created_at, head_hash, row_count, prev_checkpoint_hash, checkpoint_hash, hmac_signature)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING seq`,
			cp.CreatedAt, cp.HeadHash, cp.RowCount, cp.PrevCheckpointHash, cp.CheckpointHash, cp.HMACSignature,
		).Scan(&cp.Seq); err != nil {
			return tail, fmt.Errorf("insert checkpoint: %w", err)
		}
		return tail, nil // the head does not move
	})
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

// PendingCheckpoints returns checkpoints not yet confirmed in the WORM
// bucket, oldest first.
func (s *AuditStore) PendingCheckpoints(ctx context.Context, limit int) ([]model.AuditCheckpoint, error) {
	return s.checkpoints(ctx, `WHERE uploaded_at IS NULL ORDER BY seq LIMIT $1`, limit)
}

// CheckpointsBySeq returns the checkpoints with these sequence numbers.
func (s *AuditStore) CheckpointsBySeq(ctx context.Context, seqs []int64) ([]model.AuditCheckpoint, error) {
	return s.checkpoints(ctx, `WHERE seq = ANY($1) ORDER BY seq`, seqs)
}

func (s *AuditStore) checkpoints(ctx context.Context, where string, arg any) ([]model.AuditCheckpoint, error) {
	if s.pool == nil {
		return nil, errNoPool
	}
	rows, err := s.pool.Query(ctx,
		`SELECT seq, created_at, head_hash, row_count, prev_checkpoint_hash, checkpoint_hash, hmac_signature, uploaded_at
		 FROM audit_checkpoints `+where, arg)
	if err != nil {
		return nil, fmt.Errorf("read checkpoints: %w", err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (model.AuditCheckpoint, error) {
		var c model.AuditCheckpoint
		err := r.Scan(&c.Seq, &c.CreatedAt, &c.HeadHash, &c.RowCount, &c.PrevCheckpointHash,
			&c.CheckpointHash, &c.HMACSignature, &c.UploadedAt)
		return c, err
	})
}

// UploadedSeqs returns every checkpoint recorded as copied to the WORM
// bucket.
func (s *AuditStore) UploadedSeqs(ctx context.Context) ([]int64, error) {
	if s.pool == nil {
		return nil, errNoPool
	}
	rows, err := s.pool.Query(ctx, `SELECT seq FROM audit_checkpoints WHERE uploaded_at IS NOT NULL ORDER BY seq`)
	if err != nil {
		return nil, fmt.Errorf("read uploaded checkpoints: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// MarkCheckpointUploaded records that the WORM copy of seq was confirmed.
// It never moves uploaded_at once set.
func (s *AuditStore) MarkCheckpointUploaded(ctx context.Context, seq int64) error {
	if s.pool == nil {
		return errNoPool
	}
	if _, err := s.pool.Exec(ctx,
		`UPDATE audit_checkpoints SET uploaded_at = now() WHERE seq = $1 AND uploaded_at IS NULL`, seq); err != nil {
		return fmt.Errorf("mark checkpoint uploaded: %w", err)
	}
	return nil
}

// OldestUnanchored returns how long the oldest checkpoint has waited for its
// WORM copy, or 0 when none waits.
func (s *AuditStore) OldestUnanchored(ctx context.Context) (time.Duration, error) {
	if s.pool == nil {
		return 0, errNoPool
	}
	var secs float64
	if err := s.pool.QueryRow(ctx,
		`SELECT coalesce(extract(epoch FROM now() - min(created_at)), 0) FROM audit_checkpoints WHERE uploaded_at IS NULL`,
	).Scan(&secs); err != nil {
		return 0, fmt.Errorf("read checkpoint age: %w", err)
	}
	return time.Duration(secs * float64(time.Second)), nil
}

// ChainShape is the structural state full-history verification checks
// against the recorded baseline (migration 038).
type ChainShape struct {
	Head     string
	Rows     int64
	Roots    map[string]int64 // parent hash no row has -> rows pointing at it
	Forks    map[string]int64 // parent hash shared by several rows -> rows
	Tips     map[string]bool  // row hash no row points at, other than the head
	Baseline map[string]map[string]int64
}

// Shape reads the chain's roots, forks and tips, and the baseline. Set-based:
// no walk, so it is O(rows) with the prev_hash and current_hash indexes.
func (s *AuditStore) Shape(ctx context.Context) (*ChainShape, error) {
	if s.pool == nil {
		return nil, errNoPool
	}
	sh := &ChainShape{Roots: map[string]int64{}, Forks: map[string]int64{}, Tips: map[string]bool{},
		Baseline: map[string]map[string]int64{"root": {}, "fork": {}, "tip": {}, "archived": {}}}
	if err := s.pool.QueryRow(ctx, `SELECT current_hash FROM audit_chain_head WHERE id = true`).Scan(&sh.Head); err != nil {
		return nil, fmt.Errorf("read chain head: %w", err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs`).Scan(&sh.Rows); err != nil {
		return nil, fmt.Errorf("count audit rows: %w", err)
	}
	collect := func(sql string, into func(k string, n int64)) error {
		rows, err := s.pool.Query(ctx, sql)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var n int64
			if err := rows.Scan(&k, &n); err != nil {
				return err
			}
			into(k, n)
		}
		return rows.Err()
	}
	steps := []struct {
		name, sql string
		into      func(string, int64)
	}{
		{"roots", `SELECT a.prev_hash, count(*) FROM audit_logs a
		           WHERE NOT EXISTS (SELECT 1 FROM audit_logs b WHERE b.current_hash = a.prev_hash)
		           GROUP BY a.prev_hash`, func(k string, n int64) { sh.Roots[k] = n }},
		{"forks", `SELECT prev_hash, count(*) FROM audit_logs GROUP BY prev_hash HAVING count(*) > 1`,
			func(k string, n int64) { sh.Forks[k] = n }},
		{"tips", `SELECT a.current_hash, 1 FROM audit_logs a
		          WHERE NOT EXISTS (SELECT 1 FROM audit_logs b WHERE b.prev_hash = a.current_hash)`,
			func(k string, _ int64) {
				if k != sh.Head {
					sh.Tips[k] = true
				}
			}},
		{"baseline", `SELECT kind || ':' || prev_hash, rows FROM audit_chain_baseline`, func(k string, n int64) {
			for kind := range sh.Baseline {
				if len(k) > len(kind) && k[:len(kind)+1] == kind+":" {
					sh.Baseline[kind][k[len(kind)+1:]] = n
				}
			}
		}},
	}
	for _, st := range steps {
		if err := collect(st.sql, st.into); err != nil {
			return nil, fmt.Errorf("read chain %s: %w", st.name, err)
		}
	}
	return sh, nil
}

// ScanAll streams every audit row, in no particular order, to fn.
func (s *AuditStore) ScanAll(ctx context.Context, fn func(e *model.AuditEntry) error) error {
	if s.pool == nil {
		return errNoPool
	}
	rows, err := s.pool.Query(ctx,
		`SELECT id, tenant_id, user_id, action, resource_type, resource_id,
		        metadata, prev_hash, current_hash, hmac_signature, created_at
		 FROM audit_logs`)
	if err != nil {
		return fmt.Errorf("scan audit rows: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var e model.AuditEntry
		if err := rows.Scan(&e.ID, &e.TenantID, &e.UserID, &e.Action, &e.ResourceType, &e.ResourceID,
			&e.Metadata, &e.PrevHash, &e.CurrentHash, &e.HMACSignature, &e.CreatedAt); err != nil {
			return fmt.Errorf("scan audit row: %w", err)
		}
		if err := fn(&e); err != nil {
			return err
		}
	}
	return rows.Err()
}
