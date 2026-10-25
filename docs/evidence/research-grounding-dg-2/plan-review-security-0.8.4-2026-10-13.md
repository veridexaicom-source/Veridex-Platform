# Security review: DOC-GROUNDING-PLAN 0.8.4 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Security-specialist plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `c0555c01a95b58620353dea902c5a7d37709e00c` |
| Date | 2026-10-13 |
| Verdict | **APPROVE**, bound to `c0555c01`: no material finding (one low, six info) |

Recorded by the builder from the reviewer's returned report; wording condensed, findings and verdict unchanged. This record is added in a later commit that changes no plan text. The packet is at its builder cap (iteration 5 of 5), so the items below are carried as D1 and EG1 test conditions, not a new revision. The reviewer ran about 60 cases against the real standard and ledger, with a literal implementation of the section 12 rule and markdown-it-py 3.0.0 (`commonmark` plus `table`) as renderer: VERIFIED against markdown-it, DOCUMENTED for GitHub's cmark-gfm.

The reviewer found no false `ACTIVE` the owner would not see, no authority or review-independence escalation, and no wedge that cannot be repaired. Turning on section 22 without the owner's row is possible only through the paths the plan already records: a forged Decided-by cell, a lowered Version with an escaped section 22 and a removed gating sentence, a re-flip after rollback, and a pull request that rewrites the checker.

## Findings and the D1 / EG1 test condition each carries

| ID | Severity | Finding | Carried as |
| --- | --- | --- | --- |
| F1 | low (not material) | The cross-check never says the rendered table must have exactly one Version and one Status row. A row whose first cell only renders as `Status` (`&#83;tatus`, `*Status*`, `Status<!-- -->`, `Status` plus NBSP, `Stat&#x75;s`) is invisible to the rule while the render shows two Status rows. It activates nothing, because the gating sentence needs a binding activation row, and the raw diff and render both show it. | D1: the cross-check asserts exactly one rendered Version row and one rendered Status row by rendered first-cell text, in the first table under the rendered heading (or the rule rejects `&`, `<`, `*`, `_`, `\`, backticks and non-ASCII in the first cell of every document-control table line). The five decoys are required failing mutations. |
| F2 | info | After the X8b repair the render shows activation rows [O53, O53, O54] while the rule reads O54, so a cross-check requiring "rendered row equals the rule's row" would fail on the repair. | The ledger comparison is "the rule's row is among the rendered activation-phrase rows, with identical cells". |
| F3 | info | The markdown-it-py `gfm-like` preset needs the unpinned `linkify-it-py` and raises `ModuleNotFoundError`. | Build the parser as `MarkdownIt("commonmark").enable("table")`, pinning only `markdown-it-py` and `mdurl`. |
| F4 | info | The gating sentences are inline code containing backticks, so the rendered plan splits them; the `AGENTS.md` sentence says "Status ACTIVE" without naming whose. | Pin the exact text from the raw source bytes in the EG1 record; optionally say "the standard's Status". |
| F5 | info | The fix-forward paragraph gives a remedy only for the lone CR; an activation-phrase row with `\|` needs the same reviewed checker change. It can only arise through two concurrent merges under non-strict checks. | EG1 reviewers note the remedy. |
| F6 | info | An ID cell `O53` followed by a non-breaking space fails the ID pattern, so the rule ignores that row while the render shows a second O53. | Covered by the recorded Decided-by residual; the owner reads the row. |
| F7 | info | "cells of `-` with optional `:` and spaces" could read as allowing a delimiter like `- -`, which GFM rejects. | Implement the delimiter cell as `^\s*:?-+:?\s*$`. |

## Dispositions of S1 to S8

All eight confirmed fixed and re-attacked at the head: S1 (line after table), S2 (exact header and delimiter), S3 (escaped pipe limited to activation-phrase rows), S4 (cross-check on head files in every plan-route run; `ci.yml` installs `scripts/requirements-plan-tests.txt` and runs the adapter tests on that route), S5, S6, S7, S8.

## Other attacks that failed closed or matched the render

Lone CR; form feed, vertical tab, NEL, U+2028, U+001C; NUL in a row; a pipe in a code span; trailing backslash before a pipe; list or blockquote before the ledger heading; a setext decoy heading; a link reference definition before the table; Status followed by prose; `04.0.0`; `4.0.10` against `4.0.1`; a duplicate ID (repaired by a fresh row). The insert-only command is sound: if the only removed lines are the three uniquely worded rows, the base minus those rows is a subsequence of the candidate whatever diff algorithm git picks.
