# Tier 2 review 3: PR #642, plan AGENT-CONTRACT-PLAN 0.9.2 (DRAFT)

| Field | Value |
| --- | --- |
| Role | Review agent, Tier 2, adversarial, fresh review of the third head (not the author) |
| Model (self-report) | `claude-opus-5-5` (not authenticated). Author: Builder `claude-sonnet-5-5` (as relayed) |
| Head reviewed | `7e2c955a78920ae77536a820f2e0b41471d7927d` (branch `docs/ac1-plan-0-9-2` fetched by name into a new scratch clone `r3clone`; equals `gh pr view 642` headRefOid; PR OPEN, draft) |
| Base | `origin/main` = `de6065c8d137f177054093cc4d5f689c5d8ea054` (merge base) |
| Target identity | `docs/agent-contract-consolidation-plan.md` 0.9.1 -> 0.9.2 plus four added `plan092-*` records; net `git diff origin/main...HEAD` (5 files, +263/-14) |
| UTC window | 2026-10-15T15:49:53Z to 2026-10-15T15:56Z (`date -u`) |
| Independence | Different model from the Builder; own clone; no contact with other reviewers; not the owner. Read-only: nothing edited, pushed or merged; no cluster, credential or secret touched; only the four allowed validators run. Owner messages are relayed and `UNKNOWN` to me |

## Verdict

**REQUEST CHANGES.** One new material finding (R3-M1): the new wording "as recorded by a revision that sets this Result" makes the route to EG3 `PASS` circular with the closure-candidate-head definition. Every round-2 finding (R2-M1, R2-N1 to N7, L-A to L-E, I-A, I-B) is otherwise applied faithfully. Two non-material findings.

## Per-check results

