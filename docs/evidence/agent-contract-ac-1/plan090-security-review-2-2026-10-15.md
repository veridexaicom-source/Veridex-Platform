# Security review 2: AGENT-CONTRACT-PLAN 0.9.0 (PR #637)

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial, fresh review of a new head |
| Model | `claude-opus-5-5` (self-report; not authenticated) |
| Head reviewed | `411cc7d7ce3351ebc0b0426605c3920331cc2c57` (branch `docs/ac1-plan-0-9-0` fetched by name; `gh pr view 637` headRefOid matches) |
| Base | `origin/main` `febdb80118b5260dc3986ee93045f8c5b873e80e` (merge-base = base) |
| Target identity | Repository only, own new scratch clone `scratchpad/sec2clone`. No cluster, credential, secret, tenant data or break-glass use. `gh` read-only. |
| UTC window | 2026-10-15T11:16:17Z to 11:19:02Z (`date -u`), plus report writing |
| Independence | Author is the Builder `claude-sonnet-5-5`. Different model, fresh session, own clone, no contact with the parallel Tier 2 reviewer. Not the owner. |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** Every round-1 finding is applied, none softened. Nothing is authorized, waived or decided beyond binding ledger rows. Section 8 and 8.1 are unchanged. Six non-material findings (4 Low, 2 Info) remain; all are wording or attribution.

## Per-check results

