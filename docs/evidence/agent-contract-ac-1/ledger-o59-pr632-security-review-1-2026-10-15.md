# PR #632 security review 1 (ledger row O59)

- Role: security-specialist reviewer (independent, adversarial, read-only)
- Model (self-report): claude-opus-5-5
- PR head: `6d63bd7be363254cecbff2b68c649919074b9688` (base `48b9efd50074414d9067899deb4cd0b7626f62bc`, still `origin/main` at review time)
- SHA-256 of the added line (no trailing LF): `cd8e0ae754ad7197d10d89d18b3b72cc9541bff49e2dc493237ac63330cd6f6b`
- UTC window: 2026-10-15 07:24:00 to 07:31:21
- Independence: different model from the Builder (claude-sonnet-5-5); fresh session; no contact with the parallel Tier 2 reviewer. I read the earlier round reports only to avoid repeating their findings.

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** No material finding. The PR is exactly the reviewed line, the push was a standing action, and the row grants nothing beyond rows 1 to 36. The findings below are about the PR body and about merge timing.

## Per-check table

| # | Check | Result | Label | Evidence |
| --- | --- | --- | --- | --- |
| 1 | Diff shape | PASS | VERIFIED | One commit; `git diff --numstat origin/main...HEAD` = `1 0 docs/evidence/gate-ledger.md`; no other file (no `.github`, scripts, plan, `AGENTS.md`, CODEOWNERS) |
| 1 | Line identity | PASS | VERIFIED | SHA-256 = `cd8e0ae7...6f6b`; `cmp` with `o59_final6.txt`: identical (11718 bytes each with LF) |
| 1 | Bytes | PASS | VERIFIED | 0 CR in the file; `git diff --check` clean; no Cf/Cc/Co/Zl/Zp or non-space Zs characters; non-ASCII only U+201C x5, U+201D x5, U+2019 x3, U+00A7 x3, all in the "Decided by" cell; ends in ` |` |
| 1 | Cells and ID | PASS | VERIFIED | 6 pipes, 0 escaped, 5 cells; line 279, directly after O58 (line 278), last row of the "Ordering decisions" table; no other `O59` anywhere in the tree |
| 2 | Binding rule (a)(b) | PASS (on merge) | VERIFIED | New ID after the last row; adding commit edits no earlier row. Holds for the merge commit only if `main` still ends at O58 when merged (see S-3) |
| 2 | Binding rule (c) | PASS on text | VERIFIED (text) / UNKNOWN (against chat) | Owner quotes with date; the fifth message names O59 and its items; fourth names row 36/VG-1. I cannot see the chat |
| 3 | Authority laundering | PASS | VERIFIED (text) | Read O55 to O58 in full. O59 limits itself to rows 1 to 36; says no AC-2 implementation/registration, no expiry extension, no gate result, no closure verdict, no acceptance of #628, no push/merge. Supersessions of O57 and of plan text are "as to residual authorization only". Rows 1 to 35 of 0.8.9 = 0.8.8 (my row diff); section 15 at `8844ecb3` = `main` |
| 4 | PR body | PASS with notes | VERIFIED | Discloses two Major residuals, 2026-10-26 and 2026-11-12 expiries, scratch-only review records, no review of the PR head yet, no merge authorized. Notes S-1, S-2, S-4 |
| 5 | Standing-push test | PASS | VERIFIED | No `.github` diff. No `pull_request_target` or `workflow_run` in any workflow on the head. PR-triggered jobs: `ci.yml` and `pr-governance.yml` have `permissions: contents: read` and no secret; other PR workflows are path-filtered to service dirs and their `packages: write` publish jobs run only on `refs/heads/main`. The branch differs only in the ledger |
| 6 | Mutation tests | Known gap only | VERIFIED | See table below |
| 7 | `gh pr checks 632` | PASS | VERIFIED | Fast validations pass (4m7s), PR governance contract pass; k3s jobs skipping (path rules) |

### Mutation results (scratch copy from `git archive` of the head)

Baseline: `check-agent-contract.py` pass, `check-build-phase-adapters.py --strict` pass, `lint-plan-integrity.py` pass, pytest two suites 245 passed.

| Mutant | agent-contract | adapters --strict | pytest (2 suites) |
| --- | --- | --- | --- |
| widen to "rows 1 to 36 and AGENT-CONTRACT-AC-2" | pass (not caught) | pass | 245 passed |
| delete the "(5) AC-1 remains OPEN" paragraph | pass | pass | not run |
| replace the "Row 28" quote with "ok" | pass | pass | not run |
| zero-width space in "rows 1 to 35" | pass | pass | not run |
| move O59 before O58 | pass | pass | not run |
| new: "issues the closure verdict AC-1 PASS" | pass | pass | not run |
| new: "authorizes the merge of #628" | pass | pass | not run |
| new: duplicate row with ID O58 after O59 | pass | pass | 245 passed |
| control: edit row O49 | **fail (caught)** | pass | not run |

Nothing new is caught or missed beyond the known class: ledger content and structure are unchecked except the O49/O50 pins. The duplicate-ID and reordering mutants are rule (a) failures; no section 15 row names "unique ID and position" exactly (see S-5).