1. **Round-2 findings applied.** PASS except as noted, `VERIFIED` (word diff). R2-M1 / L-A: the Result cell now says all three answers add coverage beyond the threshold and O60 item (5), with (1) explained, and gates each one ("quotes it ... expressly supersedes O60 item (5) as to it"). This is R2-M1's text word for word. R2-N1 (line 1171 "for the items it lists at `324982e3`, with the temporary control and scope written there"), R2-N2, R2-N3 / L-B, R2-N4, R2-N5, R2-N6 / L-C ("Four rows are `PARTIAL`", L-C text), L-D (history (c)), I-A (both Approver cells) and I-B ("as recorded by a revision that sets this Result") are applied. R2-N7: the PR body no longer gives counts. L-E is applied in a changed form ("in the EG3 row apart from its Result cell and in section 15"). The carve-out is needed and correct. But together with I-B it creates R3-M1.
2. **Closure-candidate-head wording.** FAIL (R3-M1). The A-only check is executable: a rename shows `R`, an edit shows `M`, and an empty diff passes when the run head equals the closure head. The byte-for-byte clause handles the Result cell changing. But the closure head is "the head proposing this Result", and "a later commit that only adds new files ... does not change it" implies that any commit editing the plan does change it. A revision that "sets this Result" after the run must edit the plan (Result cell, section 16 row for the run, history), so that revision becomes a new closure candidate head that the run was not made at, and the run must be repeated. That repeat in turn needs a later setting revision, and so on without end. The only exit is a head that sets `PASS` before the run exists. Such a head cannot record that run itself, and its section 16 cannot list the run record. The text therefore either never lets `PASS` take effect, or leaves "proposing" and "sets" to the reader. The approved assertion cell (0.9.1, byte-locked) uses the candidate-proposes, records-only-added model ("a later commit that only adds review records does not change it"). The fix below follows that model and does not touch the assertion cell.
3. **Section 16.** PASS, `VERIFIED` (Python tally). Exactly four rows have Result `PARTIAL`: the EG3 notes, the closure record candidate, closure-candidate-review-1, and #641 / pre-run. This matches the Evidence Manifest bullet. Every row has 14 cells. The new plan092 row has 14 cells and Result `FAIL` (8 other rows already use `FAIL`). Heads `1b02ce44` (a merge of `1dfb5979` and `de6065c8`) and `b0c8b709` are commits. Verdicts match the records: round 1 both REQUEST CHANGES (M1 row 37, M2 answers); round 2 security APPROVE WITH NON-MATERIAL FINDINGS and Tier 2 REQUEST CHANGES (R2-M1). The four in-repo records are byte-identical (`cmp`) to the scratchpad reports. History (h) is accurate.
4. **Authority.** PASS, `VERIFIED`. Status is `DRAFT` (both controls). Both Approver cells say "not approved, not reviewed at this head". The EG3 Result starts `PENDING` and the PASS is only "proposes ... in force only when". The relayed messages and answers are labelled relayed and `UNKNOWN`. No `PASS` or `Verified` is claimed as in force for 0.9.1 or 0.9.2. The O58 note ("no ledger row supersedes O58's approval, this draft relies on no EG3 `PASS` of any earlier revision") is consistent with O60, which is the last ledger row and does not touch O58. The approval wording matches O60: the second message approves and the third decides the closure phase. The closure-phase text at line 1171 is O60 item (2)'s wording.
5. **Integrity.** PASS, `VERIFIED`. Section 15 and section 8 are byte-equal to `origin/main`. The section 8.1 SHA-256 is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at HEAD and at `main`. EG1, EG2 and EG4 to EG6 and all 14 OD rows are byte-equal. EG3 differs (as intended). `AGENTS.md` and the ledger are unchanged. Byte scan: 0 control bytes, CR, backspace, Cf/Co, NBSP, BOM or U+FFFD. All four linters exit 0. `gh pr checks 642`: 13 SKIPPED (draft), 0 failing. The cited merges `354ff39e` (#639), `4ca9e487` (#641), `2757f393` (#640), `de6065c8` (#643) and `324982e3` (#638) are ancestors of `main` with matching subjects. PR body: accurate except one bullet (R3-N1).
6. **Stale-text sweep** (outside history lines 290 to 366). Nothing new is stale. Lines 1152 and 1154 keep "0.9.1 (DRAFT) proposes" as row history, followed by the O60 supersession. Row 37's "(proposed, **not authorized**)" is deliberate and is explained at line 1171. The EG3 Evidence cell's "0.9.1 (DRAFT) sets EG3 `PENDING`" must stay byte-locked by the new clause. Line 1172 "stays `PARTIAL` until the closure-head run is recorded" depends on R3-M1 (see R3-N2).

## Findings

| ID | Material? | Label | Where | Problem | Exact replacement text |
| --- | --- | --- | --- | --- | --- |
| R3-M1 | **Yes** | `VERIFIED` (EG3 Result cell text; EG3 assertion cell "a later commit that only adds review records does not change it"; git name-status semantics) | EG3 Result cell (line 1023): "(the head proposing this Result, at or after the owner-approved revision; ..." and "..., meets the threshold, as recorded by a revision that sets this Result;" | Circular. A revision that sets `PASS` after the run edits the plan, so it is a new closure candidate head that the run was not made at, and the run must be repeated, without end. A head that sets `PASS` before the run cannot record it. "Proposing" and "sets" are left to the reader. | Replace `(the head proposing this Result, at or after the owner-approved revision;` with `(the head whose EG3 Result cell reads `PASS` as a proposal, at or after the owner-approved revision;` and replace `, meets the threshold, as recorded by a revision that sets this Result;` with `, meets the threshold; the record of that run is added after the closure candidate head as a new file under `docs/evidence/agent-contract-ac-1/`, so it does not change that head, and the `PASS` proposed at that head is in force only from the commit that adds that record and only if the record shows the threshold met;` |
| R3-N1 | No | `VERIFIED` (`git diff --name-status`: 1 `M`, 4 `A`) | PR body, Verification, first bullet | It says "only `docs/agent-contract-consolidation-plan.md`" and then "One file, the plan plus four `plan092-*` review records". These contradict each other, and 5 files change. | `` `git diff --name-only origin/main...HEAD`: the plan file and four new `plan092-*` review records under `docs/evidence/agent-contract-ac-1/`; none under `.github/`. `` |
| R3-N2 | No | `VERIFIED` (follows from R3-M1) | Closure Readiness, Evidence Manifest bullet (line 1172): "which stays `PARTIAL` until the closure-head run is recorded" | Under the added-files-only model the plan cannot change this row's Result after the run without moving the closure head. | `which stays `PARTIAL` in this plan; the closure-head run record, added as a new file, is the evidence that replaces it for closure` |

## Commands

- `git clone --no-checkout` (new clone `r3clone`); `git fetch origin refs/heads/docs/ac1-plan-0-9-2:... refs/heads/main:...`; `git checkout origin/docs/ac1-plan-0-9-2`; `git log origin/main..HEAD`; `git diff --stat|--shortstat|--name-status|-U0 --word-diff=plain origin/main...HEAD`
- O60 read in full (`grep '^| O60 ' docs/evidence/gate-ledger.md`); it is the last decision row
- `git show <rev>:<plan> | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for HEAD and `origin/main`
- Python (`-I`): byte compares of section 15, section 8, EG1 to EG6 and the OD rows; byte and character scan; section 16 cell count and Result tally
- `cmp` of the four records against the scratchpad reports; grep of the head and verdict in each; `git log -1`, `git merge-base --is-ancestor`, `git cat-file -t` for the cited commits
- `python -I scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`: all exit 0
- `gh pr view 642 --json headRefOid,isDraft,state,baseRefOid,body`; `gh pr checks 642 --json state,name`; `date -u`

## Limitations

- The owner's messages, the reading answers and the review-cap exception are relayed and `UNKNOWN` to me. I checked only how the text labels and gates them.
- I did not run the EG3 Pass-threshold searches. I did not judge `sops-age.md:150`.
- I did not re-check the `o60-*`, `l2-pr641-*` and `plan091-*-5` row facts (verified in round 2; unchanged by this delta).
- Reviewer identity is self-reported.

## Failure proof

The validators do not read the Result-cell logic (`VG-1`); all four exit 0 at this head. R3-M1 comes from reading the text. The Result cell defines the closure candidate head as "the head proposing this Result" and says that only an added-files-only commit leaves it unchanged. The same cell requires the threshold to be met "as recorded by a revision that sets this Result". A plan edit after the run shows as `M docs/agent-contract-consolidation-plan.md` in `git diff --name-status <run head> <that revision>`, so it fails the stated check.
