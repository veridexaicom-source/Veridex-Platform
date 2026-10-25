# Security review 4 of pull request 690 (PARTIAL: ended early by a usage limit)

**Role:** Security Reviewer (AGENTS.md "Agent Roles Are Tool-Neutral" and Section 14), independent of the Builder, the Reviewer and the three earlier security reviewers. Harness Claude Code, model `claude-sonnet-5-5`.
**Head reviewed:** `dc88493386958ffd6536086ef7bb899d3f41208a` (VERIFIED: `git fetch origin`; local HEAD and `origin/docs/agents-md-agent-merges-ledger` both equal it). Base `origin/main` was `46409a2d3648f818a5238e55f69aecfcf5db29f1`. The head did not move while I worked.

## Verdict: NONE ISSUED. The pass is incomplete.

I ran out of usage before the attack phase. Nothing below is a clearance. The findings are from reading the diff, the O86 row, the validator script, CODEOWNERS, `ci.yml`, the CI path classifier and the live branch protection. I ran none of the validators or tests, built no scratch-copy attack, did not read the six earlier review records, and did not read `docs/plan-and-phase-standard.md` or `docs/build-workflow.md`. I found no Critical or High issue in what I did read. A full pass is still owed before anyone treats this draft as reviewed.

## What I checked (VERIFIED unless labelled)

- `gh api repos/veridexaicom-source/Veridex-Platform/branches/main/protection` (read-only): 9 required checks, each pinned to `app_id` 15368 (GitHub Actions); `strict` false; `enforce_admins` true; required approving reviews 0; code-owner review false; last-push approval false; conversation resolution required; force pushes and deletions off. `rulesets` and `rules/branches/main` return empty lists.
- `.github/CODEOWNERS` covers `AGENTS.md`, `docs/evidence/gate-ledger.md`, `docs/governance/`, `.github/`, both contract scripts and their tests. Code-owner review is off, so this does not stop a merge today.
- `ci.yml`: job `Fast validations` has `if: ... draft == false` for pull requests, so on a draft it is skipped (a skipped job satisfies a required check, the round 3 point). `scripts/check-agent-contract.py` and `scripts/check-build-phase-adapters.py --strict` run when the path classifier sets `plan`. `.github/scripts/classify-ci-changes.sh` sets `plan` for `AGENTS.md`, `docs/governance/*`, both scripts, their tests and `docs/**/*.md`, so a ledger-only change runs both (read from the classifier source; not run).
- `scripts/check-agent-contract.py` (read in full): the `FLOOR` pins sentence text and section, but it lives in the pull request's own files, so a pull request that changes it, the manifest, the tests and `AGENTS_SHA256` together passes. `HIDDEN` strips fenced code and HTML comments before the sentence match, and `<!--` is refused. Unpinned or contradicting text elsewhere in `AGENTS.md` is not caught. The Builder disclosed this in O86 item 7(a); I confirm it from the source.
- O86 row (read in full; 17,351 characters, 7 cells; the Decided-by cell says its messages are button text written by the Builder, not typed by the owner).

## Findings so far (reasoned from the text; attacks not run)

| # | Severity | Finding | Label |
| --- | --- | --- | --- |
| 1 | Medium | **An erratum is a new row that amends a rank-2 row.** The kind test is judged by the executing agent plus the owner-typed kind. The excluded list (date, expiry, number, ID, identifier, hash, path, URL, version, condition, decision) does not name negation or modal words. "May" to "may not", or "authorized" to "unauthorized", is a small edit that changes the decision. Fix before merge or in the activation row: make errata owner-only, or limit them to an edit a script can check (whitespace, punctuation, case). | ASSUMED (attack not run) |
| 2 | Medium | **The reader-search is conditional.** The search of the ledger, `scripts/` and `.github/` is part of "any independent review the change's risk tier requires". If the tier requires none, no record and no search is required, yet 7(e) names that search as the barrier against `scripts/validate-verification-registry.py` treating an evidence record as an anchor. Also, a review record "in the pull request description" is author-editable after the owner's SHA is bound: `--match-head-commit` binds the head commit, not the description. | VERIFIED from text; tier of a ledger row UNKNOWN (plan standard not read) |
| 3 | Medium (carry to the activation row) | **The activation check's required properties omit three things.** (a) The required check must be pinned to `app_id` 15368. Today's 9 checks are, but nothing in AGENTS.md or O86 requires it for the new one. A required context matches a commit status by name, so a status written with the shared account could satisfy an unpinned context (ASSUMED: PAT scope). (b) The check should fail when the pull request touches any file other than the ledger, since the "changes only the ledger" condition is otherwise the executing agent's self-check, and a pull request is judged by its own workflow files. (c) No length cap on an agent-mergeable row, while the owner approves "the full text" shown by the agent; a long row can hide text. The `gh` call that reads "required" is unspecified (classic protection vs rulesets; both are visible to `gh api`). | VERIFIED (a: protection output; b, c: text) |
| 4 | Low | **Void rule.** "These conditions" can be read to exclude the "only while this rule is active" precondition, which sits before the list. A void row stays on `main` with no marker a script or reader can see; scripts treat every row on `main` alike. The only record is the merge-commit body. Say that the owner's later row must name the void row. | VERIFIED from text |
| 5 | Low | The rule cites Sections 12 and 16 but does not say the executing agent must give the Section 12 items (current state, blast radius, failure modes, rollback, validation) before the merge, which Section 12 requires for any mutation including a merge to `main`. | VERIFIED from text |
| 6 | Low | The conditions "session other than the author's" and "not the builder or reviewer of any unit the row concerns" are self-attested. All actors share one GitHub account, so `gh` cannot confirm them. The owner's typed message is the real control. | VERIFIED from text and O86 7(c) |
| 7 | Info | `enforce_admins` is true, so `--admin` cannot bypass the required checks today; the rule's ban on `--admin` is defence in depth. A 40-hex SHA is SHA-1; GitHub applies collision detection, so I treat the head binding as adequate. | DOCUMENTED / VERIFIED |

## Not covered (UNKNOWN: no result)

- Re-run of the earlier findings and attacks (rounds 1 to 3, six records in this directory).
- Running `check-agent-contract.py`, `check-build-phase-adapters.py --strict` and `tests/test_check_agent_contract.py` on HEAD, and each scratch-copy attack (activation forgery, word-swap erratum, evidence record with attacker-chosen commit or hash, consistent weakening of pins, an appended contradicting sentence, whether the section pins cover every sentence).
- Whether today's behaviour is identical to O78 while inactive (the sentence "even when it can" was dropped; the text reads as equivalent).
- Whether any row up to O78 relied on a ledger row replacing a Section 14 or 15 authorization (O86 says UNKNOWN; I did not grep).
- Stale "only the owner merges" statements elsewhere (`docs/governance/*`, `docs/working-app-build-guide.md`, `docs/build-workflow.md`, the harness adapters).
- Plan standard tiering of a ledger row; precedence interplay with Section 0.
- Whether the design has converged: I cannot say. Findings 1 to 3 look like wording the activation row could carry, except finding 1, which I would settle in this pull request (make errata owner-only) because it changes what the allow-list means.

## Recommendation

Do not treat this as the fourth security review. Re-run it, or run the remaining steps above, before the owner decides on this pull request.
