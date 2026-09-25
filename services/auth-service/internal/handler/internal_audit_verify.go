package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// VerifyAuditChain implements GET /internal/v1/audit/verify-chain?hours=N
// (Phase 3e EG-63): the independent hash-chain verification surface. The
// audit-chain-verify CronJob calls this on a schedule; a broken chain (or a
// gap) returns HTTP 500 so the Job fails visibly and
// kube_job_status_failed-based alerting picks it up. Runs the SAME
// VerifyChain the tamper integration test exercises -- prev_hash linkage,
// recomputed SHA-256 per row, and HMAC signature -- over the requested
// window (default 24h, capped at 168h to bound the scan).
func (h *InternalGateHandler) VerifyAuditChain(w http.ResponseWriter, r *http.Request) {
	hours := 24
	if v := r.URL.Query().Get("hours"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 168 {
			http.Error(w, `{"error":"hours must be an integer in [1,168]"}`, http.StatusBadRequest)
			return
		}
		hours = n
	}

	to := time.Now()
	from := to.Add(-time.Duration(hours) * time.Hour)

	w.Header().Set("Content-Type", "application/json")
	ok, err := h.auditSvc.VerifyChain(r.Context(), from, to)
	resp := map[string]any{
		"ok":   ok,
		"from": from.UTC().Format(time.RFC3339),
		"to":   to.UTC().Format(time.RFC3339),
	}
	if err != nil {
		resp["error"] = err.Error()
	}
	if !ok || err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
	json.NewEncoder(w).Encode(resp)
}
