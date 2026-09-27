package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
)

type AdminDSARHandler struct {
	dsarService  *service.DSARService
	auditService *service.AuditService
}

func NewAdminDSARHandler(svc *service.DSARService, audit *service.AuditService) *AdminDSARHandler {
	return &AdminDSARHandler{
		dsarService:  svc,
		auditService: audit,
	}
}

func (h *AdminDSARHandler) SetClearance(w http.ResponseWriter, r *http.Request) {
	var req model.ClearanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.UserID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "user_id is required")
		return
	}
	if req.Level < 0 || req.Level > 4 {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-level", "clearance level must be between 0 and 4")
		return
	}

	if err := h.dsarService.SetClearance(r.Context(), req.UserID, req.Level); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "set-clearance-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		ResourceType: "user",
		ResourceID:   req.UserID.String(),
		Action:       "admin.dsar.set_clearance",
		Metadata: map[string]interface{}{
			"clearance_level": req.Level,
		},
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "clearance updated"})
}

func (h *AdminDSARHandler) AccessExport(w http.ResponseWriter, r *http.Request) {
	var req model.DSARRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.UserID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "user_id is required")
		return
	}

	result, err := h.dsarService.AccessExport(r.Context(), req.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "export-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		ResourceType: "user",
		ResourceID:   req.UserID.String(),
		Action:       "admin.dsar.access_export",
	})

	w.Header().Set("Content-Type", result.ContentType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+result.Filename+"\"")
	w.Write(result.Data)
}

func (h *AdminDSARHandler) Erase(w http.ResponseWriter, r *http.Request) {
	var req model.DSARRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.UserID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "user_id is required")
		return
	}

	if err := h.dsarService.Erase(r.Context(), req.UserID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "erase-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		ResourceType: "user",
		ResourceID:   req.UserID.String(),
		Action:       "admin.dsar.erase",
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "user data erased"})
}
