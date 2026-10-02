# Temporal Worker Service — Build Plan

## Unit 66 ("Temporal Workers"), Sequential Service Build Plan Stage F — Gate 15 ("Applications")

Status: PROPOSED — plan only, nothing deployed.
Owner: Platform Engineering.
Applies to: `kubernetes/cluster/namespaces/planned/veridex-workers.yaml`, `gitops/applications/`,
`services/` (new directory), `docs/architecture/`, `docs/runbooks/`.

This plan is a specification. Nothing in it authorizes a cluster mutation, a namespace
promotion, a merge, or a deployment — each still needs its own explicit authorization under
`.claude/CLAUDE.md` §12, the same way ordering decision O15 authorized building unit 51 (Auth
Service) ahead of Gate 15 closing. See §1 "Ordering" below.

---

## 0. Current state (evidence)

- Temporal Server 1.31.2 (frontend/history/matching/worker-service pods) is deployed and
  reconciled in namespace `veridex-messaging` (`gitops/platform/temporal/application.yaml`,
  rendered at `kubernetes/platform/workflow/temporal/temporal.yaml`), persisting to a dedicated
  CloudNativePG Cluster `temporal` in `veridex-database` under ordering decision **O12**
  (`docs/evidence/gate-ledger.md`). This is Gate 14 ("Data services"), **closed 2026-09-28**.
- The Temporal frontend serves **TLS** (cert-manager CA in `veridex-messaging`,
  `kubernetes/platform/workflow/temporal/02-frontend-tls.yaml`) but does **not require client
  certificates** (`requireClientAuth: false`) and has no authorizer. *(Corrected 2026-10-02: this
  bullet previously said "plaintext only, no authentication", repeating an out-of-date comment in
  `gitops/platform/temporal/application.yaml`.)* Client mTLS and an authorizer are a T1a
  prerequisite (`temporal-nats-worker-scope.md` §2.3), not closed by this plan — see §5.
- The only Temporal namespace that exists today is `gate14`, a 3-day-retention **test** namespace
  created by a PreSync Job for the Gate 14 acceptance harness. No production Temporal namespace
  exists.
- The only Temporal SDK client code in the repository is `tools/gate14-temporal-worker/` — a
  one-shot acceptance-test worker (G14-C5) that starts a single synthetic workflow to prove
  Temporal survives a component restart, then exits. It is verification tooling with a
  deliberately throwaway design (single workflow type, no signals, no Continue-As-New, deleted
  after each run) and is **not reused as the basis for a real worker**. There is no
  application-level Temporal worker anywhere in the repository.
- `kubernetes/cluster/namespaces/planned/veridex-workers.yaml` exists but is not promoted: it
  carries `veridex.io/lifecycle: planned`, no ResourceQuota, LimitRange, ServiceAccount, RBAC, or
  NetworkPolicy exist for it. Its stated purpose is "Temporal and NATS clients, reconcilers and
  workers" (`docs/architecture/wave5-wave6-resolution.md`: Wave 5 `veridex-workers` holds Temporal
  workers and NATS clients; Wave 6 `veridex-messaging` holds Temporal Server and NATS JetStream;
  client replicas stay at zero until the backing services pass their own gates).
- **`veridex-workers` is not one of O10's covered namespaces.** O10's declared-but-not-enforced
  NetworkPolicy deferral covers exactly `cnpg-system`, `veridex-database`, `veridex-messaging`,
  `veridex-derived` (`docs/evidence/gate-ledger.md`, row O10). A worker deployed into
  `veridex-workers` is therefore **not** covered by that deferral: its NetworkPolicy must be
  enforced at promotion time, not declared-only.
- `docs/architecture/namespace-map.md`'s Promotion invariant governs any namespace going live:
  "No production pod starts until its namespace's deny policy and minimum DNS, probe, monitoring,
  quota, ServiceAccount and RBAC controls have landed as one bundle."
