-- Phase 13b Stage 5 (2026-08-02): persist the impersonation access token's
-- JTI on its own session row.
--
-- Defect this closes: ImpersonationService.EndSession could only revoke the
-- token's JTI if the CALLER presented that impersonation token as its own
-- bearer credential. But DELETE /v1/admin/impersonation/sessions/{id} sits
-- behind AdminGuard, which requires an admin:* scope -- and an impersonation
-- token minted for a non-admin target (the ordinary support case) carries the
-- TARGET's scopes, which are empty. So for the common case there was no
-- caller identity that could both pass AdminGuard and supply the JTI:
-- ending a session marked ended_at and wrote the audit row, but the issued
-- access token stayed valid until its natural 30-minute expiry.
--
-- Live-measured 2026-08-02 before this fix: DELETE returned 204, then the
-- same impersonation token still returned 200 on GET /v1/user/info.
--
-- Nullable with no default and no backfill: rows written before this
-- migration genuinely have no recorded JTI, and inventing one would be
-- worse than recording the absence. EndSession keeps its existing
-- caller-supplied-JTI path as a fallback for those legacy rows.
ALTER TABLE tenant_impersonation_sessions
    ADD COLUMN IF NOT EXISTS token_jti UUID;

COMMENT ON COLUMN tenant_impersonation_sessions.token_jti IS
    'JTI of the access token minted for this session, recorded at StartSession so EndSession can revoke it regardless of which admin ends the session. NULL for sessions created before migration 027.';
