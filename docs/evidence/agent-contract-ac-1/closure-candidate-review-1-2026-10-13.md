# Independent review of the AC-1 closure candidate (PR #619)

## Provenance and limits

| Field | Value |
| --- | --- |
| Target identity (subject) | `docs/evidence/agent-contract-ac-1/closure-record-candidate-2026-10-13.md` at PR #619 head `82241073`, against `origin/main` `9e9c46fa` |
| Date | 2026-10-13 |
| Role | Review agent (per the report text) |
| Reviewer model and session | **Not recorded.** The text below was supplied to the Builder by the repository owner in the session of 2026-10-13 as a pasted report. The pasted text names no model, session or head SHA of its own. |
| Independence from the Builder | `UNKNOWN`. It cannot be shown from the text that the reviewer is a different model or session from the one that wrote the candidate. |
| Builder's check | None. The Builder (claude-sonnet-5-5) did not re-derive these results and records the report verbatim, labelled `DOCUMENTED`. It does not count as a Tier 2 review at independence tier 2 until the owner or a later reviewer confirms the reviewer's identity. |
| Failure proof (per the report) | The reviewer's own mutation battery: M1-M6 and M9-M11 each make the checker fail; forged-row, whole-row-pin and look-alike (Cyrillic) attacks fail; see section 1, EG5. Not re-run by the Builder. |
| Use | Evidence input to the closure decision. It is not a closure decision and not a verdict. |

The Builder made no edit to the report text below, except that the report's own heading line was dropped and this provenance table added.

## Report text as supplied

**Outcome: the candidate's one claim holds.** The reviewer independently re-derived every gate assertion from git, re-ran every check, re-ran the D4 report, attacked the D6 checker with its own mutation battery, and re-exercised the full rollback. EG1-EG6 are met at their stated proof classes at `9e9c46fa`, and the candidate does not overclaim. The reviewer found **one undisclosed evidence-integrity gap** (low severity, mitigated) and confirms the four decisions in "Items outside this record" are real and open. The report says it is itself the "fresh independent read" the candidate still needs; it is not a closure decision.

### 1. Is each gate really met? Yes (all `VERIFIED` by direct re-derivation, per the report)

