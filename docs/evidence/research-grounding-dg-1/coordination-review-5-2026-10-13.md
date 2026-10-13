# Round-5 reviews: standard 4.0.0 plan coordination (Tier 2 and security), final at the builder cap

Recorded by the builder from the two reviewers' returned reports. The wording is condensed and the findings and verdicts are unchanged.

- **Candidate:** `ddd2e9e6ee7cb496b2bfcdbdb83d0cf2e9bdf978` (delta `0c8f2668..ddd2e9e6`), dated 2026-10-13.
- **Models:** both reviewers claude-sonnet-5-5; author claude-opus-5-5.
- **Builder cap:** this was builder iteration 5 of 5 (Tier A cap). No further builder iteration is made without the owner's direction. Open findings are listed for the owner below.

## Tier 2 review 5

**Verdict: APPROVE WITH NON-MATERIAL FINDINGS**, bound to `ddd2e9e6`. No medium-or-higher finding remains.

Round-4 disposition: P1 to P4 are fixed. The standing check is written once and never edited at activation. The row cites the reviewed `PROPOSED` blob. D9 is the row only and D10 is the gate removal, each with its own gate.

| ID | Severity | Finding |
| --- | --- | --- |
| L1 | low | A pull request in the window between the D9 row and D10 that edits the standard without removing the gate fits none of the three modes cleanly. Define the modes by whether the gate is present, and keep the Annex R and Status checks until it is gone. |
| L2 | low | Section 14.2 still says the check is "returned to its pre-activation form", but the check is mode-driven. A revert returns the mode, not the code. |
| L3 | low | D10's paths change the checker's pin values, while its mutation forbids "a checker edit". Say the mutation targets anything other than the two pin values. |
| L4 | low | The round-3 and round-4 review records have no Evidence Manifest rows. |
| L5 | low | EG10's 7-day deadline has no stated remedy. |
| L6 | info | The D1 row's summary of the standing check is incomplete; point it to section 12. |

## Security review 5

**Verdict: APPROVE WITH NON-MATERIAL FINDINGS**, bound to `ddd2e9e6`. No path to early activation or silent weakening that review would not also have to miss. Q1 and Q2 should be written into the D1 specification and the EG1 mutation list at build time; the reviewer states neither blocks plan approval.

Round-4 disposition: P1 to P7 are fixed. Residuals: Q1 to Q4.

| ID | Severity | Finding | Fix proposed by the reviewer |
| --- | --- | --- | --- |
| Q1 | Medium | In before-activation mode, nothing mechanical stops the row pull request from also weakening the check. | While the gate is present, a pull request adding the activation phrase may change only the ledger. Add the mutation "row plus check edit". |
| Q2 | Medium | The modes do not cover a superseded activation row or a reverted D10 (row present, gate present). | Derive the mode only from the merge base. Activated means a validated, non-superseded row and no gate at the base. Default deny on partial gate changes. Add mutations for a superseded row, a reverted D10 and a partial gate change. |
| Q3 | Low | The `AGENTS.md` text that goes live is bound to the merge base, not to the row. | The row also cites the `AGENTS.md` blob or the manifest hash. |
| Q4 | Low | The Annex R pin sits in the check, which a pull request can change together with the annex. | Derive the annex bytes from the immutable 3.0.0 Git ref, or require a ledger row for a pin change. |
| Q5 | Low | The 7-day deadline is not machine-enforced. | A scheduled check or alert. |

Accepted residuals carried forward:

- Format cannot prove the owner typed the quoted message.
- CODEOWNERS is advisory while code-owner review is off.
- The original security review's S1 to S6 remain DG-1 design items.

## Disposition at the cap (builder)

Nothing is fixed after iteration 5. Every finding above is open and goes to the owner, who either:

- (a) accepts them as residuals, with Q1 and Q2 written into the deliverable-1 specification and EG1 mutation list when that deliverable is expanded; or
- (b) directs a further plan revision, which starts a new review count under the standard's Section 9.

## Checks run by the reviewers

- Both plan linters passed.
- `check-build-phase-adapters.py --strict` passed.
- The full delta was read.
- No script was executed.
