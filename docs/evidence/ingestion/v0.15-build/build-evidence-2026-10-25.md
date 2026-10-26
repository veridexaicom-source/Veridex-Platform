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

**Reading.** The failures are expected. The amended records are `PROPOSED` until the owner approves them. The audit script also hard-codes the v0.14 counts (86 threats, 22 boundaries, 58 rows). Under lean guide 2A.4 the builder does not edit a gate test, so updating those counts to 90, 24 and 62 is work for an independent gate-test implementer, after the owner approves the amended records. Until then, IS-0 EG2, EG3 and EG6 do not pass on the amended text. IS-0 stays closed on its retained 2026-10-03 evidence for v0.14, which this change does not rewrite.

## Validators run on this change

`lint-plan-template.py --base origin/main` and `lint-plan-integrity.py` on every changed file: pass. Other required checks run in CI.

## Later Section 12 triggers (not authorized here)

The journal bucket and its credentials; the YARA runner and any second engine (network and admission policy on scanner pods); the allowlist tables in CloudNativePG (persistence, recovery test); the `scan-exception-approver` role (auth); per-level hook-server instances (network policy). Each needs the owner's authorization when it is built.

## Reviews

Lean guide 2A.5: one Reviewer and one separate Security Reviewer, each a full-context first pass in a fresh session, then a final pass in a fresh session on the head commit. Verdicts are recorded in the pull request and in this folder.
