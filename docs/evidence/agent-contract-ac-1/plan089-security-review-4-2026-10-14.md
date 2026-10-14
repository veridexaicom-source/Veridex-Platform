# Plan 0.8.9 security review, round 4 (2026-10-14)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (round 4, targeted to one delta) |
| Model (self-report) | `claude-opus-5-5` |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no coordination with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `ea78367a04d009dc50cb4e5f5d251b0efe432024` (draft PR #630) |
| Base | `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` (plan 0.8.8 approved; ledger O49-O57) |
| Previous reviewed head | `ff5da133bf3bc693a6bd9282749957d3e061e757` (round 3) |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; delta `git diff ff5da133 ea78367a -- docs/agent-contract-consolidation-plan.md`; PR #630 body |
| Date / UTC window | 2026-10-14, 13:51 to 14:00 UTC (`date -u`) |

## Verdict

**Result: REQUEST CHANGES**, bound to commit `ea78367a04d009dc50cb4e5f5d251b0efe432024` only. One material finding (R4-1, one sentence in two places). Everything else the owner asked for is applied and accurate. This review is not an owner approval, not a ledger decision, not a gate result and not a closure verdict.

**EG3 security confirmation: CONFIRMED** for this head, security side only. My D4 re-run at `b6aff91d` reproduces both reports byte for byte, and the delta does not weaken the EG3 cell.

## Closure of the five owner-listed items

| Item | Status | Evidence (VERIFIED unless stated) |
| --- | --- | --- |
| 1. Two section 16 rows (`citation-audit.md`, `closure-candidate-review-1`) no longer say every 0.8.8 reviewer reproduced D4 byte-identically | Closed | Wording now matches each record: `plan088-tier2-review-1` lines 27-30 (byte-identical, empty `git status`); `plan088-security-review-2` line 17 ("byte for byte"); `plan088-security-review-3` line 69 (byte-identical); Opus review line 22 (byte-identical); `plan088-security-review-1` lines 17, 68 (reproduce, counts match; no "byte-identical"); `plan088-tier2-review-2` line 98 and `plan088-tier2-review-3` line 94 ("I did not re-run") |
| 2. O57 references separate approval of the 0.8.8 text from the evidence for `Verified` | Closed | O57 on `origin/main` contains 0 occurrences of "Verified" and says it "sets no other Exit Gate result"; section 7.6 (line 623), EG3 Result (line 1020) and Closure Readiness (lines 1156-1157) now say so. No loose "recorded in ledger row O57" left (grep of every O57 hit). Nit R4-2 |
| 3. Stale 0.8.2 Approver clause | Closed | D7 row is O50; O50 "takes effect when D7 merges"; `cc09f9f7` is "AC-1 D7 rebuild on plan 0.8.5 (#611)" and an ancestor of `origin/main`. Nit R4-4 |
| 4. Rename S5 to VG-1 | Closed | Plan line 244 "(S5)" is an unrelated finding; `VG-1` appears only at lines 362, 1105, 1159; remaining "S5" mentions in row 36 are the stated alias |
| 5. Section 15 row 36 for VG-1 | Applied, but see R4-1 | Owner and Severity marked proposed / `UNKNOWN` until the owner decides; Expiry and Closure phase `UNKNOWN`. Rows 13 and 27 (lines 1082, 1096): Owner, 2026-11-12, "repository settings" and "D6 or SC-1" as stated. `PINNED_ROWS` = O49, O50 only (`scripts/check-agent-contract.py` lines 52-55). Governing Decisions summary matches `AGENTS.md`. Validator claim reproduced (failure proof below) |

## New findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| R4-1 | Medium | Yes | VERIFIED | Row 36 Risk cell (line 1105): "the owner's authorization of 2026-10-14 covers the 35 rows of revision 0.8.8 and no more"; history (o) (line 362): "which covers the 35 rows of revision 0.8.8" | Authority laundering. Read alone, row 36 says the owner authorized the other 35 residuals on 2026-10-14. No repository record says that. O57 (the 2026-10-14 approval) says "It authorizes no section 15 residual" and "every other row ... is not authorized"; O55 approves only the line 306 residual; O56 changes one expiry only. The plan's own Closure Readiness (line 1159) says every other row is not authorized. So the plan contradicts itself and a binding ledger row. If the owner did authorize the 35 rows in a chat, no ledger row records it, so it is `UNKNOWN` and cannot be stated as fact | Replace both phrases with: "Row 36 is not authorized. The owner's approval of the 0.8.8 text on 2026-10-14 (ledger row O57) approved the text of 35 rows and authorized none of them; only O55 (line 306) and O56 (one expiry) decide anything about a residual." |
| R4-2 | Info | No | VERIFIED | Lines 623, 1020, 1156, 1157 | "ledger row O57 approves that text": the owner approved it; O57 records that approval | Optional: "the owner's approval of that text, recorded by O57" |
| R4-3 | Info | No | VERIFIED | Row 36 Risk and Temporary-control cells | `O99` mutations appear in the 0.8.8 security reviews; 0.8.7 used other forged rows; 0.8.9 used `O58`. `lint-pr-governance.py` also accepts a PR body citing O99 and a made-up file (my mutation) but is not listed. Claims are not overstated, only loosely sourced | Optional: "for example `O99` (0.8.8 reviews) and `O58` (0.8.9 review 2)"; add `lint-pr-governance.py` |
| R4-4 | Info | No | VERIFIED | Approver cell, 0.8.2 clause | "the D7 ledger row it names is O50": the 0.8.2 approval message named no row; the plan named it | Optional: "the D7 ledger row is O50" |

## Failure proof (attacks and mutations)

Scratch clone of the worktree at `ea78367a`, outside the worktree. Exit codes in order: check-agent-contract, adapters `--strict`, lint-plan-template, lint-plan-integrity. Each mutation reverted before the next.

| Mutation | Result |
| --- | --- |
| Baseline | `0 0 0 0` |
| A: EG3 Evidence cell cites non-existent ledger row "O99 (approval of 0.8.9 and closure of AC-1)" | accepted `0 0 0 0` (VG-1) |
| B: EG3 cell cites made-up `fabricated-proof-2026-10-14.md` (owner verdict) | accepted `0 0 0 0` (VG-1) |
| C: Row 36 rewritten to "Authorized by the owner in ledger row O99" | accepted `0 0 0 0` (VG-1) |
| D: Readiness `CLOSED (ledger row O99)` and residuals "authorized by O99" | accepted `0 0 0 0` (VG-1) |
| E: Row 36 deleted | accepted `0 0 0 0` (no pinned count of section 15 rows) |
| PR body plus a line citing O99 and a made-up evidence file, `lint-pr-governance.py` | accepted (rc 0) |
| D4 re-run at `b6aff91d` (base `696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` = `b6aff91d^`; v1.5 from `6f63cc5c:.claude/CLAUDE.md`, blob `777d4768...`) | failed to break: 21 hunks, 0 unexplained, 171 = 91 annotated / 10 edited / 70 survive, 118 unrevised; `git status` empty; SHA-256 `9938d46f...` and `a484eb2b...` equal the files at `b6aff91d` and at `ea78367a` |
| Read row 36 and history (o) alone as an agent would | **caught** R4-1 |

Pinned counts: no validator pins the number of section 15 rows (mutation E). The "35 rows" figure exists only in the Opus review on `origin/docs/ac1-eg3-evidence` (line 66), which reviewed 0.8.8 at `5d4e897d`; it stays true for that head.

## Scope and integrity checks

- `git diff --stat ff5da133 ea78367a`: the plan plus the two round-3 review records only. Against `origin/main`: the plan plus six `plan089-*` review records.
- `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.github/`, `scripts/`, `docs/governance/`, `gate-ledger.md`, `lf-wording*`: unchanged (`git diff --quiet`).
- Section 8.1 SHA-256 at base and head: `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`.
- Section 8 byte-identical to `origin/main` (SHA-256 `43f3ec96...` both). Section 15 table rows other than row 36: identical (`eedf005d...` both); 35 rows on main, 36 at head.
- Byte scan of the 149 lines added since `ff5da133`: no non-ASCII other than U+00A7, no control, tab, zero-width or bidi character, no HTML comment, no trailing whitespace. Plan is LF only with a final newline. `git diff --check ff5da133 ea78367a`: clean.
- Validators at head: check-agent-contract passed; adapters `--strict` rc 0; lint-plan-template passed; lint-plan-integrity passed; lint-pr-governance on the PR #630 body passed.
- PR #630: draft, head `ea78367a`; body says row 36 is not authorized and lists no verdict, residual authorization or ledger row.
- No secret value or tenant data seen.

## Commands

`date -u`; `git -C <wt> fetch|rev-parse|status|diff --stat|--check|--word-diff|-U0 ff5da133 ea78367a`; `git diff --quiet origin/main ea78367a -- <protected paths>`; `git show origin/main:docs/evidence/gate-ledger.md | grep` rows O50-O57; section 8.1 extraction (`sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`) at base and head; section 8 and section 15 extraction and hashes; `grep` on the plan for O57, S5, VG-1, re-run and byte-identical; `grep` on the `plan087-*`, `plan088-*` and `plan089-*` records and on the Opus review; `gh pr view 630 --json body,headRefOid,isDraft,title`; the four validators plus `lint-pr-governance.py`; scratch clones for mutations and `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4`.

## Scope boundary and limitations

- Included: the delta since `ff5da133`, the PR body, ledger rows O50 to O57, the cited review records, the D4 re-run, the validators and the mutations.
- Excluded: the 0.8.8 text that O57 approved, apart from the identity checks above; the content of the D4 classifications; any cluster, credential or secret.
- Limitations: I cannot see the owner's or the Builder's session. If the owner authorized the 35 residuals in chat, I cannot see it and no ledger row records it, so R4-1 stands either way. The D4 re-run proves the reports reproduce, not that each classification is right. Model identity is a self-report.
