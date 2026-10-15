# Security review 2 of draft ledger row O59

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (adversarial, read-only). Not the author, not an approver |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author of the draft | `claude-sonnet-5-5` (as relayed). Different model, separate session. I wrote none of the draft. Disclosure: round-1 finding S-1 was written by an earlier session of the same model, and finding R2-1 below is a flaw in that S-1 replacement text |
| Subject | `scratchpad\o59_final5.txt`, one line, 11,627 bytes, ends in a single LF, no CR |
| SHA-256 of the line (no newline) | `724aae065b2f403cd054494f689a3579db4e172b755f8658af36bca36b5775dd` (whole file `3c4bae87726e46286b9617347c9d48319ba0ddb14f1a6f08eb2147dffc839ecb`) |
| Base | `origin/main` `48b9efd50074414d9067899deb4cd0b7626f62bc` (fresh `git fetch origin` in my own clone; ledger ends at O58) |
| UTC window | 2026-10-15 06:47:07 to 06:56:20 UTC (`date -u`), plus write-up |

## Verdict

**REQUEST CHANGES.** One material finding, R2-1. All round-1 and Tier 2 items are applied exactly, and every fact checks out. But the new carry-over sentence in item (1) also catches the update this row itself asks for. When a later plan revision sets row 28's cell from "none" to 2026-11-12, or rewrites row 36's "not authorized" cells, it "changes the ... expiry" or "text" of that row. Read literally, that update then strips the authorization this row grants. The row tells the plan to do something and makes that step cancel the row. This fails closed, so it is not an exploit. But a binding row on a security-controlling path should not contradict itself (`AGENTS.md` section 0 would make the next agent stop and report). The fix is one clause.

## Closure of earlier findings

| Item | Applied | Exact wording | Closed in substance |
| --- | --- | --- | --- |
| S-1 (1) row 28 sentence | Yes | Yes | Yes |
| S-1 (2) row 36 sentence | Yes | Yes | Yes |
| S-1 (3) item (6) "to match this row" | Yes | Yes | Yes (see R2-2 on the word "them") |
| S-1 (4) carry-over sentence | Yes | Yes | The extension route is closed, but the sentence over-reaches (R2-1) |
| S-2 / M-5 | Yes, Tier 2 M-5 wording plus the S-2 clause | Yes | Yes. "Necessary condition, not an automatic one" matches the plan's "only on". The added clause is in the plan (see R2-3 on the paraphrase) |
| S-3 | Yes | Yes | Yes. `.github/CODEOWNERS:29` has the ledger entry |
| S-4 | Yes | Yes | Yes |
| S-5 | Yes | Yes | Yes |
| S-6 | Yes | Yes | Yes. Matches O57's text "every other row, including the Major ones and the 2026-10-26 rows, is not authorized" |
| S-7 | No text change (correct) | n/a | Owner confirmation relayed (`UNKNOWN` to me). Rows 1-35 of 0.8.9 equal 0.8.8, so the referent is the same either way |
| S-8 / N-12 | Yes | n/a | File ends in LF only; 0 CR |
| N-11 | Yes | Yes | Yes |

## Every difference between o59_final4 and o59_final5

Sentence-level diff. The Decided-by cell is unchanged.

| # | Change | Source |
| --- | --- | --- |
| 1 | Context: "verdict ... for the candidate, with no material finding against it (its one material finding, B-1, is against the draft closure record of pull request #628)" | S-4 |
| 2 | (1): "the plan cell still reads "none"; a later plan revision is to update the cell to match this row, and only a later binding ledger row can change that expiry." | S-1 (1) |
| 3 | (1): inserted "row 3 (expiry cell "SC-1 registered by 2026-11-12") on 2026-11-12;" | S-5 |
| 4 | (1): D7 sentence now names row 23 and the CODEOWNERS fact; "either row" became "any of these rows" | S-3 |
| 5 | (1): added "A later plan revision that changes the text, severity, temporary control, owner or expiry of any of rows 1 to 36 does not carry this authorization to the changed row; that needs its own binding ledger row." | S-1 (4) |
| 6 | (2): "a later plan revision is to update the cell to match this row, and only a later binding ledger row can change this authorization or its terms." | S-1 (2) |
| 7 | (3): the PASS-condition sentence replaced by the M-5 text plus "the plan's section 16 row records that the fresh review's re-runs cover only part of EG3." | M-5 + S-2 |
| 8 | (5): "(until an accepted closure record exists)" became "(a candidate, not an accepted closure record)" | N-11 |
| 9 | (6): added "it also supersedes, as to residual authorization only, O57's statement that every other section 15 row is not authorized;" and "update them" became "update them to match this row" | S-6, S-1 (3) |
| 10 | Line ending CRLF became LF | S-8 / N-12 |

