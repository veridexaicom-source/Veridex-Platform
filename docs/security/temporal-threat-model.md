# Temporal Control Plane Threat Model (D4)

| Field | Value |
| --- | --- |
| Deliverable | D4 of `docs/Engineering Documents/temporal-client-auth-plan.md`; evidence for EG1 |
| Proof class | static (adversarial review) |
| Status | `APPROVED` by Daniel Gessel (`gesseld`) on 2026-10-03, by explicit reply "approve and merge 385". EG1 is met as a design review: the decisions D1-D3 are recorded (gate ledger O22) and no threat is `OPEN`. **Updated 2026-10-04 with results: see "Results (2026-10-04)" at the end.** The threat table below keeps its design-time wording. |
| Depends on | Owner decisions D1-D3 (gate ledger O22, 2026-10-03) |
| Evidence label | Facts are `VERIFIED` (repository or live cluster, 2026-10-03) or `DOCUMENTED` (Temporal docs) as marked. Every control is `SPECIFIED`: nothing in this document has run. |

## How to read this

Each threat has a control that the client-auth phases name, a test that
will prove the control, and one status:

- `SPECIFIED`: a control is designed and a named gate will test it.
- `ACCEPTED`: the risk is kept on purpose, with an owner and an expiry.
- `OPEN`: no control is designed yet. An `OPEN` threat blocks EG1.
- `REJECTED`: out of scope, with a reason.
- `VERIFIED`: its test passed, with retained evidence (added 2026-10-04).

A threat leaves `SPECIFIED` only when its gate passes with retained evidence.

## Starting point (2026-10-03, historical)

| Fact | Label | Source |
| --- | --- | --- |
| No authorizer is configured, so Temporal uses `noopAuthorizer` and allows every API call | VERIFIED (no `authorization` block) / DOCUMENTED (behavior) | `gitops/vendor/temporal/values.yaml`; Temporal self-hosted security docs |
| Frontend TLS is server-only (`requireClientAuth: false`); internode traffic is plaintext | VERIFIED | same values file |
| `veridex-messaging` admits port 7233 from **every** pod in `veridex-workers` (namespace-wide), from the web UI, from the Gate 14 test worker, and from `world`; and 7234/7235 from `world` | VERIFIED | `kubernetes/cluster/wave6-safeguards/veridex-messaging-netpol-20-temporal.yaml` |
| auth-service serves JWKS at `/.well-known/jwks.json` over plain HTTP on 8080 (no TLS listener) | VERIFIED | Service `auth-service` ports; auth-service source |
| The web UI is published through Traefik behind basic auth, and talks to the frontend with full API rights | VERIFIED | `kubernetes/platform/workflow/temporal/03-public-route.yaml`; values file |
| The only workload calling Temporal today is the T0 heartbeat worker; no tenant data is held | VERIFIED | unit 66 evidence; O21 condition 3 |

## Assets and handling

| Asset | Handling class | Rule |
| --- | --- | --- |
| Workflow histories and payloads | Inherits the workflow's data level. T0: none. Later phases: confidential or above. | Readable only by roles with `read` or above on the namespace |
| Temporal APIs (start, signal, terminate, reset, namespace admin) | Control plane | Only the role that needs each API may call it |
| JWT signing key (auth-service) | Secret | SOPS only; rotation with an overlap window |
| JWKS (public keys) | Public, but integrity-critical | Must reach Temporal unmodified |
| Workload credential used to request tokens | Secret | Short-lived, per workload, never logged |
| Temporal tokens | Secret, short-lived | Never logged; minutes-long lifetime |
| `temporal-ca` private key | Secret | Stays in `veridex-messaging`; never copied (O22, D3) |
| Web UI basic-auth credential | Secret | SOPS only |

## Actors and trust boundaries

- **Temporal services** (frontend, history, matching, worker, internal
  frontend) in `veridex-messaging`. Trusted with each other once
  internode mTLS is on.
- **Clients:** the T0 worker and the admin Jobs in `veridex-workers`; later,
  application services. Trusted only as far as their token allows.
- **Web UI** in `veridex-messaging`, reachable from the internet through
  Traefik. A human behind basic auth.
- **auth-service** in `veridex-auth`: the token issuer and JWKS source.
- **Other in-cluster pods:** untrusted. Network policy keeps them away from
  7233; a pod whose Cilium identity fails to resolve appears as `world`.
- **Cluster operators** with break-glass access: trusted, and audited.

## Threats

