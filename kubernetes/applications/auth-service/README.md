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
| `services/auth-service/` | Go service, ported from k3s-ha `2f269e8a` and hardened (see below) | <!-- provider-drift-ok: records the source commit this service was ported from -->
| `kubernetes/applications/auth-service/` | ServiceAccounts, ConfigMap, Service, Deployment (+ migrate init), HPA 2–5, PDB, audit-chain CronJob |
| `kubernetes/platform/databases/auth/` | CNPG Cluster `auth` (3 instances, `longhorn-strict-local`), Barman Cloud ObjectStore → `s3://veridex-cnpg-backup/auth`, daily ScheduledBackup, metrics Service |
| `kubernetes/platform/cache/auth-redis/` | auth-redis: TLS 1.3 only under a cert-manager internal CA, ACL users, `noeviction`, no persistence |
| `kubernetes/applications/auth-service/network-policies/` | Declared (not enforced) Cilium/K8s policies for the whole namespace |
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
- Dockerfile pinned by digest; build uses committed `go.mod` only.

## Prerequisites before enabling

1. **Image.** Published: `ghcr.io/caribrefresh-source/veridex-auth-service@sha256:e3757a2cd4c40c36c3abc5199a803dcb73021a68ba4f834d1fd5cd33e1508186`
   (public, from `main` 304d838), pinned on both the `migrate` init container
   and the `auth-service` container. A contract test requires the two to be
   the same digest and never a tag or the placeholder; bump both together.
2. **Namespace bundle.** `veridex-auth` promoted from planned, with its deny
   policy, DNS, probe, monitoring, quota (must fit 3 CNPG instances + Redis +
   up to 5 app pods), ServiceAccount and RBAC controls
   (`docs/architecture/namespace-map.md` promotion invariant).
3. **Auth Redis.** Declared in `kubernetes/platform/cache/auth-redis/`.
   Still needed: the `auth-redis-users` Secret (`users.acl` with the default
   user disabled and one auth-service ACL user), SOPS-encrypted with a ksops
   generator as in `../../platform/cache/redis/`.
4. **B2 writer key** -- done 2026-09-25. `veridex-cnpg-backup-auth-writer`
   (bucket `veridex-cnpg-backup`, prefix `auth/`, no delete) created and
   proven by `scripts/New-AuthCnpgB2Writer.ps1`; SOPS-encrypted at
   `kubernetes/platform/databases/auth/auth-cnpg-b2-writer.enc.yaml`, wired by
   its `ksops-generator.yaml`.
5. **Secrets** below, SOPS-encrypted and registered in the secret register.
6. **ForwardAuth / routes** (unit 52) only after the service is verified.

## Secret interface

| Secret | Keys | Notes |
|---|---|---|
| `auth-db-owner-credentials` | `username`, `password` | basic-auth; CNPG initdb owner `authuser` |
| `auth-db-credentials` | `database_url` | `postgres://authuser:…@auth-rw.veridex-auth.svc:5432/authdb?sslmode=verify-full&sslrootcert=/etc/postgres-ca/ca.crt` (hostssl only; CA mounted from the operator-created `auth-ca` Secret, `ca.crt` only) |
| `auth-redis-credentials` | `redis_url` | `rediss://<acl-user>:<password>@auth-redis.veridex-auth.svc:6379`; the CA comes from `REDIS_CA_FILE` (ca.crt projected from `auth-redis-tls`) |
| `auth-redis-users` | `users.acl` | Redis ACL file: `user default off`, plus the auth-service user |
| `auth-audit-key` | `hmac_key` | audit hash-chain key; blank refuses to start |
| `auth-jwt-signing-key` | `private_key_pem`, optional `next_public_key_pem`, `previous_public_key_pem` | RSA; three-step rotation (pre-publish next, switch, retire previous) documented in `internal/auth/keyset.go` |
| `auth-mfa-key` | `encryption_key_hex` | 32-byte AES-256-GCM key, 64 hex chars |
| `auth-internal-service-key` | `internal_service_api_key` | gates `/internal/v1/*` |
| `auth-rag-orchestrator-internal-key` | `internal_service_api_key` | outbound to rag-orchestrator |
| `auth-smtp` (optional) | `host`, `username`, `password` | password-reset email |
| `auth-cnpg-b2-writer` | `ACCESS_KEY_ID`, `ACCESS_SECRET_KEY` | **created** -- prerequisite 4 |

## Network policies (Gate 33)

Declared in `network-policies/` (see its README): default deny, DNS to
CoreDNS, auth-service reachable only from Traefik and pods labelled
`veridex.io/auth-client: "true"` in veridex-apps/-workers/-ai, plus probes and
vmagent. Enforcing them is what narrows `TRUSTED_PROXY_CIDRS` trust to those
peers.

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
