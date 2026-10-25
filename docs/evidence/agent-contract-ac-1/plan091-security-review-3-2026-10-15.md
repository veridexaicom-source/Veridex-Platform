# Security review 3: AGENT-CONTRACT-PLAN 0.9.1 (PR #638)

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial, fresh review of the third head |
| Model | `claude-opus-5-5` (self-report; not authenticated) |
| Head reviewed | `093b0c32a05be6d7dca92eb7d30c5228c53ea860` (branch `docs/ac1-plan-0-9-1` fetched by name; equals the given head) |
| Base | `origin/main` `55f69d22e0424cdbcb3a98ca9a5daf0063f966f3` (= merge-base) |
| Target identity | Repository only, own new scratch clone `scratchpad/sec3-clone`. No cluster, credential, secret, tenant data or break-glass use. |
| UTC window | 2026-10-15T12:03:12Z to 12:05:49Z (`date -u`), plus report writing |
| Independence | Author is the Builder `claude-sonnet-5-5` (as relayed). Different model, fresh session, own clone, no contact with the parallel Tier 2 reviewer. Not the owner. |

## Verdict

**REQUEST CHANGES.** All round-2 findings were applied, none softened. Nothing is authorized, approved or decided. Section 8.1 is unchanged. One material finding remains: the searches the new Pass threshold names would miss two of the lines that row 37 itself lists. So EG3 could turn `PASS` on searches that are proven too weak. There are also two Low findings and one Info.

## Per-check results

1. **Round-2 findings.** Applied word for word:
   - Security M-1 (assertion and Pass threshold), M-2 (lines 364, 1153, 1168), L-1 (row 37) and L-2 (line 625).
   - Tier 2 Q-1 (same as L-2), Q-3 (folded into M-1), Q-4 (line 1151) and Q-6 (history (e)).
   - Q-2 is resolved a different way: both places now say "closure head". "Closure head" is still not defined (I-1).
   - Q-5 is about the PR body, which I did not review.
   - One fix was not carried to every place: line 1168 still uses the pre-Q-4 condition for the EG3 notes row (L-2).
2. **Narrowed EG3.** The Result stays `PENDING` until three things happen: the owner approves, a binding row authorizes row 37, and an independent security-specialist re-run is recorded (lines 620, 625, 1022, 1164, 1165, 1167 and 1169). The new limit, "`PASS` ... shows only that these searches found no such hit", is honest. The searches themselves are the weak point (M-1):
   - **Item (i) cannot be run exactly as recorded.** The `eg3n2-*` records do have Commands sections (`VERIFIED`: security-1 line 42, security-2 line 38, security-3 line 45, tier2-1 line 49, tier2-2 line 42, tier2-3 line 35). But they record the greps with ellipses or in prose, for example `"CLAUDE\.md…(§|Sec|Section) ?12"`, `'CLAUDE\.md…(§|section) 4|12'`, and "for `CLAUDE.md|contract` + §/Section 4/12". The phrase "written out exactly by the reviewer" therefore lets each reviewer choose the search. The "bare §4 emergency/break-glass sweep" of security-review-3 is not recorded as a `git grep` form at all.
   - **Item (ii) misses lines row 37 already lists.** I emulated the sweep. It misses `docs/data-plane/minio-network-policy-test-plan.md:57` and `docs/data-plane/veridex-derived-network-policy-enforcement.md:98`. Both say "emergency mutation (§4)", and no "CLAUDE.md", "contract" or "section" appears within 200 characters. It does hit `veridex-messaging...:113`, which says "(section 4)".