| Gate | Plan threshold | Independent re-derivation |
| --- | --- | --- |
| EG1 | Every section 8.3 row, precedence, no placeholders, numbering 0-16, pin matches, D1 base blob = O49's | `AGENTS.md` at `696a785a` = blob `f1002e1b` = O49's recorded blob; D4 re-run at `b6aff91d`: 21 hunks, 0 unexplained, numbering 0-16 in order, 0 placeholders, word-for-word set byte-identical, preamble byte-identical; D1 pin `d675750e...` equals the file hash; merge order proven (`696a785a` is an ancestor of `b6aff91d`; squash parent = `696a785a`) |
| EG2 | 17/17 redirects, adapter check passes, no adapter weakens | `.claude/CLAUDE.md` is pointer + tool triggers + redirect table (header row + sections 0-16 = 18 rows, 17/17); root `CLAUDE.md` = the two imports; `veridex-gate` lines 11/118 now name `AGENTS.md`; checker `--strict` PASS |
| EG3 | Zero diff lines outside listed fixes; 100% mapped; 100% classified | `d4-report.py` re-run in a clean worktree at `b6aff91d` reproduces byte-identical `carry-over-check.md` and `citation-audit.md` (the reviewer passed the full base SHA; the candidate's "base-label" remark described its own short-SHA run, and with the full SHA both files are exactly identical): 171 revised citations all classified (10 edited / 70 survive / 91 annotated), 118 unrevised; v1.5 blob `777d4768...` re-extracted from `6f63cc5c` |
| EG4 | Row cites by hash and commit; merge precedes D1; next free ID | O49's citations all reproduce: plan commit `ca3486d2`, plan blob `b280eafe...`, section 8.1 SHA-256 `4e7ddee2...` (extraction command reproduces it), `lf-wording.md` `2f436587...` (re-hashed, equal), D1 base blob `f1002e1b`; O49 appended after O48, merged before D1 |
| EG5 | Baseline passes; 9/9 failing mutations fail; wiring present | Checker PASS at `9e9c46fa`; 64 D6 test cases collected, 232 passed with the adapter suite; `ci.yml` step + pytest entry, classifier `plan` filter, CODEOWNERS entries all present; the reviewer's own 11-mutation battery behaved exactly per the plan's list (M1-M6/M9-M11 fail; M8 passes with a regenerated manifest = the stated visibility limit; forged-row and whole-row-pin attacks fail; look-alike Cyrillic fails; a new superseding row with a new wording file passes by design, as documented); merged D6 code is byte-identical to the reviewed `ad049350`, and `ad049350` to the final head adds only the two round-5 records |
| EG6 | Zero diff outside frozen hunks; 5/5 scenarios; checker passes/fails | `2e9e0036..cc09f9f7` = exactly 6 hunks, 20+/6-; the reviewer's own rebuild of `AGENTS.md` from the base plus the six `lf-wording-5.md` before-to-after blocks reproduces the merged file exactly; no `AGENTS.md` commit between `b6aff91d` and the base or after the merge; `lf-wording-5.md` hash = O50's `2868329f...`; pin `a2f22d61...` = file hash; O50's binding condition held (merge parent = `2e9e0036`; merged tree differs from reviewed `b27b8bb5` only by the two added round-3 records); O50 meets OD-11 (a)/(b)/(c); O50/O51 on `main`; markings recorded, records 7 and 16 open |

All five cited CI runs were verified via `gh` (per the report): `38221514913`, `38224598548`, `38385870938`, `38423518605`, `38465425948` are push runs on exactly the D5/D1/D7/D6/O53 merges, all success; the D6 merge run's "Validate the agent contract" and adapter steps succeeded.

### 2. Do the cited reviews say what the candidate claims? Yes, with one gap

Every REQUEST CHANGES/FAIL in the evidence directory is closed by a later APPROVE on a later head, or its PR was never merged (D7 first attempt #608, superseded): plan reviews 1-7 to APPROVE at 0.7.3 (review 8); 0.8.0-0.8.4 rounds to both APPROVE at 0.8.5; D5 RC/RC to APPROVE (round 3); D1 RC to APPROVE (round 2) plus security APPROVE; d7r RC/RC to security APPROVE, Tier 2 RC to both APPROVE at `b27b8bb5`; D6 five rounds all APPROVE WITH NON-MATERIAL FINDINGS, last bound to `ad049350` (plus the plan-0.8.6 dual verdicts). No stale evidence is relied on where a later record supersedes it.

**Finding F-1 (low severity, undisclosed):** the D1-D4 PR's final delta after the Tier 2 APPROVE at `ec3683a7` (merged as `b6aff91d`) changed more than review records: it reverted the `temporal-worker-service-plan.md:306` citation edit, reclassifying it edited to annotated, and regenerated `citation-audit.md` and `d4-report.py`. No independent review covers that delta, and neither the review records nor the closure candidate disclose it; the candidate's EG3 numbers (91/10/70) silently differ from what review 2 approved (90/11/70). Mitigations the reviewer verified: the change is conservative; the word-for-word set is untouched; the merged audit is deterministic and byte-reproducible from the merged state. The reviewer recommends disclosing the reclassification in the closure record or plan 0.8.7; no re-work needed.

Two disclosed nuances, both accurately reported by the candidate: D6 rounds 4-5 reviewers are independent of the iteration-4/5 deltas and the plan wording but share the model of the iterations 1-3 builder; and the D6 reviews before `e30745e0` are marked stale in the plan's own manifest rows.

### 3. Do the checks and the rollback hold up? Yes

Re-run at `9e9c46fa` in a clean worktree: `check-agent-contract.py` PASS, `check-build-phase-adapters.py --strict` PASS, both suites 232 passed, plan linters PASS. The rollback was re-exercised in plan section 14.2 order and reproduced the candidate's table exactly: revert D6 clean; revert D7 conflicts on the ledger exactly as described, resolved by keeping all rows (`AGENTS.md` = the `b6aff91d` text byte for byte, O50-O53 intact, adapter PASS); revert D1-D4 clean (`.claude/CLAUDE.md` blob = v1.5 `777d4768...`, `AGENTS.md` blob = `f1002e1b...`, adapter PASS, ledger diff vs `main` empty). `git grep -I "AGENTS.md §"` after rollback: 3 hits total, 2 outside evidence, both in the plan's own rollback text; none added after the D1 merge.

### 4. Does the candidate overclaim? No

It claims only `Verified` (static), says nothing proves agent behavior, lists accurate known limitations (unauthenticated owner quotations, `UNKNOWN` cluster state, scratch-only rollback, D4 not re-runnable post-D7), and correctly issues no verdict. Its structure carries every field the standard's section 12.1 scaffold requires, with verdict, UTC and approver honestly deferred.

### The four decisions in "Items outside this record" (the owner's, regardless of this review)

1. **Plan bookkeeping.** Real: section 13 Result cells, several section 16 rows and "Closure readiness" still read `PENDING`/`OPEN` at the PR head. The standard's closure rule ("Evidence Manifest is complete") is not satisfied until a plan revision (0.8.7) records the results and points at this record. Recommend approving that revision.
2. **D7 cut-off anchor.** Real: `cc09f9f7` is recorded nowhere but this candidate. The plan says the anchor is recorded "in the D7 review or a follow-up ledger row"; the closure record is strictly neither. Recommend a small follow-up ledger row naming the anchor.
3. **`review.md` naming deviation.** Real: the EG1/EG2 evidence column names a file that does not exist; the `d1-*` records are the equivalent. Cosmetic; fold the correction into plan 0.8.7.
4. **Residual authorization.** Section 15 rows are explicit, owned and dated; none is authorized by the candidate. Two are Major (branch protection requires 0 reviews; OD-3 interim rule). Three dates need attention soon: the review-independence row expires **2026-10-19** and the D1 to D7-window rows **2026-10-26**; the EG5 follow-ups are dated 2026-11-12 and 2027-01-31.

**Scope boundary (per the report):** the candidate file against plan 0.8.6 sections 13-16, standard sections 10 and 12.1, the cited evidence, live files, git history and live CI; not the contract wording itself, and not a closure decision.

**Recommended next step (per the report):** as owner, record a decision on the four items (at minimum: approve plan 0.8.7 bookkeeping and the anchor row, and re-date or act on the 2026-10-19 and 2026-10-26 residuals), then record the closure verdict and approver in the closure record.
