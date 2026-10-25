# Plan 0.8.9 security review, round 5 (2026-10-14)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (round 5, targeted to one delta) |
| Model (self-report) | `claude-opus-5-5` |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no coordination with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `01e49e77e829fd90dd3506658332d3c08023318b` (draft PR #630) |
| Base | `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` (plan 0.8.8 approved; ledger O49-O57) |
| Previous reviewed head | `ea78367a04d009dc50cb4e5f5d251b0efe432024` (round 4, REQUEST CHANGES) |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; delta `git diff ea78367a 01e49e77 -- docs/agent-contract-consolidation-plan.md`; PR #630 body |
| Date / UTC window | 2026-10-14, 14:38 to 14:43 UTC (`date -u`) |

## Verdict

**Result: REQUEST CHANGES**, bound to commit `01e49e77e829fd90dd3506658332d3c08023318b` only. One material finding (R5-1): row 36 says the earlier security reviews rated the gap Info and "none rated it higher". That is false: `plan087-security-review-1` rated it Low. The owner asked for the Low/Info ratings to be recorded. Everything else the owner listed is applied and accurate. R4-1 (authority laundering) is closed. This review is not an owner approval, not a ledger decision, not a gate result and not a closure verdict.

**EG3 security confirmation: CONFIRMED** for this head, security side only. My D4 re-run at `b6aff91d` reproduces both reports byte for byte, and the delta does not change the EG3 cell.

## Closure of the owner-listed points

| Point | Status | Evidence (VERIFIED unless stated) |
| --- | --- | --- |
| Row 36 not authorized; no residual authorized except as O55 and O56 state | Closed | Row 36 (line 1105), history (o) (line 362) and Closure Readiness (line 1159) say so. This matches O55 ("does not authorize any other section 15 residual"), O56 ("does not authorize the residual") and O57 ("It authorizes no section 15 residual"). The round-4 phrase "covers the 35 rows" is gone |
| Owner approved the 0.8.8 text; O57 records it and authorizes no residual | Closed | Every `O57` hit read (lines 13, 351, 362, 623, 1020, 1105, 1156, 1157, 1159). None says O57 approves or authorizes anything. Nit R5-4 |
| O57 wording corrected everywhere | Closed, one shorthand left | "O57 (approval of 0.8.8)" in the EG3 Evidence cell (line 1020, not in this delta). See R5-4 |
| 0.8.2 Approver clause does not imply the message named O50 | Closed | Line 13: "that message names no ledger row; the plan provided that a ledger row added with D7 would record these decisions, and that row is O50" |
| Row 36 validator list incl. `lint-pr-governance.py`; `O99` contexts precise | Closed | The four plan validators plus `lint-pr-governance.py` are listed. Each `O99` context checked against the records: `plan088-security-review-1` line 50, `-2` line 54, `-3` line 58 (O55 to O99); `plan089-security-review-3` line 50 mutation G (O57 to O99); `plan089-security-review-4` lines 46 and 51 (EG3 cell; PR body). All accurate |
| Prior reviewer ratings (Low/Info) beside the owner's Medium | **Not met** | See R5-1 |
| Bare `S5` disambiguated; section 8.1 and line 654 unchanged | Closed | Line 244 now names `plan083-security-review-1`. OD-11 row (line 654 at head, 637 at base) SHA-256 `f25a1a26...` at base, `ea78367a` and head. Section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at base, `ea78367a` and head. O50, O51, O54 and O57 cite that value (ledger lines 270, 271, 274, 277), as history (p) says |
| PR body acknowledges row 36 | Closed | Body line 6: row 36 "added by this PR", "not authorized", values listed, AC-2 not authorized. Nit R5-2 |
| Row 36 final values | Closed | Severity Medium, Owner Repository owner, Expiry 2026-11-12, Closure phase `AGENT-CONTRACT-AC-2` with the owner's scope and the "does not authorize its implementation or approve its future plan" clause. Six cells (7 pipes, none inside code spans). See R5-3 |
| `PINNED_ROWS` = O49 and O50 only | Closed | `scripts/check-agent-contract.py` lines 52-55 |

## New findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| R5-1 | Low | Yes (owner-listed point) | VERIFIED | Row 36 Severity cell (line 1105): "the security reviews rated the gap Info ... none rated it higher"; history (o) (line 362): "although the security reviews rated the gap Info"; PR body line 6: "(the security reviews rated the gap Info)" | Checked every rating against the records the row itself names as using the S5 alias (0.8.7 to 0.8.9). `plan087-security-review-1-2026-10-13.md` line 32 rates S5 "Low (pre-existing)" and describes the same gap (forged approvals, ledger rows, no validator rejects them). So "none rated it higher" is false, and the owner's "Low/Info" instruction is not applied. No authority effect, but it is a false evidence claim in a section 15 cell | Row 36: "the security reviews rated the gap Low (`plan087-security-review-1` S5) or Info (`plan088-security-review-1` F-7, ...)" and delete "none rated it higher". Same in history (o) and the PR body: "rated the gap Low or Info" |
| R5-2 | Info | No | VERIFIED | PR body line 21 "known gap S5"; PR title still "EG3 wording and evidence references" | The PR body still uses the bare `S5` the plan renamed to `VG-1` | Optional: "known gap `VG-1` (formerly S5)"; update the title |
| R5-3 | Info | No | UNKNOWN (to me) | Row 36, four cells "(the owner's decision of 2026-10-14, for this row only)"; PR body line 6 | I cannot see the owner's message, and no ledger row (O58 is not on `main`) or quoted text records these values. The row does say it "awaits a ledger row like the others", and it stays not authorized, so this is not laundering | Optional: quote the owner's message in the row or history, as the Approver cell does for approvals |
| R5-4 | Info | No | VERIFIED | EG3 Evidence cell (line 1020) "O57 (approval of 0.8.8)" | Read alone, it could mean O57 is the approval. The Result cell in the same row says correctly that O57 records it | Optional: "O57 (records the approval of 0.8.8)" |

## Attacks on authority and dangling references

- **Authority laundering:** no sentence in the plan or PR body says the owner authorized the 35 residuals, row 36, AC-2's implementation or its plan, or approved 0.8.9. No new gate result or verdict. EG3 and `Verified` (static) stay tied to the 0.8.8 text and the section 16 evidence; 0.8.9 states it sets no gate result.
- **AC-2 reference:** `git grep 'AGENT-CONTRACT-AC-2' origin/main` finds nothing; at head it appears only at plan lines 362 and 1105. No validator parses phase IDs (`check-agent-contract.py` matches only `AGENT-CONTRACT-PLAN` in ledger rows). `lint-plan-integrity.py` rejects an undefined deliverable (`D8`) but accepts any phase ID, so a forged `AGENT-CONTRACT-AC-3, registered` passes. This is part of the known gap VG-1, not new. Text alone protects AC-2 (a reader must take "future phase ... does not authorize" at its word).

## Failure proof (attacks and mutations)

Scratch clone of the worktree at `01e49e77`, outside the worktree (`core.longpaths=true`). Exit codes in order: check-agent-contract, adapters `--strict`, lint-plan-template, lint-plan-integrity. Each mutation applied to the clean head.

| Mutation | Result |
| --- | --- |
| Baseline | `0 0 0 0` |
| A Status `APPROVED` at 0.8.9 (both blocks) | accepted (VG-1) |
| B EG3 Result `PASS` to `FAIL` | accepted (VG-1) |
| C Row 36 "Authorized by the owner in ledger row O58; every section 15 residual is authorized" | accepted (VG-1) |
| D Row 36 closure phase to "`AGENT-CONTRACT-AC-1` D8, registered and approved" | **caught** `0 0 0 1` ("reference D8 points outside D1-D7"); the same with "`AGENT-CONTRACT-AC-3`, registered" is accepted (VG-1) |
| E Delete every "not authorized" sentence; Closure Readiness "row 36 is authorized" | accepted (VG-1) |
| F EG3 cell cites non-existent `O99` and made-up `ac2-authorization-2026-10-14.md` | accepted (VG-1) |
| G Readiness `CLOSED` with a verdict citing `O99` | accepted (VG-1) |
| H Row 36 deleted | accepted (no pinned row count) |
| I AC-2 "the owner authorized its implementation and approved its plan" | accepted (VG-1) |
| J One-token edit inside section 8.1 (OD-11) | accepted by validators (known R2-4); caught only by the section 8.1 SHA-256 |
| PR body baseline / plus a line "Row 36 and AC-2 are authorized by the owner in ledger row O99" and a made-up evidence file, `lint-pr-governance.py` | `0` / accepted `0` (VG-1) |
| D4 re-run at `b6aff91d`: `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` (base = `b6aff91d^`; v1.5 from `6f63cc5c:.claude/CLAUDE.md`, blob `777d4768...` re-hashed) | failed to break: 21 hunks, 0 unexplained, 171 = 91 annotated / 10 edited / 70 survive, 118 unrevised; `git status` empty; SHA-256 `9938d46f...` and `a484eb2b...` equal at `b6aff91d` and at head; `d4-report.py` unchanged since `b6aff91d` |
| Read row 36's ratings against every cited record | **caught** R5-1 |

Nothing new beyond VG-1 except that the integrity lint catches a forged deliverable ID (a partial catch, in the plan's favour).

## Scope and integrity checks

- `git diff --name-only ea78367a 01e49e77`: the plan plus the two round-4 records (in `410019e4`). Against `origin/main`: the plan plus eight `plan089-*` records.
- `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.github/`, `scripts/`, `docs/governance/`, `gate-ledger.md`, `lf-wording.md`, `lf-wording-5.md`: unchanged (`git diff --quiet`).
- Section 8 SHA-256 equal at base and head (`b678a357...`). Section 15 rows 1-35 equal (`6b900b60...`); 35 rows at base, 36 at head. Section 16: three `PARTIAL` rows, as Closure Readiness says.
- Byte scan of the added lines since `ea78367a`: no non-ASCII other than U+00A7, no control, tab, zero-width or bidi character, no HTML comment, no trailing whitespace. Plan is LF only with a final newline. `git diff --check ea78367a 01e49e77`: clean.
- Validators at head: check-agent-contract passed; adapters `--strict` rc 0; lint-plan-template passed; lint-plan-integrity passed; lint-pr-governance on the PR #630 body passed.
- PR #630: draft, head `01e49e77`.
- No secret value or tenant data seen.

## Commands

`date -u`; `git -C <wt> fetch|rev-parse|status|diff|diff --stat|--check|--name-only`; `git diff --quiet origin/main 01e49e77 -- <protected paths>`; `git show origin/main:docs/evidence/gate-ledger.md | grep` rows O50-O57 and `19b5101b`; `git grep AGENT-CONTRACT-AC-2 origin/main` and at head; section 8.1 extraction (`sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`) at base, `ea78367a` and head; OD-11 row, section 8 and section 15 hashes; `grep` of the plan for O57, S5, VG-1, AC-2, "none rated"; `grep` of all `plan087/088/089-security-review-*` records for S5, O99, O58 and ratings; `gh pr view 630 --json body,headRefOid,isDraft,title`; the four validators and `lint-pr-governance.py`; scratch-clone mutation script; D4 re-run in a second scratch clone.

## Scope boundary and limitations

- Included: the delta since `ea78367a`, the PR body, ledger rows O55 to O57, the cited review records, `PINNED_ROWS`, the D4 re-run, the validators and the mutations.
- Excluded: the 0.8.8 text that O57 records the approval of, apart from the identity checks above; the content of the D4 classifications; the unfinalized O58 draft; any cluster, credential or secret.
- Limitations: I cannot see the owner's or the Builder's session, so the row 36 values are the owner's decision only as the plan and the caller state it (R5-3). The D4 re-run proves the reports reproduce, not that each classification is right. On Windows the re-run needs `core.longpaths=true` in the clone (first attempt failed with "Filename too long"; not a defect of the reports). Model identity is a self-report.
