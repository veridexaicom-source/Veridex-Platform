# AGENT-CONTRACT-AC-1 Closure Record (candidate)

Status of this file: a closure **candidate**, written by the Builder. It is not a verdict. It becomes the closure record only when the accountable approver (the repository owner) records approval in a separate, dated decision, and an independent reviewer has read it. Until then the plan stays `OPEN`.

| Field | Value |
| --- | --- |
| Artifact and plan revision | `docs/agent-contract-consolidation-plan.md`, plan `AGENT-CONTRACT-PLAN`, phase `AGENT-CONTRACT-AC-1`, revision `0.8.6` (blob `92fe7a09b0d97ab50878dc5e8252c43968a4aa11` at `0021fd90`), standard `VERIDEX-PLAN-STANDARD` 3.0.0 |
| Tested repository revision | `origin/main` `9e9c46fa46b0ce2106d11541b8af96ea2c821a5f` (2026-10-13); no image digests (governance text only) |
| Target identity | Repository checkout and GitHub Actions CI; no cluster or runtime target (N/A, plan section 7.3 to 7.5) |
| Verification window | 2026-10-13, local re-runs in clean worktrees of the revision above; CI run IDs below |
| Closure authority | Repository owner (accountable approver); not yet recorded |
| Reviewer independence | Records of independent Opus 5.5 and Fable 5.1 reviewers, tier 2 against the Sonnet 5.5 drafter, listed in the Evidence Manifest. A fresh read of this candidate is recorded in `closure-candidate-review-1-2026-10-13.md` (APPROVE-equivalent on the six gates, one finding F-1); that report's reviewer model and session are not recorded, so its independence is `UNKNOWN` until the owner or a later reviewer confirms it |
| Prior closure/reopen record | None |

## Capability maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Single agent contract (`AGENTS.md` v2.0 plus D7 amendments, adapters, integrity check) | Yes | Yes | N/A | N/A | N/A | Yes (static only) | `Verified` (static, plan section 7.6) | `Verified` (static) | EG1-EG6 below |

Declared, Reconciled and Running are not applicable: documentation and a CI check, no GitOps resource or workload. Nothing here proves how agents behave under the contract.

## Exit Gate results

| EG | Method re-run or checked for this candidate | Proof class | Result | Evidence |
| --- | --- | --- | --- | --- |
| EG1 | `AGENTS.md` at D1 merge `b6aff91d`: numbered sections 0-16, no placeholders; D1 base blob `f1002e1b` equals the blob recorded in O49 (verified at `696a785a`); `check-build-phase-adapters.py --strict` and `tests/test_build_phase_adapters.py` pass at `9e9c46fa`; independent Tier 2 `d1-tier2-review-2` APPROVE and security `d1-security-review-1` APPROVE (3 material residuals from approved OD or v1.5 wording, recorded in plan section 15) | static | Met | `d1-d3-build-record.md`, `d1-tier2-review-1/2`, `d1-security-review-1`, CI run `38224598548` |
| EG2 | `.claude/CLAUDE.md` is pointer, trigger and a redirect table of 18 rows (the header row and sections 0-16, so 17 of 17 section redirects present); adapter check passes; `veridex-gate` line fixed (D3 scope in the build record) | static | Met | `d1-d3-build-record.md`, `d1-tier2-review-2`, CI runs `38224598548`, `38385870938`, `38465425948` |
| EG3 | v1.5 blob `777d4768...` re-extracted from `6f63cc5c` and confirmed. D4 report script re-run on a clean worktree at `b6aff91d`: 21 differing hunks, 0 unexplained, word-for-word set byte-identical, 171 revised-section citations all classified (annotated 91, edited 10, meaning survives 70), 118 unrevised. The regenerated `carry-over-check.md` equals the retained file; the regenerated `citation-audit.md` differed from it only in the base-commit label when run with a short SHA, and equals it exactly when run with the full base SHA (independent review, `closure-candidate-review-1-2026-10-13.md`, section 1) | static | Met | `carry-over-check.md`, `citation-audit.md`, `d4-report.py`, `d1-tier2-review-2` |
| EG4 | O49 appended before D1: D5 merge `696a785a` is an ancestor of D1 merge `b6aff91d`; O49 cites the approved plan commit, plan blob, section 8.1 SHA-256, `lf-wording.md` SHA-256 `2f436587...` (re-hashed, equal) and the D1 base blob; independent Tier 2 `d5-tier2-review-3` APPROVE | static | Met | `gate-ledger.md` O49, `d5-tier2-review-1/2/3`, `lf-wording.md` |
| EG5 | `check-agent-contract.py` and its 48 test functions (64 cases in CI) pass at `9e9c46fa` (232 tests with the adapter suite); merge-result CI run `38423518605` green; CI step, classifier filter and CODEOWNERS entries present; mutations M1-M6 and M9-M11 fail, M7 and M8 show visibility, M12 recorded as residual; five rounds of independent Tier 2 and security review, last bound to `ad049350` | unit | Met | `d6-eg5-ci-evidence-2026-10-13.md`, `d6-tier2-review-1..5`, `d6-security-review-1..5`, `d6-build-record-2026-10-13.md` |
| EG6 | `AGENTS.md` between D7 base `2e9e0036` and D7 merge `cc09f9f7` differs by exactly 6 hunks (20 insertions, 6 deletions), the frozen LF-15 to LF-19 hunks; no other commit changed `AGENTS.md` between `b6aff91d` and the base; `lf-wording-5.md` SHA-256 `2868329f...` (re-hashed, equal to O50); `AGENTS_SHA256` pin equals the file hash `a2f22d61...`; CODEOWNERS covers the ledger, the frozen wording and the check script; owner marking of 16 incident records recorded (records 7 and 16 open); independent Tier 2 `d7r-tier2-review-3` and security `d7r-security-review-3` APPROVE at `b27b8bb5`; O50 and O51 on `main` | static | Met | `d7-build-record-2026-10-12.md`, `d7-incident-markings-2026-10-12.md`, `d7r-*-review-1..3`, `lf-wording-5.md`, `gate-ledger.md` O50-O51 |

