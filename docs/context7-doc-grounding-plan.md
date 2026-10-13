# Research Grounding and Cross-Harness Handoff Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `APPROVED` |
| Plan ID | `DOC-GROUNDING-PLAN` |
| Plan revision | `0.8.4` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47) |
| Profile | `Full` |
| Owner | Platform Engineering |
| Approver | Repository owner; revision `0.8.4` approved on 2026-10-13 at reviewed head `c0555c01` (owner's chat message "I  approve for plan 0.8.4 at c0555c01", with the four decision points of section 12 answered in the same session as: every version 4.0.0 or later; accept the permanent activation row; keep the Version off-switch clause; confirm the reading of ledger row `O52`); recorded by a ledger row that follows in a separate ledger-only pull request |
| Created | 2026-10-11 |
| Last revised | 2026-10-13 |
| Target | Repository governance documentation; no runtime target |
| Governing decisions | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (`O48`, `O52`) |
| Parent plan/register | None |
| Supersedes | Packet `DOC-GROUNDING-DG-1`, closed at revision 0.7.0 by ledger row `O52` (the closed record is linked below) |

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
  `ACTIVE` in `docs/plan-and-phase-standard.md` (ledger O47); O48 makes
  `docs/evidence/gate-ledger.md` repository-wide; ledger row O52 is on `main`
  (merge `db8a1746bcf4ab0d0d35773f5af2e0c01551983a`) and records the closure of
  packet `DOC-GROUNDING-DG-1` and the owner's approval of the redesign to the
  simplified activation gate; `scripts/check-agent-contract.py` (AC-1
  deliverable 6) is on `main` (merge `8918c64ddce8cb5e506e2641b463147473d6c952`,
  CI run `38423518605` green). This revision was written on `main` at
  `d9f079619ef58be82716dd6a4461abaad5fdd14f`.
- **DOCUMENTED:** Context7 is preferred but not authoritative and may lack the
  exact version, Helm value, or CRD field needed. The applicable locked
  dependency and official vendor source remain the version/source boundary.

Revision history: `0.8.4` (2026-10-13), iteration 5 of this packet (the last before the cap), approved by the owner on 2026-10-13 (chat message "I  approve for plan 0.8.4 at c0555c01"). The only change made after the reviewed head `c0555c01` is this record of the approval (Status, both Approver cells and this sentence); both final independent reviews (Tier 2 and security, both APPROVE with no material finding) are bound to `c0555c01` and recorded under `docs/evidence/research-grounding-dg-2/`. Status is `APPROVED`. It is recorded by a superseding ledger row (not yet appended); no deliverable builds before that row is on `main`. The revision addresses the Tier 2 and security reviews of `0.8.3` at `e9561648`. The security review (REQUEST CHANGES: S1, S3 and S4 medium, S2, S5 and S6 low, S7 and S8 info) is addressed by: a line after either table must be empty, so GFM cannot read a further row (S1); header cells are exact and delimiter rows are checked (S2); the escaped-pipe ban is limited to activation-phrase rows (S3); the rendering cross-check runs on the head files in every plan-route run with pinned parser versions, and its residual is recorded (S4); the below-4.0.0 check also looks for `DOC-GROUNDING-DG-2` and its escaped-spelling residual is recorded (S5); the gating sentences require a binding row (S6); the cell split is exact (S7); the non-strict merge residual is recorded (S8). The Tier 2 review (REQUEST CHANGES: T1 and T2 medium, T3 to T6 low, T7 info): the `AGENTS.md` paragraph has its own gating sentence (T1); the escaped-pipe ban is limited to activation-phrase rows and the lone-CR limit is stated (T2); the section 13.1 wording no longer contradicts the override inventory (T3); EG1 matches section 12 (T4); the rollback order covers D4 to D8 and the joint D2 and D3 pull request (T5); header and delimiter rows are required (T6); the O52 reading is decision point 4 (T7). Revision `0.8.3` (2026-10-13), iteration 4 of this packet: addresses the Tier 2 review of `0.8.2` at `4a200a7d` (REQUEST CHANGES: R1 and R2 medium, R3 to R9 low, R10 and R11 info). Changes: the gating sentence names no version and O52's "3.0.0 remains in force" is reconciled with section 13.1 (R1); the retained records of the 0.8.1 and 0.8.2 Tier 2 reviews and their manifest rows are added (R2); the outcome of later-version activation is stated (R3); version transition is a listed section 22 topic and section 13.1 is in the override inventory (R4); the N2 sentence is corrected (R5); one table definition serves both files (R6); the AC-1 plan joins the in-flight list (R7); the rollback state and pre-activation reverse order are corrected (R8); EG1 checks the decision points (R9); the re-flip row cross-references branch protection (R10); proof class and bold-markup note are aligned (R11). The same revision addresses the security review of `0.8.2` at `4a200a7d` (REQUEST CHANGES: NR1 high, NR2 medium, NR3 to NR7 low, NR8 to NR10 info): lone CR, ledger `<` lines and escaped pipes are rejected and the heading is pinned to line 3 (NR1 to NR3); the section 22 off-switch check covers reformatted headings (NR4); the insert-only command adds `--no-color`, path checks and a positive three-row check (NR5); a row-caused wedge is repaired by a fresh owner row (NR6); precedence also protects `AGENTS.md`, section 7 and reviewer independence and the topic list is closed (NR7); the replacement lines are named (NR8); the later-activation coupling is noted (NR9); a rendering cross-check replaces the self-comparison claim (NR10). Revision `0.8.2` (2026-10-13), iteration 3 of this packet: addresses
the Tier 2 delta review of `0.8.1` at `8e2f6391` (REQUEST CHANGES: N1 and N2
medium, N3 to N6 low, N7 info). Changes: Standard section 13.1 stands
unchanged, so 4.0.0 is in force from the D1 merge with its obligations inert,
and the Effective-date and Status text follows the O47 precedent (N1); the
`AGENTS.md` gating sentence is covered by its part's section hash and is not a
required manifest sentence, so neither D1 nor D9 touches `scripts/check-agent-contract.py` or its test (N2);
the CI rule requires exactly one `## Document control` and one
`## Ordering decisions` heading and states its fence rule, and its mutation list
no longer contradicts itself (N3); the decision points are recorded before D1
and option 2 is not called a one-line change (N4); the rollback names every
cell and line D9 changed (N5); the manifest row for EG1 says `unit` (N6); the
`AGENTS.md` Version and `declared_by` stay unchanged (N7). The same revision also addresses the security review of `0.8.1` at `8e2f6391` (REQUEST CHANGES: SR1 and SR2 high, SR3 and SR4 medium, SR5 to SR9 low, SR10 and SR11 info): the CI rule reads by position, with the document-control heading pinned as the file's first `## ` line and no fence line allowed in the ledger (SR1); the activation row names section 22 and this packet, other version bumps are a `CHANGE_REQUEST` and a later `PROPOSED` version leaves the last activated state in force (SR2); section 22's precedence is limited to its listed topics and an override inventory is required (SR3); the insert-only commands use `--text --no-ext-diff --no-textconv`, reject binary output and `.gitattributes` changes, and pin whole-paragraph blocks and anchors (SR4); the row-form residual is restated exactly and the row ID must be unique (SR5); the Version off switch is closed as decision point 3 (SR6); the verified branch-protection settings are recorded and the merge control is stated as procedural (SR8); the wedge fix-forward path is written (SR9); the Status cell must start with its token (SR10). SR7 is covered by N1. Revision `0.8.1`
(2026-10-13), iteration 2 of this packet: addresses
the Tier 2 review of `0.8.0` at `ceb1099d` (REQUEST CHANGES: one high, four
medium findings F1-F5, low findings F6-F10, info F11-F12; the security review
of that head did not run because the reviewer session hit an API rate limit and
is repeated on this revision). Changes: post-activation rollback is a forward
pull request that never deletes or edits a ledger row (F1); the Effective-date
text, the version cited by packets in the `PROPOSED` window and the
no-retroactivity rule are stated (F2); where gated additions go, how they are
gated and which text controls after activation are stated (F3); four controls
carried from 0.7.0 are restored (F4); the closed-record round count and
provenance are corrected (F5); the CI rule's parse is fully specified (F6); its
version-generic scope and the permanent-activation-row limit are named as owner
decision points (F7, F1); the insert-only base and the `AGENTS.md` check are
defined (F8); one sentence is reworded (F9); D1's rule tests get an independent
Gate-Test Implementer and the proof class `static` + `unit` (F10); D9
re-derives the version (F11). Revision `0.8.0` (2026-10-13), iteration 1: new
packet `DOC-GROUNDING-DG-2`,
created by the owner's redesign decision recorded in ledger row `O52`. Its
iteration count starts at the merge of that row; `0.8.0` was its first draft
(commits `81cf5a18` and `ceb1099d`, a pre-review self-check).
The activation gate is the simplified gate the owner approved: standard 4.0.0
is insert-only and merges `PROPOSED`, and one CI rule requires an activation
row for Status `ACTIVE` (section 12). Everything the closed packet designed
outside the activation gate (Researcher role, pre-approval research, event
contract, validator, review procedure, staged rollout, failure model) is carried
over unchanged in substance from revision 0.7.0, apart from evidence paths now
under `docs/evidence/research-grounding-dg-2/` and the deliverable numbering
(the old deliverable 10 is folded into deliverable 9).

Closed record. Revisions 0.1.0 to 0.7.0, packet `DOC-GROUNDING-DG-1` and its
seven review rounds (the 0.4.0 pair of a Tier 2 and a security review, then six
coordination rounds): plan blob `bfb57d319c288330ff420c03c13def0eac2e5f95` at commit
`51b4d99f8613e9a213305e13ff168a3204c6a7a6`, with its review records under
`docs/evidence/research-grounding-dg-1/` (brought onto `main` by the pull
request that adds this revision; also on branch
`docs/standard-4-plan-coordination` at commit `e302d94334f808d9da483550ec2df8ce44588254`). It stopped at
the iteration cap with open material findings against the activation-gate state
machine; ledger row `O52` holds the stop reason and the owner's decision.

---

# Phase DG-2 — Research Grounding and Cross-Harness Handoff (simplified activation gate)

## Document Control

| Field | Value |
| --- | --- |
| Status | `APPROVED` |
| Plan ID | `DOC-GROUNDING-DG-2` |
| Plan revision | `0.8.4` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47) |
| Profile | `Full` |
| Owner | Platform Engineering |
| Approver | Repository owner; revision `0.8.4` approved on 2026-10-13 at reviewed head `c0555c01` (owner's chat message "I  approve for plan 0.8.4 at c0555c01", with the four decision points of section 12 answered in the same session as: every version 4.0.0 or later; accept the permanent activation row; keep the Version off-switch clause; confirm the reading of ledger row `O52`); recorded by a ledger row that follows in a separate ledger-only pull request |
| Created | 2026-10-13 |
| Last revised | 2026-10-13 |
| Target | Repository governance documentation; no runtime target |
| Governing decisions | Parent document control above |
| Parent plan/register | `docs/context7-doc-grounding-plan.md` |
| Supersedes | `DOC-GROUNDING-DG-1` (closed by ledger row `O52`) |

## 1. Objective

Define an optional, tool-neutral Researcher role that produces a validated,
immutable grounding event before plan approval when a plan depends on external
APIs, libraries, frameworks, charts, CRDs, CLIs, or cloud services. Define the
portable event and handoff contract that lets one approved run move safely
between Codex, Claude Code, Kilo Code, humans, and other conforming harnesses
without relying on chat history or mutable local state.

## 2. Preconditions and Dependencies

- The repository owner approves this exact plan revision after an independent
  Tier 2 plan review and a security-specialist review, both by a model other
  than the author of the revision (ledger row `O52`).
- At least one documentation route is demonstrated for each harness used by a
  pilot: Context7 MCP or a documented fallback route in §3.1. Configuration
  presence is not reachability evidence; the pilot retains a public, harmless
  query result and exact harness/version provenance.
- `docs/plan-and-phase-standard.md` 3.0.0 is `ACTIVE` under O47. Adding a
  mandatory pre-approval research condition, evidence fields, and orchestration
  stage is a breaking normative change under its document-control rule.
  Implementation therefore proposes standard 4.0.0, as an insert-only candidate
  that merges `PROPOSED` and is activated only by the owner's activation pull
  request (section 12).
- The implementation base is `main` at or after `d9f07961`, which contains the
  approved AC-1 contract text, `scripts/check-agent-contract.py`, its test, its
  manifest and the O52 row. AC-1 deliverable 6, which the closed packet listed
  as a precondition, is merged (VERIFIED 2026-10-13).
- `CAPABILITY-SPEC-METHOD-PLAN` (`docs/capability-specification-method-plan.md`,
  currently on branch `docs/standard-4-plan-coordination` and not on `main`) is
  approved at a revision whose Phase CS-3 contributes its informative pointer
  hunk to this plan's 4.0.0 candidate, and its Phases CS-1 and CS-2 have closure
  records before deliverable 1 builds the candidate. The standard is edited once,
  as 4.0.0 (repository owner, 2026-10-13).
- **Coordination row (owned step, before capability Phase CS-1 and before
  deliverable 1).** The two 2026-10-13 owner decisions "edit the standard once,
  as 4.0.0" and "the capability pointer rides in that edit" bind only once
  recorded in `docs/evidence/gate-ledger.md` under the `AGENTS.md`
  ledger-binding rule: a ledger-only pull request, drafted by the Planner and
  merged by the repository owner, appends one row whose "Decided by" cell
  quotes the owner's own dated message naming both decisions. It is merged
  before capability Phase CS-1 starts and before deliverable 1 starts, and both
  plans cite its ID once it exists. Its reviewer checks that the quotation names
  both decisions and is dated; a relayed, summarised or Planner-paraphrased
  quote does not qualify. A reviewer cannot see the owner's chat, so the
  owner's own reading of the row before merging is the control. That row does
  not contain the activation phrase of section 12.
- Immediately before deliverable 1 starts, the builder re-runs the in-flight
  plan check below with `git grep` on current `main` and records the base SHA in
  the EG1 record.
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
  `cc09f9f7`) and `docs/agent-contract-consolidation-plan.md` (AC-1, `APPROVED`
  at 0.8.6, readiness `OPEN`; its deliverables 1 and 7 edit `AGENTS.md` and the
  `AGENTS_SHA256` pin, and its D7 review records are pending). Whichever change merges first is the base; the later one
  rebases, repeats its semantic diff against the new base, re-bumps the pins and
  refreshes the contract manifest, and its reviews are repeated. Any later
  change to the standard, contract, workflow, pin owners, or event model
  requires a semantic drift review before building and invalidates affected
  plan-review evidence.
