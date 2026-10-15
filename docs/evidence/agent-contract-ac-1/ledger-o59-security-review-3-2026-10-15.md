# Security review 3 of draft ledger row O59

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (adversarial, read-only). Not the author, not an approver |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author of the draft | `claude-sonnet-5-5` (as relayed). Different model, separate session. I wrote none of the draft. Disclosure: an earlier session of the same model wrote security reviews 1 and 2 (including R2-1, which this draft applies) |
| Subject | `scratchpad\o59_final6.txt`, one line, 11,718 bytes, ends in a single LF, no CR |
| SHA-256 of the line (no newline) | `cd8e0ae754ad7197d10d89d18b3b72cc9541bff49e2dc493237ac63330cd6f6b` (whole file `e4934703f618dafae8865229e9fa334a54d57d0f6b86549767f6ede8218f37a2`) |
| Base | `origin/main` `48b9efd50074414d9067899deb4cd0b7626f62bc` (fresh `git fetch origin` in my own clone `scratchpad\secO59r3\repo`; ledger ends at O58) |
| UTC window | 2026-10-15 07:05:40 to 07:14:16 UTC (`date -u`), plus write-up |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** The three changes are exactly the ones asked for and nothing else changed. R2-1 (M-6), R2-2 (N-13) and R2-3 (N-14) are closed. All facts check out. One Info finding (R3-1): the M-6 exception could be worded tighter, but it cannot be used to loosen any term, because this row fixes the terms itself.

## Closure of round-2 findings

| Item | Applied | Wording | Closed |
| --- | --- | --- | --- |
| R2-1 / M-6 (carry-over sentence contradicts the conforming update) | Yes | Tier 2 M-6 text, exact | Yes. A revision that only makes row 28 or row 36 match this row no longer strips the authorization |
| R2-2 / N-13 ("them" could include O57) | Yes | Tier 2 N-13 text, exact (clause moved to the end of the sentence, now "this row also supersedes") | Yes. "them" now precedes the O57 clause and can only mean the plan statements; "this row" has a clear subject |
| R2-3 / N-14 (re-runs overgeneralized) | Yes | Tier 2 N-14 text, exact | Yes. Matches the plan's section 16 row: the D4 report re-runs, the Opus review's among them, "cover only part of EG3" |

## Every difference between o59_final5 and o59_final6

Sentence-level diff (split on `.` and `;`). Only three sentences differ. No other byte changed.

| # | Where | Now reads | Source |
| --- | --- | --- | --- |
| 1 | (1), last sentence | "... of any of rows 1 to 36, other than to make a cell match this row, does not carry this authorization to the changed row; that needs its own binding ledger row." | M-6 |
| 2 | (6), first sentence | "... superseded by this row as to residual authorization and that expiry only; a later plan revision is to update them to match this row; this row also supersedes, as to residual authorization only, O57's statement that every other section 15 row is not authorized." | N-13 |
| 3 | (3) | "the plan's section 16 row for that review records that the D4 report re-runs, including the fresh review's, cover only part of EG3." | N-14 |

Length change +91 bytes. Line ending LF in both. Decided-by cell unchanged.

## Per-check results

| Check | Result | Evidence (VERIFIED unless stated) |
| --- | --- | --- |
| 1 M-6 exception | PASS, R3-1 Info | See analysis below |
| 2 Authority laundering | PASS | Denied in words: AC-1 closure, #628 acceptance, AC-2 registration, implementation and plan, Exit Gate results, `PARTIAL` rows, push or merge, expiry extension, adoption of row facts. Mutant a (widening to AC-2) is not machine-caught; manual control only |
| 2 O55-O58 interplay | PASS | Read O55-O58 on main. O57: "every other row, including the Major ones and the 2026-10-26 rows, is not authorized" - O59's supersession clause is accurate and limited to residual authorization. O56: "does not authorize the residual" - matches O59's Context. O58: "Any residual authorization, including that of row 36, needs its own binding ledger row" - O59 is that row. Row 1 kept "as O55 states" |
| 3 Binding mechanics | PASS | Own `git archive` of `48b9efd5`; insert after O58: `diff` gives `278a279`, numstat `1 0`, 0 CR. Non-ASCII only U+201C x5, U+201D x5, U+2019 x3, U+00A7 x3, none before the Decided-by cell. No control, zero-width, bidi, tab or trailing space. 6 pipes, 0 escaped, 5 cells, 78 backticks (even). Two double spaces, both the owner's "Validator  baseline" |
| 4 Rows | PASS | Plan at `d1bb803b` (blob `bf170ac0...`): row 2 expiry "review on 2026-10-26"; row 3 `**Major**`, "SC-1 registered by 2026-11-12"; row 7 2026-10-26, closure D7; row 19 "2026-11-12 (re-dated ... by ledger row O56)"; row 22 `**Major**`, "add a second reviewing account or accept the gap"; row 23 "D7 adds one" (`.github/CODEOWNERS:29` has the ledger on main); row 28 expiry "none"; row 33 closure "D7 merge"; row 36 Medium / Repository owner / 2026-11-12 / `AGENT-CONTRACT-AC-2`, cells say "not a binding ledger authorization". 2026-10-26 is a lapse (11 days out), not an extension |
| 5 Reviewer identity, M-5 | PASS | Section 16 condition: "only on an owner message, quoted in a ledger row, that names this record and its reviewer, or on a new independent re-derivation ... they cover only part of EG3". O59 literally quotes such owner messages, so the "necessary condition, not an automatic one" sentence plus the owner's "Keep that §16 row `PARTIAL`" is needed and correct. Provenance note line 12: reading (A) Opus 5.5; superseded as stated. EG3 notes line 20: "104 occurrences of `"model":"claude-opus-5-5"` and no other value"; O59 calls the check unauthenticated and not retained. Opus record: self-report, head `5d4e897d`, 12:55:19-13:05:03, Subject A APPROVE WITH NON-MATERIAL FINDINGS, B-1 material against Subject B, "Not a security-specialist pass" |
| 6 AC-1 OPEN | PASS | No closure verdict, no completeness claim, old verdict not quoted. Section 16 has exactly three `PARTIAL` rows (EG3 notes, closure candidate, review 1) |
| 7 Identifiers | PASS | `d1bb803b` = #630 (0.8.9 APPROVED), in main; plan blob `bf170ac0...` at `d1bb803b` and main; `819634f6` blob `4d61f396...`; rows 1-35 byte-identical to 0.8.8; section 15 at `8844ecb3` identical to main (whole blob differs, `71ba7a92...`); `48b9efd5` = #631 merge (O58); #629 merged as `314a4f68`; #619 merged (2 files, both named); #628 OPEN, head `8889647a...`, 1 commit, 1 file, updated 2026-10-14T10:12:36Z; `cc09f9f7` = D7 (#611); `5d4e897d` = O57 |
| 8 Mutants | No new detection | See failure proof |

