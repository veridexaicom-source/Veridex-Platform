# Security review: DOC-GROUNDING-PLAN 0.8.1 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Security-specialist plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `8e2f63918fbba9ac6c5450a0e85e7c1602078453` (base `d9f079619ef58be82716dd6a4461abaad5fdd14f`) |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to `8e2f6391`: two high and two medium findings |

Recorded by the builder from the reviewer's returned report. The wording is condensed; the findings, severities and verdict are unchanged. The "Addressed in 0.8.2" column was added by the builder. The review covers plan text only: no edits, commits, comments or credentials.

## Findings

| ID | Severity | Finding | Addressed in 0.8.2 |
| --- | --- | --- | --- |
| SR1 | high | The CI rule found its heading and table by text search with fence handling left open, so it could read a different document-control table or ledger row than the rendered page shows (decoy table in a four-backtick block; trailing space on the heading with a decoy closed by a fence line CommonMark does not accept; forged row in a code block under the ledger heading). | The rule reads by position: the standard's first `## ` line must equal `## Document control` exactly, no fence or `<` line before it and no second equal line; the ledger may contain no fence line. Each attack is a required failing mutation. |
| SR2 | high | The gating sentence named no particular row and the rule accepted any version 4.0.0 or later with its own row, so an owner row activating 4.1.0 for another plan would turn section 22 on before D2 to D8 exist. | The activation row must read `Activates VERIDEX-PLAN-STANDARD <version> section 22 (DOC-GROUNDING-DG-2)`; the gating sentence names section 22 and the packet; other version bumps are a `CHANGE_REQUEST`; a later `PROPOSED` version leaves the last activated state in force. |
| SR3 | medium | "Section 22 controls where it differs" made insert-only true of the text but not of the meaning: a section 22 sentence could override maturity, lifecycle, closure, review caps or authorization after activation. | Precedence is limited to the listed topics; section 22 states it does not change those rules; the EG1 override inventory maps every modified rule to a planned obligation. |
| SR4 | medium | The insert-only command passes on binary output (`-diff` attribute or NUL byte), cannot see a line inserted inside a paragraph, and does not pin where the pointer hunk and the `AGENTS.md` paragraph sit. | `--text --no-ext-diff --no-textconv`; no `Binary files` line; no `.gitattributes` change; whole-paragraph blocks; section 22 one block at end of file; anchors recorded in EG1. |
| SR5 | low | "Right form" claimed more than the rule checks (row not last, earlier row edited, reused ID, Decided-by cell). | Residual restated exactly in section 15; the matching row's ID must be unique. |
| SR6 | low | Version 3.9.9 `ACTIVE` without a row passes (the recorded off switch), and SR1 reaches it without touching Version. | Closed by a rule step (decision point 3: owner may drop it); residual lowered to Low. |
| SR7 | low | Before activation, section 22 cannot override section 13.1; a builder may read 13.1 literally. | Already covered by N1 of the Tier 2 delta review: section 13.1 stands, 4.0.0 is in force from the D1 merge with inert obligations. |
| SR8 | low | Branch protection (0 approvals, one account that is also the only CODEOWNER): the owner's merge is procedural, not technical. | Settings recorded with date in section 15; the control is stated as procedural. |
| SR9 | low | After activation a ledger edit that splits the table, adds an earlier heading or leaves a fence in prose wedges every plan-route pull request. | Mutations added and a fix-forward path written (non-row text only). |
| SR10 | info | "First backtick token" lets a Status cell such as `ACTIVE (`PROPOSED` ...)` read as `PROPOSED`. | The Status cell must start with its token. |
| SR11 | info | The re-flip residual's Medium rating rests on "the owner's own merge", which is procedural. | Section 15 wording points at SR8; decision point 2 unchanged. |

## Attacks the reviewer ran (prototype, against `d9f07961`)

A1, A4, A18, A19 and A21 bypassed the 0.8.1-literal reading and are now required failing mutations. A5, A6, A7, A10 and A11 are covered by SR10, SR5, SR2 and SR6. A8 and A9 wedge the rule and are recoverable by a forward pull request (SR9). A2, A3, A12 to A17 and A20 failed closed. A re-flip after withdrawal and a rewrite of the rule inside its own pull request are confirmed and already recorded in section 15. No path to a false `ACTIVE` through the non-strict merge race was found.

## Facts verified by the reviewer

- O52 is implemented as the owner worded it: insert-only 4.0.0, merges `PROPOSED`, one rule requiring a row for `ACTIVE`.
- DG-1 security findings S1 to S7 are still carried in the plan.
- A new last `## 22.` section does not disturb the adapter checker's section lookups provided it repeats no `## 5.` to `## 8.` heading and no maturity-state bullet.
- The contract-integrity check accepts only sections 0 to 16, so the `AGENTS.md` paragraph must sit inside the existing preamble section.
- Branch protection on `main` (read-only): 0 required approvals, `strict` false, code-owner review off, last-push approval off, `enforce_admins` on, 9 required checks.
- No secret-pattern match in the added evidence files.
