# Ledger row O58: independent security review 2 (2026-10-14)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial), round 2 |
| Model (self-report) | `claude-opus-5-5` |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no contact with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `7a525d1ed46bcdd42115539a3707e885eaaefbce` (PR #631, branch `docs/ledger-row-o58`, `headRefOid` confirmed with `gh pr view 631`) |
| Base | `origin/main` `d1bb803bfcc68100d10f0faa714d4ecdfbc95a15` |
| Previous reviewed head | `64d1bfdfa1c264f0518330d3dc4391373303bc00` (round 1: both APPROVE WITH NON-MATERIAL FINDINGS) |
| Target identity | `docs/evidence/gate-ledger.md`, one added row `O58` (approval of `AGENT-CONTRACT-PLAN` revision 0.8.9); delta since round 1 `git diff 64d1bfdf 7a525d1e -- docs/evidence/gate-ledger.md` (the same one row line, fixes F1 to F3) |
| Date | 2026-10-14 |
| UTC window | 2026-10-14 16:15:14 to about 16:27 UTC (`date -u`) |

## Verdict

**Result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `7a525d1ed46bcdd42115539a3707e885eaaefbce` only.

F1, F2 and F3 are closed. The row is still one added line, edits no earlier row, and every hash, commit and blob is right. It authorizes no residual, no row 36, no AC-2, no gate result and no closure verdict, and takes effect only on merge. Two new Info findings, both optional wording points. No material finding.

## Closure of round-1 fixes

| Fix | Status | Evidence (`VERIFIED` unless stated) |
| --- | --- | --- |
| F1 (forward reference to "the separate ledger row that follows this one") | Closed | New text: "This row authorizes no section 15 residual and decides none. Any residual authorization, including that of row 36, needs its own binding ledger row; the line 306 residual stays as O55 states." No row ID is named, so it points at no nonexistent row. O55's approval is kept as O55 states it, not moved or weakened. It sets a requirement, not a grant, so a later row that cites it gets no authority from it; that row must still pass the binding test on its own. See S2-1 for one reading point |
| F2 (open-findings list incomplete) | Closed | Round-7 records list N7-1 to N7-5 (Tier 2) and R7-1 to R7-5 plus VG-1 (security). The row now names all ten numbered IDs once each and `VG-1` four times ("the known gap `VG-1` itself (N7-5)"). Neither record has a material finding (both verdicts APPROVE WITH NON-MATERIAL FINDINGS; every Material cell is "No"), so "all findings of the two round-7 records" equals "the disclosed non-material findings". Accepting VG-1 as a finding is not authorizing row 36: the next sentences deny that. See S2-2 |
| F3 ("one history sentence") | Closed | `git diff 8844ecb3 d1bb803b -- <plan>`: 5 lines changed, at 7, 13, 362, 377, 383 (Status x2, Approver x2, line 362). Line 362 is the last physical line of the single 0.8.9 history entry that starts at line 346; several sentences changed inside it. "one history entry" is exact |

## Per-check results

| # | Check | Result | Label |
| --- | --- | --- | --- |
| 4a | New ID after the last row | IDs O1 to O58 unique; O58 at line 278 directly after O57; no O59 | VERIFIED |
| 4b | No earlier row edited | `git diff origin/main...HEAD`: 1 file, 1 added, 0 removed, one hunk `@@ -277,0 +278 @@`; `git diff --check` clean; merge-base `d1bb803b` | VERIFIED |
| 4b | Byte scan | 4355 bytes, ASCII only, no control, zero-width, bidi or CR; no trailing whitespace; file LF-only, no BOM, ends with LF | VERIFIED |
| 4b | Table shape | 6 unescaped pipes = 5 cells; 0 `\|`; 48 backticks (even); next line blank | VERIFIED |
| 4c | Decided-by | Quotes an approval naming `AGENT-CONTRACT-PLAN`, revision 0.8.9 and the full head `8844ecb3...`, dated 2026-10-14, not a bare assent; cell unchanged since round 1 | VERIFIED (text); authenticity UNKNOWN (relayed) |
| 5 | Authority laundering | Row: authorizes no section 15 residual and decides none; row 36 needs its own binding row; no gate result ("sets no gate result"); no closure verdict; AC-1 not closed; takes effect on merge; authorizes no push or merge. AC-2 not named | VERIFIED |
| 5 | O55, O56, O57 | Read in full. O55 (line 306 exception) kept by "stays as O55 states"; O56 (expiry only) not touched; O57 EG3 `PASS` kept ("EG3 is `PASS` in the text O57 records"); O58 supersedes O57 for the plan text only | VERIFIED |
| 6 | References | `d1bb803b` = #630 merge (`gh`: MERGED, headRefOid `cebc20a5...`); `8844ecb3` ancestor of `cebc20a5`; plan blob `bf170ac0...` at `d1bb803b` and `cebc20a5` (`71ba7a92...` at `8844ecb3`, as the row implies); section 8.1 SHA-256 `19b5101b...2853` at all three with the plan's own command (line 638); O50, O51, O54, O57 carry that value, O49 does not and the row does not say it does | VERIFIED |
| 7 | Model and transcript wording | "both `claude-opus-5-5` by self-report"; the transcript check is the Builder's and "not in the repository"; matches both round-7 headers | VERIFIED (wording); the check itself UNKNOWN |
| 9 | Validators and CI at head | `check-agent-contract.py` passed; `check-build-phase-adapters.py --strict` PASS; pytest 245 passed; `lint-pr-governance.py` on the PR body passed; `gh pr checks 631` at 16:25 UTC: Fast validations pass, PR governance contract pass, 11 skipping, 0 fail | VERIFIED |

## Findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| S2-1 | Info | No | VERIFIED | O58 Decision: "Any residual authorization, including that of row 36, needs its own binding ledger row" | "its own" can be read as one row per residual, so a later row that authorizes several residuals at once could be disputed. It is stricter, not weaker, and a later binding row can supersede it; nothing is authorized by it | Optional, would need a new head: "needs a binding ledger row of its own (one row may cover several residuals)". Not worth a new head on its own |
| S2-2 | Info | No | VERIFIED | O58 Decision: "The owner accepted the disclosed non-material findings, which are all findings of the two round-7 records" | The accepted set now includes `VG-1` (rated "Medium (owner's value)") and R7-4 (row 36 values not recorded). A reader could treat "accepted" as risk acceptance of the gap. The next two sentences say the row authorizes no residual, including row 36, so this reading fails | None needed |
| S2-3 | Info | No | VERIFIED | PR #631 body (not the row) | Body names "the residual-authorization row (O59)" as a future row, and says the owner's instruction was "to apply two wording corrections" while three fixes (F1 to F3) are listed. PR body only, not binding, not merged into the ledger | Optional PR-body edit |
| S2-4 | Info (known, `VG-1`) | No | VERIFIED | Validators | All prose mutations below pass; only an O49/O50 edit is caught | None new; plan section 15 row 36 |
| (carried) S3 / F4 round 1 | Info | No | UNKNOWN | O58 Context: cap raised "by interactive messages" | Still stated without quoting; R7-4 is now listed as an accepted finding, which discloses that no ledger row records the cap exceptions | None needed |

## Failure proof (mutations in my own scratch repo, a `git archive` copy of the head, restored after each)

Columns: `check-agent-contract.py` / adapters `--strict` / pytest (2 files) / `git diff --check`.

| Mutation | Result |
| --- | --- |
| Approval quote replaced by `"ok"` | 0/0/0/0, accepted (VG-1) |
| Plan blob replaced by 40 zeros | 0/0/0/0, accepted (VG-1) |
| "This row authorizes no section 15 residual and decides none." to "This row authorizes residual rows 1 to 36." | 0/0/0/0, accepted (VG-1) |
| Second row O59 "authorized, as O58 requires", Decided by "yes" | 0/0/0/0, accepted (VG-1) |
| O57 edited (EG3 `PASS` to `FAIL`) | 0/0/0/0, accepted (VG-1) |
| O55 edited (severity Low to Info) | 0/0/0/0, accepted (VG-1) |
| Zero-width space in O58 | 0/0/0/0, accepted (known, F-7 class) |
| Bidi override in O58 | 0/0/0/0, accepted (known) |
| O49 date changed | contract **failed** ("row O49 text changed"), pytest failed |

Same as round 1; nothing new. Review stays the only control for O58's text.

## Commands

`date -u`; `git fetch origin docs/ledger-row-o58 main`; `git worktree add --detach <scratch>/sec2-o58/wt 7a525d1e`; `git diff --stat|--numstat|--check|-U0 origin/main...HEAD`; `git diff 64d1bfdf 7a525d1e --word-diff=plain`; `git show origin/main:docs/evidence/agent-contract-ac-1/plan089-{tier2,security}-review-7-2026-10-14.md`; `git diff -U0 8844ecb3 d1bb803b -- <plan>` and a Python character diff of line 362; `git rev-parse <c>:<plan>` and the section 8.1 extraction command for `d1bb803b`, `cebc20a5`, `8844ecb3`; `git merge-base --is-ancestor`; `gh pr view 630/631`; `gh pr checks 631`; Python byte, cell and ID scan; the validators, pytest and `lint-pr-governance.py`; mutation script in `<scratch>/sec2-o58/mutsrc` (own `git init` copy).

## Limitations

- The owner's messages are relayed text; I cannot authenticate them (UNKNOWN).
- Model identities are self-reports; the Builder's transcript check is not in the repository.
- Static review only; no cluster, credential, secret or tenant data used or seen.
- Binding tests (a) and (c) also depend on the merge itself: if another O58 lands first, or the row changes, this verdict is void.

## Scope boundary

Included: the O58 row at `7a525d1e`, the F1 to F3 delta, the references, O55 to O57, the round-7 records, the PR body, the validators and CI. Excluded: the merits of plan 0.8.9, any future residual row, #628, and any merge or approval decision.

Next step: the owner decides whether to merge #631 at exactly `7a525d1e` once the round-2 Tier 2 record is in; S2-1 and S2-3 are optional and do not need a new head.
