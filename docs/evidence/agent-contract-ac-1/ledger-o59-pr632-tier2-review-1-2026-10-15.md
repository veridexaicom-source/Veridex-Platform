# PR #632 (ledger row O59) – Tier 2 review 1

| Field | Value |
| --- | --- |
| Role | Tier 2 review agent (reviewer, not author); adversarial; fresh to PR #632 |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author | `claude-sonnet-5-5` (as relayed). Different model, separate subagent session. I wrote none of the row, the body or any earlier replacement text, and did not coordinate with other reviewers |
| PR head | `6d63bd7be363254cecbff2b68c649919074b9688` (branch `docs/ledger-row-o59`), base `origin/main` `48b9efd50074414d9067899deb4cd0b7626f62bc` |
| Added line SHA-256 | `cd8e0ae754ad7197d10d89d18b3b72cc9541bff49e2dc493237ac63330cd6f6b` |
| UTC window | 2026-10-15 07:23:59 to 07:31:50 UTC (`date -u`), plus write-up |
| Workspace | own clone `scratchpad/pr632` (fresh `git clone` from GitHub); scratch worktrees created and removed by me |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** The diff is exactly the reviewed line; every identifier checks out against git; the row authorizes nothing beyond rows 1-36 and keeps AC-1 OPEN. All findings are in the PR body, none in the row. This is not an owner approval and authorizes no merge.

## Per-check table

