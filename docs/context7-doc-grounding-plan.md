# Research Grounding and Cross-Harness Handoff Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `DOC-GROUNDING-PLAN` |
| Plan revision | `0.7.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47) |
| Profile | `Full` |
| Owner | Platform Engineering |
| Approver | Repository owner, pending |
| Created | 2026-10-11 |
| Last revised | 2026-10-13 |
| Target | Repository governance documentation; no runtime target |
| Governing decisions | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (`O48`) |
| Parent plan/register | None |
| Supersedes | None |

This plan adds an optional Researcher role before plan approval and a portable,
immutable event chain for handoff among Codex, Claude Code, Kilo Code, humans,
and other conforming harnesses. Research uses version-matched authoritative
documentation, with Context7 preferred, but never gains authority over the
repository, approves a plan, or advances capability maturity.

Material claim labels:

- **VERIFIED (2026-10-13 repository inspection):** Context7 configuration is
  present for Codex in `.codex/config.toml`, for Kilo Code in
  `.kilocode/mcp.json`, and for Claude Code in `.claude/settings.json`.
  Configuration presence does not prove successful use in any harness.
- **VERIFIED (2026-10-13 repository and Git inspection):** standard 3.0.0 is
  `ACTIVE` in `docs/plan-and-phase-standard.md`; O47 records activation; O48
  makes `docs/evidence/gate-ledger.md` repository-wide. The checkout and
  `origin/main` were reconciled at `cc09f9f7f9d8c8a6dd012461738712a87551a468`
  before revision 0.5.0 was written.
- **DOCUMENTED:** Context7 is preferred but not authoritative and may lack the
  exact version, Helm value, or CRD field needed. The applicable locked
  dependency and official vendor source remain the version/source boundary.

Revision history: `0.1.0` initial draft (`CONTEXT7-DOC-GROUNDING-PLAN`).
`0.2.0`: renamed phase heading for `lint-plan-integrity.py` compliance;
corrected Context7 tool name (`query-docs`); recorded the unmerged-standard
dependency; softened the enforcement claim to "requires and reviews a
grounding record"; added D3 (review procedure and negative fixture);
generalized from Context7-only to version-matched authoritative sources with
Context7 preferred; aligned review terminology with the standard's risk
tiers and Section 9 independence tiers; resolved the maturity-table
contradiction (required state `Verified`); defined an executable check for
the "API not already present" trigger; linked `.claude/CLAUDE.md` §15;
fixed a typo. `0.3.0`: re-prefixed the phase heading from `IS-1` to `DG-1`
(the `IS-` prefix collides with two existing plans; `main`'s linter accepts
any 2–6 capital letters); raised model class from `S` to `M` for D1–D3;
made every maturity transition explicit; clarified that the
already-used-identically exemption covers Helm values and CRD fields only at
the same pinned chart/operator version. `0.4.0` (2026-10-13): supersedes the
Context7-only framing with an optional tool-neutral Researcher role; adds the
immutable `research-grounding` event before plan approval, cross-harness
handoff, JSON-schema validation, hash-chain and ordering checks, adversarial
fixtures, and a staged rollout. It updates stale standard and ledger references.
`0.5.0` (2026-10-13): addresses the retained Tier 2 and security findings on
0.4.0: targets the required major standard version 4.0.0; restores every
mandatory Agent-Team rollout stage; defines approval trust anchors, strict
event bytes and hashing, offline path confinement, source-version
applicability, independent grounding-trigger classification, derived handoff,
schema compatibility, in-flight rollback, protected pins, full Loop Charter,
and historical verification; and reconciles the plan base to `cc09f9f7`.
`0.6.0` (2026-10-13): coordinates with `CAPABILITY-SPEC-METHOD-PLAN` so the
standard is edited once, as 4.0.0, per the owner's 2026-10-13 decision: the
4.0.0 candidate carries that plan's informative pointer hunk (Phase CS-3) and
waits for its Phases CS-1 and CS-2 to close; makes `AGENT-CONTRACT-PLAN`
deliverable 6 a precondition (owner decision of the same date), because
deliverable 3 here edits the files it creates; adds to deliverable 1 the pin
and manifest edits CI requires whenever the standard or `AGENTS.md` changes.
Same revision, after the coordination Tier 2 review (REQUEST CHANGES, F1-F12)
and security review (R1-R6) of `667e2da2`: deliverable 1 closes on EG1 and
the activation row moves to deliverable 9 (F1); 4.0.0 merges `PROPOSED` with
its new obligations gated on that activation row (F2); a coordination ledger
row is an owned, timed step (F3); in-flight plans that touch the standard or
`AGENTS.md` are listed (F5); version wording follows the standard's rule
(F6); deliverable 1 re-audits validators and keeps validator-matched headings
(F7); the pointer hunk is frozen, read by this plan's reviewers and
mechanically isolated (R1); manifest deltas are mapped one-to-one (R2); merge
needs recorded branch protection or a scoped exception (R3); waiving the
deliverable-6 precondition needs a ledger row (R4); exact plan revisions are
bound in the candidate record (R5). Round 2 (`c6245e83`; Tier 2 APPROVE WITH
NON-MATERIAL FINDINGS, security N1-N3 medium): a standing CI check keeps the
activation gate while no activation row exists (N1); the activation row is
defined (N2); changed 3.0.0 obligations stay stated verbatim under the gate
(N3); the declared-hunk list is recorded before the isolation diff; lint
scripts are conditional deliverable-1 paths; the protection row is owned;
rebased candidates are new SHAs; the owner quote is checked against the
owner's own message. Round 3 (`41c65069`; Tier 2 REQUEST CHANGES M1-M2,
security M1-M2 medium): §8.7 path ownership matches the widened deliverable
1 and orders its edits before deliverable 3's; deliverable 9 is two pull
requests (the activation row first, then the gate removal) with an explicit
path list; the standing check parses the ledger table and requires the
activation row at the merge base; retained 3.0.0 text sits in a labelled
annex that controls until activation; the quote check is worded as what a
reviewer can see; rollback covers the standing check. Round 4 (`0c8f2668`;
Tier 2 P1-P2 and security P1-P3 medium), builder iteration 5 of 5: one
activation-gate design replaces the patchwork. The standing check is written
once in deliverable 1 with both modes and is never edited at activation;
Annex R is hash-pinned; the activation row cites the reviewed `PROPOSED`
blob; the gate-removal pull request must equal that blob with one
enumerated transformation; gate removal is its own deliverable 10 with
EG10; the check fails closed without a merge base; the intermediate state
and a deadline are stated.
`0.7.0` (2026-10-13), ordered by the repository owner in the 2026-10-13
session ("approve revisions as recommended: items 1, 2 and 3"; that chat
order binds only once recorded as a ledger row): closes the round-5
findings. The activation gate is now a state machine derived only from the
merge base (§12): a row-adding pull request may change only the ledger (Q1);
a withdrawal row is the only rollback path, so a superseded row or a
reverted D10 has a defined state (Q2, L1); the activation row cites the
standard and `AGENTS.md` blobs it activates, and both are frozen in the
intermediate window (Q3); the Annex R hash is recorded in an owner-merged
candidate row, not in the editable check (Q4); the quote check, the D10
mutation wording, the EG10 remedy, the manifest rows and the rollback text
are corrected (L2-L5); Q5 and L6 are accepted as residuals (§15).

---

# Phase DG-1 — Research Grounding and Cross-Harness Handoff

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `DOC-GROUNDING-DG-1` |
| Plan revision | `0.7.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47) |
| Profile | `Full` |
| Owner | Platform Engineering |
| Approver | Repository owner, pending |
| Created | 2026-10-11 |
| Last revised | 2026-10-13 |
| Target | Repository governance documentation; no runtime target |
| Governing decisions | Parent document control above |
| Parent plan/register | `docs/context7-doc-grounding-plan.md` |
| Supersedes | None |

