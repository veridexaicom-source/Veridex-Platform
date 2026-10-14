# Security Review 2: AC-1 plan revision 0.8.7 (PR #620)

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (read-only); not the author |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported |
| Independence | Tier 2: a different model from the author (`claude-sonnet-5-5`), separate session. I did not write or edit the change. Done in parallel with, and without coordinating with, the Tier 2 reviewer |
| Reviewed commit | `0352a68eabaf03e6e09b7c7c10a6fee6cc3bfe0a` (PR #620 head, GitHub draft, open), base `origin/main` `58546546896ce0fc319c5ec3e1a597fa55a11ec7` |
| Target identity | `docs/agent-contract-consolidation-plan.md` 0.8.6 (`0021fd90`) to 0.8.7 at the reviewed commit; delta since round 1 is `61da3788..0352a68e`; PR #620 body as read at review time |
| Date | 2026-10-13 (local, UTC-4) |
| UTC window | about 2026-10-14T00:50Z to 2026-10-14T01:10Z |
| Result | **REQUEST CHANGES**, bound to `0352a68e`: 1 material (SR2-1), 3 non-material |

## Verdict

REQUEST CHANGES at `0352a68e`. S1 is closed: EG3 is `PENDING` and the capability is `Coded`
everywhere in the plan and the PR body. Nothing in the diff grants authority. But S2 is **not**
closed, although the PR body says it is. The plan-0.8.6 row in section 16 is unchanged: it is
still `PARTIAL` and still says the review of `52ad3432..27d58b74` is "not in the repository
(`UNKNOWN`)". The new Closure Readiness line and history (b) now say the only `PARTIAL` row is
the closure-candidate review. Section 16 has two. So the PR body tells the approver a fix
was made that was not, and the plan now contradicts itself. That is the material finding.

## Closure of round-1 findings

| ID | Status | Evidence (VERIFIED) |
| --- | --- | --- |
| S1 | Closed | EG3 Result `PENDING (held by ...)` (line 971); section 7.6 effective maturity `Coded` (line 574); section 15 row cites section 8.8 item 3 and says EG3 stays `PENDING` (line 1021); history (a), (c), (e) and Closure Readiness all say EG3 `PENDING` and maturity `Coded`; PR body says the same. No line in the plan claims AC-1 `Verified`, closed or met. The merged closure candidate (`closure-record-candidate-2026-10-13.md` line 19, on `main` since #619) still shows `Verified` (static), but its own Status line says it is not a verdict, and plan section 16 now says 0.8.7 holds EG3 at `PENDING`. |
| S2 | **Open** (see SR2-1) | Line 1091 is byte-identical to `61da3788`: `PARTIAL`, "not in the repository (`UNKNOWN`)". `d6-tier2-review-5` and `d6-security-review-5` both give "APPROVE WITH NON-MATERIAL FINDINGS, bound to `27d58b74`" for delta `52ad3432..27d58b74`. `git diff 27d58b74 0021fd90` is 1 file, +10/-6: Status, both Approver cells, one history sentence (approval record only, unreviewed). |
| S3 | Closed (lint is honest now) | PR body table `None` and the paragraph under it say the plan records `Coded` and that `Verified` (static) is the candidate's proposal. That matches section 7.6. `lint-pr-governance.py` passes. It still never compares the body with the plan diff (see failure proof P2). |
| S4 | Unchanged, mitigated | PR is a GitHub draft (`isDraft: true`); the body says keep it draft and that the control is procedural. |
| S5 | Unchanged (pre-existing) | Re-run on this head: every forgery below is still accepted. Nothing new or worse. |
| S6 | Holds | Commit `64b7ec95` exists, is in PR #606's commit list, and its message gives the lint reason. |

## New findings

| ID | Severity | Label | Where | Attack | Finding | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| SR2-1 | Medium (material) | VERIFIED | plan line 1091; line 1105 (Closure Readiness); line 296 (history (b)); PR body "Verification" | Compared the PR body's fix claim and the new Closure Readiness text with section 16 | PR body: "the wrongly `PARTIAL` plan-0.8.6 row is now `PASS`, citing the round-5 D6 records". It is not. Line 1091 is unchanged. Closure Readiness says "one row is `PARTIAL` (the review record of the closure candidate)", and history (b) says the same. A count of section 16 Result cells gives 2 `PARTIAL`. The owner is asked to approve 0.8.7 by name, and the body is how they learn what changed, so this misstates the evidence the approval relies on. It fails safe (it understates), but it is a false completion claim in a security-controlling path. | Edit line 1091: cite `d6-tier2-review-5` and `d6-security-review-5`, tested commit `27d58b74`, Result `PASS`, limitation "`27d58b74..0021fd90` is the approval record only (Status, two Approver cells, one history sentence) and is not independently reviewed". Then the Closure Readiness and history text become true. Re-read the PR body against the diff before asking for review. |
| SR2-2 | Low | VERIFIED | new sentence after the section 16 table (line 1097) | Checked each tested-commit SHA with `git merge-base --is-ancestor` | The note says the tested-commit cells "name the commit where the artifact landed on `main`". That is false for many rows: `6d77f028`, `fc538ad6`, `b8a685e3`, `e30745e0`, `ad049350`, `52ad3432`, `b27b8bb5`, `91a4201e`, `79994eec`, `9c95c335` are branch heads, not on `main`. A reader who trusts the note would treat a reviewed head as merged text. | Say "each cell names either the reviewed head or the commit where the artifact landed on `main`; each review record states the exact head", or drop the sentence. |
| SR2-3 | Low | VERIFIED | history (c) line 305; section 15 row line 1021; section 8.8 item 3; D4 row line 530 | Asked whether the new release path widens authority | Section 8.8 item 3 says "listed as an owner-approved exception in D4". 0.8.7 moves the release to "approves this row by name in the ledger row that approves 0.8.7". That is a ledger row with an owner quotation, which is stricter in practice. It grants nothing now. But no rule says who changes EG3 to `PASS` after that row, or that a reviewer must confirm it, and S5 shows that no tool would notice an early flip. | Add one clause: EG3 becomes `PASS` only in a later plan revision that cites that ledger row, and that revision is reviewed. |
| SR2-4 | Info | VERIFIED | section 16 rows 1094 and 1095 | Looked for a `PASS` an agent could misuse | The closure-candidate row is `PASS` (meaning "the artifact exists and says what it says"). Its limitation says it is a candidate and that EG3 is held. The review row is `PARTIAL`, with independence `UNKNOWN`. A tool that filters on Result alone would count the candidate as accepted evidence. No such tool exists today. | Optional: Result `PARTIAL` for the candidate too, or a limitation that starts with "Not accepted". |

## Failure proof (attacks and mutations)

Scratch copy from `git archive 0352a68e` in my scratchpad, outside the worktree. Checks run on each mutation: `lint-plan-template.py` and `lint-plan-integrity.py` on the plan, `check-agent-contract.py` and `check-build-phase-adapters.py --strict`.

P1. Plan and ledger mutations. Every one was **accepted** (all four checks exit 0), the same as the baseline:

- EG3 Result set to `PASS`
- EG3 set to `PASS (...; PENDING)`
- EG3 Result left empty
- EG3 set to `PASS-ISH`
- section 7.6 set to `Verified` (static) plus Readiness `CLOSED`
- Status `APPROVED`
- a fake 0.8.7 Approver sentence that also says "EG3 is released"
- a fake O54 that names 0.8.7, approves the exception and quotes a bare "yes"
- the section 15 row deleted
- U+200B and U+202E in the EG3 cell
- all of the above together

This is S5 again. Nothing is new or worse. No validator reads plan Result cells, so the `PENDING (held by ...)` format breaks no parser. A future exact-match checker would reject the parenthetical, so it fails closed. It contains no `PASS` substring.

P2. PR body mutations. Changing the maturity table to `Single agent contract | Coded | Verified | closure-record-candidate...` is **accepted** by `lint-pr-governance.py` (exit 0). So is replacing "The owner approves; this PR does not" with "The owner approved 0.8.7 in this session". Both are known (S3 and S5).

P3. Authority laundering. `git diff origin/main...HEAD` touches only the plan and three review records. There are no changes to `docs/evidence/gate-ledger.md`, `AGENTS.md`, `.github/`, `scripts/`, `.claude/` or `docs/governance/`. The section 8.1 SHA-256 is `19b5101b...` at `0021fd90`, `61da3788` and `0352a68e`, and section 8 as a whole is unchanged. The manifest names the plan only in a description string. `check-agent-contract.py` matches the plan ID only in ledger rows. No pin depends on the changed strings. The history sentence describes a future approval and creates none. The PR body says "The owner approves; this PR does not". The relayed quotes "fix all issues ..." and "option a" are relayed text and grant nothing (AGENTS.md section 16).

P4. Bytes. The added lines vs base (238 lines) contain 105 non-ASCII characters, all U+00A7. There are no control, zero-width, bidi, BOM, tab or CR characters and no HTML comments. `git diff --check` is clean.

P5. SHAs and files introduced since `61da3788`. All are VERIFIED:

- `58546546` is the #619 merge and an ancestor of `main`. It adds both closure files.
- `64b7ec95` exists, is in the PR #606 commits and is not on `main` (squash merge). The plan cites it as "commit `64b7ec95` of PR #606", which is correct.
- `55f57eda` is the #609 commit that adds `lf-wording-5.md`, on `main`.
- `cc09f9f7`, `9e9c46fa`, `0021fd90` and `27d58b74` exist with the stated subjects.

No new CI run IDs were introduced. On this head, the plan lints, the agent-contract check, the adapter check and the PR lint all pass.

## Commands

The `gh` reads and the PR-body lint read GitHub. Everything else ran on the local checkout.

- Diffs and scope: `git diff origin/main...HEAD` (`--stat`, `--name-only`, `--check`); `git diff 61da3788 HEAD -- docs/agent-contract-consolidation-plan.md`; `git diff 27d58b74 0021fd90`.
- Commits: `git cat-file -t`, `git log -1` and `git merge-base --is-ancestor` on every cited SHA; `git log --diff-filter=A` for the three added files.
- GitHub: `gh pr view 620 --json headRefOid,isDraft,body`; `gh pr view 606 --json commits`.
- Hashes: the section 8.1 extraction command from plan section 8.1, then `sha256sum`.
- Checks: `python scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict` and `lint-pr-governance.py --root .`.
- Byte scan: `python -I` over the added lines.
- Mutations: the scratch mutation script described above.

## Limitations and scope boundary

- Scope: a security pass on the 0.8.7 delta at `0352a68e` only. It is not a Tier 2 completeness review.
- Not re-run: `d4-report.py`, the D6 mutations and the rollback.
- Not re-judged: the content of EG1, EG2 and EG4 to EG6.
- Self-reported: the reviewer models in the cited records.
- Not checked: whether the relayed owner quotes in the PR body are authentic.
- Not used: any live system, cluster, credential, secret, tenant data or break-glass kubeconfig. I found no secret value or tenant data.
- Not done: editing the plan, staging, committing, pushing or merging. This file is the only file I wrote in the worktree.