- The closed `DOC-GROUNDING-DG-1` record stays authoritative for that packet and
  is linked in the document control above. This packet's iteration count is its
  own (O52); the closed packet's count does not carry over.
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
  definitions. Standard 4.0.0 is insert-only: it may add only the explicitly
  planned Researcher, pre-approval research, evidence-contract, and rollout
  obligations (each behind the gating sentence of section 12), plus the
  capability plan's informative pointer hunk, which adds no obligation and is
  gated by that plan's EG4. It changes no existing line other than the Version,
  Status and Effective date rows of its document control, adds no row or column
  to an existing table, and renumbers no existing list (section 12 says where
  each addition goes).
- Changing the plan scaffold or the evidence-manifest columns. The research
  evidence is event files and derived views, not new manifest columns. If a
  scaffold change turns out to be needed, that is a `CHANGE_REQUEST` stop, not
  an edit.
- Any stateful or multi-mode activation check: the standing check, freeze
  window, candidate/withdrawal row types, hash-pinned Annex R and merge-base
  derivation of the closed packet are not built (section 12).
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
11. Standard 4.0.0 is insert-only: it adds text, behind the gating sentence, and
    changes no existing line other than the Version, Status and Effective date
    rows of its document control, so until activation the standard behaves as
    3.0.0.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | Standard 4.0.0 is insert-only and merges `PROPOSED`; it and the operating contract define one tool-neutral Researcher role, its trigger, authority boundary, and relationship to planning, all behind a gating sentence; one CI rule fails Status `ACTIVE` at version 4 or later without an activation row; the candidate also carries the capability-method pointer hunk, which this deliverable integrates but does not author | governance documentation + validator rule | Platform Engineering | `docs/plan-and-phase-standard.md` (additions only, plus the Version, Status and Effective date rows of its document control; every hunk except the capability-method pointer); `AGENTS.md` (an added, gated paragraph); `scripts/check-build-phase-adapters.py` (`STANDARD_SHA256` and `AGENTS_SHA256` pins, and the one CI rule of section 12); `tests/test_build_phase_adapters.py` (that rule's tests and the rendering cross-check); `scripts/requirements-plan-tests.txt` (the exact pins of the rendering parser and its dependency); `docs/governance/agent-contract-manifest.json` (the hash of the one changed `AGENTS.md` part; the gating sentence is deliberately not added as a required sentence, section 12); `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py` and their tests only after an owner-approved `CHANGE_REQUEST` that changes the scaffold or evidence fields they read (none planned) | None; external preconditions in section 2 | A | L | Independent Gate-Test Implementer (the CI rule's tests); independent Tier 2 reviewer plus security specialist (the text) | semantic diff; permission checklist; approval/maturity/authorization escalation mutations; the insert-only command of section 12 (its output lists only the three document-control rows); the CI-rule mutations of section 12; re-audit of the exact base for every validator, pin and name-matched heading; manifest-to-`AGENTS.md` one-to-one mapping; pointer-hunk isolation; the added-lines classification and the `AGENTS.md` insert-only check of section 12; the forward-rollback exercise of section 14.2 | Specified to Coded | EG1 | exact-SHA reviews and the rule's tests; `unit` | a reviewed revert of the candidate pull request, which restores 3.0.0, the pins, the manifest, the rule and its tests together; nothing is in force before activation | EG1 passes |
