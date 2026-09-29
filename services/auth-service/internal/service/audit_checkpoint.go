package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// checkpointDigest is the canonical content of a checkpoint: everything but
// its own hash, signature and upload time. The same bytes go to the WORM
// bucket, so a verifier can recompute checkpoint_hash from the object alone.
func checkpointDigest(c *model.AuditCheckpoint) string {
	b, _ := json.Marshal(map[string]any{
		"created_at":           c.CreatedAt.UTC().Format(time.RFC3339Nano),
		"head_hash":            c.HeadHash,
		"row_count":            c.RowCount,
		"prev_checkpoint_hash": c.PrevCheckpointHash,
	})
	return string(b)
}

func (s *AuditService) signCheckpoint(c *model.AuditCheckpoint) {
	sum := sha256.Sum256([]byte(checkpointDigest(c)))
	c.CheckpointHash = hex.EncodeToString(sum[:])
	mac := hmac.New(sha256.New, s.hmacKey)
	mac.Write([]byte(c.CheckpointHash))
	c.HMACSignature = hex.EncodeToString(mac.Sum(nil))
}

// checkpointValid recomputes c's hash and signature from its content.
func (s *AuditService) checkpointValid(c *model.AuditCheckpoint) bool {
	want := *c
	s.signCheckpoint(&want)
	return hmac.Equal([]byte(want.CheckpointHash), []byte(c.CheckpointHash)) &&
		hmac.Equal([]byte(want.HMACSignature), []byte(c.HMACSignature))
}

// Checkpoint records the current chain head (migration 038). Pending chain
// work is flushed first, so the checkpoint covers every entry already
// recorded.
func (s *AuditService) Checkpoint(ctx context.Context) (*model.AuditCheckpoint, error) {
	dctx, cancel := dbContext(ctx, syncWriteTimeout)
	defer cancel()
	if err := s.flush(dctx); err != nil {
		return nil, fmt.Errorf("flush before checkpoint: %w", err)
	}
	return s.store.Checkpoint(dctx, s.signCheckpoint)
}

// PendingCheckpoints lists checkpoints whose WORM copy is not yet confirmed.
func (s *AuditService) PendingCheckpoints(ctx context.Context) ([]model.AuditCheckpoint, error) {
	dctx, cancel := dbContext(ctx, logWriteTimeout)
	defer cancel()
	return s.store.PendingCheckpoints(dctx, 500)
}

// ConfirmCheckpointUploaded records the WORM copy of seq.
func (s *AuditService) ConfirmCheckpointUploaded(ctx context.Context, seq int64) error {
	dctx, cancel := dbContext(ctx, logWriteTimeout)
	defer cancel()
	return s.store.MarkCheckpointUploaded(dctx, seq)
}

// VerificationReport is the outcome of VerifyFull. OK is true only when
// Problems is empty.
type VerificationReport struct {
	OK              bool     `json:"ok"`
	Rows            int64    `json:"rows"`
	AnchorsChecked  int      `json:"anchors_checked"`
	AnchorsArchived int      `json:"anchors_archived"`
	Problems        []string `json:"problems,omitempty"`
}

// maxProblems keeps a report readable when something is badly wrong.
const maxProblems = 50

