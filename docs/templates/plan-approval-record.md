# Plan approval record template

Copy this into `docs/evidence/<plan-name>/owner-approval-<UTC date>-rev<revision>.md`
(`AGENTS.md`, Governing Decisions, "Plan approvals and review counts"; standard
Section 7). `scripts/check-plan-approval.py` checks every such file in CI. Only
the owner merges the pull request that adds it.

```markdown
# Plan approval: <Plan ID> revision <revision>

| Field | Value |
| --- | --- |
| Plan ID | <Plan ID> |
| Plan file | `<repository-relative path>` |
| Revision | <revision> |
| Commit SHA | `<full 40-character SHA of the last reviewed revision>` |
| Plan blob | `<git rev-parse SHA:plan-file>` |
| Standard version in force | `VERIDEX-PLAN-STANDARD` <X.Y.Z> |
| Created or revised | created |
| Created / revised | <copied exactly from the plan's Created / revised row> |
| Previously approved | none |
| Diff range | none |
| Message time | <YYYY-MM-DD HH:MM UTC> |
| Session | <session identity> |

For a revised plan: `Created or revised` is `revised`, `Previously approved` is
`<revision> at `<full SHA>``, and `Diff range` is `<prior SHA>..<SHA>`.

## Owner message

> <the owner's message, quoted exactly; it names the Plan ID, the revision and the SHA>

## Changes

- <what this revision creates or changes>

## Owner report

### Findings

| ID | Severity | Status | Failure | Review record |
| --- | --- | --- | --- | --- |
| <ID> | high / medium / low / info | resolved / open / accepted | <one line> | <link> |

### Open decisions

<each open decision with its options, ramifications and recommendation, or None.>
```
