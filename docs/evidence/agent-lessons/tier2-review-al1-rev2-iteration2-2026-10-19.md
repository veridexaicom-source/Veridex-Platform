# Tier 2 plan review, iteration 2: AL-1 plan revision 2

| Field | Value |
| --- | --- |
| Reviewed | PR #688, head `ced10db4603beeac0626ad312868e7e8fbddf645` (fresh Full Context Review; not the iteration 1 reviewer) |
| Base | `d643602e` |
| Role | Tier 2 plan reviewer (adversarial) |
| Reviewer | Separate session, model `claude-opus-5-5` (self-reported); the planner was `claude-sonnet-5-5`. Independence tier 2 by self-report |
| Date | 2026-10-19 |
| UTC start | 2026-10-19T16:03Z (approximate: the time the review was launched, taken from the session transcript) |
| Pass type | Full Context Review (fresh session) |
| Verdict | **REQUEST CHANGES** (two material findings F1 and F2, both from the M4 fix being incomplete) |

Iteration 1 findings M1, M2, M3, M5, N1 to N7 and OQ-1/OQ-2 were closed or reduced to wording. M2 was checked by simulation: a new `## Shared Lessons` section before `## Governing Principle`, declared by hand in the manifest, passes `check-agent-contract.py`, changes no existing part hash, and leaves `files` and `required_sentences` identical.

| ID | Severity | Finding | Material |
| --- | --- | --- | --- |
| F1 | High | The built D1 `agent-lessons/README.md` ("Reading lessons") says to read the working tree and use `origin/main` only when behind; this contradicts the plan's new read rule (`origin/main` only), and no deliverable or gate fixes the README. A session on an unmerged lesson branch would follow the README and load an unreviewed lesson | Yes |
| F2 | Medium | The EG6/D6 conflict case ("a conflicting lesson on an unmerged branch makes the agent stop and report") cannot be passed by an agent that follows the new read rule: it never sees the branch lesson, or treats it as untrusted and does not stop | Yes |
| N-A | Low | EG3 clause allows a header edit "if the version changes" but also says the AGENTS.md diff touches only the new section | No |
| N-B | Low | The exception C lapse row's control contradicts itself; `AGENTS.md` is not named in C's scope text (O82 item 4), only the validator pin | No |
| N-C | Low | Stale or unsupported citations: closure readiness said the review was not run; the reviewer's reading was cited as `DOCUMENTED` with no retained source; PR body stale | No |
| N-D | Low | `declared_by` is not machine-checked (any string passes) | No |
| N-E | Low | Rollback misses removing any required sentence that targets the removed section before `--write-manifest` | No |
| N-F | Low | "Minimum independence" uses a role name, not the standard's numbered tier | No |
| N-G | Low | The preface change list leaves out substantive changes (8.3 read and rank, 14.2 rollback, D4 attacks, EG3/EG4 thresholds, risk expiry move) | No |
| N-H | Info | EG3 checks that CODEOWNERS entries exist, not that they match | No |

Owed: fix F1 and F2 (and N-A to N-G), retain these reports in the repository, update the PR body, then a fresh Full Context Review of the exact new SHA (iteration 3 of a cap of 5). The approval row must name the exact approved SHA and must not authorize any D3 push, D3 wording, branch-protection change, or maturity advance beyond recording Specified.
