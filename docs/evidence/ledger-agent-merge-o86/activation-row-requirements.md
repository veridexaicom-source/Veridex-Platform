# Requirements for the O86 activation row (deferred round 5 findings)

**Status:** draft requirements, not a decision. The owner accepted draft 4 of PR #690 (head contract text `319a76da`) and deferred these findings to the activation phase. A ledger row binds only as the Governing Decisions section says; this file decides nothing.
**Source:** `tier2-review-5-2026-10-19.md` and `security-review-5-2026-10-19.md` in this folder.
**Rule:** the rule of row `O86` stays inactive until the activation row is merged by the owner. Each item below must be implemented and verified before that row is merged. The activation row names how each item is met.

## Must be met before activation

| ID | Requirement | Source findings |
| --- | --- | --- |
| A1 | Executor exclusion list. The executor is not the reviewer or security reviewer of the row, and holds no role of the plan standard that bars merging (for example Orchestrator, Integrator, Verifier, Planner). The executor's session was not started or messaged by another agent session for this merge; an agent that cannot tell does not merge. | S5-2, M3 |
| A2 | Void rows are marked. The executor that finds a breach opens, in the same session, a pull request with an owner-only row that names the void row and its merge commit, and comments on the merged pull request. Until that row merges, readers treat the void row as a proposal. The activation template requires each agent-executed row to carry "executed under O86". | S5-3, round 4 |
| A3 | Check identity. At merge time the executor confirms the check is required, concluded `success` on the exact head, and that the workflow file and script at `main` hash to the values the activation row names. The check is pinned to the GitHub Actions app (`app_id` 15368). The `gh api` reads are named: `/branches/main` and `check-runs` (the `/branches/main/protection` read returns 403 for the default identity). | S5-4, S5-11, round 4 |
| A4 | Reader search scope. The search for readers of the row covers `scripts/`, `.github/`, `tests/`, `docs/` and the ledger, and is required for every kind, not only when the tier asks for a review. Known readers to list: `scripts/lint-wave6-network-deferral.py` ("closes O10", "renews O10 until"), `scripts/check-agent-contract.py` (plan-row detection), the verification registry. | M4, M5, S5-5 |
| A5 | Review record. For every kind the record is a file merged to `main`, or is quoted in full in the merge body. A pull request description alone never counts. | M4, S5-5 |
| A6 | Fixed template, no free prose. Fields only: ID, date, kind, named row, old and new string (erratum), path, commit and SHA-256 (evidence record), "Decided by" link. The check verifies the evidence path exists at that commit with that hash, caps row length, and fails if the pull request touches any file but the ledger. An erratum's old and new strings may differ only in whitespace, punctuation, case or spelling of a word that is not a negation, modal, role word, number or identifier. | S5-7, S5-8, M6, round 4 |
| A7 | Section 12 restated. Before merging, the executor gives the five items: current state, blast radius, failure modes, rollback, validation. | Tier 2 Low, S5 Low |
| A8 | Wording fixes to carry into the activation text: "its own role" versus "acts in no role"; "the owner's message and its time" gets a defined time source (the session turn time shown to the owner); the owner's typed message names the kind of row; "the owner merges" reads "by their own GitHub action". | Tier 2 Low, S5-6 |
| A9 | Tool availability. Show that the merge tool named in the rule works in the harness that will execute it (GraphQL is blocked in this harness), or name an allowed REST equivalent in the rule. | M2 |
| A10 | Row O86 item 7 is corrected by a later erratum or note: it omits the partial round 4 records and the incomplete reader list in 7(e). | Tier 2 Low |

## Already handled elsewhere

- The hiding-markup hole (M1, S5-1) is fixed by the separate validator PR on branch `docs/agent-contract-hidden-markup-validator`.

## Open residual

- Pins can still be removed together with their manifest entry, floor line and tests (O86 7(a)); the control is the owner's review of any change to `AGENTS.md`, the validators or the manifest.
- Tier 2 review cap: the partial round 4 may count, so a further review pass of any new draft needs an owner-approved reason recorded in the ledger.
