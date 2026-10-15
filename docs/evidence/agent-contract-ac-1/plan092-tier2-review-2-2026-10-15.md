# Tier 2 review 2: PR #642, plan AGENT-CONTRACT-PLAN 0.9.2 (DRAFT)

| Field | Value |
| --- | --- |
| Role | Review agent, Tier 2, adversarial, fresh review of the second head (not the author) |
| Model (self-report) | `claude-opus-5-5` (not authenticated). Author: Builder `claude-sonnet-5-5` (as relayed) |
| Head reviewed | `b0c8b709317284f2b09471aac3f68a9796f4c7ec` (branch `docs/ac1-plan-0-9-2` fetched by name into a new scratch clone `r2clone`; equals `gh pr view 642` headRefOid; PR OPEN, draft) |
| Base | `origin/main` = `de6065c8d137f177054093cc4d5f689c5d8ea054` |
| Target identity | `docs/agent-contract-consolidation-plan.md` 0.9.1 -> 0.9.2; net `git diff origin/main...HEAD` (1 file, +18/-14) |
| UTC window | 2026-10-15T15:39:31Z to 2026-10-15T15:45Z (`date -u`) |
| Independence | Different model from the Builder; own clone; no contact with other reviewers; not the owner. Read-only: nothing edited, pushed or merged; no cluster, credential or secret touched. The owner's decisions on round 1 were relayed and are `UNKNOWN` to me |

## Verdict

**REQUEST CHANGES.** One new material finding (R2-M1): the EG3 Result cell gives no application condition for reading answer (1), although answer (1) is also wider than O60 item (5). The history entry and the PR body condition all three answers, so the cell contradicts them. M1 from round 1 is fixed. M2 is fixed for answers (2) and (3). All other round-1 findings are applied. Six small wording findings remain (R2-N1 to R2-N6).

## Per-check results

