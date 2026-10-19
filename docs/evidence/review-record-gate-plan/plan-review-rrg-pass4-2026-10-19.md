# Tier 2 plan review, pass 4: VERIDEX-REVIEW-RECORD-GATE (Plan B)

| Field | Value |
| --- | --- |
| Reviewed | Commit `61b230ff` (plan revision 4, `DRAFT`, Tier A): `docs/governance/review-record-gate-plan.md` and `docs/governance/review-record-gate-plan-id-registry.yaml`. Draft row `docs/evidence/review-record-gate-plan/proposed-ledger-row-o86-draft.md` read at the branch tip `65e8769b` (`git rev-parse origin/plan-va-split` = `65e8769bad66…`; `git merge-base --is-ancestor 61b230ff origin/plan-va-split` holds; the tip only adds the draft row) |
| Base | `origin/main` at `46409a2d` (rows O47, O82, O83, O84 merged). Open ledger PRs: #689 (row O85), #690 (row **O86**, see N-P4-5) |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review (standard Section 9.1). Pass 4 of 5 for Plan B |
| Independence | Fresh Claude Code subagent session, model `claude-opus-5-5`. I did not write Plan B and took no part in passes 1 to 3 or in the closed packet's passes. The planner's model is unknown and earlier sessions probably used the same model family, so Tier 1 holds and Tier 2 is not proven |
| Date | 2026-10-19 (standing reads at 2026-10-19T19:00:16Z) |
| Verdict | **CHANGES REQUESTED.** 5 material findings (P4-M1 to P4-M4 are planner defects; P4-M5 needs an owner decision). U1 to U5 stay `UNCONFIRMED`; U5 is still unacknowledged. 14 non-material findings |

Live reads were standing `gh` reads on this repository (branch protection, rulesets, PR metadata and diffs). No credential use, no write, no `.github/` change, no PR opened or commented on. The only repository file changed is this report.

## Mechanical checks (throwaway worktree of `61b230ff`, removed afterwards)

| Check | Result |
| --- | --- |
| `lint-plan-template.py --require-canonical <plan>` | Pass (exit 0) |
| `lint-plan-integrity.py <plan>` | Pass (exit 0) |
| `check-agent-contract.py` | Pass (exit 0) |
| `check-build-phase-adapters.py --strict` | Pass (exit 0) |
| Registry cross-check (fenced code stripped) | 16 entries, 0 duplicates, all `active`, all `claimed_by` the plan. Cited but not registered: none. Registered but not cited: none. Registry unchanged since `ffa5f99c` |
| Table cell counts (code spans stripped) | Every row matches its header (all 16 sections and the registry tables) |
| Rule and label IDs | `RG-1` to `RG-15`, `R1` to `R9`, `OD-B1` to `OD-B6`, `U1` to `U5`, `B0` to `B14`: each defined once and cited; no orphan |
| Weekdays (`date -d`) | All slot and last-safe dates are weekdays. One label is wrong: B0 says "Mon 2026-10-20", which is a Tuesday (N-P4-1) |

Note: a pre-existing worktree `scratchpad/wt4` (at `b166c0fe`, not created by me) was at first picked up by mistake; the results above are from my own worktree at `61b230ff`, which I removed. I left `wt4` and `wt-o84` alone, as I did not create them.

## Live state (standing reads, 2026-10-19T19:00:16Z)

`VERIFIED`: `strict: false`; 9 required contexts, all app 15368; `required_approving_review_count: 0`; `require_code_owner_reviews: false`; `dismiss_stale_reviews: true`; `require_last_push_approval: false`; `enforce_admins: true`; force pushes and deletions off; `rulesets` `[]`. This matches plan Section 2. PR #690 (`OPEN`, head `868ff13a`, updated 18:54Z) adds a ledger row with ID `O86`. CODEOWNERS on `origin/main` matches the "Covered now" column of Section 8.1.1 line by line; the four test files and two requirements files in the `No` rows exist on `main`.

## Closure check of earlier findings

### Plan B pass 3

