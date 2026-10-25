# Standard 6.0.0 activation: review record

Pull request #728, branch `docs/plan-standard-6-0-0`, base `f3eb2a6f`.
Risk tier A (governance validators are security-controlling paths, `AGENTS.md` Section 14).
Caps under standard 5.0.0 Section 7: Tier A 5 builder / 11 review passes.

## Review passes

Every pass ran in a fresh session separate from the Builder's. Passes 2 to 7 used reviewers who took part in no earlier pass. Each pass had a Reviewer (Full Context Review) and a separate Security Reviewer.

| Pass | Head reviewed | Reviewer verdict | Security verdict | Material findings | Fixed in |
| --- | --- | --- | --- | --- | --- |
| 1 | `7149ad34` | CHANGES_REQUESTED | CHANGES_REQUESTED | linter bypasses (indented rows, prose markers, hidden fields); stale planner wording in `AGENTS.md` and two restating docs; O90 pin dropped | `110b6461` |
| 2 | `110b6461` | CHANGES_REQUESTED | CHANGES_REQUESTED | non-CommonMark hiding of decision lines; look-alike version characters; Section 1 revision rules had no validator | `584d72ba` |
| 3 | `584d72ba` | CHANGES_REQUESTED | CHANGES_REQUESTED | a version downgrade skipped the base comparison | `283cf221` |
| 4 | `283cf221` | CHANGES_REQUESTED | CHANGES_REQUESTED | plan detection by name or title could be dodged; symlinked plans | `8818939e` |
| 5 | `8818939e` | CHANGES_REQUESTED | CHANGES_REQUESTED | a respelled `Standard version` field switched off the 6.0.0 checks; respaced rows escaped the hidden-line refusal; O107 overstated plan coverage | `37372fc6` |
| 6 | `37372fc6` | CHANGES_REQUESTED | CHANGES_REQUESTED | field names and the version respelled with entities, escapes, emphasis, case or unusual spaces; indented or level-5 decision headings; an option row hidden by comment markers inside code spans | `3cdce49d` |
| 7 | `3cdce49d` | CHANGES_REQUESTED | CHANGES_REQUESTED | raw HTML (declarations, processing instructions, script blocks, inline tags in field names), block quotes and link reference definitions still let a reader and the linter disagree; a false positive on a non-6.0.0 version cell | this revision (false positive fixed; the rest disclosed with expiry, PD-3) |

Full findings, reproductions and attacks are in the pull request conversation and the commit messages of each fix.

## Builder cap

The builder cap of 5 was reached after the pass 4 fixes, with pass 5 findings open. The Builder stopped and put the choice to the owner as decision PD-1 with three options (one more round, merge with the gaps disclosed, or split the work). In the 2026-10-22 interactive session the owner chose: "A: one more round (Recommended)". That raises the builder cap for this pull request to 6, inside Tier A.

Pass 6 again found material findings of one kind (Markdown written so a reader and the linter read it differently). The Builder stopped and put decision PD-2 to the owner: one more round with a general plain-region rule, merging with the gap disclosed, or activating and splitting the hardening into its own plan. In the same session the owner chose: "A: plain-region round (Recommended)". That raises the builder cap to 7.

Pass 7 found the same class again through raw HTML, block quotes and link reference definitions. The Builder put decision PD-3 to the owner with four options (another regex round, a parser rewrite in this pull request, activating with the gap disclosed and the parser linter split into its own plan, or merging as is). The owner chose: "C: activate and split (Recommended)". This revision is builder iteration 8, limited to that choice: it fixes the pass 7 false positive and records the remaining gap, with expiry 2026-12-11, in the standard's Section 1 rule and ledger row O107. The review cap of 11 is unchanged, and pass 8 is the next review.

## Gaps that stay review-enforced

Listed in ledger row O107 item (2): deleted plans, renamed plans, file-type changes, pull requests merged without being brought up to date, rebase merges, files under `evidence`, `templates` or `incidents` folders, non-`.md` files (including `.MD`), letters from other scripts that look like Latin letters, raw HTML, block quotes and link reference definitions in Document Control and Decisions (accepted until 2026-12-11, pending a parser-based linter plan), and the planner's actual model (proved from session provenance at plan review).
