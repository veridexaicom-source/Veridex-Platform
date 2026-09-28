package handler

import (
	"encoding/json"
	"net/http"
	"time"
	"github.com/google/uuid"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type AdminAuditHandler struct {
	auditService *service.AuditService
	auditStore   *store.AuditStore
}

func NewAdminAuditHandler(auditService *service.AuditService, auditStore *store.AuditStore) *AdminAuditHandler {
	return &AdminAuditHandler{
		auditService: auditService,
		auditStore:   auditStore,
	}
}

func (h *AdminAuditHandler) Query(w http.ResponseWriter, r *http.Request) {
	var q model.AuditQuery

	if uid := r.URL.Query().Get("user"); uid != "" {
		parsed, err := uuid.Parse(uid)
		if err == nil {
			q.UserID = &parsed
		}
	}
	if tid := r.URL.Query().Get("tenant"); tid != "" {
		parsed, err := uuid.Parse(tid)
		if err == nil {
			q.TenantID = &parsed
		}
	}
	q.Action = r.URL.Query().Get("action")

	if dateRange := r.URL.Query().Get("date_range"); dateRange != "" {
		parsed, err := time.Parse(time.RFC3339, dateRange)
		if err == nil {
			q.DateTo = &parsed
			from := parsed.Add(-24 * time.Hour)
			q.DateFrom = &from
		}
	}

	q.Cursor = r.URL.Query().Get("cursor")

	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := parseInt(l); err == nil && parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}
	q.Limit = limit

	entries, pagination, err := h.auditStore.Query(r.Context(), q)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "query-failed", err.Error())
		return
	}

	resp := model.ListResponse{
		Data:       entries,
		Pagination: *pagination,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