Failure proof: the plan's mutations M1-M6 and M9-M11 each make `check-agent-contract.py` fail (EG5, with the retained D6 mutation log and the independent re-run in `closure-candidate-review-1-2026-10-13.md`); M7 and M8 show the stated visibility limit; M12 is a recorded residual.

Fresh local results at `9e9c46fa` in a clean worktree: `check-build-phase-adapters.py --strict` PASS; `check-agent-contract.py` PASS; `pytest tests/test_build_phase_adapters.py tests/test_check_agent_contract.py` 232 passed; plan template and integrity linters PASS on the plan.

## Evidence Manifest

All evidence files are in `docs/evidence/agent-contract-ac-1/` on `main` (plan reviews 1-9, `plan083`-`plan085` reviews, D1 to D7 build and review records, `carry-over-check.md`, `citation-audit.md`, `lf-wording.md`, `lf-wording-5.md`, `d6-eg5-ci-evidence-2026-10-13.md`). CI runs on `main`: `38221514913` (D5 merge `696a785a`), `38224598548` (D1 merge), `38385870938` (D7 merge), `38423518605` (D6 merge `8918c64d`), `38465425948` (`9e9c46fa`); each "Fast validations" job succeeded. The plan's own section 16 manifest still shows several rows as `PENDING` and the section 13 Result cells still read `PENDING`; see "Items outside this record".

## Rollback or forward-repair result

Exercised in a scratch worktree of `9e9c46fa` (not pushed), in the order of plan section 14.2:

| Step | Result |
| --- | --- |
| Revert D6 (`8918c64d`) | Clean; the checker, tests and manifest are removed; `check-build-phase-adapters.py --strict` PASS |
| Revert D7 files (`cc09f9f7`) but keep every ledger row (a ledger row is never reverted) | Applied after restoring the ledger from `HEAD`; `AGENTS.md` equals the `b6aff91d` text byte for byte; adapter check PASS; rows O50-O53 intact |
| Revert D1-D4 (`b6aff91d`) | Clean; `.claude/CLAUDE.md` blob equals the pre-D1 blob `777d4768`; `AGENTS.md` blob equals `f1002e1b` (the pre-D1 version carrying Governing Decisions, the blob O49 records); adapter check PASS; ledger diff against `main` is empty |
| Dangling citations (`git grep "AGENTS.md §"`, outside evidence) | 2 hits, both in the plan's own rollback text; none added after the D1 merge elsewhere |

Limits: a plain `git revert` of the D7 commit conflicts on the ledger (later rows O51-O53 follow O50), so the real procedure is the ledger-preserving one above plus a superseding ledger row naming O50, as the plan says; the exercise was in a scratch copy, not a pull request, and the restored text is the D1 text, which still carries findings F3 and P1-P3 until D7 is re-applied.

## Adversarial hardening and review

Independent reviews bound to exact SHAs: D1 (3 records), D5 (3), D6 (5 Tier 2, 5 security, last at `ad049350`), D7 (2 first-round, 3 Tier 2 and 3 security rebuild rounds, last at `b27b8bb5`), plan 0.8.3 to 0.8.5 (6 records), plan reviews 1-9. Findings and fixes are in those records; every medium-or-higher finding in a final round is closed or recorded as a residual in plan section 15. Review models: Opus 5.5 and Fable 5.1 against Sonnet 5.5 drafting (tier 2); the D6 reviewers were Sonnet 5.5 for iterations 1-3 against an Opus 5.5 author, then Opus 5.5.

