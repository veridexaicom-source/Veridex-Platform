# App lane test jobs

> DRAFT. Names copied from v0.5 point 9.12.4. Not re-verified against the workflows. Tier A file: add it and pin it in the agent-contract manifest before adoption.

| Lane folder | Workflow | Job | Step |
|---|---|---|---|
| `services/auth-service/` | `auth-service` | Test (unit + integration, -race) | |
| `services/nats-jetstream/` | `nats-jetstream` | Test (fmt, vet, unit + embedded-NATS integration) | |
| `services/temporal-worker/` | `temporal-worker` | Test worker (unit, replay, dev-server integration) | |
| `apps/site/` | `CI` | Fast validations | Verify public site |
| `schemas/ingestion/` | `CI` | Fast validations | Unit-test the plan linters and ingestion contracts |
