# Owner approval: VERIDEX-PLAN-STANDARD-8-ACTIVATION revision 3.0.0

| Field | Value |
| --- | --- |
| Plan ID | VERIDEX-PLAN-STANDARD-8-ACTIVATION |
| Plan file | `docs/plans/veridex-plan-standard-8-activation.md` |
| Revision | 3.0.0 |
| Commit SHA | `557e47a647495f872413108300aa3bc356daf4d0` |
| Plan blob | `b4fecf118914b0eca7f9bdb362b2545d87a51436` |
| Standard version in force | `VERIDEX-PLAN-STANDARD` 7.0.0 |
| Created or revised | revised |
| Created / revised | 2026-10-23 18:14 UTC / 2026-10-24 12:15 UTC |
| Previously approved | 2.0.0 at `54560679f536c52747635b835755c4ed5a43eaff` |
| Diff range | `54560679f536c52747635b835755c4ed5a43eaff..557e47a647495f872413108300aa3bc356daf4d0` |
| Message time | 2026-10-24 12:25 UTC |
| Session | Claude Code session 1c28703b-3be1-4309-8c57-4e2eee8000ac, model claude-sonnet-5-5 (recording agent; revision 3.0.0 was planned by a Claude Opus 5.5 subagent of this session) |

## Owner message

> Plan VERIDEX-PLAN-STANDARD-8-ACTIVATION, revision 3.0.0, commit 557e47a647495f872413108300aa3bc356daf4d0, is approved. I am approving it under ledger row O130.

The owner typed this message in an interactive turn of this session, after the owner merged pull request 747 (ledger row O130, merge commit `55c98e6464b752743991aa7fca6ddd9eb7f8690e`, 2026-10-24 12:23 UTC). The same message was typed earlier, before that merge; it was not treated as the approval, and the owner re-sent it after the merge.

## Scope of this approval

- It approves the plan text of revision 3.0.0 only. It is not an owner authorization under `AGENTS.md` Section 16 and authorizes no action the plan describes.
- Revision 3.0.0 was not reviewed by a plan review pass. Row O130 is the owner's exception to the rule that a plan is approved only at a reviewed revision. The "resolved" status in the owner report below is the Planner's claim; no reviewer has confirmed it.
- Decision PD-11 (no plan-store backup for now; D.PS8.8 and EG.PS8.8 removed) is closed in this revision by the owner's record `owner-decisions-2026-10-24-backup.md`.
- Residual risk R-10 (the plan store has no backup) is proposed for acceptance with expiry 2026-11-30; the residual risks R-1, R-6, R-7 and R-8 are proposed for acceptance with expiry 2027-01-31. None is accepted by this message; each needs a separate owner act.
- `AGENTS.md` Section 9 (backup, restore and a recovery test for every stateful component) is not met for the plan store while R-10 stays; the owner chose this in PD-11.
- The build's first and final Full Context Review and the independent security pass re-check the fix for every RF and SF finding and the removal of the backup rule (the compensating control in rows O128, O129 and O130).

## Changes

- Revision 3.0.0 (`557e47a6`): records PD-11 as closed; removes D.PS8.8 and EG.PS8.8 (withdrawn in the ID registry) and the text that existed only because of them; drops the backup requirement in the other deliverables that restated it; adds R-10; Document control and revision history updated.
- Revision 2.0.0 (`54560679`) was approved on 2026-10-23 (record `owner-approval-2026-10-23-rev2.0.0.md`). The diff range above shows the change against it.
- The owner report below is the pull request 746 description as it stands at approval.

## Owner report

