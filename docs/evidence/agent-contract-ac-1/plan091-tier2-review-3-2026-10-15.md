# Tier 2 review 3: PR #638, plan AGENT-CONTRACT-PLAN 0.9.1 (DRAFT), third head

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author); adversarial; fresh review of the third head |
| Model | `claude-opus-5-5` (self-report, not authenticated) |
| Author | Builder `claude-sonnet-5-5` (as relayed). Different model, separate session |
| Head reviewed | `093b0c32a05be6d7dca92eb7d30c5228c53ea860` (branch `docs/ac1-plan-0-9-1` fetched by name; equals `gh pr view 638` headRefOid; PR OPEN, not draft, base `main`) |
| Base | `origin/main` = `55f69d22e0424cdbcb3a98ca9a5daf0063f966f3` (merge of #637) = merge-base, as expected |
| Target | `docs/agent-contract-consolidation-plan.md` plus eight records: `plan090-*` (4), `plan091-*` (4) |
| UTC window | 2026-10-15T12:03:12Z to 12:07:24Z (`date -u`), plus report writing |
| Independence | Own new scratch clone `scratchpad/r3clone`. No contact with other reviewers. Not the owner. Read-only: no push, merge, PR, cluster, credential or secret use |

## Verdict

**REQUEST CHANGES.** All round-2 findings were applied, and none was softened. But applying security L-1 word for word created one material defect (T3-1). Section 15 row 37 now covers only Section 12 lines "listed by file and line in `eg3-evidence-notes-2-2026-10-15.md` section 1 (no other line ...)". The core S-2 lines are not in that section. Section 1 cites them only as "the eleven the security review lists", and they are listed in `eg3-notes-security-review-1-2026-10-15.md`. They include `temporal-worker-service-plan.md:12`. So the row the owner would authorize no longer covers them, and the new EG3 Pass threshold would find them uncovered. There are also seven non-material findings and one process note on the review cap. Nothing is authorized, approved or decided. This is not an approval of the plan.

## Per-check results

1. **Round-2 findings applied.** `VERIFIED` by a word diff of `285ec313..093b0c32`. Eight lines changed: 364, 625, 1022, 1108, 1151, 1153, 1158 and 1168.
   - Q-1: applied as written. Line 625 now opens with "`Coded` in revision 0.9.1 (DRAFT) while EG3 is `PENDING`;".
   - Q-2: not applied in its own words. The Builder took security M-1's "at the closure head" for both the assertion and the threshold. That removes the timing mismatch, but "closure head" is still undefined (T3-3).
   - Q-3: applied, as the parenthetical "(a hit that row 37 does not name, directly or through the list it cites, is not covered)".
   - Q-4: applied at line 1151 and in history (c). It was not carried to the Evidence Manifest bullet at line 1168 (T3-5).
   - Q-5: both parts applied in the PR body. Other parts of the body are stale (T3-8).
   - Q-6: applied as "(e)". It names round 1 only (T3-7).
   - Security M-1: the assertion and Pass threshold text is verbatim, combined with Q-3.
   - Security M-2: applied in all four places: line 1153 (twice), history (c) and line 1168.
   - Security L-1: verbatim. This caused T3-1 and leaves T3-2.
   - Security L-2: verbatim in both cells.
   - Security I-1: no change needed.
2. **New Pass threshold.** It is executable in outline: named searches, exact commands and full output, a wrapped-line sweep, a line read of each hit, and an honest "shows only that these searches found no such hit". It still matches D2-A: it narrows the assertion and does not widen it. Three problems remain.
   - (a) "Listed by file and line in section 15 row 37" cannot be met literally for any S-2 line. Row 37 lists none of them itself; it points to notes-2 section 1. The "directly or through the list it cites" parenthetical allows one hop, but the eleven lines are two hops away (T3-1).
   - (b) Row 37's Section 4 clause is still a category, "found by the reviews of that file" (T3-2).
   - (c) "Closure head" is undefined (T3-3).
   - Smaller points: the eg3n2 Commands sections write their greps in prose or with ellipses. The threshold covers this with "(written out exactly by the reviewer)", which is acceptable but depends on the reviewer. The other cells still say "re-run" (T3-4).
3. **Authority.** Clean.
   - Status is `DRAFT` at lines 7 and 379. The EG3 Result is `PENDING`.
   - The relayed message is described each time as `UNKNOWN` and "not an approval of this text". The EG3 notes supersession is labelled as the Builder's proposal, which "the owner may refuse".
   - I checked the O59 attributions word for word against the ledger's `| O59 |` row:
     - Item (3): "the owner directs that the row stay `PARTIAL`", and the fresh review is not treated as turning it to `PASS`. Correct.
     - Item (5): it lists the three `PARTIAL` rows, including "the earlier review of it (item 3)". The owner's quoted message says "The three PARTIAL §16 rows prevent a complete Evidence Manifest and therefore prevent closure". So "the owner's statement that the three `PARTIAL` rows ... prevent closure" is a fair attribution.
     - Item (6): "changes ... no `PARTIAL` row". Superseding it as to the EG3 notes row is correct.
4. **Unchanged surfaces.** `VERIFIED`. These hashes are equal at base and head:
   - 8.1 (the plan's `sed` extraction): `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`
   - section 8 (`awk '/^## 8\./,/^## 9\./'`): `2a8dc6be...`
   - EG1/2/4/5/6 rows: `5d63170c...`
   - OD/LF rows: `ac82cadf...`

   In section 15, only row 37 differs from `main`. Rows 1 to 36 are unchanged.
5. **Section 16.**
   - Rows 1157 and 1158 have 14 cells, matching the header at line 1112.
   - The plan091 row names heads `897836c3` and `285ec313`, the round-1 and round-2 verdicts and finding IDs, the Result `FAIL` (in the standard's vocabulary) and "stale for any later head".
   - The two new copies are byte-identical (CR-stripped) to the scratchpad originals. The other six copies are unchanged since `285ec313`, where round 2 verified them.
6. **Stale-text sweep** (outside history entries):
   - "re-run" at lines 1022 (Result) and 1169 (T3-4).
   - "approves 0.9.1 ... naming the rows" at line 1168 (T3-5).
   - A stray ")" in row 37 (T3-6).
   - No other stale text. "within section 15 row 37" and "at or after the approved" are gone.
7. **Linters, CI and PR body.**
   - With the plan path passed explicitly, `lint-plan-template.py` and `lint-plan-integrity.py` exit 0. `check-agent-contract.py` and `check-build-phase-adapters.py --strict` exit 0.
   - `gh pr checks 638` at 12:05:46Z: PR governance contract pass; Fast validations pending.
   - The PR body is stale in two places (T3-8).
8. **Review-iteration count.** On revision 0.9.x this is the fifth independent-review iteration: two rounds on 0.9.0 (`plan090-*`) and three on 0.9.1. The plan records the review cap for this plan as five, which the owner raised to six and then seven for 0.8.9 by interactive messages (history 0.8.9 (o), line 362; ledger O58).
   - On that basis this round reaches the cap. A further round needs the owner's explicit cap exception for one recorded review (standard section 9, step 5).
   - The standard counts iterations per packet, cumulatively, across reviewers, SHAs and fixes (lines 287 to 300). It also gives Tier A a review cap of 11 (section 14, line 692). If the packet is the whole AC-1 plan and not the revision, the count is far above any cap. Whether 0.9.x is its own counting unit is `ASSUMED`, and the owner should decide it (T3-9).

## Findings

| ID | Material? | Label | Where | Exact replacement text |
| --- | --- | --- | --- | --- |
| T3-1 | **Yes** | `VERIFIED` (`grep -c` of `temporal-worker-service-plan.md:12`, `temporal-nats-worker-scope.md`, `unit-53-54-outbox-relay-plan.md`, `wave5-wave6-resolution.md`, `oidc-sso.md`, `unit-3-argocd-control-plane-closure-plan.md:20`: 0 hits in `eg3-evidence-notes-2-2026-10-15.md`; listed at line 62 of `eg3-notes-security-review-1-2026-10-15.md`, three of them without a line number or full file name) | Row 37 Residual cell (line 1108); EG3 Pass threshold parenthetical (line 1022) | Row 37: replace "and are listed by file and line in `eg3-evidence-notes-2-2026-10-15.md` section 1 (no other line;" with "and are listed by file and line in `eg3-evidence-notes-2-2026-10-15.md` section 1 or in the section 12 spot-check row of `eg3-notes-security-review-1-2026-10-15.md` that section 1 cites as \"the eleven the security review lists\" (that row names three files without a line; for this row they are `docs/data-plane/temporal-internode-mtls.md:4-5`, `docs/data-plane/veridex-derived-network-policy-enforcement.md:7` and `docs/data-plane/veridex-messaging-network-policy-enforcement.md:9`, `ASSUMED` until a line read confirms them) (no other line;". EG3 Pass threshold: replace "(a hit that row 37 does not name, directly or through the list it cites, is not covered)" with "(a hit that row 37 does not name by file and line, directly or through the two lists it cites, is not covered)" |
| T3-2 | No | `VERIFIED` (line 1108) | Row 37 Residual cell | Replace "the Section 4 citations and Governing-decisions pointers found by the reviews of that file;" with "the Section 4 citations and Governing-decisions pointers listed by file and line in the rows \"Found by the Tier 2 review of this file's first head\" and \"Found by the second security review of this file\" of section 1 of that file;" |
| T3-3 | No | `VERIFIED` ("closure head" appears only twice, both at line 1022, and is defined nowhere in the plan) | EG3 assertion and Pass threshold (line 1022) | At the first use, replace "at the closure head that runs" with "at the closure head (the head that carries the EG3 `PASS` Result, at or after the owner-approved revision) that runs" |
| T3-4 | No | `VERIFIED` (lines 364, 1022 Result cell, 1169) | Three cells | Replace "records the re-run in the Pass threshold" with "records the run of the searches named in the Pass threshold" (all three places) |
| T3-5 | No | `VERIFIED` (line 1168 vs 1151 and history (c)) | Evidence Manifest bullet | Replace "effective only after the owner approves 0.9.1 in the owner's own words, naming the rows, and binding ledger rows" with "effective only after the owner approves 0.9.1 (for the #619 row) and decides the separate proposal (for the EG3 notes row), each in the owner's own words naming the row, and binding ledger rows" |
| T3-6 | No | `VERIFIED` (parenthesis depth goes negative at "not weaker);") | Row 37 Residual cell | Replace "a prohibition that is not weaker);" with "a prohibition that is not weaker;" |
| T3-7 | No | `VERIFIED` (line 364) | History 0.9.1 (e) | Replace "(e) records the round-1 reviews of 0.9.1 (`plan091-*`, Result `FAIL`, at `897836c3`) in section 16 and applies their findings." with "(e) records the round-1 and round-2 reviews of 0.9.1 (`plan091-*`, Result `FAIL`, at `897836c3` and `285ec313`) in section 16 and applies their findings." |
| T3-8 | No | `VERIFIED` (`gh pr view 638 --json body`) | PR #638 body, Outcome (a) and (c) | (a): replace "records a re-run of the live-citation search" with "records a run, at the closure head, of the searches named in the Pass threshold". (c): replace "the #619 row needs a ledger row that expressly supersedes O59 item (3)," with "the #619 row needs a ledger row that expressly supersedes O59 item (3) and item (5) as to it," |
| T3-9 | No (process) | `ASSUMED` (counting unit) | Review cap | None in the text. The owner decides whether a sixth round on 0.9.x needs a cap exception, recorded per standard section 9 step 5 |

## Commands

- Ran `git clone --no-checkout` of the local repository and pointed `origin` at its remote. Fetched `+refs/heads/docs/ac1-plan-0-9-1` and `main` by name, checked out the branch, then ran `git rev-parse`, `git merge-base`, `git diff --stat origin/main...HEAD` and `git log`.
- Ran a Python `difflib` word diff of each changed line, `285ec313` against HEAD, and `sed -n` of lines 364, 618 to 625, 1022, 1108 and 1150 to 1170.
- Hashed 8.1, section 8, the EG rows and the OD/LF rows with `sha256sum` at both refs. Ran `cmp` (CR-stripped) of the new copies, and `git diff --quiet` of the six older copies.
- Read the `| O59 |` ledger row (items (3) to (6) and the owner's quoted message). Read the `eg3n2-*` Commands sections, `eg3-evidence-notes-2` section 1 and `eg3-notes-security-review-1` lines 58 to 62. Ran `git grep` and `sed` on the three enforcement files.
- Swept stale phrases with `grep -F`. Checked parenthesis depth with Python `-I`.
- Ran `python -I` on the four allowed validators, both with no arguments and with the plan path. Ran `gh pr view 638 --json headRefOid,state,isDraft,baseRefName,body` and `gh pr checks 638`.
- Read standard lines 280 to 305, 668 to 680 and 692. Read history 0.8.9 (o) and O58 for the cap.

## Limitations

- The owner's messages are relayed and `UNKNOWN` to me.
- I did not run the full live-citation search, and I did not re-derive row 37's list.
- The three enforcement-line mappings in T3-1 are `ASSUMED`, from a narrow `git grep` and a read of a few lines.
- Fast validations was still pending.
- The model identities, including mine, are self-reports.

## Failure proof

The plan linters read only the paths they are given. With no arguments, renaming `## 1. Objective` still exited 0. With the plan path, the same rename made `lint-plan-template.py` exit 1, which is the positive control.

I then mutated a scratch copy: Status `APPROVED`, EG3 Result `PASS`, and row 37 "(and any other line;". With the plan path, `lint-plan-template.py`, `lint-plan-integrity.py` and `check-agent-contract.py` all still exited 0, which reproduces `VG-1`. I restored the file, and `git status` is clean.

The verdict rests on reading the text, not on green checks.
