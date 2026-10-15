# Tier 2 review 2 of ledger row O58 (PR #631)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author), adversarial, round 2 |
| Model | `claude-opus-5-5` (self-report) |
| Commit (reviewed head SHA) | `7a525d1ed46bcdd42115539a3707e885eaaefbce` (branch `docs/ledger-row-o58`) |
| Previous reviewed head | `64d1bfdfa1c264f0518330d3dc4391373303bc00` (round 1, both records APPROVE WITH NON-MATERIAL FINDINGS) |
| Base | `origin/main` `d1bb803bfcc68100d10f0faa714d4ecdfbc95a15` |
| Target identity | `docs/evidence/gate-ledger.md` row O58 (line 278) at the head above; PR #631 title and body (`gh pr view 631`, `headRefOid` = the head above) |
| Date | 2026-10-14 |
| UTC window | 2026-10-14 16:15:14 to about 16:21 UTC (`date -u`) |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no contact with other reviewers; read-only, own detached worktree in the session scratchpad |

## Verdict

**Result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `7a525d1ed46bcdd42115539a3707e885eaaefbce` only.

F1, F2 and F3 are closed in the row. No material finding. The PR body still carries the old F1 wording (T2-2); fix it before merge if the squash message reuses the body.

## Closure of round-1 findings

