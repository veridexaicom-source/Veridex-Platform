# Temporal Client Authentication and Authorization — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `COMPLETE` 2026-10-04: phases TA-0 to TA-4 built and verified live (`docs/evidence/temporal-auth/closure.md`). The TM-11 outage drill and the TM-12 key-rotation rehearsal, open before T1a, were both verified 2026-10-05 (threat model, Results) |
| Owner | Platform Engineering |
| Created | 2026-10-03 |
| Last revised | 2026-10-04 (status, section 7, section 15, section 16; the phase text below keeps its design-time wording) |
| Target | Temporal Server 1.31.2 in `veridex-messaging`; its clients in `veridex-workers` and, later, application namespaces |
| Governing decisions | Gate ledger O12, O19 and O21; owner decision "A" (2026-10-03) on the `veridex-messaging` probe rules; repository contract `.claude/CLAUDE.md` |
| Source facts | `gitops/vendor/temporal/values.yaml` (chart 1.6.0); `docs/Engineering Documents/temporal-nats-worker-scope.md` section 2.3; Temporal self-hosted security documentation |
| Supersedes | Nothing. This plan resolves the "Temporal client mTLS + authorizer" prerequisite that the scope document sets for phase T1a. |

This plan follows `docs/planning-standard.md`. Deliverable and Exit Gate
numbers are cumulative across all phases. Nothing here is built, deployed or
authorized by writing it: each phase that changes the cluster needs its own
authorization under CLAUDE.md section 12.

## 1. Objective

Make every call to the Temporal frontend **authenticated and authorized**:
each caller proves its identity, and may only do what its role and
namespace allow. Encrypt and authenticate traffic between Temporal's own
services. Then tighten the network rules that today stand in for that
authentication.

The current state, read from the repository on 2026-10-03:

- **No authorizer is configured,** so Temporal uses its `noopAuthorizer`
  and any reachable caller may call any API, including administrative ones.
- **Frontend TLS is server-side only** (`requireClientAuth: false`). Clients
  verify the server; the server does not verify clients.
- **Internode traffic is plaintext:** history 7234, matching 7235 and
  membership.
- **`veridex-messaging` network policy admits `world` on the probe ports**
  7233, 7234 and 7235 (decision "A"), until this plan closes.

## 2. Preconditions and Dependencies

