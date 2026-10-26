# Ingestion plan v0.15 build step: evidence

| Field | Value |
| --- | --- |
| Unit | Build step of the ingestion gap-closure plan v0.15 (`docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex, revision 5, commit `c296119d13b18f8d6f361b25546de46b181f43c8`) |
| Approval | Owner approval quoted in pull request 752 (2026-10-25 23:43 UTC), in effect since the owner's merge at `2ecd2dd6f5581beeb9a8cb3cbd7aa4639955bf9c` (ledger rows O134 to O137) |
| Tier | A (lean operating guide Section 2A): verdict path, release path and trusted-storage gate |
| Role | Builder, Claude Code session `97954d89-50f7-489e-b094-a30ebf436a60` (`claude-opus-5-5`) |
| Base | `origin/main` at `2ecd2dd6f5581beeb9a8cb3cbd7aa4639955bf9c` |
| Change type | Documents only. No code, no manifest, no cluster change, no migration. Nothing here authorizes a build of D106 to D114 or any Section 12 action |

## What changed (annex section 9)

| Record | Change |
| --- | --- |
| Plan (`enterprise-ingestion-service-plan.md`) | v0.14 to v0.15: invariant 4 exception (OD-4a), invariant 5 (every engine and digest), invariant 21 reserved, invariant 22; D5, D28, D35, D37, D41, D49, D55, D66 amended; D106 placeholder, D107 to D114 added; quarantine review age SLI; two Section 11 bullets; EG22, EG23, EG24, EG37, EG67, EG69, EG71, EG72 amended; EG73 placeholder, EG74 to EG78 added; protected-gate list; four Section 15 rows; Section 16 rows. Status stays `PROPOSED` |
| Threat model (D4) | A10, C17, C18, G9 added; C15 extended; coverage and counts (90 threats: 86 `SPECIFIED`, 4 `ACCEPTED`); RA-1 in Accepted risks |
| SLOs (D6) | v0.15 values (OD-2) and the quarantine review age target |
| Failure matrix (D7) | W4 widened; W14 and W15 added; F-63, F-64, F-65 and F-68 added; coverage updated |
| Sandbox design (C10) | Section 4b (YARA runner, result order, rules supply chain, pinned ClamAV settings, OD-3); YARA runner test row |
| Access model (D96) | `scan-exception-approver` role; approval-record row 22 (OD-4a, OD-4b) proposed |
| Architecture (D1) | False-positive release (OD-4a, OD-4b) and appeal rules |
| Phase files | IS-2: D113, EG78. IS-3: D106 placeholder, D107, D108, D111, EG73 placeholder, EG74, EG75, OD-4a and invariant 22 in the phase invariants. IS-4: D109, EG76. IS-5: D112. IS-6: D110, EG77. IS-8: D114 (deferred). Protected gates named per phase |

Every amended record whose status was approved now reads `PROPOSED` until the owner approves the amendment by a typed message (annex section 9).

## Owner decisions applied

OD-1 (later, behind the engine interface), OD-2 (provisional values), OD-3 (no vendor samples), OD-4a (release with the named role), OD-4b (allowlist as disposition at Public and Internal only), OD-5 (row O136), OD-6 (row O137). The closure conditions of rows O134 and O135 are met in this text: EG76 is listed as protected, and the release needs the `scan-exception-approver` role, keeps the level clearance rule and adds the ordinary-user and tenant-admin cases to EG74. Both closures take effect only when the owner approves this amendment.

## Builder deviations from the approved text

Each is needed for the required checks or for internal consistency, and changes no rule:

1. **Placeholder rows D106 and EG73.** The required CI check `scripts/lint-plan-integrity.py` rejects gaps in D and EG numbering, so the reserved IDs get rows labelled reserved, with no work and never counted as passed, placed in IS-3. The other reserved IDs (D115, EG79, EG80, C16, C19, F-59 to F-62, F-66, F-67, K14, K15, TX10) are named only in the annex, because the linter rejects references above the highest row.
2. **D114 assigned to IS-8 and cited by EG61.** The same check requires every deliverable to have a phase and a gate. D114 stays deferred until unit 86 exists, and the residual-risk register (EG61) tracks it.
3. **D107 does not depend on D52.** D52 is in IS-4 and D107 in IS-3, and the check forbids a later-phase dependency. The custody requirement stays in the D107 text.
4. **Boundary W15 and row F-68 (journal write).** The approved annex requires the journal write before acknowledgement, but the failure matrix had no boundary for it, so EG6 ("every external-call boundary has a row") would have a gap. F-68 is the next free ID and only restates the annex rule.

## Not applied (open low findings from the plan review)

R44 (an EG65 row for the per-level staging case) and S37 (journal write order for revocations) are low findings the plan did not adopt. They stay open and are listed here for the next revision. R42, R43 and S38 were settled by OD-4b and row O137.

## IS-0 static gates re-run (annex section 9)

Command, from the repository root on the build branch with the working tree holding exactly this change: `python scripts/audit-ingestion-phase-is0.py`. Exit code 1. Output:

- EG1: PASS
- EG2: FAIL, "D1 is not approved"
- EG3: FAIL, "ingestion-threat-model.md is not approved", "ingestion-scanner-sandbox-design.md is not approved", "threat register has 90 rows with statuses ['ACCEPTED', 'SPECIFIED']; expected 86 and no OPEN"
- EG4: PASS
- EG5: PASS
- EG6: FAIL, "D7 is not approved", "expected 22 boundaries and 58 rows, found 24 and 62"
- EG7: PASS
- EG63: PASS
- EG8: PASS
- Phase IS-0 audit: FAIL

**Reading.** EG5 and EG63 also pass only because the script does not check the status of D6 and D96, which are now `PROPOSED` too; by their own wording they do not hold until the owner re-approves those records (finding BR4). The listed failures are expected. The amended records are `PROPOSED` until the owner approves them. The audit script also hard-codes the v0.14 counts (86 threats, 22 boundaries, 58 rows). Under lean guide 2A.4 the builder does not edit a gate test, so updating those counts to 90, 24 and 62 is work for an independent gate-test implementer, after the owner approves the amended records. Until then, IS-0 EG2, EG3 and EG6 do not pass on the amended text. IS-0 stays closed on its retained 2026-10-03 evidence for v0.14, which this change does not rewrite.

## Validators run on this change

`lint-plan-template.py --base origin/main` and `lint-plan-integrity.py` on every changed file: pass. Other required checks run in CI.

## Later Section 12 triggers (not authorized here)

The journal bucket and its credentials; the YARA runner and any second engine (network and admission policy on scanner pods); the allowlist tables in CloudNativePG (persistence, recovery test); the `scan-exception-approver` role (auth); per-level hook-server instances (network policy). Each needs the owner's authorization when it is built.

## Fix round 1 (after the first full-context passes)

Records: `build-review-reviewer-pass1-2026-10-25.md` (CHANGE_REQUEST, BR1 to BR3 medium) and `build-review-security-pass1-2026-10-25.md` (FAIL, BS1 to BS6 medium). Every material finding is fixed once, as follows:

| Finding | Fix |
| --- | --- |
| BR1, BS1 (tenant admins and the role) | The role is granted only by the platform owner, never to an agent or a tenant admin, and a tenant admin cannot grant it. Tenant admins cannot read or create entries, with or without the role. A delegated token never carries the role. Applied in the access model, plan Section 11 and threat C17. EG74 gains self-grant and delegated-token cases |
| BR2, BS2 (OD-4b match rule) | Entries serve as the disposition only at Public and Internal, only when unexpired, unrevoked entries match every detection of a current verdict by name at or above their floor, and only if no matching entry's creator uploaded the document (checked at use). Applied in the architecture, access-model row 22, invariant 4, D107 and EG69. EG74 gains four cases |
| BR3, BS4 (custody chain) | D107 depends on D105 (IS-3, hash-chained audit) and states hash-chained custody, the alert and the journal. EG74 gains a tamper case |
| BS3 (revoke fails open) | F-68 and D107: a create takes effect only after its journal write, and a revoke suspends the entry in the database at once. EG74 gains a "journal down during revoke" case. This also settles S37 |
| BS5 (all-match, YARA network) | D111 and sandbox 4b: all-match scanning on, with heuristic precedence set so a heuristic alert is never hidden. Release needs an all-match verdict (invariant 4, architecture, EG69). The YARA runner text now says it shares the pod network and reaches only the pod's egress list, and its test row matches |
| BS6 (EG76 and hooks) | Usage totals count Public, Internal and Confidential only (D109, EG76, G9, Section 15). EG76 states that status events are partitioned and the usage event carries no level. D112 and A10 restore "own instance, staging prefix, credential and key; no shared staging bucket". EG37 gains the `session_url_authz` and `staging_per_level` cases, which also covers R44 |

Lows fixed in the same round: BR5 (Approvers and maturity notes), BR6 (`ASSUMED` labels on D107, D110, D113, EG78), BR7 (holder versus uploader wording), BR8 (D95 dependencies, closure manifest row, EG27 and EG62 exclude reserved and deferred rows), BR9 (sandbox deliverables row and result order; F-68's gate now has its case), BS7 (invariant 18 names the status-event fields), BS8 ("every engine" means the engines enabled in Git at verdict time), BS9 (IS-3 closure excludes EG73). BR4 is answered in the IS-0 reading above. BR10: writing releases to the journal is kept, because it is stricter than annex section 1, and the access model says so.

**Protected-gate specification.** The protected gates EG37, EG69, EG74 and EG76 (and the unprotected EG27 and EG62) changed in this round at the reviewers' request. The builder wrote the text, but it is a proposal: under lean guide 2A.4 the owner becomes their specification owner by approving the amended records. Executable gate tests are still for an independent implementer.

**For the owner.** BS6 left a choice: usage totals now leave out Restricted and Executive Only, so that EG76 can pass honestly. The cost is that billing for those levels needs another source (Section 15 row). The other option is to count them and drop the "one Restricted upload" threshold from EG76. That would weaken a protected gate, so this round did not take it.

## Fix round 2 (after the final passes)

Records: `build-review-reviewer-final-2026-10-25.md` (APPROVE WITH NON-MATERIAL FINDINGS, BR11 to BR14 low) and `build-review-security-final-2026-10-25.md` (FAIL, BS10 and BS11 medium). A material finding at a final pass means one fix and one more fresh full-context pass per role (lean guide 2A.5). This is the third and last pass each role may take without the owner's typed reason.

| Finding | Fix |
| --- | --- |
| BS10 (self-release through an agent) | For the release and allowlist rules, the uploader is every principal in the upload's delegation chain (the subject and any actor). Applied in the access model, the architecture, invariant 4 and plan Section 11. EG74 gains the delegated-upload case |
| BS11 (engine off by agent merge) | Turning an engine off, removing or replacing a ruleset, or loosening a D111 setting is a Tier A security-control change that only the owner merges (lean guide 2A.8). A CI check (part of D108) refuses an engine-off or ruleset-removal change unless a ledger row names it. Applied in D108, sandbox 4b, plan Section 11, threat C18 and the RA-1 row. EG75 gains the CI case |
| BS12, BR13 (ruleset floor) | Invariant 4 states the floor and the creator check; EG74 gains a below-floor case |
| BS13, BR11 (YARA network wording) | Plan Section 11 now matches sandbox 4b |
| BS14, BS7 remainder (invariant 18) | The status event may carry only the overlay flags of the D1 table, plus the D49 envelope fields |
| BR12 (which chain D114 anchors) | D114 and its risk row name both chains (D52 and D105) |
| BR14 (create while the journal is down) | EG74 gains the case |

`UNKNOWN`: how the Auth Service records a delegated token's subject and actor. BS10's fix states the rule; the D98 claims contract must carry both principals before D107 is built.

## Fix round 3 (after the third passes, on the owner's typed reason)

Records: `build-review-reviewer-pass3-2026-10-25.md` (APPROVE WITH NON-MATERIAL FINDINGS, BR15 to BR17 low) and `build-review-security-pass3-2026-10-25.md` (FAIL, BS15 medium). The owner's reason for one more fix and one more Security Reviewer pass is quoted in the PR 754 comment of 2026-10-26 00:30 UTC.

| Finding | Fix |
| --- | --- |
| BS15, BR15 (engine-change guard) | The guard covers all four changes: engine off, a ruleset removed, a ruleset replaced or narrowed, and a D111 value looser than its pinned baseline. The rules and settings live in this repository. Before any engine is enabled, D108 puts their paths on the owner-only merge list (a CODEOWNERS entry and a ledger row, both owner-merged). The CI check is a backstop to lean guide 2A.8 and accepts only a ledger row already on the base branch from an earlier pull request. Applied in D108, plan Section 11, sandbox 4b and threat C18. EG75 tests all four changes, including a row that arrives in the same pull request |
| BR16, BS17 (row 22 and D107 terms) | Access-model row 22 now says current all-match verdict, at or above the ruleset floor, and the delegation chain. D107 says the holder is not in the upload's delegation chain |
| BS16 (delegation chain carried) | D107: the upload record keeps the full delegation chain from the claims. That needs an addition to the D98 contract before D107 is built; D98 itself is not changed, so IS-0 is untouched. EG74 gains the holder-as-actor and two-agent cases |
| BR17 (EG75 method) | EG75 names the CI mutation test (static) as the method for the change guard |

**Protected-gate specification (all rounds).** Fix rounds 1 to 3 changed the protected gates EG37, EG69, EG74, EG75 and EG76 at the reviewers' request. The text is a proposal until the owner approves the amended records (lean guide 2A.4).

## Reviews

Lean guide 2A.5: one Reviewer and one separate Security Reviewer, each a full-context first pass in a fresh session, then a final pass in a fresh session on the head commit. Verdicts are recorded in the pull request and in this folder.
