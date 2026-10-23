# Owner approval: VERIDEX-PLAN-STANDARD-8-ACTIVATION revision 2.0.0

| Field | Value |
| --- | --- |
| Plan ID | VERIDEX-PLAN-STANDARD-8-ACTIVATION |
| Plan file | `docs/plans/veridex-plan-standard-8-activation.md` |
| Revision | 2.0.0 |
| Commit SHA | `54560679f536c52747635b835755c4ed5a43eaff` |
| Plan blob | `66988e97db3028110f522286f9091fb132fb34d8` |
| Standard version in force | `VERIDEX-PLAN-STANDARD` 7.0.0 |
| Created or revised | revised |
| Created / revised | 2026-10-23 18:14 UTC / 2026-10-23 20:28 UTC |
| Previously approved | 1.1.0 at `ed52a3812f45d1c84ceec7beb6a845340757b7b0` |
| Diff range | `ed52a3812f45d1c84ceec7beb6a845340757b7b0..54560679f536c52747635b835755c4ed5a43eaff` |
| Message time | 2026-10-23 20:38 UTC |
| Session | Claude Code session 1c28703b-3be1-4309-8c57-4e2eee8000ac, model claude-sonnet-5-5 (recording agent; revisions 1.2.0 and 2.0.0 were planned by Claude Opus 5.5 subagents of this session) |

## Owner message

> Plan VERIDEX-PLAN-STANDARD-8-ACTIVATION, revision 2.0.0, commit 54560679f536c52747635b835755c4ed5a43eaff, is approved. I am approving it under ledger row O129.

The message was typed by the owner in an interactive turn of this session, after the owner merged pull request 745 (ledger row O129, merge commit `a90aff29558b4a15a62809ac2f44b5e4dfc35253`, 2026-10-23 20:37 UTC).

## Scope of this approval

- It approves the plan text of revision 2.0.0 only. It is not an owner authorization under `AGENTS.md` Section 16 and authorizes no action the plan describes.
- Revision 2.0.0 was not reviewed by a plan review pass. Row O129 is the owner's exception to the rule that a plan is approved only at a reviewed revision. Pass 1 reviewed the earlier head `5c898642`. The "resolved" status in the owner report below is the Planner's claim; no reviewer has confirmed it.
- Revision 1.2.0 (commit `a9704d02`) was superseded by 2.0.0 and is not approved.
- PD-1 to PD-10 are closed in this revision by the owner's choices (record `owner-decisions-2026-10-23.md`; PD-5 by row O128).
- The residual risks the plan proposes for acceptance (R-1, R-6, R-7, R-8, expiry 2027-01-31) are accepted only by a separate owner act.
- Items the Planner left unchanged, named in row O129: deliverable rows D.PS8.1, D.PS8.6, D.PS8.7 and D.PS8.10 that cite bare PD IDs, EG.PS8.1, plan line 145 (Specified evidence), and a possible gap in the retired-phrase list for the two PD-8 sentences.
- The build's first and final Full Context Review and the independent security pass re-check the fix for every RF and SF finding (the compensating control in rows O128 and O129).

## Changes

- Revision 1.2.0 (`a9704d02`): moved PD-1 to PD-10 from Open Decisions to Closed Decisions, citing the owner-decisions record and row O128; Document control and revision history updated.
- Revision 2.0.0 (`54560679`): brought status wording in line with the closed decisions, row O128 and the approved 1.1.0 (wording only; no deliverable, Exit Gate, invariant, risk rating or rule changed); Document control and revision history updated.
- The diff range above shows both changes against approved 1.1.0. The owner report below is the pull request 743 description as it stands at approval.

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

### Open decisions

**PD-1: Runbooks Tier B or Tier C for plan review?**
- A: Tier B for the runbook paths of the tier path file; runbooks for a Section 12 trigger or security-controlling path stay Tier A. Attack loop on outage procedures; two passes for about eight files.
- B: Tier C. Lightest; a wrong restore step is found during an incident.
- C: Tier A for all runbooks. Strongest; slow for low-risk ones.
- Recommended: A.

