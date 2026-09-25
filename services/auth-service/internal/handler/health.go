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

// Readiness fails only when the database is unreachable. Redis is a soft
// dependency by design (revocation checks, login throttle and shared rate
// limits all fail open), so a Redis outage reports "degraded" but keeps the
// pod in service. Failing readiness on Redis would pull every replica at
// once and turn a cache blip into a full login outage.
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	if dbErr := h.dbHealth(); dbErr != nil {
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "service-unavailable", "database: "+dbErr.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if redisErr := h.redisHealth(); redisErr != nil {
		json.NewEncoder(w).Encode(map[string]string{"status": "degraded", "redis": redisErr.Error()})
		return
	}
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
