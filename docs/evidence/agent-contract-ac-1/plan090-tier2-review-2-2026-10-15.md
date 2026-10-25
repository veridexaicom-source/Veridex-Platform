# Tier 2 review 2: PR #637, plan AGENT-CONTRACT-PLAN 0.9.0 (DRAFT), second head

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author); adversarial; fresh review of the second head |
| Model | `claude-opus-5-5` (self-report) |
| Author | Builder `claude-sonnet-5-5` (as relayed). Different model, separate session |
| Head reviewed | `411cc7d7ce3351ebc0b0426605c3920331cc2c57` (branch `docs/ac1-plan-0-9-0` fetched by name; equals `gh pr view 637` headRefOid) |
| Base | `origin/main` = `febdb80118b5260dc3986ee93045f8c5b873e80e` (= merge-base) |
| Target | `docs/agent-contract-consolidation-plan.md`, the only changed file (25+/19- vs base; 14+/14- vs first head `d9c1e6ba`) |
| UTC window | 2026-10-15T11:16:16Z to 11:18:30Z (`date -u`), plus report writing |
| Independence | Own new scratch clone `scratchpad/r2clone`. No contact with other reviewers. Not the owner. Read-only; no push, merge, cluster, credential or secret use |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** Every round-1 finding is applied, none softened. Section 8 and 8.1 are byte-equal to `main`. No Exit Gate assertion, Result value or OD changed. Seven small wording findings remain (N2-1 to N2-7). None changes authority or a result.

## Per-check results

1. **Round-1 findings.** `VERIFIED` by word diff. M-1 (7.6 prose and Mandatory Exit Gates bullet) applied. N-1 to N-10 applied (N-7 overtaken by F-1; N-9 placed in history (d), not (c), see N2-5). F-1 applied: EG3-notes row `PARTIAL`; Closure Readiness says "three rows are `PARTIAL`"; no "two rows" or "PASS for what they claim" left. F-2 applied: #619 row says "This would change the owner's direction recorded in O59 item (3)" and needs "a binding ledger row that expressly supersedes O59 item (3)'s direction"; history (e) says the same; "that ledger row O59 records" removed (0 hits). L-1 to L-5, I-1, I-2 applied. Row 37 Severity/Owner/Expiry/Closure cells all read "Proposed ...".
2. **O59.** `VERIFIED` (ledger line 279 read in full). Row 28 value and "replaced the value none" match item (1). Row 36 risk cell matches item (2) word for word: "applies specifically", "does not itself implement `AGENT-CONTRACT-AC-2`, register that phase or approve its future plan", "does not extend any expiry", "match row 36 as written at ... `8844ecb3`". "A later change ... does not carry" matches item (1). Rows 1 to 35 "as written (row 28 with expiry 2026-11-12)" matches item (1). Two attribution slips: N2-1 (item 5) and N2-2 (item 4).
3. **Section 8 / gates.** Section 8 SHA-256 `43f3ec96...` and 8.1 SHA-256 `19b5101b...` equal at base and head; 8.1 equals the ledger pin. EG3 assertion unchanged; EG3 Result value still `PASS`; only its parenthetical gained the I-1 pointer and "or 0.9.0".
4. **Stale statements.** Outside history entries none found ("two rows", "Only the line 306 residual", "row 36 not authorized", "0.8.9 is a DRAFT", "not yet recorded"). Hits at lines 295 and 362 are history of 0.8.7 and 0.8.9 (deliberate).
5. **PR #636.** `OPEN`, head `aa99b52c`, not merged. The draft says #636 must merge first at the EG3 cell, the eg3n2 row and row 37, but not at history (c) (N2-3). The eg3n2 row is `PASS` while its own text says it is `PARTIAL` until #636 merges (N2-4).
6. **Validators / CI / body.** All four allowed validators exit 0 (with and without file argument). `gh pr checks 637`: PR governance contract pass, Fast validations pending at read time. Body is accurate; "no gate Result changed" is true of values. Body item (d) omits the O59 item (3) reversal (N2-7). The "Independent review" section is accurate and says no review covers the second head yet.
7. **Standard.** No rule violated. Template Status set allows `DRAFT`; Plan revision is "version or immutable revision"; Last revised 2026-10-15 in both Document Control blocks. Merging a `DRAFT` over the approved text has precedent (0.8.5 DRAFT, `55f57eda`); the approved 0.8.9 text stays pinned by O58 (`d1bb803b`).

