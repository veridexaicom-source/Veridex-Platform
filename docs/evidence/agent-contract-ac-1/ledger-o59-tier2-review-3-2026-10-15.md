# Tier 2 review 3 of draft ledger row O59

| Field | Value |
| --- | --- |
| Role | Tier 2 reviewer (adversarial, read-only). Not the author, not an approver |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author of the draft | `claude-sonnet-5-5` (as relayed). Different model, separate subagent session. I wrote none of the draft and none of the round-2 replacement texts; fresh to this row |
| Subject | `scratchpad\o59_final5.txt`, one line, 11,627 bytes, ends in a single LF, no CR |
| SHA-256 | Line without its LF: `724aae065b2f403cd054494f689a3579db4e172b755f8658af36bca36b5775dd`. Whole file: `3c4bae87726e46286b9617347c9d48319ba0ddb14f1a6f08eb2147dffc839ecb` |
| Base | `origin/main` `48b9efd50074414d9067899deb4cd0b7626f62bc` (fresh `git fetch` in my own scratch clone; ledger's last decision row is O58, line 278) |
| UTC window | 2026-10-15 06:47:07 to 06:49:52 UTC (`date -u`), plus write-up |
| Independence | Different model from the author; separate session; did not coordinate with other reviewers |

## Verdict

**REQUEST CHANGES** (one material finding, M-6).

Every requested change was applied with the exact text, and nothing else changed. All facts check out. But the new S-1 closing sentence contradicts the row's own instructions: the plan revision that O59 itself asks for (setting row 28's expiry to 2026-11-12 and rewriting row 36's "not authorized" text) "changes the text ... or expiry" of those rows, so on a literal reading it would strip this authorization from rows 28 and 36. A one-clause carve-out fixes it.

## Closure table

| Item | Applied | Exact text | Note |
| --- | --- | --- | --- |
| M-5 | Yes | Yes (Tier 2 wording) | Condition paraphrase matches plan section 16 ("only on an owner message, quoted in a ledger row, that names this record and its reviewer, or on a new independent re-derivation"). "Only on" is a necessary condition, so the sentence is accurate. The provenance note's "What would settle it" names the same two routes; O59 does not claim either route is met or unmet, so no conflict |
| S-2 clause | Yes | Yes | Appended to M-5 after a semicolon. Slight imprecision, see N-14 |
| S-1 (1) | Yes | Yes | |
| S-1 (2) | Yes | Yes | |
| S-1 (6) | Yes | Yes | "update them to match this row" |
| S-1 added sentence | Yes, at end of (1) | Yes | Creates M-6 |
| N-11 | Yes | Yes | |
| N-12 | Yes | n/a | File ends `|\n`, 0 CR bytes |
| S-3 | Yes | Yes | |
| S-4 | Yes | Yes | |
| S-5 | Yes | Yes | |
| S-6 | Yes | Yes, but placed mid-sentence | Instruction said "at the end of the first sentence of (6)"; it was put before "; a later plan revision is to update them ...". See N-13 |
| S-7 | Owner-confirmed (relayed, UNKNOWN to me) | No text change | Row already says "plan revision 0.8.9" |

## Sentence diff (final4 to final5, difflib on sentences and cells; equal sentences are byte-equal)

1. Context, Opus review sentence: "verdict APPROVE WITH NON-MATERIAL FINDINGS, with no material finding against the candidate." -> "... for the candidate, with no material finding against it (its one material finding, B-1, is against the draft closure record of pull request #628)." = S-4.
2. (1) row 28: "...the plan cell still reads "none" and this row controls that expiry until a later plan revision updates the cell." -> "...the plan cell still reads "none"; a later plan revision is to update the cell to match this row, and only a later binding ledger row can change that expiry." = S-1 (1).
3. (1) expiries: inserted "row 3 (expiry cell "SC-1 registered by 2026-11-12") on 2026-11-12;" after the row 19 clause. = S-5.
4. (1) D7: "Rows 7 and 33 name D7 as their closure phase; D7 merged as `cc09f9f7`; this row does not decide whether either row is closed." -> S-3 text ("...and row 23's temporary control says D7 adds a CODEOWNERS entry for the ledger (`.github/CODEOWNERS` has one on `main`); ... whether any of these rows is closed."). = S-3.
5. (1) end: inserted "A later plan revision that changes the text, severity, temporary control, owner or expiry of any of rows 1 to 36 does not carry this authorization to the changed row; that needs its own binding ledger row." = S-1 added sentence.
6. (2) end: "this row controls until a later plan revision updates the cell." -> "a later plan revision is to update the cell to match this row, and only a later binding ledger row can change this authorization or its terms." = S-1 (2).
7. (3): "Neither the owner's messages ... meets the plan's condition ...: the owner withdrew ..." -> M-5 text plus "; the plan's section 16 row records that the fresh review's re-runs cover only part of EG3." = M-5 + S-2 clause.
8. (5): "(until an accepted closure record exists)" -> "(a candidate, not an accepted closure record)". = N-11.
9. (6): inserted "; it also supersedes, as to residual authorization only, O57's statement that every other section 15 row is not authorized" and "update them" -> "update them to match this row". = S-6 + S-1 (6).
10. Line ending CRLF -> LF. = N-12.

No other difference. The Decided-by cell is byte-identical to final4 (curly quotes, both double spaces, `§` x3 unchanged).

## Per-check results

| Check | Result | Evidence (VERIFIED unless stated) |
| --- | --- | --- |
| Structure | PASS | One line, 6 pipes, 5 cells; non-ASCII only U+201C x5, U+201D x5, U+2019 x3, U+00A7 x3; 78 backticks (even); no `<`, `>`, `___`, TBD, TODO, "Merge #627"; `O59` absent from main's ledger; inserted after line 278 gives a one-line diff (`278a279`, numstat 1 0); `check-agent-contract.py` and `check-build-phase-adapters.py --strict` pass on a `git archive` copy with the row |
| Governing Decisions rule | PASS (quotes UNKNOWN vs chat) | New ID after the last row; edits no earlier row; Decided-by quotes five owner messages dated 2026-10-14, naming O59, rows 1-35, row 28, row 36 / VG-1 and the #619 review; none is a bare assent |
| Owner's required content | PASS | (1) rows 1-35 + row 28 at 2026-11-12; (2) row 36 on stated terms, "applies specifically to row 36", "does not itself implement `AGENT-CONTRACT-AC-2` ... does not extend any expiry"; (3) Sonnet facts, row stays `PARTIAL`; (4) qualified identity wording. AC-1 OPEN, three PARTIAL rows, no closure verdict, no completeness claim, old verdict not carried, no "Merge #627." |
| Plan facts | PASS | Plan blob `bf170ac0...` at `d1bb803b` and main; `4d61f396...` at `819634f6`; 36 rows; rows 1-35 byte-identical to 0.8.8; section 15 at `8844ecb3` = main. Row 28 expiry `none`; row 2 "review on 2026-10-26"; row 7 2026-10-26; row 3 "SC-1 registered by 2026-11-12"; row 19 2026-11-12 (O56); rows 3 and 22 `**Major**`; row 22 "add a second reviewing account or accept the gap"; row 23 "D7 adds one"; rows 7 and 33 closure "D7" / "D7 merge"; `cc09f9f7` = D7 (#611). All other rows dated |
| CODEOWNERS | PASS | `.github/CODEOWNERS:29` `/docs/evidence/gate-ledger.md @veridexaicom-source` on main |
| Section 16 | PASS | Exactly 3 `PARTIAL`: EG3 notes, closure candidate, review-1. Review-1 row contains "they cover only part of EG3" |
| "Only the line 306 residual is authorized" | PASS | Plan lines 362 (revision notes), 1105 (row 36 risk cell), 1159 (Closure Readiness) |
| Opus review facts | PASS | Head `5d4e897d...`, 12:55:19-13:05:03 UTC, APPROVE WITH NON-MATERIAL FINDINGS for Subject A, EG3 "PASS (relies on O55)", "Not a security-specialist pass"; only material finding B-1, against Subject B = #628's `closure-record-2026-10-14.md`; on main via #629 `314a4f68...` (gh: MERGED) |
| EG3 notes | PASS | Line 20: "104 occurrences of `"model":"claude-opus-5-5"` and no other value" |
| #628 | PASS | gh: OPEN, head `8889647a...`, 1 commit, 1 file, 0 comments, 0 reviews, updated 2026-10-14T10:12:36Z |
| O55-O58 | PASS | Read in full. Context statements true. O57: "every other row, including the Major ones and the 2026-10-26 rows, is not authorized" (so S-6 is accurate). O58 requires a binding row for row 36 |
| M-5 accuracy | PASS | See closure table |
| S-1 wording vs rest of row | FAIL | M-6 |
| Authority leakage | PASS | No sentence authorizes beyond rows 1-36, accepts #628, closes AC-1, implements AC-2, changes a gate result or extends an expiry. "Only a later binding ledger row can change ..." does not block a plan revision; it only says the revision alone does not change the decision (same pattern as O56) |

## Findings

| ID | Material | Label | Where | Finding | Recommended replacement |
| --- | --- | --- | --- | --- | --- |
| M-6 | Yes | VERIFIED (text) | End of (1): "A later plan revision that changes the text, severity, temporary control, owner or expiry of any of rows 1 to 36 does not carry this authorization to the changed row; that needs its own binding ledger row." | The row itself requires a later plan revision to update row 28's expiry cell ("none" -> 2026-11-12) and row 36's cell and risk text ("Not authorized. Only the line 306 residual is authorized ...") to match this row ((1), (2), (6)). That revision "changes the text ... or expiry" of rows 28 and 36, so read literally it strips this authorization from exactly those two rows and demands yet another binding row. Internal contradiction in a binding row; fails closed, but it makes the conforming revision self-defeating | "A later plan revision that changes the text, severity, temporary control, owner or expiry of any of rows 1 to 36, other than to make a cell match this row, does not carry this authorization to the changed row; that needs its own binding ledger row." |
| N-13 | No | VERIFIED | (6), first sentence | S-6 clause placed mid-sentence, not at its end as instructed. It now sits between "the plan's statements ... are superseded" and "a later plan revision is to update them to match this row", so "them" could be read to include O57's statement (a ledger row no plan revision can update), and "it" has an unclear antecedent | "...are superseded by this row as to residual authorization and that expiry only; a later plan revision is to update them to match this row; this row also supersedes, as to residual authorization only, O57's statement that every other section 15 row is not authorized." |
| N-14 | No | VERIFIED | (3), S-2 clause | The plan's section 16 row says the D4 report re-runs (of four records, including the Opus review) "cover only part of EG3". O59 says "the fresh review's re-runs cover only part of EG3", while its Context says the fresh review re-derived EG1 to EG6. Slight overgeneralization | "; the plan's section 16 row for that review records that the D4 report re-runs, including the fresh review's, cover only part of EG3." |

## Commands run

- `date -u` (start, end); `sha256sum`; `od -c` of the file tail
- `git clone --no-checkout` of the local repo into `scratchpad\rv3\repo`, `git remote set-url` to GitHub, `git fetch origin`, `git rev-parse origin/main`, `git log --oneline -3`
- `git rev-parse <c>:docs/agent-contract-consolidation-plan.md` for `d1bb803b`, `origin/main`, `819634f6`; `git show` of the plan at main, `819634f6`, `8844ecb3`; the ledger; `.github/CODEOWNERS`; the Opus record, EG3 notes and provenance note; `git show --stat 314a4f68`; `git log -1 cc09f9f7`
- Python: sentence diff final4 vs final5; cell split; byte scan; section 15 row comparison and every row's severity and expiry; section 16 `PARTIAL` scan; phrase grep
- `gh pr view 628/629/619 --json ...` (read-only)
- `git archive origin/main`, row inserted after O58, `diff`, `git diff --no-index --numstat`, `python -I scripts/check-agent-contract.py`, `python -I scripts/check-build-phase-adapters.py --strict` (both pass)

## Limitations

- I cannot see the owner's chat: quotes, the relayed round-3 instruction and S-7 confirmation are `UNKNOWN` to me.
- I did not re-run the Opus review's derivations; I checked its record.
- No pytest, no CI, no PyYAML-dependent validators; no cluster, no secrets.

## Failure proof (what I attacked)

- Unrequested edits: held (diff shows only the listed items).
- Placeholder, CR, hidden characters, stray pipes: held.
- Free ID, append position, one-line diff, validators: held.
- Facts (plan blobs, rows, CODEOWNERS, PARTIAL count, Opus record, B-1 target, 104 fields, #628, O55-O58): held.
- M-5 against plan and provenance text: held.
- S-1 "only a later binding ledger row ..." as a block on legitimate revisions: held (it limits effect, not revision).
- S-1 added sentence against the row's own conforming-revision instruction: broke (M-6).
- S-6 placement and reference: weak (N-13).
- S-2 clause precision: weak (N-14).
- Authority leakage (beyond rows 1-36, #628, AC-1, AC-2, gate result, expiry): held.
