# Collaboration Artifact Authority

| Artifact | Authority | Must not duplicate |
| --- | --- | --- |
| `AGENTS.md` | Repository operating policy | Tool-specific policy copies |
| `agent-lessons/` | Advisory how-to notes for agents; a `DOCUMENTED` claim, never authority | Policy, plans, decisions, status or maturity |
| Architecture documents | Intended design and boundaries | Task status |
| Canonical plan/phase | Deliverables, dependencies, gates, maturity | Issue discussion |
| GitHub Issue | Demand, owner, scheduling, acceptance request | Full implementation plan |
| Pull request | Proposed diff, validation, evidence, rollback | Durable architecture |
| CI evidence | Reproducible static/unit/integration results | Live runtime status |
| GitHub/Argo/Kubernetes APIs | Live control-plane/runtime state | Repository intent |

When artifacts conflict, stop and reconcile the owning source. Do not copy a
decision into several trackers; link to its authoritative record.
