# AC-1 D4: correction of one citation-audit label (line 306)

| Field | Value |
| --- | --- |
| Role | Builder record (2026-10-14) |
| Plan | `AGENT-CONTRACT-PLAN` revision 0.8.8 (`APPROVED`, `main` `819634f6`), deliverable D4 |
| Corrects | The reason given for one row of `docs/evidence/agent-contract-ac-1/citation-audit.md`: `docs/Engineering Documents/temporal-worker-service-plan.md`, line 306, section 12. The original file is not edited (plan D4 rollback: supersede with a new dated evidence file; the originals stay). |
| Binding basis | Ledger row O55 only (the owner-approved section 15 residual for this line). This file is not a decision and sets no gate term. |
| Proof class | `static` |
| Does not claim | An EG3 result, a closure verdict, a new classification value, or any change to the audit's counts. |

## The row and the error

`citation-audit.md` lists line 306 as `annotated`, reason "historical or immutable record" (`VERIFIED`: audit row 49 on `main`). That reason is wrong: the plan is `PROPOSED`, a live plan (`VERIFIED`: its status line on `main`).

## Correction

Plan 0.8.8 (evidence manifest row for `citation-audit.md`) already states that this line "should have been classed `meaning survives`", and that the `annotated` label points a reader to the weaker v1.5 meaning, which is why the exception is needed. This file records that correction on the evidence side, in the audit's own class vocabulary and with no new value:

| File | Line | Section | Class as published | Class as corrected | Note |
| --- | ---: | ---: | --- | --- | --- |
| `docs/Engineering Documents/temporal-worker-service-plan.md` | 306 | 12 | `annotated` | `meaning survives` (plan 0.8.8) | Also listed as the section 8.8 item 3 exception in ledger row O55. O55's terms control: severity Low; expiry "when that plan is next materially revised, or 2026-11-12"; closure phase "re-scaffold of the Temporal worker plan". |

Counts: the published audit is unchanged and still shows 91 annotated, 10 edited, 70 survive. With this correction the effective split is 90 annotated, 10 edited, 71 survive. The audit total of 171 is unchanged.

## Limits

- This file adds no requirement to O55 or to the plan. What can move EG3 is set by O55 and plan 0.8.8, not by this file.
- Not independently reviewed beyond the adversarial read of PR #626; other `annotated` rows that cite live plans may carry the same wrong reason and are not reviewed here (`UNKNOWN`).
- The owner's 2026-10-14 chat remarks about this line are not recorded as a decision here. Only O55 is (`DOCUMENTED`: plan 0.8.8 document control says the same of the "other chat" answer).
