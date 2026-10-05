# ForwardAuth Binding: Design and Threat Model (D1)

| Field | Value |
| --- | --- |
| Deliverable | D1 of `docs/Engineering Documents/unit-52-forwardauth-plan.md`; evidence for EG1 |
| Proof class | static (adversarial design review) |
| Status | `APPROVED` by the repository owner on 2026-10-05 (reply "approve D1"). EG1 is met as a design review: decisions Q1 to Q3 are recorded (ledger O35) and Q4 (ledger O36), and no threat below is `OPEN`. The six `ACCEPTED` threats took effect with this approval |
| Depends on | Ledger O34 (planning authorized), O35, O36 |
| Evidence label | Facts are `VERIFIED` (repository or live cluster, 2026-10-05), `DOCUMENTED` (vendor documentation) or `ASSUMED`/`UNKNOWN`, as marked. Every control is `SPECIFIED`: nothing in this document has run |

## How to read this

Each threat has a control, the gate in the unit 52 build document that will
prove the control, and one status:

- `SPECIFIED`: a control is designed and a named gate will test it.
- `ACCEPTED`: the risk is kept on purpose, with an owner and an expiry. It
  takes effect when the owner approves this document.
- `OPEN`: no control is designed yet. An `OPEN` threat blocks EG1.
- `REJECTED`: out of scope, with a reason.
- `VERIFIED`: its gate passed with retained evidence (added later).

## Starting point (2026-10-05)

