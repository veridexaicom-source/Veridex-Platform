-- 041: the durable record of each user's access-token cutoff (unit 52 D16,
-- gate ledger O36).
--
-- Logout, the admin cutoff and refresh-token replay revoke every access
-- token a user was issued at or before a moment. ForwardAuth enforces that
-- by reading revoked:user:<id> in auth-redis, and until now Redis was the
-- only record of it: auth-redis keeps no data across a restart (save "",
-- appendonly no, an emptyDir), so a restart un-revoked every such token
-- until it expired. CLAUDE.md section 7: Redis is never the sole durable
-- record of anything.
--
-- This table is that record. Each cutoff is written here first, then
-- copied to Redis; auth-service copies every unexpired row back into Redis
-- after a restart, and ForwardAuth denies until it has (D17).
--
-- One row per user, kept at the latest cutoff (GREATEST on conflict, in
-- the store), and only until every token it covers has expired: expires_at
-- is the cutoff plus the access-token lifetime. Expired rows are deleted
-- by auth-service; they change no decision.
--
-- Tenant-scoped like every table: RLS enabled and FORCEd, with the same
-- tenant_isolation and platform_scope policies as migration 036 and no
-- bypass. auth_app gets its DML from migration 031's default privileges.
--
-- Expand-only: the previous image ignores the table. The down migration
-- drops it, which loses only cutoffs younger than the token lifetime.

CREATE TABLE access_token_cutoffs (
    user_id    UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    cutoff_at  TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK (expires_at > cutoff_at)
);

CREATE INDEX idx_access_token_cutoffs_expires ON access_token_cutoffs (expires_at);

ALTER TABLE access_token_cutoffs ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON access_token_cutoffs
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_scope ON access_token_cutoffs
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
