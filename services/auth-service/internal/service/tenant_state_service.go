package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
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
	if err := validToState(req.ToState); err != nil {
		return nil, err
	}
	now := s.nowFunc()
	return s.store.TransitionAtomic(ctx, tenantID, func(latest *model.TenantStateTransition) (*model.TenantStateTransition, error) {
		return s.next(tenantID, latest, req, actorID, now)
	})
}

// EnsureState is Transition for the lifecycle workflow (T1a plan section
// 8.4): a tenant already in req.ToState is left as it is, and that is a
// success (changed false), not an invalid same-state transition. So a
// retried activity whose first attempt committed, or an offboarding of a
// tenant an admin already suspended, does not fail the workflow. Every
// other rule is Transition's, decided under the same per-tenant lock:
// active -> deprovisioned is still refused, and so is a deprovision before
// the current suspension's grace period ends. The returned transition is
// nil when the tenant has no recorded transition and stays active.
func (s *TenantStateService) EnsureState(ctx context.Context, tenantID uuid.UUID, req *model.TransitionTenantStateRequest, actorID uuid.UUID) (*model.TenantStateTransition, bool, error) {
	if err := validToState(req.ToState); err != nil {
		return nil, false, err
	}
	now := s.nowFunc()
	changed := false
	t, err := s.store.TransitionAtomic(ctx, tenantID, func(latest *model.TenantStateTransition) (*model.TenantStateTransition, error) {
		// TransitionAtomic may run decide again after a deadlock retry, so
		// changed reflects only the attempt that committed (AUTH-ROLE-1, R8).
		changed = false
		if currentState(latest) == req.ToState {
			return nil, nil
		}
		changed = true
		return s.next(tenantID, latest, req, actorID, now)
	})
	if err != nil {
		return nil, false, err
	}
	return t, changed, nil
}

func validToState(to string) error {
	if to != "active" && to != "suspended" && to != "deprovisioned" {
		return fmt.Errorf("to_state must be one of active, suspended, deprovisioned")
	}
	return nil
}

// currentState is the state latest leaves the tenant in; a tenant with no
// recorded transition is implicitly active (migration 001 default).
func currentState(latest *model.TenantStateTransition) string {
	if latest == nil {
		return "active"
	}
	return latest.ToState
}

// next decides the transition from latest to req.ToState, or refuses it.
func (s *TenantStateService) next(tenantID uuid.UUID, latest *model.TenantStateTransition, req *model.TransitionTenantStateRequest, actorID uuid.UUID, now time.Time) (*model.TenantStateTransition, error) {
	fromState := currentState(latest)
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
}

func (s *TenantStateService) History(ctx context.Context, tenantID uuid.UUID) ([]model.TenantStateTransition, error) {
	return s.store.History(ctx, tenantID)
}
