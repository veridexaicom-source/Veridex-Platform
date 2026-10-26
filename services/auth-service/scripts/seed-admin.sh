#!/bin/bash
# Seed/refresh the platform admin user into the auth-service database.
# Idempotent: safe to run repeatedly (e.g. as an ArgoCD PostSync hook). A
# re-run rotates the password hash when it changed and resurrects a
# soft-deleted account, but otherwise leaves the row untouched.
#
# Prerequisites:
#   - PostgreSQL must be running and accessible
#   - The auth database must exist and migrations must be run
#     (migration 001 creates users/roles and UNIQUE(tenant_id, email);
#      migration 004 seeds the 'superadmin' and 'tenant-admin' roles)
#
# Secrets are injected as environment variables and never committed to Git:
#   DATABASE_URL                - full postgres connection string (required)
#   SEED_ADMIN_EMAIL            - admin email (required; no default)
#   SEED_ADMIN_PASSWORD_HASH    - bcrypt hash of the admin password (required)
#   SEED_ADMIN_DISPLAY_NAME     - display name (optional; default below)
#
# The hash must be a bcrypt hash that auth.VerifyPassword accepts
# (golang.org/x/crypto/bcrypt, CompareHashAndPassword -- cost 12 matches
# internal/auth/password.go's HashPassword). Generate one with:
#   htpasswd -bnBC 12 '' '<password>' | tr -d ':\n'   # yields a $2y$ hash
# or via the service itself (auth.HashPassword).
#
# This is a bootstrap path only: it runs raw SQL against the database and
# therefore bypasses the audited /v1/admin/users/{id}/roles HTTP API. Prefer
# the audited API for any role change after first bootstrap.
#
# Usage:
#   DATABASE_URL='postgres://...' \
#   SEED_ADMIN_PASSWORD_HASH='$2a$12$...' \
#   ./scripts/seed-admin.sh

set -euo pipefail

DB_URL="${DATABASE_URL:?DATABASE_URL is required}"
if [ -z "${SEED_ADMIN_PASSWORD_HASH:-}" ]; then
  echo "seed-admin.sh: the admin password hash env var is required" >&2
  exit 1
fi
ADMIN_EMAIL="${SEED_ADMIN_EMAIL:?SEED_ADMIN_EMAIL is required}"
ADMIN_DISPLAY_NAME="${SEED_ADMIN_DISPLAY_NAME:-Platform Admin}"

# Normalize email the same way UserStore.Create does (lowercase + trim) so the
# UNIQUE(tenant_id, email) lookup stays meaningful and login matches.
ADMIN_EMAIL="$(printf '%s' "$ADMIN_EMAIL" | tr '[:upper:]' '[:lower:]' | xargs)"

TENANT_ID='00000000-0000-0000-0000-000000000000'

echo "Ensuring seed admin ${ADMIN_EMAIL} exists for tenant ${TENANT_ID}..."

# Values go in as psql variables and are quoted by psql (:'name'), never
# pasted into the SQL text, so a quote in any value cannot break or inject
# into the statement. ON_ERROR_STOP makes a failed statement fail the script.
psql "$DB_URL" -v ON_ERROR_STOP=1 \
  -v tenant_id="$TENANT_ID" \
  -v admin_email="$ADMIN_EMAIL" \
  -v admin_hash="$SEED_ADMIN_PASSWORD_HASH" \
  -v admin_name="$ADMIN_DISPLAY_NAME" <<'SQL'
-- Idempotent upsert: insert the admin, or on conflict restore a soft-deleted
-- row and/or rotate the password hash. The WHERE guard makes the UPDATE a
-- no-op when the row is already active and the hash is unchanged, so this can
-- be reconciled endlessly without churning updated_at.
INSERT INTO users (id, tenant_id, email, password_hash, display_name, status, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  :'tenant_id',
  :'admin_email',
  :'admin_hash',
  :'admin_name',
  'active',
  NOW(),
  NOW()
)
ON CONFLICT (tenant_id, email) DO UPDATE SET
  password_hash = EXCLUDED.password_hash,
  display_name  = EXCLUDED.display_name,
  deleted_at    = NULL,
  status        = 'active',
  updated_at    = NOW()
WHERE users.deleted_at IS NOT NULL
   OR users.password_hash IS DISTINCT FROM EXCLUDED.password_hash;

-- Idempotent role assignment. user_roles is (user_id, role_id) with no
-- tenant_id column -- membership is resolved through the user's own tenant.
-- Only the System tenant's own is_system rows are assigned: a tenant may own
-- a role with the same name, which must never be granted (plan AUTH-ROLE-1,
-- R4). The role match is literal, not a psql variable.
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.tenant_id = :'tenant_id'
  AND u.email = :'admin_email'
  AND r.tenant_id = '00000000-0000-0000-0000-000000000000'
  AND r.is_system
  AND r.name IN ('superadmin', 'tenant-admin')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Fail closed: the admin must now hold both system roles. A missing system
-- row (or a missing user) makes this a division by zero, which
-- ON_ERROR_STOP turns into a failed script instead of a silent no-op.
SELECT 1 / (count(*) = 2)::int AS both_system_roles_assigned
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE u.tenant_id = :'tenant_id'
  AND u.email = :'admin_email'
  AND r.tenant_id = '00000000-0000-0000-0000-000000000000'
  AND r.is_system
  AND r.name IN ('superadmin', 'tenant-admin');
SQL

echo "Seed admin reconciliation complete."