Records: A = [plan-review-pass1-adversarial-2026-10-23.md](https://github.com/veridexaicom-source/Veridex-Platform/blob/68ca1d97/docs/evidence/plan-standard-v8-activation/plan-review-pass1-adversarial-2026-10-23.md); S = [plan-review-pass1-security-2026-10-23.md](https://github.com/veridexaicom-source/Veridex-Platform/blob/68ca1d97/docs/evidence/plan-standard-v8-activation/plan-review-pass1-security-2026-10-23.md). Severities are copied from the records. "Resolved" means revision 1.1.0 specifies the fix; pass 2 confirms it. Where a fix depends on the owner choosing the recommended option, the last column says so, and another choice turns the finding into one proposed for acceptance in activation row item (9).

### Findings

| ID | Severity | Status | Failure | Review record | Closed in 1.1.0 by |
| --- | --- | --- | --- | --- | --- |
| RF-1 | medium | resolved | A build PR can add its own index row and pass; the workflow change was called conditional | A | 8.3, D.PS8.7, EG.PS8.7: index read at the base commit; a PR that adds an index row and cites a reference fails; workflow change certain; unconditional `.github/` preflight row. Index part depends on PD-6 C |
| SF-4 | medium | resolved | Same bypass; where CI reads the index was unstated | S | As RF-1; both workflows pass the base SHA, `pr-governance.yml` gets full history; a reference to another plan's row fails; no `--base` fails closed; index added to CODEOWNERS and the Agent Merges sentence |
| RF-2 | medium | resolved | D.PS8.7 could be withdrawn although its rule is deterministic | A | Plan reference, tier and approval date checks are unconditional; PD-3 and PD-6 withdraw only the diff and index parts |
| RF-3 | medium | resolved | No gate for "a Tier C plan names every path"; path list undefined; EG tests a proxy | A | D.PS8.10 tier path file (pinned, Planner owns it); EG.PS8.6 plan-time cases; Invariant 3 remapped; EG.PS8.11 |
| SF-6 | medium | resolved | Undefined path list; name-only diff misses renames and deletions; security docs drop to Tier C | S | Fail-closed allowlist with CODEOWNERS and pin sets read at run time; `--name-status --no-renames`, all statuses; rename and delete mutations; PD-10 for security docs |
| RF-4 | medium | resolved | The draft lowers build review of process documents to Tier C, beyond scope | A | PD-9 (recommended A, plan review only); EG.PS8.1 asserts the table's build column. Depends on PD-9 A |
| RF-5 | medium | resolved | Security documents cited by `AGENTS.md` qualify as Tier C | A | PD-10 (recommended A, `docs/security/` Tier A); on the tier path file. Depends on PD-10 A |
| RF-6 | medium | resolved | Removing the sentences conflicts with row O126 item (3); no recorded decision; checker keeps `is_bare_assent` | A | PD-8; row item (3) names each changed clause per record kind; the checker keeps bare-assent rejection in both modes. Under PD-8 B the clause reversal is proposed for acceptance with an expiry |
| SF-1 | medium | resolved | Same clause reversed without being named; Section 16 does not reach approvals | S | As RF-6; AC-2 attack in the final security pass (EG.PS8.9) |
| RF-7 | medium | resolved | Rollback untested and undefined for store-approved plans | A | Section 14 defines the successor change and keeps store acceptance until no such packet is open; EG.PS8.10 rehearses it |
| RF-8 | medium | resolved | No restore procedure; no detection of a stale or rewritten backup | A | `docs/runbooks/plan-store-restore.md` (D.PS8.8); store check compares with the backup, reports unbacked commits and blocks an unbacked approval; Section 10 table replaces N/A. Backup comparison depends on PD-2 A |
| RF-9 | medium | resolved | The drill's clone and protection read are unauthorized credentialed reads | A | Preflight row: the owner, or a session the owner names, runs them, expiry at most 24 hours |
| RF-10 | medium | resolved | `.github/PULL_REQUEST_TEMPLATE.md` and the store README missed | A | Both in D.PS8.2 and D.PS8.8; `.github/` preflight row |
| RF-11 | medium | resolved | No defined phrase list; retired-rule list incomplete | A | Section 8.1 lists retired phrases and required content; the validator scans them in CI (EG.PS8.2) |
| SF-2 | medium | resolved | Store check trusts local git: replace, graft, HEAD, gitfile | S | 8.3: `GIT_NO_REPLACE_OBJECTS=1`; refuse replace refs, grafts, alternates, shallow, redirected `.git`; read objects at `refs/heads/main`; one mutation each (EG.PS8.6) |
| SF-3 | medium | resolved | Store config and hooks can run commands, also for the owner | S | 8.3: refuse hooks and command-bearing keys; hardened git flags and cleared variables; runbook: check first, push with `--no-verify` from a clean shell |
| SF-5 | medium | resolved | The Tier C diff check uses the PR's self-declared tier | S | Index row carries the approved tier and declared paths; CI compares them. Depends on PD-6 C and PD-3 B |
| SF-7 | medium | resolved | Retained validator and manifest entries can be dropped unseen | S | Section 8.1 names the 17 retired entries; the other 52 and all 44 manifest sentences are frozen in the tests (EG.PS8.3, EG.PS8.5) |
| SF-8 | medium | resolved | Store review records and the owner report can be changed later | S | Add-only review records; owner-report severities must match the latest review record; review-set hash in the index. New forged records stay residual R-8 |
| SF-9 | medium | resolved | No secret scan for store records; new backup destinations | S | Store check runs the shared key patterns of `lint-secret-register.py` before any push; no unencrypted cloud-synced copy; row item (10) |
| RF-12 | low | resolved | PD-5 B and PD-2 C were not real as written | A | B now names its exception row and gate change; C names A as authoritative |
| RF-13 | low | resolved | Revised time later than the commit | A | 1.1.0 revised 19:24 UTC, commit 19:24:23 UTC; store check fails a Revised time after the commit time |
| RF-14 | low | resolved | DF-9 wider: Section 7 restates Section 10 wrongly | A | Section 7 points to Section 10 and restates nothing (EG.PS8.1) |
| RF-15 | low | resolved | Invariant 6 contradicted PD-7 A | A | Reworded to the authority of the standard text |
| RF-16 | low | resolved | No evidence validity; no merge-time assertion | A | Validity stated in Section 6; EG.PS8.9 asserts the merge time or first-of-month |
| RF-17 | low | resolved | AC-2 and AC-5 had no named test | A | AC-2 attack in the final security pass; AC-5 mutation in EG.PS8.3 |
| SF-10 | low | resolved | "Replace item (3)" too broad; index missing from Agent Merges sentence | S | Row item (3) names the exact clauses; index sentence pinned |
| SF-11 | low | resolved | Exception B lapse, withdrawn checks, O127 unpinned, 23:59:30 | S | Row items (4), (6), (9); EG.PS8.3 and EG.PS8.9 pin O127; merge must be before 23:59:00 |
| SF-12 | low | resolved | Plan reference SHA-256 undefined over bytes; CRLF clone | S | SHA-256 over `git cat-file blob` bytes; CRLF clone case in EG.PS8.6 |
| SF-13 | low | resolved | Touch-required hardware key not considered | S | PD-6 option D |
| SF-14 | low | resolved | Store read access for CI or cloud needs a credential | S | Out of scope (Section 3.2, PD-2 A) |
| RF-18 | info | resolved | Draft author session's independence unstated | A | Section 8.7 and Protected Gate Ownership exclusions |
| RF-19 | info | resolved | Notes: length, header, timeline, exception B, HEAD reachability | A | Timeline and exception B handled; length about 410 lines; `AGENTS.md` header unchanged as in 7.0.0; store mode uses `refs/heads/main` |
| R-10 | medium | open | Plan store has no backup (owner decision PD-11); recovery control of AGENTS.md Section 9 not met for the store | Plan 3.0.0 Section 15 | Proposed for acceptance, expiry 2026-11-30 |

### Planner findings on the draft

Raised by the Planner in draft `08c40268`; pass 1 reproduced all eleven and agreed each severity (record A). The bundle fixes each (plan Section 8.1).

| ID | Planner severity | Defect | Fix in the plan |
| --- | --- | --- | --- |
| DF-1 | high | Plan-store records have no machine check | D.PS8.6 |
| DF-2 | high | Nothing replaces "SHA reachable from main" | D.PS8.6; PD-2; PD-6 C |
| DF-3 | high | Dropping the owner-merge proof reverses row O126 item (3) without naming it | PD-6; row item (3) |
| DF-4 | medium | No rule for approving a revised in-repo plan | PD-7 |
| DF-5 | medium | A local-only store breaks the Repeatable rule | PD-2 |
| DF-6 | medium | The plan lint skips plan-store plans; the 7.0.0 archive is linted as a plan | D.PS8.4, D.PS8.6 |
| DF-7 | medium | Stale restatements, plus the PR template | D.PS8.2 |
| DF-8 | medium | Only "directly" guards against a relayed approval | PD-8 |
| DF-9 | low | Section 7 Tier C paragraph restates Section 10 wrongly | D.PS8.1 |
| DF-10 | low | A "Revision note" calls the text a draft | D.PS8.1, D.PS8.3 |
| DF-11 | low | Build workflow version and Revised time not moved | D.PS8.2 |

### Revision 3.0.0 (this change)

- PD-11 closed by the owner on 2026-10-24: no plan-store backup for now; D.PS8.8 and EG.PS8.8 removed; a store approval counts without a backup. PD-2 stays closed and is superseded by PD-11.
- R-10 (medium): a lost or corrupted plan store loses every plan, review record and approval record in it, and AGENTS.md Section 9's backup, restore and recovery-test requirement is not met for the store. Proposed for acceptance with expiry 2026-11-30; accepted only by a separate owner act.

### Open decisions

None open.


