# D7 rebuild targeted security-specialist re-review 3 (PR #611, plan 0.8.5)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #611, D7 of `AGENT-CONTRACT-PLAN` revision 0.8.5; scope `git diff 66fdfb7c b27b8bb5` |
| Head reviewed | `b27b8bb5a32e54e2768a9b80615a4fedd0da5ed5` (base `2e9e0036f7ebca2a7c285751bf5f72b81eb2084b`) |
| Reviewer | Independent security-specialist reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-13 |
| Verdict | **APPROVE**, bound to head `b27b8bb5`. No blocking, high or medium findings; two new low findings, both fail closed |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file |
| Bar | Full bar for an executable-path change |

## Integrity (reviewer-verified)

`git diff 66fdfb7c b27b8bb5` changes exactly seven files, all expected. `AGENTS.md` (blob `24b27a58`), `.github/CODEOWNERS` (`18515db4`), `scripts/check-build-phase-adapters.py` (`96a1f385`) and `lf-wording-5.md` (`057cc72b`) have the same blob at both heads. `origin/main` is `2e9e0036` and has no O50 row; against `main` the ledger diff is one added line. The checker passes and 168 tests pass. The GitHub activity API shows the push of `b27b8bb5` at 2026-10-13T07:21:03Z, inside the owner's window ending 22:00 UTC. The PR body states the new condition and no longer says "exact merged head".

## Findings

| ID | Severity | Location | Defect | Attack |
| --- | --- | --- | --- | --- |
| D7-S8 | low | O50 Decided-by, last clause | The row never defines "review-record files"; a reader can see which files were added (`git diff --name-status` shows `A` lines) but not mechanically whether an added file is a review record | After both approvals, a records-only commit could also add `lf-wording-6.md`, a new markings file or a `.py` file (the folder already holds `d4-report.py`); edits to existing files show as `M` and fail; harm is limited because `AGENTS.md` is SHA-pinned in CI and `lf-wording-5.md` is hash-pinned in O50. Rewordable: name the pattern `d7r-*-review-*.md` |
| D7-S9 | low | same clause | "The merged tree" is compared with the approved head; branch protection does not require the branch to be up to date, so if `main` moves before the squash merge the merged tree holds other PRs' changes and, read literally, the condition fails | Merge any PR before #611 and compare `b27b8bb5` with the squash commit. Rewordable: compare the squash commit's diff against its parent. Workaround: merge while `origin/main` is still `2e9e0036` |

## Answers to the attack questions (reviewer)

1. **Binding condition:** it can now be met and is not a loophole. One reviewer only fails ("both reviewers"); records bound to different heads fail ("one PR head"); a records-only commit that also edits a non-record file shows as `M` and fails; a forged or relayed APPROVE record is the recorded unauthenticated-quotation limit and is not made worse.
2. **Editing O50 before merge:** legitimate; OD-11 (a) and (b) apply to the commit that adds the row to `main`, and the diff against `main` is one added line.
3. **LF-19 sentence:** no overreach; plan 0.8.5 (line 225) and `lf-wording-5.md` (line 150) both list LF-19 as implementing OD-11, and the owner approved plan 0.8.5.
4. **`kubectl-access.md` line 90:** matches `AGENTS.md` rule (5) at line 134; nothing narrowed or widened.
5. **New records:** neither the two round-2 records nor the build record contains a sentence that grants authority; the related sentences limit it.

## Earlier findings (reviewer)

D7-S6 closed (the condition can now be met). D7-S7 closed (both disposition sections retitled). Tier 2 F1 closed (D7-S8 and D7-S9 are its low leftovers). F2 closed. F3 closed. F4 closed.

## What a later push needs (reviewer)

The branch still differs from `origin/main` under `.github/`, so OD-9 test (a) applies to every push. Until 2026-10-13 22:00 UTC the owner's message covers pushes to `ac1/d7-rebuild`, including the commit that adds the approving records. After 22:00 UTC each push needs a new owner message, typed by the owner, naming the branch, the scope and an expiry; so does any PR edit, comment or label an agent causes. Merging is never covered by the push authorization. The records commit must only add `d7r-*-review-*.md` files, with no `M` lines, so O50's condition holds.

## Control versus convention (reviewer)

Enforced by code: the `AGENTS.md` SHA pin, checked in CI; the CODEOWNERS entries are only a listing while code-owner review is off. Convention only: O50's review-record condition (including who counts as a reviewer and what counts as a record), authenticity of the records (the builder transcribes them), the push window, the incident-markings file, and the append-only ledger rule. All are recorded limits in plan section 15; this head does not make them worse.

## Builder disposition (not part of the review)

D7-S8 and D7-S9 are recorded as low residuals of O50's wording. They are handled by procedure at merge: the records commit adds only `d7r-*-review-*.md` files (verified with `git diff --name-status`), and the owner confirms `origin/main` equals `2e9e0036` immediately before merging. O50 is not edited again; if its condition ever needs rewording, a superseding row does it.
