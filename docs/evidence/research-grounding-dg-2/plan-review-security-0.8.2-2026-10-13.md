# Security review: DOC-GROUNDING-PLAN 0.8.2 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Security-specialist plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `4a200a7d8f365f9447df7ce75854309f5a8c38c3` (base `d9f079619ef58be82716dd6a4461abaad5fdd14f`) |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to `4a200a7d`: one high and one medium finding |

Recorded by the builder from the reviewer's returned report; wording condensed, findings and verdict unchanged. The "Addressed in 0.8.3" column was added by the builder. Rendering claims were checked with markdown-it-py 3.0.0 (CommonMark plus the GFM table rule) as a stand-in for GitHub's renderer: VERIFIED against markdown-it, DOCUMENTED for GitHub. The review is read-only and plan-text only.

Headline: the claim "it reads by position, not by search, so the parse and the rendered page cannot differ" was still false. SR1 was only partly fixed.

## Findings

| ID | Severity | Finding | Addressed in 0.8.3 |
| --- | --- | --- | --- |
| NR1 | high | The rule normalised CRLF and split on LF, so a lone CR stayed inside a "line" that CommonMark treats as a line break; the ledger rule banned fence lines but not `<` lines. X1: a lone CR plus HTML comment hides the real heading while a decoy table renders; X3/X3b: a lone CR plus comment or fence hides a forged ledger row; X4: a comment line before the real ledger heading with a decoy heading. | Any remaining CR fails in both files; lines split on LF only; a ledger line beginning with `<` fails; X1, X3, X3b, X4 are required failing mutations; the "cannot differ" claim is replaced by a rendering cross-check in D1's tests. |
| NR2 | medium | The rule split cells on every `\|`; GFM keeps `\|` inside a cell, so an escaped pipe moved the activation phrase into the Conflict column while the rule saw it in the Decision cell (X2). | A parsed table line containing `\|` fails (zero in either file today); X2 is a required failing mutation. |
| NR3 | low | A decoy table could render above the real one through an indented or setext heading placed before the real heading (X6). | The standard's line 1 must begin with `# `, line 2 must be empty and line 3 must be `## Document control`. |
| NR4 | low | The off-switch check matched only lines beginning `## 22.`; a tab-spaced or indented heading reopened it (X5, X5b). | Matches any ATX heading for section 22 (up to three spaces or tabs, one to six `#`) and the gating-sentence text. |
| NR5 | low | The insert-only command passes on empty output under `color.diff=always` or a wrong base or path. | `--no-color`; both paths must exist; the output must be exactly the three document-control rows. |
| NR6 | low | A wedge caused by a row (two concurrent pull requests appending the same ID under non-strict checks) cannot be fixed by editing non-row text, and rows may not be edited. | Documented: the owner appends a fresh activation row; the rule accepts it; X8 and X8b are mutations. |
| NR7 | low | Precedence (c) protected only earlier sections of the standard; section 22 text on event fields or rollout could touch `AGENTS.md` authorization rules, section 7 proof rules or reviewer independence. | (c) extended to those; the topic list is closed (adding a topic is a version change). |
| NR8 | info | The added-lines classification ignored the three replacement lines. | Named as allowed added lines, each one line with its first cell unchanged. |
| NR9 | info | Every future activation, even for another plan or after withdrawal, needs the DG-2 clause. | Noted under decision point 1. |
| NR10 | info | The author's prototype compared the rule with itself, not with a rendered page. | A pinned CommonMark/GFM rendering cross-check is required in D1's tests and in EG1; the prototype claim is qualified. |

## Dispositions of SR1-SR11 as the reviewer checked them

SR2, SR5, SR7, SR8, SR10 fixed; SR11 acceptable; SR1, SR3, SR4, SR6, SR9 partly fixed, completed by NR1 to NR8 above. Live branch protection was re-read with `gh api` and matches section 15.

## Not verified

GitHub's own front-matter rendering (UNKNOWN; closed by NR3). No route to activate section 22 without the owner's row was found beyond the recorded residual that the Decided-by cell is not checked.
