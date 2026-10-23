# Plan Standard 8.0.0 Activation Plan (core scope)

Revision 1.0.0, the first revision. It plans the activation of the core-scope draft of plan standard 8.0.0 (local commit `08c40268` on branch `docs/standard-docs-tier-c-draft`, not pushed). Nothing in it is reviewed, approved or built.

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID and revision | `VERIDEX-PLAN-STANDARD-8-ACTIVATION` revision 1.0.0 |
| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |
| Owner / approver | Platform Engineering / repository owner. The plan is reviewed and approved under standard 7.0.0, which is in force: the owner's typed message recorded in an approval record, published by the owner's merge (`AGENTS.md`, Plan approvals and review counts). The activation itself binds only by the owner's merge of the activation pull request (standard Section 12) |
| Planner / model | Planner, Claude Code session cbc7fa6f-10a8-4e3d-931d-1763287cc07e / `claude-opus-5-5` (Claude Opus 5.5) |
| Created / revised | 2026-10-23 18:14 UTC / 2026-10-23 18:25 UTC |
| Target | GitHub repository veridexaicom-source/Veridex-Platform (repository files and CI) and the local plan store repository; no cluster or host target |
| Ledger rows / parent / ID registry | `docs/evidence/gate-ledger.md` rows O90, O112, O113, O121, O124, O126, O127; parent: none; registry: `docs/plans/veridex-plan-standard-8-activation-id-registry.yaml` |
| Supersedes | None |

Planner provenance: the session's first turn ran on `claude-sonnet-5-5` and only replied that the model was wrong; it read and wrote nothing. Every planning step ran on `claude-opus-5-5` after the model switch. The plan reviewer confirms this from the session transcript (standard Section 7).

## Decisions

### Open Decisions

#### PD-1: Are recovery, restore and incident runbooks Tier B or Tier C for plan review?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Tier B, as drafted. Add one sentence: a runbook that governs a Section 12 trigger or a security-controlling path (for example `docs/runbooks/temporal-authorization.md`, `docs/security/d6-sops-migration-runbook.md`) stays Tier A by the general rule | Keeps an adversarial loop on the documents an operator follows during an outage. Costs two passes instead of one for about eight files. The extra sentence removes a doubt the draft leaves. Reversible by a later minor version |
| B | Tier C like all other documentation | Lightest. A wrong restore step is found during an incident, not in review; recovery is already unproven (`AGENTS.md` Section 2). Reversible, but a bad runbook may already be in use |
| C | Tier A for every runbook | Strongest review. Three passes and a security role for low-risk procedures such as `docs/runbooks/github-actions-cost-review.md`. Slows routine edits |

- Recommended: Option A — runbooks are the recovery path, so they keep an attack loop, and the extra sentence closes the auth and secrets runbook gap without new rules. The recommendation does not decide.

#### PD-2: How is the plan store backed up?
- Decider: repository owner
- Needed by: EG.PS8.8 and the activation merge

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | A private GitHub repository as a push-only remote, no pull-request flow, with force-push and deletion blocked on its main branch. The owner creates it and authorizes the first push | Off-machine copy within minutes of each commit. GitHub refuses history rewrites, so a swapped approval commit is visible. Cloud sessions and CI can read it if the owner grants access, so a build that cites a plan is repeatable (standard Section 6). Costs one repository and the owner's setup. A push there is a write to a shared system, so agent pushes need the owner's authorization or a standing ledger row; otherwise the owner pushes. Plans then sit on GitHub, which the draft allows only if the owner decides. Reversible by deleting the remote |
| B | A scheduled copy: a daily `git bundle` of the store to a second disk or a cloud-synced folder | No new GitHub repository. Loses up to a day of commits. Does not stop a history rewrite and gives cloud sessions and CI nothing to read. Depends on workstation scheduling, so it is not declared or repeatable |
| C | Both A and B | Two copies. Twice the setup and two restore paths to drill |

- Recommended: Option A — it is the only option that also answers history rewrite, cloud and CI reach, and the Repeatable rule, at the cost of one owner setup step. The recommendation does not decide.

