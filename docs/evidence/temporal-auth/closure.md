# Temporal client authentication and authorization: plan closure (D17, EG5)

**Result: PASS. The plan is closed (EG1-EG5).** All five phases of
`docs/Engineering Documents/temporal-client-auth-plan.md` are built and
verified live. The two threat-model tests due before T1a are now verified
(TM-11 and TM-12, 2026-10-05). This plan's T1a prerequisites are met (see
the last section).

Proof class: `live_runtime` (read-only kubectl and `vm-readonly`; one-off
drill Jobs through GitOps), plus `integration` for the authorizer matrix. No
break-glass was used at any point.

## Phases

| Phase | What | Exit gate | Evidence |
| --- | --- | --- | --- |
| TA-0 | Decisions D1-D3 (ledger O22) and threat model D4 | EG1 PASS | `docs/security/temporal-threat-model.md` |
| TA-1 | Internode mTLS and ringpop TLS | EG2 PASS | `ta1-internode-mtls-2026-10-03.md` |
| TA-2 | Workload tokens for the worker, namespace Job and web UI | EG3 PASS | `ta2-*`, `ta2-closure-eg3-2026-10-04.md` |
| TA-3 | Internal frontend, authorizer, adversarial test, alerts and runbook | EG4 PASS | `ta3-*`, `ta3-closure-2026-10-04.md` |
| TA-4 | Loopback probes (#442), then `world` off 7234/7235/7236 (#444) | EG5 PASS | This file |

## EG5: "`world` is removed from 7234/7235 without probe drops, and the plan closes"

| Check | Result |
| --- | --- |
| Probes moved first (TA-4a, #442 `83b32a4`, 22:50Z) | Exec loopback probes live on history, matching and the internal frontend. 30-minute watch 22:55-23:25Z: probe failures only during start-up (last 22:55:03Z), 0 restarts, heartbeat max age 98.5s, all 5 `temporal-server` targets up, no alert |
| `world` removed (TA-4b, #444 `44c6cd4`, 23:37:48Z) | `wave6-safeguards` Synced/Healthy at `44c6cd4`. Live policy: `world` on 7233 only; 7234/7235/7236 admit host, remote-node, health |
| 30-minute watch after removal (2026-10-04 23:44:33Z to 2026-10-05 00:14:36Z) | No Unhealthy (probe failure) event; 0 restarts on every Temporal pod; heartbeat max age 95.6s; all 5 `temporal-server` targets up throughout; no alert fired; 0 authorizer denials |
| Pass threshold: 0 restarts over 30 minutes | Met |
| Complete evidence | Every phase above has its evidence file. Threat model results: `docs/security/temporal-threat-model.md`, "Results (2026-10-04)" |

## What holds now (plan invariants, section 5)

1. **No client request is served without a valid token.** The only bypass
   is the internal frontend, which only Temporal's own pods can reach
   (TA-3 drills).
2. **One role per token, in its namespace.** Worker `veridex:write`,
   namespace Job `veridex:admin`, UI `temporal-system:read` (O25).
3. **Tokens live 5 minutes and refresh before expiry.** A revoked
   credential stops working without a redeploy.
4. **All internode traffic is mutually authenticated TLS** (TA-1).
5. **Every change reverses through Git.** No workflow history was deleted.

## Open items

| Item | Why open | Owner | Due |
| --- | --- | --- | --- |
| TM-11 auth-service outage drill | **Done 2026-10-05:** `VERIFIED` (`tm11-drill-2026-10-05.md`) | Platform | Closed |
| TM-12 signing-key rotation rehearsal | **Done 2026-10-05:** `VERIFIED`, no refused call (`tm12-rehearsal-2026-10-05.md`) | Platform | Closed |
| TM-9 JWKS over in-cluster HTTP | Accepted (O28) | Platform | Before tenant data in Temporal |
| Internal-frontend HTTP 7246 without client auth | Accepted (O28); reachable only from Temporal's server pods | Platform | Client mTLS |
| Token-validation failures emit no metric | Covered by the heartbeat alert and the frontend log | Operations | Loki alerting |
| `world` on 7233 | Frontend probes; every call is authorized | Security | Fresh probe evidence |
| TemporalWorkerTokenExpiring sits close to the normal dip | Went pending at 89s (threshold 90s) without firing | Operations | If it ever fires |
| Live drift: Job `drill-temporal-internode-mtls-2` | TA-1 PostSync hook, not pruned | Platform | Separate authorized cleanup |

## T1a readiness

From `docs/Engineering Documents/temporal-nats-worker-scope.md` (T1a row):

| T1a prerequisite | Status |
| --- | --- |
| Temporal client mTLS + authorizer | **Met as decided.** O22 D3 chose tokens, not client mTLS. The authorizer is live and verified (TA-3) |
| `veridex-messaging` network policies enforced (O19) | Met (2026-10-03) |
| T0 closed | **Met 2026-10-05**: EG1-EG12 evidenced, EG5 built and required (`docs/evidence/unit-66/t0-closure-2026-10-05.md`). Unit 66 itself stays open by design (O21) |
| Gate 35 (tenant-to-namespace model) | **Decision met 2026-10-05** (step (a), ledger O30): shared namespaces, one Temporal namespace; mechanism PostgreSQL RLS bound per transaction. Closure (step (b)) waits for Gate 29's drill |
| Temporal ingress from `veridex-auth` | Not done; it is T1a build work. auth-service becomes a Temporal client and needs an allowlist role and network rules (runbook, "Adding a Temporal client") |
| This plan's open items due "before T1a" | TM-11: **verified 2026-10-05** (`tm11-drill-2026-10-05.md`). TM-12: **verified 2026-10-05** (`tm12-rehearsal-2026-10-05.md`). TM-13: **accepted until the first production tenant** (ledger O31) |

**Statement:** the "Temporal client mTLS + authorizer" and "T0 closed"
prerequisites for T1a are met (T0 on 2026-10-05), and Gate 35's decision is
recorded (O30). TM-13 is accepted until the first production tenant
(O31), and TM-11 and TM-12 are verified. Every T1a prerequisite this plan
owns is met. Temporal access from `veridex-auth` is T1a's own build work.
