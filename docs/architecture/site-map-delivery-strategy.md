# Veridex Site-Map Delivery Strategy

**Contract:** `veridex-site-map-v8-delivery`
**Status:** implementation strategy; not evidence that planned services exist
**Audience:** frontend, backend, platform, security, QA engineers and implementation LLMs
**Normative machine contract:** `docs/architecture/site-map-delivery-contract.json`
**Normative route graph:** `apps/site/src/data/siteGraph.ts`

## 1. Objective and non-negotiable outcome

Deliver the proposed platform as exactly **8 security-separated surfaces, 9 directed connections, and 70 routes** without mistaking a specification, source directory, manifest, Argo application, or healthy pod for a verified user capability.

Completion requires frontend behavior, typed backend contracts, deny-first authorization, Kubernetes resources, observability, recovery, and retained positive and negative evidence. The same Git revision must reconcile twice without material drift or duplicate effects.

## 2. Instruction and truth precedence

When sources disagree, use this order:

1. Approved ADRs and this contract's recorded blocking decisions.
2. `site-map-delivery-contract.json` for totals, surface IDs, connection IDs, wave dependencies, and unresolved blockers.
3. `apps/site/src/data/siteGraph.ts` for exact route paths, access class, status, ownership, dependencies, exception states, and graph geometry.
4. `docs/architecture/namespace-map.yaml` and `workload-namespace-map.yaml` for namespace lifecycle and workload placement.
5. OpenAPI, AsyncAPI/event schemas, and authorization-policy tests once created.
6. This strategy for delivery sequence and exit gates.

Never infer implementation from a workload-map entry. Never invent a route, service, schema, permission, hostname, CIDR, secret, or backend owner to remove a blocker.

### 2.1 Engineer and LLM execution protocol

Execute one bounded work package at a time. Before editing, record:

- objective and exact surface/routes;
- predecessor verdicts and source revision;
- normative contracts and allowed paths;
- unresolved decisions and named decision owner;
- positive, negative, failure, retry, restart, isolation and rollback tests;
- expected manifests, evidence outputs and stop conditions.

After editing, report files changed, contracts changed, commands and results, material risks, rollback/roll-forward behavior, and evidence digests. Stop instead of guessing when a required permission, schema, CIDR, secret, domain, legal policy, owner, or destructive migration decision is absent. Never weaken a failing test, policy, authorization check, resource limit or exit gate merely to advance a wave.

## 3. Reverified baseline

As of 2026-09-20:

- The route graph validates at 8 surfaces, 9 connections, and 70 routes.
- Only `apps/site` contains a substantive frontend. The other six surface bundles are specified but not implemented in this repository.
- `services/` and `packages/` contain no substantive application implementation. Backend workloads in the architecture map are planned, not coded or running.
- The public site alone has Kubernetes Deployment, Service, IngressRoute, Certificate, and Argo Application resources.
- `veridex-edge`, `veridex-auth`, `veridex-apps`, `veridex-workers`, `veridex-ai`, and their data-plane namespaces remain planned.
- The consumer-capability gate file is intentionally empty and must be populated before enforcing a backend capability that has independently deployed consumers.
- The working public hostname is `veridexeai.com`. Other surface hostnames in `siteGraph.ts` are proposals and require explicit DNS/TLS decisions before activation.
- Admin and reviewer allowlist CIDRs are unresolved. Those routes must not be externally activated without them.
- Billing is planned but lacks a workload-map entry. Share-token and e-signature backends have neither approved workload ownership nor build units.
- `/site-map` is now explicitly served by the production Nginx configuration; this was missing during baseline review.

## 4. Surface delivery matrix

