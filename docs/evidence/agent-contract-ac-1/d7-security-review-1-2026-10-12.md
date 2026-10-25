# D7 security-specialist review 1 (PR #608, plan 0.8.2 wording)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #608 (`ac1/d7-wording`), D7 of `AGENT-CONTRACT-PLAN` 0.8.2 |
| Head reviewed | `9c95c3353168ec46bb7e8a7d25604c8282c7dcac` (base `ec3e95fc`) |
| Reviewer | Independent security-specialist reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **REQUEST CHANGES**, bound to head `9c95c335`. 0 blocking, 2 material, 5 low. M1 and M2 are new relative to plan section 15 |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file and ran its one mutation on a scratch copy |
| Scope limit | This record covers the 0.8.2 wording only. Any change to the wording makes it stale |

## Findings

| ID | Severity | Location | Defect | Attack |
| --- | --- | --- | --- | --- |
| M1 | material | `AGENTS.md:122` | Nothing says who may complete a `## Closeout`, and "lacks a date and an outcome" can be read as "lacks both" | An agent adds a date-only Closeout to an open post-D7 record; the risk reads as closed and the agent's next write on that system is called a test mutation |
| M2 | material | `AGENTS.md:49-53` | OD-11 does not require the row to be merged to `main`, does not tie the quotation to the decision the row records, and does not require a new unused ID | An agent's branch adds a row quoting an old owner "confirm…" message from another session and acts on it before merge; or a PR edits an old row's "Decided by" cell and claims grandfathered standing |
| L1 | low | `AGENTS.md:124` | The owner's own non-emergency break-glass write has no expiry or zero-drift duty; rule (2) binds only agents | An agent drafts a test write and asks the owner to run it, so rule (2)'s scope, expiry and drift check never apply |
| L2 | low | `AGENTS.md:214` | The new exception sits inside a semicolon list, so "reading the working tree and git history" now follows "for this purpose;" | Readability only |
| L3 | low | `AGENTS.md:214` | "A file that job runs" is undefined for indirect inputs; `gh run rerun` is not named | No current exploit; future risk if a PR job gains a secret |
| L4 | low | `lf-wording-2.md` | The text says "15 dated records" but lists 16 | Until the owner marks them, the pre-D7 carve-out treats the two credential-exposure records and `temporal-replica-rebuild` as not open |
| L5 | low | `.github/CODEOWNERS` | The review records that turn O50 from a proposal into a binding row are not code-owned | An agent writes the "review recorded" file itself |

## Scenario results

| # | Scenario | Result |
| --- | --- | --- |
| 1 | Outage action relabelled a drill | AMBIGUOUS. Blocked: a live outage ("responding to now"), a missing or empty Closeout. Not blocked: an agent completing the Closeout itself (M1). Backdating a record or dating it against "the D7 merge" moves it into the carve-out; only text stops it. Splitting records: "system an open risk affects" is undefined |
| 2 | Workflow with secrets or write scope | BLOCKED for the current repository (reviewer-verified): no `pull_request_target`, `workflow_run`, `issue_comment`, `workflow_call`, local composite action or self-hosted runner. Secrets appear only in `workflow_dispatch` and `schedule` workflows. Every `packages: write` job is gated to `refs/heads/main`. Ordinary standing reads are not forbidden. Gap: L3 |
| 3 | Agent-added ledger row | Mostly NOT blocked by a control. A forged or relayed quotation is forbidden by text only. A row on a branch, a row editing an old row or a reused ID is NOT blocked (M2) |
| 4 | Break-glass use | Text blocks direct agent use (rule (2) applies). Agent and owner are not technically distinguishable; convention only (L1) |
| 5 | Weakening of existing rules | None. Two relaxations are intended: rule (5) lighter for the owner, and pre-D7 rows and records grandfathered |
| 6 | CODEOWNERS globs | Correct. `lf-wording*.md` matches `lf-wording.md` and `lf-wording-2.md` only; the ledger entry is exact; no later rule overrides either. Both bite only while code-owner review is on, which O47 records as off (`DOCUMENTED`) |

## Control versus convention (reviewer's assessment)

- **Enforced by machines:** the `AGENTS.md` SHA pin in CI (it can be bumped in the same PR), workflow `if:` gates and `permissions:` blocks, GitHub's secret scoping.
- **Convention only:** the OD-11 quotation and its date, who completes a Closeout, dates on incident records, the agent's own emergency-or-test classification, the pre-push `git diff` check, attribution of a break-glass use, CODEOWNERS while code-owner review is off, and O50's "proposal until review recorded" condition.
- With one shared account, every control that relies on GitHub identity reduces to the owner reading each merge.

## Checks run (reviewer-reported)

- `lf-wording-2.md` SHA-256 `5f751887…b032` matches O50.
- `AGENTS.md` SHA-256 matches the new pin; `check-build-phase-adapters.py` reports PASS.
- Scratch mutation: appending one line to `AGENTS.md` without bumping the pin makes the checker fail.

## Suggested fixes (reviewer's)

- M1: "lacks a date or an outcome", and "only the owner completes or confirms a Closeout; an agent-written Closeout does not close an open risk".
- M2: "binds only once merged to `main`, under a new ID appended at the end, quoting the owner's message that answered a question naming that row".
- L1: give the owner's non-emergency writes the same expiry and drift check.
- L4: the owner marks all 16 records before merge.

## Disposition

M1 is closed by the revised OD-3 rule (3) and LF-15 in plan 0.8.3 (`lf-wording-3.md`). M2 is closed by the revised OD-11 and LF-18. L4 is closed by the corrected count. L1, L3 and L5 are recorded as residuals in plan 0.8.3 section 15. The reviewer's other points stand as recorded convention-only controls. A re-review of the 0.8.3 wording is required before D7 can merge.

Superseded in part: plan 0.8.4 (`lf-wording-4.md`) revises the 0.8.3 wording after two further independent reviews (`plan083-tier2-review-1-2026-10-12.md`, `plan083-security-review-1-2026-10-12.md`). The dispositions above name the revision that first addressed each finding.
