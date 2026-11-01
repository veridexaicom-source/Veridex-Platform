# Re-check note: plan 0.8.4 against standard 5.0.0

| Field | Value |
| --- | --- |
| Plan | `DOC-GROUNDING-PLAN` revision `0.8.4` (`docs/context7-doc-grounding-plan.md`), packet `DOC-GROUNDING-DG-2`, approved by ledger row O53 |
| Compared with | `docs/plan-and-phase-standard.md` 5.0.0 (row O90) |
| Base read | `origin/main` at `9b049c4b7ed45152928c77df0399c5b119499423`, 2026-10-20 |
| Role | Builder (task B8-prep). A note only. It edits no plan, sets no maturity state, adds no ledger row and gives no go-ahead for B8 |
| Status | Draft for the owner |

## Summary

Plan 0.8.4 is built on a premise that 5.0.0 removed: the plan edits the standard once, as an
"insert-only 4.0.0 candidate" that merges `PROPOSED` and is activated later. `VERIDEX-PLAN-STANDARD`
4.0.0 has since been activated by other content (rows O82, O83), and 5.0.0 replaced it (row O90).
Nothing the plan proposes for the standard, the `4.0.0-gated` Section 22 or the Researcher role
exists on `main`. Whether D1 to D9 survive is an owner decision (B8 go-ahead, B7). The list below
gives every conflict found, so that the owner or a Planner can scope a revision.

Labels: `VERIFIED` = read in the files named; `DOCUMENTED` = stated in a record, not re-derived.

## A. Version and identity conflicts

| # | Plan 0.8.4 says | 5.0.0 / `main` says | Label |
| --- | --- | --- | --- |
| A1 | Standard version `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47) in Document control (lines 10, 109) and Section 2 | 3.0.0 is superseded twice (4.0.0, then 5.0.0). Plan 0.8.4 follows the version in force at its latest approval (standard Section 12), so the plan stays valid on its own terms until a material revision | `VERIFIED` |
| A2 | "4.0.0" is the name of the candidate this plan builds (D1, D9, Sections 2, 8.7, 12, 14, 15, EG1) | 4.0.0 now names a different, already activated text (archived at `docs/archive/plan-and-phase-standard-4.0.0.md`). The plan's "4.0.0" and the real 4.0.0 collide in every citation | `VERIFIED` |
| A3 | Section 22 of the standard, gated by the sentence `4.0.0-gated: applies only from activation ...` | 5.0.0 has 12 sections and no Section 21 or 22. `git grep` for `4.0.0-gated` or `DOC-GROUNDING` in `scripts/`, the standard, `AGENTS.md` and `build-workflow.md` finds nothing | `VERIFIED` |
| A4 | The Researcher role, its trigger and authority boundary, defined in the standard and `AGENTS.md` (D1) | No match for "researcher" in 5.0.0, the Agent-Team profile, `AGENTS.md`, or the archived 4.0.0 | `VERIFIED` |
| A5 | "Edit the standard once, as 4.0.0", with the capability-method pointer riding in that edit; coordination row owed | Not on `main` (`git grep` of the ledger for "edit the standard once" and "CAPABILITY-SPEC" finds 0 rows). The capability plan (`docs/capability-specification-method-plan.md`) is not on `main` either | `VERIFIED` (absence) |
| A6 | Standard section 13.1 stands unchanged; 4.0.0 is in force from the D1 merge with its obligations inert (Section 12 of the plan, lines 698 to 704) | Section 13.1 no longer exists in 5.0.0. Version-transition is now standard Section 12 (activation) and the last paragraph on which version governs a packet | `VERIFIED` |

## B. Process and structure conflicts

| # | Plan 0.8.4 says | 5.0.0 says | Label |
| --- | --- | --- | --- |
| B1 | Profile `Full` in Document control | No profile levels. The Agent-Team profile is optional and a packet opts in explicitly (standard Section 11) | `VERIFIED` |
| B2 | Section 8.7 "Agent-Team Loop Charter": the profile is used; Class L models; routing source; stop codes including `BLOCKED_ROUTING`, `BLOCKED_REVIEW_CAP`, `STALE_REVIEW` | The profile exists at `docs/governance/agent-team-execution-profile-v5.md` and still lists those stop codes; Section 8.7 is renamed "Agent-Team Charter" and must opt in. Stop codes match for the ones I compared; the full list was not diffed | `VERIFIED` (names), `UNKNOWN` (full diff) |
| B3 | Caps: builder 5 cumulative iterations, Tier 2 cap 11 "(standard section 9)" | Caps are in standard Section 7 and Section 10: Tier A 5 builder / 11 review. Numbers agree; the section citation is wrong | `VERIFIED` |
| B4 | Template shape fails the 5.0.0 lint | `lint-plan-template.py` reports eight missing markers (`Plan ID and revision`, the 13-column deliverable table, the 10-column maturity table, `### 8.6 IIR Delivery`, `### 8.7 Agent-Team Charter`, the 11-column Exit Gate table, the 13-column Evidence Manifest, `### Closure readiness`). The linter message says historical documents need not change unless modified or superseded | `VERIFIED` (run 2026-10-20) |
| B5 | Deliverable IDs `D1` to `D9`, gate IDs `EG1` to `EG9` | 5.0.0 Section 3 requires `D.<SCOPE>.<n>` registered in `<plan-stem>-id-registry.yaml`; published 3.x IDs stay valid aliases. No registry file for this plan exists on `main` | `VERIFIED` (no registry file in `docs/`) |
| B6 | No unit register | 5.0.0 Section 3: each parent owns one `## Unit Register` | `VERIFIED` |
| B7 | Evidence fields and proof classes as in 3.0.0 | Proof classes unchanged in name (`static`, `unit`, `integration`, `isolated_runtime`, `live_runtime`). Evidence item list in 5.0.0 Section 5 and the 13-column manifest have more fields (packet revision, target, sanitization metadata, hash/ID) | `DOCUMENTED` (not field-by-field diffed) |
| B8 | Closure: "Closure Readiness and Verdict Reference" subsection | 5.0.0 Section 9 and the template require a separate closure record and `### Closure readiness` | `VERIFIED` |
| B9 | Security pass: Tier 2 plus a separate security-specialist pass on every candidate SHA | 5.0.0 Section 7: required security pass is inside the review cap and is performed by its own role; Tier A needs an independent security review. Consistent | `VERIFIED` |
| B10 | Exceptions or relief from O82/O83 not used | Exceptions A, B, C of O82/O83 cite 4.0.0 numbers; restating them is task A9 (owner). Exception C lapses 2026-12-11 | `DOCUMENTED` |

