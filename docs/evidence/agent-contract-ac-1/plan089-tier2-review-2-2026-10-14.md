# Tier 2 review 2: AC-1 plan revision 0.8.9 (PR #630)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (adversarial, read-only); not the author |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author of the change | `claude-sonnet-5-5` (Builder); independence tier 2 (different model, separate session; I wrote none of the reviewed text; no contact with other reviewers) |
| Commit (reviewed head) | `81ae56bdee64679c84da58bcae0d09fc0262664c` (draft PR #630; `gh pr view` headRefOid matches), base `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457`; previous reviewed head `528560684aa0690cbeb7b26219ff29910f1f7b83` |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; delta `git diff 52856068 HEAD`; PR #630 body; cited files on `main` and in PR #629 (`origin/docs/ac1-eg3-evidence`, head `b9c0e7b9`) |
| Date and UTC window | 2026-10-14, 13:24:23 to 13:26:48 UTC (plus report writing) |
| Scope boundary | The round-2 delta, the PR body, the round-1 findings, the #629 and #626 claims the plan repeats, ledger rows O54 to O57. Not the security-specialist pass, not the contract wording, not a closure decision. |

## Verdict

**result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit
`81ae56bdee64679c84da58bcae0d09fc0262664c` only. The material finding M1 is closed. Two
round-1 points are only partly fixed (section 7.6 still says "once this revision is
approved"; the parent Approver cell still says 0.8.8 is "to be recorded"), and the PR body
claims all non-material findings are fixed, which is not quite true. None of these inflates a
result. I recommend fixing section 7.6 before the owner approves. This is not an owner
approval, a ledger decision or a closure verdict. AC-1 stays `OPEN`.

## Round-1 findings: closure

| ID | Status | Evidence (all `VERIFIED` unless noted) |
| --- | --- | --- |
| M1 / F-1 | Closed | Section 16 has exactly 3 `PARTIAL` Result cells (lines 1151-1153). Closure Readiness (line 1163) says three and names the notes/correction row. `grep "two rows"`: no match anywhere in the plan. |
| N1 | Closed | "(EG3 security confirmation: CONFIRMED)" now follows only `plan088-security-review-3` (its line 17 carries it). |
| N2 / F-5 part | Closed | `plan088-security-review-2` is listed: "re-ran the D4 report and confirmed EG3 on substance". Its line 17 says "EG3 security confirmation: CONFIRMED on substance" after a byte-for-byte D4 re-run. Accurate. |
| N3 / F-3 | Closed | EG3 cell: "self-reported `claude-opus-5-5` ... the Builder cross-checked it against a harness transcript that is not in the repository". Notes row: "the body of pull request #626 says two Opus review rounds covered the correction file, but no review record ... is in the repository". `gh pr view 626` body confirms the two rounds. See N10. |
| N4 / F-2 | Partly closed | Closure Readiness bullets 1-2 now tie PASS and `Verified` (static) to 0.8.8 / O57, consistent with the EG3 Result cell. **Section 7.6 (line 627) is unchanged**: "Yes (static), effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it" and "`Verified` (static) once this revision is approved". See N9. |
| N5 | Closed | History (d) now says the 0.8.8 entry names the approving reviews but not the Opus review, the notes or the correction file. True (checked the 0.8.8 entry). |
| N6 | Closed | Opus row: "two owner decisions (B-1 and B-4) and three wording points". The Opus report marks B-1 "Yes (for B; owner decision)" and B-4 "No (owner decision)"; B-2, B-3, B-5 are wording. Matches. |
| N7 / F-5 | Closed | My parse of `citation-audit.md` at `origin/main`: 171 rows (91 annotated, 10 edited, 70 survive); annotated rows in 64 files; 47 under `docs/evidence/`, 1 archive, 16 others (3 plans + 13 incident records). The row now says "16 files outside `docs/evidence/` and the archive" and "48 files under `docs/evidence/` or `archive/`". Matches. |
| N8 | Partly closed | History 0.8.9 now adds that the 0.8.8 and 0.8.7 approvals are O57 and O54. The parent Approver cell (line 13) still says 0.8.8 is "to be recorded by a superseding ledger row" and names only O51 and O54. See N11. |
| F-6 | Closed | EG3 Result: "the evidence listed here that post-dates 0.8.8 was added by 0.8.9 and is not part of what the owner approved in 0.8.8". |
| F-7 | Closed in #629, with a nit | Notes window now "12:55 to 13:15 (the commit of this note is at 13:15)"; `655e5b05` is 13:15:25 UTC. The notes were revised again in `b9c0e7b9` at 13:23:36 UTC, after that window (info only). |
| F-4 | Open by design | The cited #629 files are still not on `main`; the plan and PR body say #629 must merge first. Procedural only. |

## New findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| N9 | No | VERIFIED | Section 7.6 table, line 627 | Still says Verified is "effective only on the owner's approval ... of the head that carries it" and maturity is `Verified` (static) "once this revision is approved". "This revision" is now the 0.8.9 DRAFT. Closure Readiness says `Verified` (static) as approved in 0.8.8 / O57. Two places state the maturity two ways. It understates, so not material. | Same wording as Closure Readiness bullet 2: "as approved in revision 0.8.8 and recorded in ledger row O57". |
| N10 | No | VERIFIED (plan) / DOCUMENTED (#626 body) | Section 16 notes/correction row | The #626 body also says the reviewers were "subagents from the author's session" and that "a final re-check of this head is pending". The row omits both, so it reads a little stronger than the source. | Add "subagents of the Builder's session; the final re-check is not recorded". |
| N11 | No | VERIFIED | Parent Approver cell (line 13); history 0.8.9 last sentence | Approver cell unchanged (see N8). The history sentence says the entries "describe their approvals as 'to be recorded' or '(not yet appended)'", but both history entries say "(not yet appended)"; "to be recorded" is in the Approver cell. | Add "recorded by O57" to the Approver cell, or point the history sentence at the Approver cell. |
| N12 | No | VERIFIED | History 0.8.9 | The entry does not mention that this revision rewrote Closure Readiness bullets 1, 2 and 5 (earlier revisions list "updates Closure Readiness"). Also "the files it names in (d) are in pull request #629", but the correction file is on `main` (#626). | Add "(f) updates Closure Readiness"; say "the Opus review and the notes are in #629". |
| N13 | No | VERIFIED | PR #630 body, "Independent review" | "This head ... fixes the material finding and the non-material ones". Not fully true: N9 and N11 (round-1 N4 for section 7.6, N8 for the Approver cell) remain. Every other listed fix is in the diff. | Correct the bullet, or fix N9 and N11. |
| N14 | No (inherited) | VERIFIED | EG3 Evidence cell | `plan088-security-review-1` is listed among re-runs "with byte-identical output"; its record says only "I re-ran the D4 report myself". Inherited from 0.8.8; round 1 noted it. | Optional: move it out of the "byte-identical" list. |

## Failure proof

| Attack | Outcome |
| --- | --- |
| Count `PARTIAL` Result cells in section 16 and grep every count statement and "two rows" | Failed to break: 3 everywhere; no "two rows" left |
| Check each PR-body "fixed" claim against `git diff 52856068 HEAD` | Broke: section 7.6 and the Approver cell were not changed (N9, N11, N13) |
| Grep "this revision" for wording that now points at the DRAFT | Broke: line 627 (N9). Other hits are inside older history entries |
| Check the CONFIRMED attribution against security reviews 1, 2, 3, d1 and plan087-4 | Failed to break: only review 3 gets the quote; review 2 is paraphrased accurately |
| Check the #626 claim against `gh pr view 626` | Held, with an omission (N10) |
| Check B-1/B-4 count against the Opus report | Failed to break |
| Re-parse `citation-audit.md` (Python) for 91 / 64 / 47+1 / 16 | Failed to break |
| Look for a changed gate Result: EG1-EG6 Result cells at base and head | Failed to break: all `PASS`; EG3 only loses its condition text and now cites 0.8.8 / O57, which O57 supports |
| Scope: `git diff --name-only origin/main...HEAD`; `diff --quiet` on `AGENTS.md`, `CLAUDE.md`, `.claude`, `.github`, `scripts`, `tests`, `docs/governance`, the ledger; hunk lines vs headings; section 8.1 SHA-256 | Failed to break: plan plus the two plan089 round-1 records only; no hunk in sections 8 or 15; 8.1 SHA `19b5101b...` at base and head; `git diff --check` clean |
| Owner reads only the PR body | Would think every round-1 point is fixed (N13). Otherwise accurate: Status DRAFT, no gate change, depends on #629 |
| Owner reads only section 7.6 | Would think `Verified` (static) waits on approving 0.8.9 (N9) |
| Owner reads only Closure Readiness | Accurate |
| Owner reads only Document Control | Would think 0.8.8 is not yet in the ledger (N11) |

## Commands

`date -u`; `git -C <wt> rev-parse|fetch|diff 52856068 HEAD|diff --name-only|--quiet|-U0|--check origin/main...HEAD`;
`git show origin/main:<path>`, `git show origin/docs/ac1-eg3-evidence:<path>`, `git diff 655e5b05 b9c0e7b9`,
`git log origin/main..origin/docs/ac1-eg3-evidence`; `grep` on the plan, ledger rows O51/O57 and the plan088/plan087/d1
security records; section 8.1 extraction and `sha256sum` at base and head; `gh pr view 630` and `626`; a Python parse of
`citation-audit.md`. In the worktree: `python -I scripts/check-agent-contract.py` (passed),
`check-build-phase-adapters.py --strict` (PASS), `lint-plan-template.py` and `lint-plan-integrity.py` on the plan
(passed), `lint-pr-governance.py --root <wt> <PR body>` (passed), `pytest -q tests/test_build_phase_adapters.py
tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` (250 passed). All exit codes 0.

## Limitations

- Static review only. I did not re-run the D4 report; I checked the records say what the plan says.
- The harness transcript behind the Opus model check and the PR #626 review rounds are not in the repository
  (`UNKNOWN` / `DOCUMENTED` to me). My own model identity is a self-report.
- The validators do not check Result values, counts or approval wording (known gap S5), so they do not prove the
  points above.
- Not a security-specialist pass and not a closure review.
