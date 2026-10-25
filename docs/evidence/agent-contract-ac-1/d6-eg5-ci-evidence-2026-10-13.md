# AC-1 D6: EG5 CI evidence and dated follow-ups

| Field | Value |
| --- | --- |
| Role | Builder record (captured from GitHub and Git on 2026-10-13) |
| Plan | `AGENT-CONTRACT-PLAN` revision 0.8.6, approved by ledger row O51 (merge commit `0021fd90f7c0aa6d2028d2168e80d8e4add5b0dd`), deliverable D6, exit gate EG5 |
| Subject | The contract-integrity check and its CI wiring, merged by PR #613 as `8918c64ddce8cb5e506e2641b463147473d6c952` |
| Proof class | `unit` (script, tests and CI); no runtime target |
| Does not claim | EG5 closure. The plan's evidence manifest keeps its `PENDING` rows; this record supplies the CI run IDs those rows were waiting for and does not edit the approved plan text. |

## CI runs

All runs are GitHub Actions, workflow "CI" unless stated.

| Run ID | Event | Head | Result | What it shows |
| --- | --- | --- | --- | --- |
| `38420508724` | pull request #613 | `181f2ef31f7600156f6a4b170f5c8de7a7ace4fc` (final head) | success | The first executed CI run of the D6 check (an earlier run on the same head, `38413273856`, was skipped; it was created five seconds after the PR opened as a draft). The "Fast validations" job succeeded, including the steps "Validate the agent contract", "Unit-test the plan linters and ingestion contracts", "Validate build-phase harness adapters", "Validate the verification registry", "Validate changed plans and phases" and "Validate pull-request governance contract". 13 checks passed on the PR in total. |
| `38420508629` | pull request #613, workflow "PR governance" | `181f2ef3` | success | The PR body satisfied the governance contract. |
| `38423518605` | push to `main` | `8918c64ddce8cb5e506e2641b463147473d6c952` (the D6 merge) | success | All 12 jobs of the post-merge run succeeded. |
| `38415781920` | push to `main` | `0021fd90` (plan 0.8.6 merge, PR #612) | success | Context: the plan the check was built to. |
| `38419406155` | push to `main` | `5b7694a7` (ledger row O51, PR #614) | success | Context: the ledger the check reads, with O51 appended. |

## Merge record

| PR | Merge commit | Merged (UTC) | Content |
| --- | --- | --- | --- |
| #612 | `0021fd90f7c0aa6d2028d2168e80d8e4add5b0dd` | 2026-10-13 14:43 | AC-1 plan 0.8.6, Status `APPROVED` |
| #614 | `5b7694a78b6cbef97ad99a25500ebfda96d09348` | 2026-10-13 15:08 | Ledger row O51 recording the owner's approval of 0.8.6 |
| #613 | `8918c64ddce8cb5e506e2641b463147473d6c952` | 2026-10-13 15:36 | D6: script, manifest, 64 tests, CI step, classifier filter, CODEOWNERS entries, build and review records |

## EG5 elements and where each is evidenced

| EG5 element (plan section 13) | Evidence | Status |
| --- | --- | --- |
| `check-agent-contract.py` passes on the merged contract | CI runs `38420508724` and `38423518605` | Met on the merged contract |
| Fails on M1 to M6 and M9 to M11; M7 and M8 show the stated visibility; M12 recorded as a residual | The 64 tests in `tests/test_check_agent_contract.py` (run in CI), the mutation runs in `d6-build-record-2026-10-13.md`, and the reviewers' own mutation logs in `d6-tier2-review-1..5-2026-10-13.md` and `d6-security-review-1..5-2026-10-13.md`; the visibility-only limit for M8 is stated in the mutation log of `d6-tier2-review-1-2026-10-13.md` | Met by tests and review records; the build record states M12 is not detected mechanically |
| CI step, classifier filter and CODEOWNERS entries present | `.github/workflows/ci.yml`, `.github/scripts/classify-ci-changes.sh` and `.github/CODEOWNERS` in `8918c64d`; the step ran in `38420508724` | Met |
| Independent reviewer confirms the manifest hashes equal the reviewed text and the wording-file blocks, and confirms the stated limit | Round-4 and round-5 records (claude-opus-5-5) recomputed all 23 part hashes, both `CLAUDE.md` hashes, the 24 required-sentence digests and the two ledger-row digests | Confirmed for iteration 4 and its iteration-5 delta; the plan's stated limit has two parts, both recorded: the visibility-only limit for M8 and M12 (the round-1 Tier 2 mutation log, and the security records `d6-security-review-4-2026-10-13.md` and `d6-security-review-5-2026-10-13.md`) and the coverage limit, that the other adapters and nested instruction files are not covered by D6 (`d6-security-review-1-2026-10-13.md` SEC-6, whose rationale `d6-security-review-4-2026-10-13.md` S4-5 corrected). The wording-file `after` blocks were checked in `d6-tier2-review-1-2026-10-13.md` (all 6 from the superseding wording file and 21 of 24 from the first, the rest being superseded or covered by the D1 and D7 reviews). The round-4 and round-5 reviewers were independent only of the iteration-4 and iteration-5 deltas and the plan revision (Opus 5.5 also built iterations 1 to 3) |
| Plan 0.8.6 approved and recorded before D6 merges | Ledger row O51, merged before PR #613 | Met |

## Open follow-ups (dated; owner and dates are proposals for the owner to decide)

The reviewers rated F1 to F4 low or info. F5 cites SEC-3, which the security reviewer rated medium (repository posture, outside D6's diff); it is an owner decision. None of them blocks the merge that has already happened. They are recorded here so they are not lost.

| ID | Follow-up | Evidence | Proposed review date | Proposed owner |
| --- | --- | --- | --- | --- |
| F1 | The 1,000,000-byte read cap applies to `docs/evidence/gate-ledger.md`, which only grows. When the ledger passes the cap, "Fast validations" fails closed on every plan-path pull request until the cap is raised. Measured sizes: 114,977 bytes at `4af569b5` (2026-10-11), 123,112 at `cc09f9f7` (2026-10-13) and 125,544 at `5b7694a7` (2026-10-13). By commit timestamps that is 8,135 bytes in 1.52 days between the first two points (about 37.5 KB a week) and 10,567 bytes in 1.70 days across all three (about 43.6 KB a week). The reviewers estimated about 35 KB a week (Tier 2) and about 31.5 KB a week (security, 4.5 KB a day). The sample is short and bursty. At 31.5 to 43.6 KB a week the remaining 874,456 bytes last 20 to 28 weeks, so the cap is reached between early March and late April 2027. | `d6-security-review-5-2026-10-13.md` (S5-2), `d6-tier2-review-5-2026-10-13.md` (F1) | 2027-01-31 | Repository owner |
| F2 | A lookalike ledger row (`\| O49  \|` with two spaces, a leading space, or the real row wrapped in a comment) is not caught by the whole-row pin. Each variant needs a visible, CODEOWNERS-owned diff. | `d6-security-review-5-2026-10-13.md` (S5-1) | 2026-11-12 (with the other AC-1 residuals) | Repository owner |
| F3 | A committed root `CLAUDE.local.md` or `GEMINI.md`, or a nested `AGENTS.md` or `CLAUDE.md`, is neither hashed by D6 nor CODEOWNERS-owned. The adapter checker rejects such a file only if it mentions build-phase. | `d6-security-review-4-2026-10-13.md` (S4-5), `d6-tier2-review-5-2026-10-13.md` (F9) | 2026-11-12 | Repository owner |
| F4 | Hidden-text forms beyond HTML comments and closed column-0 fences (an unclosed fence, an indented code block, link-reference comments, HTML `hidden`) can hold a required sentence after a manifest regeneration. The section hash forces a visible diff. | Plan 0.8.6 section 15 residual row; `d6-security-review-4-2026-10-13.md` (S4-4) | 2026-11-12 | Repository owner |
| F5 | Branch protection on `main` requires no approvals, no code-owner review and no up-to-date branch, so the guard rests on process. | `d6-security-review-1-2026-10-13.md` (SEC-3); plan section 15 | Existing AC-1 review dates (2026-10-26 and 2026-11-12) | Repository owner |

## Limits of this record

- It is a capture of run results and merge facts as of 2026-10-13. It proves nothing about later commits.
- Run IDs and results were read from GitHub's API on 2026-10-13; the logs were not copied into the repository.
- The reviewers could not see the owner's chat, and the one reviewer-independence caveat above applies.
