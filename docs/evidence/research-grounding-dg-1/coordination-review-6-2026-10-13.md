# Round-6 reviews: DOC-GROUNDING-PLAN 0.7.0 (Tier 2 and security)

Recorded by the builder from the two reviewers' returned reports. The wording is condensed and the findings and verdicts are unchanged.

- **Candidate:** `51b4d99f8613e9a213305e13ff168a3204c6a7a6` (delta `fd3e5933..51b4d99f`, one file: the grounding plan), dated 2026-10-13.
- **Models:** both reviewers claude-opus-5-5. The author of 0.7.0 ran on claude-sonnet-5-5, so the reviewers are a different model from the author.
- **Verdicts:** Tier 2 **REQUEST CHANGES**; security **REQUEST CHANGES**. Both are bound to `51b4d99f`.
- **Builder state:** 0.7.0 was written on the repository owner's 2026-10-13 order ("approve revisions as recommended: items 1, 2 and 3"). It is builder iteration 6 against the Tier A cap of 5. No plan text was changed after these verdicts.

## Tier 2 review 6

Round-5 dispositions:

- Closed: Q3, Q4 (in design), L1, L2, L3, L4.
- Partly closed: Q1, Q2, L5.
- Reasonably accepted: Q5.
- L6 was fixed rather than accepted, so the revision history is wrong about it.

Standing-check state enumeration (inputs read at the merge base: activation row, gate, Status, version):

- Eleven combinations are defined and workable.
- Rows 2, 3, 7 and 12 are not defined; row 7 (a valid activation row, gate absent, Status `PROPOSED`) deadlocks.
- Row 13 (version below 4) fails open, or fails the pre-activation revert, depending on whether the version is read from the base or the head.

| ID | Severity | Finding |
| --- | --- | --- |
| N1 | high | Validity is phrase-count based ("exactly one row"). A second candidate row, a re-activation after withdrawal, or a prose mention after activation makes the real row invalid. The ledger is append-only, so this wedges the gate with no recovery. |
| N2 | medium | CI runs the pull request's own copy of the checker (`ci.yml:223`), so a row pull request can weaken the rule that judges it. "A pull request cannot assert its own state" does not hold for the code that derives the state. |
| N3 | medium | Whether the version is read from the base or the head is undefined. From the head, a downgrade disables the check. From the base, the first D1 pull request is unchecked and the pre-activation revert fails. |
| N4 | medium | "Merge base" is undefined. Branch protection is not strict, so two green pull requests can merge in either order. Rebasing D1 to add the candidate row makes its reviews stale. Cited blobs are reachable only from the D1 branch before D1 merges. |
| N5 | medium | A reversal written as a normal superseding row (the `AGENTS.md` method) is invisible to the check. An edited activation row would still be treated as valid. |
| N6 | medium | The Effective-date row is not in the enumerated transformation, so D10 cannot update it. The O47 precedent changed it. The exact `ACTIVE` form names a row ID that is unknown until D9. |
| N7 | medium | Restoration to the cited blobs discards unrelated edits merged while activated. |
| N8 | medium | 0.7.0 is iteration 6 of a cap of 5. Standard §9 requires a stop at the cap, and continuing needs an owner-authorized higher cap or a recorded redesign, in a ledger row. The round-5 record's "starts a new review count" misreads §9: fixing findings continues the count. |
| N9 | low | The state table is not total. |
| N10 | low | "Transition mode" is a stale term. Section 8.7 says D10 changes no checker or test, contradicting D10's pin-value paths. |
| N11 | low | The bytes covered by the Annex R hash are undefined. |
| N12 | low | "Otherwise the withdrawal row applies" names no actor. |
| N13 | info | D1 now spans two pull requests; state that in section 8.7. |
| N14 | info | L6 is listed as accepted but was fixed. |

## Security review 6

Round-5 dispositions: Q1 is closed in text but mechanically weak; Q2 is partly closed; Q3 is closed in text but defeated by a stale base; Q4 is closed with a new defect; Q5 is accepted; L1 to L3 are closed; L4 is closed; L5 is not closed; L6 was fixed.

| ID | Severity | Finding |
| --- | --- | --- |
| N1 | high | Phrase-count validity conflicts with supersession, withdrawal and re-activation. Two candidate rows invalidate both, so one Annex R edit wedges the repository. A later prose mention of the activation phrase invalidates the real row and flips the state to Pending while the standard reads `ACTIVE`. |
| N2 | high | Re-activation without an owner row. After a withdrawal and restoration, a ledger-only pull request adds a row that quotes the withdrawal phrase in prose. Both withdrawal rows become invalid, the old activation row becomes unwithdrawn, and the repository returns to the Intermediate state. |
| N3 | medium | The pull request's `base.sha` goes stale because status checks are not strict (VERIFIED: `strict=false`). This defeats the freeze and the Q3 blob-equality rule. The push run on `main` only detects it afterwards. |
| N4 | medium | The standard's Version line is an off switch for the check, and default-deny does not protect it. A downgrade, then a gate removal with Status `ACTIVE`, activates without a row. |
| N5 | medium | The Activated-state rule blocks every future `PROPOSED` standard (4.1.0, 5.0.0) and the check has no retirement path. |
| N6 | medium | CI runs the checker from the pull request head, so a rewrite (not a deletion) of the state function passes. The EG1 mutation catches only deletion. |
| N7 | medium | How the check obtains the merge base is unspecified: no base environment is passed today, `ci.yml` is not a D1 path, and local `--strict` runs and `workflow_dispatch` runs have no base. Under fail-closed rules they all go red. |
| N8 | medium | Whole-blob restoration after withdrawal reverts unrelated later hardening of `AGENTS.md` and the standard. |
| N9 | medium | The check's "valid" and the contract's "binding" are different tests. An edit to the activation row's text ends its binding standing but the check ignores that. |
| N10 | low | The first candidate row is never checked; its blob SHAs are never enforced. |
| N11 | low | The Intermediate deadline has no actor or mechanism, so the freeze can be unbounded. |
| N12 | low | The exact Status literals, gating sentences and phrase normalisation are not written down. |
| N13 | info | The revision history misstates L6; the round-5 manifest row claims "closed" before review. |

Section 15 gaps noted: no row for the self-judging checker (N6) or for detection-only push runs under non-strict status checks (N3). The existing branch-protection row is confirmed live (`strict=false`, approvals 0, code-owner review off, `enforce_admins=true`, force pushes off).

## Builder disposition

Nothing is fixed after these verdicts. Every finding above is open. The pattern across rounds 3 to 6 is that each added mechanism creates new states for the next review to attack. Findings N1 and N2 (both reviewers, high) stem from counting phrases. N2 (Tier 2), N6 (security) and N3 (Tier 2) stem from the checker being judged by its own pull request's copy. Both root causes lie in the choice to enforce the whole activation lifecycle mechanically. The decision on how to proceed is the owner's (see the builder's report).
