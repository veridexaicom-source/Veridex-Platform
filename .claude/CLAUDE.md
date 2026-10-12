# Claude Code Adapter

The operating contract is the root [`AGENTS.md`](../AGENTS.md). This file is a thin
Claude Code adapter: it adds tool paths only and never redefines or weakens any rule
of that contract. Root `CLAUDE.md` loads both files.

## Tool triggers (moved here from v1.5 Section 3)

- `/graphify` → load `.claude/skills/graphify/SKILL.md` first and follow it exactly.
- Other slash commands or skills may exist under `.claude/skills/`. Check there before
  assuming a request has no matching tool.

## Section redirect table

This file held the repository operating contract at version 1.5 through the commit
`6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba`. Citations of "CLAUDE.md Section N" (or
"§N") dated before the contract merge refer to the v1.5 text at that commit. Citations
made after the merge refer to `AGENTS.md`. Rows marked "meaning revised in v2.0" cite a
section whose rules changed; do not rely on the v1.5 meaning for new work.

| v1.5 section | Now | Note |
| --- | --- | --- |
| Header (version, scope) | `AGENTS.md` header | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 0 Precedence | `AGENTS.md` §0 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 1 Evidence Standard | `AGENTS.md` §1 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 2 Critical Platform Constraints | `AGENTS.md` §2 | Unchanged |
| 3 Tool Triggers | This file (tool triggers above) and `AGENTS.md` §3 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 4 Core Engineering Principles | `AGENTS.md` §4 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 5 Layered Ownership | `AGENTS.md` §5 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 6 Approved Stack | `AGENTS.md` §6 | Unchanged |
| 7 Data Plane Constraints | `AGENTS.md` §7 | Unchanged |
| 8 Security & Multi-Tenancy | `AGENTS.md` §8 | One sentence and one carve-out added (`cluster-admin` may also be used for an owner-authorized test mutation, Section 4); otherwise unchanged; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 9 Reliability & Disaster Recovery | `AGENTS.md` §9 | Unchanged |
| 10 Observability & Status Claims | `AGENTS.md` §10 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 11 Change Workflow | `AGENTS.md` §11 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 12 High-Risk Operations | `AGENTS.md` §12 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba`. The trigger list that `docs/plan-and-phase-standard.md` cites as "`.claude/CLAUDE.md` Section 12" is the same list at `AGENTS.md` §12 |
| 13 Kubernetes Governance | `AGENTS.md` §13 | Unchanged |
| 14 Response Contract | `AGENTS.md` §14 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| 15 Prohibited | `AGENTS.md` §15 | Unchanged |
| 16 Glossary | `AGENTS.md` §16 | Meaning revised in v2.0; citations before the D1 merge refer to the v1.5 text at commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
