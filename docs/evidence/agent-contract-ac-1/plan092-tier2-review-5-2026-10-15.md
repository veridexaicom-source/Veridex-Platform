# Tier 2 review 5: PR #642, plan AGENT-CONTRACT-PLAN 0.9.2 (DRAFT)

| Field | Value |
| --- | --- |
| Role | Review agent, Tier 2, adversarial, fresh review of the fifth head (not the author) |
| Model (self-report) | `claude-opus-5-5` (not authenticated). Author: Builder `claude-sonnet-5-5` (as relayed) |
| Head reviewed | `ae2e3d568cb0944b64183d4d711486ff5ff04b14` (branch `docs/ac1-plan-0-9-2` fetched by name into a new scratch clone `r5`; equals `gh pr view 642` headRefOid; PR OPEN, draft) |
| Base | `origin/main` `de6065c8d137f177054093cc4d5f689c5d8ea054` (= merge base) |
| Target identity | `docs/agent-contract-consolidation-plan.md` 0.9.1 -> 0.9.2 plus eight added `plan092-*` records; net `git diff origin/main...HEAD` (9 files: 1 M, 8 A) |
| UTC window | 2026-10-15T16:35:19Z to 2026-10-15T16:45Z (`date -u`) |
| Independence | Different model from the Builder; own clone and own scratch git repo (`t5/repo`); no contact with other reviewers; not the owner. Read-only: nothing edited, pushed or merged; no cluster, credential or secret touched; only the four allowed validators run. Owner messages and the cap exception are relayed and `UNKNOWN` to me |

## Verdict

**REQUEST CHANGES.** One new material finding (T5-M1): the post-merge check of the closing ledger row is tied to "the `main` tip", which moves. Read literally, any later covered change on `main` (for example the plan revision that updates Status after closure) makes that diff non-empty and voids the row after the fact. It must be pinned to the `main` commit that adds the row. Everything else in the new design holds: no circle, executable sequence, merge-commit trap closed, stale and subdirectory runs excluded. Two non-material findings, two Info.

## Per-check results

1. **Activation design, scratch tests.** `VERIFIED` (scratch repo `t5/repo`, exact pathspec from the cell, `git diff --name-status A X`, run from the top level):
   - (a) approved commit A; ledger row (a) appended; record squash-merged; closing row appended: diff A..tip before row EMPTY, after row EMPTY. Passes.
   - (b) merge-commit trap: `main` gets C adding `docs/new.md` ("CLAUDE.md Section 12"); record branch B from A merged `--no-ff` as M. `diff A B` EMPTY, `diff A M` = `A docs/new.md`. The new text judges by the `main` tip, so it fails. Closed.
   - (c) covered edit (`docs/sub/a.md`) then closing row: non-empty, fails.
   - (d) stale run at earlier commit E: `diff A E` = `M docs/plan.md`; also excluded by "A run at any earlier commit does not count".
   - (e) subdirectory: from `scripts/` a `docs/` change prints EMPTY (false pass); from `docs/evidence/` it prints `docs/evidence/gate-ledger.md` (false fail). The text now says a run from a subdirectory is invalid and requires the repository root. Covered.
   - (f) rename (`R100`), delete (`D README.md`), mode change (`M scripts/s.sh`), rename into `docs/evidence/` (`D docs/sub/a.md`): all non-empty, fail. New file under `docs/x/archive/`: EMPTY, consistent with what the searches exclude.
   - (g) squash merge and rebase merge of the record after a covered change on `main`: both `A docs/new.md`, fail.
   - (i) record and row both merged by merge commits on a clean `main`: EMPTY, passes.
   - (h) **later covered commit after the closing row**: `diff A <row commit>` EMPTY, `diff A <later main tip>` = `M docs/plan.md`. See T5-M1.
