# Tier 2 review 4: PR #642, plan AGENT-CONTRACT-PLAN 0.9.2 (DRAFT)

| Field | Value |
| --- | --- |
| Role | Review agent, Tier 2, adversarial, fresh review of the fourth head (not the author) |
| Model (self-report) | `claude-opus-5-5` (not authenticated). Author: Builder `claude-sonnet-5-5` (as relayed) |
| Head reviewed | `dc041217788fc5c820ac2fd950dbd1b89c2982ef` (branch `docs/ac1-plan-0-9-2` fetched by name into a new scratch clone `r4/repo`; equals `gh pr view 642` headRefOid; PR OPEN, draft) |
| Base | `origin/main` = `de6065c8d137f177054093cc4d5f689c5d8ea054` (= merge base) |
| Target identity | `docs/agent-contract-consolidation-plan.md` 0.9.1 -> 0.9.2 plus six added `plan092-*` records; net `git diff origin/main...HEAD` (7 files, +384/-14) |
| UTC window | 2026-10-15T15:58:51Z to 2026-10-15T16:05Z (`date -u`) |
| Independence | Different model from the Builder; own clone and own scratch git repo; no contact with other reviewers; not the owner. Read-only: nothing edited, pushed or merged in the repository; no cluster, credential or secret touched; only the four allowed validators run. Owner messages are relayed and `UNKNOWN` to me |

## Verdict

**REQUEST CHANGES.** One new material finding (T4-M1): the in-force rule checks the diff only up to "the record's own commit". With a merge commit (allowed and used on this repository), or with the ledger row of (a) landing after the record, `PASS` comes into force on a `main` commit that contains covered changes the searches never saw. Shown in a scratch repo. The round-3 finding is otherwise fixed: no circularity, correct direction, the stale-run case fails. Three non-material findings, one Info.

## Per-check results

1. **New definition, scratch tests.** `VERIFIED` (scratch repo `r4/t`, the exact pathspec from the cell, `git diff --name-only A X`):
   - (a) record file + ledger append: EMPTY, passes.
   - (b) plan edit after the run: lists the plan, fails.
   - (c) new `docs/new.md` with a v1.5 citation: lists it, fails.
   - (d) run at an earlier commit that differs: non-empty, fails (and the text says an earlier run does not count).
   - (e) rename inside covered paths (shows new name only), rename covered -> `docs/evidence/` (shows old name), rename evidence -> covered, delete, mode change, file -> symlink: all non-empty, fail.
   - (f) edit under `.claude/`, `scripts/`: fail. Edit under `**/archive/**` or `docs/security/incident-*`: empty, which matches what the searches exclude. A top-level `archive/` is not excluded by either (consistent).
   - Submodule gitlink added: listed, fails. No `.gitmodules` on `main`.
   - Untracked files: not part of a commit diff, and `git grep` ignores them too; consistent. But `git grep` with no revision reads the working tree, so a dirty checkout changes search output (pre-existing locked text; Info).
   - Run from a subdirectory: `-- .` and the exclusions are cwd-relative; from `scripts/` the diff printed nothing for a change in `docs/` (false empty). T4-N2.
   - `--name-only` is symmetric, so the round-3 direction trap is gone.
   - **Merge commit (T4-M1):** record added on a branch at B (parent A); `main` gets C adding `docs/new.md` with a v1.5 citation; merge commit M. `diff A B` = EMPTY, `diff A M` = `docs/new.md`. `git log --diff-filter=A` names B as the commit that adds the record. Squash and rebase merges fail safely (non-empty).
   - **Liveness (T4-N1):** a harmless unrelated commit (`README.md`) between A and the record makes the diff non-empty, so `PASS` can never come into force under 0.9.2. Since 2026-10-12, 13 of 33 `main` commits touched covered paths.
