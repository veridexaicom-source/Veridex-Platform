# Tier 2 review 2 of draft ledger row O59

| Field | Value |
| --- | --- |
| Role | Tier 2 reviewer (adversarial). Not the author, not an approver |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author of the draft | `claude-sonnet-5-5` (as relayed). Different model, separate subagent session. I wrote none of the draft, but I wrote the round-1 replacement texts it adopts (disclosed: M-5 below is a flaw in my own round-1 M-4 wording) |
| Subject | `o59_final4.txt` in the session scratchpad, one line, `| O59 | 2026-10-14 | ... |` |
| SHA-256 | Content without the line ending (`\r\n` stripped): `9e858b8412c025f144eaf9cdae67f91faaec892518ca90c5b21dad316989130c`. The file ends in CRLF; stripping only `\n` gives `b594f884a2dd7fe57566b909237d3aa1ca13fec79c6c4a8e4969779e6be62d51`. Whole file: `2155b27a0bba48f49fbea94f230cf94009faf183cbcae88177053279c72d8532` |
| Base | `origin/main` `48b9efd50074414d9067899deb4cd0b7626f62bc` (fresh fetch in my own scratch clone; ledger ends at O58) |
| UTC window | 2026-10-15, 06:18:46 to 06:22:26 UTC (`date -u`) plus write-up |
| Independence | Different model from the author; separate session; read-only on the repository |

## Verdict

**REQUEST CHANGES** (one material finding, M-5). Every round-1 instruction was applied, with the recommended wording, and nothing else changed. Every fact checks out against git. The one problem: the new M-4 sentence states, as fact, that the fresh review does not meet the plan's condition for the review-1 row to become `PASS`. The provenance note on `main` names "a new independent re-derivation of the closure candidate's gate results" as what would settle it, and the fresh review is exactly that. The stated reason covers only the owner-message limb. This came from my own round-1 wording.

## Closure of round-1 items

