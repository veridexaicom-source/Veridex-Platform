# Tier 2 plan review, pass 2: VERIDEX-REVIEW-RECORD-GATE (Plan B)

| Field | Value |
| --- | --- |
| Reviewed | Branch `plan-va-split`, commit `e75926a6` (plan revision 2, `DRAFT`, Tier A): `docs/governance/review-record-gate-plan.md` and `docs/governance/review-record-gate-plan-id-registry.yaml`. Also the draft row `docs/evidence/review-record-gate-plan/proposed-ledger-row-o85-draft.md`, added by the branch tip `9e53ede5` (`git rev-parse origin/plan-va-split`; `e75926a6` is its ancestor; the tip changes only that file) |
| Base | `origin/main` at `d643602e` (rows O82 and O83). Proposed row O84 read from branch `docs/ledger-o84-va1-split`; pull request #687 is `OPEN` (`gh pr view 687`, 2026-10-19) |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review (standard Section 9.1). Pass 2 of 5 for Plan B |
| Count note | The fresh count rests on the split in O84, which is not merged. If it never merges, the closed packet's cap applies (plan line 19 says so) |
| Independence | Fresh Claude Code subagent session, model `claude-opus-5-5`. I did not write Plan B and took no part in pass 1 or in the closed packet's passes. Those sessions probably used the same model family, so Tier 1 holds and Tier 2 is not proven |
| Date | 2026-10-19 (live reads at 2026-10-19T15:57:29Z) |
| Verdict | **CHANGES REQUESTED.** 2 material findings (both Medium), 1 new `UNCONFIRMED` security-area finding (U4) plus U1 to U3 still open, 17 non-material findings |