| Surface | Routes | Frontend boundary | Backend capability set | Security boundary | Promotion condition |
| --- | ---: | --- | --- | --- | --- |
| Marketing (`home`) | 9 | existing `public-site` in `site` | static content; status integration | anonymous public chain | CSP, accessibility, status behavior |
| Identity (`auth`) | 6 | new isolated bundle in `veridex-edge` | `auth-service` in `veridex-auth` | login chain; no trusted client headers | login/recovery/invite/tenant negative tests |
| Workspace (`app`) | 12 | new isolated bundle in `veridex-edge` | file, ingestion, preview, search, notification APIs | authenticated tenant context | upload-to-document loop and cross-tenant denial |
| Human review (`review`) | 4 | new isolated bundle in `veridex-edge` | HITL plus Temporal workers | reviewer permission plus approved network gate | assign/decide/retry/conflict/audit evidence |
| Tenant admin (`tenant`) | 12 | path-isolated bundle in `veridex-edge` | auth, governance, metadata, policy, rule APIs | explicit tenant-admin permissions | deny-wins RBAC and last-admin protections |
| Platform admin (`admin`) | 14 | new isolated bundle in `veridex-edge` | auth, governance, authorization and operations APIs | superadmin plus IP allowlist | CIDR decision, hub owners, destructive-action controls |
| Secure sharing (`share`) | 3 | new isolated bundle in `veridex-edge` | file delivery; unresolved token and signature services | anonymous chain plus scoped, expiring token | token lifecycle complete; signature route remains disabled until owned |
| Governance (`governance`) | 10 | governance bundle within `frontend` in `veridex-edge` | governance, metadata, policy and rule APIs; Temporal approval workflows | explicit tenant-admin permissions | policy/rule studio round-trip; decision trace visibility; approval workflow evidence |

The 70 exact routes are not duplicated here. They are immutable data in `siteGraph.ts`, displayed by `/site-map`, and checked against each surface's `route_count` in the machine contract.

## 5. Nine connection contracts

| ID | Transition | Required contract |
| --- | --- | --- |
| `discover-signin` | Marketing → Identity | validated return target; no open redirect |
| `enter-workspace` | Identity → Workspace | session established in httpOnly Secure SameSite cookie; tenant selected |
| `submit-review` | Workspace → Review | stable document/workflow ID; permission checked server-side |
| `review-decision` | Review → Workspace | idempotent decision command; version conflict handling; audit evidence |
| `manage-tenant` | Workspace → Tenant admin | explicit permission, never UI role inference |
| `return-workspace` | Tenant admin → Workspace | tenant context retained and revalidated |
| `admin-entry` | Identity → Platform admin | superadmin permission and approved network source |
| `publish-share` | Workspace → Secure sharing | least-privilege token, expiry, revocation, recipient audit policy |
| `open-governance` | Tenant admin → Governance | tenant-admin permission; policy/rule read context revalidated server-side |

Every connection needs a positive test, an unauthenticated test, an unauthorized test, an expired/revoked-state test where applicable, trace continuity, and a deterministic return or recovery path.

## 6. Frontend build contract

### 6.1 Structure

- One Vite entry and output allowlist per security boundary. A bundle must not expose another boundary's route modules or secrets.
- Deploy eight isolated runtime outputs: the existing Marketing Deployment/Service in `site`, plus Identity, Workspace, Human Review, Tenant Admin, Platform Admin, Secure Sharing, and Governance Deployments/Services in `veridex-edge`. They may share one reviewed source repository and the architecture-level `frontend` workload identity, but each container filesystem and Nginx route allowlist contains only its own bundle. Tenant Admin remains a separate runtime even though it shares the Workspace hostname under `/app/admin/`.
- Domain modules own route components, API adapters, query keys, validation, state, tests, and error states. Cross-domain imports pass through reviewed shared contracts.
- Route definitions are generated from or validated against one typed route manifest. The build fails on missing, duplicate, shadowed, or unexpected routes.
- Each route implements loading, empty, partial, success, validation-error, access-denied, not-found, dependency-unavailable, and retry behavior as applicable.
- Server cache uses TanStack Query; global UI state uses Zustand; identity uses context plus server session; local form state remains local. Components do not issue raw `fetch` calls.

### 6.2 UX/UI exit criteria

- WCAG 2.2 AA; keyboard-only completion; visible focus; semantic landmarks; screen-reader announcements for asynchronous work.
- Responsive acceptance at 320, 768, 1024, and 1440 CSS pixels with 200% zoom and no lost action or horizontal page scrolling.
- Shared tokens and components support light/dark modes, error and warning semantics, reduced motion, and localization-safe layouts.
- Every destructive operation identifies scope, consequence, authorization, confirmation, idempotency key, progress, completion, and recovery.
- Navigation preserves tenant and entity context while preventing cross-boundary privilege leakage. Deep links survive refresh through explicit web-server fallbacks.
- Sessions use host-only httpOnly Secure SameSite cookies unless an approved threat model proves a narrower cross-host exchange. Tokens never enter localStorage, sessionStorage, URLs, analytics, logs, traces, Referer headers, or error reports.
- Route budgets: initial route JavaScript below 150 KiB gzip, LCP below 2.0 seconds, INP below 200 ms, accessibility score at least 95 under the agreed test profile.

### 6.3 Frontend acceptance artifact

