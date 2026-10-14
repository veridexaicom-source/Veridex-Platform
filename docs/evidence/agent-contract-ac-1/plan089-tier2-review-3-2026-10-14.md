# Plan 0.8.9 Tier 2 review, round 3 (2026-10-14)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author); read-only |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author (Builder) | `claude-sonnet-5-5`; different model, separate session; independence tier 2 |
| Target identity | PR #630 (draft), `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT` |
| Reviewed commit | `ff5da133bf3bc693a6bd9282749957d3e061e757` (head); delta from `81ae56bdee64679c84da58bcae0d09fc0262664c`; base `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` |
| Date and UTC window | 2026-10-14, 13:39:52 to 13:45:27 UTC |

## Verdict

Result: **APPROVE WITH NON-MATERIAL FINDINGS**, for commit `ff5da133` only. There are no material findings. Correction 6 (S5) is worded honestly, but the owner's instruction can only be met fully by an owner decision (N-1). Any later commit that changes the plan needs a new review.

## Closure of the six owner-listed corrections

| # | Correction | Status | Evidence |
| --- | --- | --- | --- |
| 1 | Section 7.6 tells the O57 approval of 0.8.8 apart from draft 0.8.9 | Closed | The 7.6 row now says "approved in revision 0.8.8 and recorded in ledger row O57; revision 0.8.9 is a DRAFT ... its approval would not change this row". This is accurate. O57 on `main` records the approval of the 0.8.8 text. O57 does not name section 7.6 or `Verified` itself (see N-5). |
| 2 | Parent Approver cell says O57 is on `main` | Closed | The cell says "recorded by ledger row O57, which is on `main`". O57 is on `origin/main` and records the 0.8.8 approval at `819634f6` (#625). |
| 3 | #626 reviewer context and pending re-check | Closed, faithful | The notes and correction row quotes "a final re-check of this head is pending" exactly. It says the reviewers were subagents of the author's session and not the owner, and that this is not owner approval. It says the review-checklist item was left unticked and the PR merged. I checked all of this against the #626 body: the "reviewer used `docs/governance/review-checklist.md`" box is unticked, and the PR state is MERGED at `f0152477`. |
| 4 | 0.8.9 history entry: Closure Readiness rewrite and the correct PR for each file | Closed | (f) matches the Closure Readiness block: three rows are `PARTIAL`, and the results are approved in 0.8.8 and recorded in O57. `citation-audit-correction-2026-10-14.md` reached `main` in `f0152477` (#626). The Opus review and the notes file are only in #629 (OPEN; head `b9c0e7b9`, two files), and the notes file is not on `main`. |
| 5 | `plan088-security-review-1` not called byte-identical | Closed in the EG3 cell | That record says "I re-ran the D4 report myself". Its limitation says the re-run "checks that the reports reproduce and that the counts match". It never says "byte-identical" for D4, so the new narrower wording is what the record supports. The three records still listed as byte-identical do establish it: the Opus review ("Both ... are byte-identical (SHA-256 `9938d46f...`, `a484eb2b...`)"), `plan088-tier2-review-1` ("byte-identical (empty `git status`)") and `plan088-security-review-3` ("byte-i[dentical]", "output byte-identical"). Other places in the plan still generalise (N-2). |
| 6 | S5 disclosed "as a residual with its stated owner, mitigation and expiry" | Honest; the instruction is not met (N-1) | No section 15 row names or covers S5. Rows 13 (D6 removable, M12), 14 (hidden-text wrappers), 27 (no append-only ledger check, S3) and 28 (agent-written quotation, N3/S1) are about other gaps. Row 9 (D6 reads no ledger content beyond check 4) is the nearest, and it is not S5. The sentence "It is not a section 15 row, so this plan states no owner, mitigation or expiry for it" is true. |

## Findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| N-1 | No (owner decision) | VERIFIED | History 0.8.9; section 15 | The owner asked that S5 stay disclosed with an owner, a mitigation and an expiry. It was never a residual with those fields. At `81ae56bd` the plan did not mention gap S5 at all, and this head adds it to the history entry only. The instruction cannot be met without a section 15 row, and adding one is outside this correction set and would itself need authorization. | Owner chooses one: accept the history-only disclosure, or have a later revision add a section 15 row (owner, mitigation "independent review is the only check", expiry) and authorize it. |
| N-2 | No | VERIFIED | Section 16 `citation-audit.md` row (line 1139); closure-candidate-review-1 row (line 1166); history 0.8.8 (a) (line 323) | Correction 5 was applied to the EG3 cell only. Line 1139 still says "the 0.8.8 Tier 2 and security reviewers each re-ran the report ... with byte-identical output", which is text carried over from 0.8.8. Line 1166 says "the 0.8.8 reviewers re-ran the D4 report with byte-identical output". `plan088-tier2-review-2` and `-3` did not re-run it, and security-review-1 does not use the word. Line 323 is historical and can stay. | Next revision: align lines 1139 and 1166 with the EG3 cell wording. |
| N-3 | No | VERIFIED | PR #630 body | (a) "Files: the plan, plus the two round-1 review records" is out of date: the PR also carries the two round-2 records (5 files against `origin/main`). (b) "Gap S5 stays disclosed in the history entry" suggests the plan disclosed it before. It did not: this head adds it (see N-1). | Edit the PR body. |
| N-4 | No | VERIFIED | History 0.8.9 "Disclosed gap S5" vs line 244 "(S5)" | The ID S5 already means something else in this plan. Line 244 uses it for a plan083 security finding about LF-19 ADR coverage. The new sentence reuses the ID for the validator gap that came from `plan087-security-review-1`. A reader could mix the two up. | Qualify it, e.g. "gap S5 of `plan087-security-review-1`". |
| N-5 | No | VERIFIED | Section 7.6 row; Closure Readiness | O57's text does not mention section 7.6, maturity or `Verified`. It records the approval of the 0.8.8 plan text, which carries 7.6 `Verified` (static). "Recorded in ledger row O57" is therefore indirect, but not false. | Optional: "approved as part of the 0.8.8 text recorded by O57". |
| N-6 | No | VERIFIED | Parent Approver cell | Pre-existing text, not part of this delta. The 0.8.2 approval still reads "to be recorded by a superseding ledger row (D7)", and the closing parenthesis resolves only 0.8.6 and 0.8.7. The owner limited correction 2 to 0.8.8, so the author was right to leave it. | Later revision, if the owner wants it. |

## Scope check (VERIFIED)

- The delta `81ae56bd..ff5da133` on the plan touches only these: the parent Approver cell, the 0.8.9 history entry, the section 7.6 row, the EG3 Evidence cell (section 13; the Result cell is unchanged) and the notes and correction row in section 16.
- Nothing changed in sections 8 or 15, `AGENTS.md`, the ODs, the lf-wording files, the ledger or any gate Result.
- The whole PR against `origin/main` contains the plan plus the four plan089 review records, and nothing else.
- Both Document Control blocks are `DRAFT` at 0.8.9.
- Section 16 Result column, parsed by cell: 3 `PARTIAL`, 0 `PENDING`.
- Grep consistency: "to be recorded" for 0.8.8 appears only inside the history text that reports the fix, and "this revision" appears only in historical entries.
- Byte scan of the 23 added lines: no non-ASCII, no control characters, no trailing whitespace. `git diff --check` is clean.
- An untracked `plan089-security-review-3-2026-10-14.md` from another reviewer is in the worktree. I did not read it or touch it.

## Failure proof (what I attacked)

| Attack | Result |
| --- | --- |
| Read the 7.6 row alone: does it imply that 0.8.9 is approved or in force? | Failed to break: it names 0.8.8 and O57 and calls 0.8.9 a DRAFT. |
| Read the Approver cell alone: can O57 be read as approving 0.8.9? | Failed to break: O57 is tied to 0.8.8, and 0.8.9 is "not approved, not reviewed at this head". |
| Check the "pending re-check" quote and the unticked item against the #626 body | Failed to break: exact quote; checkbox unticked; merged. |
| Check whether each of the four D4 re-run records supports "byte-identical" | Three support it. Security-review-1 supports only "reproduce, counts match", which matches the new wording. Stale generalisations remain elsewhere (N-2). |
| Look for any section 15 row that covers S5 so that the "not a section 15 row" claim is false | Failed: no row covers S5, so the claim is true (N-1). |
| Check every PR body claim line by line | Two are inaccurate (N-3); the rest are true. |
| Look for unlisted changes in the delta | None found. |

## Commands

`date -u`; `git -C <wt> fetch|rev-parse|status|diff --stat|diff 81ae56bd ff5da133|diff origin/main...ff5da133|diff --word-diff|diff --check|show <rev>:<path>|log -- <correction file>|cat-file -e`; `gh pr view 630|626|629 --json body,state,files,headRefOid,mergeCommit`; `grep` on the plan for `this revision`, `to be recorded`, `byte-identical`, `PARTIAL`, `S5`, and on the review records for D4 and byte-identity wording; a Python parse of the section 16 Result cells; `python scripts/check-agent-contract.py` (passed), `scripts/check-build-phase-adapters.py --strict` (rc 0), `scripts/lint-plan-template.py` (passed), `scripts/lint-plan-integrity.py` (passed) on the plan, `scripts/lint-pr-governance.py --root . <PR body>` (passed); `pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` (250 passed).

## Scope boundary and limitations

- Included: the plan delta `81ae56bd..ff5da133`, a check of the whole PR's scope against `origin/main`, the PR body, and the cited records and ledger rows.
- Excluded: the security-specialist pass (a separate review), and any re-run of the D4 report. I did not re-run it. Correction 5 is about what the records say, and I checked their text.
- Limitation: the passing validators do not prove the plan's wording. They do not read Status, Result values, approval text or cited IDs (gap S5). The wording checks above are reading checks by this reviewer.
- Limitation: my model id is a self-report. I cannot see the owner's chat.
