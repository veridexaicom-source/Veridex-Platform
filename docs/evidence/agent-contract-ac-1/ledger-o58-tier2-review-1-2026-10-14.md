# Tier 2 review 1 of ledger row O58 (PR #631)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author), adversarial |
| Model | `claude-opus-5-5` (self-report) |
| Commit (reviewed head SHA) | `64d1bfdfa1c264f0518330d3dc4391373303bc00` (branch `docs/ledger-row-o58`) |
| Base | `origin/main` `d1bb803bfcc68100d10f0faa714d4ecdfbc95a15` |
| Target identity | `docs/evidence/gate-ledger.md` row O58 at the head above; PR #631 title and body (`gh pr view 631`, `headRefOid` = the head above) |
| Date | 2026-10-14 |
| UTC window | 2026-10-14 15:44:49 to about 15:52 UTC (`date -u`) |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no contact with other reviewers; read-only (own detached worktree in the session scratchpad) |

## Verdict

**Result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `64d1bfdfa1c264f0518330d3dc4391373303bc00` only.

No material finding. Every hash, commit, blob and PR number checks out, and the row meets binding tests (a) and (b) at this head; (c) holds on the row's face. Because a ledger row cannot be edited after merge, the Builder should consider fixing F1 and F2 before the owner merges; neither changes what is approved.

## Per-check results

