# Security review 4: AGENT-CONTRACT-PLAN 0.9.1 (PR #638)

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial, fresh targeted review of the fourth head |
| Model | `claude-opus-5-5` (self-report; not authenticated) |
| Head reviewed | `495248c01a3c55534a5b2b35ae39dc7f6a48ac8e` (branch `docs/ac1-plan-0-9-1` fetched by name; equals `gh pr view 638` headRefOid; PR OPEN, not draft, base `main`) |
| Base | `origin/main` `55f69d22e0424cdbcb3a98ca9a5daf0063f966f3` (= merge-base) |
| Target identity | Repository only, own new scratch clone `scratchpad/sr4clone`. No cluster, credential, secret, tenant data or break-glass use. |
| UTC window | 2026-10-15T12:17:23Z to 12:21:35Z (`date -u`), plus report writing |
| Independence | Author is the Builder `claude-sonnet-5-5` (as relayed). Different model, fresh session, own clone, no contact with the parallel Tier 2 reviewer. Not the owner. The round-4 scope exception is relayed and `UNKNOWN` to me. |

## Verdict

**REQUEST CHANGES.** All round-3 findings in the plan were applied faithfully. Nothing is authorized, approved or decided. But the last commit (`495248c0`, "avoid pipe characters") put **six hidden U+0008 BACKSPACE bytes** into the EG3 Pass threshold. They sit where `\b` (word boundary) should be. Run exactly as recorded, the second `git grep` finds **0 hits**, not 172. It also misses the two lines that round 3 was about. This is a material regression (S4-M1). The work stops.

## Per-check results

1. **Round-3 findings applied** (word diff `093b0c32..495248c0`; changed lines 364, 1022, 1108, 1158, 1168 and 1169).
   - Security M-1: applied in substance. The commands are now fixed, the sweep keywords include "Sec" and `§`, the script must be recorded, and the eg3n2 searches are said to be within (i) and (ii). The pipe-free form contains the BACKSPACE bytes (S4-M1).
   - Security L-1 and Tier 2 T3-2: both applied, joined with "and in". The no-other-line rule now covers every item of the row.
   - Security L-2 and Tier 2 T3-5: applied with the T3-5 text at line 1168.
   - Security I-1, T3-3 and T3-6: applied. "Closure head" is defined, and the stray ")" is gone. Parenthesis depth is 0 on every changed line.
   - T3-1: applied word for word in row 37 and in the threshold's parenthetical.
   - T3-4: applied in all three places. "records the re-run" now has 0 hits, and "records the run of the searches named" has 3.
   - T3-7: applied and extended to rounds 1 to 3.
   - T3-9: recorded in the plan091 row as "a further round needs the owner's review-cap exception".
   - T3-8 (PR body): **not applied** (S4-L2).
2. **EG3 gameability.**
   - The commands, typed with `\b` or with no boundary: `git grep -nIi 'CLAUDE\.md'` gives 229 hits. The `§`/sec form gives 172 hits and finds both `minio-network-policy-test-plan.md:57` and `veridex-derived-network-policy-enforcement.md:98`. The pathspec works. `docs/security/incident-*` and `**/archive/**` both match real files.
   - **As recorded in the file bytes: 0 hits** (rc 1), so both lines are missed (S4-M1). A reviewer who "runs the exact commands" gets an empty second search and can still record `PASS`. Only sweep (ii), whose script the reviewer writes, would still catch them. GitHub's rendered view may hide the control bytes, so two reviewers could run different searches.
   - The threshold still lets EG3 pass on an unproven universal claim. It says so honestly: "shows only that these searches found no such hit, not that the list is complete".
   - Narrowing: (i) is now fixed text. (ii) is a script the reviewer writes, but its terms are concrete. Small gap: (i) misses plural forms such as "Sections 4 and 12". Sweep (ii) catches them only if its match is a case-insensitive substring match, which the threshold does not say (S4-I1). No live hit in this gap was found (the 8 plural lines are current `AGENTS.md` text, the plan, the manifest or local section numbers).
