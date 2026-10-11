# Verification Registry VR-1: build report

**Date:** 2026-10-09, updated through 2026-10-11. **Role:** builder (not the reviewer). **Base:** built on `261c621f753cb6ddad51d8594ad7628d4bac6e0d`; rebased on 2026-10-10 onto `origin/main` `bc84c05fd8d5af1ee8f99c324059cc4892443ae7` (PR #597).
**Governing plan:** `docs/Engineering Documents/verification-registry-vr1-plan.md` (saved byte-for-byte as supplied at revision 0.6; revision 0.7 added results and revision 0.8 records the closure, `closure.md`).
**Status of this report:** builder evidence only. It is not a review and not a closure. EG23 (independent review) is not done.

## What was built

| Deliverable | Files |
| --- | --- |
| D1 registry | `docs/verification/units.yaml` (102 units: 93 active, 2 deferred, 7 withdrawn) |
| D2 anchors | `docs/verification/anchors/*.anchor.yaml` (22 anchors, all `historical: true`, all `ratified: false`) |
| D3 derivation and dashboard | `scripts/generate-verification-dashboard.py`, generated `docs/verification/README.md` |
| D4 enforcement | `scripts/validate-verification-registry.py`, `tests/test_verification_registry.py`, `.github/CODEOWNERS`, `.github/scripts/classify-ci-changes.sh`, `.github/workflows/ci.yml` |

Initial states: 10 CLOSED (units 1, 2, 4, 5, 6, 7, 8, 9, 10, 12), 2 IN_PROGRESS (3, 11), 1 BLOCKED (51), 2 DEFERRED (21, 22), 7 WITHDRAWN (16, 17, 18, 23, 35, 36, 37), 80 NOT_STARTED (no VR-1 anchor). Component inventories: 1 `EXPANDED_MACHINE_READABLE` (unit 11), 93 `UNEXPANDED_PROVISIONAL`, 8 `EXPANDED_UNAVAILABLE` (3, 15, 51, 52, 53, 54, 55, 66).

## Commands and results (local, 2026-10-09)

| Command | Result |
| --- | --- |
| `python scripts/validate-verification-registry.py --registry docs/verification/units.yaml --dashboard docs/verification/README.md` | passed: 102 units, 22 anchors |
| `python -m unittest tests/test_verification_registry.py` | 60 tests, OK. The suite grew to 190 during the nine Tier 2 rounds and was cut to its critical tests on 2026-10-11 at the owner's request (see "Test suite scope") |
| `python scripts/lint-plan-template.py --require-canonical <plan>` and `python scripts/lint-plan-integrity.py <plan>` | both passed on the plan file |
| `python -m pytest -q tests/test_lint_plan_template.py tests/test_lint_plan_integrity.py tests/test_lint_pr_governance.py` | 65 passed |
| `python scripts/lint-provider-drift.py` | no blocking drift |

The GitHub workflow later ran on PR #597: runs 38080920947, 38127910740 and 38131153961, all successful (see `exit-gate-evidence-2026-10-11.md`).

## Hardening loop (CLAUDE.md section 14)

| Round | Finding | Fix | Attack tried | Result |
| --- | --- | --- | --- | --- |
| 1 | `bash` on Windows PATH is the WSL launcher; the classifier test failed | Test picks a bash that prints `ok` | Ran the classifier in a throwaway git repo for 8 paths | Pass |
| 2 | A boolean `id: true` equals `1` in Python and passed the id check | Ids must be `int` | Mutated unit 1's id to `true` | Rejected |
| 2 | Backslash source paths resolve on Windows and not on Linux | `safe_path` refuses backslashes | Anchor path `docs\evidence\...` | Rejected |
| 3 | Mutation testing of the validator: 12 mutants, 2 survived (closure `Closed:` line and failure markers were tested only in the parser) | Added tests that call `check_closure` on fixture files | Re-ran all 12 mutants | 12 of 12 killed |
| 4 | The EG21 CLI test was convoluted and copied unused trees | Simplified to copy the registry and anchors only | Tampered copy changed unit 51 to CLOSED | Exit 1, `INV9` |

Superseded by the later rounds: the hardening loop continued through five Tier 2 review rounds (see `tier2-review-2026-10-09.md`), with mutation runs against the reviewers' mutants and the builder's own on real clones. The dashboard text is checked by regeneration, not by a second independent renderer.

## Decisions the builder made that the owner may overturn

1. **Approval fields.** The plan asks anchors for an approver. The owner has not ratified any anchor. Closure and ledger anchors cite the owner instruction recorded in the source (`approved_by: repository owner (as recorded in the source record)`). Status anchors (units 3, 11, 51) say `pending`. Every anchor has `ratified: false`. The dashboard does not assert ratification: it shows a count of recorded ratification records (0 today), marked as structure-checked and author-unverified.
2. **Hash scope.** Ledger anchors hash the one cited ledger row, not the whole ledger, so appending rows does not break them. Hashes normalize CRLF to LF.
3. **Working-tree addendum.** The addendum is read from the approved git blob. A working-tree copy whose active or withdrawn tables differ fails validation (shadowing); prose changes such as new unit-register rows are tolerated.
4. **Unit 3 is `EXPANDED_UNAVAILABLE`.** Its approved packet (AR-1) covers the controller-recovery drill only, so an exact component claim would be false.
5. **Unit 11 vs the addendum.** The addendum register says `PLANNED`/`Coded`; the status record (2026-10-08) says not closed with a draft plan, now APPROVED rev 4. VR-1 records `IN_PROGRESS` and states the conflict as a limitation. Please confirm.
6. **O5 and units 35-37.** O5 says "Velero: not adopted" without unit numbers; the mapping comes from the addendum names (recorded as a limitation).
7. **Units with packets but no anchor** (15, 52, 53, 54, 55, 66) show `NOT_STARTED (no VR-1 anchor)`. That means unasserted, not untouched.
8. **No closure record has a canonical `Capability maturity` table**, so every historical maturity cell is `UNKNOWN`. The parser is tested on fixtures.
9. **Round 1 Tier 2 fixes** (2026-10-09) are recorded in `tier2-review-2026-10-09.md`; rounds 2 to 4 found further defects, dealt with in their dispositions; rounds 5 to 9 and two final-revision reviews followed; the last (`0c635620`) passed EG23.
10. **EC1 approval.** The plan requires the owner to approve the addendum authority before implementation. The build followed the instruction to build; the owner approved plan revision 0.6 and EC1 on 2026-10-10 (`owner-approval-2026-10-10.md`).

## Rollback

Revert every VR-1 commit (`git revert --no-edit bc84c05f..0c635620`, or after the merge `git revert -m 1 2880e435`); exercised 2026-10-11, the result is the base tree. No runtime, GitOps or historical record changed. Reverting restores `.github/CODEOWNERS`, the classifier and `ci.yml`.

## Residual risks

- The plan's Evidence Manifest was filled at revision 0.7 and completed at revision 0.8.
- Remote required-check state is unknown and out of scope (VR-3).
- Anchors become stale on any change to a cited closure or status file; the validator then fails until a successor anchor supersedes the stale one (a superseded anchor is no longer hash-checked).

## What the validator does and does not prove (current after round 4)

It proves: the 102 units and 93/2/7 split match the approved sequence blob; every asserted state has a hash-bound anchor of a permitted kind; each cited record exists, is unchanged since hashing, and has the required shape; owner decisions quote the ledger and keep builder-proposed text apart; historical results never reach the current-state view; the dashboard matches its inputs byte for byte.

It does not prove: that a closure record is true; who wrote a record, anchor or ratification record (any change to the repository can add one); that wording outside the positive form and the failure lists means what it says; that an approved packet covers a whole unit; anything about the present cluster or the remote settings. These limits are also printed at the top of the generated dashboard.

Plan rev 0.6 is unchanged. If the owner wants the limits recorded in the plan itself, that is a plan revision (0.7) and invalidates the review hashes.

## Known narrowings and false rejections (current after round 5)

- Owner decisions support only `DEFERRED` and `WITHDRAWN`; the plan's "bounded open state" for owner decisions is not implemented.
- A BLOCKED status quote must contain `blocked` or `not a closure`, must not be negated, and must sit under the cited heading's section.
- Failure wording counts only where a result is stated: a line starting `Result:`, `Verdict:`, `Status:`, `Outcome:` (or `Decision:` / `State:`) followed within a few words by a failure word (whole words, so "failover" is not a failure); a table cell under a Result, Status, Verdict or Outcome column (the header row is not checked); a bold failure word; a failure-only heading such as `## Reopened`; a line that begins with a failure word followed by a date, `on`, `by` or punctuation; and a short list of failure sentences. An honest record that states a failure word in those places is rejected; a rejection is a prompt to read the record. Only a line with a colon (`Closed:`) or `Closed on <date>` counts as a Closed line.
- Packet discovery uses only headings that begin with `Unit N` or `Units N ...` in the first 12 lines; a heading such as `Depends on Unit 66` does not make a plan that unit's packet.
- An `anchor_id` must begin with `U<unit>-<STATE>-` matching the anchor's own unit and state.
- The exact required Closed line is: `**Closed:** YYYY-MM-DD, on the repository owner's instruction ("<quote of 3 to 160 characters>").`, with a title `# Unit N (name): closure` (or `# Units N and M (name): closure`, using an em dash or a colon before `closure`).
- The classifier selects the verification job for changes under `docs/verification/`, `docs/evidence/`, `docs/Engineering Documents/`, the tooling, CODEOWNERS, the plan linters and the plan standard. A status record, governing plan or authority placed elsewhere could go stale without selecting it.
- Limitations text is dated: the unit 3 limitation describes the status record of 2026-10-08 and notes that later records, such as the 2026-10-09 drill evidence on current main, are not anchored here.
- A ledger-entry (`gate_ledger_entry`) anchor may cite only a `unit-N/closure[-date].md` record, never a gate closure such as `gates/gate-10/closure.md`, and supports only `CLOSED`.
- Rules that can reject an honest record, beyond the result-keyed ones above: a failure sentence anywhere in a line (for example "was reopened" about another unit; the passing gate-13 and gate-14 closures are rejected this way), a `Decision:` or `State:` line followed within a few words by a failure word ("Default state: blocked"), a line that starts with a failure word and punctuation ("Superseded: nothing."), and a Status, Result, Outcome, Verdict, Decision or State heading whose next line starts with a failure or weak word ("Open items: none."). Any Greek or Cyrillic letter rejects a closure. A rejection is a prompt to read the record.

## Test suite scope (2026-10-11)

At the owner's request the suite was reduced from 190 tests to 59 (60 after the final-revision review) that guard the plan's invariants, exit gates, fail-closed behaviour and security boundaries. Kept, by area:

| Area | What the kept tests prove |
| --- | --- |
| Baseline and data truth | The committed registry and dashboard validate; counts are 102 = 93 + 2 + 7; unit 51 is BLOCKED; the CLOSED set is units 1, 2, 4-10 and 12 |
| Inventory (INV1-INV5, INV14) | A missing or duplicate unit, a disposition that differs from the addendum, a component owned twice, an incomplete inventory claiming completeness, a machine-readable inventory that differs from its packet, and any unknown (for example current-state) field are rejected |
| Anchors (INV7-INV13) | An anchor inside the registry, a stale file or ledger-row hash, a state without an anchor, an orphan anchor, a multi-unit closure that omits a unit, a status record or owner decision closing a unit, a mismatched authority kind and a missing historical or approval field are rejected; CRLF does not change hashes |
| Owner decisions (EG13) | The owner's words are quoted verbatim, builder-proposed text is disclosed, the source is pinned to the gate ledger, a decision must name the unit, O5 stays recorded as delegated, and wrong-decision bindings are rejected |
| Sequence authority and input safety | A changed addendum blob or a shadowing working copy is rejected; paths cannot escape the repository; large inputs parse in bounded time |
| Historical vs current (INV14-INV17) | Canonical tables are parsed, missing tables give no values, historical results never reach the current view, the committed current view is all UNKNOWN, and an unmatched maturity row never leaks into a component |
| Dashboard (INV15, INV19) | Six states per component, byte-identical regeneration through the CLI, and rejection of any drift |
| Enforcement (EG19-EG21) | CODEOWNERS covers the governed paths, the classifier selects the job, CI runs the validator when selected, and the CLI rejects a bad registry |
| Conflicts and correction path (INV20, plan 8.6) | Conflicting anchors, a superseded anchor supporting a state, supersession cycles and forks are rejected; a successor anchor replaces a stale one; superseded anchors keep their structural checks |
| Status records and closure verdicts (INV10-INV12) | Status quotes are bound to their unit and section; the Closed line and title have one positive form; listed failure wordings are rejected and listed honest wordings accepted; fences follow CommonMark; a ledger-entry anchor supports only CLOSED |
| Ratification | A ratification record is checked for its hash, owner line, anchor line and an existing commit |

What was removed: per-round regression tests for individual wordings, mutant-specific edge cases (fence lengths, setext underline lengths, numeric limits on term and quote lengths, Greek and Cyrillic letters, component-id formats, free-text characters, the folder-unit rule, packet-discovery heading forms, the anchor-id format) and tests duplicated by others. Those behaviours remain in the code and are documented, but a regression in them would no longer be caught by a test.

Mutation check of the reduced suite (real clones, 2026-10-11): one mutant per vital rule, 18 in all. 15 killed. This check missed the INV3 rule (a withdrawn or deferred unit must keep its decision state): the final-revision review found that removing both INV3 checks passed every test, so `test_withdrawn_or_deferred_unit_keeps_its_decision_state` was added and kills that mutant. Of the original 18, the 3 survivors are redundant checks: the unit-count check (the exact-IDs check also fails), the disposition totals (the per-unit addendum comparison fails first) and the non-CLOSED guard in historical maturity (non-closed units only carry status and decision anchors, which return UNKNOWN anyway; a separate test checks the current view directly).
