package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// MembershipLifecycleService is Phase 16.5's D304 orchestration point: the
// ONE place membership termination happens, and the ONE place a terminated
// user's existing credentials are revoked.
//
// Why this exists: VERIFIED at 20162489 (the F-C1/revocation-incident
// investigation this phase's own history records), there were FOUR
// independent paths that could terminate a user -- tenant-admin deactivate,
// SCIM DELETE, SCIM PATCH active=false, and platform-admin soft-delete -- and
// none of them revoked anything. UserService.Update is a bare pass-through
// used for ordinary profile changes too, so it is the wrong place to hang
// termination policy: a display-name change must never accidentally trigger
// a security side effect. This service is the funnel; the four call sites
// become thin adapters that keep their own protocol-specific wire contracts
// (SCIM error shapes, RFC7807, platform-admin responses) and delegate
// everything else here.
type MembershipLifecycleService struct {
	users  *store.UserStore
	tokens *TokenService
	audit  *AuditService
}

func NewMembershipLifecycleService(users *store.UserStore, tokens *TokenService, audit *AuditService) *MembershipLifecycleService {
	return &MembershipLifecycleService{users: users, tokens: tokens, audit: audit}
}

// TerminationSource is a closed set, not a free string, because it becomes
// both an audit field and (later, D311) a metric label -- unbounded label
// cardinality from caller input is exactly the mistake this phase's own
// classifyTransferFailure helper (file-manager, D305) exists to avoid, and
// the same discipline applies here.
type TerminationSource string

const (
	SourceTenantAdmin TerminationSource = "tenant_admin"
	SourceSCIMDelete  TerminationSource = "scim_delete"
	SourceSCIMPatch   TerminationSource = "scim_patch"
	SourceAdminDelete TerminationSource = "admin_delete"
)

// Deactivate sets the user's status to inactive. Idempotent by construction,
// not by a special-cased check: UserStore.Update's `SET status = $n` on an
// already-inactive row is a harmless no-op UPDATE, and RevokeAllUserTokens on
// a user with no live tokens is equally harmless. A repeated request is
// therefore always safe to retry, and each attempt still gets its own audit
// row -- "an idempotent no-op is still an attested request."
//
// actorID is nil for SCIM callers: a SCIM bearer token authenticates an
// external directory-sync client scoped to one tenant and "never carr[ies]
// user-level claims" (scim_auth.go's own doc comment). Recording the actor as
// the SCIM integration principal rather than fabricating a human one is more
// honest than the alternative.
// Returns the correlation id written on the termination's audit row. Callers
// that write their own follow-up audit row MUST carry it through, or the
// field correlates nothing -- see terminate's own note on why a generated
// id that never leaves this method is worse than no field at all.
func (s *MembershipLifecycleService) Deactivate(ctx context.Context, userID uuid.UUID, actorID *uuid.UUID, source TerminationSource) (uuid.UUID, error) {
	return s.terminate(ctx, userID, actorID, source, "inactive", false)
}

// SoftDelete marks the user deleted (deleted_at). Same idempotency reasoning
// as Deactivate: UserStore.SoftDelete's `WHERE deleted_at IS NULL` guard
// makes a repeat call a harmless zero-row UPDATE.
// Returns the correlation id -- same contract as Deactivate.
func (s *MembershipLifecycleService) SoftDelete(ctx context.Context, userID uuid.UUID, actorID *uuid.UUID, source TerminationSource) (uuid.UUID, error) {
	return s.terminate(ctx, userID, actorID, source, "deleted", true)
}

