# Tier 2 plan review, iteration 1: AL-1 plan revision 2

| Field | Value |
| --- | --- |
| Reviewed | PR #688, head `c00f1ba567495f537dcd03762a926804a0d6c5e4`, `docs/governance/agent-lessons-plan.md` revision 2 (DRAFT) and `docs/governance/agent-lessons-plan-id-registry.yaml` |
| Base | `d643602e` (tip of `origin/main`) |
| Role | Tier 2 plan reviewer (adversarial) |
| Reviewer | Separate session, model `claude-opus-5-5` (self-reported, not authenticated); the planner was `claude-sonnet-5-5`. Independence tier 2 (different model) by self-report |
| Date | 2026-10-19 |
| UTC start | 2026-10-19T15:55Z (approximate: the time the review was launched, taken from the session transcript) |
| Pass type | Full Context Review (first review of revision 2) |
| Standard | `VERIDEX-PLAN-STANDARD` 4.0.0 |
| Verdict | **REQUEST CHANGES** (five material findings) |

Transition mechanics held: the registry, aliases, labelled facts and the linters. The failures were in how D3's new Tier A rating was carried into its gates and design.

## Answers to the open questions

- **OQ-1 (does the Loop Charter need a budget?):** no. Keep `Not applicable` and write the reason. Standard Section 9 step 5 applies economic budgets to a packet that opts into the Agent-Team profile, and Section 14 says "every Agent-Team packet MUST declare" one. The Section 13.1 sentence about declaring a budget has no MUST of its own. Reading `DOCUMENTED`, not settled; the owner's row should record it. Opting in later needs a plan revision that declares a budget.
- **OQ-2 (keep D1 to D6 in the tables?):** yes. They are published identifiers; Section 6 forbids issuing new ones in the old format, and Section 13.1 forbids renumbering. Rewriting the ID cells to `D.AL.n (Dn)` makes `scripts/lint-plan-integrity.py` pass vacuously (its row pattern stops matching); demonstrated with a planted bad dependency. Any new deliverable or gate must be `D.AL.7` or `EG.AL.7` and later.

## Findings

| ID | Severity | Finding | Material |
| --- | --- | --- | --- |
| M1 | Important | Document control had no `ID registry` field required by the scaffold | Yes |
| M2 | Important | EG3 was weaker than D3 (three CODEOWNERS paths vs "both new paths"; no check that the contract is otherwise unchanged), so a D3 that edits a required sentence outside `FLOOR` or another section and refreshes hashes passes both checkers | Yes |
| M3 | Important | No adversarial test targets the D3 policy text; D4 attacked only the linter | Yes |
| M4 | Important | The read rule loads unmerged, unreviewed lessons from the working tree (a PR under review) | Yes |
| M5 | Important | The plan does not say where lessons rank against `AGENTS.md` Section 0; the 3.2 line about `.claude/CLAUDE.md` precedence is stale | Yes |
| N1 | Medium | Manifest mechanics for a new section (`declared_by`, placement, header version) not stated | No |
| N2 | Medium | Rollback "revert the PR" is not clean (CODEOWNERS push authorization; later AGENTS.md changes break the pin) | No |
| N3 | Medium | Effect on D3 if exception C lapses not stated | No |
| N4 | Low | Stale `UNKNOWN` facts; closure-readiness residual-risk acceptance | No |
| N5 | Low | Review cap and minimum independence for EG3/EG4 not stated | No |
| N6 | Low | EG4 proof class, `None claimed`, pytest vs unittest, D3 depends on D2, register step | No |
| N7 | Info | D3 push authorization only in Section 15 | No |

Owed: a plan revision for M1 to M5 and N1 to N7, then a fresh Full Context review.
