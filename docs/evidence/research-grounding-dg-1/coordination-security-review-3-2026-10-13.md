# Security-specialist review 3: standard 4.0.0 plan coordination

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (independent; did not author the change) |
| Model | claude-sonnet-5-5 (author: claude-opus-5-5) |
| Candidate SHA | `41c650691c722e04d6d2ed174bb04244844f01e9` (delta `c6245e83..41c65069`) |
| Date | 2026-10-13 |
| Verdict | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `41c65069`. The round-2 mediums are addressed in design. The reviewer asked that M1 and M2 become explicit EG1 criteria; the builder treats M1 and M2 (medium) as material |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged.

## Round-2 findings

| ID | Status |
| --- | --- |
| N1 | Fixed in design: a standing check in `check-build-phase-adapters.py`, the `AGENTS.md` gating sentence as a manifest required sentence, and an EG1 removal-plus-re-pin mutation. Residuals: M1, M2. |
| N2 | Fixed: the activation row is defined under the ledger-binding rule with exact text and the blob SHA. Residual: M1. |
| N3 | Fixed in design: verbatim retention, a recoverable Git ref, a removal mutation and the section 13.1 carve-out check. Residual: M3. |
| N4 | Fixed: the freeze record is committed before the candidate, with a fixed reconstruction command. Residual: M4. |
| N5 | Fixed in the D6 candidate `6d77f028`: CODEOWNERS and classifier entries are present (not yet on `main`). |
| N6 | Fixed: rebase means a new SHA; the quote is checked against the owner's own message; the multi-agent state is DOCUMENTED. Residual: M5. |

## Attacks on the new text

| ID | Severity | Finding | Attack | Required fix |
| --- | --- | --- | --- | --- |
| M1 | Medium | If the standing check only greps the ledger for the activation phrase, any row containing it passes, binding or not. | A non-binding row, prose outside the table, or an edit to an earlier row carries the phrase. The check goes green and the same PR flips Status to `ACTIVE`. | Parse the ledger table: one row only, the last row when added, the phrase in its decision cell, the cited blob being the activated `PROPOSED` text. EG1 mutations: phrase in an earlier row, phrase outside the table, wrong blob, duplicate rows. State that format cannot prove the owner typed the quote; CODEOWNERS and the reviewer's quote check remain the control. |
| M2 | Medium | The check, the gating sentence and its manifest entry can all be removed in the same PR that flips Status. | One PR deletes the standing check, the gating sentence and the manifest entry, then bumps the pins. CI passes. | The activation row must merge in an earlier commit than any gate removal, and the check verifies that the row is present at the merge base. A PR that both adds the row and removes the gate, or that edits the check together with a gate removal, fails. Add the combined-removal mutation to EG1. |
| M3 | Low | "Changes or removes" is judged by the builder; retained and new text can conflict. | A harness follows the weaker of two contradictory obligations. | EG1 includes a mechanical line comparison of 3.0.0 base against candidate, and a precedence rule: until activation, the retained 3.0.0 text controls. |
| M4 | Low | The byte-for-byte guarantee covers the pointer only; extra text can be declared as a D1 hunk (Tier A reviewed). | Not a bypass. | None; keep the statement. |
| M5 | Low | The multi-agent state is DOCUMENTED only, and first-merged-is-base is procedural. | A merge lands between approval and the D1 build. | Re-verify with `git grep` on current `main` before D1 starts and record the base SHA. |

## Checks run

- The full delta was read.
- `6d77f028` (D6 candidate) was read for CODEOWNERS, classifier and `ci.yml`.
- The activation-row definition was compared with the `AGENTS.md` ledger-binding rule (a)-(c).
- No script was executed.