| Finding | Result at `61b230ff` |
| --- | --- |
| P3-M1 U4 in two Exit Gates with opposite outcomes | **Closed in structure.** One rule now: Section 8.3 layer 6 (pass, compensated pass, or `FAIL`), cited by `EG.RRG.1`, `EG.RRG.7` and the `D.RRG.7` closure. The U4 procedure is defined. **But the compensating control itself does not work** (P4-M1), and `D.RRG.1`'s closure and dependencies do not reflect that `EG.RRG.1` needs the B9 U4 result (N-P4-2) |
| P3-M2 void repair | **Mostly closed.** (a) voided records excluded from chain checks; (b) any loop, reopening a passing loop; (c) `RG-15` voidable; (d) Section 9 row fixed. **New defect:** the worked repair still fails because `RG-2` is re-run against a different "previous non-voided record" after the void (P4-M4) |
| P3-M3 `RG-15` orphaned | **Closed.** In `EG.RRG.4`, in `RG-9`, and run when a record is added |
| P3-M4 blanket exemption of the protected workflow | **Closed.** The PR-head copy is checked against a pinned shape (`on` exactly `pull_request_target` + `push` on `main`, two pinned job ids/names, no `${{` in names, permissions exactly `contents: read`). See focus 2 for what the shape does not pin and why that is acceptable |
| P3-M5 exception A gap | **Closed in the draft row** as scoped exception A4 (scope, reason, expiry 2027-01-31, affected Exit Gates none), matching the relayed owner decision. The same pattern recurs for one rule (P4-M5) |
| U5 | Added to Section 8.3 layer 6, the review-enforced list, Section 15 and the draft row (as pending). Still not acknowledged |
| N-P3-1 leftovers | Closed (8.1 order, Section 12, `EG.RRG.8` method, 14.1, Section 15 rows) except OD-B1's control omitting `D.RRG.2` (N-P4-12) |
| N-P3-2 dates | Closed except the B0 weekday label (N-P4-1) |
| N-P3-3 revert once required | Closed (14.2) |
| N-P3-4 effective owners | Closed (Section 8.1.1, `EG.RRG.1`, the test) |
| N-P3-5 away reviewer | Closed (deputy in CODEOWNERS; otherwise lower first, row afterwards). The deputy's independence is not attested (P4-M2) |
| N-P3-6 loader | Closed (one definition; `on` note fixed; types sentence fixed) |
| N-P3-7 A2 slip understated | Closed (Section 1, Section 9 row 3) |
| N-P3-8 App contingency | Closed (extension row is the practical fallback) |
| N-P3-9 user-token post | Closed (OD-B5) |
| N-P3-10 reference resolution | Closed (first parent of the adding commit) |
| N-P3-11 case/NFKC | Closed |
| N-P3-12 bootstrap wording | Closed |
| N-P3-13 attach-to-head | Closed |
| N-P3-14 ADR for voids | Closed (voids accept only `O<n>`) |
| N-P3-15 Section 18/19 wording | Closed |
| N-P3-16 draft row text | Mostly closed (U4 in item 1 and "Decided by"; A2 no longer pre-commits; Sources complete). New text defects in the draft (N-P4-6) |
| N-P3-17 `--draft-void` placement | Closed (in `D.RRG.4`) |
| N-P3-18 zero approvals | Closed |

### Plan B passes 1 and 2

M1 to M5, NB-1 to NB-13, P2-M1, P2-M2 and N1 to N17 re-checked against revision 4: no regression. Pass 2 N17 (non-strict combination) is still only a residual; P4-M5 asks for its exception form. Pass 1 U2's live test precondition no longer fits the design (N-P4-4).

### Closed packet (passes 1 to 5)

Q1 (O82 conflict), Q2 (third-loop deadlock), Q3 (reading in place of an exception), NB1 to NB10 and U1: re-checked, still closed or carried as stated in pass 3. Q3's pattern recurs once (P4-M5).

## Answers to the focus items

### 1. Does revision 4 close exception C as the owner defined it?

**Definition and split.** `VERIFIED` (plan lines 66-75, 274; draft row item 3(a)): closure is `EG.RRG.1` + `EG.RRG.3` + `EG.RRG.7` and the owner's row (`D.RRG.8`); `D.RRG.4` to `D.RRG.6` are off the closing path. The owner-action versus code split is honest: the second person, branch protection, the required check, the live tests and the closing row are owner actions; code supplies CODEOWNERS content, the hardening script, evidence and tests.

**But three of the closing-path Exit Gates can pass while their assertion is false, or cannot be met as written:**
- `EG.RRG.1` can record a "compensated pass" for U4 while the U4 route is open, because `RG-14(b)` is stateless (P4-M1).
- `EG.RRG.1` attests only the second account's independence, not the deputy's, and does not read classic bypass allowances (P4-M2).
- `EG.RRG.7`'s live tests read "merge blocked", which a missing approval alone produces after B5, and its threshold demands a red "unrecorded gated PR", which the shell (no `RG-9`) cannot produce (P4-M3).

**Dates.** All weekdays except the B0 label. The chain B3 → B4 → B5 → B6 → B7 has no slack (stated honestly); B8 to B10 give seven days of slack after B10. Two unbudgeted items:
- `EG.RRG.1` needs the U4 result from B9 (11-27), yet `D.RRG.1`'s closure condition says "met … by 2026-11-20" and its "Depends on" is "None" (N-P4-2). B8's "apart from U4" is the right wording; the deliverable row is not aligned.
- B2 (plan approval by 10-30) ignores that this is pass 4 of 5: one material finding at pass 5 stops the plan at `BLOCKED_REVIEW_CAP` for an owner decision. The plan's own PR also cannot open until U5 is acknowledged in a merged row (Section 2; standard Section 18).

**Second reviewer unavailable.** Covered: deputy in CODEOWNERS, else the owner lowers protection first and records the row afterwards (Section 9 row 1). Sound once the deputy is independent (P4-M2).

**Failed live test.** Extension row proposed at once; the App route is a later revision. Honest. Note for the owner (focus 6): under documented GitHub behaviour U5 is likely to fail.

