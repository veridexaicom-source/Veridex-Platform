# Short plan: guide 2.3 and checklist Section 7 wording follow-ups (revision 1)

**Status:** draft, not approved · **Created:** 2026-10-29 · **Tier:** A (edits the pinned operating guide and its pin, and a Section 7 rule that row O145 makes Tier A) · **Form:** short plan under `docs/operating-guide.md` Section 2A.1

Finding IDs carry the pull request they come from: `772-R2-03` is finding R2-03 of the final build pass of pull request 772.

## 1. What changes and why

Pull request 772 merged with low findings its reviewers left as follow-ups. This plan closes the ones that are wording conflicts between the guide and the checklist. No tier, pass cap, protected-gate role, app lane rule or owner-only merge changes, and no rule is loosened.

| Finding | Target | Edit |
|---|---|---|
| 772-R2-01, 772-S4-02 | Guide 2.3 (the verdict sentence) | The verdict names the reviewer session, the tier, whether the change is security-relevant and the head commit. "Whether a security review ran" leaves that list, because a Reviewer that starts with the Security Reviewer cannot know it; the Close report states it (checklist Section 7 step 6). |
| 772-R2-03 | Checklist Section 7 step 6 | The Close report states the collector "was not a fork of the author or of any session that held another function on the change" (it said the author only). |
| 772-R2-05 | Checklist Section 7 step 1 | A combined Tier B review (plan and code in one pass, guide 2.3) counts as one plan pass and one code pass against the new tier's caps. |
| 772-S4-04 | Checklist Section 7 step 6 | "Posted unchanged" means the reviewer's report text, apart from a preface line and a session ID label that the starting session adds. |
| (header) | Guide header | Version 1.4; binding records add the new row. |

Left out on purpose: the Tier A reviewer-start rule (772-R2-02, 772-S4-01; the owner accepted it by merging 772); `AGENTS.md:34` "builds nothing" (772-R1-07; an `AGENTS.md` edit is a separate contract change); row O146's "(ledger batch)" wording (ledger rows are append-only); 772-R2-04 (the Orchestrator row parenthesis is merged and named in the guide); pinning the checklist and wiring the anchor check into CI (the pin script's logic, its tests and `.github/` are a separate protected-gate change that needs its own plan and the owner).

Guide edits (all of them): Section 2.3 verdict sentence; the header. Checklist edits (all of them): step 1, step 6. Nothing else changes.

## 2. Assets and trust boundaries

The reviewer-independence control (Close report and what a verdict must contain), the guide pin, and the contract text that cites Section 7. A reworded rule must not weaken a pinned rule, and the pin change must not carry other text. The self-attestation limit of row O146 stays: this change makes the Close report stricter, not provable.

## 3. Abuse cases, with the observation that decides each

| # | Attack | Command or observation | Expected |
|---|---|---|---|
| 1 | A Tier B verdict without "security review ran" is read as incomplete by the guide, or the item is dropped from both places and never stated | Read guide 2.3 and checklist Section 7 step 6 together | The guide does not require it in the verdict; step 6 requires the Close report to state it |
| 2 | A session forked from the Reviewer collects and attests "not a fork of the author" | Read step 6 | The statement must cover any session that held another function; the forked collector's honest statement fails it |
| 3 | A combined Tier B pass is raised to Tier A and counted as nothing, restarting the caps | Read step 1 | It counts as one plan pass and one code pass |
| 4 | The pin edit hides a wider guide change | `git diff origin/main...HEAD -- scripts/check-build-phase-adapters.py` and `-- docs/operating-guide.md` | The pin diff is the one `GUIDE_SHA256` line; the guide diff touches only the header and Section 2.3 |
| 5 | A heading or label is broken | `python -I docs/evidence/guide-followups-1a/check-anchors.py docs/governance/review-checklist.md` | Exit 0 on the head. It does not check item-number citations such as "2A.6": the Reviewer lists the `N.N` citations the diff touches and their targets by hand |
| 6 | Split the change to lower a tier | Guide Section 1 "together" rule | One change, Tier A |

## 4. Protected gates

Only the `GUIDE_SHA256` constant in `scripts/check-build-phase-adapters.py` changes. No protected gate test is added or edited, so the roles of guide 2A.4 have nothing to author; the independence for the pin is the owner's approval of this plan plus the Security Reviewer's own recompute of `sha256(docs/operating-guide.md)`. Gates that fail on a stale pin: `python -I scripts/check-build-phase-adapters.py --strict` and `tests/test_build_phase_adapters.py::test_real_repository_passes` (threshold: exit 0 and pass). `check-agent-contract.py` is a collateral baseline only. The anchor script is a read-only author-written helper, not a protected gate.

## 5. Tests, rollback, left out

- **Tests:** the gates in Section 4; the anchor check; `lint-plan-template.py` and `lint-plan-integrity.py` on the plan; `ledger-batch.py --check`; the plan-job pytest suites.
- **Rollback:** before the row is merged, revert the pull request. After it, ledger rows are append-only: revert the text and pin and add a row that names the new row; recompute the pin if another guide edit landed.
- **Build order:** write the pending file, `ledger-batch.py --check` shows exactly that one file, `--apply`, edit the guide header with the new row number, recompute the pin, run `--strict`. On a collision the row number changes and the header and pin follow.

## 6. Owner decisions, authorizations and review process

- **Ledger row:** the Close report fork statement is a stricter rule and the verdict-content change moves a requirement between documents, so the build applies one row inside this pull request (`ledger-batch.py --apply`, no pending file left), naming O146. The owner's merge binds text and row together.
- **Other authorizations:** none beyond the owner's typed plan approval naming this plan and its full 40-character SHA (guide 2A.3) and the owner-only merge (Tier A).
- **Plan review (guide 2A.2):** a fresh Reviewer and a fresh Security Reviewer, together, at most two passes each. The starting session posts a Start note on the pull request before the verdicts, and the Close report follows the new rules once merged.
