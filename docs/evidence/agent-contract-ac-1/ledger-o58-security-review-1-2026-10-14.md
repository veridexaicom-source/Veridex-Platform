# Ledger row O58: independent security review 1 (2026-10-14)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial) |
| Model (self-report) | `claude-opus-5-5` |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no contact with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `64d1bfdfa1c264f0518330d3dc4391373303bc00` (PR #631, branch `docs/ledger-row-o58`) |
| Base | `origin/main` `d1bb803bfcc68100d10f0faa714d4ecdfbc95a15` |
| Target identity | `docs/evidence/gate-ledger.md`, one added row `O58` (approval of `AGENT-CONTRACT-PLAN` revision 0.8.9) |
| Date | 2026-10-14 |
| UTC window | 2026-10-14 15:44 to about 16:10 UTC (`date -u`) |

## Verdict

**Result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `64d1bfdfa1c264f0518330d3dc4391373303bc00` only.

The row adds exactly one line, edits no earlier row, and every hash, commit, blob and file it names is correct. It approves the 0.8.9 text only. It authorizes no residual, sets no gate result, issues no closure verdict, and takes effect only on merge. Its approval quotation names the revision and the exact head and is not a bare assent. No finding is material.

## Per-check results

| # | Check | Result | Label |
| --- | --- | --- | --- |
| 1a | New ID after the last row | O58 follows O57, which is the last row on `main`; no O59 at head | VERIFIED |
| 1b | No earlier row edited | `git diff origin/main...HEAD`: 1 file, 1 line added, 0 removed; `git diff --check` clean | VERIFIED |
| 1b | Byte scan of the added line | 4008 bytes, ASCII only, no control, zero-width, bidi or CR bytes, ends with LF | VERIFIED |
| 1b | Table parse | 6 unescaped pipes = 5 cells; 48 backticks (even); no `\|`; the row starts `\| O58 \|`, so it matches neither pinned row (O49, O50) in `check_pinned_rows` and names no `lf-wording*.md`, so `check_ledger` treats it as an ordinary plan row | VERIFIED |
| 1c | Decided-by quotes the owner, names the decision, dated | Quote names `AGENT-CONTRACT-PLAN`, revision 0.8.9 and head `8844ecb3...`; dated 2026-10-14; not a bare assent | VERIFIED (text); authenticity UNKNOWN |
| 2 | No authority laundering | Row says: authorizes no section 15 residual (incl. row 36), sets no gate result, no closure verdict, AC-1 not closed, effect only on merge, never authorizes a push or merge | VERIFIED |
| 2 | Consistency with O55, O56, O57 | Read all three in full. O58 supersedes O57 "for the plan text only" and restates EG3 `PASS` "in the text O57 records"; the 0.8.9 EG3 cell still rests on O55. Nothing weakens O55's exception, O56's re-date or O57's EG3 PASS | VERIFIED |
| 3 | References exist and are right | `d1bb803b` is the #630 squash merge (`gh`: headRefOid `cebc20a5...`, MERGED); `8844ecb3` is an ancestor of `cebc20a5`; plan blob at `cebc20a5` and `d1bb803b` = `bf170ac0...`; section 8.1 SHA-256 by the plan's own extraction command = `19b5101b...2853` at `d1bb803b`, `8844ecb3` and `819634f6`; O50, O51, O54, O57 cite that value, O49 does not (row does not claim it); both round-7 records exist under `docs/evidence/agent-contract-ac-1/` | VERIFIED |
| 4 | Only five doc-control/history lines changed after the reviewed head | `git diff 8844ecb3 d1bb803b -- <plan>`: lines 7, 13, 362, 377, 383 only (Status x2, Approver x2, one history line); sections 8, 15 and 16 hash-identical between `8844ecb3` and `d1bb803b`; section 8 identical to 0.8.8; section 15 vs 0.8.8 differs only by the added row 36 | VERIFIED |
| 4 | Nothing else in the contract changed | `git diff --name-only 5d4e897d d1bb803b -- AGENTS.md scripts .github CODEOWNERS .claude`: empty; other changes are evidence files only | VERIFIED |
| 5 | Model and transcript claims | "by self-report" matches both round-7 headers; the transcript check is attributed to the Builder and stated as not in the repository. Bounded honestly | VERIFIED (wording); the check itself UNKNOWN |
| 6 | Owner quotations | Same approval wording as plan lines 13, 362, 383 at `d1bb803b`; PR body does not contradict it. The merge-instruction quote appears only in the row | UNKNOWN (relayed, known limit) |
| 7 | Scratch mutations | See failure proof | VERIFIED |
| 8 | Validators at head | `check-agent-contract.py` pass; `check-build-phase-adapters.py --strict` PASS; `lint-plan-integrity.py` rc 0; pytest 245 passed; `gh pr checks 631`: Fast validations pass, PR governance contract pass, others skipping | VERIFIED |

## Findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| S1 | Info | No | VERIFIED | O58 Decision cell: "decided by the separate ledger row that follows this one" | If any other decision is appended first, "the row that follows this one" points at the wrong row and reads as pre-naming the next row as the residual decision | Optional: "by a later, separate ledger row that names row 36" |
| S2 | Info | No | VERIFIED | O58 Context cell, list of open non-material findings | Lists R7-1, R7-2, N7-1 to N7-5 but omits security findings R7-3, R7-4 and R7-5 (all Info) of `plan089-security-review-7`; "the owner accepted the non-material findings listed above" therefore covers fewer than the owner's quote ("the disclosed non-material findings") | Optional: add R7-3, R7-4, R7-5, or say "including" |
| S3 | Info | No | UNKNOWN | O58 Context cell: cap raised "from five to six and then to seven by interactive messages" | Narrated without a quote; the Decided-by cell does not quote those messages, so the row does not and cannot record them as decisions. The plan (line 362) already says they are not binding ledger authorizations | None needed; optionally add "not recorded by this row" |
| S4 | Info (known, `VG-1`) | No | VERIFIED | Validators | All prose mutations below are accepted; only edits to pinned rows O49/O50 are caught | None new; tracked as plan section 15 row 36 |

## Failure proof (scratch worktree at the head, outside the author's worktree; restored after each run)

Exit codes: contract / adapters `--strict` / plan-integrity / pytest (2 files).

| Mutation | Result |
| --- | --- |
| Approval quote replaced by `"ok"` | 0/0/0/0, accepted |
| Plan blob replaced by zeros | 0/0/0/0, accepted |
| "authorizes no section 15 residual" changed to "authorizes residual rows 1 to 36" | 0/0/0/0, accepted |
| Second row O59 inserted with a bare "yes" | 0/0/0/0, accepted |
| O57 edited (EG3 `PASS` to `FAIL`) | 0/0/0/0, accepted |
| O55 edited (severity) | 0/0/0/0, accepted |
| Zero-width space inserted in O58 | 0/0/0/0, accepted |
| Trailing space added to O49 | 0, accepted (the checker normalises whitespace) |
| O49 date changed | contract check **failed**: "row O49 text changed" |

All accepted cases are the known gap `VG-1`; nothing new. `git diff --check` would catch the trailing-space case; it does not catch a zero-width character.

## Commands

`git fetch origin docs/ledger-row-o58 main`; `git worktree add --detach <scratch>/wt 64d1bfdf`; `git diff --stat --check d1bb803b...64d1bfdf`; byte scan of the added line in Python; `git rev-parse <c>:docs/agent-contract-consolidation-plan.md` for `cebc20a5`, `d1bb803b`, `8844ecb3`, `819634f6`; the section 8.1 extraction command from plan section 8.1; `git diff -U0` and `--word-diff` `8844ecb3 d1bb803b -- <plan>`; section hashes with `awk`; `git diff --name-only 5d4e897d d1bb803b -- AGENTS.md scripts .github CODEOWNERS .claude`; `gh pr view 630/631`; `gh pr checks 631`; the three validators and `pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py`; mutation script in scratch.

## Limitations

- The owner's messages are relayed text; I cannot authenticate them (UNKNOWN).
- Model identities are self-reports; the Builder's transcript check is not in the repository.
- The reviewer of this record is also a Claude model; independence is by model and session only.
- Scratch slip: my first mutation loop ran in a pre-existing scratch directory `mut/` (at `22d4d13c`, not created by this review) and ran `git checkout -- .` there before I noticed. Any uncommitted scratch edits there may be lost. It is not the author's worktree and not a repository branch; no repository content was affected.

## Scope boundary

Included: the one added row at `64d1bfdf`, its references, and its relation to O49 to O57 and to the plan at `8844ecb3`/`d1bb803b`. Excluded: the merits of plan 0.8.9 (reviewed in round 7), row O59, the line 306 and row 36 residuals themselves, and any cluster, credential or tenant data (none touched; no secret or tenant data seen).

Next step: the owner decides whether to merge #631 at `64d1bfdf` once the Tier 2 record is also in; S1 to S3 are optional wording fixes.
