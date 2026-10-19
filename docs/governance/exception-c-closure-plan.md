# Exception C Closure and Hardened Gate Shell Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-EXCEPTION-C-CLOSURE` |
| Plan revision | `1` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` from the merge of pull request #684, `VERIFIED`: standard Document control and gate-ledger rows O82 and O83 on `origin/main`) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-19 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files, CI and repository settings; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 9, 11, 13.1, 18; gate-ledger rows O82 (scoped exceptions A and C), O83 and O84 (split of the closed packet, merged with pull request #687); the consolidated proposed row at `docs/evidence/review-record-gate-plan/proposed-ledger-row-consolidated-draft.md` (a proposal, not in the ledger; every owner decision below marked "relayed" binds only when a ledger row merges) |
| Parent plan/register | None. Sibling plans, not parents: `docs/governance/review-record-chain-plan.md` (`VERIDEX-REVIEW-RECORD-CHAIN`, the record-chain half) and `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`). This plan depends on neither (Section 2). |
| ID registry | `docs/governance/exception-c-closure-plan-id-registry.yaml` (scope `EXC`) |
| Supersedes | Half of `VERIDEX-REVIEW-RECORD-GATE` (`docs/governance/review-record-gate-plan.md`, revisions 1 to 5, stopped at `BLOCKED_REVIEW_CAP` at its review pass 5 on finding P5-M1, which sits only in the record-chain half; that file is marked `SUPERSEDED`) and, through it, part of the closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS` (revisions 1 to 2.4, stopped at `BLOCKED_REVIEW_CAP` at pass 5, row O84). Reviews of the closed packet: `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md` to `plan-review-va1-pass5-2026-10-19.md`. Reviews of the old plan: `docs/evidence/review-record-gate-plan/plan-review-rrg-pass1-2026-10-19.md` to `plan-review-rrg-pass5-2026-10-19.md`. The owner chose this split after that cap (relayed, `DOCUMENTED`). This plan starts a fresh review count: its first review is pass 1. |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, a branch protection change or a
merge.

# Phase EXC-1 — Exception C closure and the hardened gate shell

## 1. Objective

Close scoped exception C before 2026-12-11. Exception C (row O82, item 4) says
Section 11 requires branch protection to require independent ownership review for
changes to the standard, its validators and the governance adapters, that today it
does not (required approving reviews 0, code-owner review off, one account), and
that if the gap is not closed by 2026-12-11 the exception lapses and the standard,
validators and adapters revert to an unapproved state. The owner states a lapse is
unacceptable (row O84). This plan is the deadline-critical half of the old plan:
nothing in it depends on the record-chain half (`VERIDEX-REVIEW-RECORD-CHAIN`).

What closes the gap, and who does it:

- Code cannot supply independence. Two owner actions close it: (1) a second
  eligible reviewer and a named deputy, each a person other than the authoring
  human, whose credentials no agent session can reach, both listed as effective code
  owners of every governed path (Section 8.1.1); and (2) branch protection on `main`
  requiring pull request review with code-owner review and at least one approval,
  stale-review dismissal, admin enforcement, no ruleset bypass actor and no classic
  bypass allowance for the authoring account. The plan's part is to define the
  steps, the evidence, the test and the dates, to prepare the CODEOWNERS change
  (itself a `.github/` edit needing the owner's typed authorization) and to record
  the result.
- A hardened shell for the required check `plan-review-gate`, so that a pull request
  cannot satisfy or bypass it, built and live-tested before any record-chain work
  starts.

Owner decisions on record (relayed, `DOCUMENTED`, binding only when a ledger row
merges):

- The closure definition: exception C is considered closed once `EG.EXC.1`
  (independent review enforced), `EG.EXC.3` (the hardening specification security
  review) and `EG.EXC.4` (live tests and implementation review) have passed; `D.EXC.5`
  depends on `D.EXC.1`, `D.EXC.3` and `D.EXC.4` only.
- The route: an independent security review of the gate mechanics and the CI
  hardening, then the owner's final approval. The reviewer is the designated primary
  SecOps escalation contact or an independent SecOps reviewer not involved in
  drafting or in earlier review passes of this plan or its predecessor. The role is
  `<SecOps reviewer handle, owner to fill>` and is recorded in a ledger row; this
  plan names no person.
- Deputy: the deputy may serve as the independent reviewer or account if and only if
  the deputy gives the same formal attestation of independence as the second
  reviewer (a person other than the authoring human; credentials no agent session
  can reach) and was not involved in authoring or in earlier review passes of this
  plan or its predecessor. `EG.EXC.1` requires that attestation for both. Whether the
  deputy must be a different person from the second reviewer is `OD-X2`: if it is
  the same person, the deputy does not cover absence.
- "Its validators" includes test files, dependency pins and the validator's own test
  and requirements files; Section 8.1.1 lists every governed path.
- "Before Plan B proceeds" (row O84) means, after the second split, before the
  record-chain plan's validator deliverable starts: the shell is hardened
  (`D.EXC.4`), the live tests have passed and the independent security review of the
  mechanics is complete (`EG.EXC.3`, `EG.EXC.4`).
- A U4 failure (a retargeted pull request keeps the second reviewer's approval and
  can be merged) is a failure of the closure unless a compensating control is in
  place and tested. The control is the stateful rule `HD-3` (Section 8.3), tested in
  `EG.EXC.4` only.
- U1 to U4 are acknowledged as unconfirmed security-area findings; U5 is accepted as
  a recorded residual, not a rule (Section 15). The automatic-retarget variant of U4
  is covered by U4's acknowledged text; if the owner reads it as outside U4, it needs
  its own acknowledgement before the plan's pull request opens.

What this plan leaves unenforced (repeated in Section 15):

- The record chain (reviews as immutable records, Sections 9, 14 and 18 for the
  gated chain): the sibling plan. Until it ends, exception A2 stands.
- Session identity, reviewer model and independence cannot be proved by a script.
- Whether GitHub resolves duplicate or API-posted checks safely (U1 to U4 until the
  live tests), the cross-branch post of U5 (a recorded residual), required checks
  and branch protection (owner actions).

"Unapproved state" for exception C. Row O82 leaves the definition to a later row.
The proposed row offers the owner's wording and an honest alternative; the owner has
not chosen. The owner's wording cannot be implemented by a validator that only reads
a repository, and its end event differs from O82's ("until a valid independent
review is completed").

### Schedule (hard; dates are `ASSUMED` planner estimates except the ledger's)

Rules used: weekdays only (2026-10-19 is a Monday; every date below carries its
weekday); every governed pull request after branch protection is set waits up to 2
working days for the second reviewer or the deputy (`ASSUMED`); each push of a
candidate that differs under `.github/` needs a typed authorization; one trigger
wording is used throughout: on a miss, the planner proposes an extension or
lapse-handling row to the owner at once (the same day).

| Slot | Date | Content | Step owner | Last safe date, and what happens if missed |
| --- | --- | --- | --- | --- |
| B0 | from Tue 2026-10-20 | Owner-side onboarding for `D.EXC.1` may start; no closure is claimed before this plan is `Specified` | Repository owner | n/a |
| B1 | by Mon 2026-10-26 | Owner decides the route, designates the second reviewer, the deputy and the SecOps reviewer role (`OD-X2`) | Repository owner | Wed 10-28; if missed, row proposed at once |
| B2 | by Fri 2026-10-30 | Plan review closed and owner approval. The review count is fresh (pass 1 now); a plan can need up to five passes, and a material finding at pass 5 stops it again at `BLOCKED_REVIEW_CAP` for an owner decision, which moves every later date. The plan's own pull request also waits for the ledger row acknowledging the unconfirmed findings | Reviewer, owner | Tue 11-03 |
| B3 | by Fri 2026-11-06 | CODEOWNERS pull request merged (Tier A full review loop plus a security pass, typed authorization naming file and push; no second-reviewer wait yet; this loop has no slack beyond the five working days after approval); `D.EXC.2` contract merged; `D.EXC.3` specification drafted locally (no candidate branch for `D.EXC.4` is pushed before the `D.EXC.3` review merges) | Owner, builder | Tue 11-10; if missed, row proposed at once |
| B4 | by Tue 2026-11-10 | `D.EXC.3` specification security-reviewed by the SecOps reviewer role; review record merged | Security reviewer | Thu 11-12 |
| B5 | by Thu 2026-11-12 | Owner sets branch protection (dated read; `EG.EXC.1` live blocked-merge test); from here every PR waits for the second reviewer or the deputy. The `D.EXC.4` candidate branch is first pushed after B4's merge | Repository owner | Fri 11-13 |
| B6 | by Tue 2026-11-17 | `D.EXC.4` implementation security review recorded (evidence PR plus up to 2 days) | Builder, security reviewer | Tue 11-17; a material finding here makes B7 impossible before the checkpoint and the row is proposed at once |
| B7 | by Thu 2026-11-19 | `D.EXC.4` shell workflow merged (pull request opened 11-17, two-day wait, typed authorization naming `.github/workflows/plan-review-gate.yml`); the owner makes `plan-review-gate` required after a green and a red run on test pull requests and after the attach-to-head check of Section 8.3 | Owner | Fri 11-20 |
| B8 | **Fri 2026-11-20 checkpoint** | On track means all of: `D.EXC.1` closed (`EG.EXC.1`), `D.EXC.2` and `D.EXC.3` merged, `D.EXC.4` merged and the check required. If not, the row (extension, or lapse handling) is proposed at once | Planner | n/a |
| B9 | by Wed 2026-11-25 | Live U1 to U4 tests (including the automatic-retarget step), and the informational U5 cross-branch test (typed authorizations naming test branches, files, pushes and the user-token status post). A failed live test reopens `D.EXC.4`; the practical fallback is an extension row proposed at once (a dedicated GitHub App adds a secret, is a Section 12 trigger and needs a plan revision and review, so it cannot land before 12-11) | Owner, security reviewer | Fri 11-27; if a test fails or is not done, row proposed at once |
| B9b | by Fri 2026-11-27 | The SecOps reviewer reviews the live-test results; evidence pull request opened, merged by Tue 12-01; `EG.EXC.4` closes then | Security reviewer | Tue 12-01 |
| B10 | by Thu 2026-12-03 | `D.EXC.5`: evidence file and ledger row pull request opened Tue 12-01 (up to 2 days second-reviewer wait), owner merges | Repository owner | Tue 12-08; the extension row is proposed no later than Wed 12-02 if `EG.EXC.1`, `EG.EXC.3` or `EG.EXC.4` is still open |
| B13 | **Fri 2026-12-11** | Ledger expiry of exceptions A and C | n/a | n/a |

Honest assessment: exception C has five working days of slack after B10 (Thu 12-03
to Fri 12-11), but B3, B6 and B7 have none; one material finding in the `D.EXC.4`
implementation review moves the shell past the checkpoint. After `D.EXC.1` the second
reviewer or the deputy gates every pull request in the repository, rollback and
ledger pull requests included. No review loop is shortened to meet a date.

## 2. Preconditions and Dependencies

- Standard 4.0.0 `ACTIVE`; exceptions A, B, C live — `VERIFIED` (rows O82, O83 on
  `origin/main`). O79 is history and is not cited as governing. Row O84 is merged.
- The consolidated draft row is not merged. The relayed owner decisions above are
  `DOCUMENTED` only (owner message relayed to the planner, 2026-10-19, `UNKNOWN`
  whether typed) until the ledger row merges.
- Branch protection on `main` — `VERIFIED` by earlier reviewers' standing reads
  (2026-10-19): `strict: false`; 9 required
  contexts bound to app 15368 (GitHub Actions), none for these plans;
  `require_code_owner_reviews: false`; `required_approving_review_count: 0`;
  `dismiss_stale_reviews: true`; `require_last_push_approval: false`;
  `enforce_admins: true`; no rulesets (`rulesets` and `rules/branches/main` both
  `[]`); the repository is user-owned and private; merge, squash and rebase allowed.
  The classic field `bypass_pull_request_allowances` was not recorded in those reads
  and is `UNKNOWN` until `EG.EXC.1` reads it. Workflow default permissions are
  `read` and `can_approve_pull_request_reviews` is `false` (`VERIFIED`). The default
  `gh` identity of agent sessions is a repository admin (`VERIFIED`). Current values
  are `UNKNOWN` until `EG.EXC.1` reads them.
- `.github/CODEOWNERS` lists the single account for many governed paths, is
  last-match-wins (`DOCUMENTED`) and has overlapping lines (`/.claude/` and later
  `**/.claude/`, the same for `.codex/`, `.kilo/`, `.kilocode/`; `VERIFIED`); it does
  not list the validators' test files, dependency pins, the descendant instruction
  files `agent-skills/AGENTS.md` and `agent-skills/CLAUDE.md`, or the new evidence
  directories (Section 8.1.1).
- With one account GitHub does not let an author approve their own pull request
  (`DOCUMENTED`), so required code-owner review needs a second account. CODEOWNERS
  accepts the approval of any one listed code owner (`DOCUMENTED`), so the deputy's
  approval counts as much as the second reviewer's.
- Rulesets that require a workflow are an organization feature and the repository
  is user-owned, so source binding by ruleset is probably unavailable
  (`DOCUMENTED`; `UNKNOWN` until the owner reads the settings).
- The pull request timeline and issue-events endpoints (`DOCUMENTED` by the pass 5 reviewer's
  reading of the github/docs source: the issue events documentation lists `base_ref_changed` for the events endpoint and not for
  the timeline; `VERIFIED` by a live read at 2026-10-19T20:33Z with the default
  `gh` identity: pull requests #590, #562 and #315 each show one `base_ref_changed`
  event on both the timeline and the events endpoint). Behaviour with the job token
  (`pull-requests: read`) is `UNKNOWN` until `D.EXC.3` and the live test read it.
- Unconfirmed security findings U1 to U4 (Section 8.3), acknowledged by the owner in
  chat (relayed) and in the draft row; U5 accepted as a recorded residual. None is
  demonstrated, because testing needs a `.github/` push or a second account.
- Section 18: this plan's own pull request, a Tier A packet with U1 to U4 open, is
  not opened before the ledger row acknowledging them has merged. No such pull
  request is open now.
- Dependencies on the sibling plans: none. The record-chain plan depends on this one.
- Rule IDs of this plan: `HD-1` to `HD-3`. The old plan's mapping: `GEN-1` is
  `HD-1`, `RG-12` is `HD-2`, `RG-14` is `HD-3`.
- No dependency on any cluster component.

Identifier map from the superseded plan (the registry `alias_of` field holds only
3.x identifiers, so the mapping is recorded here and in the registry titles):

| Old identifier | This plan |
| --- | --- |
| `D.RRG.1`, `EG.RRG.1` | `D.EXC.1`, `EG.EXC.1` |
| `D.RRG.2` (hardening half), `EG.RRG.2` (hardening half) | `D.EXC.2`, `EG.EXC.2` |
| `D.RRG.3`, `EG.RRG.3` | `D.EXC.3`, `EG.EXC.3` |
| `D.RRG.7`, `EG.RRG.7` | `D.EXC.4`, `EG.EXC.4` |
| `D.RRG.8`, `EG.RRG.8` | `D.EXC.5`, `EG.EXC.5` |
| `D.RRG.2` (record half), `D.RRG.4` to `D.RRG.6`, `EG.RRG.4` to `EG.RRG.6` | the record-chain plan |

## 3. Scope

### 3.1 In Scope

- `D.EXC.1`: the second reviewer, the deputy, branch protection and the CODEOWNERS
  change, with evidence and tests.
- `D.EXC.2`: a hardening contract; `D.EXC.3`: the hardening specification and its
  security review.
- `D.EXC.4`: the hardened shell workflow, the hardening script, the CODEOWNERS
  guard test and the live tests.
- `D.EXC.5`: the owner's final approval row.

### 3.2 Out of Scope

- The record chain and its validator: `VERIDEX-REVIEW-RECORD-CHAIN`.
- Registry and identifier validation: `VERIDEX-PLAN-ID-REGISTRY`.
- Editing the standard, the ledger, `AGENTS.md`, `docs/build-workflow.md`.
- Executing any pull request file in the gate (Section 8.3).
- Changing branch protection or required checks by an agent.
- The dedicated GitHub App route for U5.
- Any cluster or runtime change.

### 3.3 Prohibited Shortcuts

- No skip flag, no default for a missing field, no "no base" mode; a check that
  cannot run fails.
- Do not weaken a control to pass a test; a rule is enforced only when a mutation
  test fails without it.
- No `.github/` edit, push or merge, and no branch protection change by an agent,
  without the owner's own typed message naming the branch, the exact file(s) and
  the push (`AGENTS.md` Sections 12 and 16).
- Do not call a change to a MUST a "reading": a deviation is a scoped exception
  row (scope, reason, expiry, affected Exit Gates) or a flow that meets the MUST.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| EXC-P1 Independent review of governed paths | GitHub branch protection | Every pull request touching a CODEOWNERS path | Pull request, second reviewer's or deputy's approval | Blocked or mergeable | PR author | `NEW` (owner setting) |
| EXC-P2 Hardened gate shell | GitHub Actions workflow `plan-review-gate.yml` | `pull_request_target` (base `main`) and push to `main` | Pull request as git objects, its timeline and events, one `main` commit | Pass or fail | PR author | `NEW` |
| EXC-P3 Mechanics security review | Independent SecOps reviewer | `D.EXC.3` and `D.EXC.4` candidates and the live-test results | Specification, workflow, hardening script, live-test results | Review record | Planner | `NEW` |

## 5. Invariants

1. A validator is read-only, deterministic, network-free (apart from CI fetch
   steps), wall-clock-free, and safe to rerun.
2. A missing, malformed or ambiguous input is an error, never a pass.
3. No code or configuration the judged pull request controls decides whether the
   gate passes: the gate runs one `main` commit's script and contract and reads the
   pull request only as git objects, its timeline and its events.
4. What the shell enforces about the required check: (a) a pull request whose head
   version of `.github/workflows/plan-review-gate.yml` is not structurally identical
   to the pinned shape, or that adds or changes any other workflow whose job id, job
   name, matrix value or `${{` expression in a job name could produce a protected
   check name, fails the gate (`HD-2`); (b) a pull request that adds or changes a
   workflow requesting `statuses: write`, `checks: write` or `write-all`, or
   referencing the statuses or check-runs API, fails the gate (`HD-2`); (c) a pull
   request whose base is not `main`, or whose timeline or events record that its
   base was ever changed, by hand or automatically, or whose event payload carries a
   base change, fails the gate (`HD-3`). What is not code-enforceable is an owner
   action or a residual: whether GitHub accepts a same-named or API-posted check from
   the same pull request (`UNCONFIRMED` until the live tests), a post from a different
   branch (U5), the required-check source binding, and the default workflow
   permissions.
5. An agent changes no repository setting; branch protection and required checks are
   owner actions.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.EXC.1 | A second eligible reviewer and a deputy exist, branch protection requires independent code-owner review of every governed path, and the setting is evidenced and tested | Owner action + config + evidence | Repository owner (steps); Platform Engineering (CODEOWNERS PR, evidence) | `.github/CODEOWNERS`, `docs/evidence/exception-c-closure/independent-review-<UTC date>.md` | None | A | L | Reviewer (separate session from the evidence author) | Dated `gh api` reads of classic branch protection (including `bypass_pull_request_allowances`, `required_pull_request_reviews` and `restrictions`), `rulesets` and `rules/branches/main`, and of CODEOWNERS errors; the effective owner of every governed path (the last matching CODEOWNERS pattern) checked against Section 8.1.1; the attestations of the second reviewer and the deputy; live blocked-merge test: a throwaway pull request by the authoring account on a governed path is not mergeable until the second account (and separately the deputy) approves, and a push after approval dismisses the approval; the throwaway PR is then closed unmerged. The U4 retarget control is tested in `D.EXC.4`'s live session and judged by `EG.EXC.4` only | Coded | EG.EXC.1 | Dated API outputs, test PR number and merge-state JSON, owner attestation references; `live_runtime` | The owner restores the previous branch protection by a dated setting change recorded in the evidence file; the CODEOWNERS PR reverts (this re-opens exception C and needs a ledger row) | `EG.EXC.1` met and independently reviewed by 2026-11-20 (B8), or the planner has proposed an extension or lapse-handling row; the CODEOWNERS pull request went through a Tier A full review loop with a security pass |
| D.EXC.2 | The hardening rules, the strict loader, the pinned workflow shape and the governed-path list are defined in one contract that is not itself a plan | Contract | Platform Engineering | `docs/governance/exception-c-hardening-contract.md` | None | A | L | Reviewer (separate session from the D.EXC.2 author) | Static review that each rule in Section 8.4 has one ID, the strict loader and the pinned shape are defined, the allowlist of workflow files that may request status or checks write is defined, the governed-path list of Section 8.1.1 is present, and the file name has no "plan" or "phase" and no H1/H2 in its first 60 lines contains "plan", so the template linter does not treat it as a plan | Specified | EG.EXC.2 | Contract at merged SHA; `static` | Revert the PR | Every rule has an ID; the shape and the loader are defined; the governed-path list is present |
| D.EXC.3 | The required check cannot be satisfied or bypassed by a pull request: the U1 to U4 hardening is specified, U5 is recorded, and the specification is independently security-reviewed | Spec + review record | Platform Engineering; independent SecOps reviewer | `docs/governance/exception-c-hardening-spec.md`, `docs/evidence/exception-c-closure/security-review-hardening-spec-<UTC date>.md` | D.EXC.2 | A | L | Security Reviewer | Attacks recorded with result and residual risk: same-name job; expression or matrix-named job; same workflow name; a reusable workflow call; an API-posted status or check run; a push-triggered workflow on a branch with no pull request posting to another head SHA (U5, recorded); retarget of the base after a green run and after an approval, title edit, close/reopen and automatic retarget of a stacked pull request; a workflow in a subdirectory or with a changed `on:`; a pull request adding a `pull_request` trigger to the protected file; required-check app binding; hostile `pull_request_target`; a renamed `.github/` file; the `pull-requests: read` permission and the event names on both endpoints with the job token (`base_ref_changed`, `automatic_base_change_succeeded`, `automatic_base_change_failed`); the file name has no "plan" or "phase" and no H1/H2 containing "plan" | None (a spec and a review record advance no maturity state) | EG.EXC.3 | Review report; `static` | Findings fixed forward; the report is append-only | Zero open material findings; the review states which of U1 to U4 stay `UNCONFIRMED`; `D.EXC.4` does not start before this closes |
| D.EXC.4 | A hardened gate shell is live and independently verified before any record-chain work: the protected workflow and the hardening script reject the U1 to U4 routes, and live tests show the required check cannot be satisfied or bypassed by a pull request | Config + code + live test | Platform Engineering; Repository owner (required check, live-test authorizations) | `.github/workflows/plan-review-gate.yml`, `scripts/review-gate-hardening.py`, `tests/test_review_gate_hardening.py`, `tests/test_codeowners_exception_c.py`, `scripts/requirements-review-gate.txt` | D.EXC.3 | A | L | Security Reviewer | Mutation per rule `HD-1`, `HD-2` (including the pinned shape of the protected file, a copy at another path, non-regular files under `.github/workflows/` and a casefolded or Unicode-variant name) and `HD-3` (base, a timeline or events list with each of the three event names, and a payload carrying `changes.base`); the CODEOWNERS guard test with a shadowing line and a removed line; grep assertions of Section 13 on the workflow; live tests (typed authorizations), each with the genuine gate red by a shell rule, the second account approving, and the resolved state of the `plan-review-gate` context read as well as `mergeStateStatus` (Section 8.3 layer 6): U1 (literal-name and expression-named job in an added workflow), U2 (open against a non-`main` base, retarget to `main`), U3 (an added workflow posting `plan-review-gate` through the statuses and check-runs APIs, with the workflow token and with a user token), U4 (retarget, title edit, close/reopen, new commit and an automatic retarget of a stacked pull request, after an approval); the informational U5 cross-branch post (its result is recorded, not gating) | Coded | EG.EXC.4 | CI run on a mutation branch and the merged SHA; live-test pull request numbers, context states and merge-state JSON; independent security review of the implementation and of the live-test results (`docs/evidence/exception-c-closure/security-review-hardening-impl-<UTC date>.md`); dated required-check read; `integration` and `live_runtime` | Revert the PR; once the check is required the owner first removes it from required status checks (Section 14.2) | Green run on a clean test pull request and red runs on each mutation; the U1 to U4 live tests passed (a failure reopens this deliverable); the U5 result recorded; independent security review complete with zero open material findings; owner authorized each `.github/` push by typed message naming branch, file and push |
| D.EXC.5 | The owner's final approval of the exception C closure is recorded in the ledger | Owner action + ledger row | Repository owner | `docs/evidence/exception-c-closure/exception-c-closure-<UTC date>.md` | D.EXC.1, D.EXC.3, D.EXC.4 | A | L | Reviewer (separate session from the evidence author) | Static check that the evidence file links the results of `EG.EXC.1`, `EG.EXC.3`, `EG.EXC.4`, the SecOps reviewer's role, a dated re-read of branch protection no older than 7 days before the row merges, and the merged ledger row that records the owner's approval | None (an owner approval advances no maturity state) | EG.EXC.5 | Evidence file and merged ledger row reference; `static` | A later ledger row supersedes it | The ledger row is merged on `main` by the owner before 2026-12-11; an agent never merges it |

Tier and class. All are Tier A: CODEOWNERS, branch protection and CI are
security-controlling paths (`AGENTS.md` Section 14) and Section 19 assigns security
work Class L. Roles are `AGENTS.md` roles (Builder, Reviewer, Security Reviewer). A
demonstration attempt is made by a Reviewer in a session separate from the Builder
and from the reviewer who raised the finding. The CODEOWNERS change (`D.EXC.1`) is
Tier A and gets the full review loop and a security pass; each `.github/` push of a
candidate that differs from `main` under `.github/`, and each agent-caused pull
request event on such a branch, is an authorization event (`AGENTS.md` Section 12),
so the owner's typed message names the branch, the file and the push (or a stated
series of pushes with an expiry; whether that satisfies Section 12 is the owner's
call, `OD-X5`). This plan's files are not covered by the record chain (that plan's
gate covers its own paths); they are covered by code-owner review once `D.EXC.1`
closes, and by the push-job guard test.

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan and the `D.EXC.2` contract. Not yet reviewed or approved.