| D2 | Every run can retain a strictly parsed, repository-confined, trust-anchored immutable event chain and deterministic derived views | schema + validator + tests | Platform Engineering | `schemas/build-runs/`; `scripts/validate-build-run.py`; `tests/test_validate_build_run.py` | D1 | A | L | Independent gate-test owner | valid chain plus all integrity, parsing, path, provenance, applicability and waiver mutations in §13 | Specified to Coded | EG2 | test output and mutation log; `unit` | remove CI requirement first; retain pinned historical verifier/schema | EG2 passes |
| D3 | The universal workflow, protected pins, CI routing, and ownership checks require the validated chain without redefining authority | governance + validator pins + CI | Platform Engineering | `docs/build-workflow.md`; `scripts/check-build-phase-adapters.py`; `tests/test_build_phase_adapters.py`; `scripts/check-agent-contract.py`; `tests/test_check_agent_contract.py`; `docs/governance/agent-contract-manifest.json`; `.github/workflows/ci.yml`; `.github/scripts/classify-ci-changes.sh`; `.github/CODEOWNERS` | D1, D2 | A | L | Independent gate-test owner, Tier 2 reviewer, security specialist | baseline and pin updates; missing-step, move, case, Unicode, symlink and classifier-bypass mutations; re-audit exact base for additional pins | Specified to Coded | EG3 | exact-SHA CI, mutation and review evidence; `static` + `unit` | revert CI/workflow/pins together after D2 is no longer required | EG3 passes |
| D4 | A reviewer can reject ungrounded, inapplicable, injected, unsafe, or authority-escalating research and accept compliant evidence without calling it correctness proof | procedure + fixtures | Platform Engineering | `docs/reviews/procedures/research-grounding-review.md`; `docs/reviews/fixtures/research-grounding/` | D1-D3 | A | L | Independent reviewer, tier 2 | official/fallback routes; incompatible official version; poisoned result; instruction injection; false waiver; approval replay; secret/tenant markers | Coded to Verified (static governance sense) | EG4 | completed review and fixture record; `static` | retain evidence; revert procedure/fixtures with implementation | EG4 passes |
| D5 | Validator and schema replay one retained historical packet without changing its history or authority | dry-run evidence | Independent Verifier | `docs/evidence/research-grounding-dg-2/rollout/historical-dry-run/` | D1-D4 | A | L | Independent verifier and Tier 2 reviewer | offline replay, derived-view generation, unknown-schema and source-disappearance tests | Coded to Verified | EG5 | immutable commands, hashes and limitations; `unit` | retain evidence; disable rollout | EG5 passes |
| D6 | One manual Builder completes one synthetic deliverable through the contract without chat-only state | pilot evidence | Builder and independent Verifier | `docs/evidence/build-runs/<one-builder-run-id>/` | D5 | A | L | Independent verifier | full research-to-verifier chain; normal post-approval build commit; rollback exercise | Coded to Verified | EG6 | immutable run and review; `unit` | retain evidence; disable rollout | EG6 passes |
| D7 | Two manual Builders execute proven independent synthetic deliverables with collision detection and cross-harness handoff | pilot evidence | Two Builders, Orchestrator, Verifier | `docs/evidence/build-runs/<two-builder-run-id>/` | D6 | A | L | Independent verifier and Tier 2 reviewer | independent leases/resources, forced-collision rejection, handoff reproduction in two harnesses | Coded to Verified | EG7 | immutable run and review; `unit` | retain evidence; disable rollout | EG7 passes |
| D8 | The deterministic Orchestrator reproduces eligibility, assignments, stop events and summaries in dry-run mode without judgment or write authority | dry-run evidence | Orchestrator and Independent Verifier | `docs/evidence/build-runs/<orchestrator-dry-run-id>/` | D7 | A | L | Independent verifier and security specialist | deterministic replay, forged approval, stale lease, rewritten history, role escalation and authorization-request cases | Coded to Verified | EG8 | immutable run, comparison and security review; `unit` | retain evidence; keep orchestrator inactive | EG8 passes |
| D9 | The owner activates 4.0.0 in one pull request: the activation ledger row, Status `ACTIVE`, the Effective date text of section 12, removal of the gating sentences, and the refreshed pins and manifest; D9 re-derives the version and the row's phrase from the head tree if another plan bumped the standard's version during the `PROPOSED` window; the CI rule passes because the row is present; a closure record states the limitations | decision record + governance documentation + closure evidence | Repository owner (row and merge); Platform Engineering (the other edits) | `docs/evidence/gate-ledger.md` (the activation row); `docs/plan-and-phase-standard.md` (Status, Effective date, gating sentences); `AGENTS.md` (gating sentence); `docs/governance/agent-contract-manifest.json`; `scripts/check-build-phase-adapters.py` (`STANDARD_SHA256` and `AGENTS_SHA256` values only); DG-2 closure record | D1-D8 | A | L | Independent Tier 2 reviewer plus security specialist, and the owner | the CI rule run on the activation pull request; the row-form review of section 12; the row-removed and wrong-version mutations re-run against the real files; exact-revision evidence-manifest and branch-protection/exception verification | Verified to closure readiness | EG9 | CI run, reviews and closure record; `static` | a forward pull request that restores every cell and line D9 changed, leaves every ledger row untouched, and adds a superseding ledger row that names the activation row (section 14.2) | EG9 passes |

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
| Research grounding and cross-harness handoff | Yes | No | N/A | N/A | N/A | No | `Verified` (static/unit governance proof) | `Specified` | This draft; D1-D9/EG1-EG9 pending |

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
  Builder of D1/D2/D3.
- Reviewer independence: Tier 2 different-model review plus a separate
  security-specialist pass on every candidate SHA; neither reviewer is the
  model that authored the candidate.
- Builder cap: five cumulative iterations, counted from the merge of ledger row
  `O52`; revision 0.8.0 was iteration 1 (a pre-review self-check), revision 0.8.1 was iteration 2 and revision 0.8.2 was iteration 3 and revision 0.8.3 was iteration 4 and revision 0.8.4 is iteration 5. Tier 2 cap: eleven cumulative
  iterations. Counts survive packet corrections and model/session changes. At
  the cap the packet stops and the owner decides (standard section 9).
- Material findings: every security, authority, evidence-integrity,
  determinism, correctness, rollback, review-independence, medium-or-higher,
  or Exit-Gate-impacting finding.
