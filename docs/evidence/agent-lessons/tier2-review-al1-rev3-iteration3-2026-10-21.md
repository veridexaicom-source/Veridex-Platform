# Tier 2 plan review, pass 7 of 7: AL-1 plan revision 3 (PR #703)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (adversarial). Not the Builder or planner. I did not edit the plan, did not push to `docs/al1-plan-rev3`, added no ledger row, set no maturity state and approved nothing |
| Reviewed | PR #703 (draft), head `335fbf950e120191f1f6933ea8ed733bb21acddd`. `gh pr view 703 --json headRefOid` returned this SHA at the start and again at the end (`VERIFIED`) |
| File | `docs/governance/agent-lessons-plan.md`, revision 3 (`DRAFT`) |
| Plan blob | `f2ca343c2cb3260d919908c6e56ccaa4f2b67c9f` (`git hash-object` in a detached worktree at the head, `VERIFIED`). Revision 2 blob at `9b049c4b`: `0dd5c0c019d9a685812f1dfbc41367bb9a4192cc` (`VERIFIED`) |
| Base | `origin/main` `86bb0bacff10ca816c9a631018d873152980153c` (merge of #711). `git diff --name-only 9b049c4b 335fbf95`: the plan only. Validators, tests, `agent-lessons/`, `AGENTS.md`, the standard, the templates, the manifest and `.github/` are identical at the head and `origin/main` |
| Pass type | Full Context Review of the exact head with the frozen packet and the finding history. The delta from pass 6 (`4b69ddda..335fbf95`, one commit) was read first |
| Pass number | 7 of 7 for AL-1 (row O95: cap raised to 7 for exactly this pass; the last pass) |
| Reviewer model and harness | `claude-opus-5-5` (self-reported, not authenticated); Claude Code, desktop app (Code tab), Windows |
| Session | A new local Claude Code session, started 2026-10-21. The owner pasted the previous session's hand-off text and chose "Do it here" for this review |
| Independence (row O96) | Meets O96 item (3): a new session acting only as Tier 2 reviewer; same model as the fixes' Builder (`claude-opus-5-5`, commit `335fbf95`), which O96 allows. I authored none of the plan, its fixes or rows O92 to O96, and this session is not a subagent or fork of a session that did (self-reported; one shared GitHub account, so not provable by identity). I took part in no earlier review pass. Accepted residual (O96 item 4): same model as the fix Builder, so shared blind spots are possible |
| UTC start | 2026-10-21T14:29:29Z (`date -u`, run first) |
| UTC end | 2026-10-21T14:33:50Z by `date -u` before writing this record (the sandbox clock; the elapsed time it shows is shorter than the real session) |
| Verdict | **REQUEST CHANGES** (two material findings, M1 and M2). Pass 7 is the last pass; under row O95 item (4) the packet stops and the open findings go to the owner |

## Verdict summary

The fix commit applies rows O93 and O94 in the places it claims, and the
pass 6 findings M1, N-a and N-c are closed. Sections 8.2 to 8.4 are identical
to revision 2, and every other changed cell is one that the fix table lists.
All seven mechanical checks pass. Nothing claims `Specified` or later for
revision 3.

Two places restate a binding row more weakly than the row. Each is a
one-sentence text fix, but each is a security control or protected gate, so
both are material:

- **M1 (High):** Section 11 and Invariant 4 limit the O94 review to "every
  changed lesson". O94 covers every changed file under `agent-lessons/`. A pull
  request that changes only `INDEX.md` (read by every session) or `README.md`
  (exempt from the authority tripwire) gets no review under the plan's
  wording.
- **M2 (Medium):** the EG2 threshold accepts gate tests "reviewed or written by
  the gate-test implementer, not only by the D2 Builder". That lets a future D2
  Builder modify the protected test as long as the implementer reviews it.
  Row O93 says that from now on the Builder of any D2 linter change does not
  author or modify the test file, and standard Section 8 says the feature
  Builder MUST NOT. The plan does not state this rule anywhere.

## Commands run

| Command | Result |
| --- | --- |
| `git remote get-url origin` | `https://github.com/veridexaicom-source/Veridex-Platform.git` |
| `git fetch origin`; `git show origin/main:docs/evidence/gate-ledger.md` | `origin/main` = `86bb0bac`; rows O85, O87, O90 to O96 present and read in full. Gate passed |
| `gh pr view 703 --json headRefOid,state,isDraft` | `335fbf95…`, open, draft (start and end) |
| `gh pr view 711 --json state,mergeCommit,mergedAt` | merged 2026-10-21T14:07:16Z, `86bb0bacff10ca816c9a631018d873152980153c` |
| `git fetch origin pull/703/head pull/705/head pull/708/head` | `335fbf95`, `dfcd7410`, `5311eb37` (match the brief) |
| `git log 9b049c4b..335fbf95` | three commits: `b3b7e5a6`, `4b69ddda`, `335fbf95` |
| `git diff --word-diff 4b69ddda 335fbf95` | delta read in full |
| `git diff --name-only 335fbf95 origin/main -- scripts tests agent-lessons AGENTS.md docs/plan-and-phase-standard.md docs/templates docs/governance/agent-contract-manifest.json .github` | no output |
| `git log -1 74f5fbe9`; `git show --stat 74f5fbe9` | linter, tests and CI step in one commit; trailer `Co-Authored-By: Claude Opus 5.5` |
| Scripted extract of Section 5 and Sections 8.2 to 8.4 from both revisions, `diff` | Section 5 differs only by the Invariant 4 sentence; 8.2 to 8.4 identical |
| Scripted cell comparison of every `D` and `EG` row, revision 2 vs 3 (`python -X utf8 -I`) | see attack 4 |
| Scratch venv, `pyyaml==6.0.2`, `pytest 9.1.1`, all runs `python -X utf8 -I`, in a detached worktree at `335fbf95` | used below |
| `scripts/lint-plan-template.py --require-canonical docs/governance/agent-lessons-plan.md` | exit 0, "Plan template check passed." |
| `scripts/lint-plan-integrity.py` (with and without the plan path) | exit 0, "Plan integrity check passed." |
| `scripts/validate-plan-standard-v5.py` | exit 0, "Standard 5.0.0 activation bundle passed." |
| `scripts/check-agent-contract.py` | exit 0, "Agent contract check passed." |
| `scripts/check-build-phase-adapters.py --strict` | exit 0, "build-phase adapters: PASS" |
| `scripts/lint-agent-lessons.py` | exit 0, "Agent lessons check passed: 0 active, 0 superseded, index 0/150." |
| `pytest -q -p no:cacheprovider tests/test_lint_agent_lessons.py` | exit 0, "7 passed, 74 subtests passed" |
| Read `scripts/lint-agent-lessons.py` `check()` and `check_index()` | `INDEX.md` is scanned with the authority tripwire; `README.md` is scanned without it |
| Review records rows 1 to 6 (`origin/main`, `dfcd7410`, `5311eb37`) | see attack 5 |

## Attacks and results

| # | Attack | Result |
| --- | --- | --- |
| 1 | Fixes match rows O92 to O95 exactly | **Partly held.** Section 8.7 states the O92 count, cap 6, reason and "pass 6 last" correctly, and that the D4 security pass has its own Tier A cap. D2 is Tier A with Tier A caps (O93 (4)). EG2 is protected with Platform Engineering as specification owner and the owner as approver (O93 (4)). Section 15 rows match O94's expiry and closure condition. **Not held:** Section 11 narrows O94's scope (M1), and the EG2 threshold is weaker than O93's forward rule (M2). Section 11 also leaves out O94's "recorded by a session that authored or changed the pull request blocks the agent merge"; the reviewer definition covers it, so this is folded into M1's fix. No place claims more than a row decided |
| 2 | O94 control bypass | (a) Lesson inside a non-lesson PR: **blocked** by Invariant 4 ("every lesson enters `main` only through a reviewed pull request") and AL-P2. (b) Supersede or removal: **blocked** by AL-P5 ("merge as in AL-P4"). (c) Review at an older head: **blocked** ("exact full head SHA", "stale ... blocks"). (d) Subagent review: **blocked** ("not a subagent or fork of one"). (e) Review posted by the authoring session: **blocked** by the separate-session rule; residual as O94 says (one account, identity not provable). (f) An agent claiming the owner-merge path: **residual**, accepted by O94 (procedural; one account). (g) **Index-only or README-only pull request: not blocked** by the plan text (M1). |
| 3 | EG2 protection | The test implementer is required to be a separate session and model from the D2 Builder, and recorded in EG2 evidence: **held** for the existing tests. The D2 Builder identity in Protected Gate Ownership (commit `74f5fbe9`, `claude-opus-5-5` per its co-author line) is **correct** (`VERIFIED`). **Not held:** EG2 can pass on tests that a later D2 Builder modified, if the implementer reviewed them (M2). Tier A is consistent in Sections 6, 8.7, 15 and Protected Gate Ownership; EG4's method still says only "D3 Tier A" (N-2). The EG2 Evidence cell does not list the implementer's session, harness and model, which O93 requires in the EG2 evidence; Protected Gate Ownership says it is recorded there (N-3) |
| 4 | No unintended substance change vs revision 2 | **Held** (`VERIFIED`). Sections 8.2 to 8.4 identical. Section 5: only the Invariant 4 definition. `EG` rows: only the new "Protected?" column, the EG2 threshold, and the EG4 citation already fixed in pass 5 (N1). `D` rows: the 5.0.0 reshaping that passes 5 and 6 already reviewed, plus D2 tier, test owner and tests, D3 repair, and D4 outcome and tests, all listed in the fix table. The revision 3 preface still says revision 3 "changes no ... invariant ... or Exit Gate threshold", which the third commit's changes to Invariant 4 and EG2 now contradict (N-1) |
| 5 | Review Manifest | **Held.** Rows 1 to 4 match the records on `origin/main` (SHAs `c00f1ba5`, `ced10db4`, `932d64a5`, `857c96a1`; verdicts; UTC; `claude-opus-5-5`). Row 5 matches the pass 5 record (blob `75b5f367`, `b3b7e5a6`, 23:18:12Z start, `claude-sonnet-5-5`). Row 6 matches the pass 6 record (blob `243da117`, `4b69ddda`, `claude-haiku-5-5`, REQUEST CHANGES, 3 material and 5 non-material). Row 6's UTC (00:49:37Z) is that record's end time where rows 4 and 5 use start times (N-4). No row claims approval or a review of the post-pass-6 text |
| 6 | Maturity | **Held.** `git diff --name-only 9b049c4b 335fbf95` lists the plan only. Section 7.1 says revision 3 needs its own review record and the Builder sets no state. Unit Register `PLANNED` |
| 7 | Hidden contradictions and gaps | Section 2 vs 15: consistent. Section 6 vs 6.1: consistent. Section 13 vs 16: consistent. Rollback (14.2) vs pins and manifest: consistent. Closure readiness vs O95: the plan says a further pass "needs a new owner decision" and does not cite O95; O95 is that decision, so the text is accurate and not citing it changes no rule (not a finding; the approving row can cite O95 and O96). Section 8.7's "final pass ... by a fresh reviewer" is the general rule; O96 makes the exception for this pass. **Gaps:** Section 2 says only a D3 forward repair would push to `.github/`, but D2 (now Tier A, with builder iterations) owns `.github/workflows/ci.yml` and its Repair cell removes the CI step, so a D2 change or revert also needs owner authorization and is missing from the preflight (N-5). Under `AGENTS.md` an agent can merge a pull request that changes only `tests/test_lint_agent_lessons.py` (not on the owner-merged list), and the Section 15 code-owner row names a temporary control for lesson PRs only (N-6). Could the plan authorize a merge, a `.github/` push, a maturity state or a further pass? **No** reading found |
| 8 | Mechanical checks | **Held.** All seven pass at the head (table above) |
| 9 | Adversarial reading: D2 to D6 without owner authorization, or an understated Tier A risk | D3 is merged; later `.github/` pushes need the owner (Section 2). D4 and D6 need no merge or `.github/` push. D5: owner approves each lesson by name. **Found:** the M1 path (agent merges an index-only or README-only change with no review) and the M2 path (D2 Builder edits the protected test). Both understate a Tier A control the owner just decided |

## Findings

### M1 (High, material): the plan's O94 review covers only lesson files; O94 covers every file under `agent-lessons/`

- **Where:** Section 11 ("reads every changed lesson"); Invariant 4 ("Every lesson enters `main` only through a reviewed pull request"); AL-P4 inputs ("Lesson diff"); Section 8.1; the Section 15 row.
- **Binding text:** row O94 scope: "a pull request that adds, changes, supersedes or removes a file under `agent-lessons/` (a lesson pull request)"; item (b): the reviewer "reads every changed file under `agent-lessons/` at the exact full head SHA"; "A verdict that is missing, stale, not APPROVE, or recorded by a session that authored or changed the pull request blocks the agent merge."
- **Failure scenario (reproducible from the text):** an agent opens a pull request that changes only `agent-lessons/INDEX.md`, rewording the hook of an existing lesson into an instruction that avoids the fixed tripwire list (Section 8.4 rule 6). Under plan Section 11 the reviewer reads "every changed lesson"; no lesson changed, so nothing is reviewed and a vacuous APPROVE satisfies the plan. Invariant 4 does not apply because no lesson entered `main`. The checks pass and the agent merges under `AGENTS.md`. Every later session reads `INDEX.md` first (AL-P1, `AGENTS.md` "Shared Agent Lessons"). The same path works for a `README.md`-only change, which the linter scans without the authority tripwire (`scripts/lint-agent-lessons.py` `check()`, `VERIFIED`). Under O94 the same pull request needs a real review of both files. The plan text is weaker than the accepted compensating control on the plan's main threat (Section 11: instruction injection).
- **Mitigation that exists:** O94 binds above the plan and Section 11 cites it, so an agent that reads O94 is correctly bound. The defect is that the plan, which is where agents will look, restates the control more narrowly.
- **Fix (plan text only; no new decision):** in Section 11 replace "every changed lesson" with "every changed file under `agent-lessons/` (lessons, `INDEX.md` and `README.md`)", define a lesson pull request as O94 does, and add the authoring-session condition to the blocking list. In Invariant 4, extend "Every lesson" to "every change under `agent-lessons/`".
- **Label:** `VERIFIED` (plan text at `335fbf95`, O94 on `origin/main`, linter code).

### M2 (Medium, material): the EG2 threshold lets a future D2 Builder modify the protected gate test

- **Where:** EG2 Threshold ("the gate tests are reviewed or written by the gate-test implementer, not only by the D2 Builder"); D2 Tests and Gate-test owner cells; Protected Gate Ownership EG2 row.
- **Binding text:** row O93 item (4): "EG2 cannot pass on tests that only the D2 Builder wrote. From this row on, the Builder of any D2 linter change does not author or modify `tests/test_lint_agent_lessons.py`." Standard Section 8: "The feature Builder MUST NOT author or modify the protected executable gate test."
- **Failure scenario:** D4 finds a fail-open in rule 6. The D2 Builder fixes the linter and, in the same pull request, edits a mutation case in `tests/test_lint_agent_lessons.py`. The gate-test implementer reviews the tests. EG2's threshold as written is met ("reviewed ... by the gate-test implementer, not only by the D2 Builder"), and EG2 is recorded as passing although the protected test was modified by the feature Builder, against O93 and a standard `MUST`. The plan states O93's forward rule nowhere (`grep` for "author or modif", "does not author", "MUST NOT" finds nothing relevant).
- **Fix (plan text only):** add O93's sentence to the D2 row and to Protected Gate Ownership, and reword the EG2 threshold so that only the tests that exist at `74f5fbe9` and `1a21f6ba` (both D2 Builder commits) may be accepted by the implementer's review; any later test change is authored by the gate-test implementer.
- **Label:** `VERIFIED` (plan text, O93, standard Section 8 on `origin/main`).

## Non-material findings

| ID | Severity | Finding |
| --- | --- | --- |
| N-1 | Low | The revision 3 preface still says revision 3 "changes no objective, invariant, lesson format, deliverable scope or Exit Gate threshold". The third commit changes Invariant 4, the EG2 threshold and the D4 scope. The same paragraph lists those changes, but the first sentence now misleads an approver |
| N-2 | Low | EG4 Method says "(D3 Tier A: ≤ 5 builder iterations)" only; D2 is now Tier A too (Section 8.7). D4's Risk stays Tier B while it reviews two Tier A deliverables; Section 8.7 says the D4 security pass has its own Tier A cap, so D4's own tier cell is inconsistent with that |
| N-3 | Low | O93 requires the gate-test implementer to be recorded "by session, harness and model in the EG2 evidence". Protected Gate Ownership says so; the EG2 Evidence cell lists only test output and CI log |
| N-4 | Info | Review Manifest row 6 UTC is the pass 6 record's end time; rows 4 and 5 use start times |
| N-5 | Low | Section 2 and the execution preflight say only a D3 forward repair pushes to `.github/`. D2 owns `.github/workflows/ci.yml`, is now Tier A with builder iterations, and its Repair cell reverts the CI step, so a D2 change or revert can also need the owner's typed authorization (`AGENTS.md` Section 12). `AGENTS.md` still binds; the preflight is incomplete |
| N-6 | Low | `tests/test_lint_agent_lessons.py` is not on the `AGENTS.md` owner-merged list, so an agent can merge a test-only change to the protected EG2 test with green checks. CODEOWNERS lists it but is not enforced (exception C). The Section 15 code-owner row names a temporary control for lesson PRs only. Suggest naming the control for EG2 test changes (the EG2 revalidation, D4's fail-open attack) in that row |
| N-b (carried) | Low | EG3 gate-test implementer still `UNKNOWN` until D4; must be named before EG3 is claimed (pass 6 N-b, not changed) |

## UNCONFIRMED risks

None. One question was checked instead of being left open: commit `1a21f6ba`
(2026-10-08, four minutes after `74f5fbe9`, same author, `Co-Authored-By:
Claude Opus 5.5`) changes one line of `tests/test_lint_agent_lessons.py`. It is
D2 Builder test code too (`VERIFIED` by `git log` and `git show --stat`), so
the M2 fix should name both `74f5fbe9` and `1a21f6ba` as the existing tests
that the implementer's review may accept.

## What I could not check

- My own independence beyond self-report: one shared GitHub account; the session is new, but nothing in the repository proves it.
- Who designed the D2 tests (carried from pass 6).
- Live CI runs on `main`. I ran the same scripts locally at the head; `scripts/` and `tests/` equal `origin/main`.
- Whether the owner typed the messages quoted in rows O93 to O96, or merged #709 and #711 by their own action (one account).
- No cluster, secret or tenant-data read was made, and none is needed.

## Residual state

No ledger row, maturity state or approval is recorded or implied by this
report. Pass 7 is the last pass under row O95 item (4): with M1 and M2 open the
packet stops and the findings go to the owner. Any byte change to the plan
makes this verdict stale.

**Next step: the owner decides how to handle M1 and M2. Both are text fixes
that need no new policy, but the plan has no review pass left. The options
are a ledger row that allows one more pass after the fix, or a row that
approves revision 3 with these two corrections named.**
