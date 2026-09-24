package handler

import (
	"encoding/json"
	"net/http"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
)

type HealthHandler struct {
	dbHealth  func() error
	redisHealth func() error
	readyFunc func() bool
}

func NewHealthHandler(dbHealth, redisHealth func() error, readyFunc func() bool) *HealthHandler {
	return &HealthHandler{
		dbHealth:    dbHealth,
		redisHealth: redisHealth,
		readyFunc:   readyFunc,
	}
}

func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "alive"})
}

func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	dbErr := h.dbHealth()
	redisErr := h.redisHealth()

	if dbErr != nil || redisErr != nil {
		status := http.StatusServiceUnavailable
		detail := ""
		if dbErr != nil {
			detail = "database: " + dbErr.Error()
		}
		if redisErr != nil {
			if detail != "" {
				detail += "; "
			}
			detail += "redis: " + redisErr.Error()
		}
		middleware.WriteRFC7807(w, status, "service-unavailable", detail)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
}

func (h *HealthHandler) Startup(w http.ResponseWriter, r *http.Request) {
	if h.readyFunc != nil && !h.readyFunc() {
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "startup-incomplete", "service is still starting up")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "started"})
}
