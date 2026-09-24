package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

// SCIMHandler serves D165's RFC 7644 surface. Every method resolves its
// tenant from middleware.GetSCIMTenant (the bearer token's own scope), never
// from a client-supplied header/param -- a SCIM client authenticates as
// exactly one tenant and cannot address any other.
type SCIMHandler struct {
	scimService *service.SCIMService
}

func NewSCIMHandler(svc *service.SCIMService) *SCIMHandler {
	return &SCIMHandler{scimService: svc}
}

func (h *SCIMHandler) writeSCIMError(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.SCIMError{
		Schemas: []string{model.SCIMErrorSchema},
		Detail:  detail,
		Status:  http.StatusText(status),
	})
}

func (h *SCIMHandler) tenant(r *http.Request) (uuid.UUID, bool) {
	return middleware.GetSCIMTenant(r.Context())
}

func (h *SCIMHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenant(r)
	if !ok {
		h.writeSCIMError(w, http.StatusUnauthorized, "no tenant context")
		return
	}

	var scimUser model.SCIMUserResource
	if err := json.NewDecoder(r.Body).Decode(&scimUser); err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	created, err := h.scimService.CreateUser(r.Context(), tenantID, scimUser)
	if err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *SCIMHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenant(r)
	if !ok {
		h.writeSCIMError(w, http.StatusUnauthorized, "no tenant context")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	user, err := h.scimService.GetUser(r.Context(), tenantID, id)
	if err != nil {
		h.writeSCIMError(w, http.StatusNotFound, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/scim+json")
	json.NewEncoder(w).Encode(user)
}

// PatchUser handles the SCIM "active" toggle (deactivation) -- the only
// user-level PATCH operation D165 implements.
func (h *SCIMHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenant(r)
	if !ok {
		h.writeSCIMError(w, http.StatusUnauthorized, "no tenant context")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var patch model.SCIMPatchOp
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	for _, op := range patch.Operations {
		if op.Path == "active" || op.Path == "" {
			if active, isBool := op.Value.(bool); isBool {
				updated, err := h.scimService.SetUserActive(r.Context(), tenantID, id, active)
				if err != nil {
					h.writeSCIMError(w, http.StatusBadRequest, err.Error())
					return
				}
				w.Header().Set("Content-Type", "application/scim+json")
				json.NewEncoder(w).Encode(updated)
				return
			}
		}
	}
	h.writeSCIMError(w, http.StatusBadRequest, "no supported PATCH operation found")
}

// DeleteUser deactivates rather than hard-deletes, matching this platform's
// soft-delete-only policy for user records.
func (h *SCIMHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenant(r)
	if !ok {
		h.writeSCIMError(w, http.StatusUnauthorized, "no tenant context")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	if err := h.scimService.DeactivateUser(r.Context(), tenantID, id); err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SCIMHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenant(r)
	if !ok {
		h.writeSCIMError(w, http.StatusUnauthorized, "no tenant context")
		return
	}

	var scimGroup model.SCIMGroupResource
	if err := json.NewDecoder(r.Body).Decode(&scimGroup); err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	created, err := h.scimService.CreateGroup(r.Context(), tenantID, scimGroup)
	if err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *SCIMHandler) GetGroup(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenant(r)
	if !ok {
		h.writeSCIMError(w, http.StatusUnauthorized, "no tenant context")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid group id")
		return
	}

	group, err := h.scimService.GetGroup(r.Context(), tenantID, id)
	if err != nil {
		h.writeSCIMError(w, http.StatusNotFound, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/scim+json")
	json.NewEncoder(w).Encode(group)
}

// PatchGroup is D166's actual directory/group sync trigger -- see
// SCIMService.PatchGroupMembers.
func (h *SCIMHandler) PatchGroup(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenant(r)
	if !ok {
		h.writeSCIMError(w, http.StatusUnauthorized, "no tenant context")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid group id")
		return
	}

	var patch model.SCIMPatchOp
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := h.scimService.PatchGroupMembers(r.Context(), tenantID, id, patch)
	if err != nil {
		h.writeSCIMError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/scim+json")
	json.NewEncoder(w).Encode(updated)
}
