# Agent Entry Points

`AGENTS.md` is the repository-wide, tool-neutral policy. Planning, building,
and review are roles; they are not permanently assigned to a vendor or model.

| Harness | Entry point | Requirement |
| --- | --- | --- |
| Codex and AGENTS-aware tools | `AGENTS.md` | Load root policy before work. |
| Claude Code | `CLAUDE.md` | Imports `AGENTS.md` and the existing Claude compatibility supplement. |
| Kilo Code | `AGENTS.md` | Configure repository instructions to include the root file. |
| Cursor/Copilot/other harnesses | `AGENTS.md` | Use a thin adapter if automatic discovery is unavailable. |

Tool adapters may add invocation syntax, but may not redefine repository
policy (guide 1.2.1). A planning agent follows Section 5 of `AGENTS.md`; the
plan standard `docs/plan-and-phase-standard.md` applies only where the guide is
silent (1.2). A review agent follows Section 6: it independently inspects the
plan, diff, tests, security, failure paths, rollback, and maturity evidence.

## Adapter files

Every adapter that loads policy does so by the path `AGENTS.md`, so installing the guide
at that path (guide 1.1.2) keeps each one working. None may permit more than the
guide. The build-phase adapters also load `docs/build-workflow.md`, which ranks
below the guide.

| Adapter file | Harness | Loads |
| --- | --- | --- |
| `CLAUDE.md` | Claude Code | `AGENTS.md` and `.claude/CLAUDE.md` |
| `.claude/CLAUDE.md` | Claude Code | Tool triggers and the citation redirect below |
| `.codex/skills/build-phase/SKILL.md` | Codex | `AGENTS.md`, the plan standard, `docs/build-workflow.md` |
| `.codex/config.toml` | Codex | MCP server settings only; no policy |
| `.kilo/command/build-phase.md`, `.kilocode/workflows/build-phase.md` | Kilo Code | `AGENTS.md`, the plan standard, `docs/build-workflow.md` |
| `.kilocode/mcp.json` | Kilo Code | MCP server settings only; no policy |
| `agent-skills/` | Skill collection | Its own `AGENTS.md` and `CLAUDE.md` are descendant files (guide 1.2.1) |

A harness that loads `AGENTS.md` is told to read shared lessons through its
Section 18 (Lessons and prohibitions): from the main branch only, as advisory
hints that it must verify. Whether each harness loads `AGENTS.md` is `UNKNOWN`
until the AL-1 D6 drill; a harness that does not load it needs a thin adapter.

## Citation redirect

`AGENTS.md` is the agents operating guide (version 3.0, plan `AOG-1`). It
replaced the operating contract 2.1 and the lean operating guide 1.3, and its
point numbers differ. Documents written before the adoption cite "`AGENTS.md`
Section N" with the numbering of 2.1, and "operating guide 2A" or "2B" with the
numbering of the lean guide. Read those citations through this table. The full
rule-by-rule mapping is
[`adoption-source-table.md`](../evidence/agents-operating-guide/adoption-source-table.md).
Historical evidence files are not edited.

| Old citation | Now in `AGENTS.md` |
| --- | --- |
| Plans and Phases | Sections 5 and 6; the plan standard applies only where the guide is silent (1.2) |
| Agent Roles Are Tool-Neutral | Section 3, and 2.1 for the owner |
| Governing Decisions | Section 13; plan approval is 6.21 and 6.22 |
| Agent Merges During App Build | Section 8, and 9.12 for the app lane |
| Maturity Register | 12.3 to 12.10 |
| Universal Build Phase | Removed (`docs/build-workflow.md` ranks below the guide) |
| Shared Agent Lessons | 18.1 to 18.3 |
| Section 0 Precedence | 1.2, 1.4 and 1.5 |
| Section 1 Evidence Standard | 12.12 |
| Section 2 Critical Platform Constraints | Section 15 |
| Section 3 Tool Triggers | `.claude/CLAUDE.md` only |
| Section 4 Core Engineering Principles | 14.6 and 14.7 (GitOps, IIR), 10.7 to 10.18 (mutations), 7.13 (migrations) |
| Section 5 Layered Ownership | 14.1 to 14.5 |
| Section 6 Approved Stack | 16.1 to 16.6 |
| Section 7 Data Plane Constraints | 16.7 to 16.11 |
| Section 8 Security and Multi-Tenancy | 17.1 to 17.3, 7.3, 7.6, 10.15 |
| Section 9 Reliability and Disaster Recovery | 17.4 to 17.6, 15.3, 15.4 |
| Section 10 Observability and Status Claims | 12.11 |
| Section 11 Change Workflow | 14.8 to 14.12, 7.1 to 7.8, 12.13 |
| Section 12 High-Risk Operations | Sections 10 and 11 |
| Section 13 Kubernetes Governance | 17.7 and 17.8 |
| Section 14 Response Contract | Section 19; tiers and security-controlling paths are 4.2 and 4.3 |
| Section 15 Prohibited | 18.4 to 18.9, 17.3, 15.3, 17.6 |
| Section 16 Glossary | Section 2; RPO and RTO are in 15.1 and `docs/platform-facts.md` |
| Lean guide Sections 1, 1A | Sections 4 and 3 |
| Lean guide 2 and 2A | Sections 5, 6 and 7 |
| Lean guide 2B | Section 9 |
| Lean guide 3 to 5 | Sections 1, 10, 11 and 13 |
