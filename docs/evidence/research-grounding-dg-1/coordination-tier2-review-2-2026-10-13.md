# Tier 2 review 2: standard 4.0.0 plan coordination

| Field | Value |
| --- | --- |
| Role | Tier 2 reviewer (independent; did not author the change) |
| Model | claude-sonnet-5-5 (author: claude-opus-5-5) |
| Candidate SHA | `c6245e836f0f1fa82d4f1a2223aaa7fd6aa50ae2` |
| Delta reviewed | `git diff 667e2da2 c6245e83`, read in full for both plans |
| Date | 2026-10-13 |
| Verdict | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `c6245e83`. No medium-or-higher findings; all six round-1 medium findings fixed |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged.

## Round-1 disposition

| ID | Status |
| --- | --- |
| F1 | Fixed. D1 closes on EG1, and the activation row moved to D9. |
| F2 | Fixed, with residual N1. 4.0.0 merges `PROPOSED`, gated in both the standard and `AGENTS.md`. Removing a gating sentence is an EG1 mutation. |
| F3 | Fixed. An owned coordination-row step exists in both plans. |
| F4 | Fixed, with residual N3. EG4 re-compares the method's dependent sections, and P1/P2 review is repeated where their meaning changed. |
| F5 | Fixed. The reviewer re-verified agent-lessons (`APPROVED`, D3 edits `AGENTS.md`) and multi-agent governance (`ACTIVE`, D1 edits `AGENTS.md` and the standard). |
| F6 | Fixed. No "3.0.x" or "4.0.x" wording remains; both plans use the standard's change rule and name the pin owner. |
| F7 | Partly fixed (N2). |
| F8, F9, F10, F11, F12 | Fixed. |

## New findings

| ID | Severity | Location | Finding | Suggested fix |
| --- | --- | --- | --- | --- |
| N1 | low | grounding section 12; EG1 | A `PROPOSED` 4.0.0 on `main` sits beside O47 (3.0.0 `ACTIVE`). The file no longer holds the 3.0.0 text it says "continues", and the section 13.1 carve-out is itself a D1 hunk. | EG1 checks the carve-out wording and that the 3.0.0 obligations stay recoverable. |
| N2 | low | grounding D1 paths | Lint scripts and their tests are not in D1's paths in case the scaffold changes. | Add a conditional path with a mutation. |
| N3 | low | capability CS-1 section 2, EG4 | No named record or trigger for repeating the P1/P2 review. | Name the evidence file and trigger. |
| N4 | low | grounding EG1; capability EG4 | The D1 builder declares the hunks, so isolation is only as strong as the reviewers' check of that list. | Reviewers record the declared-hunk list before running the isolation diff. |
| N5 | low | grounding D1, EG1 | No deliverable owns the branch-protection or exception row. | The owner owns it, with a fresh row for each rebase. |
| N6 | low | grounding Evidence Manifest | The security row says "`PASS` with findings", but the file's verdict is APPROVE WITH NON-MATERIAL FINDINGS. | Align the wording. |
| N7 | info | review records | Both reviewers ran on claude-sonnet-5-5. That meets the different-model rule against the author, but it does not give two distinct reviewer models. | None required. |

## Checks run

- Both plan linters passed.
- `check-build-phase-adapters.py --strict` passed.
- The full delta was read.
- The agent-lessons and multi-agent governance statuses were verified with `git show` and `git grep` at `cc09f9f7`.
- Grep for stale version and activation wording.
- No pytest or CI run. No secrets or live systems were touched.
