package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type AuditService struct {
	store       *store.AuditStore
	hmacKey     []byte
	mu          sync.Mutex
	buffer      []*model.AuditEntry
	bufferLimit int
	flushCtx    context.Context
	cancelFlush context.CancelFunc
	// flushMu serializes flushes within this process and is held for the
	// whole transaction, so an entry's hash fields are only ever read or
	// written by the flush that owns it (see LogSync).
	flushMu sync.Mutex
	done    chan struct{}
	// flushNow wakes the flush loop early when the buffer fills. One slot:
	// any number of signals coalesce into a single pending flush.
	flushNow chan struct{}
}

// maxPendingAudit bounds the retry backlog during a long database outage.
const maxPendingAudit = 10000

func NewAuditService(auditStore *store.AuditStore, hmacKey string) *AuditService {
	// The flush loop writes buffered rows for every tenant in one chained
	// batch, so it runs platform-scoped (RLS design, phase 3a).
	ctx, cancel := context.WithCancel(store.WithPlatformScope(context.Background()))
	s := &AuditService{
		store:       auditStore,
		hmacKey:     []byte(hmacKey),
		buffer:      make([]*model.AuditEntry, 0, 100),
		bufferLimit: 100,
		flushCtx:    ctx,
		cancelFlush: cancel,
		done:        make(chan struct{}),
		flushNow:    make(chan struct{}, 1),
	}
	// No chain-head bootstrap here anymore: hash-chaining now happens inside
	// flush(), which reads the true tail fresh from the database on every
	// call via AuditStore.WithChainLock. That replaces the old
	// load-once-at-startup s.prevHash, which was also the source of a real,
	// confirmed multi-replica defect -- with >1 pod, each process loaded the
	// same head independently and then chained onward in its own memory, so
	// two pods writing "concurrently" interleaved two divergent chains into
	// one table (VerifyChain correctly flagged this as tampering; it was
	// actually an unserialized-writer bug). Fixed 2026-07-19 by moving the
	// tail-read + hash-chain + insert entirely inside one DB transaction
	// serialized by a Postgres advisory lock, so it no longer matters how
	// many pods or goroutines are writing.
	go s.startFlushLoop()
	return s
}

// enqueue normalizes entry (ID, timestamp precision) and appends it to the
// pending buffer, returning the shared pointer the caller can read back
// from after a flush populates its hash-chain fields. Hash-chaining is
// deliberately NOT done here: computing CurrentHash requires the true chain
// tail, which is only safe to read under flush()'s DB-serialized lock (see
// AuditStore.WithChainLock) -- computing it per-process at enqueue time is
// exactly the multi-replica fork bug this design removes.
func (s *AuditService) enqueue(entry model.AuditEntry) *model.AuditEntry {
	entry.ID = uuid.New()
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now()
	}
	// audit_logs.metadata is NOT NULL, but AuditEntry.Metadata is a plain Go
	// map, not model.JSONB -- pgx encodes a nil map as SQL NULL (not JSON
	// null), which the column rejects. Every real caller in this codebase
	// (h.audit, PasswordResetService, ...) constructs AuditEntry literals
	// without setting Metadata, so every one of them was hitting this
	// constraint on every flush and silently losing the entry (Log() never
	// surfaces the error to its caller) -- found while adding the
	// "user.activated" audit call for Phase 13c invite activation.
	// Defaulting here, at the one funnel every caller passes through, fixes
	// all of them at once rather than touching each call site.
	if entry.Metadata == nil {
		entry.Metadata = map[string]interface{}{}
	}
	// Postgres timestamptz stores MICROsecond precision: hashing the
	// nanosecond-precision value here would make VerifyChain's recomputed
	// hash (from the read-back, µs-truncated row) never match. Normalize the
	// hash input to what the database will actually return (found
	// 2026-07-10 while wiring EG-15 — latent since the service's first
	// commit, masked by the audit_log/audit_logs defect fixed alongside).
	entry.CreatedAt = entry.CreatedAt.Truncate(time.Microsecond)

	e := &entry
	s.mu.Lock()
	s.buffer = append(s.buffer, e)
	shouldFlush := len(s.buffer) >= s.bufferLimit
	s.mu.Unlock()

	if shouldFlush {
		// Signal the flush loop instead of spawning a goroutine per call:
		// during a database outage the buffer stays full, and a goroutine
		// per Log queued behind the serialized flush without bound.
		select {
		case s.flushNow <- struct{}{}:
		default: // a flush is already pending
		}
	}
	return e
}

