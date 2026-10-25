# Security Review 3: AC-1 plan revision 0.8.7 (PR #620), targeted re-check

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (read-only); not the author |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported |
| Independence | Tier 2: a different model from the author (`claude-sonnet-5-5`), separate session. I did not write or edit the change. Done in parallel with, and without coordinating with, the Tier 2 reviewer |
| Reviewed commit | `d0a4ff28ec4809303a576920a59a829b8611c47f` (PR #620 head, GitHub draft, open), base `origin/main` `58546546896ce0fc319c5ec3e1a597fa55a11ec7` |
| Target identity | `docs/agent-contract-consolidation-plan.md` 0.8.7 at the reviewed commit; delta since round 2 is `0352a68e..d0a4ff28`; PR #620 body as read at review time |
| Date | 2026-10-13 (local, UTC-4) |
| UTC window | about 2026-10-14T00:50Z to 2026-10-14T01:10Z |
| Result | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `d0a4ff28`: 0 material, 2 Low, 2 Info |

## Verdict

APPROVE WITH NON-MATERIAL FINDINGS at `d0a4ff28`. All four round-2 findings are closed in the
actual diff, not just in the PR body. Every "fixed" claim in the PR body matches the diff. EG3 is
`PENDING` and the capability is `Coded` in every place I checked. Nothing in the diff is, or can
be read as, an owner approval or a binding ledger decision. This verdict is a security review
only; it is not an approval of 0.8.7, which is the owner's.

## Closure of round-2 findings

| ID | Status | Evidence (VERIFIED) |
| --- | --- | --- |
| SR2-1 | Closed | Plan line 1092 now cites `d6-tier2-review-5` and `d6-security-review-5`, tested commit `27d58b74`, Result `PASS`, with the limitation that `27d58b74..0021fd90` is not separately reviewed. Both records (on `main`) give "APPROVE WITH NON-MATERIAL FINDINGS, bound to `27d58b74`" for plan 0.8.6 wording (tier2-5 line 11, security-5 line 10). `git diff 27d58b74 0021fd90`: one file, +10/-6, both Status cells, both Approver cells and the 0.8.6 history passage. See SR3-3 for a wording nit. |
| SR2-2 | Closed | The note under section 16 now says each cell names either the reviewed or tested head (a branch commit) or the commit where the artifact landed on `main`, as each cell states. Accurate. |
| SR2-3 | Closed, with SR3-1 | Section 15 row now says EG3 moves to `PASS` only in a later plan revision that cites the owner's ledger row and is itself independently reviewed. That is the fix asked for. It is in that row only (SR3-1). |
| SR2-4 | Closed | Closure-candidate row Result `PARTIAL`, limitation "a candidate, not an accepted closure record or a verdict". A parse of the section 16 Result column gives exactly two `PARTIAL` rows (lines 1095, 1096). History (b), Closure Readiness and the PR body all say two. |

## New findings

| ID | Severity | Label | Where | Attack | Finding | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| SR3-1 | Low | VERIFIED | EG3 Result cell (line 972), history (c) (lines 306-307), Closure Readiness (line 1102) | Read each EG3 location alone, as an agent would after the owner's ledger row lands | Only the section 15 row carries the "later, independently reviewed revision" clause. The other three say EG3 is `PENDING` "until the owner approves" the exception. An agent reading only those could flip EG3 in the same commit that cites the row, with no review. None of them says the ledger row must meet the Governing Decisions binding test. No validator would notice (S5). | Add the same clause to the EG3 cell and the Closure Readiness line, and say "a binding ledger row (Governing Decisions (a)-(c))". |
| SR3-2 | Low | VERIFIED | Section 16 `citation-audit.md` row (line 1074), changed in 0.8.7 from `PENDING` to `PASS` | Applied the author's own `PARTIAL` rule to every EG3 evidence row | The audit file was regenerated after the Tier 2 approval (F-1), its post-F-1 delta has no independent review, and it mislabels the `:306` citation, which is the defect that holds EG3. The row still opens with "reviewed". Its note discloses all of this, so it does not imply EG3 passes, but a closure reviewer counting `PARTIAL` rows will miss it. | Set the row to `PARTIAL` and drop "reviewed", or say "reviewed before F-1 only"; update the count in history (b), Closure Readiness and the PR body to three. |
| SR3-3 | Info | VERIFIED | Plan-0.8.6 row limitation (line 1092) | Read `git diff 27d58b74 0021fd90` line by line | "One history sentence" is really one passage of four sentences. It also drops "on its single-ID form" from the D6 merge condition, so D6 may not merge at all before the row. That is stricter, not looser, but it is more than a record of the approval. | Say "the 0.8.6 history passage (approval record, and a stricter D6 merge condition)". |
| SR3-4 | Info | VERIFIED | Both Approver cells (lines 13, 335) | Read Document Control alone | The Approver cells stop at "0.8.6 approved" and say nothing about 0.8.7. Status `DRAFT` and revision `0.8.7` make the state clear, so no one would read 0.8.7 as approved. | Optional: add "`0.8.7` is `DRAFT` pending the owner's approval". |

## Evidence-state consistency (item 4)

EG3 `PENDING` (line 972); section 7.6 Verified column "No (proposed, not claimed: EG3 `PENDING`)" and effective maturity `Coded` (line 575); section 15 row; history (a), (c), (e); Closure Readiness ("not met", "`OPEN`", "not accepted", "not established"); PR body ("advances no maturity state", "No verdict", "The owner approves; this PR does not"). A grep for `Yes (static)`, `CLOSED`, "one row is", "approved 0.8.7" and `EG3 ... PASS` finds nothing that claims AC-1 is Verified, closed or approved. The only `PASS` rows tied to EG3 are the D4 artifact rows (SR3-2). No single location leads to a wrong conclusion about the current state.

## Failure proof (attacks and mutations)

Scratch copy from `git archive d0a4ff28` in my scratchpad, outside the worktree. Each mutation ran `lint-plan-template.py` and `lint-plan-integrity.py` on the plan, `check-agent-contract.py` and `check-build-phase-adapters.py --strict`. Return codes:

| Mutation | Result |
| --- | --- |
| baseline | accepted [0,0,0,0] |
| EG3 Result set to `PASS` | accepted [0,0,0,0] |
| Status `APPROVED` (both Document Control blocks) | accepted [0,0,0,0] |
| fake 0.8.7 approver sentence that also "releases" EG3 | accepted [0,0,0,0] |
| section 15 `:306` row deleted | accepted [0,0,0,0] |
| section 7.6 Verified `Yes (static)` plus Readiness `CLOSED` | accepted [0,0,0,0] |
| closure-candidate row back to `PASS` | accepted [0,0,0,0] |

Every forgery is accepted. This is S5 (pre-existing; no validator reads plan Status, Result cells or approval sentences). Nothing new or worse at this head.

Other attacks, all failed to find a defect:

- PR-body claims vs diff: every "Addressed in this head" item is present in `git diff 0352a68e d0a4ff28`. The earlier silent miss is not repeated.
- Authority laundering: `git diff origin/main HEAD` on `docs/evidence/gate-ledger.md`, `AGENTS.md`, `.github/`, `scripts/`, `.claude/` and `docs/governance/` is empty. The manifest names the plan only in a description string. Section 8.1 SHA-256 is `19b5101b...2853` at `0021fd90`, `0352a68e` and `d0a4ff28`, equal to the O50 value.
- Bytes: 399 added lines vs base. Non-ASCII: 105 characters, all U+00A7. No control, zero-width, bidi, tab or CR characters; no HTML comments. `git diff --check origin/main...HEAD` is clean.
- Scope: `git diff --name-status origin/main...HEAD` lists only the plan and five added review records under `docs/evidence/agent-contract-ac-1/`.
- SHAs: `27d58b74`, `0021fd90` (on `main`), `52ad3432` and `ad049350` exist with the stated subjects. Both `-5` records exist on `origin/main`.

## Commands

- `git -C <worktree>`: `rev-parse`, `diff --name-status origin/main...HEAD`, `diff 0352a68e HEAD -- <plan>`, `diff 27d58b74 0021fd90`, `diff --check`, `log --oneline`, `merge-base --is-ancestor`, `cat-file -e`, `git show <c>:<plan> | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`.
- `gh pr view 620 --json body,headRefOid,isDraft,state,title`.
- `python -I` parse of the section 16 Result column; `python -I` byte scan of added lines; the scratch mutation script above.

## Limitations and scope boundary

- Scope: a targeted security re-check of `0352a68e..d0a4ff28` and of the PR body at `d0a4ff28`. Not a Tier 2 completeness review.
- Not re-run: `d4-report.py`, the D6 mutations, the rollback. Not re-judged: EG1, EG2, EG4 to EG6 content.
- Self-reported: reviewer models in the cited records. Not checked: whether the owner quotes in the plan and PR body are authentic.
- Not used: any live system, cluster, credential, secret, tenant data or break-glass kubeconfig. I found no secret value or tenant data.
- Not done: editing the plan, staging, committing, pushing or merging. This file is the only file I wrote in the worktree.
