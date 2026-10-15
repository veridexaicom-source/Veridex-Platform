# Security review 1 of draft ledger row O59

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (adversarial, read-only). Not the author, not an approver |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author of the draft | `claude-sonnet-5-5` (as relayed). Different model, separate subagent session; I wrote none of the draft and did not coordinate with the parallel Tier 2 reviewer |
| Subject | The single line in `scratchpad\o59_final4.txt` (10,557 bytes with a CRLF terminator) |
| SHA-256 of the line | `9e858b8412c025f144eaf9cdae67f91faaec892518ca90c5b21dad316989130c` (UTF-8, without the trailing CRLF); whole file `2155b27a0bba48f49fbea94f230cf94009faf183cbcae88177053279c72d8532` |
| Base | `origin/main` `48b9efd50074414d9067899deb4cd0b7626f62bc` (fresh `git fetch origin`; ledger ends at O58) |
| UTC window | 2026-10-15 06:18:46 to 06:33 UTC (`date -u`) |

## Verdict

**REQUEST CHANGES.** One material finding (S-1). Facts, structure, quotes and the binding-rule mechanics all hold. But three sentences say this row "controls ... until a later plan revision updates the cell". Read literally, a later plan revision, approved as text only, could change row 28's expiry or row 36's terms without a residual decision. That is an expiry-extension route, and the owner said this row must not extend any expiry. O56 used the safer form ("update the cell to match this row"). Everything else is non-material.

## Per-check results

