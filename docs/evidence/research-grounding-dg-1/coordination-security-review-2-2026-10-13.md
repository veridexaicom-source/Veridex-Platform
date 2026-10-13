# Security-specialist review 2: standard 4.0.0 plan coordination

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (independent; did not author the change) |
| Model | claude-sonnet-5-5 (author: claude-opus-5-5) |
| Candidate SHA | `c6245e836f0f1fa82d4f1a2223aaa7fd6aa50ae2` (delta `667e2da2..c6245e83`) |
| Date | 2026-10-13 |
| Verdict | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `c6245e83`. No bypass is opened by the text as written. The reviewer asked that N1 and N2 be fixed before owner approval; under this review's brief, N1-N3 (medium) are treated as material |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged.

## Round-1 findings

| ID | Status |
| --- | --- |
| R1 | Mostly fixed. Grounding Tier A reviewers read the hunk; the pointer is frozen by SHA-256; mechanical isolation is required. Residuals: N3, N4. |
| R2 | Partly fixed. A one-to-one manifest mapping is now required. CODEOWNERS and classifier coverage of the checker is not required by the grounding plan (N5). |
| R3 | Fixed as a gate: a protection or exception row is required before the D1 merge and again at activation. The single-account weakness remains a residual. |
| R4 | Fixed. |
| R5 | Fixed. |

## New findings

| ID | Severity | Location | Finding | Attack or failure scenario | Required fix |
| --- | --- | --- | --- | --- | --- |
| N1 | Medium | grounding mixed-version paragraph; EG1 | The gating sentences are protected only by the one-time EG1 mutation test. After that, only the whole-file pin guards the standard. | A later PR deletes the gating sentence and bumps the pin. CI passes, and activation happens without a ledger row. | Add a standing mechanical check: while no activation row exists, the standard must keep Status `PROPOSED` and its gating sentence, and `AGENTS.md` its matching sentence. |
| N2 | Medium | grounding D9; mixed-version paragraph | "The activation row" is undefined. | A loose row, or a chat message, is treated as activation by one harness but not by another. | The activation row must satisfy the `AGENTS.md` ledger-binding rule and name the exact activated SHA. The standing check keys off that row. |
| N3 | Medium | mixed-version paragraph | The merged `PROPOSED` text replaces 3.0.0 without requiring changed 3.0.0 obligations to stay stated. | A 4.0.0 hunk rewrites a 3.0.0 review or authorization obligation as 4.0.0-only. It is weakened at merge, before activation. | EG1: every 3.0.0 obligation that 4.0.0 changes is retained verbatim under the gate. Test it with a removal mutation. |
| N4 | Low | EG4 frozen pointer | No named script or command, and no requirement to commit the freeze record before the candidate. | A record written afterwards can be made to match the candidate. | Commit the freeze record and its hash before the candidate starts; name a fixed command the reviewer re-runs. |
| N5 | Low | grounding D1 | The checker, its test and the manifest are not stated as CODEOWNERS-covered and routed by the classifier. | A checker-only change weakens the guard without a pin change. | Require D6 (or D1) to add them, with a mutation test. |
| N6 | Low | grounding section 2 | The first-merged-is-base rule is procedural. The multi-agent D1 merge state is UNKNOWN. A Planner drafts the quote. | A stale review rides a re-bump, or a quote is fabricated or paraphrased. | A rebased candidate is a new SHA with stale reviews. Resolve the UNKNOWN. The reviewer checks the quote against the owner's actual message; a relayed quote does not qualify. |

## Checks run

- The full delta was read.
- The new wording was compared with the `AGENTS.md` ledger-binding rule (a)-(c), CODEOWNERS and the AC-1 D6 rows.
- No script was run; this is a plan review.