| ID | Status | Evidence (`VERIFIED` unless stated) |
| --- | --- | --- |
| F1 | Closed | Row now: "This row authorizes no section 15 residual and decides none. Any residual authorization, including that of row 36, needs its own binding ledger row; the line 306 residual stays as O55 states." "follows this one": 0 hits in the row. No forward reference; line 306 stays on O55, which approves it by name (O55 read in full) |
| F2 | Closed | Row lists R7-1, N7-1, R7-2, N7-2, N7-3, N7-4, N7-5 (`VG-1`), R7-3, R7-4, R7-5 under "include". Full ID sets: Tier 2 record = N7-1 to N7-5; security record = R7-1 to R7-5 plus a `VG-1` row (same gap as N7-5, named in the row). All 11 covered; each description matches its record. All are non-material in both records, so "all findings of the two round-7 records" is true. R7-2 is really still open (PR #630 body line 7 still says "used here only") |
| F3 | Closed with nit | Plan diff `8844ecb3..d1bb803b`: 5 lines (7, 13, 362, 377, 383), as stated. Line 362 is the last line of the 0.8.9 history entry (lines 346 to 362); only its tail changed. "one history entry" is accurate as to which entry; see T2-1 |

## Per-check results

| # | Check | Result | Evidence (`VERIFIED` unless stated) |
| --- | --- | --- | --- |
| 1 | Delta since round 1 | Pass | `git diff 64d1bfdf 7a525d1e`: 1 line in, 1 out, ledger only; word diff shows only the F1, F2, F3 wording |
| 2 | Binding rule (a) | Pass | O58 directly after O57; IDs unique; O58 absent on `origin/main`; "O59" 0 hits in the ledger |
| 3 | Binding rule (b) | Pass | `git diff --numstat origin/main...7a525d1e`: `1 0`; commits `64d1bfdf`, `7a525d1e`; `--check` clean |
| 4 | Binding rule (c) | Pass on its face; authenticity `UNKNOWN` | Quote names plan ID, revision 0.8.9, full head `8844ecb3...`, dated 2026-10-14; not a bare assent. Same string appears 3 times in the plan at `d1bb803b` |
| 5 | Hashes and commits | Pass | `d1bb803b` parent `314a4f68`, subject "(#630)"; `gh pr view 630`: MERGED, merge `d1bb803b`, head `cebc20a5`; `8844ecb3` ancestor of `cebc20a5`; plan blob `bf170ac0...` at `d1bb803b` and `cebc20a5`; section 8.1 SHA-256 `19b5101b...2853` at `d1bb803b`, `cebc20a5`, `8844ecb3` by the section 8.1 command; same value cited by O50, O51, O54, O57 only (and O58) |
| 6 | O55, O56, O57 statements | Pass | Read in full. EG3 `PASS` in 0.8.8 and 0.8.9 cells; section 8 hash equal at `819634f6` and `d1bb803b`; section 15 rows 1 to 35 identical, row 36 added |
| 7 | No overclaim | Pass | Authorizes no residual, row 36 or AC-2; no gate result; no closure verdict; models "by self-report"; transcript check "not in the repository"; effect only on merge |
| 8 | Format | Pass | 4355 bytes, ASCII only, 6 pipes (5 cells), no escaped pipes, 48 backticks |
| 9 | Validators and tests | Pass | `check-agent-contract.py`: passed; `check-build-phase-adapters.py --strict`: PASS; pytest: 245 passed |
| 10 | CI | Pass | `gh pr checks 631` (16:18 UTC): Fast validations pass, PR governance contract pass, 11 skipping, 0 fail |

## Findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| T2-1 | No | VERIFIED | O58 Decision: "five document-control and history lines ... (... and one history entry)" | The 0.8.9 history entry spans lines 346 to 362; only line 362 changed. Inside a count of five lines, "one history entry" can read as the whole entry changed. The owner's instruction text says "one history entry line" | Optional: "one line of the 0.8.9 history entry" |
| T2-2 | No | VERIFIED | PR #631 body, "Excluded and stated in the row" | Still says row 36 "is decided by the following ledger row, not this one", the wording F1 removed from the row. Not binding, but a squash merge that reuses the body would put it in `main` history | Edit the body (no head change): "row 36 needs its own binding ledger row" |
| T2-3 | No | ASSUMED | O58 Decision: "The owner accepted the disclosed non-material findings, which are all findings of the two round-7 records" | The row reads the owner's "disclosed" as exactly the round-7 findings. Reasonable and matches the record set, but it is the row's interpretation, not the owner's words | None needed |
| F4 (carried) | No | ASSUMED | O58 Context, cap raised "by interactive messages" | Unchanged from round 1; outside F1 to F3 by the owner's instruction | None needed |
| F5 (carried) | No | UNKNOWN | O58 Decided-by | Owner quotes are relayed text; the "/" join does not say one or two messages. Unchanged | None needed |

## Failure proof (what I attacked)

1. **Forward reference survives:** grepped the row for "follows this one", "following", "O59": 0 hits. Failed to break. Found it in the PR body instead (T2-2).
2. **"decides none" read as "decides nothing":** the sentence also approves 0.8.9; but "none" follows "no section 15 residual", so it binds to residuals. Failed to break.
3. **"needs its own binding ledger row" read as un-approving line 306:** the same sentence says line 306 "stays as O55 states", and O55 is a binding row that approves it by name. Failed to break.
4. **"stays as O55 states" read as extending O55's expiry:** it adds no terms; O55's expiry stands. Failed to break.
5. **"all findings of the two round-7 records" overclaims:** listed every ID in both records (11, incl. the `VG-1` row); all non-material; all in the row. Checked R7-2 is still open on PR #630. Failed to break.
6. **"five lines" vs "one history entry":** confirmed 5 lines and found the entry spans 17 lines (T2-1, nit).
7. **Hidden edit, wrong hash, wrong merge:** numstat, `--check`, blob and 8.1 hash at three commits. Failed to break.

## Commands

- `date -u`; `git fetch origin docs/ledger-row-o58 main`; `git worktree add --detach <scratch>/wt-o58r2 7a525d1e`
- `git diff --stat|--word-diff 64d1bfdf 7a525d1e`; `git diff --numstat|--check origin/main...7a525d1e`; `git log d1bb803b..7a525d1e`
- `git show d1bb803b:docs/evidence/agent-contract-ac-1/plan089-{tier2,security}-review-7-2026-10-14.md` (read in full)
- `git rev-parse <c>:<plan>` and `git show <c>:<plan> | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for `d1bb803b`, `cebc20a5`, `8844ecb3`
- `git diff -U0|--word-diff 8844ecb3 d1bb803b -- <plan>`; `sed -n` of lines 335 to 364
- Python byte and cell scan of the row; section 8 and section 15 comparison against `819634f6`
- `gh pr view 630 --json state,mergeCommit,headRefOid,body`; `gh pr view 631 --json title,headRefOid,body,files`; `gh pr checks 631`
- `python scripts/check-agent-contract.py`; `python scripts/check-build-phase-adapters.py --strict`; `python -m pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py`

## Limitations

- Static review only; no cluster, credential or live system touched.
- Model identity is a self-report.
- The owner's messages reach me only as relayed text; their authenticity is `UNKNOWN`.
- Binding tests (a) and (c) depend on the merge; this review cannot show no other O58 lands first.
- Validators check format only (`VG-1`); review is the control for row content.

## Scope boundary

Included: the delta since `64d1bfdf`, the whole O58 row, its references, O55 to O57, both round-7 records, the PR #631 title and body, the named validators, tests and CI. Excluded: the security-specialist pass, row O59, PR #628, any merge or approval decision.

Recommended next step: the Builder fixes the PR #631 body (T2-2, no head change); then the owner decides whether to merge #631 at `7a525d1e` once the round-2 security record is in.