#### PD-3: Is Tier C eligibility checked by a machine?
- Decider: repository owner
- Needed by: D.PS8.7 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Human only, as drafted: the Tier C plan names its paths and the one reviewer checks them | No new code. A mis-tiered plan gets one non-adversarial pass, and its Tier C build may change a Tier A path with one review. The error is found late or never |
| B | The plan-store check also compares a Tier C plan's declared paths with the Tier A and Tier B path list | Cheap. Runs only on the owner's machine and only checks what the plan declares, not what the build changes |
| C | B, plus a CI check in `scripts/lint-pr-governance.py`: a pull request whose description declares Tier C fails when its diff touches a Tier A or Tier B path | Checks what actually lands, in a required check, without the plan store. Adds one protected gate test. If the check needs a workflow change, the push needs the owner first (`AGENTS.md` Section 12) |

- Recommended: Option C — the machine checks the build diff, which is where a wrong tier does harm, and a reviewer can still raise the tier. The recommendation does not decide.

#### PD-4: Where does the plan-store check live?
- Decider: repository owner
- Needed by: D.PS8.6 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | A `--store PATH` mode of `scripts/check-plan-approval.py`, reusing its record checks, with tests added to `tests/test_check_plan_approval.py` | One checker for both record kinds. The tests already run in CI and the file is already pinned by CODEOWNERS and owner-merged (row O121). No `.github/` change |
| B | A new `scripts/check-plan-store-approval.py` and test file | Clear separation. Needs a CODEOWNERS line and a new CI test step, both under `.github/`, so every push needs the owner first. Duplicates record parsing |
| C | A script inside the plan store | Closest to the data. Not reviewed or tested by this repository's CI, and an agent could change it in the same commit as a forged record |

- Recommended: Option A — it reuses tested code, keeps the check under owner-merged review, and needs no `.github/` change. The recommendation does not decide.

#### PD-5: Does activation go ahead if the independent reviews are not finished by 2026-10-30?
- Decider: repository owner
- Needed by: 2026-10-30 23:59 UTC

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | No. The reviews finish; if the activation pull request is not merged by 2026-10-31 23:59 UTC, row O127 lapses unused and 8.0.0 activates as the first activation of November | No review is cut. The delay is days: O127 says the normal limit no longer blocks from 2026-11-01. Risk: another standard activation, such as the one for D.CSB.2 (row O124), merges first in November and pushes this one to December |
| B | Yes. The owner approves the last reviewed revision with open findings accepted and merges by 2026-10-31 | Meets the date. Accepts unreviewed Tier A changes to the approval control, which the 7.0.0 review found forgeable (row O126, SEC-1). Undoing an activation needs a reviewed successor change |
| C | Split: activate only what is reviewed by the date and the rest later | Hits the date for part. Two activation bundles, two sets of pins, and the parts are not independent (the monthly limit and the plan store both change Section 12 and the same validator) |

- Recommended: Option A — the deadline costs at most a few days, while a cut review on the approval control is hard to undo. The recommendation does not decide.

#### PD-6: How is a plan-store approval shown to come from the owner?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | As drafted: the typed message quoted in the record is the only evidence; a reviewer reads the named session transcript | Lightest. Reverses row O126 item (3), which accepted no risk for approval identity, so the activation row must accept that risk with an expiry. A forged record in a store nobody else sees stays hidden, and an agent may merge the build pull request that cites it (Agent Merges). Transcripts are harness-specific and editable by the same user |
| B | The owner commits each approval record with a signing key that agent sessions cannot use; the check verifies the signature against an allowed-signers file in this repository | Strong while key custody holds. Agents run as the same operating-system user, so a cached key defeats it. Key custody is a Section 12 secrets matter needing its own authorization and row. Adds owner steps per approval |
| C | An owner-merged approval index: the agent adds one row (plan ID, revision, plan-store SHA, plan SHA-256, record SHA-256) to `docs/evidence/plan-store-approvals.md` in a pull request that only the owner merges; CI checks each row's form and that a build pull request's plan reference matches a row on main | Restores the 7.0.0 control that the owner's merge confirms the approval, and gives CI a check without reading the store. One small pull request per approval, which can ride with the daily ledger batch. The owner merge is a rule, not a lock: one GitHub account merges every pull request. Reversible by a later row |

