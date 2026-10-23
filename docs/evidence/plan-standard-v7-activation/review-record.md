# Standard 7.0.0 activation: review record

Pull request #740, branch `docs/plan-standard-7-0-0`, base `d1bc7281`.
Risk tier A (governance validators and `AGENTS.md` are security-controlling paths, `AGENTS.md` Section 14).
Caps under standard 6.0.0 Section 7, which governs this pull request until it merges: Tier A 5 builder / 11 review passes, each with a separate security pass.

## Review passes

No review pass has run yet. Every pass must run in a fresh session separate from the Builder's, with a Reviewer (Full Context Review) and a separate Security Reviewer.

| Pass | Head reviewed | Reviewer verdict | Security verdict | Material findings | Fixed in |
| --- | --- | --- | --- | --- | --- |

## What reviewers should attack first

- The plan approval rule in `AGENTS.md` Governing Decisions and the accepted risk in ledger row O126 item (3): an agent-written approval record can be fabricated.
- The Tier B plan-review exception of standard Section 10: whether any deliverable can lower review on a validator, pin, CI workflow or live security control.
- The plan-review cap and the owner's one-step decision at the cap (standard Section 7).
- The bundle validator keeps its `-v6` file name; check that every new required sentence and the pinned 6.0.0 activation row fail closed when changed.

## Builder

Builder iteration 1, Claude Code on `claude-opus-5-5`.
