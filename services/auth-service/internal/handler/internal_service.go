package handler

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// InternalServiceHandler serves the narrow /internal/v1/* surface consumed
// by other in-cluster services (currently: notification-service's SMTP
// dispatcher, Wave E T-05.6; hitl-service's T-14c break-glass consumption-
// time role revalidation). Gated by middleware.ServiceAPIKey, not
// JWTAuth/AdminGuard — a distinct, narrower credential class.
type InternalServiceHandler struct {
	userService   *service.UserService
	roleStore     *store.RoleStore
	deptStore     *store.DepartmentStore
	groupStore    *store.GroupStore
	tenantService *service.TenantService
}

func NewInternalServiceHandler(userService *service.UserService, roleStore *store.RoleStore, deptStore *store.DepartmentStore, groupStore *store.GroupStore, tenantService ...*service.TenantService) *InternalServiceHandler {
	h := &InternalServiceHandler{userService: userService, roleStore: roleStore, deptStore: deptStore, groupStore: groupStore}
	if len(tenantService) > 0 {
		h.tenantService = tenantService[0]
	}
	return h
}

// ListActiveCustomerTenantIDs returns only immutable IDs from the authoritative tenant directory.
func (h *InternalServiceHandler) ListActiveCustomerTenantIDs(w http.ResponseWriter, r *http.Request) {
	if h.tenantService == nil {
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "tenant-directory-unavailable", "tenant directory unavailable")
		return
	}
	tenants, err := h.tenantService.List(r.Context(), "active")
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "tenant-directory-unavailable", "tenant directory unavailable")
		return
	}
	ids := make([]string, 0, len(tenants))
	for _, tenant := range tenants {
		if tenant.Type == "customer" {
			ids = append(ids, tenant.ID.String())
		}
	}
	sort.Strings(ids)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"tenant_ids": ids})
}

// ListActiveTenantIDs implements GET /internal/v1/tenants/active-ids: every
// active tenant's ID regardless of tenants.type.
//
// Deliberately NOT the same thing as ListActiveCustomerTenantIDs above, and
// deliberately not a query parameter bolted onto it: that endpoint's
// customer-only filter is load-bearing for its own caller (ingestion-service's
// AdminService.ListStorageStats uses it to keep test tenants out of admin
// storage reporting), so widening it would silently change that report.
//
// The caller here is temporal-workers' TenantProvisioningReconcileWorkflow,
// whose question is "which tenants can upload and therefore need a
// tenant_upload_policies row", and the answer is every active tenant, not
// just customer-typed ones: type='test' tenants demonstrably need policies
// too -- ingestion-service's own load-test tool (cmd/loadtest/main.go) seeds
// one for the type='test' load-test tenant precisely because uploads fail
// without it. Filtering them out here would leave every test tenant whose
// provisioning fast-path failed permanently unable to upload, with no
// backstop -- the exact class of gap the reconciler exists to close.
func (h *InternalServiceHandler) ListActiveTenantIDs(w http.ResponseWriter, r *http.Request) {
	if h.tenantService == nil {
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "tenant-directory-unavailable", "tenant directory unavailable")
		return
	}
	tenants, err := h.tenantService.List(r.Context(), "active")
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "tenant-directory-unavailable", "tenant directory unavailable")
		return
	}
	ids := make([]string, 0, len(tenants))
	for _, tenant := range tenants {
		ids = append(ids, tenant.ID.String())
	}
	sort.Strings(ids)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"tenant_ids": ids})
}

// GetUserEmail implements GET /internal/v1/users/{id}/email. Returns only
// the email — never the full user object — to keep this endpoint's blast
// radius minimal even though the underlying UserService.Get call itself
// returns everything; the response shape is the actual privilege boundary.
func (h *InternalServiceHandler) GetUserEmail(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user ID")
		return
	}

	user, err := h.userService.Get(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "user-not-found", "user not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"email": user.Email})
}

