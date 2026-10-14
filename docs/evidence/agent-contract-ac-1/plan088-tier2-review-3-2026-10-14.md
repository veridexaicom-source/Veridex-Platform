# Tier 2 review 3: AC-1 plan revision 0.8.8 (PR #625), delta re-check

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (adversarial, read-only); not the author |
| Reviewer model | `claude-opus-5-5` |
| Author of the change | `claude-sonnet-5-5` (Builder; commit trailer of `c12f9204`); independence tier 2 (different model, separate session; I wrote none of the reviewed text) |
| Commit (reviewed head) | `c12f92043f5a444ce053b08deb0c669b9d836730` (draft PR #625; `gh pr view` headRefOid matches), base `origin/main` `9263d86ff33a1072afa09db6ab929bb949aaa42e` |
| Previous reviewed head | `8f65fd7db2f2efb022980719a49b45c5eff8fbbd` (round 2) |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.8 `DRAFT`; delta `git diff 8f65fd7d HEAD` (plan plus the two round-2 review records); PR #625 title and body |
| Date and UTC window | 2026-10-14, 08:27 to 08:35 UTC |
| Scope boundary | The delta since round 2, the round-2 findings of both reviews, ledger rows O55 and O56, the cited evidence files, the PR title and body. Not the security-specialist pass, not the contract wording, not a closure decision. |

## Result

**APPROVE WITH NON-MATERIAL FINDINGS**, bound to `c12f9204` only. Every round-2 material
finding (Tier 2 R2-M1, security R2-1, R2-2) is closed in the actual text. No unconditional EG3
`PASS` and no claim that O55 releases EG3 remains in the plan, the PR title or the PR body.
Five non-material findings below (wording and accuracy; none changes a gate, a Result or an
authority claim). This is not an owner approval, a ledger decision or a closure verdict. AC-1
stays `OPEN`; EG3 still needs the security review of this head and the owner's approval.

## Closure of round-2 findings

| ID | Status | Label | Evidence |
| --- | --- | --- | --- |
| R2-M1 / sec R2-2 (§16 closure-candidate row) | Closed | VERIFIED | Line 1123 now reads "0.8.8 sets to `PASS`, effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it; ledger row O55 approves only the line 306 exception and does not release EG3". Matches O55 ("This row does not release EG3"). |
| R2-M1 (PR title) | Closed | VERIFIED | Title is "AC-1 plan 0.8.8 (DRAFT): conditional EG3 PASS, residual re-dated". |
| sec R2-1 (EG3 cell, history (a)) | Closed | VERIFIED | EG3 cell: closure-candidate review "reports the same re-run, but its reviewer's independence is `UNKNOWN`"; cites `plan088-tier2-review-1` and `plan088-security-review-1` as the re-runs (both records say they re-ran D4 at `b6aff91d`, byte-identical) and `plan088-security-review-2` as "CONFIRMED on substance, REQUEST CHANGES on wording at `8f65fd7d`", which matches that record's verdict block. History (a) now gives the 0.8.8 re-runs as the basis. `grep "independent re-run"` over the plan: no hit. See R3-3. |
| N-a "conservative side" | Closed, with a new wording issue | VERIFIED | Phrase removed (grep: no hit). The replacement clause has its own problem (R3-2). `citation-audit.md:44` (line 12, `meaning survives`) and `:49` (line 306, `annotated`, "historical or immutable record") match the row. |
| N-b | Closed | VERIFIED | Same as R2-1. |
| N-c bare `b6aff91d` | Closed | VERIFIED | Both rows now read "`b6aff91d` (D1 merge; the Tier 2 review covered `ec3683a7`)"; `d1-tier2-review-2` line 7 targets `ec3683a7`; both SHAs resolve. |
| N-d rows for 0.8.8 records | Closed | VERIFIED | Lines 1121 and 1122 list the four records; all exist at HEAD; heads `5e989264` and `8f65fd7d` resolve and match each record's "Commit (reviewed head)"; Result `FAIL` matches REQUEST CHANGES and the table's older convention (lines 1103-1105, 1111). See R3-4. |
| F-4 / N-e independence premise | Closed | VERIFIED | §15 row adds "the exception is the closure-candidate review record (section 16), whose reviewer's independence is `UNKNOWN`". Consistent with O56 ("does not establish that the reviewer ... was independent (that remains `UNKNOWN`)"). O56 limits only what O56 changes, so the extra disclosure does not conflict. See R3-5. |
| R2-3 merge line | Closed | VERIFIED | PR body: do not merge until (1) the owner approved 0.8.8 in the owner's own words and (2) an approval commit is on the branch; a bare "merge 625" does not authorize merging while `DRAFT`. Coherent. |
| R2-5 PR scope list | Closed | VERIFIED | "Files:" names the plan, the provenance note and all four review records. |
| R2-4, F-6, F-7, S5 | Open (Info, not claimed) | VERIFIED | Validator gaps; need a linter change. |

Section 16 Result count (parsed by column): 2 `PARTIAL`, 0 `PENDING`. Matches Closure Readiness
and the PR body.

## New findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| R3-1 | No | VERIFIED | PR body, "Risk and rollback" | "EG3 `PASS` rests on an owner exception for a known unfixed wrong classification." O55 approves the unedited line 306 citation, not the `citation-audit.md` label; the "Included" bullet of the same body says "O55 is not claimed to cover the label". The two sentences disagree, and the body becomes the squash commit message. | "rests on an owner exception for the unedited line 306 citation (O55); the audit's wrong label for that line stays uncorrected". |
| R3-2 | No | VERIFIED (text); ASSUMED (judgement) | §16 `citation-audit.md` row (line 1100) | New clause: "the `annotated` label points a reader to the weaker v1.5 meaning, which is why the exception is needed". The reason the exception is needed is that §8.8 item 3 names line 306 and it was not edited (§15 line 1048 says exactly that); a corrected label would not remove that need. The clause also makes a comma splice with the previous one. A reader could think fixing the label removes the exception. | "...as line 12 of the same plan is; the `annotated` label sends a reader to the weaker v1.5 meaning. The exception is needed because §8.8 item 3 names this line and it was not edited." |
| R3-3 | No | VERIFIED | EG3 Evidence cell (line 998) | `plan088-tier2-review-1-2026-10-14.md` is cited twice: in the new combined entry and again in the old trailing entry. | Delete the trailing duplicate. |
| R3-4 | No | VERIFIED | §16 Tier 2 row (line 1121), Commands cell | Lists "D4 report re-run at `b6aff91d`" for both records; `plan088-tier2-review-2` says "I did not re-run the D4 report". | "D4 report re-run at `b6aff91d` (review 1 only)". |
| R3-5 | No | VERIFIED | History 0.8.8 | The entry does not record two changes made in this revision: the new text of the §15 review-independence risk cell (item (c) mentions only the expiry) and the §16 rows for the 0.8.8 review records. The PR body mentions the rows. | Add both to (c) and (f), or a (g). |

Info: `plan088-security-review-2` confirms EG3 at `8f65fd7d`, not at this head. The EG3 cell's
own condition ("the 0.8.8 security review must confirm EG3, otherwise EG3 stays `PENDING`")
still requires the security review of the approved head to carry that confirmation forward.

## Failure proof (what I attacked)

| Attack | Result |
| --- | --- |
| Any unconditional EG3 `PASS` left (grep `EG3`, `PASS`, `on the strength` over plan, title, body) | Failed: every EG3 `PASS` carries the condition; "on the strength" has no hit. |
| Any cell crediting O55 with releasing EG3 | Failed: none; line 1123 says O55 does not. |
| Any text calling the closure-candidate review independent | Failed in the plan (all say `UNKNOWN`). |
| Any text crediting O55 with the label | **Succeeded** in the PR body risk line (R3-1, non-material). |
| Do the new §16 rows cite real files, real heads and the right verdicts | Failed: all exist and match; one Commands-cell overstatement (R3-4). |
| Is a third `PARTIAL` or any `PENDING` left | Failed: 2 and 0. |
| Is the §15 independence edit consistent with O56 | Failed: consistent. |
| Is the "annotated label" sentence accurate | **Partly succeeded**: the label facts are right; the causal clause is not (R3-2). |
| Does the history entry describe every change of the revision | **Succeeded** (R3-5, non-material). |
| Scope outside the plan and evidence | Failed: six files, all under `docs/`; no `AGENTS.md`, OD, lf-wording, §8, ledger or script change; `git diff --check` clean. |
| An owner reading only the PR body | Would get the merge rule and the EG3 condition right; could misread the risk line (R3-1). |
| An owner reading only the EG3 Result cell | Sees `PASS` first, then the condition; the validators would not catch a deleted condition (S5, known). |

## Commands

```text
git -C <wt> rev-parse HEAD; git fetch origin; git log --oneline origin/main..HEAD; git log -1 --format=%B HEAD
git diff --stat origin/main...HEAD; git diff 8f65fd7d HEAD -- <plan>; git diff --check origin/main...HEAD
gh pr view 625 --json title,body,headRefOid,isDraft
git show origin/main:docs/evidence/gate-ledger.md | grep '^| O5[56]'
git cat-file -t 5e989264 8f65fd7d ec3683a7 b6aff91d   -> commit (each)
grep -n temporal-worker-service-plan docs/evidence/agent-contract-ac-1/citation-audit.md (lines 44, 49)
grep on the plan for EG3, 306, "on the strength", "conservative", "independent re-run"; python column parse of §16 Result cells
python scripts/check-agent-contract.py                       -> 0
python scripts/check-build-phase-adapters.py --strict         -> 0
python scripts/lint-plan-template.py <plan>                   -> 0
python scripts/lint-plan-integrity.py <plan>                  -> 0
python scripts/lint-pr-governance.py --root <wt> <PR body>    -> passed (0)
python -m pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py -> 250 passed
```

## Limitations

- Targeted to the delta since `8f65fd7d`; earlier text was covered by rounds 1 and 2.
- I did not re-run the D4 report; three earlier records did, at `b6aff91d`.
- I cannot see the owner's or Builder's session, nor prove the committed round-2 records are
  byte-for-byte what those reviewers wrote; I checked that their stated heads and verdicts match
  how the plan cites them.
- No security pass, no cluster, credential or tenant-data access.
- This verdict is stale for any later head.
