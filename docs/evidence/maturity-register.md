# Maturity Register

Where each unit and component stands. Rules: `AGENTS.md`, Maturity Register
(decision O78). Every filled cell holds a date and an evidence link; Planned is
tracker-only and is not a maturity state.

| Unit / component | Planned | Specified | Coded | Declared | Reconciled | Running | Verified |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AC-1 Agent Contract (`AGENT-CONTRACT-PLAN`) | [plan](../agent-contract-consolidation-plan.md) | 2026-10-12: approved by ledger row O49 ([gate-ledger](gate-ledger.md)) (the approval row cites no review file; the adversarial plan reviews under `agent-contract-ac-1/` end in `REQUEST CHANGES` on earlier revisions, so no approving plan-review record is linked here and checkpoint 1 is open for the reviewer to confirm) | 2026-10-13: D1 `b6aff91d` (`AGENTS.md`, 2026-10-12) and the contract checker merge `8918c64d` (`scripts/check-agent-contract.py`) | N/A: repository-only, no GitOps target | N/A: repository-only | N/A: repository-only | 2026-10-17: verdict PASS at Verified (static), [closure-record-2026-10-14.md](agent-contract-ac-1/closure-record-2026-10-14.md); ledger rows O62 (2026-10-16), O63 and O64 (2026-10-17) |
| VR-1 Verification Registry (`VERIDEX-VERIFICATION-REGISTRY-VR1`) | [plan](../Engineering%20Documents/verification-registry-vr1-plan.md) | 2026-10-10: [owner-approval-2026-10-10.md](verification-registry-vr1/owner-approval-2026-10-10.md); Tier 2 review [tier2-review-2026-10-09.md](verification-registry-vr1/tier2-review-2026-10-09.md) | 2026-10-11: PR #597 merge `2880e435` (`scripts/validate-verification-registry.py`, `docs/verification/`) | N/A: repository-only, no GitOps target (VR-1 closure record, capability maturity table) | N/A: repository-only | N/A: repository-only | 2026-10-11: [closure.md](verification-registry-vr1/closure.md) and [exit-gate-evidence-2026-10-11.md](verification-registry-vr1/exit-gate-evidence-2026-10-11.md), EG1-EG23 PASS; no gate-ledger row exists for VR-1 |

Notes. `N/A` marks a state with no target for a repository-only unit; the unit's own closure record gives the reason. Both rows record states closed before decision O78, so their Verified evidence is the earlier independent review named in each closure record, not the two-checkpoint form O78 introduced.
