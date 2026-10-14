# Tier 2 review 1: AC-1 plan revision 0.8.8 (PR #625)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (adversarial, read-only); not the author |
| Reviewer model | `claude-opus-5-5` |
| Author of the change | `claude-sonnet-5-5` (Builder); independence tier 2 (different model) |
| Commit (reviewed head) | `5e98926496f7f7a0247a9a0128bd3c5d6c9118c4` (draft PR #625), base `origin/main` `9263d86ff33a1072afa09db6ab929bb949aaa42e` |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.8 `DRAFT` and the new file `docs/evidence/agent-contract-ac-1/closure-candidate-review-1-provenance-2026-10-14.md`; delta `git diff origin/main...HEAD` |
| Date and UTC window | 2026-10-14, 08:12 to 08:20 UTC |
| Scope boundary | The plan delta, ledger rows O54 to O56, the cited evidence files and the PR body. Not the security-specialist pass, not the contract wording, not a closure decision. |

## Result

**REQUEST CHANGES**, bound to `5e989264` only. Three material findings (M1 to M3), all
wording or evidence fixes; no change to `AGENTS.md`, section 8 or the ledger is needed.
Most claims check out. EG3 `PASS` can stand once M1 and M2 are fixed.

## What checks out (VERIFIED unless stated)

- (a) O55 is a binding row: appended after O54 by `9c8ec107`, which adds one line and edits
  no earlier row; "Decided by" quotes a dated owner message that names the line 306
  exception. It approves that exception by name, does not release EG3 itself, and says EG3
  "can become `PASS` only in a later plan revision that cites this row and is itself
  independently reviewed". 0.8.8 cites O55; the condition is met only once this and the
  security review approve before merge (also the point of `plan087-security-review-4` SR4-1).
- D4 re-run: I re-ran `d4-report.py` myself in a scratch worktree at `b6aff91d` (base
  `696a785a…`, v1.5 blob `777d4768…`). `carry-over-check.md` and `citation-audit.md` came
  out byte-identical (empty `git status`), counts 171 = 91/10/70, 118 unrevised. The three
  files are unchanged from `b6aff91d` to the head. So the "byte-identical" claim no longer
  rests only on the closure-candidate review.
- Section 8.8 item 3: of the five named live citations, four are `edited` in
  `citation-audit.md`; only `temporal-worker-service-plan.md:306` is not, and O55 covers it.
- (b) 7.6 row reads `Yes (static)`, effective maturity "once this revision is approved".
- (c) Section 15 review-independence expiry is 2026-11-12 citing O56; the line 306 cell
  mentions O55.
- (d) `git diff --stat ec3683a7 b6aff91d`: of the three D4 evidence files only
  `citation-audit.md` and `d4-report.py` changed (`carry-over-check.md` did not). Section 16
  has exactly one `PARTIAL` row (closure candidate) and no `PENDING` Result.
- (e) The 0.8.7 history entry is not edited. O54 is the 0.8.7 row. `27d58b74..0021fd90`
  added three sentences and dropped "on its single-ID form".
- (g) Both Document Control blocks: `DRAFT`, `0.8.8`, 2026-10-14; both Approver cells say
  0.8.8 is a DRAFT, not approved.
- (h) Only two files change. No edit to `AGENTS.md`, ODs, lf-wording, section 8, manifest,
  scripts, workflows or ledger.
- (i) PR body passes `lint-pr-governance.py`; its claims match the diff.
- All checks pass (commands below).

## Findings

| ID | Material | Label | Where I looked | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| M1 | Yes | VERIFIED | §16 `citation-audit.md` row; O55 text; `citation-audit.md` line 49; plan §8.8 item 3 | The row says the file's wrong label for line 306 ("historical or immutable record") is a gap that "the owner accepted … in ledger row O55". O55 approves the line 306 *residual* as the item 3 exception. It says nothing about the mislabel in `citation-audit.md`. This overstates an owner decision. Also, item 3 asks for the exception to be "listed … in D4"; it is listed in §15 and O55, not in D4, and nothing says so. | Reword: "O55 approves the line 306 exception; the audit's 'historical or immutable record' label stays wrong and is not corrected (append-only evidence); the exception is recorded in §15 and O55 rather than in D4, a disclosed deviation from item 3's wording." PASS can then stand. |
| M2 | Yes | VERIFIED | §13 EG3 criterion ("the security-specialist pass confirms"); EG3 Evidence cell; §11 ("explicit part of EG1 and EG3"); `d1-security-review-1` target `a97f605f` | EG3 is set to `PASS` but its Evidence cell cites no security-specialist record. The only D1-D4 security review covers `a97f605f`, before `ec3683a7` and the unreviewed F-1 delta. `plan087-security-review-4` looked at the line 306 residual's reasoning only. One required condition of the gate has no cited evidence. | Cite `d1-security-review-1` (pre-F-1) and `plan087-security-review-4`, and say that the 0.8.8 security review must confirm EG3 (F-1 delta plus the O55 exception) before the result counts; if it does not, keep EG3 `PENDING`. |
| M3 | Yes | VERIFIED (message text and context); UNKNOWN (who did the review) | Provenance note; PR body "Authority"; this session's transcript (owner message 08:09:40Z and the Builder turn before it) | The whole PASS for the closure-candidate review rests on one message: "draft 0.8.8 review done by tier 2 adversarial opus 5.5". The Builder had asked "say who produced the review of the closure candidate", so the note's reading is plausible. But the same words can also mean "draft 0.8.8; have its review done by a Tier 2 adversarial Opus 5.5". The note leaves out both the question and this second reading. The repository cannot authenticate the statement (the pasted review names no model). Also, `DOCUMENTED` in `AGENTS.md` §1 means official docs or ADRs, not a chat statement. | Either keep the row `PARTIAL`, or get the owner to confirm the reviewer's identity in plain words (for example in the 0.8.8 approval message) and quote that. Add the Builder's question and the second reading to the note. Label it "owner attestation, unauthenticated" rather than `DOCUMENTED`. |
| N1 | No | VERIFIED | §7.6 prose | The text says no citation "lost its meaning without being corrected" and that "the security pass" confirms. Line 306 is an approved exception, not corrected. | Add "except the owner-approved exception of O55". |
| N2 | No | VERIFIED | Tested-commit note after §16; D5 review row (`696a785a`); `d5-tier2-review-3` target `786ea59e` | The corrected note says a bare SHA is a reviewed head "where a review record exists". The D5 review row has bare `696a785a`, the D5 merge, but its review was at `786ea59e`. The correction is still wrong for at least this row. | Write `696a785a (D5 merge)`, or reword the note. |
| N3 | No | VERIFIED | History 0.8.8 (e); approved 0.8.7 text line 1096 | The history says the change "was not 'one history sentence'". The approved 0.8.7 text says "one four-sentence history passage"; the quoted words are from an earlier draft. | Quote "one four-sentence history passage". |
| N4 | No | VERIFIED | §15 line 306 cell | The cell says O55 "lets revision 0.8.8 set EG3 to `PASS`" and leaves out O55's condition that the revision "is itself independently reviewed". | Add "once 0.8.8 is independently reviewed and approved". |
| N5 | No | VERIFIED | Parent Approver cell | The 0.8.6 and 0.8.7 entries still say "to be recorded by a superseding ledger row". O51 and O54 now exist. | Optional: one clause in the 0.8.8 history naming O51 and O54. |

No stale text found elsewhere. Every other "PENDING", "`Coded`", "2026-10-19" or "not yet
appended" hit is inside the 0.8.6 or 0.8.7 history entries or the 0.8.7 approval record.
These are historical and history (e) corrects them.

## Failure proof (what I attacked)

| Attack | Result |
| --- | --- |
| Is O55 a proposal, not a binding row? Checked (a)-(c) with `git show 9c8ec107` and `9263d86f`. | Failed: both rows bind (one added line each). |
| Is the "byte-identical D4 re-run" only a claim from an unidentified reviewer? Re-ran `d4-report.py` at `b6aff91d`. | Failed: identical output. Now VERIFIED by this review. |
| Are other item 3 citations still unedited? | Failed: the other four are `edited`. |
| Does any file outside the plan and the note change? | Failed: two files only. |
| Is `carry-over-check.md` in `ec3683a7..b6aff91d`? | Failed: not changed. |
| Does O55 cover the `citation-audit.md` mislabel? | **Succeeded** (M1). |
| Does EG3 have its security-pass evidence? | **Succeeded** (M2). |
| Is the owner's statement unambiguous? | **Succeeded** (M3). |
| Does the corrected tested-commit note hold for every row? | **Succeeded** (N2). |
| Linters and tests. | All pass (they do not check Result values; known gap). |

## Commands

```text
git -C <wt> rev-parse HEAD; git diff origin/main...HEAD (--stat, --name-only)
git show origin/main:docs/evidence/gate-ledger.md | grep '^| O5[3-9]'
git show 9c8ec107 / 9263d86f -- docs/evidence/gate-ledger.md
git diff --stat ec3683a7 b6aff91d; git diff 27d58b74 0021fd90
git worktree add --detach <scratch>/d4/wt b6aff91d   (removed afterwards)
python -I d4-report.py <scratch>/d4/wt v15.md 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4  (core.longpaths=true via env)
python scripts/check-agent-contract.py                      -> passed
python scripts/check-build-phase-adapters.py --strict        -> PASS
python scripts/lint-plan-template.py <plan>                  -> passed
python scripts/lint-plan-integrity.py <plan>                 -> passed
pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py -> 250 passed
gh pr view 625 --json body,headRefOid; python scripts/lint-pr-governance.py --root . <body> -> passed
```

## Limitations

- I read this session's transcript only to find the owner's message and the Builder's
  question before it. The transcript only shows the review being pasted in. It does not
  show who ran the closure-candidate review, so I could not authenticate the owner's
  statement.
- No security pass, no live or cluster reads, no credential use. The owner quotations in
  O55 and O56 are taken as the ledger records them.
- I did not read the parallel security review file in the worktree.
- This verdict is stale for any later head.
