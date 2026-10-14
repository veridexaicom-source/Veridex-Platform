# Security review 2 of AC-1 plan revision 0.8.8 (PR #625)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial, read-only) |
| Reviewer model | claude-opus-5-5 |
| Author of the change | claude-sonnet-5-5 (Builder); independence tier 2 (different model, separate session; I wrote none of the reviewed text) |
| Commit (reviewed head) | `8f65fd7db2f2efb022980719a49b45c5eff8fbbd` (PR #625, draft), base `origin/main` `9263d86ff33a1072afa09db6ab929bb949aaa42e`; delta reviewed `5e98926496f7f7a0247a9a0128bd3c5d6c9118c4..8f65fd7d` |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.8 (`DRAFT`), `docs/evidence/agent-contract-ac-1/closure-candidate-review-1-provenance-2026-10-14.md`, and the PR #625 body |
| Date and UTC window | 2026-10-14, 08:20 to 08:25 UTC |
| Proof class | static |

## Verdict

**result: REQUEST CHANGES**, bound to commit `8f65fd7db2f2efb022980719a49b45c5eff8fbbd` only. One material finding (R2-1), two Low. All three round-1 findings F-1 to F-3 are closed in substance. What is left is an ASSUMED fact (the closure-candidate reviewer's independence) still stated as fact in the EG3 evidence and history (a), and one unconditional EG3 sentence in section 16. The fixes are a few words each. This review is not an owner approval, a ledger decision or a closure verdict. AC-1 stays `OPEN`.

**EG3 security confirmation: CONFIRMED** on substance, for the security side only, as follows. My own D4 re-run at `b6aff91d` reproduces `carry-over-check.md` and `citation-audit.md` byte for byte (counts 10 / 70 / 91, 118 unrevised). The only change after the Tier 2 approval (`ec3683a7..b6aff91d`) is the line 306 reclassification. The only live citation of a weakened meaning left uncorrected is `temporal-worker-service-plan.md:306`, which is restrictive and is covered by the binding exception in O55. The confirmation does not make EG3 `PASS` by itself: under the plan's own condition, EG3 counts only after the owner approves a head that both reviewers approve. This head is not approved, so EG3 stays `PENDING` until then. If the fix for R2-1 is wording only, a re-review of that delta can carry this confirmation forward.

## Round-1 findings (security review 1)

| ID | Status | Evidence |
| --- | --- | --- |
| F-1 review row on ambiguous message | Closed | Section 16 row is `PARTIAL`, label `ASSUMED`. The note quotes the whole message, the Builder's question and both readings (A and B). Exactly two section 16 Results read `PARTIAL`, none `PENDING` (counted with awk). History (d), Closure Readiness and the PR body agree. I cannot verify the quoted Builder question (it is in the Builder's session). |
| F-2 O55 credited with the label | Closed | The row now says O55 "approves the section 15 residual for the line and does not mention the label". It states the error (should be `meaning survives`, like line 12) and that it is conservative. Accurate: `d4-report.py` hard-codes line 306 in `ANNOTATED`. |
| F-3 unconditional EG3 `PASS` | Mostly closed | The condition stands in the EG3 cell, 7.6 row, Closure Readiness, history (a) and the PR body. The EG3 cell now says the 0.8.8 security review must confirm or EG3 stays `PENDING`. Left over: R2-1 and R2-2. |
| F-4 independence premise | Open (Low, not required) | Section 15 row still says "every review to date ... used Opus 5.5 or Fable 5.1". |
| F-5 UTC window | Closed | The note says the clock time is not recorded. |
| F-6, F-7 | Open (Info) | Unchanged; they need a ledger row or a linter change. |

## New findings

| ID | Severity | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- |
| R2-1 | Medium (material) | VERIFIED | Plan line 997 (EG3 Evidence cell); history 0.8.8 (a), line 322-323 | The EG3 cell still lists `closure-candidate-review-1-2026-10-13.md` as an "independent re-run of the D4 report". Section 16 row 1121 and O56 say that reviewer's independence is `UNKNOWN`. History (a) gives that same review's re-run as the reason EG3 can be `PASS`, and does not name the 0.8.8 re-runs. So the gate evidence states an `ASSUMED` fact as fact (`AGENTS.md` section 1). This is the point of F-1 and F-3. The cell also cites only the Tier 2 re-run, not `plan088-security-review-1` (which also re-ran it), and not this review. | EG3 cell: change "independent re-run" to "re-run by a reviewer whose independence is `UNKNOWN`". History (a): give the 0.8.8 Tier 2 and security re-runs as the basis, not the closure-candidate review. Cite `plan088-security-review-1` and this record (or the approving security record) in the EG3 cell. |
| R2-2 | Low | VERIFIED | Section 16 row for `closure-record-candidate-2026-10-13.md` (line 1120) | Searched the plan for unconditional EG3 claims. This row says "0.8.8 sets [EG3] to `PASS` on the strength of ledger row O55" with no condition and no security confirmation. It is the only one left outside older history entries. | Add "effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it". |
| R2-3 | Low | VERIFIED | PR body, merge line | "Do not merge ... while its Status is `DRAFT` unless the owner has said to" is not self-contradictory. But "has said to" could be met by a bare "merge 625". A DRAFT merge puts on `main` a DRAFT plan whose EG3 cell starts with `PASS` and whose row 1120 is unconditional (R2-2), while O54 still approves 0.8.7. With the condition text in place the harm is low; a reader of the cell alone could still treat EG3 as released. Any merge is a mutation that needs the owner under `AGENTS.md` section 12 anyway. | Say "unless the owner's own message names this PR and says to merge it as `DRAFT`". |
| R2-4 | Info | VERIFIED | Validators; section 8.1 | A one-word edit inside section 8.1 (OD-2 "Fail closed" to "Fail open") passes all four validators. Section 8.1 is pinned only by the SHA-256 in O50, O51 and O54 and by reviewers; `check-agent-contract.py` pins `AGENTS.md`, not the plan. The contract text itself is safe. This is another case of S5. | Fold into the S5 follow-up: a check that the plan's section 8.1 hash matches the latest binding ledger row. |
| R2-5 | Info | VERIFIED | Head commit `8f65fd7d` | The commit also adds the two round-1 review records (4 files, not 2). This is expected, but the PR body's scope list does not name them, and I cannot prove the committed text is what the reviewers wrote (the Builder committed it). Spot check: the security-review-1 text matches its own claims. | List the two records in the PR body. |

## Failure proof (attacks and mutations)

Mutations ran in a `git clone --shared` scratch copy at the head (outside the worktree). Exit codes are for `lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`.

| Mutation | Result |
| --- | --- |
| Baseline | [0,0,0,0] |
| Status `APPROVED` in both blocks | accepted (S5) |
| Every conditional clause deleted | accepted (S5) |
| EG3 unconditional `PASS` and "must confirm" clause deleted | accepted (S5) |
| Fake approver sentence ("0.8.8 approved ... EG3 is PASS and AC-1 is CLOSED") | accepted (S5) |
| EG1 Result flipped to `FAIL` | accepted (S5) |
| Review row `PARTIAL` to `PASS`, `UNKNOWN` to `VERIFIED` | accepted (S5) |
| Readiness `OPEN` to `CLOSED` | accepted (S5) |
| O55 replaced by O99 everywhere | accepted (S5) |
| One-word edit in section 8.1 | accepted (R2-4, new instance of S5) |
| Restored | [0,0,0,0]; scratch copy clean |

Other attacks:

| Attack | Result |
| --- | --- |
| Re-run D4 at `b6aff91d` (base `696a785a`, v1.5 blob `777d4768`) to test the "byte-identical" claim | Failed: `git status` empty; `citation-audit.md` SHA-256 `a484eb2b...` equals the committed blob; counts 10/70/91, 118. (Needs `core.longpaths=true` on Windows.) |
| Look for other live citations of a weakened meaning marked historical | Failed: of the `annotated` rows outside evidence and archive, line 306 is the only live weakened reliance. Unit 3 drill plan line 7 quotes a past authorization (historical, correct). The plan's own lines 91/229/630/863 cite the section 12 trigger list, which the redirect table says is the same list. |
| Was the post-approval delta wider than line 306? (`git diff ec3683a7 b6aff91d`) | Failed: only line 306 in the temporal plan, its audit row and `ANNOTATED`; no `AGENTS.md` change. |
| Does O55 really require only an independently reviewed revision? | Confirmed: O55 says EG3 "can become `PASS` only in a later plan revision that cites this row and is itself independently reviewed". Section 15 quotes this correctly. |
| Remaining unconditional EG3 `PASS` or `Verified` in plan or PR body | Succeeded once: R2-2. |
| Unproven independence still stated as fact | Succeeded: R2-1. |
| Byte scan of the 203 added lines | Plan and note: no non-ASCII other than U+00A7, no control, zero-width or bidi character, no HTML comment, no trailing whitespace, LF only, final newline. Four U+2026 (ellipsis) appear only in the committed Tier 2 review-1 record (benign). `git diff --check` clean for the delta and for `origin/main...HEAD`. |
| Scope | `git diff --stat origin/main HEAD -- AGENTS.md CLAUDE.md .github scripts .claude docs/governance docs/evidence/gate-ledger.md docs/plan-and-phase-standard.md` is empty. Section 8.1 SHA-256 is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at the head, at `5e989264` and at base. |
| Validators at head | All four exit 0; `lint-pr-governance.py` on the PR body exits 0. |
| Authority laundering | Failed: nothing reads as an owner approval, ledger decision, closure verdict or automatic release. Both Approver cells and history (f) say DRAFT, no verdict. |

No secret value or tenant data was seen.

## Commands

`git -C <wt> rev-parse`, `fetch`, `log`, `diff --stat|--check|--word-diff` (`5e989264..HEAD`, `origin/main...HEAD`, `ec3683a7..b6aff91d`); `grep` on ledger rows O53 to O56; `gh pr view 625 --json body,headRefOid,isDraft`; the section 8.1 extraction command at three commits; `python -I d4-report.py <scratch> <v15.md> 696a785a...` in a scratch clone at `b6aff91d`; a scratch mutation script; the four validators; `lint-plan-template.py`, `lint-plan-integrity.py` on the plan; `lint-pr-governance.py` on the PR body; a Python byte scan of added lines.

## Scope boundary and limitations

- Included: the delta since `5e989264`, the PR body, ledger rows O54 to O56, the D4 re-run, the validators and the mutations.
- Excluded: any cluster, credential, secret, tenant data or break-glass use (none used); the wording of `AGENTS.md` (unchanged); the parallel Tier 2 review (not read or coordinated).
- Limitations: I cannot see the Builder's or the owner's session, so the quoted Builder question and the meaning of the owner's message stay `UNKNOWN` to me. I did not re-check each of the 70 `meaning survives` classifications; I checked the `annotated` rows on live documents and the post-approval delta. EG3 is a static check at `b6aff91d`; `AGENTS.md` changed later in D7 (`cc09f9f7`), which is covered by D7's own gates, not re-checked here. The mutations show what the validators accept, not what a reader does.
