# auth-service

Build-plan unit 51 (`docs/Engineering Documents/archive/sequential-service-build-plan.md`).
Namespace `veridex-auth` (active; owner `platform-security`).

**Status: verified, and unit 51 is closed (2026-10-05)**, on image
`3f6e398a`. Now runs `d95ed931` (`620d0490` plus revocation checks on its own routes, #540), on top of `620d0490` (`75824e6c` plus the tenant lockout, #525), on top of `75824e6c` (`66e0a62f` plus the offboard wiring fix, #515) (`a4f25883`'s OIDC client secrets and
migration 040, plus T1a D1-D4; see "Image" below), whose live
re-validation is pending. Declared by Application `auth-service`
(`gitops/applications/auth-service.yaml`, sync wave 4, ordering decision O15).
Its data tier is Applications `auth-cnpg` and `auth-redis` (wave 3), behind
`auth-safeguards` (wave 1). All 13 exit-gate items are met, with the evidence
in `docs/evidence/unit-51/` (start at `exit-gate-status.md`). That evidence
exists, but no decision yet allows tenant or production data or the unit 52
ForwardAuth binding: whether O15 condition 3 and O16 are now satisfied is not
decided (ledger row O32). The replicas never share a node (hard spread rule).
The HPA (2–5) owns the replica count; metrics come from metrics-server.

## What is here

| Path | Contents |
|---|---|
| `services/auth-service/` | Go service, ported from k3s-ha `2f269e8a` and hardened (see below) | <!-- provider-drift-ok: records the source commit this service was ported from -->
| `kubernetes/applications/auth-service/` | ServiceAccounts, ConfigMap, Service, Deployment (+ migrate init), PDB, audit-chain CronJob, HPA 2–5 |
| `kubernetes/platform/databases/auth/` | CNPG Cluster `auth` (3 instances, `longhorn-strict-local`), Barman Cloud ObjectStore → `s3://veridex-cnpg-backup/auth`, daily ScheduledBackup, metrics Service |
| `kubernetes/platform/cache/auth-redis/` | auth-redis: TLS 1.3 only under a cert-manager internal CA, ACL users, `noeviction`, no persistence |
| `kubernetes/cluster/auth-safeguards/` | Promotion bundle (O15): quota, limits, tokenless default SA, Gate 34 pair, and the **enforced** network policies (Application `auth-safeguards`, sync wave 1) |
| `.github/workflows/auth-service.yml` | Test (unit + `-race` integration) on every change; publish by digest on `main` |

Backups: CNPG Barman Cloud to Backblaze B2 only. Not Longhorn backupstore, not
Velero (gate ledger O5: one restore mechanism per data set).

## Hardening over the source platform

- Login timing no longer reveals whether an account exists.
- Two-tier lockout (Redis, atomic, unknown emails too): per (email, source)
  and per account. One source can only lock itself.
- Admin-created and bulk-imported passwords meet the same policy.
- Password-reset, MFA and service-token rate limits shared across replicas.
- Client IP comes from `X-Forwarded-For` only via `TRUSTED_PROXY_CIDRS`
  (chi `RealIP` trusted spoofable headers from anyone).
- Zero-rejection signing-key rotation: pre-publish `next_public_key_pem`, switch, retire `previous_public_key_pem`.
- Own tokens validated against the local key set (no HTTP self-fetch, which
  rejected every token for up to 10 minutes after a fresh start).
- No source-platform domain defaults; required config must be non-blank.
- `/readyz` fails only on the database; Redis outages report `degraded`.
- A permission change (role, group, grant or deny) applies at the next
  check: the RBAC cache key carries a generation the database bumps in the
  same commit (migration 039), instead of serving the old set until
  `RBAC_CACHE_TTL` expires.
- Dockerfile pinned by digest; build uses committed `go.mod` only.

## Prerequisites before enabling