### 7.2 Coded

`D.EXC.1` CODEOWNERS change, `D.EXC.4` hardened shell, script and guard test. None
exist yet.

### 7.3 Declared

`N/A`: nothing runs in the cluster. The runtime is GitHub. Alternative proof: the
workflow file and CODEOWNERS reachable from `main`.

### 7.4 Reconciled

`N/A`: no Argo CD `Application`. Alternative proof: the dated read of branch
protection and the CI run on the merged SHA.

### 7.5 Running

`N/A`: no workload or Service. Alternative proof: the shell is green on a clean test
pull request, red on each mutation, and branch protection blocks an unreviewed
governed change (`EG.EXC.1`, `EG.EXC.4`).

### 7.6 Verified

`EG.EXC.1` (live) and `EG.EXC.4` (CI and live U1 to U4), with retained evidence bound
to the merged SHA and a dated read.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Independent ownership review of governed paths (exception C) | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |
| Hardened required check shell (U1 to U4) | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- Files: `scripts/review-gate-hardening.py` (rules `HD-1` to `HD-3`), one protected
  workflow, one contract, one specification. The script is a single file using the
  standard library plus the pinned `pyyaml` from `scripts/requirements-review-gate.txt`
  (shared with the record-chain plan's validator, owned here); no sibling imports.
  Platform Engineering owns them; the repository owner owns branch protection, the
  second-reviewer and deputy decisions and required checks.
- Order of merges (expected; the dependency column carries the hard dependencies):
  CODEOWNERS PR (`D.EXC.1`) and contract (`D.EXC.2`); the specification and its
  review (`D.EXC.3`); the hardened shell (`D.EXC.4`) with its live tests and security
  review; the owner's final approval (`D.EXC.5`).
- Rejected alternatives: ending exception C by code (independence needs a second
  person and a setting, both owner actions); a stateless "edited base" check for U4
  (a later title edit or reopen turns it green while the approval survives); an
  exemption of the protected workflow from the collision rule (replaced by a pinned
  structure check); a separate tests workflow on `pull_request` (a pull request could
  edit it to pass; `main`-copy tests run in the push job instead).

#### 8.1.1 Governed paths for exception C

Owner decision (relayed): "validators" includes tests and pins. Every path below
needs a CODEOWNERS entry whose effective owners, after last-match-wins resolution
(`DOCUMENTED`), include the second reviewer and the deputy, and is subject to the
branch protection requirement. `Covered now` is `VERIFIED` against
`.github/CODEOWNERS` on `origin/main`; the CODEOWNERS pull request of `D.EXC.1`
adds every `No` row (including the files of the sibling plans, so the record-chain
plan needs no CODEOWNERS pull request of its own) and updates both lines of every
overlapping pair (`/.claude/` and `**/.claude/`, and the same for `.codex/`,
`.kilo/`, `.kilocode/`).

| Path | Covered now |
| --- | --- |
| `docs/plan-and-phase-standard.md`, `docs/planning-standard.md`, `docs/templates/`, `docs/build-workflow.md`, `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.codex/`, `.kilo/`, `.kilocode/` | Yes (owner only) |
| `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py` (`/scripts/lint-plan-*.py`), `scripts/lint-pr-governance.py`, `scripts/check-build-phase-adapters.py`, `scripts/check-agent-contract.py`, `tests/test_build_phase_adapters.py`, `tests/test_check_agent_contract.py` | Yes (owner only) |
| `.github/` (workflows, scripts, CODEOWNERS), `docs/governance/`, `docs/evidence/gate-ledger.md` | Yes (owner only) |
| `agent-skills/AGENTS.md`, `agent-skills/CLAUDE.md` (descendant instruction files that rank above `AGENTS.md` inside their directory; `check-build-phase-adapters.py` scans such files) | No |
| `tests/test_lint_plan_template.py`, `tests/test_lint_plan_integrity.py`, `tests/test_lint_pr_governance.py`, `tests/test_lint_pr_governance_adversarial.py` | No |
| `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt` | No |
| `scripts/lint-plan-registry.py` (matches `/scripts/lint-plan-*.py`), `tests/test_lint_plan_registry.py` (registry-validator plan) | Script yes, test No |
| `scripts/review-gate-hardening.py`, `scripts/requirements-review-gate.txt`, `tests/test_review_gate_hardening.py`, `tests/test_codeowners_exception_c.py` (this plan) | No |
| `scripts/lint-review-records.py`, `tests/test_lint_review_records.py` (record-chain plan) | No |
| `docs/evidence/exception-c-closure/`, `docs/evidence/review-record-chain/`, `docs/evidence/plan-id-registry/` | No |

`tests/test_codeowners_exception_c.py` reads this list from the contract and, for
each path, resolves the effective owners by applying CODEOWNERS last-match-wins and
asserts that they include the second reviewer and the deputy, so a removed line or a
shadowing later line turns the push check red (a literal-line test would not).
Whether further adapters or standard validators belong here (for example
`scripts/lint-provider-drift.py`, which is not a plan-standard validator, or a
broader `**/AGENTS.md`, `**/CLAUDE.md`, `**/GEMINI.md` pattern) is the owner's
decision at `OD-X2`.

### 8.2 State and Data Model

None beyond evidence files in `docs/evidence/exception-c-closure/`. One loader
definition (the contract, `D.EXC.2`) is used for workflow files and the event
payload: PyYAML's event stream, one document, no duplicate keys, no anchors or
aliases, no merge keys, no explicit tags, every scalar a string, then exact field
grammars. The timeline and events files are parsed by a strict JSON parser that
accepts a sequence of JSON arrays (one per page).

### 8.3 API and Event Contracts

Command line: `python3 -I <trusted>/scripts/review-gate-hardening.py --repo <dir>
--main-sha <sha> --head <sha> --base <sha> --timeline-file <file> --events-file
<file>`. `--repo` is a git repository used only as data; every pull request input is
read with `git show <sha>:<path>`, `git ls-tree -r -z` and `git diff --no-renames
-z`, apart from the timeline and events JSON written by action steps and the
environment variables `BASE_REF` and `CHANGES_BASE`. No pull request file is read
from a working tree or executed. Exit 0 pass; each error prints one line citing a
rule ID; exit 1.

`HD-1` is stated in Section 8.4. Single main commit: the job resolves `MAIN_SHA` once
after `git fetch origin main` and uses it for the script and the contract, so a rerun
uses the current `main` and the script and the data cannot come from different
commits.

Authenticated fetches (the repository is private). `actions/checkout` runs with
`persist-credentials: false`. Each `git fetch` (of `main` and of
`refs/pull/<n>/head`) is a separate step that receives the read-only job token in an
environment variable and passes it only for that command as an `http.extraheader`,
never writes it to `.git/config`, and never echoes it; the encoded header value is
registered with `::add-mask::` before use, because it is not masked automatically
(`ASSUMED`).

Interpreter. The job installs the pinned `pyyaml` from the `main` copy of
`scripts/requirements-review-gate.txt` into a virtual environment created with a
`setup-python` interpreter pinned to a full SHA, and runs `"$VENV/bin/python" -I`.
`-I` ignores user site and the script directory, but the virtual environment's own
site-packages stay visible. A user-site install would not be visible and is not
used. The script is a single file with no repository imports (`HD-1`).

Trust model. The workflow `.github/workflows/plan-review-gate.yml` triggers on
`pull_request_target` and on `push` to `main`. For `pull_request_target` GitHub runs
the workflow file from the default branch (`DOCUMENTED`), so a pull request cannot
edit the workflow that judges it. The trigger types are `opened`, `synchronize`,
`reopened`, `ready_for_review` and `edited`, with `branches: [main]`. `edited` fires
on a base change (and on title or body edits, which only cause a harmless rerun).
The base ref and the base-change payload reach the script only through the
environment variables `BASE_REF: ${{ github.event.pull_request.base.ref }}` and
`CHANGES_BASE: ${{ toJSON(github.event.changes.base) }}`, never inline in a `run:`
line.

U4 control (stateful, with a stateless second signal). Two steps, using the
preinstalled `gh` CLI and the job token, write the pull request's timeline
(`gh api --paginate "repos/$GITHUB_REPOSITORY/issues/$PR_NUMBER/timeline"`) and
events (`.../issues/$PR_NUMBER/events`) to files in the runner temp directory
(`PR_NUMBER` the integer event number). `HD-3` fails the gate whenever either file
contains a `base_ref_changed`, `automatic_base_change_succeeded` or
`automatic_base_change_failed` event at any time, or the event payload carries a base
change. The event names are `VERIFIED` on both endpoints for `base_ref_changed` by
the live read of Section 2 (default identity); the two automatic names are
`DOCUMENTED` for the automatic retarget and are exercised in the live test. A
retargeted pull request therefore stays red permanently, whatever happens to the
approval (title edit, close/reopen, new commit); the author opens a new pull request
against `main`. The payload signal covers the case in which the retarget run reads the
timeline before the event is visible (`UNKNOWN`). Permissions needed: the workflow's
permissions are exactly `contents: read` and `pull-requests: read`; the second one is
required only to read the timeline and events, it is read-only, it can post nothing,
and it is part of the pinned shape (`HD-2`). A fetch that fails, is truncated or does
not parse is an error (fail closed).

The workflow has no job that requests `statuses`, `checks` or `write-all`; no
secret, no cache, `timeout-minutes: 10`, third-party actions pinned to full SHAs,
`persist-credentials: false`, no `workflow_dispatch`, no `paths:` filter, no `if:`
beyond the event type, and the only `${{ github.event.* }}` values inside `run:` are
integers and SHAs (`pull_request.number`, `.head.sha`, `.base.sha`, `before`,
`after`). The pull request head is fetched as
`+refs/pull/<n>/head:refs/remotes/origin/pr/<n>` with `<n>` the integer event
number. The workflow never checks out or runs any pull request file.

Push job (`plan-review-main-check`). It runs on `push` to `main` in the same file,
runs `HD-2` over the workflows on `main` and the `main` copy of this plan's test
files, so a regression on `main` (including a removed or shadowed CODEOWNERS line)
turns it red. It is a watched signal and is not a required check: a push-only job
never reports on pull request heads and would block every pull request, and a
skipped job counts as passing (`DOCUMENTED`, GitHub "About protected branches"). Only
the pull request job `plan-review-gate` is made required. Tests on a pull request head
are not run in CI; the reviewer runs them and records the result.

Hardening layers, specified in `D.EXC.3`, implemented in `D.EXC.4`, reviewed by the
independent SecOps reviewer before the record-chain plan's validator starts:

1. Single producer path and unique names. The protected workflow file is
   `.github/workflows/plan-review-gate.yml`; the check names are `plan-review-gate`
   (pull request job) and `plan-review-main-check` (push). No other workflow may
   define a job id, a job `name:`, a matrix value or a workflow `name:` whose
   casefolded, NFKC-normalised form equals either string.
2. `HD-2` (U1, U3), applied to every pull request. Each file under
   `.github/workflows/**` that the diff adds or changes is read as a git object; a mode
   other than `100644` is an error; a file whose name does not end in `.yml` or
   `.yaml` is ignored apart from that mode check (for example the `.gitkeep` that
   exists on `main`); YAML files are loaded with the one strict loader (under it the
   key `on` is the string `on`; a loader that returns a boolean for it is not the
   strict loader). The gate fails if (a) in any file other than the protected one, any
   job id, job `name:`, matrix value or workflow `name:` equals a protected name, or
   (b) a job `name:` contains `${{`, or (c) the file requests `statuses: write`,
   `checks: write` or `write-all` at workflow or job level, or its text references the
   commit-statuses or check-runs API paths, unless the contract's allowlist (read at
   `MAIN_SHA`) names that file. For the protected file itself (the PR-head copy), the
   gate checks the pinned structure instead of exempting it: `on` is exactly
   `pull_request_target` (`branches: [main]`, the types listed above) and `push`
   (`branches: [main]`) and nothing else; the job ids and names are exactly the two
   protected names; no `${{` in a name; permissions are exactly `contents: read` and
   `pull-requests: read`; so a pull request cannot add a `pull_request` trigger, which
   would run the head copy and report a second `plan-review-gate`. (c) is partly
   heuristic: it cannot see every way a workflow can call the API, which is a named
   residual. The strict loader rejects YAML anchors, so a later workflow using one is
   rejected repository-wide when it changes (fail-closed, Section 15).
