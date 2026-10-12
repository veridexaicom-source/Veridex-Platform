# DRAFT ledger rows (not recorded; for the repository owner to merge)

Status: draft only. A chat statement is not a decision. These take effect only when
the owner merges them into `docs/evidence/gate-ledger.md` in the owner's own PR.
Use the next free ID on `origin/main` at merge time; `O48` was the last on 2026-10-12, so this row is `O49` unless another row lands first.
Do not reuse `O17`: it is the MinIO namespace decision on main.

## O48

Recorded on `main` by #602 (merge `81ff5635`, 2026-10-12). Not repeated here.

## O49 (AC-1 D5: owner decisions for the agent contract consolidation plan)

Records OD-1 to OD-8 of `docs/agent-contract-consolidation-plan.md` (revision 0.3.0 answers; unchanged in 0.4.0):

- OD-1, OD-4, OD-5, OD-7: as confirmed 2026-10-11 (plan section 8.1).
- OD-2 conflicts: fail closed; stop and report for evidence, security-control and
  unclassifiable conflicts; unaffected work may continue.
- OD-3 emergency authorizer: owner only, written and recorded before execution,
  at most 24 hours, second approver where one exists, post-incident review within
  3 working days.
- OD-6 hardening: risk-based, matched to the standard's tier caps; one-question cap
  dropped.
- OD-8 overlap: AGENTS.md is canonical; contradictions with the governance plan or
  AL-1 are a recorded stop; the adapter checker remains the guard.

Source: owner instruction in chat, 2026-10-11, to set OD-2/3/6/8 to industry best
practice. Condition: plan 0.4.0 passes a Tier 2 re-review before D1 is built.
