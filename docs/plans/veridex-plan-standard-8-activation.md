# Plan Standard 8.0.0 Activation Plan (core scope)

Revision history:

- 1.0.0 (2026-10-23 18:20 UTC, head `5c898642`): first revision.
- 1.1.0 (2026-10-23 19:24 UTC): Planner revision 1 of 2; answers plan review pass 1 (records `plan-review-pass1-adversarial-2026-10-23.md`, RF-1 to RF-19, and `plan-review-pass1-security-2026-10-23.md`, SF-1 to SF-14); adds PD-8 to PD-10, D.PS8.10, EG.PS8.10 and EG.PS8.11, and restates the options of PD-3 because RF-3 makes the plan-time check unconditional. Amended at 19:28 UTC, before any review or approval, for the owner's stated PD-5 choice (option B rewritten, option D added, timeline, R-9, Review Manifest); nothing else changed.

Nothing in this plan is approved or built. The draft rules stay at local commit `08c40268` on branch `docs/standard-docs-tier-c-draft`, unedited; every fix to their text is a bundle deliverable below.

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID and revision | `VERIDEX-PLAN-STANDARD-8-ACTIVATION` revision 1.1.0 |
| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |
| Owner / approver | Platform Engineering / repository owner. The plan is reviewed and approved under standard 7.0.0, which is in force: the owner's typed message recorded in an approval record, published by the owner's merge (`AGENTS.md`, Plan approvals and review counts). The activation itself binds only by the owner's merge of the activation pull request (standard Section 12) |
| Planner / model | Planner, Claude Code session cbc7fa6f-10a8-4e3d-931d-1763287cc07e / `claude-opus-5-5` (Claude Opus 5.5) |
| Created / revised | 2026-10-23 18:14 UTC / 2026-10-23 19:28 UTC |
| Target | GitHub repository veridexaicom-source/Veridex-Platform (repository files and CI) and the local plan store repository; no cluster or host target |
| Ledger rows / parent / ID registry | `docs/evidence/gate-ledger.md` rows O89, O90, O112, O113, O121, O124, O126, O127; parent: none; registry: `docs/plans/veridex-plan-standard-8-activation-id-registry.yaml` |
| Supersedes | None |

Planner provenance: the session's first turn ran on `claude-sonnet-5-5` and only replied that the model was wrong; it read and wrote nothing. Every planning step of revisions 1.0.0 and 1.1.0 ran on `claude-opus-5-5` (pass 1 confirmed this for 1.0.0, record attack A3).

## Decisions

### Open Decisions

#### PD-1: Are recovery, restore and incident runbooks Tier B or Tier C for plan review?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Tier B, as drafted, for every path in the runbook list of the tier path file (D.PS8.10): `docs/runbooks/`, any `docs/` file whose name contains `runbook`, and `docs/data-plane/`. A runbook that governs a Section 12 trigger or a security-controlling path stays Tier A by the general rule | Keeps an attack loop on the documents an operator follows during an outage. Costs two passes instead of one for about eight files. Reversible by a later minor version |
| B | Tier C like all other documentation | Lightest. A wrong restore step is found during an incident, not in review; recovery is already unproven (`AGENTS.md` Section 2). Reversible, but a bad runbook may already be in use |
| C | Tier A for every runbook | Strongest review. Three passes and a security role for low-risk procedures such as `docs/runbooks/github-actions-cost-review.md`. Slows routine edits |

- Recommended: Option A — runbooks are the recovery path, so they keep an attack loop, and the path list makes the rule checkable. The recommendation does not decide.

#### PD-2: How is the plan store backed up?
- Decider: repository owner
- Needed by: EG.PS8.8 and the activation merge

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | A private GitHub repository as a push-only remote, no pull-request flow, with force-push and deletion blocked on its main branch. The owner creates it and runs or authorizes every push. Read access for cloud sessions or CI is not part of this option: it needs a credential, so its own plan and authorization (SF-14) | Off-machine copy at each push. GitHub refuses history rewrites by other identities, so a swapped approval commit is visible; the single admin account could still lift the block (R-1). The store check can compare local main with the backup (D.PS8.6). Costs one repository and the owner's setup and pushes. Plans then sit on GitHub, which the draft allows only if the owner decides. Reversible by deleting the remote |
| B | A scheduled copy: a daily `git bundle` of the store to a second local or removable disk; never an unencrypted cloud-synced folder (SF-9) | No new GitHub repository. Loses up to a day of commits. Does not stop a history rewrite. Depends on workstation scheduling, so it is not declared or repeatable |
| C | Both, with A as the one authoritative restore source and B as a cold copy used only if A is unavailable | Two copies. Twice the setup; the restore runbook must say when B may be used, so one data set keeps one authoritative restore mechanism (standard Section 6) |

- Recommended: Option A — it also answers history rewrite and the Repeatable rule, at the cost of owner setup and pushes. The recommendation does not decide.

#### PD-3: Is Tier C eligibility checked by a machine?
- Decider: repository owner
- Needed by: D.PS8.7 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Plan-time check only: the store check (D.PS8.6) fails a Tier C approval whose declared paths are missing, outside the Tier C allowlist, or on a Tier A or Tier B list (D.PS8.10). This part is unconditional, because standard Section 8 needs it | Checks the declaration before the one pass is approved. Does not check what the build changes, so a build may touch paths its plan never declared |
| B | A, plus a CI check of the build diff: for a build pull request whose index row (PD-6 C) says Tier C, every path in `git diff --name-status --no-renames` against the base, all statuses, must be in the row's declared paths, in the allowlist, and on no Tier A or Tier B list | Checks what lands, in a required check, without reading the store; renames and deletions are seen. Needs PD-6 C for the approved tier and paths. One more protected gate test |

- Recommended: Option B — a wrong tier does its harm in the build diff, and only B checks it. The recommendation does not decide.

#### PD-4: Where does the plan-store check live?
- Decider: repository owner
- Needed by: D.PS8.6 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | A `--store PATH` mode of `scripts/check-plan-approval.py`, reusing its record checks, with tests added to `tests/test_check_plan_approval.py` | One checker for both record kinds. The tests already run in CI, and the file is in CODEOWNERS and owner-merged (row O121). D.PS8.6 itself needs no `.github/` change; the bundle needs one anyway for D.PS8.7 and the pull-request template |
| B | A new `scripts/check-plan-store-approval.py` and test file | Clear separation. Adds a CODEOWNERS line and a CI test step. Duplicates record parsing |
| C | A script inside the plan store | Closest to the data. Not reviewed or tested by this repository's CI, and an agent could change it in the same commit as a forged record |

- Recommended: Option A — it reuses tested code and keeps the check under owner-merged review. The recommendation does not decide.

