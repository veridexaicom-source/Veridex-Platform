# Tier 2 review 6 of AC-1 plan 0.8.9 (PR #630)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author) |
| Model (self-report) | `claude-opus-5-5` |
| Author of the change | `claude-sonnet-5-5` (different model; separate session; no coordination with the security reviewer) |
| Target identity | Draft PR #630, `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT` |
| Reviewed head commit | `22d4d13c9c96d26e76e944fa121bad068bce4933` |
| Base | `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` (plan 0.8.8 approved; ledger O49-O57) |
| Previous reviewed head | `01e49e77e829fd90dd3506658332d3c08023318b` (round 5) |
| Date | 2026-10-14, UTC window 14:49 to about 15:00 |
| Iteration | Independent-review iteration 6 of an authorized maximum of 6 |

## Verdict

**REQUEST CHANGES = `BLOCKED_REVIEW_CAP`** at head `22d4d13c9c96d26e76e944fa121bad068bce4933`.

Result: one material finding (T6-1). Six of the seven owner-listed corrections are closed. Correction 4 was applied word for word, but its last sentence ("Only the residuals covered by O55 and O56 are currently authorized") is contradicted by ledger row O56 and by the plan's own Closure Readiness block. Under the owner's instruction, the process stops. No further plan change or review is made without a new owner decision.

This review is not an owner approval, a ledger decision, a gate result or a closure verdict.

## Cap exception

The owner's authorization (interactive message, 2026-10-14), quoted verbatim:

> "I authorize a one-review increase of the independent-review cap for plan 0.8.9, from five iterations to six, solely to correct findings T5-1 and R5-1 and the remaining non-material accuracy issues reported in the round-5 reviews. Record this cap exception and quote this authorization in the round-6 review records. It does not reset the iteration count or authorize a seventh review."

And: "If either round-6 review reports a material finding, stop with `BLOCKED_REVIEW_CAP`, report every remaining finding, and make no further plan change or review attempt without another explicit owner decision."

This is independent-review iteration 6 of the authorized maximum six. It reports a material finding, so `BLOCKED_REVIEW_CAP` applies.

## Closure of the seven owner-listed corrections

| # | Correction | State | Evidence |
| --- | --- | --- | --- |
| 1 | Low/Info ratings stated accurately; "none rated it higher" gone | Closed | Row 36 and history (o) say `plan087-security-review-1` rated it Low (its line 32: "S5 \| Low (pre-existing)") and the five named records rated it Info (checked: `plan088-security-review-1` F-7 line 29, `-2` R2-4 line 37, `-3` R3-4 line 39, `plan089-security-review-1` line 40 and `-2` line 50, all Info). "none rated it higher" is absent from the plan and PR body. Full grep of all plan087/088/089 security records: no rating above Low. See T6-4 for one Low rating of a related instance that row 36 does not name |
| 2 | PR body uses VG-1; round-4 and round-5 records present | Closed (minor, T6-2) | Body uses `VG-1`; line 25 explains "called S5". `git diff --name-only origin/main...HEAD` lists all ten plan089 round 1-5 records. Line 9 still uses `S5` for the unrelated plan 0.8.3 finding (T6-2) |
| 3 | 0.8.8 sentence replaced exactly | Closed | Row 36 carries both sentences verbatim. O57 on `origin/main` says "It authorizes no section 15 residual" |
| 4 | "awaits a ledger row" replaced exactly | Applied verbatim, but see T6-1 | Both sentences present; "awaits" no longer in the plan. The second sentence is inaccurate |
| 5 | Row 36 values recorded as owner decisions, row not authorized | Closed | Severity Medium, Owner Repository owner, Expiry 2026-11-12, Closure phase `AGENT-CONTRACT-AC-2` with the stated scope and "does not authorize its implementation or approve its future plan"; each cell says "decision in the owner's interactive messages of 2026-10-14"; closure cell adds "these four values are decisions and do not authorize the row" |
| 6 | Brittle line references replaced | Closed | No "line 244", "line 654" or "lines 244" left. Every remaining added line reference is to an external file (`temporal-worker-service-plan.md` lines 306 and 12) |
| 7 | EG3 "O57 (approval of 0.8.8)" expanded | Closed | Now "O57 (the owner approved the text of 0.8.8 and O57 records that approval; O57 does not establish `Verified` maturity and authorizes no section 15 residual)" |