// terminate is the shared orchestration both public methods reduce to.
//
// ORDERING, and why it is not fully atomic. The ideal is "membership
// transition and its audit row commit together or not at all." That would
// require AuditService's own internal chain-lock transaction
// (audit_service.go's flush(), serialized cluster-wide via a Postgres
// advisory lock -- see its own comment on why the fork-prevention mechanism
// exists) to accept and run inside a transaction this method also holds the
// user-status UPDATE in. That is a real, invasive change to the one
// subsystem in this codebase with the least tolerance for a subtle mistake
// -- this repo's own history (project memory: PR #193's audit_chain_head
// multi-replica fork, and a prior chain-break incident) is exactly why. This
// method does NOT attempt that surgery.
//
// Instead: the audit row is written FIRST, via the store's own durable,
// chain-verified LogSyncReturningID -- which already gives the primary
// guarantee that matters: **audit failure blocks the transition.** If the
// audit write fails, this returns an error before touching users.Update or
// users.SoftDelete at all, and nothing changes.
//
// RESIDUAL RISK, disclosed rather than hidden, and stated in full including
// the security half (Tier 2 finding F5, which found the earlier wording
// named only the bookkeeping half):
//
//   - If the audit write succeeds and the SUBSEQUENT status write fails, the
//     audit row and real system state disagree until a retry succeeds (which
//     idempotency, above, makes safe).
//   - If the status write succeeds and TOKEN REVOCATION then fails, the user
//     is inactive but retains a live access token until it expires. That
//     window is bounded by config.TokenTTL -- `TOKEN_TTL`, default **30s**
//     (internal/config/config.go) -- and no NEW credential is obtainable in
//     it, because GenerateTokenPair independently refuses a non-active user.
//     A refresh token is likewise useless: Refresh mints through that same
//     gate. So the exposure is at most one already-issued access token for
//     at most its remaining TTL, not an open-ended one.
//
// Neither case is silently absorbed: every termination writes
// `reconciliation_required` on its audit row (see below) precisely so a
// reconciler can find a transition whose follow-through may not have
// completed, rather than the disagreement being invisible.
//
// DEPARTURE FROM THE DESIGN RECORD, recorded here because a code comment
// silently contradicting a decision is worse than the gap itself: design
// section 1.5 specifies audit and membership writes sharing ONE transaction
// ("resolves the atomicity concern without an outbox"). This implementation
// does not, for the chain-lock reason above -- AuditStore.WithChainLock owns
// its own transaction and exposes no handle a caller could join. That is a
// deliberate, reasoned deviation, now reflected back into
// phase-16.5-design.md section 1.5 rather than left as a comment-level
// override.
func (s *MembershipLifecycleService) terminate(ctx context.Context, userID uuid.UUID, actorID *uuid.UUID, source TerminationSource, targetStatus string, softDelete bool) (uuid.UUID, error) {
	user, err := s.users.Get(ctx, userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("get user %s: %w", userID, err)
	}

	action := "membership.deactivated"
	requestedOperation := "deactivate"
	if softDelete {
		action = "membership.soft_deleted"
		requestedOperation = "soft_delete"
	}

	// Design section 1.7's "repeated deactivation of an already-inactive
	// user" rule: record the attested request either way, but a no-op
	// transition must NOT claim reconciliation is required -- a second
	// reconciliation item for a change that did not happen would be a false
	// history, the same reasoning ErrOwnerUnchanged uses in 16.3.
	alreadyTerminal := user.DeletedAt != nil || (!softDelete && user.Status == targetStatus)

	// Generated here, RETURNED to the caller, and carried onto the
	// caller's own follow-up audit row. A correlation id that never leaves
	// this method correlates nothing while looking like it does -- the same
	// defect class as D305's operation_id being minted, returned, and never
	// written (Tier 2 finding F3). Found by self-review after F4's fix.
	correlationID := uuid.New()

	previousState := user.Status
	if user.DeletedAt != nil {
		previousState = "deleted"
	}

	if _, err := s.audit.LogSyncReturningID(ctx, model.AuditEntry{
		TenantID:     user.TenantID,
		UserID:       actorID,
		Action:       action,
		ResourceType: "user",
		ResourceID:   userID.String(),
		Metadata: map[string]interface{}{
			"source":                     string(source),
			"target_user_id":             userID.String(),
			"requested_operation":        requestedOperation,
			"previous_membership_state":  previousState,
			"resulting_membership_state": targetStatus,
			// Retained alongside the design-named fields above: these two
			// predate section 1.7's contract and existing evidence records
			// reference them by name.
			"previous_status":  user.Status,
			"previous_deleted": user.DeletedAt != nil,
			"resulting_status": targetStatus,
			// owned_document_count / count_status (design section 1.7).
			// auth-service does not query file-manager on the termination
			// path -- adding a synchronous cross-service call inside a
			// security-critical write is a failure mode this path
			// deliberately does not take on. So the count is genuinely
			// unavailable here, and is reported as such: nil, never 0.
			// Section 1.5's rule is explicit -- "never synthesize 0" --
			// because a zero reads as "nothing to clean up", the wrong
			// direction to be wrong in. D306's sweep is the mechanism that
			// actually establishes the count (section 1.6's state-based
			// reconciliation).
			"owned_document_count": nil,
			"count_status":         "unavailable",
			// correlation_id: shared with any reconciliation that follows
			// this transition, so a sweep finding can be joined back to the
			// termination that caused it.
			"correlation_id":          correlationID.String(),
			"reconciliation_required": !alreadyTerminal,
		},
	}); err != nil {
		// Audit failure blocks the transition -- see the method comment.
		return uuid.Nil, fmt.Errorf("record membership-termination audit (transition refused): %w", err)
	}

	if softDelete {
		if err := s.users.SoftDelete(ctx, userID); err != nil {
			return uuid.Nil, fmt.Errorf("soft-delete user %s: %w", userID, err)
		}
	} else {
		status := targetStatus
		if _, err := s.users.Update(ctx, userID, &model.UpdateUserRequest{Status: &status}); err != nil {
			return uuid.Nil, fmt.Errorf("deactivate user %s: %w", userID, err)
		}
	}

	// Part B revocation. RevokeAllUserTokens both revokes the stored refresh-
	// token rows (so Refresh -> GenerateTokenPair's own status gate is moot;
	// the token is dead before it would even be checked) AND writes the
	// Redis revoked:user:<id> issued-at cutoff ForwardAuth checks on every
	// request, closing the bounded existing-access-token window. See
	// docs/build/phases/evidence/phase-16-tranche-c/
	// finding-deactivation-does-not-revoke-credentials.md for the incident
	// this repairs.
	if _, err := s.tokens.RevokeAllUserTokens(ctx, userID); err != nil {
		return correlationID, fmt.Errorf("membership transition for %s committed but token revocation failed: %w", userID, err)
	}
	if err := s.tokens.RevokeAllUserSessions(ctx, userID); err != nil {
		return correlationID, fmt.Errorf("membership transition for %s committed but session revocation failed: %w", userID, err)
	}

	return correlationID, nil
}
