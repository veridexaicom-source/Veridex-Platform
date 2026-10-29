# Short plan: guide 1A and checklist Section 7 follow-ups (revision 2)

**Status:** draft, not approved · **Created:** 2026-10-29 · **Revised:** 2026-10-29 after plan review pass 1 (verdicts on pull request 772) · **Tier:** A (edits the pinned operating guide, the guide pin, and a Section 7 rule that row O145 makes Tier A) · **Form:** short plan under `docs/operating-guide.md` Section 2A.1

## 1. What changes and why

Review rounds 1 and 2 of pull request 770 left follow-ups. This plan closes them in one change so the guide and the checklist agree. No tier, pass cap, protected-gate role, app lane rule or owner-only merge changes. Cost to disclose: Tier B and C work now needs a non-coder session to Collect, Return and Close, where before a coder could hold every function (guide 1A Sessions).

**Guide edits (all of them):** the Sessions bullet; the Orchestrator row of the function table (adds Ready and the pass-cap check to what a non-coder holds, and "never collects its own change's verdicts" to Must not); the Review loop bullet (states the rule for every tier, not only the app lane); the header (Version 1.3; the draft note removed because rows O144 and O145 are merged; binding records add O144 and O145). Nothing else in the guide changes.

**Checklist edits (Section 7, 4, 1):**

| Finding | Edit |
|---|---|
| R2-07, S2-04 | Sessions: one session may hold planner, coder and documenter for Tier B and C; Collect, Return and Close are held by a session that is not the coder, in every tier. |
| S2-02 | Ready and the Repeat cap check also go to a non-coder. A session that held any other function on the change (Reviewer, Security Reviewer, gate-test implementer, documenter, planner) does not collect. |
| S1-03 (plan review) | The Close report names the collecting session's ID and states that it held no other function on the change and was not a fork of the coder; a report without that is incomplete. |
| R2-11, R1-05 | The collecting session supplies reviewer session IDs the reviewer could not see, labelled "supplied by the collecting session". "Whether a security review ran" is filled at Close from the verdicts that exist. |
| R2-03 | The orchestrator is a role under row O144. |
| R2-04, S2-03, S1-06 | Return waits for a late Security Reviewer; the wait ends at the two-hour stalled stop and tells the owner. Close needs a verdict from every role the tier needs, and from the Security Reviewer once the Reviewer says security-relevant yes or leaves it unclear. |
| R2-06 | The changed-path list is required in every pass. |
| R2-08 | A material finding closes only by a fix and a later pass, never by a newer session of the same pass (guide 2B.6). A replacement for a stalled session takes the same pass and posts a first verdict, not a closure. |
| R2-09, S1-04 | A tier change after the first pass returns to step 1; passes already used count against the new tier's caps (guide Section 3); merge is held until the new tier's steps are met; only the owner lowers a tier. |
| R2-10, R2-11, S2-05 | Carry over the stalled-replacement rule and the Tier C to Tier B escalation; the Specified evidence cites 2A.2 for Tier A; merge wording is "a fresh session that is not the coder". |

Left out on purpose: R2-02 (settled by row O145), R2-05 (stale description of the merged pull request 770), R2-12 (cosmetic).

## 2. Assets and trust boundaries

The reviewer-independence control (who collects verdicts and who may merge), the guide pin, and the contract text that cites Section 7 (`AGENTS.md` Agent Roles). A reworded rule must not weaken a pinned rule, and the pin change must not carry other text.

## 3. Abuse cases, with the observation that decides each

| # | Attack | Command or observation | Expected |
|---|---|---|---|
| 1 | A coder briefs a sub-session or fork and calls it "not the coder" to collect | Read the new Close report rule and step 3 | A report without a session ID, a no-other-function statement and a not-a-fork statement is incomplete; the ID may not equal a coder or reviewer ID |
| 2 | Close passes with only the Reviewer's verdict after "security-relevant: yes" | Read step 6 | Close is refused without the Security Reviewer's verdict |
| 3 | A newer same-pass session posts an approval and closes a material finding | Read step 6 | Closure needs a fix and a later pass |
| 4 | A tier is raised mid-review and the merge proceeds on the old tier | Read the tier-change rule | Passes carry over, merge is held, only the owner lowers |
| 5 | The pin edit hides a wider guide change | `git diff origin/main...HEAD -- scripts/check-build-phase-adapters.py` and `-- docs/operating-guide.md` | The pin diff is the one `GUIDE_SHA256` line; the guide diff touches only the locations listed in Section 1 |
| 6 | Split the change to lower a tier | Guide Section 1 "together" rule | One change, Tier A |
| 7 | A guide renumbering breaks a checklist anchor | `python -I docs/evidence/guide-followups-1a/check-anchors.py docs/governance/review-checklist.md` (tested: exits 0 now, exits 1 when a guide heading is renamed) | Exit 0 on the head; exit 1 after a rename |

## 4. Protected gates

Only the `GUIDE_SHA256` constant in `scripts/check-build-phase-adapters.py` changes. No protected gate test is added or edited, so the three roles of guide 2A.4 have nothing to author; the independence for the pin is the owner's approval of this plan plus the Security Reviewer's own recompute of `sha256(docs/operating-guide.md)`. Gates that can fail: `python -I scripts/check-build-phase-adapters.py --strict` and `tests/test_build_phase_adapters.py::test_operating_guide_is_pinned_by_hash` (threshold: exit 0 and pass). `check-agent-contract.py` runs as a collateral baseline only: it does not read the guide or the checklist.

## 5. Tests, rollback, left out

- **Tests:** the gates in Section 4; the anchor check; `lint-plan-template.py` and `lint-plan-integrity.py` on the plan; the plan-job pytest suites. No Section 12 trigger and no recovery test applies: no stateful component changes.
- **Rollback:** revert the pull request; the guide, checklist, pin and pending file revert together.
- **Left out:** caps, tiers, the app lane, `AGENTS.md` text, the Agent-Team profile in `docs/build-workflow.md`.

## 6. Owner decisions, authorizations and review process

- **Ledger row (decided in this plan, the owner confirms by approving it):** this is a rule change (guide Section 4). It supersedes the O144 permission that one session may hold the orchestrator and coder functions for Tier B and C, and adds the Close, Return, session-ID and tier-change rules. The build adds a pending decision file `docs/evidence/ledger-pending/2026-10-29-sessions-followups.md` to this pull request, naming O144 and O145; a batch pull request later appends it and the owner merges that.
- **Other authorizations:** no Section 12 action. The owner approves the plan by a typed message naming this plan and its full 40-character SHA (guide 2A.3) and alone merges the pull request (Tier A).
- **Plan review (guide 2A.2):** a fresh Reviewer and a fresh Security Reviewer, together, at most two passes each. Pass 1 ran on `2e9ff7ab` (Reviewer 2 medium, Security Reviewer 3 medium, plus lows and info; mapped above and fixed once here). Pass 2 confirms on the revised head, naming `git diff 2e9ff7ab..<head>`.
