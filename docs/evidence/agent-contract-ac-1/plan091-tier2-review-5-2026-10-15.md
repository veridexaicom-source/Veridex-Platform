# Tier 2 review 5: PR #638, plan AGENT-CONTRACT-PLAN 0.9.1 (DRAFT), fifth head (targeted exception round)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author); adversarial; fresh, targeted review of the round-4 fixes and any regression |
| Model | `claude-opus-5-5` (self-report, not authenticated) |
| Author | Builder `claude-sonnet-5-5` (as relayed). Different model, separate session |
| Head reviewed | `6e66fca0443112a11411783e689694d68d7a6acf` (branch `docs/ac1-plan-0-9-1` fetched by name; equals `gh pr view 638` headRefOid; PR OPEN, not draft, base `main`) |
| Base | `origin/main` = `55f69d22e0424cdbcb3a98ca9a5daf0063f966f3` = merge-base, as expected |
| Target | `docs/agent-contract-consolidation-plan.md` plus twelve records (`plan090-*` x4, `plan091-*` x8) |
| UTC window | 2026-10-15T12:26:55Z to 12:29:28Z (`date -u`), plus report writing |
| Independence | Own new scratch clone `scratchpad/rv5-1792067219`. No contact with other reviewers. Not the owner. Read-only: no edit, push, merge, PR, cluster, credential or secret use |
| Scope | One targeted round under an owner cap exception that is relayed and `UNKNOWN` to me |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** M4-1 / S4-M1 is fixed: the plan has no control bytes, and the EG3 commands, run byte for byte as recorded, return 229 and 172 hits and find all three named break-glass lines. Every round-4 finding was applied (N4-2 with a small wording deviation). No regression. Nothing is authorized, approved or decided. Four non-material findings below.

## Per-check results

