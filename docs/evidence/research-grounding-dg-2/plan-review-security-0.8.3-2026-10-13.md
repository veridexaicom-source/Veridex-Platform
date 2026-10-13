# Security review: DOC-GROUNDING-PLAN 0.8.3 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Security-specialist plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `e95616488967f6e2d4dc6b47d2e6cfd7d211bc55` (base `d9f079619ef58be82716dd6a4461abaad5fdd14f`) |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to `e9561648`: three medium findings |

Recorded by the builder from the reviewer's returned report; wording condensed, findings and verdict unchanged. The "Addressed in 0.8.4" column was added by the builder. Rendering was checked with markdown-it-py 3.0.0 (VERIFIED against markdown-it, DOCUMENTED for GitHub's cmark-gfm). Read-only, plan text only. No route was found that turns on section 22 without some ledger row; the one way to do it with a row the owner did not write is the recorded residual that the Decided-by cell is not checked.

## Findings

| ID | Severity | Finding | Addressed in 0.8.4 |
| --- | --- | --- | --- |
| S1 | medium | The table ended at the first line not beginning with `\|`; GFM keeps adding rows from following pipe-less or up-to-3-space-indented lines, so a `Status \| ACTIVE` line after the table rendered as a further row while the rule read `PROPOSED` (A1, A1b; a second Version row, A1c). | The line after either table must be empty or the file must end; A1, A1b, A1c are required failing mutations. |
| S3 | medium | After activation any later row legitimately containing `\|` would fail the rule on every plan-route pull request, and a fresh owner row does not repair it, so "no ledger row needs to change" was false. | The `\|` ban applies only to table lines that contain the activation phrase; an unrelated escaped-pipe row passes (must-pass mutation); X2 still fails. |
| S4 | medium | The rendering cross-check covered only the listed mutations, so S1 and S2 were outside it, and its parser had no install path (`scripts/requirements-plan-tests.txt` pins only pytest and is not in D1's path list). | The cross-check runs on the head files in every plan-route run and fails rather than skips; exact pins for `markdown-it-py` and `mdurl` in the requirements file, added to D1's path list; GitHub-renderer residual recorded. |
| S2 | low | Header and delimiter rows were not validated (wrong width delimiter, cut ledger header). | Exact header cells and delimiter rows with equal width are required. |
| S5 | low | At Version 3.9.9 with Status `ACTIVE`, section 22 can be kept in escaped or entity form so it renders the same while the rule passes. | Also fails below 4.0.0 when `DOC-GROUNDING-DG-2` appears; the escaped-spelling residual is recorded in section 15. |
| S6 | low | The gating sentence did not require the activation row to be binding under the ledger-binding rule. | "a binding gate-ledger activation row (`AGENTS.md` Governing Decisions)". |
| S7 | info | The cell split was ambiguous for trailing spaces after the last pipe. | Strip spaces and tabs from both line ends, then trim cells of spaces and tabs only; mutation added. |
| S8 | info | Non-strict merges can combine two passing pull requests into a failing `main`. | Residual recorded in section 15. |

## Attacks that failed closed or were consistent with the render

Lone CR, BOM, U+2028 and NBSP; `- <!--` and `> <!--` containers; pipes in code spans; `&#124;`; a row without a trailing pipe; Status followed by a comment; a pipe-less forged row after the ledger table; duplicate activation ID (repaired by a fresh row); a blank line splitting the table (repaired by removing it). Insert-only commands: no config-driven false pass found. Precedence: no escalation found.
