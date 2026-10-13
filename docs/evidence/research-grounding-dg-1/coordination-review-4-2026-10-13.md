# Round-4 reviews: standard 4.0.0 plan coordination (Tier 2 and security)

Recorded by the builder from the two reviewers' returned reports. The wording is condensed and the findings and verdicts are unchanged. Both reviews bind to candidate `0c8f2668b49606d3c8a679afd301bb4c613f9c02` (delta `41c65069..0c8f2668`), dated 2026-10-13. Both reviewers ran on claude-sonnet-5-5; the author ran on claude-opus-5-5.

## Tier 2 review 4

**Verdict: REQUEST CHANGES**, bound to `0c8f2668`. Two medium findings, both contradictions inside the D9 and activation-row text.

Round-3 disposition:

- M1, L1, L2, L3, L4 and L5 are fixed.
- M2 is partly fixed (see P1 and P2 below).
- Annex R was checked against the adapter checker and the scaffold reading and fits both.

| ID | Severity | Finding | Required fix |
| --- | --- | --- | --- |
| P1 | medium | Section 12 forbids changing the standing check, its tests or the gating-sentence manifest entry together with a gate removal, yet D9's second pull request does exactly that. The standing check would reject D9, and the EG1 mutation list clashes too. | Split the pull requests further, or let the check allow exactly one enumerated post-activation change, and align section 12, D9 and EG1. |
| P2 | medium | The row must cite "the blob SHA of the activated standard" and that blob must hold the `PROPOSED` text. The activated file does not exist when the row merges. | Say which blob is cited (the reviewed `PROPOSED` blob), and limit the second pull request to the listed gate-removal hunks. |
| P3 | low | D9 has two pull requests and two owners, which weakens the one-rollback-boundary claim. | Split D9 into two deliverables, or state the boundary. |
| P4 | low | EG9 does not require the gate removal to merge or a post-removal `--strict` pass. | Add both to the threshold. |

## Security review 4

**Verdict: APPROVE WITH NON-MATERIAL FINDINGS**, bound to `0c8f2668`. No early-activation path is opened. The reviewer recommends closing P1-P3 before owner approval, and the builder treats those mediums as material.

Round-3 disposition:

- M1 is fixed in design (residuals P1 and P4).
- M2 is partly fixed (P2 and P3).
- M3 is fixed in design (residual P3).
- M4 is accepted.
- M5 is fixed.

| ID | Severity | Finding | Attack | Required fix |
| --- | --- | --- | --- | --- |
| P1 | Medium | Nothing ties the post-activation standard to the activated blob. | The second pull request also edits an obligation, and the check passes because the row is at the merge base. | In the gate-removal pull request, permit only the Status line, the gating sentence and Annex R removal relative to the cited blob, and the same for `AGENTS.md`. Add a mutation. |
| P2 | Medium | The same-PR prohibition contradicts D9's second pull request, and a builder-invented exception could reopen the forged-phrase hole. | A loose exception, such as "allowed if any row has the phrase". | The check carries its post-activation mode from the start and is never edited at activation. Add mutations. |
| P3 | Medium | Annex R controls until activation but is not pinned after merge. | A later pull request edits Annex R with a pin bump and weakens an obligation. | The standing check pins Annex R by hash before activation. Add a one-word-edit mutation. |
| P4 | Low | A shallow clone or a missing merge base could fail open. | A direct push or shallow fetch. | Fail closed, and on a push to `main` use the before-SHA as the base. |
| P5 | Low | The state between the two pull requests is unstated and unbounded. | Harnesses read the mixed state differently. | State that obligations are in force from the row's merge, and set a deadline for the second pull request. |
| P6 | Low | Status parsing could accept near-miss forms. | A near-miss Status string. | Exact-match Status forms, plus a mutation. |
| P7 | Info | A coordination row containing the exact phrase would deadlock the check or risk activating it. | Accidental activation. | Draft other rows without the phrase. |

## Checks run by the reviewers

- Both plan linters passed.
- `check-build-phase-adapters.py --strict` passed.
- The full delta was read.
- Standard section 4 and section 17.4 were read (the one-PR rule is a SHOULD).
- No script was executed.
