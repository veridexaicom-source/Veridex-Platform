# Tier 2 plan review, pass 6 of 6: AL-1 plan revision 3 (PR #703)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (adversarial). Not the Builder or planner. I did not edit the plan, did not push to `docs/al1-plan-rev3`, added no ledger row, set no maturity state and approved nothing |
| Reviewed | PR #703 (draft), head `4b69ddda5c727d6edaad06f83ee94165509a211a`. `gh pr view 703 --json headRefOid` returned the same SHA at the start (`VERIFIED`) |
| File | `docs/governance/agent-lessons-plan.md`, revision 3 (`DRAFT`) |
| Plan blob | `243da117f35782bdad4033df667089c197b91c06` (`git hash-object`, `VERIFIED`). Revision 2 blob at `origin/main` `9b049c4b`: `0dd5c0c019d9a685812f1dfbc41367bb9a4192cc`. Pass 5 blob at `b3b7e5a6`: `75b5f367d2d3735aa6b80aa0d7da69325035dafc` |
| Base | `origin/main` `66b6687ea2fa93d9e7438201a20627ee207f01fc` (includes ledger row O92). The PR changes one file (`git diff --name-only 9b049c4b 4b69ddda`): the plan |
| Pass type | Full Context Review of the exact head, with the delta from pass 5 (`b3b7e5a6..4b69ddda`, one fix commit, 14 insertions and 11 deletions) read first |
| Pass number | 6 of 6 for AL-1 (ledger row O92: the count carries over; pass 5 counted as pass 5 of 5; pass 6 is the last pass allowed) |
| Reviewer model | `claude-haiku-5-5` (self-reported from my session; not authenticated). The owner chose Haiku because no Opus session could be launched. The Builder of revision 3 is `claude-sonnet-5-5` (row O87), so this reviewer uses a different model |
| Independence | Separate session from the Builder and from the revision 2 and revision 3 passes 1 to 5. I did not take part in those passes. I read the revision 2 review records and the pass 5 record (PR #705, head `dfcd741034c91b934573af9bd784fd0f5402b619`) because the brief requires it; reading them is evidence intake, not review participation. The repository has one GitHub account, so independence is shown by session, model and packet hash, not by identity (standard Section 7) |
| UTC start | 2026-10-21T00:44:28Z (`date -u`, after the head check) |
| UTC end | 2026-10-21T00:49:37Z (`date -u`, sandbox clock) |
| Verdict | **REQUEST CHANGES** (three material findings: M1, M2, M3). Pass 6 is the last pass; under row O92 (4) the packet stops and the open findings go to the owner |

## Verdict summary

The fix commit does what its message says. Sections 5, 8.2, 8.3 and 8.4 are byte-identical to revision 2. Every Exit Gate assertion, method, threshold, evidence and revalidation cell is unchanged except the EG4 loop citation (N1). The Unit Register now uses an allowed status and key (M2 of pass 5), and the seven mechanical checks pass. The Maturity Register is not touched, and the plan claims no maturity state for revision 3.

Three findings are material for approval of revision 3:

- **M1 (High, carried from pass 5, not closed by the fix commit):** the plan does not state the carried review count, the Tier B cap of 6, or the owner's reason in row O92. Its Review Manifest still labels the passes as `Rev 3 review 1` and `Rev 3 review 2`, and row 6 says the cap is an open owner decision. Row O92 has already decided that.
- **M2 (High, new):** the plan says the owner merges every lesson pull request. `AGENTS.md` lets an agent merge its own non-draft pull request when the checks are green, and `agent-lessons/` is not on that rule's owner-merge list. The plan's main control is therefore not in force as written.
- **M3 (Medium, carried from pass 5 as N2, sharpened):** the D2 linter is a `scripts/lint-*` governance validator. `AGENTS.md` Section 14 names such paths as security-controlling, and the standard presumes Tier A for them. The plan keeps D2 at Tier B and EG2 unprotected, with no rebuttal. The D2 gate test was committed by the same author, in the same commit, as the linter, while Section 6 says D2's Test Designer is not the D2 builder.

Row O92 item (5) says N2 is not decided, and M1 is in the plan text, so M1 and M3 need an owner decision or a plan text change. M2 needs an owner decision on the merge rule, because the plan cannot override `AGENTS.md`.

## Commands run

| Command | Result |
| --- | --- |
| `git remote get-url origin` | `https://github.com/veridexaicom-source/Veridex-Platform.git` (allowed form) |
| `git fetch origin` | `origin/main` = `66b6687e` (O92 present) |
| `gh pr view 703 --json headRefOid,isDraft,state` | `4b69ddda…`, draft, open. Matches the brief |
| `git hash-object docs/governance/agent-lessons-plan.md` | `243da117…` (see table above) |
| `git diff --name-only 9b049c4b 4b69ddda` | `docs/governance/agent-lessons-plan.md` only |
| `git diff --name-only 4b69ddda origin/main -- scripts tests agent-lessons AGENTS.md docs/governance docs/evidence/maturity-register.md .github` | no output: the validators, tests and governance files at the head equal `origin/main` |
| `git diff b3b7e5a6 4b69ddda` | fix commit delta, read in full |
| Scratch venv with `pyyaml==6.0.2` and `pytest 9.1.1`, all runs `python -I` (UTF-8 mode for output) | used for the checks below |
| `scripts/lint-plan-template.py --require-canonical docs/governance/agent-lessons-plan.md` | exit 0, "Plan template check passed." |
| `scripts/lint-plan-integrity.py docs/governance/agent-lessons-plan.md` | exit 0, "Plan integrity check passed." |
| `scripts/validate-plan-standard-v5.py` | exit 0, "Standard 5.0.0 activation bundle passed." |
| `scripts/check-agent-contract.py` | exit 0, "Agent contract check passed." |
| `scripts/check-build-phase-adapters.py --strict` | exit 0, "build-phase adapters: PASS" |
| `scripts/lint-agent-lessons.py` | exit 0, "Agent lessons check passed: 0 active, 0 superseded, index 0/150." |
| `pytest -q -p no:cacheprovider tests/test_lint_agent_lessons.py` | exit 0, "7 passed, 74 subtests passed" |
| Mutation in a scratch copy outside the repository: Unit Register status `PLANNED` changed to `BOGUS` | `lint-plan-template.py --require-canonical` passes; `lint-plan-integrity.py` passes. Neither checks the Unit Register (confirms pass 5 and row O90 exception D) |
| Section and cell diff against `9b049c4b` (Sections 5, 8.2, 8.3, 8.4; EG1 to EG6 rows; D1 to D6 rows) | see attack 1 |
| `gh pr view 693 / 702 / 705 / 707 --json …` | #693 merged 2026-10-20T11:32:54Z, merge commit `f23b97ca54c7666f7909e8e78e44c335fe9be164`; #702 open draft; #705 open at `dfcd741034c91b934573af9bd784fd0f5402b619`; #707 merged, merge commit `66b6687ea2fa93d9e7438201a20627ee207f01fc` |
| `gh api repos/veridexaicom-source/Veridex-Platform/branches/main/protection` (standing read) | `required_approving_review_count` 0, `require_code_owner_reviews` false, `strict` false, 9 required status checks |
| `git show --stat 74f5fbe9`; `git log -- scripts/lint-agent-lessons.py tests/test_lint_agent_lessons.py` | D2 commit adds the linter, its tests and the CI step in one commit by one author; a later test commit `1a21f6ba` |

## Attacks and results

| # | Attack | Result |
| --- | --- | --- |
| 1 | No substance changed vs revision 2 | **Held** (`VERIFIED`). Sections 5, 8.2, 8.3 and 8.4: `awk` extracts from `9b049c4b` and `4b69ddda` are identical line for line. EG1 to EG6: a cell-level comparison (script, UTF-8 mode) finds only the EG4 method change "Standard Section 9 loop" to "Standard Section 7 loop" (N1, a citation fix with no threshold change). The new "Protected? / owner" column is added and was not compared against revision 2 (it did not exist there). Section 6: tiers D1 B, D2 B, D3 A, D4 B, D5 C, D6 B match revision 2. The fix commit's delta (`b3b7e5a6..4b69ddda`) touches only the revision 3 preface, Section 2 (two bullets), the Section 6 D3 Tests cell, the Section 7 table (one cell), the Unit Register, Section 11, EG4 (the N1 citation), the Section 15 row, the Section 16 row 5 and row 6 and the Closure readiness line |
| 2 | Standard section citations correct against 5.0.0 | **Held** (`VERIFIED`). Citations: 6.1 cites standard Section 3 (identifiers, aliases), correct; EG4 and 8.7 cite Section 7 (loop, final pass), correct; 8.7 cites Section 10 (Tier A 5/11, Tier B 3/5), correct. No `Section 9 loop`, `13.1` or `Loop Charter` survives in the plan. Remaining 4.0.0 and 2.0.1 mentions are history or quotations of exceptions A, B and C (rows O82 and O83), which O90 says must keep their 4.0.0 numbers |
| 3 | Review Manifest matches records; row 6 consistent with O92 | **Partly held.** Rows 1 to 4 match the retained records on `origin/main`: SHAs `c00f1ba5`, `ced10db4`, `932d64a5`, `857c96a1`; verdicts REQUEST CHANGES, REQUEST CHANGES, REQUEST CHANGES, APPROVE WITH NON-MATERIAL FINDINGS; UTC 15:55Z, 16:03Z, 16:12Z, 16:28:59Z; material counts 5, 2, 1, 0. Row 5 matches the pass 5 record at PR #705: plan blob `75b5f367`, candidate `b3b7e5a6`, 2026-10-20T23:18:12Z, `claude-sonnet-5-5`, 2 material and 7 non-material. **Not held:** row 5 counter `Rev 3 review 1` and row 6 counter `Rev 3 review 2`, and row 6 evidence "whether this is pass 6 of a cap of 5 is the owner's decision (M1)", contradict O92 (1) to (4). Row 6 does not claim approval (held). See M1 |
| 4 | Nothing claims `Specified` or later for revision 3; Maturity Register untouched | **Held** (`VERIFIED`). `git diff --name-only 9b049c4b 4b69ddda` lists the plan only. Section 7 says revision 3 needs its own review record and the Builder sets no state. The Section 6 "Maturity" column holds intended transitions, not claims. The register's AL-1 row rests on revision 2 and row O85 |
| 5 | Independence statements honest for one account; consistent with O90 exception C | **Held, with a gap.** Protected Gate Ownership and the Section 8.7 statement say one account, code-owner review off and independence by session, model and packet hash. Live branch protection matches Sections 2, 11 and 15 (0 approvals, code-owner review off, 9 checks, strict off). Exception C (O90 item 4) covers the independent ownership review of the standard, validators and adapters; the plan's independence text does not claim more than that. **Gap:** EG3 (a Tier A security-controlling gate) names its gate-test implementer as `UNKNOWN` "until D4 names it". Standard Section 8 requires that person to be independent of the Builder. See N-b. The D2 gate-test identity is the M3 problem |
| 6 | Caps and security-pass rule in 8.7 match standard 7 and 10 and do not contradict O92 | **Partly held.** 8.7 states D3 Tier A with 5 builder and 11 review iterations, an independent security review and a final Full Context Review by a fresh reviewer; these match standard Sections 7 and 10. **Not held:** 8.7 does not say which tier and cap govern the plan-level review (O92 says Tier B, cap 6), does not carry the count, does not record the owner's reason for passes 4 and 5 (O92 (3)), and does not say whether the D3 security pass sits inside the plan-level cap (standard Section 7: a required security pass is inside the cap and must be reserved). See M1 |
| 7 | Hidden contradictions and gaps (Sections 2 vs 15, 6 vs 6.1, 13 vs 16, rollback, failure modes, untestable gates, owning layer) | **Mostly held.** Section 2 and Section 15 agree on branch-protection facts (N5 fixed). Section 6 and 6.1 agree on build state. Section 13 and Section 16 agree that all gates are `PENDING`. Rollback (14.2) is consistent with the pins and manifest, and it already covers D3 as merged (the D3 row's "Revert the PR" holds only while AGENTS pins match; see N-c). Gates are testable. Owning layers are right. **New contradiction:** Section 11 and Section 8.1 say the owner merges every lesson pull request; AGENTS.md "Agent Merges During App Build" lets an agent merge it. See M2 |
| 8 | Mechanical checks, and the Unit Register mutation | **Held.** All seven checks pass (table above). The `BOGUS` mutation passes both plan linters, so the linters do not check the Unit Register. This matches row O90 exception D and is not a new defect |
| 9 | Adversarial reading: can D3, D4 or D6 proceed without owner authority, or does the plan understate a Tier A risk? | **Found one.** D3 is merged; its later pushes need the owner's typed message (Section 2, `AGENTS.md` Section 12), and the plan says so. D4 and D6 need no merge or `.github/` push under the plan, and the plan grants none. The reading that matters is for lesson pull requests (D5 and later, AL-P2 and AL-P4): under `AGENTS.md` an agent can merge its own lesson pull request with green checks, and the plan says the owner does. This understates the plan's own main threat (instruction injection into every agent, Section 11). See M2 |

## Findings

### M1 (High, material for approval): the carried count, the cap and the owner's reason are not in the plan

- **Where:** Section 16 Review Manifest, rows 5 and 6 (`Counter` column `Rev 3 review 1` and `Rev 3 review 2`; row 6 evidence "whether this is pass 6 of a cap of 5 is the owner's decision (M1)"); Section 8.7; Closure readiness.
- **Binding text:** row O92 (1) "The review count of AL-1 carries over; revision 3 starts no new count. Pass 5 was revision 3's review 1 and counts as pass 5 of 5." (2) "a higher Tier B review cap of 6" for this packet only. (3) "the same reason for passes 4 and 5". (4) "Pass 6 is the last." Standard Section 7: "The counts follow the packet across sessions and reviewers. A packet correction does not reset it." Standard Section 8 lists review counts among fields a validator must check.
- **Failure scenario (reproducible from the plan text):** a later reader of the Review Manifest sees the packet at `Rev 3 review 2`, a cap "to be decided", and no record of passes 1 to 4 or of the cap of 6. That reader can start a count of their own, treat pass 6 as over a cap of 5, or run a seventh pass that O92 (4) forbids. The plan text therefore misstates the review state that a binding row fixed.
- **Fix at the owning layer (the plan text; the decision already exists in O92 and is not changed here):** in Section 8.7, state that the plan-level review is Tier B with the carried count from revision 2 (passes 1 to 4), pass 5 of revision 3 counted as pass 5 of 6, the cap of 6 approved by O92 for this packet only, the owner reason from O92 (3), pass 6 as the last pass, and whether the D3 security pass sits inside this count or its own Tier A cap. Rewrite the row 5 and row 6 counters as carried counts, and replace the "owner's decision (M1)" sentence with a reference to O92.
- **Label:** the standard text is `VERIFIED` (read from `origin/main` `docs/plan-and-phase-standard.md` 5.0.0). The O92 text is `VERIFIED` (read from `origin/main` `docs/evidence/gate-ledger.md`).

### M2 (High, material for approval): the plan says the owner merges lesson pull requests, but `AGENTS.md` lets an agent merge them

- **Where:** plan Section 11 ("Merge needs the owner"), Section 8.1 ("the repository owner approves every lesson merge"), AL-P4 in Section 4 (owner does lesson review and merge), Invariant 4 ("reviewed pull request"). Governing text: `AGENTS.md` "Agent Merges During App Build" (head `4b69ddda`, lines 116 to 123).
- **Binding text:** `AGENTS.md` allows an agent to merge a pull request to `main` when it is not a draft, the owner asked for it or the agent wrote it, every required check is `success` on the head SHA, and the pull request touches none of `.github/`, `scripts/lint-*`, `scripts/check-*`, the contract manifest, CODEOWNERS or branch protection. A lesson pull request touches `agent-lessons/` and the index, which are not on that list. `AGENTS.md` ranks above the plan (Section 0), so the plan's statement is wrong as written. The plan cannot change the rule itself.
- **Failure scenario:** a builder or planner agent (AL-P2) opens a lesson pull request with a lesson and one index line. The Fast validations job passes, because it does not check whether a lesson is safe to follow. The agent is the author and the pull request is not a draft, so it merges it with `--match-head-commit` under `AGENTS.md`. The lesson reaches `origin/main` with no owner review, and every later session reads it under AL-P1 as a `DOCUMENTED` lesson. A lesson worded to pass the tripwire (Section 8.4 rule 6 is a fixed list) then steers agents, which is the threat Section 11 names first. This breaks Invariant 4 as the plan means it and the owner-approval control in Section 8.1.
- **Owner decision needed (the plan cannot decide it):** either (a) add `agent-lessons/` to the owner-merged list in `AGENTS.md` by a binding ledger row, so lesson pull requests are owner-merged; or (b) accept the residual by a ledger row that names the control that replaces the owner merge. Until one of these holds, the plan should say which rule governs lesson merges and define "reviewed" in Invariant 4.
- **Acknowledgement:** standard Section 7 requires the owner to acknowledge every security finding before PR opening, so this one goes to the owner regardless of the verdict.

### M3 (Medium, material for approval; owner decision): the D2 linter is a governance validator with a Tier B classification and no protected gate row

- **Where:** Section 6 D2 row (Risk "Tier B", Tests "Test Designer (not the D2 builder)"); EG2 row (Protected? "No / Repository owner"); Protected Gate Ownership (no EG2 row); Section 8.7 ("the remaining deliverables are Tier B or C").
- **Binding text:** `AGENTS.md` Section 14 names `scripts/lint-*.py` governance validators as security-controlling paths. Standard Section 10: every such path is Tier A, and a path-based presumption "may be rebutted only by independent evidence that enforcement, trust boundaries, and protected tests are unchanged; the result is Tier B". Standard Section 8: a protected governance gate needs a gate-test implementer independent of the feature Builder, and "the feature Builder MUST NOT author or modify the protected executable gate test". Row O92 item (5): "Finding N2 (whether D2 is Tier A) is not decided here."
- **Reproduction:** `git show --stat 74f5fbe9` shows `scripts/lint-agent-lessons.py` (540 lines) and `tests/test_lint_agent_lessons.py` (257 lines) added in one commit by one author, with the CI step. Git cannot show who designed the tests, so the plan's "Test Designer (not the D2 builder)" is `UNKNOWN`, not evidenced.
- **Failure scenario:** the plan keeps D2 at Tier B and EG2 unprotected. The D2 tests, which are the only check on the linter's seven rules, can then be written and changed by the same builder with no independent gate-test implementer and no Tier A security pass for D2 (EG4 covers only a review of D2 and D3, and its status is `PENDING`). The standard calls a missing required gate a material planning defect.
- **Owner decision needed:** either (a) record an independent rebuttal of the Tier A presumption for D2 (evidence that the tests were written and reviewed by a session other than the linter's builder, with the commit reference), and make the plan say so; or (b) raise D2 to Tier A, add an EG2 row to Protected Gate Ownership with its gate-test implementer and approver, and include D2 in the Tier A security pass. A ledger row is needed for either choice (row O92 item (5) defers it to the owner).

## Non-material findings

| ID | Severity | Finding |
| --- | --- | --- |
| N-a | Low | Section 3.4 says "Section 12 trigger: No", while Section 2 and Section 14.2 rely on `AGENTS.md` Section 12 for a push that changes `.github/`. The two can be read as contradictory. Suggested wording: "No (the `.github/` push rule in Section 2 still applies)". |
| N-b | Low (for approval of revision 3); required before EG3 is claimed | EG3, a Tier A security-controlling gate, names its gate-test implementer as `UNKNOWN` "until D4 names it". Standard Section 8 requires that identity to be independent of the Builder. EG3 is `PENDING`, so this does not block approval of the plan text, but the name must be recorded before EG3 is claimed. |
| N-c | Info | The Section 6 D3 row says "Revert the PR", but D3 is merged and `AGENTS.md` pins now cover it. Section 14.2 already says a later `AGENTS.md` change turns a revert into a forward repair. The table cell is stale but does not contradict 14.2 in effect. |
| N-d | Info | The unit key `1` and the Unit Register link are fixed as the pass 5 M2 asked. The "ASSUMED" disclosure on the key is honest. No duplicate or invalid status remains. |
| N-e | Info | Pass 5 residuals N6 (an external document's line reference) and N7 (the Evidence Manifest hash cell for the D2 test run) are outside this pull request or informational, as pass 5 said. Not re-examined. |

## UNCONFIRMED risks

None raised. M2 is `VERIFIED` by reading `AGENTS.md` at the head. Whether any agent has already merged a lesson pull request is `UNKNOWN`, because no lesson pull request exists (`agent-lessons/INDEX.md` lists 0 lessons).

## What I could not check

- Who designed the D2 tests (M3). Git shows one author and one commit. The Builder's own record is not in the repository.
- Whether the revision 2 reviewers were separate sessions. Their records self-report `claude-opus-5-5`, and I did not verify those identities.
- The D3 wording in `AGENTS.md` beyond the checkers (the two checkers pass, and the plan text is compared with O87, not re-read in full).
- The `agent-lessons/README.md` "Reading lessons" text, which EG3 and D4 cover (not an attack in this brief).
- Live CI runs on `main`. I ran the checkers locally from the same scripts that `origin/main` carries (`scripts/` and `tests/` are identical at the head and `origin/main`), not from CI.
- Any cluster, secret or tenant-data read. None was made (the brief forbids them, and this plan has no cluster target).

## Residual state

No ledger row, maturity state or approval is recorded or implied by this report. Approval of revision 3 needs a later owner-merged ledger row after the owner decides M2 and M3 and resolves M1 in the plan text. The packet has no further review pass under O92 (4). Any byte change to the plan makes this verdict stale (standard Section 7).

**Next step: the owner decides M2 (lesson merge rule) and M3 (D2 tier and gate ownership), acknowledges both as security findings under standard Section 7, and states whether the plan text should be revised for M1 before any new pass.**
