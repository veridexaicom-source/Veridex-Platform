DROP FUNCTION IF EXISTS auth_resolve_scim_token_tenant(text);
DROP FUNCTION IF EXISTS auth_resolve_refresh_token_tenant(text);
DROP FUNCTION IF EXISTS auth_resolve_reset_token_tenant(text);
DROP FUNCTION IF EXISTS auth_resolve_activation_tenant(text);
DROP FUNCTION IF EXISTS auth_resolve_login_tenant(text);

DROP POLICY IF EXISTS definer_lookup ON scim_tokens;
DROP POLICY IF EXISTS definer_lookup ON refresh_tokens;
DROP POLICY IF EXISTS definer_lookup ON password_reset_tokens;
DROP POLICY IF EXISTS definer_lookup ON users;