**Lapse handling to 12-11.** Extension proposed no later than 12-02, which leaves time for the two-day wait on the extension PR. A2 slips are separated and the O82 item (2) consequence (extend or roll back 4.0.0) is stated.

### 2. The hardened gate, attacked again

**Holds** (`VERIFIED` by reading Sections 8.3, 8.4, 11 and the `EG.RRG.7` grep list):
- `pull_request_target` with `branches: [main]`; the workflow runs from the default branch; no PR file is checked out or executed.
- Workflow-level `contents: read`; no secret, no cache, no `workflow_dispatch`, no `paths:`.
- Event values in `run:` limited to integers and SHAs; base ref and `changes.base` only through `env`.
- One `MAIN_SHA` for validators, contract, ledger and records.
- Per-command `http.extraheader`, `persist-credentials: false`.
- `-z`, `--no-renames`, mode rule (symlink and gitlink rejected in snapshots), three-dot diff.
- Double-validated `review/*` refspec; strict loader; casefolded NFKC names.
- Fork PRs get the base workflow with a read token.
- Existing workflows on `main` do not trip `RG-12`: no `statuses:`/`checks:`/`write-all`, no anchors, no job `name:` with `${{` (`git grep` over `origin/main:.github/workflows/`; the two `${{` matches in `ci.yml` and the one in `github-actions-cost-report.yml` are artifact `name:` inputs, not job names).

**Protected-workflow structural check: can a PR change anything that matters while passing it?** At PR time, no. The head copy runs only for triggers the head copy declares, and the pinned `on` (exactly `pull_request_target` and `push` on `main`) excludes every trigger that would run it before merge. Steps, `env`, `concurrency` and `if:` are not pinned, but they matter only after merge, which needs the second reviewer, a typed authorization and (after `D.RRG.5`) `RG-9`. During the shell phase (B7 to `D.RRG.5`) a step change that weakens the gate is review-enforced only. The plan states this ("the first merge of the workflow"), but it should name the shell-phase window explicitly (N-P4-9).

**Weak points:**
- **`RG-14(b)` (U4 compensating control) is defeated by a later non-base event** (P4-M1).
- **Live-test observable** (P4-M3).
- **U5.** Still `UNCONFIRMED` and unacknowledged. A `GITHUB_TOKEN` post is attributed to app 15368 (`DOCUMENTED`), and a user-owned repository has no push ruleset or required-workflow ruleset (`DOCUMENTED`, availability `UNKNOWN`). GitHub's docs say that when a check run and a commit status share a required name, both are required (`DOCUMENTED`, "Troubleshooting required status checks"). That favours blocking a forged *status*. A forged *check run* posted after the gate's red run is a different case (`UNKNOWN`: whether the latest same-name check run wins).
- **U2 test precondition** is impossible under the `branches` filter (N-P4-4).
- **Workflow file forms.** `RG-12` says `.github/workflows/*` in one place and `**` in another. A symlink or non-YAML file there (a `.gitkeep` exists on `main`) is handled only implicitly (N-P4-10).
- **Token header.** The base64 form of the token in `http.extraheader` is not masked automatically (`ASSUMED`); add `::add-mask::` (N-P4-11).

**Bootstrap.** The first merge of the shell is honestly review-enforced. `RG-9` does not exist until `D.RRG.5`, which is the root of P4-M3.

### 3. The record chain

- **Voids.** The pass 3 structure is in place. One defect remains: `RG-2` is part of the chain re-check in `RG-9`, and its "previous non-voided record" changes after a void (P4-M4).
- **Can a void hide or erase an unfavourable pass?** A valid record cannot be voided (`RG-13`). An invalid one can be, with an owner ledger row whose text contains the path. Two gaps:
  - The effect of a voided record's blocking `stop` (`BLOCKED_OSCILLATION`, `BLOCKED_REVIEW_CAP`) is undefined. A void could remove the need for an `owner_reason_ref` after an oscillation stop.
  - `RG-15`'s fresh-final-reviewer check runs over non-voided records only, so a session that wrote a voided record can sign the final pass.

  Both are bounded by the owner's row and the second reviewer (N-P4-8).
- **What binds the owner?** An `O<n>` row existing at the first parent of the adding commit, with the path in its text; meaning is R6. After `D.RRG.1` the row's PR also needs the second reviewer. If PR #690 merges, agents may merge non-reserved ledger rows. A void authorization is an "owner-approved reason" and so reserved under #690's text, but the validator cannot tell who merged a row (note in N-P4-5).
- **Cap reset.** Not possible: voided records keep their slots, and a loop opens only after a passing stop.
- **RG rule consistency.** `RG-1`, `RG-8`, `RG-9` and `RG-13` agree with Section 8.2. Two exceptions:
  - The shared workflow path. `RG-11` assigns a path to the "latest deliverable", but `D.RRG.7` (by ID) and `D.RRG.5` (by order) are both "later" depending on the reading (N-P4-9).
  - `RG-2` after a void (P4-M4).
