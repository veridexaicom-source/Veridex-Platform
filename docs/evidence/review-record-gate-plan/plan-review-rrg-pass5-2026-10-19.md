# Tier 2 plan review, pass 5: VERIDEX-REVIEW-RECORD-GATE (Plan B)

| Field | Value |
| --- | --- |
| Reviewed | Commit `7d931bca` (plan revision 5, `DRAFT`, Tier A): `docs/governance/review-record-gate-plan.md` and `docs/governance/review-record-gate-plan-id-registry.yaml`. Branch tip `827ff2de` (`git rev-parse origin/plan-va-split` = `827ff2de3ce0…`; `git merge-base --is-ancestor 7d931bca origin/plan-va-split` holds). The tip adds only the draft row `docs/evidence/review-record-gate-plan/proposed-ledger-row-consolidated-draft.md`, which I also reviewed (a draft, not in the ledger) |
| Base | `origin/main` at `46409a2d` (rows O47, O82, O83, O84 merged). Open ledger PRs: #689 (O85), #690 (O86 plus a reservation table), #591 (O47/O48, old). None adds `O87` (`VERIFIED`, `gh pr diff`, 2026-10-19T19:52Z) |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review (standard Section 9.1). **Pass 5 of 5 for Plan B, the final pass at the default cap** |
| Independence | Fresh Claude Code subagent session, model `claude-opus-5-5`. I did not write Plan B and took no part in passes 1 to 4 or in the closed packet's passes. The planner's commits `7225ea76`, `7d931bca` and `827ff2de` carry `Co-Authored-By: Claude Sonnet 5.5`, so this review is from a different model (Tier 2 by the standard's table, same vendor). No separate Verifier session re-ran my traces |
| Date | 2026-10-19 (standing reads 19:47Z to 19:52Z) |
| Verdict | **CHANGES REQUESTED.** 1 material finding (P5-M1, record chain, off the exception C closing path). 0 new `UNCONFIRMED` findings; one `UNCONFIRMED` variant of the acknowledged U4 (auto-retarget) is noted. 9 non-material findings. Under the owner's stated rule this stops Plan B at `BLOCKED_REVIEW_CAP` |

Live reads were standing `gh` reads on this repository: branch protection, PR lists and diffs, and the issue-events and timeline endpoints of closed PRs #590, #562 and #315. No credential use beyond the default identity, no write, no `.github/` change, no PR opened or commented on. The only repository file changed is this report.

## Mechanical checks (throwaway worktree of `7d931bca`, removed afterwards)

| Check | Result |
| --- | --- |
| `lint-plan-template.py --require-canonical <plan>` | Pass (exit 0) |
| `lint-plan-integrity.py <plan>` | Pass (exit 0) |
| `lint-plan-integrity.py` on a copy with `D.RRG.n`/`EG.RRG.n` mapped to `D<n>`/`EG<n>` | Pass (exit 0) |
| `check-agent-contract.py` | Pass (exit 0) |
| `check-build-phase-adapters.py --strict` | Pass (exit 0) |
| Registry cross-check (fenced code stripped) | 16 entries, 0 duplicates, all `active`, all `claimed_by` the plan. Cited but not registered: none. Registered but not cited: none |
| Rule and label IDs | `RG-1` to `RG-15`, `GEN-1`, `R1` to `R9`, `OD-B1` to `OD-B6`, `U1` to `U5`, `B0` to `B14` and `B9b`: each defined and cited; no orphan |
| Table cell counts (code spans stripped) | 0 mismatches across all 16 sections |
| Weekdays | Every labelled date has the right weekday (B0 "Tue 2026-10-20" now correct). No date in the plan falls on a weekend |
| Numbered lists | No duplicate or skipped numbers |
| Stale revision 4 text (`O86`, `LAPSE`, `compensated pass`, `changes.base`, `unrecorded gated`, `.github/workflows/*`) | None left. The only "edited-base" hit is the rejected-alternatives row, which is correct |

## Live state (standing reads, 2026-10-19T19:52Z)

`VERIFIED`: `strict: false`; 9 required contexts; `required_approving_review_count: 0`; `require_code_owner_reviews: false`; `dismiss_stale_reviews: true`; `require_last_push_approval: false`; `enforce_admins: true`. The response has no `bypass_pull_request_allowances` key, so none is set today. This matches plan Section 2.

## Closure check of earlier findings

### Plan B pass 4

| Finding | Result at `7d931bca` |
| --- | --- |
| P4-M1 stateless U4 control | **Closed.** `RG-14(b)` is now stateful. It reads the PR timeline and fails whenever a `base_ref_changed` event exists, so a title edit, close/reopen or new commit cannot turn it green. The U4 live test now covers all four steps. The draft row item 3(a) now describes the same control. The `ASSUMED` event name holds in practice: `VERIFIED` by a live read (see focus 2), although GitHub's docs table says the opposite (N-P5-1) |
| P4-M2 deputy and classic bypass | **Closed.** `EG.RRG.1` requires the same attestation for the deputy and reads `bypass_pull_request_allowances`, and the draft row matches. The plan does not require the deputy to be a different person from the second reviewer. That only affects availability, not independence (N-P5-6) |
| P4-M3 live-test observable | **Closed.** Each live test has a red baseline from a shell rule. The second account approves, and the resolved `plan-review-gate` context is read as well as `mergeStateStatus`. "Red on the unrecorded gated PR" was removed from `EG.RRG.7` |
| P4-M4 `RG-2` re-run after a void | **Closed.** `RG-2` runs only when a record is added. I ran the worked repair, fixture (b), by hand on a git fixture: after `V01` the re-check finds no error, and the latest non-voided record is `L1-02` with `stop: passing`, as the table states. Fixture (a) holds by the same reasoning. **But one new void case deadlocks (P5-M1)** |
| P4-M5 non-strict merged bytes | **Closed.** The draft row adds this case to A3's scope with expiry 2027-01-31, and Section 15 has that expiry. This matches the relayed owner decision |
| U5 | **Closed as an owner decision.** It is a recorded residual in Section 15, Section 8.3 and the draft row item (1). Neither claims it is mitigated, and the live test is informational |
| U1 to U4 | Carried `UNCONFIRMED`. Acknowledged in the draft row, which is not merged |
| N-P4-1 B0 weekday | Closed |
| N-P4-2 `D.RRG.1` vs U4 | Closed: U4 is judged in `EG.RRG.7` only |
| N-P4-3 `LAPSE` vs `FAIL` | Closed (one verdict, `FAIL`) |
| N-P4-4 U2 setup | Closed (no green before the retarget; the `edited` run is red) |
| N-P4-5 ID O86 | Closed: the plan says "consolidated row" and the draft picks `O87` with a re-check at merge. No open PR adds `O87` (`VERIFIED`) |
| N-P4-6 draft text | Mostly closed: Context (i) is fixed, the deputy is owner-relayed, and the U4 wording is fixed. The revision history now skips revision 2 (N-P5-8) |
| N-P4-7 14.2 deadlock | Closed (for a false reject, remove the check first and record the row the same day) |
| N-P4-8 voided stop and session | Closed (both still count; `RG-4`, `RG-15`) |
| N-P4-9 shared workflow path and shell window | Closed (dependency order; the shell window is named in "what stays review-enforced") |
| N-P4-10 workflow file forms | Closed (one glob `**`, a mode rule, and non-YAML files ignored apart from the mode check) |
| N-P4-11 descendant files and masking | Closed (rows in Section 8.1.1; `::add-mask::`) |
| N-P4-12 OD-B1 list | Closed |
| N-P4-13 merge order | Closed ("expected order") |
| N-P4-14 B2 cap note and post-live-test review | Closed (B2 text; B9b) |

### Plan B passes 1 to 3 and the closed packet

I re-checked pass 1 (M1 to M5, NB-1 to NB-13, U1 to U3), pass 2 (P2-M1, P2-M2, N1 to N17, U4) and pass 3 (P3-M1 to P3-M5, N-P3-1 to N-P3-18, U5) against revision 5 by reading the cited sections. I found no regression. The repair route that pass 1 M4, pass 2 P2-M2 and pass 3 P3-M2 asked for exists, and works for fixtures (a) and (b). It does not work for a case none of them tried (P5-M1). Closed packet Q1 to Q3, NB1 to NB10 and U1: still closed or carried. Q2's pattern, a loop rule that deadlocks a chain for good, recurs in a new form in P5-M1.

## Answers to the focus items

### 1. Does revision 5 close exception C as the owner defined it?

**Yes, in design.** `VERIFIED` by reading Sections 1 and 6, `EG.RRG.1`, `EG.RRG.3`, `EG.RRG.7` and `EG.RRG.8`, and draft row item 3(a).
- **Closure.** Closure is `EG.RRG.1` + `EG.RRG.3` + `EG.RRG.7`, then the owner's row (`D.RRG.8`). `D.RRG.8` depends only on `D.RRG.1`, `D.RRG.3` and `D.RRG.7`, and the record chain is off the closing path. P5-M1 lies entirely in the record chain, so it does not touch the closing path.
- **Code vs owner action.** The split is honest. The second person, the deputy, branch protection, the required check, every `.github/` push authorization, the live tests and the closing row are owner actions. Code supplies the CODEOWNERS content, the hardening script, the tests and the evidence.
- **U4 rule.** A U4 failure is a `FAIL` unless the compensating control is in place and tested. `RG-14(b)` is now a real control: it is stateful, red for the life of a retargeted PR, and live-tested in four steps.
- **Dates.** Every slot and last-safe date is a weekday.
  - The B3 → B4 → B5 → B6 → B7 chain has no slack, which the plan says honestly.
  - There are five working days after B10 (12-04 to 12-10) before 12-11.
  - The extension row is due no later than 12-02, which leaves room for the two-day review wait.
  - One risk is unbudgeted: B3 needs the CODEOWNERS PR to go through a Tier A full loop plus a security pass between plan approval (10-30) and 11-06. That is `ASSUMED` feasible, and its trigger fires at 11-10.
- **Slip triggers and fallback.** These are concrete. Any missed last-safe date or failed live test means an extension row is proposed the same day. The App route is honestly a later plan revision.
- **One risk to the closing path.** `EG.RRG.3` requires the event name "confirmed from GitHub's documentation", but GitHub's documentation says the timeline API does not return `base_ref_changed`, even though it does in practice (N-P5-1). A literal SecOps reviewer would fail `EG.RRG.3` and trigger the expensive fallback. A small edit avoids this.

### 2. The gate, attacked again

**Holds** (`VERIFIED` by reading Sections 8.3, 8.4, 11 and the `EG.RRG.7` grep list):
- `pull_request_target` on `main` only, with the workflow taken from the default branch and no PR file checked out or run.
- Permissions are exactly `contents: read` and `pull-requests: read`, and are pinned.
- No secret, no cache, no `workflow_dispatch`, no `paths:`.
- In `run:` lines, event values are limited to integers and SHAs. The base ref comes only through `env`.
- Fetches pass the token per command with `persist-credentials: false`, and the header value is masked.
- Git input is read with `-z` and `--no-renames`, plus a mode rule and a double-validated `review/*` refspec.
- The strict loader is used for workflows.
- Names are compared case-folded and NFKC-normalised.
- The PR-head copy of the protected workflow must match the pinned structure, so it cannot add a `pull_request` trigger.
- Fork PRs get the base workflow and a read token.

**The new `pull-requests: read` permission and the timeline:**
- **Permission scope.** GitHub's permission tables list `GET /repos/{owner}/{repo}/issues/{issue_number}/timeline` under both "Issues" and "Pull requests" read, marked "additional permissions", meaning any one of the set works. So `pull-requests: read` is enough (`DOCUMENTED`: docs.github.com "Permissions required for GitHub Apps"). The scope is read-only and cannot post anything. Re-checking it is a `D.RRG.3` item.
- **Event name.** GitHub's "Issue event types" page (source `github/docs` `content/rest/using-the-rest-api/issue-event-types.md`, lines 84 to 96) marks `base_ref_changed` as **not supported** in the timeline API and supported only in the issue-events API (`DOCUMENTED`). The same applies to `automatic_base_change_succeeded` and `_failed`.
- **What the live read shows.** A standing read contradicts the docs. On PRs #590, #562 and #315, which had a base change, `gh api repos/veridexaicom-source/Veridex-Platform/issues/<n>/timeline` returns one `base_ref_changed` event each. `issues/<n>/events` returns it as well (`VERIFIED` 2026-10-19T19:47Z with the default identity; re-run with `gh api --paginate "repos/veridexaicom-source/Veridex-Platform/issues/590/timeline" --jq '.[].event'`). So the `ASSUMED` behaviour holds today, and the docs are wrong or out of date. Whether the job token sees the same thing is still for the live test.

**Weak points (none material):**
- **Docs vs reality** (N-P5-1). `EG.RRG.3` asks for something the documentation contradicts.
- **Automatic retarget.** When a merged PR's head branch is deleted, GitHub retargets dependent PRs and records `automatic_base_change_succeeded` in the issue events (`DOCUMENTED`). Whether it also records `base_ref_changed` is `UNKNOWN`.
  - Attack trace: a PR B with base `x` is approved, and the attacker pushes a governed change to `x` after x's own PR has merged. B's head contains that change. Deleting `x` retargets B to `main`. If only `automatic_base_change_succeeded` is recorded, `RG-14(b)` stays green and a surviving approval could let unreviewed bytes merge.
  - This is a variant of U4, which is acknowledged. It is not demonstrated, so it stays `UNCONFIRMED` and is not material. The Section 15 row about stacked PRs sees only the cost side (N-P5-2).
- **Event and timeline race.** The run started by the retarget's `edited` event reads the timeline. If the event is not yet visible, that one run is green (`UNKNOWN`, probably rare) (N-P5-3).
- **Status and check-run spoofing, app 15368.** Unchanged from pass 4. U3 is covered by `RG-12(c)` and the live test. U5 is a recorded residual.
- **Bootstrap.** The first merge of the shell, and the shell window up to `D.RRG.5`, are review-enforced and stated as such.

### 3. The record chain

- **Voids.**
  - The worked repair and the mid-loop variant hold.
  - A voided `BLOCKED_*` stop and a voided session still count, so a void cannot reset the cap.
  - A valid record cannot be voided.
  - **A defective *passing* record in a closed loop that is followed by a valid later loop cannot be repaired at all (P5-M1).**
- **Rule consistency.**
  - `RG-1`, `RG-8`, `RG-9` and `RG-13` agree on slots and contiguity.
  - `RG-8` foresees "the void files that `RG-13` requires" for a passing record under a later loop, but `RG-13` forbids voiding valid later records. That is the contradiction behind P5-M1.
  - The `lint-review-records.py` command line lists `--timeline-file`, which only the hardening script uses (N-P5-7).
- **`RG-10`.** Runs in the push job only and compares bytes. It covers squash, rebase and merge commits, and never blocks its own repair.
- **Force-push.** Forces a `full` pass. Holds.
- **Concurrent evidence PRs and voids.** Same path (`L…`, `V<MM>`), so git refuses the second. Holds.

### 4. Standard conformance, Governing Decisions, draft row

- **Structure.** The canonical scaffold passes. Every Exit Gate has a minimum tier and revalidation triggers. The plan's PR waits for the acknowledgement row (Section 18). No ledger edit is made. Relayed decisions are `DOCUMENTED` and bind only through the merged row.
- **Draft row, honesty and completeness:**
  - A1 to A4 cover the five sections, everything outside them, and the non-strict combination (in A3).
  - Both "unapproved" options are shown, the conflict with O82 is explained, and the row says the owner has not chosen.
  - U5 is a residual, with "does not claim it is mitigated".
  - Extending the U1 position to U2 to U4 is labelled as the planner's proposal.
  - The 2027-01-15 A2 date is flagged as the planner's own and is not in the row.
  - The row matches the owner's decisions as relayed, and I found nothing that goes beyond them.
  - Minor issues: the revision history skips revision 2 (N-P5-8). If the plan is split, every `EG.RRG.*` and `D.RRG.*` reference in the row (A2's end, item 3(a), item (4)) must be redrafted before merge (owner note, focus 6).

### 5. Internal consistency, Exit Gates, rollback

- **Sections 1 to 16 and the registry** are consistent, apart from P5-M1 and the non-material items below.
- **Exit Gates.** `EG.RRG.1`, `EG.RRG.2`, `EG.RRG.5`, `EG.RRG.6`, `EG.RRG.7` and `EG.RRG.8` are falsifiable as written. `EG.RRG.3` is falsifiable, but its documentation clause is contradicted by the docs (N-P5-1). `EG.RRG.4` passes fixtures (a) and (b) but has no fixture for P5-M1's case. `EG.RRG.5` and the `D.RRG.5` precondition, "the validator run over every record on `main` passes", cannot be met once P5-M1's state exists.
- **Rollback.**
  - 14.2's owner-first order is right under `enforce_admins: true`, including the false-reject case.
  - The `D.RRG.1` rollback (the owner restores protection, the CODEOWNERS change reverts, and a ledger row follows) is stated, and is correct that it reopens exception C.
  - Removing the required check is an owner action that precedes the revert.

### 6. Owner decisions vs planner defects

**Planner defects:** P5-M1, and N-P5-1 to N-P5-9 (each can be closed by a local edit).

**Owner decisions:**
- Whether to split now (the owner's stated consequence of a material finding at pass 5), and on which boundary (below).
- The "unapproved" option.
- Confirming or striking the U2 to U4 extension of the U1 position.
- Pre-approving an A2 extension at 11-20.
- The SecOps role, the second reviewer and the deputy (and whether the deputy must be a different person from the second reviewer).
- `require_last_push_approval`.
- Whether a stated series of `.github/` pushes satisfies Section 12 (`OD-B5`).
- Every `.github/` push, live test and user-token post.
- Re-checking the row ID at merge, and redrafting the row's Plan B references after a split.
- Acknowledging the auto-retarget variant if the owner sees it as beyond U4.

**Split boundary.** The proposal is B-1 = `D.RRG.1`, `D.RRG.3`, `D.RRG.7`, `D.RRG.8` and B-2 = `D.RRG.2`, `D.RRG.4`, `D.RRG.5`, `D.RRG.6`.
- **What is wrong with it.** It puts a closing-path dependency in B-2. `D.RRG.3` depends on `D.RRG.2`. The hardening script reads the contract's strict-loader definition, its pinned workflow shape and its `RG-12(c)` allowlist at `MAIN_SHA`. Section 1 and OD-B1 list `D.RRG.2` as primary. Under the proposed split, exception C would wait on a B-2 deliverable.
- **Recommended instead.**
  - B-1: `D.RRG.1`, a **hardening contract** (`D.RRG.2a`), `D.RRG.3`, `D.RRG.7` and `D.RRG.8`. The hardening contract holds the strict loader, the pinned workflow shape, the `RG-12` allowlist, the Section 8.1.1 governed-path list, and `GEN-1`, `RG-12` and `RG-14`.
  - B-2: a **record contract** (`D.RRG.2b`, holding the Section 8.2 schema, `RG-1` to `RG-11`, `RG-13`, `RG-15` and the gated map), plus `D.RRG.4`, `D.RRG.5` and `D.RRG.6`.
- **Two cross-plan points B-2 must state.** `D.RRG.5` edits the workflow file that B-1's `D.RRG.7` creates, so `RG-11`'s ownership rule must say which plan owns it. And `test_codeowners_review_gate.py` reads the governed-path list from B-1's contract.
- **Effect on exception C.** P5-M1 is entirely in B-2, so B-1 could continue on the exception C dates.

## Findings

| # | Sev | Finding | Evidence (label) | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| P5-M1 | Medium | **A defective passing record that is followed by a valid later loop cannot be repaired. The chain stays red for good, and `D.RRG.5` can never merge.**<br>**Trace.** (1) Before `D.RRG.4` merges, hand-written records are allowed (8.4 Bootstrap), and the plan expects some to be invalid: Section 9 row "A hand-written record is invalid, in an open or a closed loop: owner-authorized void (`RG-13`)". (2) The deliverable's chain is `L1-01` (full, `changes_requested`, reviewer session `s-r1`), then `L1-02` (full, `stop: passing`, reviewer session `s-r1` again, which breaks `RG-15`: "the reviewer session of a final pass is not a reviewer session used earlier in the same loop"), then later a change to the same deliverable (for example `D.RRG.7` reopened after a live-test failure, or a contract fix) produces loop 2, `L2-01` (full, `stop: passing`, valid). (3) `RG-15` is re-checked on every run (8.2), so the chain fails at the pre-`D.RRG.5` validation. (4) Repair: void `L1-02`. `RG-13`: "a void of a passing record while a later loop has non-voided records is an error until those are voided first". (5) Void `L2-01` first. `RG-13`: "a void of a valid record … is an error". `L2-01` was valid when added, because `L1-02` was then a non-voided passing record. (6) No other route exists: Invariant 4 and `RG-7` forbid editing or removing a record, and a new record does not remove `L1-02` from the re-checked chain. Result: every run of the deliverable's chain fails `RG-15`. `D.RRG.5`'s precondition ("the validator run over every record on `main` passes before this merges") and `EG.RRG.5` cannot be met, so A2 cannot end. Once the check is required, every code PR touching that deliverable's gated paths is red until the owner removes the check. `RG-8` ("the void files that `RG-13` requires") shows the intended route, which `RG-13` itself forbids | `VERIFIED`: plan lines 467-496 (8.2 add-time list and voids), 774-781 (`RG-1`), 819-826 (`RG-8`), 860-866 (`RG-13`), 868-872 (`RG-15`), 878-883 (bootstrap), 939 (Section 9 row), 305-306 (`D.RRG.5` tests). **Re-runnable demonstration:** a git fixture with `recs/L1-01.yaml` `{"pass_type":"full","stop":null,"builder":"s-b1","reviewer":"s-r1"}`, `recs/L1-02.yaml` `{"pass_type":"full","stop":"passing","builder":"s-b1","reviewer":"s-r1"}` and `recs/L2-01.yaml` `{"pass_type":"full","stop":"passing","builder":"s-b2","reviewer":"s-r3"}`, evaluated by a hand model of `RG-1`/`RG-3`/`RG-6`/`RG-13`/`RG-15` as written. Output: "re-check errors: `L1-02`: `RG-15`"; "`RG-13` void `L1-02`: passing record with non-voided later-loop records [`L2-01`]: void those first"; "`RG-13` void `L2-01`: void of a valid record is an error". The same model on fixture (b) gives "re-check errors: none" after `V01`, which matches the plan's table. The same deadlock follows for a passing record that fails `RG-6` or `RG-5` | Small local edit, in three places. (a) Section 8.2 and `RG-1`: make the loop-start clause ("loop N+1 starts only after a non-voided `stop: passing` record in loop N") an add-time check, not a re-checked one. (b) Section 8.2 voids and `RG-13`: "voiding a passing record that has a later loop does not reopen its loop; the later loops stand; the void-later-loops-first error applies only when no later loop has a non-voided passing record". (c) Drop the `RG-8` clause about multiple void files, or align it. Add the trace above as fixture (c) to `EG.RRG.4` and `D.RRG.4`'s tests. Alternative: allow a cascade void of later-loop records authorized by the same owner row. That is more complex because those slots keep counting | **Yes.** The plan's stated repair (Section 9 row; Invariant 4) fails for a reachable state, and `D.RRG.5`/`EG.RRG.5` become impossible. If the plan omits an Exit Gate for this, it is material under Section 9.2 paragraph 2. Off the exception C closing path |

`UNCONFIRMED` items carried: U1 to U4 (acknowledged only in the unmerged draft row); U5 (a recorded residual by owner decision). The auto-retarget variant of U4 (N-P5-2) is not a new `U` number because U4's acknowledged text covers it ("a pull request retargeted to `main` after the second reviewer's approval may keep that approval"). If the owner reads it as outside U4, it needs its own acknowledgement before the plan's PR opens.

Non-material (fix in the next revision of whichever plan carries the text):

| # | Finding | Evidence | Suggested change |
| --- | --- | --- | --- |
| N-P5-1 | `EG.RRG.3` requires the timeline event name to be "confirmed from GitHub's documentation". GitHub's docs say `base_ref_changed` is **not** in the timeline API, although a live read shows it is. A literal reviewer fails `EG.RRG.3` on the closing path. The plan's handling ("if wrong, `D.RRG.7` reopens … extension row") is the expensive route for something a one-line change fixes | `DOCUMENTED`: `github/docs` issue-event-types source lines 84-96. `VERIFIED`: timeline reads of #590, #562, #315 (19:47Z) | Read `issues/<n>/events` as well as the timeline (both endpoints need only `pull-requests: read`, `DOCUMENTED`). Fail when either shows `base_ref_changed`. Reword the `EG.RRG.3` clause to "confirmed from the documented issue-events endpoint and from a dated live read of the timeline with the job token" |
| N-P5-2 | `RG-14(b)` matches only `base_ref_changed`. An automatic retarget records `automatic_base_change_succeeded` (`DOCUMENTED`); whether it also records `base_ref_changed` is `UNKNOWN`. Attack trace in focus 2. The Section 15 row sees only the cost | Plan lines 640-646, 707-709, 1063 | Fail on `base_ref_changed`, `automatic_base_change_succeeded` and `automatic_base_change_failed`. Add an auto-retarget step to the U4 live test and to `D.RRG.3`'s attack list |
| N-P5-3 | The run started by the retarget reads the timeline right after the event. If the event is not yet visible, that run is green (`UNKNOWN`) | Plan lines 636-651 | Also fail when the event payload has `changes.base` (passed through `env`), as a stateless second signal |
| N-P5-4 | The proposed split boundary puts `D.RRG.2`, a dependency of `D.RRG.3`, in B-2 | Plan lines 167-170, 302; focus 6 | Use the boundary in focus 6 |
| N-P5-5 | B3 gives the CODEOWNERS PR (Tier A full loop plus a security pass, `D.RRG.1` closure) five working days after plan approval. That is unbudgeted, though the 11-10 trigger covers it | Plan lines 144-145, 300 | Say so in the honest assessment |
| N-P5-6 | Nothing says whether the deputy may be the same person as the second reviewer. If so, the deputy does not cover absence | Plan lines 42-57; `EG.RRG.1` | Add to OD-B2 |
| N-P5-7 | The `lint-review-records.py` command line lists `[--timeline-file]`, which only the hardening script uses | Plan lines 588-591 | Remove it there |
| N-P5-8 | The draft row's revision history goes "first draft `9e53ede5`; revision 3 `8a02dd5f`", with no revision 2 | `git log --follow` of the draft file | State what revision 2 was, or renumber |
| N-P5-9 | The draft row cites Plan B IDs (`EG.RRG.1`, `.3`, `.5`, `.7`, `D.RRG.4`, `D.RRG.8`). A split renames or moves them | Draft row items (2) A2, 3(a), (4) | Redraft after any split, before the row's PR opens |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| Retarget, then title edit, close/reopen, or new commit | `RG-14(b)` red for the life of the PR. Holds (P4-M1 closed) |
| Timeline does not carry `base_ref_changed` (docs claim) | Live read: it does (#590, #562, #315). Holds; docs conflict (N-P5-1) |
| `pull-requests: read` insufficient for the timeline | Docs: either Issues or Pull requests read is enough. Holds (`DOCUMENTED`) |
| Auto-retarget through deleting a merged base branch after pushing to it | `RG-14(b)` may miss it (`UNKNOWN`). U4 variant (N-P5-2) |
| Run reads the timeline before the event is visible | Possible single green run (`UNKNOWN`) (N-P5-3) |
| PR adds `pull_request:` to the protected workflow, or changes permissions | Pinned shape. Blocked |
| Same-named, expression-named, matrix-named or case/NFKC-variant job | `RG-12(a)`/(b). Blocked at the gate; GitHub's resolution is U1 |
| Workflow requesting `statuses`/`checks` write, or posting via the API | `RG-12(c)`. Blocked (heuristic text part stated) |
| Cross-branch post (U5) | Not blocked; recorded residual, informational test |
| Expression injection through base ref, branch or file names | `env`, integer/SHA allow-list, `-z`, double regex. Blocked |
| Token leakage in fetch | Per-command header, masked, `persist-credentials: false`. Holds |
| Fork PR | Base workflow, read token. Holds |
| Live test with an unapproved test PR | Second account approves; context state read. Holds (P4-M3 closed) |
| Deputy held by the author; classic bypass for the author | Attestation for both; bypass read. Blocked (P4-M2 closed) |
| Worked repair, fixture (b), on a git fixture | Chain valid after `V01`. Holds |
| Defective passing record, then a valid later loop | No repair route. **Fails (P5-M1)** |
| Void to erase a `BLOCKED_*` stop or free a session | Both still count. Blocked |
| Void of a valid record; second void of the same record | `RG-13` error. Blocked |
| Two evidence PRs or two voids for one slot | Same path; git refuses. Holds |
| Force-push between passes | Forces `full`. Holds |
| Two green PRs combining under `strict: false` | `RG-10` red after the fact; A3 scope in the draft row. Accepted exception |
| Revert of a gated deliverable once required; false reject | 14.2 owner-first order. Holds |
| Ledger ID collision | No open PR adds `O87`. Holds; re-check at merge |

## Not proven by this review

- **GitHub behaviour:**
  - whether the job token sees the same timeline events as the admin identity;
  - whether an auto-retarget records `base_ref_changed`;
  - timeline visibility timing;
  - whether approvals survive a base change;
  - whether the latest same-name check run decides;
  - which SHA `pull_request_target` check runs attach to;
  - whether `mergeStateStatus` reveals a bypass.

  U1 to U5 remain undemonstrated.
- **Independence:** this review is by a different model from the planner (Sonnet vs Opus, same vendor). No separate Verifier session re-ran the P5-M1 trace. It is re-runnable from the fixture text above.
- **Code:** none exists yet. P5-M1 is a trace of the rules as written, not a run of a validator.
- **Relayed owner decisions:** all are `DOCUMENTED`; whether the owner typed them is `UNKNOWN`.

## Count and what the cap means

Pass 5 of 5 for Plan B, the final pass under the default cap.

- **Material:** 1 (P5-M1, a planner defect in the record chain, off the exception C closing path). A three-place local edit would close it.
- **`UNCONFIRMED`, security area:** U1 to U4 carried (acknowledgement pending the row merge); U5 a recorded residual; the auto-retarget variant falls under U4.
- **Non-material:** 9 (N-P5-1 to N-P5-9).

Under standard Sections 9 and 18 and the owner's stated rule, a material finding at the cap stops Plan B at `BLOCKED_REVIEW_CAP`. Continuing needs an owner-approved split, recorded in the ledger, or an owner-approved higher cap. The owner has said no higher cap will be granted. The plan must not be marked `Specified`. If the owner splits the plan, the boundary in focus 6 keeps exception C free of P5-M1. The new B-1 plan should carry N-P5-1 to N-P5-3, which are on its path, and the new B-2 plan should carry the P5-M1 fix.
