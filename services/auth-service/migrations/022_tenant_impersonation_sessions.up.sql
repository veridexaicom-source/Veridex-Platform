-- D170 (Phase 13a): time-limited, dual-actor-audited break-glass tenant
-- impersonation. audit_ref links each session to the existing hash-chained
-- audit_logs ledger (Process #127, migrations 003/015/016) -- every action
-- taken during a session must produce its own audit_logs row carrying both
-- actor_user_id and target_user_id, not just a single session-start entry.
CREATE TABLE tenant_impersonation_sessions (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID        NOT NULL REFERENCES tenants(id),
    actor_user_id   UUID        NOT NULL REFERENCES users(id),
    target_user_id  UUID        NOT NULL REFERENCES users(id),
    reason          TEXT        NOT NULL,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ NOT NULL,
    ended_at        TIMESTAMPTZ,
    audit_ref       UUID        NOT NULL,
    CHECK (expires_at > started_at)
);
CREATE INDEX idx_impersonation_sessions_tenant ON tenant_impersonation_sessions (tenant_id, started_at DESC);
CREATE INDEX idx_impersonation_sessions_active ON tenant_impersonation_sessions (target_user_id, expires_at) WHERE ended_at IS NULL;

-- Not tenant-RLS-scoped, matching tenant_state_transitions above: written
-- and read exclusively by platform admins (AdminGuard) acting *across*
-- tenants; a suspended session record must stay readable regardless of the
-- target tenant's own RLS session context.
