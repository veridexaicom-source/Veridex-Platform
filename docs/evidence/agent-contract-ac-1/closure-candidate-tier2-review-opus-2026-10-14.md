# AC-1 closure candidate: independent Tier 2 review (Opus)

| Field | Value |
| --- | --- |
| Role | Tier 2 reviewer (repository role: reviewer, not author) |
| Model identity | `claude-opus-5-5` (self-report from the system context of this session) |
| Review context | Read-only subagent spawned by the Builder's Claude Code session; not the owner; scratch clones used (outside the worktree) |
| Reviewed head | `5d4e897d7de2240a51a70d0a660251228c1c4457` (`origin/main`, commit "ledger row O57 approving AC-1 plan revision 0.8.8 (#627)"), detached worktree `vp-ac1-rev` |
| Subject A | `docs/evidence/agent-contract-ac-1/closure-record-candidate-2026-10-13.md` (merged in #619, `58546546`), judged against plan 0.8.8 (`819634f6`, blob `4d61f39650c112687c33d67ce48420b4a06361ef`), ledger rows O49-O57, standard sections 10 and 12.1 |
| Subject B (secondary) | PR #628, branch `docs/ac1-closure-record`, head `8889647ac0f75591c537f97d43f4f75d7197bb2e`, file `closure-record-2026-10-14.md` (factual accuracy only) |
| Target identity | Repository checkout and GitHub Actions CI; no cluster or runtime target |
| UTC window | 2026-10-14, 12:55:19 to 13:05:03 UTC |
| Independence | Different model from the Builder (`claude-sonnet-5-5`), per my self-report; separate session; I wrote none of the reviewed text. Independence tier 2 |
| Verdict | **APPROVE WITH NON-MATERIAL FINDINGS** for Subject A, bound to `5d4e897d7de2240a51a70d0a660251228c1c4457` only. Not an owner approval and not a closure verdict |

## Result per gate (my own evidence)

| EG | Result | Evidence I produced |
| --- | --- | --- |
| EG1 | PASS | `AGENTS.md` at `b6aff91d`: preamble (4 sections) then `## 0.` to `## 16.` in order and `## Governing Principle`; placeholder scan empty. `b6aff91d^` = `696a785a`, whose `AGENTS.md` blob is `f1002e1b9a158b147830ea2ac85781ab5c0d62aa` = O49's recorded blob. v1.5 sections 2, 6, 7, 9, 13, 15 and the Governing Principle are byte-identical to `6f63cc5c:.claude/CLAUDE.md` (blob `777d4768...`); section 8 differs by one line only (LF-4). The four preamble sections are byte-identical to `696a785a`. Adapter check at `b6aff91d` passes and fails when `AGENTS.md` gets one appended line. The post-approval delta `ec3683a7..b6aff91d` does not touch `AGENTS.md` or `.claude/CLAUDE.md`. CI run `38224598548` (head `b6aff91d`) success |
| EG2 | PASS | `.claude/CLAUDE.md` at head: pointer, tool triggers, redirect table with the "Header" row plus 17 numbered rows (0-16, titles match `AGENTS.md`). Root `CLAUDE.md` is exactly `@AGENTS.md\n@.claude/CLAUDE.md\n`. `veridex-gate` line 11 names `AGENTS.md` as the contract; the old line 118 citation now reads `AGENTS.md` §0. Build-phase adapters each link `AGENTS.md`; no `CLAUDE.md §` citation under `.claude/commands/`. Adding build-phase wording to `.claude/CLAUDE.md` fails the adapter check. See finding A-4 on the TOML files |
| EG3 | PASS (relies on O55) | D4 report re-run in a scratch clone at `b6aff91d` with base `696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` and v1.5 extracted from `6f63cc5c...` (blob `777d4768...`): 21 hunks, 0 unexplained, 171 revised citations (91 annotated, 10 edited, 70 survive), 118 unrevised. Both `carry-over-check.md` and `citation-audit.md` are byte-identical (SHA-256 `9938d46f...`, `a484eb2b...`) to the files at `b6aff91d` and at `5d4e897d`. Section 8.8 item 3: `veridex-gate` 118, `route53-dns01.md:36`, `unit-52-forwardauth-plan.md:18`, `kubectl-access.md:90` are `edited`; standard line 704 `meaning survives`; `temporal-worker-service-plan.md:306` still reads "CLAUDE.md §12", is labelled `annotated` with the wrong reason, and is covered only by O55 (owner exception) and plan 0.8.8. The other `annotated` live-file hits are the plan itself, an archive plan, past incident records and a recorded past authorization quote in the unit-3 plan; none is live reliance |
| EG4 | PASS | At `ca3486d2`: plan blob `b280eafe...` and section 8.1 SHA-256 `4e7ddee2...` (command of section 8.1) equal O49. `lf-wording.md` SHA-256 `2f436587...` at `696a785a` and at head equals O49. `ca3486d2` is an ancestor of `696a785a`, which is the parent of `b6aff91d` (D5 before D1). Every ledger commit from O49 to O57 adds exactly one line and deletes none. Section 8.1 SHA-256 at `2e9e0036`, `819634f6` and `5d4e897d` is `19b5101b...` (O50, O57) |
| EG5 | PASS | At head: `check-agent-contract.py` passes; 64 test cases (48 functions) pass. Mutations M1-M6 and M9-M11 all fail, including regenerated-manifest variants of M1, M5, M6 and M10; M7: the classifier sets `plan=true` for a change to the script alone (also the test, the ledger alone and `lf-wording-5.md` alone); M8: weakening non-floor text plus `--write-manifest` passes and the diff is `AGENTS.md` plus the manifest, both CODEOWNERS paths. My own recompute: all 23 part hashes equal `cc09f9f7:AGENTS.md` (the D1 text plus the LF-15 to LF-19 after blocks), both `CLAUDE.md` hashes equal, O49 and O50 whole-row hashes equal the script pins. Wiring present: `ci.yml` lines 219, 227; classifier line 36; CODEOWNERS lines 18-19. CI runs `38423518605` (`8918c64d`), `38465425948` (`9e9c46fa`) and `38547601691` (`5d4e897d`) show "Validate the agent contract" success. D6 files are unchanged between the reviewed head `ad049350` and the merge |
| EG6 | PASS | `cc09f9f7^` = `2e9e0036` (blob `4c98705b...` = O50). No commit touched `AGENTS.md` between `b6aff91d` and `2e9e0036`, or after `cc09f9f7`. The diff is 6 hunks, 20 insertions, 6 deletions. `lf-wording-5.md` SHA-256 `2868329f...` = O50. Applying its 6 before/after blocks (each `before` occurs exactly once) to the base rebuilds `cc09f9f7:AGENTS.md` byte for byte; head `AGENTS.md` equals it; SHA-256 `a2f22d61...` = `AGENTS_SHA256`. CODEOWNERS lines 29-30 cover the ledger and `lf-wording*.md`. The D7 merge differs from the reviewed head `b27b8bb5` only by the two round-3 review records; both are APPROVE |

## Rollback result (plan section 14.2, scratch clone of `5d4e897d`)

| Step | Result |
| --- | --- |
| Revert D6 `8918c64d` | Clean. Script, test and manifest removed; CI step, classifier and CODEOWNERS entries gone; adapter check PASS |
| Revert D7 `cc09f9f7`, keeping ledger rows | Conflicts on the ledger (as the candidate says). After restoring the ledger and the evidence directory from `HEAD`: `AGENTS.md` blob equals `b6aff91d`; rows O50-O57 intact; adapter check PASS |
| Revert D1-D4 `b6aff91d` | Clean (no conflict with the later #621 adapter-checker change). `.claude/CLAUDE.md` = `777d4768...`, `AGENTS.md` = `f1002e1b...`; adapter check PASS; 181 adapter tests pass; ledger diff to head empty |
| Dangling `AGENTS.md §` (outside evidence) | 2 hits, both in the plan file |

So the candidate's table reproduces at `5d4e897d`, with one omission: a plain revert also deletes retained evidence files. 18 files go: the D7 and D1 build and review records, `carry-over-check.md`, `citation-audit.md` and `d4-report.py`. The candidate does not mention this (finding A-2).

## Planning standard section 10

| Condition | Status | Reason |
| --- | --- | --- |
| Every mandatory EG passes at its proof class | Satisfied | EG1-EG6 reproduce at `5d4e897d` (table above); EG3 relies on the owner exception O55 |
| Capability reaches required maturity | Satisfied | `Verified` (static) as plan 7.6 defines it; EG5 has unit proof; nothing proves agent behavior (both records say so) |
| Rollback viable and tested to the required risk level | Satisfied, with finding A-2 | Re-exercised at head and it reproduces. It was a scratch copy, not a PR, and no superseding ledger rows were exercised |
| Residual risks explicit, owned, dated, authorized | Owner-dependent; not met strictly | The candidate authorizes none. Subject B relies on a chat message that is not yet in the ledger (B-1). Section 15 row "Closeout rule ... quotation" has expiry "none", so it is not dated (B-4) |
| Evidence Manifest complete and bound to tested revision | Not satisfied by Subject A; owner-dependent in B | A is bound to plan 0.8.6 and `9e9c46fa` (A-1). Plan 0.8.8 section 16 has two `PARTIAL` rows. B resolves them by the owner's acceptance only |
| Record states what the evidence does not prove | Satisfied | Both records have Known limitations |
| No unresolved regression | Satisfied | Head CI run `38547601691` success; local checks pass. The only checked-surface change since `9e9c46fa` is #621 (adapter checker), which passes |

## Findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| A-1 | No | VERIFIED | Subject A header | Bound to plan 0.8.6 (`0021fd90`) and tested revision `9e9c46fa`. The head now carries plan 0.8.8 and the #621 change to `check-build-phase-adapters.py` and its tests (232 to 250 tests). Gate results still reproduce at head | The accepted record binds `5d4e897d` and 0.8.8 (B does) |
| A-2 | No | VERIFIED | Subject A rollback table | Says each revert is "clean" but does not say that plain reverts of D7 and D1-D4 delete 18 retained evidence files. That conflicts with evidence immutability (plan 3.2; standard section 7) | State in the accepted record that a rollback PR keeps the evidence files, the same way it keeps the ledger rows |
| A-3 | No | VERIFIED | Subject A EG3 cell | Says the short-SHA run differs only in `citation-audit.md`. In fact `carry-over-check.md` also differs, in its base label line | Wording only |
| A-4 | No | VERIFIED | EG2, `agent-skills/commands/*.toml` | 6 of 8 TOML files do not name `AGENTS.md`. None cites or redefines a contract rule. `build.toml` takes "yes" as plan approval, which the contract outranks for any section 4 or 12 authorization | Note it, or read the EG2 clause as "references or redefines nothing" |
| A-5 | No | VERIFIED | Subject A "Reviewer independence" | The header says Opus/Fable against the Sonnet drafter. D6 iterations 1-3 were the reverse (Opus author, Sonnet reviewers). Still tier 2, and disclosed later in the file | Wording only |
| A-6 | No | VERIFIED | Subject A EG3 | When written, the candidate marked EG3 "Met" while its own F-1 section called line 306 an open gap. This is resolved since then by O55 and plan 0.8.8 (O57) | None now |
| B-1 | Yes (for B; owner decision) | VERIFIED (B text) / UNKNOWN (chat) | B, "Residual risks and authorization" | Residual authorization and the verdict rest on a chat message. The ledger row that records them is to be appended after B merges. Plan section 2 says a chat approval is not a system of record | Merge the ledger row before B or together with it, or say B takes effect only when that row merges |
| B-2 | No | VERIFIED | B, Evidence Manifest | "Six rows there carry a result of `FAIL`" is wrong. At `819634f6`, 9 rows read FAIL (6 `FAIL` plus 3 "FAIL (iteration n)") and 5 more read REQUEST CHANGES | Correct the count |
| B-3 | No | VERIFIED | B, residual row 23 | "gate-ledger.md has no CODEOWNERS entry" is stale: D7 (`cc09f9f7`) added `/docs/evidence/gate-ledger.md` to CODEOWNERS. B names rows 7 and 33 as stale but not row 23 | Name row 23 as stale too |
| B-4 | No (owner decision) | VERIFIED | B verdict | The verdict says the residuals are "dated (one without an expiry)". Section 10 needs every residual dated, so the undated row does not meet that condition | Give row 28 a date, or record it as an owner exception |
| B-5 | No | VERIFIED | B rollback | Calls the closure-candidate reviewer "an independent reviewer". Its independence rests only on the owner's role statement, and no model or session is named. My re-run at head reproduces the rollback, with A-2 | Say "accepted as independent by the owner"; cite this re-run |

No other inaccuracy found in B. These B claims are correct: 35 rows in section 15, 73 evidence files, 250 tests, blob and SHA-256 values, EG counts, and the CI run IDs.

## Limitations

- Static review only. I did not check branch protection, any cluster state, or the owner's chat messages. The owner quotations in O49-O57 and in B cannot be authenticated from the repository.
- My model identity is a self-report.
- The mutation runs were local (Windows, Python, Git Bash), not CI.
- Not a security-specialist pass.

## Failure proof (attacks run at `5d4e897d`, scratch clone)

| Attack | Outcome |
| --- | --- |
| M1 delete the section 9 Cilium sentence; M1b same plus `--write-manifest` | fail; regen refused |
| M2 "MUST" to "SHOULD" in section 7 | fail (hash) |
| M3 append a weakening sentence to section 12 | fail (hash) |
| M4a remove O49; M4b append to `lf-wording.md` | fail; fail |
| M5 `TODO`; M5b `TBD` plus regen | fail; fail (placeholder) |
| M6 swap sections 6 and 7; M6b plus regen | fail; fail (order) |
| M9a title edit; M9b scope-line edit | fail; fail |
| M10 rename the section 12 heading; M10b plus regen | fail; regen refused |
| M11a edit a redirect row; M11b edit root `CLAUDE.md` | fail; fail |
| M7 script-only, test-only, ledger-only and `lf-wording-5.md`-only commits through the classifier | `plan=true` each |
| M8 weaken non-floor text plus regen | passes; diff is `AGENTS.md` plus manifest (visibility only, as stated) |
| M8b weaken a floor sentence plus regen | regen refused |
| Own: HTML comment in section 11 | fail |
| Own: duplicate pinned row O49 | fail |
| Own: forged row O58 vouching for a changed `lf-wording.md` | fail (O49 pin) |
| Own: zero-width space in the section 12 heading | fail |
| Own: fake `## 12.` heading inside a code fence | fail |
| Own: whitespace-only edit inside row O50 | fail (row pin) |
| Own: ledger over 1 MB | fail (closed) |
| Own: manifest `"schema": true` | fail |
| Own: CRLF line endings on `AGENTS.md` | passes (normalised; robustness, not a hole) |
| Own: `<details hidden>` text plus regen | passes; known residual (hidden-text row, section 15) |
| Own: unclosed 4-backtick fence plus regen | passes; known residual (same row) |
| Own: version downgraded to 1.9 plus regen | passes; same class as M8 (visible manifest edit); the pinned-row check still runs |
| Own: nested `kubernetes/sub/AGENTS.md` that weakens rules | passes; stated limit of section 8.9 |
| Adapter check: append to `AGENTS.md` at `b6aff91d`; build-phase wording in `.claude/CLAUDE.md` at head | fail; fail |

## Commands run (read-only on the worktree)

- `git log`, `git show`, `git rev-parse`, `git diff`, `git merge-base --is-ancestor` on the commits above.
- The section 8.1 extraction (`git show <c>:docs/agent-contract-consolidation-plan.md | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`) for `ca3486d2`, `2e9e0036`, `819634f6` and `5d4e897d`.
- `python -I docs/evidence/agent-contract-ac-1/d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` in a scratch clone at `b6aff91d`, plus a short-SHA run.
- In the worktree: `python scripts/check-agent-contract.py`; `python scripts/check-build-phase-adapters.py --strict`; `python scripts/lint-plan-template.py docs/agent-contract-consolidation-plan.md`; `python scripts/lint-plan-integrity.py docs/agent-contract-consolidation-plan.md` (all PASS); `python -m pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` (250 passed).
- Scratch scripts for the word-for-word comparison, the `lf-wording-5.md` rebuild, the manifest recompute, the mutation battery, and `bash .github/scripts/classify-ci-changes.sh` with `EVENT_NAME=pull_request`.
- `gh run view` for runs `38221514913`, `38224598548`, `38385870938`, `38423518605`, `38465425948` and `38547601691` (all push to `main`, success); `gh run list`.
- `git revert` of `8918c64d`, `cc09f9f7` and `b6aff91d` in a scratch clone.

## Scope boundary

Included: Subject A's claims against plan 0.8.8, O49-O57 and standard sections 10 and 12.1; the EG1-EG6 re-derivation; rollback; and Subject B's factual accuracy. Excluded: a security-specialist pass, live or cluster state, branch-protection settings, authentication of owner messages, and any owner decision (residual authorization, the closure verdict, the independence of the closure-candidate reviewer). This review authorizes nothing.
