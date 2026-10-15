# Security review 4: PR #642, plan AGENT-CONTRACT-PLAN 0.9.2 (DRAFT)

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial, fresh review of the fourth head (read-only) |
| Model | `claude-opus-5-5` (self-report, not authenticated); the Builder is `claude-sonnet-5-5` (relayed) |
| Head reviewed | `dc041217788fc5c820ac2fd950dbd1b89c2982ef` (branch `docs/ac1-plan-0-9-2` fetched by name into a new scratch clone `sr4/repo`; equals `gh pr view 642` headRefOid; PR OPEN, draft) |
| Base | `origin/main` `de6065c8d137f177054093cc4d5f689c5d8ea054` |
| Target | `docs/agent-contract-consolidation-plan.md` 0.9.1 -> 0.9.2, plus six added `plan092-*` records; net `git diff origin/main...HEAD` (7 files: 1 M, 6 A) |
| UTC window | 2026-10-15T15:58:52Z to 2026-10-15T16:01:55Z (`date -u`) |
| Independence | Did not author the change; no contact with the parallel Tier 2 reviewer; no cluster, credential, secret, tenant data or break-glass kubeconfig used; only the four allowed validators run; scratch git repos only under my scratch directory |
| Scope | Round-3 finding (closure candidate head, EG3 Result cell) and regressions (owner exception, relayed, `UNKNOWN` to a repository reader) |

## Verdict

**REQUEST CHANGES.** One new material finding (S4-M1). The new head definition fixes the round-3 problems (no stale run, no circularity, no direction trap). But a new sentence says changes under `docs/evidence/**` "cannot extend section 15 row 37". That is false. Row 37 covers hits through lists held in `docs/evidence/` files, and the new diff check excludes `docs/evidence/**`. An edit to a cited list after approval passes the check and can make an uncovered hit look listed. Two Low and two Info findings.

## Per-check results

1. **New route to PASS (scratch repo, pathspec as in the cell, run from the top level).** `VERIFIED`.
   - Record-only commit (new file under `docs/evidence/agent-contract-ac-1/`): diff empty, passes. Correct.
   - Plan edit; new non-excluded file; rename (`docs/sub/x.md` -> `y.md`); delete; mode change 100644 -> 100755; edits under `.claude/`, `scripts/`, `.github/`, `ansible/`; move of a searched file into `docs/archive/`: all non-empty, fail. Correct.
   - Stale run (earlier commit with 0.9.1 plan text): non-empty, fails; the cell also says "A run at any earlier commit does not count". Correct.
   - **Edit of a list row 37 cites** (`docs/evidence/agent-contract-ac-1/<notes>` gains `live.md:7`): diff empty, passes. See S4-M1.
   - New ledger row citing v1.5 section 12 in `docs/evidence/gate-ledger.md`: empty, passes. New file `docs/security/incident-new-runbook.md`: empty, passes. Both are the approved pathspec hole; S4-M1 replacement discloses it.
   - Same plan edit, diff run from `docs/sub/`: empty, passes, because `.` is relative to the working directory. See S4-L1.