// Log buffers entry for async, batched persistence and returns immediately.
// The returned string is only a provisional correlation id (entry ID
// prefix) -- the real hash-chain fields aren't computed until flush(), so
// they don't exist yet at this call's return. Every existing caller of Log
// (as opposed to LogSync) already discards this return value; callers that
// need the durable chain hash must use LogSync.
func (s *AuditService) Log(ctx context.Context, entry model.AuditEntry) string {
	e := s.enqueue(entry)
	return e.ID.String()[:16]
}

// LogSync writes one entry and flushes the buffer before returning — the
// caller has a hard "immutably written before proceeding" requirement
// (EG-15: a HITL gate signal must not be accepted unless its audit row is
// durably persisted). The buffered Log path trades durability-at-return for
// throughput; gate signing cannot make that trade. Because flush() mutates
// the same *model.AuditEntry enqueued here, e.CurrentHash is populated by
// the time flush() returns, and the 16-char prefix returned is the real
// chain hash, not a placeholder.
func (s *AuditService) LogSync(ctx context.Context, entry model.AuditEntry) (string, error) {
	e, err := s.writeSync(ctx, entry)
	if err != nil {
		return "", err
	}
	return e.CurrentHash[:16], nil
}

// writeSync enqueues entry, flushes, and reports whether THIS entry was
// committed. Two defects in the previous version: if the background ticker
// had already taken the entry and was mid-transaction, this call's flush
// found an empty buffer and returned at once, so the caller could be told
// "persisted" before the commit (or fail spuriously); and it read hash
// fields another goroutine was writing. The outcome is now read under
// flushMu, when no flush is in flight, and an entry that did not commit is
// withdrawn so it can never be written after the caller was told it failed.
func (s *AuditService) writeSync(ctx context.Context, entry model.AuditEntry) (*model.AuditEntry, error) {
	e := s.enqueue(entry)
	flushErr := s.flush(ctx)

	s.flushMu.Lock()
	defer s.flushMu.Unlock()
	if e.CurrentHash != "" {
		return e, nil // committed, possibly by another flush
	}
	s.discard(e)
	if flushErr == nil {
		flushErr = fmt.Errorf("audit entry %s was not persisted", e.ID)
	}
	return nil, fmt.Errorf("flush audit buffer: %w", flushErr)
}

// LogSyncReturningID is LogSync's twin for callers that need the entry's
// real UUID (D170, Phase 13a: tenant_impersonation_sessions.audit_ref is a
// genuine FK into this table, not a hash-derived value) rather than a chain-
// hash correlation prefix.
func (s *AuditService) LogSyncReturningID(ctx context.Context, entry model.AuditEntry) (uuid.UUID, error) {
	e, err := s.writeSync(ctx, entry)
	if err != nil {
		return uuid.Nil, err
	}
	return e.ID, nil
}

// flush drains the pending buffer and durably persists it as one contiguous
// stretch of the hash chain. The tail read, the hash-chain computation, and
// every insert happen inside a single AuditStore.WithChainLock transaction
// -- that's what prevents the fork bug described in NewAuditService: every
// flush() across every replica is fully serialized against every other
// flush() by the underlying Postgres advisory lock, and each one sees the
// true post-previous-flush tail rather than a stale in-memory copy.
//
// The batch holds every tenant's pending rows and the chain head is global,
// so the write is platform-scoped whoever triggers it (RLS design, phase 3b).
// LogSync passes its caller's ctx here: a tenant-scoped or unscoped ctx would
// fail audit_logs' WITH CHECK on the first other-tenant row and roll the
// whole batch back.
func (s *AuditService) flush(ctx context.Context) error {
	ctx = store.WithPlatformScope(ctx)
	s.flushMu.Lock()
	defer s.flushMu.Unlock()

	s.mu.Lock()
	if len(s.buffer) == 0 {
		s.mu.Unlock()
		return nil
	}
	entries := s.buffer
	s.buffer = make([]*model.AuditEntry, 0, s.bufferLimit)
	s.mu.Unlock()

	err := s.store.WithChainLock(ctx, func(tail string, insert func(model.AuditEntry) error) (string, error) {
		prev := tail
		for _, e := range entries {
			e.PrevHash = prev

			hashInput := s.serializeForHash(*e)
			hash := sha256.Sum256([]byte(hashInput))
			e.CurrentHash = hex.EncodeToString(hash[:])

			mac := hmac.New(sha256.New, s.hmacKey)
			mac.Write([]byte(e.CurrentHash))
			e.HMACSignature = hex.EncodeToString(mac.Sum(nil))

			if err := insert(*e); err != nil {
				return prev, err
			}
			prev = e.CurrentHash
		}
		return prev, nil
	})
	if err != nil {
		// The chain write is one transaction, so nothing from this batch
		// was committed: clear the provisional hash fields and put the
		// batch back for the next flush instead of losing it.
		for _, e := range entries {
			e.PrevHash, e.CurrentHash, e.HMACSignature = "", "", ""
		}
		s.requeue(entries)
	}
	return err
}

