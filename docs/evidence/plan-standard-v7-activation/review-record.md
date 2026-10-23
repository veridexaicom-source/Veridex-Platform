# Standard 7.0.0 activation: review record

Pull request #740, branch `docs/plan-standard-7-0-0`, base `d1bc7281`.
Risk tier A (governance validators and `AGENTS.md` are security-controlling paths, `AGENTS.md` Section 14).
Caps under standard 6.0.0 Section 7, which governs this pull request until it merges: Tier A 5 builder / 11 review passes, each with a separate security pass.

## Review passes

Every pass runs in a fresh session separate from the Builder's, with a Reviewer (Full Context Review) and a separate Security Reviewer. Pass 1 used two fresh sessions on `claude-opus-5-5`; neither wrote any of this pull request.

| Pass | Head reviewed | Reviewer verdict | Security verdict | Material findings | Fixed in |
| --- | --- | --- | --- | --- | --- |
| 1 | `22dfa7d8` | CHANGES_REQUESTED ([report](full-context-review-pass1-2026-10-23.md); 3 high, 4 medium, 5 low, 2 info) | CHANGES_REQUESTED ([report](security-review-pass1-2026-10-23.md); 2 high, 7 medium, 3 low, 2 info) | approval record can be forged and agent-published (SEC-1); Tier B plan-review exception reaches authorization rules and pins (SEC-2, FC-5); Status edit breaks the preflight blob check (FC-1, SEC-3); last revision unreviewed (FC-2, SEC-5); new deterministic rules have no validator (FC-4, SEC-4); 7.0.0 number collides with O112, O113, O124 (FC-3) | builder iteration 2 (owner decisions D1 A, D2 narrow, D3 checker, D4 re-point, D5 owner merges the activation; see the pass 1 dispositions below) |

## What reviewers should attack first

- The plan approval rule in `AGENTS.md` Governing Decisions and the accepted risk in ledger row O126 item (3): an agent-written approval record can be fabricated.
- The Tier B plan-review exception of standard Section 10: whether any deliverable can lower review on a validator, pin, CI workflow or live security control.
- The plan-review cap and the owner's one-step decision at the cap (standard Section 7).
- The bundle validator keeps its `-v6` file name; check that every new required sentence and the pinned 6.0.0 activation row fail closed when changed.

## Pass 1 dispositions (builder iteration 2)

| Finding | Severity | Disposition |
| --- | --- | --- |
| SEC-1 | high | Fixed: the owner alone merges a PR that adds or changes an approval record (`AGENTS.md` Governing Decisions and Agent Merges; O126 item (3)); no identity risk is accepted |
| SEC-2, FC-5 | high | Fixed: the Section 10 exception excludes the `AGENTS.md` authorization sections, standard Sections 7, 10 and 12, `scripts/`, `.github/`, the manifest, any pin, live controls and Section 12 triggers; anti-split rule added |
| FC-1, SEC-3 | high / medium | Fixed: the plan file is not edited at approval; the record is the approved state; preflight compares the record's blob |
| FC-2, SEC-5 | high / medium | Fixed: plan caps are Tier A 3 passes / 2 revisions, Tier B 2 / 1, Tier C 1 / 0; every revision gets a pass; the security role confirms its findings in the final pass |
| FC-4, SEC-4 | high / medium | Fixed: `scripts/check-plan-approval.py` with 32 tests, run in CI on every PR |
| FC-3 | medium | Fixed: O126 item (4) re-points the 7.0.0 mentions in O112, O113 and O124 to the D.CSB.2 activation |
| SEC-6 | medium | Fixed: severities defined, security floor of medium, only the raising or a later reviewer lowers it, an unconfirmed high blocks |
| FC-6, SEC-8 | medium | Fixed: the approval record copies the owner report |
| SEC-7 | medium | Fixed: the bundle validator is pinned in `scripts/check-build-phase-adapters.py` |
| SEC-9 | medium | Fixed: an approval with open material findings takes effect only when their acceptance rows bind; preflight checks it |
| FC-7 | medium | Fixed: workflow preflight table, ledger-pending README, working guide, `AGENTS.md` Agent Roles; the profile cap note is in standard Section 7 |
| FC-8, SEC-13 | low / info | Fixed: the contract checker resolves each `declared_by` |
| FC-9, SEC-10 | low | Moot: no risk is accepted any more, so there is no expiry |
| FC-10 | low | Fixed: record name includes `-rev` and the revision; the record names the standard version in force |
| FC-11 | low | Fixed: UTC month, all versions count, the owner classifies urgency in the activation row |
| FC-12 | low | Fixed: the Planner drafts acceptance rows; the owner's merge binds them |
| SEC-11 | low | Fixed: an approval record is not a Section 16 authorization |
| SEC-12 | low | Fixed: full 40-character SHA, reachable from main, checked by the checker |
| FC-13 | info | Fixed: an escalated Tier C plan keeps its count |
| FC-14 | info | Fixed: one-line note in Section 11 |
| SEC-14 | info | Fixed: the security passes are inside the plan-review cap |

## Builder

Builder iterations 1 and 2, Claude Code on `claude-opus-5-5`.
