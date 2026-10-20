# Tier 2 review 4 of pull request #690 (ledger row O86, draft 4): INCOMPLETE

**Role:** Reviewer (independent of the Builder, the Security Reviewer and the six earlier reviewers). Harness and model: Claude Code, `claude-sonnet-5-5`.
**Head reviewed:** `dc88493386958ffd6536086ef7bb899d3f41208a` (branch `docs/agents-md-agent-merges-ledger`), base `origin/main` `46409a2d3648f818a5238e55f69aecfcf5db29f1`. `git fetch origin` run first; the head did not move during this review.

## Verdict: INCOMPLETE (not a PASS)

The usage limit was reached before the review finished. The mandatory attack list was not completed (see "Not done"). What was done found no High finding. It found several Medium and Low points, all of which look like wording that the activation row could close. This record does not clear the pull request. A fresh Reviewer must finish the "Not done" list before the owner relies on it.

## Done and VERIFIED (direct runs in my own checkout at `dc884933`)

| Check | Result |
| --- | --- |
| `python3 scripts/check-agent-contract.py` | Passed. |
| `python3 scripts/check-build-phase-adapters.py --strict` | Passed. |
| `sha256sum AGENTS.md` | `e6e8bfd7...87fd`, equal to `AGENTS_SHA256` in `scripts/check-build-phase-adapters.py`. |
| `--write-manifest` on a scratch copy (`git archive HEAD`) | Manifest byte-identical to the committed one (SHA-256 `12bdc48f...2802` both). Reproducible. |
| `pytest` on the five files named in the brief | 356 passed. |
| Test count | 43 new tests = 13 pins x 3 parametrised tests + 4 content tests. Matches row O86. |
| Pin count | 13 pins: 9 Governing Decisions, 4 Agent Roles. Matches row O86. All 13 are in `FLOOR` and in the manifest. |
| Row O86 internal arithmetic | The list of nine and four pin ids is correct. |

## Findings (from reading the text; not yet attacked experimentally)

No finding is High. Labels follow AGENTS.md Section 1.

1. **Medium: the ledger/`scripts/`/`.github/` search is tied to a review that may not be required.** `AGENTS.md` Governing Decisions, execution paragraph: "any independent review that the change's risk tier requires is recorded ... with ... the result of a search". If the tier of an erratum or evidence-record pull request requires no independent review, nobody has to run the search that is meant to stop a row being used as a trigger or acceptance. I did not read `docs/plan-and-phase-standard.md` Section 14 to learn which tier applies (`UNKNOWN`). Fix: make the search a separate condition of the executor.
2. **Medium: "the owner's message and its time" may be unsatisfiable.** `ASSUMED`: an agent in a chat harness has the date but usually no timestamp for a typed message. Because "a merge ... that does not meet every one of these conditions does not bind the row", the rule would either void every merge or invite an invented time. Fix: say what the agent records (for example the UTC time the executor received it by its own clock, or the turn reference).
3. **Medium (activation row, not this pull request): "owner-only" marking versus `enforce_admins`.** `ASSUMED` from the brief that `enforce_admins` is true. A required check that fails for a non-conforming ledger change blocks the owner as well; a check that passes with "owner-only" in its output makes `success` ambiguous, because "that statement" in the rule refers to "says so". The activation row must fix the exact output text the agent matches and the owner's route to merge. Reconciling this is possible; the paragraph does not yet make it unambiguous.
4. **Low/Medium: a real flow takes two merges and a second commit.** The review record must be "already merged to `main`" and must name the ledger pull request's head SHA, while the ledger pull request may change only the ledger. So the record goes in a separate pull request, merged by the owner, and the "Decided by" link needs the pull request number, which exists only after opening, so it is a second commit that moves the head. Feasible (strict status checks are off per the owner's memory notes, so the ledger pull request need not be updated), but the text does not say it; add it to the activation row.
5. **Low/Medium: required checks match by name.** Pin the GitHub Actions app id of the required check in the activation row, so another status source cannot post the same context (`DOCUMENTED` GitHub behaviour; not tested here).
6. **Low: "its own role" in the merge body contradicts "acts in no role of the roles table".** Wording fix ("executor").
7. **Low: the rule "an ID higher than every earlier ID" would fail the check for #689 (O85) once O86 merges.** Row O86 item 7(g) notes the gap; the activation row should say how a late lower ID is handled.
8. **Low: scope.** Adding Sections 14 and 15 to the "never replaces an owner authorization" sentence takes effect at merge, not at activation, and row O86 item 5 admits it did not check whether an earlier row relies on the old reach (`UNKNOWN`). I did not check either.
9. **Low: row O86 item 4 says the shared-account sentence "stays in the same paragraph".** The original was its own paragraph; it now closes the activation paragraph. Imprecise only.
10. **Observation: the 43 tests are mostly regression guards on the pinned text.** The content tests assert phrases against the manifest sentence text, which `FLOOR` already pins by hash. They cannot catch a contradicting sentence added elsewhere in `AGENTS.md`. That gap is disclosed in O86 item 7(a); `.github/CODEOWNERS` lists `AGENTS.md`, the validator, its test and the ledger, but O86 item 7(a) says code-owner review is off (I did not re-verify that setting).

## Not done (must be finished by a fresh Reviewer)

- Mutation runs on scratch copies to show that the 43 tests fail when they should (weaken `AGENTS.md`, the manifest, `FLOOR`).
- `gh pr merge --help` check of `--match-head-commit`, `--merge`, `--squash`, `--subject`, `--body`; the read of branch protection with `gh api`.
- Reading the plan standard (Tier 2 rules, Section 14 risk tiers, owner-reserved decisions), `docs/build-workflow.md` (step 8), `docs/governance/review-checklist.md`, and testing row O86 item 6 (consistency argument) against them.
- Checking the factual claims in row O86 and the PR body: the round 3 counts, the "12 hex digits in about four minutes" claim, the line references in item 7(h), the two scripts named in item 7(e), the AC-1 plan expiry, and statements about O47, O82 item (4), O84.
- A search for other documents and skills that assume "only the owner merges" and are not listed in item 7(h).
- Reading the six earlier records in this folder and giving the status (closed / partly closed / open) of each of their findings on this head.
- Whether the design has converged: not judged. In what I read, the draft is tighter than the earlier ones and I found nothing High, but I cannot say that without the items above.

## Earlier findings

Not assessed (records not read in this pass).