2. **Coherence and circularity.** `VERIFIED`. No conflict with the locked assertion and Pass-threshold cells: the approved 0.9.2 commit "proposes the EG3 `PASS` Result" in words and is the owner-approved revision; the threshold and assertion are unchanged. Not circular: the ledger rows (a) and closing row and the run record are all under `docs/evidence/**`, which the diff excludes, and the approved commit is a fixed SHA. Executable: the approval row lands after the approved commit; the last three approval rows (#631, #632, #639) each touched only `docs/evidence/gate-ledger.md` (`git show --stat`), so the same pattern keeps the diff empty. The design is stricter than O60 item (5) (which lets EG3 become `PASS` on the threshold alone); a stricter rule is not a conflict. The row 37 lists cited at `324982e3` have no commits since (`git log 324982e3..HEAD` on those files: 0).
3. **Authority.** PASS, `VERIFIED`. Status `DRAFT`; EG3 Result reads `PENDING` and "proposes `PASS`"; the cell says the closing ledger row is the owner's decision and quotes the owner's typed decision; the reading answers stay proposals gated on the approving row; O58 note intact (line 1169). `AGENTS.md` and `gate-ledger.md` unchanged; O60 is still the last row.
4. **Round-4 findings.** T4-M1: replaced by the closing-row design, merge trap closed (but see T5-M1). T4-N1: applied ("If any file the searches cover changes on `main` after the approved commit and before the closing row ..."). T4-N2: applied (one code span; repository root; clean checkout). T4-N3: PR body rewritten. I-1: applied ("this cell keeps reading `PENDING`"). S4-M1: applied (lists read as at `324982e3`; excluded paths stated as a limitation). S4-L1, S4-L2, S4-I1, S4-I2: applied. Section 16 row: 14 cells, eight records, heads `1b02ce44`, `b0c8b709`, `7e2c955a`, `dc041217`, Result `FAIL`, round-4 text matches both records.
5. **Integrity.** PASS, `VERIFIED`. Sections 8, 14 and 15 byte-identical at HEAD, `origin/main` and `324982e3`; 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at all three. EG1, EG2, EG4 to EG6 and all 14 OD rows byte-equal; EG3 differs only in cells 8 and 10. This head changes lines 365, 1023 and 1163 only. 0 control bytes, CR, backspace, tab, Cf/Co/Cs, NBSP, BOM or U+FFFD; no doubled backticks. Both round-4 records byte-identical (`cmp`) to the scratchpad reports. All four validators exit 0. `gh pr checks 642`: 13 skipping (draft), 0 failing. PR body accurate except T5-M1 wording ("and again after it merges") and T5-N2.

## Findings

| ID | Material? | Label | Where | Problem | Exact replacement text |
| --- | --- | --- | --- | --- | --- |
| T5-M1 | **Yes** | `VERIFIED` (scratch (h): `diff A <row commit>` EMPTY, `diff A <later main tip>` = `M docs/plan.md`) | EG3 Result cell, line 1023: "after the row merges, the same diff to the `main` tip must still print nothing, and if it does not the row has no effect and a superseding row is needed (a merge commit is judged by the `main` tip, not by the branch commit that adds the record)" | "The `main` tip" is not a fixed commit. Read at any later date, the diff includes every later covered change, so the closing row loses effect retroactively. That is certain to happen: O60 says a later plan revision updates Status and Approver, and closing AC-1 edits the plan. The pre-merge check ("immediately before the row is merged") cannot be checked afterwards, so the post-merge check is the only verifiable one and must be pinned. | "the same diff, run from the approved commit to the `main` commit that adds the closing row (taken on `main`'s first-parent history, so for a merge commit the merge commit itself, not the branch commit that adds the row or the record), must print nothing, and if it does not the row has no effect and a superseding row is needed; changes on `main` after that commit do not affect it". PR body: replace "(and again after it merges)" with "(and again from the approved commit to the `main` commit that adds the closing row)". |
| T5-N1 | No | `VERIFIED` (line 1169) | Closure Readiness, Mandatory Exit Gates bullet: "revision 0.9.2 (DRAFT) proposes `PASS` only when the owner approves 0.9.2 in the owner's own words, a binding ledger row records it, and the independent closure-head run of the Pass-threshold searches meets the threshold." | Stale: omits the closing ledger row, which is now the only route into force. | "revision 0.9.2 (DRAFT) proposes `PASS`, which comes into force only by a closing ledger row that quotes the owner's typed decision, and only when the owner approves 0.9.2 in the owner's own words, a binding ledger row records it naming the approved commit by SHA, and the independent closure-head run of the Pass-threshold searches meets the threshold under the conditions in the EG3 row." |
| T5-N2 | No | `VERIFIED` (line 365; PR body) | History entry (i) and PR body: "seven scenarios: ..." | Lists five scenarios. | "(tested in a scratch repository: a record then closing row passes; the merge-commit trap (empty at the branch commit, non-empty at the `main` tip), a covered change before the closing row, a stale run and a run from a subdirectory fail or are shown invalid)" (and the same, without "seven", in the PR body) |
| T5-I1 | Info | `VERIFIED` (O60 item (1); line 1023) | EG3 Result cell, after "a new revision with its own approval is needed" | A revision that only updates this plan's Status or Approver cells for 0.9.2 is a covered change; made before the closing row, it makes `PASS` impossible. Implied, not said. | Optional: "; this includes a revision that only updates this plan's Status or Approver cells, so such an update follows the closing row" |
| T5-I2 | Info | `UNKNOWN` (relayed) | PR body, "Review cap" bullet | It says fresh reviews of `ae2e3d56` start only after the owner types an exception; this review was started on a relayed exception I cannot check. | None; the owner should confirm the exception for this round. |

## Commands

- `git clone --no-checkout` (new clone `r5`); `git fetch origin +refs/heads/docs/ac1-plan-0-9-2:... +refs/heads/main:...`; `git checkout -B rev origin/docs/ac1-plan-0-9-2`; `git merge-base`; `git log origin/main..HEAD`; `git diff --stat|--name-status origin/main...HEAD`; `git diff --word-diff=plain dc041217 ae2e3d56`; `git diff -U0 dc041217 HEAD`
- `grep '^| O60 ' docs/evidence/gate-ledger.md` (read in full); `git show --stat 354ff39e 48b9efd5 a48f7f2c`; `git log 324982e3..HEAD --` row 37 list files
- `sed -n '/^## 8\. /,/^## 9\. /p'` (and 14, 15) `| sha256sum` and the 8.1 extraction at HEAD, `origin/main`, `324982e3`
- Python `-I` (`t5/chk.py`): EG and OD rows by cell, byte and character scan, changed-line list, section 16 row cells
- Scratch repo `t5/repo` (`t5/run.sh`): scenarios a, b, c, d, e, f1 to f5, g (squash, rebase), h, i with the exact pathspec
- `cmp` of the two round-4 records with the scratchpad reports
- `python -I scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`: all exit 0
- `gh pr view 642 --json headRefOid,isDraft,state,baseRefOid,body`; `gh pr checks 642`; `date -u`

## Limitations

- Owner messages, the reading answers and the cap exception are relayed and `UNKNOWN` to me.
- I did not run the EG3 Pass-threshold searches.
- Scratch repos model the paths, not the real tree. Identities are self-reported.
- Stop condition reached at T5-M1; the remaining checks were still completed because they were short.

## Failure proof

The validators do not read the Result-cell logic (`VG-1`); all four exit 0. T5-M1 is shown in `t5/repo`: after a closing row commit L with `git diff --name-only A L <pathspec>` empty, one later commit editing `docs/plan.md` makes `git diff --name-only A <main tip> <pathspec>` print `docs/plan.md`, so "the same diff to the `main` tip" no longer prints nothing.