// VerifyFull verifies the whole chain, not a window, and every anchor given:
//
//  1. every row's hash and HMAC recompute;
//  2. roots, forks and tips are exactly the recorded baseline (migration
//  038. -- with those tolerated, one root, no new fork and only the head
//     childless imply a single unbroken chain covering every row;
//  3. the head is a row, or, for an empty chain, a baseline root;
//  4. each anchor (a checkpoint as copied to the WORM bucket) has a valid
//     hash and HMAC, matches the database's checkpoint of the same seq, and
//     its head is still in the chain. A chain rebuilt after an anchor was
//     taken loses that anchor's head, even by someone holding the HMAC key.
//     An anchor whose head was archived by retention is counted, not
//     checked here: it was verified before its partition was dropped.
func (s *AuditService) VerifyFull(ctx context.Context, anchors []model.AuditCheckpoint) (*VerificationReport, error) {
	ctx = store.WithPlatformScope(ctx)
	rep := &VerificationReport{}
	add := func(format string, a ...any) {
		if len(rep.Problems) < maxProblems {
			rep.Problems = append(rep.Problems, fmt.Sprintf(format, a...))
		}
	}

	if err := s.store.ScanAll(ctx, func(e *model.AuditEntry) error {
		rep.Rows++
		want := *e
		s.hashEntry(e.PrevHash, &want)
		if want.CurrentHash != e.CurrentHash {
			add("row %s: stored hash %s, recomputed %s", e.ID, e.CurrentHash, want.CurrentHash)
		} else if !hmac.Equal([]byte(want.HMACSignature), []byte(e.HMACSignature)) {
			add("row %s: HMAC mismatch", e.ID)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	sh, err := s.store.Shape(ctx)
	if err != nil {
		return nil, err
	}
	allowedRoot := func(h string) bool {
		_, r := sh.Baseline["root"][h]
		_, a := sh.Baseline["archived"][h]
		return r || a
	}
	for h, n := range sh.Roots {
		if !allowedRoot(h) {
			add("%d row(s) point at parent %q, which no row has and no baseline records: rows were removed", n, h)
		}
	}
	for h, n := range sh.Forks {
		if base, ok := sh.Baseline["fork"][h]; !ok || base != n {
			add("parent %q has %d children (baseline %d): the chain forks", h, n, base)
		}
	}
	for h := range sh.Tips {
		if _, ok := sh.Baseline["tip"][h]; !ok {
			add("row %s has no successor and is not the head: the chain after it was removed or never linked", h)
		}
	}
	if rep.Rows > 0 {
		if ok, err := s.store.HashExists(ctx, sh.Head); err != nil {
			return nil, err
		} else if !ok {
			add("chain head %s is not a row", sh.Head)
		}
	} else if !allowedRoot(sh.Head) {
		add("empty chain, but head %q is not a recorded root", sh.Head)
	}

	// Every checkpoint the database says was copied must be among the anchors
	// read back from the bucket: a missing one means the WORM copy is gone,
	// or the anchors given are not the bucket's.
	uploaded, err := s.store.UploadedSeqs(ctx)
	if err != nil {
		return nil, err
	}
	given := make(map[int64]bool, len(anchors))
	for _, a := range anchors {
		given[a.Seq] = true
	}
	for _, seq := range uploaded {
		if !given[seq] {
			add("checkpoint %d is recorded as anchored but is not among the WORM anchors", seq)
		}
	}

	if len(anchors) > 0 {
		seqs := make([]int64, 0, len(anchors))
		for _, a := range anchors {
			seqs = append(seqs, a.Seq)
		}
		dbCps, err := s.store.CheckpointsBySeq(ctx, seqs)
		if err != nil {
			return nil, err
		}
		inDB := make(map[int64]model.AuditCheckpoint, len(dbCps))
		for _, c := range dbCps {
			inDB[c.Seq] = c
		}
		sort.Slice(anchors, func(i, j int) bool { return anchors[i].Seq < anchors[j].Seq })
		for i, a := range anchors {
			a := a
			if !s.checkpointValid(&a) {
				add("anchor %d: its hash or HMAC does not verify", a.Seq)
				continue
			}
			// Checkpoints form their own chain: adjacent anchors must link.
			if i > 0 && anchors[i-1].Seq == a.Seq-1 && a.PrevCheckpointHash != anchors[i-1].CheckpointHash {
				add("anchor %d: does not link to anchor %d", a.Seq, a.Seq-1)
			}
			if db, ok := inDB[a.Seq]; !ok || db.CheckpointHash != a.CheckpointHash {
				add("anchor %d: the database's checkpoint differs from the WORM copy, or is missing", a.Seq)
				continue
			}
			if _, archived := sh.Baseline["archived"][a.HeadHash]; archived {
				rep.AnchorsArchived++
				continue
			}
			present, err := s.store.HashExists(ctx, a.HeadHash)
			if err != nil {
				return nil, err
			}
			if !present && !(a.RowCount == 0 && allowedRoot(a.HeadHash)) {
				add("anchor %d: head %s is no longer in the chain -- history before it was rewritten", a.Seq, a.HeadHash)
				continue
			}
			rep.AnchorsChecked++
		}
	}
	rep.OK = len(rep.Problems) == 0
	return rep, nil
}