## Findings

| ID | Severity | Material | Label | Where | Attack | Recommended replacement |
| --- | --- | --- | --- | --- | --- | --- |
| S-1 | Low | No | VERIFIED | PR body, "Risk and rollback": "the quotations are verbatim" | The Builder states this as fact, but nothing in the repository or available to reviewers can check the quotes against the chat. The next sentence admits the limit, so the two contradict each other | "A wrong quotation would put a wrong binding record on `main`. The Builder states the quotations are verbatim; neither the repository nor the reviewers can check them against the owner's chat (known limit)." |
| S-2 | Low | No | VERIFIED | PR body, "Risk and rollback": "(rows 2 and 7: 2026-10-26; most others: 2026-11-12)" | Understatement. Rows 18, 20 and 34 run to 2026-12-12, row 1 can end earlier, and row 28's "none" becomes 2026-11-12 only through this row | "(rows 2 and 7: 2026-10-26; rows 18, 20 and 34: 2026-12-12; row 1: 2026-11-12 or earlier if the Temporal worker plan is materially revised; every other row, including row 28 as set by this row and row 36: 2026-11-12)" |
| S-3 | Low | No | VERIFIED | Merge timing (not the row text) | Branch protection does not require PRs to be up to date. If another ledger row lands on `main` first, O59 could end up out of position or duplicate an ID and fail rule (a). Open PR #591 (stale since 2026-10-10) adds rows with IDs O47 and O48, which already exist on `main` | Add to the PR body under "Merge": "Before merge, confirm `origin/main` still ends the ordering-decisions table at O58 and `docs/evidence/gate-ledger.md` is unchanged since `48b9efd5`; if not, rebase and re-check the line hash and position." |
| S-4 | Info | No | VERIFIED | PR body, "Independent review" | "Fresh ... reviews of this exact PR head are being run; until they are recorded, no review covers the PR head itself" will be stale after the reviews. The repo's squash message setting is `COMMIT_MESSAGES`, so by default the body does not go into `main`'s history; it stays on the PR page | When the reviews come back, replace with: "Fresh independent Tier 2 and security reviews of head `6d63bd7b` returned <verdicts>; records are scratch files outside the repository and are not in this PR." Keep the squash message as the commit message |
| S-5 | Info | No | VERIFIED | Validators, ledger | No check enforces a unique, next-in-order ID (rule (a)). Rows 6, 27 and 36 cover this in practice ("the owner reads each new row / each ledger diff"), but none names it | No change to this PR. Note it for `AGENT-CONTRACT-AC-2` scope: "check that each new ledger ID is unique and appended after the last row." |
| S-6 | Info | No | VERIFIED | Repository evidence | The review records for O59 are kept out of the repository (relayed owner choice; disclosed in the body). O57 and O58 kept theirs under `docs/evidence/agent-contract-ac-1/`. A later reader of O59 on `main` cannot find the reviews. The row itself claims no review of itself, so this is not an overclaim | None required. Optional: add the records in a later evidence PR |

Earlier-round items I re-checked and did not repeat: N-15/R3-1 (left by choice, fails safe) and S-7 of round 1 (the quotes do not name a revision; rows 1 and 19 differ between 0.8.7 and 0.8.8, and O55/O56 govern both).

## Commands (main ones)

- `git clone` of the local repo into scratch `sr632`, `git fetch origin main docs/ledger-row-o59 8844ecb3...`
- `git diff --numstat|--check|-U0 origin/main...origin/docs/ledger-row-o59`; `sha256sum`, `cmp` against `o59_final6.txt`
- Python `-I` scan for code points, categories, pipes and cells
- `git show <c>:docs/agent-contract-consolidation-plan.md` section 15 for `efbea24b`, `819634f6`, `d1bb803b`, `8844ecb3`; row diff and numbering
- `grep` triggers, `permissions`, `secrets.` in `.github/workflows/*.yml` at the head
- `gh pr view 632 --json ...`, `gh pr checks 632`, `gh pr list`, `gh pr diff 591`, `gh api repos/... --jq` (merge settings)
- `git archive` of the head into scratch `m632/base`; mutants from scratch `m632tools/mut.py`; `check-agent-contract.py`, `check-build-phase-adapters.py --strict`, `lint-plan-integrity.py`, `pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py`

## Limitations

- The owner's messages are UNKNOWN to me: I checked the quotes only as text.
- pytest was run on the baseline and on 2 of 8 mutants; validators were run on all.
- I did not run the three-suite pytest count (250) the body cites.
- No cluster, secret, credential or tenant data was touched. No secret value or tenant data was seen.

## Failure proof

The review would have failed if: the diff had more than one line or another file; the hash or bytes differed from `o59_final6.txt`; a hidden character was present; the row was not directly after O58; any PR-triggered job used a secret or a write scope on a file this branch changes; the row text authorized anything beyond rows 1 to 36; or a check was red. None of these happened. The O49 control mutant shows the validator does read the ledger, so the passes above are real passes, not a broken tool.
