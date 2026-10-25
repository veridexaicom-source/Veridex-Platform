# Security review 5: AGENT-CONTRACT-PLAN 0.9.1 (PR #638)

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial, fresh targeted review of the fifth head |
| Model | `claude-opus-5-5` (self-report; not authenticated) |
| Head reviewed | `6e66fca0443112a11411783e689694d68d7a6acf` (branch `docs/ac1-plan-0-9-1` fetched by name from GitHub; equals `gh pr view 638` headRefOid; PR OPEN, not draft, base `main`) |
| Base | `origin/main` `55f69d22e0424cdbcb3a98ca9a5daf0063f966f3` (= merge-base) |
| Target identity | Repository only, own new scratch clone `scratchpad/r5clone`. No cluster, credential, secret, tenant data or break-glass use. |
| UTC window | 2026-10-15T12:26:54Z to 12:29:17Z (`date -u`), plus report writing |
| Independence | Author is the Builder `claude-sonnet-5-5` (as relayed). Different model, fresh session, own clone, no contact with the parallel Tier 2 reviewer. Not the owner. The scope exception for this round is relayed and `UNKNOWN` to me. |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** The round-4 material finding is fixed: the EG3 file bytes now hold a real `\b`, and the command run exactly as recorded finds 172 hits, including all three required lines. Every round-4 finding was applied. No control bytes or hidden characters are in any changed file. Nothing is authorized, approved or decided. There are three non-material findings (one Low, two Info).

## Per-check results

1. **Byte-level attack (the round-4 failure).** I pulled both commands and the pathspec from line 1022 with `open(...,'rb')` and ran them through `subprocess` without a shell.
   - `git grep -nIi 'CLAUDE\.md'` + pathspec: rc 0, 229 hits.
   - `git grep -nIiE -e '§ ?4\b' -e '§ ?12\b' -e '\bsec(tion)?\.? ?4\b' -e '\bsec(tion)?\.? ?12\b'` + pathspec: rc 0, 172 hits. It finds `minio-network-policy-test-plan.md:57`, `veridex-derived-network-policy-enforcement.md:98` and `veridex-messaging-network-policy-enforcement.md:113`.
   - Typed in bash: the same counts (229 and 172).
   - The only hit under an excluded-looking path is the plan's own line 1022, which contains the search strings. The exclusions work.
   - Git 2.50.1.windows.1. `\b` in `-E` works there and in GNU regex. It is `ASSUMED` to work in other builds.
2. **Byte scan** of the plan and all twelve records (13 files, every file in `origin/main...HEAD`). Strict UTF-8 decode works on all of them.
   - Found none of these: 0x00-0x08, 0x0B-0x1F, 0x7F, CR, BOM, U+FFFD, or any Cf/Co/Cs/Zl/Zp character (this covers bidi and zero-width). No non-space Zs either.
   - Non-ASCII is limited to U+00A7, U+2014, U+2026 and U+00D7. Every file ends in LF.
3. **EG3 row pipes.** There are 11 pipes, the same as the header and the EG1 row. None is escaped. Backticks and parentheses balance on lines 364, 1022, 1108 and 1158.
4. **Round-4 findings, applied** (`git diff 495248c0...6e66fca0`; only lines 364, 1022, 1108 and 1158 changed, plus the two new records):
   - S4-M1 / M4-1: fixed; see check 1.
   - S4-L1 / N4-1: applied. The text now names section 1 of notes-2, the spot-check row, and "the lines the six `eg3n2-*` records list by file and line as live and weaker". This is narrower than S4-L1, to match N4-2. It fails safe.
   - S4-L2 / N4-4: applied to the PR body. (a) and (c) now use the T3-8 text, and Verification says "eight `plan091-*`", which is correct for this head.
   - S4-I1: applied word for word.
   - S4-I2 / N4-2: applied. Row 37 cites the two round-4 records, which are now in the repository and byte-identical (CR-stripped) to the scratchpad originals.
   - N4-3: applied word for word. "A later commit that only adds review records does not change it" removes the circularity. Records under `docs/evidence/` are outside the pathspec in any case.
   - History (e) and section 16 now name round 4 at `495248c0`.
5. **Row 37 against the threshold.** The two now name the same three sources. A line that only the eg3n2 records cite, without the word "weaker", falls outside the threshold. That fails safe. The case I checked, unit-3 closure plan `:205`, is covered by notes-2 section 1. See S5-I2.
6. **Gameability.** The commands are fixed and run correctly. Sweep (ii) now says it matches case-insensitively and on substrings. The threshold still states honestly that `PASS` "shows only that these searches found no such hit, not that the list is complete".
7. **Authority.**
   - Status is `DRAFT` (both cells). Line 13 says "a DRAFT: not approved, not reviewed at this head". The EG3 Result is `PENDING`. Row 37 says "proposed, **not authorized**".
   - O59 items (3), (5) and (6) were read word for word in ledger line 279. The plan's attributions are unchanged and correct.
   - The ledger and `AGENTS.md` are unchanged.
   - The relayed cap message in the PR body is labelled `UNKNOWN` and "not an approval of the plan".
   - One unlabelled "owner-authorized" in section 16 (S5-L1).
