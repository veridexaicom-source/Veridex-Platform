# AC-1 D4: correction of one citation-audit label (line 306)

| Field | Value |
| --- | --- |
| Role | Builder record (2026-10-14) |
| Plan | `AGENT-CONTRACT-PLAN` revision 0.8.7, approved by ledger row O54; exception approved by ledger row O55 |
| Corrects | One row of `docs/evidence/agent-contract-ac-1/citation-audit.md` (`temporal-worker-service-plan.md`, line 306, section 12). The original file is not edited. |
| Proof class | `static` |
| Does not claim | EG3 `PASS`, a closure verdict, or any other correction. EG3 stays `PENDING` (O55). |

## The row

`citation-audit.md` classifies `docs/Engineering Documents/temporal-worker-service-plan.md` line 306 as `annotated`, reason "historical or immutable record". That reason is wrong for this file. The plan is `PROPOSED`, a live plan, not a historical record (plan section 15 and finding F-1 in the closure candidate say the same).

## Corrected classification

| File | Line | Section | Class | Reason |
| --- | ---: | ---: | --- | --- |
| `docs/Engineering Documents/temporal-worker-service-plan.md` | 306 | 12 | `exception` | Live `PROPOSED` plan, left unedited because any edit makes `scripts/lint-plan-template.py` fail (the plan lacks the canonical scaffold). The v1.5 meaning of "CLAUDE.md §12" (authorization from the user) is weaker than the v2.0 meaning (the owner's own interactive message, `AGENTS.md` sections 12 and 16). The owner-approved exception is ledger row O55 (terms: severity Low; expiry when that plan is next materially revised, or 2026-11-12; closure phase "re-scaffold of the Temporal worker plan"). |

The EG3 counts are unchanged by this file (91 annotated, 10 edited, 70 survive); one of the 91 annotated rows is reclassified here as an approved exception.

## Owner approval of the terms

The owner's interactive message of 2026-10-14: "I approve the EG3 exception for temporal-worker-service-plan.md:306 with conditions 1–3". The conditions were stated by the Builder in the preceding reply: (1) the exception covers that line only; (2) it ends when that plan is next materially revised or replaced, and the citation is then fixed under the canonical scaffold; (3) this dated evidence file corrects the label while the original stays. Conditions 1 and 2 are the terms already recorded in O55 (expiry there is "when that plan is next materially revised, or 2026-11-12"); this file delivers condition 3.

## Limits

- Other `annotated` rows that cite live plans may carry the same label. This record does not review them.
- Nothing here has been independently reviewed. A later plan revision that cites O55 and this file, and is itself independently reviewed, is the only path that can move EG3.
