# build-phase

Act in the `Builder` role and build exactly one phase or unit supplied in
`$ARGUMENTS`.

Read and follow, in order:

1. [`AGENTS.md`](../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that `$ARGUMENTS` resolves to exactly one phase or unit before changing
files. The standard is authoritative; this command is only a Claude Code
discovery and argument-passing adapter. Preserve unrelated work and stop at
every authorization boundary.