- Recommended: Option C — it keeps plans out of this repository but keeps the one control that review pass 1 of 7.0.0 found necessary. The recommendation does not decide.

#### PD-7: How is a plan already in this repository approved when it is revised after activation?
- Decider: repository owner
- Needed by: D.PS8.1 build start

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | It stays in place and keeps the 7.0.0 path: an approval record under `docs/evidence/`, checked by `scripts/check-plan-approval.py` in CI and merged by the owner | Open plan pull requests such as #723 continue unchanged. Two approval paths exist until the old plans close. No migration |
| B | A material revision moves it to the plan store as a new file that links to the old path | One approval path. Forces a move during review, breaks links and pins that name the old path, and contradicts the draft `docs/plans/README.md` |

- Recommended: Option A — the draft already keeps old plans in place, and only this option gives them a defined approval path. The recommendation does not decide.

### Closed Decisions

None closed.

## 1. Objective

Plan standard 8.0.0 (core scope) is active, through one owner-merged activation pull request whose rules, validators and aligned documents agree, with the plan store's approval records machine-checked and backed up.

The core scope is exactly five changes from 7.0.0: (1) Tier C plan review for documentation-only plans, runbooks per PD-1, the Tier A exclusion list unchanged; (2) Claude Opus 5.5 preferred, not required, as Planner model; (3) a local plan store for new plans, review records and approval records, with plan references in build pull requests and ledger rows kept in this repository; (4) the bare-assent and relayed-text sentences removed from the plan-approval rule in `AGENTS.md` Governing Decisions and build-workflow step 4, with `AGENTS.md` Section 4 rule (2) and Section 16 unchanged; (5) the monthly activation limit dropped.

## 2. Preconditions and Dependencies

| Dependency | Required state | Evidence | Today |
| --- | --- | --- | --- |
| Row O127 (monthly-limit exception) | Binding before the activation merge | Merged in PR #742, main `66647b7b` | VERIFIED: binding; expires 2026-10-31 23:59 UTC |
| Draft rules | Commit `08c40268`, input only; the builder copies and fixes it (Section 8.1) | Local branch `docs/standard-docs-tier-c-draft` | VERIFIED: local, unpushed; archive copy equals the 7.0.0 blob `e300f106` |
| Plan store | Git repository with its README commit | `9e0a5695` in the local plan store | VERIFIED: one commit, no remote, no approval records |
| This plan's approval | Approval record under 7.0.0, owner-merged | `docs/evidence/plan-standard-v8-activation/` | Not started |
| Open decisions | PD-1 to PD-7 closed | Decisions | Open |
| PR #741 (quoted-paths test) | Merged, or the bundle's local test run shows the failure predates it | PR #741 | Open; VERIFIED not wired into any workflow, so it does not block CI |
| Plan PR merge method | Merge commit, not squash, so the reviewed SHA the approval record names is reachable from main | `scripts/check-plan-approval.py` | VERIFIED: PRs #740 and #742 merged with merge commits |

Timeline (UTC). The plan draft pull request opens 2026-10-23. Plan review passes 1 to 3 (security role in the first and last), with up to two revisions, finish by about 2026-10-25, then the owner's approval message. The bundle is built, gate-tested and reviewed by about 2026-10-30. The owner merges the activation pull request by 2026-10-31 23:59. This is tight: recent Tier A plans needed more passes than the cap (rows O119 to O125), and the bundle needs a separate gate-test session and its own review passes. A slip costs days, not a month (PD-5).

## 3. Scope

### 3.1 In Scope

Deliverables D.PS8.1 to D.PS8.9 (Section 6), built in one activation pull request (standard Section 12), with the draft defects of Section 8.1 fixed.

### 3.2 Out of Scope

WITHDRAWN status, evidence validity windows, provenance fields, iteration definitions, and any other rule not in the five core changes. Any change to `AGENTS.md` Section 4 rule (2) or Section 16, the maturity states, build-review caps, the packet scaffold's structure, branch protection, or any live system.

### 3.3 Prohibited Shortcuts

