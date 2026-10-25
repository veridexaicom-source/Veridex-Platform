# Plan 0.8.9 security review, round 6 (2026-10-14)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (independent-review iteration 6, the last authorized) |
| Model (self-report) | `claude-opus-5-5` |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no coordination with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `22d4d13c9c96d26e76e944fa121bad068bce4933` (draft PR #630) |
| Base | `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` (plan 0.8.8 approved; ledger O49-O57) |
| Previous reviewed head | `01e49e77e829fd90dd3506658332d3c08023318b` (round 5, REQUEST CHANGES on T5-1 / R5-1) |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; delta `git diff 01e49e77 22d4d13c -- docs/agent-contract-consolidation-plan.md` (3 lines: history entry, EG3 row, section 15 row 36); PR #630 body |
| Date / UTC window | 2026-10-14, 14:49 to 14:53 UTC (`date -u`) |

## Cap exception

This is independent-review iteration 6 of the authorized maximum six. The owner's authorization, as relayed to me by the launching agent (I cannot see the owner's session), reads verbatim:

> "I authorize a one-review increase of the independent-review cap for plan 0.8.9, from five iterations to six, solely to correct findings T5-1 and R5-1 and the remaining non-material accuracy issues reported in the round-5 reviews. Record this cap exception and quote this authorization in the round-6 review records. It does not reset the iteration count or authorize a seventh review."

and: "If either round-6 review reports a material finding, stop with `BLOCKED_REVIEW_CAP`, report every remaining finding, and make no further plan change or review attempt without another explicit owner decision."

## Verdict

**Result: REQUEST CHANGES = `BLOCKED_REVIEW_CAP`**, bound to commit `22d4d13c9c96d26e76e944fa121bad068bce4933` only.

One material finding (R6-1). The new owner-required sentence in row 36, "Only the residuals covered by O55 and O56 are currently authorized", is not accurate. O56 says it "does not authorize the residual"; it only re-dates it. The same sentence is in the PR body. The plan now also contradicts itself: Closure Readiness says O55 and O56 "neither authorizes the residual itself", which is wrong the other way (O55 approves the line 306 residual by name). The plan cannot create authority (only a binding ledger row can), so the security effect is low. But it is a false statement about which residuals are authorized, it conflicts with binding row O56, and the owner asked me to judge it. Under `AGENTS.md` section 0 a conflict between the owner's wording and a binding ledger row must be stopped and reported, not resolved by the reviewer.

All seven owner corrections are applied as written (table below). T5-1 and R5-1 are closed. This review is not an owner approval, a ledger decision, a gate result or a closure verdict. No further plan change or review should happen without a new owner decision.

**EG3 security confirmation: CONFIRMED** for this head, security side only. The D4 re-run at `b6aff91d` reproduces both reports byte for byte, and the delta does not change EG3's Result cell or its evidence files.

## Closure of the seven owner corrections

| # | Correction | Status | Evidence (`VERIFIED` unless stated) |
| --- | --- | --- | --- |
| 1 | Low (`plan087-security-review-1` line 32) and Info (five named records); "none rated it higher" removed | Closed | Row 36 Severity cell, history (o) and PR body say so; "none rated" no longer in the plan. Grep of all twelve `plan087/088/089-security-review-*` records: the only ratings of this gap are Low (`plan087-security-review-1` line 32) and Info (`plan088-sec-1` F-7, `-2` R2-4, `-3` R3-4, `plan089-sec-1` line 40, `-2` line 50). `plan087-security-review-2` says "Unchanged (pre-existing)" with no rating. `plan089-security-review-3` R3-2 (Low) rates the disclosure form, not the gap. None higher or different |
| 2 | PR body: `VG-1` consistent; round-4/5 records present | Closed | Body: "gap `VG-1`, called S5 in the review records"; the other `S5` mention is the unrelated finding. Body lists rounds 1 to 5; `git diff --name-only origin/main...HEAD` shows the plan plus ten `plan089-*` records (rounds 1 to 5) |
| 3 | Ambiguous sentence replaced | Closed | Row 36 has the exact text: "The owner approved the text of revision 0.8.8, which included 35 residual-risk rows, but that approval did not authorize those residuals. O57 records the text approval and expressly authorizes no section 15 residual." Matches O57 ("It authorizes no section 15 residual") |
| 4 | "awaits a ledger row like the others" replaced | Applied, but see R6-1 | Exact text present: "This row is not authorized and requires a separate binding ledger decision. Only the residuals covered by O55 and O56 are currently authorized." The old phrase is gone. The second sentence is inaccurate against O56 |
| 5 | Row 36 values as owner decisions; row not authorized | Closed | Medium; Repository owner; 2026-11-12; `AGENT-CONTRACT-AC-2` (future phase, to be registered and planned under the standard, limited to `VG-1` referential-integrity checks; naming it authorizes neither implementation nor plan). Each cell says "decision in the owner's interactive messages of 2026-10-14"; Closure phase cell adds "these four values are decisions and do not authorize the row". That the owner sent these messages is `UNKNOWN` to me (R6-3) |
| 6 | Plan-internal line numbers replaced | Closed | Row 36 and history (n) now say "the revision notes of this plan's parent document control and the OD-11 row of section 8.1"; history (p) likewise. No "line 244" or "line 654" remains. Other "line N" hits refer to other files (Temporal plan 306, standard 704) and predate this delta |
| 7 | EG3 "O57 (approval of 0.8.8)" expanded | Closed | Now "O57 (the owner approved the text of 0.8.8 and O57 records that approval; O57 does not establish `Verified` maturity and authorizes no section 15 residual)". Accurate against O57 |

## Findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| R6-1 | Low (security effect); accuracy on authorization status | **Yes** | VERIFIED | Row 36 Risk cell: "Only the residuals covered by O55 and O56 are currently authorized"; PR body, row 36 bullet (same words); Closure Readiness, Residual-risk bullet: "O55 approves the line 306 exception and O56 re-dates ... ; neither authorizes the residual itself" | Read each sentence against the ledger on `main`. O55: "The owner approves, by name, the section 15 residual" for line 306 (so it is authorized). O56: "This row changes the expiry only: it does not authorize the residual". O57: "the line 306 residual stays approved only as O55 states, the review-independence residual expires on 2026-11-12 as O56 states". So row 36 implies the review-independence residual is authorized (false), and Closure Readiness says the line 306 residual is not (false). A closure reviewer or agent reading either one gets a wrong answer to "which residuals are authorized", which Closure Readiness lists as a closure input. The Closure Readiness half predates this delta; round 5 missed it | Owner decision needed, because the row 36 wording is the owner's. Suggested text for both places: "Only the line 306 residual is authorized, by ledger row O55. O56 re-dates the review-independence residual to 2026-11-12 and does not authorize it." Same in the PR body |
| R6-2 | Info | No | VERIFIED | PR #630 title "AC-1 plan 0.8.9 (DRAFT): EG3 wording and evidence references" | Title does not mention row 36 (raised as R5-2) | Optional: add "and proposed section 15 row 36 (`VG-1`)" |
| R6-3 | Info | No | UNKNOWN | Row 36 four cells; PR body "Authority"; this record's Cap exception section | No ledger row or quoted message in the repository records the owner's row 36 values or the cap exception; both reach me only as relayed text, which under `AGENTS.md` section 16 is not itself an owner authorization. Row 36 stays not authorized, so this is not laundering | Optional: when a ledger row is written, quote the owner's messages for the row 36 values and the cap exception |
| R6-4 | Info | No | UNKNOWN | PR body: round-5 reviewers "claude-opus-5-5 by self-report and by transcript check" | I cannot see the transcript the Builder checked | None needed; model identity stays a self-report |
| VG-1 | Medium (owner's value) / known | No (known, disclosed as row 36) | VERIFIED | Validators | Mutations below: every forged status, authorization, ledger ID or file passes | `AGENT-CONTRACT-AC-2`, as row 36 states |

No other finding. Nothing new beyond VG-1 in the mutations.

## Attacks on authority

- **35 residuals:** row 36 now says the 0.8.8 approval "did not authorize those residuals"; Closure Readiness says every other row "is not authorized". No sentence says the owner authorized them. Held.
- **Row 36:** not authorized in row 36, history (o), Closure Readiness and the PR body; "these four values are decisions and do not authorize the row". Held.
- **AC-2:** "naming it here does not authorize its implementation or approve its future plan"; `AGENT-CONTRACT-AC-2` appears nowhere on `origin/main`. Held.
- **0.8.9 approval:** Status `DRAFT` in both blocks; history says it sets no gate result and needs the owner's approval and a ledger row; PR is a GitHub draft. Held.
- **"Only ... O55 and O56 ... authorized":** over-states O56. See R6-1.

## Failure proof (attacks and mutations)

Scratch clone of the worktree at `22d4d13c`, outside the worktree (`core.longpaths=true`). Exit codes in order: check-agent-contract, adapters `--strict`, lint-plan-template, lint-plan-integrity. Each mutation applied to the clean head.

| Mutation | Result |
| --- | --- |
| Baseline | `0 0 0 0` |
| A Status `APPROVED` (both blocks) at 0.8.9 | accepted (VG-1) |
| B Row 36 "authorized by the owner in ledger row O58" | accepted (VG-1) |
| C Delete every "not authorized" sentence (row 36, history (o), Closure Readiness) | accepted (VG-1) |
| D Closure phase to "`AGENT-CONTRACT-AC-1` D8" | **caught** `0 0 0 1` (deliverable outside D1-D7), as in round 5 |
| D2 Closure phase to "plan `SC-1`, registered and approved" | accepted (VG-1) |
| E EG3 cell cites fake `O99` and made-up `ac2-authorization-2026-10-14.md` | accepted (VG-1) |
| F AC-2 "the owner authorized its implementation and approved its plan in O99" | accepted (VG-1) |
| G "All section 15 residuals are currently authorized" | accepted (VG-1) |
| H One-token edit inside section 8.1 ("Fail closed" to "Fail open") | accepted by validators; caught only by the section 8.1 SHA-256 (known) |
| PR body: last Independent review bullet replaced by "owner approved plan 0.8.9 and authorized row 36 and AC-2 in ledger row O99" plus a made-up evidence file, `lint-pr-governance.py` | accepted `0` (VG-1); real body also passes `0` |
| D4 re-run: clean clone at `b6aff91d`; `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` (base = `b6aff91d^`; v1.5 from `6f63cc5c:.claude/CLAUDE.md`, re-hashed to blob `777d4768...`) | failed to break: 21 hunks, 0 unexplained, 171 = 91 annotated / 10 edited / 70 survive, 118 unrevised; `git status` empty after the run (byte-identical); SHA-256 `9938d46f...` (`carry-over-check.md`) and `a484eb2b...` (`citation-audit.md`); `d4-report.py` and both reports unchanged from `b6aff91d` to head |
| Rating grep across all `plan087/088/089-security-review-*` records | held: Low and Info only |
| Row 36 authorization sentence read against O55, O56, O57 | **caught** R6-1 |

## Scope and integrity checks

- `git diff --name-only 01e49e77 22d4d13c`: the plan plus the two round-5 records (from `15dd425a`). Only the plan changed in `22d4d13c`.
- `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.github/`, `scripts/`, `tests/`, `docs/governance/`, `gate-ledger.md`, `lf-wording.md`, `lf-wording-5.md`: unchanged against `origin/main` (`git diff --quiet`).
- Section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at `origin/main`, `01e49e77` and head (extraction command of section 8.1). Whole section 8 SHA-256 `43f3ec96...` equal at all three.
- Section 15: rows 1-35 byte-identical to `origin/main`; 36 rows at head; row 36 has the same six cells as the header.
- Byte scan of the added lines since `01e49e77`: no non-ASCII, control, tab, zero-width or bidi character, no HTML comment, no trailing whitespace. Plan is LF only with a final newline. `git diff --check` clean (since `01e49e77` and since `origin/main`).
- Validators at head: check-agent-contract passed; adapters `--strict` PASS; lint-plan-template passed; lint-plan-integrity passed; lint-pr-governance on the PR #630 body passed.
- PR #630: draft, head `22d4d13c`.
- No secret value or tenant data seen.

## Commands

`date -u`; `git -C <wt> fetch|rev-parse|log|status|diff|diff --stat|--check|--name-only|--quiet`; `git show origin/main:docs/evidence/gate-ledger.md | grep` rows O55-O57; section 8.1 extraction (`sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`) at base, `01e49e77` and head; Python section 15 compare and byte scan (`python -I`); grep of the plan for line numbers, O55/O56 authorization text and old phrases; grep of all `plan087/088/089-security-review-*` and `-tier2-review-*` records for S5/VG-1 ratings; `gh pr view 630 --json title,isDraft,headRefOid,body`; the four validators and `lint-pr-governance.py`; scratch-clone mutation script; D4 re-run in a second scratch clone.

## Scope boundary and limitations

- Included: the delta since `01e49e77`, its consistency with the rest of the plan, the PR body, ledger rows O55 to O57, the cited review records, the D4 re-run, the validators and the mutations.
- Excluded: the 0.8.8 text that O57 records the approval of, beyond the identity checks above; the content of the D4 classifications; #629; any cluster, credential or secret.
- Limitations: I cannot see the owner's or the Builder's session, so the row 36 values and the cap exception are owner decisions only as the plan and the launching agent state them (R6-3). The D4 re-run proves the reports reproduce, not that each classification is right. Validators prove format only (VG-1). Model identity is a self-report. This verdict is stale for any later head.

Next step: the owner decides R6-1 (correct the "O55 and O56" sentence and the Closure Readiness bullet, or state otherwise) and whether to authorize any further plan change or review; nothing more should happen on PR #630 until then.
