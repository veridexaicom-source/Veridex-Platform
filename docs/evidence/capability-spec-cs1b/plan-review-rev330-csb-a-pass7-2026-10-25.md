# CS-1b-A plan review, revision 3.3.0, pass 7 (advisory: over the 7.0.0 plan-review cap)

**The owner must decide under plan standard 7.0.0 Section 7.** CS-1b-A has used 6 review passes and 3 Planner revisions. The 7.0.0 Tier A plan-review cap is 3 passes and 2 revisions (gate check 1). This pass ran anyway, as the brief asks, and is advisory. The owner chooses one of: approve the last reviewed revision with the open findings accepted, allow one more revision and pass, or drop the plan.

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, `CAPABILITY-SPEC-CS1B-PLAN` revision 3.3.0 (CS-1b-A), status `DRAFT` |
| Packet commit | `6c940642390e6a4d52d1280e0291ef4a4a3e33ed` (PR #723 head, confirmed with `gh pr view`); plan blob `ed81b24d952ae557caf591a606ee86a3d0a6b7e5` |
| Pass | CS-1b-A review pass 7 (review Seq 13); Full Context Review; intended as the final pass, but over the 7.0.0 cap, so advisory |
| Reviewer | Reviewer role; Claude Code (VS Code extension), top-level session `71a27305-6948-473c-b16f-63a0ffd974b8` the owner started (row O120 item 2); `claude-opus-5-5`. Took part in no earlier pass on this plan, wrote none of the packet, its fixes or the brief. Not session `c9935f72-6a46-4549-b162-8609c64fd170` |
| Date | 2026-10-25, 16:23 to 16:31 UTC |
| Verdict | `CHANGE_REQUEST`: 4 Medium findings (M1 to M4), 6 Low/Info. The pass is not clean, so it cannot be the final Full Context Review |

## Gate checks

| # | Check | Result |
| --- | --- | --- |
| 1 | Which review cap applies | **VERIFIED facts, reviewer's reading of the rule.** PR #740 merged at 2026-10-23 15:27:22Z (merge `5b4ce405`), which made 7.0.0 the active standard. Revision 3.3.0 was committed at 12:39:56Z, before activation. This pass is the first pass on 3.3.0 and runs after activation. 7.0.0 Section 11 says a packet's "review and approval follow the version in force". Section 12 says "packets use the version in force at their latest approval" and counts "carry forward rather than reset". Document control says that "from activation 6.0.0 has no authority". Row O126 item (6) says "open plan pull requests under review keep their pass counts". No row grants CS-1b-A a transition exception (rows O127 to O131 and `ledger-pending/` checked). So the 7.0.0 plan-review cap applies to this pass, and the carried counts apply. CS-1b-A is Tier A for plan review: D.CSB.1 changes `.github/`, so the Section 10 process-document exception does not apply. Used: passes Seq 7 to 12 (six) and revisions 3.1.0, 3.2.0 and 3.3.0 (three; four if 3.0.0 counts, as the plan does). Cap: 3 passes and 2 revisions. **Over the cap.** The plan still states 6.0.0 caps (5 builder / 11 review) and a remaining budget (M1) |
| 2 | Approval route | **VERIFIED conflict.** Document Control "Owner / approver" and Section 6.2 row 1 say the owner's merge of PR #723 is the approval. `AGENTS.md` on main ("Plan approvals and review counts") and 7.0.0 Section 7 require three things: a typed owner message naming plan ID, revision and SHA; an `owner-approval-<date>-rev<rev>.md` record checked by `scripts/check-plan-approval.py`; and an owner report. The PR description has no owner report: it still describes revision 1.0.0 (D.CSB.1 and D.CSB.2 under "standard 6.0.0"). No approval record exists. The checker only checks records that exist, so a merge with no record passes CI (M2, M3). The Standard version row `6.0.0` is allowed by 7.0.0 Section 11 and is not a finding |
| 3 | Planner rule | **VERIFIED.** The transcript `c9935f72-.../subagents/agent-a04a66c954eaa1d21.jsonl` has 163 `"model":"claude-opus-5-5"` entries and no other model. It runs from 12:33:34Z to 12:45:03Z, and commit `6c940642` (12:39:56Z) falls inside that span. The provenance row for 3.3.0 matches. The owner's message to the parent session at 12:32:42Z was "use a new planning session". The parent reviewer session chose to start the planner as its own subagent. The parent edited no packet file: it wrote only its pass-5 record and a fix brief, both in its scratchpad. Independence: the parent session specified the 3.3.0 fixes, so it counts as a fix author and may not review 3.3.0. The plan already excludes it (Review Manifest Seq 13). Pass 5's verdict on 3.2.0 came before the planner started and is unaffected. This pass and Seq 14 are separate top-level sessions. Row O120 covers reviewers that are subagents of the planner, not a planner that is a subagent of a reviewer. No rule forbids this, so it is not a blocking problem (I-1) |
| 4 | Cited rows and PD times | **VERIFIED.** O89, O101, O104, O105, O109 to O111 and O114 to O125 each appear once on `origin/main` (`e9e68a49`). PD-1 to PD-18's Closed (UTC) cells match the merge minute of PRs #724, #732 to #737 (for example, #737 at 10:41:18Z for PD-18). Row O125 links to #738 (11:43:53Z) in the preflight |

## Checks (VERIFIED)

- Both plan lints pass on a `git archive` export of `6c940642`: template, `--require-canonical` and integrity. They also pass on a local merge of `6c940642` into `origin/main` using main's 7.0.0 lints, and `check-plan-approval.py` passes (3 records). I used Python 3.11.9 in a scratch virtual environment with the pinned lint requirements, and ran every script with `-I`.
- PR CI on `6c940642` passed: Fast validations and PR governance contract, run created 12:40:07Z.
- PR scope against the merge base: only `docs/plans/` and `docs/evidence/capability-spec-cs1b/` files. The PR touches no file under `scripts/` or `.github/`, and `scripts/lint-*` is unchanged.
- The 28 negative cases, the 14 step cases plus 1 whole-job case, and the 7 plan-lint cases match the counts in EG.CSB.1's lists.
- Lowering a threshold needs owner review. The 29-case floor is a literal in `ci.yml`, so changing it is a `.github/` change that the owner merges. The 28 cases live in the test file, which row O114 holds for the owner. The plan's own thresholds change only through plan review.
- Maturity (Section 7): the method is required to reach Coded, with Verified N/A. The catalog test is required to reach Verified (unit), with Declared, Reconciled and Running N/A. This matches the register's `N/A: repository-only` convention (`maturity-register.md` note) and standard Section 4.
- Ordering stop: if D.CSB.0 changes D2's schema inputs, D2 needs a new owner approval (row O101 item 2). Section 2, the Section 9 row, EG.CSB.0 (5) and the preflight all state this.
- Rollback (Section 14) agrees with the Section 6 Repair cells, both before and after D2 merges.

## Pass-5 findings: verification and attack

| ID | Fixed? | Attack and result |
| --- | --- | --- |
| L1 | Fixed as text: Section 3.1 rules (a) to (c) and EG.CSB.0 (1) and (4) | Hand re-run below. The rules do not yet make the re-run mechanical (L-1). The worked-join demand also adds a leakage path (L-2) |
| L2 | Fixed: consecutive token runs after NFKC normalisation and casefolding; path fields are unchecked; new negative case for `in-progress` | `inProgress`, `InProgress`, `notStarted` and `INPROGRESS` have no separator, so each is one token and passes check 5 (L-6). `done` against `undone` and `complete` against `completed` behave as stated |
| L3 | Fixed: `realpath -e` must equal the literal workspace path; EG cases cover `tests/`, `scripts/` and a symlinked plan-tests file | Blocked. A symlinked `GITHUB_WORKSPACE` resolves on both sides of the comparison. No EG case covers a symlinked `requirements-lint.txt`; the rule covers it, but no test proves it (optional) |
| L4 | Fixed: the Section 14 order line and the Section 6 Repair cell now agree | No contradiction left |
| L5 | Fixed: the provenance record has rows 3.2.0 and 3.3.0 | The 3.3.0 row gives "the commit ... that adds this row" instead of the SHA `6c940642` (optional) |

Pass-5 optional items. Handled: the archive route (Section 12), `--name-status -z`, the depth rule for `docs/plans/`, the wording for a pure re-case, the T-7 disposition, the `ci.yml` literal, the symlinked requirements case, the mis-cased `docs/Plans/` refusal, `-u PIP_CONFIG_FILE`, and scratch-PR opening in the preflight. Stated, but against 6.0.0 caps: the remaining budget (M1). Dropped without a reason: pinning the Python patch version (pass-6 O4).

### L1 hand re-run on unit 57 (Sections 8.6 and 8.7.3 at blob `64596f89`, identical on main and `6c940642`)

I applied rules (a) to (c), with the function grain of the D1 text (one function per trigger; seven kinds). The O- rows are treated as features. The normalised list, with my choice at each fork:

```
-;<no D1 kind>          T-01.6 integration suite (rule (c) example)
F1,F2,F3,F7;API         x10: T-01.1, T-01.2, T-01.3, T-01.4 delete and restore, T-01.5 folder CRUD (4), T-02.8 ZIP endpoint
F1,F2,F3,F7;UI          T-02.8 download flow
F1,F2,F3,F7;job         T-01.4 recycle retention (8.6 cell gives it to 57, not 93)
F24;event consumer      T-05.3
F4,F14;UI               x6: T-02.1 to T-02.3 (3), T-02.5 and T-02.6, T-03.6 to T-03.8 live dashboard
F5;UI                   T-02.4
F8;API                  x4: T-03.1 create, update, revoke, resolve token
F8;UI                   T-03.2
```

Two careful readers would **not** get the same list. The forks the three rules leave open are:

- **One behaviour, two 8.6 rows.** The T-02.5 to T-02.7 preview panel could be `F4,F14`, `F6,F21` (owned by 58) or their union. The same choice arises for the T-02.8 flow and the T-03.6 to T-03.8 dashboard. Rule (a) says "rows", plural, but rule (b) does not say which gap IDs go on the part a unit owns.
- **Gapless rows with several units.** T-02.9 names units 57 to 59 and T-03.9 names 57, 60, 75 and 79 to 80. Rule (b) decides ownership through a joined 8.6 cell, and these rows have none.
- **The rule (c) example has no valid kind.** A test suite such as T-01.6 is none of D1's seven kinds, and a reader may exclude it as not a function at all. Adding a kind changes D2's schema enum, which triggers row O101 item 2.
- **Function counts inside one row** (D1's split by trigger, for example the T-01.5 CRUD and the T-03.1 share endpoints) depend on interfaces the source does not state.

The gate stays falsifiable: divergence makes the diff non-empty, so EG.CSB.0 fails rather than passing wrongly. The claim in Section 3.1 that the rules make the re-run "mechanical" is not yet true.

## Material findings

| ID | Severity | Finding | Failure scenario | Fix |
| --- | --- | --- | --- | --- |
| M1 | Medium | The Review Manifest (Section 16 and the line under its table) states 6.0.0 caps ("5 builder iterations and 11 review passes") and a remaining budget ("one builder revision and three review passes"). Under 7.0.0 the cap is 3 passes and 2 revisions, and it is already exceeded (gate check 1) | A Planner or reviewer who follows the manifest runs revision 3.4.0 and passes 9 and 10. 7.0.0 Section 7 says the Planner stops at the cap and the owner decides | Owner decision under 7.0.0 Section 7. If the owner allows one more revision, restate the counts and caps under 7.0.0 |
| M2 | Medium | The approval route in Document Control, Section 6.2 row 1 and the Unit Register paragraph ("when this plan merges") conflicts with `AGENTS.md` "Plan approvals and review counts" and 7.0.0 Section 7. Under those rules, approval is a typed owner message plus a checked `owner-approval-...-rev3.3.0.md` record | The owner merges #723 as the plan text says, with no record. CI passes, because `check-plan-approval.py` checks only records that exist. A later Builder reads "Approval is the owner's merge", treats the plan as approved, and starts D.CSB.0, although no approval exists under the contract | Replace the route with the `AGENTS.md` route: a typed message, then the record, then the owner merges the PR that adds it (row O126 item 3). Key the register row to approval, not to merge |
| M3 | Medium | 7.0.0 Section 7 says the Planner MUST keep one owner report in the PR description. PR #723's description has none and still describes revision 1.0.0 | The owner decides about the cap (M1) without a list of findings and their status. Any approval record would copy a report that does not exist, and the checker refuses a record with no `## Owner report` | The Planner rewrites the PR description for 3.3.0 with the owner report: every finding of Seq 7 to 14 by severity and status, then open decisions |
| M4 | Medium | Document Control "Created / revised" and the Unit Register "Updated (UTC)" say `2026-10-23 14:30 UTC`. Commit `6c940642` was made at 12:39:56Z and the planner session ended at 12:45:03Z. The transcript shows the planner typed the value; it did not measure it. (3.2.0's `12:10 UTC` matched its 12:11:29Z commit) | An approval record must copy this field, and `check-plan-approval.py` compares it only with the plan file. A false time would go into the approval record undetected, and the owner added that time to the record as a security field (row O126) | Set the revised time to the real time of the next revision. Any new revision must use a measured `date -u` |

## Low and info findings (not blocking)

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| L-1 | Low | Rules (a) to (c) leave forks open (hand re-run above). The rule (c) example, T-01.6, fits no D1 kind | D.CSB.0 scope should also cover: (d) the gap IDs on a part-owned line, (e) ownership of gapless rows with several units, (f) whether test suites are functions, without adding a kind unless D2 is re-approved |
| L-2 | Low | New weakness introduced by the L1 fix. Section 3.1 asks for a worked join, and its own examples (T-02.4/F5, T-05.5/F29, T-01.6) are unit-57 rows. If the method uses them, the fresh re-run session on unit 57 reads part of the answer key, including the hardest rows with several units | Re-run EG.CSB.0 (4) on a unit that none of the method's worked examples uses, or require the examples to come from another unit |
| L-3 | Low | Section 3.1 says "`T` added to `--diff-filter`", which gives `AMT`. VERIFIED in a scratch repo: with `-M`, `--diff-filter=AMT` drops every rename (`R100` and `R099`), and only `AMRT` lists them. The EG.CSB.1 rename case would catch a literal build | Say "`R` and `T` added" |
| L-6 | Low | Check 5 splits only on non-alphanumerics, so camelCase or joined forms (`inProgress`, `INPROGRESS`, `notStarted`) pass in a structured value. Invariant 1 is then not fully enforced | Also match each term's tokens joined with no separator, and add a negative case. Alternatively, record the gap as a residual |
| I-1 | Info | The 3.3.0 planner was a subagent of the pass-5 reviewer session. The owner asked only for "a new planning session". The provenance row's "at the owner's request" is accurate as far as it goes. Row O120 does not address this arrangement | No change needed. The owner may want a row or a lesson saying whether a reviewer session may start the next planner |
| I-2 | Info | Stale wording. The preface says "The text of D.CSB.0 and D.CSB.1 is that of revision 2.5.0" and "Nothing ... reviewed under its new count". Preflight row Seq 9 to 12 and Section 15 assume an acknowledgement row under row O119 item (4). 7.0.0 makes approval itself the acknowledgement, but O119 still binds this plan, so the owner should say whether a row is still owed | Update with the next revision, if there is one. The owner decides the O119 (4) question |

## Blocked attacks

- Lowering the 29, 28, 14+1 or 7 thresholds without owner review: blocked (see Checks).
- A symlinked workspace root, a symlinked file or a symlinked `tests/` or `scripts/` folder: refused by the realpath rule as written.
- A pure move into an archive folder used to hide a plan edit: an edited move is listed as `R<100` and linted as added.
- Agent merge of D.CSB.1 or of a held input: forbidden by Sections 3.3 and 6.2 and the preflight (rows O89, O114, O117, O121). D.CSB.0's agent merge needs O89's interactive owner turn naming the PR.
- Mis-cased `Docs/` or `docs/Plans/` paths on main that the new refusal would break: there are none (VERIFIED, `git ls-files`).
- Scope creep beyond D.CSB.0 and D.CSB.1, or into `scripts/lint-*`: none.

## Not covered

- Nothing ran on a GitHub `ubuntu-slim` runner or on Python 3.12. The lints ran on Windows with Python 3.11.9.
- The method text, the D2 seed and the catalog test do not exist yet.
- Security beyond correctness belongs to Seq 14, which runs in parallel.
- My unit-57 list is one careful reading, not a reference answer.

This record is not an approval, a ledger row or a maturity claim.
