# Security-specialist review 1: standard 4.0.0 plan coordination

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (independent; did not author the change) |
| Model id | claude-sonnet-5-5 (author of the change: claude-opus-5-5) |
| Candidate SHA | `667e2da280187b136cdc55e512a3dbdd3220d7b2` (branch `docs/standard-4-plan-coordination`; diff against `015e7fb8`) |
| Date | 2026-10-13 |
| Scope | `docs/capability-specification-method-plan.md` 1.3.0 and `docs/context7-doc-grounding-plan.md` 0.6.0, read-only. No credentials, cluster, GitHub settings or tenant data were touched. |
| Verdict | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `667e2da2`. The reviewer asked that R1 and R2 be fixed before owner approval. Under this review's brief, a medium finding is material, so the builder treats R1 and R2 as material. |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged.

## What the revision does well

- Chat decisions are not binding until they are recorded as ledger rows under the `AGENTS.md` ledger-binding rule. Decoupling the two plans also needs a recorded decision.
- Grounding deliverable 1 owns the single bump of the `STANDARD_SHA256` and `AGENTS_SHA256` pins. The capability plan excludes pin, version, status and document-control changes.
- The pointer hunk cannot justify a version increment.
- Any byte change to the standard after the pointer review is a stale verdict.
- 4.0.0 is not active before the grounding plan's activation decision.
- `AGENT-CONTRACT-PLAN` deliverable 6 is a precondition. It is verified absent on `main`, and `AGENTS.md` keeps its whole-file pin until it lands.

## Findings

| ID | Severity | Location | Finding | Attack or failure scenario | Required fix |
| --- | --- | --- | --- | --- | --- |
| R1 | Medium | grounding EG1 and deliverable 1 rows; capability deliverable 3 row and CS-3 | The pointer hunk is the only part of a Tier A file removed from the Tier A review. It is reviewed at Tier C with a Tier 1+ reviewer, and "hunk isolation" is a procedure claim, not a mechanical check. | A hunk that looks like a pointer but carries extra normative wording, or alters adjacent text, is reviewed only at the lowest tier and then activated with 4.0.0. | The grounding Tier 2 and security reviewers also read the pointer hunk. Freeze the pointer text by hash before the candidate is built. Add a mechanical check that the diff touches only the declared range. Raise the hunk's tier or justify Tier C. |
| R2 | Medium | grounding deliverable 1 row and section 2 | Deliverable 1 edits the contract manifest in the same change as the `AGENTS.md` text the checker verifies, so whoever writes both satisfies the checker. There is no separate review of the manifest delta. | A weaker sentence plus a matching manifest edit passes the checker and the pin. The only barrier is reviewer diligence. | EG1 reviewers confirm every manifest change maps one-to-one to a reviewed `AGENTS.md` change, and that no entry for unchanged text moved. D6 adds CODEOWNERS entries for the checker and its test. |
| R3 | Medium (carried from S7) | `.github/CODEOWNERS`; grounding EG3 and risk rows | Independence depends on out-of-band exact-SHA review. CODEOWNERS names one account, and code-owner review is off. The combined candidate concentrates more governance change into one merge. | The same single account can author and merge the candidate. | The 4.0.0 candidate may not merge until a ledger row records verified protection or a scoped exception naming the exact candidate SHA. |
| R4 | Low | grounding section 2 | The D6 precondition is not tied to a gate, and nothing covers a waiver. | A later revision or a chat message drops it, and `AGENTS.md` is guarded only by the pin during a larger rewrite. | Deliverable 1 may not start without D6 merged. A waiver needs a ledger row, never chat. |
| R5 | Low | capability CS-3 and the grounding precondition | Each plan requires the other to be "approved at a revision" with no tiebreaker for revision drift. | Revisions drift and each plan treats the other's text as satisfied. | Name both exact plan revisions (blob or SHA) in the candidate review record. A revision change after approval is a new review. |
| R6 | Info | both plans | Earlier security findings S1 to S6 concern the event-chain design, which this diff does not touch. | Not applicable. | They remain EG2 and EG3 obligations. |

## Prior findings status

- S7 is still open (see R3).
- S1 to S6 are unchanged and open.
- No prior finding was made worse.

## Checks run

- Full diff `015e7fb8..667e2da2`.
- The `AGENTS.md` Governing Decisions ledger-binding rule, compared with the plans' wording. They agree.
- `.github/CODEOWNERS`: `scripts/check-agent-contract.py` and its test are not listed.
- Pin logic in `scripts/check-build-phase-adapters.py`: a pin bump lets any bytes pass, so review is the only control over the bytes.
- `scripts/check-agent-contract.py` is absent from `scripts/` and from `ci.yml`.
- No attack was executed; this is a plan review.
