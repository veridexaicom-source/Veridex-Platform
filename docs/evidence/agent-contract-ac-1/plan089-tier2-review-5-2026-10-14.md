# AC-1 plan 0.8.9: Tier 2 review 5 (targeted delta)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author) |
| Model | claude-opus-5-5 (self-report) |
| Independence | Different model from the author (claude-sonnet-5-5); separate session; no coordination with other reviewers |
| Target identity | Draft PR #630, `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT` |
| Reviewed commit | `01e49e77e829fd90dd3506658332d3c08023318b` (PR head at review time; GitHub draft) |
| Base | `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` (plan 0.8.8 approved; ledger O49 to O57) |
| Delta reviewed | `git diff ea78367a 01e49e77 -- docs/agent-contract-consolidation-plan.md` (8 lines changed; same as `410019e4..01e49e77`) |
| Date | 2026-10-14, UTC window 14:38 to 14:42 (`date -u`) |

## Verdict

**result: REQUEST CHANGES**, bound to commit `01e49e77e829fd90dd3506658332d3c08023318b` only.

One material finding (T5-1): owner point 5 is not applied. Row 36, history clause (o) and the PR body say the security reviews rated the gap Info and "none rated it higher". `plan087-security-review-1` rated it **Low**. Everything else on the owner's list is closed. This review is not an owner approval, a ledger decision, a gate result or a closure verdict.

## Closure of the eight owner-listed points

| # | Point | Status | Evidence (`VERIFIED` unless stated) |
| --- | --- | --- | --- |
| 1 | Row 36 not authorized; no residual authorized except as O55/O56 state; owner approved the 0.8.8 text and O57 records it without authorizing residuals | Closed | Row 36 Risk cell, Closure Readiness line 1159, history (o). Matches O55 ("does not authorize any other section 15 residual"), O56 ("does not authorize the residual") and O57 ("It authorizes no section 15 residual") on `origin/main` |
| 2 | "Owner approved, O57 records" | Closed | `grep O57`: lines 13, 351, 362, 623, 1020, 1105, 1156, 1157, 1159. No line says O57 approves. Lines 351 and 1020 were not in this delta and already used "recorded"/"records" |
| 3 | 0.8.2 Approver clause | Closed | Now: "that message names no ledger row); the plan provided that a ledger row added with D7 would record these decisions, and that row is O50". O50's Decided-by cell confirms O50 was named in the 2026-10-13 message, not the 0.8.2 one |
| 4 | Validator list and `O99` sourcing | Closed | `lint-pr-governance.py` listed. `O99` for `O55`: `plan088-security-review-1` line 50, `-2` line 54, `-3` line 58. `O57` to `O99`: `plan089-security-review-3` line 50 (mutation G). EG3 cell `O99` and PR body: `plan089-security-review-4` lines 46 and 51 |
| 5 | Prior ratings Low or Info; owner set Medium | **Open (T5-1)** | The five named locations are Info: `plan088-sec-1` F-7 line 29, `-2` R2-4 line 37, `-3` R3-4 line 39, `plan089-sec-1` line 40, `-2` line 50. But `plan087-security-review-1` line 32 rates S5 "Low (pre-existing)". The row says "none rated it higher" |
| 6 | Bare `S5` at 244 and 654 | Closed | Line 244 now cites "finding S5 of `plan083-security-review-1-2026-10-12.md`" (that file line 21: S5, low, LF-19). Line 654 (OD-11) is byte-identical to `origin/main` line 637 (`cmp`). Section 8.1 SHA-256 is `19b5101b…2eec2853` at `origin/main`, `ea78367a` and `01e49e77`. History (p) explains 654 |
| 7 | PR body acknowledges row 36 | Closed, with T5-2 | Body bullet "Section 15 row 36 (`VG-1`) is added by this PR", not authorized, owner values listed |
| 8 | Row 36 owner values | Closed | Medium; Repository owner; 2026-11-12; `AGENT-CONTRACT-AC-2`, a future phase to be registered and planned under `docs/plan-and-phase-standard.md`, scope limited to `VG-1` referential-integrity checks for cited ledger-row IDs and evidence files, and "naming it here does not authorize its implementation or approve its future plan". `git grep AGENT-CONTRACT-AC-2 origin/main`: no hit (only NIST control `AC-2` in an unrelated mapping file). Whether the owner gave these values is `UNKNOWN` to me (see limitations) |