- **`RG-10`.** Push job only, state-based. It never blocks a repair. Squash, rebase and merge commits are covered because it compares bytes.
- **Force-push.** Forces a `full` pass. Holds.
- **Concurrent evidence PRs.** Same path, so an add/add conflict or a no-op that `RG-8` keeps red. Holds.
- **Non-strict combination.** Detected by `RG-10`, not enforced, and covered by no exception after A2 ends (P4-M5).

### 4. Standard conformance, Governing Decisions, draft row

- **Structure.** Sections 6, 7 (validity and revalidation triggers on every Exit Gate), 9, 9.1, 13.1 and 18 conform. The Section 18 acknowledgement comes before the plan's PR (Section 2). Dependencies: `D.RRG.1` declares none but needs `D.RRG.7`'s U4 evidence (N-P4-2).
- **Governing Decisions.** No ledger edit. Relayed decisions are `DOCUMENTED` and "bind only when a ledger row merges".
- **Draft row (honesty and completeness):**
  - **Unenforced rules and exceptions A1 to A4.** A1 to A4 now cover the five sections and everything outside them. One deterministic rule left unenforced by Plan B (merged bytes equal reviewed bytes under `strict: false`) falls under A2 only until A2 ends, then under nothing (P4-M5).
  - **"Unapproved" options.** Still two, accurately flagged; the owner has not chosen. Option 2 is the one CI can carry out.
  - **Claims beyond the owner's decision:**
    - Item 3(a) puts "listed with a named deputy" inside the owner-relayed route paragraph. The deputy is the planner's addition (from N-P3-5), and nothing requires the deputy to be independent (P4-M2).
    - Item 3(a)'s description of the U4 compensating control ("fails an edited-base event until a new commit dismisses the approval") describes a behaviour the plan cannot implement (P4-M1). Fix it before any copy, because the ledger is append-only.
    - Revision history skips revision 3, and Context (i) is garbled (N-P4-6).
  - **Row ID.** `O86` collides with open PR #690, which adds a row `O86` (`VERIFIED`, `gh pr diff 690`). The draft says to re-check before copying, but the plan hard-codes O86 in Document control, Sections 1, 2 and 15 (N-P4-5).

### 5. Internal consistency, Exit Gates, rollback

- **Sections 1 to 16 and the registry** are consistent except the items listed under the findings: P4-M1 to P4-M4, N-P4-1 to N-P4-4, N-P4-9, N-P4-12 and N-P4-13.
- **Exit Gates.**
  - `EG.RRG.2`, `EG.RRG.3`, `EG.RRG.5`, `EG.RRG.6` and `EG.RRG.8` are falsifiable.
  - `EG.RRG.1` and `EG.RRG.7` are not falsifiable as written (P4-M1 to P4-M3).
  - `EG.RRG.4`'s void fixture (b) contradicts `RG-2` (P4-M4).
  - `EG.RRG.1` uses both `LAPSE` and `FAIL` as its failure verdict (N-P4-3).
- **Rollback.** 14.2's owner-first order is right with `enforce_admins: true`, with one deadlock: step (1), "merge a ledger exception row first", is itself blocked when the trigger is a false reject that blocks every PR (N-P4-7). The `D.RRG.1` rollback (owner restores protection; CODEOWNERS revert; ledger row) is stated.

### 6. Owner decisions versus planner defects

**Owner decisions:**
- **P4-M5:** accept the non-strict merged-bytes gap as a scoped exception (for example, add it to A3 with the 2027-01-31 expiry), or choose strict mode or a merge queue (availability `UNKNOWN` on a user-owned repository).
- **U5:** acknowledge it in the ledger before the plan's PR opens (standard Section 18).
  - Under documented GitHub behaviour the U5 live test is likely to show a forged check run satisfying the context, with no structural fix available on a user-owned repository. That would make `EG.RRG.7` `FAIL` and force an extension.
  - The owner may want to decide now, rather than at B9, whether U5 gets a U4-style rule. U5 gives an attacker no capability beyond what the admin-level agent identity already has (Section 15 row), so it could be a recorded residual with a detective control: a read of check runs and statuses on gated PR heads.
  - Alternatively, the owner can schedule the App route as a plan revision now.
- **U4 if `RG-14(b)` cannot be made stateful within `contents: read`:**
  - add `pull-requests: read` to the pinned permissions (a security-controlling change), or
  - treat an approval that survives a retarget as `FAIL` outright.
