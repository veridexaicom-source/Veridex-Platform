# Short plan: guide 1A and checklist Section 7 follow-ups (revision 3)

**Status:** draft, not approved · **Created:** 2026-10-29 · **Revised:** 2026-10-29 after plan review pass 2 (verdicts on pull request 772; the owner allowed this extra revision and a confirm pass in chat) · **Tier:** A (edits the pinned operating guide, the guide pin, and a Section 7 rule that row O145 makes Tier A) · **Form:** short plan under `docs/operating-guide.md` Section 2A.1

Finding IDs carry the pull request they come from: `770-R2-08` is finding R2-08 of pull request 770; `772-S2-01` is finding S2-01 of pass 2 of this pull request.

## 1. What changes and why

Review rounds 1 and 2 of pull request 770, and two plan review passes here, left follow-ups. This plan closes them in one change so the guide and the checklist agree. No tier, pass cap, protected-gate role, app lane rule or owner-only merge changes. Cost to disclose: Tier B and C work now needs a non-coder session to Collect, Return and Close (for a Tier C human pull request review, the merging session does this), where before a coder could hold every function (guide 1A Sessions).

**Guide edits (all of them):** the Sessions bullet; the Orchestrator row (a non-coder also holds Ready and the pass-cap check; "never collects its own change's verdicts" added to Must not); the Review loop bullet (the rule for every tier); the Adding roles bullet (past tense, because row O144 is merged); the header (Version 1.3, the draft note removed, binding records add O144, O145 and the new row). Nothing else in the guide changes.

**Checklist edits** (Section 7 unless a row names another; nothing else in the checklist changes):

| Finding | Target | Edit |
|---|---|---|
| 770-R2-07, 770-S2-04 | 7 intro | One session may hold planner, coder and documenter for Tier B and C; Collect, Return and Close are held by a session that is not the coder, in every tier. |
| 770-S2-02 | 7 steps 1, 5 | Ready and the Repeat cap check also go to a non-coder. A session that held any other function on the change (Reviewer, Security Reviewer, gate-test implementer, documenter, planner) does not collect. |
| 772-S1-03, 772-S2-01, 772-S2-03 | 7 steps 2, 3, 6; Section 4 | **Start note:** whoever starts review sessions posts a pull request comment before the verdicts, naming the coder's session ID and each session started (ID, role, head SHA). **Close report:** names the collector's session ID, states it held no other function on the change and was not a fork of the coder, lists every session in the Start note, and links every verdict posted unchanged on the pull request for that head. A started session with no posted verdict makes the report incomplete (it still counts as a pass, 2B.5). |
| 770-R2-11, 772-S2-02 | 7 step 3; 4 | Reviewer session IDs come from the Start note and the verdict headers, labelled "from the Start note". "Whether a security review ran" is filled at Close from the verdicts that exist. |
| 770-R2-03 | 7 intro | The orchestrator is a role under row O144. |
| 770-R2-04, 770-S2-03, 772-S1-06 | 7 steps 4, 6 | Return waits for a late Security Reviewer; at the two-hour stalled stop it tells the owner, and Return may then give the builder the findings already received, but Close still needs the missing verdict. Close needs a verdict from every role the tier needs, and from the Security Reviewer once the Reviewer says security-relevant yes or leaves it unclear. |
| 770-R2-06 | 4, 7 step 3 | The changed-path list is required in every pass. |
| 770-R2-08, 772-R2-05 | 7 step 6 | A material finding closes only by a fix and a later pass, never by a same-pass session (guide 2B.6). A replacement for a stalled session takes the same pass number and may close findings of earlier passes, not of its own pass. |
| 770-R2-09, 772-S1-04, 772-S2-05, 772-R2-06 | 7 step 1 | A tier change after the first pass returns to step 1 under the new tier. Passes already used count against the new tier's cap for that kind of pass (plan passes against plan passes, code passes against code passes); merge is held until the new tier's steps are met; lowering a tier needs an owner decision row (guide Section 1). |
| 770-R2-10, 770-R2-11, 770-S2-05 | 7; 4 | Carry over the stalled-replacement rule and the Tier C to Tier B escalation; the Specified evidence cites 2A.2 for Tier A; the merge wording is "a fresh session that is not the coder". |

Left out on purpose: 770-R2-02 (settled by row O145), 770-R2-05 (stale description of the merged pull request 770), 770-R2-12 (cosmetic), 772-S2-07 (the checklist is not pinned; row O145 settles its tier by words; noted for the owner), 772-R2-10 (wiring the anchor check into CI touches `.github/`; a follow-up for the owner).

## 2. Assets and trust boundaries

The reviewer-independence control (who starts sessions, who collects verdicts, who may merge), the guide pin, and the contract text that cites Section 7 (`AGENTS.md` Agent Roles). A reworded rule must not weaken a pinned rule, and the pin change must not carry other text.