1. **Round-1 findings.** `VERIFIED` (word diff `d9c1e6ba..HEAD`). F-1 (EG3 notes row back to `PARTIAL`, line 1165 now three `PARTIAL` rows, history (d)), F-2 (says it changes O59 item (3), owner's decision, needs a ledger row that expressly supersedes it, quoted message is not approval), L-1, L-3, L-4, L-5, I-1, I-2 applied as written. L-2 applied to the EG3 cell and section 16 row but not to history (c) (R2-1). Tier 2 M-1, N-1..N-6, N-8..N-10 applied; N-7 moot (row now `PARTIAL`).
2. **Authority laundering.** Clean. Row 37: "proposed, **not authorized**", severity "Proposed: Low", other cells "Proposed by the Builder ... not a decision". #619 row: stays `PARTIAL`; supersession needs owner's own words naming the row and a binding row that expressly supersedes O59 item (3); quoted message "is not that approval". EG3: Result unchanged; conflict reported in Closure Readiness, "does not decide". EG3 notes row `PARTIAL`. Results: only change is EG3-notes `PASS`->`PARTIAL` (stricter). Approver cells: 0.9.0 "a DRAFT: not approved, not reviewed at this head". O59 read in full; attributions match word for word except R2-3, R2-4 (both stricter than O59, not weaker). Rows 1-35: only row 28 changed (expiry, per O59 item (1)). Row 36 values match O59 item (2) and 8844ecb3; temporary-control cell unchanged.
3. **Section 8 / 8.1.** Section 8 SHA-256 equal on `main` and head (`43f3ec96...`). 8.1 by the stated command (`sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`) = `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` on both. Match.
4. **Evidence honesty / PR #636.** PR #636 OPEN, head `aa99b52c`, adds only `eg3n2-tier2-review-3` and `eg3n2-security-review-3`. Every other file named in added lines exists on `main`. The #636 dependency is stated in the EG3 cell, row 37 and the eg3n2 section 16 row; not in history (c) (R2-1). The eg3n2 row's `PASS` is conditional text no validator enforces (R2-6).
5. **Weakening / misleading.** v1.5 quotes match `6f63cc5c:.claude/CLAUDE.md` (blob `777d4768`) lines 58 and 140. "AGENTS.md ranks above them" now carries stop-and-report (L-4). The O18/O19 branch does not (R2-5). History (e) states a relayed message's intent as fact (R2-2).
6. **Validators.** All four exit 0 at head. Mutation (Status `APPROVED`, row 37 "(authorized by O59)" with "Proposed by the Builder" removed, #619 row `PARTIAL`->`PASS`): all still exit 0 (VG-1 reproduced). Positive control: renaming `## 1. Objective` makes `lint-plan-template.py <plan>` exit 1. Restored; tree clean; re-run all 0.
7. **Byte scan.** No BOM, no CR, no NUL, final LF. Added lines: one non-ASCII char, U+2014 EM DASH, inside the v1.5 quote (in the source). No bidi or zero-width chars. Long-token hits are commit/blob SHAs only. No secrets, emails, IPs.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| R2-1 | Low | `VERIFIED` (`git ls-tree origin/main`; PR #636 OPEN) | Line 363, history item (c) | A reader of the history sees "three review rounds" as in the repository; round 3 is only in open PR #636 (L-2 named history (c) but gave no text). | Replace "`eg3-evidence-notes-2-2026-10-15.md` with its three review rounds," by "`eg3-evidence-notes-2-2026-10-15.md` with its three review rounds (the round-3 records are in open pull request #636 and not on `main`)," |
| R2-2 | Low | `VERIFIED` (line 363 vs line 1152) | Line 363, history item (e) | "chose the path that does this" states as fact the intent of a relayed message, which the #619 row itself labels `UNKNOWN`; it can be read as owner support for the supersession. | Replace "the owner's message "I choose the path that closes Ac -1" of 2026-10-15 chose the path that does this but is not itself an approval of this text and no ledger row records it" by "the owner's message "I choose the path that closes Ac -1" of 2026-10-15 (relayed, `UNKNOWN` to a repository reader) is not an approval of this change or of this text, and no ledger row records it" |
| R2-3 | Low | `VERIFIED` (O59 item (5)) | Line 1150, Limitations of the EG3 notes row | "stays `PARTIAL` as O59 item (5) records, because claims are withdrawn ..." reads as O59's reason. O59's reason is "not covered by a review record", which the draft says is now closed. | Replace "the row stays `PARTIAL` as O59 item (5) records, because claims are withdrawn and the central claim is `NOT CONFIRMED` (the earlier gap that no review record covered the notes is closed by the two reviews)" by "O59 item (5) recorded this row as `PARTIAL` because no review record covered the notes; the two reviews close that gap, and the row stays `PARTIAL` because claims are withdrawn and the central claim is `NOT CONFIRMED`" |
| R2-4 | Info | `VERIFIED` (O59 items (3), (4)) | Line 1152 #619 row; line 363 history (e) | Two small mis-attributions: "covers only part of EG3" is item (3) and is about the D4 re-runs, not item (4); "the fresh review does not turn it to `PASS`" is the ledger row's treatment, not the owner's quoted direction. Both are stricter, not weaker. | Line 1152: replace "which is not a security-specialist pass and covers only part of EG3 (O59 item (4))" by "which is not a security-specialist pass (O59 item (4)) and whose D4 report re-run covers only part of EG3 (O59 item (3))"; and "This would change the owner's direction recorded in O59 item (3) that this row stay `PARTIAL` and that the fresh review does not turn it to `PASS`" by "This would change O59 item (3), in which the owner directs that this row stay `PARTIAL` and the ledger row treats the fresh review as not turning it to `PASS`". History (e): replace "O59 item (3)'s direction (that the row stay `PARTIAL` and that the fresh review does not turn it to `PASS`)" by "O59 item (3) (the owner's direction that the row stay `PARTIAL`, and the ledger row's treatment of the fresh review as not turning it to `PASS`)" |
| R2-5 | Low | `VERIFIED` (`AGENTS.md` section 0, Governing Decisions) | Line 1107, row 37 Temporary control, O18/O19 branch | O18/O19 cite v1.5 Sec.12 ("explicit authorization from the user"). The branch relies only on the Governing Decisions rule; it does not tell an agent to stop and report, as section 0 requires for a Section 12 conflict. | Replace "for ledger rows O18 and O19, which rank above `AGENTS.md`: the Governing Decisions rule that a row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require from the owner in the current session;" by "for ledger rows O18 and O19, which rank above `AGENTS.md`: the Governing Decisions rule that a row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require from the owner in the current session, and an agent that would rely on either row for an authorization must stop and report under section 0;" |
| R2-6 | Info | `VERIFIED` (validators; PR #636 OPEN) | Line 1153, eg3n2 row Result | Result is `PASS` with a text condition ("PR #636 must merge before this revision, or this row is `PARTIAL`"). No validator checks merge order (VG-1). | None required. Owner and reviewers must confirm #636 is merged before approving or merging 0.9.0. Optional: Result "`PASS` (conditional: `PARTIAL` until PR #636 merges)". |

## Commands

- `git clone --no-checkout <local> sec2clone`; `git fetch origin docs/ac1-plan-0-9-0:refs/remotes/origin/br`; `git checkout -B rev origin/br`; `git rev-parse HEAD`; `git merge-base origin/main HEAD`
- `git diff -U0 --word-diff=plain d9c1e6ba..HEAD` and `origin/main...HEAD`
- `grep '^| O59 ' docs/evidence/gate-ledger.md` (read in full); O59 is the last row
- Section 8 `awk '/^## 8\./,/^## 9\./' | sha256sum`; 8.1 by the plan's stated command, on `origin/main` and HEAD
- Python `-I`: section 15 rows compared `main`/HEAD/`8844ecb3`; byte scan (BOM, CR, NUL, non-ASCII, secret patterns)
- `git show 6f63cc5c:.claude/CLAUDE.md | grep` (lines 58, 140); ledger lines 238-239
- `git fetch origin refs/pull/636/head`; `git diff --name-status origin/main...origin/pr636`; `git ls-tree` existence check of every file named in added lines
- `gh pr view 636`, `gh pr view 637` (read only)
- The four allowed validators at head, on a mutated copy, with a positive control, and after `git checkout --`

## Limitations

- Model identities, including mine, are self-reports.
- Owner messages of 2026-10-15 are relayed; `UNKNOWN` to me.
- I did not re-derive the completeness of the live-citation list or re-read every row 37 file:line (round 1 did; the cited paths exist on `main`).
- I did not review the PR body.

## Failure proof

The 8.1 digest equals `19b5101b...` on both refs; any byte change would alter it. The mutation run shows the validators pass an approved status, an authorized row 37 and a `PASS` #619 row, so the authority checks above were done by hand. The positive control shows the validator run was live (exit 1 on a renamed required section).
