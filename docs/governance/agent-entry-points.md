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
policy. A planning agent must follow `docs/plan-and-phase-standard.md`; a
review agent must independently inspect the plan, diff, tests, security,
failure paths, rollback, and maturity evidence.

A harness that loads `AGENTS.md` is told to read shared lessons through its
"Shared Agent Lessons" section: from `refs/remotes/origin/main` only, as
advisory claims that are at most `DOCUMENTED`. Whether each harness loads
`AGENTS.md` is `UNKNOWN` until the AL-1 D6 drill; a harness that does not load
it needs a thin adapter.
