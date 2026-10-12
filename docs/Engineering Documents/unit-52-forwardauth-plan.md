# Unit 52 — Traefik ForwardAuth Activation — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` 2026-10-05, for owner review. Owner decisions Q1 to Q3 taken 2026-10-05 (ledger O35), Q4 the same day (ledger O36). FA-0 closed 2026-10-05 (#480); FA-1 closed 2026-10-06 (`docs/evidence/unit-52/fa1-closure-2026-10-06.md`). FA-2: D11 and D13 reached production early through two T1a image bumps (`87f603f`, `cc829de`), recorded in `docs/evidence/unit-52/d13-live-2026-10-06.md` and accepted after the fact in ledger O38; D14 live since 2026-10-06 11:31Z (#510); D6-D10 and the EG17 re-run not done. This document authorizes nothing |
| Owner | Platform Engineering |
| Created | 2026-10-05 |
| Last revised | 2026-10-06 |
| Target | netcup production cluster: Traefik v3.7.13 (`kube-system`, DaemonSet `traefik-ingress-ds`) and auth-service (`veridex-auth`) |
| Governing decisions | Gate ledger O15, O16, O32, O33, O34 (O34 authorizes this plan only), O35 (Q1 to Q3), O36 (Q4); build plan unit 52 (`sequential-service-build-plan.md` line 130); repository contract `.claude/CLAUDE.md` |
| Source facts | `services/auth-service/internal/handler/forward_auth.go`; `services/auth-service/internal/router/router.go`; `kubernetes/infrastructure/ingress/daemonset.yaml` and `crds.yaml`; `kubernetes/cluster/auth-safeguards/10-netpol-auth-service.yaml`; `scripts/Invoke-Unit51InClusterTests.ps1` |
| Supersedes | None |