No agent merges the activation pull request or an approval record pull request. The Builder never authors or edits a protected gate test. No pin moves except in the change that edits the pinned file. No committed plan-store history is rewritten; every change, including an updated owner report, is a new commit.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository and plan-store files only |
| Security | Yes | Changes the approval control, validators, pins and the manifest: security-controlling paths (`AGENTS.md` Section 14), so Tier A |
| Tenancy | No | No tenant data |
| Migration | No | No schema; document transition is in Section 12 |
| Stateful work and recovery | Yes | The plan store becomes the record of plans and approvals; backup and a restore drill are required (D.PS8.8) |
| Section 12 trigger | No | No trigger area. Owner actions: activation merge, approval record merges, plan-store backup setup |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Plan storage and revision | Planner | A new plan or revision | Template | Plan-store commit | Plan review finding | `MODIFIED` |
| Tier C plan review | Reviewer | A documentation-only plan | Plan, its declared paths | One-pass verdict, or escalation to Tier B | Owner report | `NEW` |
| Plan approval in the store | Owner, recorded by the agent | Owner's typed message | Plan-store commit | Approval record, plus PD-6 control | Check failure; no build | `MODIFIED` |
| Plan-store approval check | Builder before a build; CI tests | Build preflight | Store path, records | Pass or named failure | Build blocked | `NEW` |
| Standard activation limit | Owner | Activation pull request | Ledger | None after 8.0.0 | N/A | `RETIRED` |

## 5. Invariants

1. A plan-store approval record is accepted only if its plan file, blob, SHA-256, revision and times match the plan at a commit reachable from the store's main branch.
2. No session approves its own plan, and no agent merges an approval record or the activation pull request.
3. A plan that changes any path on the Section 10 Tier A list is never reviewed as Tier C.
4. Every deterministic rule the standard adds has a validator with a passing baseline and a failing mutation before activation (standard Section 8).
5. Records approved under 7.0.0 stay checked and valid; history is never rewritten.
6. Before the owner's merge, 7.0.0 is in force; after it, 8.0.0 is; no state mixes them.

## 6. Deliverables

