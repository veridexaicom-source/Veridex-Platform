# Tenant isolation model

**Status: decided (Gate 35, step (a)), gate ledger O30, 2026-10-05.** Gate 35
closes only at step (b): when Gate 29's recovery drill, step 12, attempts a
cross-tenant read and write against the mechanism named below and both are
refused (`docs/Engineering Documents/Initial Stages Plan.txt`, Gate 35).

## Model

Veridex uses **shared namespaces**. A namespace is a trust, recovery and
operational boundary; it is not the tenant boundary.

- **Kubernetes:** shared service namespaces (`veridex-auth`, `veridex-workers`,
  `veridex-messaging`, ...). There are no per-tenant namespaces.
- **Temporal:** one namespace, `veridex`, for all tenants (confirms
  `docs/Engineering Documents/temporal-nats-worker-scope.md` section 2.1,
  point 8).

## The named mechanism

**PostgreSQL row-level security, bound to the tenant per transaction.**

- Every tenant-scoped table has RLS enabled and **forced** (FORCE ROW LEVEL
  SECURITY), so the table owner gets no exemption.
- The service connects with one runtime role. Before each tenant-scoped
  statement, it binds the transaction to one tenant with
  `set_config('app.current_tenant_id', <tenant>, true)`. The setting is
  transaction-local, so a pooled connection never carries it to another
  request.
- Policies admit only rows whose `tenant_id` matches that setting.
- **Implemented and tested:** auth-service (`services/auth-service/internal/store/db.go`;
  design `docs/architecture/auth-service-rls-design.md`). Unit 51 item 10
  (tenant isolation) is met live on image `3f6e398a` (2026-10-05; earlier runs on older images are history): cross-tenant tests
  T6a/T6b. T6b found a real leak, fixed in #336, then passed
  (`docs/evidence/unit-51/exit-gate-status.md`).
- **The test that proves it:** as tenant A, read and write rows owned by
  tenant B. Both must be refused, or return nothing. Every service that holds
  tenant rows ships this negative test, run against the production schema and
  policies (CLAUDE.md section 8).

## Temporal

Temporal is **not** an isolation boundary.

- Every workflow ID and every workflow input carries the tenant ID, and it
  never changes for the life of the run.
- An activity that touches tenant data does so through a service, or a
  database connection under that tenant's RLS binding (the mechanism above).
  It never reads across tenants itself.
- **Until payload encryption is decided** (threat model TM-15), workflow
  inputs and results carry tenant **identifiers** only, never tenant personal
  data or document content. Any client with `read` on the namespace can read
  histories, including the web UI (`temporal-system:read`).

## Secondary controls (defence in depth, not the named boundary)

- MinIO: tenant-bound object prefixes and authorization checks.
- NATS: an immutable tenant ID in every message; consumers authorize on it.
- Application authorization on every read and write.

## Planned stores

Meilisearch, Qdrant and Memgraph will be added later (owner, 2026-10-05).
None is on the approved stack yet (CLAUDE.md section 6). Each needs a
recorded stack decision first. Before it holds tenant data, it must also
have:
- a tenant filter on every operation;
- a negative cross-tenant read and write test.

## Rules for any release that activates tenant data

- It includes negative tests attempting a cross-tenant read and write at
  every applicable store.
- Namespace-per-tenant stays out of scope unless a later ADR supersedes this
  model. That ADR would have to add per-tenant provisioning, quota, policy,
  credential and teardown controls.
