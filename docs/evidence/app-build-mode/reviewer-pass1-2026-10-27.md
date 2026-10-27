# PR 766 Reviewer, pass 1

- Role: Reviewer (fresh agent session, not a fork; not the builder or the Security Reviewer)
- Tier: A; security-relevant: yes
- Head commit: 44b50a7f77ee1ab7ab9090edfe80af37a1c5647d
- Base: 677c6828692e7fa7b74584708b18b67cacb1a137
- Date: 2026-10-27
- Verdict: CHANGES REQUIRED
- Checks: check-build-phase-adapters PASS, check-agent-contract PASS, pin matches, PR checks green (two ran, rest skipped)

## Findings

| ID | Severity | Summary |
|---|---|---|
| R1 | high | `AGENTS.md` is unchanged and still requires the security pass, protected-gate independence and owner authorization for Section 12 triggers; Governing Decisions says a row never replaces an owner authorization; standard Sections 8 and 10 forbid an exception that bypasses authorization and keep Section 12 triggers Tier A. |
| R2 | medium | "Replaces Sections 2 and 2A" revives the `AGENTS.md` rules those sections displaced; 2B also cites 2.3 and 2A.6 after replacing them. |
| R3 | medium | Service test workflows are not required checks and "skipping" counts as passing, so a failing bypass test does not block an agent merge. |
| R4 | medium | Additive weakening (new permissive policy, unprotected table, grant, role, unauthenticated route, NATS user, auth-claims schema, stream retention) stays Tier B. |
| R5 | medium | `schemas/inventory.schema.json` is a governance validator input, not app code; the schema compatibility test under `tests/` is a guard. |
| R6 | medium | The deploy-note PR touches `docs/` and so is Tier A by 2B.1, yet "gets no separate review"; Verified skips checkpoint 2. |
| R7 | medium | An agent can merge with an open material finding before the pending acceptance binds; a pending file in the app PR makes it Tier A. |
| R8 | low | The deploy PR's process is not stated. |
| R9 | low | The deploy note needs exact label words for `lint-pr-governance.py`. |
| R10 | low | Row O142 and the guide text differ; no tie-break. |
| R11 | low | The PR rollback would remove a ledger row; undeployed 2B code on rollback is not handled. |
| R12 | low | Other protected-gate test categories (idempotency, data loss, recovery, rollback) are not covered by the test exclusion. |
| R13 | info | The live request in the deploy note may need a Section 12 authorization. |
| R14 | info | Merging publishes a public image; no deploy on merge (verified). |
| R15 | info | `packages/` and `tools/` are outside 2B; confirm intent. |
