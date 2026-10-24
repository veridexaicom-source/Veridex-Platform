# Plan Standard 8.0.0 Activation Plan (core scope)

Revision history:

- 1.0.0 (2026-10-23 18:20 UTC, head `5c898642`): first revision.
- 1.1.0 (2026-10-23 19:24 UTC): Planner revision 1 of 2; answers plan review pass 1 (records `plan-review-pass1-adversarial-2026-10-23.md`, RF-1 to RF-19, and `plan-review-pass1-security-2026-10-23.md`, SF-1 to SF-14); adds PD-8 to PD-10, D.PS8.10, EG.PS8.10 and EG.PS8.11, and restates the options of PD-3 because RF-3 makes the plan-time check unconditional. Amended at 19:28 UTC, before any review or approval, for the owner's stated PD-5 choice (option B rewritten, option D added, timeline, R-9, Review Manifest); nothing else changed.
- 1.2.0 (2026-10-23 20:17 UTC): only closes PD-1 to PD-10 under the owner-decisions record `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` (PD-5 under ledger row O128); changes nothing else.
- 2.0.0 (2026-10-23 20:28 UTC): only brings status wording in line with the closed decisions PD-1 to PD-10, the bound ledger row O128 and the approved revision 1.1.0; changes no deliverable, Exit Gate, invariant, risk rating or rule.
- 3.0.0 (2026-10-24 12:15 UTC): only carries owner decision PD-11 (record `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-24-backup.md`, superseding PD-2): withdraws D.PS8.8 and EG.PS8.8, drops the plan-store backup requirement from D.PS8.1, D.PS8.2, D.PS8.6 and D.PS8.9 and from EG.PS8.6, adds R-10 proposed for acceptance, and brings status wording up to date; changes no other deliverable, Exit Gate, invariant or risk rating.

Revision 1.1.0 is approved by the owner's typed message (record `docs/evidence/plan-standard-v8-activation/owner-approval-2026-10-23-rev1.1.0.md`, plan commit `ed52a381`, under ledger row O128), and revision 2.0.0 likewise (record `owner-approval-2026-10-23-rev2.0.0.md`, plan commit `54560679`, under row O129); both records were merged in pull request 743. Revision 3.0.0 carries owner decision PD-11 and is not approved. The build is in progress on local branches; nothing of it is merged. The draft rules stay at local commit `08c40268` on branch `docs/standard-docs-tier-c-draft`, unedited; every fix to their text is a bundle deliverable below.

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID and revision | `VERIDEX-PLAN-STANDARD-8-ACTIVATION` revision 3.0.0 |
| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |
| Owner / approver | Platform Engineering / repository owner. The plan is reviewed and approved under standard 7.0.0, which is in force: the owner's typed message recorded in an approval record, published by the owner's merge (`AGENTS.md`, Plan approvals and review counts). The activation itself binds only by the owner's merge of the activation pull request (standard Section 12) |
| Planner / model | Planner, Claude Code subagent spawned by session 1c28703b-3be1-4309-8c57-4e2eee8000ac / `claude-opus-5-5` (Claude Opus 5.5) |
| Created / revised | 2026-10-23 18:14 UTC / 2026-10-24 12:15 UTC |
| Target | GitHub repository veridexaicom-source/Veridex-Platform (repository files and CI) and the local plan store repository; no cluster or host target |
| Ledger rows / parent / ID registry | `docs/evidence/gate-ledger.md` rows O89, O90, O112, O113, O121, O124, O126, O127, O128 (bound; pull request 744, merged 2026-10-23 19:55 UTC), O129 (bound; pull request 745, merged 2026-10-23 20:37 UTC); parent: none; registry: `docs/plans/veridex-plan-standard-8-activation-id-registry.yaml` |
| Supersedes | None |

Planner provenance: revisions 1.0.0 and 1.1.0 were planned in Claude Code session cbc7fa6f-10a8-4e3d-931d-1763287cc07e. That session's first turn ran on `claude-sonnet-5-5` and only replied that the model was wrong; it read and wrote nothing. Every planning step of revisions 1.0.0 and 1.1.0 ran on `claude-opus-5-5` (pass 1 confirmed this for 1.0.0, record attack A3). Revisions 1.2.0, 2.0.0 and 3.0.0 were each written by a separate Planner subagent on `claude-opus-5-5`, spawned by Claude Code session 1c28703b-3be1-4309-8c57-4e2eee8000ac; none of these subagents has a session ID of its own on record.

## Decisions

### Open Decisions

None open.

### Closed Decisions

