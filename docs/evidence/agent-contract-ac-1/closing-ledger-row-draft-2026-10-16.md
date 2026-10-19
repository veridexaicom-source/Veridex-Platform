# Closing ledger row draft — AC-1 EG3 activation — PROPOSAL, binds nothing

Drafted 2026-10-16 by the commissioning session (`z-ai/glm-5.3` by harness self-report, not authenticated), per the EG3 row of `docs/agent-contract-consolidation-plan.md` revision 0.9.2 (approved by ledger row O61). This is a **proposal only**: it binds nothing, sets no gate result, and authorizes no merge. The row becomes binding only when it is appended to `docs/evidence/gate-ledger.md` with the owner's typed decision quoted in its "Decided by" cell. Per OD-11 clause (c) and the EG3 row, the confirming message must be the owner's own typed words; **this draft deliberately does not write that message** — the required elements are listed below for the owner to express in their own words.

## The row (next free ID: O62, expected — verify against the ledger tail at draft-merge time; if O62 is taken, use the true next free ID)

`| O62 | approving the EG3 Result of AGENT-CONTRACT-PLAN revision 0.9.2 at 8a08e61d | Setting the EG3 Result of AGENT-CONTRACT-PLAN to PASS per its approved Exit Gate row, on the closure-head run recorded in docs/evidence/agent-contract-ac-1/eg3-closure-head-run-record-2026-10-16.md (run head 1c1266379a540e10ba10d9d5f6098ed9c1887dc6, approved commit 8a08e61d, clean-checkout run, window diff empty, threshold met), and superseding in part, prospectively, ledger row O58's EG3 statement (O58 approved revision 0.8.9 with an EG3 Result of PASS resting on an assertion later reviews showed false; nothing else in O58 is superseded) | The row applies the route approved by O61 and states that the same diff (--name-only 8a08e61d <main tip> -- . ':(exclude)docs/evidence/**' ':(exclude)**/archive/**' ':(exclude)docs/security/incidents/**' ':(exclude)docs/security/incident-*') was also run to the main tip immediately before this row merged and printed nothing | <owner's typed decision — see the required elements below; not drafted here> |`

## Required elements of the owner's typed decision (the owner's own words; a bare assent never qualifies)

Per the EG3 row and Governing Decisions clause (c), the owner's typed message must, in the owner's own words:

1. Decide the EG3 Result of `AGENT-CONTRACT-PLAN` revision 0.9.2 becomes `PASS`, citing the run record by path (`docs/evidence/agent-contract-ac-1/eg3-closure-head-run-record-2026-10-16.md`) and naming the approved commit `8a08e61d`.
2. Decide whether to supersede O58's EG3 statement in part (the draft above supersedes it; the owner may instead keep O58 untouched — the plan leaves this to the owner).
3. Name this decision so the row's clause (c) test passes on its face.

## Conditions the row itself must meet (checked at merge)

- The same window diff run to the `main` tip immediately before the row merges, printing nothing; the raw command and output are recorded in the closure record.
- After the row merges: the first-parent diff from `8a08e61d` to the `main` commit that adds this row must print nothing; the closure record runs it and records it. If it prints anything, the row has no effect and a superseding row is required (per the EG3 row).
- The row edits no earlier row and takes the true next free ID at its merge commit.
- The plan's own Status, Approver and EG3 cells are updated **only by a later plan revision**, after this row is on `main` (the EG3 row forbids updating them in the same change).
- The closure record (PR #628) is updated to list the run record in its Evidence Manifest, to record the two diffs above, and to apply the round-2 Opus closure-review findings (B-1 is resolved by O59/O60; B-2 through B-5 are record corrections), before the owner accepts it.

## Sequencing (unchanged, and now binding)

- Until this row is on `main`, **no non-excluded change may merge to `main`** — anything outside `docs/evidence/**`, `**/archive/**`, `docs/security/incidents/**`, `docs/security/incident-*` breaks the empty-diff condition and voids the run head (a new head would require a fresh recorded run; a failed run at a head is not replaced at that head).
- The 0.9.2 round-6 review records and the #644 review records may land at any time (evidence-only, excluded paths); O61 states the closing row does not depend on them.
- `CANNED-OWNER-RESPONSE-PLAN` and every other plan sequenced behind AC-1's closing row stay unmerged until this row is on `main`.