## C. Dependent artifacts that may block D1 to D9

| # | Item | State | Label |
| --- | --- | --- | --- |
| C1 | `schemas/build-runs/`, `scripts/validate-build-run.py` (D2) | Do not exist | `VERIFIED` |
| C2 | In-flight plans that edit the same files (agent-lessons D3, multi-agent governance, AC-1) | The plan lists them as of `cc09f9f7`. Agent-lessons D3 merged (PR #693); `AGENTS.md` and the manifest changed since. The "semantic drift review before building" the plan requires has not been done against current `main` | `VERIFIED` (D3 merged), `ASSUMED` (others) |
| C3 | `scripts/check-build-phase-adapters.py` and the manifest pins that D1 and D3 would move | Pins moved in #684, #693, #694 and later. The plan's pin values are stale | `VERIFIED` |
| C4 | Ledger row O91 (2026-10-20) reduces ledger rows to defined cases | The plan's Section 12 decision points and "activation row" steps may need re-reading against the short-row rule | `DOCUMENTED` |

## D. What this note does not decide

- Whether to revise 0.8.4 onto 5.0.0, supersede it with smaller plans, or retire the Researcher role
  (owner; tasks B7 and B8).
- Whether the Researcher role belongs in the standard, the optional profile, or `AGENTS.md`.
- Any change to the approved plan text. The plan is untouched.

Residual risks: the plan stays `APPROVED` while its premise is gone, so a Builder reading it
literally would try to propose a "4.0.0 candidate" that conflicts with the real 4.0.0. Until the owner
decides, nobody should start D1.

Next step: the owner decides revise, supersede or retire. If revise, a Planner drafts revision 0.9.0
on the 5.0.0 scaffold, starting from sections A and B above.