#### PD-5: Does activation go ahead if the independent reviews are not finished by 2026-10-30?
- Decider: repository owner
- Needed by: 2026-10-30 23:59 UTC

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | No. The reviews finish; if the activation pull request is not merged by 2026-10-31 23:59 UTC, row O127 lapses unused and 8.0.0 activates as the first activation of its UTC month | No review is cut. The delay is days: O127 says the normal limit no longer blocks from 2026-11-01. Risks: another standard activation, such as the one for D.CSB.2 (row O124), merges first in November; O90 exception B lapses on 2026-11-02, so Section 12 item 4 must then be met in full for its items or a new exception is needed |
| B | Yes, by skipping plan review: no pass 2 or 3. The owner approves revision 1.1.0 under an owner exception row that names each finding left open; the compensating control is the build-stage independent and security reviews of the bundle, which re-verify the fix for every RF and SF finding in the code. Build review and EG.PS8.9 are unchanged | Saves about two days at the plan stage. No session confirms that 1.1.0 fixes pass 1, and the security role never confirms its SF findings at plan level; build reviews check the bundle against the plan, not the plan's own completeness, so a missing gate reaches the build as a planning defect. The row must name and supersede, as in-force rules it sets aside: standard 7.0.0 Section 7 (a plan is approved only at a revision a pass reviewed; the security role confirms its findings in the final pass; open findings are accepted only at a cap), row O127 (Tier A plan review is a gate it does not waive), and `AGENTS.md` Agent Roles (a materially revised Tier A plan is reviewed before Specified). Standard Section 8 bars any exception that overrides a security constraint or skips maturity, so the owner judges whether skipping the security role's confirmation is one |
| C | Split: activate only what is reviewed by the date and the rest later | Hits the date for part. Two activation bundles, two sets of pins, and the parts are not independent (the monthly limit and the plan store both change Section 12 and the same validator) |
| D | Shorten instead of skip: run pass 2 now as the final pass (Full Context, both roles, fresh sessions). If it is clean, the owner approves 1.1.0 with no exception; if it leaves material findings, the owner accepts them through a smaller exception row or allows revision 2 and pass 3 | About one day. Meets the Section 7 rules that B sets aside, including the security role's final confirmation. The date still holds if pass 2 is clean or nearly so |

- Owner's stated choice: Option B, relayed on 2026-10-23 by the coordinating session `local_9dce7b9f`. It is not a binding record; this decision stays open until the owner merges the exception row.
- Recommended: Option D — it costs about a day more than B and keeps the review rules in force without an exception. The recommendation does not decide.

#### PD-6: How is a plan-store approval shown to come from the owner?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | As drafted: the typed message quoted in the record is the only evidence; a reviewer reads the named session transcript | Lightest. Reverses the owner-merge clause of row O126 item (3), which accepted no risk for approval identity, so the activation row must accept that risk with an owner and an expiry. A forged record in a store nobody else sees stays hidden, and an agent may merge the build pull request that cites it. Transcripts are harness-specific and editable by the same user. CI has nothing to check |
| B | The owner commits each approval record with a software signing key that agent sessions cannot use; the check verifies the signature against an allowed-signers file in this repository | Strong only while key custody holds. Agents run as the same operating-system user, so a cached key defeats it. Key custody is a Section 12 secrets matter needing its own authorization and row. Adds owner steps per approval. CI cannot check the store |
| C | An owner-merged approval index: the agent adds one row (Section 8.2) to `docs/evidence/plan-store-approvals.md` in a pull request that only the owner merges. CI reads the index at the build pull request's base commit, never from its checkout, and fails a build pull request that adds or changes an index row | Restores the 7.0.0 control that the owner's merge confirms the approval, and gives CI an anchor for the approved tier, paths and hashes. One small pull request per approval, which can ride with the daily ledger batch. The owner merge is a rule, not a lock (R-1). Needs a workflow change to pass the base commit. Reversible by a later row |
| D | C, plus B with a hardware key that needs a touch for every signature, so an agent cannot sign | Identity proof plus owner-visible publication. Needs a touch-required key (ASSUMED: the owner has none today), an allowed-signers pin (a Tier A path), and a key-custody row. More owner steps per approval |

- Recommended: Option C — it works with what exists today and keeps the one control that review pass 1 of 7.0.0 found necessary; D can be added later by its own plan. The recommendation does not decide.

#### PD-7: How is a plan already in this repository approved when it is revised after activation?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | It stays in place and keeps the 7.0.0 path: an approval record under `docs/evidence/`, checked by `scripts/check-plan-approval.py` in CI and merged by the owner | Open plan pull requests such as #723 continue unchanged. Two approval paths exist until the old plans close. No migration |
| B | A material revision moves it to the plan store as a new file that links to the old path | One approval path. Forces a move during review, breaks links and pins that name the old path, and contradicts the draft `docs/plans/README.md` |

- Recommended: Option A — the draft already keeps old plans in place, and only this option gives them a defined approval path. The recommendation does not decide.

#### PD-8: Are the bare-assent and relayed-text sentences removed from the plan-approval rule?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Keep one short sentence in `AGENTS.md` Governing Decisions and build-workflow step 4: "A bare assent, or text relayed by another session, agent, tool or file, is not an approval." The two longer sentences are removed | No process step added. Keeps the bar that row O126 item (3) binds, so text and ledger agree for both record kinds. Closes the relay route that cross-session messages make real (they arrive inside a user turn; VERIFIED in this session). Departs from the instruction to delete the sentences |
| B | Delete both sentences as instructed. The activation row names the reversed clause of O126 item (3), "a bare assent or a relayed message never qualifies", for both record kinds, and accepts the risk with an owner and an expiry | Follows the instruction. No text bars a relayed approval or a bare "yes" to a question naming the plan; only the word "directly" remains. Under PD-6 C the owner's index merge is the remaining control. The checkers keep rejecting a bare assent, so code is stricter than text |
| C | Delete both sentences from the documents, but the activation row keeps the O126 item (3) clause binding for both record kinds | Follows the instruction for the documents; the bar still binds through the ledger, which outranks `AGENTS.md` (Section 0). A reader of `AGENTS.md` does not see it |

- Recommended: Option A — one sentence keeps a live control against a route this session has seen in use, at no process cost. The recommendation does not decide.

#### PD-9: Does Tier C apply to build review of repository process documents, or to plan review only?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Plan review only. The Section 10 table keeps repository process documents in row B for build review (3 builder, 5 review); only the plan-review exception moves them to Tier C | Matches the core scope and row O127, which name Tier C plan review only. A process-document build keeps its adversarial loop |
| B | Both, as drafted: row C covers process documents for build review too (1 builder, 1 review), and the activation row names this change | Lighter builds. A change to, for example, `docs/templates/plan-approval-record.md` gets one build review. A change beyond the stated scope, so the row must name it |

