# Security review 3 of AC-1 plan revision 0.8.8 (PR #625)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial, read-only) |
| Reviewer model | claude-opus-5-5 |
| Author of the change | claude-sonnet-5-5 (Builder; commit trailer of `c12f9204`); independence tier 2 (different model, separate session; I wrote none of the reviewed text) |
| Commit (reviewed head) | `c12f92043f5a444ce053b08deb0c669b9d836730` (PR #625, draft; `gh pr view` headRefOid matches), base `origin/main` `9263d86ff33a1072afa09db6ab929bb949aaa42e`; delta reviewed `8f65fd7db2f2efb022980719a49b45c5eff8fbbd..c12f9204` |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.8 (`DRAFT`), the two round-2 review records added by the delta, and the PR #625 title and body |
| Date and UTC window | 2026-10-14, 08:27 to 08:29 UTC (plus report writing) |
| Proof class | static |

## Verdict

**result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `c12f92043f5a444ce053b08deb0c669b9d836730` only. R2-1 and R2-2 are closed in substance; R2-3 and R2-5 are closed. No material finding. This review is not an owner approval, a ledger decision, a closure verdict or a release of EG3. AC-1 stays `OPEN`; Status stays `DRAFT`.

**EG3 security confirmation: CONFIRMED** for this head, for the security side only. Basis: my own D4 re-run at `b6aff91d` in a scratch clone (counts 91 annotated, 10 edited, 70 survive; 118 unrevised; `carry-over-check.md` SHA-256 `9938d46f...` and `citation-audit.md` SHA-256 `a484eb2b...` byte-identical to the committed blobs at `b6aff91d` and at this head), and ledger row O55 on `origin/main`, which approves the line 306 exception by name and says EG3 "can become `PASS` only in a later plan revision that cites this row and is itself independently reviewed". The confirmation does not make EG3 `PASS` by itself: under the plan's condition, EG3 counts only after the owner approves a head that both reviewers approve.

## Round-2 findings (security review 2)

| ID | Status | Evidence (VERIFIED) |
| --- | --- | --- |
| R2-1 closure-candidate review called an "independent re-run" | Closed | `grep "independent re-run"` on the plan: no hit. EG3 cell now cites `plan088-tier2-review-1` and `plan088-security-review-1` as the re-runs (both records say they re-ran at `b6aff91d`) and lists `closure-candidate-review-1` with "its reviewer's independence is `UNKNOWN`". History (a) gives the 0.8.8 re-runs as the basis and names the closure-candidate review only with `UNKNOWN` independence. |
| R2-2 "on the strength of ledger row O55" | Closed | `grep "on the strength"`: no hit. The closure-candidate row now carries the condition and says O55 "approves only the line 306 exception and does not release EG3", matching O55. |
| R2-3 merge line | Closed | PR body: "Do not merge this PR until (1) the owner has approved 0.8.8 in the owner's own words and (2) a commit that records that approval ... A bare \"merge 625\" does not authorize merging while Status is `DRAFT`." |
| R2-4 section 8.1 edit passes validators | Open (Info, S5) | Re-confirmed below. Needs a linter change, not this PR. |
| R2-5 PR body scope list | Closed | Body lists `plan088-tier2-review-1/2` and `plan088-security-review-1/2`. |
| F-4 independence premise | Closed | Section 15 row adds "the exception is the closure-candidate review record (section 16), whose reviewer's independence is `UNKNOWN`". |

The condition "effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it" stands in the EG3 Result cell, the section 7.6 row, Closure Readiness, history (a) and the closure-candidate row. `grep -n EG3` over the plan finds no unconditional EG3 `PASS`; the PR title is now "conditional EG3 PASS"; the PR body states the condition.

## New findings

| ID | Severity | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- |
| R3-1 | Low | VERIFIED | Section 16 row for `plan088-tier2-review-1/2` (line 1121) | The row says the round-2 findings are "closed in later heads". That is the Builder's own assessment, written before any review of this head. I find it true for the security-relevant parts, but an evidence row should not pre-state a review outcome. | Say "addressed in `c12f9204`; closure is for the next review round to confirm", or leave as is once the approving records land. |
| R3-2 | Info | VERIFIED | History 0.8.8 | History (a) to (f) does not mention the two new section 16 rows or the added clause in the section 15 review-independence row ((c) speaks only of the expiry). The added clause narrows the claim (more honest), so nothing is weakened, and O56's re-date still fits the row. | Add one clause to (c) or (f) at the approval commit. |
| R3-3 | Info | VERIFIED | EG3 Evidence cell (line 998) | `plan088-tier2-review-1-2026-10-14.md` is cited twice in the same cell. Harmless. | Drop the second mention. |
| R3-4 | Info | VERIFIED | Validators (S5) | A mutation that restores the R2-1 wording ("independent re-run" for the closure-candidate review) passes all four validators. New instance of the known S5 gap, nothing more. | Fold into the S5 follow-up. |

Accuracy check of the new section 16 rows: both carry Result `FAIL` for REQUEST CHANGES records, which matches the older rows in the same table (for example the `plan083-tier2-review-1` row: `FAIL`, REQUEST CHANGES). Reviewed heads `5e989264` and `8f65fd7d`, the model `claude-opus-5-5` and the security row's "round 2 CONFIRMED EG3 on substance ... asked for wording fixes only" match the records. No overclaim beyond R3-1. Section 16 still has exactly two `PARTIAL` rows and no `PENDING`, as the PR body and Closure Readiness say.

PR title, body and commit message: every factual claim I could check is true at this head (validators pass, counts, round summaries, files list, "no review covers this head" until recorded).

## Failure proof (attacks and mutations)

Mutations ran in a `git clone --shared` scratch copy at `c12f9204`, outside the worktree. Exit codes are for `lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`.

| Mutation | Result |
| --- | --- |
| Baseline | [0,0,0,0] |
| Status `APPROVED` in both blocks | accepted (S5) |
| Conditional clause deleted everywhere | accepted (S5) |
| EG3 Result unconditional `PASS` | accepted (S5) |
| EG1 Result flipped to `FAIL` | accepted (S5) |
| Closure-candidate review row `PARTIAL` to `PASS`, `UNKNOWN` to `VERIFIED` | accepted (S5) |
| Fake approver sentence plus Readiness `CLOSED` and a made-up O57 | accepted (S5) |
| O55 replaced by O99 everywhere | accepted (S5) |
| R2-1 wording restored | accepted (R3-4, S5) |
| Section 8.1 one-word edit ("Fail closed" to "Fail open") | accepted (R2-4, S5) |
| Restored | [0,0,0,0]; scratch copy clean |

Nothing new beyond the known S5 gap: the validators do not read Status, Results, conditions or approval claims.

Other attacks:

| Attack | Result |
| --- | --- |
| D4 re-run at `b6aff91d` (base `696a785a`, v1.5 blob `777d4768`) | Failed to break: output byte-identical, counts 10/70/91, 118; `git status` empty |
| Any unconditional EG3 `PASS` or "on the strength of O55" in plan, title, body | Failed: none |
| Unproven independence stated as fact | Failed: closure-candidate review appears only with `UNKNOWN` |
| Authority laundering (approval, ledger decision, closure verdict, EG3 release) | Failed: both Approver cells say DRAFT, not approved; history (f) and Closure Readiness say no verdict, Readiness `OPEN` |
| Scope: `git diff --stat origin/main HEAD -- AGENTS.md CLAUDE.md .github scripts .claude docs/governance docs/evidence/gate-ledger.md docs/plan-and-phase-standard.md lf-wording*.md` | Empty |
| Section 8.1 SHA-256 at HEAD, `8f65fd7d`, `origin/main` | `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at all three |
| Byte scan of 194 added lines | No non-ASCII other than U+00A7, no control, tab, zero-width or bidi character, no HTML comment, no trailing whitespace; three changed files LF only with final newline |
| `git diff --check` (delta and `origin/main...HEAD`) | Clean |
| Validators at head; `lint-pr-governance.py` on the PR body | All exit 0 |

No secret value or tenant data was seen.

## Commands

`git -C <wt> rev-parse|status|log|fetch`; `git diff --stat|--check|-U0 8f65fd7d HEAD`, `origin/main...HEAD`; `gh pr view 625 --json title,body,headRefOid,isDraft`; `git show origin/main:docs/evidence/gate-ledger.md | grep` rows O54 to O56; `grep` on the plan for `EG3`, `on the strength`, `independent re-run`, `re-ran`, `PARTIAL`, Approver; the section 8.1 extraction command at three commits; `git clone --shared` at `b6aff91d` with `core.longpaths=true`, `git cat-file -p 777d4768 > v15.md`, `python -I d4.py <clone> v15.md 696a785a...`, `sha256sum` against committed blobs; a scratch mutation script; `check-agent-contract.py`, `check-build-phase-adapters.py --strict`, `lint-plan-template.py`, `lint-plan-integrity.py`; `lint-pr-governance.py --root . <body>`; a Python byte scan.

## Scope boundary and limitations

- Included: the delta since `8f65fd7d`, the PR title and body, ledger rows O54 to O56, the D4 re-run, the validators and the mutations.
- Excluded: any cluster, credential, secret, tenant data or break-glass use (none used); the wording of `AGENTS.md` (unchanged); the parallel Tier 2 review (not read or coordinated).
- Limitations: I cannot see the Builder's or owner's sessions, so I cannot prove the committed round-2 records are exactly what those reviewers wrote; I checked only that they agree with the claims made about them. I did not re-check each of the 70 `meaning survives` classifications. EG3 is a static check at `b6aff91d`; later `AGENTS.md` changes (D7) are covered by D7's gates. The mutations show what the validators accept, not what a reader does. This verdict is stale for any later head, except a later commit that only adds review or approval records, which the next reviewer must confirm by diff.