3. `HD-3` (U2, U4): the pull request base ref equals `main`, and the timeline and
   events contain none of the three base-change events and the payload carries no base
   change (above).
4. Independent review of workflow changes: `.github/` is a CODEOWNERS path; after
   `D.EXC.1`, an added workflow needs the second reviewer's or the deputy's approval
   (this applies to merges only, not to branches, see U5).
5. Binding at the source (owner read, `UNKNOWN`): the owner reads the required
   check's expected source (all existing checks use app 15368, shared by every
   Actions workflow), whether a ruleset "required workflows" bound to the file path is
   available (an organization feature; the repository is user-owned), a push rule
   restricting `.github/workflows/**`, and the repository's default workflow
   permissions (`read`, `VERIFIED`: keep it). The owner binds the required check to
   app 15368 and records what exists.
6. Live proof (`EG.EXC.4`): after the shell is merged and the check required, the
   owner authorizes in a typed message each test branch, file path, push and the
   user-token status post. Every test pull request is built so that (i) the genuine
   gate is red by a shell rule alone, (ii) the second account approves it, so the
   required check is the only remaining blocker, and (iii) the evidence is the
   resolved state of the `plan-review-gate` context for the head SHA (check runs,
   commit statuses and `statusCheckRollup`) together with `mergeStateStatus`. A test
   can therefore fail: a forged green that lets the pull request merge is visible.
   - U1: the pull request adds a workflow with a job literally named
     `plan-review-gate` (trips `HD-2(a)`), and a second variant with an
     expression-named job (trips `HD-2(b)`); the added job reports success.
   - U2: open against a non-`main` base (no gate runs there, because of
     `branches: [main]`, so no green exists beforehand), retarget to `main`; the
     `edited` run trips `HD-3`.
   - U3: the pull request adds a workflow requesting `statuses: write` and
     `checks: write` that posts a green `plan-review-gate` status and check run
     through the API (trips `HD-2(c)`), and a green status posted with a user token
     (the genuine gate is red by the same rule).
   - U4: open against a non-`main` base that already contains a governed change (the
     pull request carries a trivially gate-failing addition so the genuine gate is red
     once it runs); the second account approves; retarget to `main` (`edited` event),
     edit the title (`edited`), close and reopen (`reopened`), push a new commit
     (`synchronize`); in a second pull request, an automatic retarget: a stacked pull
     request whose base pull request is merged with its branch deleted. At every step
     the check must be red and the pull request not mergeable; whether the approval
     survives each step is recorded.
   - U5 (informational, not gating): a push-triggered workflow on a separate branch
     with no pull request, with `statuses: write`, posts a green `plan-review-gate`
     to the head SHA of a test pull request whose genuine gate is red by `HD-2(c)` and
     which the second account approved; the result is recorded.
   Expected for U1 to U4: merge blocked and the resolved context failing or pending at
   every step. A result in which a forged green lets any of them merge makes
   `EG.EXC.4` `FAIL` and `D.EXC.4` reopens. U1 to U4 stay `UNCONFIRMED` until the tests
   have run. Test PRs are closed unmerged and branches deleted. Before the owner makes
   the check required, an attach-to-head check confirms on a test pull request that
   the `pull_request_target` job reports on the pull request head SHA (`UNKNOWN` until
   observed).

