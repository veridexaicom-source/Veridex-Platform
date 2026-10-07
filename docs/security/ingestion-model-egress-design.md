# Ingestion Model Egress Design (G3)

| Field | Value |
| --- | --- |
| Threat | G3 in `ingestion-threat-model.md`: classified content reaches an external model service |
| Rule | Invariant 20: Confidential and above never go to an external model service |
| Deliverables | Informs D98 (claims), D103 (dispatch gate), D69 (network policies) |
| Gates | EG70 (egress probes), EG64 (access tests) |
| Status | `APPROVED` by Daniel Gessel (`gesseld`) on 2026-10-03, by explicit reply "approve C10 and G3". Design only; nothing is built or tested. |
| Evidence label | Design. The claims rule is implemented and tested; the rest is not built. |

## Goal

No path may carry content labeled Confidential or above to a model service that
runs outside the cluster, whether by an agent, an embedding job, a retrieval
step, or a mistake. A missing or unknown label must fail closed.

## What the repository already gives us

| Fact | Label |
| --- | --- |
| Namespaces use a default-deny egress baseline with DNS only. | `VERIFIED` (`kubernetes/cluster/auth-safeguards/05-netpol-baseline.yaml`) |
| No external model provider is approved in this repository. | `VERIFIED` (search) |
| A self-hosted model server (Ollama) is planned only as an optional provider, deployed only with a selected model, immutable provenance, a resource budget, and an inference test (unit 50). | `DOCUMENTED` (`archive/sequential-service-build-plan.md`) |
| Agents are separate principals whose claims carry `actor_type: agent`. | `VERIFIED` (D98 schema) |

## Design

Four layers. Any one of them blocks the leak. Together they do not rely on an
agent behaving.

### 1. Clearance cap for agents (implemented)

The claims contract gains an optional `model_locality` claim for agents: either
`in_cluster` or `external`. The schema rejects an agent whose `model_locality`
is `external` and whose `clearance_level` is above Internal, and it rejects the
claim on any non-agent. So an agent backed by an external model can never pass
the read rule for a Confidential or higher document. The Auth Service issues the
claim from a registered provider list, not from the agent's own request.

### 2. A model gateway as the only way out

- All model calls from agents, embedding jobs, and retrieval steps go through
  one in-cluster gateway.
- Each provider is registered in version-controlled configuration with its
  locality (`in_cluster` or `external`). The default registry has no external
  provider. Adding one needs a recorded decision.
- Every request carries the label of its context. The context label is the
  highest label of any item in it, including text carried over from earlier
  workflow steps. The gateway refuses to send a context labeled Confidential or
  above to an `external` provider, and treats a missing or unknown label as
  Executive Only.
- The gateway logs each call: document ID, level, provider, locality, and size.
  It never logs content or recipient names.

### 3. Network: only the gateway can reach out

- The ingestion namespaces keep default-deny egress. Only the gateway namespace
  may reach an external model endpoint, and only on an allowlist of fully
  qualified names that the registry produces. Whether Cilium's DNS-based egress
  policy works in this cluster is `UNKNOWN`; the fallback is an in-cluster
  egress proxy with an allowlist.
- A native CEL admission policy on the workload namespaces rejects pods with
  host networking, so a pod cannot bypass the policy.

### 4. Derived data and procedure

- Embeddings, extracted text, and summaries inherit the label of their source
  (invariant 19), so the gateway rule covers them.
- Operator tooling that uses an external model, including coding assistants, is
  never given Confidential or higher content. Production data does not enter
  development sessions. This is a rule for people and cannot be enforced by the
  platform.

## Private option

A self-hosted model inside the cluster is an `in_cluster` provider and may
receive content up to the highest level the tenant's policy allows. It does not
exist yet and depends on unit 50. Until one is deployed, no model call at
Confidential or above can succeed at all. That is the safe default.

## Tests

| Check | Pass condition | Gate |
| --- | --- | --- |
| Claims rule | An external-model agent with clearance above Internal is rejected; an in-cluster agent at Confidential is accepted | EG64 (schema tests) |
| Gateway | A canary document at each level, with a unique marker, is sent through the gateway to a mock external provider. The marker appears only for Public and Internal, and the gateway refuses the rest | EG70 |
| Missing label | A request with no label or an unknown label is refused | EG70 |
| Label propagation | A context that mixes Internal text with Confidential text is refused for an external provider | EG70 |
| Network | From worker pods and agent pods, every attempt to reach an external model endpoint or the internet is blocked and logged; the flow records show no allowed connection | EG70 |
| Registry | The default registry contains no external provider | EG70 |

## Open items

- Which external providers, if any, a tenant may use for Public and Internal
  content: none approved today.
- Whether a self-hosted model will be deployed (unit 50).
- Whether DNS-based egress policy works in this cluster, or an egress proxy is
  needed.