| ID | Threat | Today | Control | Test (gate) | Status |
| --- | --- | --- | --- | --- | --- |
| TM-1 | A reachable caller uses any API, including terminate, reset and namespace admin, without credentials | **Exposed** (noop authorizer). Network policy limits callers to `veridex-workers`, the UI, the test worker and `world` | Default authorizer with JWT permissions | No token, expired token, wrong audience, wrong namespace and wrong role are all refused (EG4) | `SPECIFIED` |
| TM-2 | Any pod in `veridex-workers`, not just the worker, can reach 7233 (the ingress rule is namespace-wide) | Exposed, but limited to one namespace | TM-1's token check: a pod without a credential gets no token. Also narrow the ingress rule to labelled clients when the second client arrives | An unlabelled pod in `veridex-workers` with no credential is refused (EG4) | `SPECIFIED` |
| TM-3 | Traffic classified as `world` reaches 7233, 7234 or 7235 | Admitted on purpose (decision "A") so that misclassified kubelet probes are not dropped | 7233: tokens (TM-1). 7234/7235: internode mTLS refuses a peer without a `temporal-ca` certificate, then `world` is removed from them | A non-Temporal peer cannot complete a TLS handshake on 7234/7235 (EG2); 0 probe drops after removal (EG5) | `SPECIFIED` |
| TM-4 | Plaintext internode gRPC is read or forged inside the cluster | Exposed | Internode mTLS from `temporal-ca` | Plaintext connections refused; heartbeat unbroken (EG2) | `SPECIFIED` |
| TM-5 | A stolen Temporal token is replayed | Not applicable today | Lifetime of minutes; audience `temporal-frontend`; TLS on 7233; tokens never logged | An expired token is refused (EG4); a log and evidence scan finds no token (closure) | `SPECIFIED` |
| TM-6 | A stolen workload credential is used to mint tokens | Today one shared API key gates all service-token minting | Per-workload credential (O22, D1): a projected ServiceAccount token, audience-bound and short-lived, checked by auth-service offline against the cluster JWKS (gate ledger O23, which replaces the TokenReview proposal); a token maps to exactly one role. Accepted limitation: a stolen projected token stays valid until it expires, even after its pod is deleted, so its lifetime is kept short | Another ServiceAccount's token, or a wrong audience, gets no Temporal token (EG3) | `SPECIFIED` |
| TM-7 | A client obtains more permission than it needs, for example the worker gets `admin` | Every caller has all rights today | auth-service maps each ServiceAccount to one role: the worker `veridex:write`, the namespace Job `veridex:admin`, the UI `temporal-system:read` (read in every namespace, no write; it needs the cluster-scoped `GetClusterInfo` and `ListNamespaces`; ledger O25), nothing else. The OSS `worker` role grants no namespace API at all (it ranks below `read`; VERIFIED against server v1.31.2, `docs/evidence/temporal-auth/ta2-permissions-2026-10-03.md`), so `write` is the lowest role that can poll. Accepted: `write` also allows terminate, reset and signal in `veridex`; the default authorizer has no narrower role | The worker is refused an admin call; the UI is refused a signal (EG4) | `SPECIFIED` |
| TM-8 | A client calls the internal frontend, which bypasses authorization | Not applicable (it is not enabled) | Network policy admits the internal frontend's port only from Temporal service pods. Its port is **UNKNOWN** and is read from the rendered chart in TA-3 | From `veridex-workers` and the UI, the internal-frontend port is refused (EG4) | `SPECIFIED` |
| TM-9 | JWKS is fetched over plain HTTP, so a party in the network path substitutes keys and forges tokens | Not applicable (no authorizer) | Egress from Temporal to auth-service only, on the JWKS port; and TLS on the JWKS endpoint, or a JWKS copy delivered through GitOps, decided in TA-3 | No other path to the JWKS host; a forged token signed by an unknown key is refused (EG4) | `SPECIFIED` |
| TM-10 | The web UI exposes histories or actions to anyone holding the basic-auth credential | Full API rights today | Read-only token (O22 D2, widened to system read by O25: still no write or admin); write actions hidden in the UI; CSRF kept by the token proxy; basic auth stays; OIDC is revisited when a provider exists | A UI-originated signal or terminate is refused (EG4) | `SPECIFIED` |
| TM-11 | auth-service is down, so no new tokens are issued and clients stall | Not applicable | Clients refresh well before expiry; alert on refresh failure | Stopping auth-service for less than a token lifetime does not stop the heartbeat (EG4) | `SPECIFIED` |
| TM-12 | A signing-key rotation without overlap invalidates all tokens at once | Not applicable | Publish old and new keys together; Temporal refreshes keys every minute | A rotation rehearsal with no heartbeat gap (closure) | `SPECIFIED` |
| TM-13 | A token-mint or API flood exhausts auth-service or the frontend | Partly: network policy limits callers | Rate limits on the token endpoint; frontend rate limits per namespace | Limits documented and exercised (closure) | `ACCEPTED` until T1a: one client, no tenant data. Owner: Platform. Expiry: before T1a starts. |
| TM-14 | The `temporal-ca` key leaks, so internode certificates can be forged | Key in one namespaced Secret | It never leaves `veridex-messaging` (O22, D3); Secret read is break-glass only | Access review (closure) | `SPECIFIED` |
| TM-15 | Workflow payloads carry tenant data readable by anyone with `read` | Not applicable (T0 has none) | Payload encryption (a data converter) is a separate decision before any tenant data | Not in this scope | `REJECTED`: out of scope here. Owner: tenant-data phases (T1a and later) |

## What blocks EG1

Nothing is `OPEN`. Two items carry `UNKNOWN` facts, each with a phase that
must resolve it before its gate can pass. (TM-7's, the API set of the OSS
`worker` role, was resolved in TA-2: it grants none.)