// requeue puts a failed batch back in front of anything buffered since,
// preserving order. The backlog is capped; beyond it the newest entries are
// dropped, loudly.
func (s *AuditService) requeue(entries []*model.AuditEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	merged := make([]*model.AuditEntry, 0, len(entries)+len(s.buffer))
	merged = append(merged, entries...)
	merged = append(merged, s.buffer...)
	if len(merged) > maxPendingAudit {
		slog.Error("audit retry backlog full — newest entries dropped", "dropped", len(merged)-maxPendingAudit)
		merged = merged[:maxPendingAudit]
	}
	s.buffer = merged
}

// discard withdraws e from the pending buffer. Caller holds flushMu.
func (s *AuditService) discard(e *model.AuditEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, b := range s.buffer {
		if b == e {
			s.buffer = append(s.buffer[:i], s.buffer[i+1:]...)
			return
		}
	}
}

func (s *AuditService) VerifyChain(ctx context.Context, from, to time.Time) (bool, error) {
	entries, err := s.store.GetRange(ctx, from, to)
	if err != nil {
		return false, fmt.Errorf("get audit range: %w", err)
	}

	if len(entries) == 0 {
		return true, nil
	}

	// Index by PrevHash and walk the links, rather than trusting GetRange's
	// created_at ASC read order: under concurrent writers, multiple entries
	// can share a microsecond-truncated created_at, and Postgres gives no
	// ordering guarantee among ties -- reading them back in an order that
	// doesn't match the true hash-chain order would produce false "broken
	// chain" errors on genuinely valid data. The hash chain itself
	// (PrevHash -> CurrentHash links) is the one authoritative record of
	// true write order, so verify by walking it directly. This also gives a
	// sharper, more direct fork check: two entries in the window claiming
	// the same PrevHash are caught immediately as a duplicate key, instead
	// of surfacing later as a confusing downstream mismatch.
	byPrevHash := make(map[string]model.AuditEntry, len(entries))
	windowHashes := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		if existing, ok := byPrevHash[e.PrevHash]; ok {
			return false, fmt.Errorf("hash chain forked: entries %s and %s both have prev_hash %s",
				existing.ID.String(), e.ID.String(), e.PrevHash)
		}
		byPrevHash[e.PrevHash] = e
		windowHashes[e.CurrentHash] = struct{}{}
	}

	// Anchor the window from the window's OWN chain topology, not from
	// created_at ordering (2026-09-01 fix -- see AuditStore.HashExists's own
	// comment for the confirmed live defect this replaces). An entry's
	// created_at is stamped at buffer-enqueue time (AuditService.enqueue),
	// but its position in the chain is decided later, at flush time
	// (AuditStore.WithChainLock) -- under >1 replica the two can invert, so
	// a boundary computed from time cannot reliably locate the true
	// predecessor of the window's first entry.
	//
	// The window's own PrevHash/CurrentHash links carry this correctly:
	// exactly one in-window entry's PrevHash points OUTSIDE the window
	// (nothing else in the window claims that hash as its own CurrentHash)
	// -- that entry is where the window's chain segment begins, and its
	// PrevHash IS the true anchor, independent of any timestamp.
	var entryPoint *model.AuditEntry
	for i := range entries {
		e := entries[i]
		if _, insideWindow := windowHashes[e.PrevHash]; insideWindow {
			continue
		}
		if entryPoint != nil {
			return false, fmt.Errorf("hash chain ambiguous: both %s and %s point outside the window with no in-window predecessor",
				entryPoint.ID.String(), e.ID.String())
		}
		entryPoint = &entries[i]
	}
	if entryPoint == nil {
		// Every entry's PrevHash matched another window entry's
		// CurrentHash -- only possible if the chain cycles back on itself,
		// which valid SHA-256 chaining cannot produce.
		return false, fmt.Errorf("hash chain has no entry point: every entry in the window points to another entry also in the window")
	}
	anchor := entryPoint.PrevHash

	// "" is valid on its own only when the window's first entry really is
	// the chain's true genesis (no predecessor exists anywhere) -- the same
	// exemption the pre-2026-09-01 logic already carried. Any other value
	// must be confirmed to actually exist; a fabricated or stale hash here
	// would otherwise verify a chain against a predecessor nothing wrote.
	if anchor != "" {
		exists, err := s.store.HashExists(ctx, anchor)
		if err != nil {
			return false, fmt.Errorf("check chain anchor exists: %w", err)
		}
		if !exists {
			return false, fmt.Errorf("hash chain broken: window's first entry %s claims prev_hash %q, which does not exist in audit_logs",
				entryPoint.ID.String(), anchor)
		}
	}

	verified := 0
	current := anchor
	for {
		e, ok := byPrevHash[current]
		if !ok {
			break
		}

		hashInput := s.serializeForHash(e)
		hash := sha256.Sum256([]byte(hashInput))
		expectedHash := hex.EncodeToString(hash[:])
		if e.CurrentHash != expectedHash {
			return false, fmt.Errorf("hash mismatch at entry %s: expected %s, got %s",
				e.ID.String(), expectedHash, e.CurrentHash)
		}

		mac := hmac.New(sha256.New, s.hmacKey)
		mac.Write([]byte(e.CurrentHash))
		expectedSig := hex.EncodeToString(mac.Sum(nil))
		if e.HMACSignature != expectedSig {
			return false, fmt.Errorf("HMAC mismatch at entry %s", e.ID.String())
		}

		verified++
		current = e.CurrentHash
	}

	if verified != len(entries) {
		return false, fmt.Errorf("hash chain broken: only %d of %d entries in the window are reachable from anchor %q",
			verified, len(entries), anchor)
	}

	return true, nil
}