For each route retain a machine-readable record containing surface ID, route, owner, status, required permission, OpenAPI operation IDs, event subscriptions, error states, test IDs, bundle size, accessibility result, and deployment digest.

## 7. Backend and contract build strategy

### 7.1 API rules

- Define OpenAPI before UI integration. Operation IDs are stable and globally unique; request/response/error schemas are versioned.
- Every request derives tenant and user identity from the verified server session, never a client-asserted tenant header alone.
- Mutations accept an idempotency key, enforce optimistic concurrency where state can race, write audit/outbox records atomically, and return a stable operation/workflow ID.
- List endpoints use stable cursor pagination and deterministic ordering. Error envelopes carry a safe code, correlation ID, retryability, and field errors without leaking internals.
- Generate frontend clients in CI. Unspecified endpoints, handwritten duplicate types, and direct component network calls fail the build.

### 7.2 Events and long-running work

- Temporal owns long-running workflow state. NATS transports versioned domain events with stable event IDs, tenant identity, causation, correlation, schema version, and occurred-at time.
- Consumers are at-least-once and effects are idempotent. Ordering scope, deduplication retention, retry, dead-letter, replay, and poison-message behavior are explicit.
- UI updates use a defined SSE/WebSocket gateway only after its workload owner, authentication, backpressure, reconnect, resume-token, and authorization contracts exist. Until then, bounded polling is documented rather than disguised as event-driven delivery.

### 7.3 Capability gaps that block routes

- No authentication-dependent surface activates before `auth-service` and ForwardAuth pass deny and spoofing tests.
- Billing UI remains disabled until a billing workload, Stripe ownership, webhook idempotency, metering, reconciliation, and workload-map entry are approved.
- E-signature remains disabled until an ADR assigns legal/product/backend ownership and defines identity, consent, evidence, retention, revocation, and provider failure behavior.
- Sharing remains disabled until the token service defines entropy, hashing, scope, TTL, single/multiple use, revocation, enumeration resistance, download policy, and auditing.
- Admin operations remain read-only or disabled until each hub has an API owner and destructive-operation contract.

## 8. Kubernetes and GitOps resource contract

For each deployable frontend or backend add, in one reviewed change:

1. workload and exact deployed-resource registration in `workload-namespace-map.yaml`;
2. namespace promotion from planned to active only with the namespace map lifecycle change;
3. deterministic ServiceAccount, least-privilege RBAC, Deployment/StatefulSet/Job, ClusterIP Service, probes, resources, PodDisruptionBudget where justified, and topology spread;
4. default-deny ingress/egress plus only DNS, observability, and explicit dependency flows;
5. immutable image digest, non-root UID, read-only root filesystem, dropped capabilities, RuntimeDefault seccomp, and no automounted API token unless required;
6. Traefik route, middleware chain, rate limits, security headers, timeout/body limits, TLS certificate, and DNS only after the workload exit gate passes;
7. Argo Application/Kustomization ownership with no duplicate resource owner;
8. metrics, structured logs, traces, alerts, dashboards, SLOs, runbook, rollback/roll-forward, backup/restore when stateful, and evidence path.

Never put tenant isolation in namespace assumptions. Enforce it through PostgreSQL RLS, store-specific tenant filters/prefixes, immutable message/workflow tenant identity, and negative cross-tenant tests.

If Workspace and Tenant Admin share the proposed `app.veridexeai.com` hostname, Traefik must route `/app/admin/` through the tenant-admin chain with explicit higher specificity/priority than the Workspace catch-all. Admission/static tests and live negative probes must prove an unauthorized caller cannot reach an admin response through any slash, encoding, case, normalization, query, legacy, or fallback variant. Ambiguous routing fails closed. Share tokens and document identifiers are redacted from ingress, application, analytics and trace attributes.

## 9. Delivery waves and exit gates

The machine contract defines the dependency DAG. A wave advances only on digest-addressed evidence.