1. **M1 (row 37 and section 15).** PASS, `VERIFIED`. Section 15 at HEAD is byte-equal to `origin/main` (Python compare). The plan blob at `324982e3` equals the blob on `main` (`5378d675`), so row 37 is also byte-identical to its text at `324982e3`. Closure Readiness (line 1171) states O60's terms: Severity Low, Owner Repository owner, Expiry 2026-12-31, the closure phase in O60's own wording (with O18 and O19 in scope), only the items row 37 lists at `324982e3`, and "does not carry to a changed row (O60 item (2))". Line 1171 no longer puts O59's match exception into O60. History (b) agrees with this. Line 1168 and the EG3 Result use "authorized by O60 for the items it lists at `324982e3`". Small wording point: R2-N1.
2. **M2 (reading answers).** PARTIAL. The answers sit in the Result cell, labelled relayed, `UNKNOWN` and "proposals and not part of this Pass threshold". Answers (2) and (3) are correctly called wider than O60 item (5), and their condition (the approving row quotes them in the owner's words and expressly supersedes O60 item (5)) is stated. The Pass threshold column is unchanged (EG3 differs from `main` only in the Result cell). **But answer (1) has no stated condition** (R2-M1). Also, "not an owner authorization ... until recorded" suggests that recording alone turns relayed text into an authorization (R2-N2).
3. **Round-1 findings applied.** Tier 2 N1 to N10 and security L1 to L6 and I1 are applied faithfully: the Approver cells (lines 13 and 386) name the second and third typed messages, say they were relayed, and say the first, Builder-drafted message decides nothing; line 1169 keeps "it does not mention `Verified`"; line 1172 reads "Two rows are `PARTIAL`"; the #641 row and line 1173 mark the pre-run figures Builder-reported and `UNKNOWN`, and name the Builder as the one who ran it; the O60 row lists "a paraphrase widening row 37"; lines 621 and 626 and the EG3 tail are updated; L5's closure-head definition with the `git diff --name-status` check is in the Result cell; the O58 note is at line 1168 and in history (f). No misapplication found apart from R2-M1. Minor points: R2-N3, R2-N4.
4. **New problems.** The O58 note does not conflict with O60. O60 superseded O57's PASS only "for revision 0.9.1", and the note says only that this draft does not rely on EG3 `PASS` for any revision. "This draft does not treat EG3 as `PASS` under any revision" sits next to "EG1 to EG6 `PASS` in the text approved as revision 0.8.8", which reports what that text said. That is readable but loose (R2-N5). No sentence claims EG3 `PASS`, `Verified`, an approval of 0.9.2, or a verdict as in force. Status is `DRAFT` and the Result starts `PENDING`.
5. **Section 16 rows.** PASS, `VERIFIED`. Rows 1160 to 1162 have 14 cells each; Results `PASS`, `PARTIAL`, `PASS` are in the allowed set. Merges: #639 `354ff39e`, #641 `4ca9e487`, #640 `2757f393`, #643 `de6065c8`. Reviewed heads, from the records' "Head reviewed" lines: O60 rounds `831c37a9`, `41a63e1d`, `52e1364e`; #641 `ae9b10a5`; plan091-5 `6e66fca0`. Verdicts match (rounds 1 and 2 REQUEST CHANGES, round 3 APPROVE WITH NON-MATERIAL FINDINGS; #641 and plan091-5 APPROVE WITH NON-MATERIAL FINDINGS). The records were added by #643 and #640. Four rows are `PARTIAL` in all, two of them superseded records; line 1172's count reads awkwardly (R2-N6).
6. **Stale-text sweep** (outside history lines 290 to 366). The remaining "0.9.1 (DRAFT) proposes" text sits in lines 1152 and 1154, before the appended supersession, and is kept as row history; acceptable. Row 37's "(proposed, **not authorized**)" stays on purpose and is explained in line 1171. In the EG3 assertion cell, "revision 0.9.1 DRAFT" is approved 0.9.1 text and is unchanged. Nothing else is stale.
7. **Integrity.** PASS, `VERIFIED`. Section 8 is byte-equal. The section 8.1 SHA-256 from the stated `sed` extraction at HEAD is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`. EG1, EG2 and EG4 to EG6 are byte-equal, and all 14 OD rows are byte-equal. Scan: 0 control bytes, CR, backspace, bidi, zero-width, NBSP, BOM or U+FFFD. All four linters exit 0. `gh pr checks 642`: 13 SKIPPED (draft), 0 failing. PR body: accurate except "17 insertions and 13 deletions" (actual +18/-14) and "they apply ... only if", which conditions all three answers, unlike the cell (R2-M1).

## Findings

| ID | Material? | Label | Where | Problem | Exact replacement text |
| --- | --- | --- | --- | --- | --- |
| R2-M1 | **Yes** | `VERIFIED` (EG3 Pass threshold, O60 item (5), history (d), PR body) | EG3 Result cell (line 1023), the sentence "Answers (2) and (3) add coverage that neither the Pass threshold nor O60 item (5) allows. They apply to the closure-head run only if ..." | Answer (1), "wrapped continuation lines count as named when the first line of the citation is named", is also wider than the threshold. The threshold says "a hit that row 37 does not name by file and line ... is not covered", and O60 item (5) says "listed in row 37 by file and line". Row 37 says nothing about continuation lines (`grep`: "continuation" appears only in the EG3 cell). The cell gives a route only for (2) and (3), so answer (1) has no stated condition and could be read as applying. History (d), the PR body and the owner's relayed decision make all three conditional. | Replace "Answers (2) and (3) add coverage that neither the Pass threshold nor O60 item (5) allows. They apply to the closure-head run only if the ledger row that approves 0.9.2 quotes each in the owner's own typed words and expressly supersedes O60 item (5) as to them; otherwise each such hit must be edited, covered by O55 or listed in row 37 by file and line" with `All three answers add coverage that neither the Pass threshold nor O60 item (5) allows (answer (1) covers a continuation line that row 37 does not name by its own file and line; answers (2) and (3) cover hits that row 37 does not list). Each applies to the closure-head run only if the ledger row that approves 0.9.2 quotes it in the owner's own typed words and expressly supersedes O60 item (5) as to it; otherwise each such hit must be edited, covered by O55 or listed in row 37 by file and line` |
| R2-N1 | No | `VERIFIED` | Line 1171, "authorizes section 15 row 37 as it reads at `324982e3` (... closure phase: every affected document ...)" | "As it reads" clashes with O60's closure phase, which differs from the row's own Closure-phase cell. The parenthesis explains this, but the lead-in is loose. | `authorizes section 15 row 37 for the items it lists at `324982e3`, with the temporary control and scope written there, on O60's terms (Severity Low; ...` (rest unchanged) |
| R2-N2 | No | `VERIFIED` (`AGENTS.md` §16, Governing Decisions) | EG3 Result, "not an owner authorization under `AGENTS.md` section 16 until recorded" | Recording does not turn relayed text into a section 16 authorization. A ledger row binds only under the Governing Decisions rule. | `not an owner authorization under `AGENTS.md` section 16, and binding only through a ledger row as stated below` |
| R2-N3 | No | `UNKNOWN` (relayed) | History (f), "which the owner left open on 2026-10-15" | A relayed owner fact with no label. | `which the owner left open on 2026-10-15 (relayed to the Builder; `UNKNOWN` to a repository reader)` |
| R2-N4 | No | `VERIFIED` (O60 item (4)) | Line 1168, "EG3 was set `PENDING` for revision 0.9.1 by O60" | Revision 0.9.1 set `PENDING` itself. O60 approved it and superseded O57's PASS for it. | `revision 0.9.1 set EG3 `PENDING`, which O60 approved, superseding O57's EG3 `PASS` for that revision` |
| R2-N5 | No | `VERIFIED` | Line 1168, "this draft does not treat EG3 as `PASS` under any revision" | The sentence is next to "EG1 to EG6 `PASS` in the text approved as revision 0.8.8", and O57 still binds for 0.8.8. | `this draft relies on no EG3 `PASS` of any earlier revision` |
| R2-N6 | No | `VERIFIED` (4 `PARTIAL` rows in section 16) | Line 1172, "Two rows are `PARTIAL`:" | The preceding sentence names two other `PARTIAL` rows, so four are `PARTIAL` in all. | `Two further rows are `PARTIAL` (four in all):` |
| R2-N7 | No | `VERIFIED` (`git diff --shortstat`) | PR body, Verification | "17 insertions and 13 deletions" is stale. | `18 insertions and 14 deletions` |

## Commands

- `git clone --no-checkout` (new clone `r2clone`); `git fetch origin docs/ac1-plan-0-9-2 main`; `git checkout FETCH_HEAD`; `git rev-parse`; `git log origin/main..HEAD`; `git diff --stat|--shortstat|--word-diff=plain origin/main...HEAD`
- `git rev-parse 324982e3:<plan> origin/main:<plan>` (equal blobs); `git log -1` on 354ff39e, 4ca9e487, 2757f393, de6065c8, 48b9efd5, a48f7f2c
- Python (`-I`): byte compares of section 15, section 8, EG1/2/4/5/6 and the OD rows; character scan; section 16 cell counts and Result tally; row 37 cell dump
- `sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`
- Ledger line 280 (O60) read in full; `grep` of "Head reviewed" and the verdicts in the ten review records
- `python -I scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`: all exit 0
- `gh pr view 642 --json headRefOid,isDraft,state,baseRefOid,body`; `gh pr checks 642 --json state`; `date -u`

## Limitations

- The owner's messages, the reading answers and the owner's decisions on round 1 are relayed and `UNKNOWN` to me. I checked only how the text labels them.
- I did not run the EG3 searches or judge `sops-age.md:150`.
- Reviewer identity is self-reported.

## Failure proof

R2-M1 was found by reading the text; no validator reads these lines (`VG-1`, and all four linters pass). The Pass threshold at line 1023 says a hit "that row 37 does not name by file and line ... is not covered". `grep -n continuation` finds the word only in the EG3 row, not in row 37. The Result cell's condition sentence starts "Answers (2) and (3) ... They apply ...". History (d) at line 365 says "the owner's three reading answers ... stay proposals that apply to the run only if ...".
