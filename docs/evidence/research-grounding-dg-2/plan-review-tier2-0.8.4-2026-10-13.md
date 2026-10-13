# Tier 2 plan review: DOC-GROUNDING-PLAN 0.8.4 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `c0555c01a95b58620353dea902c5a7d37709e00c` (merge base with `origin/main`: `d9f079619ef58be82716dd6a4461abaad5fdd14f`) |
| Date | 2026-10-13 |
| Verdict | **APPROVE**, bound to `c0555c01`: no material finding (three low, three info) |

Recorded by the builder from the reviewer's returned report; wording condensed, findings and verdict unchanged. This record is added in a later commit that changes no plan text; the reviewed plan blob is the one at `c0555c01`. The security-specialist review of the same head is recorded separately. This is iteration 5 of 5 of the packet, so the low and info findings are carried as explicit reviewer checks for D1 and EG1, not as a new revision.

## Findings

| ID | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| U1 | low | Section 12 says both exact gating sentences are pinned in EG1, but EG1 only requires "the gating sentence is present"; it would pass if `AGENTS.md` used the standard's sentence (the T1 defect). Section 12 states both texts as binding plan text. | EG1 reviewers check explicitly that the section 12 standard sentence is in section 22 and the section 12 `AGENTS.md` sentence is in `AGENTS.md`, and record both in the EG1 record. |
| U2 | low | Any ledger row quoting `Activates VERIDEX-PLAN-STANDARD` with `\|` fails the rule while `ACTIVE`, and it can merge while Status is `PROPOSED` (the rule does not read the ledger then); for example a section 14.2 superseding row that quotes the phrase. It fails closed (liveness, not bypass) and a fresh owner row cannot repair it. | Carried as a reviewer check: no ledger row that quotes the activation phrase contains `\|`; the repair for this case is a reviewed checker change. |
| U3 | low | The EG1 record path `docs/evidence/research-grounding-dg-2/eg1/` is not in D1's path list, so EG1's "no file outside the D1 path list changed" could fail on its own evidence. | The EG1 record lands in a separate evidence pull request. |
| U4 | info | The exact gating sentences are inline code containing inner backticks, so the rendered page splits them; only the raw source carries the exact text. | The raw source bytes are the exact text; stated in the EG1 record. |
| U5 | info | "names section 22" inside `AGENTS.md` (sections 0 to 16) can read as an `AGENTS.md` section. | D1 writes "standard section 22" in the paragraph body. |
| U6 | info | "exactly the header `Field \| Value`" is ambiguous between the raw line and the cells. | Step 1's cell definition and the S7 mutation settle it; no change. |

## Verified by the reviewer

The four checks pass at the head (plan template, plan integrity, adapter check `--strict`, contract check). T1 to T7 and S1 to S8 are present and consistent across sections 12, 14, 15 and 16, D1, D9 and EG1. The requirements-file edit is not covered by any pin and the plan route installs it and runs the cross-check on every ledger or standard pull request. The real standard and ledger match the rule's assumptions. The reviewer's own 16-case prototype matched the spec and confirmed the U2 wedge.

## Not verifiable

GitHub's own renderer (recorded residual); live branch protection (not re-read); the owner's chat; the capability plan's pointer hunk; whether markdown-it-py's "gfm-like" preset needs `linkify-it-py` (D1 should use `commonmark` plus `table`, which needs only `mdurl`).