Other checks (all `VERIFIED`): section 8.1 SHA-256 at `origin/main` and head both `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`; section 15 rows 1-35 byte-identical, 36 rows, row 36 has six cells; no change to `AGENTS.md`, `CLAUDE.md`, `.claude`, `.github`, `scripts`, `tests`, the ledger or `lf-wording*.md`; Document Control `DRAFT` and `0.8.9`; section 16 has three `PARTIAL` rows and no `PENDING`; head commit changes only the plan (3 lines in, 3 out); `git diff --check` clean.

## Findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| T6-1 | **Yes** | VERIFIED | Section 15 row 36, Risk cell, last sentence; PR body line 10 ("only the residuals covered by O55 and O56 are currently authorized") | The sentence says the residuals covered by O55 and O56 are authorized. Ledger row O56 on `origin/main` says it "changes the expiry only: it does not authorize the residual". The plan's own Closure Readiness says "Ledger row O55 approves the line 306 exception and O56 re-dates the review-independence residual ...; neither authorizes the residual itself". So row 36 contradicts a binding ledger row and the plan itself. An owner or agent reading only row 36 or the PR body would treat the review-independence residual as authorized, and "authorized residuals" is a closure precondition in section 7.6. This is the same class as round 4's R4-1 (overstated authorization). The wording was dictated by the owner; the author applied it verbatim, so the fix is the owner's choice | Owner decides new wording, for example: "Only the line 306 residual is approved, by O55; O56 re-dates the review-independence residual and does not authorize it." Apply it to row 36 and the PR body, and make Closure Readiness agree on whether O55 approves the line 306 residual (O57 says it "stays approved only as O55 states") |
| T6-2 | No | VERIFIED | PR body line 9 | `S5` appears for the unrelated plan 0.8.3 finding ("the unrelated `S5` in the document control notes disambiguated"), not only to explain the rename | Optional: "the unrelated finding S5 of `plan083-security-review-1`" |
| T6-3 | No | VERIFIED | PR body line 44; PR title | "has not ... finalized O58" implies an O58 draft exists (no O58 on `origin/main`). Title still says "EG3 wording and evidence references" (round-5 R5-2) | Optional: drop "finalized O58"; update the title |
| T6-4 | No | VERIFIED | Row 36 Severity cell | `plan089-security-review-1` F-4 is rated Low and includes a VG-1 instance (a made-up evidence filename passes all four validators). Row 36 does not claim its list is complete, so it is not wrong; nothing rates the gap above Low | Optional: mention F-4 |
| T6-5 | No | VERIFIED | Row 36 Severity cell | `plan088-security-review-1` F-7 rates an invisible-character variant that its record calls "the same gap as S5"; it is not the cited-ID gap itself | None needed |

## Failure proof (attacks)

- Read row 36 alone against O55, O56 and O57 on `origin/main`: **failed the plan** (T6-1, O56 text).
- Read row 36 against Closure Readiness: **failed the plan** (direct contradiction).
- Read PR body alone: same T6-1 sentence; otherwise accurate.
- Read Approver cell and section 7.6 alone: no misreading found; 0.8.9 stated as DRAFT, not approved; O57 described as recording the owner's approval; `Verified` evidence is section 16, not O57.
- Grep of every plan087/088/089 security record for a rating of the gap: none above Low (held).
- Grep for brittle references to this plan's own lines: none (held).
- Validators: all pass; they cannot detect T6-1 (known gap VG-1).

## Commands

`date -u`; `git -C <wt> fetch|rev-parse|log|status|diff 01e49e77 22d4d13c|diff --stat|diff --name-only origin/main...HEAD|diff --check`; `git diff --stat origin/main HEAD -- AGENTS.md CLAUDE.md .claude scripts tests docs/evidence/gate-ledger.md lf-wording*.md .github` (empty); section 8.1 extraction command of section 8.1 at `origin/main` and `HEAD`; `git show origin/main:docs/evidence/gate-ledger.md | grep` O55-O58; grep of the review records; a scratch Python script for section 15/16 counts; `gh pr view 630 --json body,title`; `python scripts/check-agent-contract.py` (0); `check-build-phase-adapters.py --strict` (0); `lint-plan-template.py` (0) and `lint-plan-integrity.py` (0) on the plan; `lint-pr-governance.py --root <wt> <body>` (passed); `pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` (250 passed).

## Scope boundary and limitations

In scope: the plan diff since `01e49e77`, the seven owner-listed corrections, the protected-path and byte-identity checks, the PR body, and the listed validators and tests. Not in scope: the security pass (a separate review), live systems, and #628/#629 content. Limitations: model identity is self-reported; the owner's 2026-10-14 messages are known only as quoted in the task, not from the repository; the review did not edit, push or merge anything.

Next step: the owner decides the wording that replaces the T6-1 sentence (owner).