Scope. From `origin/main`: `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 6, 9, 9.1, 9.2, 11, 13.1, 14, 15, 18, 19, 20; gate-ledger rows O47, O82, O83; `.github/CODEOWNERS`; the triggers and permissions of every workflow under `.github/workflows/`. Also O84 on its branch, the pass 1 report for Plan B, and the five closed-packet reports.

Live reads were standing `gh` reads only. I used no credential, made no `gh` write, made no `.github/` change, opened or commented on no pull request, and changed no repository file except this report.

## Mechanical checks (throwaway worktree of `e75926a6`, since removed)

| Check | Result |
| --- | --- |
| `lint-plan-template.py --require-canonical <plan>` | Pass (exit 0) |
| `lint-plan-integrity.py <plan>` | Pass (exit 0) |
| `check-agent-contract.py` | Pass (exit 0) |
| `check-build-phase-adapters.py --strict` | Pass (exit 0) |
| Registry cross-check (PyYAML `safe_load`, fenced code stripped) | 16 entries, 0 duplicates, all `active`, all claimed by the plan. D and EG are each contiguous 1 to 8. Cited but not registered: none. Registered but not cited: none. No other scope cited |
| Registry diff `9c2593c3..e75926a6` | Four titles reworded (`D.RRG.3`, `D.RRG.5`, `EG.RRG.3`, `EG.RRG.5`); four entries appended (`D.RRG.7`, `D.RRG.8`, `EG.RRG.7`, `EG.RRG.8`). See focus 5 |

## Live state read (standing reads, 2026-10-19T15:57:29Z)

`VERIFIED` with `gh api`:

- `branches/main/protection`: `strict: false`; 9 required checks, all bound to app 15368; `required_approving_review_count: 0`; `require_code_owner_reviews: false`; `dismiss_stale_reviews: true`; `require_last_push_approval: false`; `enforce_admins: true`; force pushes and deletions off.
- `rulesets` and `rules/branches/main`: both `[]`.
- `actions/permissions/workflow`: `default_workflow_permissions: "read"`, `can_approve_pull_request_reviews: false`. **The plan calls both `UNKNOWN`.**
- Repository: owner type `User`, private, merge, squash and rebase all allowed. **The default `gh` identity that agent sessions use has `admin: true`.**
- `gh pr list --head plan-va-split --state all`: no pull request for this branch.

Workflows on `main` (`VERIFIED`, `git show origin/main:.github/workflows/*`): every workflow sets top-level `permissions: contents: read`. Only push-limited jobs add `packages: write`, and one scheduled workflow adds `issues: write`. No job `name:` uses `${{`, no workflow uses `matrix:`, and none calls a local reusable workflow. So no existing workflow gives PR code a token that can post a status.

## Local fixtures (scratchpad, since removed)

| Test | Observed |
| --- | --- |
| T1: PyYAML `safe_load` of a job with `name: plan-review-gate` and then `name: harmless`, plus a job using `<<: {name: plan-review-gate}` | The duplicate key gives `harmless` (last one wins). The merge key gives `plan-review-gate`. The key `on` becomes `True` |
| T2: git, non-strict merge of two separately reviewed branches | Base has `s/f`, `s/g`. Branch A changes `f`, branch B changes `g`. After merging both, the tree has `{f_A, g_B}`, which matches neither A's snapshot `{f_A, g_0}` nor B's `{f_0, g_B}` |

## Closure check of earlier findings

### Plan B pass 1

| Finding | Result at `e75926a6` |
| --- | --- |
| M1 `EG.RRG.1` passes without independence | **Closed.** (a) Second-account eligibility is an owner attestation at minimum tier 4. (b) Section 8.1.1 lists the governed paths; I checked its "Covered now" column line by line against `origin/main` CODEOWNERS, and it is right. The check-agent-contract manifest sits under `docs/governance/`, so it is covered. (c) The threshold now pins `dismiss_stale_reviews`, `enforce_admins`, no bypass actor, and reads the rulesets endpoints. New gap: U4 (retarget after approval) |
| M2 `RG-12` misses expression- or matrix-named jobs | **Closed.** RG-12 (a) and (b) cover matrix values and any `${{` in a job name. A gated-path PR that also changes another workflow fails. Both variants are in the live test. Wording gap: N5 (does the protected file exempt itself?) |
| M3 `RG-10` blocks its own repair | **Closed.** RG-10 runs in the push job only. An evidence PR is judged by RG-8, so a repair can merge. 14.2 runs the records loop before the check is restored. Cost: N17 |
| M4 no repair for a bad hand-written record | **Not closed in the rules.** The `void` record is defined in Section 8.2 prose, but RG-1 and RG-8 as written still reject every possible next record (P2-M2) |
| M5 A2 ends before Section 11 is met | **Closed.** A2 ends only when `EG.RRG.5` and `EG.RRG.7` have both passed, in the plan, in the sibling plan and in the draft row |
| U1, U2, U3 | **Hardened, still `UNCONFIRMED`.** U2: `branches: [main]`, the `edited` type, and RG-14 with the base ref passed through `env`. U3: RG-12(c) plus layer 4. All three wait for the live tests. The owner's acknowledgement is only in unmerged drafts (O84, O85) |
| NB-1 three-dot diff | Closed (line 463) |
| NB-2 authenticated fetch | Closed (per-step `http.extraheader`, `persist-credentials: false`) |
| NB-3 venv and `-I` | Closed |
| NB-4 only `plan-review-gate` required | Closed (Section 8.3, Section 10, `EG.RRG.5`) |
| NB-5 minimum tiers | Closed (every Exit Gate states one) |
| NB-6 "unapproved" end event | Closed. The draft row flags it and offers two options |
| NB-7 gated deliverables listed | Closed, with one omission: `D.RRG.4` (N8) |
| NB-8 authorization per push | Closed (Section 6 note, OD-B5) |
| NB-9 YAML `on` | Closed. Related gap: N4 (duplicate keys) |
| NB-10 second-reviewer wait | **Partly closed.** It is budgeted only in B9 to B12. Protection is set at B5, and the budget makes B10 infeasible (P2-M1) |
| NB-11 ancestry instead of dates | Closed |
| NB-12 PR-head tests not in CI | Disclosed as Low. Accepted |
| NB-13 count if O84 never merges | Closed (line 19) |

### Closed packet (passes 1 to 5)

Re-checked against revision 2:

- **Still closed:**
  - F2/G6, the CODEOWNERS claim (now the stronger 8.1.1).
  - G1, records outside the PR description.
  - G2, opt-in by presence (no `paths:`, no `if:`).
  - G5 and F5, no silent base or skip flag (GEN-1).
  - G8, PR text in `run:`. `edited` adds a title or body event, but no event string reaches `run:`.
  - H1, force-push.
  - H3, a computable trigger set.
  - M1, renames.
  - P1, the gate runs PR code.
  - P2, staleness at current `main`.
  - P3, concurrent evidence PRs.
  - P5, map completeness.
  - P7, rollback order.
  - Q1, rebase on O82.
  - Q2, structural loop closure.
  - Q3, acknowledgement before the PR.
  - NB1/NB2 (pass 5), one `MAIN_SHA`.
- **G3 and H2, count reset:** still closed for the stop-label and new-PR routes. The new `void` record brings back a form of loop restart. Section 8.2 says the loop "restarts as a new loop", with only an existence-checked `owner_reason_ref` (part of P2-M2).
- **H4, repository-wide procedure:** still closed for documents. Note that `D.RRG.1` makes one approval mandatory on every PR in the repository, which is an owner setting with repository-wide effect (N7).
- **NB5 (pass 5), RG-10 is one-shot:** now state-based, so it stays red. It is still a watched, non-required signal (N17).

## Answers to the focus items

### 1. Does Plan B close exception C?

**Honest split: mostly yes.** The plan says plainly that code cannot supply independence. The closing acts are the owner's: a second person and a branch-protection setting. Code supplies only the CODEOWNERS content test, which runs after the merge in the push job, and dated reads. The account-holder test is an owner attestation at tier 4. That is a fair named alternative validation under standard Section 20, because no script can prove who holds an account.

**Single-account limit, understated.** The default `gh` identity of every agent session has admin rights (`VERIFIED`). Any agent session can technically remove the protection that `EG.RRG.1` reads; only `AGENTS.md` forbids it. After `D.RRG.6`, nothing reads the protection again. This is disclosed nowhere as a residual (N1).

**Is the gap really closed, or only described?** `EG.RRG.1` (live blocked-merge test, dated reads, attestation) would really close the Section 11 gap at the time of the read. Under the owner's route, though, exception C counts as closed only at `D.RRG.8`. `D.RRG.8` depends on `D.RRG.6`, which depends on `D.RRG.4` and `D.RRG.5`: the "second" objective. So the primary outcome rests on the secondary chain and on GitHub's answers to the live U tests. Lapse handling covers only `D.RRG.1` and `D.RRG.7` (P2-M1).

**Schedule:**
- **Before the 11-20 checkpoint.** It is feasible only if every Tier A loop passes almost at once. B4 to B5 gives three days (11-10 Tue to 11-13 Fri) to build `D.RRG.7`, run its full Tier A loop and security pass, and get typed authorization for each push.
- **After the checkpoint.** Using the plan's own budget of up to 2 days per governed PR, B9 to B10 (11-30 to 12-03) cannot hold one evidence PR and one code PR for `D.RRG.5`. The stated "two days of slack" is consumed by a single material finding in any later loop.
- **If the second reviewer is not available by 10-26:** nothing triggers until the 11-20 checkpoint. Work up to `D.RRG.7` can go on, because protection is not yet set. At 11-20 the planner proposes an extension or lapse-handling row, three weeks before expiry. That is acceptable, but an earlier trigger at B1 or B3 would be cheaper.

**Lapse.** O82 makes the lapse automatic. The plan proposes rows only at 11-20 and 12-04, for `D.RRG.1`. Nothing covers a slip of `D.RRG.4`, `D.RRG.5`, `D.RRG.6` or `D.RRG.8`, or a failed live U test, which by the plan's own rules blocks `D.RRG.4` and therefore `D.RRG.8` (P2-M1).

### 2. The hardened gate

**Holds:**
- **Trigger.** `pull_request_target` is correct: the workflow comes from `main` (`DOCUMENTED`), and nothing from the PR is checked out or run. `branches: [main]`, the `edited` type and RG-14 close the U2 route at the gate level, pending the live test.
- **Token and inputs.** Permissions are workflow-level `contents: read`, with no secret, no cache and no `workflow_dispatch`. `github.event.*` values in `run:` are limited to integers and SHAs, and the base ref arrives only through `env`.
- **Authenticated fetch.** Each fetch passes the token for that one command only. The token is masked, and no PR code runs that could read `/proc`.
- **Ref names.** They are validated twice. A name git rejects, such as `a..b` or a trailing `.lock`, fails closed.
- **Git parsing.** `-z`, `--no-renames`, the mode rule (no `120000` symlinks, no `160000` gitlinks) and fixed patterns all hold. A case-variant path is a different, ungated, never-run file on the Linux runner.
- **Diff base.** If the event's `base.sha` is stale against `MAIN_SHA`, the three-dot diff fails closed and never fails open.
- **Fork PRs.** They run the base workflow with a read token, and candidates are fetched from `origin` only.
- **Existing workflows.** None gives PR code a writing token, and the default workflow permission is `read` (`VERIFIED`). U3 therefore needs an *added* workflow that requests `statuses: write` or `checks: write` in YAML. RG-12(c) parses those permissions exactly; only the "API path text" part is heuristic. RG-12(c) is stronger than the plan says (N2).
- **First-merge bootstrap.** It is honestly review-enforced.

**Weak points:**
- **Source binding.** `EG.RRG.7` does not require the check's source to be app 15368, although `EG.RRG.5` does. With "any source", a status posted with the shared account's own token would satisfy it, and the U3 live test does not try that route (N3).
- **YAML loading.** RG-12 loads workflows with `safe_load`, so a duplicate key yields the last value (T1). If GitHub read the first value, a duplicate `name:` would evade RG-12(a). I believe GitHub rejects duplicate keys ("is already defined"), but that is `ASSUMED`. The strict loader already used for records should be used here too (N4).
- **The protected file itself.** RG-12(a) as written also applies to the protected file when `D.RRG.5` changes it (N5).
- **Approvals.** U4: the plan hardens the check against a retarget, but not the code-owner approval (see the findings table).
- **Required-check binding.** It remains an owner read. Rulesets requiring a workflow are probably unavailable on a user-owned repository (`DOCUMENTED` in the plan, not checked by me beyond `rulesets: []`).

### 3. The record chain

**Holds:**
- **Force-push.** It forces a `full` pass.
- **Concurrent evidence PRs.** They collide on one path (add/add).
- **Merge method.** Squash, rebase and merge commits are compared by bytes.
- **Deletion.** Removing a gated file shows in the snapshot. Removing a record fails RG-7, and a PR made only of record deletions fails RG-8.
- **Owner-reason references.** They are existence-only, disclosed as R6.

**RG-10 in the push job only.** A PR cannot merge unreviewed gated bytes by itself, because RG-9 needs head equal to a passing record. Two separately green PRs for one deliverable can still combine on `main` into bytes nobody reviewed (T2), because `strict: false` keeps a stale green. Only R8 (the owner reruns before merging) and the intent of one code PR at a time prevent it. The red push run that follows is not enforceable: it blocks nothing and pages no one, and the owner "watches it". Section 15 calls this "semantic interaction", Low. It is in fact a byte-level Section 18 gap (N17).

**Void records (RG-13).**
- *Can an author use a void to erase a valid unfavourable pass?* Not directly: RG-13 rejects a void of a valid record.
- *Can a record be made invalid on purpose?* Yes, indirectly. RG-1 (registry status), RG-4 (ADR path) and RG-5 (a "Section 15 row") resolve against *current* `main`. A later plan or registry change can therefore make a valid merged record invalid, and so voidable (N9).
- *What authorizes a void?* An `owner_reason_ref` checked for existence only. Any `O<n>` row resolves.
- *How is it bound to the owner?* Only by convention (the owner merges evidence PRs) and, after `D.RRG.1`, by the second reviewer's approval of the records directory.
- *What does a void do to the count?* Section 8.2 says the loop "restarts as a new loop", which resets the five-pass cap. Whether voided passes count toward RG-4 and RG-6 is unstated.
- *Does the repair work as written?* No. RG-1 and RG-8 contradict the prose, so the repair cannot work as the rules are written (P2-M2).

### 4. Standard conformance and Governing Decisions

**Conformant:**
- **Section 6.** The registry, scope, contiguity and citations are clean.
- **Section 9.** There are minimum tiers, the cap of 5 is per the Section 9 default, and the Agent-Team profile is correctly opted out.
- **Section 11.** Every rule has a mutation test.
- **Section 13.1.** The plan declares 4.0.0, which is `ACTIVE` (`VERIFIED`, O82).
- **Section 18.** The acknowledgement comes before any PR, by flow. No PR for this branch exists (`VERIFIED`). The plan should say its own PR waits for the acknowledgement row (N13).
- **Repository-wide procedure.** No new normative document procedure is added.
- **Governing Decisions.** No ledger edit is made. The draft row is clearly labelled a proposal, and agents never merge it.

**The draft row's honesty:**
- **"Unapproved" definition.** Flag 1 is correct on all three points:
  - Option 1 ends at a "formal re-approval sequence", while O82 ends it "until a valid independent review is completed".
  - CI cannot block a "deployment".
  - Blocking every PR that relies on the standard would block the re-approval PRs, with `enforce_admins: true`.
  Option 2 keeps O82's end event and stays within what a read-only validator can do.
- **Exception A successor coverage.** It is complete by construction: A3 is "every other deterministic rule" of Sections 6, 9, 11, 14, 18. After A2 ends, though, any deterministic gated-chain rule the validator does not implement falls under nothing (N11).
- **The 2027-01-31 date.** It is honestly marked as the planner's proposal, approved by the owner in a relayed message. It extends part of the Section 11 "before `ACTIVE`" duty past O82's 2026-12-11. That is the owner's call.
- **Text that exceeds the owner's decision.** Item (1) extends O84's U1 position ("a security violation and is rejected") to U2 and U3, and lists the hardening "Plan B owes" in the owner's row (N14). `EG.RRG.7` requires a *human* SecOps reviewer, which the relayed decision does not say (N16).

### 5. Consistency, Exit Gates, rollback

**Sound:**
- **Agreement.** The sixteen sections broadly agree.
- **Exit Gates.** Every one is falsifiable, with a command and a threshold. `EG.RRG.1` says `LAPSE`, never pass.
- **Rollback 14.2.** The order is correct with `enforce_admins: true`: a ledger row if A2 has ended, then remove the required check, then revert, then record. Fix-forward now runs the records loop before the check is restored.

**Inconsistencies:**
- **Primary depends on secondary.** The Section 1 primary/secondary split contradicts the `D.RRG.8` dependencies (P2-M1).
- **Void rules.** RG-1 and RG-8 contradict Section 8.2 (P2-M2).
- **`D.RRG.7` closure.** Its condition allows "failure recorded and acted on", while `EG.RRG.7` says `FAIL` (N6).
- **Approval count.** OD-B2 asks about zero approvals, while `EG.RRG.1` requires at least one (N7).
- **Bootstrap.** The list omits `D.RRG.4` (N8).
- **Rollback when the second reviewer is away.** One approval on every PR means the 14.2 PRs (ledger row, revert) also need the second reviewer. If that person is unavailable, the owner must first lower protection, which reopens exception C. This is not stated (N7).

**Registry titles.** The four reworded titles belong to entries that are not yet on `main`, so no published identifier changed, and Section 6 is not breached. The meaning of `EG.RRG.5` did move: the U1 live test moved to `EG.RRG.7`. The pass 1 report's references to "`EG.RRG.5` live U1 test" now point to a different assertion. This does not matter for conformance. Once the registry merges, titles are append-only in spirit, so record a correction row instead of rewording (N15).

### 6. Owner decisions versus planner defects

**Owner decisions:**
- Who holds the second account, and whether the same person may also be the SecOps reviewer.
- Whether the SecOps reviewer must be human.
- **Whether exception C closes at `EG.RRG.1` + `EG.RRG.3` + `EG.RRG.7` (the "gate mechanics and CI hardening"), or only after `D.RRG.6` (the validator review).** The relayed text calls `D.RRG.4` "the final compliance check relied on to close exception C". That reading decides whether the critical path includes the whole secondary chain (P2-M1).
- The "unapproved" option.
- The 2027-01-31 date.
- Acknowledging U1 to U4 in the ledger.
- Every `.github/` push authorization and every live test.
- The required-check source and the default workflow permission. It is `read` today: keep it.
- Whether to accept the admin-identity residual (N1).
- A contingency if a live U test fails, such as a check posted by a dedicated GitHub App with its own app ID (adds a secret; an owner trade-off).

**Planner defects:** P2-M1 (missing failure mode and trigger, and the internal contradiction), P2-M2, and N2 to N17.

## Findings

| # | Sev | Finding | Evidence (label) | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| P2-M1 | Medium | **Exception C's closing event has no lapse handling, and depends on the "second" objective.**<br>**What the plan says.** Section 1 calls `D.RRG.1`, `D.RRG.7`, `D.RRG.8` primary and `D.RRG.2` to `D.RRG.6` "second". But `D.RRG.8` (the owner's closing row; closure condition "merged … before 2026-12-11") depends on `D.RRG.6`, which depends on `D.RRG.4` and `D.RRG.5`. Lapse handling covers only `D.RRG.1` (last-safe 12-04) and `D.RRG.1`/`D.RRG.7` at the 11-20 checkpoint (Section 9 row 2; B8).<br>**Step trace, using the plan's own budget of up to 2 days per governed PR:** (1) `D.RRG.4` merges 11-30 (B9). (2) `D.RRG.5` is a gated Tier A deliverable: at least one passing full-pass record merged by an evidence PR (up to 2 days, 12-02), then the code PR (up to 2 days, 12-04), each push needing a typed authorization. B10 says 12-03, so the slot is already missed with zero findings. (3) `D.RRG.6` (12-08) and the `D.RRG.8` row PR (up to 2 days, needing second-reviewer approval) land at the earliest on 12-10. (4) One material finding in any `D.RRG.4`/`D.RRG.5`/`D.RRG.6` loop pushes `D.RRG.8` past 12-11. Exception C then lapses automatically (O82 item 4: "the lapse is not optional"), and the plan has proposed no row, because no trigger exists after 11-20 for these deliverables.<br>**Failed live test.** A failed live U test (EG.RRG.7 `FAIL`, line 564) blocks `D.RRG.4` and so `D.RRG.8`, with no fallback route | `VERIFIED`: plan lines 33-34, 68, 101-118, 236-241 (Depends on, closure conditions), 564-565, 716-717; O82 item (4) on `origin/main`; schedule weekdays by `date -d`. Trace re-runnable by reading those lines | (a) Ask the owner which gates the route needs. If "gate mechanics and CI hardening" means `EG.RRG.3` and `EG.RRG.7`, make `D.RRG.8` depend on `D.RRG.1`, `D.RRG.3`, `D.RRG.7`, and move `D.RRG.6` out of the closing path. (b) Either way, give every slot from B9 to B12 a last-safe date and a lapse-handling trigger, add Section 9 rows for a slip of `D.RRG.4`/`D.RRG.5`/`D.RRG.6`/`D.RRG.8` and for a failed live U test, budget the second-reviewer wait from B5 (when protection is set), and add an early trigger if B1 or B3 slips. (c) Name a contingency for a failed live test (for example a dedicated GitHub App as the check source) as an owner decision | Yes (Section 9.2: the plan omits the failure mode, and the scenario ends in the O82 lapse) |
| P2-M2 | Medium | **The `void` repair (pass 1 M4) exists in prose, but the numbered rules still reject every next record.**<br>**What the rules say.** RG-8: an evidence PR adds "exactly one new record that is the next record in the chain". RG-1: passes are contiguous from 1 inside a loop, the first pass of a loop is `full`, and loop N+1 starts "only after a record with `stop: passing` in loop N … voided records are ignored". Nothing says where a void sits, whether it counts in contiguity, or that a loop ended by a void may be followed by loop N+1. Only Section 8.2 says the loop "restarts as a new loop".<br>**Trace.** (1) Hand-written `D.RRG.2/L1-01.yaml` has an unknown key and fails RG-1. (2) The void must be the next record, `L1-02` (RG-8). (3) The next review `L1-03`: with `L1-01` ignored, loop 1 begins at `L1-02`, which is a void, not a `full` pass numbered 1. RG-1 fails. (4) `L2-01` instead: loop 1 has no `stop: passing`. RG-1 fails.<br>**Effect.** The chain is blocked for good, exactly the pass 1 M4 failure. `EG.RRG.4` requires the void fixture to behave "as Sections 8.2 and 8.4 state", which contradict each other, so the gate cannot be met as written.<br>**Cap.** The 8.2 "new loop" resets the five-pass cap (RG-4) on an existence-only `owner_reason_ref`, and the plan does not say whether voided passes count toward RG-4 or RG-6 (Section 9: count and history are cumulative; closed-packet G3/H2) | `VERIFIED`: plan lines 209-212, 381-396, 441-442, 578-585, 601-605, 621-626, 655-657, 776 at `e75926a6`. Step trace re-runnable from those lines | Write the void into the rules: (a) its file name and slot (for example `L<loop>-<NN>` as the next slot, or a separate `-void` name); (b) an explicit RG-1 clause that a loop whose only non-voided records are voids may be followed by loop N+1, and how contiguity treats voids; (c) voided passes still count toward RG-4's cap and RG-6's history, so a void never resets the count without an owner reason for that purpose; (d) bind the void's `owner_reason_ref` to a ledger row whose text names the voided record's path (checkable). Add the step (1) to (4) fixture to `EG.RRG.4` | Yes (the M4 repair is not delivered by the normative rules; `EG.RRG.4` is self-contradictory) |
| U4 | `UNCONFIRMED` (security, Tier A) | **A retarget after code-owner approval may keep the approval.**<br>**Scenario.** A PR targets a branch `x` that already contains a governed change C (for example to `AGENTS.md`, which no Plan B gate covers). The diff against `x` looks harmless, and the second reviewer approves. The author retargets the PR to `main`. If GitHub keeps the approval, C merges with "independent" approval of a different diff.<br>**Why the plan misses it.** `dismiss_stale_reviews` is documented for new commits. `EG.RRG.1` tests only "a further push dismisses the approval". RG-14 protects the check, not the review, and covers only Plan B's gated paths | `VERIFIED`: plan line 773 (test list); protection read above. GitHub's behaviour on a base change for approvals is `UNKNOWN`, and testing it needs the second account | Add "retarget after approval" to the `EG.RRG.1` live test. If GitHub keeps the approval, record an owner action or residual (for example the second reviewer re-checks the base before approving) in Section 15. Owner acknowledgement in the ledger before the plan's PR opens (Section 18) | No (needs owner acknowledgement) |
| U1-U3 | `UNCONFIRMED` (carried) | Hardened as listed in the closure check. Still undemonstrated | Plan Sections 8.3 and 15 | Keep them until the live tests. The acknowledgement binds only when a ledger row merges | No (needs owner acknowledgement) |

Non-material (none violates an Exit Gate or trust boundary as written; fix in the next revision):

| # | Finding | Evidence | Suggested change |
| --- | --- | --- | --- |
| N1 | The default `gh` identity used by agent sessions is a repository admin. It can change or remove the protection `EG.RRG.1` reads; only `AGENTS.md` forbids it. After `D.RRG.6`, nothing re-reads the protection | `VERIFIED`: `gh api repos/...` `permissions.admin: true` | Add a Section 15 residual. Add a recurring dated read (for example at each governed evidence PR, or weekly), and make `EG.RRG.8` require a read no older than its row |
| N2 | The plan calls the default workflow permissions `UNKNOWN`. They are `read`, and `can_approve_pull_request_reviews` is `false`. So RG-12(c)'s permission parse decides the workflow-token route, and only the API-text part is heuristic | `VERIFIED`: `actions/permissions/workflow` | Record the value. Add "default stays `read`" to the `EG.RRG.7` reads and narrow the Section 15 heuristic row |
| N3 | `EG.RRG.7` does not require the required check's source to be app 15368 (`EG.RRG.5` does), yet `D.RRG.4` starts on `EG.RRG.7`. The U3 live test covers only a workflow `GITHUB_TOKEN`, not a status posted with the shared account's own token | Plan lines 777, 779 | Add the app-15368 binding to `EG.RRG.7`. Add a user-token status post to the authorized live test |
| N4 | RG-12 uses `safe_load`: a duplicate key is last-wins and a merge key is resolved (T1). If GitHub's reading ever differs, RG-12(a) is evaded | T1 (`VERIFIED`); GitHub rejects duplicates (`ASSUMED`) | Load workflow files with the strict loader (reject duplicate keys, merge keys and tags, fail closed). Add a mutation test |
| N5 | RG-12(a) applies to "each `.github/workflows/*` file the diff adds or changes". `D.RRG.5` changes the protected file, which defines `plan-review-gate`. Layer 1 says "no other workflow", but RG-12 has no exemption | Plan lines 527-545, 654 | Exempt exactly `.github/workflows/plan-review-gate.yml` from (a) and (b), and add a mutation test that a copy at another path fails |
| N6 | The `D.RRG.7` closure condition allows "passed or the failure recorded and acted on". `EG.RRG.7` and the owner's reading say the tests must pass | Plan lines 61-66, 237, 779 | Use "passed" only. A failure reopens `D.RRG.7` (as line 564 says) |
| N7 | OD-B2 asks whether code-owner review works with zero approvals, but the relayed route, `D.RRG.1` and `EG.RRG.1` require at least one. With one approval on every PR, the second reviewer gates all repository work, including the 14.2 rollback PRs and ledger rows. If that person is away, the owner's first step is to lower protection, which reopens exception C | Plan lines 42-47, 143-145, 716, 773, 792-804 | Reconcile OD-B2 with the threshold. State the away-reviewer rollback order and its effect on exception C |
| N8 | The Bootstrap list omits `D.RRG.4`, whose records also come before the wired gate. "The then-available validator" does not exist for the `D.RRG.2`/`D.RRG.3`/`D.RRG.7` records | Plan lines 661-670 | Add `D.RRG.4`. Say that early records are checked by hand against the contract and then by the merged `D.RRG.4` validator before `D.RRG.5` |
| N9 | RG-1 (registry status), RG-4 (ADR path) and RG-5 (a "Section 15 row") resolve at the current `--main-sha`. An unrelated plan or registry change can turn a valid merged record invalid, which makes the chain red and the record voidable. Section 15 rows have no stable IDs | Plan lines 578-614 | Resolve references at the record's own merge commit, or by stable IDs with a grammar |
| N10 | GEN-1: "names are matched against fixed patterns and anything else is an error". With no paths filter, if this applies to every PR path, an odd file name anywhere blocks every PR | Plan lines 461-466 | Limit the error to the records directory and the gated globs. Other names are simply ungated |
| N11 | The rule list omits deterministic record-field checks from Sections 18 and 19: reviewer class not below the Builder's, `different_model_from_builder: true`, independence tier at least the Exit Gate minimum, and a final pass by a reviewer session not used earlier in the loop. `EG.RRG.4`'s fixed list would not cover a rule the contract adds, and once A2 ends these fall under no exception | Plan lines 576-660, 776; standard Sections 9.1, 18, 19 | Add rule IDs with mutations, or name them reviewer duties in R1 |
| N12 | No trigger fires before 11-20 if B1 (10-26) or B3 (11-06) slips. B4 to B5 gives three days for `D.RRG.7`'s build, full loop, security review and authorizations | Plan lines 99-107 | Covered by P2-M1(b). Also widen B5 or move B6 and B7 |
| N13 | Section 18: the plan's own PR (a Tier A packet with U1 to U4 open) must not open before the acknowledgement row merges. The plan does not say so. No PR is open now (`VERIFIED`) | Plan Section 2, OD-B4 | State it |
| N14 | Draft row item (1) extends O84's U1 position to U2 and U3, and lists hardening "Plan B owes" inside the owner's row | Draft row item (1); O84 item (2) | Mark these as the planner's proposal, or have the owner confirm them |
| N15 | Four registry titles were reworded and `EG.RRG.5`'s meaning moved. This is allowed before first merge, but the pass 1 report now points to a different assertion | Registry diff `9c2593c3..e75926a6` | Note the change in the next review record. After merge, correct only by appending |
| N16 | `EG.RRG.7` requires "a human SecOps reviewer"; `EG.RRG.3` only "the SecOps role named". The relayed decision does not say human, nor whether the second reviewer may also be the SecOps reviewer | Plan lines 55-60, 775, 779 | Ask the owner. Make the two gates consistent |
| N17 | Under `strict: false`, two separately green PRs for one deliverable can combine on `main` into unreviewed bytes (T2). Only R8 and the stated intent of one PR at a time prevent it. RG-10's red push run is not enforceable. Section 15 rates it Low as "semantic interaction" | T2 (`VERIFIED`); plan lines 634, 835 | Rate it Medium, state it as a byte-level residual under A2's end, and add an alert for the push job |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| PR edits the validator or workflow | `main` copy under `pull_request_target`. Blocked |
| Retarget to `main` after a green run on another base | `branches: [main]`, `edited`, RG-14. Blocked at the gate level; GitHub's retention of the old check is U2 |
| Retarget after code-owner approval | Not covered (U4) |
| Expression- or matrix-named job | RG-12(b). Blocked |
| Duplicate `name:` key in an added workflow | PyYAML sees the last value (T1). Safe only if GitHub rejects duplicates (N4) |
| Merge key naming a job | Resolved by PyYAML, so RG-12 sees it. Blocked |
| Added workflow posting a status with `statuses: write` | RG-12(c) fails the gate. Whether GitHub uses the posted green is U3 |
| Existing workflow gives PR code a writing token | None does; default is `read` (`VERIFIED`). No route |
| Status posted with the shared account's own token | Blocked only if the check is bound to app 15368. Not required by `EG.RRG.7` (N3) |
| Expression injection through `github.event.*`, base ref, branch or file names | Integers and SHAs only; `env`; `-z`; double regex. Blocked |
| Symlink, gitlink, case rename, newline in a path | Mode rule, `-z`, fixed patterns. Blocked |
| Stale `base.sha` in the event | Three-dot diff fails closed only |
| Two green PRs merged without a rerun (non-strict) | Unreviewed bytes on `main`, detected only by a non-required push run (T2, N17) |
| Repair evidence PR when `main` holds unreviewed bytes | RG-10 is push-only. Repair merges (M3 closed) |
| Malformed hand-written record, then void, then a new pass | Rejected by RG-1 or RG-8 as written (P2-M2) |
| Void of a valid unfavourable record | RG-13 rejects it |
| Make a valid record invalid by a later plan or registry change, then void it | Possible (N9). The authorization is existence-only; after `D.RRG.1` it needs the second reviewer's approval |
| Void restarts the loop to reset the cap | Possible as Section 8.2 is worded (P2-M2(c)) |
| Agent removes branch protection with the default identity | Technically possible (admin, `VERIFIED`); forbidden only by `AGENTS.md` (N1) |
| Revert `D.RRG.5` once required | 14.2 order works with `enforce_admins: true`. It needs the second reviewer, or the owner lowering protection (N7) |
| A live U test fails on GitHub's side | `EG.RRG.7` `FAIL` blocks `D.RRG.4` and so `D.RRG.8`; no fallback (P2-M1) |
| Schedule with one material finding after 11-20 | `D.RRG.8` passes 12-11 with no row proposed (P2-M1) |
| `owner_reason_ref` to a row that does not bind | Accepted on existence. Disclosed (R6) |

## Not proven by this review

- **GitHub server behaviour that needs a `.github/` push or a second account:** U1 to U4; whether GitHub rejects duplicate YAML keys; which SHA `pull_request_target` check runs attach to; whether code-owner review works with zero approvals.
- **Rulesets.** Whether "required workflows" rulesets are unavailable on a user-owned repository. I saw only `rulesets: []`.
- **The planner's model.** Unknown, so Tier 2 independence is not proven; Tier 1 holds.
- **Verifier.** No separate Verifier session re-ran my checks.
- **Demonstrations.** P2-M1 and P2-M2 are step traces over the cited plan lines at `e75926a6`; anyone can re-run them. T1 and T2 are re-runnable local fixtures.
- **Code that does not exist yet.** Its behaviour is unproven.

## Count

Pass 2 of 5 for Plan B, if O84 merges.

- Material: 2 (P2-M1 and P2-M2, both Medium).
- `UNCONFIRMED`, security area: 4 open (U1, U2 and U3 carried, U4 new). Each needs the owner's ledger acknowledgement before the plan's PR opens (standard Section 18).
- Non-material: 17 (N1 to N17).

The plan must not be marked `Specified`. P2-M2 and the N items are planner fixes. P2-M1 needs one owner answer: which gates close exception C. After that it needs planner work on dependencies, triggers and contingency. The next pass reviews the revised candidate under the same count.
