-- 033: RLS design phase 2c-2 (docs/architecture/auth-service-rls-design.md).
-- The only cross-tenant path the runtime role gets: SECURITY DEFINER
-- functions that map a pre-tenant secret to its tenant_id and return nothing
-- else. The caller then opens store.InTenant(that tenant) and runs the normal,
-- RLS-scoped store method, which keeps every validity check (expiry, used,
-- revoked, status). No password hash, token row or user row ever leaves one
-- of these functions.
--
-- Nothing calls them yet (phase 2c-3 wires the callers), so this migration
-- changes no behaviour.
--
-- Hardening, per function: owned by the migration runner; pinned
-- search_path with pg_temp last (so a temporary object cannot shadow a
-- table); schema-qualified tables; STABLE; EXECUTE revoked from PUBLIC and
-- granted to auth_app only.

-- The functions run as the migration runner, whom FORCE ROW LEVEL SECURITY
-- binds like anyone else. Today admin_bypass admits their reads; phase 3
-- drops admin_bypass. These SELECT-only policies, for the migration runner
-- alone (CURRENT_USER is resolved to that role when the policy is created),
-- keep the resolvers working after that. auth_app is unaffected.
CREATE POLICY definer_lookup ON users FOR SELECT TO CURRENT_USER USING (true);
CREATE POLICY definer_lookup ON password_reset_tokens FOR SELECT TO CURRENT_USER USING (true);
CREATE POLICY definer_lookup ON refresh_tokens FOR SELECT TO CURRENT_USER USING (true);
CREATE POLICY definer_lookup ON scim_tokens FOR SELECT TO CURRENT_USER USING (true);

-- Login: the earliest-created active account with this email
-- (UserStore.GetByEmailGlobal's rule).
CREATE FUNCTION auth_resolve_login_tenant(p_email text) RETURNS uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
AS $$
    SELECT tenant_id FROM public.users
    WHERE LOWER(email) = LOWER(p_email) AND deleted_at IS NULL AND status = 'active'
    ORDER BY created_at ASC
    LIMIT 1
$$;

-- Password-reset request: as login, but 'invited' accounts too
-- (UserStore.GetActivatableByEmailGlobal's rule).
CREATE FUNCTION auth_resolve_activation_tenant(p_email text) RETURNS uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
AS $$
    SELECT tenant_id FROM public.users
    WHERE LOWER(email) = LOWER(p_email) AND deleted_at IS NULL AND status IN ('active', 'invited')
    ORDER BY created_at ASC
    LIMIT 1
$$;

-- Password-reset confirmation: the reset token's user's tenant.
CREATE FUNCTION auth_resolve_reset_token_tenant(p_token_hash text) RETURNS uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
AS $$
    SELECT u.tenant_id
    FROM public.password_reset_tokens t
    JOIN public.users u ON u.id = t.user_id
    WHERE t.token_hash = p_token_hash
$$;

-- Token refresh: the refresh token's user's tenant.
CREATE FUNCTION auth_resolve_refresh_token_tenant(p_token_hash text) RETURNS uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
AS $$
    SELECT u.tenant_id
    FROM public.refresh_tokens t
    JOIN public.users u ON u.id = t.user_id
    WHERE t.token_hash = p_token_hash
$$;

-- SCIM: the SCIM token's tenant. token_hash is unique per tenant only; a
-- cross-tenant collision of SHA-256 hashes of random tokens is not a
-- practical case, and ORDER BY makes the result deterministic regardless.
CREATE FUNCTION auth_resolve_scim_token_tenant(p_token_hash text) RETURNS uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
AS $$
    SELECT tenant_id FROM public.scim_tokens
    WHERE token_hash = p_token_hash
    ORDER BY created_at ASC
    LIMIT 1
$$;

REVOKE ALL ON FUNCTION
    auth_resolve_login_tenant(text),
    auth_resolve_activation_tenant(text),
    auth_resolve_reset_token_tenant(text),
    auth_resolve_refresh_token_tenant(text),
    auth_resolve_scim_token_tenant(text)
FROM PUBLIC;

GRANT EXECUTE ON FUNCTION
    auth_resolve_login_tenant(text),
    auth_resolve_activation_tenant(text),
    auth_resolve_reset_token_tenant(text),
    auth_resolve_refresh_token_tenant(text),
    auth_resolve_scim_token_tenant(text)
TO auth_app;