3. **Authority.** Clean. Every quote of the relayed message is labelled `UNKNOWN` and "not an approval". The EG3 notes supersession is labelled the Builder's proposal, which the owner may refuse.
   - I checked the O59 attributions word for word against ledger line 279. Item (3): "the owner directs that the row stay `PARTIAL`", and the fresh review is not treated as turning it to `PASS`. Item (4): "not a security-specialist pass". Item (5): the three `PARTIAL` rows, "the earlier review of it (item 3)", and notes "not covered by a review record". Item (6): "changes no ... `PARTIAL` row".
   - The #619 row cites items (3)+(5) and the notes row cites (5)+(6), in history (c), lines 1151, 1153 and 1168. All correct.
4. **Unchanged surfaces.** Section 8.1, extracted with the plan's own `sed` command (line 640), hashes to `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` on both refs. Section 8, the EG1/2/4/5/6 rows and the OD/LF rows hash the same on both refs. Section 15 has 39 table lines, and only row 37 (line 1108) changed. Only the plan and the eight records changed.
5. **Row 37.** The "no other line" clause and "does not carry to a changed row" are there, and they match the Pass threshold's "a hit that row 37 does not name ... is not covered". Two problems:
   - The clause sits inside the first item's parenthesis.
   - "the Section 4 citations and Governing-decisions pointers found by the reviews of that file" is still a category, and "the reviews" is open-ended (L-1).
   - The O18/O19 route is sound: the ledger is append-only, and a superseding row names the prior ID (Governing Decisions). The stop-and-report control matches `AGENTS.md` section 0.
   - A ")" is left over after "not weaker" (I-1).
6. **Section 16 and records.**
   - The plan090 row is accurate.
   - The plan091 row says `FAIL` and "stale for any later head", which is honest. It does not cover this round.
   - `7add3b83` is an ancestor of `origin/main`.
   - All eight copies are byte-identical (CR-stripped) to the scratchpad originals.
   - Byte scan of the 9 changed files: no BOM, CR, control, format or bidi characters, and a final LF on each. Non-ASCII is limited to U+00A7, U+2014 and U+2026.
   - No tokens, keys, emails, 10.2.x addresses or local user paths.
7. **Validators.** All four allowed validators exit 0 at HEAD. I then mutated a scratch copy: Status `APPROVED`, EG3 `PASS`, row 37 "Low (Authorized by O59)". All four still exit 0 (`VG-1` reproduced). Positive control: renaming `## 1. Objective` makes `lint-plan-template.py` exit 1. Restored, tree clean, re-run 0.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| M-1 | Medium (material) | `VERIFIED` (record lines quoted above; sweep emulation; `git grep -nIiE '(§\|\bsec(tion)?\.?) ?(4\|12)\b'` gives 172 hits and finds both lines; `git grep -nIi 'CLAUDE\.md'` gives 229 hits, same exclusions) | EG3 Pass threshold (line 1022) | A reviewer writes out a narrow form of each ellipsis grep and runs sweep (ii). Neither catches a bare "(§4)". A new bare-§4 break-glass line, like the two already in row 37, would go unseen, and EG3 turns `PASS`, which leads to `Verified` (static). | Replace "(i) each `git grep` form recorded in the Commands sections of `eg3n2-tier2-review-1`, `-2`, `-3` and `eg3n2-security-review-1`, `-2`, `-3` (written out exactly by the reviewer), (ii) a wrapped-line sweep for `CLAUDE.md`, "contract" or "section" within 200 characters of `4` or `12` outside `docs/evidence/`, `archive/` and incident records, and (iii) a line read of every hit" with "(i) `git grep -nIi 'CLAUDE\.md'` and `git grep -nIiE '(§\|\bsec(tion)?\.?) ?(4\|12)\b'`, each with the pathspec `-- . ':(exclude)docs/evidence/**' ':(exclude)**/archive/**' ':(exclude)docs/security/incidents/**' ':(exclude)docs/security/incident-*'`, (ii) a wrapped-line sweep over the same files for `CLAUDE.md`, "contract", "section", "Sec" or `§` within 200 characters of `4` or `12`, with its script recorded in full, and (iii) a line read of every hit (the searches recorded in the `eg3n2-*` records, including the bare §4 emergency and break-glass sweep of `eg3n2-security-review-3`, are within (i) and (ii))". (In the cell, `\|` is the escaped `\|` of a table; the commands use a plain `\|`.) |
| L-1 | Low | `VERIFIED` (line 1108) | Row 37, Residual cell | "found by the reviews of that file" is open-ended. A later review of the notes file could add Section 4 lines that are then called "named through the list it cites", so no revised row or new ledger row would be needed. The "no other line" clause also reads as applying only to the first item. | Replace "the Section 4 citations and Governing-decisions pointers found by the reviews of that file;" with "the Section 4 citations and Governing-decisions pointers listed by file and line in `eg3n2-tier2-review-1`, `-2`, `-3` and `eg3n2-security-review-1`, `-2`, `-3` (the no-other-line rule above applies to every item of this row);" |
| L-2 | Low | `VERIFIED` (line 1168 vs lines 1151 and 364 (c)) | Closure Readiness, Evidence Manifest bullet | The bullet says both supersessions take effect "after the owner approves 0.9.1 ... naming the rows". For the EG3 notes row, lines 1151 and 364 require a separate decision of the Builder's proposal. An approval of 0.9.1 that only lists row names could then be read as deciding a proposal the owner never chose. | Replace "effective only after the owner approves 0.9.1 in the owner's own words, naming the rows, and binding ledger rows" with "effective only after the owner approves 0.9.1 in the owner's own words naming the #619 row, and decides the separate EG3 notes proposal in the owner's own words naming that row, and binding ledger rows" |
| I-1 | Info | `VERIFIED` | Line 1108 and line 1022 | A ")" is left over after "a prohibition that is not weaker" (its "(" was removed by the round-2 L-1 text). "Closure head" is not defined. | Delete the ")" after "not weaker". Optionally replace "at the closure head" (both places in line 1022) with "at the head that carries the EG3 `PASS` Result". |

