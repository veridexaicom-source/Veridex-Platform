package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/go-chi/chi/v5"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

type AdminJobHandler struct {
	bulkService *service.BulkService
}

func NewAdminJobHandler(bulkService *service.BulkService) *AdminJobHandler {
	return &AdminJobHandler{bulkService: bulkService}
}

func (h *AdminJobHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	jobID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid job ID")
		return
	}

	job, err := h.bulkService.GetJob(r.Context(), jobID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "job-not-found", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}