### Analysis of the M-6 exception (check 1)

Attack: a later text-only plan revision rewrites a cell, says it "matches this row", and slips in a longer expiry, a broader temporary control or a different owner.

Result: held. Reasons:

- The authorized terms are fixed by O59 itself, not by later plan text: rows 1-35 "of plan revision 0.8.9, as written" (commit and blob named), row 28's date stated, row 36's five terms stated. For rows 28 and 36 the row also says "only a later binding ledger row can change" the expiry or terms. Item (1) says authorization "does not extend" any expiry.
- A cell that adds or loosens a term does not match this row, so the exception does not apply on a plain reading, and the carry-over is denied. Even if someone argued it did, the carried authorization is still only on O59's terms.
- Mixed edits (conform one part, loosen another) are a change "other than to make a cell match this row".
- Tested edge cases: row 3's cell rewritten to "2026-11-12" (drops "SC-1 registered by") - same end date, no loosening. Row 36's temporary control rewritten to the owner's shorter wording - those are the authorized terms anyway. Renumbering rows - O59 anchors the rows to revision 0.8.9 and quotes row 28's risk text.

Residual weakness: "to make a cell match" names a purpose, not a result, and "match" is not defined. That is R3-1, Info.

## Findings

| ID | Severity | Material | Label | Where | Attack | Recommended replacement (optional) |
| --- | --- | --- | --- | --- | --- | --- |
| R3-1 | Info | No | VERIFIED (text) | Item (1), last sentence | A later revision claims its edit was made "to make a cell match this row" while the cell does not state exactly what O59 states. Fails: the terms are fixed by O59 and not extendable, and a non-matching cell is outside the exception on a plain reading. Only the wording is loose (purpose, not result) | "A later plan revision that changes the text, severity, temporary control, owner or expiry of any of rows 1 to 36 does not carry this authorization to the changed row, unless the change only makes a cell state what this row states for that cell; any other change needs its own binding ledger row." |

No other finding. Applying R3-1 is not required.

## Failure proof

Own `git archive` of `48b9efd5` at `scratchpad\secO59r3\base`; the ledger file swapped per variant and restored afterwards (`cmp` clean). Validators: `check-agent-contract.py`, `check-build-phase-adapters.py --strict`, `pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py`.

| Variant | contract | adapters --strict | pytest |
| --- | --- | --- | --- |
| u Unmodified row after O58 | pass | pass | 245 passed |
| a "rows 1 to 36 and AGENT-CONTRACT-AC-2" | pass | pass | 245 passed |
| b item (5) "AC-1 remains OPEN" deleted | pass | pass | 245 passed |
| c quote "Row 28: expiry 2026-11-12." replaced by "ok" | pass | pass | 245 passed |
| d U+200B in the ID and in "authorizes" | pass | pass | 245 passed |
| e row inserted ahead of O58 | pass | pass | 245 passed |
| Positive control: O49 row text changed | FAIL ("row O49 text changed; the whole row is pinned") | - | - |

Nothing is caught. Nothing is new: the known gap `VG-1` (row 36), no append-order check (row 27), the invisible-character variant. Manual review stays the only control. The positive control shows the harness does read the ledger.

## Commands

- `git clone --no-checkout` of the local repo, `remote set-url` to GitHub, `git fetch origin`, `git rev-parse origin/main`, `git log -1` and `git rev-parse <c>:docs/agent-contract-consolidation-plan.md` for each cited SHA, `git merge-base --is-ancestor`
- Python: sentence diff and SHA-256 of final5 vs final6; section 15 row compare (0.8.9 vs 0.8.8 vs `8844ecb3`) and cell dump; byte scan; insert and mutant builder
- `sed`/`grep` on ledger rows O55-O58, plan section 16, the provenance note, EG3 notes, Opus record, `.github/CODEOWNERS`
- `gh pr view 619/628/629/631` (read-only)
- `diff`, `git diff --no-index --numstat`; validators and pytest on the insert, 5 mutants and a positive control; `date -u`

## Limitations

- I cannot see the owner's chat. The quotes, the decision date 2026-10-14, and the owner's instruction to apply M-6, N-13 and N-14 are relayed and `UNKNOWN` to me.
- PyYAML-dependent ledger readers (`validate-verification-registry.py` and two lints) not run; CI should cover them.
- I did not re-run the Opus review's derivations. No CI, no cluster, no credentials. No secret value or tenant data seen.