- `docs/Engineering Documents/sequential-service-build-plan.md` line 147 defines unit 66,
  **"Temporal Workers"**: "Verify all declared queues, durable retries, signals, idempotent
  activities, replay safety, Continue-As-New, worker loss, and versioned workflow compatibility."
  Units 51–68 map to **Gate 15 ("Applications")** (that document's §8 crosswalk table). Gate 15's
  plan text (`docs/Engineering Documents/Initial Stages Plan.txt` lines 276–287): End state "All
  named services are Synced and Healthy and complete meaningful requests through the production
  ingress and authentication path"; Stop condition "Readiness-only evidence, bypassed ingress/auth,
  missing audit record, or unbounded resource regression"; and a note that **Gate 35
  (tenant-to-namespace model) must be decided no later than Gate 15** — it is not yet decided.
- **Gate 15 has not closed.** As written (2026-09-28) Gates 0–12, 22, 23, 24, 13, 14 and 32 were
  closed. *(Updated 2026-10-02: Gate 33 has since closed, which ended O10 (ledger rows 33, O19),
  so "Gate 15 cannot close while O10 is active" no longer applies; and ordering decision **O21**
  now lets unit 66's phase T0 — this plan's TW-1/TW-2 — build ahead of units 51–65.)*
- Application-layer services (Gate 15 scope) are declared under `gitops/applications/` (e.g.
  `gitops/applications/auth-service.yaml`), distinct from `gitops/platform/` (infra components
  like `gitops/platform/temporal/`). A Temporal worker service follows the `gitops/applications/`
  convention.
- Unit 54 ("Outbox Relay ownership decision and implementation") is unresolved: the plan allows
  either a standalone relay or assigning relay ownership to "Temporal/domain workers", and no
  ordering decision has made that call. This plan does **not** make it either — see §2 Scope.

---

## 1. Ordering, scope decisions, and what this plan does not decide

| # | Question | This plan's position | Why |
|---|---|---|---|
| OD-1 | Does building unit 66 need its own ordering decision, like O15 gave unit 51? | **Yes — not requested by this document.** Writing this plan is not a mutation; building any deliverable below (namespace promotion, workloads, CI publish) needs the user's explicit authorization first, following the O8/O15 precedent. | O1's default rule still blocks unit 66 the same way it blocked unit 51 until O15. |
| OD-2 | Does this plan reserve gate-ledger cumulative `D`/`EG` numbers? | **No.** Deliverables and Exit Gate items below use local numbering (D1…, EG1…), the same way `alert-notification-fabric-plan.md` does. | Only a plan the owner explicitly registers into the ledger's cumulative sequence (as the Public TLS plan was, via decision R1) spends ledger numbers. That has not happened here. |
| OD-3 | Is `veridex-workers` covered by O10's NetworkPolicy deferral? | **No** (see §0). NetworkPolicy for this namespace is enforced at promotion, not declared-only. | O10's coverage list is exact and does not include `veridex-workers`. |
| OD-4 | What business workflow does the first real worker run? | **None yet.** Phase TW-1/TW-2 build and prove the worker *mechanism* (queue dispatch, retries, signals, Continue-As-New, worker-loss recovery, versioning) using one self-owned reference workflow: a worker-liveness heartbeat. Assigning a real business workflow (e.g. resolving unit 54's Outbox Relay question, or a future OCR/embedding pipeline step) is explicitly **out of scope** and needs its own decision. | Unit 54's ownership question is unresolved, and no other Stage F service (OCR, NLP, Embedding, etc.) is built yet to hand this worker real activities. Inventing that assignment here would exceed the explicit requirement (CLAUDE.md §11). |
| OD-5 | Does this plan resolve Gate 35 (tenant-to-namespace model)? | **No.** The reference workflow and task-queue design in Phase TW-1 carry no tenant identity and are tenant-model-agnostic by construction, so they do not need Gate 35 decided first. Any future business workflow that does carry tenant data must wait for Gate 35. | Gate 35 is undecided and the plan states it "must be decided no later than" Gate 15, not before unit 66's foundational build. |

---

## 2. Scope

**In scope:** promoting `veridex-workers` to active; a Temporal SDK worker host service; a
declared-queue registry and naming convention; one reference workflow (`HeartbeatWorkflow`)
exercising durable retries, idempotent activities, signals, Continue-As-New, worker-loss recovery,
and versioned-workflow compatibility; CI image build/publish; deployment manifests and ArgoCD
Application; worker-liveness monitoring and alerting; the runbook.

**Out of scope** (named explicitly per CLAUDE.md §11):
- Any real business workflow (outbox relay, GDPR deletion, document-processing steps) → unit 54,
  93, and the not-yet-built Stage F/H services respectively.
- Temporal frontend mTLS/authorizer → tracked as an open dependency inherited from Gate 14 (§0);
  not solved here, but the worker's transport code is written so adding it later is a
  configuration change, not a rewrite (§4).
- Gate 35 (tenant-to-namespace model) → separate decision, referenced but not made here.
- Gate 15's own closure (auth/ingress smoke test, audit events, other units 51–68) → this plan
  only covers unit 66's own exit gate, per `sequential-service-build-plan.md` §3's rule that
  "Gate 15 closes on one smoke test... [but] §3's per-unit exit gate still applies to each."

---

## 3. Processes Activated

Owners below are rows of the plan's Workflow ownership table
(`docs/Engineering Documents/Initial Stages Plan.txt` line 587), per the closure-record
convention in `.claude/skills/veridex-gate/SKILL.md` §9.

| Process | Owner | Detection if it silently stops |
|---|---|---|
| Temporal Workers (unit 66) — task dispatch and workflow execution for `veridex-workers` | Argo CD ("cluster services, policy, storage controllers, data services and applications declared in Git") | D14's dead-man's-switch alert (HeartbeatWorkflow tick gap) |
| Manifest/CI validation for this service | CI ("schema, policy, provider-drift, namespace ownership, pinning and security lint") | CI check required on `main`, merge-blocking |
| Namespace promotion and NetworkPolicy enforcement | Argo CD, with the O10-style non-network bundle landed first (§0) | Admission-guard test (mirrors the O10 guard pattern) |

---

## Phase TW-1 — Namespace promotion and worker foundation

**Objective.** Stand up the mechanical foundation: a promoted `veridex-workers` namespace, a
real (non-test) Temporal worker service, a declared task-queue registry, and one reference
workflow proving basic dispatch, durable retry, and idempotent-activity behavior.

**Scope.** In: namespace promotion bundle, NetworkPolicy (enforced, not O10-deferred), worker
host service skeleton, task-queue naming convention, a real Temporal namespace (distinct from the
test `gate14` namespace), the `HeartbeatWorkflow` reference workflow (single-run, no Continue-As-New
yet), CI image publish, ArgoCD Application, runbook skeleton. Out: signals, Continue-As-New,
worker-loss drills, versioned-workflow proof (all Phase TW-2); any real business workflow (§1
OD-4); Temporal frontend mTLS (§2).

**Processes Activated.** Temporal Workers (unit 66) — dispatch only, not yet resilience-proven.

**Deliverables.**
- **D1** `kubernetes/cluster/namespaces/active/veridex-workers.yaml` — namespace promoted from
  `planned/`, landed together with D2–D3 as one bundle per the Promotion invariant. Labels
  unchanged (`veridex.io/wave: "5"`, `veridex.io/role: workers`), `lifecycle` updated to `active`.
- **D2** ResourceQuota + LimitRange for `veridex-workers` (CPU/memory sized for one worker
  replica initially; PVC count/storage caps per the namespace-map pattern used for the other
  Wave 5/6 namespaces), a dedicated ServiceAccount (never `default`,
  `automountServiceAccountToken: false` unless the SDK client needs the Kubernetes API — it does
  not), and least-privilege Role/RoleBinding.
- **D3** NetworkPolicy / CiliumNetworkPolicy for `veridex-workers`, **enforced at merge** (not
  O10-style declared-only, per §0 OD-3): default-deny; egress to
  `temporal-frontend.veridex-messaging.svc:7233` and cluster DNS only; no ingress (the worker is a
  poller, not a server) beyond a metrics-scrape allowance for D14's alerting.
- **D4** `services/temporal-worker/` — new Go module. `cmd/worker/main.go` hosts the worker
  process: Temporal SDK client connection (config via env vars, not flags — this is a long-running
  service, not a one-shot check), graceful shutdown on SIGTERM that lets in-flight activities
  finish before the process exits, structured JSON logging. TLS handling mirrors
  `tools/gate14-temporal-worker`'s discipline (verify against a named CA file; *changed
  2026-10-02: there is no plaintext opt-in — the CA file is required, per O21 condition 4, PR #348*) so that when Temporal frontend mTLS lands
  (§2, out of scope here) this service needs a config change, not new code.
- **D5** A real Temporal namespace (e.g. `veridex-workers`, distinct from the test `gate14`
  namespace) registered the same way the `gate14` namespace is today — a PreSync Job against the
  Temporal admin API — with a retention policy appropriate for non-test data (not 3 days).
- **D6** Task-queue naming convention recorded in `docs/architecture/temporal-task-queue-registry.md`:
  `<owning-service>-<purpose>`, e.g. `temporal-worker-liveness`. This is the registry D13 (Phase
  TW-2) extends.
- **D7** `HeartbeatWorkflow` + `RecordHeartbeat` activity: on the `temporal-worker-liveness` queue,
  the workflow ticks on a fixed interval, calling `RecordHeartbeat` with a monotonically
  increasing sequence number as its idempotency key (a repeated tick with the same sequence number
  is a no-op). No Continue-As-New yet — Phase TW-1 runs it for a bounded number of ticks per
  execution to keep the proof self-contained.
- **D8** `gitops/applications/temporal-workers.yaml` — ArgoCD Application, `destination.namespace:
  veridex-workers`, sync-wave after `temporal`'s wave "4" (this plan proposes wave "5", matching
  the namespace's own `veridex.io/wave` label — confirm against any other Wave 5 Application
  before merging). Rendered manifests under `kubernetes/applications/temporal-workers/` (new path,
  mirroring `kubernetes/platform/workflow/temporal/`'s separation of platform vs. application
  manifests).
- **D9** `.github/workflows/temporal-worker-service.yml` — build and publish the worker image,
  digest-pinned, distroless nonroot base (mirrors `tools/gate14-temporal-worker/Dockerfile`).
  Publish visibility set **explicitly** and verified, given the 2026-09-25
  transfer-related GHCR visibility incident recorded in the Gate 14 closure record
  (`docs/evidence/gates/gate-14/closure.md` Sec.8). *(Changed 2026-10-02 by owner decision: the
  package is **private**, not public as first written, matching the standing 2026-09-26 rule that
  our GHCR packages stay private; the worker pulls it with a `ghcr-pull` Secret. PR #349.)*
- **D10** `docs/runbooks/temporal-worker-service.md` — deployment, the task-queue registry, and
  on-call triage pointers to the `temporal-worker-health` and `temporal-stuck-workflows` skills.

**Technical detail.** The worker host's client construction follows the same pattern as
`tools/gate14-temporal-worker/main.go`'s `tlsConfig` function (verify against a named CA, never
`InsecureSkipVerify`, `MinVersion: tls.VersionTLS13`), but as library code in `internal/temporalclient/`
rather than duplicated per-binary, since Phase TW-2 and any future worker binary reuse it.
`WorkflowIDReusePolicy` for `HeartbeatWorkflow` should be `ALLOW_DUPLICATE_FAILED_ONLY` (unlike the
test harness's `REJECT_DUPLICATE`, which is specific to a one-shot nonce-keyed check) so a failed
run can be restarted under the same workflow ID without manual intervention.

**Exit Gate.**
- **EG1** The Promotion-invariant bundle (D1–D3) is observed live, landed together, before the
  worker Deployment reaches Ready — not assumed from the manifests alone.
- **EG2** NetworkPolicy enforcement proven live: a probe from a pod in `veridex-workers` to a
  destination outside the allow-list is denied; the connection to the Temporal frontend succeeds.
- **EG3** `HeartbeatWorkflow` completes at least 10 consecutive ticks with `RecordHeartbeat`
  observed exactly once per sequence number (proves durable dispatch + idempotent activity).
- **EG4** Restarting the worker process mid-activity (before the activity acks) results in the
  activity being retried and completing exactly once for that sequence number — no duplicate
  effect, no lost tick.
- **EG5** CI (D9) blocks a merge that fails manifest schema/policy validation or ships a
  mutable-tag image reference, and passes on the real manifests.
- **EG6** A second ArgoCD sync of the identical revision produces no material diff (per
  `sequential-service-build-plan.md` §3's "second-sync no-diff" standard exit-gate item).

**Rollback.** Git revert of D1–D10. The `veridex-workers` Namespace object carries
`argocd.argoproj.io/sync-options: Prune=false,Delete=false` (already present in the `planned`
manifest) — it is not deleted by a prune and is decommissioned only through the guarded procedure
`docs/architecture/namespace-map.md` describes, the same rollback language O15 recorded for
`veridex-auth`. The Temporal namespace (D5) is not deleted as part of a code rollback — deleting a
Temporal namespace with any workflow history is a separate, explicitly authorized action;
rollback instead stops starting new workflows and leaves existing history intact. No production or
tenant data exists at this phase (§2), so there is no data-loss surface beyond that history.

---

## Phase TW-2 — Resilience and compatibility hardening

**Objective.** Prove the remainder of unit 66's acceptance text against the same
`HeartbeatWorkflow` already running from Phase TW-1: signals, Continue-As-New, worker-loss
recovery, and versioned-workflow compatibility — without breaking any run already open from TW-1.

**Scope.** In: a signal handler, Continue-As-New with state carried forward, a versioned second
revision of the workflow proven safe against in-flight v1 runs, a worker-loss drill, the
declared-queue registry's completion, and worker-liveness alerting. Out: any new task queue or
business workflow (§1 OD-4); Gate 15's own closure.

**Processes Activated.** Temporal Workers (unit 66) — full acceptance criteria now exercised.

**Deliverables.**
- **D11** `ReconfigureInterval` signal on `HeartbeatWorkflow`: changes the tick interval on a live
  run without restarting it or changing its workflow/run ID.
- **D12** Continue-As-New after a declared tick threshold (bounding history size), carrying the
  current interval and the next idempotency sequence number forward as the new run's input, so the
  sequence stays unique across continuations.
- **D13** Versioned-workflow proof: a second workflow revision adds a `PublishHeartbeatMetric`
  activity behind `workflow.GetVersion`/a patch marker, so a run already open on v1 at deploy time
  keeps replaying its v1 history correctly while a run started after the v2 worker deploys takes
  the new code path. `docs/architecture/temporal-task-queue-registry.md` (D6) is extended with the
  queue's versioning scheme and the "detection if it silently stops" check this table's Processes
  Activated section requires.
- **D14** Worker-liveness dead-man's-switch alert (mirrors the pattern in
  `docs/Engineering Documents/alert-notification-fabric-plan.md` D25): pages if `HeartbeatWorkflow`
  ticks stop for longer than its declared interval; wired into the existing VictoriaMetrics/Alertmanager
  stack and the Temporal Grafana dashboard already scoped in `sequential-service-build-plan.md`
  unit 31.
- **D15** Worker-loss drill runbook, folded into D10, plus an automated test that kills the worker
  process mid-activity execution (no ack) and asserts exactly one successful side effect after
  Temporal redispatches the task to a replacement worker.

**Technical detail.** The idempotency key for `RecordHeartbeat` (and `PublishHeartbeatMetric`) must
stay a stable `(run-generation, sequence-number)` pair across a Continue-As-New boundary — carrying
only the raw sequence number risks collision if two generations both start at 0. D12's carried-forward
input should include a monotonically increasing generation counter for this reason. The v1→v2
compatibility proof (D13) must be captured from real event history (`GetWorkflowHistory`, the same
API `tools/gate14-temporal-worker/main.go`'s `readHistory` uses), not from code inspection or a
simulated replay — matching CLAUDE.md §1's evidence standard: replay safety is a behavioral claim,
not a static one.

**Exit Gate.**
- **EG7** A live `ReconfigureInterval` signal changes the observed tick cadence of a running
  execution; the run ID is unchanged before and after.
- **EG8** Continue-As-New fires at the declared threshold; the new run's history starts fresh, and
  the carried-forward generation/sequence state produces no duplicate or skipped tick across the
  boundary (verified from history, both runs).
- **EG9** A run left open on v1 at the moment v2 workers deploy completes without a
  non-determinism error, replaying entirely on the v1 code path; a run started after the v2 deploy
  executes `PublishHeartbeatMetric`. Both proven from event history.
- **EG10** Killing the worker process while `RecordHeartbeat` is executing, before it acks,
  results in exactly one recorded heartbeat for that (generation, sequence) pair after
  redispatch — no duplicate, no loss.
- **EG11** Scaling the worker Deployment to zero in a declared maintenance window triggers D14's
  alert within its declared window, and the alert clears once ticks resume.
- **EG12** Rollback rehearsal (per `sequential-service-build-plan.md` §3): redeploy the Phase TW-1
  worker image over a chain that has already gone through Continue-As-New under v2, and confirm the
  still-running chain continues correctly rather than hitting a non-determinism error — a direct
  regression test of the versioning discipline itself, not just a generic "it still starts" check.

**Rollback.** Workflow code changes are held to CLAUDE.md §4's migration-immutability principle:
once a workflow revision has released runs, its history is never rewritten. A rollback here means
redeploying the prior worker image so new runs use the prior code path, while any run that already
progressed past a v2-only decision point keeps replaying against v2 logic via its own patch
marker — never edited or discarded. D11–D15's manifests/CI/alert rules revert by ordinary Git
revert. No Temporal namespace or PVC deletion is part of this rollback.

---

## 4. Cross-phase risks

| Risk | Mitigation |
|---|---|
| Temporal frontend has no client authentication (§0; it serves TLS but requires no client certificate); a worker service is a new, unaudited client of it | D4's client code verifies the frontend against its CA and is written to add a client certificate without a rewrite; the mTLS/authorizer decision itself stays explicitly out of scope and tracked as inherited from Gate 14 |
| `veridex-workers` NetworkPolicy is enforced (not O10-deferred), so a misconfigured egress rule can silently strand the worker | EG2 proves live enforcement against both an allowed and a denied destination before declaring the phase done |
| Continue-As-New state-carry bug causes duplicate or skipped heartbeats across the boundary | EG8's explicit both-sides-of-the-boundary history check |
| A workflow-versioning mistake breaks in-flight v1 runs when v2 deploys | EG9's live proof against a genuinely open v1 run, not a fresh-start test |
| This plan quietly becomes the basis for assigning unit 54's Outbox Relay ownership without that decision being made | §1 OD-4 and §2 explicitly bar any real business workflow from this plan's scope |

## 5. Residual risks and open dependencies (not resolved by this plan)

- Temporal frontend mTLS/authorizer — open since Gate 14; a worker service increases the number of
  clients depending on that gap being closed eventually, but does not itself require it be closed
  first (transport is TLS with server verification only, no client certificate; corrected
  2026-10-02 — this previously said "plaintext").
- Gate 35 (tenant-to-namespace model) — undecided; this plan's reference workflow carries no
  tenant identity, so it does not block on Gate 35, but any future real workflow will.
- Unit 54 (Outbox Relay ownership) — undecided; not made by this plan.
- Whether this plan's `D`/`EG` numbers should be folded into the gate ledger's cumulative
  sequence — an explicit owner decision, not assumed (§1 OD-2).
- Building any deliverable in this plan needs its own authorization under CLAUDE.md §12 and the
  O8/O15 ordering-decision pattern; none is granted by this document.
