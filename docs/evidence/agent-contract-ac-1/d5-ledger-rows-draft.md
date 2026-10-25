# DRAFT ledger row for D5 (not recorded; for the repository owner to merge)

Status: draft only. A chat statement is not a decision. This row takes effect only
when the owner merges it into `docs/evidence/gate-ledger.md` in the owner's own PR,
after the plan is approved at a frozen revision and reviewed (Tier 2 review finding
B3, M11). `O48` is already recorded on `main` (#602, merge `81ff5635`); this row
takes the next free ID on `main` at merge time (O49 at the time of writing). Do not
reuse `O17`: it is the MinIO namespace decision.

## Row text (fill the bracketed values when the plan revision is frozen)

| ID | Date (UTC) | Conflict | Decision | Decided by |
| --- | --- | --- | --- | --- |
| [next free ID] | [date] | The operating contract exists in two files with different reach (`AGENTS.md` for every harness, `.claude/CLAUDE.md` v1.5 for Claude Code), and v1.5 rules are cited as "CLAUDE.md §N" across the repository. `AGENT-CONTRACT-AC-1` plans to merge them. | Owner decisions OD-1 to OD-10 are recorded **exactly as worded in section 8.1 of `docs/agent-contract-consolidation-plan.md` in the approved plan on `main` at commit [main commit SHA], plan file blob [blob SHA], revision [rev], whose section 8.1 text has SHA-256 [hash] (reproduced by the extraction command stated in section 8.1)**, with the `AGENTS.md` blob that was reviewed [blob SHA] (D1's base must equal it), and the listed-fix wording in `docs/evidence/agent-contract-ac-1/lf-wording.md` (SHA-256 [hash]; this row's hash must equal the committed file's). Applying the standard's risk tiers to ad hoc agent work (OD-6) is recorded as a deliberate choice stricter than the standard. v1.5 is superseded as the operating contract by the merged `AGENTS.md` v2.0 and stays as an adapter. Terraform is removed from the layer list (OD-4) and its machines concern is reassigned as stated in the plan's section 8.3 row for section 5. This row takes effect when D1 merges; until then the current text (v1.5 and the current `AGENTS.md`) controls, and afterwards the merged contract text controls over this row and over the plan. If D1 is reverted, a superseding row records that this row is paused until D1 is re-merged. | [Repository owner, session/date: the owner's own words, quoted; the OD-9 and OD-10 wording was proposed by the builder under the owner's delegation of 2026-10-12 and is confirmed here only if the owner says so] |

Condition: plan [rev] passes a Tier 2 re-review by a different model before this row
is merged; D1 is not built before the row and `lf-wording.md` are on `main`.