This plan follows `docs/planning-standard.md`. Deliverable and Exit Gate
numbers are cumulative across all phases. Each phase that changes the cluster
needs its own authorization under `AGENTS.md` section 12 (the owner's own interactive message, section 16); Traefik is a
networking component, so phase FA-2 is a high-risk operation.

## 1. Objective

Put Traefik's ForwardAuth in front of a route and prove, through Traefik
itself and with real auth-service tokens, that:

- a request with an absent, malformed, tampered, expired or revoked token
  never reaches the backend;
- the identity headers the backend receives come only from auth-service, so
  a client cannot spoof them; and
- a backend that trusts those headers cannot be reached around Traefik.

The result is a tested, reusable binding (a Middleware chain plus a CI lint)
that unit 98 applies to each real service when it is exposed.

## 2. Preconditions and Dependencies

- Unit 51 (Auth Service) Verified: closed, 13 of 13 items
  (`docs/evidence/unit-51/exit-gate-status.md`, ledger O32). `DOCUMENTED`
  (the status file) and evidenced there.
- O15 condition 3 and O16 lifted, unit 52 planning authorized: ledger O34
  (merged `301e747a`). `VERIFIED` in the ledger on `main`.
- ForwardAuth endpoint `GET /v1/auth/forward` exists and is routed.
  `VERIFIED` in `router.go:228`. It is `GET` only.
- Traefik's Middleware CRD supports `forwardAuth` with `authRequestHeaders`,
  `authResponseHeaders`, `authResponseHeadersRegex`, `trustForwardHeader`,
  `maxResponseBodySize` and `preserveRequestMethod`. `VERIFIED` in
  `kubernetes/infrastructure/ingress/crds.yaml` (lines 1468-1552).
- Network path Traefik → auth-service:8080 is allowed. `VERIFIED` in the repo
  (`10-netpol-auth-service.yaml`) and live on 2026-10-05: the live
  CiliumNetworkPolicy carries the `kube-system` / `app.kubernetes.io/name:
  traefik` rule, both Traefik pods carry that label, and `auth-safeguards` is
  Synced/Healthy on 2026-10-05 (at `301e747a`, later at `26e217e5`). No policy restricts Traefik's egress
  (`kubectl get cnp,ccnp -A`, 2026-10-05).
- No application backend exists to bind: `kubernetes/applications/
  file-manager`, `frontend` and `ingestion-service` are empty, and
  `veridex-apps` and `veridex-edge` are `planned` namespaces. `VERIFIED`
  2026-10-05. Hence the probe route (section 8.1).
- Owner decisions Q1 to Q3 (section 8.1): taken 2026-10-05, recorded as
  ledger O35. Q1 = A, Q2 = fail closed with a Redis heartbeat, Q3 = a new
  fixture authorization for unit 52.
- auth-redis is a single instance (`replicas: 1`, `VERIFIED` in
  `20-deployment.yaml` and live 2026-10-05). No Redis exporter or Redis-down
  alert exists; the only signal is ForwardAuth's error counter, which moves
  only when requests arrive (`VERIFIED`, `vmalert-deployment.yaml`).

## 3. Scope

### 3.1 In Scope

- The ForwardAuth binding: a strip-identity-headers Middleware followed by a
  forwardAuth Middleware, with the exact header contract of section 8.3.
- An isolated proof of Traefik's behavior in CI (phase FA-1).
- A binding lint in CI, reusable by unit 98.
- One live probe route to a pinned echo backend, on an internal Traefik
  entrypoint with no host port (phase FA-2, if Q1 = A).
- ForwardAuth's revocation check fails closed on a Redis error (Q2).
- A Redis heartbeat in auth-service and its alerts (Q2).
- Live tests with real tokens, a rollback drill and a closure record.

### 3.2 Out of Scope

- Exposing any real service to the internet: unit 98.
- Promoting `veridex-apps` or `veridex-edge`: their own units.
- Route-level authorization (which user may call which API): auth-service
  authenticates and lists roles; each backend authorizes. Units 55 onward.
- Cookie or browser sign-in through ForwardAuth: the handler reads only the
  `Authorization: Bearer` header (`VERIFIED`, `extractBearerToken`). The
  frontend's sign-in path is its own unit.
- Redis high availability: a separate change before unit 98 (section 15).
- Public auth-service routes (login, refresh): unit 98.

### 3.3 Prohibited Shortcuts

- Testing auth-service's endpoint directly and calling it a Traefik proof.
  Unit 51 already did that (T1, T2, T4, T8); this unit proves what the
  backend receives through Traefik.
- `trustForwardHeader: true`, or `forwardedHeaders.trustedIPs` on the
  entrypoint, to make a test pass.
- A probe backend that is reachable from outside Traefik.
- A hand-applied Middleware, route or Traefik flag kept as the final state.
- Reusing unit 51's fixture authorization (O20) for unit 52's test users.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| P1 ForwardAuth decision | Auth | Each request on a bound route | Request headers (`Authorization`, `X-Request-ID`) | 200 + identity headers, or 401 | Traefik returns the denial; backend not called | `MODIFIED` (now on a Traefik path) |
| P2 Header strip | Platform | Each request on a bound route, before P1 | Client request headers | Request without identity headers | None (stateless) | `NEW` |
| P3 Binding lint | Platform | Every CI run that touches routes | Repository manifests | Pass/fail | CI failure | `NEW` |

## 5. Invariants

1. No request reaches a bound backend unless auth-service answered 2xx for it.
2. The identity headers a bound backend receives (`X-User-ID`, `X-Tenant-ID`,
   `X-Roles`, `X-PII-Clearance`) come only from auth-service's response for
   that request. A client-supplied value never passes, whether or not
   auth-service returns that header.
3. If auth-service or its Redis is unreachable or errors, the request is
   denied (fail closed). A Redis failure is detected within about a minute
   whether or not any request arrives (the heartbeat).
4. A backend that trusts identity headers accepts traffic only from Traefik.
5. Unit 52 publishes nothing new to the internet: host ports stay 80 and 443,
   and no DNS record or public Certificate is added (if Q1 = A). Traefik
   never watches a namespace that holds auth-service secrets.
6. Every bound route uses the same chain in the same order: strip, then
   forwardAuth. The CI lint enforces it.
7. Every change is in Git and reversible by revert.

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Binding design and threat model: chain, header contract, probe design | security | Platform | `docs/architecture/forwardauth-binding.md` | None |
| D2 | Owner decisions Q1 to Q3 | decision | Owner | `docs/evidence/gate-ledger.md` row | D1 |
| D3 | Middleware chain, probe echo backend, probe route and probe network policies for `veridex-policy-test`, as harness fixtures that no Application reconciles | manifest | Platform | `tests/forwardauth/` | D2 |
| D4 | Isolated ForwardAuth harness and its CI job | test | Platform | `scripts/test-forwardauth-isolated.py`, `.github/workflows/ci.yml` | D3 |
| D5 | Binding lint and its tests; it also fails unless the probe manifests under `kubernetes/cluster/policy-test/` are identical to the tested ones under `tests/forwardauth/`, apart from the lines the lint lists | test | Platform | `scripts/lint-forwardauth-bindings.py`, `tests/test_lint_forwardauth_bindings.py` | D3 |
| D6 | Traefik internal probe entrypoint and `veridex-policy-test` watch | manifest | Platform | `kubernetes/infrastructure/ingress/daemonset.yaml` | D4, D5 |
| D7 | The probe added to the existing `policy-test` Application's path (no new Application), with the namespace purpose updated | manifest | Platform Security | `kubernetes/cluster/policy-test/`, `kubernetes/cluster/namespaces/active/veridex-policy-test.yaml` | D3, D6, D13 |
| D8 | Live test script and its evidence, with the Q3 fixture scripts (`New-Unit52TestFixtures.ps1`, `Remove-Unit52TestFixtures.ps1`, derived from unit 51's) | test | Platform | `scripts/Test-ForwardAuthLive.ps1`, `scripts/New-Unit52TestFixtures.ps1`, `scripts/Remove-Unit52TestFixtures.ps1`, `docs/evidence/unit-52/` | D7 |
| D9 | Rollback drill evidence | evidence | Platform | `docs/evidence/unit-52/` | D8 |
| D10 | Closure record | evidence | Plan owner | `docs/evidence/unit-52/closure.md` | D8, D9, D14 |
| D11 | ForwardAuth fails closed on a Redis error, with tests | code | Auth | `services/auth-service/internal/handler/forward_auth.go` and its tests | D2 |
| D12 | Redis heartbeat in auth-service: every 15 s, `EXISTS` and `SET` (TTL 60 s) on the sentinel key `revoked:jti:hb:<pod name>` (not a UUID, and the checks read exact keys), with a unit test that the revocation checks never read it; exports last-success time and failures | code | Auth | `services/auth-service/` (new heartbeat, wired in `cmd/server/main.go`) | D2 |
| D13 | auth-service image with D11, D12 and D15 to D17, pinned by digest and deployed; its migrate init container applies migration 041 | manifest | Auth | `kubernetes/applications/auth-service/deployment.yaml` | D11, D12, D15, D16, D17 |
| D14 | Heartbeat, not-loaded and fail-closed alerts, with rule tests: `AuthRedisHeartbeatStale`, `AuthRevocationNotLoaded` (`auth_revocation_loaded == 0` on a replica, held 2 m), and the replacement for `AuthRevocationCheckFailingOpen` | manifest | Platform | `kubernetes/infrastructure/monitoring/vmalert-deployment.yaml`, `tests/vmalert/auth-service.test.yml` | D13 |
| D15 | Revocation writes: database record first (its failure fails the call); a failed Redis copy is counted and removes the marker, so ForwardAuth denies until rebuilt, with tests | code | Auth | `services/auth-service/internal/service/token_service.go`, `impersonation_service.go` and tests | D2 |
| D16 | Migration 041: `access_token_cutoffs`, tenant-scoped, RLS FORCEd, `tenant_isolation` and `platform_scope` policies, with its down migration and store code | migration | Auth | `services/auth-service/migrations/041_access_token_cutoffs.up.sql` and `.down.sql`, `internal/store/` | D2 |
| D17 | Database-first cutoff writes, the `revoked:loaded` marker, fail-closed while unloaded, and rehydration from the database, with tests | code | Auth | `services/auth-service/internal/service/token_service.go`, `internal/handler/forward_auth.go`, heartbeat | D12, D15, D16 |

## 7. Capability Maturity

Every phase and build verification uses these exact definitions:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

Build plan unit 52 and this plan. The header contract is section 8.3.

### 7.2 Coded

auth-service's handler is Coded (`forward_auth.go`). The Middleware chain,
harness, lint and probe are not.

### 7.3 Declared

The auth-service network policy is Declared (`auth-safeguards`). The chain and
probe become Declared only when D7 merges.

### 7.4 Reconciled

auth-service and `auth-safeguards` are Reconciled (Synced/Healthy at
`301e747a` and later `26e217e5`, 2026-10-05). The probe is not.

### 7.5 Running

auth-service runs (2 replicas, unit 51 item 4). The probe does not exist.

### 7.6 Verified

auth-service's endpoint is Verified directly (unit 51 T1, T2, T4, T8). No
behavior through Traefik is Verified.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| ForwardAuth endpoint (auth-service) | Yes | Yes | Yes | Yes | Yes | Yes | `Verified` | Unit 51 status file, items 9 and 10 |
| Network path Traefik → auth-service | Yes | Yes | Yes | Yes | Yes | No | `Verified` | Policy live 2026-10-05; no traffic test yet (EG8) |
| ForwardAuth fail-closed on Redis error | Yes | No | No | No | No | No | `Verified` | EG15, EG17, EG20 |
| Revocation writes report failure | Yes | No | No | No | No | No | `Verified` | EG22, EG17 |
| Durable revocation record and rehydration | Yes | No | No | No | No | No | `Verified` | EG23, EG24 |
| Redis heartbeat and alert | Yes | No | No | No | No | No | `Verified` | EG16, EG18, EG19, EG20 |
| Traefik ForwardAuth chain | Yes | No | No | No | No | No | `Verified` | EG2-EG5, EG8, EG9 |
| Edge header-spoofing protection | Yes | No | No | No | No | No | `Verified` | EG3, EG9 |
| Probe route and echo backend | Yes | No | No | No | No | No | `Verified` | EG7, EG10, EG11 |
| Binding lint | Yes | No | N/A | N/A | N/A | No | `Verified` | EG6. N/A: a CI check is not a workload |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Owning layer: Kubernetes manifests in Git, for the Middleware chain and the
probe, and for Traefik's flags (`daemonset.yaml`). No auth-service code
changes unless Q2 asks for one.

The chain, per bound route, in the route's own namespace (Traefik's
`allowCrossNamespace` is off: the flag is absent from `daemonset.yaml` (`VERIFIED`)
and its default is false (`DOCUMENTED`, Traefik provider reference), so a route can
only use Middlewares in its own namespace):

1. `strip-identity-headers`: a `headers` Middleware whose
   `customRequestHeaders` set each identity header to `""`, and also each
   underscore spelling (`X_User_ID`, `X_Tenant_ID`, `X_Roles`,
   `X_PII_Clearance`), which Traefik documents as removing it (`DOCUMENTED`,
   Traefik headers middleware reference; proved in EG3).
2. `forwardauth`: `address: http://auth-service.veridex-auth.svc.cluster.local:8080/v1/auth/forward`,
   `authRequestHeaders: [Authorization, X-Request-ID]` (cookies and other
   client headers are not sent to auth-service), `authResponseHeaders` the
   four identity headers plus `X-Request-ID`, `trustForwardHeader: false`,
   `preserveRequestMethod: false` (the endpoint is `GET` only; `VERIFIED`
   `router.go:228`), and `maxResponseBodySize: 4096`.

The client's `Authorization` header is passed on to the backend on purpose,
because a backend that verifies the JWT itself needs it.


Both are needed. `authResponseHeaders` replaces "any existing conflicting
headers" (`VERIFIED`, CRD description). The FA-1 harness showed that it also
removes a hyphenated client header that auth-service did not return, but not
the underscore spellings (`VERIFIED`, isolated_runtime, Traefik v3.7.13); the
strip removes those, and EG5 proves each layer is load-bearing on its own.

Rejected: an `authResponseHeadersRegex` such as `^X-`. It would copy any
`X-` header auth-service ever adds, which widens the trusted set silently.

**Ingestion binding (owner, 2026-10-05: "keep Q1 = A with the best security
for ingestion").** When unit 98 binds the ingestion service, it uses defense
in depth, not one or the other:

- ForwardAuth at the edge, with this chain: bad, expired and revoked tokens
  stop at Traefik and never reach ingestion.
- Ingestion verifies the JWT itself (signature, expiry, issuer, audience,
  tenant) and takes identity only from the verified token. It ignores the
  identity headers, as its plan already requires ("JWT/workload identity
  supplies tenant and actor identity; spoofed headers are ignored and
  negatively tested", `enterprise-ingestion-service-plan.md` section 11).
- Its own revocation check fails closed like D11, so revocation is not
  enforced only at the edge.
- Its network policy admits Traefik and its named in-cluster callers only;
  every in-cluster caller presents its own token (workload identity), never
  forwarded identity headers.
- Its negative tests include every EG3 spoof case sent straight to the
  service, plus a valid edge token for another tenant.

These are requirements on unit 98 and the ingestion plan; this plan records
them so the binding contract is fixed now.

**Q1, the probe. Decided 2026-10-05: A (ledger O35).** There
is no real backend to bind (section 2). Options:

- **A (recommended).** A pinned echo backend (`traefik/whoami`, by digest),
  its route and the chain in `veridex-policy-test` (active, owner
  `platform-security`, purpose "Permanent target for disposable policy
  regression tests", classification `synthetic-only`; `VERIFIED` in its
  Namespace manifest), on a new internal Traefik entrypoint `probe` (`:8446`)
  with **no host port**. Pod IPs are not routable from outside the cluster
  (`DOCUMENTED` in the auth-service policy's own comments). Testers reach it
  from an in-cluster pod. No DNS, no certificate, nothing published. Traefik
  starts watching `veridex-policy-test`; the lint (D5) allows IngressRoutes
  there only on the `probe` entrypoint.

  Not `veridex-auth`: Traefik's ClusterRole can read Secrets in every
  namespace (`VERIFIED`, `rbac.yaml`), and the CRD provider loads Secrets
  from the namespaces it watches (`DOCUMENTED`, Traefik provider behavior),
  so watching `veridex-auth` would put auth-service's signing key and
  database credentials in the memory of the internet-facing pod. The lint
  refuses `veridex-auth` in Traefik's watch list.
- **B.** The same probe on the public `publicsecure` entrypoint with its own
  hostname, DNS record and Let's Encrypt certificate. Closer to unit 98, but
  publishes a new internet route, and DNS is not in Git (`UNKNOWN` how
  `temporal.veridexeai.com` was created).
- **C.** No live probe: phase FA-1 only, live binding deferred to the first
  real service under unit 98. Smallest change, but the live proof waits for
  units 55 to 98.

Both A and B restart the Traefik DaemonSet once (a flag change), one node at a
time (`maxUnavailable: 1`, `VERIFIED`).

**Q2, Redis failure. Decided 2026-10-05: fail closed, with a heartbeat
(ledger O35).** Today ForwardAuth's revocation check lets a request through on
a Redis error (`VERIFIED`, `forward_auth.go`; alert
`AuthRevocationCheckFailingOpen`, P1, no hold), so during a Redis outage a
revoked token keeps working until it expires (about 15 minutes; unit 51 T8 saw
401 at 906 s). The decision:

- **Fail closed (D11).** A Redis error on either revocation check (JTI or user
  cutoff) denies the request with 503 and problem type
  `revocation-unavailable`, and counts
  `forward_auth_results_total{result="revocation_unavailable"}`. 503, not
  401: the token is not bad, the check is unavailable, and a 401 would send
  clients into refresh and sign-in loops during an outage. Traefik passes any
  non-2xx back and does not call the backend, so 503 still denies. A
  malformed cutoff value in Redis also fails closed: today it fails open
  (`VERIFIED`, `IsUserRevoked`). D11 also accepts a client `X-Request-ID`
  only if it is at most 64 characters of `[A-Za-z0-9-]`, else generates one.
- **Heartbeat (D12).** Every 15 s, with a 5 s timeout, auth-service runs the
  same kind of commands the revocation path uses, on the same client: an
  `EXISTS` and a `SET` with a short TTL on a per-pod sentinel key under the
  revocation key prefix (it can never match a real JTI, which is a UUID).
  That covers TLS, the network path, the ACL user's key permissions and the
  write path (`maxmemory 128mb` with `noeviction` refuses writes when full,
  `VERIFIED`, `10-config.yaml`). A plain `PING` would not. It exports, per
  pod, `auth_redis_heartbeat_last_success_timestamp_seconds` (set to the
  process start time at startup, so a pod that never reaches Redis goes
  stale after 60 s instead of reading 0) and
  `auth_redis_heartbeat_failures_total`. It detects a failure with no
  traffic at all, which the error counter cannot.
- **Alerts (D14).** `AuthRedisHeartbeatStale`, per replica: as built, the
  heartbeat value has not changed for 2 m (`changes(...[2m]) == 0`), held
  1 m, on a replica that is scraped and up. This needs no clock agreement
  between pod and VictoriaMetrics; an age threshold of 60 s would have paged
  falsely, because the scrape interval is 60 s. `AuthRedisHeartbeatMissing`
  covers the metric being absent while the service is up. Per replica, because one pod cut off from
  Redis denies its share of requests while the others succeed (2 to 5
  replicas under the HPA, `VERIFIED`, `hpa.yaml`). P1, because fail-closed
  makes a Redis outage an outage of every bound route. Summary: "Redis
  unreachable or refusing commands from this auth-service replica; bound
  routes on it are denied". During an outage the existing
  `AuthServiceServerErrors` (5xx) alert fires too; that duplicate is
  accepted. These parameters are
  plan design, not part of the owner's decision. The existing
  `AuthRevocationCheckFailingOpen` is replaced by one that says requests are
  being denied.
- **Cost, accepted:** auth-redis is a single instance, so a Redis outage now
  denies every bound request until Redis is back. Redis high availability is
  owed before unit 98 (section 15).
- **Revocation writes (D15).** Logout, the admin cutoff and ending an
  impersonation session wrote their revocation key and discarded the error
  (`VERIFIED`: `token_service.go:211`, `impersonation_service.go:153`), so a
  revocation during a Redis outage, or refused at `maxmemory`, was lost
  without a signal. As built (changed from "fail the call with 503" during
  the build, because a logout cannot be retried once its refresh token is
  revoked): the database record is written first and its failure fails the
  call; a failed Redis copy is counted
  (`auth_revocation_cache_write_failures_total`) and removes the marker, so
  ForwardAuth denies until the copy is rebuilt. If Redis cannot even take
  the `DEL`, ForwardAuth cannot read Redis either and denies, and the next
  sync tick (at most 15 s) repairs the copy.

**Q4, revocation durability. Decided 2026-10-05: the lasting record lives in
the auth database (ledger O36).** auth-redis keeps no data across a restart
(`save ""`, `appendonly no`, an `emptyDir` volume; `VERIFIED` in
`10-config.yaml` and `20-deployment.yaml`, and live), so today a Redis restart
deletes every revocation and revoked tokens work again until they expire (up
to `TOKEN_TTL`, default 15 m, `VERIFIED`, `config.go`). That conflicts with
CLAUDE.md section 7 ("Never the sole durable record of anything").

What the database already holds (`VERIFIED`, migrations): ending an
impersonation session sets `tenant_impersonation_sessions.ended_at`, and the
session row carries the token's JTI (`token_jti`, migration 027), so JTI
revocations are already durable. The user-wide access-token cutoff (logout,
admin cutoff, refresh replay) exists only in Redis: `refresh_tokens.revoked_at`
marks refresh tokens, not the cutoff time, and an admin cutoff for a user with
no live refresh token leaves no database trace.

The design:

- **D16, the record.** Migration 041 adds `access_token_cutoffs` (user,
  tenant, cutoff time, expiry), tenant-scoped with RLS enabled and FORCEd and
  the same `tenant_isolation` and `platform_scope` policies as migration 036,
  with no bypass policy. It is an expand-only migration; its down migration
  drops the table, which loses nothing that matters after 15 minutes.
- **D17, write and recover.** Every cutoff is written to the database first
  (in the same transaction as the refresh-token revocation where there is
  one; as built, the cutoff is recorded before the refresh-token revocation
  so either step can be retried), then to Redis. A database failure fails
  the call. A Redis failure is handled as D15 describes. A marker key in
  Redis (`revoked:loaded`, no TTL) says Redis holds the database's
  revocations. ForwardAuth checks the marker last, after the revocation
  reads, and denies (503 `revocation-unavailable`) while it is missing. Every
  15 s each replica copies every unexpired cutoff and every unexpired
  ended-session JTI from the database into Redis with its remaining TTL,
  keeping the later cutoff of each (a Lua script; scripts are allowed by the
  auth-redis ACL, `VERIFIED` by `ACL DRYRUN` on the pinned Redis 8.8.3
  image), and sets the marker if it was missing. A per-instance epoch key
  stops a copy that a restart interrupted from marking the new, incomplete
  instance. Copies are idempotent, so replicas need no lock. The copy runs
  under platform scope; expired rows are deleted on the same tick.

Redis stays the fast path; the database is the only lasting record, which is
what section 7 requires. Rejected: Redis persistence on a volume. It would
still make Redis the system of record, and it is a stateful change to a
cache.

**Q3, test identities. Decided 2026-10-05: a new fixture authorization for
unit 52 (ledger O35).** One synthetic tenant and two ordinary users (one to
revoke, one to keep), no admin role. Without an admin, a JTI-revoked token
cannot be made live (only ending an impersonation session writes
`revoked:jti:`, `VERIFIED`, `impersonation_service.go:152`), so JTI
revocation is proved by handler tests (EG15) and the live gate EG8 covers the
user cutoff. A script creates and removes them; their
credentials go to Bitwarden and are never printed; cleanup is proved by
reading the data back (unit 51's finding 12). The authorization ends at unit
52's closure.

### 8.2 State and Data Model

No schema change. Each successful ForwardAuth call writes one audit intake row
synchronously (`AuditService.Log`, `VERIFIED`). The probe's traffic is tens of
requests. The per-request write is a capacity question for unit 98
(section 15).

### 8.3 API and Event Contracts

The header contract between auth-service and every bound backend:

| Header | Source | Meaning |
| --- | --- | --- |
| `X-User-ID` | token `sub` | Authenticated user |
| `X-Tenant-ID` | token tenant claim | User's tenant |
| `X-Roles` | permission cache | `resource:action` list. Empty on a cache error (`VERIFIED`: the handler still answers 200). Backends treat empty as no permission |
| `X-PII-Clearance` | token claim | Integer clearance |
| `X-Request-ID` | client value or a new UUID | Correlation only, never identity |

A backend treats an admitted request with any identity header missing as
unauthenticated. Backends must read these headers only by their exact hyphenated names and
must not fold underscores into hyphens. A client header such as `X_User_ID`
is not removed by a name-based strip, and Python WSGI servers that map both
spellings to `HTTP_X_USER_ID` would accept it as identity (`DOCUMENTED`,
PEP 3333 environ naming). EG3 records what Traefik does with that spelling;
unit 98 tests each backend for it.

Adding a header to the contract means changing the handler, the chain, the
lint and this table together.

### 8.4 Transactions, Idempotency, and Ordering

ForwardAuth is a read except for the audit row. Applying the manifests twice
gives no diff. The live test script creates its fixtures under Q3's cleanup
rule and is re-runnable.

### 8.5 Runtime and Capacity Model

The heartbeat adds one `PING` per replica every 15 s. Each bound request adds
one in-cluster HTTP call, one Redis read or two, a
permission-cache read and one audit insert. The `forward_auth_duration_ms`
histogram exists; its live baseline is `UNKNOWN`, and FA-2 measures it. The
echo backend gets a small fixed request and limit (10m CPU / 16Mi, to be
within the `veridex-policy-test` ResourceQuota (20 pods, 1 CPU / 1Gi
requested; `VERIFIED` live 2026-10-05). The namespace is default-deny with
policies for its own tests, Pod Security `restricted`, an existing
`policy-test-echo` and five cron test families (`VERIFIED` live), so the
probe's names start `forwardauth-probe-`, it runs as non-root on a
non-default port, and D7 adds its own ingress (from Traefik only) and egress
policies.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Token absent, malformed, tampered, expired | Audit none | 401 from Traefik | Client | None | None (expected) |
| Token revoked (user cutoff or JTI) | Revocation key in Redis | 401 | Client | None | None |
| auth-service down or unreachable | None | Denied by Traefik (EG4 measures the status code) | Platform | Pods restart | `AuthServiceDown` (P1, existing) |
| Redis error or outage | None | 503 `revocation-unavailable` (fail closed, D11) | Platform | Redis recovery | `AuthRedisHeartbeatStale` (P1, D14), with or without traffic |
| Permission cache error | None | Admitted with empty `X-Roles` | Platform | Cache recovery | `forward_auth_results_total{result="rbac_cache_error"}`: no alert today (section 15) |
| Middleware missing or invalid | Route not built | Traefik refuses the route (no unauthenticated serving) | Platform | Fix in Git | Probe test fails |
| Traefik rollout fails on one node | Old pod kept (`maxUnavailable: 1`) | Other node serves | Platform | Revert flag in Git | Existing Traefik health |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| ForwardAuth latency | Set from the FA-2 baseline (`UNKNOWN` now) | `forward_auth_duration_ms` | None until a baseline exists | Grafana, auth-service |
| ForwardAuth outcomes | Not applicable for the probe | `forward_auth_results_total` by result | Existing auth-service rules | Grafana, auth-service |
| Redis reachable from auth-service | Heartbeat success within 60 s on every replica | `auth_redis_heartbeat_last_success_timestamp_seconds` | `AuthRedisHeartbeatStale` (D14) | Grafana, auth-service |
| Denials for Redis unavailability | 0 | `forward_auth_results_total{result="revocation_unavailable"}` | D14 | Grafana, auth-service |

## 11. Security and Privacy

- Authentication and authorization: section 8.1 chain. Negative tests:
  absent, malformed, tampered, `alg=none`, expired, user-revoked and
  JTI-revoked tokens, each through Traefik, with the backend's request log
  showing no request (EG2, EG8).
- Tenant isolation: the backend receives the token's own tenant even when the
  client sends another (EG3, EG9). Backend-side isolation is each service's
  job.
- Network/workload identity: the probe backend admits only Traefik (EG10).
  Traefik does not watch `veridex-auth`, so it never loads auth-service
  secrets (section 8.1, D5).
  Traefik → auth-service is plain HTTP inside the cluster, encrypted between
  nodes by Cilium WireGuard (`DOCUMENTED`, CLAUDE.md section 2).
- Secrets/encryption: none added. Test tokens are never written to evidence.
- Data/PII: `authRequestHeaders` keeps cookies and other client headers away
  from auth-service. The audit row holds the email (`VERIFIED`, handler).
- Abuse controls: no rate limit on the internal probe. Unit 98 adds rate
  limits per public route.
- Audit/custody: one audit row per successful call (existing).

## 12. Migration and Compatibility

- Current-to-target transition: nothing is bound today; the probe is new.
- Database evolution: migration 041 (D13's `migrate` init container) adds
  `access_token_cutoffs`. Expand-only: the previous image ignores the table.
  But the previous image's `migrate` refuses a schema newer than it knows
  ("no migration found for version 41"), so D13 is not reverted by Git
  alone (14.2, 14.3).
- Mixed-version behavior: during the Traefik rollout one node runs the old
  flags; the probe route exists only on the updated pod until both are done.
- API/event compatibility: the header contract (8.3) is new; no consumer yet.
- Backfill and reconciliation: none.
- Cutover and point of no return: none. Every step reverts through Git,
  except D13, which needs the database step in 14.3 first.
- Other changes D13 carries: any image built from `main` after #488 also
  deploys #478 and #482 (T1a, whose plan has no auth-service image bump of
  its own) and #488 (OIDC nonce and verified-email checks, owner decision
  2026-10-05 to ship it with the next planned bump). Production runs
  `a4f25883` (main `54ece8c`) until D13. After D13, #488 is checked live
  as well.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | Q1 to Q3 are decided and the threat model is reviewed | Ledger row and design document | static | All three recorded | D1, D2 |
| EG2 | A request without a 2xx from auth never reaches the backend | Isolated harness: missing token, auth 401, auth 403 | isolated_runtime | Backend request count 0 for each | D3, D4 |
| EG3 | Client identity headers never reach the backend | Isolated harness: spoof all four, with auth returning them and with auth omitting one; lower-case and duplicated spoofed headers; the underscore spellings; `Connection: X-User-ID` (hop-by-hop) | isolated_runtime | Backend sees auth's values only, no value for the omitted one, one value per header, no underscore spelling; with the hop-by-hop header the backend gets every identity header or none | D3, D4 |
| EG4 | auth unreachable or 5xx denies | Isolated harness: auth stopped; auth returning 500 | isolated_runtime | Non-2xx to the client, backend count 0 | D4 |
| EG5 | Each layer is load-bearing | Mutants: no strip; a header missing from `authResponseHeaders`; no forwardAuth | isolated_runtime | Each mutant fails EG2 or EG3 | D4 |
| EG6 | The lint enforces the chain | Lint on the repo, plus bad fixtures (wrong order, missing strip, `trustForwardHeader: true`, a header missing from `authResponseHeaders`, a probe route on a public entrypoint, `veridex-auth` in Traefik's watch list, an IngressRoute without `entryPoints` in a watched namespace, a deployed probe manifest that differs from the tested one; added during the build: a `chain` hiding the order, the legacy `traefik.containo.us` group, a kustomization patch on a Middleware or IngressRoute, the `kubernetesingress` or `kubernetesgateway` provider) | static | Repo passes; every bad fixture fails; switching off any rule fails at least one test | D5 |
| EG7 | Traefik and the probe are Reconciled and Running | Argo CD status, both Traefik pods ready on the new args, probe EndpointSlice ready | live_runtime | All Synced/Healthy, 2/2 Traefik ready | D6, D7 |
| EG8 | Bad tokens are refused through Traefik | Live script: absent, malformed, tampered, `alg=none`, expired, user-revoked (JTI revocation: EG15) | live_runtime | 401 each; Traefik's `traefik_service_requests_total` for the probe service does not increase for them | D8 |
| EG9 | A valid token is admitted with its own identity, spoofing fails | Live script: valid token with spoofed headers | live_runtime | 200; echo shows the token's user and tenant; no spoofed value | D8 |
| EG10 | The probe backend cannot be reached around Traefik | Live: request from a pod in another namespace, and from a pod in `veridex-policy-test`, straight to the probe echo Service | live_runtime | Timeout or refusal both | D3, D8 |
| EG11 | Nothing new is published (Q1 = A) | Live: DaemonSet host ports; no new Certificate or DNS; probe port from outside the cluster | live_runtime | Host ports 80 and 443 only; external probe fails | D6, D8 |
| EG12 | Existing routes still work after the Traefik rollout | Live: site, Grafana, Temporal UI, Argo CD answer as before | live_runtime | Same status codes as before the rollout | D6, D8 |
| EG13 | Rollback works and re-apply is clean | Live: revert D7 in Git; probe gone; Traefik, auth-service and the policy-test cron tests healthy; re-apply gives no diff | live_runtime | All true | D9 |
| EG14 | Closure record complete | Review against this plan | static | Every gate PASS or an authorized exception | D10 |
| EG15 | ForwardAuth fails closed on a Redis error, and JTI revocation works | Handler tests: Redis error on the JTI check, on the user check, a malformed cutoff value, a JTI-revoked token, an oversized or odd `X-Request-ID`; mutant restoring fail-open | integration | 503 `revocation-unavailable` for the three errors, 401 for the JTI-revoked token, a generated request ID; the mutant fails the tests | D11 |
| EG16 | The heartbeat tracks Redis | Integration test against a real Redis: up, stopped, restarted, full (`maxmemory` reached), and an ACL user that may `PING` but not touch the key | integration | Timestamp advances only while commands succeed; failures count in every other case; resumes after recovery | D12 |
| EG17 | The new image runs | Live: both pods on the D13 digest, rollout clean, unit 51 T1, T3 and T4 re-run | live_runtime | 2/2 ready on the digest; T1, T3 and T4 pass | D13 |
| EG18 | The alerts fire when they should | Rule tests: every replica stale, metric absent, one replica stale, a pod that never succeeded, healthy, a rollout (old pod gone, new pod fresh) | unit | Fires for each stale replica and for absence; quiet when healthy and during the rollout | D14 |
| EG19 | The heartbeat is live and quiet | Live: metric fresh on both replicas; no heartbeat alert firing | live_runtime | Both under 30 s old; 0 firing | D13, D14 |
| EG20 | A Redis outage is detected and denies | Live drill, authorized separately: a temporary network policy, committed to Git and reverted, that cuts auth-service off from auth-redis (no Redis restart, so no data loss and no fight with Argo self-heal); section 15 assesses the other Redis users first | live_runtime | Alert fires within 5 m of the cut (2 m without a change in the heartbeat value, a 1 m hold, then the scrape and evaluation intervals); probe requests get 503 from the first denied request; both recover after the revert | D8, D13, D14 |
| EG21 | Fixtures are gone | Live read-back after the Q3 cleanup | live_runtime | Zero fixture tenant, users or tokens; Bitwarden items removed | D8 |
| EG22 | A failed revocation write is still enforced | Integration tests: Redis refusing writes (`maxmemory`, noeviction) and Redis unreachable during a revocation; an unscoped revocation; mutants without the marker removal, without the periodic copy, and Redis-only | integration | Refusing writes: the call succeeds, ForwardAuth denies (503) until rebuilt, then 401. Unreachable: 401 after the next tick. Unscoped: the call fails and Redis is not written. Each mutant fails the tests | D15 |
| EG23 | Revocations survive a Redis loss | Integration tests against real Postgres and Redis: revoke (user cutoff and JTI), flush Redis, call ForwardAuth before and after rehydration; RLS adversarial tests on `access_token_cutoffs` (tenant A cannot read or write tenant B rows) as the runtime role; `TestRLSLint` covers the new table; mutants with rehydration off and with the marker check off | integration | 503 while unloaded; after rehydration the revoked tokens get 401 and others 200; RLS refusals hold; each mutant fails the tests | D16, D17 |
| EG24 | Revocations survive a real auth-redis restart | Live drill, authorized separately: revoke the fixture user, restart the auth-redis pod, call the probe with the revoked and a valid token | live_runtime | Revoked token refused throughout; valid token denied with 503 only until rehydration, then 200; the heartbeat alert fires and clears | D8, D13 |

## 14. Rollback

### 14.1 Triggers and Authority

Any failed EG7 to EG12 or EG17 to EG19, a Traefik pod not ready, any route
regression, or unexpected `revocation_unavailable` denials.
Platform may revert; the owner authorizes re-apply.

### 14.2 Application and GitOps Reversal

Revert D7 (removes the probe), then D6 (Traefik flags). Each is one PR. To
roll back the fail-closed image, first do step 1 of 14.3, then revert D13 and
D14 in **one** PR: the old image exports no heartbeat metric, so reverting
D13 alone would page through the `absent()` branch. The old fail-open alert
returns with it. Without step 1 the old pods' `migrate` init container fails
on schema 41 and the revert stalls, with the new pods still serving.

### 14.3 Database and Data Handling

Migration 041 is expand-only, but the previous image's `migrate` stops on a
schema version it has no file for. Rolling back D13, as the owner role
(`authuser`), is an emergency mutation under `AGENTS.md` section 4, performed by the owner (rule (1)):

1. Before the revert PR: `UPDATE schema_migrations SET version = 40,
   dirty = false WHERE version = 41`. Nothing is dropped: the new pods
   still running keep their table, and the old `migrate` now finds nothing
   to do and starts.
2. Merge the D13/D14 revert (14.2) and wait until every pod runs the old
   digest.
3. Run `041_access_token_cutoffs.down.sql` (drops the table). The old image
   never reads it; this loses only cutoffs younger than the access-token
   lifetime. Step 3 is required before D13 is applied again: `migrate` would
   otherwise fail on the existing table and leave the schema dirty at 41.

Never run `migrate -down`: it reverts every migration, not one.
Tested locally on 2026-10-06 with the migrate code of `54ece8c` (the image
before D13) and of `main`: the plain revert fails as described; steps 1 to 3
succeed; running the old `migrate` again is a no-op; re-applying D13 returns
to version 41; skipping step 3 fails and leaves the schema dirty.
Fixture cleanup follows Q3.

### 14.4 Event, Workflow, and Object Handling

Not applicable: no events, workflows or objects.

### 14.5 Rollback Verification

EG13, plus EG12's route check after each revert; after a D13/D14 revert,
both pods on the old digest, no heartbeat alert firing, `schema_migrations`
at 40 and not dirty, and no `access_token_cutoffs` table.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Single auth-redis instance: with fail-closed, a Redis outage denies every bound request | Medium | Heartbeat alert (P1); nothing real is bound until unit 98 | Platform | Before unit 98 binds a real service | Redis HA change |
| Other auth-service paths that use Redis (rate limiters, sessions) and how they behave in a Redis outage | Medium | `UNKNOWN`; assessed before the EG20 drill | Auth | FA-2 | FA-2 |
| One synchronous audit insert per bound request | Medium | Probe traffic is tiny | Auth | Before unit 98 | Unit 98 capacity test |
| No alert on `rbac_cache_error` (admitted with empty roles) | Low | Backends treat empty roles as none | Auth | Before unit 98 | Unit 98 |
| Whether Traefik removes an unreturned client header: answered by the FA-1 harness (isolated_runtime, Traefik v3.7.13): it does for hyphenated names (`authResponseHeaders` alone stopped a spoofed `X-Roles` that auth omitted), but not for underscore spellings, which only the strip removes; with `Connection: X-User-ID` all four identity headers still arrived; with auth down Traefik answered 500 | Low | Strip middleware, EG5 | Platform | FA-1 | Closed by D4 |
| ForwardAuth latency baseline `UNKNOWN` | Low | Histogram exists | Platform | FA-2 | FA-2 |
| Second connection path that skips the checkout hook (O33) | Medium | None | Auth | Not set | Not in this plan |
| `/v1/token/enrich` (token introspection for other services) still fails open on a Redis error and does not check the marker (`VERIFIED`, `token.go` `isRevoked`) | High | Not bound to any route; no caller yet (`UNKNOWN` beyond the router) | Auth | Before any service relies on it | Separate change, owner decision |
| Redis unreachable for both the copy and the marker removal, then back with its data intact: a revocation is unenforced until the next sync tick | Low | At most one tick (15 s); counted in `auth_revocation_cache_write_failures_total` | Auth | Accepted | Accepted |
| ForwardAuth makes one more Redis round trip per request (the marker check) | Low | Measured in FA-2 with the latency baseline | Platform | FA-2 | FA-2 |
| Revocation state is volatile until D13 deploys D16 and D17 (a Redis restart deletes every revocation today) | High | Short token lifetime (~15 min); nothing real bound until unit 98 | Auth | FA-2 (D13) | FA-2, EG24 |
| Public-entrypoint behavior (TLS, HTTP/2, forwarded headers) is not proved: the probe uses the internal HTTP/1.1 entrypoint | Medium | None needed for the probe | Platform | Unit 98 | Unit 98 repeats EG3 and EG9 on `publicsecure` |
| The probe entrypoint is reachable from any pod in the cluster (no ingress policy in `kube-system`) | Low | Every route there requires a token; the lint requires `entryPoints` on every IngressRoute | Platform | FA-2 | Accepted |
| `veridex-policy-test` already has two Argo CD Applications (`policy-test`, `sops-age-validation`), against CLAUDE.md section 13 (pre-existing) | Low | The probe adds none | Platform Security | Not set | Separate decision |
| auth-service unreachable is proved denied only in isolation (EG4), not live | Low | Traefik behavior is the same code in both | Platform | Accepted | Not in this plan |
| Ingestion's defense-in-depth requirements (section 8.1) are recorded here but enforced by unit 98 and the ingestion plan | Medium | No ingestion binding before unit 98 | Ingestion owner | Unit 98 | Unit 98 |
| Traefik's ClusterRole reads Secrets in every namespace (pre-existing, upstream reference RBAC) | Medium | Watch list limits what is loaded; lint keeps `veridex-auth` off it | Platform | Before unit 98 | Separate change |
| Exposing auth-service's own public routes needs a design that keeps its secrets out of Traefik | Medium | Not exposed | Platform | Unit 98 | Unit 98 |
| Backends that fold `X_User_ID` into `X-User-ID` | Medium | No backend exists yet; section 8.3 rule | Each service owner | Unit 98 | Unit 98 |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/architecture/forwardauth-binding.md` (approved, #480) | D1, D2, EG1 | static | `ebbc6a17` | N/A | N/A | 2026-10-05 | `PASS` |
| ForwardAuth harness, CI runs 37333079496 and 37404615627 (reports kept to 2027-01) | D3, D4, EG2-EG5 | isolated_runtime | `d4a2af80`, `5d35e94e` | Traefik v3.7.13 `sha256:96780238...d199` | throwaway k3s v1.36.4 | 2026-10-05 15:3xZ; 2026-10-06 02:4xZ | `PASS` |
| Binding lint, Fast validations run 37404615627 | D5, EG6 | static | `5d35e94e` | N/A | N/A | 2026-10-06 02:3xZ | `PASS` |
| auth-service integration (-race), CI runs 37318252807 and 37327086376 | D11, D12, D15-D17, EG15, EG16, EG22, EG23 | integration | `d2d20cc5`, `8d8d5c3d` | N/A (not deployed) | CI Postgres 16 and Redis 7 | 2026-10-05 | `PASS` |
| `docs/evidence/unit-52/fa1-closure-2026-10-06.md` | FA-1 closure | static | `c1f35fdf` | N/A | N/A | 2026-10-06 | `PASS` |
| `docs/evidence/unit-52/d13-live-2026-10-06.md` (D13 live via `cc829de`) | D13, EG17 (partly), EG19 (metric half) | live_runtime | `112bafb` | `66e0a62f...3da2` | netcup production, auth-service `veridex-auth` | 2026-10-06 06:42Z-07:20Z | `PARTIAL` |
| D14 alerts, #510 (`9663e70a`): rule tests on the pinned vmalert-tool; live in vmalert from 2026-10-06 11:31:15Z, all four quiet | D14, EG18, EG19 (alert half) | unit; live_runtime | `9663e70a` | N/A | netcup production, vmalert | 2026-10-06 11:23Z-11:31Z | `PASS` |
| `docs/evidence/unit-52/d6-live-2026-10-06.md` | D6, EG7 (Traefik half), EG11, EG12 | live_runtime | `c68b7e99` | Traefik v3.7.13 `sha256:96780238...d199` | netcup production, `kube-system` | 2026-10-06 14:33Z-14:45Z | `PASS` |
| `docs/evidence/unit-52/d7-live-2026-10-06.md` | D7, EG7 (probe half) | live_runtime | `ea144c8b` | whoami `sha256:20068979...37ab` | netcup production, `veridex-policy-test` | 2026-10-06 20:23Z-20:27Z | `PASS` |
| `docs/evidence/unit-52/d8-live-20261007T051109Z.txt` (owner run) | D8, EG8 (all but expiry), EG9, EG10 | live_runtime | `60c43ca4` | auth-service `sha256:d95ed931...c710`; Traefik `sha256:96780238...d199` | netcup production, probe route in `veridex-policy-test` | 2026-10-07 05:1xZ | `PASS` (16 of 16) |
| `docs/evidence/unit-52/d8-live-20261007T070253Z.txt` (owner run, `-WaitForExpiry`) | D8, EG8 (with expiry), EG9, EG10 | live_runtime | `36c5b03f` | auth-service `sha256:d95ed931...c710`; Traefik `sha256:96780238...d199` | netcup production, probe route in `veridex-policy-test` | 2026-10-07 06:4xZ-07:02Z | `PASS` (17 of 17) |
| `docs/evidence/unit-52/fixture-cleanup-20261007T081009Z.txt` (owner run) | EG21 | live_runtime | `b3b90d2a` | N/A | netcup production, auth database | 2026-10-07 08:10Z | `PASS` (nothing remains; the "RETAINED audit_logs 19 / 0" after-count is an artifact of counting through the deleted rows, as in unit 51 finding 12: no audit row is deleted, and the script now re-counts by the ids it captured) |
| Not yet produced | D9, D10, EG13, EG14, EG20, EG24 | N/A | N/A | N/A | N/A | N/A | `PARTIAL` |

---

# Phase FA-0 — Decisions and Threat Model

## 1. Objective

Record the owner's decisions Q1 to Q3 and the binding design.

## 2. Preconditions and Dependencies

O34 merged. Section 2 facts re-checked on the day.

## 3. Scope

In: D1-D2. Out: any manifest or cluster change. Prohibited: building before
Q1 to Q3 are recorded.

## 4. Processes Activated

None; this phase specifies processes only.

## 5. Invariants

No later phase starts with Q1, Q2 or Q3 open.

## 6. Deliverables

D1-D2.

## 7. Capability Maturity

Target: decisions and the design reach Verified; runtime capabilities stay
Specified. Apply the plan-wide section 7 definitions.

## 8. Technical Detail

Section 8.1 options with their evidence; section 8.3 contract.

## 9. Failure Model

A decision reversed later re-opens only the phases that depend on it.

## 10. Observability and SLOs

Approve section 10.

## 11. Security and Privacy

The threat model covers header spoofing (including case, duplicate and
underscore variants), backend bypass, auth outage, Redis fail-open, the
cross-namespace boundary, Traefik's secret access and accidental
publication.

## 12. Migration and Compatibility

Not applicable: no runtime change.

## 13. Exit Gates

EG1.

## 14. Rollback

Supersede the decision row with a new one (the ledger is append-only).

## 15. Residual Risks and Deferred Work

Plan-wide section 15.

## 16. Evidence Manifest

The ledger row and the design document.

---

# Phase FA-1 — Isolated Proof and Binding Lint

## 1. Objective

Prove Traefik's ForwardAuth behavior on the pinned Traefik image, outside the
production cluster, and make the chain a CI-enforced rule.

## 2. Preconditions and Dependencies

FA-0 closed.

## 3. Scope

In: D3-D5, D11-D12, D15-D17. Out: any Application, Traefik flag or cluster change; D3 is merged
but no Application reaches it. Prohibited: testing against a different
Traefik version than `v3.7.13@sha256:96780238b1bbda5a9bb997f4307ce69e798ad1cf6eb7f2dcc0a440823467d199`.

## 4. Processes Activated

P2 and P3 in CI.

## 5. Invariants

Plan-wide invariants 1, 2, 3 and 6, in the isolated cluster.

## 6. Deliverables

D3-D5, D11-D12, D15-D17.

## 7. Capability Maturity

Target: the chain and lint reach Coded and isolated Verified. Not Declared
until FA-2. Apply the plan-wide section 7 definitions.

## 8. Technical Detail

A throwaway k3s at the cluster's pinned version (the pattern of
`scripts/test-vm-readonly-route.py`), the pinned Traefik, D3's manifests
unchanged, a stub auth server whose answer is set per test, and the echo
backend. D11 and D12 are code with handler and integration tests in the
existing Auth Service CI job; merging them publishes an image but deploys
nothing, because the Deployment pins a digest (D13 deploys it). The stub stands in for auth-service on purpose: this phase tests
Traefik, and auth-service's own decisions are already Verified (unit 51).

## 9. Failure Model

A harness that cannot start fails the job; it never passes by skipping.

## 10. Observability and SLOs

Not applicable: CI only.

## 11. Security and Privacy

EG2 to EG5 are the adversarial cases. No real token or secret is used.

## 12. Migration and Compatibility

Not applicable: nothing is deployed.

## 13. Exit Gates

EG2-EG6, EG15-EG16, EG22-EG23.

## 14. Rollback

Revert the PRs; nothing runs in the cluster.

## 15. Residual Risks and Deferred Work

The stub is not auth-service; FA-2 closes that gap with real tokens.

## 16. Evidence Manifest

CI run IDs and the harness report, retained as a CI artifact.

---

# Phase FA-2 — Live Probe Binding

## 1. Objective

Bind the probe route through ForwardAuth in production and prove sections 1
and 5 there with real tokens, then prove rollback.

## 2. Preconditions and Dependencies

FA-1 closed. Q3's fixture authorization recorded (O35). Owner authorization
for high-risk operations (CLAUDE.md section 12): the auth-service image
change (which applies migration 041), the Traefik flag change, and
separately the EG20 and EG24 Redis drills.

## 3. Scope

In: D6-D10, D13-D14. Out: any public route or real service. Prohibited: hand-applied
Traefik flags; skipping EG12 after the rollout.

## 4. Processes Activated

P1 and P2 live on the probe route.

## 5. Invariants

All plan-wide invariants, live.

## 6. Deliverables

D6-D10, D13-D14.

## 7. Capability Maturity

Target: every section 7 capability reaches Verified. Apply the plan-wide
section 7 definitions.

## 8. Technical Detail

Order, one PR each: D13 (the fail-closed, heartbeat image; EG17), then D14
(alerts; merged only once the metric exists, or `absent()` would page;
EG18, EG19), then D6 (Traefik flags; EG12), then D7 (the probe manifests in
the existing `policy-test` path). The `policy-test` Application syncs
automatically with prune and self-heal (`VERIFIED`,
`gitops/infrastructure/policy-test.yaml`), so merging D7 deploys the probe.
Merge D7 only after D13, D14 and D6 are live (EG17, EG19, EG7 for Traefik),
with the owner's confirmation at merge time.
EG20, the Redis outage drill, and EG24, the auth-redis restart drill, run
last and each needs its own authorization. D13 applies migration 041 through
the migrate init container, so D13 is a database change as well as an image
change. D8 is owner-run, from a checkout of current `main`, and writes its own
evidence file. It gets tokens from auth-service the way unit 51's scripts do
(through the owner's port-forward), because auth-service's policy admits no
caller from `veridex-policy-test`, and sends the probe requests from a
short-lived pod in `veridex-policy-test` to Traefik's `probe` entrypoint.
The namespace is default-deny (`VERIFIED` live), so D7 adds an egress rule for
that pod to Traefik's `probe` port. Evidence files never contain a token: the
echo response's `Authorization` line is redacted before it is written.

## 9. Failure Model

Plan-wide section 9. A failed Traefik rollout stops at one node.

## 10. Observability and SLOs

Record the `forward_auth_duration_ms` baseline during D8.

## 11. Security and Privacy

EG8 to EG11. Fixture users are removed by the Q3 cleanup.

## 12. Migration and Compatibility

Plan-wide section 12.

## 13. Exit Gates

EG7-EG14, EG17-EG21, EG24.

## 14. Rollback

Plan-wide section 14; EG13 drills it.

## 15. Residual Risks and Deferred Work

Plan-wide section 15. The probe stays as a canary or is removed after closure,
by owner decision at closure.

## 16. Evidence Manifest

`docs/evidence/unit-52/`, one file per live run, plus the closure record.