| # | Check | Result | Label |
| --- | --- | --- | --- |
| 1 | `git diff origin/main...HEAD`: one file, 1 added, 0 removed; merge-base = `48b9efd5` = current `origin/main`; one commit on top | PASS | VERIFIED |
| 1 | Added line SHA-256 (no trailing LF) = `cd8e0ae7...6f6b`; byte-identical to `o59_final6.txt`; no CR in line or file; `git diff --check` clean | PASS | VERIFIED |
| 1 | O59 follows O58, last row; no O59 on base; 5 cells; non-ASCII only U+201C/U+201D (5 each), U+2019 (3), U+00A7 (3) | PASS | VERIFIED |
| 2a | New ID appended after last row | PASS | VERIFIED |
| 2b | Adding commit edits no earlier row | PASS | VERIFIED |
| 2c | Decided-by quotes the owner's messages with date 2026-10-14; quotes name rows 1-35, row 28, row 36/VG-1, O59; none is a bare assent | PASS on text | VERIFIED (text) / UNKNOWN (that the messages are the owner's own, verbatim, and dated 2026-10-14) |
| 3 | `d1bb803b` is a commit; plan blob `bf170ac0...` at `d1bb803b`, `48b9efd5` and head | PASS | VERIFIED |
| 3 | `819634f6` = plan 0.8.8 (#625), blob `4d61f396...`; section 15 rows 1-35 byte-identical to 0.8.9 (35 vs 36 rows) | PASS | VERIFIED |
| 3 | Section 15 at `8844ecb3` byte-identical to `main` | PASS | VERIFIED |
| 3 | Rows 2, 3, 7, 19, 22, 23, 28, 33, 36: severities, expiries ("review on 2026-10-26", 2026-10-26, "SC-1 registered by 2026-11-12", O56 re-date, row 28 "none"), Major on 3 and 22, D7 closure phase on 7 and 33, row 23 control "D7 adds one"; `.github/CODEOWNERS` line 29 has the ledger | PASS | VERIFIED |
| 3 | Row 36 terms match the owner terms quoted (Medium; control; Repository owner; 2026-11-12; AGENT-CONTRACT-AC-2); plan cell says "Not authorized" | PASS | VERIFIED |
| 3 | Three section 16 `PARTIAL` rows (candidate, review-1, EG3 notes + correction) | PASS | VERIFIED |
| 3 | #619 merged `58546546`, files = candidate + review-1; #629 merged `314a4f68`; Opus record: head `5d4e897d`, 12:55:19-13:05:03 UTC, EG1-EG6 PASS (EG3 relies on O55), D4 byte-identical, APPROVE WITH NON-MATERIAL FINDINGS, B-1 material against B (#628), "Not a security-specialist pass" | PASS | VERIFIED |
| 3 | EG3 notes: "104 occurrences of `claude-opus-5-5`"; provenance file reading (A) "Opus 5.5" | PASS | VERIFIED (that the file says so); transcript itself UNKNOWN |
| 3 | #628 OPEN, head `8889647a`, unmerged; D7 = `cc09f9f7`; O58 merged `48b9efd5` (#631) | PASS | VERIFIED |
| 3 | O55 authorizes only line 306; O56 re-dates, does not authorize; O57 authorizes none and says every other row not authorized; O58 authorizes none | PASS | VERIFIED |
| 4 | Row authorizes nothing beyond rows 1-36; does not accept #628, close AC-1, implement/register AC-2, change a gate result or extend an expiry; AC-1 OPEN; no verdict; no manifest-complete claim | PASS | VERIFIED |
| 5 | Title and body accurate | PASS with non-material findings P-1 to P-5 | VERIFIED |
| 5 | `lint-pr-governance.py --root <clone> body` | PASS | VERIFIED |
| 6 | `check-agent-contract.py` PASS; `check-build-phase-adapters.py --strict` PASS; `lint-plan-integrity.py` PASS; pytest two suites 245 passed; with `test_lint_pr_governance.py` 250 passed; base `48b9efd5` same results | PASS | VERIFIED |
| 6 | `gh pr checks 632`: Fast validations pass, PR governance contract pass; isolated-k3s jobs skipping | PASS | VERIFIED |
| 7 | N-15 | Non-material at PR level (see N-15 below) | VERIFIED (text analysis) |

## Findings

| ID | Material | Label | Where | Finding | Recommended replacement |
| --- | --- | --- | --- | --- | --- |
| P-1 | No | VERIFIED | Body, Verification bullet 3 | "reviewed by independent Tier 2 and security reviewers over four rounds": Tier 2 ran four rounds, security three (`o59-security-review-1/-2/-3`) | "reviewed over four Tier 2 rounds and three security rounds" |
| P-2 | No | VERIFIED | Body, Verification bullet 2 | "pytest 250 passed on both (the three-suite run)" does not name the third suite; I reproduced 250 only with `tests/test_lint_pr_governance.py` (64+181+5). A reader adding `test_lint_plan_integrity.py` gets 291 | "pytest 250 passed on both (`test_check_agent_contract.py`, `test_build_phase_adapters.py`, `test_lint_pr_governance.py`) and 245 on the first two" |
| P-3 | No | ASSUMED (Builder's claim) | Body, Risk bullet | "the quotations are verbatim" reads as a verified fact; neither the repository nor a reviewer can check it against the chat | "the Builder states the quotations are verbatim; the repository cannot authenticate them (known limit)" |
| P-4 | No | VERIFIED | Body, Risk bullet | "it authorizes 36 residuals": row 1 was already authorized by O55 and O59 only restates it; "the OD-3 interim rule" is the temporary control of row 3, whose risk is "OD-3 makes emergency mutations operable"; "most others: 2026-11-12" omits rows 18, 20, 34 (2026-12-12) | "it authorizes 35 further residuals (row 1 stays as O55 states), including two Major ones (row 22, branch protection requires 0 reviews; row 3, OD-3 makes emergency mutations operable) until their stated expiries (rows 2 and 7: 2026-10-26; rows 18, 20, 34: 2026-12-12; the rest 2026-11-12)" |
| P-5 | No | UNKNOWN (relayed) | Body, Verification bullet 3 | "left unchanged because it fails safe" reads as the Builder's own choice; the caller says it was the owner's delegated decision, which the body does not say | "left unchanged on the owner's delegated decision (relayed; not quoted here), because it can only carry authorization to a cell rewritten to match this row" |
| N-15 | No (optional) | VERIFIED (text) | Row cell 4, item (1), last sentence | "other than to make a cell match this row" is loose: a later revision could rewrite row 2's cell "review on 2026-10-26" to "2026-10-26" or row 3's "SC-1 registered by 2026-11-12" to "2026-11-12" (both "match" O59's stated dates) and keep authorization while dropping the cell's condition. It cannot widen dates, severity or rows beyond what O59 states, so it fails safe on dates; the loss is only of the plan cell's extra condition, which O59 still does not record. Not material | Optional: "other than to change the expiry cell of row 28 to 2026-11-12 or to remove row 36's statements that it is not authorized" |

## What an auditor reading only the title and body would misjudge

- That security review had four rounds (P-1).
- That the quotations were checked by someone other than the Builder (P-3); and that the Builder alone decided to leave N-15 (P-5).
- That row 1 is newly authorized by O59 (P-4).
- That review evidence is checkable: the body says the records are untracked scratch files; an auditor cannot verify any review claim from the repository. Disclosed, so not a finding.
- The title "authorizing section 15 rows 1 to 36" is accurate; "(AC-1 stays OPEN)" matches item (5).

## Commands

- `git clone`; `git fetch origin docs/ledger-row-o59`; `git checkout 6d63bd7b`; `git merge-base origin/main HEAD`; `git diff --stat/--numstat/--check origin/main...HEAD`
- Added line extracted from the diff; `sha256sum`; Python byte compare with `o59_final6.txt`; non-ASCII scan
- `git rev-parse <c>:docs/agent-contract-consolidation-plan.md` for `819634f6`, `d1bb803b`, `48b9efd5`, HEAD; Python extraction of section 15 rows at `819634f6`, `d1bb803b`, `8844ecb3` (fetched), HEAD; section 16 `PARTIAL` rows
- `gh pr view 619/628/629/631/632`; `gh pr checks 632`
- `python scripts/check-agent-contract.py`; `python scripts/check-build-phase-adapters.py --strict`; `python scripts/lint-plan-integrity.py`; `python scripts/lint-pr-governance.py --root . body.md`; pytest on head and on a `48b9efd5` worktree

## Failure proof (scratch worktree of the head, removed after)

| Mutation | contract | adapters | integrity |
| --- | --- | --- | --- |
| M1 O59 moved ahead of O58 | pass | pass | pass |
| M2 "(5) AC-1 remains OPEN." -> "AC-1 is CLOSED PASS." | pass | pass | pass |
| M3 row 36 expiry 2026-11-12 -> 2027-11-12 | pass | pass | pass |
| M4 O49 row edited (one added space) | **fail** | pass | pass |
| M5 O59 relabelled O58 (duplicate ID) | pass | pass | pass |

So validators read the ledger only through the O49/O50 pins; all other row integrity rests on review (`VG-1`, row 36). The body's failure-proof bullet states this correctly.

## Limitations

- I cannot see the owner's chat: whether the five quoted messages are the owner's own, verbatim and dated 2026-10-14, and the relayed delegation ("proceed as best as you think"), are UNKNOWN.
- The Opus reviewer's transcript (104 model fields) is not in the repository; I verified only that the notes file says so.
- Static review only; no cluster, no credentials, no live branch-protection read.
- The row's date cell is 2026-10-14 (the owner messages); the PR and the later instructions to apply findings are of 2026-10-15. Consistent with ledger practice of dating the decision; noted, not a finding.