- **TM-8:** the internal frontend's port (TA-3).
- **TM-9:** TLS on the JWKS endpoint or a GitOps-delivered JWKS copy (TA-3).

EG1 closed on 2026-10-03 with the owner's approval of this document.

## Results (2026-10-04)

Evidence: `docs/evidence/temporal-auth/` (`ta1-*`, `ta2-*`, `ta3-*`,
`closure.md`).

| ID | Status now | What ran |
| --- | --- | --- |
| TM-1 | `VERIFIED` | The authorizer has been live since 18:51Z (#432). Live drill: no token, garbage, a Kubernetes SA token, the wrong namespace, cluster scope, a forged admin claim, `alg=none` and an expired token were all REFUSED. Matrix: 30 cases against the real 1.31.2 interceptor (EG4) |
| TM-2 | `VERIFIED` | Without a token, any caller is refused (drill case 1). `veridex-workers/default` gets no token from auth-service (EG3 case D). The ingress rule is still namespace-wide; narrow it when a second client arrives |
| TM-3 | `VERIFIED` | 7233: tokens (TM-1). 7234/7235: mTLS (EG2). `world` removed from 7234/7235/7236 (TA-4b, #444) after their probes moved to loopback (TA-4a, #442). EG5 watch 23:44-00:14Z: 0 probe failures (no Unhealthy event), 0 restarts, heartbeat max age 95.6s, all 5 `temporal-server` targets up, no alert, 0 denials over 30 minutes (EG5). `world` stays on 7233 (decision "A") |
| TM-4 | `VERIFIED` | Internode mTLS; plaintext refused (EG2, TA-1) |
| TM-5 | `VERIFIED` | Expired token refused live. Scan on 2026-10-04: 0 JWT-shaped strings in the repository outside test fixtures, and 0 in the current logs of the worker, UI proxy, UI, frontend and auth-service. Loki history not scanned |
| TM-6 | `VERIFIED` | Wrong audience, forged signature and a non-allowlisted SA all get no token (EG3) |
| TM-7 | `VERIFIED` | Live: the worker is refused `gate14` and ListNamespaces. Matrix: the worker is refused RegisterNamespace and operator APIs; the UI is refused start, terminate, signal, register and poll. Accepted breadth (`write`) unchanged |
| TM-8 | `VERIFIED` | Internal-frontend ports are 7236 (gRPC, internode mTLS) and 7246 (HTTP). From a client pod both are BLOCKED. 7236 requires the internode certificate (PR 1 drill). 7246 has no client authentication but is reachable only from Temporal's own server pods (`ACCEPTED`, ledger O28) |
| TM-9 | `ACCEPTED` | JWKS over in-cluster HTTP (ledger O28). Controls: frontend-only egress pinned to auth-service:8080, and WireGuard between nodes. A token signed by an unpublished key is refused (live and matrix). Owner: Platform. Revisit before tenant data reaches Temporal |
| TM-10 | `VERIFIED` | The UI token is `temporal-system:read`. Its writes are refused by the real authorizer (matrix). A live owner page load at 22:17Z was served with no denial |
| TM-11 | `VERIFIED` (2026-10-05) | Drill `docs/evidence/temporal-auth/tm11-drill-2026-10-05.md`: worker cut off from auth-service about 10 minutes. Refresh failures counted; TemporalWorkerTokenExpiring and HeartbeatStale fired; heartbeat gap 400s; new tokens 2-3s after restore; 0 restarts. **Correction:** the design claim "an outage shorter than a token lifetime does not stop the heartbeat" is too strong. Measured tolerance is about 80s worst case, about 290s best case |
| TM-12 | `VERIFIED` (2026-10-05) | Rehearsal `docs/evidence/temporal-auth/tm12-rehearsal-2026-10-05.md`: key `ef51Aj` rotated to `ek_gYn4` in three GitOps steps (`scripts/rotate-auth-jwt-key.py`). 0 refused calls, refresh failures flat, heartbeat at its normal cadence, 0 Temporal restarts. Finding: step 2 first stalled (dropped Secret keys persist under client-side apply); fixed forward, with no client impact |
| TM-13 | `ACCEPTED`, extended 2026-10-05 (ledger O31) | No rate limits on the token endpoint or the frontend. Today's only callers are three internal clients (heartbeat worker, namespace Job, UI proxy), each behind network policy and an allowlisted identity. Owner: Platform. **Expiry: before the first production (non-test) tenant is provisioned.** Then: per-workload limits on `/v1/workload/temporal-token`, and Temporal per-namespace frontend RPS limits |
| TM-14 | `SPECIFIED` (review done) | RBAC review: no human or application identity can read Secrets in `veridex-messaging`; the read-only operator is refused. Readers are cluster controllers with upstream RBAC (Argo CD, cert-manager, Cilium operator, CNPG and barman plugin, Longhorn, Traefik, core controllers) and `system:masters` (break-glass). Residual: those controllers can read every Secret cluster-wide |
| TM-15 | `REJECTED` (unchanged) | Before tenant data |
