# Tier 2 review: universal build-phase workflow and adapters

- **Date:** 2026-10-09
- **Verdict:** REJECT (enforcement gaps; the documents themselves are sound)
- **Reviewer:** read-only subagent, Tier 2 Adversarial Reviewer role. Model `claude-opus-5-5`, confirmed by 47 message records in its saved transcript.
- **Author model:** `claude-sonnet-5-5` (commit trailer on `68dfc85`). The models differ, so this counts as Tier 2.
- **Reviewed:** commit `68dfc8578b7b5231a110ea6c012f75d1698080d7`. Working-tree files are byte-identical to it for every file in scope.
- **Out of scope:** Cursor and Copilot adapters (owner declined).

## Criteria

| Criterion | Result |
| --- | --- |
| Six maturity states identical in standard, scaffold and lint constants | Pass |
| Workflow and adapters do not redefine states, approval or authorization today | Pass |
| Adapters thin, with working relative links | Pass |
| Checker prevents future rule redefinition | **Fail** (F2, F5) |
| Checker and tests run in CI | **Fail** (F1) |
| Tests cover failure cases | **Fail** (F4) |
| Codex `SKILL.md` frontmatter valid | Pass now; not checked (F6) |

## Findings

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| F1 | High | Checker and test file are not in CI; adapter-only PRs trigger no job | Open |
| F2 | High | Checker passes adapters that redefine maturity, approval or scope, via substring checks | Open |
| F3 | Medium | Workstation-path check misses `D:\`, lowercase `c:`, UNC, `/c/Users`, `~/` | Open |
| F4 | Medium | 4 of 6 checks have no failing test; happy path runs on the live repo | Open |
| F5 | Medium | Workflow and AGENTS checks are substring-only, so comments or gutted text pass | Open |
| F6 | Low | Frontmatter, BOM and `name` are not validated | Open |
| F7 | Low | Section cite in `docs/build-workflow.md:110`, "applicable" at `:90`, unconditional Verifier and Integrator at `:94,99` | Open |

## Not checked

- Kilo and Codex discovery paths and live invocation in any harness.
- Remote branch `origin/chore/universal-build-phase` (compared only with local `68dfc85`).
- Branch protection and required checks on GitHub.
- Standard sections other than 3, 5, 7, 14-18.

Next: the Builder fixes F1-F5, then a fresh Tier 2 pass on the new exact SHA.

## Iteration 2: commit f9eb5bd3fbbc30b0229a7ccfc0c7da0ca7da0ca1

- **Verdict:** REJECT, bound to `f9eb5bd`.
- **Reviewer:** fresh read-only subagent, model `claude-opus-5-5` (47 records in its transcript). Author `claude-sonnet-5-5`. Tier 2.
- **Fixed:** F1 (CI wiring, classifier), F3 (mostly), F4 (every check has a failing test).
- **Not fixed:** F2 and F5. The denylist approach cannot hold.

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| R1 | High | Inline code and link text are exempt from the rule-vocabulary check | Open |
| R2 | High | Denylist beaten by synonyms, zero-width and Cyrillic look-alikes, reference-style links, setext headings | Open |
| R3 | High | Codex frontmatter `description` never scanned | Open |
| R4 | Medium | AGENTS.md: first-heading `find()` can be decoyed or duplicated; no weakening check | Open |
| R5 | Medium | Workflow doc: negation prefix, indented-code move and appended rules pass; "Never accept a range" is a false positive | Open |
| R6 | Medium | Classifier routes the whole `.codex/skills/build-phase/` directory but the checker reads only `SKILL.md` | Open |
| R7 | Low | Denylist blocks normal words such as "emergency" and "Do not push" | Open |
| R8 | Low | `${HOME}`, `/root`, `/tmp` paths undetected | Open |
| R9 | Low | Tests have no cases for the R1-R6 bypasses | Open |

**Reviewer's fix direction:** replace the denylist with exact canonical-template comparison (NFKC, reject non-ASCII), pin the Codex description and the AGENTS section, restrict the skill directory to `SKILL.md`, add each attack as a regression test.

**Not checked:** CI on GitHub, an end-to-end classifier run, a full mutation analysis, the substance of the workflow doc and standard.

## Iteration 3: commit fd2db53f8febb0f995fb350e2d152af101d3b7a0

- **Verdict:** REJECT, bound to `fd2db53`.
- **Reviewer:** fresh read-only subagent, model `claude-opus-5-5` (model records counted in its saved transcript). Author `claude-sonnet-5-5`. Tier 2.
- **Closed:** R1, R2, R3, R5, R6, R7, R8, R9. The template approach holds for adapters, the Codex description and the workflow doc.
- **Partly closed:** R4.

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| N1 | Medium | AGENTS.md section can be commented or fenced off by a wrapper that closes after the next heading; other AGENTS.md sections can weaken the rule | Open |
| N2 | Medium | Six-state check counts exact blocks anywhere; relocated or contradicted definitions pass | Open |
| N3 | Medium | Shadow adapters (`.claude/skills/build-phase`, `.kilocode/rules`, nested AGENTS.md, a second Codex skill named build-phase) are unchecked, and their paths do not trigger the plan job | Open |
| L1 | Low | Non-UTF-8 AGENTS.md, standard or workflow gives a traceback (fails closed) | Open |
| L2 | Low | Checker, tests, workflow doc and harness dirs are not in CODEOWNERS | Open |
| L3 | Low | Two heading checks back each other up, so neither is pinned alone | Open |
| L4 | Low | The rest of the standard is unguarded by design (code-owned) | Accepted scope |

**Fix direction from the reviewer:** pin all of AGENTS.md by SHA-256; check the states once in the section 5 body and once in the section 12 scaffold fence, with each state prefix exactly twice in the file; fail on any other build-phase path or `name: build-phase` frontmatter under the harness directories; route those directories to the plan job.

**Not checked:** live harness discovery and precedence, GitHub CI and branch protection, file-permission errors.

## Iteration 4: commit 51d3a849ba61b4bd529f23d81ccb35629faa556d

- **Verdict:** REJECT, bound to `51d3a84`.
- **Reviewer:** fresh read-only subagent, model `claude-opus-5-5`. Author `claude-sonnet-5-5`. Tier 2.
- **Closed:** N1 (AGENTS.md pinned by SHA-256), L1 (non-UTF-8 fails cleanly). L3 mostly closed (13 of 16 mutants killed; 3 equivalent). No false positives on the real repo, checked from a clean `git archive` export. CI wiring intact.
- **Partly closed:** N2, N3.

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| F1 | Medium | Classifier does not route nested `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` to the plan job, though the checker now polices them | Open |
| F2 | Medium | Files over 1 MB skip the content scan silently (fail-open) | Open |
| F3 | Medium | State check bypassed by `* **Verified:**`, `**Verified**:`, a prose sentence in section 5, or fencing the block | Open: owner decision (pin the standard by SHA-256, or normalise the match) |
| F4 | Medium | Nested harness directories (for example `agent-skills/.claude/commands/`) are neither scanned nor routed | Open |
| F5 | Low | Directory names and symlinks under harness dirs unchecked | Open |
| F6 | Low | Case-sensitive name matching | Open |
| F7 | Low | Word-list limits (synonyms, U+2011, zero-width, `@` imports, `node_modules` skip) | Accepted residual: human review |
| F8 | Low | Broken symlink or permission error gives a traceback (fails closed) | Open |
| L2 | n/a | CODEOWNERS entries | Open owner decision |

**Not checked:** Linux CI and `autocrlf` runs, real harness loading of nested or case-variant files, UTF-16 files, branch-protection status.

## Iteration 5: commit 6b3a7543731b74f19b6ed9c8c98e2a95a7c8e669

- **Verdict:** REJECT, bound to `6b3a754`.
- **Reviewer:** fresh read-only subagent, model `claude-opus-5-5`. Author `claude-sonnet-5-5`. Tier 2.
- **Closed:** F1, F2, F3 (standard pinned by SHA-256), F4, F5 on Linux, F8. The 16 targeted mutations were all killed. The real repo passes from a clean export, and CI wiring and CODEOWNERS ordering are intact.

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| M-1 | Medium | The checker case-folds harness directories but the classifier does not, so a PR adding only `.Claude/commands/x.md` skips the plan job. On a case-insensitive filesystem that file lands in `.claude/commands/` | Open |
| M-2 | Medium | `AGENTS.override.md` replaces `AGENTS.md` for Codex (DOCUMENTED) and is neither checked nor routed | Open |
| N-1 | Low | Word-list evasions in unpinned files (line wrap, markdown, UTF-16, homoglyphs) | Accepted residual |
| N-2 | Low | Files under `node_modules` or `.venv` outside harness directories are never scanned | Open |
| N-3 | Low | Windows junctions are followed (a walk loop; local only, git cannot commit junctions) | Open |
| N-4 | Low | CODEOWNERS covers only top-level harness directories | Open |
| N-5 | Note | Any edit to the pinned docs needs a SHA update in the same PR (intended) | n/a |

**Reviewer's fix:** case-fold the classifier's harness patterns; police or forbid `AGENTS.override.md` in both the checker and the classifier; add tests.

**Not checked:** a real Linux runner, how each harness loads nested or case-variant files, live branch protection.

## Iteration 6: commit 86f13140d5377c9b246c13c4d47adc87f1931129

- **Verdict:** REJECT, bound to `86f1314`.
- **Reviewer:** fresh read-only subagent, model `claude-opus-5-5`. Author `claude-sonnet-5-5`. Tier 2.
- **Closed:** M-1 for ASCII paths, M-2 (`AGENTS.override.md` forbidden), N-2, N-3 (verified by hand on Windows), N-4 for nested harness directories. No false positives on the real tree; 157 tests pass; CI wiring intact.

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| M-1b | Medium | `git diff --name-only` C-quotes non-ASCII paths, so `.claude/commands/build-phase-ü.md` and `src/ü/AGENTS.override.md` give `plan=false` and the checker never runs in CI. The flaw predates this commit and affects every rule in the classifier | Open |
| L-1 | Low | `tracked_files()` falls back to an empty set without any signal | Open |
| L-2 | Low | Junction test is Windows-only, so CI never exercises that branch | Accepted (no junctions on Linux) |
| L-3 | Low | Harness config indirection (`project_doc_fallback_filenames`, legacy rules files) is not policed | Accepted residual, same class as `@` imports |
| L-4 | Low | CODEOWNERS is case-sensitive and omits nested instruction files | Open owner decision |

**Reviewer's fix:** read the diff with `git -c core.quotePath=false diff --name-only -z` and a NUL-delimited loop; add classifier tests with non-ASCII harness and instruction paths.

**Not checked:** live GitHub Actions and branch protection, real harness loading, macOS NFD paths, a formal mutation sweep.

## Iteration 7: commit 7d14c00cc9a6c20f4cbdf551a5d3fe38aeb3e0cd

- **Verdict:** REJECT, bound to `7d14c00`.
- **Reviewer:** fresh read-only subagent, model `claude-opus-5-5`. Author `claude-sonnet-5-5`. Tier 2.
- **Closed:** M-1b (non-ASCII paths), L-1 (git failure warns locally, fails in GitHub Actions). Paths with spaces and leading dashes work. The `.git` file in a worktree is handled. The checker passes and `tests/test_build_phase_adapters.py` passes 161 tests, in the worktree and in a clean export.
- **Correction to the Builder's report:** the "166 tests" figure came from running two test files together (`tests/test_build_phase_adapters.py` and `tests/test_lint_pr_governance.py`). The build-phase file alone has 161.

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| M-2 | Medium | Git rename detection lists only the new path, so moving an adapter out of a harness directory (`git mv .claude/commands/build-phase.md moved.md`) gives `plan=false` and the checker never runs. Predates this delta (`main` has it too) | Open |
| L-5 | Low | If `git diff` fails inside the process substitution, every key stays false and the script exits 0 | Open |
| L-6 | Low | Test count misreported (see correction above) | Corrected |

**Reviewer's fix:** add `--no-renames` to the `git diff` call and a classifier test for a rename out of `.claude/`.

**Noted, out of scope:** `ci.yml:212-213` and `temporal-worker.yml:67` still use quoted `--name-only` (possible follow-up for non-ASCII doc paths).

**Not checked:** a real GitHub Actions run, the runner's `diff.renames` setting, paths containing a newline on Linux.

## Iteration 8: commit b35e2744a10472a39bf30f54c33df3b40a331d3e

- **Verdict:** APPROVE WITH NON-MATERIAL FINDINGS, bound to `b35e274`.
- **Reviewer:** fresh read-only subagent, model `claude-opus-5-5`. Author `claude-sonnet-5-5`. Tier 2.
- **Closed:** M-2 (renames out of a policed path now list the old path) and L-5 (a failed `git diff` turns every output on and exits 0). Both were confirmed by mutation.
- **Regression check:** the old and new classifier produced identical `=true` sets over 80 real ranges of this repo, and over 15 rename-containing commits the new output lost no key. The temp file is cleaned up.
- **Tests:** `tests/test_build_phase_adapters.py` passes 165 tests with 0 skipped, in the worktree and in a clean `git archive` export. The checker prints PASS.

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| 1 | Low | If `TMPDIR` is unwritable, `mktemp` fails and the script exits 1 after writing the `false` lines. It fails loudly | Optional follow-up |
| 2 | Low | The diff-failure fallback has no `::warning::` annotation | Optional follow-up |
| 3 | Style | `__import__("os")` inline, and a dead `or "bash"` fallback in the tests | Optional follow-up |

**Residuals carried (accepted):** word-list evasion in unpinned files, harness-config indirection, pin maintenance by design. CODEOWNERS case sensitivity and nested instruction files are an owner decision. `ci.yml:212-213` and `temporal-worker.yml:67` still use quoted `--name-only`.

**Not checked:** a real GitHub Actions run, Linux git behaviour for a missing object, signal handling of the EXIT trap.

## Summary of the review loop

Eight Tier 2 iterations on the universal build-phase checker. Seven were REJECT and the eighth is APPROVE WITH NON-MATERIAL FINDINGS. Commits reviewed, in order: `68dfc85`, `f9eb5bd`, `fd2db53`, `51d3a84`, `6b3a754`, `86f1314`, `7d14c00`, `b35e274`. Maturity of the build-phase capability: Coded. It is committed on branch `chore/universal-build-phase` and not merged, so Declared, Reconciled, Running and live Verified are not claimed.

## Post-review change (not Tier 2 reviewed)

CI on PR #582 failed because `scripts/lint-secret-register.py` rejects the checker reading the `GITHUB_ACTIONS` environment variable ("unresolved secret destination"). The Builder replaced the variable with a `--strict` command-line flag that CI passes (`ci.yml`), added tests for the flag and for the CI invocation, and left everything else unchanged. This delta (checker CLI, `ci.yml` step, three tests) was made after the `b35e274` verdict and has not had a Tier 2 pass; `b35e274`'s verdict does not cover it.

## Iteration 9: delta review of `a416624b835ef85f7504abfcf008d9470fab822f` (the `--strict` change)

- **Verdict:** APPROVE WITH NON-MATERIAL FINDINGS, bound to `a416624b`.
- **Reviewer:** fresh read-only subagent, model `claude-opus-5-5` (15 message records). Author `claude-sonnet-5-5`. Tier 2. Scope: the delta since `b35e274`.
- **Confirmed:** pinned and reviewed files are unchanged versus `b35e274`; `ci.yml` differs from `origin/main` only by the reviewed pytest addition and the checker step with `--strict`; the secret-register lint passes; argument edge cases (`--strict --strict`, `--strict=1`, abbreviations) all exit 2; the `.git`-absent early return is correct in strict mode.

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| N1 | Low | No test that the script entry point passes `sys.argv[1:]` to `main()` | Fixed: subprocess test for `--bogus` (exit 2); removing the pass-through now fails it |
| N2 | Low | No test that `STRICT` resets on a later call | Fixed: strict then default call added; a sticky `STRICT` now fails it |
| N3 | Info | A tuple argv returns 2 | No action |

Both fixes are test-only; the checker is unchanged from `a416624b`. 168 tests pass.

**Not checked:** the PR's CI run (taken from the brief), the checker and tests outside this delta (covered by iterations 1-8).
