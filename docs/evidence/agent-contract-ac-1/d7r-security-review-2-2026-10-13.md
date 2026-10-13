# D7 rebuild targeted security-specialist re-review 2 (PR #611, plan 0.8.5)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #611, D7 of `AGENT-CONTRACT-PLAN` revision 0.8.5; scope `git diff 1b8dfb80 66fdfb7c` only |
| Head reviewed | `66fdfb7c08bde11e5ca468eff0e565e578ee681e` (base `2e9e0036`) |
| Reviewer | Independent security-specialist reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-13 |
| Verdict | **APPROVE**, bound to head `66fdfb7c`: all three earlier medium findings closed; two new low findings (D7-S6, D7-S7), neither widens any authority |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file |
| Bar | Full bar for an executable-path change |

## Integrity (reviewer-verified)

`git diff 1b8dfb80 66fdfb7c` touches only six files: the ledger, the markings file, the build record, `kubectl-access.md` and the two review records. `AGENTS.md`, `.github/CODEOWNERS`, `lf-wording-5.md` and `scripts/check-build-phase-adapters.py` are byte-identical to `1b8dfb80`. The `AGENTS.md` SHA-256 `a2f22d61…` matches `AGENTS_SHA256`; the wording hash `2868329f…` matches O50. The checker passes and 168 tests pass. Against base `2e9e0036` (which is `origin/main`) the ledger diff is one added O50 line with no earlier row edited.

## Findings

| ID | Severity | Location | Defect | Attack |
| --- | --- | --- | --- | --- |
| D7-S6 | low | O50 Decided-by cell, last sentence; build record R5 | "APPROVE verdict on the exact merged head" cannot be met literally: adding the APPROVE record makes a new head, and a squash merge makes yet another SHA | Read literally, O50 never binds; it fails closed (O50 stays a proposal and the amended `AGENTS.md` controls anyway). A REQUEST CHANGES record, a record for another head, or a forged record does not satisfy the condition; forgery is the existing unauthenticated-quotation limit |
| D7-S7 | low | "Disposition" sections of the two `d7r-*-review-1` records | Builder-written text inside reviewer-attributed records says "D7-S2 is closed for this PR"; it could be read as the reviewer's verdict | An agent could cite the reviewer's record as proof of closure (the header says "Recorded by the builder session", which limits this) |

Suggested fix: reword D7-S6 as "APPROVE on reviewed head X, where later commits only add review records"; retitle the disposition sections as "Builder disposition (not part of the review)".

## Status of earlier findings (reviewer)

- **D7-S1 closed.** The Effect row says records 7 and 16 are open risks under rule (3) and the other 14 are not; this matches rule (3) at HEAD and rule (1). "Closing a named record" requires a later, dated message the owner typed in an interactive turn that names the record and its outcome; a bare assent, an expiry passing, or an agent edit does not close it. No loophole found. Remaining limit: the file is not code-owned (V7 and L5, already recorded).
- **D7-S2 closed for this PR.** The quoted message names the branch `ac1/d7-rebuild`, covers `.github/CODEOWNERS` and expires 2026-10-13 22:00 UTC; commit `66fdfb7c` is dated 04:58 UTC, inside the window. After 22:00 UTC a new owner message is needed for any further push (including the commit that adds approving records) and for any PR edit, comment or label an agent causes. Merging is not covered by this message. The OD-9 authorization-form gap is correctly carried to the next plan revision.
- **D7-S3 closed.** Line 90 follows rules (2) and (5); it narrows nothing and widens nothing. Nit: "— who, why, what changed" reads as belonging to the emergency clause.
- **D7-S4, D7-S5:** recorded limits, unchanged and not made worse.

## Scenario results (reviewer)

Markings versus rule (3): consistent. Push authorization: valid, with the time limit above. O50 meets clause (c): the quoted message is the owner's own, dated, names OD-3 (rules (3) and (5)), OD-9, OD-11 and row O50, and is not a bare assent; editing O50 before merge is legitimate because clauses (a) and (b) apply to the commit that adds the row to `main`. `kubectl-access.md` line 90 is consistent with rules (2) and (5). The review and build records claim no authorization; D7-S7 is an attribution matter only. Control by code: the SHA pin (CI) and the CODEOWNERS entries (a listing only while code-owner review is off). Convention only: owner quotations, the markings file, the review-record condition in O50, the push-authorization window and the append-only ledger rule, all already recorded limits.