- `veridex-messaging` network policies are enforced (done 2026-10-03,
  PR #376; T7 owner-pending).
- auth-service (build plan unit 51) is running and serves
  `/.well-known/jwks.json`. It already mints short-lived service tokens at
  `POST /internal/v1/service-tokens`, gated by a shared API key; those
  tokens are tenant-scoped and carry no Temporal permissions.
- The Temporal phase T0 worker is deployed and verified (unit 66 evidence),
  so a working client exists to migrate first.
- Phase TA-0's decisions are recorded before any later phase starts.

## 3. Scope

### 3.1 In Scope

- Internode mTLS for every Temporal service, from the existing cert-manager
  `temporal-ca` issuer.
- JWT authorization at the frontend with Temporal's default authorizer and
  claim mapper (`<namespace>:<read|write|worker|admin>` permissions),
  verifying tokens against a JWKS endpoint.
- Temporal's **internal frontend**, so Temporal's own system workers run
  without user tokens.
- Token issuance for Temporal clients, and token use and refresh in the
  worker and the admin Jobs.
- A sign-in path for the Temporal web UI under authorization.
- Removing the `world` admission on 7234 and 7235 once that traffic is
  mutually authenticated.

### 3.2 Out of Scope

- The tenant-to-namespace model (Gate 35). This plan works with the single
  `veridex` namespace.
- New workflows (phases T1a-T3 of the worker scope).
- NATS authentication.
- A custom Temporal server build. Certificate-subject authorization would
  need one; this plan uses the built-in JWT path instead.

### 3.3 Prohibited Shortcuts

- Do not enable an authorizer before every client, including the web UI and
  the admin Jobs, can present a token. That would lock out the heartbeat
  and break the Temporal UI.
- Do not route outside callers through the internal frontend. It bypasses
  authorization by design.
- Do not hand clients long-lived tokens or the shared auth-service API key
  as a standing credential without a recorded decision.
- Do not weaken TLS verification to make a client connect.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Internode TLS handshake | Temporal Server | Every internal RPC | Service certificates from `temporal-ca` | Encrypted, mutually authenticated RPC | Failed RPC; service logs | `NEW` |
| Token issuance for Temporal clients | auth-service | Client start-up and refresh | Workload identity credential | Short-lived JWT with Temporal permissions | Client retries; alert on repeated failure | `NEW` |
| Request authorization | Temporal frontend | Every client request | JWT, namespace, API | Allow or deny | `PermissionDenied` to the client | `NEW` |
| System workflow execution | Temporal internal frontend | Temporal's own schedules | Internal identity | System workflows run | Service logs | `MODIFIED` |

## 5. Invariants

1. No client request is served without a valid token once the authorizer is
   on; the only bypass is the internal frontend, reachable by Temporal's own
   services alone.
2. A token grants only the permissions its role needs, for the `veridex`
   namespace only.
3. Tokens are short-lived and refreshed before expiry; a revoked or expired
   credential stops working without a redeploy.
4. All Temporal internode traffic is TLS with mutual certificate
   verification.
5. Every change is reversible through Git without losing workflow history.

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Decision record: token issuer and client credential | decision | Owner | `docs/evidence/gate-ledger.md` row | None |
| D2 | Decision record: web UI sign-in under authorization | decision | Owner | `docs/evidence/gate-ledger.md` row | None |
| D3 | Decision record: client mTLS in addition to tokens, or tokens only | decision | Owner | `docs/evidence/gate-ledger.md` row | None |
| D4 | Threat model for the Temporal control plane | security | Security | `docs/security/temporal-threat-model.md` | D1-D3 |
| D5 | Internode certificates from `temporal-ca` | manifest | Platform | `kubernetes/platform/workflow/temporal/` | D4 |
| D6 | Internode mTLS in the Temporal values, re-rendered chart | manifest | Platform | `gitops/vendor/temporal/values.yaml` | D5 |
| D7 | Internode mTLS test procedure and evidence | evidence | Platform | `docs/evidence/temporal-auth/` | D6 |
| D8 | auth-service Temporal token type: audience, permissions claim, lifetime | code | Auth | `services/auth-service/` | D1 |
| D9 | Client credential and token refresh in the worker | code | Workers | `services/temporal-worker/` | D8 |
| D10 | Token use in the namespace Job and drill Jobs | manifest | Workers | `kubernetes/applications/temporal-workers/` | D8 |
| D11 | Web UI sign-in per the D2 decision | manifest | Platform | `kubernetes/platform/workflow/temporal/` | D2, D8 |
| D12 | Internal frontend enabled for Temporal's system workers | manifest | Platform | `gitops/vendor/temporal/values.yaml` | D6 |
| D13 | Default authorizer and claim mapper with the auth-service JWKS | manifest | Platform | `gitops/vendor/temporal/values.yaml` | D8, D12 |
| D14 | Authorization adversarial test Job | test | Platform | `kubernetes/applications/temporal-workers/` | D13 |
| D15 | Authorization runbook and alerts on denied requests | runbook | Operations | `docs/runbooks/` | D13 |
| D16 | Network policy: remove `world` on 7234 and 7235 | manifest | Security | `kubernetes/cluster/wave6-safeguards/` | D7 |
| D17 | Closure record and T1a readiness statement | evidence | Plan owner | `docs/evidence/temporal-auth/closure.md` | D7, D14-D16 |

## 7. Capability Maturity

Every phase and build verification uses these exact definitions:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Decisions and threat model | Yes | N/A | N/A | N/A | N/A | Yes | Verified | Ledger O22, `docs/security/temporal-threat-model.md` |
| Internode mTLS | Yes | Yes | Yes | Yes | Yes | Yes | Verified | `ta1-internode-mtls-2026-10-03.md` |
| Token issuance and client use | Yes | Yes | Yes | Yes | Yes | Yes | Verified | `ta2-closure-eg3-2026-10-04.md` |
| Frontend authorization | Yes | Yes | Yes | Yes | Yes | Yes | Verified | `ta3-closure-2026-10-04.md` |
| Network tightening and closure | Yes | Yes | Yes | Yes | Yes | Yes | Verified | `closure.md` |

Status as of 2026-10-04; all evidence paths are under `docs/evidence/temporal-auth/`.

## 8. Technical Detail

**Why JWT, not certificates, for authorization.** Temporal's default
authorizer reads permissions from a JWT (`Bearer <token>`; claims of the form
`<namespace>:<permission>`) and fetches signing keys from a JWKS endpoint.
Authorizing by client certificate needs a custom claim mapper compiled into a
custom server build. Client mTLS can still be added as authentication (D3),
but authorization comes from the token.

**Recommended options for the TA-0 decisions** (the owner decides; these are
proposals):

- **D1, the issuer:** auth-service. It already serves JWKS and mints service
  tokens. It gains a Temporal token type: audience `temporal-frontend`, a
  `permissions` claim, and minutes-long lifetime. The open question is the
  workload credential that requests the token. Today's shared API key is
  one powerful secret; a per-workload credential is preferred.
- **D2, the web UI:** UNKNOWN whether auth-service can act as the OIDC
  provider the UI's sign-in expects. If it cannot, the options are to add
  that capability, or to accept a UI with read-only access through a
  dedicated token.
- **D3, client mTLS:** recommended as defense in depth, if cert-manager can
  issue client certificates into client namespaces without moving the
  `temporal-ca` key out of `veridex-messaging`. Otherwise tokens only.

**Order of phases.** Internode mTLS (TA-1) is independent and goes first.
Tokens (TA-2) must reach every client before the authorizer (TA-3) is
switched on. The network tightening (TA-4) needs TA-1, since 7234 and 7235
must be TLS before `world` is removed from them.

## 9. Failure Model

| Failure | Durable state | Caller-visible result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Internode certificate wrong or expired | Workflow history intact | Workflows stall | Platform: revert to the previous values | Restart services after the fix | `TemporalWorkerHeartbeatStale` |
| Authorizer enabled before a client has a token | History intact | `PermissionDenied`; heartbeat stops | Platform: revert the authorization block | Client retries | Heartbeat stale; denied-request alert |
| auth-service unavailable | Valid tokens keep working until expiry | New tokens fail; clients retry | Auth | Refresh succeeds after recovery | Denied-request and token-failure alerts |
| JWKS key rotated without overlap | History intact | All tokens rejected | Auth: publish old and new keys together | Refresh | Denied-request alert |

## 10. Observability and SLOs

| SLI | Initial target to approve in D4 | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Authorized request success | Proposed 99.9% of valid calls allowed | Frontend allow and deny counts | Denied-request rate | Temporal auth |
| Token refresh success | Proposed 100% before expiry | Client token refresh metrics | Repeated refresh failure | Temporal auth |
| Heartbeat continuity | No gap over 3 intervals | Existing heartbeat gauge | `TemporalWorkerHeartbeatStale` | Worker |

Temporal Server is not scraped by vmagent today. D15 adds the scrape needed
for these SLIs.

## 11. Security and Privacy

- Least privilege: the worker gets `veridex:worker`, the UI gets
  `veridex:read` unless D2 decides otherwise, and admin Jobs get
  `veridex:admin` only for the duration of their task.
- Tokens never appear in logs, and the client credential is a SOPS-managed
  Secret.
- Adversarial tests (D14): no token, an expired token, a wrong audience, the
  wrong namespace and the wrong permission are all refused.

## 12. Migration and Compatibility

- Clients gain token support while authorization is still off, so the
  switch-over is one value change.
- The heartbeat worker is migrated first, as the canary.
- Rollback at any phase is a Git revert of that phase's values.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | The three decisions are recorded and the threat model covers every client | Review | static | No blocking `UNKNOWN` | D1-D4 |
| EG2 | Internode traffic is TLS with mutual verification, and workflows continue | Live handshake check and heartbeat | live_runtime | Plaintext refused; no heartbeat gap | D5-D7 |
| EG3 | Every client obtains and refreshes a token, with authorization still off | Live token checks | live_runtime | All clients hold valid tokens | D8-D11 |
| EG4 | Unauthorized calls are refused; authorized ones succeed; system workflows run | Adversarial Job and heartbeat | live_runtime | Every negative case refused; no heartbeat gap | D12-D15 |
| EG5 | `world` is removed from 7234/7235 without probe drops, and the plan closes | Live probe watch and closure audit | live_runtime | 0 restarts over 30 minutes; complete evidence | D16-D17 |

## 14. Rollback

Each phase reverts through Git. Order of retreat:

1. Remove the authorization block.
2. Leave client tokens in place; they are harmless without an authorizer.
3. Revert internode TLS.

Workflow history is never deleted.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Plaintext 7234/7235 admit `world` | Medium | Enforced namespace policy; in-cluster only | Security | Phase TA-4 | **Closed 2026-10-04:** mTLS (TA-1); `world` removed from 7234/7235/7236 (TA-4) |
| Any reachable client can call any Temporal API | High | Network policy limits callers to `veridex-workers` | Platform | Phase TA-3 | **Closed 2026-10-04:** authorizer live (TA-3) |
| Web UI sign-in path not designed | Medium | UI behind Traefik basic auth | Platform | Phase TA-2 | **Closed 2026-10-04:** token proxy with `temporal-system:read` (O25) |
| JWKS over in-cluster HTTP (TM-9) | Medium | Frontend egress pinned to auth-service; WireGuard | Platform | Before tenant data in Temporal | Open (ledger O28) |
| Internal-frontend HTTP 7246 has no client authentication | Low | Reachable only from Temporal's server pods | Platform | Client mTLS or a chart change | Open (ledger O28) |
| Token-validation failures emit no metric | Low | Heartbeat alert; frontend log | Operations | Loki alerting | Open (runbook) |
| `world` stays on 7233 (probe misclassification) | Low | Every call authorized by JWT | Security | Fresh probe evidence | Open (plan TA-4 section 3.3) |
| TM-11 auth-service outage drill and TM-12 key-rotation rehearsal not run | Medium | Two rolling auth-service restarts observed without impact; the previous key is accepted in tests | Platform | Before T1a | Closed 2026-10-05 (TM-11, TM-12 `VERIFIED`) |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Decision rows and threat model | D1-D4/EG1 | static | Ledger O22; threat model #385 | N/A | repository | 2026-10-03 | PASS |
| `ta1-internode-mtls-2026-10-03.md` | D5-D7/EG2 | live_runtime | #387, #390 (`4c94ffa`) | `temporalio/server:1.31.2` | target cluster | 2026-10-03 14:28-17:01Z | PASS |
| `ta2-closure-eg3-2026-10-04.md` (and `ta2-*`) | D8-D11/EG3 | live_runtime | #398, #418 (`e4cad65`), #422 (`48b1f9c`) | auth-service `52748b33…`; worker `bb08cd2f…`; UI proxy `3ba2793b…` | target cluster | 2026-10-03 to 2026-10-04 16:27Z | PASS |
| `ta3-closure-2026-10-04.md` (and `ta3-*`) | D12-D15/EG4 | integration, live_runtime | #426, #430, #432 (`b862525`), #433, #438 (`9ec38fd`) | as above; auth-service `29af7a62…` from 20:32Z | target cluster | 2026-10-04 17:16-22:21Z | PASS |
| `closure.md` | D16-D17/EG5 | live_runtime | #442 (`83b32a4`), #444 (`44c6cd4`) | as above | target cluster | 2026-10-04 22:50Z-2026-10-05 00:14Z | PASS |

---

# Phase TA-0 — Decisions and Threat Model

## 1. Objective

Record the owner's decisions on the token issuer, the web UI sign-in and
client mTLS, and model the threats to the Temporal control plane.

## 2. Preconditions and Dependencies

`veridex-messaging` enforced. The auth-service capabilities above are
verified against its code.

## 3. Scope

In: D1-D4. Out: any cluster change. Prohibited: building before the
decisions are recorded.

## 4. Processes Activated

None; this phase specifies processes only.

## 5. Invariants

No later phase starts with an unresolved issuer, UI or mTLS question.

## 6. Deliverables

D1-D4.

## 7. Capability Maturity

Target: decisions and threat model reach Verified; runtime capabilities stay
Specified. Apply the plan-wide section 7 definitions.

## 8. Technical Detail

Present the options in section 8 of the plan with evidence. Close the D2
`UNKNOWN` by reading auth-service's code for OIDC support.

## 9. Failure Model

A decision that is reversed later re-opens only the phases that depend on it.

## 10. Observability and SLOs

Approve the proposed SLIs and the denied-request alert threshold.

## 11. Security and Privacy

The threat model covers token theft, credential sprawl, the internal
frontend bypass, UI exposure and auth-service outage.

## 12. Migration and Compatibility

Not applicable: no runtime change.

## 13. Exit Gates

EG1.

## 14. Rollback

Revert the decision rows by appending superseding rows (the ledger is
append-only).

## 15. Residual Risks and Deferred Work

Gate 35 (tenant model) stays open; this plan assumes the single `veridex`
namespace.

## 16. Evidence Manifest

The first row of the plan-wide manifest.

---

# Phase TA-1 — Internode mTLS

## 1. Objective

Encrypt and mutually authenticate all traffic between Temporal services.

## 2. Preconditions and Dependencies

Phase TA-0 closed. cert-manager `temporal-ca` issuer healthy.

## 3. Scope

In: D5-D7. Out: client authentication. Prohibited: disabling verification
to make a service connect.

## 4. Processes Activated

Internode TLS handshake.

## 5. Invariants

Workflows keep running through the change; no history is lost.

## 6. Deliverables

D5-D7.

## 7. Capability Maturity

Internode mTLS advances from Specified to Verified.

## 8. Technical Detail

Issue per-service certificates from `temporal-ca`. Set the chart's
internode TLS (server and client sides, `requireClientAuth: true`).
Re-render through `gitops/vendor/temporal/render.py`.

## 9. Failure Model

A wrong certificate stalls workflows: the heartbeat alert fires, and the
response is a revert.

## 10. Observability and SLOs

Heartbeat continuity; Temporal service restarts; handshake errors in logs.

## 11. Security and Privacy

Removes the plaintext internal gRPC surface.

## 12. Migration and Compatibility

Rolling restart of Temporal services; workers reconnect.

## 13. Exit Gates

EG2.

## 14. Rollback

Revert the values commit; services restart with plaintext internode.

## 15. Residual Risks and Deferred Work

`world` stays on 7234/7235 until Phase TA-4.

## 16. Evidence Manifest

`docs/evidence/temporal-auth/` internode row.

---

# Phase TA-2 — Token Issuance and Client Use

## 1. Objective

Every Temporal client obtains, presents and refreshes a short-lived token,
while authorization is still off.

## 2. Preconditions and Dependencies

Phase TA-1 closed. The D1 and D2 decisions recorded.

## 3. Scope

In: D8-D11. Out: switching the authorizer on. Prohibited: long-lived tokens.

## 4. Processes Activated

Token issuance for Temporal clients.

## 5. Invariants

Clients keep working whether or not the authorizer is on.

## 6. Deliverables

D8-D11.

## 7. Capability Maturity

Token issuance and client use advance from Specified to Verified.

## 8. Technical Detail

auth-service mints the Temporal token type. The worker uses the SDK's header
provider to attach and refresh it. The Jobs use the CLI's API-key or header
option. The UI follows the D2 decision.

## 9. Failure Model

An issuance failure is harmless while the authorizer is off, which is
exactly why this phase precedes Phase TA-3.

## 10. Observability and SLOs

Token refresh metrics on each client.

## 11. Security and Privacy

The client credential is a SOPS Secret, registered in the secret register.

## 12. Migration and Compatibility

Additive: no behavior change until Phase TA-3.

## 13. Exit Gates

EG3.

## 14. Rollback

Revert the client changes; the clients connect as today.

## 15. Residual Risks and Deferred Work

The UI path may need auth-service work beyond this plan, depending on D2.

## 16. Evidence Manifest

`docs/evidence/temporal-auth/` tokens row.

---

# Phase TA-3 — Frontend Authorization

## 1. Objective

Switch on Temporal's default authorizer, so only valid tokens with the right
permissions are served.

## 2. Preconditions and Dependencies

Phase TA-2 closed: every client presents a valid token.

## 3. Scope

In: D12-D15. Out: new permissions beyond the `veridex` namespace.
Prohibited: exposing the internal frontend to clients.

## 4. Processes Activated

Request authorization; system workflow execution through the internal
frontend.

## 5. Invariants

Plan-wide invariants 1-3 hold from the moment the authorizer is on.

## 6. Deliverables

D12-D15.

## 7. Capability Maturity

Frontend authorization advances from Specified to Verified.

## 8. Technical Detail

Enable the internal frontend first, then the authorization block, with JWKS
from auth-service, audience `temporal-frontend` and a 1-minute key refresh.
Run the adversarial Job.

## 9. Failure Model

A client without a token is refused, and the heartbeat alert shows it. The
response is to revert the authorization block.

## 10. Observability and SLOs

Denied-request alert and dashboard (D15); heartbeat continuity.

## 11. Security and Privacy

Closes "any reachable client can call any API".

## 12. Migration and Compatibility

One values change; clients are already token-ready.

## 13. Exit Gates

EG4.

## 14. Rollback

Remove the authorization block through Git.

## 15. Residual Risks and Deferred Work

Principal attribution in history (who started or signalled a workflow) is
deferred.

## 16. Evidence Manifest

`docs/evidence/temporal-auth/` authorizer row.

---

# Phase TA-4 — Network Tightening and Closure

## 1. Objective

Remove the `world` admission on 7234 and 7235 now that this traffic is
mutually authenticated, and close the plan with a T1a readiness statement.

## 2. Preconditions and Dependencies

Phases TA-1 and TA-3 closed.

## 3. Scope

In: D16-D17. Out: Gate 35. Prohibited: removing `world` from 7233 without
fresh evidence that probes are no longer misclassified.

## 4. Processes Activated

None new.

## 5. Invariants

No probe drop after the change.

## 6. Deliverables

D16-D17.

## 7. Capability Maturity

Network tightening and closure advance from Specified to Verified.

## 8. Technical Detail

Edit `veridex-messaging-netpol-20-temporal.yaml`, then watch the pods for 30
minutes as in the namespace enforcement procedure.

## 9. Failure Model

A probe drop restarts history or matching: revert.

## 10. Observability and SLOs

Pod restarts and heartbeat continuity.

## 11. Security and Privacy

Removes the last decision-"A" exposure on plaintext ports; the ports are TLS
by then.

## 12. Migration and Compatibility

Not applicable: policy-only change.

## 13. Exit Gates

EG5.

## 14. Rollback

Revert the policy change.

## 15. Residual Risks and Deferred Work

The `world` rule on 7233 remains, tied to Cilium's probe classification
issue, not to authentication.

## 16. Evidence Manifest

`docs/evidence/temporal-auth/closure.md`.
