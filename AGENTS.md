# Repository Agent Instructions

## Plans and Phases

Every new plan and every materially revised plan or phase must follow
`docs/plan-and-phase-standard.md`, including its canonical scaffold and build
lifecycle.

Every material capability must use the standard's six exact cumulative
maturity states. Do not infer Reconciled, Running, or live Verified status from
repository files or local tests.

Do not reformat immutable historical evidence merely to adopt the template.
When a historical plan is superseded or materially revised, create the new
version with the canonical scaffold and link to the prior record.

## Agent Roles Are Tool-Neutral

Planning and review are repository roles, not assignments to a particular
vendor, model, subscription, or chat product. A compatible agent running in
Codex, Claude Code, Kilo Code, Cursor, Copilot, or another approved harness may
perform either role when it can read the required repository context and
produce the required artifact.

- The **planning agent** inspects the repository, follows
  `docs/plan-and-phase-standard.md`, and writes or materially revises plans
  from its canonical scaffold.
- The **review agent** independently evaluates the proposed change against the
  governing plan, repository rules, tests, security boundaries, failure modes,
  rollback, and claimed maturity evidence.
- Builder, planner, and reviewer identify themselves by role in their output;
  the tool or model used is optional provenance, not the role definition.
- A reviewer must not approve its own substantive change. When practical, use
  a separate session or model to reduce shared-context and anchoring bias.
- Tool-specific commands and adapter files may expose these roles, but they
  must reference this repository policy instead of redefining it.

## Governing Decisions

Record and look up governing decisions in the append-only decision ledger at
`docs/evidence/gate-ledger.md`. Under decision `O48` it is the single
repository-wide ledger, covering `O1`–`O47` and every later decision. A
decision may also live in a linked ADR, as `docs/plan-and-phase-standard.md`
allows; its ledger row then points to the ADR. Never infer decisions from
code, merged PRs, passing tests, or chat history, and never rewrite an
existing entry — correct or reverse one by appending a superseding entry that
names the prior ID.

## Universal Build Phase

For a request to build or complete a phase or unit, act in the **Builder** role
and follow [`docs/build-workflow.md`](docs/build-workflow.md). That procedure
directly inherits the authoritative
[`docs/plan-and-phase-standard.md`](docs/plan-and-phase-standard.md).

The request must identify exactly one phase or unit. Harness-specific files are
thin discovery adapters only; they must not redefine lifecycle, maturity,
evidence, review, authorization, or closure requirements.