- Path ownership: D1 owns the standard and `AGENTS.md` wording, the two pin
  values, the contract-manifest entries its wording changes, and the one CI rule
  in `scripts/check-build-phase-adapters.py` with its tests in
  `tests/test_build_phase_adapters.py`; D3 edits the same checker and test files
  only after D1 merges, rebased on it, and must leave the CI rule and its tests
  unchanged (weakening them is an EG3 mutation that must fail); D9 owns the
  activation pull request (the row, Status, Effective date, gate removal, pins
  and manifest) and changes no checker logic or test; the capability plan's
  Phase CS-3 owns the one pointer hunk inside the D1 candidate; D2 owns schema,
  validator and tests; D3 owns workflow, protected pins, CI, classifier and
  CODEOWNERS. D2 and D3 are declared inseparable for integration and rollback
  because enforcement without either half fails closed; they use one PR and
  one EG2/EG3 candidate boundary. Other deliverables use separate PRs.
- Integration order: the coordination row and capability Phases CS-1 and CS-2
  first (external); then D1 proposal/review (one 4.0.0 candidate with the
  pointer hunk), D2+D3, D4, D5, D6, D7, D8, then D9. No later deliverable
  consumes behavior still under review.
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
- Mixed-version behavior (the activation gate, as the owner approved it in
  ledger row `O52`):
  - **Insert-only, and where additions go.** Standard 4.0.0 adds text and
    changes no existing line, except the Version, Status and Effective date
    rows of its document control. Additions go in exactly these places:
    - one new last section of the standard, `## 22. Researcher role,
      pre-approval research and run evidence (4.0.0)`. It holds the Researcher
      role, the pre-approval research stage, the event and evidence fields and
      the rollout obligations. The research stage is defined as a stage that
      precedes step 1 (Select) of the section 3 lifecycle, without renumbering
      that list. The Researcher role is defined in section 22, not as a new row
      of the section 15 roles table. The event fields are defined in section 22,
      not as new columns of the scaffold or the evidence manifest. No existing
      table gains a row or a column and no existing list is renumbered;
    - the capability plan's one informative pointer hunk, inserted where that
      plan's Phase CS-3 places it. It carries no gating sentence because it adds
      no obligation; it is frozen text, compared byte for byte (EG1);
    - in `AGENTS.md`, one gated paragraph inside the existing preamble section
      "Agent Roles Are Tool-Neutral". It is not a new numbered section: the
      contract-integrity check accepts exactly sections 0 to 16 and rejects any
      other numbered heading.
  - **Gating sentence.** Section 22 opens with the sentence `4.0.0-gated: applies only from activation (Status ACTIVE and a binding gate-ledger activation row (`AGENTS.md` Governing Decisions) that names section 22 and DOC-GROUNDING-DG-2); until then this section has no effect and the earlier sections apply unchanged.`, and the
    `AGENTS.md` paragraph opens with its own sentence, `4.0.0-gated: applies only from
    activation (Status ACTIVE and a binding gate-ledger activation row (`AGENTS.md` Governing Decisions) that names
    section 22 and DOC-GROUNDING-DG-2); until then this paragraph has no effect
    and the rest of this contract applies unchanged.`, because "this section"
    would otherwise switch off the whole preamble section that holds the
    review-independence rule. Both exact texts are pinned in EG1. The `AGENTS.md`
    paragraph is covered by its part's section hash in the contract manifest,
    so removing or editing it is a manifest edit, visible and CODEOWNERS-owned.
    It is deliberately not added as a required sentence: that would put it in
    the pinned floor of `scripts/check-agent-contract.py` (whose test requires
    the floor to equal the manifest's sentences), and D9 would then have to edit
    that script in the activation pull request. The `AGENTS.md` header Version
    stays 2.0 (the change is insert-only and no rule requires a bump) and the
    part's `declared_by` stays `AGENT-CONTRACT-AC-1`; the added paragraph is
    recorded in the EG1 record.
  - **What section 22 states about itself (precedence and other versions).**
    These statements sit inside section 22, so they need no edit of earlier
    text. (a) Before activation section 22 has no effect. (b) From activation,
    where section 22 and an earlier section differ on a topic section 22 lists
    (the Researcher role, the pre-approval research stage, the event and
    evidence fields, the rollout obligations, and the application of section 22
    to packets approved or reviewed before activation), section 22 controls for that
    topic only. (c) Section 22 does not change the maturity states, the
    lifecycle steps 1 to 10 of section 3, the closure rules, the review
    iteration caps, any authorization rule of an earlier section or of
    `AGENTS.md`, the evidence and proof-class rules of section 7, or reviewer
    independence, and the reviewers record in the EG1 override inventory that
    no sentence of it does. The topic list in (b) is closed: adding a topic is
    a version change.
    (d) For section 22 a later standard version that is `PROPOSED` leaves the
    last activated state in force. (e) Any other change of the standard's
    Version while section 22 is gated is a `CHANGE_REQUEST` that needs a recorded
    owner decision saying whether section 22 stays gated; the activation row
    names section 22 and this packet (below), so the activation of a later
    version for another plan never turns section 22 on by itself. Because the
    rule needs that row before any version 4.0.0 or later can read `ACTIVE`, a
    later version stays `PROPOSED` until D9 (or until a `CHANGE_REQUEST`
    revises this packet's rule); that is the intended outcome, section 22
    stays gated.
  - **Not repeated.** Section 22 repeats neither the six maturity-state
    definitions nor the scaffold headings, because the adapter checker requires
    each exactly once.
  - **Section 13.1, the Effective date and packets in the `PROPOSED` window.**
    The text of standard section 13.1 stands unchanged; its effect on packets
    approved in the window is narrowed only by the listed no-retroactivity
    topic of (b), which the override inventory records: a version takes effect at the merge commit that introduces it, so
    4.0.0 is the version in force from the D1 merge, and its added obligations
    are inert until activation because section 22 opens with the gating
    sentence. This is the O47 pattern for 3.0.0, which merged `PROPOSED` and
    was activated later. Ledger row O52's wording "standard 3.0.0 remains the
    version in force" describes the state before D1 merges; from the D1 merge
    section 13.1 governs, as above. D1 writes the Effective date row as `The committer time
    of the merge commit that introduces this version (Section 13.1); the
    obligations added by Section 22 apply only from the merge commit of the
    activation pull request`. D9 replaces it with the real date, as ledger row
    O47 did for 3.0.0 (`<date> (merge of this version, <sha>, <time>; Section
    13.1)`), and writes the Status cell as `ACTIVE` followed by `activated by
    gate-ledger decision O<nn> (<date>)`. The activation merge, not the D1
    merge, is when section 22 starts to bind. Section 22 itself states, from
    activation, that a packet approved or reviewed before the activation merge
    stays under the obligations it was approved under until its next approval
    after activation, so no packet is governed retroactively. Plans written in
    the window cite 4.0.0 in their Standard version field, as the version in
    force, and say that its added obligations are gated.
  - **Insert-only commands.** The base is the merge base of the D1 pull request
    on `main`, not a fixed commit (other plans may edit the standard first).
    For the standard: `git diff --no-color --text --no-ext-diff --no-textconv -U0 <base> <candidate> -- docs/plan-and-phase-standard.md | sed -n '/^@@/,$p' | grep '^-'`
    (everything after the first hunk header is hunk content, so removed bullet
    lines, which diff as `-- text`, are not skipped; `--text` and the two
    `--no-` flags stop a `-diff` attribute or a NUL byte from hiding a change).
    The output must list exactly the Version, Status and Effective date rows
    (a positive check of three removed lines, not only "nothing else"), must
    contain no `Binary files` line, and both paths must exist at the base and
    the candidate, so an empty output from a wrong path, base or colour
    setting is a failure; the candidate must not change `.gitattributes`. For `AGENTS.md` the same command must print nothing. The
    added-lines classification: every added line of the standard is one of the
    three replacement lines (each one line, first cell unchanged) or belongs
    to section 22 or to the pointer hunk; section 22 is one contiguous block at the
    end of the file; every added block is a whole paragraph or table set off by
    blank lines, so no line is inserted inside an existing paragraph or
    wrapped sentence. The `AGENTS.md` paragraph sits as its own paragraph
    immediately before the `## Governing Decisions` heading (after the last
    bullet of "Agent Roles Are Tool-Neutral"), and the pointer hunk sits at the
    position the capability plan's Phase CS-3 names; the reviewers record both
    anchors and the partition in the EG1 record.
  - **Activation row.** A gate-ledger decision row that satisfies the
    `AGENTS.md` ledger-binding rule (a new ID appended last, no earlier row
    edited, a "Decided by" cell quoting the owner's own dated interactive
    message naming the activation) and whose Decision cell begins with the
    exact text `Activates VERIDEX-PLAN-STANDARD <version> section 22 (DOC-GROUNDING-DG-2)`,
    where `<version>` is the version being activated (4.0.0 here). The clause
    binds the row to section 22 of this packet, so a row that activates a later
    version for another plan does not turn section 22 on, and the owner states
    in the row that section 22 is being switched on. A chat message or any other
    row does not activate.
  - **Row form note.** A Decision cell that starts with bold markup (as the
    O47 row's does) fails the rule closed; the D9 drafter writes the phrase as
    plain text.
  - **The one CI rule** (in `scripts/check-build-phase-adapters.py`; stateless;
    written once in D1; it reads only the head tree: no merge base, no history,
    no modes, no hash pin). It is a total function of two files. It reads by
    position and rejects every construct where a CommonMark/GFM renderer is
    known to read the file differently from this parse; the rendering
    cross-check below holds that claim:
    1. *Document control.* In `docs/plan-and-phase-standard.md` (CRLF
       normalised to LF first; any remaining CR fails; lines are split on LF
       only) line 1 must begin with `# `, line 2 must be empty and line 3 must
       equal `## Document control` exactly (case-sensitive, no whitespace
       before or after), and no other line of the file may equal it;
       otherwise fail. The table is the lines beginning with `|` under that
       heading: blank lines are skipped only before the first `|` line, the
       table ends at the first later line that does not begin with `|`, and
       that line must be empty (or the file must end), because GFM would read a
       following pipe-less or indented line as a further row, any
       other text before the first `|` line fails, a table line containing
       `\|` fails, the first table line must be exactly the header `Field | Value` and
       the second a delimiter row (cells of `-` with optional `:` and spaces)
       with the same cell count, and cells are split on `|` after stripping
       spaces and tabs from both ends of the line and removing the leading and
       trailing pipe, each cell then trimmed of spaces and tabs only; in it there must be exactly one row
       whose first cell is `Version` and exactly one whose first cell is
       `Status`; otherwise fail. The Version cell must be a single
       backtick-quoted token matching `^[0-9]+\.[0-9]+\.[0-9]+$`; otherwise fail.
       The Status cell must start with a backtick-quoted token, which is the
       Status word. Anything later in the file (a second table, a decoy in a
       code block, a differently spelled heading such as the scaffold's
       `## Document Control`) is never read.
    2. *Below version 4.0.0* (integer tuple comparison): pass, unless any line
       of the standard is an ATX heading for section 22 (up to three spaces or
       tabs, one to six `#`, spaces or tabs, then `22.`) or the standard contains
       the text `4.0.0-gated:` or `DOC-GROUNDING-DG-2`, in which case fail (section 22 cannot exist under
       a lowered Version). The Status word is not checked.
    3. *Version 4.0.0 or later:* the Status word must be exactly `PROPOSED` or
       `ACTIVE`; otherwise fail. `PROPOSED` passes. For `ACTIVE`, in
       `docs/evidence/gate-ledger.md` (CRLF normalised; any remaining CR fails): no line may begin,
       after any indentation, with three backticks, three tildes or `<` (the
       ledger has none today), and no table line that contains `Activates VERIDEX-PLAN-STANDARD` may
       contain `\|` (an unrelated row with an escaped pipe is allowed); exactly one line must equal `## Ordering decisions`;
       and in the table under it (same table definition as step 1, with the
       header cells exactly `#`, `Date (UTC)`, `Conflict`, `Decision` and
       `Decided by` and a five-cell delimiter row), among rows with exactly five cells
       (split on `|` after removing the leading and trailing pipe) whose first
       cell matches `^O[0-9]+[a-z0-9]*$`, at least one row's fourth cell
       (Decision), trimmed, must start with `Activates VERIDEX-PLAN-STANDARD `,
       exactly the Version, then ` section 22 (DOC-GROUNDING-DG-2)`, with the
       next character a space or the end of the cell, so a row for `4.0.10`
       never satisfies `4.0.1` and a phrase followed by `.`, `,` or bold
       markup fails closed, and that row's first cell (its ID) must occur in
       exactly one row of the table (a duplicate-ID row alone never activates, and
       a fresh owner row repairs it); otherwise fail. Rows with another cell
       count are ignored (they cannot activate).
    Mutations, each of which must fail for the intended reason: Status `ACTIVE`
    without a row; a row for another version; `4.0.10` against `4.0.1`; Version
    4.1.0 `ACTIVE` with a row that lacks the section 22 clause; the phrase in the
    Conflict or Decided-by cell, in the middle of a cell, outside the table, or
    inside a code fence; any fence line in the ledger, including a forged row in
    a code block under the real heading; the row inside a second table, or a
    decoy row under an earlier, duplicated `## Ordering decisions` heading; a
    second exact `## Document control` line; a decoy table in a four-backtick
    block before the real table; a trailing space on the real heading, alone or
    with a decoy at the end closed by an info-string or over-indented fence; the
    real heading changed to `## Document Control` (capital C); an unclosed fence
    before the heading; lower-case, near-miss or prose-first Status; two Status
    rows; a malformed Version; Version 3.9.9 with a `## 22.` heading; a row with
    a stray pipe that changes the cell count; a reused row ID; the phrase
    followed by a period or bold markup; a blank line splitting the ledger table
    before the row; an extra `## Ordering decisions` heading; a lone CR before a comment opener
    or fence that hides the real heading or a ledger row (X1, X3); a line
    beginning with `<` or an HTML comment line before the ledger heading
    (X4); an escaped pipe that moves the phrase into another column (X2); a table
    without its header or delimiter row (T6), with a cut header or a
    delimiter row of the wrong width (S2); a pipe-less or indented line
    directly after either table that GFM would read as a further row (S1);
    Version 3.9.9 with the text `DOC-GROUNDING-DG-2` (S5); an
    indented decoy table or front matter before the heading (X6); Version
    3.9.9 with a tab-spaced or indented section 22 heading or with the gating
    sentence (X5); a duplicate activation-row ID (X8). These must pass:
    4.0.0 `PROPOSED` without a row; 3.0.0 `ACTIVE` without a row; CRLF line
    endings; a valid row with extra text after the clause; Version 4.1.0
    `ACTIVE` with a row that names section 22 and DG-2; Status `ACTIVE` followed
    by prose; an extra capital-C `## Document Control` heading later in the file; a fresh
    owner row repairing a duplicate-ID wedge (X8b); an unrelated ledger row
    with an escaped pipe while `ACTIVE`; an owner row with trailing spaces
    after its last pipe (S7).
    A prototype of this spec (scratch, not committed) ran 64 cases against the
    real standard and ledger with no mismatch, but it compares the rule with
    itself. D1's tests therefore include a rendering cross-check: a pinned
    CommonMark/GFM parser (`markdown-it-py` and its dependency `mdurl`, exact
    versions in `scripts/requirements-plan-tests.txt`, which is in D1's path
    list) renders the head standard and ledger. It runs in every plan-route CI
    run on the actual head files, asserting that whenever the rule passes the
    rendered document-control table's Version and Status and the rendered
    ledger's activation row equal what the rule read; it also runs for every
    mutation above. A missing parser fails the check and never skips it. The
    parser stands in for GitHub's own renderer, which is a recorded residual
    (section 15).
    *Fix-forward after a wedge.* A change that makes the rule fail on every
    plan-route pull request (a fence line or a second heading added to a
    ledger paragraph, a blank line splitting the table) is corrected by a
    forward pull request that edits only the non-row text and touches no ledger
    row; the push-to-`main` run reports it. No ledger row needs to change. A
    wedge caused by a row (two concurrent pull requests that append the same
    ID, which non-strict checks allow) cannot be fixed by editing non-row
    text, and no row may be edited: the owner appends a new activation row with
    a fresh ID, which the rule accepts. The only row-borne text the rule
    rejects is an activation-phrase row with `\|` and a lone CR anywhere in the
    ledger; a lone CR inside an existing row cannot be repaired by editing and
    needs a reviewed checker change, which is accepted because a lone CR does
    not occur in the repository's Markdown.
  - **Activation pull request (D9).** One owner-merged pull request adds the row
    and edits the standard and `AGENTS.md`, as ledger row `O47` did for 3.0.0.
    There is no intermediate state to define, because the row and the flip land
    together.
  - **Rollback is forward, and the activation row is permanent.** Reversing an
    activation is a forward pull request that restores every cell and line D9
    changed (the Status cell, the Effective date cell to its pre-activation
    text, the gating sentences in section 22 and in `AGENTS.md`, the two pins
    and the manifest hashes) and appends a superseding ledger row that names
    the activation row. It never deletes or edits a ledger row: a deleted or
    edited row would break the append-only rule of the `AGENTS.md` Governing
    Decisions section (a later edit to a row ends its standing). Reviewers
    reject any rollback pull request that touches an existing ledger row.
    Because the activation row stays in the ledger, the CI rule cannot tell a
    later re-flip to `ACTIVE` from the original activation; that is a recorded
    residual of Medium severity (section 15).
  - **Decision points for the owner at approval.** All are recorded in the
    ledger row that approves this plan, before D1 starts, because they change
    the D1 rule: (1) scope: the rule applies to every version 4.0.0 or later,
    so each future version needs its own activation row (naming section 22)
    before it can read `ACTIVE`, and that row must carry the DG-2 clause (even when the version is
    activated for another plan or after section 22 was withdrawn) or the
    version stays `PROPOSED`, which is stricter than the owner's wording
    "4.0.0"; the owner may narrow it to 4.0.0, a change to the rule's version
    test settled before D1 is built. (2) The permanent activation row: accept
    the residual, or add a second phrase `Withdraws activation of
    VERIDEX-PLAN-STANDARD <version>` to the same rule so that a later
    withdrawal row outranks an earlier activation row. Choosing (2) is not a
    one-line change: it needs a new plan revision, new rule logic, mutations
    and tests, independent reviews and a ledger decision, and it brings back
    withdrawal logic that ledger row `O52` excluded and where the closed
    packet's design failed. (3) Closing the Version off switch: step 2 of the
    rule fails a Version below 4.0.0 while a `## 22.` heading exists; the owner
    may drop that clause, which only restores the visible-diff control of
    section 15. (4) The reading of ledger row `O52`: the owner confirms that
    "standard 3.0.0 remains the version in force" describes the state before
    D1 merges and that section 13.1 governs from the D1 merge.
  - **Deliberately not built:** the multi-state standing check, the freeze
    window, the typed, blob-citing candidate, activation and withdrawal rows of
    closed revision 0.7.0, the hash-pinned Annex R and the merge-base
    derivation. The closed record's round-6 reviews found they could not be made
    sound together: counting phrases wedged the gate, a quoted phrase could
    re-activate it, the checker was judged by its own pull request's copy, the
    merge base went stale under non-strict status checks, and the Version line
    acted as an off switch. The simplified gate has none of that machinery to
    attack, and keeps the same final control as every other governance file:
    the owner reads and merges the pull request.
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
- Cutover follows D5-D9 exactly: historical dry run, manual one-Builder pilot,
  manual two-Builder independent-deliverable pilot, deterministic Orchestrator
  dry run, then optional activation (the D9 pull request). The policy merged by
  D1 stays gated (not in force) until the D9 pull request merges.
  Point of no return: none; retained evidence and its verifier remain history.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | Standard 4.0.0 and `AGENTS.md` define one Researcher role and only the planned breaking obligations, all gated; research cannot approve, decide, implement, self-review, authorize, or advance maturity; 4.0.0 is insert-only, merges `PROPOSED`, and the one CI rule rejects Status `ACTIVE` without an activation row | D1/INV1-INV6/INV11 | Specified to Coded | semantic diff; permission checklist; fabricated approval/authorization/maturity mutations; the insert-only command of section 12; the CI-rule mutations of section 12; the forward-rollback exercise of section 14.2; exact-SHA Tier 2 and security reviews | unit | every boundary present; all mutations rejected; the insert-only command lists only the Version, Status and Effective date rows and prints nothing for `AGENTS.md`; every added line of the standard is one of the three replacement lines, in section 22 or in the frozen pointer hunk; no existing table gained a row or a column and no list was renumbered; the Effective-date text, the section 13.1 handling and the no-retroactivity statement of section 12 are present and checked explicitly; the insert-only command of section 12 (with `--no-color`, `--text --no-ext-diff --no-textconv`, both paths present at base and candidate) prints exactly the three document-control rows and no `Binary files` line, and the candidate does not change `.gitattributes`; section 22 is one contiguous block at the end of the file, every added block is a whole paragraph or table, and the `AGENTS.md` paragraph and the pointer hunk sit at the anchors recorded in the EG1 record; the override inventory lists every earlier rule that section 22 modifies (section 13.1 among them, for the no-retroactivity statement), each mapped to a planned obligation, and section 22 states that it does not change the maturity states, lifecycle steps 1 to 10, closure rules, review caps, authorization rules of earlier sections or of `AGENTS.md`, the evidence and proof-class rules of section 7, or reviewer independence, and its topic list is closed; the gating sentence is present in the standard and in `AGENTS.md`, and the `AGENTS.md` part's manifest hash is refreshed; `tests/test_check_agent_contract.py` and `tests/test_build_phase_adapters.py` pass in full at the candidate, not only the scripts; no file outside the D1 path list changed; the forward rollback applied in a scratch copy leaves every ledger row byte-identical and the rule passes with Status `PROPOSED`; decision points 1 to 4 of section 12 are recorded in the approving ledger row before D1 builds; a ledger row records verified branch protection, or a scoped exception naming the exact candidate SHA, before the D1 merge; each CI-rule mutation fails for the intended reason, the rendering cross-check passes on the head files in the plan-route run, and the unmutated candidate passes; `check-build-phase-adapters.py --strict`, `check-agent-contract.py` and the plan-linter tests pass at the candidate; every manifest change maps one-to-one to a reviewed `AGENTS.md` change and no entry for unchanged text moved; the reviewers record the declared-hunk list in the EG1 record before running the isolation diff, and the standard's diff minus those declared hunks equals the capability plan's committed frozen pointer text byte for byte (it passes or fails under that plan's own EG4) | `docs/evidence/research-grounding-dg-2/eg1/` | standard, contract, packet, review or proposed decision change | `PENDING` |
| EG2 | Schema and validator accept a valid chain and reject missing research, false waiver, reorder, deletion, truncation, whole-chain rebase, sequence reuse, bad prior hash, forged/copied/replayed approval, role impersonation, stale packet/relevant input, duplicate YAML keys, aliases/tags/merge/multi-doc, BOM/CRLF/non-NFC, unknown schema, secret markers, false maturity, absolute/UNC/drive/traversal/URL file paths, symlinks/junctions/reparse points, case/Unicode collisions, malicious instruction text, incompatible official-version evidence and source disappearance | D2/INV1-INV10 | Specified to Coded | independently owned validator unit and mutation suite against exact schema/validator candidate | unit | valid fixtures pass; 100% named invalid mutations fail for intended reason; normal Builder output commit and identical import pass idempotently | `docs/evidence/research-grounding-dg-2/eg2/` | any D2 byte, dependency, canonicalization, schema or base change | `PENDING` |
| EG3 | Workflow, all active pins, CI routing, classifier and CODEOWNERS enforce D2 on every governed path; actual branch-protection/check state is verified or a scoped ledger exception records the gap and compensating exact-SHA controls | D3/INV6-INV10 | Specified to Coded | baseline/pin checks; CI/classifier suite; missing-step, rename, move, case, Unicode, nested-path and link bypass mutations; read-only GitHub settings inspection | unit | all baseline checks pass; 100% bypass mutations fail; live setting evidence or valid exception retained; no enforcement claim from CODEOWNERS text alone | `docs/evidence/research-grounding-dg-2/eg3/` | D3 bytes, pins, workflow, classifier, CODEOWNERS or repository settings change | `PENDING` |
| EG4 | Independent procedure distinguishes grounded API facts from correctness and rejects missing, stale, unofficial/poisoned, version-inapplicable, injected, authority-escalating, unsafe or falsely waived research without weakening protected tests | D4/INV1-INV6/INV10 | Coded to Verified (static) | apply procedure to every positive/negative fixture and retain checklist/findings | static | every negative rejected for intended reason; compliant case accepted only as grounding; zero protected-test weakening | `docs/reviews/research-grounding-review.md` | procedure, fixture, source-policy or protected-test change | `PENDING` |
| EG5 | Validator/schema dry-run replays one retained historical packet offline, preserves history, rejects unknown schema, and distinguishes structural replay from renewed documentation truth when the source is unavailable | D5/INV2/INV7-INV9 | Coded to Verified | clean-checkout historical dry run with pinned schema/verifier | unit | history unchanged; deterministic views; unknown major rejected; no renewed truth claim | `docs/evidence/research-grounding-dg-2/rollout/historical-dry-run/` | schema, verifier, historical fixture or canonicalization change | `PENDING` |
| EG6 | One manual Builder completes one synthetic deliverable through research, approval, build, verification and rollback without chat-only state; a normal post-approval implementation commit does not stale packet approval | D6/INV6-INV10 | Coded to Verified | clean-checkout one-Builder pilot and rollback exercise | unit | complete valid chain; exact candidate evidence; rollback passes; no credentials/live target | `docs/evidence/build-runs/<one-builder-run-id>/` | contract, harness, packet or pilot bytes change | `PENDING` |
| EG7 | Two manual Builders operate only on proven independent deliverables; collision cancels parallelism; cross-harness receivers reproduce the same chain, handoff and summaries and reject modified/omitted/stale handoff content | D7/INV7-INV10 | Coded to Verified | two-Builder, two-harness synthetic pilot with forced collision | unit | independent case passes; forced collision blocks; canonical outputs identical; every handoff tamper rejected | `docs/evidence/build-runs/<two-builder-run-id>/` | contract, harness, leases, packet or event bytes change | `PENDING` |
| EG8 | Deterministic Orchestrator dry run reproduces eligibility, assignment, stop and summary outputs and cannot accept forged authority, rewrite history, hold conflicting leases, judge findings, write implementation, or use credentials | D8/INV6-INV10 | Coded to Verified | replay identical streams plus authority, lease, rewrite and permission mutations | unit | identical outputs; all forbidden cases rejected; zero general write/credential access | `docs/evidence/build-runs/<orchestrator-dry-run-id>/` | orchestrator, routing, schema, validator or fixture change | `PENDING` |
| EG9 | D1-D8, the rollback exercise, the Evidence Manifest, exact-SHA reviews, branch-protection/exception proof and residual risks are accepted; the owner's activation pull request (row, Status, Effective date, gate removal, pins, manifest) passes the CI rule and merges; a closure record states the limitations | D9/INV1-INV11 | Verified to closure readiness | independent evidence-manifest review; the CI run on the activation pull request; closure review | static | EG1-EG8 PASS; no open material finding; rollback viable; the CI rule passes on the activation pull request and fails on its row-removed mutation; the pull request changes only the files and lines listed in D9; the forward rollback is exercised in a scratch copy of the activated tree and leaves every ledger row byte-identical; the owner's decision points of section 12 are recorded; closure record accepted | the activation pull request, its CI run and reviews, and the DG-2 closure record | any implementation, review, evidence or settings change | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

Repository owner may order rollback on conflict with the standard, review
failure, or demonstrated builder friction that defeats adoption.

### 14.2 Application and GitOps Reversal

Before activation, revert the later deliverable pull requests in reverse order
(the D4 to D8 pull requests, then the joint D2 and D3 pull request, which share
lines of the checker, its tests and the pins), then the
deliverable-1 pull request: it restores 3.0.0, the
pins, the manifest, the CI rule and its tests together, and nothing was in force.
After activation, do not `git revert` the activation pull request: that
would delete the activation ledger row, and a ledger row is never deleted or
edited. Open a forward pull request that restores every cell and line the activation
pull request changed (the Status cell, the Effective date cell, the gating
sentences in section 22 and in `AGENTS.md`, the two pins and the manifest
hashes), leaves every ledger row untouched, and appends one superseding row
that names the activation row, as the `AGENTS.md`
Governing Decisions rule provides (the CI rule is silent for `PROPOSED`).
Reviewers reject a rollback pull request that touches an existing ledger row.
Then revert the workflow additions, CI route, schemas and validator in
dependency-safe reverse order. No GitOps action exists.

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
historical verifier, in-flight runs follow §14.4, and the in-force state is as recorded before the rollback (Version 4.0.0
`PROPOSED` after a post-activation forward rollback, which section 13.1 keeps
in force with its obligations inert; 3.0.0 only if D1 itself was reverted). EG6 exercises this rollback before adoption; EG9
cannot pass without that evidence.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| A change outside the run directory depends on a library but evades trigger classification | Medium | diff/lockfile/import/manifests checks plus reviewer checklist; evaluate after first real unit | Platform Engineering | after one real-unit pilot | adoption evaluation |
| Preferred route (Context7) unavailable or removed | Low | fallback routes in §3.1; REQUIRED case with no route stops `BLOCKED` | Builder/Orchestrator | none | this plan's failure model |
| Context7 returns non-official or version-less entries | Medium | independent official-origin and source-applicability proof; otherwise `UNKNOWN` and block | Reviewer | none | EG2/EG4 review |
| Schema validates structure but cannot prove research completeness or truth | Medium | Planner and independent reviewer inspect sources, assumptions and conflicts | Planner/reviewer | none | per-plan review |
| Proposed standard 4.0.0 conflicts with another in-flight governance plan | High | `CAPABILITY-SPEC-METHOD-PLAN` is coordinated into the one 4.0.0 candidate; the agent-lessons and multi-agent governance plans (section 2) follow the first-merged-is-base rule; any other plan found touching the standard gets a rebase and semantic conflict review; `CHANGE_REQUEST` on conflict | Planner/owner | before approval | EG1 |
| Waiting for capability Phases CS-1 and CS-2 delays deliverable 1 | Medium | the owner may decouple by a recorded decision; the pointer then follows as its own reviewed revision whose version is set by the standard's change rule, and that revision's pull request bumps the `STANDARD_SHA256` pin itself | Repository owner | before deliverable 1 builds | EG1 |
| Current branch-protection settings do not enforce independent review | High | VERIFIED 2026-10-13 with a read-only `gh api` read of `main` protection (security review of 0.8.1): 0 required approvals, `strict` false, code-owner review off, last-push approval off, `enforce_admins` on, 9 required checks; the one account `veridexaicom-source` authors and merges and is the only CODEOWNER, so "the owner reads and merges" is a procedural control, not a technical one (`AGENTS.md` section 12); before the D1 pull request merges, and again before the activation pull request merges, the repository owner verifies live settings or records a scoped ledger exception naming the exact SHA, with exact-SHA compensating review | Repository owner | before D1 and before D9 | EG1/EG3/EG9 |
| Secret-pattern checks miss sensitive prose | High | synthetic/public-only pilot; human review; stop-on-discovery; never retain detected value | Security | before real-unit adoption | EG2-EG4 and adoption plan |
| Harness tool availability or output differs | Medium | normalized event fields; fallback sources; exact harness/version in evidence | Platform Engineering | none | EG4 |
| The CI rule checks only that the first table under `## Ordering decisions` has a five-cell `O` row with a unique ID whose Decision cell starts with the activation phrase; it does not check that the row is last, that no earlier row was edited, or what the Decided-by cell says, so it does not prove that the owner typed the quoted message | Medium | the owner reads the row before merging; independent review of the activation pull request; CODEOWNERS on the ledger (advisory while code-owner review is off) | Repository owner | before D9 | EG1/EG9 |
| A pull request can remove the gating sentence while Status is `PROPOSED`; the CI rule is silent for `PROPOSED` | Medium | the standard is pinned by hash and the `AGENTS.md` part is hashed in the contract manifest, so any such edit is a visible, CODEOWNERS-owned diff that review must catch; this is the accepted visible-diff limit of the contract-integrity check | Repository owner | repository lifetime | EG1 |
| The activation row is permanent, so after a withdrawal a later re-flip of Status to `ACTIVE` passes the CI rule on the old row without a new owner decision | Medium | the withdrawal is a forward pull request plus a superseding ledger row naming the activation row; a re-flip is a reviewed pull request the owner reads; the owner may add a withdrawal phrase to the same rule (decision point 2, section 12); the round-6 reviews of the closed packet rated this finding high, and it is accepted here at Medium only because the control is the owner's own merge, which is procedural (see the branch-protection row above) | Repository owner | owner decision at approval | EG9 |
| Lowering the Version row below 4.0.0 and also removing section 22 switches the CI rule off | Low | the rule fails a lowered Version while a `## 22.` heading exists (decision point 3), so the switch needs two edits; step 2 catches only the canonical spellings (a backslash-escaped or entity-encoded heading or `DOC-GROUNDING-DG-2` is not caught), which the hash pin and the visible diff cover; the standard is hash-pinned and CODEOWNERS-owned, so both are a visible diff the EG1 and EG9 reviewers read | Repository owner | repository lifetime | EG1/EG9 |
| The rendering cross-check uses markdown-it-py as a stand-in for GitHub's own renderer, so a construct that cmark-gfm reads differently is not caught by the test | Medium | the rule rejects the constructs known to differ (lone CR, `<` lines, fences, `\|` in activation rows, stray table lines) and the owner reads the rendered diff; a later plan may add a second parser | Platform Engineering | repository lifetime | EG1 |
| Non-strict status checks let two pull requests that each pass merge into a `main` state that fails (for example one flips Status with a row and another edits that row); the rule does not itself enforce append-only | Low | the push-to-`main` run reports it and a forward pull request repairs it; the same visible-diff limit as the Decided-by residual | Repository owner | repository lifetime | EG1/EG9 |
| The checker runs from the pull request's own copy, so a pull request that rewrites the rule is judged by the rewritten rule | Medium | the same limit applies to every governance validator in this repository (ledger row O47 scoped exception; the contract-integrity check's named residuals); the control is the owner's review of the pull request | Repository owner | until required reviews are enforced | EG1/EG9 |
| Retained historical validator later becomes unavailable or unsafe to execute | Medium | pin source and dependencies; isolated offline execution; migration creates successor evidence | Platform Engineering | repository lifetime | EG5/rollback |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/research-grounding-dg-1/` (closed packet `DOC-GROUNDING-DG-1`: plan reviews of revisions 0.4.0 to 0.7.0, seven rounds, Tier 2 and security) | closed packet | 0.1.0-0.7.0 | static | `51b4d99f` (plan), `e302d943` (records) | N/A | repository checkout | 2026-10-13 | 0.4.0 round: Tier 2 `gpt-6-astra`, security an unidentified Codex subagent (Tier 1 independence); coordination rounds 1-5: claude-sonnet-5-5 reviewers; round 6: claude-opus-5-5 reviewers | plan and delta reviews | plan blob `bfb57d319c288330ff420c03c13def0eac2e5f95` | repository lifetime | `FAIL` (stopped at the cap; ledger row O52) | the closed record, not evidence for this packet's gates; read it for the design that was not built |
| `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.0-2026-10-13.md` | plan review | 0.8.0 | static | `ceb1099d` | N/A | repository checkout | 2026-10-13 | Tier 2 plan reviewer (claude-opus-5-5; author claude-sonnet-5-5) | plan review | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES: 1 high, 4 medium) | stale for any later SHA; findings F1-F12 are addressed in 0.8.1 |
| Security review of revision 0.8.0 | plan review | 0.8.0 | static | `ceb1099d` | N/A | N/A | 2026-10-13 | security reviewer (claude-opus-5-5) | plan review | none | N/A | not produced: the reviewer session ended on an API rate limit (HTTP 429) before any output | no security review of 0.8.0 exists; it is repeated on 0.8.1 |
| `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.1-2026-10-13.md` | plan review | 0.8.1 | static | `8e2f6391` | N/A | repository checkout | 2026-10-13 | Tier 2 plan reviewer (claude-opus-5-5; author claude-sonnet-5-5) | plan review | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES: 2 medium) | stale for any later SHA; findings N1-N7 are addressed in 0.8.2 |
| `docs/evidence/research-grounding-dg-2/plan-review-security-0.8.1-2026-10-13.md` | plan review | 0.8.1 | static | `8e2f6391` | N/A | repository checkout | 2026-10-13 | Security-specialist reviewer (claude-opus-5-5; author claude-sonnet-5-5) | plan review | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES: 2 high, 2 medium) | stale for any later SHA; findings SR1-SR11 are addressed in 0.8.2 |
| `docs/evidence/research-grounding-dg-2/plan-review-security-0.8.2-2026-10-13.md` | plan review | 0.8.2 | static | `4a200a7d` | N/A | repository checkout | 2026-10-13 | Security-specialist reviewer (claude-opus-5-5; author claude-sonnet-5-5) | plan review | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES: 1 high, 1 medium) | stale for any later SHA; findings NR1-NR10 are addressed in 0.8.3 |
| `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.2-2026-10-13.md` | plan review | 0.8.2 | static | `4a200a7d` | N/A | repository checkout | 2026-10-13 | Tier 2 plan reviewer (claude-opus-5-5; author claude-sonnet-5-5) | plan review | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES: 2 medium) | stale for any later SHA; findings R1-R11 are addressed in 0.8.3 |
| `docs/evidence/research-grounding-dg-2/plan-review-tier2-0.8.3-2026-10-13.md` | plan review | 0.8.3 | static | `e9561648` | N/A | repository checkout | 2026-10-13 | Tier 2 plan reviewer (claude-opus-5-5; author claude-sonnet-5-5) | plan review | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES: 2 medium) | stale for any later SHA; findings T1-T7 are addressed in 0.8.4 |
| `docs/evidence/research-grounding-dg-2/plan-review-security-0.8.3-2026-10-13.md` | plan review | 0.8.3 | static | `e9561648` | N/A | repository checkout | 2026-10-13 | Security-specialist reviewer (claude-opus-5-5; author claude-sonnet-5-5) | plan review | recorded in Git | repository lifetime | `FAIL` (REQUEST CHANGES: 3 medium) | stale for any later SHA; findings S1-S8 are addressed in 0.8.4 |
| Plan 0.8.4 review records (Tier 2 and security-specialist) | plan | 0.8.4 | static | pending | N/A | repository checkout | pending | Independent reviewers (not the author's model) | plan review | pending | repository lifetime | `PENDING` | covers this revision only |
| `docs/evidence/research-grounding-dg-2/eg1/` | D1/EG1 | 0.8.4 | unit | pending | N/A | repository checkout based on `d9f07961` or later | pending | Tier 2 reviewer and security specialist | semantic/authority review; insert-only command; CI-rule mutations | pending | repository lifetime | `PENDING` | governance proof only |
| `docs/evidence/research-grounding-dg-2/eg2/` | D2/EG2 | 0.8.4 | unit | pending | N/A | CI/repository checkout | pending | Gate-Test Implementer and Verifier | validator mutation suite | pending | repository lifetime | `PENDING` | no live runtime proof |
| `docs/evidence/research-grounding-dg-2/eg3/` | D3/EG3 | 0.8.4 | static + unit | pending | N/A | CI and repository settings | pending | Verifier/reviewers | pin, routing, bypass and settings checks | pending | repository lifetime | `PENDING` | settings evidence expires on change |
| `docs/reviews/research-grounding-review.md` | D4/EG4 | 0.8.4 | static | pending | N/A | repository checkout | pending | Tier 2 reviewer and security specialist | fixture procedure | pending | repository lifetime | `PENDING` | grounding is not correctness proof |
| `docs/evidence/research-grounding-dg-2/rollout/` | D5-D8/EG5-EG8 | 0.8.4 | unit | pending | N/A | clean checkouts/named harnesses | pending | Builders, Orchestrator, Verifiers | mandatory staged rollout | pending | repository lifetime | `PENDING` | synthetic; no production behavior |
| The activation pull request, its CI run and reviews, and the DG-2 closure record | D9/EG9 | 0.8.4 | static | pending | N/A | exact accepted revision | pending | Owner and independent reviewers | CI rule run; closure review | pending | repository lifetime | `PENDING` | cannot authorize live actions |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1-EG9 pending.
- Required capability maturity: not met.
- Rollback viability: specified, not exercised.
- Residual-risk authorization: pending.
- Evidence Manifest: incomplete.
- Readiness: `OPEN`.
- Closure record: `Not yet created`.
- Closure verdict/UTC/approver: not established.