| Fact | Label | Source |
| --- | --- | --- |
| No route is bound through ForwardAuth; no Middleware with `forwardAuth` exists | VERIFIED | repository search; `gitops/applications/auth-service.yaml` comment |
| No application backend exists to bind: `file-manager`, `frontend`, `ingestion-service` folders are empty; `veridex-apps`, `veridex-edge` are `planned` | VERIFIED | `kubernetes/applications/`, `kubernetes/cluster/namespaces/planned/` |
| ForwardAuth is `GET /v1/auth/forward`; it reads only `Authorization: Bearer` | VERIFIED | `router.go:228`, `forward_auth.go` `extractBearerToken` |
| On a Redis error the revocation check admits the request; a malformed cutoff value also admits | VERIFIED | `forward_auth.go` (`IsRevoked`, `IsUserRevoked` callers ignore the error) |
| A permission-cache error still answers 200, with empty `X-Roles` | VERIFIED | `forward_auth.go` |
| Each success writes one audit intake row synchronously | VERIFIED | `audit_service.go` `Log` |
| Revocation writes discard their errors | VERIFIED | `token_service.go:211`, `impersonation_service.go:153` |
| auth-redis is one replica with no persistence (`save ""`, `appendonly no`, `emptyDir`), `maxmemory 128mb`, `noeviction` | VERIFIED (repo and live) | `kubernetes/platform/cache/auth-redis/` |
| JTI revocations are also recorded in `tenant_impersonation_sessions` (`ended_at`, `token_jti`); the user-wide cutoff is only in Redis | VERIFIED | migrations 022, 027; `token_service.go` |
| Traefik v3.7.13 (pinned digest), CRD provider watching `argocd,monitoring,site,veridex-messaging`; host ports 80 and 443 only; no `hostNetwork` | VERIFIED (repo and live) | `kubernetes/infrastructure/ingress/daemonset.yaml` |
| Traefik's ClusterRole can get, list and watch Secrets in every namespace | VERIFIED | `kubernetes/infrastructure/ingress/rbac.yaml` |
| The CRD provider loads Secrets from the namespaces it watches | DOCUMENTED | Traefik Kubernetes CRD provider |
| Cross-namespace Middleware references are off (flag absent; default false) | VERIFIED (absent) / DOCUMENTED (default) | `daemonset.yaml`; Traefik provider reference |
| auth-service's enforced policy admits Traefik (`kube-system`, `app.kubernetes.io/name: traefik`) on 8080 | VERIFIED (repo and live) | `kubernetes/cluster/auth-safeguards/10-netpol-auth-service.yaml` |
| `veridex-policy-test` is default-deny, Pod Security `restricted`, quota 20 pods; holds `policy-test-echo`, five cron test families and a synthetic, non-sensitive SOPS canary | VERIFIED (live) / DOCUMENTED (canary classification) | live read; `docs/security/secret-register.yml` |
| Other auth-service Redis users: rate limiters, login throttle, MFA challenges, WebAuthn and SSO state, idempotency, permission and PII caches | VERIFIED (list) / UNKNOWN (each one's failure mode) | `internal/cache/`, `internal/middleware/shared_rate_limiter.go` |

## The binding

### Request flow

1. A client sends a request to a bound route.
2. `strip-identity-headers` removes every identity header the client sent:
   `X-User-ID`, `X-Tenant-ID`, `X-Roles`, `X-PII-Clearance`, and their
   underscore spellings.
3. `forwardauth` sends auth-service a `GET` with only `Authorization` and
   `X-Request-ID` (plus the `X-Forwarded-*` headers Traefik always adds,
   `DOCUMENTED`).
4. auth-service validates the token, checks revocation, and answers 200 with
   the identity headers, 401 for a bad token, or 503 when the revocation
   check is unavailable.
5. On 200, Traefik copies exactly the four identity headers and
   `X-Request-ID` from that answer onto the request and calls the backend.
   On anything else, Traefik returns that answer to the client and never
   calls the backend (`DOCUMENTED`; proved by EG2 and EG4).

### Middleware contract

```yaml
# Per bound route, in the route's own namespace.
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: strip-identity-headers
spec:
  headers:
    customRequestHeaders:
      X-User-ID: ""
      X-Tenant-ID: ""
      X-Roles: ""
      X-PII-Clearance: ""
      X_User_ID: ""
      X_Tenant_ID: ""
      X_Roles: ""
      X_PII_Clearance: ""
---
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: forwardauth
spec:
  forwardAuth:
    address: http://auth-service.veridex-auth.svc.cluster.local:8080/v1/auth/forward
    trustForwardHeader: false
    preserveRequestMethod: false
    maxResponseBodySize: 4096
    authRequestHeaders: [Authorization, X-Request-ID]
    authResponseHeaders: [X-User-ID, X-Tenant-ID, X-Roles, X-PII-Clearance, X-Request-ID]
```

An IngressRoute lists the two in that order. The binding lint (D5) rejects
any other order, any change to these fields, a route without `entryPoints`,
and `veridex-auth` in Traefik's watch list.

### Header contract

| Header | Source | Backend rule |
| --- | --- | --- |
| `X-User-ID` | token `sub` | Identity, for a backend that trusts headers |
| `X-Tenant-ID` | token tenant claim | Tenant, same |
| `X-Roles` | permission cache | Empty means no permission |
| `X-PII-Clearance` | token claim | Integer clearance |
| `X-Request-ID` | client value if at most 64 of `[A-Za-z0-9-]`, else generated (D11) | Correlation only |

A backend treats an admitted request with any identity header missing as
unauthenticated, reads headers only by their exact hyphenated names, and
never folds underscores into hyphens. The client's `Authorization` header is
passed on, so a backend can verify the JWT itself.

### The probe (Q1 = A)

A digest-pinned echo backend, its route and the chain live in
`veridex-policy-test`, added to the existing `policy-test` Argo CD path (no new
Application). The route uses a new internal Traefik entrypoint `probe`
(`:8446`) with no host port. Traefik starts watching `veridex-policy-test`,
whose only Secret beyond tests is a non-sensitive canary. Nothing is
published: no DNS record and no public certificate.

### Ingestion (owner: "the best security for ingestion")

When unit 98 binds the ingestion service: ForwardAuth at the edge, and
ingestion verifies the JWT itself (signature, expiry, issuer, audience,
tenant), takes identity only from the verified token, ignores the identity
headers, fails closed on its own revocation check, admits only Traefik and
named in-cluster callers that present their own tokens, and runs every spoof
case against itself directly.

### auth-service changes

- **D11, fail closed.** A Redis error or a malformed value on either
  revocation check answers 503 `revocation-unavailable`.
- **D12, heartbeat.** Every 15 s, `EXISTS` and `SET` (TTL 60 s) on
  `revoked:jti:hb:<pod name>`; per-pod last-success time and failures.
- **D15, writes (as built).** The database record is written first and its
  failure fails the call. A failed Redis copy is counted and removes the
  marker, so ForwardAuth denies until Redis is rebuilt; the call itself
  succeeds, because a logout cannot be retried once its refresh token is
  revoked.
- **D16 and D17, durable record (Q4, O36).** Cutoffs go to the new
  `access_token_cutoffs` table (migration 041; 040 was taken) first, then
  Redis. A Redis marker (`revoked:loaded`) says Redis holds the database's
  revocations; ForwardAuth checks it last and answers 503 while it is
  missing. Every 15 s each replica copies the unexpired cutoffs and
  ended-session JTIs from the database into Redis, keeping the later cutoff,
  and sets the marker if it was missing; an epoch key stops a copy that a
  restart interrupted from marking the new instance.

## Assets and handling

| Asset | Handling class | Rule |
| --- | --- | --- |
| Access tokens | Secret, short-lived (`TOKEN_TTL` 15 m default) | Never logged or written to evidence |
| JWT signing key, database and Redis credentials (auth-service Secrets) | Secret | Never loaded by an internet-facing component |
| Identity headers on a bound request | Integrity-critical | Only auth-service may set them |
| Revocation records | Integrity-critical | Durable in the auth database; Redis is a copy |
| Fixture accounts (Q3) | Secret credentials, synthetic data | Bitwarden only; removed and read back at closure |

## Actors and trust boundaries

- **Internet clients:** untrusted. Reach only `publicsecure`/`web` routes;
  never the `probe` entrypoint.
- **In-cluster pods:** untrusted for identity. Any pod can reach Traefik's
  `probe` port (no ingress policy in `kube-system`), but every route there
  requires a token.
- **Traefik:** trusted to enforce the chain. Internet-facing, so trusted with
  no auth-service secret.
- **auth-service:** the only source of identity headers and revocation
  decisions.
- **auth-redis:** a cache. Not trusted to remember anything after D17.
- **Backends:** trusted to apply the header contract; ingestion also verifies
  tokens itself.
- **Operators with break-glass access:** trusted, and audited.

## Threats

| ID | Threat | Today | Control | Test (gate) | Status |
| --- | --- | --- | --- | --- | --- |
| FA-TM-1 | A request without a valid token reaches a bound backend | Nothing is bound | The chain; Traefik calls the backend only on 2xx | EG2 (isolated), EG8 (live) | `SPECIFIED` |
| FA-TM-2 | A client sets its own identity headers | Nothing is bound | Strip, then `authResponseHeaders` replace; each layer load-bearing | EG3, EG5, EG9 | `SPECIFIED` |
| FA-TM-3 | Spoofing by case, duplicates or underscore spelling | Nothing is bound | Strip covers both spellings; Go canonicalizes case; backends read exact names | EG3 | `SPECIFIED` |
| FA-TM-4 | `Connection: X-User-ID` makes the proxy drop identity headers after ForwardAuth | Nothing is bound | A missing identity header means unauthenticated | EG3 | `SPECIFIED` |
| FA-TM-5 | A backend is reached around Traefik | Not applicable | Probe ingress from Traefik only | EG10 | `SPECIFIED` |
| FA-TM-6 | A revoked token is admitted during a Redis error | **Exposed** (fail-open) | D11 fail closed | EG15, EG20 | `SPECIFIED` |
| FA-TM-7 | A revocation is lost because its Redis write failed | **Exposed** (errors discarded) | D15: the database is written first and a failed copy removes the marker; D17's periodic copy repairs it within one tick | EG22, EG23 | `SPECIFIED` |
| FA-TM-8 | Every revocation is lost on a Redis restart | **Exposed** (no persistence) | D16 and D17: database record, marker, fail closed until rehydrated | EG23, EG24 | `SPECIFIED` |
| FA-TM-9 | A Redis failure goes unnoticed when no request arrives | **Exposed** (only a traffic-driven counter) | D12 heartbeat, D14 per-replica P1 alert | EG16, EG18, EG19, EG20 | `SPECIFIED` |
| FA-TM-10 | auth-service is down or answers 5xx | Not applicable | Traefik denies on any non-2xx | EG4 (isolated only) | `SPECIFIED` |
| FA-TM-11 | Traefik loads auth-service secrets by watching `veridex-auth` | Not watched today | Never watched; lint enforces | EG6 | `SPECIFIED` |
| FA-TM-12 | Traefik's ClusterRole reads Secrets in every namespace (upstream reference RBAC) | Exposed, pre-existing | Watch list limits what is loaded; RBAC narrowing is a separate change | None in unit 52 | `ACCEPTED`: owner Platform, expiry before unit 98 |
| FA-TM-13 | The probe is published to the internet by mistake | Not applicable | Internal entrypoint, no host port; lint requires `entryPoints` | EG6, EG11 | `SPECIFIED` |
| FA-TM-14 | Any in-cluster pod can call the probe entrypoint | Not applicable | Every route needs a token | None | `ACCEPTED`: owner Platform, reviewed at unit 98 |
| FA-TM-15 | Cookies and unrelated client headers leak to auth-service | Not applicable | `authRequestHeaders` allowlist; lint fixes the field | EG6 | `SPECIFIED` |
| FA-TM-16 | A client-chosen `X-Request-ID` pollutes the audit trail | Exposed (unbounded) | D11 bounds it | EG15 | `SPECIFIED` |
| FA-TM-17 | A Redis outage drives clients into sign-in loops | Not applicable | 503, not 401 | EG15, EG20 | `SPECIFIED` |
| FA-TM-18 | Flood through ForwardAuth (an auth call and an audit insert per request) | Not applicable for the probe | Rate limits and a capacity test per public route | Unit 98 | `ACCEPTED`: owner Platform, expiry unit 98 |
| FA-TM-19 | The deployed probe differs from the tested one | Not applicable | Lint compares them | EG6 | `SPECIFIED` |
| FA-TM-20 | Public-entrypoint behavior (TLS, HTTP/2, forwarded headers) differs from the internal one | Not applicable | Unit 98 repeats EG3 and EG9 on `publicsecure` | Unit 98 | `ACCEPTED`: owner Platform, expiry unit 98 |
| FA-TM-21 | Fixture accounts are over-privileged or left behind | Not applicable | No admin role; read-back cleanup | EG21 | `SPECIFIED` |
| FA-TM-22 | Tokens leak into evidence or logs | Not applicable | Evidence redacts `Authorization`; closure scan | EG14 | `SPECIFIED` |
| FA-TM-23 | A backend trusts headers alone and is reached by a stolen in-cluster path | Not applicable | Ingestion verifies the JWT itself (owner instruction) | Unit 98 and the ingestion negative tests | `SPECIFIED` (outside unit 52) |
| FA-TM-24 | Request smuggling or desync between Traefik and a backend | Not applicable | The probe uses Go's HTTP stack on both sides; each real backend is tested at unit 98 | Unit 98 | `ACCEPTED`: owner Platform, expiry unit 98 |

## What blocks EG1

Nothing is `OPEN`. Facts still to resolve, each before the named gate:

- Traefik's handling of empty `customRequestHeaders`, hop-by-hop and
  underscore headers, and of a 503 from the auth server: `ASSUMED` from
  documentation until EG3 to EG5.
- That the database part of each revocation commits before the Redis write:
  `ASSUMED` until D15 and D17 are built (EG22, EG23).
- How the other Redis users in auth-service (rate limiters, login throttle,
  MFA, SSO and WebAuthn state) behave in an outage: `UNKNOWN` until assessed
  before the EG20 and EG24 drills.
- ForwardAuth latency baseline: `UNKNOWN` until FA-2.

EG1 closed on 2026-10-05 with the owner's approval of this document.

Updated after approval, 2026-10-05, with as-built details from #483 (the
migration number and how D15 handles a failed Redis copy). No threat, control
strength or status changed.