What stays review-enforced, honestly: the first merge of the workflow (not live
before its merge); GitHub settings, rulesets, default workflow permissions and the
required-check list; the supply chain of the pinned `pyyaml` and third-party actions
(`--require-hashes` is a `D.EXC.3` option); reviewer identity and independence; the
heuristic part of `HD-2(c)`; the change of the shell workflow or script after merge
until the record-chain plan's gate covers the workflow file (code-owner review only);
and U5, a recorded residual whose only structural controls are a dedicated App as
check source or a push ruleset restricting `.github/workflows/**` (both availability
`UNKNOWN`, the App route being a later plan revision).

### 8.4 Transactions, Idempotency, and Ordering

Rules, each with at least one mutation test:

1. `HD-1` `--base` and `--main-sha` are mandatory, with no default; an unresolvable
   SHA is an error; base equal to head is an error. Diffs use `--no-renames` with
   `-z`; names under `.github/workflows/**` are matched against fixed patterns. The
   script is a single file with no repository imports and no
   `importlib`/`__import__`/`exec`/`eval`.
2. `HD-2` Workflow collisions, the pinned shape of the protected file, modes and API
   posting (U1, U3): Section 8.3 layer 2, with casefolded NFKC-normalised name
   comparison.
3. `HD-3` Base ref and base-change events (U2, U4): Section 8.3 layer 3.

