package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// Independent anchoring of the audit hash chain (migration 038,
// docs/architecture/auth-audit-design.md section 5). Internal only: the
// routes sit under /internal/v1, behind ServiceAPIKey, and are called by the
// audit-worm-anchor and audit-worm-verify CronJobs.

// CreateAuditCheckpoint implements POST /internal/v1/audit/checkpoints: take a
// signed checkpoint of the chain head now.
func (h *InternalGateHandler) CreateAuditCheckpoint(w http.ResponseWriter, r *http.Request) {
	cp, err := h.auditSvc.Checkpoint(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, cp)
}

// PendingAuditCheckpoints implements GET /internal/v1/audit/checkpoints/pending:
// checkpoints whose WORM copy is not yet confirmed, oldest first.
func (h *InternalGateHandler) PendingAuditCheckpoints(w http.ResponseWriter, r *http.Request) {
	cps, err := h.auditSvc.PendingCheckpoints(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if cps == nil {
		cps = []model.AuditCheckpoint{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"checkpoints": cps})
}

// ConfirmAuditCheckpoint implements POST
// /internal/v1/audit/checkpoints/{seq}/anchored: the WORM copy of seq is
// confirmed.
func (h *InternalGateHandler) ConfirmAuditCheckpoint(w http.ResponseWriter, r *http.Request) {
	seq, err := strconv.ParseInt(chi.URLParam(r, "seq"), 10, 64)
	if err != nil || seq < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "seq must be a positive integer"})
		return
	}
	if err := h.auditSvc.ConfirmCheckpointUploaded(r.Context(), seq); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// maxAnchorsBody bounds the verify-full request: 7 years of hourly anchors
// is ~61,000 checkpoints of ~400 bytes.
const maxAnchorsBody = 64 << 20

// VerifyAuditFull implements POST /internal/v1/audit/verify-full: verify the
// whole chain and every anchor in the body (checkpoints as read back from the
// WORM bucket). 200 when everything verifies, 500 with the problems
// otherwise, so a failing check fails its Job.
func (h *InternalGateHandler) VerifyAuditFull(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Anchors []model.AuditCheckpoint `json:"anchors"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAnchorsBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body must be {\"anchors\": [checkpoint, ...]}"})
		return
	}
	rep, err := h.auditSvc.VerifyFull(r.Context(), in.Anchors)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	status := http.StatusOK
	if !rep.OK {
		status = http.StatusInternalServerError
	}
	writeJSON(w, status, rep)
}
