package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// maxDirectoryResolveIDs caps one request. The cap is what keeps a
// resolve-only endpoint from degenerating into a bulk enumeration oracle:
// combined with requiring explicit UUIDs (no wildcard, no prefix search), a
// caller can only ever confirm identities they already had references to.
// 200 comfortably covers a full page of file rows, which is the workload this
// exists for.
const maxDirectoryResolveIDs = 200

// DirectoryHandler serves /v1/directory/* — Phase 16.2/D293.
//
// Why this exists at all: /v1/tenant/users is TenantAdminGuard-gated, so an
// ordinary member has no way to turn a user UUID into a name. Without this,
// every owner/actor field across the product renders a raw UUID for
// non-admins. This is deliberately the narrowest possible surface that fixes
// that: resolve known IDs, nothing else.
type DirectoryHandler struct {
	users *store.UserStore
}

func NewDirectoryHandler(users *store.UserStore) *DirectoryHandler {
	return &DirectoryHandler{users: users}
}

type resolveDirectoryRequest struct {
	UserIDs []string `json:"user_ids"`
}

type resolveDirectoryResponse struct {
	Users []store.DirectoryEntry `json:"users"`
}

// Resolve implements POST /v1/directory/resolve.
//
// POST rather than GET with a query string: a page of file rows can carry
// enough owner IDs to exceed practical URL length limits, and these IDs are
// not a cache key worth having in proxy logs. It is a read despite the verb.
//
// The tenant is taken from the caller's JWT claims and applied in SQL. A
// request containing another tenant's user ID gets that ID omitted from the
// response rather than an error: the caller learns nothing about whether the
// ID exists elsewhere, which is the behaviour EG263 asserts.
//
// Unknown IDs are likewise absent rather than null-filled. Callers must treat
// a missing entry as "unresolvable" and render their own placeholder; the
// response is a lookup result, not a positional mapping.
func (h *DirectoryHandler) Resolve(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	var req resolveDirectoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request-body", "request body is not valid JSON")
		return
	}
	if len(req.UserIDs) > maxDirectoryResolveIDs {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "too-many-ids",
			"at most 200 user_ids may be resolved in one request")
		return
	}

	// A malformed UUID is dropped rather than failing the whole batch. One bad
	// id in a page of fifty should not cost the caller the other forty-nine
	// names, and it cannot be used to probe anything -- it never reaches SQL.
	ids := make([]uuid.UUID, 0, len(req.UserIDs))
	for _, raw := range req.UserIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}

	entries, err := h.users.ResolveDirectory(r.Context(), tenantID, ids)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "directory-resolve-failed",
			"failed to resolve directory entries")
		return
	}
	writeJSON(w, http.StatusOK, resolveDirectoryResponse{Users: entries})
}
