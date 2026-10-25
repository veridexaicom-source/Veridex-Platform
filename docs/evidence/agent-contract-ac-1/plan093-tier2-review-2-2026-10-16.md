# Plan 0.9.3 Tier 2 review, round 2 (2026-10-16)

Append-only. Independent Tier 2 adversarial review, round 2, of `AGENT-CONTRACT-PLAN` revision 0.9.3.

| Field | Value |
| --- | --- |
| Reviewed head | `9bbf9935` (previous reviewed head `29489717`; base `origin/main` `5578b864`) |
| Reviewer | Subagent with model override `opus`; self-reported `claude-opus-5-5` (not authenticated); Builder `claude-sonnet-5-5` |
| Verdict | REQUEST CHANGES (one material finding) |

Condensed from the reviewer's report. All findings VERIFIED by the reviewer unless stated.

- **R2-M1 (material).** The round-1 security record described the #648 attack using the literal strings the provider-drift linter blocks (3 errors at its line 19); only the unreviewed #648 exemption hid them, so the history's "two findings today" was false at that head. With the marker moved aside the linter exited 1 with 5 errors (2 in the EG3 run record at lines 2545 and 2552, 3 in the new record). Fix: reword the record without the literal strings and re-run without the marker; it should show exactly the 2 run-record errors.
- **R2-N1.** Line 1172 still said, in the present tense, that EG3 "is `PENDING`" in revisions 0.9.1 and 0.9.2.
- **R2-N2.** "Accepted by the merge of #628" overclaims slightly: 0 reviews, merged by the shared account `veridexaicom-source` (the inference that the owner accepted is `ASSUMED`).
- **R2-N3.** The 0.9.2 approval quote dropped O61's qualifier "relayed to the Builder", which the 0.9.1 entry keeps.
- **R2-N4.** The closure record does not use the word "removal" or the check name; those come from the PR #647 comment.

## Round-1 findings, checked independently by the reviewer (all fixed in the text)

Tier 2 M-1, M-2 and N-1 to N-5, and security M-1 and N-1 to N-4, were each confirmed fixed or disclosed (lines 1171 and 1176 now say `PASS` by O62; the section 16 row names the source of B-1 to B-5; the 8.1 hash appears only in O50, O51, O54, O57, O58, O60 and O61; Verdict UTC copied; and so on).

## Clean (reviewer)

Section 8 and section 15 byte-identical to base; EG1, EG2, EG4 to EG6 unchanged; in EG3 only the Result column changed and the 0.9.2 Result text is an exact suffix; 14 columns in every section 16 row; no CR, control, zero-width or BOM characters; SHAs and PR merge facts match `gh` and git; the O62 condition (6) diff to `0508ac3b` prints nothing; no overclaim; `lint-plan-integrity.py`, `lint-plan-template.py` and `check-agent-contract.py` exit 0.

## Disposition by the Builder

R2-M1 and R2-N1 to R2-N4 were applied in commit `172bb002` and the commit after it. Verified by running `lint-provider-drift.py` with the marker removed: exactly the 2 run-record errors. This record approves nothing.