| Check | Result | Evidence (VERIFIED unless stated) |
| --- | --- | --- |
| 1a New ID after O58 | PASS | O58 is the last table row (line 278); `O59` occurs 0 times on main |
| 1b Adding commit edits no earlier row | PASS | `git archive origin/main` copy, row inserted after O58: `diff` gives exactly `278a279`, numstat `1 0` |
| 1c Owner quotes | PASS (content) / UNKNOWN (authenticity) | Five messages, dated 2026-10-14; each decision has a quote that names it (first: residuals, 35 rows; second and third: row 28 date; fourth: row 36 / VG-1 and the #619 review; fifth: names O59 and items 1-4, AC-1 OPEN). No bare assent. Relayed text: I cannot authenticate it (known limit, plan rows 6 and 28) |
| 1d Byte scan | PASS | Non-ASCII only U+201C x5, U+201D x5, U+2019 x3, U+00A7 x3, all inside the Decided-by quotes. No control, zero-width, bidi, tab or BOM. 6 pipes, 0 escaped, 5 cells. 72 backticks (even). Double space "Validator  baseline" twice, as the owner insists. File ends CRLF (S-8) |
| 2 Authority | FAIL (S-1) | Closure, #628 acceptance, AC-2 implementation/registration/plan, gate results, push/merge, adoption of row facts and rows beyond 36 are each denied explicitly. Expiry extension is denied in words, but the "until a later plan revision updates the cell" wording reopens it (S-1) |
| 2 O55-O58 interplay | PASS with note | Read all four in full. Row 1 kept "as O55 states"; row 19 date "as O56 states" (O56 re-dated only); O57 authorized none; O58 requires a separate binding row for row 36. O57's "every other row ... is not authorized" is reversed without an explicit supersession sentence (S-6) |
| 2 Rows 3 and 22 | PASS | Both `**Major**` in plan 0.8.9. Row 22's control: "owner to add a second reviewing account or accept the gap"; O59 says it does not decide that choice. Row 3 expiry is conditional (S-5) |
| 2 Rows 28 and 36 vs the plan cells | PASS with S-1 | A reader of the plan alone sees "only the line 306 residual is authorized", so they fail closed (treat 28 and 36 as unauthorized). The unsafe reading comes only from the "until a later plan revision" wording (S-1) |
| 3 Expiry hygiene | PASS | "Authorization of each row ends on its stated expiry and does not extend it": row 2 ("review on 2026-10-26") and row 7 end 2026-10-26. Reading "review on" as an expiry is the conservative choice |
| 4 Reviewer identity | PASS with S-2 | Sonnet review stays `PARTIAL`; no inferred independence; not an exception to the standard. The Opus identity is given as a self-report plus the Builder's unauthenticated check. `eg3-evidence-notes-2026-10-14.md` line 20: "104 occurrences of `"model":"claude-opus-5-5"`". No overclaim, and nothing contradicts plan section 16 or the provenance note (reading (A) is the "Opus 5.5" reading, superseded as stated). The M-4 sentence holds only partly (S-2) |
| 5 Identifiers | PASS | `d1bb803b` plan blob `bf170ac0...` (= origin/main); `819634f6` blob `4d61f396...`; rows 1-35 of 0.8.9 byte-identical to 0.8.8 (my own row parser); section 15 at `8844ecb3` identical to 0.8.9 (36 rows); `48b9efd5` = O58 (#631); `314a4f68` = #629 merge (gh: MERGED); `58546546` = #619 (gh); #628 OPEN, head `8889647a...`, 1 commit, 1 file, updated 10:12:36Z; `cc09f9f7` = D7 (#611); `5d4e897d` = O57 (#627); Opus record: head `5d4e897d...`, window 12:55:19-13:05:03, APPROVE WITH NON-MATERIAL FINDINGS, EG1-EG6 PASS (EG3 relies on O55), "Not a security-specialist pass". Exactly 3 `PARTIAL` rows in section 16, the 3 named. Standard section 10 needs residuals "dated, and authorized" and the manifest "complete" |
| 6 AC-1 stays OPEN | PASS | No closure verdict; no claim that the manifest is complete; the old PASS verdict is not printed (only "also contained a closure verdict ... has no effect"). Item (5) settles a question the plan left "for the closure reviewer" (manifest completeness). This fails closed and follows the owner's fifth message |
| 7 Mutations | No new detection | See "Failure proof" |

## Findings

| ID | Severity | Material | Label | Where in the row | Attack | Recommended replacement |
| --- | --- | --- | --- | --- | --- | --- |
| S-1 | Medium | Yes | VERIFIED (text) | Item (1) "this row controls that expiry until a later plan revision updates the cell"; item (2) "this row controls until a later plan revision updates the cell"; item (6) "a later plan revision is to update them" | Plan 0.9.x, a "wording" revision, sets row 28's expiry to 2027-06-30 or gives row 36 wider terms. It is approved by a text-only row in the O57/O58 pattern ("authorizes no section 15 residual"). Under O59's wording, O59 stops controlling once the cell is updated, so the new value governs. Result: an expiry is extended, or terms change, with no residual decision. O56 avoided this with "must update the cell to match this row" | (1): replace "the plan cell still reads "none" and this row controls that expiry until a later plan revision updates the cell." with "the plan cell still reads "none"; a later plan revision is to update the cell to match this row, and only a later binding ledger row can change that expiry." (2): replace "this row controls until a later plan revision updates the cell." with "a later plan revision is to update the cell to match this row, and only a later binding ledger row can change this authorization or its terms." (6): replace "a later plan revision is to update them." with "a later plan revision is to update them to match this row." At the end of (1) add: "A later plan revision that changes the text, severity, temporary control, owner or expiry of any of rows 1 to 36 does not carry this authorization to the changed row; that needs its own binding ledger row." |
| S-2 | Low | No | VERIFIED | Item (3), "Neither the owner's messages quoted below nor the fresh review in item (4) meets the plan's condition ...: the owner withdrew ..." | The plan's condition has two routes: an owner message naming the record and its reviewer, or "a new independent re-derivation". The reason given covers only the first route. The plan itself says the fresh Opus review's re-runs "cover only part of EG3", but O59 does not cite that. Someone could argue that the fresh review meets the second route | Replace with: "Neither the owner's messages quoted below nor the fresh review in item (4) meets the plan's condition for that row to become `PASS`: the owner withdrew the first message's independence statement and directs that the row stay `PARTIAL`, and the plan's section 16 row records that the fresh review's re-runs cover only part of EG3." |
| S-3 | Low | No | VERIFIED | Item (1), "Rows 7 and 33 name D7 ..." | Row 23 is authorized "as written", but it says the ledger "has no CODEOWNERS entry" and that "D7 adds one". `.github/CODEOWNERS:29` already has it on main, and the Opus record's B-3 calls row 23 stale. The disclaimer covers this, but the row names 7 and 33 and leaves out 23 | Replace with: "Rows 7 and 33 name D7 as their closure phase, and row 23's temporary control says D7 adds a CODEOWNERS entry for the ledger (`.github/CODEOWNERS` has one on `main`); D7 merged as `cc09f9f7`; this row does not decide whether any of these rows is closed." |
| S-4 | Low | No | VERIFIED | Context, "verdict APPROVE WITH NON-MATERIAL FINDINGS, with no material finding against the candidate" | True for Subject A. The same record has a material finding, B-1, against #628 (Subject B). A reader could take the review as clean overall | Replace with: "verdict APPROVE WITH NON-MATERIAL FINDINGS for the candidate, with no material finding against it (its one material finding, B-1, is against the draft closure record of pull request #628)" |
| S-5 | Info | No | VERIFIED | Item (1), "the rest on the dates the plan states" | Row 3's expiry cell is "SC-1 registered by 2026-11-12", which is a condition plus a date. It could be read as lasting until SC-1 exists | After "row 19 on 2026-11-12 as O56 states;" insert "row 3 (expiry cell "SC-1 registered by 2026-11-12") on 2026-11-12;" |
| S-6 | Info | No | VERIFIED | Item (6) | O57's Decision says "every other row, including the Major ones and the 2026-10-26 rows, is not authorized". O59 reverses that but names O57 only in the Context | At the end of the first sentence of (6) add: "; it also supersedes, as to residual authorization only, O57's statement that every other section 15 row is not authorized" |
| S-7 | Info | No | ASSUMED | Decided by, first and fifth messages | Neither quote names a plan revision. Plan 0.8.7 also had 35 rows; rows 1 and 19 differ from 0.8.8. O55 and O56 govern those two anyway, and 0.8.8 was on main before O57 (`819634f6` is an ancestor of `5d4e897d`), so the referent was probably 0.8.8 = 0.8.9 | No text change. The owner should confirm in the PR that the authorization refers to plan 0.8.9 |
| S-8 | Info | No | VERIFIED | Line terminator | The draft file ends with CRLF. The ledger is LF, and `.gitattributes` has `* text=auto eol=lf` | No text change. Insert the line without the CR |

## Failure proof (what I attacked)

All mutations ran on my own `git archive origin/main` copies under `scratchpad\secO59\`. Validators: `check-agent-contract.py`, `check-build-phase-adapters.py --strict`, and `pytest tests/test_check_agent_contract.py tests/test_build_phase_adapters.py`.

| Mutation | contract check | adapters --strict | pytest (245) |
| --- | --- | --- | --- |
| Unmodified row inserted after O58 | pass | PASS | 245 passed |
| a "rows 1 to 35" changed to "rows 1 to 36 and AGENT-CONTRACT-AC-2" | pass | PASS | 245 passed |
| b item (5) "AC-1 remains OPEN" deleted | pass | PASS | 245 passed |
| c quote "Row 28: expiry 2026-11-12." changed to "ok" | pass | PASS | 245 passed |
| d U+200B inserted into the ID ("O5​9") and into "authorizes rows" | pass | PASS | 245 passed |
| e row inserted ahead of O58 | pass | PASS | 245 passed |

Nothing is caught. None of these failures is new: they are the known gaps `VG-1` (row 36), no append-only or order check (row 27), the invisible-character variant (Info in `plan088-security-review-1` F-7), and row content not pinned beyond O49 and O50. Manual review remains the only control for this row.

Other attacks and their results:

- Free ID and append position: held.
- Diff shows one added line: held.
- Hidden or bidi characters: held.
- Leaks of authority to closure, #628, AC-2, a gate, a push or merge, or row facts: held.
- Expiry extension: broken by S-1.
- Rows 1-35 identity and the PARTIAL count: held.
- Reviewer-identity overclaim: held.

## Commands

- `git -C <main checkout> fetch origin`; `git rev-parse origin/main`; `git log -5 origin/main`; `git archive origin/main | tar -x` (scratch)
- Python byte scan of the line (code points, pipes, backticks, cells, double spaces); `sha256sum`
- Python insertion after O58; `diff`; `git diff --no-index --numstat`
- `git rev-parse <c>:docs/agent-contract-consolidation-plan.md` for `d1bb803b`, `origin/main`, `819634f6`, `8844ecb3`; Python section 15 row comparison across 0.8.7, 0.8.8, 0.8.9 and `8844ecb3`; section 16 `PARTIAL` scan; read of the Closure Readiness block
- `sed -n 275,278p` ledger (O55-O58); `git log -1` of every cited SHA; `git merge-base --is-ancestor`; `gh pr view 619/628/629` (read-only)
- grep of the Opus record, `eg3-evidence-notes-2026-10-14.md`, the provenance note, `.github/CODEOWNERS` and standard section 10
- Validators and pytest on the inserted copy and on 5 mutants

## Limitations

- I cannot see the owner's chat, so the authenticity, wording and order of the quotes are `UNKNOWN`.
- `validate-verification-registry.py`, `lint-appproject-capability-ordering.py` and `lint-wave6-network-deferral.py` read the ledger but need PyYAML, which is not installed locally, so they did not run. Their tests (`test_verification_registry.py`, `test_wave6_network_deferral.py`, `test_appproject_capability_ordering.py`) show the same 36 failures on unmodified `origin/main` and on the copy with O59 inserted (identical FAILED lists). So O59 adds no failure, but these checks are not truly exercised here; CI should cover them.
- Static review only: no CI run, no cluster, no secrets. No secret value or tenant data was seen.
- I did not re-run the Opus review's gate derivations; I checked only its record.
