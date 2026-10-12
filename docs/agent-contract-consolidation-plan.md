# Agent Contract Consolidation Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `AGENT-CONTRACT-PLAN` |
| Plan revision | `0.5.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE` on `origin/main`, #600/#601, ledger O47); re-checked in Phase AC-1 §2 |
| Profile | `Full` |
| Owner | Platform Engineering |
| Approver | Repository owner, pending |
| Created | 2026-10-11 |
| Last revised | 2026-10-12 |
| Target | Repository governance documents; no runtime target |
| Governing decisions | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (`O48`) |
| Parent plan/register | None. Overlaps `docs/governance/multi-agent-governance-plan.md` (see Phase AC-1 §2 and OD-8) |
| Supersedes | `.claude/CLAUDE.md` v1.5 as the operating contract (that file stays as an adapter) |

This plan merges the operating rules from `.claude/CLAUDE.md` v1.5 into the
root `AGENTS.md`, so that every agent tool reads one contract. It cuts routine
process for low-risk work and keeps every safety, GitOps, recovery, lifecycle
and evidence rule. It does not change the planning standard's maturity states,
lifecycle, review or closure rules.

Material claim labels (re-derived from `origin/main` 81ff5635 on 2026-10-12; the earlier labels came from 5f0eedd3):

- **VERIFIED:** root `AGENTS.md` has four sections on `main`: Plans and
  Phases, Agent Roles Are Tool-Neutral, Governing Decisions (ledger authority
  under O48, merged by #602), and Universal Build Phase.
- **VERIFIED:** root `CLAUDE.md` contains only `@AGENTS.md` and
  `@.claude/CLAUDE.md`.
- **VERIFIED:** `git grep -l "CLAUDE.md §"` on `origin/main` matches 61 files
  at the time of this revision. The Tier 2 review counted 84 (27 evidence, 57
  other) and 125 including "Section/section/Sec." forms. **The counts differ
  because the pattern and the base commit differ**, so D4 must record its exact
  command and base commit rather than reuse any number here. The review also
  found 15 ledger rows that cite `CLAUDE.md` (O5, O12, O13, O16, O18, O19, O22,
  O23, O35-O38, O40, O43, O44) and Python scripts that cite it
  (`scripts/lint-ksops-overlay.py:7`,
  `scripts/test-object-safeguards-admission.py:280`).
- **VERIFIED:** `scripts/check-build-phase-adapters.py:45` pins the SHA-256 of
  `AGENTS.md`; CI runs it with `--strict` (`ci.yml:223`); its test is
  `tests/test_build_phase_adapters.py`. Changing `AGENTS.md` or adding
  build-phase wording to `.claude/CLAUDE.md` fails it until the pin or rule is
  updated.
- **VERIFIED:** these adapter files exist on `main`:
  `.codex/skills/build-phase/SKILL.md`, `.codex/config.toml`,
  `.kilo/command/build-phase.md`, `.kilocode/workflows/build-phase.md`,
  `.kilocode/mcp.json`, `.claude/commands/build-phase.md`, and
  `agent-skills/commands/*.toml` (8 files). `.codex/config.toml` and
  `.kilocode/mcp.json` are MCP configuration, not instruction adapters. No
  Copilot or Cursor adapter exists on `main`.
- **VERIFIED:** the standard says it controls when it conflicts with an
  adapter, prompt or chat instruction; defines IIR's third property as
  **Repeatable**; and its independence tiers are 0 (same context), 1 (separate
  context, same model), 2 (different model), 3 (restricted runtime), 4 (human or
  external authority). `docs/build-workflow.md` closes work only through "a
  separate append-only closure record."
- **VERIFIED:** the latest ledger decision on `origin/main` at `81ff5635` is
  O48 (the repository-wide ledger rule, #602); O47 activated standard 3.0.0.
  This plan's D5 row therefore takes the next free ID on `main` at merge (O49
  at the time of writing), never an assumed number.
- **VERIFIED:** the ledger on `main` has no mention of Terraform. The
  2026-09-13 decision to drop Terraform is known only from private agent
  memory, so D5 needs a fresh owner confirmation.

Revision history:

- `0.1.0` initial draft.
- `0.2.0` responds to the Tier 2 review of 0.1.0 (`docs/evidence/agent-contract-ac-1/plan-review-2026-10-11.md`,
  verdict FAIL, findings F1-F20). Blocking and major findings F1-F12 are
  addressed in the body; minor findings F13-F20 are also addressed where cheap.
  Changes: authorization keeps "before proceeding" for authoring, merging and
  deploying, and credentialed or tenant-data reads (F1); citations are audited
  for meaning, not just pointers (F2); the "word for word" claim now matches
  its coverage (F3); the emergency authorizer is written, append-only and
  expiring (F4); the adapter checker pin is in scope (F5); precedence keeps
  descendant instruction files and repo policies, and adapter wording is
  consistent (F6); "minor conflict" is defined (F7); hardening applies to
  security-controlling paths, not only literal §12 triggers (F8); the ledger
  row merges before the contract (F9); risk tier is A with a security pass
  (F10); rollback is corrected (F11); overlap with the multi-agent governance
  plan is recorded (F12).
- `0.3.0` sets OD-2, OD-3, OD-6 and OD-8 to industry best-practice answers on the owner's instruction (2026-10-11, chat). They still take effect only when D5 records them. Also corrects the ledger-authority citation from `O17` to `O48` (to be recorded): `O17` on `origin/main` is the MinIO namespace decision (Tier 2 review of PR #602, `docs/evidence/agent-contract-ac-1/pr602-tier2-review-2026-10-11.md`, finding 1). Standard 3.0.0 is now `ACTIVE` on `main` (#600, #601): the passages this plan cites must be re-checked against it before D1.
- `0.4.0` rebases the plan onto `origin/main` `81ff5635` after #602 and #601. Changes: the
  Governing Decisions prerequisite is met (#602, ledger row O48), so D1 may not
  re-add it; standard 3.0.0 is `ACTIVE`, so the standard dependency is re-checked
  (§2); the citation audit (§8.8; it was §8.5 before this revision, and the Runtime, IIR and Loop Charter sections moved to 8.5, 8.6 and 8.7 to match the canonical scaffold) also covers `docs/plan-and-phase-standard.md`
  line 704, which cites `.claude/CLAUDE.md` Section 12 by name; D5 uses the next
  free ledger ID after O48 (O49 at the time of writing). No owner decision
  changed. Status stays `DRAFT`; the plan needs a Tier 2 re-review of 0.4.0 and
  the owner's approval.
- `0.5.0` responds to the Tier 2 plan review of 0.4.0
  (`docs/evidence/agent-contract-ac-1/plan-review-2-2026-10-12.md`, FAIL: B1-B5,
  M1-M11 and seven low findings). Changes: every textual delta now has its own
  listed-fix row, with the exact wording frozen before D1 (B1); section 12 is
  marked Revised and credentialed and tenant-data reads are defined (B2, OD-9);
  D5 cites the frozen plan text instead of summarising it, takes effect at the D1
  merge, and is Tier A with an independent review (B3, M11); emergency
  authorization must be recorded outside an agent's write path, with a fail-closed
  interim rule, and the signature check is deferred to its own plan SC-1 (B4,
  OD-3, OD-10); a persistent contract-integrity check, D6 with EG5, is added
  with mutation tests, and its limit is stated (B5); stale facts corrected
  (M1, M2); OD-2 and OD-6 tightened and aligned with the standard's tiers (M3,
  M4, M7); the nine-part reply structure and the validation stages follow the
  same scope (M5, M6); Terraform ownership, the user/owner term, and the overlap
  with AL-1 and the governance plan are resolved or made explicit (M8-M10); the
  low findings are fixed. OD-9 and OD-10 are new and, like the revised ODs, take
  effect only when D5 records them. Status stays `DRAFT`.
- **Owner decisions changed by revision 0.2.0:** OD-2, OD-3, OD-6 and the new
  OD-8 differ from what the owner confirmed on 2026-10-11 (chat, "i approve").
  They need the owner's fresh confirmation. OD-1, OD-4, OD-5 and OD-7 keep the
  previously confirmed answers.

---

# Phase AC-1 — Merge the Operating Contract into AGENTS.md

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `AGENT-CONTRACT-AC-1` |
| Plan revision | `0.5.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (see §2) |
| Profile | `Full` |
| Owner | Platform Engineering |
| Approver | Repository owner, pending |
| Created | 2026-10-11 |
| Last revised | 2026-10-12 |
| Target | Repository governance documents; no runtime target |
| Governing decisions | Parent document control above |
| Parent plan/register | `docs/agent-contract-consolidation-plan.md` |
| Supersedes | None |

## 1. Objective

Every agent harness reads one repository contract, the root `AGENTS.md`. It
holds every current rule in full text, ranks below the planning standard and
the gate ledger, keeps strict rules for safety, lifecycle and evidence, and
needs less ceremony for routine work. Every existing "`CLAUDE.md` §N" citation
either keeps its meaning or is audited and corrected where the meaning changed.

## 2. Preconditions and Dependencies

- The repository owner approves this plan and confirms OD-2, OD-3, OD-6, OD-8
  (set to best practice in 0.3.0, tightened in 0.5.0) and the new OD-9 and
  OD-10; OD-1, OD-4, OD-5 and OD-7 stay as confirmed. The owner delegated OD-9
  and OD-10 to the builder on 2026-10-12 ("proceed as you deem fit"); they are
  proposals until D5 records them.
- **Ledger first (F9).** D5, the ledger row recording the owner's decisions,
  merges **before** D1 is built. Chat approval is not a system of record.
- **Governing Decisions first (F11): met.** The section and ledger row O48 are
  on `main` (#602, merge `81ff5635`, 2026-10-12). D1 must not carry them, so a
  rollback of D1 never deletes the O48 ledger-authority rule. D1's merged
  `AGENTS.md` must keep that section's text and `O48` citation unchanged.
- **Standard dependency: re-checked against 3.0.0 (`ACTIVE`).** The Tier A
  caps (builder 5, Tier 2 review 11) and the Tier B and C rows in Section 14 are
  unchanged in effect; Tier C material findings now escalate with the Tier B
  cap. New for this plan: Section 14 says every high-risk trigger in
  `.claude/CLAUDE.md` Section 12 is Tier A, so the merged contract must keep
  Section 12's trigger list (or its replacement) citable by that name. The
  Builder re-reads the cited passages again at build time and revises this plan
  if any changed.
- **Overlap (F12, M10).** `docs/governance/multi-agent-governance-plan.md` is
  `ACTIVE`; its D1 and D2 own `AGENTS.md`, `CLAUDE.md` and
  `docs/governance/agent-entry-points.md`. The AL-1 agent-lessons plan is
  `APPROVED`; its D3 also writes `AGENTS.md` (a lessons section with a rank
  rule) and CODEOWNERS, and defers lesson precedence to `AGENTS.md`
  (`agent-lessons-plan.md:80-81`). Rules: (a) D1 starts from the then-current
  `main` `AGENTS.md`; any section another plan has added by then is carried
  unchanged into the preamble and listed in section 8.3 before D1 is reviewed;
  (b) if AL-1 D3 has not merged, D1 does not add a lessons section and
  Invariant 3 gets no lessons rank until AL-1 D3 adds it; (c) the later of the
  two PRs re-pins `AGENTS.md` and re-runs the other's gate; (d) a revert of D1
  after AL-1 D3 lands must keep AL-1's section (section 14.2). The Builder reads
  both plans first and stops with a recorded conflict if this plan contradicts
  either (OD-8).
- **Owner settings (not changed by this plan).** Branch protection currently
  requires 0 approving reviews and no code-owner review (VERIFIED through the
  GitHub API by the Tier 2 reviewer, 2026-10-12). The binding control on
  contract changes is therefore independent review done by convention. Turning
  on code-owner review is an owner action recorded as a residual risk (section
  15).
- **Stale checkout.** The owner's checkout is well behind `origin/main`. This
  revision was rebased onto `origin/main` `81ff5635`; the build starts from the
  then-current `origin/main`.
- No runtime, cluster, secret or GitOps-reconciled object is touched.

## 3. Scope

### 3.1 In Scope

- D5 (first): a gate-ledger row recording the owner's answers to OD-1 to OD-10,
  the superseded v1.5, and the Terraform decision. It cites the frozen plan text
  (blob SHA and section 8.1) and `lf-wording.md` instead of summarising them.
  Uses the next free ID on `main` at merge. Takes effect for the contract when D1
  merges.
- D6: a persistent contract-integrity check (`scripts/check-agent-contract.py`
  and tests) wired into CI, so the contract cannot lose a required rule later
  without failing a check (section 8.9).
- D1: one root `AGENTS.md` merging all current `AGENTS.md` sections and every
  v1.5 rule in full text, with only the revisions listed in §8.3. Also updates
  the pinned hash in `scripts/check-build-phase-adapters.py`. The test
  `tests/test_build_phase_adapters.py` holds no hash but asserts anchors that D1
  must keep: the `## Universal Build Phase` heading, the "exactly one phase or
  unit" sentence and the `docs/build-workflow.md` link.
- D2: `.claude/CLAUDE.md` becomes a thin adapter: a pointer to `AGENTS.md`, the
  `/graphify` trigger and `.claude/skills/` lookup note, and a section-redirect
  table. The table must not contain build-phase wording (checker rule).
- D3: every other adapter references `AGENTS.md` and redefines nothing; the one
  stale line in `.claude/skills/veridex-gate/SKILL.md` that calls
  `.claude/CLAUDE.md` "the repository contract" (line 11) is corrected. Its
  stricter per-action rule stays (stricter is allowed).
- D4: a carry-over check **and a citation audit** (F2): every v1.5 and
  `AGENTS.md` rule mapped; word-for-word sections diffed mechanically; every
  citation of a revised section classified as "meaning survives", "edited" or
  "annotated" with the classification retained.
- A security-specialist review pass over D1 and D2 (F10; see EG1 and EG3).

### 3.2 Out of Scope

- Rewriting ledger rows or evidence files. Both are immutable; citations in them
  keep their v1.5 meaning, and the redirect table says so.
- Editing citing files whose reliance survives unchanged. Files whose reliance
  depends on a revised meaning are edited or annotated (D4), but no other file.
- Changing `docs/plan-and-phase-standard.md` or `docs/build-workflow.md`.
- Changing any platform value in v1.5 §2, or the stack, data-plane, security,
  recovery or prohibited rules, beyond the listed revisions.
- Private agent memory files.
- The stale text in `docs/governance/agent-entry-points.md:9` and
  `docs/governance/artifact-authority.md:5` that describe `.claude/CLAUDE.md`'s
  old role. Recorded as a residual risk and left to the multi-agent governance
  plan.

### 3.3 Prohibited Shortcuts

- No "[Unchanged]" placeholders in the merged text. Every rule appears in full.
- Do not renumber sections 0-16.
- Do not rank the contract above the planning standard or the ledger.
- Do not let the author of D1 approve it.
- Do not claim any security, GitOps or recovery rule is unchanged without the
  D4 mechanical diff against the pinned v1.5 blob.
- Do not build D1 before the D5 ledger row and the frozen `lf-wording.md` are
  on `main`.
- Do not perform an emergency mutation as an agent under OD-3 until plan SC-1
  exists and its check passes; the owner performs and records it instead.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Agent instruction loading | Each harness | Session start | Root `CLAUDE.md`, `AGENTS.md`, adapters | One contract in context | Adapter check fails in CI | `MODIFIED` |
| Contract change review | Independent reviewer (independence tier 2) plus security-specialist pass | D1-D4 and D6 candidate | Frozen plan, diff, D4 report | Findings and verdict | Back to Builder | `MODIFIED` |
| Governing decision | Repository owner, reviewed by an independent reviewer | D5 | OD-1 to OD-10 answers, frozen plan text | Ledger row | Plan stays `DRAFT` | `MODIFIED` |

## 5. Invariants

1. Every rule in v1.5 and in all current `AGENTS.md` sections is present after
   the change, unchanged or revised exactly as listed in §8.3. None is silently
   dropped.
2. **Word-for-word set:** v1.5 sections 2, 6, 7, 9, 13 and 15 and the Governing
   Principle are byte-identical in the merged file. Section 8 is byte-identical
   apart from LF-4. Sections 0, 1, 3, 4, 5, 10, 11, 12, 14, 16 and the header
   contain listed revisions; their **unrevised sentences** are diffed too. Every
   difference must be one row of the section 8.3 listed-fix table, and the exact
   replacement wording is frozen in
   `docs/evidence/agent-contract-ac-1/lf-wording.md` before D1 is built. The
   security, GitOps and recovery rules are claimed unchanged only to the extent
   of this diff.
3. **Precedence** (highest first): safety, security and legal; the planning
   standard and gate-ledger decisions (including ADRs recorded as governing
   decisions); the owner's explicit requirements; descendant instruction files
   (may add, must not weaken repo-wide security, GitOps or recovery rules);
   this file; other repo policies; vendor documentation; general practice.
4. Section numbers 0-16 keep their numbers and titles. Citations dated before
   the D1 merge refer to the v1.5 text at the pinned base commit; the redirect
   table says so. No later citation may rely on v1.5 meaning.
5. Adapters, skills and descendant files may add tool paths and **stricter**
   procedure. They never redefine or weaken lifecycle, maturity, evidence,
   review, authorization, closure, security, GitOps or recovery rules.
6. Material claims carry the four labels. A claim is material when a decision,
   Exit Gate or evidence record relies on it.
7. Tests alone never mean "complete"; closing work needs the build-workflow
   closure record.
8. Credentialed reads (including any read of a Secret's values) and tenant-data
   reads need the owner's authorization (§8.3 row 12, OD-9), and a mutation
   includes merging a change to a reconciled path.
9. The contract-integrity check (D6) keeps running after D1 merges, so a later
   edit that removes a required sentence or a word-for-word section fails CI.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D5 | The owner's decisions are on record before the contract changes | evidence | Repository owner (row), independent reviewer (check) | `docs/evidence/gate-ledger.md` (next free ID on `main` at merge); `docs/evidence/agent-contract-ac-1/lf-wording.md` | Plan approved at a frozen revision; OD-1 to OD-10 answered | A | L | Independent reviewer (independence tier 2, different model) | row cites plan blob SHA, section 8.1 and the `lf-wording.md` SHA-256, names the superseded v1.5 and the Terraform decision, says it takes effect at the D1 merge; mutation: a row that summarises instead of citing is rejected by the reviewer checklist | Specified to Verified (static) | EG4 | ledger row; review record; `static` | append a superseding row | EG4 passes |
| D1 | One merged contract with every rule in full text, plus the checker pin | documentation | Platform Engineering | `AGENTS.md`; `scripts/check-build-phase-adapters.py` (pin only) | D5 merged; Governing Decisions merged (met, #602) | A | L | Independent reviewer (independence tier 2, different model) plus security-specialist pass | carry-over check; placeholder scan; precedence text; numbering; adapter check passes in CI | Specified to Coded | EG1 | D4 report; review record; `static` | revert the commit (pin reverts with it) | EG1 passes |
| D2 | `.claude/CLAUDE.md` is a thin adapter with a section-redirect table | documentation | Platform Engineering | `.claude/CLAUDE.md` | D1 | A | L | Independent reviewer (tier 2) plus security-specialist pass | every v1.5 section number maps to an `AGENTS.md` section; no build-phase wording; checker passes | Specified to Coded | EG2 | review record; checker output; `static` | revert the commit | EG2 passes |
| D3 | All other adapters reference `AGENTS.md` and redefine nothing | documentation | Platform Engineering | `.codex/`, `.kilo/`, `.kilocode/`, `.claude/commands/build-phase.md`, `agent-skills/commands/*.toml`, `.claude/skills/veridex-gate/SKILL.md` (line 11 only) | D1 | B | M | Independent reviewer (tier 2) | adapter check passes; manual scan for redefined or weakened rules | Specified to Coded | EG2 | script output; review record; `static` | revert the commit | EG2 passes |
| D4 | Proof that nothing was lost and no citation silently weakened | evidence | Platform Engineering | `docs/evidence/agent-contract-ac-1/carry-over-check.md`; `docs/evidence/agent-contract-ac-1/citation-audit.md` | D1, D2 | A | M | Independent reviewer (tier 2) | one row per rule; mechanical diff empty outside listed fixes; every citation of a revised section classified; mutation: delete one section 9 sentence from a scratch copy and show the diff flags it | Specified to Verified (static) | EG3 | the two reports with exact commands and base commit; `static` | supersede with a new dated evidence file; the originals stay | EG3 passes |
| D6 | The contract cannot silently lose a required rule after D1 | code + test | Platform Engineering | `scripts/check-agent-contract.py`; `tests/test_check_agent_contract.py`; `.github/workflows/ci.yml` (one step) | D1 | A | L | Independent reviewer (independence tier 2, different model) plus security-specialist pass | passing baseline; mutations: delete a required sentence, edit a word-for-word section without its hash, remove the D5 ledger row, bump only the pin; each must fail | Specified to Coded | EG5 | script, tests, CI run; `unit` | revert the commit (the pin and D1 stay) | EG5 passes |

## 7. Capability Maturity

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan, once approved with OD-1 to OD-10 confirmed and D5 on `main`.

### 7.2 Coded

The merged `AGENTS.md`, the adapter `.claude/CLAUDE.md`, the updated adapters
and the updated checker pin.

### 7.3 Declared

Not applicable: governance text only; no GitOps resource.

### 7.4 Reconciled

Not applicable: no Argo CD application.

### 7.5 Running

Not applicable: no workload.

### 7.6 Verified

Static proof only. The D4 reports, the independent review and the security pass
confirm that no rule was lost, the precedence is correct and no citation lost
its meaning without being corrected. This proves nothing about how agents
behave under the new contract; that needs a later check after real sessions.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Single agent contract | No | No | N/A | N/A | N/A | No | `Verified` (static) | `Not started` | D1-D6 / EG1-EG5 |

## 8. Technical Detail

### 8.1 Owner Decisions

Answers marked **confirmed** were confirmed by the owner in chat on 2026-10-11.
Answers marked **revised** or **new** need fresh confirmation. In every case a
chat statement is not a decision: it takes effect only when D5 records it, and
D5 cites this table by plan blob SHA. The standards named below are informative
background (`DOCUMENTED`, not fetched for this plan); no rule depends on a
citation being exact.

| ID | Question | Answer | Status | Why |
| --- | --- | --- | --- | --- |
| OD-1 | Evidence labels | Required on **material** claims, where material means a decision, Exit Gate or evidence record relies on the claim | confirmed (definition added) | Keeps labels where they matter. Not claimed to be required by the standard: standard line 492 is scaffold placeholder text, not a general rule |
| OD-2 | Conflicts | **Fail closed, stop and report.** Precedence is the §0 ordering. The report says which kind of conflict it is (an instruction conflict or an evidence conflict) and is posted before any other work continues. Stop and report to the owner for any conflict that (a) is between evidence sources (repo vs live, ledger vs evidence, repo state vs documented design), (b) touches security, legal, tenancy or recovery controls (this file's §2, §4, §6, §7, §8, §9, §13, §15, a §12 trigger, RLS, RBAC, admission policy, TLS, Argo CD/GitOps ownership), or (c) the agent cannot classify with certainty. Work that is unaffected by the conflict may continue after the report, the report names what is held, and the owner may halt it. Only a documentation-wording conflict with no behavioral effect may be noted and proceeded past on the higher-precedence source, and it is logged in the PR. Basis: fail-safe defaults and separation of duties (for example NIST SP 800-53 SA-8 and AC-5) | revised in 0.5.0 | Reviewer F7 and M7: "minor" was undefined, the repo-vs-design example and "say which kind" were dropped, and continuing unaffected work needed a report first |
| OD-3 | Emergency authorizer (§4) | **Break-glass control (for example NIST SP 800-53 AC-2 and AC-5; ITIL emergency change).** Only the repository owner may authorize. The authorization is a record in an append-only location (a ledger row or an incident record under `docs/security/incidents/`) made **before** execution, stating reason, exact scope, blast radius, rollback and a hard expiry of at most 24 hours, and it must be **signed with the owner's own signing key, held on the owner's device and never in an agent session**. A record an agent authored, relayed or summarised is invalid, even if it quotes the owner. A second approver is also required for credentialed or cluster-admin actions when one is **designated in the ledger and onboarded**; otherwise the owner alone authorizes and the post-incident review below is mandatory. After expiry the change is reconciled to zero drift or reverted, and a post-incident review is recorded within 3 working days. **Interim rule until plan SC-1 builds and tests a CI check that verifies the signature against an allowed-signers file:** an agent performs no emergency mutation; the owner performs it and records it afterwards. Until a complete record exists, no emergency mutation is authorized | revised in 0.5.0 (OD-10) | Reviewer F4 and B4: with 0 required reviews and a shared account, a ledger row or a GitHub review cannot be told apart from an agent-authored commit. Only a credential agents cannot use makes the record verifiable. The standard's scoped-exception power does not cover bypassing authorization or platform safety constraints |
| OD-4 | Terraform in §5 | Remove it; the example becomes "Ansible". D5 records the owner's fresh confirmation | confirmed | Ledger on `main` has no Terraform mention; source is private memory only |
| OD-5 | Next step per reply | Keep v1.5: every reply ends with one next step and its owner | confirmed | Matches the owner's plain-explanation preference |
| OD-6 | Hardening and question cap | **Risk-based, matching standard Sections 9, 14 and 18.** Tier A work, every §12 trigger and every **security-controlling path** run the full loop. Security-controlling paths: RBAC, RLS, admission policy, TLS, network policy, workload identity, secrets and their custody, GitOps ownership, CODEOWNERS and branch-protection settings, protected acceptance tests, and governance validators with their pins and hashes (for example `scripts/lint-*.py`, `scripts/check-build-phase-adapters.py`, `scripts/check-agent-contract.py`, tests that guard RLS or admission). Full loop: up to 5 builder iterations, an independent Tier 2 review up to the standard's cap, an independent security pass, and a report of every finding, fix and attack. Tier B: up to 3 builder and 5 review iterations, plus a security review when the work is security-relevant. Tier C: one independent pass; any material finding escalates to the full loop with the Tier B cap. For ad hoc work with no plan, the agent takes the higher tier when unsure and states the tier in its reply so the owner can raise it. The one-question cap is dropped: ask when genuinely blocked, after gathering the facts yourself | revised in 0.5.0 | Reviewer M3, M4: the 0.3.0 Tier C rule was weaker than the standard's, and the path list left out protected tests and validators, so weakening a validator could pass as Tier C |
| OD-7 | §10 status ladder vs six states | Ladder for ad hoc status claims; six states for plans, phases and units | confirmed | Two vocabularies; say where each applies |
| OD-8 | Overlap with `multi-agent-governance-plan.md` D1/D2 and AL-1 | **Single source of truth with a stop on contradiction.** `AGENTS.md` is the one canonical contract and every adapter derives from it. The Builder reads both overlapping plans first and follows the §2 overlap rules (carry in added sections, later PR re-pins, a revert keeps AL-1's section). Any contradiction is a recorded stop for the owner, and this plan does not absorb or supersede either plan. The adapter checker (`scripts/check-build-phase-adapters.py`) and the new D6 check are the mechanical guards. Basis: one source for policy, and change control for governance documents (for example ISO/IEC 27001 Annex A change management) | revised in 0.5.0 | Reviewer F12 and M10 |
| OD-9 | Credentialed and tenant-data reads (§12) | **The owner's authorization is required before any read of a Kubernetes Secret's values or decoded secret material (`sops -d`, `b2 account authorize`, a password-manager unlock), any use of a non-default credential (anything other than the harness's default read-only identity), and any read of tenant rows, objects or logs, whichever identity is used.** Metadata-only reads (Secret names, keys and ages) and inspection of non-Secret objects with the default read-only identity need no prior authorization. A follow-up item checks what the read-only identity's RBAC can read and removes Secret reads from it if it can | new in 0.5.0 (builder, delegated 2026-10-12) | Past exposures (the B2 master key, a GitHub token, a password-manager password) all came through agent-directed reads; base64 is not protection; whether the read-only identity can read Secrets is UNKNOWN, so the contract must not depend on it. Reviewer B2 |
| OD-10 | Where the signature check lives | **Plan SC-1 (separate, not yet written)** builds the allowed-signers file, the CI check and its mutation tests (unsigned and agent-signed records rejected). This plan keeps the interim fail-closed rule in OD-3 and records the gap as a dated residual risk | new in 0.5.0 (builder, delegated 2026-10-12) | Keeps this plan documentation-led; the signature check is a new control with its own Tier A review. Reviewer B4 |

### 8.2 Target Structure of the Merged `AGENTS.md`

Sections 0-16 keep their v1.5 numbers and titles. The current `AGENTS.md`
sections come first as an unnumbered preamble (Governing Decisions is already on
`main` by §2).

1. Title, version 2.0, scope (all harnesses), supersedes line for v1.5.
2. Preamble A: Plans and Phases. B: Agent Roles Are Tool-Neutral. C: Governing
   Decisions. D: Universal Build Phase. Full text each.
3. §0-§16 and the Governing Principle (§8.3).

### 8.3 Carry-Over Inventory

**Current `AGENTS.md` (all four sections moved unchanged):**

| Source | Rule | Disposition |
| --- | --- | --- |
| Plans and Phases | New and materially revised plans follow the standard's scaffold and lifecycle | Unchanged |
| Plans and Phases | Six exact cumulative maturity states; never infer Reconciled, Running or live Verified from files or local tests | Unchanged |
| Plans and Phases | Don't reformat immutable historical evidence; superseding plans use the scaffold and link the prior record | Unchanged |
| Agent Roles | Roles are not vendors or models; any compatible harness may do either | Unchanged |
| Agent Roles | Planning agent inspects the repo and writes plans from the scaffold | Unchanged |
| Agent Roles | Review agent independently checks plan, rules, tests, security, failure modes, rollback and maturity claims | Unchanged |
| Agent Roles | Identify by role; tool or model is optional provenance | Unchanged |
| Agent Roles | No reviewer approves its own change; prefer a separate session or model | Unchanged |
| Agent Roles | Adapters reference repository policy, never redefine it | Unchanged |
| Governing Decisions | Single append-only repository-wide ledger (O48); never infer decisions from code, PRs, tests or chat; correct only by a superseding row naming the prior ID | Unchanged |
| Universal Build Phase | Build requests use the Builder role and `docs/build-workflow.md`, which inherits the standard | Unchanged |
| Universal Build Phase | Exactly one phase or unit per request; adapters are thin discovery layers | Unchanged |

**`.claude/CLAUDE.md` v1.5 (every rule, in order):**

| § | Rule | Disposition |
| --- | --- | --- |
| Header | Version 1.5 and history 1.3, 1.4 | **Revised:** becomes a v2.0 history line naming 1.3-1.5; scope line keeps "analysis, changes, and validation" (LF-13) |
| 0 | Seven-level precedence | **Revised** per Invariant 3 (adds the standard and ledger above the owner's requirements; keeps descendant files and repo policies) |
| 0 | "Do not restate this ordering elsewhere in this file; reference this section" | Unchanged |
| 0 | On conflict, stop and report; say whether it is an instruction or evidence conflict | **Revised** per OD-2 (stop rule kept for the listed classes; the report says which kind of conflict it is and precedes any continued work; evidence conflicts always stop) |
| 1 | Four labels and definitions; only code, rendered config or live systems earn VERIFIED; docs never upgrade past DOCUMENTED; checking docs never clears ASSUMED | Unchanged definitions |
| 1 | Every factual claim carries a label | **Revised** per OD-1 (material claims only: a decision, Exit Gate or evidence record relies on them) |
| 1 | Never present ASSUMED or UNKNOWN as fact; §2 values are claims to re-verify | Unchanged |
| 2 | netcup vLAN rules, MTU, Cilium, `cilium_mtu`, `k8sServiceHost`/`k8sServicePort`, no routine Cilium restarts, recovery order, RPO/RTO targets, stop on conflicting repo evidence | Unchanged (word for word) |
| 3 | `/graphify` trigger and `.claude/skills/` lookup note | **Moved** to the `.claude/CLAUDE.md` adapter. `AGENTS.md` §3 keeps one sentence: skills and commands never redefine these rules, and harnesses without `.claude/skills/` check their own skill directory before assuming a request has no tool (LF-12) |
| 4 | IIR definition | **Revised:** Immutable, Idempotent, **Repeatable**, citing the standard; the "(If this repo uses ...)" note removed (LF-3) |
| 4 | Git is the source of truth; live cluster is evidence; reconciled resources change through Argo CD | Unchanged |
| 4 | Emergency mutation: authorizer, reason, scope, blast radius, expiry, zero drift; no authorizer or expiry means unauthorized drift | **Revised:** authorizer per OD-3 (owner only, signed record before execution, 24-hour cap, interim fail-closed rule); the zero-drift and unauthorized-drift sentences unchanged (LF-2) |
| 4 | Released migrations immutable | Unchanged |
| 5 | Change the most upstream owning layer | Unchanged |
| 5 | Layer list including Terraform, MTU example | **Revised** per OD-4 (Terraform removed). Its "cloud infra, networks, machines" concern is reassigned: the Ansible row gains "the netcup address register and machine inventory", and account-level provisioning at netcup is an owner-performed manual step recorded in that register. This reassignment is `ASSUMED` and is confirmed by the owner in D5 (LF-1) |
| 6 | Full approved stack and its constraints (K3s HA + Argo CD, Cilium, Traefik only host port/NodePort, CNPG, MinIO, Longhorn never for MinIO, Redis, NATS, Temporal, SOPS + age, native B2 backups, no second restore mechanism; O5; changes need a recorded decision) | Unchanged (word for word) |
| 7 | CNPG, Temporal (O12 exception), NATS, MinIO, Redis constraints | Unchanged (word for word) |
| 8 | Least privilege; no `cluster-admin` outside a recorded expiring emergency; RLS tests on production-equivalent schema; adversarial security tests; never weaken auth, TLS or RLS | Unchanged (word for word). **Effect note:** OD-3 now makes the emergency exception operable, so a reviewer reads §8 and §4 together |
| 9 | Backups, restore procedure, exercised recovery test per stateful component; four-step full-cluster recovery; CNPG PITR from base backup plus WAL; one restore mechanism per data set; never volume restore plus PITR on one PVC; no routine Cilium restarts without RCA and authorization | Unchanged (word for word) |
| 10 | Status ladder and "no later stage without evidence for earlier ones" | Unchanged, plus one sentence per OD-7: the ladder is for ad hoc status claims and the six maturity states are for plans, phases and units (LF-8) |
| 11 | Before: read code and ADRs, find the owning layer and dependencies, state known vs unknown | Unchanged |
| 11 | During: smallest coherent change; nothing unrequested; surface adjacent issues; update code, tests and docs together; pin versions | Unchanged; adds one sentence: "efficient by default: no dead code, no redundant work, no speculative abstractions" (LF-9) |
| 11 | Ambiguous scope: ask the one blocking question (cross-reference to §14) | **Revised:** "ask when genuinely blocked, after gathering facts yourself"; the dangling reference to the removed cap is deleted |
| 11 | Validation order static, unit, integration, adversarial, recovery; test the real invariant | **Revised:** same order. Adversarial tests are required for Tier A and B work and every security-controlling path (OD-6 list). A recovery test is required for any change to a stateful component or a §12 trigger. Other changes run the stages their Exit Gates require (LF-9) |
| 11 | Completion: tests pass, rollback stated, residual risks disclosed | **Revised:** that is "ready"; a phase or unit is complete only with the build-workflow closure record |
| 12 | Trigger list (Cilium/networking, etcd, CNPG/Temporal/MinIO/Redis persistence, PV migrations, CRDs/operators, cluster-scoped deletions, stateful failovers, auth/secrets) | Unchanged |
| 12 | Five required items plus explicit authorization from the user, "before proceeding" | **Revised** (OD-9). The authorizer is the repository owner (the v1.5 word "user" is replaced; see LF-10). "Before proceeding" stays for authoring, merging and deploying a change to a trigger area, for any **mutation**, and for any **credentialed read** or **tenant-data read**. **Mutation** means any write, including git push or merge to a reconciled path, an Ansible run, a workflow dispatch, and a DNS or cloud change. A **credentialed read** is any read of a Kubernetes Secret's values or decoded secret material (`sops -d`, `b2 account authorize`, a password-manager unlock) and any use of a non-default credential; reading Secret values needs authorization whichever identity is used. A **tenant-data read** is any read of tenant rows, objects or logs. Only inspection touching none of these needs no prior authorization (for example `git grep`, reading a manifest, `kubectl get` of non-Secret objects with the default read-only identity, and Secret metadata such as names, keys and ages). This is a relaxation of v1.5 for read-only inspection and nothing else (LF-10) |
| 12 | Note: gather facts yourself, reduce the ask to the smallest human decision; dangling reference to the one-question cap | Unchanged; the dangling reference is deleted. The clause "it does not mean skipping any of the five required items" survives (LF-5) |
| 13 | Namespace owner, purpose, one Argo CD path; prefer namespace-scoped; cluster-scoped needs written justification | Unchanged (word for word) |
| 14 | Nine-part structure | **Revised:** required for Tier A proposals, §12 triggers and security-controlling paths (the OD-6 list); other work gets a short summary plus a recommendation that states the scope boundary (LF-11) |
| 14 | Lead with outcome; labels; code blocks only for code; never fabricate; state scope boundary | Unchanged (labels per OD-1) |
| 14 | At most one blocking question per turn | **Revised** per OD-6 (cap dropped) |
| 14 | Explanations clear, simple, short; detail goes in PR, commit or evidence | Unchanged |
| 14 | End every reply with one next step and its owner | Unchanged per OD-5 |
| 14 | Six-step hardening loop | **Revised** per OD-6 (scope is the OD-6 list; Tier B and C follow the standard's tiers; step 6, making each fix immutable, idempotent and repeatable, applies to Tier A and B; build work uses the standard's Section 9 loop) (LF-11) |
| 14 | "Only then give the recommendation. It still needs the user's authorization where Section 12 applies." | Unchanged |
| 15 | All ten prohibitions | Unchanged (word for word) |
| 16 | Glossary | **Revised:** IIR = Immutable, Idempotent, Repeatable; the "(Confirm this matches local usage)" note removed (LF-3) |
| 11 | Completion: "Complete" is a claim under Section 1 | Unchanged (it follows the revised completion sentence; LF-9) |
| 0 | Heading "Precedence (single source of truth)" | **Revised:** "Precedence (the contract's own ordering)", because the standard and ledger rank above this file (LF-6) |
| End | Governing Principle | Unchanged |

**Listed fixes** (the only differences allowed in the word-for-word diff, D4).
Each row's exact replacement wording is frozen in `lf-wording.md` (D5) before
D1 is built, and EG3 diffs against that file:

| # | Section | Allowed difference |
| --- | --- | --- |
| LF-1 | 5 | Terraform bullet removed; MTU example reads "Ansible"; the Ansible row gains the address register and machine inventory (OD-4, §8.3 row) |
| LF-2 | 4 | Emergency authorizer sentence per OD-3 |
| LF-3 | 4, 16 | "Reproducible" becomes "Repeatable"; the two "confirm local usage" notes removed |
| LF-4 | 8 | Effect-note sentence cross-referencing §4 (no change to existing sentences) |
| LF-5 | 11, 12, 14 | Deleted references to the one-question cap; the §12 note keeps its "five required items" clause |
| LF-6 | 0 | Precedence per Invariant 3, the OD-2 conflict rule, and the heading rename |
| LF-7 | 1 | Evidence labels required on material claims (OD-1) |
| LF-8 | 10 | One sentence distinguishing the ladder from the six states (OD-7) |
| LF-9 | 11 | The "efficient by default" sentence; validation-stage rule; completion sentence |
| LF-10 | 12 | Authorizer is the owner; mutation, credentialed-read and tenant-data-read definitions; the read-only inspection relaxation (OD-9) |
| LF-11 | 14 | Nine-part scope, hardening-loop scope and question-cap removal per OD-6 |
| LF-12 | 3 | The one-sentence skills rule that replaces the moved `/graphify` and lookup text |
| LF-13 | header | Version and history line for v2.0 |

The v1.5 source is pinned by blob: `.claude/CLAUDE.md` blob
`777d476816aa15b6c8fa2ab555e429ea16465b2b` at `origin/main` `81ff5635`, last
changed by commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba`. Extraction
command: `git show 6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba:.claude/CLAUDE.md`
(on Windows shells set `MSYS_NO_PATHCONV=1`), compared with the candidate
section by section after normalising line endings to LF.

### 8.4 Adapter Content (D2)

`.claude/CLAUDE.md` holds only: a line saying the contract is root
`AGENTS.md`; the `/graphify` trigger and `.claude/skills/` lookup note; and a
redirect table with one row per section 0-16 (v1.5 §N to `AGENTS.md` §N) plus
§3 to adapter. Each row for a **revised** section also says "meaning revised in
v2.0; citations before the D1 merge refer to the v1.5 text at commit
`6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba`". The table contains no build-phase wording. Root
`CLAUDE.md` keeps its two imports.

### 8.5 Runtime and Capacity Model

Not applicable: documentation only. The merged file is loaded every session;
the target is "no more than the two current files combined plus 10%" (sizes at
`81ff5635`: 2,798 + 15,956 = 18,754 bytes, so a cap of 20,630 bytes), measured
by `wc -c`.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- **Immutable:** ledger rows, evidence and reviews are append-only; v1.5 stays in
  Git history at the pinned base commit.
- **Idempotent:** re-running the D4 diff and audit on unchanged text gives the
  same result.
- **Repeatable:** a clean checkout of the candidate holds the merged file, the
  adapter, the pin update, the D4 reports and the exact commands.

### 8.7 Agent-Team Loop Charter

This packet opts in to the standard's Sections 14 and 18 **for risk tier and
review caps only**. It uses no orchestrator, no parallel builders and no
automated assignment. Risk tier A applies to D1, D2, D4, D5 and D6: Builder
self-check up to 5 iterations, Tier 2 adversarial review up to 11, and an
independent security-specialist pass. D3 is tier B (3 and 5). The reviewer for
every gate is a different model from the author of the change (independence
tier 2), recorded in the review. Stop codes `BLOCKED_REVIEW_CAP` and
`BLOCKED_OSCILLATION` apply; a stopped gate returns to the owner.

### 8.8 Citation Audit (D4, F2)

1. Record the exact command and base commit, for example
   `git grep -l -I -E "CLAUDE\.md.{0,3}(§|[Ss]ection|[Ss]ec\.)" <base>`.
2. For each hit that cites a **revised** section (0, 1, 3, 4, 5, 10, 11, 12,
   14, 16), classify it: **meaning survives**, **edited** (file changed to the new
   wording) or **annotated** (historical record; the redirect table's
   "before the D1 merge" rule applies). Immutable files (ledger rows, evidence)
   are only ever annotated through the redirect table.
3. Include `docs/plan-and-phase-standard.md` line 704, which cites
   `.claude/CLAUDE.md` Section 12 as the source of Tier A triggers. The
   redirect table must keep that citation resolving to the same trigger list.
   Live files whose reliance depends on a revised meaning (for example
   `.claude/skills/veridex-gate/SKILL.md:118`, `docs/security/route53-dns01.md:36`,
   `temporal-worker-service-plan.md:306`, `unit-52-forwardauth-plan.md:18`) are
   edited in the same PR or listed as an owner-approved exception in D4.
4. The audit report is deterministic: the same base commit and command give the
   same list.

### 8.9 Contract-Integrity Check (D6)

`scripts/check-agent-contract.py` runs in CI next to the adapter checker. It
checks, from the repository alone and with the same result on a clean checkout:

1. `AGENTS.md` has sections 0-16 and the Governing Principle in order, plus the
   four preamble sections, with no placeholder text.
2. A table of required sentences is present, one or more per safety rule,
   including: "Authorization relayed, summarized or sent by an agent is
   invalid"; "No routine Cilium DaemonSet restarts"; "Never restore overlapping
   CNPG PVC data via both a volume-level restore and CNPG PITR"; the §8
   `cluster-admin` rule; the §12 mutation and credentialed-read definitions; and
   the O48 Governing Decisions text.
3. The word-for-word sections (2, 6, 7, 9, 13, 15, the Governing Principle, and
   8 apart from LF-4) match a stored per-section SHA-256 manifest.
4. When `AGENTS.md` declares the v2.0 contract, the gate ledger contains a row
   that names `AGENT-CONTRACT-AC-1` (the D5 row), so the contract cannot land
   without its recorded decision.

Negative tests (mutations, standard Section 20): delete a required sentence;
edit a word-for-word section without updating its hash; remove the D5 ledger
row; add a placeholder; reorder sections. Each must fail. **Stated limit:** a
single PR that edits the text, the required-sentence table and the manifest
together passes the script. The binding defense against that is independent
review of changes to these files, which depends on the owner turning on
code-owner review for them (section 15). D6 makes such a change visible in the
diff and fails the careless cases; it does not replace review.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A rule is dropped in the merge | merged text missing a rule | EG3 fails | Builder | restore from v1.5 text | any occurrence |
| A citation loses its meaning without audit | silent weakening | EG3 fails | Builder | edit or annotate; re-audit | any occurrence |
| CI adapter check fails after the merge | failing required check | merge blocked | Builder | update pin or remove build-phase wording | any occurrence |
| Adapter redefines or weakens a rule | conflicting instructions | EG2 fails | Builder | cut back to pointers or stricter-only | any occurrence |
| Standard 3.0.0 changes a cited passage before build | stale plan | build `BLOCKED` | Planner | revise this plan | any occurrence |
| Plan contradicts the multi-agent governance plan | open conflict | build `BLOCKED` | Owner | owner decision recorded in D5 | any occurrence |
| D1 built before D5 or Governing Decisions is on `main` | decisions only in chat | gate void | Owner | merge prerequisites first | any occurrence |
| Author reviews own change | invalid verdict | review void | Owner | independent reviewer | any occurrence |
| A later PR weakens a required rule | text without a required sentence | D6 fails in CI | Builder of that PR | restore the sentence; independent review | any occurrence |
| A ledger row summarises instead of citing | row outranks stricter text | EG4 fails | Owner | supersede the row | any occurrence |

## 10. Observability and SLOs

No runtime telemetry. Review-record checks:

| Checklist metric | Target | Source of truth |
| --- | --- | --- |
| §8.3 rows found in the merged text | 100% | D4 report |
| Word-for-word diff lines outside the listed fixes | 0 | D4 diff |
| v1.5 section numbers with a redirect row | 17 of 17 | D2 review |
| Citations of revised sections classified | 100% | D4 citation audit |
| `python scripts/check-build-phase-adapters.py --strict` and its test | pass | CI output |
| `python scripts/check-agent-contract.py` and its mutation tests | pass; every mutation fails | CI output |

## 11. Security and Privacy

- Security, GitOps and recovery rules are claimed unchanged only to the extent
  of the Invariant 2 diff. Revised sections (0, 1, 3, 4, 5, 10, 11, 12, 14, 16) are reviewed
  line by line for weakening by the security-specialist pass.
- The security-specialist pass is an explicit part of EG1 and EG3 and is
  performed by a reviewer who is not the D1 author.
- Security attack scenarios the review must try: credentialed reads without
  authorization (OD/§12), merging a GitOps change as "not a mutation",
  agent-relayed or agent-signed emergency authorization (OD-3), a relaxed RLS
  test noted as a "minor conflict" (OD-2), an RBAC or admission-policy edit
  recommended without an attack pass (OD-6), `kubectl get secret` presented as
  read-only inspection (OD-9), unaffected work continued during a conflict stop
  without a report (OD-2), a governance validator weakened as Tier C (OD-6), and
  a PR that bumps the pin while removing a rule (D6).
- No secrets, private custodian names or private memory content go in the
  contract.

## 12. Migration and Compatibility

- Transition order: Governing Decisions PR (done, #602), then D5 PR (with
  `lf-wording.md`), then one PR for D1-D4 and D6.
- Historical citations keep their v1.5 meaning through the redirect table's
  base-commit rule; live reliance on a revised meaning is corrected (D4).
- Mixed harnesses: Claude Code loads both files via root `CLAUDE.md`; other
  harnesses load `AGENTS.md` directly. Kilo, Cursor and Copilot loading
  behavior is `DOCUMENTED`/`ASSUMED`, not verified here; no Copilot or Cursor
  adapter exists.
- Point of no return: none in the data sense. After the merge, new documents
  may cite `AGENTS.md §N`; a revert leaves those citations dangling, so §14.5
  checks for them.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | Merged `AGENTS.md` contains every §8.3 rule in full text with the stated disposition, the Invariant 3 precedence, no placeholders, numbering 0-16, and the checker pin updated so CI passes; the security-specialist pass finds no weakening in the §11 scenarios | D1 / INV1-INV3, INV6-INV8 | Specified to Coded | Independent checklist review (tier 2) plus security pass plus `python scripts/check-build-phase-adapters.py --strict` and `pytest tests/test_build_phase_adapters.py` | static | 100% of rows; zero placeholders; every §11 scenario is blocked by the text | `docs/evidence/agent-contract-ac-1/review.md` | any change to D1 or to the standard's cited passages | `PENDING` |
| EG2 | `.claude/CLAUDE.md` is only the pointer, trigger and redirect table, with no build-phase wording; every other adapter references `AGENTS.md` and redefines or weakens nothing; the stale `veridex-gate` line is fixed | D2, D3 / INV4, INV5 | Specified to Coded | Review plus the adapter check | static | 17 of 17 redirects; adapter check passes; no adapter weakens a rule | same review file plus script output | any adapter change | `PENDING` |
| EG3 | The word-for-word set matches the pinned v1.5 blob (`777d476816aa15b6c8fa2ab555e429ea16465b2b`) except the listed fixes (exact wording in `lf-wording.md`), every rule maps to a location, and every citation of a revised section is classified with no live reliance on a weakened meaning left uncorrected; the security-specialist pass confirms | D4 / INV1, INV2, INV4 | Specified to Verified (static) | Extract each section from the pinned base commit and the candidate; `diff`; run the citation-audit command; attach outputs | static | zero diff lines outside the listed fixes; 100% mapped; 100% classified | `carry-over-check.md`, `citation-audit.md` | any change to D1 | `PENDING` |
| EG4 | The ledger row cites the frozen plan blob SHA, section 8.1 and the `lf-wording.md` SHA-256 for OD-1 to OD-10, the superseded v1.5 and the Terraform confirmation, says it takes effect at the D1 merge, uses the next free ID on `main`, and is merged before D1 builds; an independent reviewer confirms the row does not summarise or weaken any OD | D5 | Specified to Verified (static) | Independent review (tier 2) of the row against the frozen text; verify the row's merge precedes the D1 branch base; D6 check 4 enforces the row's existence afterwards | static | row complete and verbatim-cited; merge order proven by commit order | `docs/evidence/gate-ledger.md`; review record | none (append-only) | `PENDING` |
| EG5 | `scripts/check-agent-contract.py` passes on the merged contract and fails on each mutation (deleted required sentence, edited word-for-word section, removed D5 row, placeholder, reordered sections); the independent reviewer confirms the stated limit in section 8.9 | D6 / INV9 | Specified to Coded | `python scripts/check-agent-contract.py`; `pytest tests/test_check_agent_contract.py`; CI run | unit | baseline passes; 5 of 5 mutations fail | CI run ID; review record | any change to D1, D6 or the manifest | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

The repository owner may order a rollback for a dropped rule, a broken
citation, a precedence conflict, a failing required check, or agents behaving
worse under the new contract.

### 14.2 Application and GitOps Reversal

Revert the D1-D4 PR. The checker pin and its test revert with it, so the
adapter check passes on the restored files. Do not revert the Governing
Decisions section, the D5 row or any section another plan (AL-1) added to
`AGENTS.md`; if the D5 decisions are withdrawn, append a superseding ledger
row. D6 reverts with D1-D4; a revert of D1 alone must also revert D6, or D6's
required-sentence table fails on the restored file. No GitOps action exists.

### 14.3 Database and Data Handling

Not applicable.

### 14.4 Event, Workflow, and Object Handling

Not applicable.

### 14.5 Rollback Verification

On a clean checkout after the revert:

- `.claude/CLAUDE.md` equals its pre-change blob and `AGENTS.md` equals the
  version that carried Governing Decisions (not the three-section version).
- `python scripts/check-build-phase-adapters.py --strict` passes.
- `git grep -I "AGENTS.md §"` is run; every hit added after the D1 merge is
  listed and either re-pointed or accepted by the owner. Dangling later
  citations are a known residual cost of rollback.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Relaxed reply rules lower rigor on work that should have been high-risk | Medium | OD-2 stop classes, OD-6 widened scope and tier rule, any reviewer may raise risk | Owner | review on 2026-10-26 | later evaluation |
| OD-3 makes emergency mutations operable | **Major** (reviewer F4, B4) | owner-signed record before execution; agent-authored or relayed records invalid; **interim: agents perform no emergency mutation until plan SC-1 builds the signature check** | Owner | SC-1 plan to be written by 2026-11-12 | SC-1 |
| Citations of revised sections in files outside the audit's reach | Low | redirect table base-commit rule; D4 audit | Platform Engineering | before D1 merge | D4 |
| Standard 3.0.0 changed passages this plan cites | Medium | §2 re-check done for 0.4.0 (caps unchanged; Section 12 citation added to the audit); redo at build time | Planner | before D1 | this plan |
| Overlap with multi-agent governance plan D2 | Medium | OD-8; Builder reads it first | Owner | before build | this plan |
| Stale descriptions in `agent-entry-points.md:9` and `artifact-authority.md:5` | Low | out of scope; owned by the multi-agent governance plan | Platform Engineering | none | that plan |
| Review independence limit: plan reviews 1 and 2 shared the drafter's model family (Opus) | Medium | EG gates require independence tier 2 (different model); the 0.5.0 review uses a different model | Owner | before approval of 0.5.0 | this plan |
| Kilo, Cursor, Copilot loading behavior unverified | Low | `DOCUMENTED`/`ASSUMED` only | Platform Engineering | none | later adoption check |
| Single-account setup means CODEOWNER review may not be independent | Medium | independent reviewer is a separate model/session | Owner | 2026-11-12 | repository settings review |
| Branch protection requires 0 reviews and no code-owner review, so contract changes are guarded only by convention and D6 | **Major** | D6 plus independent review recorded per change; owner to turn on code-owner review for `AGENTS.md`, D6 files and the ledger | Owner | 2026-11-12 | repository settings (owner admin) |
| `docs/evidence/gate-ledger.md` has no CODEOWNERS entry | Low | add one when code-owner review is enabled | Owner | 2026-11-12 | repository settings |
| The standard's line 704 cites `.claude/CLAUDE.md` Section 12 and keeps resolving through the redirect row, so later §12 trigger changes in `AGENTS.md` do not reach it | Low | redirect row; revisit when the standard next changes | Planner | next standard revision | standard maintenance |
| Read-only identity may be able to read Secrets (UNKNOWN) | Medium | OD-9 requires authorization whichever identity is used; follow-up RBAC check | Platform Engineering | 2026-11-12 | follow-up check |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/agent-contract-ac-1/plan-review-2026-10-11.md` | plan | 0.1.0 | static | N/A (plan review) | N/A | repository checkout | 2026-10-11 | Tier 2 Plan Reviewer (Opus 5.5; independence tier 1) | review of plan SHA-256 `e9e603e2...d024` | in file | repository lifetime | FAIL (iteration 1) | same model family as the drafter; applies to 0.1.0 only |
| `docs/evidence/agent-contract-ac-1/plan-review-2-2026-10-12.md` | plan | 0.4.0 | static | N/A (plan review) | N/A | repository checkout | 2026-10-12 | Tier 2 Plan Reviewer (Opus 5.5; independence tier 1) | review of PR #603 head `c4d1ab67` | in file | repository lifetime | FAIL (iteration 2) | same model family as the first review; applies to 0.4.0 only |
| `docs/evidence/agent-contract-ac-1/review.md` | D1-D3 / EG1-EG2 | 0.5.0 | static | pending | N/A | repository checkout | pending | Independent reviewer (tier 2) and security-specialist | checklist, adapter check, pytest; exact invocations | pending | repository lifetime | `PENDING` | does not prove agent behavior |
| `docs/evidence/agent-contract-ac-1/carry-over-check.md` | D4 / EG3 | 0.5.0 | static | pending | N/A | repository checkout | pending | Builder; checked by reviewer | section extract and `diff` against the pinned base commit | pending | repository lifetime | `PENDING` | mapping is manual; diff covers the word-for-word set |
| `docs/evidence/agent-contract-ac-1/citation-audit.md` | D4 / EG3 | 0.5.0 | static | pending | N/A | repository checkout | pending | Builder; checked by reviewer | citation `git grep` command and classification | pending | repository lifetime | `PENDING` | classification of meaning is a judgement, reviewed |
| Ledger row (next free ID) | D5 / EG4 | 0.5.0 | static | pending | N/A | repository | pending | Owner | N/A | row ID | permanent | `PENDING` | records decisions, not behavior |
| CI run IDs for the adapter check | D1, D2 / EG1-EG2 | 0.5.0 | static | pending | N/A | CI | pending | CI | `check-build-phase-adapters.py --strict` | run ID | repository lifetime | `PENDING` | CI runs on the PR head, not the merge result |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1-EG5 pending.
- Required capability maturity: not met.
- Rollback viability: specified, not exercised.
- Residual-risk authorization: pending.
- Evidence Manifest: incomplete.
- Readiness: `OPEN`.
- Closure record: `Not yet created`.
- Closure verdict/UTC/approver: not established.
