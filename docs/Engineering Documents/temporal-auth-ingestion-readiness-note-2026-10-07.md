# Readiness note: Temporal workers, auth, the identity directory and ingestion (2026-10-07)

A working note, not a plan: what remains before unit 66 (Temporal Workers)
can close, and what auth, the identity directory and ingestion still need.
Facts are labelled per CLAUDE.md section 1. Sources are on `main` unless
marked.

**Two inputs are local-only (not on `main`, so `PROPOSED` at most):**
- `sequential-build-unit-sequence-addendum.md`;
- `sequential-service-build-plan-v2.md`.

The authoritative build plan is still
`sequential-service-build-plan.md`.

## 1. Temporal workers (unit 66)

Unit 66's exit gate: "verify **all declared queues**, durable retries,
signals, idempotent activities, replay safety, Continue-As-New, worker loss,
and versioned workflow compatibility" (build plan line 147). Ledger O21: unit
66 "is not complete when T0 passes"; it closes inside Gate 15 (units 51-68),
and O21 authorizes no unit 66 or Gate 15 closure.

**Done (VERIFIED, evidence on `main`):**

| Work | State |
| --- | --- |
| T0, heartbeat worker, queue `temporal-worker-liveness` | closed 2026-10-05 (`docs/evidence/unit-66/t0-closure-2026-10-05.md`) |
| Temporal client authentication and authorizer (TA-0 to TA-4) | closed (`docs/evidence/temporal-auth/closure.md`) |
| T1a, tenant lifecycle, queue `temporal-worker-lifecycle` | COMPLETE 2026-10-06, EG1-EG12 (`docs/evidence/t1a/closure.md`) |

**Decisions to record first** (each is a ledger row):
1. **A key manager**, blocking T1b: Vault is not on the approved stack
   (CLAUDE.md section 6).
2. **LLM serving**, blocking T3: Ollama is not approved.
3. **Outbox relay ownership** (unit 54), blocking T2. Units 53-54 are in
   progress elsewhere: the relay plan is `DRAFT` revision 4, and D1-D4 have
   local evidence (`docs/evidence/unit-54/`).
4. **Payload encryption** (threat model TM-15), before any workflow carries
   tenant data.

**Phases still to build:**
5. **T1b, crypto-erase:** `CryptoErase` on the lifecycle queue, started by
   data-consistency (unit 67). Needs decision 1.
6. **T2, intake sweeps:** queue `temporal-worker-intake`, with
   UploadSessionExpiry and UploadBatchExpiry (hourly) and TrashSweep (daily).
   It needs:
   - ingestion-service (unit 55) and client-sync-service (unit 59);
   - the MinIO documents bucket and scoped keys;
   - the outbox relay;
   - NATS streams, consumers and users in Git, plus the dead-letter mover.
7. **T3, document pipeline:** queues `-document`, `-document-priority` and
   `-hitl`, running ProcessDocument with human-review gates and its restart
   sweep. It needs:
   - OCR, NLP and PII (units 61-62);
   - hitl-service (78) and processing-authorization (70);
   - the Gate 1 bridge;
   - decision 2.

**Checks across the unit**, on the T1-T3 queues, not only the heartbeat:
8. **Signals:** the Gate 1 bridge; a signal to a finished run is acknowledged,
   not retried.
9. **Continue-As-New:** ProcessDocument after every third gate, with the
   generation counter.
10. **Versioning:** v1 survives a v2 deploy, rollback replays, recorded
    histories.
11. **Worker loss:** exactly one effect per queue.
12. **Network paths:** least-privilege, probed live per phase (as T1a EG6).
13. **Alerts and runbooks** per queue.

**Closure:**
14. Predecessors 51-65 have passing verdicts (build plan section 6, step 1).
15. Gate 15 closes units 66, 67 and 68 together.
16. A recorded closure authorization.

**Residuals to clear before real tenants:**
- **Offboarding export:** it computes a checksum only; the data is not
  delivered.
- **TM-13 rate limits:** due before the first production tenant (O31).
- **Provisioning v2:** comes with ingestion-service.
- **The T1a drill tenant** `988a5ffb-…` is purged about 2026-11-05 unless
  re-activated.

## 2. Auth (units 51-52) and the identity directory

