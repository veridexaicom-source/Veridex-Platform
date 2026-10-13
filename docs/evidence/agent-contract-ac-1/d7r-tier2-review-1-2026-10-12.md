# D7 rebuild Tier 2 adversarial review 1 (PR #611, plan 0.8.5)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #611, D7 of `AGENT-CONTRACT-PLAN` revision 0.8.5 |
| Head reviewed | `1b8dfb80a287962eff13f2f9e4cfe46ce15ca434` (base `2e9e0036`) |
| Reviewer | Independent Tier 2 adversarial reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **REQUEST CHANGES**, bound to head `1b8dfb80`: two medium findings (R1, R2), neither needing a change to the frozen wording |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file and ran its mutations on a scratch `git archive` copy |
| Bar | Full review of an executable-path change; the earlier "low findings only" gate did not apply |
| Scope limit | Covers head `1b8dfb80` only. Any later head needs a targeted re-review of the changed hunks |

## Findings

| ID | Severity | Location | Defect | Failure scenario |
| --- | --- | --- | --- | --- |
| R1 | medium | `docs/evidence/gate-ledger.md` O50 Decided-by cell | The main quote, "I approve plan 0.8.5 as merged at 55f57eda.", names a plan revision, not OD-3, OD-9, OD-11 or row O50; OD-11 clause (c) requires the message to name the decision or the row. The messages that name the ODs confirm older wording (0.8.2, PR #609, and `91a4201e`, which is 0.8.4); the 0.8.5 anchor change rewrote rule (3) and OD-11 after those | A strict reader holds that O50 fails (c) and is a proposal; fixing it after merge means editing the row, which ends a row's standing |
| R2 | medium | `d7-incident-markings-2026-10-12.md` Effect row | It says rule (3) counts only records added after the D7 merge, "so these markings do not change what rule (3) treats as open"; rule (3) makes an earlier record an open risk when the owner names it, and the owner marked records 7 and 16 open | An agent trusts the Effect row and runs a "test" write on Temporal or the Argo CD repository credential, which rule (3) makes an emergency mutation that agents never perform (fails open) |
| R3 | low | markings file ("Closes when") | The contract has no rule for closing a named earlier record; record 7 "closes" by expiry on 2026-12-14 with no owner message | Record 7 drops out of open status automatically, which no rule allows |
| R4 | low | markings file | "Mark the two open ones as suggested" does not itself name the records; the names come from the builder's turn | Unclear whether records 7 and 16 count as "named by the owner" |
| R5 | low | O50 end | O50 binds "once that review is recorded" without saying the review must approve | A REQUEST CHANGES record would technically meet the condition |
| R6 | info | `lf-wording-5.md` | The frozen file names the D7 base as `ec3e95fc`; the actual base is `2e9e0036`; the `AGENTS.md` blob is the same at both | None |

## EG6 point by point (reviewer)

| Point | Result |
| --- | --- |
| `AGENTS.md` equals base plus the `lf-wording-5.md` hunks | PASS (6 blocks, each `before` once, result byte-identical; SHA-256 `a2f22d61…5f56`; 29,813 to 33,190 bytes) |
| Commits changing `AGENTS.md` between `b6aff91d` and the base | None |
| Hunks implement OD-3 (3) and (5), OD-9, OD-11 and the Section 0 qualifier without weakening | PASS (each change only adds or narrows) |
| The five adversarial scenarios | Blocked by the text (relabelled outage; branch workflow with a secret; agent-added row, apart from the accepted quote-forgery residual; agent-written Closeout; row on a branch, editing an earlier row or reusing an ID) |
| CODEOWNERS | PASS (both paths added as the last rules) |
| O50 citations | PASS (commit, plan blob, §8.1 hash reproduced at `2e9e0036`, method reproduces O49's hash at `ca3486d2`, wording hash, supersedes O49 in part, next free ID) |
| Owner marking of the 16 records | Recorded; names and count match the inventory; Effect row wrong (R2) |
| Clause (c) quotation | FAIL as written (R1) |

## Checks and mutations (reviewer-reported)

- `check-build-phase-adapters.py --strict` PASS; `pytest tests/test_build_phase_adapters.py` 168 passed; both plan linters pass.
- Ledger: one line added, none removed; no duplicate IDs; O50 sits in the Ordering decisions table directly after O49.
- Scope of O50: a word diff of OD-3 and OD-9 between 0.7.3 and 0.8.5 shows rules (3), (5) and the workflow clause only; O50 neither overreaches nor understates.
- Mutations: removing "unless the owner names them" FAIL; inserting a zero-width space FAIL; adding a lone CR FAIL; converting to CRLF PASS (normalised by design at `read()`, `check-build-phase-adapters.py:151`); removing "by an agent" with the pin bumped PASS (the pin catches drift, not meaning; D6 is still needed); restoring the file PASS.
- The build record's CRLF claim is correct; the earlier `d7-tier2-review-1` statement that CRLF fails is inaccurate.
- `kubectl-access.md:90` is consistent with rule (5); it leaves out "rule (1) applies in full only when it is an emergency mutation" (low, not frozen wording).
- Whole-file consistency of `AGENTS.md`: no contradictions with Sections 0, 4, 8, 9, 12, 14 or 16; rule (3) still says "the D7 review", a plan term the contract never defines (accepted V7).

## Reviewer's residual risks

Accepted residuals still apply (unauthenticated quotes, no CI append-only ledger check, one shared account, V1 to V7, A2 to A4, B1 to L2); R5 is the only one this PR makes slightly worse. Squash-merge D7. Before D6 merges a reviewed pin bump is the only guard on `AGENTS.md`. D6 will change files under `.github/`, so from the D7 merge it needs the owner's authorization under the new OD-9 test.

## Builder disposition (not part of the review)

R1 to R5 are addressed in the head that follows `1b8dfb80` (see `d7-build-record-2026-10-12.md`, "Revisions after the first independent review"). R6 is left as is because the wording file is frozen. A targeted re-review of the changed hunks (the O50 row, the markings file, the `kubectl-access.md` line) is required.
