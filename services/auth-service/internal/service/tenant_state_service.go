package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// TenantStateService implements D168's explicit Active -> Suspended ->
// Deprovisioned state machine. nowFunc is injectable so tests can prove the
// grace-period boundary (EG146) without a real 30-day sleep.
type TenantStateService struct {
	store       *store.TenantStateStore
	gracePeriod time.Duration
	nowFunc     func() time.Time
}

func NewTenantStateService(store *store.TenantStateStore, gracePeriod time.Duration) *TenantStateService {
	return &TenantStateService{store: store, gracePeriod: gracePeriod, nowFunc: time.Now}
}

// SetClockForTesting overrides the service's clock. Test-only hook (EG146
// needs to prove a 30-day grace-period boundary without a real 30-day sleep);
// production code must never call this.
func (s *TenantStateService) SetClockForTesting(now func() time.Time) {
	s.nowFunc = now
}

// validTransitions is the explicit state machine: active <-> suspended,
// suspended -> deprovisioned. deprovisioned is terminal (no transitions
// out) -- matches the brief's "no self-service onboarding" posture that a
// deprovisioned tenant needs a fresh admin-initiated provisioning, not a
// resurrection path.
var validTransitions = map[string][]string{
	"active":        {"suspended"},
	"suspended":     {"active", "deprovisioned"},
	"deprovisioned": {},
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// Transition decides and writes the next state under a per-tenant advisory
// lock (store.TransitionAtomic), so two concurrent Transition calls for the
// SAME tenant can never both read the same "latest" snapshot and commit
// mutually-exclusive decisions from it (e.g. one re-activating, one
// deprovisioning, from the same suspended base state) -- confirmed
// reproducible via live concurrency testing before this fix.
func (s *TenantStateService) Transition(ctx context.Context, tenantID uuid.UUID, req *model.TransitionTenantStateRequest, actorID uuid.UUID) (*model.TenantStateTransition, error) {
	if req.ToState != "active" && req.ToState != "suspended" && req.ToState != "deprovisioned" {
		return nil, fmt.Errorf("to_state must be one of active, suspended, deprovisioned")
	}

	now := s.nowFunc()

	return s.store.TransitionAtomic(ctx, tenantID, func(latest *model.TenantStateTransition) (*model.TenantStateTransition, error) {
		fromState := "active" // a tenant with no recorded transition is implicitly active (migration 001 default)
		if latest != nil {
			fromState = latest.ToState
		}

		if !contains(validTransitions[fromState], req.ToState) {
			return nil, fmt.Errorf("invalid transition: %s -> %s is not permitted", fromState, req.ToState)
		}

		var gracePeriodEndsAt *time.Time
		switch req.ToState {
		case "suspended":
			end := now.Add(s.gracePeriod)
			gracePeriodEndsAt = &end
		case "deprovisioned":
			// EG146: a deprovisioned transition is only reachable from
			// suspended (per validTransitions above), and only after that
			// suspension's own grace period has elapsed.
			if latest == nil || latest.GracePeriodEndsAt == nil {
				return nil, fmt.Errorf("cannot deprovision: no grace period recorded for the current suspension")
			}
			if now.Before(*latest.GracePeriodEndsAt) {
				return nil, fmt.Errorf("cannot deprovision before grace period ends at %s (now: %s)", latest.GracePeriodEndsAt, now)
			}
		}

		return &model.TenantStateTransition{
			ID:                uuid.New(),
			TenantID:          tenantID,
			FromState:         fromState,
			ToState:           req.ToState,
			GracePeriodEndsAt: gracePeriodEndsAt,
			TransitionedBy:    actorID,
			Reason:            req.Reason,
			CreatedAt:         now,
		}, nil
	})
}

func (s *TenantStateService) History(ctx context.Context, tenantID uuid.UUID) ([]model.TenantStateTransition, error) {
	return s.store.History(ctx, tenantID)
}
