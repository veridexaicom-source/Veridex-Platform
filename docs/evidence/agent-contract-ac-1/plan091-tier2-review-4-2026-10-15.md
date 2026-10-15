# Tier 2 review 4: PR #638, plan AGENT-CONTRACT-PLAN 0.9.1 (DRAFT), fourth head (targeted round)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author); adversarial; fresh, targeted review of the round-3 fixes and any regression |
| Model | `claude-opus-5-5` (self-report, not authenticated) |
| Author | Builder `claude-sonnet-5-5` (as relayed; the head commit's trailer says Claude Sonnet 5.5). Different model, separate session |
| Head reviewed | `495248c01a3c55534a5b2b35ae39dc7f6a48ac8e` (branch `docs/ac1-plan-0-9-1` fetched by name; equals `gh pr view 638` headRefOid; PR OPEN, not draft, base `main`) |
| Base | `origin/main` = `55f69d22e0424cdbcb3a98ca9a5daf0063f966f3` = merge-base, as expected |
| Target | `docs/agent-contract-consolidation-plan.md` plus ten records (`plan090-*` x4, `plan091-*` x6) |
| UTC window | 2026-10-15T12:17:23Z to 12:21:52Z (`date -u`), plus report writing |
| Independence | Own new scratch clone `scratchpad/r4clone`. No contact with other reviewers. Not the owner. Read-only: no push, merge, PR, cluster, credential or secret use |
| Scope | One targeted round, per an owner cap exception that is relayed and `UNKNOWN` to me |

## Verdict

**REQUEST CHANGES.** One material finding (M4-1). The last commit (`495248c0`, "avoid pipe characters") wrote six backspace control bytes (0x08) into the EG3 Pass threshold where `\b` was meant. The second "exact command" therefore searches for a literal backspace. Run as recorded, it returns **0 hits** (exit 1). With `\b` it returns 172 hits and finds the known bare-§4 lines. So the threshold names a search that finds nothing, and a `PASS` could be recorded on it. The other round-3 fixes were applied faithfully. There are four non-material findings. Nothing is authorized, approved or decided. Per the scope, the work stops.

## Per-check results

1. **Round-3 fixes, word for word** (`VERIFIED`, word diff `093b0c32..495248c0`; only lines 364, 1022, 1108, 1158, 1168, 1169 changed).
   - T3-1: row 37 text applied verbatim. Threshold parenthetical applied verbatim ("by file and line, directly or through the two lists it cites"). The three lines exist on `main` and are live §12 citations: `temporal-internode-mtls.md:4-5` ("under CLAUDE.md / section 12"), `veridex-derived-network-policy-enforcement.md:7` ("CLAUDE.md §12: networking"), `veridex-messaging-network-policy-enforcement.md:9` ("CLAUDE.md section 12"). `VERIFIED` by `git show origin/main:` line reads.
   - T3-2 and security L-1: combined. The two named rows exist in notes-2 section 1 with those exact names. The six `eg3n2-*` records are added, with "(the no-other-line rule above applies to every item of this row)". See N4-2.
   - T3-3: "closure head (the head that carries the EG3 `PASS` Result, at or after the owner-approved revision)". See N4-3.
   - T3-4: "run of the searches named" in all three places. No "re-run" left in those cells.
   - T3-5 (and security L-2): Closure Readiness now says "decides the separate proposal (for the EG3 notes row), each in the owner's own words naming the row". Applied.
   - T3-6: stray ")" removed. Parenthesis depth on lines 1022 and 1108 ends at 0 and never goes negative.
   - T3-7: history (e) now "round-1 to round-3 ... at `897836c3`, `285ec313` and `093b0c32`". Applied.
   - T3-8: **not applied** to the PR body (N4-4).
   - T3-9: plan091 row says "a further round needs the owner's review-cap exception (T3-9)". Applied.
   - Security M-1: applied in substance. The single regex was split into four `-e` patterns to avoid `|` in the cell. But the `\b` became byte 0x08 (M4-1).
   - Security I-1: covered by T3-3 and T3-6.
2. **EG3 Pass threshold as a whole.**
   - Pipes: line 1022 has 11 `|`, the header has 11, no `\|`. No pipe in any cell. Lint passes.
   - Command (i) `git grep -nIi 'CLAUDE\.md'` with the pathspec runs: 229 hits, exit 0, no hit under the excluded paths (`**/archive/**` does exclude `docs/Engineering Documents/archive`).
   - Command (i) second form, as recorded (bytes extracted from the file and run): exit 1, 0 hits. With `\b` typed as two characters: exit 0, 172 hits, including `minio-network-policy-test-plan.md:57`, `veridex-derived-...:98`, `veridex-messaging-...:113` and `temporal-internode-mtls.md:5`. M4-1.
   - The closing claim "(the searches recorded in the `eg3n2-*` records, including the bare §4 ... sweep ..., are within (i) and (ii))" is false while M4-1 stands; it holds once `\b` is fixed.
   - Sweep (ii) is specified enough: same files, named keywords incl. `§`, 200-character window, script recorded in full.
   - Honesty: "`PASS` ... shows only that these searches found no such hit, not that the list is complete" is kept.
   - Consistency with row 37: "listed by file and line" matches. But "the two lists it cites" no longer matches row 37, which now cites three sources (N4-1).
   - Circularity: see N4-3 (non-material).
3. **Authority.** Clean. Status `DRAFT` (line 7). EG3 Result `PENDING`. Row 37 "(proposed, **not authorized**)". The relayed message is `UNKNOWN` and "not an approval of this text". O59 item (3), (5), (6) attributions are unchanged since round 3 (lines 364, 1153, 1168), where they were checked word for word.
4. **Unchanged surfaces** (`VERIFIED`, origin/main vs HEAD). Section 8.1 by the plan's own command (line 640): `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` on both. Section 8, EG1/2/4/5/6 rows, OD/LF rows and section 15 rows other than row 37: equal hashes.
5. **Section 16 plan091 row** (line 1158). 15 `|` = 14 cells, same as the header. Heads `897836c3`, `285ec313`, `093b0c32`; Result `FAIL`; round-3 verdicts and IDs correct against the records. The six `plan091-*` copies are byte-identical (CR-stripped) to the scratchpad originals; the four `plan090-*` copies are unchanged since round 3.
6. **Stale-text sweep.** No "re-run of the live", "records the re-run", "list it cites", "naming the rows", "written out exactly" or "not weaker)" left in the plan. "two lists" remains (N4-1).
7. **Linters, CI, PR body.** The four allowed validators exit 0 (with and without the plan path). Positive control (lint is live): renaming a section heading made `lint-plan-template.py` exit 1 in round 3; this round I confirmed the tree restored clean after a scratch mutation. `gh pr checks 638` at 12:21Z: Fast validations pass, PR governance contract pass, isolated-k3s jobs skipping. No validator detects M4-1 (`VG-1`-like gap: control bytes are not checked). PR body is stale (N4-4).

## Findings

| ID | Material? | Label | Where | Exact replacement text |
| --- | --- | --- | --- | --- |
| M4-1 | **Yes** | `VERIFIED` (Python byte scan: six 0x08 bytes, all on line 1022, none at `093b0c32` or `deb29ce`; command extracted from the file and run: exit 1, 0 hits; same command with `\b`: 172 hits) | EG3 Pass threshold, line 1022, second `git grep` | Replace the code span (which contains six 0x08 bytes) with, using the two ASCII characters backslash and `b` and no control byte: `` `git grep -nIiE -e '§ ?4\b' -e '§ ?12\b' -e '\bsec(tion)?\.? ?4\b' -e '\bsec(tion)?\.? ?12\b'` ``. Then confirm with a byte scan that the file has no byte in 0x00 to 0x08, 0x0B to 0x1F or 0x7F |
| N4-1 | No | `VERIFIED` (row 37 now cites notes-2 section 1, the spot-check row of `eg3-notes-security-review-1`, and six `eg3n2-*` records; no live weaker §4 line is today listed only in the `eg3n2-*` records) | EG3 Pass threshold parenthetical, line 1022 | Replace "directly or through the two lists it cites" with "directly or through the lists it cites" |
| N4-2 | No | `VERIFIED` (`eg3n2-security-review-2` lists `provider-firewall.md:74`, `temporal-worker-service-plan.md:277` and others as "Not weaker") | Row 37, line 1108 | The `eg3n2-*` clause also names lines those records call "not weaker". Harmless, but imprecise. Optional: replace "and in `eg3n2-tier2-review-1`, `-2`, `-3` and `eg3n2-security-review-1`, `-2`, `-3`" with "and the lines that `eg3n2-tier2-review-1`, `-2`, `-3` and `eg3n2-security-review-1`, `-2`, `-3` list by file and line as live and weaker". Also optional: since the three lines are now confirmed by line read, replace "`ASSUMED` until a line read confirms them" with "confirmed by a line read in `plan091-tier2-review-4-2026-10-15.md`" only if this record is added to the repository |
| N4-3 | No | `VERIFIED` (text) | EG3 assertion, line 1022 | "The head that carries the EG3 `PASS` Result" means the run is at a head that already says `PASS`, while the Result cell says `PENDING` until the run is recorded. Workable under the tested-commit convention (line 1160), but self-referential. Optional: replace "(the head that carries the EG3 `PASS` Result, at or after the owner-approved revision)" with "(the closure candidate head that proposes the EG3 `PASS` Result, at or after the owner-approved revision; a later commit that only adds review records does not change it)" |
| N4-4 | No | `VERIFIED` (`gh pr view 638 --json body`) | PR #638 body | T3-8 not applied. Outcome (a): replace "records a re-run of the live-citation search" with "records a run, at the closure head, of the searches named in the Pass threshold". Outcome (c): replace "the #619 row needs a ledger row that expressly supersedes O59 item (3)," with "the #619 row needs a ledger row that expressly supersedes O59 item (3) and item (5) as to it,". Verification: replace "four `plan090-*` and four `plan091-*` review records" with "four `plan090-*` and six `plan091-*` review records" |

## Commands

- `git clone --no-checkout` of the local repo, `git fetch origin docs/ac1-plan-0-9-1`, `git checkout FETCH_HEAD`, `git rev-parse`, `git merge-base`, `git log`, `git diff --stat`.
- `git diff -U0` and `--word-diff=plain` of `093b0c32..495248c0` on the plan; `sed -n` of lines 7, 364, 1022, 1108, 1158, 1160 to 1175.
- Python `-I`: pipe and parenthesis counts on lines 1022, 1108, 1158; control-byte scan of every changed file; extraction of the two `git grep` code spans and the pathspec from line 1022 and `subprocess` runs of them as recorded and with `\b`.
- In bash: both `git grep` forms with the pathspec array; `grep -c` of known lines in the output.
- `git show origin/main:` line reads of the three enforcement files; `sed`/`grep` of notes-2 section 1 and `eg3-notes-security-review-1` lines 56 to 64; `grep` of file:line citations in the six `eg3n2-*` records.
- sha256 of 8.1 (plan's command), section 8, EG, OD/LF, section 15 and section 16 rows at both refs; `cmp` (CR-stripped) of the six `plan091-*` copies.
- The four allowed validators; a scratch mutation of line 1022 restored with `cp`, `git status --porcelain` empty.
- `gh pr view 638`, `gh pr checks 638`.

## Limitations

- The owner's cap exception and other messages are relayed; `UNKNOWN` to me.
- I did not run sweep (ii) or line-read the 172 and 229 hits.
- I did not re-review text unchanged since round 3.
- Model identities, including mine, are self-reports.

## Failure proof

- The recorded command, run byte for byte, exits 1 with 0 hits; the `\b` form exits 0 with 172 hits. This is the proof of M4-1.
- The four validators exit 0 on the defective head, so no validator catches control bytes in a plan cell; the finding rests on a byte scan, not on green checks.
- Scratch mutation restored; `git status --porcelain` empty; lint re-run exit 0.
