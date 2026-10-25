# D7 build record (plan `AGENT-CONTRACT-PLAN` 0.8.5, EG6 build-stage evidence)

| Field | Value |
| --- | --- |
| Role | Builder (Claude Sonnet 5.5). Review roles are separate and not yet performed |
| Plan | `docs/agent-contract-consolidation-plan.md` revision 0.8.5, approved on `main` by #610 (`2e9e0036f7ebca2a7c285751bf5f72b81eb2084b`) |
| D7 base | `2e9e0036f7ebca2a7c285751bf5f72b81eb2084b` (`AGENTS.md` blob `4c98705bc8e20031da8a8bd7ef51b600a8c0cf0e`; no commit changed `AGENTS.md` between the D1 merge `b6aff91d` and this base) |
| Frozen wording | `docs/evidence/agent-contract-ac-1/lf-wording-5.md`, SHA-256 `2868329fc73f848b985e12074e6de2caa1a725c677a1979ae649ae1bac896e1f` |
| Proof class | `static` and `unit` (documentation and the adapter checker); no runtime target |
| Supersedes | PR #608 (0.8.2 wording), which was never merged |

## What changed

| File | Change |
| --- | --- |
| `AGENTS.md` | The six frozen hunks LF-15 to LF-19 (rule (3), rule (5), the OD-9 workflow-trigger test in two hunks, OD-11 in Governing Decisions, the Section 0 qualifier). 29,813 to 33,190 bytes |
| `scripts/check-build-phase-adapters.py` | One line: the `AGENTS_SHA256` pin, bumped in the same change as the checker requires |
| `.github/CODEOWNERS` | Two lines: `/docs/evidence/gate-ledger.md` and `/docs/evidence/agent-contract-ac-1/lf-wording*.md` (OD-11) |
| `docs/security/kubectl-access.md` | Line 90 aligned with revised rule (5) |
| `docs/evidence/gate-ledger.md` | One row, O50, appended after O49 (supersedes O49 in part) |
| `docs/evidence/agent-contract-ac-1/` | This record and `d7-incident-markings-2026-10-12.md` |

## Checks run by the builder (static and unit)

All run from the D7 candidate worktree with `scratchpad/verify_d7.py` and the repository scripts.

| Check | Result |
| --- | --- |
| `AGENTS.md` equals the D7 base plus the six frozen hunks, byte for byte (rebuilt from the base and compared) | PASS |
| Each `before` block appears exactly once in the base and each `after` exactly once in the result | PASS |
| No CR bytes in `AGENTS.md`; no intervening `AGENTS.md` commit since `b6aff91d` | PASS |
| Wording file at the D7 base equals the file in the candidate (frozen) | PASS |
| Checker pin equals the SHA-256 of `AGENTS.md` (`a2f22d617fceb474d0dbd38997b175e082cd955d45cf3495ca4d8efa1f665f56`) | PASS |
| Ledger diff is one line added, none removed; IDs unique; O50 is last | PASS |
| O50 cites the approved-plan commit, plan blob (`8fd606b9528e6c66b884a8960ce44e12e43bc010`), section 8.1 SHA-256 (`19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`), wording SHA-256, reviewed `AGENTS.md` blob, names O49 as superseded in part, and quotes the owner's message with its date | PASS |
| Section 8.1 extraction method reproduces the SHA-256 O49 cites for revision 0.7.3 at `ca3486d2` (`4e7ddee2…2b51`) | PASS |
| `python scripts/check-build-phase-adapters.py --strict` | PASS |
| `python -m pytest -q tests/test_build_phase_adapters.py` | 168 passed |
| `lint-plan-template.py` and `lint-plan-integrity.py` on the changed docs | PASS |

## Mutations (scratch copy outside the repository)

| Mutation | Result |
| --- | --- |
| Append a sentence to `AGENTS.md` without bumping the pin | The checker fails, as intended |
| Remove "by an agent" from rule (5) (a silent widening) | The checker fails |
| Replace one letter with a look-alike (Cyrillic) character | The checker fails |
| Convert `AGENTS.md` to CRLF | The checker **passes**: it normalises CRLF to LF before hashing, by design (`read()` in the unchanged checker). The Tier 2 review record `d7-tier2-review-1-2026-10-12.md` reports that CRLF fails; that statement is inaccurate for this checker and is corrected here |
| Restore the file | The checker passes |