All deliverables land in one activation pull request, Tier A, owner-merged; evidence goes to `docs/evidence/plan-standard-v8-activation/`.

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.PS8.1 | Standard 8.0.0 with Status `ACTIVE`, draft fixes and closed PD outcomes; 7.0.0 archive copy | Platform Engineering; `docs/plan-and-phase-standard.md`, `docs/archive/plan-and-phase-standard-7.0.0.md` | PD-1, PD-6, PD-7 | Tier A; owner merge | Gate-test session | Archive blob equality; validator snippets | Specified to Verified | EG.PS8.1 | `eg1-standard.md`; static | Archive content-addressed | Close the PR before merge; reviewed successor after | EG.PS8.1 `PASS` |
| D.PS8.2 | Every document that restates a changed rule agrees with 8.0.0 | `AGENTS.md`; `docs/build-workflow.md` (version 1.2); template and profile `-v6`; `docs/plans/README.md`; `docs/templates/plan-approval-record.md`; `docs/evidence/ledger-pending/README.md`; `agent-skills/docs/agents.md`; `docs/working-app-build-guide.md` | D.PS8.1 | Tier A; owner merge | Gate-test session | Restatement audit, both ways | Specified to Verified | EG.PS8.2 | `eg2-restatement-audit.md`; static | Audit is a fixed, re-runnable phrase list | As D.PS8.1 | EG.PS8.2 `PASS` |
| D.PS8.3 | Bundle validator and adapter pins describe the 8.0.0 bundle and fail closed | `scripts/validate-plan-standard-v6.py`, `scripts/check-build-phase-adapters.py` and their tests | D.PS8.1, D.PS8.2, D.PS8.9 (built after the row text) | Tier A; security-controlling; owner merge (row O121) | Gate-test session | Baseline plus mutations of Section 13 | Specified to Verified | EG.PS8.3 | `eg3-validator.md`; unit | Pins move only with the pinned file | As D.PS8.1 | EG.PS8.3 `PASS` |
| D.PS8.4 | The plan lint accepts any declared model ID and still rejects a missing one; the 7.0.0 archive is not linted as a plan; an option lints a named file as a plan wherever it lives, with the revision rules read from a named git repository, for the store check | `scripts/lint-plan-template.py`, `tests/test_lint_plan_template.py` | D.PS8.1 | Tier A; owner merge | Gate-test session | Model-cell cases of Section 13 | Specified to Verified | EG.PS8.4 | `eg4-plan-lint.md`; unit | Deterministic, offline | As D.PS8.1 | EG.PS8.4 `PASS` |
| D.PS8.5 | The contract manifest matches the changed `AGENTS.md` parts and names the activation row | `docs/governance/agent-contract-manifest.json`; `tests/test_check_agent_contract.py` | D.PS8.2, D.PS8.9 | Tier A; owner merge | Gate-test session | Contract check and mutations | Specified to Verified | EG.PS8.5 | `eg5-contract.md`; unit | `--write-manifest` is deterministic | As D.PS8.1 | EG.PS8.5 `PASS` |
| D.PS8.6 | Plan-store approval records are machine-checked; in-repo records stay checked as today | Per PD-4; default `scripts/check-plan-approval.py` and `tests/test_check_plan_approval.py` | D.PS8.1, PD-4, PD-7 | Tier A; owner merge | Gate-test session | Fixture stores built in a temporary folder | Specified to Verified | EG.PS8.6 | `eg6-store-check.md`; unit | Read-only, store path is an argument | As D.PS8.1 | EG.PS8.6 `PASS` |
| D.PS8.7 | Build pull requests: plan reference checked against the approval index, and Tier C diffs kept off Tier A and B paths | Per PD-3 and PD-6; `docs/evidence/plan-store-approvals.md`, `scripts/lint-pr-governance.py` and tests | D.PS8.6, PD-3, PD-6 | Tier A; owner merge; a `.github/` change needs the owner before push | Gate-test session | Cases of Section 13 | Specified to Verified | EG.PS8.7 | `eg7-pr-checks.md`; unit | Deterministic | As D.PS8.1 | EG.PS8.7 `PASS`, or withdrawn if PD-3 A and PD-6 A |
| D.PS8.8 | The plan store has the chosen backup and a passed restore drill | Owner (setup); plan store | PD-2, D.PS8.6 | Tier A; owner authorizes setup and pushes | Gate-test session runs the drill | Restore into an empty folder | Specified to Verified | EG.PS8.8 | `eg8-restore-drill.md`; integration | Drill re-runnable; restore is a clone | Remove the remote; the store is unchanged | EG.PS8.8 `PASS` |
| D.PS8.9 | The binding activation row, appended after every row on main, with the activation pull request link | `docs/evidence/gate-ledger.md` | D.PS8.1 (the row text is drafted before D.PS8.3 to D.PS8.5 pin it) | Tier A; owner-only merge | Reviewer checks text | Pinned by D.PS8.3 | Specified to Verified | EG.PS8.9 | `eg9-activation.md`; static | Append-only | Later row and successor change | EG.PS8.9 `PASS` |

### 6.1 Activation row content (D.PS8.9)

(1) Activate 8.0.0 through the activation pull request; the owner's merge is the event and its committer time the effective time. (2) The five core changes. (3) For plan-store records only, replace row O126 item (3) with the PD-6 outcome; in-repo records keep it (PD-7); under PD-6 C, add `docs/evidence/plan-store-approvals.md` to the owner-merge list of rows O121 and O126. (4) O127: the activation uses O127 if merged by 2026-10-31 23:59 UTC; otherwise it is the first activation of its UTC month under 7.0.0 Section 12. (5) The profile keeps the eleven roles O126 item (5) lists; none added. (6) Exceptions B, C and D of O90 carry unchanged. (7) 8.0.0 does not carry D.CSB.2 (rows O112, O113, O124, O126 item (4)). (8) Transition as Section 12. (9) Any risk the owner accepts through PD-3 A or PD-6 A, with an expiry. (10) Renumbering with the manifest's `declared_by`. Rollback: a later row and successor change.

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 8.0.0 rules and aligned documents | Pending plan review | Pending | N/A: no GitOps; effective on owner merge | N/A: no cluster | N/A: no workload | Pending EG.PS8.1, 2, 9 | Verified | None | Section 16 |
| Bundle validators (D.PS8.3 to D.PS8.5) | Pending plan review | Pending | N/A | N/A | N/A | Pending EG.PS8.3 to 5 | Verified | None | Section 16 |
| Plan-store check and backup (D.PS8.6, D.PS8.8) | Pending plan review | Pending | N/A | N/A | N/A | Pending EG.PS8.6, 8 | Verified | None | Section 16 |
| Build pull-request checks (D.PS8.7) | Pending plan review | Pending | N/A | N/A | N/A | Pending EG.PS8.7 | Verified, or withdrawn | None | Section 16 |

