# Tier 2 delta re-review (second): PR #684 at head 59e072fc

Reviewer `claude-opus-5-5` (self-reported, separate session from the builder `claude-sonnet-5-5`). Base `ad79a7e4`. Date 2026-10-19. **Verdict: REQUEST CHANGES.** Mechanics clean, CI green; three wording defects in ledger row O82.

Per-item: Exception A APPROVE; B APPROVE with findings (no expiry action, cleanup/closure unclear, relayed label); C REJECT as worded; transition APPROVE; O53 narrowing APPROVE with a required disclosure.

| ID | Sev | Finding | Material |
| --- | --- | --- | --- |
| R1 | Important | Exception C scope said "build-phase adapters"; Section 11 and O47 say "governance adapters" | Yes |
| R2 | Important | C's lapse ("revert to an unapproved state") had no defined effect, an unlabelled Builder gloss, and conflicted with A ("nothing happens automatically") and standard Section 1 | Yes |
| R3 | Important | DOC-GROUNDING plan D1/D9 and ledger row O52 no longer fit this 4.0.0; a material revision is needed, DW-1 only marks it stale | Yes |
| N-L1 | Low | B had no expiry action; unclear whether the cleanup closes B | No |
| N-L2 | Low | The 2026-11-20 checkpoint had no stated effect | No |
| N-L3 | Low | "owner direction, relayed" lacked the UNKNOWN-whether-typed label | No |
| N-L4 | Low | Decided-by omitted the relayed messages behind C, O53 and the cleanup | No |
| N-L5 | Low | Cited commit d3a006b9 does not hold all reports | No |
| N-L6 | Suggestion | Status cell asserts a live fact that will go stale; "including #684 itself" is redundant | No |

Accepted procedure: a link-only final commit (O82 line only, one token or path replaced, 1 insertion and 1 deletion, ledger still a pure insertion against main, pin unchanged, CI green) is not material; note in the PR that the final commit was not independently reviewed.