func (s *AuditService) startFlushLoop() {
	defer close(s.done)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := s.flush(s.flushCtx); err != nil {
				// Never swallow: this silence once hid a table-name defect
				// for the service's entire history.
				slog.Error("audit buffer flush failed — entries re-queued for retry", "error", err)
			}
		case <-s.flushNow:
			if err := s.flush(s.flushCtx); err != nil {
				slog.Error("audit buffer flush failed — entries re-queued for retry", "error", err)
			}
		case <-s.flushCtx.Done():
			if err := s.flush(store.WithPlatformScope(context.Background())); err != nil {
				slog.Error("final audit buffer flush failed on shutdown", "error", err)
			}
			return
		}
	}
}

func (s *AuditService) Stop() {
	s.cancelFlush()
}

// Shutdown stops the flush loop and waits for its final flush, so entries
// buffered in the last seconds before exit are persisted. Stop alone only
// signals; the process could exit before the final flush ran (and main
// never called either, so every restart lost up to 5s of audit rows).
func (s *AuditService) Shutdown(ctx context.Context) error {
	s.cancelFlush()
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *AuditService) serializeForHash(entry model.AuditEntry) string {
	data, _ := json.Marshal(map[string]interface{}{
		"id":            entry.ID.String(),
		"tenant_id":     entry.TenantID.String(),
		"user_id":       userIDToString(entry.UserID),
		"action":        entry.Action,
		"resource_type": entry.ResourceType,
		"resource_id":   entry.ResourceID,
		"metadata":      entry.Metadata,
		"prev_hash":     entry.PrevHash,
		"created_at":    entry.CreatedAt.UTC().Format(time.RFC3339Nano),
	})
	return string(data)
}

func userIDToString(uid *uuid.UUID) string {
	if uid == nil {
		return ""
	}
	return uid.String()
}