Specified evidence includes architecture and an independent adversarial plan-review record.

## Unit Register

Not applicable: one packet with no child units; Section 6 tracks its deliverables.

## 8. Technical Detail

### 8.1 Architecture and Ownership

The source is the draft at `08c40268`, copied by the Builder into the bundle and fixed as below. Severities are the Planner's view; reviewers set the binding ones.

| ID | Planner severity | Draft defect | Fix |
| --- | --- | --- | --- |
| DF-1 | high | Plan-store records have no machine check ("the agent checks this"), against standard Section 8 | D.PS8.6 |
| DF-2 | high | Nothing replaces "SHA reachable from main"; a rewritten store history can swap an approved commit | D.PS8.6 checks reachability from the store's main; PD-2 |
| DF-3 | high | Dropping the owner-merge proof reverses row O126 item (3) without naming it (append-only rule) | PD-6; row item (3) |
| DF-4 | medium | No approval path for revising a plan already in this repository | PD-7 |
| DF-5 | medium | A local-only store is workstation-only state for every build citing it, against Repeatable (standard Section 6) | PD-2 |
| DF-6 | medium | The plan lint skips files outside `docs/`, so a plan-store plan, and its Section 8 revision rules, are never checked; the 7.0.0 archive is not in `ARCHIVED_STANDARDS` | D.PS8.4, D.PS8.6 |
| DF-7 | medium | Stale restatements left: build-workflow Owner row, approval-record template, ledger-pending README, `agent-skills/docs/agents.md` lines 113 to 114, build guide line 210 | D.PS8.2 |
| DF-8 | medium | With the bare-assent and relayed-text sentences and the owner merge both gone, the word "directly" is the only guard against a relayed approval | PD-6; R-2 |
| DF-9 | low | The new Section 7 Tier C paragraph omits Section 10's runbook carve-out | D.PS8.1; PD-1 |
| DF-10 | low | Document control keeps a "Revision note" calling the text a draft; the validator's PROPOSED check misses it | D.PS8.1, D.PS8.3 mutation |
| DF-11 | low | Build workflow version and Revised time not moved | D.PS8.2 |

### 8.2 State and Data Model

Plan store layout as its README: `<plan-id>.md` and `<plan-id>/` holding `owner-report.md`, review records and `owner-approval-<UTC date>-rev<N>.md`. A plan reference is plan ID, store commit SHA and the file's SHA-256.

### 8.3 API and Event Contracts

The store check takes `--store PATH`, exits 0 only when every record passes, prints one line per failure, and treats a missing, non-git or symlinked store as a failure.

### 8.4 Transactions, Idempotency, and Ordering

The activation is one merge. Order: O127 binds (done), plan approved, bundle reviewed, owner merges before 2026-10-31 23:59 UTC or in November (PD-5).

### 8.5 Runtime and Capacity

Not applicable: no runtime component.

### 8.6 IIR Delivery

Immutable: pins, the archive blob, append-only ledger, content-addressed store commits. Idempotent: every check is read-only and re-runnable. Repeatable: clean checkout plus the store path; tests build fixture stores from nothing.

### 8.7 Agent-Team Charter

Not applicable: the profile is not used. Roles: Planner (this session); Plan Reviewer and Security Reviewer in sessions the owner starts, the final ones top-level (row O120 practice); Builder; a Gate-Test Implementer session separate from the Builder; owner.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Plan-store disk lost | Store gone | Builds cannot verify plans | Owner restores from backup (D.PS8.8) | Store check on the restored copy | None automatic; preflight fails |
| Store history rewritten | Approved commit unreachable | Store check fails | Owner | Compare with backup remote | Check failure |
| Forged or relayed approval record | Record present | Accepted by the check alone | Owner | PD-6 control | PD-6 C: no index row, CI fails |
| Cloud session or CI cannot read the store | None | Cannot plan, review or build from it | Owner | PD-2 A grants read | None |
| Plan mis-tiered as C | Plan approved on one pass | Tier C build | Reviewer raises tier | PD-3 C check | CI failure |
| Activation merged after O127 expiry | Merge in November | Valid only if first that month | Owner | Ledger check at merge | Reviewer |
| Activation row renumbered | Manifest names old ID | Contract check fails | Builder | Update `declared_by` | CI failure |