8. **Unchanged surfaces.**
   - The section 8.1 SHA-256, from the plan's own `sed` command, is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at `origin/main`, `495248c0` and HEAD.
   - These hash equal at all three refs: section 8 (`awk`), and the EG1/2/4/5/6, OD and LF rows (35 lines).
   - Section 15 has 39 table lines on both sides, and only row 37 differs. Rows 1 to 36 are unchanged.
   - Closure Readiness is unchanged since round 4.
9. **Validators.**
   - All four allowed validators exit 0 at HEAD.
   - Mutation (both Status cells `APPROVED`, EG3 Result `PASS`, row 37 "Low (Authorized by O59)"): all four still exit 0. This reproduces the disclosed gap `VG-1`.
   - Positive control: renaming `## 1. Objective` makes `lint-plan-template.py` exit 1.
   - Restored from a backup copy: `git status --porcelain` is empty, and the re-run exits 0.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| S5-L1 | Low (non-material) | `VERIFIED` (line 1158 text) | Section 16 plan091 row, Notes cell: "round 4 at `495248c0` (one owner-authorized exception round)" | It states as fact a relayed owner authorization that a repository reader cannot check. The plan labels other relayed messages `UNKNOWN`. It does not touch plan approval, so it is not material. | Replace "(one owner-authorized exception round)" with "(one round beyond the review cap, under an owner exception relayed to the Builder, `UNKNOWN` to a repository reader and not an approval of this text)" |
| S5-I1 | Info | `VERIFIED` (record IDs) | Same cell, "(M4-1: six backspace bytes ...)" | The security record calls it S4-M1, so a reader cross-checking IDs finds a mismatch. | Replace "(M4-1: six backspace bytes" with "(M4-1 in the Tier 2 record, S4-M1 in the security record: six backspace bytes" |
| S5-I2 | Info | `VERIFIED` (`grep` of the six `eg3n2-*` records: `eg3n2-tier2-review-2` has no "weaker"; `eg3n2-tier2-review-1` T-2 calls lines "Live v1.5 section 4/12 reliances") | Line 1022 parenthetical and line 1108 eg3n2 clause, "as live and weaker" | The records do not use one label, so "live and weaker" can be read narrowly. It fails safe: fewer lines are covered, never more. | Optional, in both places: replace "list by file and line as live and weaker" with "list by file and line as live reliances on a weakened meaning" |

## Commands

- `git clone --branch docs/ac1-plan-0-9-1` from GitHub; `git fetch origin main`. Then `git rev-parse`, `git merge-base` and `git log`. `git diff --stat` and `--word-diff=plain -U0` on `495248c0...6e66fca0` and `origin/main...HEAD`.
- Python `-I` (`r5scan.py`) to pull the two commands and the pathspec byte for byte from line 1022 and run them with `subprocess` (no shell). Named-line checks and an excluded-path check.
- Both commands typed in bash, with output to `scratchpad/r5_g1.txt` and `r5_g2.txt`.
- Python `-I` (`r5bytes.py`) for the control-byte, CR, BOM, final-LF and Unicode-category scan of 13 files. `cmp` (CR-stripped) of the two new records.
- Pipe, backtick and parenthesis counts on lines 364, 1022, 1108 and 1158.
- Hashes at three refs: 8.1 with the plan's `sed` command, section 8 with `awk`, and the EG/OD/LF rows. A section 15 table diff.
- `sed -n 279p` of the ledger, with items (3), (5) and (6) extracted. `git diff --quiet` of the ledger and `AGENTS.md`.
- Reads of the Closure Readiness block (lines 1164 to 1172) and of `grep` output from the eg3n2 records and notes-2.
- `gh pr view 638 --json headRefOid,state,isDraft,baseRefName,body`.
- The four allowed validators: at HEAD, mutated, with a positive control, and restored.

## Limitations

- The owner's messages, including this round's scope exception, are relayed; `UNKNOWN` to me.
- I did not line-read all 229 and 172 hits, and I did not run sweep (ii). The completeness of the row 37 list is not re-derived.
- `\b` support in non-Windows git builds is `ASSUMED`.
- I did not check CI status. Model identities, including mine, are self-reports.

## Failure proof

- The positive control shows the linter is live: renaming a heading gives exit 1.
- The mutation shows that validators cannot guard Status, Result or authorization text (`VG-1`). Only the byte scan and the byte-exact command run support the verdict, not green checks.
- The scratch tree was restored and `git status --porcelain` is empty.