## 1. Objective

Define an optional, tool-neutral Researcher role that produces a validated,
immutable grounding event before plan approval when a plan depends on external
APIs, libraries, frameworks, charts, CRDs, CLIs, or cloud services. Define the
portable event and handoff contract that lets one approved run move safely
between Codex, Claude Code, Kilo Code, humans, and other conforming harnesses
without relying on chat history or mutable local state.

## 2. Preconditions and Dependencies

- The repository owner approves this exact plan revision after independent
  Tier 2 plan review and a security-specialist review.
- At least one documentation route is demonstrated for each harness used by a
  pilot: Context7 MCP or a documented fallback route in §3.1. Configuration
  presence is not reachability evidence; the pilot retains a public, harmless
  query result and exact harness/version provenance.
- `docs/plan-and-phase-standard.md` 3.0.0 is `ACTIVE` under O47. Adding a
  mandatory pre-approval research condition, evidence fields, and orchestration
  stage is a breaking normative change under its document-control rule.
  Implementation therefore proposes standard 4.0.0 and may not activate it
  without independent review, owner approval, merge, and an append-only ledger
  activation decision.
- The implementation base is `main` at or after `cc09f9f7`, containing the
  approved AC-1 contract text (its deliverable 7) and active validator pins.
- `AGENT-CONTRACT-PLAN` deliverable 6 is merged before deliverable 3 here is
  built: `scripts/check-agent-contract.py`, `tests/test_check_agent_contract.py`
  and `docs/governance/agent-contract-manifest.json` must exist on the base,
  because deliverable 3 edits them and deliverable 1 changes the `AGENTS.md`
  text they check (repository owner, 2026-10-13: build it first). VERIFIED
  absent on `main` at `cc09f9f7`.
- `CAPABILITY-SPEC-METHOD-PLAN` is approved at a revision whose Phase CS-3
  contributes its informative pointer hunk to this plan's 4.0.0 candidate, and
  its Phases CS-1 and CS-2 have closure records before deliverable 1 builds the
  candidate. The standard is edited once, as 4.0.0 (repository owner,
  2026-10-13).
- **Coordination row (owned step, before any build).** Both 2026-10-13
  decisions bind only once recorded in `docs/evidence/gate-ledger.md` under the
  `AGENTS.md` ledger-binding rule: a ledger-only pull request, drafted by the
  Planner and merged by the repository owner, appends one row whose "Decided
  by" cell quotes the owner's own dated message naming both decisions (clause
  (c)). It may be the same row that approves this revision and the capability
  plan's revision. It is merged before capability Phase CS-1 starts and before
  deliverable 1 here starts, and both plans cite its ID in their Document
  Control once it exists.
