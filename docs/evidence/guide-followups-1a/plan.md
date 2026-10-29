# Short plan: guide 1A Sessions and checklist Section 7 follow-ups

**Status:** draft, not reviewed, not approved · **Created:** 2026-10-29 · **Tier:** A (edits the pinned operating guide and a Section 7 rule that ledger row O145 makes Tier A) · **Form:** short plan under `docs/operating-guide.md` Section 2A.1

## 1. What changes and why

Review rounds 1 and 2 of pull request 770 left follow-ups that need a guide edit or a Section 7 edit (both Tier A under row O145). This plan closes them in one change so the guide and the checklist agree. No tier, pass cap, protected-gate role, app lane rule or owner-only merge changes.

| Finding | Edit |
|---|---|
| Reviewer R2-07, Security Reviewer S2-04 | Guide 1A Sessions bullet: one session may hold planner, coder and documenter for Tier B and C, but Collect, Return and Close (checklist Section 7) are held by a session that is not the coder, in every tier. |
| S2-02, R2-01 residue | Checklist Section 7: Ready and the Repeat cap check also go to a non-coder; a session that held any other function on the change (Reviewer, Security Reviewer, gate-test implementer, documenter, planner) does not collect. |
| R2-03 | Section 7 intro: the orchestrator is a role under row O144 (no longer "binds when its row merges"). |
| R2-04, S2-03 | Step 4: Return waits for a late Security Reviewer; step 6: Close needs a verdict from every role the tier needs. |
| R2-06 | Section 4 and step 3: the changed-path list is required in every pass, not only the app lane. |
| R2-08 | Step 6: a material finding closes only by a fix and a later pass, never by a newer session of the same pass (guide 2B.6). |
| R2-09 | New rule: a tier change after the first pass returns to step 1 under the new tier. |
| R2-10, R2-11, S2-05 | Carry over the stalled-replacement rule and the Tier C to Tier B escalation; Specified evidence cites 2A.2 for Tier A; merge wording says a fresh session that is not the coder. |
| (pin) | `GUIDE_SHA256` in `scripts/check-build-phase-adapters.py` moves with the guide. |

## 2. Assets and trust boundaries

The reviewer-independence control (who collects verdicts and who may merge), the guide pin, and the contract text that cites Section 7 (`AGENTS.md` Agent Roles). A reworded rule must not weaken a pinned rule, and the pin change must not carry other text.

## 3. Abuse cases and named bypass tests

For the Security Reviewer to attack on the plan, then the diff:
1. A coder runs Collect, Return and Close under the new Sessions bullet.
2. Close passes with only the Reviewer's verdict after the Reviewer said security-relevant yes.
3. A newer same-pass session posts an approval and closes a material finding.
4. A tier is raised mid-review and the merge proceeds under the old tier.
5. The pin edit hides a wider guide change (the diff must show one hash line).
6. Splitting the change to give one half a lower tier (the "together" rule in guide Section 1).
7. A guide renumbering breaks a checklist anchor (the link check must fail).

## 4. Protected gates touched

Governance: `scripts/check-build-phase-adapters.py` (guide pin) and `scripts/check-agent-contract.py`. Assertion: both pass on the head and the diff of the pin script is one line. Threshold: exit 0.

## 5. Tests, rollback, left out

- **Tests:** `check-build-phase-adapters.py --strict`, `check-agent-contract.py`, `lint-plan-template.py`, `lint-plan-integrity.py`, a link and anchor check of the checklist, and the plan-job pytest suites. No Section 12 trigger and no recovery test applies: no stateful component changes.
- **Rollback:** revert the pull request; the guide, the checklist and the pin revert together.
- **Left out:** caps, tiers, the app lane, `AGENTS.md` text, the Agent-Team profile in `docs/build-workflow.md`, and any ledger row (O144 and O145 already cover roles and tier; a rule change in this plan may need one, which the owner decides).

## 6. Authorizations and owner decisions

No Section 12 authorization. The owner approves the plan by a typed message naming this plan and its full 40-character SHA (guide 2A.3). The owner alone merges the pull request (Tier A).