## Commands

- `git clone --no-checkout <origin> sec3-clone`; `git fetch origin docs/ac1-plan-0-9-1`; `git checkout 093b0c32...`; `git rev-parse`; `git diff --stat`, `-U0` and `--word-diff` on `origin/main...HEAD`
- `sed -n` of lines 13, 364, 385, 620, 625, 1022, 1108, 1151, 1153, 1154 and 1164 to 1169; `grep '^| O59 '` of `docs/evidence/gate-ledger.md`, read in full
- `grep -n` of the headings and Commands sections of the six `eg3n2-*` records
- `git grep -nIiE '(§|\bsec(tion)?\.?) ?(4|12)\b'` and `git grep -nIi 'CLAUDE\.md'` with the exclusions above; a `python -I` emulation of sweep (ii) on the three break-glass lines
- 8.1 `sed` extraction, section 8 `awk`, and EG/OD/LF row `sha256sum` on both refs
- `git merge-base --is-ancestor 7add3b83 origin/main`
- `cmp` (CR-stripped) of the eight copies against the scratchpad originals
- `python -I` byte, Unicode and secret-pattern scan of the 9 changed files
- The four allowed validators at HEAD, on the mutated copy and with a positive control, then `git checkout --` and a re-run

## Limitations

- The owner's message "Decision 1 Option A, Decision 2 option A" is relayed; `UNKNOWN` to me.
- I did not re-derive the full live-citation list or do a line read of the 172 and 229 hits. M-1 rests on two known misses, not on a new count.
- I did not review the PR #638 body or CI (Q-5).
- Model identities, including mine, are self-reports.

## Failure proof

- The 8.1 digest equals `19b5101b...2853` on both refs.
- The sweep emulation printed `keyword-within-200-of-that-4 False` for the minio and derived lines and `True` for the messaging line.
- The mutation passes all four validators, so every authority check above was done by hand.
- The positive control exits 1, which shows the validator run was live.
- The scratch tree was restored, `git status` is clean, and the re-run exits 0.
