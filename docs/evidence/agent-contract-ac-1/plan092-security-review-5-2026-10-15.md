# Security review 5: PR #642, plan AGENT-CONTRACT-PLAN 0.9.2 (DRAFT)

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial, fresh review of the fifth head (read-only) |
| Model | `claude-opus-5-5` (self-report, not authenticated); the Builder is `claude-sonnet-5-5` (relayed) |
| Head reviewed | `ae2e3d568cb0944b64183d4d711486ff5ff04b14` (branch `docs/ac1-plan-0-9-2` fetched by name into a new scratch clone `sec5`; equals `gh pr view 642` headRefOid; PR OPEN, draft) |
| Base | `origin/main` `de6065c8d137f177054093cc4d5f689c5d8ea054` (= merge base) |
| Target | `docs/agent-contract-consolidation-plan.md` 0.9.1 -> 0.9.2, plus eight added `plan092-*` records; net `git diff origin/main...HEAD` (9 files: 1 M, 8 A) |
| UTC window | 2026-10-15T16:35:19Z to 2026-10-15T16:39:24Z (`date -u`), report written after |
| Independence | Did not author the change; different model from the Builder; no contact with the parallel Tier 2 reviewer; no cluster, credential, secret, tenant data or break-glass kubeconfig used; only the four allowed validators run; scratch git repos only in my scratch directory |
| Scope | Round-4 findings and regressions (owner exception, relayed, `UNKNOWN` to a repository reader) |

## Verdict