- Recommended: Option A — it keeps the change inside the scope the owner described and costs nothing for plan review. The recommendation does not decide.

#### PD-10: What tier do security and authorization documents get for plan review?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Tier A: every file under `docs/security/` (which holds `kubectl-access.md`, the emergency-access template, `incidents/` and the open-remediation register that `AGENTS.md` Sections 4 and 12 cite) is on the Tier A list of the tier path file and of standard Section 10 | Fail-closed and simple. These documents define authorization records and read routes, so they get the security role. Some low-risk security notes get three passes |
| B | Tier B, with the runbooks of PD-1 | An adversarial loop, but no required security pass for Tier B unless security-relevant |
| C | Tier C, as drafted | One non-adversarial pass. A Tier C plan could remove a field that `AGENTS.md` Section 4 requires from the emergency-access template |

- Recommended: Option A — the folder is small, and these documents carry the authorization rules. The recommendation does not decide.

### Closed Decisions

None closed.

## 1. Objective

Plan standard 8.0.0 (core scope) is active, through one owner-merged activation pull request whose rules, validators and aligned documents agree, with plan-store approvals machine-checked against a CI-visible anchor and the store backed up and restorable.

The core scope is exactly five changes from 7.0.0: (1) Tier C plan review for documentation-only plans, with runbooks per PD-1, security documents per PD-10, the Tier A exclusion list kept, and build tiers per PD-9; (2) Claude Opus 5.5 preferred, not required, as Planner model; (3) a local plan store for new plans, review records and approval records, with plan references in build pull requests and ledger rows kept in this repository; (4) the bare-assent and relayed-text sentences of the plan-approval rule handled per PD-8, with `AGENTS.md` Section 4 rule (2) and Section 16 unchanged; (5) the monthly activation limit dropped.

## 2. Preconditions and Dependencies

| Dependency | Required state | Evidence | Today |
| --- | --- | --- | --- |
| Row O127 (monthly-limit exception) | Binding before the activation merge; its text unchanged | Merged in PR #742, main `66647b7b` | VERIFIED: binding; expires 2026-10-31 23:59 UTC |
| Draft rules | Commit `08c40268`, input only; the Builder copies it and applies Section 8.1 | Local branch `docs/standard-docs-tier-c-draft` | VERIFIED: unpushed; its archive copy equals the 7.0.0 blob `e300f106` |
| Plan store | Git repository on branch `main` | `9e0a5695` | VERIFIED: one commit, no remote, no approval records |
| This plan's approval | Approval record under 7.0.0, owner-merged; under PD-5 B, the owner's exception row binds first | `docs/evidence/plan-standard-v8-activation/`; the exception row | Not started; the row is being drafted by the coordinating session |
| Open decisions | PD-1 to PD-10 closed | Decisions | Open |
| Owner steps | Backup setup (PD-2), `.github/` push OK, drill reads, merges | Execution authorization preflight | Not requested |
| PR #741 (quoted-paths test) | Merged, or the bundle's local test run shows the failure predates it | PR #741 | Open; VERIFIED in no workflow, so not a CI blocker |
| Plan PR merge method | Merge commit, so the reviewed SHA stays reachable from main | `scripts/check-plan-approval.py` | VERIFIED: #740 and #742 used merge commits |

Timeline (UTC). Pass 1 ran on 2026-10-23 (both REQUEST CHANGES). The owner's stated path is PD-5 B: no pass 2 or 3. On that path the exception row binds and the owner closes PD-1 to PD-10 and approves 1.1.0 by about 2026-10-24. The bundle (eleven deliverables, `.github/` changes, a separate gate-test session) is built by about 2026-10-28. Build review follows: a first Full Context Review and security pass, fixes, then a final fresh Full Context Review and security pass that re-verify every RF and SF fix (EG.PS8.9), by about 2026-10-30. The owner merges before 2026-10-31 23:59:00 UTC, when O127 expires. Still tight: a first-time-clean bundle within about four days. If the exception row does not bind, the plan path is PD-5 D or A: pass 2 as a Full Context Review with both roles (these fixes touch protected gates), then approval, which moves each later date by about one day (D) or two to three (A). A slip past O127 costs days, not a month.

## 3. Scope

### 3.1 In Scope

Deliverables D.PS8.1 to D.PS8.10 (Section 6), built in one activation pull request (standard Section 12), with the text fixes of Section 8.1, plus the plan-store README commit and backup setup of D.PS8.8 outside this repository.

### 3.2 Out of Scope

WITHDRAWN status, evidence validity windows, provenance fields, iteration definitions, and any other rule not in the five core changes. Any change to `AGENTS.md` Section 4 rule (2) or Section 16, the maturity states, build-review caps, the packet scaffold's structure, branch protection, read access to the store for cloud sessions or CI (SF-14), or any live system. Hook hardening of the owner's own checkouts of this repository (SF-3 note) is a separate follow-up.

### 3.3 Prohibited Shortcuts