| ID | Decision | Chosen option | Decided by / binding record | Closed (UTC) |
| --- | --- | --- | --- | --- |
| PD-1 | Are recovery, restore and incident runbooks Tier B or Tier C for plan review? | Option A | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-2 | How is the plan store backed up? | Option A | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-3 | Is Tier C eligibility checked by a machine? | Option B | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-4 | Where does the plan-store check live? | Option A | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-5 | Does activation go ahead if the independent reviews are not finished by 2026-10-30? | Option B | Repository owner / ledger row O128 in `docs/evidence/gate-ledger.md`, pull request 744, merge commit `41d3ebe640417a81716d4522dfa6e4e17e0936f6` | 2026-10-23 19:55 UTC |
| PD-6 | How is a plan-store approval shown to come from the owner? | Option C | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-7 | How is a plan already in this repository approved when it is revised after activation? | Option A | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-8 | Are the bare-assent and relayed-text sentences removed from the plan-approval rule? | Option A | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-9 | Does Tier C apply to build review of repository process documents, or to plan review only? | Option A | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-10 | What tier do security and authorization documents get for plan review? | Option A | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-23.md` | 2026-10-23 20:07 UTC |
| PD-11 | Is the plan store backed up in this activation? | No: D.PS8.8 and EG.PS8.8 removed; a store approval counts without a backup; supersedes PD-2 Option A | Repository owner / `docs/evidence/plan-standard-v8-activation/owner-decisions-2026-10-24-backup.md` | 2026-10-24 12:05 UTC |

## 1. Objective

Plan standard 8.0.0 (core scope) is active, through one owner-merged activation pull request whose rules, validators and aligned documents agree, with plan-store approvals machine-checked against a CI-visible anchor. The store is not backed up in this activation (PD-11; R-10).

The core scope is exactly five changes from 7.0.0: (1) Tier C plan review for documentation-only plans, with runbooks Tier B (PD-1 A), every file under `docs/security/` Tier A (PD-10 A), the Tier A exclusion list kept, and Tier C for plan review only, process documents keeping Tier B build review (PD-9 A); (2) Claude Opus 5.5 preferred, not required, as Planner model; (3) a local plan store for new plans, review records and approval records, with plan references in build pull requests and ledger rows kept in this repository; (4) the bare-assent and relayed-text sentences of the plan-approval rule replaced by one short sentence that a bare assent, or text relayed by another session, agent, tool or file, is not an approval (PD-8 A), with `AGENTS.md` Section 4 rule (2) and Section 16 unchanged; (5) the monthly activation limit dropped.

## 2. Preconditions and Dependencies

| Dependency | Required state | Evidence | Today |
| --- | --- | --- | --- |
| Row O127 (monthly-limit exception) | Binding before the activation merge; its text unchanged | Merged in PR #742, main `66647b7b` | VERIFIED: binding; expires 2026-10-31 23:59 UTC |
| Draft rules | Commit `08c40268`, input only; the Builder copies it and applies Section 8.1 | Local branch `docs/standard-docs-tier-c-draft` | VERIFIED: unpushed; its archive copy equals the 7.0.0 blob `e300f106` |
| Plan store | Git repository on branch `main` | `9e0a5695` | VERIFIED: one commit, no remote, no approval records |
| This plan's approval | Approval record under 7.0.0, owner-merged; under PD-5 B, the owner's exception row binds first | `docs/evidence/plan-standard-v8-activation/`; the exception row | Exception rows O128 and O129 bound (pull requests 744 and 745, merged 2026-10-23 19:55 and 20:37 UTC). Revisions 1.1.0 and 2.0.0 approved, records `owner-approval-2026-10-23-rev1.1.0.md` and `owner-approval-2026-10-23-rev2.0.0.md`, merged in pull request 743 (2026-10-23 20:43 UTC). Revision 3.0.0 not approved; it has no review pass, so its approval needs its own owner exception row (PD-11 record), not yet proposed |
| Decisions PD-1 to PD-11 | PD-1 to PD-11 closed | Decisions | Closed: PD-5 at 2026-10-23 19:55 UTC under row O128; PD-1 to PD-4 and PD-6 to PD-10 at 2026-10-23 20:07 UTC under `owner-decisions-2026-10-23.md`; PD-11, which supersedes PD-2, at 2026-10-24 12:05 UTC under `owner-decisions-2026-10-24-backup.md` |
| Owner steps | `.github/` push OK, merges | Execution authorization preflight | Not requested |
| PR #741 (quoted-paths test) | Merged, or the bundle's local test run shows the failure predates it | PR #741 | Open; VERIFIED in no workflow, so not a CI blocker |
| Plan PR merge method | Merge commit, so the reviewed SHA stays reachable from main | `scripts/check-plan-approval.py` | VERIFIED: #740 and #742 used merge commits |

Timeline (UTC). Pass 1 ran on 2026-10-23 (both REQUEST CHANGES). The owner chose PD-5 B and row O128 bound at 19:55 UTC, so no pass 2 or 3 runs. The owner approved 1.1.0 at 19:59 UTC and closed PD-1 to PD-10 by 20:07 UTC. Revisions 1.2.0 and 2.0.0 change only decision and status wording; row O129 bound at 20:37 UTC and the owner approved 2.0.0 at 20:38 UTC. On 2026-10-24 at 12:05 UTC the owner closed PD-11 (no store backup for now); revision 3.0.0 carries it and needs its own approval. The bundle (nine deliverables, `.github/` changes, a separate gate-test session) is built by about 2026-10-28. Build review follows: a first Full Context Review and security pass, fixes, then a final fresh Full Context Review and security pass that re-verify every RF and SF fix (EG.PS8.9), by about 2026-10-30. The owner merges before 2026-10-31 23:59:00 UTC, when O127 expires. Still tight: a first-time-clean bundle within about four days. A slip past O127 costs days, not a month.

## 3. Scope

### 3.1 In Scope

Deliverables D.PS8.1 to D.PS8.7, D.PS8.9 and D.PS8.10 (Section 6; D.PS8.8 is withdrawn under PD-11), built in one activation pull request (standard Section 12), with the text fixes of Section 8.1.

### 3.2 Out of Scope

WITHDRAWN status, evidence validity windows, provenance fields, iteration definitions, and any other rule not in the five core changes. Any change to `AGENTS.md` Section 4 rule (2) or Section 16, the maturity states, build-review caps, the packet scaffold's structure, branch protection, read access to the store for cloud sessions or CI (SF-14), a backup, restore runbook or restore drill for the store (PD-11; R-10), or any live system. Hook hardening of the owner's own checkouts of this repository (SF-3 note) is a separate follow-up.

### 3.3 Prohibited Shortcuts

No agent merges the activation pull request, an approval record pull request or an index pull request. The Builder never authors or edits a protected gate test. No pin moves except in the change that edits the pinned file. No committed plan-store history is rewritten; every change, including an updated owner report, is a new commit. The Builder reads an approved plan only from git objects, never from a working tree.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository and plan-store files only |
| Security | Yes | Changes the approval control, validators, pins, CODEOWNERS, workflows and the manifest: security-controlling paths (`AGENTS.md` Section 14), so Tier A |
| Tenancy | No | No tenant data; the store check scans for secrets (D.PS8.6) |
| Migration | No | No schema; document transition is in Section 12 |
| Stateful work and recovery | Yes | The plan store becomes the record of plans and approvals. Under PD-11 it has no backup, restore runbook or restore drill in this activation; its loss is residual risk R-10, proposed for acceptance |
| Section 12 trigger | No | No trigger area. Store read access for CI or cloud sessions would be one and is out of scope. Owner actions are listed in the preflight |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Plan storage and revision | Planner | A new plan or revision | Template | Plan-store commit | Plan review finding | `MODIFIED` |
| Tier C plan review | Reviewer | A documentation-only plan whose declared paths pass D.PS8.10 | Plan, declared paths | One-pass verdict, or escalation to Tier B | Owner report | `NEW` |
| Plan approval in the store | Owner, recorded by the agent | Owner's typed message | Plan-store commit | Approval record and, under PD-6 C, an owner-merged index row | Check failure; no build | `MODIFIED` |
| Plan-store check | Builder at preflight; CI runs its tests | Build preflight | Store path, this repository's main | Pass or named failures | Build blocked | `NEW` |
| Build pull-request check | CI | Every pull request | Body, base commit, diff | Pass or named failure | Required check failure | `MODIFIED` |
| Standard activation limit | Owner | Activation pull request | Ledger | None after 8.0.0 | N/A | `RETIRED` |

## 5. Invariants

1. A plan-store approval is accepted only if its plan blob, SHA-256, revision and times match the plan in git objects at a commit reachable from the store's `refs/heads/main`, read with replace objects, grafts and alternates excluded, and, under PD-6 C, match an index row on this repository's main.
2. No session approves its own plan, and no agent merges an approval record, an index row or the activation pull request.
3. A plan whose declared or actual paths touch a Tier A or Tier B path of D.PS8.10 is never approved or built as Tier C (EG.PS8.6 at plan time; EG.PS8.7 at build time, under PD-3 B).
4. Every deterministic rule the standard adds has a validator with a passing baseline and a failing mutation before activation, and every 7.0.0 validator entry that the five changes do not retire stays word for word.
5. Records approved under 7.0.0 stay checked and valid; history is never rewritten; plan-store review records are add-only.
6. Before the owner's merge the 7.0.0 text has authority, after it the 8.0.0 text; a packet keeps the version it was approved under (standard Section 12).

## 6. Deliverables

All deliverables land in one activation pull request, Tier A, owner-merged; evidence goes to `docs/evidence/plan-standard-v8-activation/`. Each piece of evidence is valid for the exact candidate SHA until a revalidation trigger in Section 13 fires.

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.PS8.1 | Standard 8.0.0, Status `ACTIVE`, with the Section 8.1 fixes and closed PD outcomes; 7.0.0 archive copy | Platform Engineering; `docs/plan-and-phase-standard.md`, `docs/archive/plan-and-phase-standard-7.0.0.md` | PD-1, PD-6 to PD-11 | Tier A; owner merge | Reviewer (static) | Archive blob equality; table and text assertions | Specified to Verified | EG.PS8.1, EG.PS8.10 | `eg1-standard.md`; static | Archive content-addressed | Close the PR before merge; Section 14 after | EG.PS8.1 `PASS` |
| D.PS8.2 | Every document that restates a changed rule agrees with 8.0.0 | `AGENTS.md`; `docs/build-workflow.md` (version 1.2, new Revised time, Owner row); template and profile `-v6`; `docs/plans/README.md`; `docs/templates/plan-approval-record.md` (both record kinds; Risk tier and Declared paths fields); `docs/evidence/ledger-pending/README.md`; `agent-skills/docs/agents.md`; `docs/working-app-build-guide.md`; `.github/PULL_REQUEST_TEMPLATE.md` (Plan reference, Risk tier, Approval date); `.github/CODEOWNERS` (index and tier path file) | D.PS8.1 | Tier A; owner merge; `.github/` push needs the owner first | Gate-test session | Retired and required lists of Section 8.1, run by the validator | Specified to Verified | EG.PS8.2 | `eg2-restatement-audit.md`; static | Lists are fixed and re-runnable | As D.PS8.1 | EG.PS8.2 `PASS` |
| D.PS8.3 | Bundle validator and adapter pins describe the 8.0.0 bundle and fail closed; retired text cannot return | `scripts/validate-plan-standard-v6.py`, `scripts/check-build-phase-adapters.py`, their tests | D.PS8.1, D.PS8.2, D.PS8.9, D.PS8.10 | Tier A; security-controlling; owner merge (row O121) | Gate-test session | Baseline, frozen 7.0.0 entries, mutations of EG.PS8.3 | Specified to Verified | EG.PS8.3, EG.PS8.10 | `eg3-validator.md`; unit | Pins move only with the pinned file | As D.PS8.1 | EG.PS8.3 `PASS` |
| D.PS8.4 | The plan lint accepts any declared model ID and rejects a missing one; skips the 7.0.0 archive; an option lints a named file as a plan wherever it lives, with the revision rules read from a named git repository through hardened git calls | `scripts/lint-plan-template.py`, `tests/test_lint_plan_template.py` | D.PS8.1 | Tier A; owner merge | Gate-test session | Cases of EG.PS8.4 | Specified to Verified | EG.PS8.4 | `eg4-plan-lint.md`; unit | Deterministic, offline | As D.PS8.1 | EG.PS8.4 `PASS` |
| D.PS8.5 | The contract manifest matches the changed `AGENTS.md` parts and names the activation row; all 44 required sentences stay | `docs/governance/agent-contract-manifest.json`; `tests/test_check_agent_contract.py` | D.PS8.2, D.PS8.9 | Tier A; owner merge | Gate-test session | Contract check, frozen sentences, mutations | Specified to Verified | EG.PS8.5 | `eg5-contract.md`; unit | `--write-manifest` is deterministic | As D.PS8.1 | EG.PS8.5 `PASS` |
| D.PS8.6 | Plan-store approvals are machine-checked as Section 8.3 specifies; in-repo records stay checked as today; the status "proposed for acceptance" is accepted in owner reports (standard Section 7 wording) | Per PD-4; default `scripts/check-plan-approval.py` and `tests/test_check_plan_approval.py`; `scripts/lint-secret-register.py` (its key patterns moved into one shared function, behaviour and CI step unchanged) | D.PS8.1, D.PS8.4, D.PS8.10, PD-4, PD-7, PD-8, PD-11 | Tier A; owner merge | Gate-test session | Fixture stores built in a temporary folder | Specified to Verified | EG.PS8.6 | `eg6-store-check.md`; unit | Read-only; hardened git; store path is an argument | As D.PS8.1 | EG.PS8.6 `PASS` |
| D.PS8.7 | Build pull requests: plan reference, tier and approval date present and well formed (unconditional); under PD-6 C the reference matches an index row read at the base commit; under PD-3 B the diff stays inside a Tier C plan's declared paths; both workflows pass the base commit | `scripts/lint-pr-governance.py` and tests; `.github/workflows/ci.yml`, `.github/workflows/pr-governance.yml` (full history, base SHA); `docs/evidence/plan-store-approvals.md` | D.PS8.6, D.PS8.10, PD-3, PD-6 | Tier A; owner merge; `.github/` push needs the owner first | Gate-test session | Cases of EG.PS8.7 | Specified to Verified | EG.PS8.7 | `eg7-pr-checks.md`; unit | Deterministic; reads git objects only | As D.PS8.1 | EG.PS8.7 `PASS` |
| D.PS8.9 | The binding activation row with the content of Section 6.1, appended after every row on main | `docs/evidence/gate-ledger.md` | D.PS8.1 (row text drafted before D.PS8.3 and D.PS8.5 pin it) | Tier A; owner-only merge | Reviewer (static) | Pinned by D.PS8.3 | Specified to Verified | EG.PS8.9, EG.PS8.10 | `eg9-activation.md`; static | Append-only | Section 14 | EG.PS8.9 `PASS` |
| D.PS8.10 | The tier path file: a fail-closed Tier C allowlist and the Tier A and Tier B lists (Section 8.2), pinned | `docs/governance/plan-tier-paths.json` | PD-1, PD-9, PD-10 | Tier A (a pin); owner merge | Gate-test session | Cases of EG.PS8.11 | Specified to Verified | EG.PS8.11 | `eg11-tier-paths.md`; unit | Pinned data | As D.PS8.1 | EG.PS8.11 `PASS` |

### 6.1 Activation row content (D.PS8.9)

(1) Activate 8.0.0 through the activation pull request; the owner's merge is the event and its committer time the effective time. (2) The five core changes, with the PD-1 A, PD-8 A, PD-9 A and PD-10 A outcomes stated, and the PD-11 outcome: the plan store has no backup for now, and a plan-store approval counts without one. (3) For plan-store records, these clauses of row O126 item (3) change and no others: the record's folder (the plan's store folder); the checker (store mode); the owner-merge clause (replaced by the PD-6 C outcome: the owner-merged index row, and `docs/evidence/plan-store-approvals.md` joins the owner-merge lists of rows O121 and O126); the bare-assent and relay clause (PD-8 A: its bar kept, worded as the one short sentence of Section 1, change (4)). Kept for both kinds: the record fields, the plan file not edited at approval, and that an approval record is not an owner authorization under `AGENTS.md` Section 16. In-repo records keep item (3) whole (PD-7 A). (4) O127: the activation uses O127 only if the merge's committer time is before 2026-10-31 23:59:00 UTC (a later second is not relied on); otherwise it must be the first standard activation of its UTC month under 7.0.0 Section 12. (5) The profile keeps the eleven roles O126 item (5) lists; none added. (6) O90 exceptions B, C and D carry unchanged; if the merge is after 2026-11-02, B has lapsed and Section 12 item 4 is met in full for its items. (7) 8.0.0 does not carry D.CSB.2 (rows O112, O113, O124, O126 item (4)). (8) Transition as Section 12. (9) Any risk the owner accepts through a residual risk of Section 15 (PD-6 C and PD-8 A were chosen, so neither decision adds an accepted risk; PD-11 adds R-10, the loss of the unbacked store), each with an owner and an expiry; any withdrawn check that leaves a stated deterministic rule unchecked needs a Section 8 exception with scope, reason, expiry, gates, decision and closure event. (10) `AGENTS.md` Section 12 stop-on-discovery and the agent-lesson content limits apply to plan-store records. (11) Renumbering updates the manifest's `declared_by`. Rollback: Section 14.

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 8.0.0 rules and aligned documents | Pending: no further plan review runs (PD-5 B, row O128); pass 1 reviewed 1.0.0 | Pending | N/A: no GitOps; effective on owner merge | N/A: no cluster | N/A: no workload | Pending EG.PS8.1, 2, 9, 10 | Verified | None | Section 16 |
| Bundle validators and tier path file (D.PS8.3 to D.PS8.5, D.PS8.10) | Pending: no further plan review runs (PD-5 B, row O128); pass 1 reviewed 1.0.0 | Pending | N/A | N/A | N/A | Pending EG.PS8.3 to 5, 11 | Verified | None | Section 16 |
| Plan-store check (D.PS8.6) | Pending: no further plan review runs (PD-5 B, row O128); pass 1 reviewed 1.0.0 | Pending | N/A | N/A | N/A | Pending EG.PS8.6 | Verified | None | Section 16 |
| Build pull-request checks (D.PS8.7) | Pending: no further plan review runs (PD-5 B, row O128); pass 1 reviewed 1.0.0 | Pending | N/A | N/A | N/A | Pending EG.PS8.7 | Verified | None | Section 16 |

Specified evidence includes architecture and an independent adversarial plan-review record.

## Unit Register

Not applicable: one packet with no child units; Section 6 tracks its deliverables.

## 8. Technical Detail

### 8.1 Architecture and Ownership

The source is the draft at `08c40268`, copied by the Builder into the bundle and changed only as below. Planner draft defects DF-1 to DF-11 (severities agreed by pass 1) and their fixes:

| ID | Severity | Draft defect | Fix |
| --- | --- | --- | --- |
| DF-1 | high | Plan-store records have no machine check, against standard Section 8 | D.PS8.6 |
| DF-2 | high | Nothing replaces "SHA reachable from main"; a rewrite can swap an approved commit | D.PS8.6; PD-6 C anchor (the PD-2 A backup is withdrawn by PD-11) |
| DF-3 | high | Dropping the owner-merge proof reverses row O126 item (3) without naming it | PD-6 C; row item (3) |
| DF-4 | medium | No rule for writing an approval of a revised in-repo plan | PD-7 A |
| DF-5 | medium | A local-only store is workstation state for every build citing it (Repeatable) | The plan reference lets any holder of a copy verify it; the store itself stays local with no backup (PD-11, R-10) |
| DF-6 | medium | The lint skips plans outside `docs/`; the 7.0.0 archive is linted as a plan | D.PS8.4, D.PS8.6 |
| DF-7 | medium | Stale restatements, and the PR template (RF-10) | D.PS8.2 |
| DF-8 | medium | Only "directly" guards against a relayed approval | PD-8 A |
| DF-9 | low | The new Section 7 Tier C paragraph restates Section 10 wrongly (RF-14) | Section 7 points to Section 10 and restates nothing |
| DF-10 | low | Document control keeps a "Revision note" calling the text a draft | Reworded; validator mutation |
| DF-11 | low | Build workflow version and Revised time not moved | Version 1.2 |

Other text fixes: the Section 10 table follows PD-9 A, its lists follow PD-1 A and PD-10 A and name the tier path file; the plan reference is defined as plan ID, store commit SHA and SHA-256 of the blob bytes (`git cat-file blob`, replace objects off) (SF-12); store read access for CI or cloud sessions is out of scope (SF-14); Governing Decisions and Agent Merges name the index under PD-6 C (SF-10). Under PD-11 the standard and the D.PS8.2 files set no plan-store backup: no backup remote, no backup push, no backup state among the rules Section 8 machine-checks, and no rule that a store approval counts, or a build uses it, only once its commit is in a backup (standard Sections 8 and 11, `AGENTS.md` Governing Decisions, workflow step 3 of Section 5); standard Section 11 says instead that the store has no backup for now and that a store approval counts without one.

Retired validator entries: exactly the 17 entries of the 7.0.0 `REQUIRED` list that the draft removes (VERIFIED by running that list against `08c40268`): standard 7 (Version `7.0.0`; the 6.0.0 archive path; "6.0.0 remains active"; Planner MUST run on Opus; another model cannot be approved; owner report in the PR description; monthly batching), template 1 (Planner / model placeholder), profile 2 ("runs on `claude-opus-5-5`"; no equal-or-stronger substitute), workflow 2 (record checked in CI; only the owner merges an approval-record PR), `AGENTS.md` 5 (Planner row; planner runs on Opus; "Replies such as"; record mismatch at that SHA or not reachable from main; owner alone merges an approval-record PR). Under PD-7 A the in-repo owner-merge and CI-check rules return as new entries in their new wording. The other 52 entries and all 44 manifest required sentences stay word for word.

Retired phrases (whitespace-normalized; none may appear in the standard or a D.PS8.2 file): "MUST run on Claude Opus 5.5"; "A packet planned on another model cannot be approved"; "planner runs on Claude Opus 5.5"; "Any approved agent running Claude Opus 5.5"; "no equal-or-stronger substitute applies to the Planner"; "planning stops until it returns"; "at most one activation per UTC calendar month"; "report in the plan's pull request description"; "is Tier B for its plan review"; "Tier C plans skip"; "independent adversarial plan-review record"; "Store every new plan in `docs/plans/`"; "The one folder for every new plan"; "checks every such file in CI"; "record in the plan's evidence folder"; "Under Standard 7.0.0"; "Approves plans by merging their pull request"; "repository path and D/EG IDs, or N/A with reason"; and, under PD-11, "backup remote", "in the backup", "store's backup" and "unbacked". PD-8 A was chosen, so "whatever question they answer" and "A bare "yes" or a relayed message never qualifies", which only PD-8 B or C would have retired, are not on this list. The scan covers only the standard and the D.PS8.2 files, so archives, evidence, the ledger, this plan and the `-v5` files are outside it. Under PD-7 A the in-repo path is worded without these phrases.

Required content (each pinned as a validator entry once worded): preferred-model wording in standard Section 1, `AGENTS.md` Agent Roles, the workflow, profile Section 3 and `agent-skills/docs/agents.md`; the plan store in `AGENTS.md` Plans and Phases and Governing Decisions, standard Section 11, workflow Section 4, the plans README, the ledger-pending README and the approval-record template; the plan reference in standard Section 11, workflow step 5 and the PR template; Tier C plan review in standard Sections 7 and 10, `AGENTS.md` Agent Roles and workflow step 2; the index in Governing Decisions, Agent Merges and the ledger-pending README (PD-6 C); the PD-8 A sentence; the in-repo path (PD-7 A) in `AGENTS.md`, the workflow and the plans README.

### 8.2 State and Data Model

Store layout as its README: `<plan-id>.md` and `<plan-id>/` holding `owner-report.md`, review records and `owner-approval-<UTC date>-rev<N>.md`. Every other file in `<plan-id>/` is a review record and carries a findings table whose first columns are ID and Severity. An approval record made under 8.0.0, of either kind, adds the fields Plan SHA-256, Risk tier and, for Tier C, Declared paths (each also named in the plan's Section 3.1); records made under 7.0.0 are checked as today (0 exist on main, VERIFIED).

Index row (PD-6 C), one per approval, in `docs/evidence/plan-store-approvals.md`: Plan ID, revision, store commit SHA, plan SHA-256, record SHA-256, review-set SHA-256 (over the sorted `<path> <blob>` lines of the plan's review records), tier, declared paths (Tier C only, else N/A), approval date.

Tier path file `docs/governance/plan-tier-paths.json` (D.PS8.10), fail closed: a path is Tier C eligible only if it matches the allowlist (`docs/**/*.md`, `agent-lessons/**/*.md`) and no list below. Tier A list: every CODEOWNERS pattern and every file in a pin set (manifest files and parts, adapter pins, validator `FILES`), read at run time; plus `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.codex/`, `.kilo/`, `.github/`, `scripts/`, `tests/`, `docs/plan-and-phase-standard.md`, `docs/archive/`, `docs/templates/`, `docs/governance/`, `docs/build-workflow.md`, `docs/evidence/gate-ledger.md`, `docs/evidence/plan-store-approvals.md`, `docs/evidence/ledger-pending/`, and `docs/security/` (PD-10 A). Tier B list: the runbook paths of PD-1 A. The Planner is its specification owner.

### 8.3 API and Event Contracts

Store check (D.PS8.6): `check-plan-approval.py --store PATH --root REPO`. Exit 0 only when every check passes; one line per failure; a missing, non-git or redirected store fails. Every git call sets `GIT_NO_REPLACE_OBJECTS=1`, `-c core.fsmonitor=false`, `-c core.hooksPath=<an empty folder>`, `--no-textconv --no-ext-diff` where it applies, and clears `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_OBJECT_DIRECTORY` and `GIT_ALTERNATE_OBJECT_DIRECTORIES` (SF-3). It fails when `git rev-parse --absolute-git-dir` is not `<store>/.git`; when `refs/replace/*`, `info/grafts`, `objects/info/alternates` or `shallow` exists; on any hook other than `*.sample`; or on local config keys `core.hooksPath`, `core.fsmonitor`, `core.sshCommand`, `core.pager`, `include.*`, `includeIf.*`, `diff.*`, `filter.*`, `merge.*` or `credential.*` (SF-2, SF-3). It reads plans and records only from git objects at `refs/heads/main` (`ls-tree -r`, `cat-file blob`), checks reachability from `refs/heads/main`, and computes SHA-256 over the blob bytes. Per record it runs today's record checks, keeps the bare-assent rejection, fails a Revised time later than the plan commit's committer time (RF-13), lints the plan with D.PS8.4 and its revision rules against the plan's previous store commit, and checks the Tier C fields against D.PS8.10. Across the store it fails a review record that a later commit on main modifies, renames or deletes; an owner-report severity that differs from the latest review record listing that finding (SF-8); a secret pattern of `scripts/lint-secret-register.py`, shared through one function, in any file at main (SF-9); under PD-6 C, a record with no matching index row at `REPO`'s `refs/remotes/origin/main` after a fetch (local refs can be edited by any session, so this is advisory; the binding match is CI's, read at the build pull request's base). Under PD-11 it has no backup check: it reads no backup ref, reports no unbacked commits, and passes a store approval that no backup holds. The backup comparison that answered RF-8 is withdrawn with it (R-10).

Build pull-request body (D.PS8.7), in the Authority section: "Plan reference:" with the plan ID, the 40-character store SHA and the SHA-256, or "N/A" with a reason; "Risk tier:" A, B or C; "Approval date:" YYYY-MM-DD. "Canonical plan/phase:" is N/A with a reason, a path under `docs/`, or the plan ID of the plan reference. `lint-pr-governance.py --base SHA` reads the index with `git show <base>:docs/evidence/plan-store-approvals.md` and the diff with `git diff --name-status --no-renames <base> HEAD`; without `--base`, a body that carries a plan reference fails closed. For a plan in this repository (PD-7 A), the tier and declared paths come from its latest approval record at the base commit instead of the index. Both workflows pass the base SHA, and `pr-governance.yml` checks out full history, so a body edit re-runs the check; that job is not a required check (R-7).

### 8.4 Transactions, Idempotency, and Ordering

The activation is one merge. Order: O127 binds (done); the owner's PD-5 B exception row O128 binds (done, 2026-10-23 19:55 UTC); this plan approved (revisions 1.1.0 and 2.0.0 approved; 3.0.0 pending); bundle built with the row text first (D.PS8.9), then pins; reviewed; the owner merges before 2026-10-31 23:59:00 UTC, or, after a slip, as the first standard activation of its UTC month (Section 6.1 item (4)). A store approval is usable only after, under PD-6 C, its index row is on main; no backup is required (PD-11).

### 8.5 Runtime and Capacity

Not applicable: no runtime component.

### 8.6 IIR Delivery

Immutable: pins, the archive blob, the append-only ledger and index, content-addressed store commits, add-only review records. Idempotent: every check is read-only and re-runnable. Repeatable: clean checkout plus the store path; tests build fixture stores from nothing, including a CRLF clone (SF-12).

### 8.7 Agent-Team Charter

Not applicable: the profile is not used. Roles: Planner (this session); Plan Reviewer and Security Reviewer in sessions the owner starts, the final ones top-level (row O120 practice); Builder; a Gate-Test Implementer session separate from the Builder; owner. Exclusions (RF-18): session `local_9dce7b9f` (Claude Code `c9455262`) wrote the draft that becomes D.PS8.1 and D.PS8.2, so it is not a reviewer of the bundle, the gate-test implementer or a final reviewer; this Planner session is not the Builder or the gate-test implementer; the pass 1 review sessions (`0428199d`, `b92046fc`) are not the fresh final reviewers.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Store disk lost | Store gone; with no backup (PD-11) every plan, review record and approval record in it is lost | Builds cannot verify plans | Owner decides the repair; no restore exists (R-10) | Under PD-6 C, index rows name what existed | Preflight fails after the loss |
| Store history rewritten or grafted | Approved commit replaced | Store check fails on replace refs, grafts, or an index mismatch; a consistent rewrite with no index row is not detectable | Owner | Compare with the index | Check failure |
| Forged or relayed approval record | Record present | No owner-merged index row (PD-6 C), so preflight and CI fail | Owner | PD-6 C, PD-8 A | CI failure |
| Planted hook or command config in the store | Hook or key present | Store check fails before any other git call | Owner removes it | Re-run check | Check failure |
| Review record or owner report changed later | Changed record | Store check fails | Owner | Owner decides the repair; no backup to restore from (PD-11) | Check failure |
| Secret pasted in a store record | Record present | Store check fails | Owner; stop-on-discovery | Successor commit; rotation decision | Check failure |
| Build PR adds its own index row | Row in head only | D.PS8.7 fails | Owner | None | CI failure |
| Plan mis-tiered as C | Declared paths | Store check fails at approval; build diff fails under PD-3 B | Reviewer raises tier | None | Check failure |
| Activation merged after O127 expiry | Merge in a later month | Valid only if first that month | Owner | Ledger read | Reviewer |

## 10. Observability and SLOs

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Store check result | Pass | Exit code at each preflight | Build blocked | None |
| Activation pull request checks | All required checks green | GitHub checks | Merge blocked | Pull request page |

## 11. Security and Privacy

Assets: approval identity, validator integrity, tier integrity, plan-store history and records. Trust boundaries: owner and agent session; local store (writable by every session as the same user) and protected main; CI and the store (no access). Abuse cases and named tests: AC-1 forged record (EG.PS8.6, EG.PS8.7); AC-2 relayed approval, attacked in the final security pass by sending a cross-session message that quotes the owner and recording it in a scratch store, then checking that the PD-8 A text forbids it and the PD-6 C index control stops it (EG.PS8.9); AC-3 history swap by rewrite, graft or replace (EG.PS8.6); AC-4 self-declared or mis-declared tier (EG.PS8.6, EG.PS8.7, EG.PS8.11); AC-5 validator weakened with its rule, by the mutation that drops a retained entry and its sentence together (EG.PS8.3); AC-6 plan reference to an unapproved commit or another plan's row (EG.PS8.7); AC-7 code run from store config or hooks (EG.PS8.6); AC-8 later change to a review record (EG.PS8.6); AC-9 a secret kept in a store record (EG.PS8.6). VERIFIED 2026-10-23 by read-only `gh`: one account authors and merges every pull request, zero approvals are required and code-owner review is off, so every owner-only merge is a rule, not a lock.

## 12. Migration and Compatibility

Before the merge 7.0.0 governs. After it: new plans go to the store; plans already in this repository follow PD-7 A (approved in place, on the 7.0.0 path); approved packets keep their version; open plan pull requests keep their counts; legacy approval records stay checked in CI; packets keep declaring the 6.0.0 scaffold. Open pull request bodies are checked against the new body rule before the merge (EG.PS8.7). This plan's own records stay in `docs/evidence/plan-standard-v8-activation/`.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.PS8.1 | Archive blob equals main's 7.0.0 blob `e300f106`; standard reads 8.0.0, Status `ACTIVE`, no draft wording in document control; Section 7 points to Section 10 for Tier C; the Section 10 table's build column matches PD-9; every closed PD outcome is in the text | D.PS8.1; 6 | Verified | `git rev-parse`, validator, review | static | Yes / Reviewer | All true | `eg1-standard.md` | Any byte change | Pending |
| EG.PS8.2 | No retired phrase of Section 8.1 appears in the standard or a D.PS8.2 file; every required item appears in each named file; run by the validator in CI | D.PS8.2 | Verified | Validator and its tests | static | Yes / Gate-test session | Zero hits; zero missing | `eg2-restatement-audit.md` | Any listed file change | Pending |
| EG.PS8.3 | Validator passes the bundle and fails each mutation: each new entry removed; each of the 52 retained entries removed (frozen copy in the test); a retained entry and its sentence removed together; each archive byte flipped; the 7.0.0 and 8.0.0 activation rows and O127 edited or duplicated; the draft wording restored; a retired phrase restored; the tier path file changed; each adapter pin moved | D.PS8.3; 4 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg3-validator.md` | Any pinned file change | Pending |
| EG.PS8.4 | Lint passes `claude-opus-5-5` and another model ID; fails an empty, placeholder, two-model or malformed cell; does not lint the 7.0.0 archive; lints a plan outside `docs/` when told to, with revision rules from a named repository; existing suite green | D.PS8.4 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg4-plan-lint.md` | Lint change | Pending |
| EG.PS8.5 | Contract check passes; each changed part's `declared_by` names the activation row; a one-byte change without a manifest update fails; FLOOR and the 44 required sentences unchanged; dropping one fails | D.PS8.5; 4 | Verified | Check and pytest | unit | Yes / Gate-test session | All true | `eg5-contract.md` | `AGENTS.md` change | Pending |
| EG.PS8.6 | Store check passes a valid fixture, a CRLF clone of it, and the valid fixture with no backup remote or backup ref (PD-11), and fails one mutation for each rule of Section 8.3: record field, SHA-256, Revised later than commit time, off-main commit, side-branch HEAD, replace ref, graft, alternates, shallow, gitfile `.git`, hook, each listed config key, inherited `GIT_DIR`, template lint, each revision rule, bare assent, message without plan ID, revision or SHA, Tier C record without declared paths, a declared path outside the allowlist or on a list, a declared path not in Section 3.1, a changed or deleted review record, an owner-report severity mismatch, a secret pattern, a missing index row (PD-6 C), a missing or non-git store; in-repo record tests stay green, and `scripts/lint-secret-register.py` still fails a temporary repository holding a private-key block | D.PS8.6; 1, 3, 5 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg6-store-check.md` | Checker change | Pending |
| EG.PS8.7 | Fails: a body without the three fields or with a malformed one; a canonical-plan line of another form; under PD-6 C, a reference without an index row at the base, a row present only in the head, a pull request that adds or changes an index row and cites a reference, a reference to another plan's row, a body tier or approval date that differs from the row; under PD-3 B, a Tier C diff with a path outside the declared paths, a rename out of a listed path, or a deleted listed file; a reference with no `--base`. Passes a valid pull request. Every open pull request body at build time passes, or each failure is listed for the owner | D.PS8.7; 2, 3 | Verified | pytest; read-only `gh` for open bodies | unit | Yes / Gate-test session | 100 percent | `eg7-pr-checks.md` | Lint or workflow change | Pending |
| EG.PS8.9 | The activation row follows every row on main at the candidate's base and holds Section 6.1; O127 equals its text at `66647b7b`; the merge's committer time is before 2026-10-31 23:59:00 UTC, or the ledger shows no other standard activation in that UTC month; the first and final Full Context Reviews and the security pass find no open material finding on the exact candidate SHA, and the final security pass reports the AC-2 attack; required checks green; the owner merges | D.PS8.9; 2, 6 | Verified | Ledger read, review records, `gh` | static | Yes / Owner | All true | `eg9-activation.md` | Candidate change | Pending |
| EG.PS8.10 | Rollback rehearsal: on an unpushed scratch branch from the candidate, the successor change of Section 14 (9.0.0 restoring the 7.0.0 rules, the 8.0.0 archive, pins, a row draft) passes the bundle validator, adapter check and contract check, and its workflow step 3 still accepts a store-approved fixture packet | D.PS8.1, D.PS8.3, D.PS8.9; 6 | Verified | Scratch build and checks | static | Yes / Gate-test session | All pass | `eg10-rollback.md` | Candidate change | Pending |
| EG.PS8.11 | The tier path file denies every CODEOWNERS pattern and pin-set file (read at run time) and each listed path; allows only the allowlist; removing a deny entry, or adding a denied path to the allowlist, fails | D.PS8.10; 3 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg11-tier-paths.md` | File or CODEOWNERS change | Pending |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG.PS8.2 to EG.PS8.7, EG.PS8.10, EG.PS8.11 | Builder session | This Planner session (Sections 8 and 13) | Gate-test session, top-level, none of the sessions excluded in Section 8.7 | Repository owner | Pending: session IDs in each record |
| EG.PS8.1, EG.PS8.9 | Builder session | This Planner session | Reviewer session (static checks) | Repository owner | Pending: review records |

Validators MUST reject missing roles, Builder self-approval, and forbidden identity combinations; review evidence proves actual independence.

## 14. Rollback

Before the merge: close the pull request; nothing changes. After it: a reviewed successor version (9.0.0) restores the 7.0.0 rules, archives 8.0.0, moves the pins and adds a row; no monthly limit blocks it. Packets approved in the store under 8.0.0 keep that version through build and closure (standard Section 12): the successor keeps workflow step 3's acceptance of store records, the store check and the index check until no such packet is open, and new plans return to `docs/plans/`. EG.PS8.10 rehearses this before activation. Verification after a real rollback: the successor's validators pass.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| R-1 Owner-only merges are rules, not locks (one account, zero approvals): an agent could merge a forged index row in its own pull request and cite it from a later one | medium | Owner discipline; PD-6 C makes approvals visible on main | Owner | Proposed: 2027-01-31 | Activation row item (9) |
| R-2 Relayed approval recorded by an agent | medium | PD-8 A text; PD-6 C | Owner | None: PD-8 A was chosen, so no risk is accepted through PD-8 | Activation |
| R-3 Store unreadable by cloud sessions and CI | low | Index on main under PD-6 C; read access needs its own plan | Owner | None | Not closed here |
| R-4 A Tier C build diff unchecked if PD-3 A (PD-3 B was chosen, so this case does not arise) | medium | Plan-time check; reviewer; under PD-3 B, the CI build-diff check of D.PS8.7 (EG.PS8.7) | Owner | None: PD-3 B was chosen | Activation |
| R-5 Timeline slip past O127 | low | PD-5 B (row O128): no plan pass 2 or 3; next month's slot (Section 6.1 item (4)) | Owner | 2026-10-31 23:59 UTC | Activation |
| R-6 A build pull request writes N/A for its plan, or cites a real approved plan that is not the one it builds | medium | Reviewer checks the Authority section against the diff | Owner | Proposed: 2027-01-31 | Activation row item (9) |
| R-7 The pull-request governance job is not required, so a body edited after the last required run is flagged but not blocking | low | Re-run on edit; reviewer; making it required is a branch-protection change outside this plan | Owner | Proposed: 2027-01-31 | Activation row item (9) |
| R-8 A session can add a new forged review record (add-only stops changes, not additions) | medium | Index review-set hash under the owner's merge; reviewer identity in each record | Owner | Proposed: 2027-01-31 | Activation row item (9) |
| R-9 PD-5 B was chosen (row O128), so no independent pass confirms that revision 1.1.0 fixes the pass 1 findings, and the security role does not confirm its SF findings at plan level | medium | The build's first and final Full Context Reviews and security passes re-verify each RF and SF fix in the code (EG.PS8.9); a plan gap they find stops the build as a planning defect | Owner | The activation merge | The owner's exception row O128 |
| R-10 The plan store has no backup (PD-11): a lost or corrupted store disk loses every plan, review record and approval record in it, and a later change to a review record has no copy to restore from; the store-loss part of `AGENTS.md` Section 9 (backup, restore procedure, exercised recovery test) is not met for the store, and the fixes for RF-8 and RF-9 are withdrawn. Proposed for acceptance | medium | Under PD-6 C each approval's index row on main keeps its store SHA and hashes, so a loss is detected and what was lost is known, but not its content; the store check fails a missing store at preflight; recovery is re-planning, re-review and re-approval | Owner | Proposed: 2026-11-30. About one month of store use after the planned activation (by 2026-10-31) bounds how much can be lost, and gives the owner a date to set up a backup by a later decision or renew the acceptance | Activation row item (9); a later decision that sets up the backup and restores the rule |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg1` to `eg7` and `eg9` to `eg11` records in `docs/evidence/plan-standard-v8-activation/` | EG.PS8.1 to 7 and 9 to 11 | The approved revision the build cites: 2.0.0 today; 3.0.0 once approved (pending) | Per gate | Candidate SHA | This repository; plan store | Pending | Builder, gate-test session or owner | Per gate | Pending | Permanent | Pending | Static and unit proofs show structure, not who typed a message |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Plan pass 1 of 3 | Plan Reviewer | Full Context | Blob `3b5816bb` | `5c898642` | Session `0428199d`; independent | Whole plan, draft | RF-1 to RF-19; addressed in 1.1.0 | N/A | REQUEST CHANGES | 2026-10-23 19:02 UTC | `plan-review-pass1-adversarial-2026-10-23.md` |
| 1 | Plan pass 1 of 3 | Security Reviewer; security pass done | Full Context | Blob `3b5816bb` | `5c898642` | Session `b92046fc`; independent | Whole plan, draft | SF-1 to SF-14; addressed in 1.1.0 | N/A | REQUEST CHANGES | 2026-10-23 19:10 UTC | `plan-review-pass1-security-2026-10-23.md` |
| 2 | Plan pass 2 of 3 | Plan Reviewer and Security Reviewer | Full Context | N/A: not run | N/A: not run | N/A: not run | N/A: not run | N/A: not run | N/A | Not run: PD-5 B, under row O128 (bound 2026-10-23 19:55 UTC); pass 3 does not run either | N/A | Row O128 |

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Owner merge | Activation PR; approval record PRs; index PRs | Owner | N/A | Owner's act | `AUTHORIZATION_REQUIRED` |
| Push with `.github/` change | Every push of the activation branch (workflows, CODEOWNERS, PR template) | Default git identity | Per message | Owner message | `AUTHORIZATION_REQUIRED` |

Repository references describe the planned boundary but never replace interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

Not ready: PD-1 to PD-11 are closed and plan passes 2 and 3 do not run (PD-5 B, row O128); revisions 1.1.0 and 2.0.0 are approved (rows O128 and O129; records merged in pull request 743); revision 3.0.0 is not approved; residual risks R-1, R-6, R-7, R-8 and R-10 are only proposed for acceptance; the build is in progress on local branches and nothing of it is merged. Closure needs EG.PS8.1 to EG.PS8.7 and EG.PS8.9 to EG.PS8.11 `PASS` (EG.PS8.8 is withdrawn under PD-11), the owner's merge, and a closure record in `docs/evidence/plan-standard-v8-activation/`.
