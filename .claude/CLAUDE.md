# Claude Code Adapter

The operating rules are the root [`AGENTS.md`](../AGENTS.md), the agents operating guide.
This file is a thin Claude Code adapter: it adds tool paths only and never redefines or
weakens any rule of that guide. Root `CLAUDE.md` loads both files.

## Tool triggers (moved here from v1.5 Section 3)

- `/graphify` → load `.claude/skills/graphify/SKILL.md` first and follow it exactly.
- Other slash commands or skills may exist under `.claude/skills/`. Check there before
  assuming a request has no matching tool.

## Citation redirect

This file held the repository operating contract at version 1.5 through the commit
`6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba`. `AGENTS.md` then held contract 2.0 and 2.1,
and from the owner's merge of the AOG-1 adoption pull request it holds the agents
operating guide, whose point numbers differ. A citation of "CLAUDE.md Section N" or
"`AGENTS.md` Section N" dated before that merge uses the old numbering. Read it through
the table "Citation redirect" in
[`docs/governance/agent-entry-points.md`](../docs/governance/agent-entry-points.md); the
v1.5 sections kept the same numbers in contract 2.0 and 2.1, so one table serves both. Do
not rely on the v1.5 meaning of a section for new work.