// ListTenantAdminUserIDs implements GET /internal/v1/tenants/{id}/admin-user-ids.
// Gate 1's manual-escalation notification (services/hitl-service) is the
// first caller: "notify the supervisor" resolves to "every active
// tenant-admin for this review's tenant" (2026-08-19 operator decision).
// Returns only IDs, matching GetUserEmail/GetUserPrincipal's minimal-blast-
// radius posture -- the caller resolves each ID to an email individually via
// GetUserEmail, so this endpoint never has to hand out email addresses in
// bulk.
func (h *InternalServiceHandler) ListTenantAdminUserIDs(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}

	ids, err := h.roleStore.GetUserIDsBySystemRole(r.Context(), tenantID, "tenant-admin")
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "role-directory-unavailable", "role directory unavailable")
		return
	}

	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"user_ids": out})
}

// GetUserPrincipal implements GET /internal/v1/users/{id}/principal --
// T-14c's consumption-time role/status revalidation seam (the decision
// record's own text: "Revalidate current eligibility at each approval and
// again at consumption. Frozen approval evidence is required for audit but
// must not replace current-role validation."), extended for T-19a
// (phase-3b.1-t19-scope-aware-routing-decision-record.md S1) to also surface
// department and group membership -- the identity-side inputs T-19's
// eligibility engine matches against a reviewer's own qualification profile.
// Still returns only names/IDs, never the full user object -- same
// minimal-blast-radius posture as GetUserEmail.
//
// BACKWARD COMPATIBILITY, load-bearing, not incidental: `status` and `roles`
// keep their EXACT existing names and meaning. T-14c's authsvc.Client.
// GetPrincipal (hitl-service, already shipped) decodes this response into a
// struct with `json:"roles"` -- renaming that key (the T-19 decision record's
// own JSON sketch uses `auth_roles`) would silently empty break-glass's
// consumption-time revalidation for every caller, since Go's json.Decoder
// leaves a field at its zero value when the expected key is simply absent,
// not an error. `department_ids`/`group_ids` are ADDITIVE new keys, which is
// genuinely safe: the existing decoder has no DisallowUnknownFields call
// (confirmed by reading authsvc/client.go), so unknown keys are ignored, not
// rejected. `roles` IS the "auth roles" concept T-19's S1 describes -- kept
// under its existing name rather than duplicated under a second one.
//
// department_ids is a JSON ARRAY with 0 or 1 elements, not because multiple
// departments are supported -- users.department_id (migration 001) is a
// single nullable column -- but because the T-19 decision record's contract
// speaks in the plural for forward compatibility with a future multi-
// department model. This does not fabricate multiplicity that does not
// exist; it wraps the one value the schema actually has.
//
// 404 covers both "no such user" and, incidentally, any id that was never a
// real row in the users table at all (a service-account id derived by
// token_service.go's ServiceAccountID is a deterministic UUID with no
// corresponding users row) -- the caller must treat 404 identically to
// "not currently a valid human principal", never distinguish the two.
func (h *InternalServiceHandler) GetUserPrincipal(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user ID")
		return
	}

	user, err := h.userService.Get(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "user-not-found", "user not found")
		return
	}

	roles, err := h.roleStore.GetByUser(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "roles-unavailable", "roles could not be read")
		return
	}
	// Only names the token mint would issue: a tenant-owned row named like a
	// reserved role, a platform scope name, or another tenant's role held
	// through a legacy cross-tenant row, is not reported, because the hitl
	// service classifies authority by name (AUTH-ROLE-1, R3; B1-S2).
	roleNames := make([]string, 0, len(roles))
	for _, role := range roles {
		if store.GrantsInTenant(role, user.TenantID) && !store.IsPlatformScopeName(role.Name) {
			roleNames = append(roleNames, role.Name)
		}
	}

	// department_ids: 0 or 1 entries, per the header comment above -- never
	// derived independently of users.department_id, which stays the single
	// source of truth.
	departmentIDs := make([]string, 0, 1)
	if user.DepartmentID != nil {
		departmentIDs = append(departmentIDs, user.DepartmentID.String())
	}

	groups, err := h.groupStore.ListByUser(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "groups-unavailable", "group membership could not be read")
		return
	}
	groupIDs := make([]string, 0, len(groups))
	for _, g := range groups {
		groupIDs = append(groupIDs, g.ID.String())
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"status":         user.Status,
		"roles":          roleNames,
		"department_ids": departmentIDs,
		"group_ids":      groupIDs,
	})
}
