# Tier 2 review 2: PR #638, plan AGENT-CONTRACT-PLAN 0.9.1 (DRAFT), second head

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author); adversarial; fresh review of the second head |
| Model | `claude-opus-5-5` (self-report, not authenticated) |
| Author | Builder `claude-sonnet-5-5` (as relayed). Different model, separate session |
| Head reviewed | `285ec31357489a9ec2e498251e1574db5395a1f7` (branch `docs/ac1-plan-0-9-1` fetched by name; equals `gh pr view 638` headRefOid) |
| Base | `origin/main` = `55f69d22e0424cdbcb3a98ca9a5daf0063f966f3` (merge of #637) = merge-base, as expected |
| Target | `docs/agent-contract-consolidation-plan.md` plus six records: `plan090-*` (4), `plan091-*-review-1` (2) |
| UTC window | 2026-10-15T11:58:02Z to 11:59:48Z (`date -u`), plus report writing |
| Independence | Own new scratch clone `scratchpad/rv2clone`. No contact with other reviewers. Not the owner. Read-only: no push, merge, PR, cluster, credential or secret use |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** Every round-1 finding (Tier 2 M-1 to M-3 and N-1 to N-6; security M-1, M-2 and L-1 to L-3) is applied, and none is weakened. I-1 needed no change. Nothing is authorized, approved or decided. Section 8 and 8.1, the ODs, EG1/2/4/5/6 and rows 1 to 36 are byte-equal to `main`. I found six non-material points (Q-1 to Q-6). This is not an approval of the plan. The owner approves.

## Per-check results

1. **Round-1 findings.** `VERIFIED` by a word-diff of `897836c3..285ec313`.
   - Tier 2 M-1: applied as written. The Pass threshold now requires a re-run of the live-citation search. The Result, section 7.6, the conflict bullet and history (a) all add the independent security-specialist re-run. The residual bullet now reads "a precondition, not a sufficient condition".
   - Security M-1: applied. The confirmation clause of the assertion now names a new independent security pass "at or after the approved revision".
   - Tier 2 M-2 / security L-1: the table's Effective-maturity explanation now says `Coded` while EG3 is `PENDING`, and the Required-maturity bullet adds that `Verified` is not claimed. However, the cell still opens with "`Verified` (static):" (Q-1).
   - Tier 2 M-3 / security M-2: history (c), the EG3 notes row, the Evidence Manifest bullet and PR body (c) all flag the supersession as the Builder's inference. They name O59 items (5) and (6). The security parenthetical ("including the owner's statement ...") was left out. Items (5) and (6) cover it, so this is not a miss.
   - Tier 2 N-1, N-2, N-4, N-5 and N-6: applied verbatim.
   - Tier 2 N-3 / security L-3: applied in the plan090 row and history (d). Security L-3 called R2-1 and N2-3 "moot". The Builder instead groups them as unapplied history-entry findings. Either reading is accurate.
   - Security L-2: applied. Row 37 closure now covers O18 and O19 with a superseding ledger row.
2. **Authority.** Clean. Status is `DRAFT`, and the Approver cell says 0.9.1 is not approved. Every quote of the relayed message says it is not an approval, and the EG3 notes row adds that the message "named no row; the owner may refuse it". The EG3 Result is `PENDING`, which is in the standard's EG Result vocabulary (`plan-and-phase-standard.md` line 548).
3. **Narrowed EG3.** It hangs together and can be tested. It is not circular: row 37 is unauthorized, and even an authorizing ledger row is not enough without the independent re-run. The re-run requirement is stricter than D2-A and comes from round-1 findings, not from the owner. That is acceptable because it only tightens the gate. Two open points remain: "closure head" is undefined and differs from "at or after the approved revision" (Q-2), and "listed in section 15 row 37" could be read as open-ended (Q-3).
4. **Unchanged surfaces.** `VERIFIED`. These hashes are equal at base and head:
   - 8.1 `19b5101b...2853`
   - section 8 `43f3ec96...`
   - the EG1/2/4/5/6 rows `5d63170c...`
   - the OD rows `cb62cff0...`

   The diff touches only the plan and the six records. Only EG3's Result changed (`PASS` to `PENDING`).
5. **Section 16.**
   - The plan090 and plan091 rows have 14 columns.
   - `FAIL` is in the manifest vocabulary (line 582), and `main` already has six `FAIL` rows, so it is not misleading for a round-1 REQUEST CHANGES.
   - Facts: #637 = `55f69d22`; heads `d9c1e6ba`, `411cc7d7` and `897836c3` match the records; #636 `7add3b83` was confirmed in round 1.
   - Both `plan091` copies are byte-identical (CR-stripped) to the scratchpad originals. The `plan090` copies are unchanged since round 1, which verified them.
6. **Stale-text sweep.** None outside the history entries. "three rows are `PARTIAL`" is still true. "2026-11-12" appears only for row 28 and in history. "must merge" and "Only the line 306" appear only in history. The `Verified` mentions outside history are qualified (lines 620, 625, 1165, 1169), apart from the cell lead in Q-1.
7. **Linters, CI and PR body.**
   - The four allowed validators exit 0.
   - `gh pr checks 638`: PR governance contract passes; Fast validations was **pending** at 11:59:48Z; the rest are skipping.
   - The PR body is stale in two places (Q-5).

## Findings

| ID | Material? | Label | Where | Exact replacement text |
| --- | --- | --- | --- | --- |
| Q-1 | No | `VERIFIED` (line 625) | Section 7.6 table, Effective maturity cell, first words | Replace "`Verified` (static): this wording is in the text approved as revision 0.8.8," with "`Coded` in revision 0.9.1 (DRAFT) while EG3 is `PENDING`; `Verified` (static) in the text approved as revision 0.8.8: this wording is in that text," |
| Q-2 | No | `VERIFIED` (line 1022; "closure head" appears once in the plan) | EG3 Pass threshold | Replace "a re-run at the closure head of the live-citation search" with "a re-run, at or after the approved revision and at the head that carries the EG3 `PASS` Result, of the live-citation search" |
| Q-3 | No | `ASSUMED` (row 37 opens with "every live `meaning survives` Section 12 citation ... that names no owner", which a reader could stretch to new hits) | EG3 Pass threshold, end | Replace "covered by O55 or listed in section 15 row 37" with "covered by O55 or named in section 15 row 37 as authorized (a hit that row 37 does not name, directly or through the list it cites, is not covered)" |
| Q-4 | No | `VERIFIED` (line 1151 vs history (c)) | EG3 notes section 16 row, last clause | Replace "the supersession takes effect only after the owner approves 0.9.1 in the owner's own words, naming this row" with "the supersession takes effect only after the owner decides this separate proposal in the owner's own words, naming this row" |
| Q-5 | No | `VERIFIED` (`gh pr view 638 --json body`) | PR #638 body | Verification: replace "the plan plus four `plan090-*` review records" with "the plan plus four `plan090-*` and two `plan091-*` review records". Outcome (a): replace "or listed as an authorized Low residual with controls" with "or listed in section 15 row 37 as a Low residual that a binding ledger row has authorized, with its controls (O55 covers `temporal-worker-service-plan.md:306` only)" |
| Q-6 | No | `VERIFIED` (line 364 does not mention `plan091-*`) | History 0.9.1, before "It sets no gate result" | Insert "(e) records the round-1 reviews of 0.9.1 (`plan091-*`, Result `FAIL`, at `897836c3`) in section 16 and applies their findings." |

## Commands

- Clone the local repository with `git clone --no-checkout`, then point `origin` at its remote and run `git fetch origin main docs/ac1-plan-0-9-1`, `git checkout 285ec313`, `git merge-base`, `git diff --stat` and `--word-diff=plain 897836c3 HEAD`.
- Hash checks with `sha256sum` at both refs: the plan's 8.1 `sed` command, section 8 with `awk`, `grep '^| EG[12456] '` and `grep '^| OD-'`.
- `cmp` of the two `plan091` copies against the scratchpad originals, CR-stripped.
- Ledger O59 items (5) and (6) with `grep`. The standard's lines 548 and 582 for the vocabulary. A stale-phrase `grep` across the plan.
- `python -I` on the four allowed validators. `gh pr view 638`, `gh pr checks 638` and `--json body`.

## Limitations

- The owner's messages are relayed and are `UNKNOWN` to me.
- I did not re-derive the row 37 citation list, and I did not count cumulative review iterations against the Tier A cap.
- Fast validations was still pending when I checked.
- The model identities, including mine, are self-reports.

## Failure proof

In the scratch clone I set the EG3 Result to `PASS` and row 37 to "Low (authorized by O60)". O60 does not exist. `lint-plan-template.py`, `lint-plan-integrity.py` and `check-agent-contract.py` all still exited 0, which reproduces `VG-1`. As a positive control, renaming `## 1. Objective` made `lint-plan-template.py` exit 1, which shows the run was live. I reverted the changes and `git status` is clean. The verdict rests on reading the text, not on green checks.