**Accepted limit, stated plainly:** the Start note, the Close report and the session IDs are self-attestation. One GitHub account posts for everyone (the accepted residual of guide 2B and row O142), and a coder can brief a separate session. The new rules make omission and mismatch visible to the owner at merge (a verdict on the pull request that the Start note or Close report does not list, a Close ID equal to the coder's); they do not prove independence. The owner's merge is the check.

## 3. Abuse cases, with the observation that decides each

| # | Attack | Command or observation | Expected |
|---|---|---|---|
| 1 | A coder briefs a separate session X to collect and attest | Read the new Start note and Close report rules; compare the Start note, the Close report and the verdict comments on the pull request | Incomplete if any ID, statement, session or verdict link is missing; a false but complete attestation is not stopped (Section 2) but is visible to the owner |
| 2 | Close passes with only the Reviewer's verdict after "security-relevant: yes" | Read step 6 | Close is refused without the Security Reviewer's verdict |
| 3 | A same-pass session posts an approval and closes a material finding | Read step 6 | Closure needs a fix and a later pass; a stalled pass-2 replacement may close pass-1 findings |
| 4 | A tier is raised mid-review and the merge proceeds on the old tier | Read the tier-change rule | Passes carry over by kind, merge is held, lowering needs a decision row |
| 5 | The pin edit hides a wider guide change | `git diff origin/main...HEAD -- scripts/check-build-phase-adapters.py` and `-- docs/operating-guide.md` | The pin diff is the one `GUIDE_SHA256` line; the guide diff touches only the locations listed in Section 1 |
| 6 | Split the change to lower a tier | Guide Section 1 "together" rule | One change, Tier A |
| 7 | A guide heading is renamed or a reference label is left undefined | `python -I docs/evidence/guide-followups-1a/check-anchors.py docs/governance/review-checklist.md` (tested: exit 0 now; exit 1 after a guide heading rename and after a deleted reference label) | Exit 0 on the head. It does not check item-number citations such as "2A.6" or duplicate headings: the Reviewer lists every citation of the form `N.N` in the checklist and its target at the head SHA by hand |
| 8 | A started reviewer whose verdict is not posted (selective starting or posting) | Compare the Start note with the verdict comments on the pull request for the head | The Close report is incomplete; the owner sees the gap |

## 4. Protected gates

Only the `GUIDE_SHA256` constant in `scripts/check-build-phase-adapters.py` changes. No protected gate test is added or edited, so the three roles of guide 2A.4 have nothing to author; the independence for the pin is the owner's approval of this plan plus the Security Reviewer's own recompute of `sha256(docs/operating-guide.md)`. The gates that fail on a stale pin: `python -I scripts/check-build-phase-adapters.py --strict` and `tests/test_build_phase_adapters.py::test_real_repository_passes` (threshold: exit 0 and pass; tested: a wrong constant in a scratch copy makes `--strict` exit 1). `test_operating_guide_is_pinned_by_hash` checks the mechanism and cannot fail on a wrong real pin. `check-agent-contract.py` is a collateral baseline only. The anchor script is an author-written read-only helper, not a protected gate, not pinned and not in CI; the reviewers read it in full.

## 5. Tests, rollback, left out

- **Tests:** the gates in Section 4; the anchor check; `lint-plan-template.py` and `lint-plan-integrity.py` on the plan; `ledger-batch.py --check`; the plan-job pytest suites. No Section 12 trigger and no recovery test applies: no stateful component changes.
- **Rollback:** before the row is merged, revert the pull request. After it is merged, ledger rows are append-only: revert the guide, checklist and pin text and add a row that names the new row, as O144 and O145 do.
- **Left out:** caps, tiers, the app lane, `AGENTS.md` text, the Agent-Team profile in `docs/build-workflow.md`.

## 6. Owner decisions, authorizations and review process

- **Ledger row:** a rule change (guide Section 4). It supersedes the O144 permission that one session may hold the orchestrator and coder functions for Tier B and C and adds the Start note, Close report, session-ID and tier-change rules. To avoid a gap between text and binding, the build applies the row inside this pull request with `ledger-batch.py --apply` (no pending file is left behind), so the owner's merge of this pull request binds the text and the row together. It names O144 and O145.
- **Other authorizations:** no Section 12 action. The owner approves the plan by a typed message naming this plan and its full 40-character SHA (guide 2A.3) and alone merges the pull request (Tier A).
- **Plan review (guide 2A.2):** at most two passes per role. Pass 1 ran on `2e9ff7ab` and pass 2 on `d24ced37`; the owner allowed one more revision and a confirm in chat (quoted in the pull request). The confirm is a fresh Reviewer and a fresh Security Reviewer on this revision, naming `git diff d24ced37..<head>`.