**"Identity directory" here means auth-service's own directory:**
- users, groups and departments (`internal/handler/directory.go`,
  departments admin);
- SCIM provisioning;
- SSO.

No build-plan unit is named "directory service" (VERIFIED: no match in the
build plan). If a separate service was meant, it needs its own unit and
decision.

**Unit 51, Auth Service:** closed 2026-10-05 (status file, PR #461), on image
`3f6e398a`. Its residual risks are listed there. It now runs `75824e6c`
(T1a; and unit 52 changes deployed early).

**Unit 52, Traefik ForwardAuth:** in progress, owned by the parallel
session. The plan is `DRAFT`. FA-0 is closed (#480) and FA-1 is closed
(2026-10-06). FA-2 is partly live (D6, D7, D11, D13 evidence in
`docs/evidence/unit-52/`).

**The gap ingestion depends on: the identity claims contract (ingestion D98)**
(VERIFIED by comparing the two):
- `schemas/ingestion/auth-claims/v1/claims.schema.json` requires
  `actor_type`, `clearance_level`, `department_ids` and `revocation_epoch`.
  It also defines `max_assignable_level` and `model_locality`.
- auth-service's token (`internal/auth/jwt.go`) carries `sub`, `tenant_id`,
  `email`, `roles`, `scopes`, `pii_clearance`, `iat`, `exp`, `jti`, `iss`,
  `aud` and the impersonation fields. **None of the D98 claims.**

The ingestion plan: "until it does, no classified document can be admitted".

Work this implies (auth-service, a new unit-51 follow-up or an ingestion
IS-0 deliverable, to be decided):
- **Claims:** `department_ids` from the department membership auth-service
  already stores; a `clearance_level` model, as distinct from
  `pii_clearance`; `actor_type` (user, service or agent).
- **Revocation:** `revocation_epoch`, a per-subject epoch bumped on
  revocation. Unit 52's D12 durable revocation record may provide it;
  UNKNOWN until checked.
- **Validation:** the `revocation.schema.json` contract, and contract tests
  against both schemas.

**Other auth residuals:**
- **TM-9:** the JWKS is served over in-cluster HTTP (accepted, O28).
- **Internal frontend HTTP 7246** has no client authentication (accepted,
  O28).
- **TM-13:** rate limits.

## 3. Ingestion (unit 55)

**Plan:** `enterprise-ingestion-service-plan.md`, `PROPOSED`, in phases IS-0
to IS-8. Nothing is built: there is no `docs/evidence/unit-55/` (VERIFIED).

**Preconditions** (plan section 2):
- Auth reaches Verified, **including the D98 claims** (section 2 above).
- An `isolated_runtime` environment is named, owned and access-controlled
  (D8) before IS-2.
- MinIO, NATS JetStream, Temporal, CloudNativePG, Redis, monitoring and SOPS
  are at least Running. Recovery maturity is needed by the first durable
  phase.
- The outbox ownership decision is closed before events are published (units
  53-54).
- The `veridex-apps` and `veridex-workers` namespace bundles are reconciled.
  `veridex-workers` is done; `veridex-apps` is UNKNOWN here.
- The K3s-HA source revision and its licensing/provenance are recorded <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
  before any code is ported.
- No production or tenant content until IS-8 closes.

**Units the local (`PROPOSED`) sequence puts before ingestion:**
- ClamAV (56), processing authorization (70) and HITL (78), "so ingestion
  cannot admit unsafe or unauthorized production processing";
- governance, metadata and policy (74-76) and rule (77).

Adopting that order needs a recorded decision.

## 4. Suggested order (for the owner to decide)

1. Record decisions: the key manager, LLM serving, outbox ownership (with
   the 53-54 plan), and whether the local sequence addendum is adopted.
2. Finish unit 52 (in progress) and units 53-54 (in progress).
3. **Identity claims contract (D98) in auth-service.** This unblocks
   ingestion; it is the smallest auth task with the largest effect.
4. Ingestion IS-0 (contracts, reuse boundary, `isolated_runtime`), then
   IS-1 onward, with ClamAV (56) and the other predecessors the adopted
   sequence requires.
5. Temporal T1b once the key manager is decided; T2 once ingestion and
   client-sync exist; T3 last.
6. Unit 66 and Gate 15 closure.
