package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/go-chi/chi/v5"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type AdminDepartmentHandler struct {
	deptStore *store.DepartmentStore
}

func NewAdminDepartmentHandler(deptStore *store.DepartmentStore) *AdminDepartmentHandler {
	return &AdminDepartmentHandler{deptStore: deptStore}
}

func (h *AdminDepartmentHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "invalid tenant ID in claims")
		return
	}

	departments, err := h.deptStore.List(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(departments)
}

func (h *AdminDepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "invalid tenant ID in claims")
		return
	}

	var req model.CreateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Name == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "name is required")
		return
	}

	dept, err := h.deptStore.Create(r.Context(), tenantID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dept)
}

func (h *AdminDepartmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	deptID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid department ID")
		return
	}

	var req model.UpdateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}

	dept, err := h.deptStore.Update(r.Context(), deptID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "update-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dept)
}

func (h *AdminDepartmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	deptID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid department ID")
		return
	}

	if err := h.deptStore.Delete(r.Context(), deptID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