3. **Row 37 against the threshold.** Coherent, and not circular: the threshold can only narrow coverage to what row 37 names.
   - Row 37 now points to more than two lists. It names `eg3-evidence-notes-2` section 1 (its S-2 row and the two "Found by" rows), the spot-check row of `eg3-notes-security-review-1`, and six `eg3n2-*` records. The threshold says "through the two lists it cites". That is ambiguous, but it fails safe (fewer lines covered). I found no Section 4 line that only the `eg3n2-*` records cover (S4-L1).
   - I read the three `ASSUMED` lines: `temporal-internode-mtls.md:4-5` ("under CLAUDE.md / section 12"), `veridex-derived-…:7` ("CLAUDE.md §12: networking") and `veridex-messaging-…:9` ("CLAUDE.md section 12"). Each is the only §12 line in its file and none names the owner, so all three are `VERIFIED` (S4-I2).
   - The three named break-glass lines exist and say "emergency mutation (§4)" or "(section 4)" (round 3 checked them; still hit at HEAD).
   - The O18/O19 route is unchanged and sound.
4. **Authority.**
   - Status is `DRAFT` (both cells). The EG3 Result is `PENDING`. Each quote of the relayed message is `UNKNOWN` and "not an approval".
   - Line 1168 requires the owner's own words naming each row, plus ledger rows that supersede O59 (3)+(5) for #619 and (5)+(6) for the notes row. I checked this word for word against ledger line 279. Item (3) is "the owner directs that the row stay `PARTIAL`". Item (5) lists the three `PARTIAL` rows. Item (6) is "changes … no `PARTIAL` row". All correct. The ledger is unchanged.
   - The plan091 row says a further round needs a cap exception. It does not treat the relayed message as approval.
5. **Unchanged surfaces.** Section 8.1, from the plan's own `sed` command, gives `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at `origin/main`, `093b0c32` and HEAD. Section 8 (`awk`), the EG1/2/4/5/6 rows and the OD/LF rows hash equal at all three refs. Section 15 has 39 table lines, and only row 37 differs from `main`.
6. **Section 16 and records.**
   - The plan091 row lists all three rounds, the finding IDs and Result `FAIL`. It says "stale for any later head" and makes the cap note.
   - All ten copies are byte-identical (CR-stripped) to the scratchpad originals. The eight older copies have not changed since `093b0c32`.
   - Byte scan: no BOM, no CR and a final LF on all 11 files. The ten records have no control characters. **The plan has 6 U+0008 bytes at line 1022** (0 at `main` and at `093b0c32`). No secrets, emails, 10.2.x addresses or local paths.
7. **Validators.**
   - All four allowed validators exit 0 at HEAD. They do not detect the BACKSPACE bytes.
   - Mutation (Status `APPROVED` ×2, EG3 `PASS`, row 37 "Low (Authorized by O59)"): all four still exit 0, which reproduces `VG-1`.
   - Positive control: renaming `## 1. Objective` makes `lint-plan-template.py` exit 1.
   - Restored; `git status` is clean; the re-run gives 0.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| S4-M1 | Medium (**material**; regression from `495248c0`) | `VERIFIED` (Python scan shows 6 × `0x8` at line 1022; `grep -c $'\x08'` gives 1 line; `deb29ce2` had a literal `\b`; the bytes run exactly give rc 1 and 0 hits; with `\b` restored, 172 hits and both lines found) | Line 1022, EG3 Pass threshold, item (i), second command | The reviewer copies the command from the file bytes, gets an empty result, and on a narrow sweep (ii) records EG3 `PASS`, which leads to `Verified` (static). The bytes are invisible in rendered views, so the "exact commands" differ by viewer. | Replace the second command (with all six U+0008 bytes) with this text, using a real backslash: `` `git grep -nIiE -e '§ ?4\b' -e '§ ?12\b' -e '\bsec(tion)?\.? ?4\b' -e '\bsec(tion)?\.? ?12\b'` ``. Then confirm with `grep -c $'\x08' docs/agent-contract-consolidation-plan.md`, which must be 0. Write the line with a raw string or an editor, not a non-raw Python string. |