- **W0 — Decisions:** non-public surface hostnames, admin/reviewer CIDRs, backend owners, e-signature disposition, billing ownership, event-gateway ownership. Exit: approved ADRs with accountable people and dates.
- **W1 — Contracts:** route manifest, design tokens, permissions, OpenAPI, events, errors, observability attributes. Exit: generated clients and contract/negative tests pass.
- **W2 — Platform capability:** promote namespaces with deny-first policy, quotas, RBAC, secrets, telemetry and recovery. Exit: second Argo sync has no material diff.
- **W3 — Identity and shells:** auth service, ForwardAuth, eight independently bounded shell outputs. Exit: spoofing, expiry, revocation, deep-link and bundle-leakage tests pass.
- **W4 — Workspace loop:** upload, ingest, preview, document list/detail, notifications. Exit: tenant-isolated upload-to-document workflow survives retry and restart.
- **W5 — Review and governance:** HITL, tenant admin and platform governance. Exit: all permission, conflict, timeout, audit and return-path tests pass.
- **W6 — Search, AI, sharing and commercial scope:** activate only contract-backed routes; keep unresolved routes visibly disabled. Exit: authorization-aware retrieval/citations and token/billing failure tests pass.
- **W7 — Closure:** all 70 routes, 9 transitions, dependencies, failure modes, restore and rollback. Exit: production-like end-to-end evidence and stakeholder sign-off.

### 9.1 Binding crosswalk to the sequential service ledger

This strategy does not replace or reorder `docs/Engineering Documents/sequential-service-build-plan.md`. W-waves are site-map acceptance groupings; numbered service units remain the infrastructure and service promotion order.

| Site-map wave | Sequential-ledger prerequisite |
| --- | --- |
| W0–W1 | planning/contracts may proceed, but cannot claim a runtime capability |
| W2 | applicable substrate and platform units 1–50 verified, including ingress, telemetry, data, messaging and recovery dependencies |
| W3 | units 51–54 verified: Auth, ForwardAuth, outbox contract and one relay owner |
| W4 | applicable units 55–68 verified: intake, files, previews, notifications, processing and workflow workers |
| W5 | applicable units 69–78 verified: authorization, governance, metadata, policy, rules and HITL |
| W6 | applicable units 79–98 verified; unresolved billing/share/signature work receives new reviewed units rather than being inserted silently |
| W7 | units 99 and 102 verified, plus all applicable cleanup/scaling/exposure gates |

If a W-wave and numbered unit disagree, stop and resolve the dependency in both machine-readable ledgers. Never weaken the earlier prerequisite locally.

## 10. Required adversarial tests

- Route enumeration: exactly 7/8/60; no hidden, orphan, shadowed, or cross-bundle route.
- Authentication: missing, malformed, expired, revoked, wrong-audience and replayed credentials; spoofed identity headers.
- Authorization: every permission boundary, deny-wins behavior, tenant switch, cross-tenant reads/writes, IDOR, last-admin and superadmin separation.
- Inputs: malformed files, MIME confusion, archive bombs, oversized/chunk replay, injection, XSS, CSRF, open redirect, path traversal and unsafe preview content.
- Concurrency: duplicate command/event, stale version, simultaneous reviewer decisions, retry after timeout, worker loss and event reordering.
- Dependencies: database/object/search/message/AI/provider degradation, circuit behavior, timeouts, recovery and truthful UI state.
- Kubernetes: default deny, forbidden east-west paths, pod restart/reschedule, rollout interruption, unavailable dependency, secret rotation and second-sync no-diff.
- Recovery: database PITR, object restore, derived-store replay, workflow restart, audit continuity and declared RPO/RTO.
- UX: keyboard, screen reader, contrast, zoom, reduced motion, mobile, slow/offline network, refresh/deep link, empty/error/retry and destructive flows.

## 11. Immutable, idempotent and repeatable delivery

- Pin Git revision, image digest, dependency lockfiles, schemas, migrations and model provenance.
- Use deterministic resource names. Persist generated identifiers instead of regenerating them during reconciliation.
- Migrations are versioned, locked and safely repeatable; destructive schema work uses expand/migrate/contract.
- Commands and event effects use stable idempotency/event IDs. A repeated request or delivery returns/reconstructs the same logical result.
- Build evidence is append-only under `docs/evidence/site-map/<surface>/<git-sha>/<utc>/`; never overwrite a prior verdict.
- Run `npm run verify` in `apps/site` on every relevant change. It validates the strategic contract before lint, tests and production build.
- Render manifests, validate schemas/policy, sync, execute tests, sync the identical revision again, and require no material diff or duplicate side effect.

## 12. Definition of done

The site map is satisfied only when all 70 routes and 9 connections have passing route records; all eight surfaces meet their security and UX gates; every activated UI operation maps to a versioned API/event/permission contract; all workloads are coded, declared, reconciled, running and functionally verified; negative isolation tests pass; observability and recovery evidence exists; unresolved routes remain disabled rather than mocked; and the identical revision safely rebuilds and reconciles twice.