## Findings

| ID | Material? | Label | Where | Exact replacement text |
| --- | --- | --- | --- | --- |
| N2-1 | No | `VERIFIED` (O59 item (5) gives the reason "not covered by a review record") | Section 16 EG3-notes row, Limitations (line 1150) | Replace "the row stays `PARTIAL` as O59 item (5) records, because claims are withdrawn and the central claim is `NOT CONFIRMED`" with "O59 item (5) recorded this row `PARTIAL` because no review record covered it; that gap is now closed, and the row stays `PARTIAL` because claims are withdrawn and the central claim is `NOT CONFIRMED`" |
| N2-2 | No | `VERIFIED` (O59 item (4) says "not a security-specialist pass"; "cover only part of EG3" is in item (3)) | #619 row, line 1152 | Replace "which is not a security-specialist pass and covers only part of EG3 (O59 item (4))" with "which is not a security-specialist pass (O59 item (4)) and, like the other D4 re-runs, covers only part of EG3 (O59 item (3))" |
| N2-3 | No | `VERIFIED` (`gh pr view 636` OPEN) | History 0.9.0 item (c), line 363 | Replace "`eg3-evidence-notes-2-2026-10-15.md` with its three review rounds" with "`eg3-evidence-notes-2-2026-10-15.md` with its three review rounds (the round-3 records are in open pull request #636, which must merge before this revision)" |
| N2-4 | No | `VERIFIED` (row text; #636 open) | eg3n2 section 16 row, Limitations (line 1153) | Replace "and PR #636 must merge before this revision, or this row is `PARTIAL`" with "; this row's `PASS` holds only after PR #636 merges, and this revision is not to be approved or merged before #636 merges" |
| N2-5 | No | `VERIFIED` (the EG3-notes row does not mention S-4 or vocabulary; grep) | History item (d), line 363 | Replace "; it records that the correction file's re-label" with "; this revision records that the correction file's re-label" |
| N2-6 | No | `VERIFIED` (cell text) | EG3 evidence cell, line 1021 | Replace "(the two round-3 records are in open pull request #636 and not on `main`, which must merge before this revision;" with "(the two round-3 records are in open pull request #636, not on `main`; #636 must merge before this revision;" |
| N2-7 | No | `VERIFIED` (`gh pr view 637 --json body`) | PR body, item (d) | Replace "(row stays `PARTIAL` until the owner approves in the owner's own words and a ledger row records it)" with "(this would reverse O59 item (3)'s direction that the row stay `PARTIAL`; the row stays `PARTIAL` until the owner approves in the owner's own words and a ledger row that expressly supersedes O59 item (3) records it)" |

## Commands

- `git clone --no-checkout <origin> r2clone`; `git fetch origin docs/ac1-plan-0-9-0 main`; `git rev-parse`; `git merge-base`; `git diff --stat` and `-U0 --word-diff=plain origin/main...HEAD`; `git diff d9c1e6ba 411cc7d7 --stat`.
- `grep '^| O59 '` of `docs/evidence/gate-ledger.md`; `git log -1 48b9efd5 a48f7f2c`.
- `awk` extracts of section 8, `sed` extract of 8.1, section 13 cells, `sha256sum` at base and head.
- Stale-phrase and #636 `grep -o` over the plan; S-1..S-8 rows of `eg3-notes-security-review-1-2026-10-15.md`.
- `gh pr view 636`, `gh pr view 637 --json headRefOid,body`, `gh pr checks 637`.
- `python -I` on the four allowed validators.
- `docs/plan-and-phase-standard.md` lines 236-250, 380-400, 660-680.

## Limitations

- Owner messages ("go", "I choose the path that closes Ac -1") are relayed; `UNKNOWN` to me.
- I did not re-derive row 37's citation list; I relied on round-1 spot checks plus the diff.
- Reviewer model identities, including mine, are self-reports.
- Fast validations was still pending when read.

## Failure proof

In the scratch clone I set row 37 Severity to "Low (authorized by O60)" (O60 does not exist) and Status to `APPROVED`. `lint-plan-template.py`, `lint-plan-integrity.py` and `check-agent-contract.py` all still exited 0 (`VG-1` reconfirmed). Reverted; `git status` clean. The verdict rests on the text review, not on green checks.
