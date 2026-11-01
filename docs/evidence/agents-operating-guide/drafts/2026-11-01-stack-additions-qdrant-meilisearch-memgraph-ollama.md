# Stack additions: Qdrant, Meilisearch, Memgraph and Ollama

Status: PENDING. A proposal; it binds only when the owner merges the batch pull request that appends it.
Date: 2026-11-01
Conflict: Guide point 16.12 says Qdrant, Meilisearch, Memgraph and Ollama need a recorded decision before they join the approved stack or run in production. The earlier tenant-data scope named them as future data-store namespaces, but no ledger row approves them.
Decision: OWNER TO DECIDE per component (approve or not approve). For each approved component the row states its data-plane role, its namespace owner, its backup and restore path, and its rollback. Until decided, none of the four is on the approved stack.
Source: To be added when the batch pull request is opened.