**REQUEST CHANGES.** One new material finding (S5-M1). The closing-ledger-row design works in the scratch tests and fixes the round-4 findings. But it only binds once 0.9.2 is approved. Until then the approved 0.9.1 text (O60) still says EG3 is `PENDING` "until" a run is recorded, and its locked assertion takes as closure head any commit "that proposes the EG3 `PASS` Result, at or after the owner-approved revision". A 0.9.2 commit merged to `main` as a DRAFT (the pattern of #637 and #638) says in words that it "proposes `PASS`". A recorded run at that commit could be read as EG3 `PASS` under 0.9.1 and O60 item (5), with no closing row and no owner decision. One sentence closes this. Two Low and three Info findings.

## Per-check results

1. **Activation design, scratch repo `t5`** (exact pathspec from the cell, run at the top level unless stated). `VERIFIED`.
   - S1 record, then closing row: empty, passes.
   - S2 merge-commit trap: branch commit B empty; `main` tip M (with `docs/new.md`) non-empty. Caught by the pre-row check at the `main` tip.
   - S3 covered change before the closing row: non-empty, fails.
   - S4 stale run (earlier plan text): non-empty, fails.
   - S5 same S3 diff run from `docs/sub`: empty (false pass). The cell now makes such a run invalid. Correct.
   - S6 squash of the record onto unmoved `main`: empty, passes. Squash or rebase onto a `main` that gained a covered change: non-empty, fails. Unrelated `README.md` change: non-empty, fails (liveness, disclosed by T4-N1 text).
   - S7 race (covered change lands between the pre-row check and the row merge): pre-row empty, post-row tip non-empty. The cell says the row then has no effect. Correct, but nothing records the post-merge check (S5-L1).
   - S8 covered change then revert before the row: tip diff empty, while the text says any change "after the approved commit" blocks `PASS` (S5-I2).
   - S9 list edit under `docs/evidence/`: empty, but the cell now reads row 37 lists as at `324982e3`, so it covers nothing. Fixed.
   - S10 `docs/security/incident-runbook.md` with a v1.5 citation: empty, not searched. Disclosed limitation (locked pathspec).
   - S11 top-level `archive/z.md`: non-empty (not excluded). The limitation text says "`archive/`" (S5-I3). No top-level `archive/` exists at HEAD.
2. **Authority.** The closing row is an owner decision: it must quote the owner's typed decision, and a binding row needs that under Governing Decisions (c). A Builder or a reviewer file alone cannot meet it. The cell keeps reading `PENDING`; capability `Verified` (static) is stated as a target only. Not readable as `PASS` from the plan. **But** see S5-M1: a path to `PASS` without the owner exists through the still-approved 0.9.1 route. Independence of the runner is "independent" only; it does not say the runner's model differs from the Builder's, and the Builder picks the runner and could discard failing runs (S5-L2). The Builder drafts the approving row that names the "approved commit"; since the run searches that tree, a later choice gives no hole (no finding).
3. **Excluded paths.** Row 37 and its lists are bound to `324982e3` (`VERIFIED`: row 37 SHA-256 `834fde64...` equal at `324982e3` and HEAD; the eight list files exist at `324982e3`, none changed since). A later live reliance under `docs/evidence/**`, `**/archive/**` or `docs/security/incident*` is not searched; this is the O60-approved pathspec, now disclosed in the record. Bounded: a ledger row needs the owner's typed words to bind, and incident records rank as records. Not re-litigated. Covered changes `324982e3..main` are two one-line in-place edits (#641), so no listed line number has shifted.
4. **Locked cells.** Assertion and Pass threshold unchanged. The approved 0.9.2 commit "proposes `PASS`" and is after the approved revision, so it fits the assertion. No conflict, except as S5-M1 shows for a DRAFT commit.
5. **Round-4 findings.** S4-M1 applied (read at `324982e3`; limitation stated). S4-L1 applied (clean checkout, top level, recorded; subdirectory run invalid). S4-L2 applied (unedited report; closure record checks). S4-I1 applied (named by SHA). S4-I2 applied (closure record's Evidence Manifest). T4-M1 resolved by a different design (pre-row and post-row checks at the `main` tip). T4-N1 applied. T4-N2 applied (one code span, root rule). I-1 applied. T4-N3 is in the PR body; not checked by me.
6. **Integrity.** `VERIFIED`. Section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at HEAD, `origin/main`, `324982e3`. Sections 8 and 15 byte-identical to `main`. EG1, EG2, EG4, EG5, EG6 identical; EG3 differs only in cells 8 (Evidence) and 10 (Result). 14 OD rows identical. Plan: 0 CR, 0 tab, 0 Cc/Cf/Co/Cs, NBSP, BOM or U+FFFD. Eight records: 0 CR; the two round-4 records `cmp`-identical to the outside reports. Four validators exit 0.
7. **VG-1.** Mutation (both Status cells `APPROVED`, EG3 Result `` `PASS` (EG3 PASS; AC-1 Verified) ``): all four validators exit 0. Reproduces. Restored; `git status --porcelain` empty.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| S5-M1 | **Material** (Medium) | `VERIFIED` (0.9.1 Result cell on `main`: "`PENDING` ... until the owner approves 0.9.1, a binding ledger row authorizes section 15 row 37, and an independent security-specialist review records the run"; first two done by O60; locked assertion: closure head is "the closure candidate head that proposes the EG3 `PASS` Result, at or after the owner-approved revision"; 0.9.2 cell: "revision 0.9.2 (DRAFT) proposes `PASS`"; no sentence closes the 0.9.1 route) | EG3 Result cell, after "this revision does not edit its own EG3 Result cell afterwards." | Merge #642 as a DRAFT (as #637, #638 were). Have a reviewer run the searches at that commit and add the record. Under the approved 0.9.1 text and O60 item (5), EG3 reads `PASS` from the record: the closing row, the owner's decision and the `main`-tip checks of 0.9.2 are skipped, because 0.9.2 binds only once approved. | Insert: "Until a binding ledger row approves revision 0.9.2, no commit that holds this text is a closure candidate head, and this text does not propose the EG3 `PASS` Result in the sense of the EG3 assertion, under revision 0.9.1 or any other revision; a run at such a commit counts only under the conditions of this cell." Also, in history entry (d), after "recorded with exact commands and full output", add: "; until that approval no commit holding the 0.9.2 text is a closure candidate head". (Alternative without a text change: do not merge #642 before the owner's approval of 0.9.2; that is procedure, not a control.) |
| S5-L1 | Low | `VERIFIED` (scratch S7) | Same cell: "after the row merges, the same diff to the `main` tip must still print nothing" | No one is named to run it, no time is set, and no record holds it. A later run (after a revert, S8) can pass a row that was merged over a covered change. | Replace with: "after the row merges, the same diff from the approved commit to the first-parent `main` commit that merges the row must print nothing; the closure record runs it and records the command and output, and if it prints anything the row has no effect and a superseding row is needed" |
| S5-L2 | Low | `VERIFIED` (cell text) | Same cell: "an independent security-specialist run" and "The record is the independent reviewer's unedited report" | The Builder picks the runner and can start several runs and keep the one that passes. Independence from the Builder's model is not stated. | After "unedited report," add: "made by a reviewer that is not the Builder and runs on a model different from the Builder's, both stated in the record; every run of the searches made for this purpose is recorded, and a failed run is not replaced by a later one at the same run head," |
| S5-I1 | Info | `VERIFIED` (cell text) | Same cell, condition (a) | The Builder drafts the row that names the approved SHA; the owner's typed words need not name it. No hole (the run searches that tree), but the owner should see it. | Optional: "naming the approved commit by its SHA, which the owner's typed message also names" |
| S5-I2 | Info | `VERIFIED` (scratch S8) | Same cell: "If any file the searches cover changes on `main` after the approved commit and before the closing row" | Text blocks on any change; the diff check is tree-based and passes after a revert. Fail-closed text, but the two disagree. | Optional: "If the diff above prints anything for any `main` commit between the approved commit and the closing row" |
| S5-I3 | Info | `VERIFIED` (scratch S11; no top-level `archive/` at HEAD) | Same cell, limitation: "`archive/`" | The pathspec `**/archive/**` does not exclude a top-level `archive/`. | Replace "`archive/`" with "`**/archive/**` (archive directories below the top level)" |

## Commands

- `git clone --no-checkout <local repo> sec5`; `git remote set-url origin <origin>`; `git fetch origin +refs/heads/main:... +refs/heads/docs/ac1-plan-0-9-2:...`; `git checkout -B rev origin/pr`; `git log origin/main..HEAD`; `git diff --stat|--name-status origin/main...HEAD`
- Python `-I` word-level diff of the plan (main vs head); EG3 and row 37 read by cell; `grep '^| O60 ' docs/evidence/gate-ledger.md` read in full
- `git diff --stat 324982e3 origin/main` with the Pass-threshold pathspec and on `docs/evidence/agent-contract-ac-1/`; `git ls-tree` of the list files at `324982e3`; row 37 `sha256sum` at `324982e3` and HEAD
- `git show <rev>:<plan> | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for HEAD, `origin/main`, `324982e3`
- Python `-I` (`integ.py`): sections 8 and 15, EG and OD rows by cell, byte and character scan; `cmp` of round-4 records; CR count of the eight records
- Scratch repo `t5`: scenarios S1 to S11 with `git diff --name-only A X -- . ':(exclude)docs/evidence/**' ':(exclude)**/archive/**' ':(exclude)docs/security/incidents/**' ':(exclude)docs/security/incident-*'`; S5 from `docs/sub`; merges by `--no-ff`, `--squash`, `rebase`
- `python -I scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict` at HEAD and on the mutated copy; `git checkout -- <plan>`; `git status --porcelain`
- `gh pr view 642 --json headRefOid,isDraft,state,baseRefName`; `date -u`

## Limitations

- Owner messages, reading answers and the scope exception are relayed and `UNKNOWN` to me.
- I did not run the EG3 Pass-threshold searches or judge any hit. I did not check the PR body (T4-N3).
- Scratch repos model paths, not the real tree. Model identities are self-reported.
- Branch-protection settings (merge methods, linear history) not read.

## Failure proof

- S5-M1: `main` 0.9.1 Result cell reads "`PENDING` ... until the owner approves 0.9.1, a binding ledger row authorizes section 15 row 37, and an independent security-specialist review records the run of the searches named in the Pass threshold"; O60 items (1) and (2) meet the first two; the head's cell says "revision 0.9.2 (DRAFT) proposes `PASS`"; grep of the head finds no sentence saying a DRAFT 0.9.2 commit is not a closure candidate head.
- S5-L1: scratch S7 pre-row diff empty, post-row tip `docs/race.md`; S8 tip empty after revert.
- VG-1: with Status `APPROVED` and EG3 `PASS`, all four validators exit 0.
