# Tier 2 review 2: AC-1 plan revision 0.8.8 (PR #625), delta re-check

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (adversarial, read-only); not the author |
| Reviewer model | `claude-opus-5-5` |
| Author of the change | `claude-sonnet-5-5` (Builder; commit trailer of `8f65fd7d`); independence tier 2 (different model, separate session; I wrote none of the reviewed text) |
| Commit (reviewed head) | `8f65fd7db2f2efb022980719a49b45c5eff8fbbd` (draft PR #625; `gh pr view` headRefOid matches), base `origin/main` `9263d86ff33a1072afa09db6ab929bb949aaa42e` |
| Previous reviewed head | `5e98926496f7f7a0247a9a0128bd3c5d6c9118c4` (round 1) |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.8 `DRAFT` and `docs/evidence/agent-contract-ac-1/closure-candidate-review-1-provenance-2026-10-14.md`; delta `git diff 5e989264 HEAD`; PR #625 title and body |
| Date and UTC window | 2026-10-14, 08:20 to 08:26 UTC |
| Scope boundary | The delta since round 1, the round-1 findings, ledger rows O51 and O54 to O56, the cited evidence files and the PR body and title. Not the security-specialist pass, not the contract wording, not a closure decision. |

## Result

**REQUEST CHANGES**, bound to `8f65fd7d` only. One material finding (R2-M1): one plan cell
and the PR title still state EG3 `PASS` without the condition, and the cell credits O55 with
releasing EG3, which O55 says it does not do. The fix is one cell and the title. All round-1
material findings (M1, M2, M3) are otherwise closed. Five non-material findings below.

## Closure of round-1 findings

| ID | Status | Label | Evidence |
| --- | --- | --- | --- |
| M1 / sec F-2 | Closed | VERIFIED | §16 `citation-audit.md` row no longer says the owner accepted the label; it says O55 "approves the section 15 residual for the line and does not mention the label". `citation-audit.md:44` classes line 12 `meaning survives`; `:49` classes line 306 `annotated` ("historical or immutable record"), as the row says. The §15 line 306 cell now discloses that the exception is listed in §15 and O55, not in D4, and states O55's independence condition. See N-a on the "conservative side" wording. |
| M2 | Closed | VERIFIED | EG3 Evidence cell cites `d1-security-review-1-2026-10-12.md`, `plan087-security-review-4-2026-10-13.md`, `plan088-tier2-review-1-2026-10-14.md` (all exist at HEAD; the last records the byte-identical D4 re-run) and says "the 0.8.8 security review must confirm EG3, otherwise EG3 stays `PENDING`". That meets the §13 criterion and §11 ("explicit part of EG1 and EG3 ... not the D1 author"), provided the confirming security record is added to §16 at approval (N-d). |
| M3 / sec F-1 | Closed | VERIFIED (text); UNKNOWN (what the owner meant) | Review row is `PARTIAL`; provenance note label is `ASSUMED`, quotes the full message, the Builder's question and both readings. The quoted question ("... say who produced the review of the closure candidate, if you know") agrees with the fragment round 1 read in the transcript; I did not see the chat. §16 has exactly two `PARTIAL` rows and no `PENDING`; history (d), Closure Readiness and the PR body all say so. |
| sec F-3 | **Partly open** | VERIFIED | The condition "effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it" is in the EG3 cell, the §7.6 row, Closure Readiness and history (a). It is missing in the §16 closure-candidate row and the PR title. See R2-M1. |
| N1 | Closed | VERIFIED | §7.6 prose adds "or covered by an owner-approved exception (line 306 ..., ledger row O55)". |
| N2 | Closed for the D5 row | VERIFIED | D5 review row now `786ea59e (reviewed head; the artifact landed in 696a785a)`; `d5-tier2-review-3` line 7 targets `786ea59e`; `git cat-file -t 786ea59e` = commit. See N-c for other rows. |
| N3 | Closed | VERIFIED | History (e) quotes "one four-sentence history passage", which is the 0.8.7 text of the d6 §16 row on `origin/main` (line 1096). |
| N4 | Closed | VERIFIED | §15 line 306 cell: "O55 lets only a revision that is itself independently reviewed set EG3 to `PASS`". |
| N5 | Closed | VERIFIED | Both Approver cells add "(... are recorded by O51 and O54)"; O51 quotes "I approve AC-1 plan revision 0.8.6 as in PR #612", O54 records 0.8.7. |
| sec F-4 | Open (not claimed) | VERIFIED | §15 review-independence row premise unchanged. The commit message claims only M1-M3, F-1..F-3. |
| sec F-5 | Closed | VERIFIED | Note says the clock time is not recorded. |
| sec F-6, F-7 | Open (info, not claimed) | VERIFIED | Unchanged; need a ledger row or a linter change. |

## New findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| R2-M1 | Yes | VERIFIED | Plan line 1120 (§16 `closure-record-candidate-2026-10-13.md` row, limitation cell); PR title | The cell reads "0.8.7 held at `PENDING` and 0.8.8 sets to `PASS` on the strength of ledger row O55". It has no condition, and it says O55 is what releases EG3. O55 says the opposite: "This row does not release EG3". This is the same pattern as round-1 M1 (crediting O55 with more than it says) and the residue of sec F-3. The PR title "EG3 PASS on O55, residual re-dated per O56" says the same, and on a squash merge it becomes the commit subject on `main`. | Cell: "0.8.8 sets to `PASS`, effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it (O55 approves the line 306 exception; it does not release EG3)". Retitle the PR, for example "AC-1 plan 0.8.8 (DRAFT): conditional EG3 PASS, residual re-dated per O56". |
| N-a | No | VERIFIED (text); ASSUMED (judgement) | §16 `citation-audit.md` row: "should have been classed `meaning survives` ... an error on the conservative side" | `annotated` sends a reader, through the redirect table's "before the merge" rule, to the v1.5 meaning, which §15 calls weaker. That is not obviously the conservative side. And if line 306 truly "survives", §8.8 item 3 and the O55 exception would not be needed, yet the plan relies on both. The claim does not change EG3 (O55 covers either reading). | Drop "an error on the conservative side", or say it is a reviewer's judgement that §15 does not share. |
| N-b | No | VERIFIED | History 0.8.8 (a) | It still gives "the closure-candidate review re-ran the D4 report ... byte-identical" as a basis for EG3, though that review's row is `PARTIAL` with independence `UNKNOWN`. The EG3 cell now also cites the 0.8.8 re-run. | Cite `plan088-tier2-review-1` (and the security re-run) instead of, or next to, the closure-candidate review. |
| N-c | No | VERIFIED | Note after §16; `carry-over-check.md` and `citation-audit.md` rows (bare `b6aff91d`) | The note says a bare SHA is a reviewed head where a review record exists. `d1-tier2-review-2` reviewed `ec3683a7`; `b6aff91d` is the D1 merge. | Add "(D1 merge)" to those two cells. |
| N-d | No | VERIFIED | §16; EG3 Evidence cell | EG3 now cites `plan088-tier2-review-1`, but §16 has no row for any plan 0.8.8 review record (the round-1 records are in the PR). | Add §16 rows for the 0.8.8 review records, including the confirming security review, in the approval commit. |
| N-e | No | VERIFIED | §15 review-independence row | sec F-4 still open: the premise "every review to date ... used Opus 5.5 or Fable 5.1" does not exclude the closure-candidate review, whose reviewer is not established (O56). | Add that exception to the row. |

No other unconditional EG3 `PASS` found: `grep -n EG3` over the plan shows the 0.8.7 history
(holds `PENDING`), history (a), §7.6, the EG3 cell, Closure Readiness and line 1120 only. The PR
body states the condition; only its title does not.

## Scope check

`git diff --stat origin/main HEAD`: four files, all under `docs/` (the plan, the provenance
note, and the two round-1 review reports). No change to `AGENTS.md`, the ODs, lf-wording files,
§8, the ledger, scripts or workflows. `git diff --check` is clean. The two review reports are
evidence added by the PR; the PR body does not list them under "Included" (minor).

## Failure proof (what I attacked)

| Attack | Result |
| --- | --- |
| Does any cell still say O55 accepted the `citation-audit.md` label? | Failed: removed. |
| Is the line 12 / line 306 classification in the row true? | Failed: `citation-audit.md:44` and `:49` match. |
| Do the files cited as EG3 security evidence exist and say what is claimed? | Failed: all exist; `plan088-tier2-review-1` records the D4 re-run. |
| Is the review row still `PASS` anywhere, or is a third `PARTIAL` or a `PENDING` left? | Failed: exactly two `PARTIAL`, no `PENDING`. |
| Does the provenance note hide the second reading or keep `DOCUMENTED`? | Failed: both readings and `ASSUMED`. |
| Is there any unconditional EG3 `PASS` left in the plan or PR? | **Succeeded**: line 1120 and the PR title (R2-M1). |
| Does any cell credit O55 with releasing EG3? | **Succeeded**: line 1120 (R2-M1). |
| Does the D5 tested commit `786ea59e` exist and match the review? | Failed: it does. |
| Does the bare-SHA note hold for every row? | **Succeeded** (N-c, non-material). |
| Does the PR touch files outside the plan and evidence? | Failed: docs only. |
| Validators and tests | All pass; they do not check Result values or approval claims (known gap S5), so they cannot catch R2-M1. |

## Commands

```text
git -C <wt> rev-parse HEAD; git fetch origin; git diff --stat origin/main...HEAD; git diff 5e989264 HEAD -- <plan> <note>
git log --oneline origin/main..HEAD; git log -1 --format=%B 8f65fd7d
git show origin/main:docs/evidence/gate-ledger.md | grep '^| O5[1-6]'
grep -n temporal-worker-service-plan docs/evidence/agent-contract-ac-1/citation-audit.md
grep -n EG3 / 306 / plan088 / PARTIAL / "Review independence" <plan>
git cat-file -t 786ea59e; grep 786ea59e d5-tier2-review-3-2026-10-12.md
git diff origin/main HEAD --check
python scripts/check-agent-contract.py                       -> passed (0)
python scripts/check-build-phase-adapters.py --strict         -> PASS (0)
python scripts/lint-plan-template.py <plan>                   -> passed (0)
python scripts/lint-plan-integrity.py <plan>                  -> passed (0)
gh pr view 625 --json body,headRefOid,isDraft,title; python scripts/lint-pr-governance.py --root . <body> -> passed (0)
python -m pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py -> 250 passed
```

## Limitations

- I could not see the owner's chat. The Builder's question in the provenance note is checked
  only against the fragment the round-1 reviewer quoted from the transcript.
- I did not re-run the D4 report; round 1 and the security review each did, at `b6aff91d`.
- No security pass, no cluster, credential or tenant-data access. Ledger quotations are taken
  as recorded.
- This verdict is stale for any later head.