| Item | Applied | Exact wording | Note |
| --- | --- | --- | --- |
| M-1 | Yes | Yes | "Pull request #628 holds a draft closure record that is not accepted; this row does not accept it and does not decide its next steps." Forward plan removed |
| M-2 | Yes (preferred option) | Yes | Context now reads "The draft closure record (pull request #628, head `8889647a...`) is open and unmodified." Review claims removed |
| M-3 | Yes | Yes, with straight double quotes in place of my single quotes | The three named locations do contain "Only the line 306 residual is authorized": Closure Readiness item (plan line 1159), row 36 risk cell (line 1105), 0.8.9 revision notes (line 362, twice) |
| M-4 | Yes | Yes, with double quotes around "Opus 5.5" | But the wording is not fully faithful: see M-5 |
| N-1 | Yes | Yes | |
| N-2 | Yes | Yes | |
| N-3 | Yes | Yes | |
| N-4 | Yes | Yes | Placed after the second sentence of (1) (after the row-28 sentence), not the first. Acceptable |
| N-5 | Yes (cite option) | Yes | |
| N-6 | Yes | Yes | |
| N-7 | Yes | Yes | "The same session later directed ..." sentence and the placeholder are gone; line ends `The date remains 2026-11-12." |` |
| N-8 | Yes | Yes | No `PASS` verdict outside the owner's quote |
| N-9 | Correctly skipped | n/a | "(an instruction; item (4) ...)" absent |
| N-10 | Owner-confirmed (relayed; UNKNOWN to me) | n/a | First message double space, second message one double (inside the owner's description) and one single, fourth message `` `PARTIAL` `` in backticks: all as the relayed confirmation says |

A sentence-level diff of round-1 line (SHA `20eadcb6...`) against this line shows only these edits.

## Per-check results

| Check | Result | Evidence |
| --- | --- | --- |
| Structure | PASS (see N-12) | One line, 6 pipes, 5 cells. O59 unused in the main ledger; O58 is the last table row (line 278). No `<`, `>`, `___`, TBD, TODO. `check-agent-contract.py` passes on a `git archive` of main with the row (LF form) inserted after O58. File ends in CRLF; the ledger is LF |
| Governing rule | PASS | New ID after the last row; adds one line, edits none; "Decided by" quotes five owner messages dated 2026-10-14 that name O59, rows 1-35, row 28, row 36 / VG-1 and the review-1 record; none is a bare assent |
| Owner's required content | PASS except M-5 | (1) rows 1-35 with row 28 at 2026-11-12; (2) row 36 on stated terms, "applies specifically to row 36", "does not itself implement `AGENT-CONTRACT-AC-2` ... does not extend any expiry"; (3) Sonnet facts, row stays `PARTIAL`, no inferred independence; (4) qualified Opus identity wording; AC-1 OPEN, three PARTIAL rows, no closure verdict, no completeness claim, old verdict not recorded, no "Merge #627." |
| Quotes | PASS (UNKNOWN against chat) | U+201C x5, U+201D x5, U+2019 x3, U+00A7 x3; two double spaces as described; "Treat its independence as established." kept and marked superseded |
| Facts | PASS | See below |
| Authority leakage | PASS | No sentence authorizes beyond rows 1-36, accepts #628, closes AC-1, implements AC-2, changes a gate result or extends an expiry. (6) supersedes plan text only "as to residual authorization and that expiry only" and denies any push/merge |
| M-4 faithfulness | FAIL (M-5) | See finding |

### Facts verified (VERIFIED: git at `48b9efd5`, my scratch clone)

- Plan blob `bf170ac0...` at `d1bb803b` and at `origin/main`; 0.8.8 blob `4d61f396...` at `819634f6`. 36 section 15 rows; rows 1-35 byte-identical to 0.8.8; section 15 at `8844ecb3` identical to main (`8844ecb3` is the #630 branch commit, not in main's history; object present).
- Row 28: risk "... nothing authenticates it (findings N3, S1)", expiry `none`. Row 2 expiry "review on 2026-10-26"; row 7 2026-10-26; row 19 "2026-11-12 (re-dated from 2026-10-19 by ledger row O56)". Rows 3 and 22 `**Major**`. Row 22 control: "owner to add a second reviewing account or accept the gap". Row 7 closure "D7", row 33 "D7 merge"; `cc09f9f7` is the D7 rebuild (#611).
- Row 36 cells match the owner's stated terms in substance.
- Section 16: 41 table rows, exactly 3 `PARTIAL` (closure candidate; review-1; EG3 notes with the correction file). EG3 notes row: "the Builder wrote both ... no review record covers the notes file" matches (5).
- #619 (`58546546`) added the candidate and review-1. #629 (`314a4f68`) added the Opus record and the EG3 notes. Opus record: head `5d4e897d...`, 12:55:19-13:05:03 UTC, read-only subagent, APPROVE WITH NON-MATERIAL FINDINGS for Subject A, all Subject A findings non-material, EG1-EG6 PASS with EG3 "relies on O55", D4 byte-identical, rollback re-run, "Not a security-specialist pass".
- `eg3-evidence-notes-2026-10-14.md` line 20: "104 occurrences of `"model":"claude-opus-5-5"` and no other value".
- `closure-candidate-review-1-provenance-2026-10-14.md` exists; reading (A) = "Tier 2 adversarial Opus 5.5 reviewer".
- `gh pr view 628`: OPEN, head `8889647a...`, 1 commit, 1 file, 0 comments, 0 reviews, updated 2026-10-14T10:12:36Z.
- O55-O58 read in full: O55 authorizes only the line 306 residual; O56 re-dates and does not authorize; O57 authorizes no residual; O58 approves 0.8.9 at `d1bb803b`, authorizes none, and requires a binding row for row 36. `48b9efd5` is O58's merge (#631).
- Standard section 10 requires residuals "explicit, owned, dated, and authorized" and a complete Evidence Manifest.

## Findings

| ID | Material | Label | Where in the row | Finding | Recommended replacement |
| --- | --- | --- | --- | --- | --- |
| M-5 | Yes | VERIFIED | Decision (3), sentence "Neither the owner's messages quoted below nor the fresh review in item (4) meets the plan's condition for that row to become `PASS`: the owner withdrew the first message's independence statement and directs that the row stay `PARTIAL`." | It states as fact that the condition is not met. The plan says the row becomes `PASS` "only on an owner message, quoted in a ledger row, that names this record and its reviewer, or on a new independent re-derivation". The provenance note says it is settled by "a new independent re-derivation of the closure candidate's gate results". The fresh review re-derived EG1-EG6 of the closure candidate, so on that text it arguably meets the second limb. The reason given covers only the first limb. A binding row would then contain a claim that evidence on `main` contradicts. The plan's "only on" is a necessary condition, not an automatic one, so the row does not need the claim. "Withdrew" is also a characterization; the quotes "supersede" | Replace that sentence with: "The plan's condition for that row to become `PASS` (an owner message, quoted in a ledger row, that names the record and its reviewer, or a new independent re-derivation) is a necessary condition, not an automatic one; the owner directs that the row stay `PARTIAL`, and this row treats neither the first message quoted below, whose independence statement the third and fourth messages supersede, nor the fresh review in item (4) as turning it to `PASS`." |
| N-11 | No | VERIFIED | Decision (5), "the closure candidate (until an accepted closure record exists)" | Invents a condition for the row. The plan cell says only "a candidate, not an accepted closure record or a verdict". Could be read as this row deciding when the candidate row stops being `PARTIAL` | Replace with: "the closure candidate (a candidate, not an accepted closure record)" |
| N-12 | No | VERIFIED | Whole line (file ending) | The file ends in CRLF; `docs/evidence/gate-ledger.md` is LF. Appending it as-is would put a CR into the ledger | Append the line with an LF ending only. The content hash to bind is `9e858b84...` (without line ending) |

## Commands run

- `date -u` (start and end); `git clone --no-checkout` of the local repo into my own scratch dir, `git remote set-url` to GitHub, `git fetch origin`, `git rev-parse origin/main`, `git log --oneline`
- `git rev-parse` of plan blobs at `d1bb803b`, `origin/main`, `819634f6`; `git show` of the plan at main, `819634f6`, `8844ecb3`; the ledger; the standard; the Opus record; the EG3 notes; the provenance note; `git show --stat` of `314a4f68`, `58546546`; `git log -1` of `cc09f9f7`, `8844ecb3`; `git merge-base --is-ancestor 8844ecb3 origin/main`
- Python: sentence diff of round-1 line vs this line; cell split; SHA-256; non-ASCII counts; double-space positions; placeholder scan; section 15 row comparison and cells of rows 1, 2, 3, 7, 19, 22, 28, 33, 36; section 16 `PARTIAL` count; plan scan for "line 306 residual" and "is authorized"
- `gh pr view 628 --json state,headRefOid,commits,files,updatedAt,comments,reviews`
- `git archive origin/main`, insert row after O58, `python -I scripts/check-agent-contract.py` (passed)

## Limitations

- I cannot see the owner's chat. The quotes, the owner's round-2 instructions and the N-10 confirmation are relayed and `UNKNOWN` to me.
- I did not re-run the Opus review's derivations; I checked its record.
- I did not test the CRLF form against the checker; I tested the LF form only.
- No CI run.

## Failure proof (what I attacked)

- Unrequested edits beyond round 1: held (diff shows only the requested edits).
- Placeholder, "Merge #627.", N-9 text, old verdict outside quotes: held (none present).
- Free ID, append position, checker: held.
- Rows 1-35 identity, row cells, expiries, severities, D7: held.
- PARTIAL count: held at 3.
- M-3 locations contain the quoted statement: held (all three).
- Authority leakage (more than rows 1-36, #628 accepted, AC-1 closed, AC-2 implemented, gate result, expiry extended): held.
- M-4 claim against the plan and provenance text: broke (M-5).
- Candidate-row condition wording: weak (N-11).
- Byte form of the file: weak (N-12).
