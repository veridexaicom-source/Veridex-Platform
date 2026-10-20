# Research Grounding and Cross-Harness Handoff Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` (revision 0.9.0 is not approved; revision 0.8.4 was approved by ledger row O53 on 2026-10-13 and is superseded by this draft only when the owner approves 0.9.0) |
| Plan ID and revision | `DOC-GROUNDING-PLAN`, packet `DOC-GROUNDING-DG-2`, revision `0.9.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 5.0.0 (in force from the merge of pull request #694, ledger row O90; revision 0.8.4 was written under 3.0.0) |
| Owner / approver | Platform Engineering / Repository owner. Approval of 0.9.0 is a binding gate-ledger row (`AGENTS.md` Governing Decisions) after the adversarial plan reviews named in Section 16 |
| Created / revised | 2026-10-11 / 2026-10-20 |
| Target | Repository governance documentation; no runtime target |
| Decisions / parent / ID registry | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (rows O48, O52, O53, O82, O83, O90, O91); no parent plan; ID registry `docs/context7-doc-grounding-plan-id-registry.yaml` |
| Supersedes | Revision 0.8.4 (this file at `origin/main` commit `9b049c4b`, approved by row O53 at reviewed head `c0555c01`), kept in Git history; and closed packet `DOC-GROUNDING-DG-1` (row O52) |

This plan adds an optional Researcher role before plan approval and a portable, immutable event chain for handoff among Codex, Claude Code, Kilo Code, humans, and other conforming harnesses. Research uses version-matched authoritative documentation, with Context7 preferred, but never gains authority over the repository, approves a plan, or advances capability maturity.

Planner role: planning agent (Claude Code, Sonnet 5.5). Owner approval of this plan authorizes planning and the build of the listed deliverables only; it authorizes no merge of a deliverable pull request, no credential use and no activation. The owner merges the activation pull request (D10).

Revision 0.9.0 (2026-10-20) re-bases revision 0.8.4 onto standard 5.0.0, following the conflict list in `docs/evidence/research-grounding-dg-2/recheck-0-8-4-vs-standard-5-0-0-2026-10-20.md` (pull request #704). Revision 0.8.4 built its activation gate on an "insert-only 4.0.0 candidate" that merges `PROPOSED`, a gated Section 22, and one CI rule; none of that was built. 4.0.0 was activated with different content (rows O82 and O83) and replaced by 5.0.0 (row O90), whose Section 12 requires one activation pull request that sets `ACTIVE`, appends the ledger row and includes every required validator with passing mutations, and says an unmerged version "has no authority". So this revision:
(a) withdraws D1 and D9 and EG1 and EG9, and the gating sentence, the activation-row CI rule, the Section 22 precedence rules and the rendering cross-check that served them;
(b) adds D10 and EG10: the Researcher role and the pre-approval research obligation enter the governing text only through one owner-merged activation pull request, after D2 to D8 are proven; the version of that text is open decision OD-1;
(c) keeps D2 to D8, their Exit Gates, the event and handoff contract (Section 8.2 to 8.4), the failure model and the security rules without change of substance, and re-points their dependencies from D1 to None;
(d) moves the plan to the 5.0.0 scaffold (`docs/templates/plan-and-closure-template-v5.md`): reshaped tables, Section 3.4, the Unit Register, Protected Gate Ownership, the Review Manifest, the execution preflight, Closure readiness, and a registry of scoped identifiers;
(e) drops the coordination row and the capability-method pointer hunk from the preconditions, because `CAPABILITY-SPEC-METHOD-PLAN` is not on `main` (open decision OD-4).
It sets no maturity state. This text has not been reviewed by an independent reviewer.

### Open decisions for the owner (none is made by this draft)

| ID | Decision | This draft assumes | Why it matters |
| --- | --- | --- | --- |
| OD-1 | Where the Researcher role and the research obligation live: a new standard version (a major version, 6.0.0, under standard Section 12 because the obligation is new and mandatory when triggered), only the optional Agent-Team profile, or `AGENTS.md` alone | A 6.0.0 candidate activated by D10 | The profile route would make research opt-in and drop the mandatory trigger; `AGENTS.md` alone cannot change the standard |
| OD-2 | Whether to keep revision 0.8.4's two-step gate (merge `PROPOSED`, activate later by a CI rule) | Dropped; one activation pull request | Keeping it needs an exception to standard Section 12, which only the owner approves |
| OD-3 | Iteration counts. Revision 0.8.4 recorded builder iteration 5 of 5 (Section 8.7). Standard Section 7 says counts follow the packet and a redesign boundary needs an owner-approved record | Revision 0.9.0 is a redesign requested by the owner on 2026-10-20; the count boundary is the owner's to record in a ledger row | Without it this draft is iteration 6 against a cap of 5 and must stop (`BLOCKED_BUILD`) |
| OD-4 | Fate of `CAPABILITY-SPEC-METHOD-PLAN` and its pointer hunk | Not a dependency | Reviving it is task B7 (owner) |
| OD-5 | Branch protection: standard Section 8 requires independent ownership review; it is off (0 approvals, code-owner review off, row O90, 2026-10-20) | Recorded as a residual risk (Section 15); D3 verifies live settings | Exception C of rows O82 and O83 lapses 2026-12-11 |

Closed record. Revisions 0.1.0 to 0.7.0, packet `DOC-GROUNDING-DG-1`: plan blob `bfb57d319c288330ff420c03c13def0eac2e5f95` at commit `51b4d99f8613e9a213305e13ff168a3204c6a7a6`, review records under `docs/evidence/research-grounding-dg-1/`; stopped at the iteration cap (row O52). The review history of revisions 0.8.0 to 0.8.4 is in the Review Manifest (Section 16) and under `docs/evidence/research-grounding-dg-2/`.

Material claim labels:

- **VERIFIED (2026-10-20, `origin/main` at `9b049c4b`):** standard 5.0.0 is in `docs/plan-and-phase-standard.md`; the Agent-Team profile is `docs/governance/agent-team-execution-profile-v5.md`; no Researcher role exists in either, in `AGENTS.md` or in the archived 4.0.0; `schemas/build-runs/` and `scripts/validate-build-run.py` do not exist.
- **VERIFIED (2026-10-13 repository inspection, not re-run):** Context7 configuration is present for Codex in `.codex/config.toml`, for Kilo Code in `.kilocode/mcp.json`, and for Claude Code in `.claude/settings.json`. Configuration presence does not prove successful use in any harness.
- **DOCUMENTED:** Context7 is preferred but not authoritative and may lack the exact version, Helm value, or CRD field needed. The applicable locked dependency and official vendor source remain the version/source boundary.

# Phase DG-2: Research Grounding and Cross-Harness Handoff

## 1. Objective

Define an optional, tool-neutral Researcher role that produces a validated,
immutable grounding event before plan approval when a plan depends on external
APIs, libraries, frameworks, charts, CRDs, CLIs, or cloud services. Define the
portable event and handoff contract that lets one approved run move safely
between Codex, Claude Code, Kilo Code, humans, and other conforming harnesses
without relying on chat history or mutable local state.

## 2. Preconditions and Dependencies

- The repository owner approves this exact plan revision after an independent Tier 2 plan review and a security-specialist review of the final text, by a model other than the author (standard Section 7), and records the approval in a ledger row (`AGENTS.md` Governing Decisions; row O91 lists approvals the ledger needs).
- Standard 5.0.0 is in force (row O90). D10 is a major-version change under its Section 12 (OD-1) and activates only through one owner-merged pull request that includes every validator Section 8 requires, with passing mutations.
- At least one documentation route is demonstrated for each harness used by a pilot: Context7 MCP or a documented fallback route in Section 3.1. Configuration presence is not reachability evidence; the pilot retains a public, harmless query result and exact harness and version provenance.
- The implementation base is `main` at or after `9b049c4b`. Before D2 starts, the Builder re-runs the in-flight check with `git grep` on current `main` and records the base SHA in the EG2 record. Plans that also edit `AGENTS.md`, the standard or the pins (`VERIFIED` 2026-10-20 as present or recent: agent-lessons D3 merged in #693; AL-1 revision 3 in #703; Plan A and Plan B drafts on `origin/plan-va-split`; `docs/governance/multi-agent-governance-plan.md`): the first change to merge is the base, the later one rebases, repeats its semantic diff, re-bumps the pins and refreshes the contract manifest, and its reviews are repeated.
- Branch protection is read-only checked before D3 and before D10 (Section 15). It requires 9 checks, 0 approvals and no code-owner review on 2026-10-20 (`DOCUMENTED` in row O90).
- This authorization covers planning only. It does not authorize editing the standard, `AGENTS.md`, validators, adapters, CI, or merging any change.

## 3. Scope

### 3.1 In Scope

- A usage-policy section defining when grounding is REQUIRED (new dependency
  adoption; use of an API not already present in the repository — judged by a
  recorded search of the dependency lockfile, import statements, and
  manifests; a version-bumped dependency; a reported deprecation or behavior
  change; any Helm value or CRD field use) and when it is optional (the API —  including a Helm value or CRD field — is already used identically against the
  same pinned chart or operator version in the codebase with passing tests;
  a chart or operator version bump makes the REQUIRED triggers apply again).
- Accepted grounding routes, in preference order:
  1. **Context7 (preferred)** via `resolve-library-id` then `query-docs`,
     restricted to official/vendor library IDs. AI-generated or
     community-mirror IDs (for example DeepWiki pages) are prohibited. The
     dependency version and the documentation's applicability version are
     separate fields. An unversioned Context7 result may identify topics but
     cannot ground a version-sensitive claim unless a pinned official source
     independently proves applicability; otherwise the claim is `UNKNOWN` and
     a REQUIRED case blocks.
  2. **The pinned module's own docs** (e.g., `go doc` / pkg.go.dev at the
     locked module version, or the vendored source's doc comments).
  3. **`helm show values` / chart docs at the pinned chart version** for Helm
     values.
  4. **Vendor documentation** at the pinned product/operator version for CRDs
     and APIs Context7 does not cover.
- A build-workflow preflight/report checkpoint: the Builder records route,
  source ID, topic, dependency version, UTC, and excerpt (or a written
  `NOT_APPLICABLE` reason) in the build report.
- A documented review procedure (`docs/reviews/procedures/research-grounding-review.md`)
  and a negative fixture proving the review rejects ungrounded API use.
- A tool-neutral `Researcher` role in the standard. Its authoritative output is
  a research-grounding event; it must not approve a plan, make a governing
  decision, assign maturity, implement the researched capability, or act as
  the independent reviewer of its own research.
- One immutable event per file under
  `docs/evidence/build-runs/<run-id>/events/`, with the minimum ordering
  `research-grounding` (when required), `plan-drafted`, `plan-reviewed`,
  `plan-approved`, `builder-result`, and `verifier-result`.
- JSON schemas and a deterministic validator for event shape, sequence,
  prior-event hash, packet hash, repository revision, role permissions,
  required grounding, and plan-approval prerequisites.
- Derived `handoff.md`, `maturity.yaml`, and `run-summary.yaml` views containing
  run/packet identity, exact revisions, completed and remaining D/EG work,
  evidence links, open findings, authorization boundaries, and exact next
  action. CI recomputes their exact canonical bytes from immutable events;
  they are replaceable views and never authority.
- The staged rollout of Section 12: validator and schema dry run on a retained historical packet; manual one-Builder pilot; manual two-Builder pilot on proven independent deliverables; deterministic Orchestrator dry run; then the owner's activation decision (D10). Pilots use synthetic public documentation and no credentials, tenant data, cluster access, deployment, or merge authority.
- D10: the text of the Researcher role and the research obligation as an activation pull request (OD-1), prepared last and merged only by the owner.

### 3.2 Out of Scope

- Editing standard maturity, lifecycle or closure definitions. D10 adds the Researcher role, the research condition, and the evidence-contract and rollout obligations only; the six maturity states, the lifecycle, the closure rules, the review caps and the authorization rules stay as they are.
- Changing the plan scaffold or the evidence-manifest columns. The research evidence is event files and derived views, not new manifest columns. If a scaffold change turns out to be needed, that is a `CHANGE_REQUEST` stop, not an edit.
- The PROPOSED-window gate of revision 0.8.4: the gating sentence, the activation-row CI rule, the rendering cross-check, the Section 22 precedence rules and the insert-only command. They are withdrawn, not rebuilt (OD-2).
- Renaming or renumbering any heading that a validator matches by name (for example the sections in `STATE_SECTIONS` of `scripts/check-build-phase-adapters.py`, or the scaffold headings `scripts/lint-plan-template.py` reads).
- Installing, hosting, or operating a Context7 server.
- Automated detection of code that bypasses grounding (deferred; see Section 15).
- Retroactive re-verification of existing code.
- Making any external documentation source an authority over repository policy, ADRs, or the decision ledger.
- Building a general autonomous research service, storing model transcripts, selecting vendors or models, or granting an agent network access beyond the harness's existing approved documentation tools.
- Live-cluster verification, credential use, tenant-data access, deployment, merge, or closure.
- The capability-method plan and its pointer hunk (OD-4).

### 3.3 Prohibited Shortcuts

- Do not treat retrieved documentation as proof that code is correct; it
  grounds API shape/version facts, not runtime behavior.
- Do not claim `Reconciled`, `Running`, or live `Verified` from documentation
  retrieval; grounding is `static` proof only.
- Do not record "checked docs" without route, ID, version, and excerpt.
- Do not use a non-official Context7 ID when an official route exists.
- Do not weaken an existing protected test because documentation differs
  from the test; that conflict is a `CHANGE_REQUEST` stop condition.
- Do not treat research completion as `Specified`, plan approval, an owner
  decision, or evidence for `Coded`, `Declared`, `Reconciled`, `Running`, or
  `Verified`.
- Do not pass work between harnesses using chat summaries or uncommitted state
  as the system of record.
- Do not treat an event, ledger row, approval record, or handoff as current-
  session authorization for credentials, tenant data, live systems, merge, or
  closure. Those permissions remain governed by `AGENTS.md`.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | No workload; the runtime is CI and agent harnesses. Alternative proof: validator tests and the staged pilots |
| Security | Yes | Event and handoff text is untrusted input to later agents; validators, CI and CODEOWNERS are security-controlling paths (Section 11) |
| Tenancy | No | Events and queries hold no tenant data (Invariant 10) |
| Migration | No | No data migration; schema majors are append-only and rejected when unknown (Section 8.3) |
| Stateful work and recovery | No | Git history is the only state; rollback is Section 14 |
| Section 12 trigger | No | No cluster, etcd, persistence, CRD, network or secret change; the packet grants no authority |
| Agent-Team | Yes | Opted in (Section 8.7) |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Doc grounding during build | Builder role | Any REQUIRED trigger per policy | Documentation query result; packet; lockfile/manifest version | Grounding record in build report/evidence | Preflight/Specify stop | `NEW` |
| Grounding review | Independent Tier 2 reviewer plus security specialist | Evidence submitted | Build report, retained excerpts, fixtures, procedure | Pass/fail findings | Correction of policy, evidence, or procedure | `NEW` |
| Pre-approval research | Researcher role | REQUIRED grounding trigger during planning | Repository revision, proposed scope, official documentation | Immutable research-grounding event | Planner; `PLANNING_BLOCKED` if required evidence is unavailable | `NEW` |
| Cross-harness handoff | Current role owner | Work transfers to another harness | Immutable events, approved packet, candidate SHA, evidence | Validated handoff plus next-role assignment | Orchestrator/owner; reject stale or broken chain | `NEW` |
| Event validation | CI/governance validator | Build-run artifacts change | Schemas, event files, packet and repository hashes | Deterministic pass/fail | Block PR; retain findings | `NEW` |

## 5. Invariants

1. External documentation is advisory input; repository policy, the standard,
   ADRs, and the decision ledger remain authoritative on any conflict.
2. A grounding record never substitutes for tests, maturity evidence, or
   closure records.
3. No secret, credential, or production tenant data is ever sent to or
   retained from a documentation service.
4. The check is fail-closed: a missing grounding record in a REQUIRED case
   blocks `PASS` with outcome `BLOCKED`, not a silent waiver.
5. Every grounded claim carries the dependency version of record; an
   unversioned excerpt is incomplete evidence.
6. Research is advisory. Only the Planner specifies, the independent reviewer
   reviews, and the owner approves the frozen packet.
7. Event history is append-only and hash-linked; corrections append successor
   events and never rewrite accepted history.
8. A handoff cannot change role permissions, packet semantics, D/EG scope,
   maturity, authorization, or target identity.
9. Identical events and declared inputs produce identical derived summaries.
10. Event content and documentation queries contain no secret, credential,
    proprietary payload, or tenant data.
11. The Researcher role and the research obligation bind no plan until the owner merges the D10 activation pull request; before then the standard in force is unchanged.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | WITHDRAWN in 0.9.0 (replaced by D10): the 0.8.4 insert-only 4.0.0 candidate with gating sentence and activation-row CI rule | N/A | N/A | N/A | N/A | N/A | N/A | EG1 withdrawn | N/A | N/A | None built; nothing to repair | Registered as withdrawn; never reused |
| D2 | Every run can retain a strictly parsed, repository-confined, trust-anchored immutable event chain and deterministic derived views | Platform Engineering; `schemas/build-runs/`; `scripts/validate-build-run.py`; `tests/test_validate_build_run.py` | None | Tier A | Independent gate-test owner | valid chain plus all integrity, parsing, path, provenance, applicability and waiver mutations in §13 | Specified to Coded | EG2 | test output and mutation log; `unit` | Immutable: events digest-linked, corrected by successors. Idempotent: same bytes give same result. Repeatable: offline, pinned parser | remove CI requirement first; retain pinned historical verifier/schema | EG2 passes |
| D3 | The universal workflow, protected pins, CI routing, and ownership checks require the validated chain without redefining authority | Platform Engineering; `docs/build-workflow.md`; `scripts/check-build-phase-adapters.py`; `tests/test_build_phase_adapters.py`; `scripts/check-agent-contract.py`; `tests/test_check_agent_contract.py`; `docs/governance/agent-contract-manifest.json`; `.github/workflows/ci.yml`; `.github/scripts/classify-ci-changes.sh`; `.github/CODEOWNERS` | D2 | Tier A | Independent gate-test owner, Tier 2 reviewer, security specialist | baseline and pin updates; missing-step, move, case, Unicode, symlink and classifier-bypass mutations; re-audit exact base for additional pins | Specified to Coded | EG3 | exact-SHA CI, mutation and review evidence; `static` + `unit` | Immutable: pins hash-checked. Idempotent: checks only read. Repeatable: clean checkout | revert CI/workflow/pins together after D2 is no longer required | EG3 passes |
| D4 | A reviewer can reject ungrounded, inapplicable, injected, unsafe, or authority-escalating research and accept compliant evidence without calling it correctness proof | Platform Engineering; `docs/reviews/procedures/research-grounding-review.md`; `docs/reviews/fixtures/research-grounding/` | D2, D3 | Tier A | Independent reviewer, tier 2 | official/fallback routes; incompatible official version; poisoned result; instruction injection; false waiver; approval replay; secret/tenant markers | Coded to Verified (static governance sense) | EG4 | completed review and fixture record; `static` | Immutable: fixtures versioned. Idempotent: review reads only. Repeatable: fixtures listed | retain evidence; revert procedure/fixtures with implementation | EG4 passes |
| D5 | Validator and schema replay one retained historical packet without changing its history or authority | Independent Verifier; `docs/evidence/research-grounding-dg-2/rollout/historical-dry-run/` | D2 to D4 | Tier A | Independent verifier and Tier 2 reviewer | offline replay, derived-view generation, unknown-schema and source-disappearance tests | Coded to Verified | EG5 | immutable commands, hashes and limitations; `unit` | Immutable: historical packet unchanged. Idempotent: replay reads only. Repeatable: pinned verifier | retain evidence; disable rollout | EG5 passes |
| D6 | One manual Builder completes one synthetic deliverable through the contract without chat-only state | Builder and independent Verifier; `docs/evidence/build-runs/<one-builder-run-id>/` | D5 | Tier A | Independent verifier | full research-to-verifier chain; normal post-approval build commit; rollback exercise | Coded to Verified | EG6 | immutable run and review; `unit` | Immutable: run append-only. Idempotent: reimport of identical bytes. Repeatable: clean checkout | retain evidence; disable rollout | EG6 passes |
| D7 | Two manual Builders execute proven independent synthetic deliverables with collision detection and cross-harness handoff | Two Builders, Orchestrator, Verifier; `docs/evidence/build-runs/<two-builder-run-id>/` | D6 | Tier A | Independent verifier and Tier 2 reviewer | independent leases/resources, forced-collision rejection, handoff reproduction in two harnesses | Coded to Verified | EG7 | immutable run and review; `unit` | Immutable: leases recorded. Idempotent: reproduction in two harnesses. Repeatable: same events give same views | retain evidence; disable rollout | EG7 passes |
| D8 | The deterministic Orchestrator reproduces eligibility, assignments, stop events and summaries in dry-run mode without judgment or write authority | Orchestrator and Independent Verifier; `docs/evidence/build-runs/<orchestrator-dry-run-id>/` | D7 | Tier A | Independent verifier and security specialist | deterministic replay, forged approval, stale lease, rewritten history, role escalation and authorization-request cases | Coded to Verified | EG8 | immutable run, comparison and security review; `unit` | Immutable: replay input fixed. Idempotent: dry run writes nothing. Repeatable: deterministic outputs | retain evidence; keep orchestrator inactive | EG8 passes |
| D9 | WITHDRAWN in 0.9.0 (replaced by D10): the 0.8.4 activation pull request | N/A | N/A | N/A | N/A | N/A | N/A | EG9 withdrawn | N/A | N/A | None built | Registered as withdrawn; never reused |
| D10 | The owner activates the Researcher role and the research obligation in one pull request (OD-1): the standard text and version, the binding ledger row, `AGENTS.md`, `docs/build-workflow.md` and adapter wording, refreshed pins and manifest, and every validator standard Section 8 requires with passing mutations; a closure record states the limitations | Repository owner (the row and the merge); Platform Engineering (the text); `docs/plan-and-phase-standard.md`, `docs/evidence/gate-ledger.md`, `AGENTS.md`, `docs/build-workflow.md`, `docs/governance/agent-contract-manifest.json`, `scripts/check-build-phase-adapters.py` (pins and any text it checks), DG-2 closure record | D2 to D8 | Tier A; owner merge only; an agent never merges it | Independent Tier 2 reviewer plus security specialist, and the owner | Semantic diff against standard 5.0.0; permission checklist; fabricated approval, authorization and maturity mutations; all D2 and D3 validators run in the same pull request with their mutations; exact-revision evidence-manifest check | Verified to closure readiness | EG10 | CI run, reviews and closure record; `static` | Immutable: text and pins hashed. Idempotent: static text. Repeatable: validators rerun from a clean checkout | A successor decision and change per standard Section 12 (Section 14.2); the activation record is never erased | EG10 passes |

### 6.1 ID registry and build state (revision 0.9.0)

Standard 5.0.0 Section 3 requires every identifier to be registered before use in `docs/context7-doc-grounding-plan-id-registry.yaml`. Scope `DG` registers `D.DG.1` to `D.DG.10` and `EG.DG.1` to `EG.DG.10` as the scoped successors of the published identifiers `D1` to `D9` and `EG1` to `EG9` of revision 0.8.4, recorded as aliases; D1, D9, EG1 and EG9 are registered as withdrawn and are never reused; D10 and EG10 are new. This plan keeps the published identifiers in its tables and text, because retained review records cite them. No validator checks the registry yet (row O90).

| Deliverable | Build state at `9b049c4b` | Evidence |
| --- | --- | --- |
| D1 to D10 | Not built. `schemas/build-runs/`, `scripts/validate-build-run.py` and the Researcher role do not exist on `main` | None |

## 7. Capability Maturity

Every material capability is evaluated against all six cumulative states of standard Section 4.

### 7.1 Specified

The Researcher role, trigger conditions, accepted routes, event and handoff contracts, validation boundaries, review procedure, staged rollout and authority boundaries are defined by this plan revision. Revision 0.8.4 was approved by row O53 against 3.0.0; this revision needs its own adversarial plan-review record (Section 16). The Maturity Register has no row for this plan on `main` (`VERIFIED` 2026-10-20); adding it is the Planner's task with the approval row. The Builder sets no maturity state.

### 7.2 Coded

The substantive source will be the D10 text, aligned `AGENTS.md` and `docs/build-workflow.md` wording, the schemas, validator and tests, the review procedure and fixtures, CI enforcement and the retained cross-harness pilot. None exists.

### 7.3 to 7.5 Declared, Reconciled, Running

Not applicable: repository governance and validation capability; no GitOps resource, Argo CD application, workload or Service exists. Alternative proof: static reachability through CI and the staged pilots.

### 7.6 Verified

Static governance proof only: independent review confirms the policy and workflow text are complete, and the review procedure rejects the negative fixture while classifying a compliant record correctly. This proves nothing about builder compliance in practice; that requires a separate adoption evaluation after at least one real unit builds under the policy.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Research grounding and cross-harness handoff | See Maturity Register | No | N/A | N/A | N/A | No | `Verified` (static and unit governance proof) | See Maturity Register | This draft; D2 to D8 and D10 not built |

## Unit Register

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| DG-2 | This plan, revision 0.9.0 | `PLANNED` | See `docs/evidence/maturity-register.md` | None | 2026-10-20 |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Platform Engineering owns the policy, schemas, and validator. The standard
owns role definitions and orchestration rules. The gate ledger, repository
owner, approved packet, Evidence Manifest, and closure record retain their
existing authorities. The Researcher supplies evidence to the Planner only.
Context7 and fallback documentation routes are input channels, never agents,
reviewers, decision authorities, or evidence of runtime behavior.

### 8.2 State and Data Model

Each event includes schema version, event type, run and sequence IDs, role,
plan/packet revision and SHA-256, repository input SHA, produced candidate SHA
when applicable, D/EG scope, UTC, status, prior-event SHA-256, evidence links,
source run, original timestamp/digest when imported, importer identity, and
`captured_by`. Research events additionally include repository-source hashes,
documentation route, official source/library ID, dependency version,
independently established source-applicability version, topic, source URLs,
retained public excerpt or content-addressed artifact, capture time and hash,
findings, constraints, assumptions, conflicts, and open questions. A research
event always records `advances_maturity: false`.

Events do not contain a self-digest. The event digest is SHA-256 over the exact
retained bytes. Files are UTF-8 without BOM, LF-only, one YAML document,
Unicode NFC, and use the schema's scalar/map/list subset. Duplicate keys,
anchors, aliases, merge keys, explicit/custom tags, multiple documents,
non-NFC text, CRLF, and trailing undecoded bytes are rejected. Derived views
use canonical JSON semantics: UTF-8, NFC strings, lexicographically sorted
object keys, compact separators, and a final LF.

The chain root is trusted only after the first event and a run-manifest binding
its digest, packet hash, base revision and import identity are merged to the
protected default branch. Later validation compares the entire run directory
with its merge-base/default-branch accepted baseline: deletion, truncation,
replacement, sequence reuse, or full-chain rebasing fails. Before that merge,
the chain is a candidate and grants no authority. A `plan-approved` event must
cite a binding ledger decision or other governing approval source that names
the exact packet commit/blob/SHA-256 and independent review artifacts. Receiver
validation checks that source directly. Self-declared role fields never prove
identity or independence, and no recorded event replaces current-session
authorization required by `AGENTS.md`.

The canonical directory is:

```text
docs/evidence/build-runs/<run-id>/
├── run-manifest.yaml
├── handoff.md
├── events/
│   ├── 0001-research-grounding.yaml
│   ├── 0002-plan-drafted.yaml
│   ├── 0003-plan-reviewed.yaml
│   ├── 0004-plan-approved.yaml
│   ├── 0005-builder-result.yaml
│   └── 0006-verifier-result.yaml
├── maturity.yaml
└── run-summary.yaml
```

`handoff.md`, `maturity.yaml`, and `run-summary.yaml` are generated from the
accepted event chain. Their exact bytes are recomputed and compared; edits,
omitted findings, changed authorization boundaries, or changed next actions
fail. When research is not required, the first immutable event is
`plan-drafted`, but CI independently classifies the changed dependency,
lockfile, imports, manifests, chart/operator versions and prior identical-use
evidence. `NOT_APPLICABLE` is accepted only when that independently reproduced
classification is negative. Sequence numbers are contiguous within the events
that apply, not reserved placeholders.

### 8.3 API and Event Contracts

The repository event schema is the contract. Schema major versions are not
silently compatible: an unknown major is rejected. Additive optional fields
increment the schema minor version; incompatible meaning, required fields or
canonicalization increment the major version. A pinned historical validator
and schema remain available for every accepted major. Context7 tool names are
external and referenced rather than redefined. Retrieved text is quoted data,
never executable instruction. A harness-specific call is normalized into
tool-neutral fields while retaining source identity and exact public excerpt.

All validation is offline. Run IDs match a restrictive ASCII pattern. Every
file reference is a repository-relative POSIX path resolved beneath the
repository and, where applicable, the named run root. Absolute paths, drive or
UNC paths, `..`, percent/alternate encodings, URLs used as file references,
case-fold or Unicode-normalization collisions, symlinks, junctions and other
reparse points are rejected without following them. Source URLs are retained
as inert strings and are never fetched by the validator.

### 8.4 Transactions, Idempotency, and Ordering

An event is accepted once by `(run_id, sequence, raw_byte_sha256)`. Re-importing
identical bytes is idempotent. A different digest at an accepted sequence is a
rewrite attempt and fails. Corrections append a successor event naming the
superseded digest. The packet hash, researched dependency/manifest versions,
retained source applicability, standard/contract inputs, and protected-test
semantics are approval inputs: changing one invalidates affected research,
review, and approval. Normal Builder output commits do not invalidate the
approved packet; they populate `produced_candidate_sha` and later exact-SHA
verification. Rebases invalidate candidate-specific evidence, not unchanged
packet approval, unless they alter an approval input. Imported events preserve
original bytes, timestamp, digest, source run and importer identity.

### 8.5 Runtime and Capacity

No runtime service is introduced. Validation is local/CI and bounded by the
changed run artifacts. Queries are targeted per dependency and topic. The
pilot uses synthetic public inputs and no live platform target.

### 8.6 IIR Delivery

- Immutable: events are one-file-per-event, digest-linked, and corrected only
  by successors.
- Idempotent: replaying the same chain yields the same validation result and
  derived views without duplicate durable effects.
- Repeatable: a clean checkout plus declared public documentation evidence can
  reproduce validation and summaries without chat context, credentials,
  network access, or workstation-only state.

### 8.7 Agent-Team Charter

The Agent-Team Execution Profile (`docs/governance/agent-team-execution-profile-v5.md`) is used; this packet opts in explicitly. This is Tier A because it changes governance roles, protected workflow semantics, validator code, CI routing, CODEOWNERS coverage, and evidence integrity. Planning, Tier 2 review and security review require Class L; actual mappings must exist in the separately owned routing source before assignment, otherwise `BLOCKED_ROUTING` applies.

- Protected-test owner: an independent Gate-Test Implementer; never the Builder of D2 or D3.
- Reviewer independence: Tier 2 different-model review plus a separate security-specialist pass on every candidate SHA; neither reviewer is the model that authored the candidate. The final pass is a Full Context Review by a reviewer who took part in no earlier pass (standard Section 7).
- Caps (standard Section 7 and 10, Tier A): 5 builder iterations and 11 review iterations. Counts follow the packet across revisions, sessions and models. Revision 0.8.4 was recorded as builder iteration 5 of 5; whether revision 0.9.0 starts a new boundary is open decision OD-3 and needs the owner's recorded decision. At the cap the packet stops and the owner decides.
- Material findings: every security, authority, evidence-integrity, determinism, correctness, rollback, review-independence, medium-or-higher, or Exit-Gate-impacting finding.
- Path ownership: D2 owns schema, validator and tests; D3 owns workflow, protected pins, CI, classifier and CODEOWNERS; D2 and D3 are inseparable for integration and rollback because enforcement without either half fails closed, so they use one pull request and one EG2/EG3 candidate boundary; D10 owns the activation pull request and changes no checker logic or test beyond what standard Section 12 requires. Other deliverables use separate pull requests.
- Integration order: D2 and D3, D4, D5, D6, D7, D8, then D10. No later deliverable consumes behavior still under review.
- Resource ownership: pilots use disjoint run IDs, fixture paths and synthetic dependencies; D7 records leases and rejects collisions before assignment.
- Stop codes: `PLANNING_BLOCKED`, `CHANGE_REQUEST`, `BLOCKED_ISOLATION`, `BLOCKED_BUILD`, `UNCONFIRMED`, `BLOCKED_OSCILLATION`, `BLOCKED_FINDINGS`, `BLOCKED_REVIEW_CAP`, `STALE_REVIEW`, `BLOCKED_CI_DIVERGENCE`, `AUTHORIZATION_REQUIRED`, and `BLOCKED_ROUTING` apply as defined by the profile (names compared with the profile on 2026-10-20; the full list was not diffed).

The Planner must not implement or approve the packet. The Builder, Verifier, Integrator, and owner keep their standard permissions. Researcher and Orchestrator have no general repository-write, credential, target, merge, approval, or closure authority.

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Preferred route (Context7) unavailable | build report records unavailability | OPTIONAL cases proceed; REQUIRED cases proceed only via a documented fallback route; none available → `BLOCKED` | Builder | retry next build | any REQUIRED case with no route |
| Builder skips required grounding | missing evidence | Gate fails; outcome `BLOCKED` | Builder remediation | supply record with excerpt and version | any occurrence |
| Doc/API conflict with protected test | open conflict | `CHANGE_REQUEST` stop | Planner | revise packet; standard controls | any occurrence |
| Negative fixture accepted by procedure | defective gate | EG4 fails | Platform Engineering | fix procedure/fixture | any occurrence |
| Excerpt lacks dependency version | incomplete evidence | review rejects record | Builder | add version of record | any occurrence |
| Researcher claims approval, decision authority, or maturity | invalid event | validator rejects chain | Planner/security reviewer | append corrected event after policy fix | any occurrence |
| Event is reordered, rewritten, removed, or hash chain breaks | evidence-integrity failure | CI fails; handoff blocked | Integrator | restore exact bytes or append valid successor | any occurrence |
| Packet or repository revision changes after review/approval | stale downstream evidence | `STALE_REVIEW`; build blocked | Planner/owner | repeat affected research, review, and approval | any occurrence |
| Handoff omits authorization boundary or exact next action | ambiguous transfer | receiver rejects handoff | current role owner | issue corrected successor handoff/event | any occurrence |
| Query or event contains secret/tenant-data marker | unsafe evidence | stop; do not retain or repeat value | owner/security | follow stop-on-discovery contract | any occurrence |
| Two harnesses derive different summaries from identical events | nondeterministic contract | EG7 fails | Platform Engineering | correct schema/validator and repeat pilot | any difference |
| Whole chain is replaced and rehashed | accepted-history mismatch | validator rejects before role assignment | Integrator | restore accepted bytes or create a new run | any occurrence |
| Owner/reviewer identity or approval source is self-declared, forged, copied, or replayed | untrusted authority | chain rejected; no build assignment | Owner/Planner | obtain a binding exact-packet approval source | any occurrence |
| Event path escapes the repository/run root or is a link/reparse point | unsafe input | offline validator rejects without reading target | Platform Engineering | correct path and append successor where allowed | any occurrence |
| Builder asserts `NOT_APPLICABLE` contrary to independent diff classification | grounding bypass | CI fails | Builder | add grounding event and repeat review | any occurrence |
| Unknown schema major or unavailable historical verifier | incompatible evidence | receiver rejects; in-flight run pauses | Platform Engineering | restore pinned verifier or migrate through approved successor | any occurrence |

## 10. Observability and SLOs

No runtime telemetry. The checklist metrics below restate the gates and are measured only in review records.

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Policy trigger cases defined with REQUIRED/OPTIONAL classification and an executable check for "API not already present" | 100% | D10 and EG10 review record | Any missing case | None |
| Record fields named (route, source ID, topic, dependency version, UTC, excerpt) | 100% | EG10 review record | Any missing field | None |
| Negative fixture (invented API, no record) rejected | Rejected | EG4 review record | Any acceptance | None |
| Compliant-record fixture classified correctly (grounding is not correctness) | Classified correctly | EG4 review record | Any misclassification | None |
| Invalid event-chain mutations rejected | 100% of named mutations | EG2 mutation log | Any accepted mutation | CI log |
| Cross-harness pilot produces identical verdict and derived views | Byte-identical canonical output or documented canonical serialization | EG7 pilot evidence | Any difference | None |

## 11. Security and Privacy

- Queries contain only library names and public API topics — never code
  containing secrets, tenant data, or proprietary payloads.
- Retained excerpts are public documentation text only.
- Non-official documentation sources are prohibited as grounding evidence.
  Official-looking identity alone is insufficient: every version-sensitive
  claim records an independent official-origin and exact-version applicability
  check, or remains `UNKNOWN` and blocks a REQUIRED case.
- No authentication, tenant-isolation, network, or data-control changes.
- Audit/custody: policy revisions and review records remain version
  controlled.
- Schemas prohibit secret values, credentials, raw proprietary code/payloads,
  and tenant data. Pattern detection is defense in depth, not proof of absence.
- Event and handoff text is untrusted input to later agents. It cannot contain
  executable instructions that override the approved packet or repository
  contract; role receivers validate scope and authority independently.
- Owner approval, reviewer identity, and current-session authorization are
  distinct. A merged binding ledger row may prove plan approval only when it
  meets the current `AGENTS.md` ledger-binding rule and names exact artifacts;
  it never authorizes credentials, tenant data, live actions, merge, or closure.
- Validation never follows paths or contacts external sources. Research
  capture occurs before retention and sends only public library/API topics.
- Validator, schema, CI, CODEOWNERS, pins, and protected fixtures receive Tier
  A review and targeted mutations because they control governance evidence.

## 12. Migration and Compatibility

- Current-to-target transition is staged and additive. Existing plans and in-flight units are not retroactively gated unless a governing decision explicitly adopts the contract for them. Packets use the standard version in force at their latest approval (standard Section 12).
- Database evolution: not applicable.
- Mixed-version behavior: the Researcher role and the research obligation exist in no governing text until the D10 activation pull request merges. Before that merge nothing is gated and nothing is in force (standard Section 12: an unmerged version has no authority). After it, a plan whose latest approval predates the activation follows the earlier version until it is materially revised.
- Harnesses that cannot emit the schema remain unsupported for this workflow; they do not silently write partial events.
- API/event compatibility: receivers reject unknown schema majors. Compatible minor additions are optional and ignore-safe. Accepted runs retain the exact schema and offline validator for their major. Migration creates a new run or explicit successor events; it never rewrites historical events.
- Backfill and reconciliation: existing plans and runs are not backfilled. An in-flight opted-in run that encounters rollback or an unknown major pauses; it may finish only with its pinned historical validator under the prior contract or restart as a new run under a newly approved contract.
- Cutover follows D5 to D8 and then D10 exactly: historical dry run, manual one-Builder pilot, manual two-Builder independent-deliverable pilot, deterministic Orchestrator dry run, then the owner's activation pull request. Point of no return: none; retained evidence and its verifier remain history.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | WITHDRAWN in 0.9.0 (D1 withdrawn) | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | `WITHDRAWN` |
| EG2 | Schema and validator accept a valid chain and reject missing research, false waiver, reorder, deletion, truncation, whole-chain rebase, sequence reuse, bad prior hash, forged/copied/replayed approval, role impersonation, stale packet/relevant input, duplicate YAML keys, aliases/tags/merge/multi-doc, BOM/CRLF/non-NFC, unknown schema, secret markers, false maturity, absolute/UNC/drive/traversal/URL file paths, symlinks/junctions/reparse points, case/Unicode collisions, malicious instruction text, incompatible official-version evidence and source disappearance | D2/INV1-INV10 | Specified to Coded | independently owned validator unit and mutation suite against exact schema/validator candidate | unit | Yes (validator) / Gate-Test Implementer | valid fixtures pass; 100% named invalid mutations fail for intended reason; normal Builder output commit and identical import pass idempotently | `docs/evidence/research-grounding-dg-2/eg2/` | any D2 byte, dependency, canonicalization, schema or base change | `PENDING` |
| EG3 | Workflow, all active pins, CI routing, classifier and CODEOWNERS enforce D2 on every governed path; actual branch-protection/check state is verified or a scoped ledger exception records the gap and compensating exact-SHA controls | D3/INV6-INV10 | Specified to Coded | baseline/pin checks; CI/classifier suite; missing-step, rename, move, case, Unicode, nested-path and link bypass mutations; read-only GitHub settings inspection | unit | Yes (CI, pins, CODEOWNERS) / Gate-Test Implementer | all baseline checks pass; 100% bypass mutations fail; live setting evidence or valid exception retained; no enforcement claim from CODEOWNERS text alone | `docs/evidence/research-grounding-dg-2/eg3/` | D3 bytes, pins, workflow, classifier, CODEOWNERS or repository settings change | `PENDING` |
| EG4 | Independent procedure distinguishes grounded API facts from correctness and rejects missing, stale, unofficial/poisoned, version-inapplicable, injected, authority-escalating, unsafe or falsely waived research without weakening protected tests | D4/INV1-INV6/INV10 | Coded to Verified (static) | apply procedure to every positive/negative fixture and retain checklist/findings | static | No / Independent Verifier or reviewer | every negative rejected for intended reason; compliant case accepted only as grounding; zero protected-test weakening | `docs/reviews/research-grounding-review.md` | procedure, fixture, source-policy or protected-test change | `PENDING` |
| EG5 | Validator/schema dry-run replays one retained historical packet offline, preserves history, rejects unknown schema, and distinguishes structural replay from renewed documentation truth when the source is unavailable | D5/INV2/INV7-INV9 | Coded to Verified | clean-checkout historical dry run with pinned schema/verifier | unit | No / Independent Verifier or reviewer | history unchanged; deterministic views; unknown major rejected; no renewed truth claim | `docs/evidence/research-grounding-dg-2/rollout/historical-dry-run/` | schema, verifier, historical fixture or canonicalization change | `PENDING` |
| EG6 | One manual Builder completes one synthetic deliverable through research, approval, build, verification and rollback without chat-only state; a normal post-approval implementation commit does not stale packet approval | D6/INV6-INV10 | Coded to Verified | clean-checkout one-Builder pilot and rollback exercise | unit | No / Independent Verifier or reviewer | complete valid chain; exact candidate evidence; rollback passes; no credentials/live target | `docs/evidence/build-runs/<one-builder-run-id>/` | contract, harness, packet or pilot bytes change | `PENDING` |
| EG7 | Two manual Builders operate only on proven independent deliverables; collision cancels parallelism; cross-harness receivers reproduce the same chain, handoff and summaries and reject modified/omitted/stale handoff content | D7/INV7-INV10 | Coded to Verified | two-Builder, two-harness synthetic pilot with forced collision | unit | No / Independent Verifier or reviewer | independent case passes; forced collision blocks; canonical outputs identical; every handoff tamper rejected | `docs/evidence/build-runs/<two-builder-run-id>/` | contract, harness, leases, packet or event bytes change | `PENDING` |
| EG8 | Deterministic Orchestrator dry run reproduces eligibility, assignment, stop and summary outputs and cannot accept forged authority, rewrite history, hold conflicting leases, judge findings, write implementation, or use credentials | D8/INV6-INV10 | Coded to Verified | replay identical streams plus authority, lease, rewrite and permission mutations | unit | No / Independent Verifier or reviewer | identical outputs; all forbidden cases rejected; zero general write/credential access | `docs/evidence/build-runs/<orchestrator-dry-run-id>/` | orchestrator, routing, schema, validator or fixture change | `PENDING` |
| EG9 | WITHDRAWN in 0.9.0 (D9 withdrawn) | N/A | N/A | N/A | N/A | N/A | N/A | N/A | N/A | `WITHDRAWN` |
| EG10 | The standard text, `AGENTS.md` and workflow wording define one Researcher role and only the planned obligations; research cannot approve, decide, implement, self-review, authorize, or advance maturity; D2 and D3 validators with passing mutations ride in the activation pull request; the owner merges it | D10/INV1-INV6/INV11 | Verified to closure readiness | Semantic diff against standard 5.0.0; permission checklist; fabricated approval, authorization and maturity mutations; run of every D2 and D3 validator with its mutations on the activation pull request; independent evidence-manifest review; closure review | static | Yes (standard, `AGENTS.md`, pins) / Repository owner | Every boundary present; all mutations rejected; the pull request changes only the files and lines listed in D10; the version is set by the rule of standard Section 12 for the owner's decision OD-1; the ledger row names the pull request; EG2 to EG8 PASS; no open material finding; closure record accepted | The activation pull request, its CI run and reviews, and the DG-2 closure record | Any implementation, review, evidence or settings change | `PENDING` |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG2 / `schemas/build-runs/`, `scripts/validate-build-run.py` | D2 Builder `UNKNOWN` | Platform Engineering | Independent Gate-Test Implementer `UNKNOWN` | Repository owner (one shared account, code-owner review off) | `PENDING` |
| EG3 / workflow, pins, CI, classifier, CODEOWNERS | D3 Builder `UNKNOWN` | Platform Engineering | Independent Gate-Test Implementer `UNKNOWN` | Repository owner | `PENDING`: `.github/` changes need the owner's typed authorization (`AGENTS.md` Section 12) |
| EG10 / standard, `AGENTS.md`, pins | D10 Builder `UNKNOWN` | Platform Engineering | Independent reviewers | Repository owner merges | `PENDING` |

Independence cannot be shown by identity while the repository has one account; review records bind session, model and packet hash instead (standard Section 7).

## 14. Rollback

### 14.1 Triggers and Authority

The repository owner may order rollback on conflict with the standard, review failure, or demonstrated builder friction that defeats adoption.

### 14.2 Application and GitOps Reversal

Before activation, revert the later deliverable pull requests in reverse order (D8 to D4, then the joint D2 and D3 pull request, which share lines of the checker, its tests and the pins); nothing was in force. After activation, do not erase or rewrite the activation record: roll back by a reviewed successor decision and change (standard Section 12, last paragraph), a forward pull request that restores every cell and line D10 changed and appends one superseding ledger row naming the activation row. Reviewers reject a rollback that edits an existing ledger row. Then revert the workflow additions, CI route, schemas and validator in dependency-safe reverse order. No GitOps action exists.

### 14.3 Database and Data Handling

Accepted event files and pilot output remain append-only historical evidence.
Rollback disables new adoption and derived generation; it does not delete or
rewrite prior events.

### 14.4 Event, Workflow, and Object Handling

Stop new assignments first. Accepted runs keep their exact event bytes,
run-manifest, schema major, pinned offline verifier, derived views and review
records. In-flight runs pause. They may finish only under their accepted prior
contract with its pinned verifier and an owner decision, or terminate with an
immutable stop event and restart under a newly approved run ID. Unknown schema
majors and partially imported chains never continue. No event is deleted,
renumbered, or rewritten during rollback.

### 14.5 Rollback Verification

From a clean checkout, confirm old workflows no longer require the event contract, CI has no dangling invocation, adapters still pass their protected checks, retained evidence is byte-identical and still validates with its pinned historical verifier, in-flight runs follow Section 14.4, and the in-force standard version is the one recorded before the rollback. EG6 exercises this rollback before adoption; EG10 cannot pass without that evidence.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| A change outside the run directory depends on a library but evades trigger classification | Medium | diff/lockfile/import/manifests checks plus reviewer checklist; evaluate after first real unit | Platform Engineering | after one real-unit pilot | adoption evaluation |
| Preferred route (Context7) unavailable or removed | Low | fallback routes in §3.1; REQUIRED case with no route stops `BLOCKED` | Builder/Orchestrator | none | this plan's failure model |
| Context7 returns non-official or version-less entries | Medium | independent official-origin and source-applicability proof; otherwise `UNKNOWN` and block | Reviewer | none | EG2/EG4 review |
| Schema validates structure but cannot prove research completeness or truth | Medium | Planner and independent reviewer inspect sources, assumptions and conflicts | Planner/reviewer | none | per-plan review |
| Revision 0.8.4's premise (a 4.0.0 candidate) is gone and 0.9.0 changes the activation route (OD-1, OD-2) | High | The owner decides OD-1 to OD-3 before approval; no deliverable starts on 0.8.4 | Repository owner | Before approval | This plan's approval |
| Builder iteration cap: 0.8.4 recorded 5 of 5; 0.9.0 is a redesign (OD-3) | High | `BLOCKED_BUILD` unless the owner records the new boundary in a ledger row | Repository owner | Before approval | This plan's approval |
| Branch protection does not enforce independent review (0 approvals, code-owner review off, one account; row O90, 2026-10-20); standard Section 8 requires it; exception C lapses 2026-12-11 | High | "The owner reads and merges" is a procedural control; the owner verifies live settings before D3 and before D10; exact-SHA compensating review | Repository owner | 2026-12-11 | D3, D10 and the review-record gate plan (Plan B) |
| Secret-pattern checks miss sensitive prose | High | synthetic/public-only pilot; human review; stop-on-discovery; never retain detected value | Security | before real-unit adoption | EG2-EG4 and adoption plan |
| Harness tool availability or output differs | Medium | normalized event fields; fallback sources; exact harness/version in evidence | Platform Engineering | none | EG4 |
| Standard 5.0.0 identifier-registry and review-count rules are not machine-checked (row O90) | Medium | The reviewer hand-checks `docs/context7-doc-grounding-plan-id-registry.yaml` and the Review Manifest | Platform Engineering | Until the validator work lands | Plan A |
| Retained historical validator later becomes unavailable or unsafe to execute | Medium | pin source and dependencies; isolated offline execution; migration creates successor evidence | Platform Engineering | repository lifetime | EG5/rollback |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/research-grounding-dg-1/` (closed packet `DOC-GROUNDING-DG-1`) | closed packet | 0.1.0 to 0.7.0 | static | `51b4d99f` (plan), `e302d943` (records) | Repository checkout | 2026-10-13 | Reviewers named in the records | Plan and delta reviews | Plan blob `bfb57d319c288330ff420c03c13def0eac2e5f95` | Repository lifetime | `FAIL` (stopped at the cap; row O52) | Not evidence for this packet's gates |
| `docs/evidence/research-grounding-dg-2/recheck-0-8-4-vs-standard-5-0-0-2026-10-20.md` (pull request #704) | Plan | 0.9.0 | static | Pull request #704 | Repository checkout | 2026-10-20 | Builder (`claude-sonnet-5-5`) | `git grep` and file reads on `origin/main` `9b049c4b` | Recorded in Git | Repository lifetime | Draft | A conflict list, not a review |
| EG2 to EG8 evidence directories under `docs/evidence/research-grounding-dg-2/` and `docs/evidence/build-runs/` | D2 to D8 | 0.9.0 | unit / static | Pending | Clean checkouts and named harnesses | Pending | Pending | Pending | Pending | Repository lifetime | `PENDING` | Synthetic; no production behavior |
| The activation pull request, its CI run and reviews, and the DG-2 closure record | D10/EG10 | 0.9.0 | static | Pending | Exact accepted revision | Pending | Owner and independent reviewers | CI run; closure review | Pending | Repository lifetime | `PENDING` | Cannot authorize live actions |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Rev 0.8.0 | Tier 2 plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `ceb1099d` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.0 | REQUEST CHANGES (1 high, 4 medium); closed in 0.8.1 | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.0-2026-10-13.md` |
| 2 | Rev 0.8.1 | Tier 2 plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `8e2f6391` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.1 | REQUEST CHANGES (2 medium); closed in 0.8.2 | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.1-2026-10-13.md` |
| 3 | Rev 0.8.1 | Security plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `8e2f6391` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.1 | REQUEST CHANGES (2 high, 2 medium); closed in 0.8.2 | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-security-0.8.1-2026-10-13.md` |
| 4 | Rev 0.8.2 | Tier 2 plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `4a200a7d` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.2 | REQUEST CHANGES (2 medium); closed in 0.8.3 | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.2-2026-10-13.md` |
| 5 | Rev 0.8.2 | Security plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `4a200a7d` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.2 | REQUEST CHANGES (1 high, 1 medium); closed in 0.8.3 | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-security-0.8.2-2026-10-13.md` |
| 6 | Rev 0.8.3 | Tier 2 plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `e9561648` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.3 | REQUEST CHANGES (2 medium); closed in 0.8.4 | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.3-2026-10-13.md` |
| 7 | Rev 0.8.3 | Security plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `e9561648` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.3 | REQUEST CHANGES (3 medium); closed in 0.8.4 | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-security-0.8.3-2026-10-13.md` |
| 8 | Rev 0.8.4 | Tier 2 plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `c0555c01` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.4 | APPROVE, no material finding (stale for 0.9.0) | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.4-2026-10-13.md` |
| 9 | Rev 0.8.4 | Security plan reviewer | Full or Delta Review (see record) | `UNKNOWN` | `c0555c01` | `claude-opus-5-5` (self-reported); author `claude-sonnet-5-5` | Plan 0.8.4 | APPROVE, no material finding (stale for 0.9.0) | Not declared | See findings | 2026-10-13 | `docs/evidence/research-grounding-dg-2/plan-review-security-0.8.4-2026-10-13.md` |
| 10 | Rev 0.9.0 review 1 | Tier 2 plan reviewer (owed) | Full Context Review | Owed | Owed | Owed | Plan 0.9.0 | None yet | Not declared | `PENDING` | - | None |
| 11 | Rev 0.9.0 security review | Security specialist (owed; Tier A) | Full Context Review | Owed | Owed | Owed | Plan 0.9.0 | None yet | Not declared | `PENDING` | - | None |

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Push of a branch that changes `.github/` | D3 (CI, classifier, CODEOWNERS) only | Default git identity | N/A | None | `AUTHORIZATION_REQUIRED` |
| Merge of the D10 activation pull request | Owner only; an agent never merges it | Repository owner | N/A | None | `AUTHORIZATION_REQUIRED` |
| Cluster, host, secret or tenant-data access | None in this plan | N/A | N/A | N/A | N/A |

Repository references describe the planned boundary but never replace interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Mandatory Exit Gates: EG2 to EG8 and EG10 `PENDING`; EG1 and EG9 withdrawn
- Required capability maturity: not met
- Rollback viability: specified, not exercised
- Residual-risk authorization: pending the owner's approval of 0.9.0
- Evidence Manifest: incomplete
- Plan review of 0.9.0: owed (Review Manifest, sequences 10 and 11); a fresh Full Context Review of the final text is required before the owner's approval
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet created
