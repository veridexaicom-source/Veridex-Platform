# D7 rebuild targeted Tier 2 re-review 2 (PR #611, plan 0.8.5)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #611, D7 of `AGENT-CONTRACT-PLAN` revision 0.8.5; scope `git diff 1b8dfb80 66fdfb7c` only |
| Head reviewed | `66fdfb7c08bde11e5ca468eff0e565e578ee681e` (base `2e9e0036`) |
| Reviewer | Independent Tier 2 adversarial reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to head `66fdfb7c`: one medium finding (F1); the others low; nothing needs a change to the frozen files |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file |
| Bar | Full bar for an executable-path change; "low findings only" gate not applied |

## Findings

| ID | Severity | Location | Defect | Scenario |
| --- | --- | --- | --- | --- |
| F1 | medium (blocking) | `gate-ledger.md` O50 Decided-by cell (end); same phrase in the PR body | The row binds only when "records with an APPROVE verdict on the exact merged head" exist before merge; no record can approve the head it is committed in, and a squash merge creates a new SHA no review saw | A strict reader holds the condition is never met, so O50 stays a proposal forever; fails closed (no security harm) but defeats D7's purpose; after merge only a new row can fix it, because an edited row loses its standing under OD-11 |
| F2 | low | build record, S2 row of the revisions table | Says the push authorization "is quoted in O50"; O50 paraphrases it and leaves out "including changes to .github/CODEOWNERS"; the PR body quotes it word for word | A reader trusts the record and thinks the quote is in the ledger |
| F3 | low | `docs/security/kubectl-access.md:90` | The trailing "— who, why, what changed" now follows the rule (1) clause and reads as part of rule (1) | Readability only |
| F4 | low | O50 Decided-by | O50 records LF-19 as added; the 2026-10-13 message names OD-3, OD-9, OD-11 and O50 only | Someone could argue clause (c) is not met for LF-19; low because LF-19 is listed-fix wording and the `AGENTS.md` text controls after merge |
| F5 | info | PR body / O50 | The push authorization expires 2026-10-13 22:00 UTC; the branch still differs from `origin/main` under `.github/`, so OD-9 test (a) applies to every push | Any push after 22:00 UTC needs a new owner message |

Reviewer's suggested F1 fix: "...with an APPROVE verdict on the last PR head before merge, where the merged tree differs from that head only by the added review-record files under `docs/evidence/agent-contract-ac-1/`...", mirrored in the PR body.

## Status of the earlier findings (reviewer)

R1 closed (the cell quotes the owner's dated 2026-10-13 message naming OD-3 rules (3) and (5), OD-9, OD-11 and row O50, not a bare assent; row date 2026-10-13). R2 and D7-S1 closed (the Effect row matches rule (3) and rule (1)). R3 closed. R4 closed (names and numbers match the 16-record inventory one for one: 14 closed, 7 and 16 open). R5 partly closed (APPROVE required, but the "exact merged head" wording creates F1). S3 closed. D7-S2 closed for this PR.

## Checks run (reviewer-reported)

- `git diff --stat 1b8dfb80 66fdfb7c`: exactly the six expected files; `AGENTS.md`, the checker and CODEOWNERS unchanged; `lf-wording-5.md` unchanged with SHA-256 `2868329f…6e1f`.
- `AGENTS.md` rebuilt from base blob `4c98705b` plus the six frozen hunks equals HEAD byte for byte (SHA-256 `a2f22d61…5f56`, 33,190 bytes).
- `check-build-phase-adapters.py --strict` PASS; `pytest tests/test_build_phase_adapters.py` 168 passed.
- Remote `main` is `2e9e0036`; against `main` the ledger diff is one added line and none removed; against `1b8dfb80` only the O50 line changed; IDs unique.
- Section 8.1 hashes reproduce (`19b5101b…2853` at `2e9e0036`, `4e7ddee2…2b51` at `ca3486d2`); plan blob `8fd606b9`.
- "Supersedes O49 in part" intact; date column matches the quoted message.
- Both plan linters exit 0.

## Reviewer's residual risks

The plan section 15 limits stand (unauthenticated quotes, no CI append-only check, one shared account, V1 to V7, A2 to A4, B1 to L2). This head does not make any worse.