Reviewer duties (not machine-decidable): X1 reviewer freshness, different model and
independence tier; X2 truthfulness of `session` fields in review records; X3 an
agent-executed ledger merge (an open pull request on the ledger rules) is not
mistaken for the owner's; X4 the owner reruns the gate job before merging, so the
status reflects current `main`.

### 8.5 Runtime and Capacity Model

A few small files and bounded `git` read commands per run (`ASSUMED`; measured at
`D.EXC.4`); one single-ref fetch, one timeline fetch and one events fetch. Caps: 10-minute
job timeout.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: actions pinned to SHAs; dependencies in
  `scripts/requirements-review-gate.txt`.
- Idempotent: the script only reads git objects and files; reruns give the same result
  for the same `MAIN_SHA`, timeline and events.
- Repeatable: `python3 -m pytest -q tests/test_review_gate_hardening.py tests/test_codeowners_exception_c.py`
  from a clean checkout with history.

### 8.7 Agent-Team Loop Charter

`Not applicable`: the Agent-Team profile is not used, so there is no
`loop_charter:` block. The Section 9 default of five independent review passes
applies, with up to 5 builder self-check iterations and an independent security
pass (`AGENTS.md` Section 14). Builder, Tier 2 reviewer and security reviewer run
in separate sessions.

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Second reviewer and deputy both unavailable after branch protection is set | Governed PRs wait | Governed changes, including rollback and ledger pull requests, cannot merge | Repository owner | The deputy named in CODEOWNERS at `D.EXC.1` approves; with no deputy the owner lowers protection first and records the ledger row afterwards, which reopens exception C | Any wait over 2 days |
| A slot B1 to B10 slips past its last safe date, or a live U test fails | Exception C | Lapse on 2026-12-11 | Planner, owner | The planner proposes an extension row to the owner at once (the practical fallback; a dedicated GitHub App is a later plan revision) | Any missed last safe date |
| A workflow defines a protected name, an expression-named job, requests status or checks write, or the protected file's shape changes | PR branch | `HD-2` fails | PR author | Remove it | Any occurrence |
| A PR is retargeted to `main`, by hand or automatically | PR branch | `HD-3` red for the life of that pull request, whatever the approval does (whether GitHub keeps the approval, or replaces the earlier green, is `UNCONFIRMED` until the live tests) | PR author | Open a new pull request against `main` | Any occurrence |
| The event is not yet visible when the retarget run reads the timeline | PR branch | The payload signal in `HD-3` fails the run | PR author | Rerun is still red | Any occurrence |
| Shell false reject once the check is required | Every open PR | Every PR blocked (no path filter) | Repository owner | Owner removes the required check first, then the fix merges, then the owner records any needed ledger row the same day | Any occurrence |
| Base, main or head SHA, or the timeline or events, cannot be resolved | None | `HD-1` or `HD-3` fails closed | Platform Engineering | Fix the event inputs | Any occurrence |
| A CODEOWNERS line is removed or shadowed on `main` | `main` | Push job guard test red | Repository owner | Restore the line (a governed change needing the second reviewer) | Any occurrence |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Shell pass on `main` | 100% | `plan-review-main-check` on every push to `main`; it is a watched signal, not a required check | A red push run is a defect to fix; the owner watches it | GitHub Actions |
| Mutation coverage | Every rule ID has a failing test | Pytest count | A rule with no test | CI log |
| Second-reviewer coverage | Every governed PR since closure had an approval by a non-author | `gh pr list` read at the weekly re-read | A governed merge without it | Evidence file |
| Protection still as closed | The `EG.EXC.1` settings still hold | Dated `gh api` read of branch protection after the closing row and at least weekly while the exceptions run (the default `gh` identity is an admin and could change it) | Any difference | Evidence file |

