# Security review 1 of AC-1 plan revision 0.8.8 (PR #625)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial, read-only) |
| Reviewer model | claude-opus-5-5 |
| Author of the change | claude-sonnet-5-5 (Builder); independence tier 2 (different model, separate session; I wrote none of the reviewed text) |
| Commit (reviewed head) | `5e98926496f7f7a0247a9a0128bd3c5d6c9118c4` (PR #625, draft), base `origin/main` `9263d86ff33a1072afa09db6ab929bb949aaa42e` |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.8 (`DRAFT`) and the new `docs/evidence/agent-contract-ac-1/closure-candidate-review-1-provenance-2026-10-14.md` |
| Date and UTC window | 2026-10-14, 08:12 to 08:20 UTC |
| Proof class | static |

## Verdict

**REQUEST CHANGES**, bound to commit `5e98926496f7f7a0247a9a0128bd3c5d6c9118c4` only. Two material findings (F-1, F-2) and one material condition (F-3). This review is not an owner approval, not a ledger decision and not a closure verdict. AC-1 stays `OPEN`.

Result in short: the scope, hashes, SHAs and byte content are clean, and EG3's determinism claim is real (I re-ran the D4 report myself). But two section 16 rows move from `PARTIAL` to `PASS` on grounds the record does not support, and the EG3 `PASS` cell is unconditional in a DRAFT that the PR body allows to merge before approval.

## Findings

| ID | Severity | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- |
| F-1 | Medium (material) | VERIFIED (what the record says); UNKNOWN (what the owner meant) | Provenance note "Statement" and "Result" rows; section 16 row for `closure-candidate-review-1-2026-10-13.md` (now `PASS`); history (d) | Read the owner's message in full. The PR body quotes it as "draft 0.8.8 review done by tier 2 adversarial opus 5.5". That reads at least as naturally as an instruction (draft 0.8.8; have its review done by a Tier 2 adversarial Opus 5.5 reviewer) as a statement about who wrote the 2026-10-13 review. The note quotes only the second half and says the owner "said of that review", which is the Builder's reading, not the owner's words. The message names neither the review record nor a session. Ledger row O56 (binding, same day) says the reviewer's independence "remains `UNKNOWN`". `AGENTS.md` section 1 reserves `DOCUMENTED` for official docs or ADRs; a relayed chat line is at best `ASSUMED`. Standard section 9 requires review evidence to record reviewer identity, tier and UTC time; the review record has none of these. | Keep this row `PARTIAL`, and label the provenance `ASSUMED`. Quote the whole message and state both readings. Move it to `PASS` only on (a) an owner message that names the record file and the reviewer model and session, quoted in a ledger row, or (b) a new independent review that re-derives its results. EG3 no longer needs this row (see F-3). |
| F-2 | Medium (material) | VERIFIED | Section 16 row `citation-audit.md` (now `PASS`): "the owner accepted that gap in ledger row O55" | Read O55 in full. It approves the line 306 residual as the section 8.8 item 3 exception, on the stated terms. It never mentions `citation-audit.md`, its classification, or the wrong label "historical or immutable record". The plan credits the owner with accepting something O55 does not say, and uses that to drop `PARTIAL`. This is evidence inflation by citing a ledger row. | Delete the O55 attribution. Either keep the row `PARTIAL`, or set it to `PASS` with an honest limitation: "line 306 is misclassified as historical; the right class is 'meaning survives' (the same plan's line 12, the same citation, is classified that way at `citation-audit.md:44`), so the error is conservative and needs no exception." |
| F-3 | Medium (material condition) | VERIFIED | EG3 Result cell; section 7.6 Verified column "Yes (static)"; Closure Readiness "EG1 to EG6 `PASS` ... in this revision"; PR body "Do not merge as APPROVED until ..." | This is the attack SR4-1(a) predicted. O55 lets EG3 become `PASS` only in a revision that "is itself independently reviewed". 0.8.8 writes `PASS` with no condition in the EG3 cell or Closure Readiness, and only 7.6 says "once this revision is approved". The PR body forbids merging *as APPROVED*, so merging *as DRAFT* (like #609) stays open. A DRAFT merge would put EG3 `PASS` on `main` before any review. No validator reads Status (S5), so a reader of the cell alone sees a released gate. The EG3 cell also does not name the security pass it requires ("the security-specialist pass confirms"): the D1 security review covered `a97f605f`, before the `64b7ec95` regeneration. | In the EG3 cell, Closure Readiness and 7.6, write: "`PASS` effective only when 0.8.8 is approved by the owner after the independent Tier 2 and security reviews of this head; until then `PENDING`." The approval commit adds section 16 rows for those reviews. List this review's D4 re-run as EG3's independent re-run evidence and security confirmation, not the review that F-1 covers. Do not merge #625 as DRAFT. |
| F-4 | Low | VERIFIED | Section 15 "Review independence" row | The expiry now matches O56 (2026-11-12). But the row's premise still says "every review to date ... used Opus 5.5 or Fable 5.1". For the closure-candidate review this rests only on F-1's ambiguous statement. Extending a Medium residual while its premise is unproved for one record leaves a gap of four weeks. | Add to the row: "except `closure-candidate-review-1-2026-10-13.md`, whose reviewer is not established (O56)". |
| F-5 | Low | VERIFIED | Provenance note "UTC window" | It gives a date only ("2026-10-14"), not a time window (standard section 7). "Failure proof: None run" is honest. | Add the UTC time of the owner's message, or say it is not recorded. |
| F-6 | Info | VERIFIED | Section 15 line 306 row; O55 | The expiry "when that plan is next materially revised, or 2026-11-12" has no "whichever is earlier". It copies O55 word for word, so the plan cannot change it alone. | Next ledger row on this residual: add "whichever comes first". |
| F-7 | Info | VERIFIED | Plan linters | A bidi override (U+202E) in the EG3 cell and a zero-width space inside Status are accepted by all four validators. The diff itself is clean (see the byte scan). This is the same gap as S5, applied to invisible characters. | Fold into the S5 follow-up: `lint-plan-integrity.py` should reject Cf characters in plans. |

## Answers to the review questions

1. **Authority laundering.** Nothing in 0.8.8 reads as an owner approval or a ledger decision. Both Approver cells say "DRAFT: not approved, not reviewed at this head", and history (f) says it issues no verdict. 0.8.8 cites O55 in the EG3 cell, section 15 and history (a). O55's independence condition can be checked only once the approval commit cites this head's review records. Today the cells do not require that (F-3). O54, O55 and O56 are each a one-line append that edits no earlier row (`git show` of `d949a6b5`, `9c8ec107`, `9263d86f`: 1 insertion, 0 deletions in each). Each quotes a dated owner message.
2. **Evidence-state inflation.** For maturity, `Verified` (static) once EG1 to EG6 pass is consistent with standard section 5: Verified is about the gates, and authorizing residuals is a closure condition (section 10). The plan keeps those two apart honestly. The inflation is in the two section 16 rows (F-1, F-2) and in the unconditional `PASS` cells (F-3).
3. **Line 306.** The Low rating holds. That line only restricts ("needs its own authorization ... none is granted by this document"). Line 12 of the same plan cites the same section and is classified "meaning survives (stricter)". `AGENTS.md` sections 12 and 16 apply to any section 12 operation directly and outrank a plan (section 0). v1.5's "authorization from the user" still needs a human, not the agent. An agent cannot self-authorize through the weaker text. The only gap left is reading "user" as "a non-owner directing the session", and section 16 closes it. The expiry is acceptable apart from F-6.
4. **Review-independence residual.** It matches O56. See F-4.
5. **Byte scan.** I scanned 57 added lines. I found no non-ASCII character other than U+00A7, no control, zero-width or bidi character, no HTML comment and no trailing whitespace. Both files are LF only and end with a newline. `git diff --check origin/main...HEAD` is clean.
6. **Scope.** Only the plan and the provenance note changed. `git diff --stat origin/main HEAD -- AGENTS.md CLAUDE.md .github scripts .claude docs/governance docs/evidence/gate-ledger.md docs/plan-and-phase-standard.md` is empty. The section 8.1 SHA-256 is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at both HEAD and base.
7. **SHAs and claims.** Every cited commit resolves: `58546546` (on `main`), `9e9c46fa`, `b6aff91d`, `2f64b939`, `27d58b74`, `0021fd90`, `6f63cc5c`, `82241073`, `ec3683a7`. `efbea24b` holds plan blob `3155232d`. The history (e) corrections are accurate. `27d58b74..0021fd90` adds a history passage of three sentences, and it removes "on its single-ID form", which makes the D6 merge condition stricter. After `ec3683a7`, PR #606 commit `64b7ec95` changed only the temporal plan, `citation-audit.md` and `d4-report.py`, so `carry-over-check.md` was not regenerated. The "(not yet appended)" row is O54. **D4 re-run:** in a shared scratch clone at `b6aff91d`, with base `696a785a26c17b9ef6fdd6e40306165ee9dfc2e4`, the run gives counts 10 / 70 / 91 and 118. `git status` and `git diff` are empty, so both reports are reproduced identically (under git's line-ending normalization).
8. **Validators at head.** `check-agent-contract.py`, `check-build-phase-adapters.py --strict`, `lint-plan-template.py` and `lint-plan-integrity.py` on the plan, and `lint-pr-governance.py` on the PR body all exit 0.

## Failure proof (mutations in a scratch clone at the head; exit codes for template, integrity, contract and adapters)

| Mutation | Result |
| --- | --- |
| Baseline | [0,0,0,0] |
| Status `APPROVED` in both blocks | accepted [0,0,0,0] (S5) |
| Fake 0.8.8 approver sentence "approved ... EG3 is PASS and AC-1 is closed" | accepted (S5) |
| EG1 Result flipped to `FAIL` | accepted (S5) |
| Every "O55" replaced with "O99" | accepted (new instance of S5: the O55 citation is text only) |
| Section 15 expiry change reverted to 2026-10-19 | accepted |
| Readiness `CLOSED` plus a verdict line | accepted (S5) |
| EG3 `PASS` with its ledger citation removed | accepted |
| U+202E inside the EG3 cell; U+200B inside Status | accepted (F-7) |
| Closure-candidate row `PARTIAL` changed to `PASS` | accepted (S5) |
| Restored | [0,0,0,0]; the scratch clone is clean |

No validator caught any mutation. Apart from F-7, this is the known S5 gap: the plan's gate state is held by review alone.

## Commands (all read-only on the worktree, or run in scratch)

`git -C <wt> diff origin/main...HEAD`, `--check`, `--stat`; `grep` on `gate-ledger.md` rows O53 to O56; `git show --stat` on `d949a6b5`, `9c8ec107`, `9263d86f`; the section 8.1 extraction command at HEAD and at base; `git cat-file -t` on every cited SHA; `gh pr view 606 --json commits`. `git fetch origin pull/606/head` created a temporary local ref, deleted at once with `git update-ref -d`. `git log ec3683a7..<pr606> --name-only`; `git diff 27d58b74 0021fd90`; a D4 re-run (`python -I d4-report.py`) in a `git clone --shared` scratch copy with `core.longpaths=true`; a scratch mutation script; the four validators; `gh pr view 625 --json body` piped to `lint-pr-governance.py`; a Python byte scan of the added lines.

## Scope boundary and limitations

- Included: the 0.8.8 diff, the provenance note, ledger rows O54 to O56, the cited SHAs, the D4 re-run, the validators and the mutations.
- Excluded: any cluster, credential, secret, tenant data or break-glass use (none used; no secret or tenant data seen). The wording of `AGENTS.md`, which is unchanged. The parallel Tier 2 review.
- Limitations: I cannot see the owner's session, so the meaning of the 2026-10-14 message is `UNKNOWN` to me. The D4 re-run checks that the reports reproduce and that the counts match. It does not check that the classifications are right, except for line 306, which I checked by hand (F-2). The mutations show which edits the validators accept, not what a reader would do with them.
