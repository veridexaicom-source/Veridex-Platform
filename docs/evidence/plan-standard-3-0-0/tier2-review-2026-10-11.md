# Tier 2 adversarial review: plan standard 3.0.0 (PR #599)

- Reviewer: independent Tier 2 reviewer, model claude-opus-5-5 (builder: claude-sonnet-5-5)
- Candidate: branch `docs/plan-standard-3-0-0`, exact SHA `00de8e43`, base `origin/main` `5f0eedd3`
- Date: 2026-10-11
- Iterations: 4 (no cap reached)
- Verdict: **BLOCKED** (nearest Section 21 code: `CHANGE_REQUEST`; see F15)
- Scope: read-only review of the diff, linters, tests, adapter checker, CI coverage and rollback

## Baseline (reproduced)

- 4 suites: 248 passed (main: 233). Test-ID diff against main: +7 functions, none deleted or renamed.
- `check-build-phase-adapters.py --strict`: PASS. Both linters over all docs: PASS.
- Main behavior intact: phase-prefix generalisation, legacy-plan handling, file-manager tests.

## Findings

| ID | Severity | Finding | Status |
| --- | --- | --- | --- |
| F1 | Material | Contradictory checklist rows pass (`Trust-boundary change` both `No` and `Yes`; two `Compact admission` rows, one `FAIL`); rows outside the checklist section count. | Reproduced |
| F2 | Material | Protected-path check is a substring test for `n/a` or `independent`; `not independent; author self-review` and bare `N/A` pass. | Reproduced |
| F3 | Material | Compact maturity table content not validated: bare `N/A`, or chain `Specified` with reason `None`, passes. | Reproduced |
| F4 | Material | Evidence Context never resolved: empty context line, or a row citing a nonexistent context ID, passes. | Reproduced |
| F5 | Material | A modified file can be compact without a `Standard version` row and skip every compact marker (CI does not use `--require-canonical` on modified files). | Reproduced |
| F6 | Low | `Compact admission` is a prefix match; `` `PASS`-NOT (migration present) `` passes. | Reproduced |
| F7 | Material | Section 9 lost its default stop rule and cap; it now points to Sections 14/18/21, which belong to the optional Agent-Team profile. | Open |
| F8 | Material | Compact scaffold has no Loop Charter, risk tier, model class or gate-test owner, so a Tier B compact packet cannot carry the Section 8.7 data. | Open |
| F9 | Material | Tier A is not excluded from compact; the new impact paragraph narrows "networking/persistence" and conflicts with the Tier A table and CLAUDE.md Section 12 triggers. | Open |
| F10 | Material | Tier B classification vs. "lowering a tier needs an owner decision" is ambiguous for paths with a Tier A presumption. | Open |
| F11 | Material | Merge would make the standard ACTIVE while Section 11 rules are not enforced and required mutation tests are missing. | Open |
| F12 | Medium | Compact children under a full parent cannot use parent-cumulative D/EG ids; the integrity linter rejects them. | Reproduced |
| F13 | Low | 11-column rows accepted for any plan and read with compact semantics. | Reproduced |
| F14 | Low | Template pointer exemption matches by basename only. | Code reading |
| F15 | Gap | Section 21 has no stop code for material findings returned to the Builder before the cap. | Open |

Non-material: unit 11 plan cites "Section 10 and 12.1" for the closure scaffold, now 12.3; duplicate `without_fenced_code` definition in `lint-plan-integrity.py` (merge artifact); `tests/test_lint_plan_*.py` not in CODEOWNERS (pre-existing).

Rollback: a single revert is clean only while no compact plan exists on main. No transition rule exists for in-flight 2.0.1 packets.

## Required before re-review

1. Reject duplicate or contradictory checklist and admission rows; scope to the checklist section (F1, F6).
2. Require `Independent: <ref>` or `N/A: <reason>` exactly (F2).
3. Parse the compact maturity table; every omitted state needs a named reason (F3).
4. Resolve each evidence row's context id to a complete declared Evidence Context (F4).
5. Make `Profile: Compact` require `Standard version` (F5).
6. Add the Section 11 mutation tests for items 1-5.
7. Restore a default stop rule and cap in Section 9 (F7).
8. Add tier and Loop Charter fields to the compact scaffold, or forbid compact for Agent-Team packets (F8).
9. Add "not Tier A" to the Section 4 admission list; align the Tier A table with its definition (F9).
10. Settle tier lowering vs. Tier B classification (F10).
11. Define compact-child numbering under a parent (F12).
12. Add a transition and rollback rule for in-flight 2.0.1 packets.
13. Add a Section 21 stop code for open findings returned to the Builder (F15).

Next: the Builder fixes the items above and hands the new exact SHA to a fresh Tier 2 review.