| S4-L1 | Low | `VERIFIED` (line 1022 against line 1108) | EG3 Pass threshold parenthetical | Row 37 now points to more than two lists, so "the two lists" is ambiguous. It fails safe. | Replace "directly or through the two lists it cites" with "directly or through the lists it cites (section 1 of `eg3-evidence-notes-2-2026-10-15.md`, the section 12 spot-check row of `eg3-notes-security-review-1-2026-10-15.md`, and the six `eg3n2-*` records)" |
| S4-L2 | Low (PR body, not repository text) | `VERIFIED` (`gh pr view 638 --json body`) | PR #638 body, Outcome (a) and (c) | T3-8 was not applied. Item (c) tells the owner that the #619 row needs only O59 item (3) superseded. The plan (line 1168) says (3) and (5). | Apply T3-8 as written: in (a), replace "records a re-run of the live-citation search" with "records a run, at the closure head, of the searches named in the Pass threshold". In (c), replace "the #619 row needs a ledger row that expressly supersedes O59 item (3)," with "the #619 row needs a ledger row that expressly supersedes O59 item (3) and item (5) as to it," |
| S4-I1 | Info | `VERIFIED` (`git grep` for plural forms: 8 lines that (i) misses, none a live v1.5 reliance) | Line 1022, sweep (ii) | Plural "Sections 4 and 12" escapes (i). Sweep (ii) catches it only if its match is a case-insensitive substring match. | After "with its script recorded in full", insert ", matching case-insensitively and on substrings (so \"Sections\" matches \"section\")" |
| S4-I2 | Info | `VERIFIED` (my line read, check 3) | Line 1108, row 37 | None; the `ASSUMED` mappings are correct. | Optional: replace "`ASSUMED` until a line read confirms them" with "`VERIFIED` by line read in `plan091-security-review-4-2026-10-15.md`" once that record is in the repository. |

## Commands

- `git clone --no-checkout` of the local repository, `origin` pointed at its remote, `git fetch origin docs/ac1-plan-0-9-1 main`, `git checkout 495248c0…`, `git rev-parse`, `git merge-base`, `git log`, and `git diff --stat` / `-U0` on `origin/main...HEAD` and `093b0c32..495248c0`.
- A Python `difflib` word diff of the changed lines. A full read of lines 364, 1022, 1108, 1158, 1168 and 1169.
- Both threshold `git grep` commands with the pathspec, typed in the shell; then run byte-exactly from the file (via Python `subprocess` and bash `$'…'`); then with `\b` restored. Named-line membership checked with `grep -F`.
- A plural-form `git grep` against both hit sets.
- `sed` of `eg3-evidence-notes-2` lines 20 to 26 and `eg3-notes-security-review-1` lines 55 to 64. File:line extraction from the six `eg3n2-*` records.
- `sed -n 1,12p` of the three enforcement and mTLS files.
- `grep '^| O59 '` of `docs/evidence/gate-ledger.md`, items (3), (5) and (6) read in full. `git diff --quiet` of the ledger.
- Hashes of 8.1 (the plan's `sed`), section 8, the EG rows and the OD/LF rows at three refs. A section 15 table diff.
- `cmp` (CR-stripped) of the ten copies against the scratchpad originals.
- A Python `-I` byte, Unicode-category and secret-pattern scan of the 11 changed files.
- The four allowed validators at HEAD, mutated, with a positive control, and restored.
- `gh pr view 638` (head, state, body).

## Limitations

- The owner's messages, including the round-4 scope exception, are relayed; `UNKNOWN` to me.
- I did not line-read all 172 and 229 hits or re-derive the live-citation list. S4-M1 rests on the bytes and the hit counts, not on a new list.
- I did not check CI status.
- Model identities, including mine, are self-reports.

## Failure proof

- Line 1022 contains `\x08` six times. Run exactly as written, the `§`/sec `git grep` gives rc 1 and 0 hits. With `\b` restored it gives 172 hits, and `minio-network-policy-test-plan.md:57` and `veridex-derived-…:98` are present.
- `deb29ce2` held the literal `\b`; `495248c0` turned it into BACKSPACE bytes.
- The mutation passes all four validators. The positive control exits 1. The scratch tree was restored, `git status` is clean, and the re-run gives 0.
