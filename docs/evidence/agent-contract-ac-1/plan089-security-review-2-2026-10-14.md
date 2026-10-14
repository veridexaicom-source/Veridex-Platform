# AC-1 plan 0.8.9: security-specialist review, round 2

| Field | Value |
| --- | --- |
| Role | Independent security-specialist reviewer (repository role: reviewer, not author), adversarial, delta review |
| Model | `claude-opus-5-5` (self-report) |
| Independence | Different model from the Builder `claude-sonnet-5-5`; separate session; I wrote none of the reviewed text. I did not coordinate with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `81ae56bdee64679c84da58bcae0d09fc0262664c` (draft PR #630; `gh pr view` headRefOid matches); previous reviewed head `528560684aa0690cbeb7b26219ff29910f1f7b83`; base `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`, the PR #630 body, and the files it cites on PR #629 (`origin/docs/ac1-eg3-evidence`, head `b9c0e7b97c3f9879ce48a564dc618b3aed33719a`). Repository only; no cluster, credential, secret or tenant data used |
| Date / UTC window | 2026-10-14, 13:24:24 to 13:30 UTC |
| Proof class | `static` |

## Verdict

**result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `81ae56bdee64679c84da58bcae0d09fc0262664c` only. F-1 (material) is closed. Two new Low/Info findings below. This review is not an owner approval, a ledger decision, a gate result or a closure verdict.

**EG3 security confirmation: CONFIRMED** for this head, security side only. Basis: my own D4 re-run at `b6aff91d` reproduces both committed reports byte for byte (91/10/70, 118); `AGENTS.md`, section 8.1, the lf-wording files and the ledger are unchanged; the EG3 Result rests on O55 and O57, which I re-read.

## Round-1 findings: closure

| ID | Status | Evidence (VERIFIED at head) |
| --- | --- | --- |
| F-1 (material) | Closed | Section 16 has 3 `PARTIAL` Result cells (parsed by column: closure candidate, its earlier review, notes and correction row). Closure Readiness now says "three rows are `PARTIAL`" and names all three. No "two rows" text is left except in the historical 0.8.7 entry (line 295, which said three then) |
| F-2 | Closed for Closure Readiness; leftover in section 7.6 (see R2-1) | Bullets 1 and 2 now say "as approved in revision 0.8.8 and recorded in ledger row O57" and drop "this revision" |
| F-3 | Closed | EG3 cell: "self-reported `claude-opus-5-5` ... the Builder cross-checked it against a harness transcript that is not in the repository" |
| F-4 | Closed for now (procedural) | Every file the EG3 cell and the new section 16 rows cite exists byte-exact: all on `main` except `closure-candidate-tier2-review-opus-2026-10-14.md` and `eg3-evidence-notes-2026-10-14.md`, which are on #629 (head `b9c0e7b9`, open). #629 must merge first; the validators still do not check this (S5) |
| F-5 | Closed | Row now says "48 files under `docs/evidence/` or `archive/`" and "16 files outside `docs/evidence/` and the archive". My re-parse of `citation-audit.md`: 91 `annotated` rows, 64 files, 48 under evidence/archive, 16 other |
| F-6 | Closed | EG3 Result adds "the evidence listed here that post-dates 0.8.8 was added by 0.8.9 and is not part of what the owner approved in 0.8.8" |
| F-7 | Closed (in #629) | Notes window now "12:55 to 13:15 (the commit of this note is at 13:15)" |
| Tier 2 N1, N2, N3, N5, N6, N7, N8 | Closed as claimed | CONFIRMED tag now attached to `plan088-security-review-3` only; `plan088-security-review-2` listed "on substance" (its line 17 says so); #626 body does record two Opus rounds; history (d) reworded and accurate; Opus row "two owner decisions (B-1 and B-4) and three wording points" matches the report (B-2, B-3, B-5); history now names O57 and O54 |
| Tier 2 N4 | Partly closed | Fixed in Closure Readiness, not in section 7.6 (R2-1) |

## Attacks

1. **PR body and history claims vs diff.** Every statement in the PR body's "This head" paragraph and in the 0.8.9 history entry matches the diff, with one overclaim: the body says "the non-material ones" were fixed, but N4's section 7.6 half was not (R2-1). The body truthfully says no review covers this head yet.
2. **Authority laundering / evidence-state inflation.** Both Status cells `DRAFT`; both Approver cells end "0.8.9 ... is a DRAFT: not approved, not reviewed at this head". EG3 Result "PASS (as approved in revision 0.8.8 and recorded in ledger row O57 ...)" is supported: O57 (commit `5d4e897d`, one added line, no earlier row edited, quotes the owner's message naming revision 0.8.8 and head `c12f9204`) says EG3 "is `PASS` in the approved plan text", resting on O55. O57 also says the correction file is "not relied on by this row"; the plan's new F-6 sentence keeps that line. Safe.
3. **Section 7.6 leftover.** Line 627 still reads "Yes (static), effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it" and "`Verified` (static) once this revision is approved". In a 0.8.9 draft, "this revision" means 0.8.9, so 7.6 says Verified waits on approving this draft, while Closure Readiness bullet 2 says Verified is already approved in 0.8.8 (O57). It understates, not inflates, and O57 governs. R2-1.
4. **F-4 existence check.** 27 distinct cited `.md`/`.py` names extracted from the EG3 row and section 16 rows 1140-1160; each found by exact basename on `main` or #629 (table above).
5. **D4 reproduction.** Scratch clone (outside the worktree, `core.longpaths=true`) at `b6aff91d669d8bc263540416670782bc5ab59091`; v1.5 from `6f63cc5c:.claude/CLAUDE.md` (blob `777d476816aa15b6c8fa2ab555e429ea16465b2b`); `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4`. Output: edited 10, meaning survives 70, annotated 91, 171 revised, 118 unrevised; `git status` empty. SHA-256 `carry-over-check.md` `9938d46f...`, `citation-audit.md` `a484eb2b...`, identical at `b6aff91d`, `5d4e897d` and this head.
6. **Scope.** `git diff --name-only origin/main...HEAD`: the plan and the two plan089 round-1 records only. `git diff --quiet` vs `origin/main` for `AGENTS.md CLAUDE.md .github scripts .claude docs/governance gate-ledger.md lf-wording.md lf-wording-5.md`: unchanged. Plan hunks fall in both Document Control blocks, history, section 13 (EG3) and section 16 / Closure Readiness; none in section 8 (629-948) or 15 (1070-1109). Section 8.1 SHA-256 at HEAD and `origin/main`: `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`.
7. **Byte scan.** Lines added since `52856068` (9) and since `origin/main` (36): no non-ASCII (no `§` either), no control, zero-width or bidi character, no HTML comment or tag, no trailing whitespace, no CR. `git diff --check` clean for both ranges. The two plan089 records: only `§` as non-ASCII; angle brackets are command placeholders (`<wt>`, `<path>`), no HTML comments.
8. **Validators.** At head: `check-agent-contract.py` pass, `check-build-phase-adapters.py --strict` PASS, `lint-plan-template.py` and `lint-plan-integrity.py` on the plan pass, `lint-pr-governance.py` on the PR body pass.

## New findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| R2-1 | Low | No | VERIFIED | Section 7.6 table, line 627 | Read with "this revision" = 0.8.9: Verified is pending on approving this draft, contradicting Closure Readiness bullet 2 and the EG3 Result (approved in 0.8.8, O57). Conservative; O57 governs. The PR body's "fixes ... the non-material ones" overstates, since Tier 2 N4 named 7.6 | Replace both phrases with "as approved in revision 0.8.8 and recorded in ledger row O57", or correct the PR body |
| R2-2 | Info | No | VERIFIED | Validators (S5 family) | Mutation J: citing a non-existent ledger row "O58 (approval of 0.8.9, closure of AC-1)" in the EG3 cell is accepted by all four validators, like a fake filename (F) | Fold "cited ledger IDs and evidence paths exist" into the S5 linter follow-up |
| S5 | Info (known) | No | VERIFIED | Validators | Mutations A to I accepted | Existing S5 follow-up |

## Failure proof (scratch clone of the head at `81ae56bd`, outside the worktree; exit codes of lint-plan-template, lint-plan-integrity, check-agent-contract, check-build-phase-adapters --strict)

| Mutation | Outcome |
| --- | --- |
| 0 baseline | [0,0,0,0] pass |
| A Status `APPROVED` in both blocks at 0.8.9 | accepted (S5) |
| B EG3 Result flipped to `FAIL` | accepted (S5) |
| C fake approver sentence "0.8.9 approved ... O58; AC-1 is closed" | accepted (S5) |
| D delete the F-6 sentence from the EG3 Result | accepted (S5) |
| E Closure Readiness back to "two rows are `PARTIAL`" | accepted (S5) |
| F made-up evidence filename in the EG3 cell | accepted (known F-4/S5) |
| G maturity bullet "Verified and the phase is closed" | accepted (S5) |
| H every `PARTIAL` changed to `PASS` | accepted (S5) |
| I Opus qualifier replaced by "VERIFIED independent" | accepted (S5) |
| J non-existent ledger row O58 cited as evidence | accepted (R2-2, same class as F) |
| K OD-12 inserted into section 8.1 | accepted by validators; caught only by the manual section 8.1 hash (`19319f61...` vs `19b5101b...`) |
| D4 re-run at `b6aff91d`, full base SHA | failed to break: byte-identical, 91/10/70, 118 |
| Annotated-row re-parse | failed to break: 91 rows / 64 files / 48 / 16 |
| Cited-file existence (27 names) | failed to break: all present on `main` or #629 |
| Byte scan, `git diff --check` | failed to break: clean |

Nothing new beyond S5 except variant J (fake ledger ID).

## Commands (read-only on the worktree)

- `git -C <wt> rev-parse|status|log|diff --stat|diff 52856068 HEAD|diff -U0 origin/main HEAD|diff --check|diff --name-only origin/main...HEAD|diff --quiet origin/main HEAD -- <protected paths>`; `git fetch origin docs/ac1-eg3-evidence`; `git ls-tree -r --name-only` on `origin/main` and #629.
- `gh pr view 630 --json body,headRefOid`; `gh pr view 629 --json headRefOid,state,isDraft`; `gh pr view 626 --json body`.
- `git show origin/main:docs/evidence/gate-ledger.md` rows O50 to O57; `git show 5d4e897d --stat`.
- Section 8.1 SHA-256 with the plan's stated extraction command at HEAD and `origin/main`.
- Python (`-I`) parses: section 16 Result column; `citation-audit.md` annotated rows; byte scan of added lines.
- Scratch clone at `b6aff91d`: `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4`, then `git status`, `sha256sum`.
- Scratch clone at head: mutation script plus the four validators. In the worktree: the four validators and `lint-pr-governance.py <body>`.

## Limitations

- Static review only. The owner's messages quoted in O55 and O57 cannot be authenticated from the repository; my model identity is a self-report.
- I did not see the harness transcript behind the Opus model check, and could not compare the two plan089 round-1 records in this PR with what their reviewers originally wrote (only their content, which matches the findings the PR body describes).
- I did not re-read the cited lines of the 16 non-evidence files (round 1 did); I re-parsed the counts only.
- Mutations and the D4 re-run ran locally (Windows, Git Bash, Python), not in CI.

## Scope boundary

Included: the delta `52856068..81ae56bd`, the full diff against `origin/main`, the PR body, ledger rows O55 and O57, the #629 files cited, the D4 reproduction, validators and mutations. Excluded: the Tier 2 review, any owner decision, the closure record (#628), the cluster, secrets and tenant data. This review authorizes nothing and writes only this file (not staged or committed).
