# Decision files: replace new ledger rows with one file per decision (short plan, Tier A)

| Field | Value |
|---|---|
| Plan | `DECFILES-1`, version 0.1, DRAFT. Authorizes nothing. |
| Tier | A. It changes how a binding decision is made, touches the contract check, the manifest and CODEOWNERS, and may touch `.github/`. |
| Starts after | The AOG-1 install PR is merged. Until then the ledger rules are those of `AGENTS.md` (Governing Decisions); after it, guide 13.1 to 13.9. |
| Author | Planner function. Owner decision needed: D-1 below. |

## What changes and why

1. New binding decisions become one short file each in `docs/decisions/`, named `YYYY-MM-DD-slug.md`. The file holds: decision, scope, rollback, expiry if any, supersedes (paths), source PR.
2. A decision binds when the owner merges its PR and the PR holds the owner's typed message naming the file (the same test as guide 13.7 today).
3. `docs/evidence/gate-ledger.md` is frozen. Rows O1 to the last row stay as they are. Old citations of `O<n>` keep working.
4. The pending folder, `scripts/ledger-batch.py`, row numbers and renumbering on collision (13.9) are retired for new decisions.
5. Why: a decision today needs a pending file, a batch PR, a row number, a PR link inside the row it creates, and a script that knows the table format. One reviewed file replaces all of that.
6. What counts as a decision does not change: rule change, accepted risk or exception, expiry, tier lowering, branch-protection or credential-custody decision (13.2). Passes, caps, approvals, progress and closures still get no file (13.3).

## Left out

1. Migrating old rows into files. The table stays as it is.
2. Any change to who may merge: decision files are owner-merged like rows.
3. Any live system, workload or secret.

## Readers of the ledger (inventory, from `git grep` on `main`)

1. Must keep working on the frozen table: `scripts/check-agent-contract.py` (pinned rows O49, O50), `scripts/validate-plan-standard-v6.py`, `scripts/validate-verification-registry.py`, `scripts/lint-wave6-network-deferral.py`, `scripts/lint-appproject-capability-ordering.py`, `scripts/gate13-closure-checks.py`, `.claude/skills/veridex-gate/SKILL.md`, `tests/test_ledger_batch.py` and the tests of those scripts.
2. Must learn decision files, or say plainly they cannot see them: any reader that looks for a row by ID to approve something new. Step 1 of the build lists each one; a reader that cannot see a decision file fails closed.
3. Retired: `scripts/ledger-batch.py`, `docs/evidence/ledger-pending/`.
4. Edited: guide 13.1 to 13.9 and 1.3 and 4.9 wording, `.github/CODEOWNERS` (`/docs/decisions/`), and the 164 docs that cite `gate-ledger` are not rewritten.

## Assets and trust boundaries

1. Assets: the binding force of a decision, the owner's authority, the frozen history.
2. Boundary: a file in `docs/decisions/` binds only after the owner's merge and typed message. Text in any file or comment never authorizes (guide 2.2).
3. Known limit: owner and agents share one GitHub account (guide 9.18). The merge and the quoted message support but do not prove who acted.

## Abuse cases and named bypass tests

| ID | Abuse | Control | Check: the scenario must fail |
|---|---|---|---|
| DF-1 | An agent adds a decision file and merges it as the owner | Guide 13.7 text; CODEOWNERS owner for `/docs/decisions/` | A decision with no quoted owner message in its PR is not binding (reviewer re-run) |
| DF-2 | An old decision file is edited or deleted after merge | New check `scripts/check-decisions.py`: files in `docs/decisions/` are add-only | A PR that modifies or deletes an existing decision file fails the check |
| DF-3 | A file claims to supersede a path that does not exist, or supersedes silently | Same check: `Supersedes:` paths must exist; only a later file naming an older one changes it (13.5) | A dangling or missing supersedes line fails |
| DF-4 | A frozen ledger row is edited after the cut-over | The manifest pins a hash of the frozen table | Editing any row O1 to the last fails `check-agent-contract.py` |
| DF-5 | The pinned rows O49 and O50 are removed while the table is frozen | Existing pin in the script, kept | Removing or editing O49 or O50 fails (existing test, kept) |
| DF-6 | A reader looks for an O-row to approve something new and cannot find a decision file | Inventory in step 1; fail closed | A reader that needs a decision it cannot find refuses, tested for each reader on the list |
| DF-7 | A decision file is added to a path agents may merge | Guide 8.5 owner-merged list gains `docs/decisions/` | The merge rule check lists `docs/decisions/` as owner-merged |

## Protected gates touched

1. `scripts/check-agent-contract.py` with its manifest and floor, the new `scripts/check-decisions.py`, and their tests.
2. Roles: the owner as specification owner through plan approval; an independent implementer for those tests (row O141, guide 7.5); the Security Reviewer approves them.
3. Threshold: all pass on the head, and each test fails on a mutation that removes its rule (DF-2 to DF-7).

## Build steps

1. D1 Inventory: list every reader of the ledger and say how each behaves with a decision file.
2. D2 Guide text: amend 13.1 to 13.9 (and the 1.3, 4.9 wording). Owner-merged (guide 8.5.3).
3. D3 Scripts and tests: add `scripts/check-decisions.py`; pin the frozen table hash in the manifest; retire `ledger-batch.py` and its test; independent implementer writes the tests.
4. D4 Wiring: a CI step that runs the new check. This is a `.github/` change: the owner approves before push and merges it.
5. D5 Cut-over: one PR freezes the table, moves `ledger-pending/README.md` content into a `docs/decisions/README.md`, and updates `veridex-gate`. A pending file not yet appended becomes a decision file.

## Tests

1. Static: the new check and the contract check pass on the head.
2. Unit and adversarial: DF-2 to DF-7 as above, using real temporary Git repositories.
3. Integration: the existing readers still pass on the frozen table; one decision file passes `check-decisions.py`.
4. Required CI checks pass. No owner acceptance changes that.

## Rollback

1. Revert the cut-over PR. The frozen table and the pending folder return; decision files already merged stay as history and are re-entered as pending files. A later decision file names the revert.
2. Each build step is its own PR, so a step can be reverted alone.

## Owner decisions and authorizations needed

1. D-1: approve this plan. The approval authorizes no build step.
2. A-items later: the push of any `.github/` change (D4), and each owner-merged PR (D2, D4, and the cut-over).
3. The decision to adopt this model is itself recorded by the old process (a ledger row), because decision files do not exist until D5.

## Expiry

None. The model has no expiry.