- The coordination row's reviewer checks that the quotation names both
  decisions and is dated, and the repository owner reads the row before
  merging it; a relayed, summarised or Planner-paraphrased quote does not
  qualify. A reviewer cannot see the owner's chat, so the owner's own reading
  of the row is the control (as in AC-1's named residual).
- Immediately before deliverable 1 starts, the builder re-runs the in-flight
  plan check below with `git grep` on current `main` and records the base SHA
  in the EG1 record.
- Deliverable 1 does not start until `AGENT-CONTRACT-PLAN` deliverable 6 is
  merged, including its CODEOWNERS and CI-classifier entries for
  `scripts/check-agent-contract.py` and its test (present in the deliverable-6
  candidate `6d77f028`, VERIFIED 2026-10-13; not yet on `main`). Waiving that needs its own ledger row; a chat message never waives
  it. The repository owner schedules the deliverable-6 build (requested
  2026-10-13).
- The 4.0.0 candidate's review record names the exact revision and blob SHA of
  this plan and of `CAPABILITY-SPEC-METHOD-PLAN`. A change to either plan after
  its approval is a new plan review and makes the candidate's reviews stale. A
  rebased candidate is a new SHA; every review of the earlier SHA is stale.
- In-flight plans that also edit the standard or `AGENTS.md` (VERIFIED by
  `git grep` of deliverable rows on `origin/main` at `cc09f9f7`, 2026-10-13):
  `docs/governance/agent-lessons-plan.md` (`APPROVED`; its deliverable 3 edits
  `AGENTS.md`) and `docs/governance/multi-agent-governance-plan.md` (`ACTIVE`;
  its deliverable 1 edits `AGENTS.md` and the standard; its own maturity table
  records that capability as Coded "Partial" with EG1 pending, DOCUMENTED at
  `cc09f9f7`). Whichever change merges first is the base; the
  later one rebases, repeats its semantic diff against the new base, re-bumps
  the pins and refreshes the contract manifest, and its reviews are repeated.
  Any later change to the
  standard, contract, workflow, pin owners, or event model requires a semantic
  drift review before building and invalidates affected plan-review evidence.
- This authorization covers planning only. It does not authorize editing the
  standard, `AGENTS.md`, validators, adapters, CI, or merging any change.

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
- The complete standard Section 21 rollout: validator/schema dry run on a
  retained historical packet; manual one-Builder pilot; manual two-Builder
  pilot on proven independent deliverables; deterministic Orchestrator dry
  run; then a separate owner decision for optional activation. Pilots use
  synthetic public documentation and no credentials, tenant data, cluster
  access, deployment, or merge authority.

### 3.2 Out of Scope

- Editing `docs/plan-and-phase-standard.md` maturity, lifecycle, or closure
  definitions. Standard 4.0.0 may add only the explicitly planned Researcher,
  pre-approval research, evidence-contract, and rollout obligations, plus the
  capability plan's informative pointer hunk, which adds no obligation and is
  gated by that plan's EG4; no other lifecycle or closure semantics are in
  scope.
- Renaming or renumbering any heading that a validator matches by name (for
  example the sections in `STATE_SECTIONS` of
  `scripts/check-build-phase-adapters.py`, or the scaffold headings
  `scripts/lint-plan-template.py` reads from the standard).
- Installing, hosting, or operating a Context7 server.
- Automated detection of code that bypasses grounding (deferred; see §15).
- Retroactive re-verification of existing code.
- Making any external documentation source an authority over repository
  policy, ADRs, or the decision ledger.
- Building a general autonomous research service, storing model transcripts,
  selecting vendors/models, or granting an agent network access beyond the
  harness's existing approved documentation tools.
- Live-cluster verification, credential use, tenant-data access, deployment,
  merge, or closure.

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

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | Standard 4.0.0 and the operating contract define one tool-neutral Researcher role, its trigger, authority boundary, and relationship to planning; the 4.0.0 candidate also carries the capability-method pointer hunk, which this deliverable integrates but does not author | governance documentation | Platform Engineering | `docs/plan-and-phase-standard.md` (every hunk except the capability-method pointer); `AGENTS.md`; `scripts/check-build-phase-adapters.py` (`STANDARD_SHA256` and `AGENTS_SHA256` pins, plus the standing activation-gate check specified in §12); `docs/evidence/gate-ledger.md` (the candidate row of §12, in a ledger-only pull request the owner merges before the deliverable-1 pull request); `docs/governance/agent-contract-manifest.json` (entries for the changed `AGENTS.md` text, including the `AGENTS.md` gating sentence as a required sentence); `tests/test_build_phase_adapters.py` (the standing activation-gate check's tests); `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py` and their tests only if 4.0.0 changes the scaffold or evidence fields they read | None; external preconditions in §2 | A | L | Independent Tier 2 reviewer plus security specialist | semantic diff; permission checklist; approval/maturity/authorization escalation mutations; gating-text mutation (removing the activation gate must be rejected); re-audit of the exact base for every validator, pin and name-matched heading; manifest-to-`AGENTS.md` one-to-one mapping; pointer-hunk isolation; every state-machine mutation of §12 | Specified to Coded | EG1 | exact-SHA reviews; `static` | before activation, a reviewed revert of the candidate (the check is inactive again below version 4); after activation, a withdrawal row (§12) first, then a reviewed restoration | EG1 passes |
| D2 | Every run can retain a strictly parsed, repository-confined, trust-anchored immutable event chain and deterministic derived views | schema + validator + tests | Platform Engineering | `schemas/build-runs/`; `scripts/validate-build-run.py`; `tests/test_validate_build_run.py` | D1 | A | L | Independent gate-test owner | valid chain plus all integrity, parsing, path, provenance, applicability and waiver mutations in §13 | Specified to Coded | EG2 | test output and mutation log; `unit` | remove CI requirement first; retain pinned historical verifier/schema | EG2 passes |
| D3 | The universal workflow, protected pins, CI routing, and ownership checks require the validated chain without redefining authority | governance + validator pins + CI | Platform Engineering | `docs/build-workflow.md`; `scripts/check-build-phase-adapters.py`; `tests/test_build_phase_adapters.py`; `scripts/check-agent-contract.py`; `tests/test_check_agent_contract.py`; `docs/governance/agent-contract-manifest.json`; `.github/workflows/ci.yml`; `.github/scripts/classify-ci-changes.sh`; `.github/CODEOWNERS` | D1, D2 | A | L | Independent gate-test owner, Tier 2 reviewer, security specialist | baseline and pin updates; missing-step, move, case, Unicode, symlink and classifier-bypass mutations; re-audit exact base for additional pins | Specified to Coded | EG3 | exact-SHA CI, mutation and review evidence; `static` + `unit` | revert CI/workflow/pins together after D2 is no longer required | EG3 passes |
| D4 | A reviewer can reject ungrounded, inapplicable, injected, unsafe, or authority-escalating research and accept compliant evidence without calling it correctness proof | procedure + fixtures | Platform Engineering | `docs/reviews/procedures/research-grounding-review.md`; `docs/reviews/fixtures/research-grounding/` | D1-D3 | A | L | Independent reviewer, tier 2 | official/fallback routes; incompatible official version; poisoned result; instruction injection; false waiver; approval replay; secret/tenant markers | Coded to Verified (static governance sense) | EG4 | completed review and fixture record; `static` | retain evidence; revert procedure/fixtures with implementation | EG4 passes |
| D5 | Validator and schema replay one retained historical packet without changing its history or authority | dry-run evidence | Independent Verifier | `docs/evidence/research-grounding-dg-1/rollout/historical-dry-run/` | D1-D4 | A | L | Independent verifier and Tier 2 reviewer | offline replay, derived-view generation, unknown-schema and source-disappearance tests | Coded to Verified | EG5 | immutable commands, hashes and limitations; `unit` | retain evidence; disable rollout | EG5 passes |
| D6 | One manual Builder completes one synthetic deliverable through the contract without chat-only state | pilot evidence | Builder and independent Verifier | `docs/evidence/build-runs/<one-builder-run-id>/` | D5 | A | L | Independent verifier | full research-to-verifier chain; normal post-approval build commit; rollback exercise | Coded to Verified | EG6 | immutable run and review; `unit` | retain evidence; disable rollout | EG6 passes |
| D7 | Two manual Builders execute proven independent synthetic deliverables with collision detection and cross-harness handoff | pilot evidence | Two Builders, Orchestrator, Verifier | `docs/evidence/build-runs/<two-builder-run-id>/` | D6 | A | L | Independent verifier and Tier 2 reviewer | independent leases/resources, forced-collision rejection, handoff reproduction in two harnesses | Coded to Verified | EG7 | immutable run and review; `unit` | retain evidence; disable rollout | EG7 passes |
| D8 | The deterministic Orchestrator reproduces eligibility, assignments, stop events and summaries in dry-run mode without judgment or write authority | dry-run evidence | Orchestrator and Independent Verifier | `docs/evidence/build-runs/<orchestrator-dry-run-id>/` | D7 | A | L | Independent verifier and security specialist | deterministic replay, forged approval, stale lease, rewritten history, role escalation and authorization-request cases | Coded to Verified | EG8 | immutable run, comparison and security review; `unit` | retain evidence; keep orchestrator inactive | EG8 passes |
| D9 | The owner's activation row, defined in §12, is the only act that brings the 4.0.0 obligations into force, and is recorded only after D1-D8 and every earlier gate pass, and cites the standard and `AGENTS.md` blob SHAs it activates, equal to the merge base's | decision record | Repository owner | `docs/evidence/gate-ledger.md` activation row (a ledger-only pull request) | D1-D8 | A | L | Independent Tier 2 reviewer plus owner | standing check validates the row; row-form mutations from EG1 re-run against the real row; exact-revision evidence-manifest and branch-protection/exception verification | Verified to closure readiness | EG9 | ledger decision; `static` | append the withdrawal row of §12 (before or after D10 merges); stop new runs; preserve verifier/history | EG9 passes |
| D10 | The merged standard and `AGENTS.md` read as activated, by exactly the enumerated gate-removal transformation, and DG-1 closes | governance documentation + closure evidence | Platform Engineering; repository owner merges | `docs/plan-and-phase-standard.md` (Status line, gating sentence, Annex R); `AGENTS.md` (gating sentence); `docs/governance/agent-contract-manifest.json` (the gating-sentence entry and refreshed hashes); `scripts/check-build-phase-adapters.py` (`STANDARD_SHA256` and `AGENTS_SHA256` values only); DG-1 closure record | D9 | A | L | Independent Tier 2 reviewer plus security specialist | standing check in transition mode; mutations: any extra changed line, an edit to the checker or its tests beyond the two pin values, the row added in the same pull request | Verified to closure readiness | EG10 | transition-mode CI run, post-merge `--strict` pass and closure record; `static` | a withdrawal row first (§12), then a reviewed restoration to the cited blobs, which returns the check to its pending state | EG10 passes |

## 7. Capability Maturity

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

The Researcher role, trigger conditions, accepted routes, event and handoff
contracts, validation boundaries, review procedure, staged rollout, and
authority boundaries are defined by this plan revision.

### 7.2 Coded

The substantive source will be standard 4.0.0, aligned `AGENTS.md` and
`docs/build-workflow.md` text, schemas, validator and tests, review procedure,
fixtures, CI enforcement, and the retained cross-harness pilot.

### 7.3 Declared

Not applicable: repository governance and validation capability; no GitOps
resource applies. Static reachability through CI replaces GitOps declaration.

### 7.4 Reconciled

Not applicable: no Argo CD application or runtime target exists.

### 7.5 Running

Not applicable: no workload, Service, or EndpointSlice exists.

### 7.6 Verified

Static governance proof only: independent review confirms the policy and
workflow text are complete, and the review procedure rejects the negative
fixture while classifying a compliant record correctly. This proves nothing
about builder compliance in practice; that requires a separate adoption
evaluation after at least one real unit builds under the policy.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Research grounding and cross-harness handoff | Yes | No | N/A | N/A | N/A | No | `Verified` (static/unit governance proof) | `Specified` | This draft; D1-D10/EG1-EG10 pending |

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

### 8.5 Runtime and Capacity Model

No runtime service is introduced. Validation is local/CI and bounded by the
changed run artifacts. Queries are targeted per dependency and topic. The
pilot uses synthetic public inputs and no live platform target.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: events are one-file-per-event, digest-linked, and corrected only
  by successors.
- Idempotent: replaying the same chain yields the same validation result and
  derived views without duplicate durable effects.
- Repeatable: a clean checkout plus declared public documentation evidence can
  reproduce validation and summaries without chat context, credentials,
  network access, or workstation-only state.

### 8.7 Agent-Team Loop Charter

The Agent-Team Execution Profile is used. This is Tier A because it changes
governance roles, protected workflow semantics, validator code, CI routing,
CODEOWNERS coverage, and evidence integrity. Planning, Tier 2 review and
security review require Class L; actual mappings must exist in the separately
owned routing source before assignment, otherwise `BLOCKED_ROUTING` applies.

- Protected-test owner: an independent Gate-Test Implementer; never the
  Builder of D2/D3.
- Reviewer independence: Tier 2 different-model review plus a separate
  security-specialist pass on every candidate SHA.
- Builder cap: five cumulative iterations. Tier 2 cap: eleven cumulative
  iterations. Counts survive packet corrections and model/session changes.
- Material findings: every security, authority, evidence-integrity,
  determinism, correctness, rollback, review-independence, medium-or-higher,
  or Exit-Gate-impacting finding.
- Path ownership: D1 owns the standard and `AGENTS.md` wording, the two pin
  values, the contract-manifest entries its wording changes, the standing
  activation-gate check in `scripts/check-build-phase-adapters.py` with its
  tests in `tests/test_build_phase_adapters.py`, and the conditional
  plan-linter edits named in its row; D3 edits the same checker and test files
  only after D1 merges, rebased on it, and must keep the standing check and its
  tests unchanged (weakening them is an EG3 mutation that must fail); D9 owns
  the activation row only; D10 owns the later gate-removal pull request, which
  changes no checker or test; the capability plan's Phase CS-3 owns the one pointer hunk inside
  the D1 candidate; D2 owns schema,
  validator and tests; D3 owns workflow, protected pins, CI, classifier and
  CODEOWNERS. D2 and D3 are declared inseparable for integration and rollback
  because enforcement without either half fails closed; they use one PR and
  one EG2/EG3 candidate boundary. Other deliverables use separate PRs.
- Integration order: `AGENT-CONTRACT-PLAN` deliverable 6 and capability
  Phases CS-1 and CS-2 first (external); then D1 proposal/review (one 4.0.0
  candidate with the pointer hunk), D2+D3, D4, D5, D6, D7, D8, D9, then D10. No later deliverable consumes behavior still under review.
- Resource ownership: pilots use disjoint run IDs, fixture paths and synthetic
  dependencies; D7 records leases and rejects collisions before assignment.
- Stop codes: `PLANNING_BLOCKED`, `CHANGE_REQUEST`, `BLOCKED_ISOLATION`,
  `BLOCKED_BUILD`, `UNCONFIRMED`, `BLOCKED_OSCILLATION`, `BLOCKED_FINDINGS`,
  `BLOCKED_REVIEW_CAP`, `STALE_REVIEW`, `BLOCKED_CI_DIVERGENCE`,
  `AUTHORIZATION_REQUIRED`, and `BLOCKED_ROUTING` apply as defined by the
  standard.

The Planner must not implement or approve the packet. The Builder, Verifier,
Integrator, and owner keep their standard permissions. Researcher and
Orchestrator have no general repository-write, credential, target, merge,
approval, or closure authority.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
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
| Two harnesses derive different summaries from identical events | nondeterministic contract | EG4 fails | Platform Engineering | correct schema/validator and repeat pilot | any difference |
| Whole chain is replaced and rehashed | accepted-history mismatch | validator rejects before role assignment | Integrator | restore accepted bytes or create a new run | any occurrence |
| Owner/reviewer identity or approval source is self-declared, forged, copied, or replayed | untrusted authority | chain rejected; no build assignment | Owner/Planner | obtain a binding exact-packet approval source | any occurrence |
| Event path escapes the repository/run root or is a link/reparse point | unsafe input | offline validator rejects without reading target | Platform Engineering | correct path and append successor where allowed | any occurrence |
| Builder asserts `NOT_APPLICABLE` contrary to independent diff classification | grounding bypass | CI fails | Builder | add grounding event and repeat review | any occurrence |
| Unknown schema major or unavailable historical verifier | incompatible evidence | receiver rejects; in-flight run pauses | Platform Engineering | restore pinned verifier or migrate through approved successor | any occurrence |

## 10. Observability and SLOs

No runtime telemetry. Checklist metrics restating the gates are measured only
in review records:

| Checklist metric | Target | Source of truth |
| --- | --- | --- |
| Policy trigger cases defined with REQUIRED/OPTIONAL classification and an executable check for "API not already present" | 100% | EG1 review record |
| Record fields named (route, source ID, topic, dependency version, UTC, excerpt) | 100% | EG1 review record |
| Negative fixture (invented API, no record) rejected | rejected | EG4 review record |
| Compliant-record fixture case classified correctly (grounding ≠ correctness) | classified correctly | EG4 review record |
| Invalid event-chain mutations rejected | 100% of named mutations | EG2 mutation log |
| Cross-harness pilot produces identical verdict and derived views | byte-identical canonical output or documented canonical serialization | EG4 pilot evidence |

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

- Current-to-target transition is staged and additive. Existing plans and
  in-flight units are not retroactively gated unless a governing decision
  explicitly adopts the contract for them.
- Database evolution: not applicable.
- Mixed-version behavior (the activation gate):
  - **Merge state.** The 4.0.0 candidate merges with Status `PROPOSED`
    (O47 precedent). Its text states that the obligations it adds (Researcher
    role, pre-approval research, event contract, rollout) apply only from the
    merge commit of the activation row (deliverable 9), and that until then
    the 3.0.0 obligations, and 3.0.0 as the Section 13.1 version for packets,
    continue. The `AGENTS.md` Researcher wording carries the same gate.
  - **Annex R.** Every 3.0.0 obligation that 4.0.0 changes or removes is
    stated verbatim in a labelled annex ("Annex R: 3.0.0 text in force until
    activation"); where the annex and the gated 4.0.0 text differ, the annex
    controls until the activation row merges. The annex repeats neither the
    six maturity-state definitions nor the scaffold (4.0.0 may not change
    those, §3.2), so the adapter checker and plan linters still pass. EG1
    lists every deleted or changed line from a mechanical comparison of the
    3.0.0 base with the candidate, each unchanged in meaning or carried into
    the annex. 3.0.0 stays recoverable from the Git ref named in the
    candidate record.
  - **Three row types** (each a gate-ledger row that satisfies the
    `AGENTS.md` ledger-binding rule: new ID appended last, no edit to earlier
    rows, a "Decided by" cell quoting the owner's own dated interactive
    message naming that decision). Each contains its exact phrase in its
    decision cell and no other row contains any of the three phrases, except
    that a withdrawal row also names the activation row's ID.
    - *Candidate row*, phrase `DOC-GROUNDING-PLAN records VERIDEX-PLAN-STANDARD
      4.0.0 candidate`, carries the git blob SHAs of the candidate standard and
      candidate `AGENTS.md` and the SHA-256 of Annex R. It is merged by the
      owner, in a ledger-only pull request, after the deliverable-1 reviews
      pass and before the deliverable-1 pull request merges. A later candidate
      row supersedes an earlier one.
    - *Activation row*, phrase `DOC-GROUNDING-PLAN activates VERIDEX-PLAN-STANDARD
      4.0.0`, carries the blob SHAs of the standard and `AGENTS.md` it
      activates. A chat message or any other row does not activate.
    - *Withdrawal row*, phrase `DOC-GROUNDING-PLAN withdraws activation of
      VERIDEX-PLAN-STANDARD 4.0.0`, names the activation row it withdraws.
  - **Standing check** (written once in deliverable 1, in
    `scripts/check-build-phase-adapters.py`, never edited at activation). It
    is inactive while the standard declares a version below 4. Otherwise it
    derives its state *only from the merge base*: the pull request's base, or
    the pushed range's before-SHA on `main`. A pull request cannot assert its
    own state, and if the merge base cannot be computed (shallow clone,
    missing ref) the check fails closed. It parses the ledger's decision
    table; a row is *valid* only when its phrase is in exactly one row's
    decision cell, every earlier row is unchanged from the merge base, and the
    cited blobs exist in Git history. Status is read from exactly one Status
    line that must equal one of two exact forms; any other text fails. The
    default is deny: in every state any change to the Status line, the gating
    sentences or Annex R other than the one transformation that state allows
    fails.
    - *Pending* (no valid, unwithdrawn activation row at the merge base):
      Status must be the exact `PROPOSED` form, both gating sentences present,
      and the SHA-256 of Annex R equal to the latest candidate row's value, so
      editing one word of the annex needs a new candidate row first. A pull
      request that adds an activation row may change only the ledger, and the
      blobs it cites must equal the merge base's standard and `AGENTS.md`
      blobs.
    - *Intermediate* (a valid, unwithdrawn activation row at the merge base and
      the gate still present). The standard and `AGENTS.md` are frozen: the
      only change either may receive is the enumerated transformation (Status
      line to the exact `ACTIVE` form, gating sentence removed, Annex R
      removed, applied to the cited blobs; `AGENTS.md` loses only its gating
      sentence), and the pull request may not change the standing check or its
      tests. A withdrawal row may be appended in a ledger-only pull request.
    - *Activated* (a valid, unwithdrawn activation row, the gate absent,
      Status the exact `ACTIVE` form). The check does not constrain the
      standard beyond the existing pin process, except that a pull request
      that restores the gate, Annex R or Status `PROPOSED` fails unless a
      withdrawal row is already at the merge base.
    - *Withdrawn while activated* (a withdrawal row at the merge base and the
      standard still `ACTIVE`): the only allowed change to the standard and
      `AGENTS.md` is restoration to exactly the blobs the withdrawn activation
      row cited, which returns the check to *Pending*.
  - **Intermediate state window.** From the activation row's merge commit the
    4.0.0 obligations are in force and Annex R no longer controls, although
    the file still reads `PROPOSED` until deliverable 10 merges. Deliverable 10
    is administrative; the repository owner merges it within 7 days of the row
    or records a ledger exception with a new date, otherwise the withdrawal row
    applies. Other plans' edits to the standard or `AGENTS.md` wait for
    deliverable 10 or a withdrawal.
  Harnesses that cannot emit the schema remain unsupported for this workflow;
  they do not silently write partial events.
- API/event compatibility: receivers reject unknown schema majors. Compatible
  minor additions are optional and ignore-safe. Accepted runs retain the exact
  schema and offline validator for their major. Migration creates a new run or
  explicit successor events; it never rewrites historical events.
- Backfill and reconciliation: existing plans/runs are not backfilled. An
  in-flight opted-in run that encounters rollback or an unknown major pauses;
  it may finish only with its pinned historical validator under the prior
  contract or restart as a new run under a newly approved contract.
- Cutover follows D5-D10 exactly: historical dry run, manual one-Builder pilot,
  manual two-Builder independent-deliverable pilot, deterministic Orchestrator
  dry run, optional activation (the D9 row), then the D10 gate removal. The
  policy merged by D1 stays gated (not in force) until the D9 row merges.
  Point of no return: none; retained evidence and its verifier remain history.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | Standard 4.0.0 and `AGENTS.md` define one Researcher role and only the planned breaking obligations plus the separately gated informative pointer; research cannot approve, decide, implement, self-review, authorize, or advance maturity; 4.0.0 merges `PROPOSED` and its added obligations are gated on the activation row of D9 | D1/INV1-INV6 | Specified to Coded | semantic diff, permission checklist, fabricated approval/authorization/maturity mutations, exact-SHA Tier 2 and security reviews | static | every boundary present; all mutations rejected; zero unrelated lifecycle/closure change; gating sentences present and their removal rejected, both at review and by the standing check (mutations that must fail CI: deleting the standard's gating sentence with the pin re-bumped while no activation row exists; the activation phrase in an earlier row, outside the table, with a wrong blob SHA, or duplicated; the row added in the same pull request as the gate removal; the standing check, its tests and the gating-sentence manifest entry removed together with the gate; the activation row added together with any change to the check, its tests, Annex R, the standard or `AGENTS.md`; an activation row citing a blob that differs from the merge base's standard or `AGENTS.md`; a superseded activation row treated as live; a revert of D10 without a withdrawal row; a restoration after withdrawal that differs from the cited blobs; any change to the standard or `AGENTS.md` other than the enumerated transformation while a valid activation row is at the merge base and the gate is present; one word of Annex R edited without a new candidate row; a candidate row whose Annex R hash differs from the candidate; a near-miss Status line; a gate removal whose head differs from the cited blob by any line beyond the enumerated transformation; a missing or shallow merge base, which must fail closed); every 3.0.0 obligation that 4.0.0 changes is retained verbatim under the gate (a mutation removing one is rejected); the section 13.1 carve-out wording is checked explicitly; `check-build-phase-adapters.py --strict`, `check-agent-contract.py` and the plan-linter tests pass at the candidate; every manifest change maps one-to-one to a reviewed `AGENTS.md` change and no entry for unchanged text moved; the reviewers record the declared-hunk list in the EG1 record before running the isolation diff, and the standard's diff minus those declared hunks equals the capability plan's committed frozen pointer hunk byte for byte, and these reviewers read that hunk too (it passes or fails under the capability plan's EG4); a ledger row records verified branch protection or a scoped exception naming the exact candidate SHA before merge | `docs/evidence/research-grounding-dg-1/eg1/` | standard, contract, packet, review or proposed decision change | `PENDING` |
| EG2 | Schema and validator accept a valid chain and reject missing research, false waiver, reorder, deletion, truncation, whole-chain rebase, sequence reuse, bad prior hash, forged/copied/replayed approval, role impersonation, stale packet/relevant input, duplicate YAML keys, aliases/tags/merge/multi-doc, BOM/CRLF/non-NFC, unknown schema, secret markers, false maturity, absolute/UNC/drive/traversal/URL file paths, symlinks/junctions/reparse points, case/Unicode collisions, malicious instruction text, incompatible official-version evidence and source disappearance | D2/INV1-INV10 | Specified to Coded | independently owned validator unit and mutation suite against exact schema/validator candidate | unit | valid fixtures pass; 100% named invalid mutations fail for intended reason; normal Builder output commit and identical import pass idempotently | `docs/evidence/research-grounding-dg-1/eg2/` | any D2 byte, dependency, canonicalization, schema or base change | `PENDING` |
| EG3 | Workflow, all active pins, CI routing, classifier and CODEOWNERS enforce D2 on every governed path; actual branch-protection/check state is verified or a scoped ledger exception records the gap and compensating exact-SHA controls | D3/INV6-INV10 | Specified to Coded | baseline/pin checks; CI/classifier suite; missing-step, rename, move, case, Unicode, nested-path and link bypass mutations; read-only GitHub settings inspection | unit | all baseline checks pass; 100% bypass mutations fail; live setting evidence or valid exception retained; no enforcement claim from CODEOWNERS text alone | `docs/evidence/research-grounding-dg-1/eg3/` | D3 bytes, pins, workflow, classifier, CODEOWNERS or repository settings change | `PENDING` |
| EG4 | Independent procedure distinguishes grounded API facts from correctness and rejects missing, stale, unofficial/poisoned, version-inapplicable, injected, authority-escalating, unsafe or falsely waived research without weakening protected tests | D4/INV1-INV6/INV10 | Coded to Verified (static) | apply procedure to every positive/negative fixture and retain checklist/findings | static | every negative rejected for intended reason; compliant case accepted only as grounding; zero protected-test weakening | `docs/reviews/research-grounding-review.md` | procedure, fixture, source-policy or protected-test change | `PENDING` |
| EG5 | Validator/schema dry-run replays one retained historical packet offline, preserves history, rejects unknown schema, and distinguishes structural replay from renewed documentation truth when the source is unavailable | D5/INV2/INV7-INV9 | Coded to Verified | clean-checkout historical dry run with pinned schema/verifier | unit | history unchanged; deterministic views; unknown major rejected; no renewed truth claim | `docs/evidence/research-grounding-dg-1/rollout/historical-dry-run/` | schema, verifier, historical fixture or canonicalization change | `PENDING` |
| EG6 | One manual Builder completes one synthetic deliverable through research, approval, build, verification and rollback without chat-only state; a normal post-approval implementation commit does not stale packet approval | D6/INV6-INV10 | Coded to Verified | clean-checkout one-Builder pilot and rollback exercise | unit | complete valid chain; exact candidate evidence; rollback passes; no credentials/live target | `docs/evidence/build-runs/<one-builder-run-id>/` | contract, harness, packet or pilot bytes change | `PENDING` |
| EG7 | Two manual Builders operate only on proven independent deliverables; collision cancels parallelism; cross-harness receivers reproduce the same chain, handoff and summaries and reject modified/omitted/stale handoff content | D7/INV7-INV10 | Coded to Verified | two-Builder, two-harness synthetic pilot with forced collision | unit | independent case passes; forced collision blocks; canonical outputs identical; every handoff tamper rejected | `docs/evidence/build-runs/<two-builder-run-id>/` | contract, harness, leases, packet or event bytes change | `PENDING` |
| EG8 | Deterministic Orchestrator dry run reproduces eligibility, assignment, stop and summary outputs and cannot accept forged authority, rewrite history, hold conflicting leases, judge findings, write implementation, or use credentials | D8/INV6-INV10 | Coded to Verified | replay identical streams plus authority, lease, rewrite and permission mutations | unit | identical outputs; all forbidden cases rejected; zero general write/credential access | `docs/evidence/build-runs/<orchestrator-dry-run-id>/` | orchestrator, routing, schema, validator or fixture change | `PENDING` |
| EG9 | D1-D8, rollback exercise, Evidence Manifest, exact-SHA reviews, branch-protection/exception proof and residual risks are accepted, then the owner's activation row (citing the merge base's standard and `AGENTS.md` blobs) merges alone and the standing check validates it | D9/INV1-INV10 | Verified to closure readiness | independent evidence-manifest review; standing-check run on the row's pull request | static | EG1-EG8 PASS; no open material finding; rollback viable; row validated; no other ledger row contains the activation phrase | the ledger row and its review | any implementation/review/evidence/settings change | `PENDING` |
| EG10 | The gate-removal pull request passes the standing check in transition mode, changes nothing beyond the enumerated transformation, merges within 7 days of the row or the owner records a ledger exception with a new date (otherwise the withdrawal row applies), and a closure record states the limitations | D10/INV1-INV10 | Verified to closure readiness | transition-mode CI run; post-merge `check-build-phase-adapters.py --strict` and `check-agent-contract.py`; closure review | static | transition check PASS; post-merge checks PASS; closure record accepted | DG-1 closure record | any change to D9, D10 or the standing check | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

Repository owner may order rollback on conflict with the standard, review
failure, or demonstrated builder friction that defeats adoption.

### 14.2 Application and GitOps Reversal

Revert standard 4.0.0 to its predecessor only through the standard's version
and ledger process; revert the `AGENTS.md` and workflow additions, CI route,
schemas and validator in dependency-safe reverse order. Before activation,
reverting the deliverable-1 candidate also reverts the standing
activation-gate check and its tests in the same pull request (the check is
inactive again below version 4). After activation, rollback starts with a
withdrawal row (§12); the reviewed restoration to the cited blobs then returns
the check to its pending state by mode, with no edit to the check's code, so CI
never fails on a half-reverted gate. No GitOps action exists.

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

From a clean checkout, confirm old workflows no longer require the event
contract, CI has no dangling invocation, adapters still pass their protected
checks, retained evidence is byte-identical and still validates with its pinned
historical verifier, in-flight runs follow §14.4, and the prior standard is the
recorded active version. EG6 exercises this rollback before adoption; EG9
and EG10 cannot pass without that evidence.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| A change outside the run directory depends on a library but evades trigger classification | Medium | diff/lockfile/import/manifests checks plus reviewer checklist; evaluate after first real unit | Platform Engineering | after one real-unit pilot | adoption evaluation |
| Preferred route (Context7) unavailable or removed | Low | fallback routes in §3.1; REQUIRED case with no route stops `BLOCKED` | Builder/Orchestrator | none | this plan's failure model |
| Context7 returns non-official or version-less entries | Medium | independent official-origin and source-applicability proof; otherwise `UNKNOWN` and block | Reviewer | none | EG2/EG4 review |
| Schema validates structure but cannot prove research completeness or truth | Medium | Planner and independent reviewer inspect sources, assumptions and conflicts | Planner/reviewer | none | per-plan review |
| Secret-pattern checks miss sensitive prose | High | synthetic/public-only pilot; human review; stop-on-discovery; never retain detected value | Security | before real-unit adoption | EG2-EG4 and adoption plan |
| Harness tool availability or output differs | Medium | normalized event fields; fallback sources; exact harness/version in evidence | Platform Engineering | none | EG4 |
| Proposed standard 4.0.0 conflicts with another in-flight governance plan | High | `CAPABILITY-SPEC-METHOD-PLAN` is coordinated into the one 4.0.0 candidate; the agent-lessons and multi-agent governance plans (listed in §2) follow the first-merged-is-base rule there; any other plan found touching the standard gets a rebase and semantic conflict review; `CHANGE_REQUEST` on conflict | Planner/owner | before approval | EG1 |
| Waiting for capability Phases CS-1 and CS-2 delays deliverable 1 | Medium | owner may decouple by a recorded decision; the pointer then follows as its own reviewed revision whose version is set by the standard's change rule (additive guidance is a minor increment), and that revision's pull request bumps the `STANDARD_SHA256` pin itself | Repository owner | before deliverable 1 builds | EG1 |
| Current branch-protection settings do not enforce independent review | High | before the deliverable-1 merge and again at activation, the repository owner verifies live settings or records a scoped ledger exception naming the exact SHA, with exact-SHA compensating review; a rebased candidate needs a fresh row | Repository owner | before the deliverable-1 merge | EG1/EG3/EG9 |
| The standing check verifies the activation row's form and timing, not that the owner typed the quoted message | Medium | owner reads the row before merging; independent review of the activation pull request; CODEOWNERS on the ledger (advisory while code-owner review is off) | Repository owner | before D9 | EG1/EG9/EG10 |
| The D10 deadline (7 days) is not machine-enforced | Low | owner calendar action at the activation row's merge; EG10 requires a merge or a recorded exception | Repository owner | D9 | EG10 |
| The Annex R hash and the cited blobs live in owner-merged ledger rows, whose integrity is the ledger's (CODEOWNERS advisory while code-owner review is off) | Medium | owner reads each row before merging; independent review of each ledger-only pull request | Repository owner | before D1 | EG1/EG9 |
| The intermediate-state freeze delays other plans' edits to the standard or `AGENTS.md` by up to 7 days | Low | deliverable 10 within 7 days, or withdrawal | Repository owner | D9 | EG10 |
| The deliverable-6 precondition is dropped or bypassed | Medium | deliverable 1 does not start without it; a waiver needs its own ledger row, never chat | Repository owner | before deliverable 1 | EG1 |
| Retained historical validator later becomes unavailable or unsafe to execute | Medium | pin source and dependencies; isolated offline execution; migration creates successor evidence | Platform Engineering | repository lifetime | EG5/rollback |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/research-grounding-dg-1/plan-review-tier2-2026-10-13.md` | plan review | 0.4.0 | static | `ec3e95fc` | N/A | repository checkout | 2026-10-13 | Tier 2 reviewer | plan review | `26c89cab34c91fe91be7d076fac0a3d4594393dfdbb110ee3ab18474246fdf9f` | repository lifetime | `FAIL` | findings retained; no review of 0.5.0 exists; approval needs a passing Tier 2 and security review of the 0.6.0 text |
| `docs/evidence/research-grounding-dg-1/plan-review-security-2026-10-13.md` | security plan review | 0.4.0 | static | `ec3e95fc` | N/A | repository checkout | 2026-10-13 | Separate security reviewer | threat review | `b3980de8ff34932b017f557a365e15f1be16dac2f0bc9d9e6603a71c43f84f35` | repository lifetime | `FAIL` | separate context; formal specialist qualification unverified |
| `docs/evidence/research-grounding-dg-1/coordination-tier2-review-1-2026-10-13.md` | plan review (coordination delta) | 0.6.0 | static | `667e2da2` | N/A | repository checkout | 2026-10-13 | Tier 2 reviewer (claude-sonnet-5-5) | delta review `015e7fb8..667e2da2` | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES) | coordination delta only; stale for any later SHA |
| `docs/evidence/research-grounding-dg-1/coordination-security-review-1-2026-10-13.md` | security plan review (coordination delta) | 0.6.0 | static | `667e2da2` | N/A | repository checkout | 2026-10-13 | security reviewer (claude-sonnet-5-5) | delta review `015e7fb8..667e2da2` | recorded in Git | repository lifetime | APPROVE WITH NON-MATERIAL FINDINGS (R1, R2 treated as material by the builder) | coordination delta only; S1-S6 remain open |
| `docs/evidence/research-grounding-dg-1/coordination-tier2-review-2-2026-10-13.md` | plan review (coordination delta, round 2) | 0.6.0 | static | `c6245e83` | N/A | repository checkout | 2026-10-13 | Tier 2 reviewer (claude-sonnet-5-5) | delta review `667e2da2..c6245e83` | recorded in Git | repository lifetime | APPROVE WITH NON-MATERIAL FINDINGS | coordination delta only; stale for any later SHA |
| `docs/evidence/research-grounding-dg-1/coordination-security-review-2-2026-10-13.md` | security plan review (coordination delta, round 2) | 0.6.0 | static | `c6245e83` | N/A | repository checkout | 2026-10-13 | security reviewer (claude-sonnet-5-5) | delta review `667e2da2..c6245e83` | recorded in Git | repository lifetime | APPROVE WITH NON-MATERIAL FINDINGS (N1-N3 treated as material by the builder) | coordination delta only; S1-S6 remain open |
| `docs/evidence/research-grounding-dg-1/coordination-tier2-review-3-2026-10-13.md` | plan review (coordination delta, round 3) | 0.6.0 | static | `41c65069` | N/A | repository checkout | 2026-10-13 | Tier 2 reviewer (claude-sonnet-5-5) | delta review `c6245e83..41c65069` | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES) | coordination delta only; stale for any later SHA |
| `docs/evidence/research-grounding-dg-1/coordination-security-review-3-2026-10-13.md` | security plan review (coordination delta, round 3) | 0.6.0 | static | `41c65069` | N/A | repository checkout | 2026-10-13 | security reviewer (claude-sonnet-5-5) | delta review `c6245e83..41c65069` | recorded in Git | repository lifetime | APPROVE WITH NON-MATERIAL FINDINGS (M1, M2 treated as material by the builder) | coordination delta only; S1-S6 remain open |
| `docs/evidence/research-grounding-dg-1/coordination-review-4-2026-10-13.md` | plan reviews (coordination delta, round 4: Tier 2 and security) | 0.6.0 | static | `0c8f2668` | N/A | repository checkout | 2026-10-13 | Tier 2 and security reviewers (claude-sonnet-5-5) | delta review `41c65069..0c8f2668` | recorded in Git | repository lifetime | `FAIL` (Tier 2 REQUEST CHANGES); security APPROVE WITH NON-MATERIAL FINDINGS | coordination delta only |
| `docs/evidence/research-grounding-dg-1/coordination-review-5-2026-10-13.md` | plan reviews (coordination delta, round 5: Tier 2 and security) | 0.6.0 | static | `ddd2e9e6` | N/A | repository checkout | 2026-10-13 | Tier 2 and security reviewers (claude-sonnet-5-5) | delta review `0c8f2668..ddd2e9e6` | recorded in Git | repository lifetime | APPROVE WITH NON-MATERIAL FINDINGS (both); findings Q1-Q5 and L1-L6 closed or accepted in 0.7.0 | the 0.7.0 text needs its own reviews |
| `docs/evidence/research-grounding-dg-1/eg1/` | D1/EG1 | 0.7.0 | static | pending | N/A | repository checkout based on `cc09f9f7` or later | pending | Tier 2 reviewer and security specialist | semantic/authority review | pending | repository lifetime | `PENDING` | governance proof only |
| `docs/evidence/research-grounding-dg-1/eg2/` | D2/EG2 | 0.7.0 | unit | pending | N/A | CI/repository checkout | pending | Gate-Test Implementer and Verifier | validator mutation suite | pending | repository lifetime | `PENDING` | no live runtime proof |
| `docs/evidence/research-grounding-dg-1/eg3/` | D3/EG3 | 0.7.0 | static + unit | pending | N/A | CI and repository settings | pending | Verifier/reviewers | pin, routing, bypass and settings checks | pending | repository lifetime | `PENDING` | settings evidence expires on change |
| `docs/reviews/research-grounding-review.md` | D4/EG4 | 0.7.0 | static | pending | N/A | repository checkout | pending | Tier 2 reviewer and security specialist | fixture procedure | pending | repository lifetime | `PENDING` | grounding is not correctness proof |
| `docs/evidence/research-grounding-dg-1/rollout/` | D5-D8/EG5-EG8 | 0.7.0 | unit | pending | N/A | clean checkouts/named harnesses | pending | Builders, Orchestrator, Verifiers | mandatory staged rollout | pending | repository lifetime | `PENDING` | synthetic; no production behavior |
| Activation ledger row and its review | D9/EG9 | 0.7.0 | static | pending | N/A | exact accepted revision | pending | Owner and independent reviewer | standing-check run on the row | pending | repository lifetime | `PENDING` | cannot authorize live actions |
| DG-1 closure record and gate removal | D10/EG10 | 0.7.0 | static | pending | N/A | exact accepted revision | pending | Owner and independent reviewer | closure review | pending | repository lifetime | `PENDING` | cannot authorize live actions |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1-EG10 pending.
- Required capability maturity: not met.
- Rollback viability: specified, not exercised.
- Residual-risk authorization: pending.
- Evidence Manifest: incomplete.
- Readiness: `OPEN`.
- Closure record: `Not yet created`.
- Closure verdict/UTC/approver: not established.