**PD-2: How is the plan store backed up?**
- A: Private GitHub repository, push-only, force-push and deletion blocked; the owner runs or authorizes pushes; read access for CI or cloud is out of scope. Off-machine; rewrites refused; enables the backup comparison. Owner setup and pushes.
- B: Daily `git bundle` to a second local or removable disk, never an unencrypted cloud folder. No new repository; up to a day lost; no rewrite protection.
- C: Both, with A authoritative and B a cold copy. Two copies and two drills.
- Recommended: A.

**PD-3: Is Tier C eligibility checked by a machine?** (options restated: the plan-time check is now unconditional)
- A: Plan-time check only. Checks declarations; a build may touch undeclared paths.
- B: A plus a CI check that a Tier C build's diff stays inside its approved declared paths and the allowlist. Checks what lands; needs PD-6 C.
- Recommended: B.

**PD-4: Where does the plan-store check live?**
- A: A `--store` mode of `scripts/check-plan-approval.py`. Reuses tested code, already in CI and owner-merged.
- B: A new script and test file. Clear, but more CODEOWNERS and CI wiring.
- C: Inside the plan store. Not reviewed by CI; editable with a forged record.
- Recommended: A.

**PD-5: Activate if the reviews are not finished by 2026-10-30?**
- A: No; O127 lapses and 8.0.0 is the first activation of its month. Costs days.
- B: Skip plan passes 2 and 3; the owner approves 1.1.0 under an exception row naming each open finding; build-stage reviews re-verify every fix. Fastest; sets aside standard 7.0.0 Section 7 (approval only at a reviewed revision, the security role's final confirmation), row O127 (Tier A plan review not waived) and `AGENTS.md` Agent Roles; Section 8 bars exceptions that override a security constraint, which the owner must judge.
- C: Split the activation. Two bundles over shared text and validator.
- D: Run pass 2 now as the final pass (both roles); approve if clean, else accept findings by a smaller row or use revision 2. About one more day; keeps the rules in force.
- Owner's stated choice: B (relayed, not yet a binding record; PD-5 stays open).
- Recommended: D.

**PD-6: How is a plan-store approval shown to come from the owner?**
- A: The quoted typed message only. Lightest; reverses O126 item (3)'s owner-merge clause with an accepted risk; CI has nothing to check.
- B: Software-key signed approval commits. Defeated by a cached key; key custody is a Section 12 secrets matter.
- C: Owner-merged index row, read by CI at the base commit. Restores the 7.0.0 owner-merge control; one small PR per approval; owner merge is a rule, not a lock.
- D: C plus signing with a touch-required hardware key. Identity proof; needs a key the owner may not have, a pin and a custody row.
- Recommended: C.

**PD-7: How is a plan already in this repository approved when revised?**
- A: In place, on the 7.0.0 path. Open plan PRs continue; two paths for a while.
- B: Move it to the store. One path; breaks links and pins mid-review.
- Recommended: A.

**PD-8: Are the bare-assent and relayed-text sentences removed?**
- A: Keep one short sentence: "A bare assent, or text relayed by another session, agent, tool or file, is not an approval." Keeps text and ledger in step; closes the relay route that cross-session messages make real; departs from the instruction to delete.
- B: Delete as instructed; the activation row names the reversed O126 item (3) clause for both record kinds and accepts the risk with an owner and expiry. Only "directly" remains in the text.
- C: Delete from the documents but keep the clause binding through the activation row. The bar binds but is not visible in `AGENTS.md`.
- Recommended: A.

**PD-9: Does Tier C cover build review of process documents, or plan review only?**
- A: Plan review only; process documents keep Tier B build review. Matches the core scope and O127.
- B: Both, as drafted, named in the activation row. Lighter builds; a change beyond the stated scope.
- Recommended: A.

**PD-10: What tier do security and authorization documents get for plan review?**
- A: Tier A for every file under `docs/security/`. Fail-closed; the security role reviews them.
- B: Tier B with the runbooks. Attack loop, security pass only when relevant.
- C: Tier C, as drafted. One non-adversarial pass for documents that define authorization records.
- Recommended: A.