| # | Check | Result | Evidence (`VERIFIED` unless stated) |
| --- | --- | --- | --- |
| 1 | Diff shape, ID, position, cells | Pass | `git diff --numstat origin/main...HEAD`: `1 0 docs/evidence/gate-ledger.md`; one commit `64d1bfdf`; merge-base = `d1bb803b`. O58 is line 278, directly after O57; IDs O1..O58 unique and ascending; O58 absent on `origin/main`; no O59 anywhere. Row has 6 pipes (5 cells), same as O57. Plain ASCII; `git diff --check` clean |
| 2 | Hashes, commits, files | Pass | `d1bb803b` parent `314a4f68`, subject "... (#630)"; `gh pr view 630`: MERGED, `mergeCommit` `d1bb803b`, `headRefOid` `cebc20a5`. `8844ecb3` is an ancestor of `cebc20a5`. Plan blob `bf170ac0...` at both `d1bb803b` and `cebc20a5` (`71ba7a92...` at `8844ecb3`). Section 8.1 SHA-256 `19b5101b...2853` at `d1bb803b`, `cebc20a5` and `8844ecb3`, equal to the value in O50, O51, O54, O57. Both round-7 records exist at `d1bb803b`. The extra 171 lines between `cebc20a5` and `d1bb803b` are PR #629 (already on main at `314a4f68`), not #630 |
| 3 | "Five lines" statement | Pass (see F3) | `git diff 8844ecb3 d1bb803b -- <plan>`: 5 in, 5 out, at lines 7, 13, 362, 377, 383; both 1163 lines. They are the two Status cells (7, 377), two Approver cells (13, 383) and the history entry (362). Sections 8 (incl. 8.1), 15 and 16 hash identically at `8844ecb3` and `d1bb803b` |
| 4 | Statements about O55, O56, O57, review findings | Pass with findings | O57 text: "EG3 is `PASS` in the approved plan text" - true. EG3 is `PASS` in 0.8.9 too; EG1-EG6 `PASS` in both. Section 8 identical to 0.8.8 (`819634f6`, blob `4d61f396` = O57's); section 15 rows 1-35 identical, only row 36 added. Open-findings list incomplete: F2 |
| 5 | Decided-by quotes | Pass (content `UNKNOWN` to me) | Approval quote names the plan ID, revision 0.8.9 and the full reviewed head; not a bare assent. Identical to the quote in plan lines 13/383/362 at `d1bb803b` and to the PR body description. Merge quote names #630 and `cebc20a5`, which matches `headRefOid`. That the owner sent these: `UNKNOWN` (relayed text only); see F5 |
| 6 | Overclaims | Pass with finding | Models stated "by self-report", the Builder's transcript check "not in the repository"; no claim the owner verified a model. Row says it takes effect only when merged, authorizes no section 15 residual, sets no gate result, issues no closure verdict, does not close AC-1, authorizes no action. AC-2 not mentioned. F1 and F4 are wording risks |
| 7 | PR body and title | Pass | Title accurate. Body: 1 file, 1 line; correct SHAs; no O59 content; says no review covers the head yet and no merge is authorized. The 8.1 hash is abbreviated (`19b5101b...2853`) in the body only, full in the row |
| 8 | Validators, tests, CI | Pass | `check-agent-contract.py`: passed; `check-build-phase-adapters.py --strict`: PASS; `pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py`: 245 passed. `gh pr checks 631` at 15:48 UTC: 2 pass (Fast validations, PR governance contract), 11 skipping, 0 fail |

## Findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| F1 | No | VERIFIED | O58 Decision cell: "Residual authorization, including that of row 36, is decided by the separate ledger row that follows this one" | Forward reference to a row that does not exist. If O59 is never merged, or another row takes O59 first, the sentence points at the wrong row or nothing. "Residual authorization ... is decided by" the next row can also be read as moving all residual authorization, including the line 306 residual O55 already approves, to that future row | Before merge: "Any residual authorization, including that of row 36, needs its own binding ledger row; this row decides none. The line 306 residual stays approved as O55 states." |
| F2 | No | VERIFIED | O58 Context "The non-material findings left open are: ..." and Decision "The owner accepted the non-material findings listed above" | The list omits `plan089-security-review-7` R7-3 (bare O57 in PR #630 body, "none needed"), R7-4 (row 36 values and cap exceptions known only as relayed text, `UNKNOWN`) and R7-5 (Builder's transcript check not in the repo). The owner's quote accepts "the disclosed non-material findings" (all of them); the row narrows that to "listed above" | Add R7-3, R7-4, R7-5, or say "including" and "accepted the disclosed non-material findings of both round-7 records" |
| F3 | No | VERIFIED | O58 Decision "(... one history sentence)" | Plan line 362 replaced the sentence "Status is `DRAFT`; it needs ..." with several sentences (approval quote, reviews, "Status is `APPROVED`", not-yet-recorded, row 36 unauthorized). "Five lines" is exact; "one sentence" is not | "one history entry" |
| F4 | No | ASSUMED (as stated by the row) | O58 Context "the owner increased the cap from five to six and then to seven by interactive messages, solely to correct named findings" | Stated as fact without quoting the messages; both round-7 reviewers could only see them as relayed text (R7-4 `UNKNOWN`). Context only, decides nothing | Optional: "as recorded in the round-7 review records" |
| F5 | No | UNKNOWN | O58 Decided-by | I cannot check the quotes against the owner's chat. They are internally consistent with the plan and PR body. The "/" join does not say whether "Record this approval without changing the reviewed plan text." is the same message | Optional: say "in the same message" or "in a second message" |

## Failure proof (what I attacked)

1. **Hidden edit to an earlier row:** numstat 1/0, single commit, `--check` clean. Failed to break.
2. **Wrong merge or blob:** compared `cebc20a5` vs `d1bb803b` tree; found 171 extra lines, traced to #629 on the base, not #630; plan blob same. Failed to break.
3. **"Only five lines changed":** full plan diff from `8844ecb3`; line count equal; section hashes for 8, 8.1, 15, 16 equal. Failed to break (wording nit F3).
4. **"Byte-identical to 0.8.8" claims:** compared section 8 and section 15 rows with `819634f6`. Failed to break.
5. **Completeness of open findings:** read both round-7 records; found three omitted security findings (F2). Succeeded, non-material.
6. **Auditor reading only O58:** could think the next row decides all residuals including line 306 (F1), and could think only the five listed findings were accepted (F2). Could not read any residual, gate result, closure, row 36, AC-2 or a merge as authorized.

## Commands

- `git fetch origin`; `git worktree add --detach <scratch>/wt-o58 64d1bfdf`
- `git diff --numstat|--check|-U1 origin/main...HEAD`; `git log origin/main..HEAD`; `git merge-base`
- `git log -1 --format='%H %P' d1bb803b`; `git rev-parse <c>:docs/agent-contract-consolidation-plan.md` for `d1bb803b`, `cebc20a5`, `8844ecb3`, `819634f6`
- `git show <c>:<plan> | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for three commits; grep of the hash in O50, O51, O54, O57
- `git diff 8844ecb3 d1bb803b -- <plan>`; section-range sha256 for sections 8, 15, 16; section 15 diff vs `819634f6`
- `gh pr view 630 --json state,mergeCommit,headRefOid`; `gh pr view 631 --json title,body,files,headRefOid`; `gh pr checks 631`
- `python scripts/check-agent-contract.py`; `python scripts/check-build-phase-adapters.py --strict`; `python -m pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py`

## Limitations

- Static review only; no cluster, credential or live system touched.
- Model identity is a self-report.
- The owner's messages reach me only as relayed text; their authenticity is `UNKNOWN`.
- Binding test (a) and (c) depend on the merge itself; this review cannot show the row will be merged unchanged or that no other O58 lands first.

## Scope boundary

Included: the O58 row, its diff, every identifier it cites, its statements about O55-O57 and the round-7 records, the PR title and body, the named validators, tests and CI. Excluded: the security-specialist pass, row O59, PR #628, any merge or approval decision.

Recommended next step: the Builder decides whether to fix F1 and F2 before merge (a new head needs re-review); then the owner decides whether to merge #631.
