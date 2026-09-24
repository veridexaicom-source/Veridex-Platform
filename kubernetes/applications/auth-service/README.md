# auth-service (declared, not deployed)

Build-plan unit 51 (`docs/Engineering Documents/sequential-service-build-plan.md`).
Namespace `veridex-auth` (planned; owner `platform-security`).

**Status: declared only.** No Argo CD Application points at this directory or at
`kubernetes/platform/databases/auth/`. `scripts/lint-namespace-contract.py`
rejects any Application targeting a planned namespace, so these manifests cannot
be synced by accident. Turning them on needs its own gate-ledger decision.

## What is here

| Path | Contents |
|---|---|
| `services/auth-service/` | Go service, ported from k3s-ha `2f269e8a` and hardened (see below) |
| `kubernetes/applications/auth-service/` | ServiceAccounts, ConfigMap, Service, Deployment (+ migrate init), HPA 2–5, PDB, audit-chain CronJob |
| `kubernetes/platform/databases/auth/` | CNPG Cluster `auth` (3 instances, `longhorn-strict-local`), Barman Cloud ObjectStore → `s3://veridex-cnpg-backup/auth`, daily ScheduledBackup, metrics Service |

Backups: CNPG Barman Cloud to Backblaze B2 only. Not Longhorn backupstore, not
Velero (gate ledger O5: one restore mechanism per data set).

## Hardening over the source platform

- Login timing no longer reveals whether an account exists.
- Per-account lockout (Redis, atomic, applies to unknown emails too).
- Password-reset, MFA and service-token rate limits shared across replicas.
- Client IP comes from `X-Forwarded-For` only via `TRUSTED_PROXY_CIDRS`
  (chi `RealIP` trusted spoofable headers from anyone).
- Zero-rejection signing-key rotation: pre-publish `next_public_key_pem`, switch, retire `previous_public_key_pem`.
- Own tokens validated against the local key set (no HTTP self-fetch, which
  rejected every token for up to 10 minutes after a fresh start).
- No source-platform domain defaults; required config must be non-blank.
- `/readyz` fails only on the database; Redis outages report `degraded`.
- Dockerfile pinned by digest; build uses committed `go.mod` only.

## Prerequisites before enabling

1. **Image.** No Veridex image exists; both Deployment containers carry an
   all-zero placeholder digest. A build pipeline must publish
   `ghcr.io/caribrefresh-source/veridex-auth-service` and pin its digest.
2. **Namespace bundle.** `veridex-auth` promoted from planned, with its deny
   policy, DNS, probe, monitoring, quota (must fit 3 CNPG instances + Redis +
   up to 5 app pods), ServiceAccount and RBAC controls
   (`docs/architecture/namespace-map.md` promotion invariant).
3. **Auth Redis.** Not declared here. The namespace map places it in
   `veridex-auth`; per O10's bounds it must use TLS, ACL users, the default
   user disabled and no plaintext listener. `REDIS_URL` is then `rediss://…`.
4. **B2 writer key** `auth-cnpg-b2-writer` (bucket-scoped, no delete), created
   by an authorized B2 action and SOPS-encrypted, plus a ksops generator in
   `kubernetes/platform/databases/auth/` (as in `../cluster/`).
5. **Secrets** below, SOPS-encrypted and registered in the secret register.
6. **ForwardAuth / routes** (unit 52) only after the service is verified.

## Secret interface

| Secret | Keys | Notes |
|---|---|---|
| `auth-db-owner-credentials` | `username`, `password` | basic-auth; CNPG initdb owner `authuser` |
| `auth-db-credentials` | `database_url` | `postgres://authuser:…@auth-rw.veridex-auth.svc:5432/authdb?sslmode=verify-full&sslrootcert=/etc/postgres-ca/ca.crt` (hostssl only; CA mounted from the operator-created `auth-ca` Secret, `ca.crt` only) |
| `auth-redis-credentials` | `redis_url` | `rediss://` with an ACL user |
| `auth-audit-key` | `hmac_key` | audit hash-chain key; blank refuses to start |
| `auth-jwt-signing-key` | `private_key_pem`, optional `next_public_key_pem`, `previous_public_key_pem` | RSA; three-step rotation (pre-publish next, switch, retire previous) documented in `internal/auth/keyset.go` |
| `auth-mfa-key` | `encryption_key_hex` | 32-byte AES-256-GCM key, 64 hex chars |
| `auth-internal-service-key` | `internal_service_api_key` | gates `/internal/v1/*` |
| `auth-rag-orchestrator-internal-key` | `internal_service_api_key` | outbound to rag-orchestrator |
| `auth-smtp` (optional) | `host`, `username`, `password` | password-reset email |
| `auth-cnpg-b2-writer` | `ACCESS_KEY_ID`, `ACCESS_SECRET_KEY` | see prerequisite 4 |

## Network flows to declare (Gate 33)

Ingress to auth-service :8080 from Traefik and from the in-cluster callers
(veridex-apps, veridex-workers, veridex-ai); auth-service → auth CNPG :5432,
auth Redis, rag-orchestrator (veridex-ai) :8080, DNS, SMTP :587;
CNPG instances ↔ each other :5432/:8000, cnpg-system → instances :8000,
instances → B2 :443; monitoring → :8080 `/metrics` and :9187.

## Open decisions

- `app.veridexeai.com` (reset links, WebAuthn origin) is still "proposed" in
  `docs/architecture/site-map-delivery-strategy.md`.
- `TRUSTED_PROXY_CIDRS=10.44.0.0/16` assumes Traefik's pod IP is in the pod
  CIDR and the client address survives to Traefik; check real client IPs in
  sessions/audit rows after the first deploy.
- `RAG_ORCHESTRATOR_URL` service name/port is carried over, unverified.
- CNPG sizing is a starting assumption (Gate 26/27 own final tiering).
- The service connects as the database owner; the source platform's RLS
  tests use a separate non-owner role. Decide whether production does too.