1. **Image.** Private package `ghcr.io/veridexaicom-source/veridex-auth-service@sha256:d95ed931506c75e3cac6d31d924b4fb60566fb780464c0ff7945a4f006b7c710`
   (`620d0490` plus #540, from `main` 6f2a473: auth-service's own routes
   enforce revocations, failing closed with 503; no migration, so rolling
   back to `620d0490` is a plain digest revert.)
   (`620d0490`: `75824e6c` plus #525, from `main` 8d901e5: a tenant that leaves active
   locks out its users; no migration, so rolling back to `75824e6c` is a
   plain digest revert.)
   (`75824e6c`: `66e0a62f` plus #515, from `main` 64a4c3b; no migration, so rolling back to
   `66e0a62f` is a plain digest revert. `66e0a62f`'s notes follow.)
   (from `main` 4de7412: T1a D1-D4, #478 and #482, and #499; also unit 52
   D12/D15-D17, #483, with **migration 041** (`access_token_cutoffs`, applied
   live 2026-10-06T06:42:37Z), and #488 (OIDC nonce and verified email).
   **Rolling back to `ffa0fdf2` is not a plain digest revert:** its `migrate`
   fails on schema 41. Use the same three steps as for 040 below, with
   version 41 -> 40 and `041_access_token_cutoffs.down.sql` (drops the
   durable revocation record; it loses only cutoffs younger than the token
   lifetime). Then `ffa0fdf2`, from `main` 1f4986e, no migration. Before
   that, from `main` 54ece8c: OIDC client secrets sealed with `auth-sso-key`, #474,
   **migration 040**; and the tenant checkout hook rewrites the session scope on
   every checkout, #466, no migration. Not #478, which ships in its own bump.
   **Rollback is not a digest revert alone:** the previous image's `migrate`
   fails on schema 40 ("no migration found for version 40"). As the owner
   role (an emergency mutation): (1) `UPDATE schema_migrations SET version =
   39, dirty = false WHERE version = 40`, dropping nothing, so the running
   pods keep their columns; (2) revert the digest and wait until every pod
   runs the old one; (3) run `040_sso_client_secret.down.sql` (drops stored
   OIDC secrets). Step 3 is required before re-applying, or `migrate` fails
   and leaves the schema dirty. Never `migrate -down`: it reverts every
   migration. Tested locally 2026-10-06. Earlier 3f6e398a from b5b92a1: a WebAuthn counter that does not advance and a SAML
   assertion with no audience are refused, unit 51 findings 9 and 10, no migration;
   earlier d1fa96c: a replayed rotated refresh token revokes all of the
   user's tokens, unit 51 finding 8, no migration; earlier cdf81d8: Temporal roles the default authorizer accepts --
   the worker `veridex:write`, the namespace Job `veridex:admin`, the web UI
   `temporal-system:read` (TA-2, ledger O25), no new migration; earlier
   cc89c6d the Temporal workload-token endpoint, TA-2 D8; earlier e3d3c16 /v1/rbac/check bound to the caller and the
   RBAC cache keyed by RLS scope; earlier c142980 tenant role
   permissions, 039 RBAC cache generation,
   036 RLS enforcement, 037 audit intake and partitions, 038 audit
   checkpoints; also `/app/auditworm` for the audit WORM CronJobs), pinned on both the `migrate` init container and the
   `auth-service` container (and the two audit WORM CronJobs), pulled with the `ghcr-pull`
   Secret on the `auth-service` ServiceAccount. A contract test requires the
   two to be the same digest and never a tag or the placeholder; bump both
   together.
2. **Namespace bundle** -- Stage 1 of O15: `veridex-auth` active with Pod
   Security `restricted` and the `auth-safeguards` bundle (quota sized for 3
   CNPG instances + a recovery instance, auth-redis and 6 app pods).
3. **Auth Redis.** Declared in `kubernetes/platform/cache/auth-redis/`.
   Still needed: the `auth-redis-users` Secret (`users.acl` with the default
   user disabled and one auth-service ACL user), SOPS-encrypted with a ksops
   generator as in `../../platform/cache/redis/`.
4. **B2 writer key** -- done 2026-09-25. `veridex-cnpg-backup-auth-writer`
   (bucket `veridex-cnpg-backup`, prefix `auth/`, no delete) created and
   proven by `scripts/New-AuthCnpgB2Writer.ps1`; SOPS-encrypted at
   `kubernetes/platform/databases/auth/auth-cnpg-b2-writer.enc.yaml`, wired by
   its `ksops-generator.yaml`.
