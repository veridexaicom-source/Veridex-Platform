package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// ImpersonationService implements D170's break-glass tenant impersonation.
type ImpersonationService struct {
	store        *store.ImpersonationStore
	userStore    *store.UserStore
	auditService *AuditService
	tokenService *TokenService
	redisClient  rueidis.Client
	sessionTTL   time.Duration
}

func NewImpersonationService(
	store *store.ImpersonationStore,
	userStore *store.UserStore,
	auditService *AuditService,
	tokenService *TokenService,
	redisClient rueidis.Client,
	sessionTTL time.Duration,
) *ImpersonationService {
	return &ImpersonationService{
		store:        store,
		userStore:    userStore,
		auditService: auditService,
		tokenService: tokenService,
		redisClient:  redisClient,
		sessionTTL:   sessionTTL,
	}
}

// StartSession opens a break-glass session and mints its token in one call:
// the session row (with its audit_ref) must exist BEFORE the token is
// usable, so a token can never outlive -- or exist without -- its own audit
// trail record.
func (s *ImpersonationService) StartSession(ctx context.Context, actorID uuid.UUID, req *model.StartImpersonationRequest) (*model.TenantImpersonationSession, *model.TokenPair, error) {
	target, err := s.userStore.Get(ctx, req.TargetUserID)
	if err != nil {
		return nil, nil, fmt.Errorf("target user not found: %w", err)
	}

	now := time.Now()
	sessionID := uuid.New()
	expiresAt := now.Add(s.sessionTTL)

	// Process #127: the session-start entry is itself the FIRST dual-actor
	// audit row -- LogSyncReturningID (not the buffered Log) because the
	// session (and the token about to be minted) must not exist before this
	// write is durably persisted (EG147's audit requirement is not
	// best-effort), and audit_ref needs the entry's real ID, not a hash prefix.
	auditRef, err := s.auditService.LogSyncReturningID(ctx, model.AuditEntry{
		TenantID:     target.TenantID,
		UserID:       &actorID,
		ResourceType: "tenant_impersonation_session",
		ResourceID:   sessionID.String(),
		Action:       "admin.impersonation.start",
		Metadata: map[string]interface{}{
			"target_user_id": req.TargetUserID.String(),
			"reason":         req.Reason,
		},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("write session-start audit entry: %w", err)
	}

	// The token is minted BEFORE the session row is written so its JTI can be
	// stored on that row in the same INSERT (migration 027). Ordering is safe:
	// the session-start audit entry above is already durably persisted, so the
	// "no token exists without its audit trail" invariant still holds -- and a
	// token whose session row failed to insert is inert, because every
	// downstream check resolves the session by impersonation_session_id.
	pair, jti, err := s.tokenService.GenerateImpersonationTokenPair(ctx, actorID, req.TargetUserID, sessionID, expiresAt)
	if err != nil {
		return nil, nil, fmt.Errorf("generate impersonation token: %w", err)
	}

	sess := &model.TenantImpersonationSession{
		ID:           sessionID,
		TenantID:     target.TenantID,
		ActorUserID:  actorID,
		TargetUserID: req.TargetUserID,
		Reason:       req.Reason,
		StartedAt:    now,
		ExpiresAt:    expiresAt,
		AuditRef:     auditRef,
		TokenJTI:     jti,
	}
	if err := s.store.Create(ctx, sess); err != nil {
		return nil, nil, err
	}

	return sess, pair, nil
}

// EndSession ends a session early. Marks the DB row ended_at (its own audit
// trail) and revokes the underlying token's specific JTI in Redis, matching
// the reserved `revoked:jti:<jti>` key ForwardAuthHandler's revocationChecker
// already reads (see forward_auth.go) -- any OTHER service validating this
// token via ForwardAuth will reject it immediately. This does NOT affect
// auth-service's own JWTValidation path, which does not currently consult
// JTI revocation at all (a pre-existing gap, not introduced or fixed here).
//
// The JTI to revoke comes from the session row (migration 027), NOT from the
// caller. The `jti` parameter is only a fallback for pre-027 rows that have
// none recorded. Rationale (Phase 13b Stage 5, live-measured): the caller can
// only supply a JTI by presenting the impersonation token as its own bearer
// credential, but this route is behind AdminGuard (admin:* scope) and an
// impersonation token for a non-admin target carries the target's empty
// scopes -- so in the ordinary support case no caller could ever satisfy both
// conditions, and revocation silently no-opped while returning 204.
func (s *ImpersonationService) EndSession(ctx context.Context, id, jti uuid.UUID, actorID uuid.UUID) error {
	sess, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if sess.TokenJTI != uuid.Nil {
		jti = sess.TokenJTI
	}
	if err := s.store.End(ctx, id); err != nil {
		return err
	}

	// Metadata must be non-nil: audit_logs.metadata is NOT NULL and a nil Go
	// map encodes as SQL NULL, which flush() would reject (found while
	// testing this feature -- see the Phase 13a evidence doc for the
	// broader pre-existing pattern this exposed elsewhere in this file).
	s.auditService.Log(ctx, model.AuditEntry{
		TenantID:     sess.TenantID,
		UserID:       &actorID,
		ResourceType: "tenant_impersonation_session",
		ResourceID:   id.String(),
		Action:       "admin.impersonation.end",
		Metadata:     map[string]interface{}{},
	})

	if s.redisClient != nil && jti != uuid.Nil {
		ttl := time.Until(sess.ExpiresAt)
		if ttl <= 0 {
			ttl = time.Second
		}
		// ended_at above is the durable record; RevocationSync copies it back
		// into Redis after a restart (unit 52 D17). If this copy fails, remove
		// the marker so ForwardAuth denies until that rebuild (D15).
		rc := cache.NewRevocationCache(s.redisClient)
		if err := rc.WriteRevokedJTI(ctx, jti, ttl); err != nil {
			revocationCacheWriteFailures.WithLabelValues("jti").Inc()
			slog.Warn("impersonation end reached the database but not Redis; forcing a rebuild", "session_id", id, "error", err)
			if derr := rc.InvalidateMarker(ctx); derr != nil {
				slog.Warn("could not remove the revocation marker", "error", derr)
			}
		}
	}
	return nil
}

func (s *ImpersonationService) Get(ctx context.Context, id uuid.UUID) (*model.TenantImpersonationSession, error) {
	return s.store.Get(ctx, id)
}