## Limits of this evidence

- The builder wrote these changes and ran these checks. Nothing here is independent review. EG6 still requires an independent Tier 2 review (a different model) and a security-specialist pass on this exact head.
- The "Decided by" quotation in O50 is the owner's own text as typed in the session; nothing in the repository authenticates it (plan section 15).
- Whether the retained Temporal volumes still exist was not checked from the cluster (`UNKNOWN`).
- The D6 contract-drift check does not exist yet; until it merges the only guard on `AGENTS.md` is the SHA pin.
- Nothing here proves how agents behave under the amended text.

## Revisions after the first independent review (head `1b8dfb80`)

Both independent reviews of `1b8dfb80` returned REQUEST CHANGES (records `d7r-tier2-review-1-2026-10-12.md` and `d7r-security-review-1-2026-10-12.md`). The frozen wording, the `AGENTS.md` bytes and the pin are unchanged by the revision. Changes:

| Finding | Change |
| --- | --- |
| R1 (Tier 2, medium) | The O50 Decided-by cell now quotes the owner's 2026-10-13 message that names OD-3 rules (3) and (5), OD-9, OD-11 and row O50; the row date is 2026-10-13 |
| R2 and S1 (medium) | The markings file's Effect row states that records 7 and 16, named by the owner, are open risks under rule (3) |
| S2 (medium) | The owner's 2026-10-13 message authorizes pushes to `ac1/d7-rebuild` until 2026-10-13 22:00 UTC; it is quoted word for word in the PR body, and O50 records its substance (the branch, the expiry and the CODEOWNERS scope). The missing authorization form in OD-9 itself is a contract-wording gap carried to the next plan revision, not fixed here |
| R3, R4 (low) | The markings file says a named record closes only on a dated owner message that names it, and it records both names beside the owner's quote |
| R5 (low) | O50 binds only once review records with an APPROVE verdict exist (reworded again below, finding F1 of the second round) |
| S3 (low) | `kubectl-access.md` line 90 follows rule (2) and (5) as worded: an agent's read-only use is recorded quoting the owner's message, which the owner confirms; rule (1) applies in full only to the owner's emergency mutation |
| R6, S4, S5 | Not changed (frozen file base note; markings file not code-owned; cache carve-out): recorded limits |

## Second review round (head `66fdfb7c`)

Targeted re-reviews of `66fdfb7c` (records `d7r-tier2-review-2-2026-10-13.md` and `d7r-security-review-2-2026-10-13.md`): security APPROVE with two low findings; Tier 2 REQUEST CHANGES with one medium finding. `AGENTS.md`, the pin, CODEOWNERS and `lf-wording-5.md` remain byte-identical to the first reviewed head. Changes:

| Finding | Change |
| --- | --- |
| F1 (Tier 2, medium) and D7-S6 (security, low) | O50 binds once review records with an APPROVE verdict from both reviewers on one PR head exist, where the merged tree differs from that head only by review-record files added under `docs/evidence/agent-contract-ac-1/`. The earlier "exact merged head" text could never be met, because adding the record makes a new head and a squash merge another SHA |
| F2 (low) | This record's S2 row now says the PR body quotes the authorization word for word and O50 records its substance |
| F3 (low) | `kubectl-access.md` line 90 puts "who, why, what changed" before the rule clauses |
| F4 (low) | O50 states that LF-19 is the implementing hunk of OD-11 and is recorded under the owner's naming of OD-11 and of the row |
| D7-S7 (low) | The "Disposition" sections of the two `d7r-*-review-1` records are retitled "Builder disposition (not part of the review)" |
| F5 (info) | The push authorization expires 2026-10-13 22:00 UTC; any push after that needs a new owner message |

## Rollback

Revert this PR; the D1 text returns and the checker pin reverts with it. O50 is not edited; a superseding row records that it is paused until D7 is re-merged (row text, "If D7 is reverted").