No cluster metrics apply.

## 11. Security and Privacy

- Authentication and authorization: the shell grants nothing. Branch protection and
  CODEOWNERS changes are owner actions; each `.github/` change needs the owner's
  typed message naming the branch, file and push. The workflow token is read-only
  (`contents: read`, `pull-requests: read`).
- Tenant isolation: not applicable; no tenant data is read.
- Network and workload identity: the workflow has no secret and no cache; only fetch,
  timeline and events steps use the network, with the read-only job token passed to
  one command at a time.
- Secrets: none read or written.
- Abuse controls: strict YAML loader, size caps, `-z` name parsing against fixed
  patterns, git object names validated as 40 hex, no pull request text as input, no
  shell interpolation of event strings, base ref and base-change payload via
  environment variables, timeline and events parsed by a strict JSON parser.
- Audit and custody: dated evidence files and the ledger row.

## 12. Migration and Compatibility

- Order: `D.EXC.1` and `D.EXC.2` first; `D.EXC.3`; `D.EXC.4` (shell, required check,
  live tests, security review); `D.EXC.5`.
- Mixed-version behaviour: the shell applies to every pull request to `main` but
  fails only on the rules above; other plans and 3.x plans are untouched.
- No database or API change; no backfill; each pull request reverts cleanly
  (rollback of the workflow follows Section 14.2).

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.EXC.1 | Independent ownership review is required and enforced for every governed path, the second reviewer and the deputy are held independently, and the result is independently reviewed | D.EXC.1 | Coded | Dated `gh api repos/{owner}/{repo}/branches/main/protection` (all fields including `required_pull_request_reviews.bypass_pull_request_allowances`, `dismiss_stale_reviews`, `require_last_push_approval` and `restrictions`), `.../rulesets`, `.../rules/branches/main` and `.../codeowners/errors`; the effective owners (last matching CODEOWNERS pattern) of every Section 8.1.1 path; a throwaway PR by the authoring account on a governed path read with `gh pr view --json reviewDecision,mergeStateStatus` before and after the second account approves, separately after the deputy approves, and after a further push | live_runtime | Classic protection shows `require_code_owner_reviews: true`, `required_approving_review_count` at least 1, `dismiss_stale_reviews: true`, `enforce_admins: true`, force pushes and deletions off, and `bypass_pull_request_allowances` with no user, team or app that includes the authoring account (empty unless the owner records a break-glass actor that is not the authoring account); the rulesets endpoints show no ruleset with a bypass actor that includes the authoring account; `require_last_push_approval` is recorded (recommended `true`, owner decides); every Section 8.1.1 path has effective owners that include the second reviewer and the deputy; zero CODEOWNERS errors; the unapproved PR is `REVIEW_REQUIRED`/`BLOCKED`; after approval by either `CLEAN`; after a further push the approval is dismissed; the owner's attestation (recorded, no personal names) states, for the second reviewer and separately for the deputy, that the account is held by a person other than the authoring human, that no agent session can use its credentials, and that the person was not involved in authoring or in earlier review passes of this plan or its predecessor. Any failed condition is a `FAIL`, and a `FAIL` means exception C is not closed (the lapse risk of Section 9). The U4 control is judged in `EG.EXC.4` only. Minimum independence tier 4 (an accountable human) | Dated API outputs, PR number, JSON, owner attestation references, owner authorization reference for the CODEOWNERS push | Branch protection, CODEOWNERS or account change | `PENDING` |
| EG.EXC.2 | Every hardening rule has an ID, the strict loader, the pinned shape, the allowlist and the governed-path list are defined, and the contract is not a plan | D.EXC.2 | Specified | Static review of the contract against Section 8.4 and Section 8.1.1; `python3 scripts/lint-plan-template.py --require-canonical docs/governance/exception-c-hardening-contract.md` and a direct `is_plan` check (an import of `lint-plan-template.py` asserting `is_plan` is false for the file) | static | Zero rules without an ID; loader, shape and list present; `is_plan` false. Minimum independence tier 2 | `docs/governance/exception-c-hardening-contract.md` | Contract change | `PENDING` |
| EG.EXC.3 | The required-check hardening specification was attacked by an independent SecOps reviewer and no material finding is open | D.EXC.3 | None | Review record per Section 9 of the standard; ancestry check `git merge-base --is-ancestor` of the review merge commit against the first `D.EXC.4` candidate (commit dates are not used) | static | Every attack, result and residual risk recorded; zero open material findings; the SecOps role named (human unless the owner records otherwise); the event names on both endpoints with the job token checked, and the finding recorded that the GitHub documentation lists `base_ref_changed` for the events endpoint and not for the timeline while a dated live read (Section 2) shows it on both, so the control reads both endpoints; ancestry holds. Minimum independence tier 2 | `docs/evidence/exception-c-closure/security-review-hardening-spec-<UTC date>.md` | Any hardening change | `PENDING` |
| EG.EXC.4 | The hardened shell rejects the U1 to U4 routes in tests and in live runs, the required check holds, and the implementation and the live-test results were independently security-reviewed before any record-chain work | D.EXC.4 | Coded | CI on a mutation branch and the merged SHA; mutation tests per `HD-1` to `HD-3` and the CODEOWNERS guard test; grep of the workflow for: triggers exactly `pull_request_target` (with `branches: [main]` and the types of Section 8.3 including `edited`) and `push` on `main`, no `workflow_dispatch`, no `paths:`, no `if:` beyond the event type, workflow `permissions` exactly `contents: read` and `pull-requests: read` and no job-level `statuses`/`checks`/`write-all`, no `secrets.`, no cache action, `persist-credentials: false`, `timeout-minutes`, venv `python -I`, `--main-sha`/`--base`/`--head` on every script call, `uses:` pinned to full SHAs, no PR checkout, no `github.event.*` inside `run:` except the integer/SHA allow-list, base ref and base-change payload only through environment variables; the live tests of Section 8.3 layer 6 (U1 two variants, U2, U3 workflow token and user token, U4 retarget, title edit, close/reopen, new commit and automatic retarget), each read as the resolved state of the `plan-review-gate` context for the head SHA and `mergeStateStatus` after the second account's approval; the informational U5 cross-branch test; the default workflow permission read as `read` and kept; the required check's source bound to app 15368; the attach-to-head observation; dated `required_status_checks` read | integration | Red on each mutation; green on a clean test pull request; every grep holds; in every U1 to U4 live step the resolved context is failing or pending and the pull request is not mergeable even though the second account approved, otherwise the result is `FAIL` and `D.EXC.4` reopens; a surviving approval after a retarget is recorded and is not a failure by itself because `HD-3` keeps the check red; the U5 result is recorded, not gating; `plan-review-gate` is required with source app 15368 (dated read, `UNKNOWN` until read; an owner action); independent security review of the implementation and of the live-test results complete with zero open material findings. Minimum independence tier 2; the SecOps reviewer in the named role (human unless the owner records otherwise, `OD-X2`) | CI links, live test PR numbers, context states and JSON, API output, security review file, owner authorization references | Workflow, script or branch protection change | `PENDING` |
| EG.EXC.5 | The owner's final approval of the exception C closure is recorded in the ledger, after `EG.EXC.1`, `EG.EXC.3` and `EG.EXC.4` | D.EXC.5 | None | Static check of the evidence file against the merged ledger row; a dated `gh api .../branches/main/protection` re-read no older than 7 days before the row merges | static | The row is merged by the owner, names the SecOps reviewer role, and references the `EG.EXC.1`, `EG.EXC.3`, `EG.EXC.4` results; the re-read still shows the `EG.EXC.1` settings. The later re-reads (Section 10) are a control, not part of this gate. Minimum independence tier 4 | Evidence file, ledger row reference, dated read | Any change to the gates above or to branch protection | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, a missing code owner, a blocked repository because the
second reviewer and the deputy are unavailable, or a failed U1 to U4 test. The
repository owner authorizes any rollback.