Other checks: section 15 rows 1 to 35 byte-identical to `origin/main` and in order; row 36 has six cells (header six). No change to `AGENTS.md`, `.claude/`, `scripts/`, `tests/`, the ledger or `lf-wording*` (`git diff --stat origin/main 01e49e77` empty). No EG or OD row changed in the delta. Both Document Control blocks: `DRAFT`, `0.8.9`. Three `PARTIAL` rows. `git diff --check` clean. History (n), (o), (p) match the row except T5-1. D6 (#613) is merged (`8918c64d`); `PINNED_ROWS` is O49 and O50 only (script lines 52 to 55); SC-1 appears only in this plan on `main`, so "not yet registered" holds. No statement says the owner authorized the 35 rows.

## Findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| T5-1 | **Yes** | VERIFIED | Row 36 Severity cell ("the security reviews rated the gap Info … none rated it higher"); history (o) ("although the security reviews rated the gap Info"); PR body ("the security reviews rated the gap Info") | False. `plan087-security-review-1-2026-10-13.md` line 32: "S5 \| Low (pre-existing)". The row itself says S5 is the name used in the 0.8.7 to 0.8.9 records, so that record is in scope. Round-4 T4-2 cited that exact line, and the owner asked for "Low or Info". An owner reading only row 36 would think no reviewer rated it above Info | Severity cell: "the security reviews rated the gap Low (`plan087-security-review-1` S5) or Info (…the five listed…)"; drop "none rated it higher". Same in (o) and the PR body |
| T5-2 | No | VERIFIED | PR body, Verification ("known gap S5") and Files ("once recorded, those of round 4") | Bare `S5` left (round-4 T4-5 asked for "`VG-1` (formerly S5)"); round-4 records are already in the PR | Update both phrases |
| T5-3 | No | VERIFIED | Row 36 Risk cell | "The owner approved the text of revision 0.8.8, including its 35 residual rows" is true, but a quick reader could take "approved … rows" as approving the residuals; the next clause corrects it. "awaits a ledger row like the others" is loose: line 306 already has O55 | "approved the text of revision 0.8.8, which contains 35 residual rows, and authorized none of them by that approval"; "like the other unauthorized rows" |
| T5-4 | No | VERIFIED | Row 36, history (n) | "cited at lines 244 and 654" uses line numbers that shift with any edit above them | Optional: "in the 0.8.3/0.8.4 history entry and the OD-11 row of section 8.1" |

## Failure proof (what I attacked)

| Attack | Result |
| --- | --- |
| Does any review record rate VG-1/S5 above Info? | **Failed the plan**: `plan087-security-review-1` line 32 says Low (T5-1) |
| Does any plan line still say O57 approves? | Held: none |
| Was line 654 or section 8.1 touched? | Held: byte-identical; hash unchanged at base and head |
| Do rows 1 to 35 differ from `main`? | Held: identical |
| Does `AGENT-CONTRACT-AC-2` collide with anything on `main`? | Held: no hit |
| Does any cited `O99` mutation location not exist? | Held: all five found at the stated records |
| Does any wording now say the owner authorized the 35 rows? | Held, with the nit T5-3 |
| Validators | All pass at this head, so they prove format only (they cannot see T5-1; that is VG-1 itself) |

## Commands

`date -u`; `git -C <wt> fetch|rev-parse|log|status`; `git diff --stat|--word-diff ea78367a 01e49e77`; `git diff --stat origin/main 01e49e77 -- AGENTS.md .claude scripts tests docs/evidence/gate-ledger.md lf-wording*` (empty); `git diff --check origin/main 01e49e77` (clean); `git show origin/main:docs/evidence/gate-ledger.md | grep` rows O50 to O57; `grep` of S5/F-7/R2-4/R3-4/O99/Low/Info in the `plan087-*`, `plan088-*`, `plan089-*` records and `plan083-security-review-1`; section 8.1 extraction (`sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`) at `origin/main`, `ea78367a`, `01e49e77`; `cmp` of the OD-11 line (base 637, head 654); Python comparison of section 15 rows and cell count; `git grep AGENT-CONTRACT-AC-2 origin/main`; `gh pr view 613` and `630`; `python scripts/check-agent-contract.py` (pass); `check-build-phase-adapters.py --strict` (PASS); `lint-plan-template.py` and `lint-plan-integrity.py` on the plan (pass); `lint-pr-governance.py --root <wt> <PR body>` (pass); `pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` (250 passed).

## Scope boundary and limitations

- In scope: the plan delta `ea78367a..01e49e77`, its consistency with the whole file, the ledger rows O55 to O57, the cited review records and the PR body. Not in scope: the security-specialist pass, the closure candidate, #629, any cluster or credential.
- Limitation: I cannot see the owner's session. That the owner set row 36's values on 2026-10-14 is `UNKNOWN` to me; no ledger row records it, and the row says it awaits one. The validators do not read the text checked here, so their passes prove format only. This verdict is stale for any later head, except a commit that only adds review records, which the next reviewer must confirm by diff.

Next step: the Builder fixes T5-1 (and optionally T5-2 to T5-4) in row 36, history (o) and the PR body, then asks for a fresh review of the new head.