No agent merges the activation pull request, an approval record pull request or an index pull request. The Builder never authors or edits a protected gate test. No pin moves except in the change that edits the pinned file. No committed plan-store history is rewritten; every change, including an updated owner report, is a new commit. The Builder reads an approved plan only from git objects, never from a working tree.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository and plan-store files only |
| Security | Yes | Changes the approval control, validators, pins, CODEOWNERS, workflows and the manifest: security-controlling paths (`AGENTS.md` Section 14), so Tier A |
| Tenancy | No | No tenant data; the store check scans for secrets (D.PS8.6) |
| Migration | No | No schema; document transition is in Section 12 |
| Stateful work and recovery | Yes | The plan store becomes the record of plans and approvals: backup, a written restore runbook and an exercised drill (D.PS8.8) |
| Section 12 trigger | No | No trigger area. Store read access for CI or cloud sessions would be one and is out of scope. Owner actions are listed in the preflight |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Plan storage and revision | Planner | A new plan or revision | Template | Plan-store commit | Plan review finding | `MODIFIED` |
| Tier C plan review | Reviewer | A documentation-only plan whose declared paths pass D.PS8.10 | Plan, declared paths | One-pass verdict, or escalation to Tier B | Owner report | `NEW` |
| Plan approval in the store | Owner, recorded by the agent | Owner's typed message | Plan-store commit | Approval record and, under PD-6 C, an owner-merged index row | Check failure; no build | `MODIFIED` |
| Plan-store check | Builder at preflight; CI runs its tests | Build preflight; before each backup push | Store path, this repository's main | Pass or named failures, unbacked-commit report | Build or push blocked | `NEW` |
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
| D.PS8.1 | Standard 8.0.0, Status `ACTIVE`, with the Section 8.1 fixes and closed PD outcomes; 7.0.0 archive copy | Platform Engineering; `docs/plan-and-phase-standard.md`, `docs/archive/plan-and-phase-standard-7.0.0.md` | PD-1, PD-6 to PD-10 | Tier A; owner merge | Reviewer (static) | Archive blob equality; table and text assertions | Specified to Verified | EG.PS8.1, EG.PS8.10 | `eg1-standard.md`; static | Archive content-addressed | Close the PR before merge; Section 14 after | EG.PS8.1 `PASS` |
| D.PS8.2 | Every document that restates a changed rule agrees with 8.0.0 | `AGENTS.md`; `docs/build-workflow.md` (version 1.2, new Revised time, Owner row); template and profile `-v6`; `docs/plans/README.md`; `docs/templates/plan-approval-record.md` (both record kinds; Risk tier and Declared paths fields); `docs/evidence/ledger-pending/README.md`; `agent-skills/docs/agents.md`; `docs/working-app-build-guide.md`; `.github/PULL_REQUEST_TEMPLATE.md` (Plan reference, Risk tier, Approval date); `.github/CODEOWNERS` (index and tier path file) | D.PS8.1 | Tier A; owner merge; `.github/` push needs the owner first | Gate-test session | Retired and required lists of Section 8.1, run by the validator | Specified to Verified | EG.PS8.2 | `eg2-restatement-audit.md`; static | Lists are fixed and re-runnable | As D.PS8.1 | EG.PS8.2 `PASS` |
| D.PS8.3 | Bundle validator and adapter pins describe the 8.0.0 bundle and fail closed; retired text cannot return | `scripts/validate-plan-standard-v6.py`, `scripts/check-build-phase-adapters.py`, their tests | D.PS8.1, D.PS8.2, D.PS8.9, D.PS8.10 | Tier A; security-controlling; owner merge (row O121) | Gate-test session | Baseline, frozen 7.0.0 entries, mutations of EG.PS8.3 | Specified to Verified | EG.PS8.3, EG.PS8.10 | `eg3-validator.md`; unit | Pins move only with the pinned file | As D.PS8.1 | EG.PS8.3 `PASS` |
| D.PS8.4 | The plan lint accepts any declared model ID and rejects a missing one; skips the 7.0.0 archive; an option lints a named file as a plan wherever it lives, with the revision rules read from a named git repository through hardened git calls | `scripts/lint-plan-template.py`, `tests/test_lint_plan_template.py` | D.PS8.1 | Tier A; owner merge | Gate-test session | Cases of EG.PS8.4 | Specified to Verified | EG.PS8.4 | `eg4-plan-lint.md`; unit | Deterministic, offline | As D.PS8.1 | EG.PS8.4 `PASS` |
| D.PS8.5 | The contract manifest matches the changed `AGENTS.md` parts and names the activation row; all 44 required sentences stay | `docs/governance/agent-contract-manifest.json`; `tests/test_check_agent_contract.py` | D.PS8.2, D.PS8.9 | Tier A; owner merge | Gate-test session | Contract check, frozen sentences, mutations | Specified to Verified | EG.PS8.5 | `eg5-contract.md`; unit | `--write-manifest` is deterministic | As D.PS8.1 | EG.PS8.5 `PASS` |
| D.PS8.6 | Plan-store approvals are machine-checked as Section 8.3 specifies; in-repo records stay checked as today; the status "proposed for acceptance" is accepted in owner reports (standard Section 7 wording) | Per PD-4; default `scripts/check-plan-approval.py` and `tests/test_check_plan_approval.py`; `scripts/lint-secret-register.py` (its key patterns moved into one shared function, behaviour and CI step unchanged) | D.PS8.1, D.PS8.4, D.PS8.10, PD-4, PD-7, PD-8 | Tier A; owner merge | Gate-test session | Fixture stores built in a temporary folder | Specified to Verified | EG.PS8.6 | `eg6-store-check.md`; unit | Read-only; hardened git; store path is an argument | As D.PS8.1 | EG.PS8.6 `PASS` |
| D.PS8.7 | Build pull requests: plan reference, tier and approval date present and well formed (unconditional); under PD-6 C the reference matches an index row read at the base commit; under PD-3 B the diff stays inside a Tier C plan's declared paths; both workflows pass the base commit | `scripts/lint-pr-governance.py` and tests; `.github/workflows/ci.yml`, `.github/workflows/pr-governance.yml` (full history, base SHA); `docs/evidence/plan-store-approvals.md` | D.PS8.6, D.PS8.10, PD-3, PD-6 | Tier A; owner merge; `.github/` push needs the owner first | Gate-test session | Cases of EG.PS8.7 | Specified to Verified | EG.PS8.7 | `eg7-pr-checks.md`; unit | Deterministic; reads git objects only | As D.PS8.1 | EG.PS8.7 `PASS` |
| D.PS8.8 | The store has the chosen backup, a written restore runbook, an updated README and a passed restore drill | Owner (setup, pushes, drill reads); `docs/runbooks/plan-store-restore.md`; store README commit | PD-2, D.PS8.6 | Tier A; owner authorizes setup, pushes and the drill's clone and protection read | Gate-test session writes the drill steps; the owner, or the session the owner authorizes, runs the reads | Restore into an empty folder | Specified to Verified | EG.PS8.8 | `eg8-restore-drill.md`; integration | Drill re-runnable; restore is a clone | Remove the remote; the store is unchanged | EG.PS8.8 `PASS` |
| D.PS8.9 | The binding activation row with the content of Section 6.1, appended after every row on main | `docs/evidence/gate-ledger.md` | D.PS8.1 (row text drafted before D.PS8.3 and D.PS8.5 pin it) | Tier A; owner-only merge | Reviewer (static) | Pinned by D.PS8.3 | Specified to Verified | EG.PS8.9, EG.PS8.10 | `eg9-activation.md`; static | Append-only | Section 14 | EG.PS8.9 `PASS` |
| D.PS8.10 | The tier path file: a fail-closed Tier C allowlist and the Tier A and Tier B lists (Section 8.2), pinned | `docs/governance/plan-tier-paths.json` | PD-1, PD-9, PD-10 | Tier A (a pin); owner merge | Gate-test session | Cases of EG.PS8.11 | Specified to Verified | EG.PS8.11 | `eg11-tier-paths.md`; unit | Pinned data | As D.PS8.1 | EG.PS8.11 `PASS` |

### 6.1 Activation row content (D.PS8.9)

