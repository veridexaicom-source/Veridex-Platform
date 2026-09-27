package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
)

type AdminBulkHandler struct {
	bulkService *service.BulkService
}

func NewAdminBulkHandler(bulkService *service.BulkService) *AdminBulkHandler {
	return &AdminBulkHandler{bulkService: bulkService}
}

func (h *AdminBulkHandler) Import(w http.ResponseWriter, r *http.Request) {
	dryRun := r.URL.Query().Get("dry_run") == "true"

	contentType := r.Header.Get("Content-Type")

	var data []byte

	if contentType == "application/json" {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			middleware.WriteRFC7807(w, http.StatusBadRequest, "read-error", "failed to read request body")
			return
		}
		data = body
	} else {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			middleware.WriteRFC7807(w, http.StatusBadRequest, "parse-error", "failed to parse multipart form")
			return
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-file", "file field is required")
			return
		}
		defer file.Close()

		body, err := io.ReadAll(file)
		if err != nil {
			middleware.WriteRFC7807(w, http.StatusBadRequest, "read-error", "failed to read uploaded file")
			return
		}
		data = body
	}

	job, err := h.bulkService.ImportUsers(r.Context(), data, dryRun)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "import-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if !dryRun {
		w.WriteHeader(http.StatusAccepted)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	json.NewEncoder(w).Encode(job)
}