2. **Authority.** No laundering found. Condition (a) needs the owner's own approval of 0.9.2 recorded by a binding ledger row; O60 item (5) already lets EG3 become `PASS` when the threshold run is recorded, with no further owner act, so record-commit activation is consistent with O60. The plan keeps reading `PENDING` / "proposes `PASS`, in force only when", which is conservative. Closure still needs a closure record with an accountable approver (standard section 10). Residual: the run record is merged with no reviewed step and independence is self-reported (S4-L2).
3. **Locked cells.** The O60-approved assertion defines the closure head as "the closure candidate head that proposes the EG3 `PASS` Result, at or after the owner-approved revision; a later commit that only adds review records does not change it". The approved 0.9.2 commit fits. The new cell allows a later run head that differs in any excluded path, not only added review records. Searched files are identical, so search output is the same, except for the row 37 lists, which live in excluded files (S4-M1). With S4-M1's fix, no conflict remains.
4. **Round-3 findings.** S3-M1 / R3-M1 resolved (definition replaced; `--name-only` is direction-free; "owner-approved revision" now tied to the 0.9.2 text the ledger row names). R3-N1 applied (PR body: "the plan file and six new `plan092-*` review records"). R3-N2 applied (Closure Readiness: "stays `PARTIAL` in this plan; the closure-head run record, added as a new file, is the evidence that replaces it for closure"). S3-I1 applied in a widened form: the optional text was about new files added under `docs/evidence/agent-contract-ac-1/`; the Builder generalized it to all "changes to `docs/evidence/**`, such as ledger rows", which is false (S4-M1).
5. **Integrity.** `VERIFIED`. Section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at HEAD, `origin/main` and `324982e3`. Sections 8, 14, 15 byte-identical to `origin/main`. EG1, EG2, EG4, EG5, EG6 identical; EG3 differs only in cells 8 (evidence) and 10 (Result). 14 OD rows identical. `AGENTS.md` and `gate-ledger.md` unchanged. Byte scan of the plan: 0 control bytes, 0 CR, 0 Cf/Co/Cs, NBSP, BOM, U+FFFD or C1. Six `plan092-*` records byte-identical (`cmp`) to the outside-repository reports; 0 CR. Four validators exit 0.
6. **VG-1.** Scratch mutation (Status `APPROVED`, EG3 Result `` `PASS` (EG3 PASS; AC-1 Verified) ``): all four validators exit 0. Reproduces. Restored; `git status --porcelain` empty.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| S4-M1 | **Material** (Medium) | `VERIFIED` (scratch repo case 7: list edit, diff empty; row 37 text cites `eg3-evidence-notes-2-2026-10-15.md` section 1, the `eg3-notes-security-review-1` spot-check row and six `eg3n2-*` records, all under `docs/evidence/`) | EG3 Result cell: "(changes to `docs/evidence/**`, such as ledger rows and review records, are outside the searches by their pathspec and cannot extend section 15 row 37, which stays byte-identical)" | After approval, add `foo.md:12` (a live uncovered hit) to section 1 of `eg3-evidence-notes-2-2026-10-15.md`. The diff prints nothing. The runner reads row 37 "directly or through the lists it cites" at the run head and counts the hit as listed, and the cell tells the runner this cannot happen. A new ledger row in `docs/evidence/gate-ledger.md` that relies on a v1.5 meaning is also a live, binding text outside both the searches and the diff, yet the cell names "ledger rows" as harmless. | Replace that parenthesis with: "(this diff does not see `docs/evidence/**`, which holds the lists row 37 cites and the decision ledger; the run therefore reads row 37 and every list it cites as they are at `324982e3`, the commit for whose items O60 authorizes row 37, and a hit counts as listed in row 37 only if it is listed there at `324982e3`; a later change to those lists covers nothing, and a ledger row or other file under the excluded paths is not searched by this run, which the run record states as a limitation)" |
| S4-L1 | Low | `VERIFIED` (scratch case 9) | Same cell, the diff command | `.` is relative to the working directory. Run from a subdirectory, a plan edit is invisible and the diff prints nothing. A dirty working tree also changes what `git grep` reads. (The same holds for the approved searches; not re-litigated.) | After "prints nothing, recorded with the run" add: "(the diff and the searches are run from the top-level directory of a clean checkout of the run head, with `git status --porcelain` empty, both recorded)" |
| S4-L2 | Low | `VERIFIED` (cell text; branch protection needs no approval, per memory, `DOCUMENTED` only) | Same cell, "`PASS` is in force only from the `main` commit that adds that record" | The record is a new file that any committer can merge; nothing reviewed checks that it is the reviewer's unedited output or that the threshold is met. Bounded: closure still needs an accountable approver. | Add after "still prints nothing": "; the record is the independent reviewer's unedited report, and the closure record checks it against these conditions before relying on it" |
| S4-I1 | Info | `VERIFIED` (cell text) | "the `main` commit that holds the revision 0.9.2 text which the ledger row in (a) names as approved" | Every later `main` commit with the same plan text also "holds" it. Harmless (the run's tree is what counts), but name it. | "the `main` commit, named by its SHA in the ledger row in (a), that holds the revision 0.9.2 text approved there" |
| S4-I2 | Info | `VERIFIED` | Section 16 | The run record cannot be listed in this plan's section 16 without moving the head; the closure record's Evidence Manifest must list it (standard section 10). Not stated. | Optional, Closure Readiness: "the closure-head run record is listed in the closure record's Evidence Manifest, not in this section 16" |

## Commands

- `git clone --no-checkout <local repo> sr4/repo`; `git remote set-url origin <origin>`; `git fetch origin main docs/ac1-plan-0-9-2`; `git checkout dc041217...`; `git diff --stat|--name-status origin/main...HEAD`; `git diff --word-diff=porcelain` on the plan
- EG3 row and row 37 read in full; O60 read in full (`grep '^| O60 ' docs/evidence/gate-ledger.md`); `git log 324982e3..HEAD --` the row 37 list files (no changes)
- `git show <rev>:<plan> | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for HEAD, `origin/main`, `324982e3`
- Python `-I`: sections 8/14/15, EG rows by cell, OD rows, byte and character scan
- `cmp` of the six records with the outside-repository reports
- Scratch repo `sr4/t`: commit A, then one branch per case; `git diff --name-only A <case> -- . ':(exclude)docs/evidence/**' ':(exclude)**/archive/**' ':(exclude)docs/security/incidents/**' ':(exclude)docs/security/incident-*'`; mode change via `git update-index --chmod=+x`; case 9 from `docs/sub`
- `python -I scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict` at HEAD and on the mutated copy; restore; `git status --porcelain`
- `gh pr view 642 --json headRefOid,isDraft,state,body`; `date -u`

## Limitations

- Owner messages, reading answers and the scope exception are relayed and `UNKNOWN` to me.
- I did not run the EG3 Pass-threshold searches and did not judge `sops-age.md:150`.
- Scratch repos model the paths, not the real tree. Model identities are self-reported.

## Failure proof

- S4-M1: scratch case 7, where a list file under `docs/evidence/agent-contract-ac-1/` gains `live.md:7` after the approved commit, prints nothing for the cell's diff. Row 37 (section 15, unchanged) covers lines "listed by file and line in `eg3-evidence-notes-2-2026-10-15.md` section 1" and in the `eg3n2-*` records, all under `docs/evidence/`.
- VG-1: with Status `APPROVED` and EG3 `PASS`, all four validators exit 0.
