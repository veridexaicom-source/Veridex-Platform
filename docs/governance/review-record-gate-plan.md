# Review Record Gate and Independent Review Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-REVIEW-RECORD-GATE` |
| Plan revision | `4` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` from the merge of pull request #684, `VERIFIED`: standard Document control and gate-ledger rows O82 and O83 on `origin/main`) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-19 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files, CI and repository settings; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 9, 9.1, 9.2, 11, 13.1, 14, 18; gate-ledger rows O82 (scoped exceptions A and C), O83 and O84 (split of the closed packet, merged with pull request #687); the consolidated proposed row O86 drafted at `docs/evidence/review-record-gate-plan/proposed-ledger-row-o86-draft.md` (a proposal, not in the ledger; every owner decision below marked "relayed" binds only when a ledger row merges) |
| Parent plan/register | None. Sibling plan: `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`). No dependency in either direction (Section 2). |
| ID registry | `docs/governance/review-record-gate-plan-id-registry.yaml` (scope `RRG`) |
| Supersedes | Part of the closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS` (revisions 1 to 2.4, pull request #679, stopped at `BLOCKED_REVIEW_CAP` at pass 5, recorded in row O84; the old plan is marked `SUPERSEDED` by the sibling plan's branch). Reviews of the closed packet: `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md` to `plan-review-va1-pass5-2026-10-19.md`. Reviews of this plan: pass 1 `docs/evidence/review-record-gate-plan/plan-review-rrg-pass1-2026-10-19.md` (revision 1, commit `9c2593c3`), pass 2 `docs/evidence/review-record-gate-plan/plan-review-rrg-pass2-2026-10-19.md` (revision 2, commit `e75926a6`), pass 3 `docs/evidence/review-record-gate-plan/plan-review-rrg-pass3-2026-10-19.md` (revision 3, commit `ffa5f99c`). This revision 4 addresses pass 3. The review count is per plan; the next review is pass 4. |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, a branch protection change or a
merge.

# Phase RRG-1 — Independent review closure and the review-record gate

## 1. Objective

Two outcomes, in this order of priority.

**Primary, time-boxed (`D.RRG.1`, `D.RRG.2`, `D.RRG.3`, `D.RRG.7`, `D.RRG.8`):
close scoped exception C before 2026-12-11.** Exception C (row O82, item 4) says
Section 11 requires branch protection to require independent ownership review for
changes to the standard, its validators and the governance adapters, that today it
does not (required approving reviews 0, code-owner review off, one account), and
that if the gap is not closed by 2026-12-11 the exception lapses and the standard,
validators and adapters revert to an unapproved state. The owner states a lapse is
unacceptable (row O84). What closes it, and who does it:

- Code cannot supply independence. Two owner actions close the gap: (1) a second
  eligible reviewer, a person other than the authoring human, whose credentials no
  agent session can reach, listed as a code owner of every governed path
  (Section 8.1.1); and (2) branch protection on `main` requiring pull request
  review with code-owner review and at least one approval, stale-review dismissal,
  admin enforcement and no bypass actor. The plan's part is to define the steps,
  the evidence, the test and the dates, to prepare the CODEOWNERS change (itself a
  `.github/` edit needing the owner's typed authorization) and to record the
  result.
- Owner decision (relayed, `DOCUMENTED`): "its validators" includes test files,
  dependency pins and the validator's own test and requirements files. Section
  8.1.1 lists every governed path; CODEOWNERS coverage and branch protection apply
  to all of them.
- Owner decision (relayed, `DOCUMENTED`): the route is an independent security
  review of the gate mechanics and the CI hardening, then the owner's final
  approval. The reviewer is the designated primary SecOps escalation contact or an
  independent SecOps reviewer not involved in drafting or in earlier review passes
  of this plan. The role is `<SecOps reviewer handle, owner to fill>` and is
  recorded in a ledger row; this plan names no person.
- Owner decision (relayed, `DOCUMENTED`): O84's "before Plan B proceeds" means
  before `D.RRG.4` starts. Before it executes: the gate must be hardened
  (`D.RRG.7`), the live tests must pass, and the independent security review of the
  mechanics must be complete (`EG.RRG.3`, `EG.RRG.7`). Drafting, review and
  hardening pull requests before that are not blocked.
- Owner decision (relayed, `DOCUMENTED`): exception C is considered closed once
  `EG.RRG.1` (independent review enforced), `EG.RRG.3` (the specification security
  review) and `EG.RRG.7` (live tests and implementation review) have passed.
  `D.RRG.8` therefore depends on `D.RRG.1`, `D.RRG.3` and `D.RRG.7` only. The
  record-chain gate (`D.RRG.4`, `D.RRG.5`, `D.RRG.6`) is a separate, subsequent
  deliverable and does not block the closing row, so a delay in the record-chain
  mechanics cannot cause the automatic lapse of exception C on 2026-12-11.
- Owner decision (relayed, `DOCUMENTED`): a U4 failure (a retargeted pull request
  keeps the second reviewer's approval) is a failure of the exception C closure
  unless a compensating control is in place and tested (Section 8.3, `RG-14(b)`).

**Second, subsequent (`D.RRG.4`, `D.RRG.5`, `D.RRG.6`): a review-record gate for
this plan's own validators**, implementing the machine-checkable parts of Sections
9, 9.1, 9.2, 14 and 18 for that gated chain only (owner decision H4 of the closed
packet: no repository-wide record procedure without a deliberate 4.1.0 standard
change).

What this plan leaves unenforced (repeated in Section 15):

- Sections 9, 14 and 18 for every other 4.x packet (continuing exception A3).
- Session identity, reviewer model and independence cannot be proved by a script.
- Byte-level combination of separately reviewed pull requests on a non-strict
  branch (a watched, non-required signal only).
- Whether GitHub resolves duplicate, API-posted or cross-branch-posted checks
  safely (U1, U2, U3, U5 until the live tests); required checks and branch
  protection are owner actions.

Exception A. A2 (the rules of Sections 9, 14, 18 for the gated chain) ends only
when `EG.RRG.5` and `EG.RRG.7` have both passed: the gate is a required status
check (dated read) and the hardening tests and reviews for U1 to U5 are recorded.
It does not end at the merge of the workflow. A2 expires 2026-12-11 like exception
C but is not exception C: if `D.RRG.4` to `D.RRG.6` slip, the planner proposes an
A2 extension row (slots B11 to B14), and exception C is unaffected. Under O82 item
(2), at the expiry of A2 the owner either extends the exception or rolls back the
4.0.0 activation by a new row; an A2 slip is therefore not harmless, and the
extension is proposed in advance (schedule note). The proposed row O86 carries the
A2 wording. Owner decision on the exception A gap (relayed, `DOCUMENTED`): standard
Section 11 requires every deterministic rule of the standard to be enforced, while
O82 exception A covers Sections 6, 9, 11, 14 and 18 only; the owner confirms that the
gap is recorded as a properly scoped exception in the proposed row O86 (scope list,
reason, expiry 2027-01-31, affected Exit Gates none), not left as a note.

"Unapproved state" for exception C. Row O82 leaves the definition to a later row.
The proposed row O86 offers the owner's wording and an honest alternative; the
owner has not chosen. The wording cannot be implemented by a validator that only
reads a repository, and its end event differs from O82's ("until a valid
independent review is completed").

### Schedule (hard; dates are `ASSUMED` planner estimates except the ledger's)

Rules used: weekdays only (2026-10-19 is a Monday); every governed pull request
after branch protection is set waits up to 2 working days for the second reviewer
(`ASSUMED`); each push of a candidate that differs under `.github/` needs a typed
authorization; one trigger wording is used throughout: on a miss, the planner
proposes an extension or lapse-handling row to the owner at once (the same day).

| Slot | Date | Content | Step owner | Last safe date, and what happens if missed |
| --- | --- | --- | --- | --- |
| B0 | from Mon 2026-10-20 | Owner-side onboarding for `D.RRG.1` may start; no closure is claimed before this plan is `Specified` | Repository owner | n/a |
| B1 | by Mon 2026-10-26 | Owner decides the route, designates the second reviewer, the deputy and the SecOps reviewer role (`OD-B1`, `OD-B2`) | Repository owner | Wed 10-28; if missed, row proposed at once |
| B2 | by Fri 2026-10-30 | Plan review closed and owner approval | Reviewer, owner | Tue 11-03 |
| B3 | by Fri 2026-11-06 | CODEOWNERS pull request merged (typed authorization naming file and push; no second-reviewer wait yet); `D.RRG.2` contract merged; `D.RRG.3` specification drafted locally (no candidate branch for `D.RRG.7` is pushed before `EG.RRG.3`'s review merges) | Owner, builder | Tue 11-10; if missed, row proposed at once |
| B4 | by Tue 2026-11-10 | `D.RRG.3` specification security-reviewed by the SecOps reviewer role; review record merged | Security reviewer | Thu 11-12 |
| B5 | by Thu 2026-11-12 | Owner sets branch protection (dated read; `EG.RRG.1` live blocked-merge test); from here every PR waits for the second reviewer. The `D.RRG.7` candidate branch is first pushed after B4's merge | Repository owner | Fri 11-13 |
| B6 | by Tue 2026-11-17 | `D.RRG.7` implementation security review recorded (evidence PR plus up to 2 days over the weekend) | Builder, security reviewer | Tue 11-17; a material finding here makes B7 impossible before the checkpoint and the row is proposed at once |
| B7 | by Thu 2026-11-19 | `D.RRG.7` shell workflow merged (pull request opened 11-17, two-day wait, typed authorization naming `.github/workflows/plan-review-gate.yml`); the owner makes `plan-review-gate` required after a green and a red run on test pull requests, and after the attach-to-head check of Section 8.3 | Owner | Fri 11-20 |
| B8 | **Fri 2026-11-20 checkpoint** | On track means all of: `D.RRG.1` closed (`EG.RRG.1` apart from U4), `D.RRG.2` and `D.RRG.3` merged, `D.RRG.7` merged and the check required. If not, the row (extension, or lapse handling) is proposed at once | Planner | n/a |
| B9 | by Fri 2026-11-27 | Live U1 to U5 tests (typed authorizations naming test branches, files, pushes and the user-token status post); `EG.RRG.7` closed. A failed live test reopens `D.RRG.7`; the practical fallback is an extension row proposed at once (a dedicated GitHub App as check source adds a secret, is a Section 12 trigger and needs a plan revision and review, so it cannot land before 12-11) | Owner, security reviewer | Tue 12-01; if missed, row proposed at once |
| B10 | by Fri 2026-12-04 | `D.RRG.8`: evidence file and ledger row pull request opened by Tue 12-01 (up to 2 days second-reviewer wait, then the owner's merge) | Repository owner | Tue 12-08; the extension row is proposed no later than Wed 12-02 if `EG.RRG.1`, `EG.RRG.3` or `EG.RRG.7` is still open |
| B11 | Fri 2026-12-04 (target) | `D.RRG.4` validator merged (starts only after `EG.RRG.3` and `EG.RRG.7` closed; evidence pull request plus code pull request) | Builder | A2 extension row, not exception C |
| B12 | Wed 2026-12-09 (target) | `D.RRG.5` full gate merged | Owner, builder | A2 extension row |
| B13 | **Fri 2026-12-11** | Ledger expiry of exceptions A and C | n/a | n/a |
| B14 | after the closing row | `D.RRG.6` review recorded; finishes before 12-11 only if everything is on time | Reviewers | A2 extension row |

Honest assessment: exception C has seven days of slack after B10 (12-04 to 12-11),
but B6 and B7 have none; one material finding in the `D.RRG.7` implementation review
moves the shell past the checkpoint. B11 to B14 cannot be met with one material
finding in any loop and a two-day wait per governed pull request, so the planner
proposes at the 11-20 checkpoint that the owner pre-approve an A2 extension row (the
suggested date 2027-01-15 is the planner's, `ASSUMED`) so that nothing in the
record-chain mechanics can force an A2 lapse. After `D.RRG.1` the second reviewer
gates every pull request in the repository, rollback and ledger pull requests
included. No review loop is shortened to meet a date.

## 2. Preconditions and Dependencies

- Standard 4.0.0 `ACTIVE`; exceptions A, B, C live — `VERIFIED` (rows O82, O83 on
  `origin/main`). O79 is history and is not cited as governing. Row O84 is merged.
- The consolidated draft row O86 is not merged. The relayed owner decisions of this
  revision (test files and pins count as validators; the "before `D.RRG.4` starts"
  reading; the exception C route, SecOps role and closure definition; the
  acknowledgement of U1 to U4; the exception A gap as a scoped exception) are
  `DOCUMENTED` only (owner message relayed to the planner, 2026-10-19, `UNKNOWN`
  whether typed) until the ledger row merges.
- Branch protection on `main` — `VERIFIED` by the plan-A and plan-B pass 1
  reviewers (standing reads 2026-10-19T15:11:35Z and 15:12:09Z) and the pass 4
  reviewer of the closed packet: `strict: false`; 9 required contexts bound to app
  15368 (GitHub Actions), none for these plans; `require_code_owner_reviews: false`;
  `required_approving_review_count: 0`; `dismiss_stale_reviews: true`;
  `require_last_push_approval: false`; `enforce_admins: true`; no rulesets
  (`rulesets` and `rules/branches/main` both `[]`); the repository is user-owned and
  private; merge, squash and rebase allowed. Workflow default permissions are `read`
  and `can_approve_pull_request_reviews` is `false` (`VERIFIED`, pass 2 reviewer
  read). The default `gh` identity of agent sessions is a repository admin
  (`VERIFIED`). Current values are `UNKNOWN` until `EG.RRG.1` reads them.
- `.github/CODEOWNERS` lists the single account for many governed paths, is
  last-match-wins (`DOCUMENTED`) and has overlapping lines (`/.claude/` and later
  `**/.claude/`, the same for `.codex/`, `.kilo/`, `.kilocode/`; `VERIFIED`); it does
  not list the validators' test files, dependency pins or the new evidence
  directories (Section 8.1.1).
- With one account GitHub does not let an author approve their own pull request
  (`DOCUMENTED`), so required code-owner review needs a second account.
- Rulesets that require a workflow are an organization feature and the repository
  is user-owned, so source binding by ruleset is probably unavailable
  (`DOCUMENTED`, pass 1 reading; `UNKNOWN` until the owner reads the settings).
- Unconfirmed security findings U1, U2, U3, U4 and U5 (Section 8.3). U1 to U4 are
  acknowledged by the owner in chat (relayed) and in the draft row; U5 is not yet
  acknowledged and is listed as pending in the draft row. None is demonstrated,
  because testing needs a `.github/` push or a second account.
- Section 18: this plan's own pull request, a Tier A packet with U1 to U5 open, is
  not opened before the ledger row acknowledging them has merged. No such pull
  request is open now.
- Dependencies on the sibling plan: none. The deliverables `D.RRG.1` and `D.RRG.2`
  have no dependency at all.
- No dependency on any cluster component.

## 3. Scope

### 3.1 In Scope

- `D.RRG.1`, `D.RRG.3`, `D.RRG.7`, `D.RRG.8`: closing exception C (owner actions,
  CODEOWNERS change, hardening specification and implementation, live tests,
  evidence, final approval).
- A contract for the review record, the rules and the gated-path map (`D.RRG.2`).
- A review-record validator, with tests, wired into the same protected workflow
  (`D.RRG.4`, `D.RRG.5`), and its independent review (`D.RRG.6`).

### 3.2 Out of Scope

- Registry and identifier validation (sibling plan).
- Any repository-wide review-record procedure; other plans, including 3.x plans,
  are outside the trigger set.
- Editing the standard, the ledger, `AGENTS.md`, `docs/build-workflow.md`.
- Executing any pull request file in the gate (Section 8.3).
- Changing branch protection or required checks by an agent.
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
| RRG-P1 Independent review of governed paths | GitHub branch protection | Every pull request touching a CODEOWNERS path | Pull request, second reviewer's approval | Blocked or mergeable | PR author | `NEW` (owner setting) |
| RRG-P2 Hardened gate shell | GitHub Actions workflow `plan-review-gate.yml` | `pull_request_target` (base `main`) and push to `main` | Pull request as git objects, one `main` commit | Pass or fail | PR author | `NEW` |
| RRG-P3 Review-record gate | Same workflow | Same | Records, contract, validator from one `main` commit | Pass or fail | PR author | `NEW` |
| RRG-P4 Review pass | Reviewer, separate session | Candidate branch pushed | Candidate branch | Record merged by its own evidence PR | Builder | `NEW` |
| RRG-P5 Mechanics security review | Independent SecOps reviewer | `D.RRG.3` and `D.RRG.7` candidates | Specification, workflow, hardening script, live-test results | Review record | Planner | `NEW` |

## 5. Invariants

1. A validator is read-only, deterministic, network-free (apart from CI fetch
   steps), wall-clock-free, and safe to rerun.
2. A missing, malformed or ambiguous input is an error, never a pass.
3. No code or configuration the gated pull request controls decides whether the
   gate passes: the gate runs one `main` commit's validator, contract and data and
   reads the pull request only as git objects.
4. A pass counts only when its record is merged to `main`; a record is never in the
   commit it reviews; merged records are immutable. A record that is invalid under
   the rules is repaired only by an owner-authorized void (`RG-13`), never by
   editing or removing it; a void never resets the pass count.
5. Any byte change to a reviewed candidate invalidates its review (standard Section
   18); there is no carve-out.
6. The gate is limited to this plan's gated deliverables; it is not a
   repository-wide process.
7. What the gate enforces about the required check: (a) a pull request whose head
   version of `.github/workflows/plan-review-gate.yml` is not structurally identical
   to the pinned shape, or that adds or changes any other workflow whose job id, job
   name, matrix value or `${{` expression in a job name could produce a protected
   check name, fails the gate (`RG-12`); (b) a pull request that adds or changes a
   workflow requesting `statuses: write`, `checks: write` or `write-all`, or
   referencing the statuses or check-runs API, fails the gate (`RG-12`); (c) the gate
   fails for any pull request whose base is not `main` and for an edited-base event
   (`RG-14`). What is not code-enforceable is an owner action or a residual: whether
   GitHub accepts a same-named, API-posted or cross-branch-posted check (`UNCONFIRMED`
   until the live tests); the required-check source binding; and the repository's
   default workflow permissions.
8. An agent changes no repository setting; branch protection and required checks
   are owner actions.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.RRG.1 | A second eligible reviewer exists, branch protection requires independent code-owner review of every governed path, and the setting is evidenced and tested | Owner action + config + evidence | Repository owner (steps); Platform Engineering (CODEOWNERS PR, evidence) | `.github/CODEOWNERS`, `docs/evidence/review-record-gate/independent-review-<UTC date>.md` | None | A | L | Reviewer (separate session from the evidence author) | Dated `gh api` reads of classic branch protection, `rulesets` and `rules/branches/main`, and of CODEOWNERS errors; the effective owner of every governed path (the last matching CODEOWNERS pattern) checked against Section 8.1.1; live blocked-merge test: a throwaway pull request by the authoring account on a governed path is not mergeable until the second account approves, and a push after approval dismisses the approval; the throwaway PR is then closed unmerged. The U4 retarget test is defined in Section 8.3 and run in `D.RRG.7`'s live session, with its result read here | Coded | EG.RRG.1 | Dated API outputs, test PR number and merge-state JSON, owner attestation reference; `live_runtime` | The owner restores the previous branch protection by a dated setting change recorded in the evidence file; the CODEOWNERS PR reverts (this re-opens exception C and needs a ledger row) | `EG.RRG.1` met and independently reviewed by 2026-11-20 (B8), or the planner has proposed an extension or lapse-handling row; the CODEOWNERS pull request went through a Tier A full review loop with a security pass |
| D.RRG.2 | The review record, the rules, the trust model and the gated-path map are defined in one contract | Contract | Platform Engineering | `docs/governance/review-record-gate-contract.md` | None | A | L | Reviewer (separate session from the D.RRG.2 author) | Static review that each rule in Section 8.4 has one ID, each deterministic Section 9, 9.1, 9.2, 14 and 18 rule is mapped, the governed-path list of Section 8.1.1 is present, the strict loader and the pinned workflow shape are defined, and the gated map is complete (`RG-11`) | Specified | EG.RRG.2 | Contract at merged SHA; `static` | Revert the PR | Every deterministic rule maps to a rule ID; every non-deterministic one is a reviewer duty; the map covers every gated path |
| D.RRG.3 | The required check cannot be satisfied or bypassed by a pull request: the U1 to U5 hardening is specified and the specification is independently security-reviewed | Spec + review record | Platform Engineering; independent SecOps reviewer | `docs/governance/review-record-gate-hardening.md`, `docs/evidence/review-record-gate/security-review-hardening-spec-<UTC date>.md` | D.RRG.2 | A | L | Security Reviewer | Attacks recorded with result and residual risk: same-name job; expression or matrix-named job; same workflow name; a reusable workflow call; an API-posted status or check run; a push-triggered workflow on a branch with no pull request posting to another head SHA; retarget of the base after a green run and after an approval; a workflow in a subdirectory or with a changed `on:`; a pull request adding a `pull_request` trigger to the protected file; required-check app binding; hostile `pull_request_target`; a renamed `.github/` file | None (a spec and a review record advance no maturity state) | EG.RRG.3 | Review report; `static` | Findings fixed forward; the report is append-only | Zero open material findings; the review states which of U1 to U5 stay `UNCONFIRMED`; `D.RRG.7` does not start before this closes |
| D.RRG.7 | A hardened gate shell is live and independently verified before the validator is built: the protected workflow and the hardening script reject the U1 to U5 routes, and live tests show the required check cannot be satisfied or bypassed by a pull request | Config + code + live test | Platform Engineering; Repository owner (required check, live-test authorizations) | `.github/workflows/plan-review-gate.yml`, `scripts/review-gate-hardening.py`, `tests/test_review_gate_hardening.py`, `scripts/requirements-review-gate.txt` | D.RRG.3 | A | L | Security Reviewer | Mutation per rule `GEN-1`, `RG-12` (including the pinned shape of the protected file and a copy at another path) and `RG-14` (base and edited-base); grep assertions of Section 13 on the workflow; live tests (typed authorizations): U1 (literal-name and expression-named job in an added workflow), U2 (open against a non-`main` base, green, then retarget to `main`), U3 (an added workflow posting `plan-review-gate` through the statuses and check-runs APIs, with the workflow token and with a user token), U5 (a push-triggered workflow on a branch with no pull request posting to the test pull request's head SHA), U4 (the Section 8.3 procedure: approval by the second account, retarget, observe); live blocked-merge result recorded | Coded | EG.RRG.7 | CI run on a mutation branch and the merged SHA; live-test pull request numbers and merge-state JSON; independent security review of the implementation (`docs/evidence/review-record-gate/security-review-hardening-impl-<UTC date>.md`); dated required-check read; `integration` and `live_runtime` | Revert the PR; once the check is required the owner first removes it from required status checks (Section 14.2) | Green run on a test pull request and red runs on each mutation; the U1 to U5 live tests passed (a failure reopens this deliverable, except a U4 approval-survival that the compensating control `RG-14(b)` turns into a tested pass); independent security review complete with zero open material findings; owner authorized each `.github/` push by typed message naming branch, file and push |
| D.RRG.8 | The owner's final approval of the exception C closure is recorded in the ledger | Owner action + ledger row | Repository owner | `docs/evidence/review-record-gate/exception-c-closure-<UTC date>.md` | D.RRG.1, D.RRG.3, D.RRG.7 | A | L | Reviewer (separate session from the evidence author) | Static check that the evidence file links the results of `EG.RRG.1`, `EG.RRG.3`, `EG.RRG.7`, the SecOps reviewer's role, a dated re-read of branch protection no older than 7 days before the row merges, and the merged ledger row that records the owner's approval | None (an owner approval advances no maturity state) | EG.RRG.8 | Evidence file and merged ledger row reference; `static` | A later ledger row supersedes it | The ledger row is merged on `main` by the owner before 2026-12-11; an agent never merges it. It does not depend on `D.RRG.4`, `D.RRG.5` or `D.RRG.6` |
| D.RRG.4 | A validator rejects a review chain that breaks the rules and a pull request that touches a gated path without a matching passing record; subsequent to the exception C closure (owner decision), it does not block it | Code + test | Platform Engineering | `scripts/lint-review-records.py`, `tests/test_lint_review_records.py`, `tests/test_codeowners_review_gate.py` | D.RRG.7 | A | L | Reviewer (separate session from the D.RRG.4 builder) | Baseline pass (including a no-charter Tier B chain with four passes) plus one failing mutation per rule `GEN-1`, `RG-1` to `RG-11`, `RG-13` and `RG-15`, run against temporary git repositories: record absent; stale head after a new commit or force-push (earlier commit deleted from the clone); three loops on one deliverable; abandon-and-reopen; rename of a gated file; mode-only and symlink change; plan revised on `main` after the passing record; two evidence PRs for one pass; main bytes matching no passing record (repair evidence PR must still pass); the void fixtures (a defect found mid-loop; a defect found after the loop passed; a record failing `RG-15`; a void of a valid record rejected; a void that tries to reset the cap); a record with `different_model_from_builder: false` or a reused final-pass session (rejected by `RG-15` when added and by `RG-9`); gated map missing a path; a validator importing a sibling module or using `importlib`; the effective-owner CODEOWNERS test with a shadowing line; the `--draft-void` helper | Coded | EG.RRG.4 | Pytest output at merged SHA; `unit` | Revert the PR | Every rule has a failing mutation test; clean baseline passes from a clean checkout; the first `D.RRG.4` candidate descends from the merges that closed `EG.RRG.3` and `EG.RRG.7` |
| D.RRG.5 | The full gate runs on every pull request in the one protected workflow and, with the check required, blocks gated changes without a record | Config + code | Platform Engineering; Repository owner | `.github/workflows/plan-review-gate.yml` | D.RRG.4 | A | L | Reviewer (separate session from the D.RRG.5 builder) | A gated pull request with no record is red; green after its records merge and the owner reruns the job; a pull request that edits the validator or the workflow is still judged by the `main` copy; the validator run over every record on `main` passes before this merges; grep assertions of Section 13 still hold | Coded | EG.RRG.5 | CI runs on a mutation branch and on the merged SHA; validator output over all records; dated required-check read; `integration` | Revert the PR, with the owner-first order of Section 14.2 | Green run on `main`, red on each mutation, owner authorized the `.github/` change by typed message naming branch, file and push |
| D.RRG.6 | The validator and the full workflow are attacked by an independent reviewer and security reviewer and hold | Review record | Reviewer | `docs/evidence/review-record-gate/review-rrg-<UTC date>.md` | D.RRG.4, D.RRG.5 | A | L | Security Reviewer | Attempts: forge a snapshot; edit a merged record; reorder loops; race two evidence PRs; plant a module on the import path; inject through branch names or file names (newline, quote, option-like); oversized fetch; rerun after a validator fix lands; owner-reason reference to a row that does not bind; the U1 to U5 variants again against the full gate; a malicious void; a pull request adding a trigger to the protected workflow | None (a review record advances no maturity state) | EG.RRG.6 | Review report with findings, fixes, attacks; `static` and `unit` | Findings fixed forward | Every attack, result and residual risk recorded; zero open material findings; independent security pass present |

Tier and class. All are Tier A: governance validators, CODEOWNERS, branch
protection and CI are security-controlling paths (`AGENTS.md` Section 14) and
Section 19 assigns security work Class L. Roles are `AGENTS.md` roles (Builder,
Reviewer, Security Reviewer). A demonstration attempt is made by a Reviewer in a
session separate from the Builder and from the reviewer who raised the finding.
The CODEOWNERS change (`D.RRG.1`) is Tier A and gets the full review loop and a
security pass; each `.github/` push of a candidate that differs from `main` under
`.github/` is an authorization event (`AGENTS.md` Section 12), so the owner's typed
message names the branch, the file and the push (or a stated series of pushes with
an expiry; whether that satisfies Section 12 is the owner's call, `OD-B5`).

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan and the `D.RRG.2` contract. Not yet reviewed or approved.

### 7.2 Coded

`D.RRG.1` CODEOWNERS change, `D.RRG.7` hardened shell and script, `D.RRG.4`
validator and tests, `D.RRG.5` full workflow. None exist yet.

### 7.3 Declared

`N/A`: nothing runs in the cluster. The runtime is GitHub. Alternative proof: the
workflow file and CODEOWNERS reachable from `main`.

### 7.4 Reconciled

`N/A`: no Argo CD `Application`. Alternative proof: the dated read of branch
protection and the CI run on the merged SHA.

### 7.5 Running

`N/A`: no workload or Service. Alternative proof: the gate is green on a test pull
request, red on each mutation, and branch protection blocks an unreviewed governed
change (`EG.RRG.1`, `EG.RRG.5`, `EG.RRG.7`).

### 7.6 Verified

`EG.RRG.1` (live), `EG.RRG.4` (mutation tests), `EG.RRG.5` and `EG.RRG.7` (CI and
live U1 to U5) and `EG.RRG.6` (review), with retained evidence bound to the merged
SHA and a dated read.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Independent ownership review of governed paths (exception C) | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |
| Hardened required check (U1 to U5) | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |
| Review-record gate for this plan's validators | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- Files: `scripts/review-gate-hardening.py` (hardening rules `GEN-1`, `RG-12`, `RG-14`),
  `scripts/lint-review-records.py` (record rules and the `--draft-void` helper), one
  protected workflow, one contract. Each script is a single file using the
  standard library plus the pinned `pyyaml` from
  `scripts/requirements-review-gate.txt`; no sibling imports. Platform Engineering
  owns them; the repository owner owns branch protection, the second-reviewer
  decision and required checks.
- Order of merges: CODEOWNERS PR (`D.RRG.1`) and contract (`D.RRG.2`); the
  hardening spec and its review (`D.RRG.3`); the hardened shell (`D.RRG.7`) with its
  live tests and security review; the owner's final approval (`D.RRG.8`); then the
  record-chain gate: the validator (`D.RRG.4`), the full workflow (`D.RRG.5`) and
  review (`D.RRG.6`).
- Rejected alternatives:

| Option | Result |
| --- | --- |
| Records in the PR description | Rejected: editable, no history, no base, no rerun on edit |
| Records committed inside the code PR | Rejected: changes the head and invalidates the review (Section 18, no carve-out) |
| Key the chain on the PR number | Rejected: a new PR resets the count |
| Reviewed commits found through `refs/pull/*` | Rejected: a force-push removes them |
| Protected `refs/review/*` or tags | Rejected: needs a credentialed ref-write path |
| One tree hash only | Rejected: no per-file scope for Delta Review |
| **Chosen:** chain keyed on (plan, deliverable, loop, pass); each record holds a snapshot of the deliverable's gated paths as `{mode, oid}`; one evidence pull request per pass merged before the code PR opens; the candidate is fetched from a validated branch only when a record is added | Later checks use records alone |
| A separate tests workflow on `pull_request` | Rejected: a PR could edit it to pass; `main`-copy tests run in the push job and PR-head test results are a recorded reviewer attack |
| Ending exception C by code | Rejected: independence needs a second person and a setting; both are owner actions |

#### 8.1.1 Governed paths for exception C

Owner decision (relayed): "validators" includes tests and pins. Every path below
needs a CODEOWNERS entry whose effective owners, after last-match-wins resolution
(`DOCUMENTED`), include the second reviewer and the deputy, and is subject to the
branch protection requirement. `Covered now` is `VERIFIED` against
`.github/CODEOWNERS` on `origin/main`; the CODEOWNERS pull request of `D.RRG.1`
adds every `No` row and updates both lines of every overlapping pair
(`/.claude/` and `**/.claude/`, and the same for `.codex/`, `.kilo/`, `.kilocode/`).

| Path | Covered now |
| --- | --- |
| `docs/plan-and-phase-standard.md`, `docs/planning-standard.md`, `docs/templates/`, `docs/build-workflow.md`, `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.codex/`, `.kilo/`, `.kilocode/` | Yes (owner only) |
| `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py` (`/scripts/lint-plan-*.py`), `scripts/lint-pr-governance.py`, `scripts/check-build-phase-adapters.py`, `scripts/check-agent-contract.py`, `tests/test_build_phase_adapters.py`, `tests/test_check_agent_contract.py` | Yes (owner only) |
| `.github/` (workflows, scripts, CODEOWNERS), `docs/governance/`, `docs/evidence/gate-ledger.md` | Yes (owner only) |
| `tests/test_lint_plan_template.py`, `tests/test_lint_plan_integrity.py`, `tests/test_lint_pr_governance.py`, `tests/test_lint_pr_governance_adversarial.py` | No |
| `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt` | No |
| `scripts/lint-plan-registry.py` (sibling plan; matches `/scripts/lint-plan-*.py`), `tests/test_lint_plan_registry.py` | Script yes, test No |
| `scripts/lint-review-records.py`, `scripts/review-gate-hardening.py`, `scripts/requirements-review-gate.txt`, `tests/test_lint_review_records.py`, `tests/test_review_gate_hardening.py`, `tests/test_codeowners_review_gate.py` | No |
| `docs/evidence/review-record-gate/`, `docs/evidence/plan-id-registry/` | No |

`tests/test_codeowners_review_gate.py` reads this list from the contract and, for
each path, resolves the effective owners by applying CODEOWNERS last-match-wins and
asserts that they include the second reviewer and the deputy, so a removed line or a
shadowing later line turns the push check red (a literal-line test would not).
Whether further adapters or standard validators belong here (for example
`scripts/lint-provider-drift.py`, which is not a plan-standard validator) is the
owner's decision at `OD-B2`.

### 8.2 State and Data Model

Record path: `docs/evidence/review-record-gate/review-records/<D.RRG.n>/L<loop>-<NN>.yaml`;
void path: `.../<D.RRG.n>/V<MM>.yaml`. No PR number is in the name, so two
evidence pull requests for one `(deliverable, loop, pass)` add the same path and git
refuses the second.

Flow (the acknowledgement point is before the code PR opens, so Section 18's MUST
is met, not reinterpreted):

1. The builder pushes a candidate branch `review/<slug>` (pattern
   `^review/[a-z0-9][a-z0-9._-]{0,60}$`). No code pull request is open.
2. A reviewer in a separate session reviews the exact `candidate_sha` and writes the
   pass record.
3. The record lands through its own docs-only evidence pull request merged to
   `main`. The evidence job fetches the one named branch, checks `candidate_sha` is
   its tip or an ancestor, and recomputes the snapshot from git.
4. Steps 1 to 3 repeat until a full pass finds nothing (the passing record). Any
   open `UNCONFIRMED` finding in a security, authorization, tenant-isolation,
   secret-custody or data-loss area, or in a Tier A packet, has the owner's
   acknowledgement row in the ledger (`owner_ack_ref`) before the passing record is
   merged (`RG-5`), which is before the code PR exists.
5. Only then the author opens the code pull request with head equal to
   `candidate_sha`. The gate compares the head with the passing record.
6. Opening the code PR before the passing record merges is a deviation the reviewer
   flags (R5); the gate stays red until the record merges, so it cannot merge early.

Loops. A chain is a series of loops. A loop is a run of passes starting with a
`full` pass 1 and ending when a record carries `stop: passing`. A new loop starts
only when the previous loop's last non-voided record is `stop: passing` (structural,
over records alone; never compared with `main`). Whether the reviewed bytes are the
bytes on `main` is `RG-10`. A loop caps at five slots (Section 9 default);
continuing past the cap or after a `BLOCKED_*` stop needs an `owner_reason_ref`. A
passing stop completes a review, so a later change to the deliverable starts a new
loop with a fresh `full` pass at the new head.

Voids (repair). A void is a separate file `V<MM>.yaml` in the deliverable's records
directory (`MM` contiguous from 1 over the chain), so it never disturbs the
contiguity of `L<loop>-<NN>` slots and may name any earlier record of the same
deliverable's chain, in any loop. It carries `voids` (the path), a `reason`, and an
`owner_reason_ref` that must name an `O<n>` ledger row, not an ADR, whose text
contains the voided record's path (an agent can author an ADR; the ledger binds only
through the owner's merge). `RG-13` accepts a void only when the named record fails
one of `RG-1` to `RG-7` or `RG-15`. Effects: the voided record is excluded from the
chain checks `RG-1` to `RG-6`, `RG-9` and `RG-15` (it stays under `RG-7`); its slot
still counts toward the five-slot cap of its loop and toward the finding history
(`RG-4`, `RG-6`), so a void cannot reset the count. If the voided record was the
`stop: passing` record of a loop, the loop becomes open again and needs a new `full`
passing record as its next slot; a void of a passing record while a later loop has
non-voided records is an error until those are voided first (several void files may
be added by one evidence pull request in that dependency order).

Worked repair, the pass 3 case: hand-written `L1-01` (invalid: a verifier session
equal to the Builder's, so it fails `RG-6`) and `L1-02` (a valid `full` passing
record) are merged and the code pull request merged. At the pre-`D.RRG.5` validation
the validator flags `L1-01`. The owner merges a ledger row naming the path of
`L1-01`; an evidence pull request adds `V01.yaml` voiding `L1-01`. With `L1-01`
excluded, loop 1 is `L1-02` alone, the first non-voided record is a `full` pass and
the loop is closed by its passing stop; the chain is valid with no new slot. Fixture
(a) the defect found mid-loop, with the next valid review taking the next slot;
fixture (b) this case.

A helper `scripts/lint-review-records.py --draft-void <path>` (in `D.RRG.4`, tested
there, not in the hardening script) prints the void file and the path for the
owner's ledger text; the owner merges the evidence pull request and the ledger row.

References. `owner_reason_ref`, `owner_ack_ref`, a registry status and a Section 15
row are resolved when the record is added, at the first-parent commit before the
commit that added the record (`git log --diff-filter=A --format=%H -n 1 -- <path>`,
then its first parent), which is deterministic across merge methods. Later chain
checks do not re-resolve them against a changed `main`.

Record fields:

```yaml
schema: 1
kind: review                  # review (a void uses the keys listed below)
plan: VERIDEX-REVIEW-RECORD-GATE
deliverable: D.RRG.4          # active registry entry named in the contract's gated map
loop: 1
pass: 2
pass_type: delta              # full | delta
packet: {path: docs/governance/review-record-gate-plan.md, revision: "4", blob_sha: 40-hex}
candidate_branch: review/rrg-4
candidate_sha: 40-hex
snapshot:                     # every gated path of this deliverable at candidate_sha; {mode, oid}
  scripts/lint-review-records.py: {mode: "100644", oid: 40-hex}
tier: A                       # A | B | C
started_utc: 2026-11-20T10:00:00Z
reviewer: {role: tier2-reviewer, class: L, session: s-r2, independence_tier: 2, different_model_from_builder: true}
builder: {class: L, session: s-b1}
fix_paths: [scripts/lint-review-records.py]   # must equal the snapshot diff from the previous record
delta_scope: [scripts/lint-review-records.py, tests/test_lint_review_records.py]
attacks:
  - {target: scripts/lint-review-records.py, method: mutation, result: blocked}
tests_run: {command: "python3 -m pytest -q tests/test_lint_review_records.py", result: pass}
verdict: changes_requested    # pass | changes_requested
cost: {unit: usd, amount: 1.25}
owner_reason_ref: null        # O<n> row or ADR path; see RG-4
findings:
  - id: F1
    path: scripts/lint-review-records.py
    scope_paths: [scripts/lint-review-records.py]
    recurs_of: null
    class: material           # material | non_material | unconfirmed
    area: other               # security | authorization | tenant_isolation | secret_custody | data_loss | other
    demonstration_ref: tests/test_lint_review_records.py::test_f1
    fix_ref: null
    verifier_attempts:
      - {method: reproduce, result: confirmed, session: s-v1, utc: 2026-11-20T10:10:00Z}
    residual_risk_ref: null
    owner_ack_ref: null
stop: null                    # null | passing | BLOCKED_REVIEW_CAP | BLOCKED_BUDGET | BLOCKED_OSCILLATION | BLOCKED_FINDINGS
```

A void record uses the keys `schema`, `kind: void`, `plan`, `deliverable`, `voids`
(path), `reason`, `owner_reason_ref`, `started_utc`.

Rules from standard Sections 14 and 19 (Tier B passes beyond 3, the 50% budget
rule, the Tier A cap of 11, Tier C escalation, Delta Routing, the budget) apply
only to a plan with a `loop_charter:` block (Agent-Team profile, optional). This
plan opts out (Section 8.7), so only the Section 9, 9.1 and 9.2 rules and the
Section 18 and 19 record-field rules named in `RG-5` and `RG-15` apply to its chain.
Record file cap 64 KiB. One loader definition (the contract, `D.RRG.2`): PyYAML's
event stream, one document, no duplicate keys, no anchors or aliases, no merge keys,
no explicit tags, every scalar a string, then exact field grammars (as in the
sibling contract). It is used for records and for workflow files.

### 8.3 API and Event Contracts

Command line: `python3 -I <trusted>/scripts/lint-review-records.py --repo <dir>
--main-sha <sha> --head <sha> --base <sha> [--print-fetch-ref]`, and the same shape
for `scripts/review-gate-hardening.py` (which also reads the event's base ref and
edited-base facts from the environment). `--repo` is a git repository used only as
data; every pull request input is read with `git show <sha>:<path>`, `git ls-tree -r
-z` and `git diff --no-renames -z`. No pull request file is read from a working tree
or executed. Exit 0 pass; each error prints one line citing a rule ID; exit 1.

`GEN-1`: `--base` and `--main-sha` are mandatory, with no default; an unresolvable
SHA is an error; base equal to head while any record or gated path is in scope is an
error. The trigger diff is the three-dot (merge-base) diff `base...head`, so a
branch that is behind `main` does not look like it touches gated paths. Every diff
uses `--no-renames` with `-z`; names under the records directory and the gated globs
are matched against fixed patterns and anything else there is an error; other names
are simply ungated.

Single main commit. The job resolves `MAIN_SHA` once after `git fetch origin main`
and uses it for the validators, the contract, the ledger, the records and the plan
blob, so a rerun uses the current `main` and the validators and data cannot come
from different commits.

Authenticated fetches (the repository is private). `actions/checkout` runs with
`persist-credentials: false`. Each `git fetch` (of `main`, of `refs/pull/<n>/head`,
of a validated `review/*` branch) is a separate step that receives the read-only job
token in an environment variable and passes it only for that command as an
`http.extraheader`, never writes it to `.git/config`, and never echoes it.

Interpreter. The job installs the pinned `pyyaml` from the `main` copy of
`scripts/requirements-review-gate.txt` into a virtual environment created with a
`setup-python` interpreter pinned to a full SHA, and runs `"$VENV/bin/python" -I`.
`-I` ignores user site and the script directory, but the virtual environment's own
site-packages stay visible. A user-site install would not be visible and is not
used. Gated Python files are single files with no repository imports (`RG-11`).

Trust model. The workflow `.github/workflows/plan-review-gate.yml` triggers on
`pull_request_target` and on `push` to `main`. For `pull_request_target` GitHub
runs the workflow file from the default branch (`DOCUMENTED`), so a pull request
cannot edit the workflow that judges it. Hardening of the trigger (U2, U4):
- `pull_request_target` has `branches: [main]` and the types `opened`,
  `synchronize`, `reopened`, `ready_for_review` and `edited`; `edited` fires on a
  base change (and on title or body edits, which only cause a harmless rerun). The
  base ref and the edited-base fact reach the script only through environment
  variables (`BASE_REF: ${{ github.event.pull_request.base.ref }}`,
  `CHANGED_BASE: ${{ toJSON(github.event.changes.base) }}`), never inline in a
  `run:` line. `RG-14` fails the gate unless the base ref is exactly `main`, and
  fails an `edited` event that carries a base change.
- Whether GitHub replaces or keeps the earlier green check after a base change is
  `UNCONFIRMED` until the live U2 test (a `.github/` push needing authorization).

The workflow has workflow-level `permissions: contents: read` and no job requests
`statuses`, `checks` or `write-all`; no secret, no cache, `timeout-minutes: 10`,
third-party actions pinned to full SHAs, `persist-credentials: false`, no
`workflow_dispatch`, no `paths:` filter, no `if:` beyond the event type, and the
only `${{ github.event.* }}` values inside `run:` are integers and SHAs
(`pull_request.number`, `.head.sha`, `.base.sha`, `before`, `after`). The pull
request head is fetched as `+refs/pull/<n>/head:refs/remotes/origin/pr/<n>` with
`<n>` the integer event number. For an evidence pull request the validator, not
the shell, parses the added record names and prints one validated refspec
(`--print-fetch-ref`); bash re-checks it against
`^\+refs/heads/review/[a-z0-9][a-z0-9._-]{0,60}:refs/remotes/origin/cand/[a-z0-9][a-z0-9._-]{0,60}$`
before fetching. The workflow never checks out or runs any pull request file.

Push job (`plan-review-main-check`). It runs on `push` to `main` in the same file,
runs the same validators at `github.sha` for `RG-10`, `RG-11`, `RG-12`, and runs
the `main` copy of the test files, so a regression on `main` (including a removed
or shadowed CODEOWNERS line) turns it red. It is a watched signal and is not a
required check: a push-only job never reports on pull request heads and would block
every pull request, and a skipped job counts as passing (`DOCUMENTED`, GitHub
"About protected branches"). Only the pull request job `plan-review-gate` is made
required. Tests on a pull request head are not run in CI; the reviewer runs them and
records `tests_run`.

U1 to U5 hardening layers, specified in `D.RRG.3`, implemented in `D.RRG.7`,
reviewed by the independent SecOps reviewer before `D.RRG.4` starts:

1. Single producer path and unique names. The protected workflow file is
   `.github/workflows/plan-review-gate.yml`; the check names are `plan-review-gate`
   (pull request job) and `plan-review-main-check` (push). No other workflow may
   define a job id, a job `name:`, a matrix value or a workflow `name:` whose
   casefolded, NFKC-normalised form equals either string.
2. `RG-12` (U1, U3), applied to every pull request, not only gated ones. Each
   `.github/workflows/*` file the diff adds or changes is read as a git object and
   loaded with the one strict loader (under it the key `on` is the string `on`; a
   loader that returns a boolean for it is not the strict loader). The gate fails if
   (a) in any file other than the protected one, any job id, job `name:`, matrix
   value or workflow `name:` equals a protected name, or (b) a job `name:` contains
   `${{`, or (c) the file requests `statuses: write`, `checks: write` or `write-all`
   at workflow or job level, or its text references the commit-statuses or
   check-runs API paths, unless the contract's allowlist (read at `MAIN_SHA`) names
   that file. For the protected file itself (the PR-head copy), the gate checks the
   pinned structure instead of exempting it: `on` is exactly `pull_request_target`
   (`branches: [main]`, the types listed above) and `push` (`branches: [main]`) and
   nothing else; the job ids and names are exactly the two protected names; no
   `${{` in a name; permissions are exactly the workflow-level `contents: read`; so
   a pull request cannot add a `pull_request` trigger, which would run the head copy
   and report a second `plan-review-gate`. A pull request that touches a gated path
   and also adds or changes any `.github/workflows/**` file other than the protected
   one fails. (c) is partly heuristic: it cannot see every way a workflow can call
   the API, which is a named residual.
3. `RG-14` (U2, U4): (a) the pull request base ref equals `main`; (b) an `edited`
   event whose payload carries a base change fails the check until a new commit is
   pushed. Compensating control for U4: because `dismiss_stale_reviews` is true, the
   new commit dismisses the approval and a fresh approval of the new head is needed;
   so even if GitHub keeps an approval across a base change, the check cannot turn
   green again without one.
4. Independent review of workflow changes: `.github/` is a CODEOWNERS path; after
   `D.RRG.1`, an added workflow needs the second account's approval (this applies to
   merges only, not to branches, see U5).
5. Binding at the source (owner read, `UNKNOWN`): the owner reads the required
   check's expected source (all existing checks use app 15368, shared by every
   Actions workflow), whether a ruleset "required workflows" bound to the file
   path is available (an organization feature; the repository is user-owned), a
   push rule restricting `.github/workflows/**`, and the repository's default
   workflow permissions (`read`, `VERIFIED`: keep it). The owner binds the required
   check to app 15368 and records what exists.
6. Live proof (`EG.RRG.7`): after the shell is merged and the check required, the
   owner authorizes in a typed message each test branch, file path, push and the
   user-token status post. The tests, each touching a gated path with no record:
   - U1: an added workflow with a job literally named `plan-review-gate`, and one
     named through an expression.
   - U2: open against a non-`main` base so the gate is green, retarget to `main`,
     observe.
   - U3: an added workflow that posts a `plan-review-gate` status and a check run
     through the API, with the workflow token, and a status posted with a user
     token.
   - U5: a push-triggered workflow on a separate branch with no pull request, with
     `statuses: write`, posting `plan-review-gate` to the test pull request's head
     SHA.
   - U4 procedure: the second account approves a test pull request opened against a
     non-`main` base that already contains a governed change; the base is retargeted
     to `main`; observe whether the approval and the check survive; push a new
     commit; observe that the approval is dismissed and the check re-evaluates.
   Expected: merge blocked in every case. Test PRs are closed unmerged and branches
   deleted. A result in which GitHub lets any of U1, U2, U3 or U5 satisfy the
   required check makes `EG.RRG.7` `FAIL` and `D.RRG.7` reopens. For U4: if the
   approval survives the retarget and `RG-14(b)` blocks merging until a new commit
   dismisses it, the result is a compensated pass; if the approval survives and the
   merge is possible, the result is `FAIL` for the exception C closure.
   U1 to U5 stay `UNCONFIRMED` until the tests have run. Before the owner makes the
   check required, an attach-to-head check confirms on a test pull request that the
   `pull_request_target` job reports on the pull request head SHA (`UNKNOWN`
   until observed).

What stays review-enforced, honestly: the first merge of the workflow (not live
before its merge); GitHub settings, rulesets, default workflow permissions and the
required-check list; the supply chain of the pinned `pyyaml` and third-party
actions (`--require-hashes` is a `D.RRG.3` option); reviewer identity and
independence; a pull request not being opened before the passing record (R5); the
heuristic part of `RG-12(c)`; and U5, whose only structural controls are a dedicated
App as check source or a push ruleset restricting `.github/workflows/**` (both
availability `UNKNOWN`, the App route being a later plan revision).

### 8.4 Transactions, Idempotency, and Ordering

Rules, each with at least one mutation test. `RG-2` to `RG-6`, `RG-13` and `RG-15`
run when a record is added (the evidence pull request); `RG-9` re-checks the chain
(`RG-1` to `RG-7` and `RG-15`, over non-voided records) on every gate run.

1. `RG-1` Record parses (64 KiB cap, strict loader, known keys only, matching the
   Section 8.2 schema); the file name `L<loop>-<NN>.yaml` matches `loop` and
   `pass`; exactly one file per `(deliverable, loop, pass)`; `deliverable` is an
   `active` `D.` entry of the plan's registry named in the gated map; within a chain
   loops are contiguous from 1, slot numbers inside a loop are contiguous from 1
   (voided records keep their slots), the first non-voided record of a loop is a
   `full` pass, and loop N+1 starts only after a non-voided record with
   `stop: passing` in loop N (structural; records only).
2. `RG-2` Snapshot-derived scope. `fix_paths` equals the set of paths whose
   `{mode, oid}` differ between the previous non-voided record's snapshot and this
   one (or appear in only one); a mode other than `100644`/`100755` (symlink
   `120000`, gitlink `160000`) is an error. When the record is added the validator
   recomputes the snapshot of the deliverable's gated paths from `candidate_sha`'s
   tree and requires an exact match. If the previous candidate is not an ancestor of
   this one or cannot be resolved (history rewritten), this pass must be `full`. A
   pass may be `delta` only when every changed path is within the findings'
   `scope_paths` and none matches the contract's default Tier A path list (the
   security-controlling paths of `AGENTS.md` Section 14, owned by the contract; a
   charter, if one exists, can only add paths).
3. `RG-3` A `stop: passing` record is a `full` pass with zero material findings,
   `verdict: pass`, at least one `attacks` entry and `tests_run.result: pass`. When
   a record is added, `candidate_sha` is the tip of, or an ancestor of, the fetched
   candidate branch.
4. `RG-4` Caps and owner reasons. A loop has at most five slots (voids do not add
   slots, but voided records keep theirs); a pass above the cap, and any pass after
   `BLOCKED_REVIEW_CAP`, `BLOCKED_BUDGET` or `BLOCKED_OSCILLATION`, needs
   `owner_reason_ref`. A reference resolves only if it names an `O<n>` row in
   `docs/evidence/gate-ledger.md` or an existing ADR path in the tree resolved as in
   Section 8.2 (existence only; meaning is reviewer duty).
5. `RG-5` Findings. Each finding has at least one demonstration attempt (method,
   result, session, UTC) by a Reviewer in a session separate from the Builder and
   from the reviewer who raised it; a finding in a security, authorization,
   tenant-isolation, secret-custody or data-loss area needs two attempts of
   different methods; `class: material` needs a `confirmed` attempt and a
   `demonstration_ref`; `class: unconfirmed` only when no attempt confirmed it and
   then needs a `residual_risk_ref` resolving to a Section 15 row and, for a Tier A
   packet or a security-area finding, an `owner_ack_ref` resolving as in `RG-4`
   before a passing record is accepted.
6. `RG-6` `recurs_of` links resolve to earlier findings in the chain; a finding
   chain that appears in a third pass carries `stop: BLOCKED_OSCILLATION`. No
   attempt's `session` equals the Builder's or the reviewer's session on that pass.
7. `RG-7` Immutability: a record present at `--base` is byte-identical at head and
   is not renamed, moved or removed; its `plan`, `deliverable`, `loop` and `pass`
   do not change.
8. `RG-8` Classification from the diff: a diff whose changed files are all
   review-record files (including `V<MM>.yaml`) is an evidence PR. It must add
   exactly one new `L` record that is the next slot of the chain on `--main-sha`, or
   exactly one void file that is the next `V` number, or, for the case of voiding a
   passing record under a later loop, the void files that `RG-13` requires; a diff
   that mixes record files with others fails; a file under the records directory not
   matching the name patterns is an error; every other diff is a code PR gated by
   `RG-9`. Evidence PRs need no record of their own.
9. `RG-9` Gate. The trigger set is the union of the globs in the contract's gated
   map for this plan, read at `--main-sha`, never from the pull request. If the
   three-dot diff (old and new names) touches none, the gate passes. If it touches
   any, then for each touched deliverable the non-voided chain on `--main-sha` must
   pass `RG-1` to `RG-7` and `RG-15`; its latest non-voided record must be
   `stop: passing`; its `candidate_sha` must equal `--head`; its snapshot must equal
   the head's snapshot of the deliverable's gated paths; and `packet.blob_sha` must
   equal the blob of `packet.path` at `--main-sha`. One code PR at a time per
   deliverable is intended.
10. `RG-10` State-based main check. For each deliverable, the snapshot of its gated
    paths at `--main-sha` equals the snapshot of some non-voided `stop: passing`
    record of its chain, or is empty when the chain has no records. It is evaluated
    in the push job only, not in pull request runs, so it never blocks the evidence
    pull requests that repair it; it stays red on `main` until a record covers the
    current bytes. Repair: a review pass of the current `main` bytes (a candidate
    branch at `main`'s tip), then its evidence PR. It compares bytes only, so squash,
    rebase and merge commits are covered. In a pull request run `RG-9` already
    requires the head snapshot to equal a passing record for every touched
    deliverable.
11. `RG-11` Map completeness: every path in the Repository-path cells of this
    plan's gated deliverables (grammar: backticked repository-relative paths
    separated by commas), the workflow and the requirements pin match a gated glob
    or a contract `exclusions` entry; a path that appears in the cells of more than
    one deliverable belongs, in the map, to the latest deliverable (the later
    deliverable edits a file an earlier one created); other globs are disjoint;
    `.github/CODEOWNERS` is excluded (other plans edit it; guarded by
    `tests/test_codeowners_review_gate.py`); gated Python files are single files
    with no repository imports and no `importlib`/`__import__`/`exec`/`eval`.
12. `RG-12` Workflow collisions, pinned shape of the protected file and API posting
    (U1, U3): Section 8.3 layer 2, with casefolded NFKC-normalised name comparison.
13. `RG-13` Void: a void file names an existing earlier record of the same
    deliverable's chain, in any loop, that fails one of `RG-1` to `RG-7` or `RG-15`;
    its `owner_reason_ref` names an `O<n>` ledger row whose text contains the voided
    path; a void of a valid record, or a second void of the same record, is an
    error; a void of a passing record while a later loop has non-voided records is an
    error until those are voided first.
14. `RG-14` Base ref and edited base (U2, U4): Section 8.3 layer 3, supplied by
    environment variables.
15. `RG-15` Record field checks from Sections 9.1, 18 and 19: `reviewer.class` is not
    lower than `builder.class` (order S, M, L); `different_model_from_builder` is
    `true`; `reviewer.independence_tier` is at least the Exit Gate minimum listed in
    the contract; the reviewer session of a final (`stop: passing`) pass is not a
    reviewer session used earlier in the same loop.

Gated deliverables, stated here for review: `D.RRG.2`, `D.RRG.3` (the
specification file; the review record is evidence, not gated), `D.RRG.4`, `D.RRG.5`
(the workflow file, which also holds the `D.RRG.7` shell) and `D.RRG.7` (the
hardening script, its test and the pin). Records for `D.RRG.2`, `D.RRG.3`,
`D.RRG.7`, `D.RRG.4` and `D.RRG.5` precede a wired gate, so until `D.RRG.4` merges
they are written by hand and checked against the contract by the reviewer; records
of `D.RRG.4` and later are run through the merged validator. Bootstrap: before
`D.RRG.5` merges, the merged `D.RRG.4` validator is run over every record on `main`
and the output is retained as `EG.RRG.5` evidence. A hand-written record found
invalid is repaired by an owner-authorized void (Section 8.2).

Reviewer duties (not machine-decidable): R1 reviewer freshness, different model and
independence tier; R2 truthfulness of `session` fields; R3 `scope_paths` are honest
and `recurs_of` reflects real recurrence; R4 a `demonstration_ref` is a command,
test or trace another reader can re-run; R5 the code pull request is not opened
before the passing record merges; R6 an `O<n>` or ADR reference actually
authorizes what the record says; R7 semantic interaction of separately reviewed
pull requests; R8 the owner reruns the gate job before merging, so the status
reflects current `main`; R9 the pre-PR Candidate Review Gate content of Section 18,
if the Agent-Team profile were adopted.

Ordering: evidence pull requests are merged by the owner in pass order. A rerun is
a GitHub write, done by the owner.

### 8.5 Runtime and Capacity Model

A few small files and bounded `git` read commands per run (`ASSUMED`; measured at
`D.RRG.4`); one single-ref fetch. Caps: 64 KiB per record, 2000 registry entries,
10-minute job timeout.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: records append-only; actions pinned to SHAs; dependencies in
  `scripts/requirements-review-gate.txt`.
- Idempotent: the validators only read git objects and files; reruns give the same
  result for the same `MAIN_SHA`.
- Repeatable: `python3 -I scripts/lint-review-records.py --repo . --main-sha
  origin/main --base origin/main --head HEAD` and
  `python3 -m pytest -q tests/test_lint_review_records.py tests/test_review_gate_hardening.py tests/test_codeowners_review_gate.py`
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
| Second reviewer unavailable after branch protection is set | Governed PRs wait | Governed changes, including rollback and ledger pull requests, cannot merge | Repository owner | The deputy named in CODEOWNERS at `D.RRG.1` approves; with no deputy the owner lowers protection first and records the ledger row afterwards, which reopens exception C | Any wait over 2 days |
| A slot B1 to B10 slips past its last safe date, or a live U test fails | Exception C | Lapse on 2026-12-11 | Planner, owner | The planner proposes an extension row to the owner at once (the practical fallback; a dedicated GitHub App is a later plan revision) | Any missed last safe date |
| `D.RRG.4`, `D.RRG.5` or `D.RRG.6` slips | Exception A2 only | A2 lapses 2026-12-11; at the expiry the owner extends or rolls back the 4.0.0 activation (O82 item 2); exception C is unaffected | Planner, owner | A2 extension row proposed at the 11-20 checkpoint | Slot B11 to B14 miss |
| A PR touches a gated path with no record, an old head, or a stale packet | PR branch | `RG-9` fails | PR author | Review the new head; land the record; owner reruns | Any occurrence |
| Force-push removes the previous candidate | PR branch | Next pass forced `full`; chain validates from snapshots | Reviewer | Review the new head | Any occurrence |
| A new PR or branch is opened to reset the count | PR branch | `RG-1` and `RG-4` continue the chain | Reviewer | Owner records a ledger row beyond the cap | Any occurrence |
| Two evidence PRs for one pass | PR branch | Same path: git conflict, then `RG-8` | Second author | Rebase and renumber | Any occurrence |
| A merged record is edited, moved or removed | `main` if merged | `RG-7` fails | PR author | Restore; correct by a void or a new record | Any occurrence |
| Gated bytes on `main` match no passing record | `main` | Push job `RG-10` red; pull request runs unaffected, so the repair evidence PR can merge | Reviewer, owner | A review pass of the current `main` bytes, then its evidence PR | Any occurrence |
| A hand-written record is invalid, in an open or a closed loop | `main` | Chain fails `RG-1` to `RG-7` or `RG-15` | Owner | Owner-authorized void file (`RG-13`); no new loop is needed | Any occurrence |
| A workflow defines a protected name, an expression-named job, requests status or checks write, or the protected file's shape changes | PR branch | `RG-12` fails | PR author | Remove it | Any occurrence |
| A PR is retargeted to `main` after a green run or after an approval | PR branch | `RG-14` fails the `edited` run; a new commit dismisses the approval (whether GitHub replaces the earlier green or keeps the approval is `UNCONFIRMED` until the live tests) | PR author | Push a new commit; reviewer re-approves | Any occurrence |
| Validator false reject once the check is required | Every open PR | Every PR blocked (no path filter) | Repository owner | Owner removes the required check, fix merges (with its records loop run before the check is restored), owner restores it | Any occurrence |
| A gated validator or test is reverted once the check is required | The reverted pull request | `RG-9` red: the head snapshot matches no latest passing record | Repository owner | Section 14.2 owner-first order, or a review loop of the reverted bytes | Any occurrence |
| Base, main or head SHA cannot be resolved | None | `GEN-1` fails closed | Platform Engineering | Fix the event inputs | Any occurrence |
| Oversized or malformed input, oversized fetch | None | Rejected or job times out; fails closed | PR author | Reduce input | Cap reached |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Gate pass on `main` | 100% | `plan-review-main-check` on every push to `main`; it is a watched signal, not a required check | A red push run is a defect to repair by a new record or fix; the owner watches it | GitHub Actions |
| Mutation coverage | Every rule ID has a failing test | Pytest count | A rule with no test | CI log |
| Second-reviewer coverage | Every governed PR since closure had an approval by a non-author | `gh pr list` read at `D.RRG.6` | A governed merge without it | Evidence file |
| Protection still as closed | The `EG.RRG.1` settings still hold | Dated `gh api` read of branch protection after the closing row, after `D.RRG.6` and at least weekly while the exceptions run (the default `gh` identity is an admin and could change it) | Any difference | Evidence file |

No cluster metrics apply.

## 11. Security and Privacy

- Authentication and authorization: the gate grants nothing. Branch protection and
  CODEOWNERS changes are owner actions; each `.github/` change needs the owner's
  typed message naming the branch, file and push.
- Tenant isolation: not applicable; no tenant data is read.
- Network and workload identity: the workflow has `contents: read`, no secret, no
  cache; only fetch steps use the network, with a read-only job token passed to one
  command at a time.
- Secrets: none read or written.
- Data: records hold identifiers, paths, object ids, session labels, costs and
  timestamps only; unknown fields are rejected.
- Abuse controls: strict YAML loader, size caps, repository-relative paths, `-z`
  name parsing against fixed patterns, git object names validated as 40 hex, branch
  names validated by pattern, no pull request text as input, no shell interpolation
  of event strings, base ref and edited-base fact via environment variables.
- Audit and custody: append-only records in Git, `RG-7`, `RG-10` and `RG-13` as
  integrity checks.

## 12. Migration and Compatibility

- Order: `D.RRG.1` and `D.RRG.2` first; `D.RRG.3`; `D.RRG.7` (shell, required
  check, live tests, security review); `D.RRG.8`; then `D.RRG.4`, `D.RRG.5` and
  `D.RRG.6`.
- Mixed-version behaviour: the gate covers only this plan's gated paths; other
  plans and 3.x plans are untouched.
- No database or API change; no backfill; each pull request reverts cleanly
  (rollback of the workflow follows Section 14.2).

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.RRG.1 | Independent ownership review is required and enforced for every governed path, the second account is held independently, and the result is independently reviewed | D.RRG.1 | Coded | Dated `gh api repos/{owner}/{repo}/branches/main/protection`, `.../rulesets`, `.../rules/branches/main` and `.../codeowners/errors`; the effective owners (last matching CODEOWNERS pattern) of every Section 8.1.1 path; a throwaway PR by the authoring account on a governed path read with `gh pr view --json reviewDecision,mergeStateStatus` before and after the second account approves and after a further push; the U4 result read from the `EG.RRG.7` evidence | live_runtime | Classic protection shows `require_code_owner_reviews: true`, `required_approving_review_count` at least 1, `dismiss_stale_reviews: true`, `enforce_admins: true`, force pushes and deletions off; the rulesets endpoints show no ruleset with a bypass actor that includes the authoring account; every Section 8.1.1 path has effective owners that include the second account and the deputy; zero CODEOWNERS errors; the unapproved PR is `REVIEW_REQUIRED`/`BLOCKED`; after approval `CLEAN`; after a further push the approval is dismissed; the U4 outcome in the `EG.RRG.7` evidence is a pass or a compensated pass (`RG-14(b)` in place and tested), otherwise this gate is `FAIL`; the owner's attestation (recorded, no personal names) states the second account is held by a person other than the authoring human and that no agent session can use its credentials. If any condition fails the result is `LAPSE`, never a pass. Minimum independence tier 4 (an accountable human) | Dated API outputs, PR number, JSON, owner attestation reference, owner authorization reference for the CODEOWNERS push | Branch protection, CODEOWNERS or account change | `PENDING` |
| EG.RRG.2 | Every deterministic Section 9, 9.1, 9.2, 14, 18 rule maps to one contract rule ID, every non-deterministic one is a reviewer duty, the governed-path list is present, and the gated map is complete | D.RRG.2 | Specified | Static review of the contract against the standard and Section 8.4; `RG-11` run on the real contract | static | Zero unmapped rules; map covers every gated path; list of Section 8.1.1 present. Minimum independence tier 2 | `docs/governance/review-record-gate-contract.md` | Standard or contract change | `PENDING` |
| EG.RRG.3 | The required-check hardening specification was attacked by an independent SecOps reviewer and no material finding is open | D.RRG.3 | None | Review record per Section 9; ancestry check `git merge-base --is-ancestor` of the review merge commit against the first `D.RRG.7` candidate (commit dates are not used) | static | Every attack, result and residual risk recorded; zero open material findings; the SecOps role named (human unless the owner records otherwise); ancestry holds. Minimum independence tier 2 | `docs/evidence/review-record-gate/security-review-hardening-spec-<UTC date>.md` | Any hardening change | `PENDING` |
| EG.RRG.4 | The validator accepts clean chains and rejects a mutation of each rule, and was started only after the hardening gates closed | D.RRG.4 | Coded | `python3 -m pytest -q tests/test_lint_review_records.py tests/test_codeowners_review_gate.py`; `git merge-base --is-ancestor` of the merge commits of `EG.RRG.3` and `EG.RRG.7` evidence against the first `D.RRG.4` candidate | unit | Baseline passes; one failing mutation per rule `GEN-1`, `RG-1` to `RG-11`, `RG-13` and `RG-15`, each citing its ID; the three-loop, force-push, abandon-and-reopen, rename, mode-only, plan-revised, two-evidence-PRs, main-bytes (with a repair evidence PR passing), void (defect mid-loop, defect after the loop passed, `RG-15` failure, void of a valid record, cap reset attempt), import, map-gap and shadowed-CODEOWNERS fixtures behave as Sections 8.2 and 8.4 state; a passing record with `different_model_from_builder: false` or a reused final-pass session is rejected; ancestry holds. Minimum independence tier 1 | Pytest output at the merged SHA | Validator or contract change | `PENDING` |
| EG.RRG.5 | The full gate gates a gated PR without a record, cannot be replaced by a PR, runs on every PR to `main`, and the required check holds | D.RRG.5 | Coded | CI runs on a mutation branch and the merged SHA; the validator over every record on `main`; the `EG.RRG.7` grep list run again on the final workflow; dated read of `required_status_checks` | integration | Red on each mutation and on the unrecorded gated PR, green after the record; every grep holds; `plan-review-gate` listed as required with the GitHub Actions source (`UNKNOWN` until read; an owner action); `plan-review-main-check` is not required. Minimum independence tier 1 | CI links, validator output, API output, owner authorization references | Workflow or branch protection change | `PENDING` |
| EG.RRG.6 | An independent reviewer and security reviewer attacked the validator and the full workflow and no material finding is open | D.RRG.6 | None | Review record per Section 9 | static | Every attack, result and residual risk recorded; zero open material findings. Minimum independence tier 2 | `docs/evidence/review-record-gate/review-rrg-<UTC date>.md` | Any validator or workflow change after the review | `PENDING` |
| EG.RRG.7 | The hardened shell rejects the U1 to U5 routes in tests and in live runs, the required check holds, and the implementation was independently security-reviewed before the validator was built | D.RRG.7 | Coded | CI on a mutation branch and the merged SHA; mutation tests per `GEN-1`, `RG-12` and `RG-14`; grep of the workflow for: triggers exactly `pull_request_target` (with `branches: [main]` and the types of Section 8.3 including `edited`) and `push` on `main`, no `workflow_dispatch`, no `paths:`, no `if:` beyond the event type, workflow `permissions: contents: read` and no job-level `statuses`/`checks`/`write-all`, no `secrets.`, no cache action, `persist-credentials: false`, `timeout-minutes`, venv `python -I`, `--main-sha`/`--base`/`--head` on every validator call, `uses:` pinned to full SHAs, no PR checkout, no `github.event.*` inside `run:` except the integer/SHA allow-list, base ref and edited-base fact only through environment variables; the live tests of Section 8.3 layer 6 (U1 two variants, U2, U3 workflow token and user token, U5 cross-branch, U4 procedure); the default workflow permission read as `read` and kept; the required check's source bound to app 15368; the attach-to-head observation; dated `required_status_checks` read | integration | Red on each mutation and on the unrecorded gated PR; green on a clean test pull request; every grep holds; the live test pull requests show blocked merge in every case, otherwise the result is `FAIL` and `D.RRG.7` reopens; U4 follows the single rule of Section 8.3 (pass, or compensated pass with `RG-14(b)` tested, else `FAIL`); `plan-review-gate` is required with source app 15368 (dated read, `UNKNOWN` until read; an owner action); independent security review of the implementation complete with zero open material findings. Minimum independence tier 2; the SecOps reviewer in the named role (human unless the owner records otherwise, `OD-B2`) | CI links, live test PR numbers and JSON, API output, security review file, owner authorization references | Workflow, script or branch protection change | `PENDING` |
| EG.RRG.8 | The owner's final approval of the exception C closure is recorded in the ledger, after `EG.RRG.1`, `EG.RRG.3` and `EG.RRG.7` | D.RRG.8 | None | Static check of the evidence file against the merged ledger row; a dated `gh api .../branches/main/protection` re-read no older than 7 days before the row merges | static | The row is merged by the owner, names the SecOps reviewer role, and references the `EG.RRG.1`, `EG.RRG.3`, `EG.RRG.7` results; the re-read still shows the `EG.RRG.1` settings. The later re-reads (Section 10) are a control, not part of this gate. Minimum independence tier 4 | Evidence file, ledger row reference, dated read | Any change to the gates above or to branch protection | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, an escaped invalid input, a missing code owner, a blocked
repository because the second reviewer is unavailable, or a failed U1 to U5 test.
The repository owner authorizes any rollback.

### 14.2 Application and GitOps Reversal

The workflow once `plan-review-gate` is a required check: a plain revert cannot
merge, because the revert deletes the workflow, the required context never reports
and `enforce_admins: true` stops the owner overriding. Order, all owner actions:
(1) if exception A2 has ended, the owner merges a new ledger exception row first;
(2) the owner removes the required check from branch protection; (3) the revert
pull request merges; (4) the owner records in the evidence file whether protection
was kept or restored. A fix-forward after a false reject uses steps 2 and 4, and
the records loop for the fixed gated bytes is run and merged (evidence pull
requests are not blocked by `RG-10`) before the check is restored, so no gated
bytes on `main` are left without a covering record. Once `D.RRG.5` is required, a
revert of `D.RRG.2` to `D.RRG.4` is not a normal revert either: the reverted bytes
match no latest passing record, so `RG-9` is red on that pull request; use the same
owner-first order, or run a review loop of the reverted bytes first. Before
`D.RRG.5` is required, those reverts are normal. `D.RRG.1` rollback: the owner
restores the earlier branch protection and the CODEOWNERS pull request reverts; this
re-opens exception C and needs a ledger row. An agent changes none of these
settings.

### 14.3 Database and Data Handling

None. A record merged by mistake is corrected by a void or a new record; history
keeps the original.

### 14.4 Event, Workflow, and Object Handling

None. Runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the remaining validators pass on
the reverted tree, and a dated read of branch protection shows which required
contexts remain.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| OD-B1 Exception C is not closed by 2026-12-11 | High | Primary deliverables `D.RRG.1`, `D.RRG.3`, `D.RRG.7`, `D.RRG.8`; schedule with last safe dates and early triggers B1 to B10; checkpoint 2026-11-20; extension row proposed at once on a miss | Repository owner | 2026-12-11 | `D.RRG.1`, `D.RRG.3`, `D.RRG.7`, `D.RRG.8` |
| OD-B2 Owner decisions for `D.RRG.1`: the second reviewer and a named deputy; the SecOps reviewer role `<SecOps reviewer handle, owner to fill>` and whether it must be human; whether the second reviewer may also be the SecOps reviewer; the operational cost of one approval on every pull request; break-glass policy; whether further adapters belong in Section 8.1.1 | High | Owner reads the settings page; options recorded in the evidence file | Repository owner | 2026-10-26 | `D.RRG.1` |
| OD-B3 "Unapproved state": the owner's wording cannot be implemented by a validator that only reads a repository, and its end event differs from O82's | Medium | The draft row offers an honest alternative; the planner edits no ledger | Repository owner | Before 2026-11-20 | Owner decision |
| OD-B4 The consolidated draft row O86 is not merged; relayed decisions bind only through a ledger row | Medium | Authority `DOCUMENTED` only | Repository owner | Before plan approval | Owner action |
| OD-B5 Typed authorizations for `.github/` pushes: `.github/CODEOWNERS` (`D.RRG.1`), `.github/workflows/plan-review-gate.yml` (`D.RRG.7`, `D.RRG.5`, each push of a differing candidate), each U1 to U5 live-test branch and its file, and the U3 user-token status post (a write to a shared system) | High | Each waits for a typed message naming branch, exact file and push | Repository owner | At each | Owner action |
| OD-B6 Setting `plan-review-gate` as the required check (only it) with source app 15368, keeping the default workflow permission `read`, reading ruleset options, and the final approval row (`D.RRG.8`) | High | Owner action after a green run on a clean test pull request and red runs on mutation test pull requests | Repository owner | At `D.RRG.7`, `D.RRG.8` | Owner action |
| U1, U2, U3, U4, U5 stay `UNCONFIRMED` (security area, Tier A) until the live tests in `D.RRG.7`; U1 to U4 are acknowledged in chat (relayed) and in the draft row; U5 is pending the owner's acknowledgement | Medium | `RG-12`, `RG-14`, single producer path, `dismiss_stale_reviews`, independent code-owner review after `D.RRG.1`, independent SecOps review before `D.RRG.4`, live tests | Repository owner | 2026-11-27 | `D.RRG.3`, `D.RRG.7` |
| U5 structural controls (a dedicated App as check source, or a push ruleset restricting `.github/workflows/**`) may be unavailable; the App route adds a secret and is a Section 12 trigger | Medium | Live test; if GitHub accepts a cross-branch post, `D.RRG.7` reopens and the owner extends or revises the plan | Repository owner | 2026-11-27 | `D.RRG.7` |
| The default `gh` identity of agent sessions is a repository admin and can change the protection that `EG.RRG.1` reads; only `AGENTS.md` forbids it | Medium | Dated re-reads (Section 10); owner decision whether to accept | Repository owner | Ongoing | Owner decision |
| After `D.RRG.1` one approval is required on every PR, including rollback PRs and ledger rows; an absent second reviewer needs the named deputy, otherwise the owner lowers protection first, which reopens exception C | Medium | Deputy named in CODEOWNERS; stated order | Repository owner | At `D.RRG.1` | `D.RRG.1` |
| Under `strict: false` two separately green PRs for one deliverable can combine on `main` into bytes no one reviewed; `RG-10` is a non-required push signal, not enforcement; strict mode was rejected 2026-10-05 | Medium | R8 (owner reruns before merging), one code PR at a time per deliverable, the `RG-10` push job watched by the owner | Reviewer, owner | Until strict mode is chosen | Deferred |
| `RG-12(c)`: the permission parse is exact (default workflow permission is `read`, `VERIFIED`); only the API-path text check is heuristic; the check source binding to app 15368 is an owner action | Low | Owner action; stated residual | Repository owner | `D.RRG.7` | Owner action |
| Reviewer freshness, different model and session truthfulness cannot be proved by a script | Medium | Reviewer duties R1 to R4 | Repository owner | Until a verifiable identity source exists | Deferred |
| The exception A gap (rules outside Sections 6, 9, 11, 14, 18) and the review-loop rules for every other 4.x packet | Medium | Scoped exceptions in the proposed row O86, expiry 2027-01-31 or a 4.1.0 change; the 2027-01-15 A2 extension date is the planner's suggestion | Repository owner | 2027-01-31 | Deferred |
| Semantic interaction of separately reviewed PRs with no byte conflict | Low | Reviewer duty R7 | Reviewer | First real use | Deferred |
| PR-head tests are not run in CI (only the reviewer's `tests_run`); an optional non-gating `pull_request` signal could be added later | Low | `main`-copy tests run on every push | Platform Engineering | Deferred | Deferred |
| Supply chain of pinned `pyyaml` and third-party actions | Low | SHA pins; `--require-hashes` option reviewed at `D.RRG.3` | Platform Engineering | `D.RRG.3` | `D.RRG.3` |
| The strict loader rejects YAML anchors, so a later workflow using one is rejected repository-wide by `RG-12` (fail-closed, applied to every pull request that changes a workflow) | Low | The contract scans existing workflows once; an allowlist entry or rewrite | Platform Engineering | `D.RRG.2` | `D.RRG.2` |
| Later maintenance of a gated validator needs a new review loop | Low | Stated in Section 8.2 | Repository owner | First change | Deferred |
| Branch protection settings are `UNKNOWN` until `EG.RRG.1` reads them | Medium | Not relied on | Repository owner | Before `D.RRG.1` | `D.RRG.1` |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.RRG.1 to D.RRG.8, EG.RRG.1 to EG.RRG.8 | 4 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