## Residual risks and authorization

The plan's section 15 table holds each residual with owner, expiry and closure phase; none is authorized yet. The approver authorizes them by approving this record, or names any to keep open. Points the approver should read first:

| Residual | Why it matters now |
| --- | --- |
| Branch protection requires 0 reviews and no code-owner review (Major, owner admin) | The contract is guarded by convention and D6 only; SEC-3 is an owner decision |
| OD-3 makes emergency mutations operable (Major) | Interim rule is that agents perform none; expiry 2026-11-12 (SC-1) |
| "Review independence" row expires 2026-10-19 | Needs re-confirmation or a new date |
| Relaxed reply rules and window rows expiring 2026-10-26 | Need review or a new date |
| EG5 follow-ups: ledger 1 MB cap (about March to April 2027), lookalike rows, nested instruction files, hidden-text forms | Dated in `d6-eg5-ci-evidence-2026-10-13.md` |

## Disclosed after the Tier 2 approval of D1-D4 (finding F-1) and its classification

The D1-D4 PR's final delta after the Tier 2 APPROVE at `ec3683a7` (merged as `b6aff91d`) changed more than review records. It reverted the citation edit at `docs/Engineering Documents/temporal-worker-service-plan.md:306`, which makes that citation "annotated" instead of "edited", and it regenerated `citation-audit.md` and `d4-report.py`. The EG3 counts are 91 annotated, 10 edited, 70 survive, not the 90/11/70 that `d1-tier2-review-2` approved. No independent review covers that delta. The word-for-word set is untouched and the merged audit is reproducible from the merged state (independent review, section 2).

Classification of that one citation (this record's own finding, `VERIFIED` from `git show ec3683a7:` and `b6aff91d:` of that file): the audit labels it "historical or immutable record", but the plan is `PROPOSED`, a live plan, so the label is wrong. The annotated text still says "CLAUDE.md §12", whose v1.5 meaning ("authorization from the user") is weaker than the v2.0 meaning (the owner's own interactive message). The claim that the plan's D4 row "authorizes" this reversal is `ASSUMED`: the D4 row allows annotation only where an edit would change scope, and `d1-tier2-review-2` found that the edit did not. EG3 requires that no live reliance on a weakened meaning is left uncorrected, so this one citation is a gap against EG3's wording. It is low risk, because `.claude/CLAUDE.md`'s redirect table marks section 12 as "meaning revised in v2.0". The correction is a one-line restoration of the reviewed edit, proposed as its own pull request (see the PR body); until it merges, the gap stays open and is an owner decision.

## Known limitations

- Static proof only: nothing shows how agents behave under the contract.
- The "Decided by" quotations in O49 to O53 are the owner's text as written by the Builder; nothing in the repository authenticates them.
- CI results are retained run IDs and a live `gh` read of job conclusions, not a fresh observation of branch protection.
- Whether the retained Temporal volumes of incident record 16 still exist is `UNKNOWN` (not checked from the cluster).
- The rollback was exercised in a scratch copy only.
- The D4 report script cannot be re-run on the current `AGENTS.md`, because D7 changed the file after D4; it was re-run at the D1 merge.

## Items outside this record that the approver should decide

1. **Plan bookkeeping.** The plan's section 13 Result cells, section 16 rows and "Closure readiness" still read `PENDING` and `OPEN`. A plan revision, drafted as 0.8.7 in PR #620, records the results and points at this record; it needs independent review and the owner's approval, and this candidate does not edit the plan.
2. **D7 cut-off anchor.** The plan says the anchor SHA is recorded in the D7 review or a follow-up ledger row after D7 merges. It is `cc09f9f7` (squash merge, 2026-10-13 03:48). It is recorded here only (and in the draft 0.8.7 history, which is neither "the D7 review" nor "a follow-up ledger row"); the owner decides whether a ledger row is also wanted.
3. **Evidence path naming.** EG1 and EG2 name `docs/evidence/agent-contract-ac-1/review.md`, which does not exist; the equivalent reviews are the `d1-*` records. Noted as a naming deviation, not a missing review.
4. **Authorization of residuals** (above).

## Verdict

Not issued. Proposed verdict: `PASS` for EG1-EG6 at required maturity `Verified` (static), conditional on the approver's decisions in the section above. No gate was found failing at `9e9c46fa`.

Verdict UTC: not issued
Approver: not recorded
