# Plan 0.9.3 Tier 2 review, round 1 (2026-10-16)

Append-only. Independent Tier 2 adversarial review of `AGENT-CONTRACT-PLAN` revision 0.9.3.

| Field | Value |
| --- | --- |
| Reviewed head | `29489717` (branch `docs/ac1-plan-0-9-3-bookkeeping`, base `origin/main` `5578b864`) |
| Reviewer | Subagent spawned by the Builder with model override `opus`; self-reported `claude-opus-5-5` (identity not authenticated) |
| Builder | `claude-sonnet-5-5` (self-reported) |
| Independence | Different model from the Builder; fresh context; read-only; Builder's conclusions were given as claims to attack |
| Verdict | REQUEST CHANGES |
| Files modified by the reviewer | none |

The text below is the reviewer's report, condensed only in the "checked and clean" list. Line numbers refer to the plan file at the reviewed head.

## Findings

**M-1 (material, VERIFIED).** Closure Readiness still says EG3 is `PENDING` in the present tense, at lines 1171 (Mandatory Exit Gates) and 1176 (Conflict of evidence), while line 1177 reads `READY_FOR_CLOSURE` and the EG3 Result cell says `PASS`. History item (c) claims the block was updated, which is only partly true. Line 1171 also still said "no ledger row supersedes O58's approval", stale against O62 item (4). Fix: state EG3 is `PASS` by O62 for 0.9.2 at `8a08e61d`, label the 0.9.2 wording historical, and add that O62 item (4) superseded O58's EG3 statement in part.

**M-2 (material, VERIFIED).** The new section 16 row overstated review coverage of the closure record. B-1 to B-5 come from `closure-candidate-tier2-review-opus-2026-10-14.md`, which covered #628 only at head `8889647a` on 2026-10-14 and only as a secondary subject (factual accuracy). The merged text was finalized on 2026-10-16 by a `z-ai/glm-5.3` session, the same self-reported model as the EG3 run-record reviewer (whose interest is disclosed). `gh pr view 628` shows 0 reviews and there is no review file for it. Fix: say where B-1 to B-5 came from and that the dispositions are not independently reviewed; use blob `a9ceb5e126ca2389c17553b4448acc84191172c0` in the immutable-ID cell.

**N-1 (non-material, VERIFIED).** The history said the section 8.1 SHA-256 is "recorded by O50 to O62". Only O50, O51, O54, O57, O58, O60 and O61 contain it. The hash itself is unchanged (recomputed with the plan's own extraction command on base and branch).

**N-2 (non-material, VERIFIED).** The history said O62 item (6) "requires" this change; it permits it ("change only in a later revision").

**N-3 (non-material, VERIFIED).** "Revision 0.9.3 sets this Result" and "from revision 0.9.3" overstate: O62 set `PASS` for revision 0.9.2, and an unapproved DRAFT sets nothing. Line 627 also said "earlier wording kept: yes (static)" where the original was "Yes (static)", and "in this draft the effective maturity is `Coded`" read as if it described 0.9.3.

**N-4 (non-material, VERIFIED).** The closure verdict line omitted the record's Verdict UTC (2026-10-14T10:12Z); the standard says the field is copied from the closure record, never inferred.

**N-5 (non-material, VERIFIED).** The capability row's Evidence cell still cited only the candidate record; the Evidence Manifest bullet gave no complete/incomplete value and still called the candidate row "resolved only by an accepted closure record" although that record now exists. The closure record mentions the EG3 run record only in prose, not as a manifest table row; acceptable under the EG3 cell but loose.

**N-6 (non-material, informational, VERIFIED).** Plan Status `DRAFT` after closure is disclosed and is the owner's decision. `READY_FOR_CLOSURE` is the highest Readiness value the standard allows.

## Checked and clean

- Section 8 and section 15 (row 37 included) byte-identical on base and branch; all EG1 to EG6 columns except Result byte-identical; only this file touched; no `AGENTS.md` change.
- The 0.9.2 EG3 Result text is an exact suffix of the new cell.
- The O61 Approver quote is byte-identical to O61's controlling message (typos included); the O62 item (6) quote is verbatim. The plan drops O61's "(as relayed to the Builder)" qualifier.
- SHAs, PR numbers and times verified against git and `gh pr view` (#642 `2eca1973`, #645 `1c126637`, #647 `0508ac3b` merged 2026-10-16T17:38:40Z, #628 `5578b864`; plan blob `1d88227c` identical at `2eca1973`, `8a08e61d`, `5578b864`).
- Verdict `PASS`, effective time and approver match the closure record (subject to N-4).
- `git diff --name-only 8a08e61d 5578b864` with the EG3 excludes prints only `scripts/lint-provider-drift.py` (#648); the history correctly says #648 is not reviewed.
- Section 16 rows have 14 columns; no control bytes or CRLF.
- `lint-plan-integrity.py`, `lint-plan-template.py` and `check-agent-contract.py` exit 0 under `python -I` on a `git archive` extract of the branch.

## Disposition by the Builder

All of M-1, M-2 and N-1 to N-5 were applied in the next commit on the same branch. N-6 is unchanged by design (owner decision). A fresh review round at the new head is required before the owner is asked to approve; this record does not approve anything.