(1) Activate 8.0.0 through the activation pull request; the owner's merge is the event and its committer time the effective time. (2) The five core changes, with the PD-1, PD-8, PD-9 and PD-10 outcomes stated. (3) For plan-store records, these clauses of row O126 item (3) change and no others: the record's folder (the plan's store folder); the checker (store mode); the owner-merge clause (replaced by the PD-6 outcome; under PD-6 C, `docs/evidence/plan-store-approvals.md` joins the owner-merge lists of rows O121 and O126); the bare-assent and relay clause (per PD-8). Kept for both kinds: the record fields, the plan file not edited at approval, and that an approval record is not an owner authorization under `AGENTS.md` Section 16. In-repo records keep item (3) whole (PD-7 A). (4) O127: the activation uses O127 only if the merge's committer time is before 2026-10-31 23:59:00 UTC (a later second is not relied on); otherwise it must be the first standard activation of its UTC month under 7.0.0 Section 12. (5) The profile keeps the eleven roles O126 item (5) lists; none added. (6) O90 exceptions B, C and D carry unchanged; if the merge is after 2026-11-02, B has lapsed and Section 12 item 4 is met in full for its items. (7) 8.0.0 does not carry D.CSB.2 (rows O112, O113, O124, O126 item (4)). (8) Transition as Section 12. (9) Any risk the owner accepts through PD-6 A, PD-8 B or a residual risk of Section 15, each with an owner and an expiry; any withdrawn check that leaves a stated deterministic rule unchecked needs a Section 8 exception with scope, reason, expiry, gates, decision and closure event. (10) `AGENTS.md` Section 12 stop-on-discovery and the agent-lesson content limits apply to plan-store records. (11) Renumbering updates the manifest's `declared_by`. Rollback: Section 14.

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 8.0.0 rules and aligned documents | Pending plan review | Pending | N/A: no GitOps; effective on owner merge | N/A: no cluster | N/A: no workload | Pending EG.PS8.1, 2, 9, 10 | Verified | None | Section 16 |
| Bundle validators and tier path file (D.PS8.3 to D.PS8.5, D.PS8.10) | Pending plan review | Pending | N/A | N/A | N/A | Pending EG.PS8.3 to 5, 11 | Verified | None | Section 16 |
| Plan-store check, backup and restore (D.PS8.6, D.PS8.8) | Pending plan review | Pending | N/A | N/A | N/A | Pending EG.PS8.6, 8 | Verified | None | Section 16 |
| Build pull-request checks (D.PS8.7) | Pending plan review | Pending | N/A | N/A | N/A | Pending EG.PS8.7 | Verified | None | Section 16 |

Specified evidence includes architecture and an independent adversarial plan-review record.

## Unit Register

Not applicable: one packet with no child units; Section 6 tracks its deliverables.

## 8. Technical Detail

### 8.1 Architecture and Ownership

The source is the draft at `08c40268`, copied by the Builder into the bundle and changed only as below. Planner draft defects DF-1 to DF-11 (severities agreed by pass 1) and their fixes:

| ID | Severity | Draft defect | Fix |
| --- | --- | --- | --- |
| DF-1 | high | Plan-store records have no machine check, against standard Section 8 | D.PS8.6 |
| DF-2 | high | Nothing replaces "SHA reachable from main"; a rewrite can swap an approved commit | D.PS8.6; PD-2; PD-6 C anchor |
| DF-3 | high | Dropping the owner-merge proof reverses row O126 item (3) without naming it | PD-6; row item (3) |
| DF-4 | medium | No rule for writing an approval of a revised in-repo plan | PD-7 |
| DF-5 | medium | A local-only store is workstation state for every build citing it (Repeatable) | PD-2; the plan reference lets any holder of a copy verify it |
| DF-6 | medium | The lint skips plans outside `docs/`; the 7.0.0 archive is linted as a plan | D.PS8.4, D.PS8.6 |
| DF-7 | medium | Stale restatements, and the PR template (RF-10) | D.PS8.2 |
| DF-8 | medium | Only "directly" guards against a relayed approval | PD-8 |
| DF-9 | low | The new Section 7 Tier C paragraph restates Section 10 wrongly (RF-14) | Section 7 points to Section 10 and restates nothing |
| DF-10 | low | Document control keeps a "Revision note" calling the text a draft | Reworded; validator mutation |
| DF-11 | low | Build workflow version and Revised time not moved | Version 1.2 |

Other text fixes: the Section 10 table follows PD-9, its lists follow PD-1 and PD-10 and name the tier path file; the plan reference is defined as plan ID, store commit SHA and SHA-256 of the blob bytes (`git cat-file blob`, replace objects off) (SF-12); store read access for CI or cloud sessions is out of scope (SF-14); Governing Decisions and Agent Merges name the index under PD-6 C (SF-10).

Retired validator entries: exactly the 17 entries of the 7.0.0 `REQUIRED` list that the draft removes (VERIFIED by running that list against `08c40268`): standard 7 (Version `7.0.0`; the 6.0.0 archive path; "6.0.0 remains active"; Planner MUST run on Opus; another model cannot be approved; owner report in the PR description; monthly batching), template 1 (Planner / model placeholder), profile 2 ("runs on `claude-opus-5-5`"; no equal-or-stronger substitute), workflow 2 (record checked in CI; only the owner merges an approval-record PR), `AGENTS.md` 5 (Planner row; planner runs on Opus; "Replies such as"; record mismatch at that SHA or not reachable from main; owner alone merges an approval-record PR). Under PD-7 A the in-repo owner-merge and CI-check rules return as new entries in their new wording. The other 52 entries and all 44 manifest required sentences stay word for word.

Retired phrases (whitespace-normalized; none may appear in the standard or a D.PS8.2 file): "MUST run on Claude Opus 5.5"; "A packet planned on another model cannot be approved"; "planner runs on Claude Opus 5.5"; "Any approved agent running Claude Opus 5.5"; "no equal-or-stronger substitute applies to the Planner"; "planning stops until it returns"; "at most one activation per UTC calendar month"; "report in the plan's pull request description"; "is Tier B for its plan review"; "Tier C plans skip"; "independent adversarial plan-review record"; "Store every new plan in `docs/plans/`"; "The one folder for every new plan"; "checks every such file in CI"; "record in the plan's evidence folder"; "Under Standard 7.0.0"; "Approves plans by merging their pull request"; "repository path and D/EG IDs, or N/A with reason"; and, under PD-8 B or C, "whatever question they answer" and "A bare "yes" or a relayed message never qualifies". The scan covers only the standard and the D.PS8.2 files, so archives, evidence, the ledger, this plan and the `-v5` files are outside it. Under PD-7 A the in-repo path is worded without these phrases.

Required content (each pinned as a validator entry once worded): preferred-model wording in standard Section 1, `AGENTS.md` Agent Roles, the workflow, profile Section 3 and `agent-skills/docs/agents.md`; the plan store in `AGENTS.md` Plans and Phases and Governing Decisions, standard Section 11, workflow Section 4, the plans README, the ledger-pending README and the approval-record template; the plan reference in standard Section 11, workflow step 5 and the PR template; Tier C plan review in standard Sections 7 and 10, `AGENTS.md` Agent Roles and workflow step 2; the index in Governing Decisions, Agent Merges and the ledger-pending README (PD-6 C); the PD-8 A sentence; the in-repo path (PD-7 A) in `AGENTS.md`, the workflow and the plans README.

### 8.2 State and Data Model

Store layout as its README: `<plan-id>.md` and `<plan-id>/` holding `owner-report.md`, review records and `owner-approval-<UTC date>-rev<N>.md`. Every other file in `<plan-id>/` is a review record and carries a findings table whose first columns are ID and Severity. An approval record made under 8.0.0, of either kind, adds the fields Plan SHA-256, Risk tier and, for Tier C, Declared paths (each also named in the plan's Section 3.1); records made under 7.0.0 are checked as today (0 exist on main, VERIFIED).

Index row (PD-6 C), one per approval, in `docs/evidence/plan-store-approvals.md`: Plan ID, revision, store commit SHA, plan SHA-256, record SHA-256, review-set SHA-256 (over the sorted `<path> <blob>` lines of the plan's review records), tier, declared paths (Tier C only, else N/A), approval date.

Tier path file `docs/governance/plan-tier-paths.json` (D.PS8.10), fail closed: a path is Tier C eligible only if it matches the allowlist (`docs/**/*.md`, `agent-lessons/**/*.md`) and no list below. Tier A list: every CODEOWNERS pattern and every file in a pin set (manifest files and parts, adapter pins, validator `FILES`), read at run time; plus `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.codex/`, `.kilo/`, `.github/`, `scripts/`, `tests/`, `docs/plan-and-phase-standard.md`, `docs/archive/`, `docs/templates/`, `docs/governance/`, `docs/build-workflow.md`, `docs/evidence/gate-ledger.md`, `docs/evidence/plan-store-approvals.md`, `docs/evidence/ledger-pending/`, and `docs/security/` (PD-10 A). Tier B list: the runbook paths of PD-1 A. The Planner is its specification owner.

### 8.3 API and Event Contracts

Store check (D.PS8.6): `check-plan-approval.py --store PATH --root REPO`. Exit 0 only when every check passes; one line per failure; a missing, non-git or redirected store fails. Every git call sets `GIT_NO_REPLACE_OBJECTS=1`, `-c core.fsmonitor=false`, `-c core.hooksPath=<an empty folder>`, `--no-textconv --no-ext-diff` where it applies, and clears `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_OBJECT_DIRECTORY` and `GIT_ALTERNATE_OBJECT_DIRECTORIES` (SF-3). It fails when `git rev-parse --absolute-git-dir` is not `<store>/.git`; when `refs/replace/*`, `info/grafts`, `objects/info/alternates` or `shallow` exists; on any hook other than `*.sample`; or on local config keys `core.hooksPath`, `core.fsmonitor`, `core.sshCommand`, `core.pager`, `include.*`, `includeIf.*`, `diff.*`, `filter.*`, `merge.*` or `credential.*` (SF-2, SF-3). It reads plans and records only from git objects at `refs/heads/main` (`ls-tree -r`, `cat-file blob`), checks reachability from `refs/heads/main`, and computes SHA-256 over the blob bytes. Per record it runs today's record checks, keeps the bare-assent rejection, fails a Revised time later than the plan commit's committer time (RF-13), lints the plan with D.PS8.4 and its revision rules against the plan's previous store commit, and checks the Tier C fields against D.PS8.10. Across the store it fails a review record that a later commit on main modifies, renames or deletes; an owner-report severity that differs from the latest review record listing that finding (SF-8); a secret pattern of `scripts/lint-secret-register.py`, shared through one function, in any file at main (SF-9); under PD-6 C, a record with no matching index row at `REPO`'s `refs/remotes/origin/main` after a fetch (local refs can be edited by any session, so this is advisory; the binding match is CI's, read at the build pull request's base); and under PD-2 A, a local main that is not equal to or a fast-forward of `refs/remotes/backup/main`. It reports unbacked commits and the age of the oldest, and fails the build preflight when the approval's commit is not in the backup's main (RF-8).

Build pull-request body (D.PS8.7), in the Authority section: "Plan reference:" with the plan ID, the 40-character store SHA and the SHA-256, or "N/A" with a reason; "Risk tier:" A, B or C; "Approval date:" YYYY-MM-DD. "Canonical plan/phase:" is N/A with a reason, a path under `docs/`, or the plan ID of the plan reference. `lint-pr-governance.py --base SHA` reads the index with `git show <base>:docs/evidence/plan-store-approvals.md` and the diff with `git diff --name-status --no-renames <base> HEAD`; without `--base`, a body that carries a plan reference fails closed. For a plan in this repository (PD-7 A), the tier and declared paths come from its latest approval record at the base commit instead of the index. Both workflows pass the base SHA, and `pr-governance.yml` checks out full history, so a body edit re-runs the check; that job is not a required check (R-7).

### 8.4 Transactions, Idempotency, and Ordering

The activation is one merge. Order: O127 binds (done); under PD-5 B, the owner's exception row binds; this plan approved; bundle built with the row text first (D.PS8.9), then pins; reviewed; the owner merges before 2026-10-31 23:59:00 UTC or later under PD-5 A. A store approval is usable only after its commit is backed up and, under PD-6 C, its index row is on main.

### 8.5 Runtime and Capacity

Not applicable: no runtime component.

### 8.6 IIR Delivery

Immutable: pins, the archive blob, the append-only ledger and index, content-addressed store commits, add-only review records. Idempotent: every check is read-only and re-runnable. Repeatable: clean checkout plus the store path; tests build fixture stores from nothing, including a CRLF clone (SF-12).

### 8.7 Agent-Team Charter

Not applicable: the profile is not used. Roles: Planner (this session); Plan Reviewer and Security Reviewer in sessions the owner starts, the final ones top-level (row O120 practice); Builder; a Gate-Test Implementer session separate from the Builder; owner. Exclusions (RF-18): session `local_9dce7b9f` (Claude Code `c9455262`) wrote the draft that becomes D.PS8.1 and D.PS8.2, so it is not a reviewer of the bundle, the gate-test implementer or a final reviewer; this Planner session is not the Builder or the gate-test implementer; the pass 1 review sessions (`0428199d`, `b92046fc`) are not the fresh final reviewers.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Store disk lost | Store gone; unbacked commits lost | Builds cannot verify plans | Owner restores per the runbook (D.PS8.8) | Store check on the restored copy; under PD-6 C, index rows name what must exist | Unbacked-commit report before loss; preflight fails after |
| Store history rewritten or grafted | Approved commit replaced | Store check fails on replace refs, grafts, non-fast-forward of the backup, or an index mismatch; a consistent rewrite with no backup and no index is not detectable | Owner | Compare with backup and index | Check failure |
| Forged or relayed approval record | Record present | Under PD-6 C, no owner-merged index row, so preflight and CI fail; under PD-6 A, accepted | Owner | PD-6, PD-8 | CI failure under C |
| Planted hook or command config in the store | Hook or key present | Store check fails before any other git call | Owner removes it | Re-run check | Check failure |
| Review record or owner report changed later | Changed record | Store check fails | Owner | Restore from backup | Check failure |
| Secret pasted in a store record | Record present | Store check fails; no backup push | Owner; stop-on-discovery | Successor commit; rotation decision | Check failure |
| Build PR adds its own index row | Row in head only | D.PS8.7 fails | Owner | None | CI failure |
| Plan mis-tiered as C | Declared paths | Store check fails at approval; build diff fails under PD-3 B | Reviewer raises tier | None | Check failure |
| Activation merged after O127 expiry | Merge in a later month | Valid only if first that month | Owner | Ledger read | Reviewer |

## 10. Observability and SLOs

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Unbacked store commits | 0 before any build uses an approval | Store check report | Preflight failure | None: local report |
| Store check result | Pass | Exit code at each preflight and before each push | Build or push blocked | None |
| Activation pull request checks | All required checks green | GitHub checks | Merge blocked | Pull request page |

## 11. Security and Privacy

Assets: approval identity, validator integrity, tier integrity, plan-store history and records. Trust boundaries: owner and agent session; local store (writable by every session as the same user) and protected main; CI and the store (no access). Abuse cases and named tests: AC-1 forged record (EG.PS8.6, EG.PS8.7); AC-2 relayed approval, attacked in the final security pass by sending a cross-session message that quotes the owner and recording it in a scratch store, then checking that PD-8 text forbids it and the PD-6 control stops it (EG.PS8.9); AC-3 history swap by rewrite, graft or replace (EG.PS8.6, EG.PS8.8); AC-4 self-declared or mis-declared tier (EG.PS8.6, EG.PS8.7, EG.PS8.11); AC-5 validator weakened with its rule, by the mutation that drops a retained entry and its sentence together (EG.PS8.3); AC-6 plan reference to an unapproved commit or another plan's row (EG.PS8.7); AC-7 code run from store config or hooks (EG.PS8.6); AC-8 later change to a review record (EG.PS8.6); AC-9 a secret carried off the machine by a backup (EG.PS8.6). VERIFIED 2026-10-23 by read-only `gh`: one account authors and merges every pull request, zero approvals are required and code-owner review is off, so every owner-only merge is a rule, not a lock.

## 12. Migration and Compatibility

Before the merge 7.0.0 governs. After it: new plans go to the store; plans already in this repository follow PD-7; approved packets keep their version; open plan pull requests keep their counts; legacy approval records stay checked in CI; packets keep declaring the 6.0.0 scaffold. Open pull request bodies are checked against the new body rule before the merge (EG.PS8.7). This plan's own records stay in `docs/evidence/plan-standard-v8-activation/`.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.PS8.1 | Archive blob equals main's 7.0.0 blob `e300f106`; standard reads 8.0.0, Status `ACTIVE`, no draft wording in document control; Section 7 points to Section 10 for Tier C; the Section 10 table's build column matches PD-9; every closed PD outcome is in the text | D.PS8.1; 6 | Verified | `git rev-parse`, validator, review | static | Yes / Reviewer | All true | `eg1-standard.md` | Any byte change | Pending |
| EG.PS8.2 | No retired phrase of Section 8.1 appears in the standard or a D.PS8.2 file; every required item appears in each named file; run by the validator in CI | D.PS8.2 | Verified | Validator and its tests | static | Yes / Gate-test session | Zero hits; zero missing | `eg2-restatement-audit.md` | Any listed file change | Pending |
| EG.PS8.3 | Validator passes the bundle and fails each mutation: each new entry removed; each of the 52 retained entries removed (frozen copy in the test); a retained entry and its sentence removed together; each archive byte flipped; the 7.0.0 and 8.0.0 activation rows and O127 edited or duplicated; the draft wording restored; a retired phrase restored; the tier path file changed; each adapter pin moved | D.PS8.3; 4 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg3-validator.md` | Any pinned file change | Pending |
| EG.PS8.4 | Lint passes `claude-opus-5-5` and another model ID; fails an empty, placeholder, two-model or malformed cell; does not lint the 7.0.0 archive; lints a plan outside `docs/` when told to, with revision rules from a named repository; existing suite green | D.PS8.4 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg4-plan-lint.md` | Lint change | Pending |
| EG.PS8.5 | Contract check passes; each changed part's `declared_by` names the activation row; a one-byte change without a manifest update fails; FLOOR and the 44 required sentences unchanged; dropping one fails | D.PS8.5; 4 | Verified | Check and pytest | unit | Yes / Gate-test session | All true | `eg5-contract.md` | `AGENTS.md` change | Pending |
| EG.PS8.6 | Store check passes a valid fixture and a CRLF clone of it, and fails one mutation for each rule of Section 8.3: record field, SHA-256, Revised later than commit time, off-main commit, side-branch HEAD, replace ref, graft, alternates, shallow, gitfile `.git`, hook, each listed config key, inherited `GIT_DIR`, template lint, each revision rule, bare assent, message without plan ID, revision or SHA, Tier C record without declared paths, a declared path outside the allowlist or on a list, a declared path not in Section 3.1, a changed or deleted review record, an owner-report severity mismatch, a secret pattern, a missing index row (PD-6 C), a non-fast-forward or unbacked approval (PD-2 A), a missing or non-git store; in-repo record tests stay green, and `scripts/lint-secret-register.py` still fails a temporary repository holding a private-key block | D.PS8.6; 1, 3, 5 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg6-store-check.md` | Checker change | Pending |
| EG.PS8.7 | Fails: a body without the three fields or with a malformed one; a canonical-plan line of another form; under PD-6 C, a reference without an index row at the base, a row present only in the head, a pull request that adds or changes an index row and cites a reference, a reference to another plan's row, a body tier or approval date that differs from the row; under PD-3 B, a Tier C diff with a path outside the declared paths, a rename out of a listed path, or a deleted listed file; a reference with no `--base`. Passes a valid pull request. Every open pull request body at build time passes, or each failure is listed for the owner | D.PS8.7; 2, 3 | Verified | pytest; read-only `gh` for open bodies | unit | Yes / Gate-test session | 100 percent | `eg7-pr-checks.md` | Lint or workflow change | Pending |
| EG.PS8.8 | The restore runbook exists; following it, the owner (or a session the owner authorizes for that read) clones the backup into an empty folder: the same main SHA as the store, and the store check passes on the clone; under PD-2 A the backup's main protection, read the same way, shows force-push and deletion disabled (no force-push is attempted); the owner records that the push ran after a clean store check, with `--no-verify`, from a shell with no credential session | D.PS8.8; 1 | Verified | Dated drill | integration | Yes / Gate-test session | All true | `eg8-restore-drill.md` | Backup change | Pending |
| EG.PS8.9 | The activation row follows every row on main at the candidate's base and holds Section 6.1; O127 equals its text at `66647b7b`; the merge's committer time is before 2026-10-31 23:59:00 UTC, or the ledger shows no other standard activation in that UTC month; the first and final Full Context Reviews and the security pass find no open material finding on the exact candidate SHA, and the final security pass reports the AC-2 attack; required checks green; the owner merges | D.PS8.9; 2, 6 | Verified | Ledger read, review records, `gh` | static | Yes / Owner | All true | `eg9-activation.md` | Candidate change | Pending |
| EG.PS8.10 | Rollback rehearsal: on an unpushed scratch branch from the candidate, the successor change of Section 14 (9.0.0 restoring the 7.0.0 rules, the 8.0.0 archive, pins, a row draft) passes the bundle validator, adapter check and contract check, and its workflow step 3 still accepts a store-approved fixture packet | D.PS8.1, D.PS8.3, D.PS8.9; 6 | Verified | Scratch build and checks | static | Yes / Gate-test session | All pass | `eg10-rollback.md` | Candidate change | Pending |
| EG.PS8.11 | The tier path file denies every CODEOWNERS pattern and pin-set file (read at run time) and each listed path; allows only the allowlist; removing a deny entry, or adding a denied path to the allowlist, fails | D.PS8.10; 3 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg11-tier-paths.md` | File or CODEOWNERS change | Pending |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG.PS8.2 to EG.PS8.8, EG.PS8.10, EG.PS8.11 | Builder session | This Planner session (Sections 8 and 13) | Gate-test session, top-level, none of the sessions excluded in Section 8.7 | Repository owner | Pending: session IDs in each record |
| EG.PS8.1, EG.PS8.9 | Builder session | This Planner session | Reviewer session (static checks) | Repository owner | Pending: review records |

Validators MUST reject missing roles, Builder self-approval, and forbidden identity combinations; review evidence proves actual independence.

## 14. Rollback

Before the merge: close the pull request; nothing changes. After it: a reviewed successor version (9.0.0) restores the 7.0.0 rules, archives 8.0.0, moves the pins and adds a row; no monthly limit blocks it. Packets approved in the store under 8.0.0 keep that version through build and closure (standard Section 12): the successor keeps workflow step 3's acceptance of store records, the store check and the index check until no such packet is open, and new plans return to `docs/plans/`. EG.PS8.10 rehearses this before activation. Verification after a real rollback: the successor's validators pass.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| R-1 Owner-only merges are rules, not locks (one account, zero approvals): an agent could merge a forged index row in its own pull request and cite it from a later one; the same admin could lift the backup's protection | medium | Owner discipline; PD-6 C makes approvals visible on main | Owner | Proposed: 2027-01-31 | Activation row item (9) |
| R-2 Relayed approval recorded by an agent | medium | PD-8 A text; PD-6 C | Owner | Per PD-8 | Activation |
| R-3 Store unreadable by cloud sessions and CI | low | Index on main under PD-6 C; read access needs its own plan | Owner | None | Not closed here |
| R-4 A Tier C build diff unchecked if PD-3 A | medium | Plan-time check; reviewer | Owner | Per PD-3 | Activation |
| R-5 Timeline slip past O127 | low | PD-5 A; next month's slot | Owner | 2026-10-31 23:59 UTC | Activation |
| R-6 A build pull request writes N/A for its plan, or cites a real approved plan that is not the one it builds | medium | Reviewer checks the Authority section against the diff | Owner | Proposed: 2027-01-31 | Activation row item (9) |
| R-7 The pull-request governance job is not required, so a body edited after the last required run is flagged but not blocking | low | Re-run on edit; reviewer; making it required is a branch-protection change outside this plan | Owner | Proposed: 2027-01-31 | Activation row item (9) |
| R-8 A session can add a new forged review record (add-only stops changes, not additions) | medium | Index review-set hash under the owner's merge; reviewer identity in each record | Owner | Proposed: 2027-01-31 | Activation row item (9) |
| R-9 Under PD-5 B, no independent pass confirms that revision 1.1.0 fixes the pass 1 findings, and the security role does not confirm its SF findings at plan level | medium | The build's first and final Full Context Reviews and security passes re-verify each RF and SF fix in the code (EG.PS8.9); a plan gap they find stops the build as a planning defect | Owner | The activation merge | The owner's exception row |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg1` to `eg11` records in `docs/evidence/plan-standard-v8-activation/` | EG.PS8.1 to 11 | 1.1.0 | Per gate | Candidate SHA | This repository; plan store | Pending | Builder, gate-test session or owner | Per gate | Pending | Permanent | Pending | Static and unit proofs show structure, not who typed a message |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Plan pass 1 of 3 | Plan Reviewer | Full Context | Blob `3b5816bb` | `5c898642` | Session `0428199d`; independent | Whole plan, draft | RF-1 to RF-19; addressed in 1.1.0 | N/A | REQUEST CHANGES | 2026-10-23 19:02 UTC | `plan-review-pass1-adversarial-2026-10-23.md` |
| 1 | Plan pass 1 of 3 | Security Reviewer; security pass done | Full Context | Blob `3b5816bb` | `5c898642` | Session `b92046fc`; independent | Whole plan, draft | SF-1 to SF-14; addressed in 1.1.0 | N/A | REQUEST CHANGES | 2026-10-23 19:10 UTC | `plan-review-pass1-security-2026-10-23.md` |
| 2 | Plan pass 2 of 3 | Plan Reviewer and Security Reviewer | Full Context | Pending | 1.1.0 head | Fresh sessions | Whole plan | Pending | N/A | Not run if the PD-5 B exception binds; otherwise pending | Pending | Pending |

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Owner merge | Activation PR; approval record PRs; index PRs | Owner | N/A | Owner's act | `AUTHORIZATION_REQUIRED` |
| Push with `.github/` change | Every push of the activation branch (workflows, CODEOWNERS, PR template) | Default git identity | Per message | Owner message | `AUTHORIZATION_REQUIRED` |
| Backup setup and pushes | PD-2 remote; each store push | Owner | Per message | Owner message | `AUTHORIZATION_REQUIRED` |
| Drill reads | Clone of the backup and read of its protection (EG.PS8.8) | Owner, or a session the owner names | At most 24 hours | Owner message naming the commands | `AUTHORIZATION_REQUIRED` |

Repository references describe the planned boundary but never replace interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

Not ready: PD-1 to PD-10 open, pass 2 pending or skipped under the PD-5 B exception, no approval, nothing built. Closure needs EG.PS8.1 to EG.PS8.11 `PASS`, the owner's merge, and a closure record in `docs/evidence/plan-standard-v8-activation/`.
