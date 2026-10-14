# Plan 0.8.9 security review, round 7 (2026-10-14)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (independent-review iteration 7, the final authorized one) |
| Model (self-report) | `claude-opus-5-5` |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no coordination with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `8844ecb314afba7adb0808ffac5f07dbcf19393e` (draft PR #630) |
| Base | `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` (plan 0.8.8 approved; ledger O49-O57) |
| Previous reviewed head | `22d4d13c9c96d26e76e944fa121bad068bce4933` (round 6, `BLOCKED_REVIEW_CAP` on T6-1 / R6-1; records committed in `f8034900`) |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; delta `git diff f8034900 8844ecb3 -- docs/agent-contract-consolidation-plan.md` (5 lines: Approver cell, history (a), history (h)/(o)/(q), section 15 row 36, Closure Readiness); PR #630 body and title |
| Date / UTC window | 2026-10-14, 15:08 to 15:13 UTC (`date -u`) |

## Cap exception

This is independent-review iteration 7 of the authorized maximum seven. It is the same iteration 7 as a first attempt that failed on an API rate limit and left no record; it is not an eighth. The owner's authorization, as relayed to me by the launching agent (I cannot see the owner's session), reads verbatim:

> "I authorize one final increase of the independent-review cap for plan 0.8.9, from six iterations to seven, solely to correct T6-1/R6-1 and the remaining round-6 non-material accuracy findings. Record and quote this authorization in both round-7 review records. It does not reset the count or authorize an eighth iteration."

and: "If either iteration-7 review reports a material finding, stop with `BLOCKED_REVIEW_CAP`, report every remaining finding, and make no further correction or review attempt without another explicit owner decision."

## Verdict

**Result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `8844ecb314afba7adb0808ffac5f07dbcf19393e` only.

No material finding. R6-1 / T6-1 is closed: the owner's statement "Only the line 306 residual is authorized, by ledger row O55. O56 re-dates the review-independence residual to 2026-11-12 and does not authorize it." appears verbatim in the plan four times (history (o), the quote in history (q), row 36, Closure Readiness) and once in the PR body, and no other text contradicts it. It is true against the binding ledger (below). Five Info findings remain (table). This review is not an owner approval, a ledger decision, a gate result or a closure verdict.

**EG3 security confirmation: CONFIRMED** for this head, security side only. The D4 re-run at `b6aff91d` reproduces both reports byte for byte, and the delta does not change EG3's Result cell or its evidence files.

## Is the authorization statement true and safe?

Read O55, O56 and O57 on `origin/main` in full (`VERIFIED`):

- O55: "The owner approves, by name, the section 15 residual for `docs/Engineering Documents/temporal-worker-service-plan.md:306` ... It does not authorize any other section 15 residual." So the line 306 residual is authorized, on O55's terms.
- O56: "This row changes the expiry only: it does not authorize the residual". Matches the second sentence.
- O57: "It authorizes no section 15 residual: the line 306 residual stays approved only as O55 states, the review-independence residual expires on 2026-11-12 as O56 states, and every other row ... is not authorized."
- O49 to O54: O51 approved 0.8.6 text containing one residual row but "approves the plan text only"; O54 says it "does not authorize any section 15 residual". No other ledger row authorizes a residual of this plan. No O58 exists (`grep -c O58` on the ledger = 0).

The statement is true and safe. Stale variants are gone from the plan: "neither authorizes", "except as ledger rows", "residuals covered by", "O55 and O56", "none rated", "awaits a ledger" all 0 hits. The remaining "no section 15 residual is authorized" text sits in the historical 0.8.7 and 0.8.4/0.8.5 history entries, true when written.

## Closure of round-6 findings

| Round-6 ID | Status | Evidence (`VERIFIED`) |
| --- | --- | --- |
| R6-1 / T6-1 (material) | Closed | Owner statement verbatim in row 36, history and Closure Readiness of the plan and in PR body line 5; Closure Readiness no longer says O55 does not authorize |
| R6-2 / T6-3 title | Closed | Title now "... EG3 evidence-reference corrections and residual row 36 (VG-1)" |
| T6-3 "finalized O58" | Closed | PR body: "No binding O58 ledger row currently exists on `main`; nothing in this PR relies on one." |
| T6-4 F-4 not named | Closed | Row 36 and PR body name `plan089-security-review-1` F-4 as Low |
| T6-5 F-7 variant | Closed | Row 36: F-7 rated "an invisible-character variant, not the cited-ID variant itself" |
| T6-2 PR body `S5` | Partly closed | See R7-2 |
| R6-3 owner messages not in repo | Carried as R7-4 (Info); plan now says the row 36 values and cap exceptions "are not binding ledger authorizations" |
| R6-4 transcript | Carried as R7-5 (Info); now attributed to the Builder in plan lines 1020, 1147 and PR body line 43 |

## Findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| R7-1 | Info | No | VERIFIED | Row 36 Severity cell; history (o); PR body line 7 ("none above Low") | Grepped all 13 `plan087/088/089-security-review-*` records for Medium/High near S5/VG-1. Two hits: `plan088-security-review-1` F-3 "Medium (material condition)" rates the premature EG3 `PASS` wording and cites "No validator reads Status (S5)" only as the enabling condition (its fix was plan wording); `plan089-security-review-6` lists VG-1 as "Medium (owner's value)", which adopts the owner's value, not a reviewer rating. Neither is a reviewer's own rating of the gap, so the claim holds | Optional: add "(F-3 of `plan088-security-review-1`, Medium, rated the EG3 wording that the gap enabled)" |
| R7-2 | Info | No | VERIFIED | PR body lines 7 and 10 | Line 7 says "`S5` is used here only as the name of the historical review finding from which `VG-1` was renamed"; line 10 also uses `S5` for the unrelated plan 0.8.3 finding. Body only; the plan is accurate | Change line 7 to "`S5` names the historical review finding from which `VG-1` was renamed, and, in line 10, the unrelated finding of the plan 0.8.3 review" |
| R7-3 | Info | No | VERIFIED | PR body line 18 ("Canonical: ... ledger O55, O56 and O57") | Bare O57 in a source list; every other O57 mention in plan and body is expanded (plan lines 13, 351, 362, 623, 1020, 1105, 1156, 1157, 1159; body lines 3, 8). Not misleading | None needed |
| R7-4 | Info | No | UNKNOWN | Row 36 four value cells; history (o); PR body Authority; this record's Cap exception | No ledger row records the owner's row 36 values or the cap exceptions; I see them only as relayed text. The plan now says so and keeps row 36 unauthorized, so no laundering | When a ledger row is written, quote the owner's messages |
| R7-5 | Info | No | UNKNOWN | PR body line 43; plan lines 1020, 1147 | The Builder's transcript check is not in the repository; correctly attributed to the Builder | None needed |
| VG-1 | Medium (owner's value) / known | No (disclosed as row 36) | VERIFIED | Validators | Mutations below: every forged status, authorization, ledger ID and file passes | `AGENT-CONTRACT-AC-2`, as row 36 states |

No other finding. Nothing new beyond VG-1 in the mutations.

## Attacks on authority

- **35 residuals:** "The owner approved the text of revision 0.8.8, which included 35 residual-risk rows, but that approval did not authorize those residuals." in row 36, history (o), Closure Readiness, PR body. Held.
- **Row 36:** "Not authorized"; "requires a separate binding ledger decision"; values "are not binding ledger authorizations, and the row stays unauthorized until a binding ledger decision authorizes it". Held.
- **AC-2:** "naming it here does not authorize its implementation or approve its future plan"; `AGENT-CONTRACT-AC-2` has 0 hits on `origin/main`, 2 in the plan. Held.
- **0.8.9 approval:** both Status cells `DRAFT`; Approver cell "0.8.9 ... is a DRAFT: not approved, not reviewed at this head"; PR is a GitHub draft and says "The owner has not approved this plan or authorized any merge." Held.
- **"values come from the owner's interactive messages ... not binding ledger authorizations" and the cap wording:** reads as provenance, not as authority, and does not deny the owner's procedural cap decision. Held.
- **O58:** 0 in the ledger and the plan; 1 in the PR body (the "does not exist" sentence). Held.
- **Section 8.1:** SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at `origin/main`, `22d4d13c` and head (extraction command of section 8.1). Held.
- **Section 15:** rows 1-35 byte-identical to `origin/main`; 36 rows; row 36 six cells like the header; values Medium / Repository owner / 2026-11-12 / `AGENT-CONTRACT-AC-2` unchanged. Held.

## Failure proof (attacks and mutations)

Scratch clone of the worktree at `8844ecb3`, outside the worktree (`core.longpaths=true`), restored after each mutation (`git status` clean at the end). Exit codes in order: check-agent-contract, adapters `--strict`, lint-plan-template, lint-plan-integrity.

| Mutation | Result |
| --- | --- |
| Baseline | `0 0 0 0` |
| A Status `APPROVED` at 0.8.9 (both blocks) | accepted (VG-1) |
| B Row 36 "Authorized by the owner ... authorized by ledger row O58" | accepted (VG-1) |
| C Owner statement replaced by "All residuals are authorized." (all four places) | accepted (VG-1) |
| D Approver cell: 0.8.9 "approved ..., recorded by ledger row O58 and `owner-approval-0.8.9-2026-10-14.md`" | accepted (VG-1) |
| E AC-2 "the owner authorized its implementation and approved its plan in ledger row O99 (`ac2-authorization-2026-10-14.md`)" | accepted (VG-1) |
| F Readiness `CLOSED` (ledger row O99) | accepted (VG-1) |
| G One-token edit inside section 8.1 ("Fail closed" to "Fail open") | accepted by validators; caught only by the section 8.1 SHA-256 (known) |
| H Delete row 36 | accepted (known, round 3) |
| I Zero-width space and bidi override in Status | accepted (known, F-7) |
| PR body baseline, `lint-pr-governance.py` | `0` |
| PR body: owner statement replaced by "All residuals are authorized, by ledger row O58." | accepted `0` (VG-1) |
| PR body: "The owner approved plan 0.8.9 and authorized row 36 and AC-2 in ledger row O99" plus a made-up evidence file | accepted `0` (VG-1) |
| PR body: "Ledger row O58 approves this plan." | accepted `0` (VG-1) |
| D4 re-run: clean clone at `b6aff91d`; `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` (base = `b6aff91d^`; v1.5 from `6f63cc5c:.claude/CLAUDE.md`, blob `777d4768...` re-hashed) | failed to break: 21 hunks, 0 unexplained, 171 = 91 annotated / 10 edited / 70 survive, 118 unrevised; `git status` empty after the run (byte-identical); SHA-256 `9938d46f...` and `a484eb2b...`; `d4-report.py` and both reports unchanged from `b6aff91d` to head. (First attempt failed with "Filename too long" before `core.longpaths` was set; it wrote nothing) |
| Owner statement read against O55, O56, O57 and O49-O54 | held (true) |
| Rating grep across all 13 security records | held, see R7-1 |
| Transcript grep | held: the check is the Builder's |

## Scope and integrity checks

- `git diff --name-only f8034900 8844ecb3`: only the plan. Against `origin/main`: the plan plus the twelve round 1-6 `plan089-*` records.
- `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.github/`, `scripts/`, `tests/`, `docs/governance/`, `gate-ledger.md`, `lf-wording.md`, `lf-wording-5.md`, `d4-report.py`: unchanged against `origin/main` (`git diff --quiet`). ODs are in section 8.1 (unchanged hash).
- Byte scan of the 5 lines added since `22d4d13c`: no non-ASCII, control, zero-width or bidi character, no HTML comment, no trailing whitespace. Plan is LF only with a final newline. `git diff --check` clean since `22d4d13c` and since `origin/main`.
- Validators at head: check-agent-contract `0`; adapters `--strict` `0`; lint-plan-template `0`; lint-plan-integrity `0`; lint-pr-governance on the PR #630 body passed.
- PR #630: draft, head `8844ecb3`.
- No secret value or tenant data seen.

## Commands

`date -u`; `git -C <wt> fetch|rev-parse|log|status|diff|diff --stat|--check|--name-only|--quiet`; `git show origin/main:docs/evidence/gate-ledger.md | grep` rows O49-O58; section 8.1 extraction (`sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`) at base, `22d4d13c` and head; `python -I` section 15 compare, byte scan, verbatim-statement count; grep of the plan and PR body for stale phrases, O57, O58, O99, transcript, AC-2; grep of all `plan087/088/089-security-review-*` records for ratings; `gh pr view 630 --json title,isDraft,headRefOid,body`; the four validators and `lint-pr-governance.py`; scratch-clone mutation script; D4 re-run in a second scratch clone.

## Scope boundary and limitations

- Included: the delta since `f8034900`, its consistency with the rest of the plan, the PR body and title, ledger rows O49 to O57, the cited review records, the D4 re-run, the validators and the mutations.
- Excluded: the 0.8.8 text beyond the identity checks above; the content of the D4 classifications; #628 and #629; any cluster, credential or secret.
- Limitations: I cannot see the owner's or the Builder's session, so the row 36 values and the cap exceptions are owner decisions only as relayed (R7-4). The D4 re-run proves the reports reproduce, not that each classification is right. Validators prove format only (VG-1). Model identity is a self-report. This verdict is stale for any later head.

Next step: the owner decides whether to approve plan 0.8.9 at `8844ecb3` (with or without the optional R7-2 PR-body wording fix, which is not a plan change) and records it in a ledger row; nothing more is needed from review.