- **The deputy:** must be held by a person other than the authoring human, attested like the second account (P4-M2 is a planner defect in the gate; who the deputy is belongs to the owner).
- **Which row gets ID O86** (#690 or this consolidated row).
- **The "unapproved" option; confirm or strike the extension of the U1 position to U2 to U5; A2 pre-extension at 11-20; SecOps role and whether human.**
- **Every `.github/` push, live test and user-token status post.**
- **Whether descendant instruction files (`agent-skills/AGENTS.md`, `agent-skills/CLAUDE.md`) are governance adapters for Section 8.1.1** (N-P4-11 lists the evidence).

**Planner defects:** P4-M1 to P4-M4 and N-P4-1 to N-P4-14 except the owner parts named above.

## Findings

| # | Sev | Finding | Evidence (label) | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| P4-M1 | Medium | **The U4 compensating control `RG-14(b)` cannot do what the owner's rule relies on: it is stateless, so a later non-base event turns the check green while the surviving approval stays.**<br>**Trace.** (1) Layer 3: "(b) an `edited` event whose payload carries a base change fails the check until a new commit is pushed". The script sees only the current event (`CHANGED_BASE: toJSON(github.event.changes.base)`), and the workflow is pinned to `permissions: contents: read`, so it cannot read the PR timeline or any earlier run. (2) The trigger types include `edited` (fires on a title or body edit) and `reopened` (layer 3; Section 8.3 trigger bullet). (3) U4 scenario: the second account approves a PR whose base is `x`, which already holds a governed change. With `branches: [main]` the gate does not run on base `x`. The author retargets to `main`: an `edited` event with `changes.base` fires, and `RG-14(b)` is red. (4) The author edits the title, or closes and reopens the PR. The new event carries no `changes.base`, `RG-14(a)` passes (base is `main`), and in the shell phase nothing else fails. The newer `plan-review-gate` run is green (`ASSUMED`: the latest run of a name decides). (5) If GitHub keeps the approval on retarget (U4), the PR is mergeable without a fresh approval of the governed change against `main`. (6) The U4 live procedure tests only "push a new commit; observe", so `EG.RRG.1` records "compensated pass (`RG-14(b)` in place and tested)" while the route is open. That is exactly the case the owner's rule (relayed; draft row item 3(a)) makes a `FAIL` | `VERIFIED`: plan lines 565-572, 626-631, 655-664, 897, 903; draft row item 3(a). `DOCUMENTED`: GitHub `pull_request_target` `edited` covers title, body and base changes, and `reopened` carries no `changes`. Re-runnable by reading those lines | Make the control stateful or drop the compensated route. Options: (a) add `pull-requests: read` to the pinned permissions and fail while the PR timeline has a `base_ref_changed` event later than the last head push (a security-controlling change; review it under `D.RRG.3`); or (b) make an approval that survives a retarget a `FAIL` with no compensated pass. Either way, add title-edit and close/reopen steps to the U4 live procedure and a mutation test. Fix the draft row's item 3(a) wording before any copy | Yes (`EG.RRG.1` can pass on a false compensated pass; the owner's U4 rule is defeated) |
| P4-M2 | Medium | **`EG.RRG.1` does not establish independence for every approval path it creates.**<br>(a) **The deputy.** Section 8.1.1 and `EG.RRG.1` require the deputy among the effective code owners of every governed path. GitHub accepts the approval of any one listed code owner (`DOCUMENTED`). The threshold's attestation covers only "the second account is held by a person other than the authoring human and … no agent session can use its credentials". Trace: the owner names, as deputy, a second account the authoring human also holds (or one an agent can reach). Every `EG.RRG.1` condition passes. A governed PR authored by the main account is approved by the deputy account. Exception C is recorded closed with no independent review, against `EG.RRG.1`'s own assertion and O82 item 4.<br>(b) **Classic bypass allowances.** Section 1 requires "no bypass actor", and OD-B2 lists a "break-glass policy" as an open owner choice. The threshold checks bypass actors only in rulesets. Classic protection's `required_pull_request_reviews.bypass_pull_request_allowances` (users, teams, apps allowed to skip the review requirement) is not read. A bypass entry for the authoring account would pass `EG.RRG.1`; the blocked-merge test reads `mergeStateStatus`, which may still show `BLOCKED` while a bypass merge is offered (`UNKNOWN`) | `VERIFIED`: plan lines 42-50, 370-376, 897, 954; draft row item 3(a). `DOCUMENTED`: CODEOWNERS (one owner's approval suffices); classic protection API field `bypass_pull_request_allowances` | (a) Extend the attestation (and the draft row) to the deputy: a person other than the authoring human, credentials unreachable by agents, distinct from the second reviewer. Or require the deputy to be designated in the closing ledger row with that statement. (b) Add to the threshold: `bypass_pull_request_allowances` users, teams and apps empty (or, if the owner chooses a break-glass actor, not the authoring account). Optionally require `require_last_push_approval: true` | Yes (the Exit Gate can pass while its asserted invariant, independent review, is false) |
| P4-M3 | Medium | **`EG.RRG.7`'s live tests cannot tell a working bypass from a blocked one, and part of its threshold cannot be met in the shell phase.**<br>(1) B5 (11-12) sets one required approval. The U1, U2, U3 and U5 test PRs (B9) are not approved by anyone (only the U4 procedure has the second account approve). Every one of them is `BLOCKED` by `REVIEW_REQUIRED`, whatever the `plan-review-gate` context resolves to. The threshold, "the live test pull requests show blocked merge in every case", therefore passes even if a forged same-name check run satisfies the required context.<br>(2) The tests are specified as "each touching a gated path with no record", and the threshold says "Red … on the unrecorded gated PR". Gated-path-without-record is `RG-9`, which lives in `lint-review-records.py` (`D.RRG.4`) and is wired by `D.RRG.5`. The `D.RRG.7` shell runs only `GEN-1`, `RG-12` and `RG-14` (Section 8.1). In B9 an unrecorded gated PR is **green**, so that clause cannot be met. For U5 (where the test PR itself trips nothing), the genuine gate is green anyway, so a forged green proves nothing.<br>Effect: on the exception C closing path, `EG.RRG.7` either cannot pass as written (CHANGE_REQUEST late in the schedule) or passes without testing U1, U3 and U5 | `VERIFIED`: plan lines 129, 133, 342-343, 642-664, 903; standard Section 9.2. `DOCUMENTED`: `mergeStateStatus` is `BLOCKED` while a required review is missing | For each live test, give a red baseline that exists in the shell (the same test PR also trips `RG-12` or `RG-14`), have the second account approve the test PR so the check is the only remaining blocker, and read the resolved state of the `plan-review-gate` context (check runs, statuses and `statusCheckRollup` for the head SHA) as well as `mergeStateStatus`. Remove "red on the unrecorded gated PR" from `EG.RRG.7` (it belongs to `EG.RRG.5`) | Yes (closing-path Exit Gate not falsifiable for U1/U3/U5 and partly unachievable) |
| P4-M4 | Medium | **The worked void repair (fixture (b), the bootstrap case) still leaves the chain invalid, because `RG-9` re-runs `RG-2` against a new "previous non-voided record".**<br>**Trace.** `L1-01` (full, candidate A, invalid under `RG-6`) and `L1-02` (full, `stop: passing`, candidate B) are merged. When `L1-02` was added, `RG-2` required `fix_paths` = diff(A, B), so that is what it records. The owner's row and `V01.yaml` void `L1-01`. `RG-9` re-checks the non-voided chain with `RG-1` to `RG-7` and `RG-15` on every gate run. `RG-2` now compares `L1-02` with "the previous non-voided record": there is none. Under either reading (no previous means every path "appears in only one", or the rule is undefined) the expected `fix_paths` is no longer diff(A, B), so `L1-02` fails `RG-2` and the chain stays red. Section 8.2 says "the chain is valid with no new slot". The same recomputation breaks any record after a mid-loop void (its recorded `fix_paths` and its `delta` legality were judged against the voided record's snapshot and findings), so voids cascade. `EG.RRG.4` requires the void fixtures to "behave as Sections 8.2 and 8.4 state", and the two sections contradict each other here | `VERIFIED`: plan lines 433-457 (voids, worked repair), 681-703 (`RG-2`), 737-745 (`RG-9`), 900 (`EG.RRG.4`). Re-runnable by applying the rules in order | Define `RG-2` (snapshot recomputation, `fix_paths` equality and `delta` legality) as checked only when the record is added, against the chain as it then stood, and exclude it from `RG-9`'s re-check (keep the record-only structural parts). Or compute "previous" including voided records. Define the first-record case explicitly. Add a fixture where a later record exists after a mid-loop void | Yes (Invariant 4's only repair route fails for its own worked example; `EG.RRG.4` is self-contradictory) |
| P4-M5 | Medium (owner decision) | **A deterministic Section 18 rule stays unenforced after A2 ends, with no scoped exception.** Plan Section 1 lists "byte-level combination of separately reviewed pull requests on a non-strict branch (a watched, non-required signal only)" among what it leaves unenforced. Section 15 records it with expiry "until strict mode is chosen". `RG-10` detects it on `main` after the merge but blocks nothing. Draft row: A2 covers the Section 9, 14 and 18 rules "for the gated chain of Plan B" only until `EG.RRG.5` and `EG.RRG.7` pass; A3 covers those rules only "for every packet outside Plan B's gated chain"; A4 covers rules outside the five sections. From the end of A2, merged gated bytes that no reviewer saw (standard Section 18: "Any byte or packet change invalidates both reviews"; Section 17.4) are a deviation from a MUST outside every exception. That breaches the Document control rule (scope, reason, expiry, affected Exit Gates) and Plan B's own Section 3.3. It is the P3-M5 / Q3 pattern | `VERIFIED`: plan lines 83-91, 93-106, 222-223, 746-755, 963; draft row item (2); standard Document control, Sections 11, 17.4, 18. Trace (pass 2 T2): two green PRs for one deliverable both merge under `strict: false`; `main` holds bytes no record covers | Owner decision (`AGENTS.md` Section 0). Planner: add this rule to A3's scope list in the draft row (with A3's expiry), or record it as its own scoped exception, and change Section 15's expiry to that date | Yes (Document control MUST); resolution is the owner's |
| U5 | `UNCONFIRMED` (security, Tier A), carried | Cross-branch status or check-run post. Planned live test only. **Not acknowledged** in any row; the plan's PR cannot open until it is (standard Section 18). See focus 6 for the likely outcome | `DOCUMENTED` | Owner acknowledgement in the consolidated row before the plan's PR opens; owner decision on its outcome rule | No (needs owner acknowledgement) |
| U1-U4 | `UNCONFIRMED`, carried | Hardened as specified. Acknowledged only in the unmerged draft row (U1 also in O84) | Plan Sections 8.3, 15 | Keep them until the live tests | No (needs owner acknowledgement) |

Non-material (fix in the next revision):

| # | Finding | Evidence | Suggested change |
| --- | --- | --- | --- |
| N-P4-1 | B0 says "from Mon 2026-10-20"; 2026-10-20 is a Tuesday | `date -d 2026-10-20 +%a`; plan line 124 | "Tue" |
| N-P4-2 | `D.RRG.1` "Depends on: None" and its closure "`EG.RRG.1` met … by 2026-11-20 (B8)", but `EG.RRG.1` reads the U4 result from `EG.RRG.7`'s live session (B9, by 11-27). B8 says "apart from U4"; the deliverable row does not | Plan lines 132-133, 270, 897 | Declare the dependency on `D.RRG.7`'s U4 evidence (not on its closure), and give `D.RRG.1`'s closure the B8 wording |
| N-P4-3 | `EG.RRG.1` threshold says a failed condition is `LAPSE`, and a failed U4 is `FAIL` | Plan line 897 | Use one verdict |
| N-P4-4 | The U2 live test, "open against a non-`main` base so the gate is green", cannot be set up: with `branches: [main]` the gate does not run on a non-`main` base. `RG-14(a)` is defence in depth only | Plan lines 565-572, 647-648; `D.RRG.7` Tests column | Reword: no green exists before the retarget; the `edited` run after it is red; then the P4-M1 steps |
| N-P4-5 | Ledger ID `O86` is also used by open PR #690 (`+\| O86 \| 2026-10-19 \| Ledger row O78 …`). Plan B hard-codes O86 in Document control, Sections 1, 2, 15 and the draft file name. If #690 merges, agents may merge non-reserved ledger rows; `RG-13` and `RG-4`/`RG-5` cannot tell an owner merge from an agent merge (bounded by the second reviewer and R6) | `VERIFIED`: `gh pr diff 690`, `gh pr view 690` | Owner picks the ID. Refer to "the consolidated row" until it merges; note the #690 interaction under R6 |
| N-P4-6 | Draft row: (a) revision history lists 1, 2 and "this revision 4", with no 3; (b) Context (i) says "the rules of Sections 6 and 11 outside the five sections O82 names", but Sections 6 and 11 are among the five; (c) item 3(a) presents the deputy inside the owner-relayed route; (d) the U4 control wording (P4-M1) | Draft row at `65e8769b` | Fix before any copy (append-only ledger) |
| N-P4-7 | 14.2 step (1), "if A2 has ended, merge a new ledger exception row first", deadlocks when the trigger is a false reject that blocks every PR: the ledger PR is blocked too, and `enforce_admins` stops the owner | Plan lines 848, 916-924 | For a false reject: remove the check first, then record the row the same day |
| N-P4-8 | A voided record's blocking `stop` (`BLOCKED_OSCILLATION`, `BLOCKED_REVIEW_CAP`) has no stated effect, and `RG-15`'s fresh-final-session check ignores sessions used in voided records. A void could therefore erase an oscillation stop or let a used session sign the final pass. Bounded by the owner's row | Plan lines 441-447, 708-712, 775-779 | State that a voided record's non-passing stop and its reviewer session still count |
| N-P4-9 | `RG-11` gives a path shared by two deliverables to "the latest deliverable". The workflow file is in `D.RRG.7`'s and `D.RRG.5`'s cells, and "latest" is `D.RRG.7` by ID but `D.RRG.5` by order (Section 8.4 says `D.RRG.5`). With the map as stated, the shell workflow merged in `D.RRG.7` needs a `D.RRG.5`-chain record, or `RG-10` is red at bootstrap. Name the shell-phase window in which a weakening step change to the protected workflow is review-enforced only | Plan lines 756-764, 781-790, 670-677 | Define "latest" by dependency order; say that `D.RRG.7`'s code PR also needs a `D.RRG.5` record for the workflow; add the shell window to "what stays review-enforced" |
| N-P4-10 | `RG-12` says `.github/workflows/*` in layer 2 and `.github/workflows/**` later. A symlink (`120000`) or a non-YAML file in that directory (`.github/workflows/.gitkeep` exists on `main`) is handled only by the loader failing | Plan lines 607-625; `git ls-tree origin/main .github/workflows` | One glob; reject non-`100644` modes there; say how non-YAML files are treated |
| N-P4-11 | Section 8.1.1 / OD-B2: descendant instruction files `agent-skills/AGENTS.md` and `agent-skills/CLAUDE.md` exist, are not code-owned, and rank above `AGENTS.md` within their directory (`AGENTS.md` Section 0). `check-build-phase-adapters.py` scans such files (`INSTRUCTION_FILES`). Also: the base64 `http.extraheader` value is not auto-masked (`ASSUMED`) | `VERIFIED`: `git ls-tree -r origin/main`; CODEOWNERS; validator lines 47-52 | List them in OD-B2's options (or `**/AGENTS.md`, `**/CLAUDE.md`, `**/GEMINI.md`). Add `::add-mask::` for the encoded header |
| N-P4-12 | OD-B1's temporary control lists primary deliverables without `D.RRG.2`; B1 cites `OD-B1` (a risk row) as an owner decision | Plan lines 125, 953 | Align with Section 1 |
| N-P4-13 | Section 8.1 "Order of merges" puts `D.RRG.8` before `D.RRG.4`, while the dependency columns let `D.RRG.4` proceed without `D.RRG.8` | Plan lines 349-353, 274-275 | Say the order is expected, not a dependency |
| N-P4-14 | B2 does not reflect that this is pass 4 of 5 (a material finding at pass 5 stops at `BLOCKED_REVIEW_CAP` for an owner decision), or that the plan's PR waits for the U5 acknowledgement. Whether the `D.RRG.7` implementation review must also review the B9 live-test results (RRP-P5 inputs say so) is not scheduled between B9 and B10 | Plan lines 126, 233, 133-134 | Add both to the honest assessment; say whether a post-live-test security review is required |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| PR edits the validator or hardening script | `main` copy under `pull_request_target`. Blocked |
| PR adds `pull_request:` (or any other trigger) to the protected workflow | Pinned shape fails `RG-12`. Blocked (P3-M4 closed) |
| PR changes only steps of the protected workflow | Passes at PR time; matters only after merge; review-enforced in the shell window (N-P4-9) |
| Same-named, expression-, matrix- or case/NFKC-variant job in another workflow | `RG-12(a)`/(b). Blocked at the gate; GitHub resolution is U1 |
| Zero-width character in a job name | Not normalised by NFKC; GitHub matching `UNKNOWN`; likely harmless (exact match) |
| Existing workflows on `main` tripping `RG-12` | None found (`git grep`) |
| Retarget after an approval, then title edit or close/reopen | `RG-14(b)` red only on the base-change event; later event green. Open (P4-M1) |
| Retarget after a green run | No green can exist on a non-`main` base (filter). Holds; test wording off (N-P4-4) |
| Forged status or check run, same PR or another branch (U3, U5) | Not seen by `RG-12` for other branches; app binding does not separate `GITHUB_TOKEN`. U5 open, unacknowledged |
| Live test with an unapproved test PR | Always `BLOCKED` by review; cannot detect a bypass (P4-M3) |
| Deputy held by the authoring human | `EG.RRG.1` passes; independence lost (P4-M2) |
| Authoring account in classic bypass allowances | Not read by `EG.RRG.1` (P4-M2) |
| Expression injection (base ref, branch, file names) | `env`, integer/SHA allow-list, `-z`, double regex. Blocked |
| Hostile refs and paths (`..`, `.lock`, newline, option-like, symlink, gitlink) | Pattern, `-z`, mode rule. Fail closed (N-P4-10 for workflow files) |
| Void of a valid unfavourable record | `RG-13` rejects |
| Void to reset the cap | Slots kept. Blocked |
| Void of a record carrying `BLOCKED_OSCILLATION`; reuse of a voided record's session for the final pass | Undefined / allowed (N-P4-8), bounded by the owner's row |
| Worked bootstrap repair (fixture (b)) | Chain still red via `RG-2` re-run (P4-M4) |
| Two evidence PRs for one pass | Same path; conflict or a no-op `RG-8` keeps red. Holds |
| Force-push between passes | Forces `full`. Holds |
| Two green code PRs combining on `main` | `RG-10` red after the fact; no exception after A2 (P4-M5) |
| Revert of a gated deliverable once required | 14.2 owner-first order. Holds, except step (1) deadlock in a false reject (N-P4-7) |
| Second reviewer away | Deputy, else lower first. Holds, given P4-M2 |
| Ledger ID collision | #690 uses O86 (N-P4-5) |

## Not proven by this review

- **GitHub behaviour:** U1 to U5; whether approvals survive a base change; whether the latest same-name check run decides; which SHA `pull_request_target` check runs attach to; whether `mergeStateStatus` shows a bypass; rulesets and push rules on a user-owned private repository; masking of the encoded token.
- **Independence:** the planner's model is unknown, so Tier 2 is not proven. No separate Verifier session re-ran my traces.
- **Code:** none exists yet.
- **Relayed owner decisions:** all `DOCUMENTED`; whether the owner typed them is `UNKNOWN`.

## Count

Pass 4 of 5 for Plan B. **One pass remains** under the default cap; a material finding at pass 5 stops the plan at `BLOCKED_REVIEW_CAP` for an owner decision.

- **Material:** 5. P4-M1 to P4-M4 are planner defects. P4-M5 is a MUST gap whose resolution is the owner's.
- **`UNCONFIRMED`, security area:** 5 carried (U1 to U5). U5 is still unacknowledged, and each needs the owner's ledger acknowledgement before the plan's PR opens.
- **Non-material:** 14 (N-P4-1 to N-P4-14).

The plan must not be marked `Specified`.