## 10. Observability and SLOs

Not applicable: no runtime. Signal: required CI checks on the activation pull request, and the store check's exit code at each build preflight.

## 11. Security and Privacy

Assets: approval identity, validator integrity, tier integrity, plan-store history. Trust boundaries: owner and agent session; local store and protected main; CI and the store (no access). Abuse cases and named tests: AC-1 forged record (EG.PS8.6, EG.PS8.7); AC-2 relayed approval (PD-6; R-2); AC-3 store history swap (EG.PS8.6, EG.PS8.8); AC-4 self-declared Tier C (EG.PS8.7); AC-5 validator weakened with its rule (pins, gate-test independence); AC-6 plan reference to an unapproved commit (EG.PS8.7). The store holds no secrets or tenant data. VERIFIED 2026-10-23 by read-only `gh`: one account authors and merges every pull request, zero approvals are required and code-owner review is off, so every owner-only merge is a rule, not a lock.

## 12. Migration and Compatibility

Before the merge 7.0.0 governs. After it: new plans go to the store; plans already in this repository follow PD-7; approved packets keep their version; open plan pull requests keep their counts; legacy approval records stay checked in CI; packets keep declaring the 6.0.0 scaffold. This plan's own records stay in `docs/evidence/plan-standard-v8-activation/`.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.PS8.1 | Archive blob equals main's 7.0.0 blob `e300f106`; standard reads 8.0.0, Status `ACTIVE`, no draft wording in document control; every closed PD outcome is in the text | D.PS8.1; 6 | Verified | `git rev-parse`, validator, review | static | Yes / Reviewer | All true | `eg1-standard.md` | Any byte change | Pending |
| EG.PS8.2 | Outside `docs/archive/` and dated evidence, no file restates a retired rule (Opus required, monthly limit, owner report in the PR, Tier B process documents, new plans in `docs/plans/`); every new rule restated in each file listed in D.PS8.2 | D.PS8.2 | Verified | Fixed phrase list, run both ways | static | Yes / Reviewer | Zero stale hits; zero missing | `eg2-restatement-audit.md` | Any doc change | Pending |
| EG.PS8.3 | Validator passes the bundle and fails each mutation: every new required sentence removed, each archive byte flipped, the 7.0.0 and 8.0.0 activation rows edited or duplicated, the draft wording restored, each adapter pin moved | D.PS8.3; 4 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg3-validator.md` | Any pinned file change | Pending |
| EG.PS8.4 | Lint passes a plan declaring `claude-opus-5-5` and one declaring another model ID; fails an empty, placeholder, two-model or malformed cell; does not lint the 7.0.0 archive; lints a plan outside `docs/` when told to; existing suite green | D.PS8.4 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg4-plan-lint.md` | Lint change | Pending |
| EG.PS8.5 | Contract check passes; each changed part's `declared_by` names the activation row; a one-byte change to Governing Decisions without a manifest update fails; the FLOOR list is unchanged from main | D.PS8.5 | Verified | Check and pytest | unit | Yes / Gate-test session | All true | `eg5-contract.md` | `AGENTS.md` change | Pending |
| EG.PS8.6 | Store check passes a valid fixture store and fails each of: blob, SHA-256, revision or times mismatch; commit off the store's main; plan failing the template lint; against the plan's previous store commit, a deleted or reused decision ID, a reopened closed decision, or a revised time that does not move forward; message without the SHA; symlinked record; missing or non-git store. Existing in-repo record tests stay green | D.PS8.6; 1, 5 | Verified | pytest | unit | Yes / Gate-test session | 100 percent | `eg6-store-check.md` | Checker change | Pending |
| EG.PS8.7 | A Tier C pull request touching a Tier A or B path fails; a plan reference without a matching index row fails; a canonical-plan line that is neither N/A with a reason, a path under `docs/`, nor a plan reference fails; a duplicate index row fails; a valid pull request passes; the bodies of all open pull requests at build time still pass, or each failure is listed for the owner | D.PS8.7; 2, 3 | Verified | pytest | unit | Yes / Gate-test session | 100 percent, or withdrawn by PD-3 A and PD-6 A | `eg7-pr-checks.md` | Lint change | Pending |
| EG.PS8.8 | A clone from the backup into an empty folder has the same main SHA as the store and passes the store check; under PD-2 A, the backup's main-branch protection, read by the owner or under the owner's authorization, shows force-push and deletion disabled (no force-push is attempted) | D.PS8.8; 1 | Verified | Dated drill | integration | Yes / Gate-test session | Both true | `eg8-restore-drill.md` | Backup change | Pending |
| EG.PS8.9 | The activation row follows every row on main at the candidate's base, names O127, O126 item (3) and O90; the first and final Full Context Reviews and the security pass return no open material finding on the exact candidate SHA; required checks green; the owner merges | D.PS8.9; 2, 6 | Verified | Ledger read, review records, `gh` | static | Yes / Owner | All true | `eg9-activation.md` | Candidate change | Pending |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG.PS8.2 to EG.PS8.8 audit, tests and drill | Builder session | This Planner session (Section 13) | Gate-test session, top-level, separate from Planner and Builder | Repository owner | Pending: session IDs in `eg2` to `eg8` records |
| EG.PS8.1, EG.PS8.9 | Builder session | This Planner session | Reviewer session (static checks) | Repository owner | Pending: review records |

