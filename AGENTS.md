# Repository Agent Instructions

## Plans and Phases

Every new plan and every materially revised plan or phase must follow
`docs/planning-standard.md` and begin from
`docs/templates/plan-and-phase-template.md`.

Every material capability must be evaluated using all six exact maturity
states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

The states are cumulative and cannot be skipped. Do not infer Reconciled,
Running, or live Verified status from repository files or local tests.

Do not reformat immutable historical evidence merely to adopt the template.
When a historical plan is superseded or materially revised, create the new
version with the canonical template and link to the prior record.

## Agent Roles Are Tool-Neutral

Planning and review are repository roles, not assignments to a particular
vendor, model, subscription, or chat product. A compatible agent running in
Codex, Claude Code, Kilo Code, Cursor, Copilot, or another approved harness may
perform either role when it can read the required repository context and
produce the required artifact.

- The **planning agent** inspects the repository, follows
  `docs/planning-standard.md`, and writes or materially revises plans from
  `docs/templates/plan-and-phase-template.md`.
- The **review agent** independently evaluates the proposed change against the
  governing plan, repository rules, tests, security boundaries, failure modes,
  rollback, and claimed maturity evidence.
- Builder, planner, and reviewer identify themselves by role in their output;
  the tool or model used is optional provenance, not the role definition.
- A reviewer must not approve its own substantive change. When practical, use
  a separate session or model to reduce shared-context and anchoring bias.
- Tool-specific commands and adapter files may expose these roles, but they
  must reference this repository policy instead of redefining it.