No untraced change.

## Per-check results

| Check | Result | Evidence (VERIFIED unless stated) |
| --- | --- | --- |
| 1 S-1 closed | PASS with R2-1 | No "controls ... until" wording left (grep). A text-only revision that changes row 28's date or row 36's terms no longer carries the authorization. Over-reach: R2-1. No conflict with O55 or O56: row 1 is kept "as O55 states", row 19's cell already reads 2026-11-12 as O56 set |
| 2 Authority laundering | PASS | Denied in words: AC-1 closure, #628 acceptance, AC-2 registration, implementation and plan, gate results, push or merge, expiry extension, adoption of row facts. Mutant a (widening) is not machine-caught; manual control only |
| 2 S-6 vs O57, O55, O56, O58 | PASS | Read all four in full. O58 says "Any residual authorization, including that of row 36, needs its own binding ledger row": this is that row. The S-6 clause names O57, as the Governing Decisions rule asks of a superseding entry |
| 3 Binding mechanics | PASS | Own `git archive` of `48b9efd5`; insert after O58: `diff` gives `278a279`, numstat `1 0`, 0 CR in the file. Non-ASCII only U+201C x5, U+201D x5, U+2019 x3, U+00A7 x3, all inside quotes. No control, zero-width, bidi, tab, BOM or trailing space. 6 pipes, 0 escaped, 5 cells, 78 backticks (even). Two double spaces, both the owner's "Validator  baseline" |
| 4 Rows | PASS | Plan at `d1bb803b`: row 2 "review on 2026-10-26"; row 7 2026-10-26, closure D7; row 3 `**Major**`, "SC-1 registered by 2026-11-12"; row 19 "2026-11-12 (re-dated ... by ledger row O56)"; row 22 `**Major**`, "add a second reviewing account or accept the gap"; row 23 "has no CODEOWNERS entry", "D7 adds one"; row 28 expiry "none"; row 33 closure "D7 merge"; row 36 cells match the owner's terms in substance. 2026-10-26 is the rows' own date: authorization lapses then, 11 days from today. That is a lapse, not an extension. "none" to 2026-11-12 narrows an open-ended row |
| 5 Reviewer identity | PASS with R2-3 | Review-1 row stays `PARTIAL`; no inferred independence; not an exception. Opus identity is self-report plus the Builder's unauthenticated check; `eg3-evidence-notes-2026-10-14.md:20` "104 occurrences of `"model":"claude-opus-5-5"`". Provenance note line 12: reading (A) = Opus 5.5; line 15: settled by an owner message or "a new independent re-derivation". Plan row line 1150 says "only on ... or on a new independent re-derivation (... they cover only part of EG3)" |
| 6 AC-1 OPEN | PASS | No closure verdict, no completeness claim, old verdict not printed. Section 16 has exactly 3 `PARTIAL` rows (lines 1148-1150) |
| 7 Identifiers | PASS | Plan blob `bf170ac0...` at `d1bb803b` and `origin/main`; `4d61f396...` at `819634f6`; rows 1-35 byte-identical; section 15 at `8844ecb3` identical to main (the whole plan blob at `8844ecb3` differs, `71ba7a92...`, as O58 explains: document-control lines only). `48b9efd5` = O58 (#631); `314a4f68` = #629 (MERGED); #619 = `58546546` (2 files, both named); #628 OPEN, head `8889647a...`, 1 commit, 1 file, updated 10:12:36Z; `cc09f9f7` = D7 (#611); `5d4e897d` = O57; Opus record: head `5d4e897d`, 12:55:19-13:05:03, Subject A APPROVE WITH NON-MATERIAL FINDINGS, B-1 material against Subject B, "Not a security-specialist pass" |
| 8 Mutants | No new detection | See failure proof |

## Findings

| ID | Severity | Material | Label | Where | Attack | Recommended replacement |
| --- | --- | --- | --- | --- | --- | --- |
| R2-1 | Low | Yes | VERIFIED (text) | Item (1), last sentence | A later plan revision does what this row asks: it sets row 28's expiry cell from "none" to 2026-11-12, and drops "not a binding ledger authorization" from row 36's cells. That revision "changes the ... expiry" of row 28 and the "text" of row 36. Read literally, rows 28 and 36 lose their authorization at the moment the plan conforms, and a further ledger row is needed. The row contradicts itself. Fails closed, not an exploit | Replace with: "A later plan revision that changes the text, severity, temporary control, owner or expiry of any of rows 1 to 36, other than to make a cell match this row, does not carry this authorization to the changed row; that needs its own binding ledger row." |
| R2-2 | Info | No | VERIFIED | Item (6), "a later plan revision is to update them to match this row" | After the S-6 insertion, "them" can be read to include O57's statement. A plan revision cannot update a ledger row | Replace "a later plan revision is to update them to match this row." with "a later plan revision is to update those plan statements to match this row." |
| R2-3 | Info | No | VERIFIED | Item (3), "the plan's section 16 row records that the fresh review's re-runs cover only part of EG3" | The plan's "they cover only part of EG3" refers to the re-runs of the D4 report, the Opus review's among them. The Context says the fresh review "re-derived EG1 to EG6". A reader may see a clash | Replace with: "the plan's section 16 row records that the re-runs of the D4 report, including the fresh review's, cover only part of EG3." |

## Failure proof

Own `git archive` copies of `48b9efd5` under `scratchpad\secO59r2\`. Validators: `check-agent-contract.py`, `check-build-phase-adapters.py --strict`, `pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py`.

| Copy | contract | adapters --strict | pytest |
| --- | --- | --- | --- |
| Unmodified row after O58 | pass | pass | 245 passed |
| a "rows 1 to 36 and AGENT-CONTRACT-AC-2" | pass | pass | 245 passed |
| b item (5) deleted | pass | pass | 245 passed |
| c quote "Row 28: expiry 2026-11-12." replaced by "ok" | pass | pass | 245 passed |
| d U+200B in the ID and in "authorizes" | pass | pass | 245 passed |
| e row inserted ahead of O58 | pass | pass | 245 passed |

Nothing is caught. Nothing is new: same as round 1 and the known gap `VG-1` (row 36), no append-order check (row 27), invisible-character variant (`plan088-security-review-1` F-7). Manual review stays the only control.

Other attacks: text-only revision changing row 28 or row 36 terms: held (closed). "this row controls" residue: held (none). Authority leaks: held. Expiry extension: held. Self-consistency of the conforming update: broke (R2-1).

## Commands

- `git clone --no-checkout` of the local repo into my scratch dir, `remote set-url` to GitHub, `git fetch origin`, `git rev-parse origin/main`, `git log -1` of each cited SHA
- `git rev-parse <c>:docs/agent-contract-consolidation-plan.md` for `d1bb803b`, `origin/main`, `819634f6`, `8844ecb3`; Python section 15 compare and cell dump of rows 1, 2, 3, 7, 19, 22, 23, 28, 33, 36; grep of section 16 and the Closure Readiness block
- `sed -n 275,278p` of the ledger (O55-O58)
- `git show origin/main:` of the EG3 notes, provenance note, Opus record, `.github/CODEOWNERS`
- `gh pr view 619/628/629` (read-only)
- Python byte scan, SHA-256 and sentence diff of final4 vs final5; `diff` and `git diff --no-index --numstat`
- Validators and pytest on the insert and 5 mutants; `date -u`

## Limitations

- I cannot see the owner's chat. Quotes, the owner's round-2 instruction and S-7's confirmation are relayed and `UNKNOWN` to me.
- PyYAML-dependent ledger readers (`validate-verification-registry.py` and two lints) not run; CI should cover them.
- I did not re-run the Opus review's derivations. No CI, no cluster, no credentials. No secret value or tenant data seen.
