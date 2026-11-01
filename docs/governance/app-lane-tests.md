# App lane test jobs

Tier A file, pinned in the agent-contract manifest (guide 4.6, 8.5.2). It lists the test job an agent must see succeed for each lane folder (guide 9.12.4, 9.12.5). The job names were copied from guide draft 0.5 and have not been re-verified against the workflows.

| Lane folder | Workflow | Job | Step |
|---|---|---|---|
| `services/auth-service/` | `auth-service` | Test (unit + integration, -race) | |
| `services/nats-jetstream/` | `nats-jetstream` | Test (fmt, vet, unit + embedded-NATS integration) | |
| `services/temporal-worker/` | `temporal-worker` | Test worker (unit, replay, dev-server integration) | |
| `apps/site/` | `CI` | Fast validations | Verify public site |
| `schemas/ingestion/` | `CI` | Fast validations | Unit-test the plan linters and ingestion contracts |
