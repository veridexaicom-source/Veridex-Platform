# Build review, Reviewer, first full-context pass: PR 754 (v0.15 build step)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.5), a fresh subagent session separate from the builder; it did not read the Security Reviewer's output |
| Pass | First full-context |
| Head reviewed | `c319151e4c46326e61fdc599c25c0e8c4bc7975e` (confirmed by the reviewer in its own worktree) |
| Tier | A (verdict path, release path, trusted-storage gate) |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-25 |
| Verdict | **CHANGE_REQUEST**: three medium findings, each fixable in text |

Recorded by the builder from the reviewer's report; wording condensed, IDs, severities, locations and scenarios unchanged.

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| BR1 | medium | access model (scan exceptions) | The annex and plan Section 11 say tenant admins cannot read or create entries, unconditionally; the access model says "tenant admins without the role". A tenant admin given the role may create entries under D96 but not under the plan: a weakened rule and two records that disagree. | Restore the annex wording, with or without the role. |
| BR2 | medium | architecture release rule, access-model row 22, plan D107, EG69, EG74 | OD-4b matches an entry on tenant, level and hash only, not on every detection name, the ruleset floor or a current verdict. Hash H allowlisted for signature A; a later ruleset also finds B; the entry still serves, releasing a true positive. D107, EG69 and invariant 4 do not mention OD-4b; EG74 has no case for an entry used above Internal or a holder without clearance. | State the match rule; add OD-4b to D107 and EG69; EG74 cases through the specification owner. |
| BR3 | medium | builder deviation 3, plan D107 | Annex 2.4 requires hash-chained custody records; without the D52 dependency D107 can reach Verified before any hash chain exists, and no gate checks the chaining. | Name the chain requirement in D107 and gate it, or tie D107 Verified to D52. |
| BR4 | low | evidence file, IS-0 reading | EG5 and EG63 pass only because the script does not check the status of D6 and D96, which are now `PROPOSED`. | Say so. |
| BR5 | low | plan Approvers row, maturity table | Still say the amended records were approved and "Specified (approved)". | Note that the v0.15 amendments await approval. |
| BR6 | low | plan D107, D110, D113, EG78 | The `ASSUMED` labels of the annex are dropped. | Restore them (OD-2). |
| BR7 | low | plan Section 11, invariant 4, D107 | "Never issued to the uploader of a document with that hash" mixes up holding the role with acting on one document; invariant 4 and D107 omit "not the uploader". | Match the access model: no holder acts on a document or hash they uploaded. |
| BR8 | low | plan D95, closure manifest row, IS-3 and IS-8 | D95 and the closure row omit D106 to D114; EG27 and EG62 require every row Verified, which the reserved EG73 and deferred D114 cannot meet. | Extend D95 and the manifest; exclude reserved and deferred rows from EG27 and EG62. |
| BR9 | low | failure matrix F-68, sandbox design | F-68 names EG74, which has no journal-failure case; the sandbox Deliverables row lacks D108 and D111; the sandbox result order omits `reconciliation_required` after exhaustion. | Align the text. |
| BR10 | info | access model | Writing releases to the journal goes beyond annex section 1; stricter, not weaker. | Note it. |

## Attacks that found nothing

The annex is byte-identical to `c296119d`; every item of annex section 9 is applied; phase assignments match; EG75 to EG77 match the annex word for word; amended protected gates keep their assertions and thresholds; the protected list includes EG76 (O134); the O135 conditions are met in the text; OD-4b is limited to Public and Internal; OD-1 to OD-3 and the O136 and O137 expiries match; statuses are `PROPOSED`; counts agree (90 threats, 24 boundaries, 62 rows); deviations 1 to 3 are required by the plan-integrity check and deviation 4 is harmless; the reviewer's own IS-0 run matched the evidence; both plan linters pass.

## Not checked

CI status; the PR description and approval quote; files named "security" in this folder (independence); untouched phase-file sections; whether the "every deliverable needs a gate" rule exists (not tested directly).