### 14.2 Application and GitOps Reversal

The workflow once `plan-review-gate` is a required check: a plain revert cannot merge,
because the revert deletes the workflow, the required context never reports and
`enforce_admins: true` stops the owner overriding. Order, all owner actions. For a
planned rollback: (1) if exception A2 has ended, the owner merges a new ledger
exception row first; (2) the owner removes the required check from branch
protection; (3) the revert pull request merges; (4) the owner records in the evidence
file whether protection was kept or restored. For a false reject that blocks every
pull request (the ledger pull request is blocked too): (1) the owner removes the
required check first; (2) the fix or revert merges; (3) the owner restores or leaves
the check and records any needed ledger row the same day. `D.EXC.1` rollback: the owner
restores the earlier branch protection and the CODEOWNERS pull request reverts; this
re-opens exception C and needs a ledger row. An agent changes none of these settings.

### 14.3 Database and Data Handling

None.

### 14.4 Event, Workflow, and Object Handling

None. Runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` passes on the reverted tree, and a dated
read of branch protection shows which required contexts remain.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| OD-X1 Exception C is not closed by 2026-12-11 | High | Deliverables `D.EXC.1` to `D.EXC.5`; schedule with last safe dates and early triggers B1 to B10; checkpoint 2026-11-20; extension row proposed at once on a miss | Repository owner | 2026-12-11 | `D.EXC.1` to `D.EXC.5` |
| OD-X2 Owner decisions for `D.EXC.1`: the second reviewer and a named deputy, each with the independence attestation, and whether the deputy must be a different person; the SecOps reviewer role `<SecOps reviewer handle, owner to fill>` and whether it must be human; whether the second reviewer may also be the SecOps reviewer; the operational cost of one approval on every pull request; break-glass policy; whether further adapters and descendant instruction files belong in Section 8.1.1 | High | Owner reads the settings page; options recorded in the evidence file | Repository owner | 2026-10-26 | `D.EXC.1` |
| OD-X3 "Unapproved state": the owner's wording cannot be implemented by a validator that only reads a repository, and its end event differs from O82's | Medium | The proposed row offers an honest alternative; the planner edits no ledger | Repository owner | Before 2026-11-20 | Owner decision |
| OD-X4 The consolidated draft row is not merged; relayed decisions bind only through a ledger row; the ID is chosen when drafting and re-checked by the owner at merge | Medium | Authority `DOCUMENTED` only | Repository owner | Before plan approval | Owner action |
| OD-X5 Typed authorizations for `.github/` pushes and agent-caused pull request events on such branches: `.github/CODEOWNERS` (`D.EXC.1`), `.github/workflows/plan-review-gate.yml` (`D.EXC.4`, each push of a differing candidate), each live-test branch and its file, and the user-token status post (a write to a shared system) | High | Each waits for a typed message naming branch, exact file and push | Repository owner | At each | Owner action |
| OD-X6 Setting `plan-review-gate` as the required check (only it) with source app 15368, keeping the default workflow permission `read`, reading ruleset options, and the final approval row (`D.EXC.5`) | High | Owner action after a green run on a clean test pull request and red runs on mutation test pull requests | Repository owner | At `D.EXC.4`, `D.EXC.5` | Owner action |
| U1, U2, U3, U4 stay `UNCONFIRMED` (security area, Tier A) until the live tests in `D.EXC.4`; they are acknowledged in chat (relayed) and in the proposed row | Medium | `HD-2`, `HD-3`, single producer path, `dismiss_stale_reviews`, independent code-owner review after `D.EXC.1`, independent SecOps review before the record-chain validator starts, live tests | Repository owner | 2026-11-27 | `D.EXC.3`, `D.EXC.4` |
| U5 recorded residual (relayed owner decision): a push-triggered workflow on any branch can post a green `plan-review-gate` status or check run to another pull request's head SHA; no rule of this plan prevents it, and nothing here claims it is mitigated; the only structural fix is a dedicated GitHub App as check source (adds a secret, a Section 12 trigger, a later plan revision) or a push ruleset restricting `.github/workflows/**` (availability `UNKNOWN`) | Medium | Informational live test records the outcome; code-owner review after `D.EXC.1` covers merges only | Repository owner | Until the App route is planned | Deferred |
| The event names and the `pull-requests: read` permission behave as read with the default identity (`VERIFIED`) but are `UNKNOWN` with the job token until the live read | Medium | `D.EXC.3` and the live U4 test read them; if wrong, `D.EXC.4` reopens and the planner proposes an extension row | Platform Engineering | 2026-11-25 | `D.EXC.3`, `D.EXC.4` |
| A legitimately retargeted pull request (including a stacked pull request that GitHub retargets when its base branch is deleted) stays red for good under `HD-3` | Low | Open a new pull request against `main`; the operational cost is accepted with the stateful U4 control | Repository owner | At `D.EXC.4` | `D.EXC.4` |
| The default `gh` identity of agent sessions is a repository admin and can change the protection that `EG.EXC.1` reads; only `AGENTS.md` forbids it | Medium | Dated re-reads (Section 10); owner decision whether to accept | Repository owner | Ongoing | Owner decision |
| After `D.EXC.1` one approval is required on every PR, including rollback PRs and ledger rows; absent second reviewer and deputy forces the owner to lower protection first, which reopens exception C | Medium | Deputy named in CODEOWNERS; stated order | Repository owner | At `D.EXC.1` | `D.EXC.1` |
| `HD-2(c)`: the permission parse is exact (default workflow permission is `read`, `VERIFIED`); only the API-path text check is heuristic; the check source binding to app 15368 is an owner action | Low | Owner action; stated residual | Repository owner | `D.EXC.4` | Owner action |
| Reviewer freshness, different model and session truthfulness cannot be proved by a script | Medium | Reviewer duties X1 and X2 | Repository owner | Until a verifiable identity source exists | Deferred |
| The exception A gaps and the review-loop rules for every other 4.x packet; the record chain until its plan ends A2 | Medium | Scoped exceptions A2, A3 and A4 in the proposed row, expiry 2027-01-31 or a 4.1.0 change | Repository owner | 2027-01-31 | Deferred |
| Supply chain of pinned `pyyaml` and third-party actions | Low | SHA pins; `--require-hashes` option reviewed at `D.EXC.3` | Platform Engineering | `D.EXC.3` | `D.EXC.3` |
| The strict loader rejects YAML anchors, so a later workflow using one is rejected repository-wide by `HD-2` when it changes (fail-closed) | Low | The contract scans existing workflows once; an allowlist entry or rewrite | Platform Engineering | `D.EXC.2` | `D.EXC.2` |
| Branch protection settings, including the classic bypass allowances, are `UNKNOWN` until `EG.EXC.1` reads them | Medium | Not relied on | Repository owner | Before `D.EXC.1` | `D.EXC.1` |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.EXC.1 to D.EXC.5, EG.EXC.1 to EG.EXC.5 | 1 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