2. **Circularity / staleness.** The circle is gone: the approved commit is the head, the plan does not edit its Result cell, the record is excluded from the searches. Still open: T4-M1 (in force on an unsearched head) and T4-N1 (can never be in force after any covered change). The cell keeps reading `PENDING` while `PASS` may be in force from a record; the standard's vocabulary is `PENDING`/`PASS`/`FAIL`/`BLOCKED`, and closure records carry EG results, so this is workable but should be said (I-1). No conflict with the locked assertion and threshold cells: the approved 0.9.2 commit "proposes the EG3 `PASS` Result" in words, is at the approved revision, and a run at a later commit with an empty covered diff gives byte-identical search output.
3. **Round-3 findings.** R3-M1 / S3-M1: fixed in substance by a third model (approved commit as head, record as new file, symmetric diff). It meets R3-M1 (no setting revision, so no circle) and S3-M1 points (1) stale run, (2) circular, (3) wrong direction, (4) "owner-approved revision" now tied to the row in (a). It does not meet S3-M1's last sentence ("`PASS` is in force only when that record is on `main`") safely for merge commits: T4-M1. R3-N1: applied (PR body Verification bullet). R3-N2: applied word for word. S3-I1: applied ("are outside the searches by their pathspec and cannot extend section 15 row 37, which stays byte-identical").
4. **Authority.** PASS, `VERIFIED`. Status `DRAFT` (lines 7, 380). EG3 starts `PENDING`; `PASS` only "proposes ... in force only when". Reading answers still proposals, gated on the approving row. O58 note intact. `AGENTS.md` and the ledger unchanged; O60 is the last row.
5. **Integrity.** PASS, `VERIFIED`. Section 15 and section 8 byte-equal to `main`; 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`. EG1, EG2, EG4 to EG6 and all 14 OD rows byte-equal; EG3 differs only in cells 8 (Evidence) and 10 (Result). This head changes lines 365, 1023, 1163, 1173 only. 0 control, CR, backspace, bidi, NBSP, BOM or U+FFFD characters. All four validators exit 0. `gh pr checks 642`: 13 skipping (draft), 0 failing. The two new records are byte-identical (`cmp`) to the round-3 reports. PR body: accurate except T4-N3.
6. **Section 16 row.** PASS, `VERIFIED`. 14 cells; lists six records and heads `1b02ce44`, `b0c8b709`, `7e2c955a`; Result `FAIL`; round-3 text matches both records.

## Findings

| ID | Material? | Label | Where | Problem | Exact replacement text |
| --- | --- | --- | --- | --- | --- |
| T4-M1 | **Yes** | `VERIFIED` (scratch repo: `diff A B` empty, `diff A M` lists `docs/new.md`; repo allows merge commits, `gh api` `allow_merge_commit: true`, 557 first-parent merge commits on `main`, latest #602) | EG3 Result cell, line 1023: "`PASS` is in force only from the `main` commit that adds that record, and only if the record shows the threshold met and the same diff, run from the approved commit to the record's own commit, still prints nothing" | (1) With a merge commit, "the record's own commit" is the branch commit B, whose tree lacks changes merged to `main` meanwhile; the diff is empty and `PASS` is in force at the merge commit, which holds files no search covered. (2) If the ledger row of (a) lands after the record, `PASS` comes into force at the ledger commit, and covered changes between the two are never checked. | `PASS` is in force only from the later of the `main` commit that adds that record and the `main` commit that adds the ledger row in (a), each taken on `main`'s first-parent history (for a merge commit, the merge commit itself, not the branch commit that adds the file), and only if the record shows the threshold met and the same diff, run from the approved commit to that later `main` commit, still prints nothing |
| T4-N1 | No | `VERIFIED` (scratch `l1`; 13 of 33 `main` commits since 2026-10-12 touch covered paths) | Same cell, after "A run at any earlier commit does not count." | Any covered change on `main` between the approved commit and the record (any PR, even a README) makes `PASS` impossible under 0.9.2 for good. Fail-closed, but not said. | Add: `If any file the searches cover changes on `main` after the approved commit and before that commit, `PASS` cannot come into force under this revision, and a new revision with its own approval is needed.` |
| T4-N2 | No | `VERIFIED` (raw line 1023; scratch `h`) | Same cell: "`git diff --name-only <approved commit> <run head> `-- . ':(exclude)docs/evidence/**' ... ':(exclude)docs/security/incident-*'``" | Broken code span: the first span closes before `--`, the `**` can render as bold, and `` `` `` is left open. Also `-- .` is cwd-relative: from a subdirectory the diff prints nothing for changes elsewhere. | `` `git diff --name-only <approved commit> <run head> -- . ':(exclude)docs/evidence/**' ':(exclude)**/archive/**' ':(exclude)docs/security/incidents/**' ':(exclude)docs/security/incident-*'` (run from the repository root, `git status --porcelain` empty) `` |
| T4-N3 | No | `VERIFIED` (`gh pr view 642 --json body`) | PR body, Independent review, second bullet: "`PASS` is in force only from the commit that adds the record, if it shows the threshold met and `git diff --name-only <approved commit> <run head>` ... prints nothing" | Leaves out the second check (approved commit to the record's commit). | `` `PASS` is in force only from the `main` commit that adds the record, if it shows the threshold met and `git diff --name-only` with the Pass-threshold pathspec exclusions prints nothing both from the approved commit to the run head and from the approved commit to that `main` commit `` |
| I-1 | Info | `VERIFIED` (standard line 548, closure record template) | Same cell | The cell reads `PENDING` forever, while `PASS` may be in force from a record elsewhere. Workable because closure records carry EG results. | Optional, at the end of the in-force sentence: `; this cell keeps reading `PENDING`, and the closure record states the EG3 Result from that record` |

## Commands

- `git clone --no-checkout` (new clone `r4/repo`); `git fetch origin main docs/ac1-plan-0-9-2`; `git checkout dc041217`; `git merge-base`; `git log origin/main..HEAD`; `git diff --stat|--word-diff=plain origin/main...HEAD` and `7e2c955a dc041217`
- `grep '^| O60 ' docs/evidence/gate-ledger.md` (read in full, last row)
- Python (`-I`, `chk.py`): byte compare of sections 8 and 15, EG and OD rows by cell; 8.1 SHA-256; character scan; section 16 row cell count; changed-line list vs `7e2c955a`
- `cmp` of the two round-3 records with the scratchpad reports
- Scratch repo `r4/t`: scenarios a, b, c, d, e1-e6, f1-f5, g1, h, i, m1-m4, l1 with the exact pathspec
- `git log --since=2026-10-12 origin/main` with the same diff per commit
- `python -I scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`: all exit 0
- `gh pr view 642 --json headRefOid,isDraft,state,baseRefOid,body`; `gh pr checks 642`; `gh api repos/{owner}/{repo}` (merge settings); `gh api .../issues/642/timeline`; `date -u`

## Limitations

- Owner messages, the reading answers and the cap exception are relayed and `UNKNOWN` to me.
- I did not run the EG3 Pass-threshold searches.
- I did not read branch-protection rules (whether `main` requires linear history is `UNKNOWN`; repository settings allow merge commits and recent merges used them).
- On Windows the mode-change scenario was run with `core.filemode`; result valid, later scenarios rerun clean.
- Identities are self-reported.

## Failure proof

The validators do not read the Result-cell logic (`VG-1`); all four exit 0. T4-M1 is shown in the scratch repo: `git diff --name-only A B <pathspec>` prints nothing while `git diff --name-only A M <pathspec>` prints `docs/new.md` (containing "CLAUDE.md Section 12"), where B is the branch commit that `git log --diff-filter=A` names as adding the record and M is the merge commit on `main`.