1. **Byte-exact EG3 commands** (`VERIFIED`). Python read line 1022 with `open(...,'rb')`, extracted the code spans after "(i)", split with `shlex`, and ran them with `subprocess` plus the recorded pathspec:
   - `git grep -nIi 'CLAUDE\.md'` + pathspec: exit 0, 229 hits.
   - `git grep -nIiE -e '§ ?4\b' -e '§ ?12\b' -e '\bsec(tion)?\.? ?4\b' -e '\bsec(tion)?\.? ?12\b'` + pathspec: exit 0, 172 hits. Contains `docs/data-plane/minio-network-policy-test-plan.md:57`, `docs/data-plane/veridex-derived-network-policy-enforcement.md:98` and `docs/data-plane/veridex-messaging-network-policy-enforcement.md:113`. The same command typed in bash gives the identical 172 lines.
   - No hit under an excluded path (the one apparent match was the plan's own line quoting `**/archive/**`).
2. **Byte scan** (`VERIFIED`, all 13 changed files at HEAD): 0 bytes in 0x00-0x08, 0x0B-0x1F or 0x7F; no tabs; no U+FFFD, BOM, CR, Cf (bidi / zero-width), NBSP or line separators; final LF on all. Non-ASCII is only `§`, em dash, ellipsis and `×`.
3. **Table structure** (`VERIFIED`): EG3 row 11 `|` = header 11; row 37 7 = 7; plan091 row 15 = 15 (14 cells). No `\|`. Parenthesis balance 0 on all three lines.
4. **Round-4 findings, word diff `495248c0..6e66fca0`** (only lines 364, 1022, 1108, 1158 changed):
   - M4-1 / S4-M1: applied; `\b` restored as two ASCII characters.
   - N4-1 / S4-L1: applied as a merge of both: "through the lists it cites (section 1 of ..., the section 12 spot-check row of ..., and the lines the six `eg3n2-*` records list by file and line as live and weaker)". Fails safe.
   - N4-2: applied with "and in the lines that ... list by file and line as live and weaker" (suggested "and the lines that"); see N5-4. Optional part applied: "confirmed by line reads in `plan091-security-review-4-...` and `plan091-tier2-review-4-...`" (both in this PR). I re-read the three lines; they are §12 citations as stated.
   - N4-3: applied verbatim.
   - N4-4 / S4-L2 (PR body): applied — (a) "records a run, at the closure head, of the searches named in the Pass threshold"; (c) "O59 item (3) and item (5) as to it"; verification "four `plan090-*` and eight `plan091-*`" (correct for this head).
   - S4-I1: applied verbatim.
   - S4-I2: covered by the N4-2 optional text.
5. **Authority** (`VERIFIED`): Status `DRAFT`; EG3 Result `PENDING`; row 37 "(proposed, **not authorized**)"; relayed messages still "not an approval"; O59 items (3), (5), (6) text unchanged since round 4 (Closure Readiness block unchanged since `495248c0`). Ledger unchanged vs `main`. One wording issue in the plan091 row (N5-1).
6. **Unchanged surfaces** (`VERIFIED`, origin/main vs HEAD): section 8.1 SHA-256 by the plan's own command = `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` on both; section 8, EG1/2/4/5/6 rows and OD/LF rows hash equal; section 15 has 39 table lines and only row 37 differs.
7. **Section 16 plan091 row**: heads `897836c3`, `285ec313`, `093b0c32`, `495248c0`; Result `FAIL`; 14 cells; eight file names. Finding IDs of round 4 missing (N5-2).
8. **Records**: all twelve copies are byte-identical (CR-stripped) to the scratchpad originals; only the two round-4 records were added since `495248c0`.
9. **Linters**: `lint-plan-template.py`, `lint-plan-integrity.py` (each with and without the plan path), `check-agent-contract.py`, `check-build-phase-adapters.py --strict`: all exit 0. Tree clean.
10. **CI** (`gh pr checks 638`, 12:29Z): PR governance contract pass; Fast validations pending.
11. **PR body**: accurate against the head, apart from N5-3.

## Findings

| ID | Material? | Label | Where | Exact replacement text |
| --- | --- | --- | --- | --- |
| N5-1 | No | `VERIFIED` (text) | Plan section 16, plan091 row, Notes cell | The row says "(one owner-authorized exception round)" as fact; elsewhere the plan labels relayed owner messages. Replace "(one owner-authorized exception round)" with "(one exception round under the owner's review-cap message, relayed to the Builder and `UNKNOWN` to a repository reader)" |
| N5-2 | No | `VERIFIED` (round-4 records) | Plan section 16, plan091 row, Notes cell | Round 4 lists no finding IDs (earlier rounds do) and uses the Tier 2 ID for both reviews. Replace "Tier 2 and security both REQUEST CHANGES for one material finding (M4-1: six backspace bytes replaced the word-boundary escape in a search command, introduced by `495248c0`) plus wording findings, applied in the next head" with "Tier 2 REQUEST CHANGES (M4-1 material, N4-1 to N4-4) and security REQUEST CHANGES (S4-M1 material, the same defect as M4-1, S4-L1, S4-L2, S4-I1, S4-I2): six backspace bytes replaced the word-boundary escape in a search command, introduced by `495248c0`; applied in the next head (N4-4 and S4-L2 in the PR body)" |
| N5-3 | No (Info, PR body) | `UNKNOWN` (claim not checkable; no such check in the repository) | PR #638 body, Independent review, round-4 bullet | "added to the Builder's pre-push routine" reads like a standing control, but it is a session habit, not a repository check (no validator detects control bytes). Replace "with a control-byte scan of the plan and all records added to the Builder's pre-push routine" with "with a control-byte scan of the plan and all records run before the push (a session step, not a repository check; no validator detects control bytes)" |
| N5-4 | No | `VERIFIED` (text) | Plan section 15 row 37 | N4-2 applied as "and in the lines that"; "citations ... listed ... in the lines that ... list" is awkward. Replace "and in the lines that `eg3n2-tier2-review-1`" with "and the lines that `eg3n2-tier2-review-1`" |

## Commands

- `git clone --no-checkout` of the local repo; origin set to its remote; `git fetch origin +refs/heads/docs/ac1-plan-0-9-1:... +refs/heads/main:...`; `git rev-parse`, `git merge-base`, `git checkout`, `git log`, `git diff --stat`.
- `git diff -U0` and `--word-diff=plain -U0` of `495248c0..6e66fca0` on the plan.
- `sed -n` of lines 7, 364, 1022, 1108, 1158, 1162-1173.
- Python `-I` (`r5_grep.py`): byte extraction of the two `git grep` spans and the pathspec from line 1022, `subprocess` runs, named-line membership. Bash re-run of both commands with the pathspec array; `diff` of outputs.
- Python `-I` (`r5_scan.py`): control-byte, Unicode-category, BOM, CR, final-LF scan of the 13 changed files at HEAD.
- Python pipe and parenthesis counts for lines 1022, 1108, 1158 against their headers.
- sha256 of 8.1 (plan's command), section 8, EG rows, OD/LF rows at both refs; section 15 table diff.
- `cmp` (CR-stripped) of the twelve records with the scratchpad originals; `git diff --quiet` of the ledger.
- Line reads of the six named data-plane lines at HEAD; grep of the `eg3n2-*` records.
- The four allowed validators; `git status --porcelain`.
- `gh pr view 638 --json headRefOid,state,isDraft,baseRefName,title,body`; `gh pr checks 638`.

## Limitations

- The owner's cap exception and other owner messages are relayed; `UNKNOWN` to me.
- I did not run sweep (ii) or line-read all 172 and 229 hits; EG3 stays `PENDING` and that run belongs to the closure-head security pass.
- Unchanged text was not re-reviewed.
- Fast validations CI was pending at 12:29Z.
- Model identities, including mine, are self-reports.

## Failure proof

- At `495248c0` the second command found 0 hits (round 4); at `6e66fca0`, run from the file bytes, it exits 0 with 172 hits and finds all three break-glass lines. A byte scan shows 0 control bytes. This is the evidence that M4-1 is fixed, not the green validators, which did not catch it.
- No scratch mutation this round; the tree stayed clean.
