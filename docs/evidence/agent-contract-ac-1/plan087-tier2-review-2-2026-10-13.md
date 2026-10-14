# Tier 2 Review 2: AC-1 plan revision 0.8.7 (PR #620)

| Field | Value |
| --- | --- |
| Role | Tier 2 independent adversarial reviewer (read-only); not the author |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported; separate session from the author |
| Author | claude-sonnet-5-5 (plan text and PR body); round-1 reviewer was a different Opus 5.5 session |
| Reviewed commit (head) | `61da378822be295ac3d77cc0c563c9780bd06e73` (branch `docs/ac1-plan-087-draft`), base `origin/main` `58546546896ce0fc319c5ec3e1a597fa55a11ec7` |
| Target identity | Repository checkout (worktree `vp-ac1-087`) and GitHub (PR #620 body, CI run metadata); no cluster target |
| Date and UTC window | 2026-10-13 (local); UTC 2026-10-14T00:10Z to 00:35Z |
| Result (verdict) | **REQUEST CHANGES** at `61da3788`: 2 material, 6 non-material |

## Verdict

REQUEST CHANGES, bound to head `61da378822be295ac3d77cc0c563c9780bd06e73`. Round-1 M1, M2, M3, N1, N3 and N6
are closed. M4 is only partly closed, and N2 left one wrong row. Two material defects remain:
a `PARTIAL` manifest row whose `UNKNOWN` claim the repository contradicts (R2-M1), and an EG3 `PASS` that the
plan's own new section 15 row says is not met, while section 8.8 already names the required treatment (R2-M2).
Both are small text fixes.

## Round-1 findings: closure check

| ID | Status | Evidence (VERIFIED unless stated) |
| --- | --- | --- |
| M1 | Closed | #619 merged as `58546546` (2026-10-14T00:04:29Z, `gh pr view 619`); both cited files are on `main`. `closure-candidate-review-1-2026-10-13.md` records model/session "Not recorded" and independence `UNKNOWN`; the plan history repeats that. The §13 evidence cells cite the per-deliverable records, which exist. Leftover stale wording: see R2-N2. |
| M2 | Closed | §7.6 row now Specified/Coded Yes, Verified Yes (static), "as proposed ... not yet accepted as closed". Consistent with §13 and Closure Readiness. |
| M3 | Closed | `python scripts/lint-pr-governance.py --root . <PR #620 body>`: "PR governance check passed", exit 0. |
| M4 | Partly closed | Lint claim holds: `lint-plan-template.py` exits 1 on the temporal plan whether edited or not (it lacks the canonical scaffold), and CI lints only changed files (`ci.yml` "Validate changed plans and phases"), so any edit fails CI. The reason is also stated in PR #606 commit `64b7ec95` ("CI plan lint requires the canonical scaffold for any modified plan file"), so the history text is supported, not `ASSUMED`. The "D4 authorizes" overclaim is withdrawn. But the treatment conflicts with §8.8 and with EG3 `PASS`: see R2-M2. |
| N1 | Closed | History (d) now quotes "the D7 review or a follow-up ledger row" and matches §15 line 1049. |
| N2 | Mostly closed | Every changed §16 cell checked (below). One row is wrong (R2-M1); one wording error (R2-N1); minor "tested commit" imprecision (R2-N4). |
| N3 | Closed | All cited evidence file names exist at `origin/main`. CI runs `38221514913`, `38224598548`, `38385870938`, `38423518605`, `38465425948` are `push` runs on `main` at `696a785a`, `b6aff91d`, `cc09f9f7`, `8918c64d`, `9e9c46fa`, all `success` (`gh run view`). |
| N6 | Closed | PR body says 0.8.6 to 0.8.7, says an O54 approval would supersede the 0.8.6 approval, and no longer misdescribes the anchor. |

§16 values checked from git: `696a785a` is the D5 merge (#605) and first adds O49; `b6aff91d` the D1 merge (#606);
`cc09f9f7` the D7 merge (#611) and first adds O50; `5b7694a7` adds O51 (#614); `8918c64d` the D6 merge (#613);
`ad049350`, `b27b8bb5`, `52ad3432` exist. SHA-256 of `lf-wording.md` at `main` = `2f436587...` (= O49);
`lf-wording-5.md` = `2868329f...` (= O50). D5 rounds: RC, RC, APPROVE (round 3) - correct.

## New findings

| ID | Severity | Label | Where I looked | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| R2-M1 | material | VERIFIED | plan §16 line 1087; `d6-tier2-review-5-2026-10-13.md` and `d6-security-review-5-2026-10-13.md` header rows; O51; `git diff --stat 27d58b74 0021fd90` | The row for plan 0.8.6 review records is `PARTIAL` and says a review of the `52ad3432`..`27d58b74` difference "is not in the repository (`UNKNOWN`)". It is in the repository: both round-5 records state "Verdict, plan 0.8.6 wording: APPROVE WITH NON-MATERIAL FINDINGS, bound to `27d58b74`" (delta `52ad3432..27d58b74`), and O51 says `0021fd90` is `27d58b74` plus the approval record. Round-5 finding F6 even flags the round-4 row as stale for `27d58b74`. The only `PARTIAL` row, and the Closure Readiness caveat built on it, rest on a false `UNKNOWN`. | Cite `d6-tier2-review-5` and `d6-security-review-5` (tested commit `27d58b74`) in that row and set `PASS`; keep round 4 as superseded. Update the Closure Readiness "one row is `PARTIAL`" line and history (b). |
| R2-M2 | material | VERIFIED | plan §13 EG3 row; §15 new row (line 1017); §8.8 item 3; D4 row; history (c) | The new §15 row says EG3's threshold "is therefore not met for this one citation", yet EG3's Result is `PASS` with no condition. Section 8.8 item 3 names this exact file and line (`temporal-worker-service-plan.md:306`) and requires it to be "edited in the same PR or listed as an owner-approved exception in D4". So the plan already decides the treatment: an owner-approved exception. History (c) still calls the question `ASSUMED` instead of citing §8.8(3). A residual row is the right vehicle (editing needs a full re-scaffold of a separate plan, out of scope), but as written the plan claims a pass it says it lacks. | Cite §8.8 item 3. Frame the row as the owner-approved exception request, to be approved by name in the 0.8.7 approval (ledger row quoting the owner). Make EG3 conditional: keep `PENDING`, or state `PASS` only "subject to the §8.8(3) exception" until approved. Per the D4 row, correct the audit's "historical or immutable record" label in a new dated evidence file, not by editing `citation-audit.md`. |
| R2-N1 | non-material | VERIFIED | §16 d7r row; six `d7r-*` record headers | "rounds 1 and 2 REQUEST CHANGES, round 3 APPROVE" is right for Tier 2 only. Security was RC (round 1), APPROVE (round 2, `66fdfb7c`), APPROVE (round 3). | Say "Tier 2: RC, RC, APPROVE; security: RC, APPROVE, APPROVE; both APPROVE at `b27b8bb5`". |
| R2-N2 | non-material | VERIFIED | history (a) line 290; Closure Readiness; PR body; `gh pr view 619` | "both in PR #619, which must merge first", "candidate in PR #619" and the PR body's "not before #619 merges" are stale: #619 merged as `58546546`, which this head already contains. | Name the merge commit `58546546`. |
| R2-N3 | non-material | VERIFIED | §16 (grep `closure`) | No §16 row lists `closure-record-candidate-2026-10-13.md` or `closure-candidate-review-1-2026-10-13.md`, though §7.6 and the PASS bookkeeping rest on them. | Add one row each (review row with independence `UNKNOWN`). |
| R2-N4 | non-material | VERIFIED | §16 "Tested commit" cells; `git log --diff-filter=A` | Review-record rows give merge commits (`696a785a`, `b6aff91d`) where the reviewers tested `786ea59e` and `a97f605f`/`ec3683a7`. The `lf-wording-5.md` row names `cc09f9f7`; the file was added in `55f57eda` and frozen by O50 at `cc09f9f7`. | Give the reviewed head, or label the cell "merged in". |
| R2-N5 | non-material | VERIFIED | PR body "Capability maturity claims" vs plan §7.6 | The body says the PR advances no maturity state (table "None"), while the plan row moves from `Not started` to `Verified` (static) "as proposed". Both are hedged, but they read differently. | One sentence in the body naming the §7.6 row change as a proposal. |
| R2-N6 | non-material | UNKNOWN | PR body "Authority" | The quoted owner instruction ("fix all issues #619 and #620, M4 as you deem best") is relayed text; I cannot verify it. It authorizes nothing under AGENTS.md §16, and the PR does not treat it as an approval. | None needed; noted. |

## Other attacks (no defect)

1. **Scope.** `git diff origin/main...HEAD`: two files (the plan and the round-1 record). Plan hunks: both Document Control blocks, one history bullet, §7.6 row, six §13 rows, one added §15 row, §16 rows, Closure Readiness. No hunk in §8 (so §8.1 is unchanged), no OD text, no `AGENTS.md` change (0 diff lines). VERIFIED.
2. **DRAFT with PASS and a "proposed" residual vs CI.** Replicated the CI changed-plan step on this diff: `lint-plan-template.py` on the plan and the added record, `--require-canonical` on the added record, `lint-plan-integrity.py` on both: all pass. No linter checks Result vs Status (round-1 N5, still open). The standard allows `PASS` before closure; closure needs authorized residuals (standard §10), which the plan says are not yet authorized.
3. **"Must not merge before approval".** #609 merged plan 0.8.5 as `DRAFT` and #610 then approved it, so merging a draft has precedent. The 0.8.7 sentence is stricter, not in conflict.
4. **Stale text grep** (`PENDING`, `not met`, `0.8.6`, `review.md`, `Not started`, `#619`): only R2-N2 and the intended mentions remain.

## Commands run (read-only)

`git fetch`; `git diff origin/main...HEAD`; `git diff 0021fd90 HEAD -- docs/agent-contract-consolidation-plan.md`; `git log`/`git show` on the commits above; `sha256sum` of both wording files at `main`; `gh pr view 606/619/620`; `gh run view` on the five run IDs; `python scripts/lint-pr-governance.py --root . <body>` (pass); `check-agent-contract.py` (pass); `check-build-phase-adapters.py --strict` (pass); `lint-plan-template.py` and `lint-plan-integrity.py` on the plan and the added record (pass); `pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py`: 237 passed.

## Failure proof

Mutation on a scratch copy outside the worktree: line 306 of `temporal-worker-service-plan.md` changed from `CLAUDE.md §12` to `AGENTS.md §12`; `lint-plan-template.py` failed on it (missing 14 required sections and 6 maturity definitions). It also fails on the unedited file, so the trigger is that CI lints changed files. Repository evidence contradicting the plan: the round-5 review headers (R2-M1) and §8.8 item 3 (R2-M2).

## Scope boundary and limitations

Not reviewed: the security-specialist pass (still owed), the content of EG1-EG6 beyond the cited values, a re-run of `d4-report.py` or the rollback, and any owner quotation's authenticity. No cluster reads, no credentials, no edits to the plan, no push or merge. This file is the only file I wrote; it is not staged.