Validators MUST reject missing roles, Builder self-approval, and forbidden identity combinations; review evidence proves actual independence.

## 14. Rollback

Before the merge: close the pull request; nothing changes. After it: a reviewed successor change and a later row restore 7.0.0 text from the archive (no monthly limit then blocks it). Plan-store approvals made meanwhile keep the version they were approved under. Verification: the validator for the restored bundle passes.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| R-1 Owner-only merges are rules, not locks (one account, zero approvals) | medium | Owner discipline; PD-6 C makes the act visible | Owner | None | Not closed here |
| R-2 Relayed approval recorded by an agent | medium | PD-6 | Owner | Per PD-6 | Activation |
| R-3 Store unreadable by cloud sessions and CI | medium | PD-2 A | Owner | Per PD-2 | Activation |
| R-4 Tier C judged by people | medium | PD-3 C | Owner | Per PD-3 | Activation |
| R-5 Timeline slip past O127 | low | PD-5 A; November slot | Owner | 2026-10-31 23:59 UTC | Activation |
| R-6 A build pull request that writes N/A for its canonical plan escapes the PD-6 C match | medium | Reviewer checks the Authority section; EG.PS8.7 refuses any other unreferenced form | Owner | None | Not closed here |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg1` to `eg9` records in `docs/evidence/plan-standard-v8-activation/` | EG.PS8.1 to 9 | 1.0.0 | Per gate | Candidate SHA | This repository; plan store | Pending | Builder or gate-test session | Per gate | Pending | Permanent | Pending | Static and unit proofs show structure, not who typed a message |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Plan pass 1 of 3 | Reviewer and Security Reviewer | Full Context | Pending | Plan PR head | Fresh sessions | Whole plan | Pending | N/A | Pending | Pending | Pending |

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Owner merge | Activation PR; approval record PRs | Owner | N/A | Owner's act | `AUTHORIZATION_REQUIRED` |
| Push with `.github/` change | Only if D.PS8.7 needs one | Default git identity | Per message | Owner message | `AUTHORIZATION_REQUIRED` |
| Plan-store backup setup and pushes | PD-2 remote | Owner | Per message | Owner message | `AUTHORIZATION_REQUIRED` |

Repository references describe the planned boundary but never replace interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

Not ready: PD-1 to PD-7 open, no review, no approval, nothing built. Closure needs EG.PS8.1 to EG.PS8.9 `PASS`, the owner's merge, and a closure record in `docs/evidence/plan-standard-v8-activation/`.
