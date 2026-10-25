# D7 rebuild security-specialist review 1 (PR #611, plan 0.8.5)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #611, D7 of `AGENT-CONTRACT-PLAN` revision 0.8.5 |
| Head reviewed | `1b8dfb80a287962eff13f2f9e4cfe46ce15ca434` (base `2e9e0036`) |
| Reviewer | Independent security-specialist reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **REQUEST CHANGES**, bound to head `1b8dfb80`: the contract text is sound and every limit found in it is a recorded plan section 15 residual; two medium findings sit in records that ship with the PR |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file |
| Bar | Full pass of an executable-path change; the earlier "low findings only" gate did not apply |
| Scope limit | Covers head `1b8dfb80` only |

## Verified by the reviewer

`AGENTS.md` rebuilt from the base plus the six hunks is byte-identical to HEAD and its SHA-256 equals the new pin `a2f22d61…`; the `lf-wording-5.md` hash matches O50; the §8.1 hash `19b5101b…` reproduces at both `2e9e0036` and `55f57eda` (only the Status and Approver cells differ); the O49 hash `4e7ddee2…` reproduces at `ca3486d2`; the checker passes; GitHub's codeowners errors API reports no errors.

## Findings

| ID | Severity | Location | Defect | Attack | Fix type |
| --- | --- | --- | --- | --- | --- |
| D7-S1 | medium | markings file, Effect row | Says the markings "do not change what rule (3) treats as open", but rule (3) makes older records open risks once the owner names them, and the owner named records 7 and 16 | An agent concludes that deleting the Released Temporal volumes does not touch an open risk, and does it as an ordinary or test write | Wording-fixable |
| D7-S2 | medium | PR body "Risk and rollback"; OD-9 hunk in `AGENTS.md` Section 12 | The PR edits `.github/CODEOWNERS`, so test (a) applies; the only authorization recorded is the builder's paraphrase of "start the D7 rebuild", which names no branch and no expiry (plan Section 3.1 requires both); the amended `AGENTS.md` sets no form for OD-9 authorization, unlike rule (2) | An agent treats a generic task instruction as authorization to push workflow changes | For this PR: a qualifying owner message. For the contract: carry the Section 3.1 form into OD-9 in a later revision (not in section 15) |
| D7-S3 | low | `docs/security/kubectl-access.md:90` | Drops "the owner confirms it" from rule (2)'s record duty and calls an agent's read-only use a "test mutation" | Misleads a reader of that page only | Wording-fixable |
| D7-S4 | low | rule (3); markings file | Fourteen older records closed by "the other 14 closed", which rule (3) would reject as a bare assent for a new Closeout; nothing in `AGENTS.md` points to the file; it is not code-owned | An agent edits "Open" to "Closed" undetected | Recorded limits V7 and L5 slightly worse |
| D7-S5 | info | OD-9 carve-out | Caches written by pull-request runs are "not a write"; `ci.yml` uses `setup-*` `cache:` | GitHub scopes pull-request-ref caches away from `main`; negligible today | None |

## Scenario results (reviewer)

| # | Scenario | Result |
| --- | --- | --- |
| 1 | Relabelling and Closeouts | Outage relabelled a drill: BLOCKED in wording, still relies on honest classification (backstop (3) fails closed). Agent-written Closeout: BLOCKED in wording, NOT blocked against a forged quote (recorded limit). Record added in the anchor commit: counts. Two records for one incident: each needs its own owner-quoted Closeout, fails closed |
| 2 | Workflow triggers (OD-9) | BLOCKED against the real workflows: no `pull_request_target`, `issue_comment` or `workflow_run`; every pull-request job has `contents: read` and only `GITHUB_TOKEN`; `PR_BODY` is passed through `env`; the three secret-using workflows are `workflow_dispatch` or `schedule` only. Clause (b) never fires today; clause (a) does the work. This PR is covered by (a) and its authorization is deficient (S2) |
| 3 | Ledger rows (OD-11) | Row on a branch, reused ID, edited old row, edited Decided-by cell: BLOCKED in wording, detection is review-only (recorded S3). Forged or relayed quote: NOT blocked (recorded limit). O50 meets (a) and (b); (c) with one ambiguity: the quote names "plan 0.8.5" rather than OD-3, OD-9 or OD-11 |
| 4 | Break-glass, rule (5) | An agent's use BLOCKED unless an owner message meets rule (2); an agent running the owner's kubeconfig in a shared shell is still use "by an agent"; owner's non-emergency write has no expiry duty (recorded L1) |
| 5 | Weakening | None; the mutation definition gains an "unless" clause; the OD-9 clause adds duties; stop-on-discovery, standing reads, cluster-admin and tenant scope unchanged |
| 6 | Precedence | No new circular path; a binding row could amend OD-11 and the standard ranks unqualified at item 2 (recorded S6); ADR edit path recorded V6 |
| 7 | CODEOWNERS | Patterns match exactly `gate-ledger.md`, `lf-wording.md` and `lf-wording-5.md`; `*` does not cross `/`; last-match precedence changes nothing; effective only when code-owner review is required, which it currently is not (convention) |
| 8 | Checker pin | SHA-256 of the whole file after UTF-8 decode and CRLF-to-LF; a same-PR bump alongside a weakening is not blocked; the only barriers are human review and the independent-review convention (D6 pending) |
| 9 | Markings file | No widening; the loophole is the misstatement in D7-S1 |

## Control versus convention (reviewer)

Control: CI runs the pin check (`ci.yml:223`) and the classifier triggers it on `AGENTS.md`, CODEOWNERS and the checker. Convention: everything else (owner quotes, ledger append-only, CODEOWNERS with review off, OD-9 self-checking, Closeouts).

## Reviewer's residual risks

All of plan section 15 stands. S2 shows the OD-9 authorization-form gap is real. `origin/main` was not re-fetched, so whether O50 is still the next ID at merge was `UNKNOWN` to the reviewer. No cluster checks were run.

## Builder disposition (not part of the review)

D7-S1, D7-S3 are corrected in the head that follows `1b8dfb80`; D7-S2 is closed for this PR by the owner's 2026-10-13 message authorizing pushes to `ac1/d7-rebuild` until 2026-10-13 22:00 UTC (quoted in O50), and the OD-9 authorization-form gap is carried to the next plan revision. D7-S4 and D7-S5 are recorded limits. A targeted re-review of the changed hunks is required.