5. **Secrets** -- done 2026-09-25 except `auth-smtp`. All other Secrets are
   generated by `scripts/new-auth-secrets.py` (random, encrypted from memory,
   refuses to overwrite) and checked by `--verify` against the cluster age key;
   each directory's `ksops-generator.yaml` decrypts them. `auth-smtp` needs a
   mail-provider account; without it only password-reset email is disabled.
6. **ForwardAuth / routes** (unit 52) only after the service is verified.

## Secret interface

| Secret | Keys | Source |
|---|---|---|
| `auth-db-owner-credentials` | `username`, `password` | generated (`new-auth-secrets.py`); basic-auth, CNPG initdb owner `authuser` |
| `auth-db-credentials` | `database_url` | generated; owner password, `sslmode=verify-full`, CA at `/etc/postgres-ca/ca.crt`; `migrate` init container only |
| `auth-db-app-url` | `database_url` | generated (`new-auth-secrets.py --app-role`); non-owner `auth_app`, same TLS settings; the `auth-service` container |
| `auth-redis-credentials` | `redis_url` | generated; `rediss://auth-service:…@auth-redis.veridex-auth.svc:6379` |
| `auth-redis-users` | `users.acl` | generated; `user default off` + `auth-service` (SHA-256 hash, `+@all -@dangerous`) |
| `auth-audit-key` | `hmac_key` | generated |
| `auth-jwt-signing-key` | `private_key_pem`, optional `next_public_key_pem`, `previous_public_key_pem` | generated RSA-3072; rotated with `scripts/rotate-auth-jwt-key.py` (`internal/auth/keyset.go`) |
| `auth-mfa-key` | `encryption_key_hex` | generated (32 bytes) |
| `auth-sso-key` | `encryption_key_hex` | generated (32 bytes, `new-auth-secrets.py --sso-key`); seals tenant OIDC client secrets |
| `auth-internal-service-key` | `internal_service_api_key` | generated |
| `auth-rag-orchestrator-internal-key` | `internal_service_api_key` | generated; rag-orchestrator must use the same value |
| `auth-cnpg-b2-writer` | `ACCESS_KEY_ID`, `ACCESS_SECRET_KEY` | B2 key via `New-AuthCnpgB2Writer.ps1` |
| `auth-smtp` (optional) | `host`, `username`, `password` | **not created** -- needs a mail provider |

## Network policies

Enforced from promotion (O15), in `kubernetes/cluster/auth-safeguards/`:
default deny, DNS to CoreDNS only, auth-service reachable only from Traefik
and pods labelled `veridex.io/auth-client: "true"` in veridex-apps/-workers/-ai
(plus the audit verifier and vmagent); auth-redis and auth CNPG locked to
their peers. auth-service may also reach the API server (Cilium entity
`kube-apiserver`, 6443) to read the service-account JWKS for workload
tokens (TA-2 D8). Probe ports also admit Cilium's `world` identity, because this
cluster intermittently misclassifies kubelet probes as `world`
(`kubernetes/cluster/policies/argocd-health-probes.yaml`). Enforcement narrows
`TRUSTED_PROXY_CIDRS` trust to those peers.

## Open decisions

- `app.veridexeai.com` (reset links, WebAuthn origin) is still "proposed" in
  `docs/architecture/site-map-delivery-strategy.md`.
- `TRUSTED_PROXY_CIDRS=10.44.0.0/16`: Traefik is a kube-system DaemonSet
  using hostPort (not hostNetwork), so its pods have pod-CIDR IPs (verified
  in `kubernetes/infrastructure/ingress/daemonset.yaml`). Still check real
  client IPs in sessions/audit rows after the first deploy.
- `RAG_ORCHESTRATOR_URL` service name/port is carried over, unverified.
- CNPG sizing is a starting assumption (Gate 26/27 own final tiering).
- The service connects as the database owner; the source platform's RLS
  tests use a separate non-owner role. Decide whether production does too.
