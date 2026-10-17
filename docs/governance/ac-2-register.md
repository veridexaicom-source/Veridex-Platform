# AC-2 Register

This file is the register for the planned phase `AGENT-CONTRACT-AC-2` of
`AGENT-CONTRACT-PLAN` (`docs/agent-contract-consolidation-plan.md`). It exists
because of the owner's instruction, recorded in ledger rows O71 item (4) and
O72 item (3), to register AC-2 as a planned phase, and a further message of
2026-10-17, relayed to the Builder as the owner's message (whether the owner
typed it is `UNKNOWN`), asking for this file. It lists one phase. It is a
record, not a plan.

## Entry

| Field | Value |
| --- | --- |
| Phase ID | `AGENT-CONTRACT-AC-2` |
| Parent plan | `AGENT-CONTRACT-PLAN` |
| State | `PLANNED`: registered, with no plan file, not started, not approved |
| Owner | Repository owner (owner of section 15 row 36, per O59; no ledger row names a phase owner) |
| Registered | 2026-10-17, by the Builder, on the owner's relayed request |
| Scope | As stated in the closure-phase cell of section 15 row 36: close validator gap `VG-1` through referential-integrity checks for cited ledger-row IDs and evidence file names in plans and pull request bodies. Nothing else. Row 36's gap text also names validators that do not read plan Status, Result values or approval text; whether AC-2 covers that is for its plan |
| Source decisions | Ledger row O59 (names the phase as the closure phase of `VG-1`), O71 item (4) (the owner's instruction to register it), O72 item (3) (the owner's conditional decision to close row 36 and accept its risk once the registration is formally logged; O72 records the condition as not met) |
| Plan file | None yet. A plan must be written from the canonical scaffold of `docs/plan-and-phase-standard.md` and approved by the owner before any build |

## Rules

- Registering a phase does not approve its plan, authorize its implementation
  or change any section 15 expiry.
- Merging this file does not by itself meet the condition of O72 item (3) or
  close section 15 row 36. Row 36 stays open, with expiry 2026-11-12 and O59's
  authorization, until a binding ledger row records this registration and
  closes it.
- An entry should change only by a pull request that cites the ledger row
  recording the owner's decision.
