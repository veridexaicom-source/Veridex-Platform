# Gate 12 recapture 20260920T130819Z

repo HEAD `3cdebc4d79408532e8659aff50f4cbc7195e19d2`; identity via `default context`.

| Check | Title | Result |
|---|---|---|
| SC | read-only self-check of this script | **PASS** |
| R0 | target identity, repository state and merged changes | **PASS** |
| C1 | Pinned Longhorn uses declared disks and at least three eligible nodes | **PASS** |
| C2 | Replica anti-affinity works | **PASS** |
| C5 | Preflight: Longhorn node conditions | **PASS** |
| C4 | Default StorageClass selection is deliberate | **PASS** |
| C3 | MinIO paths are excluded | **NOT EXERCISED** |
| RBAC | The Longhorn manager cannot write RBAC objects (effective rules, computed from live objects) | **PASS** |
| H | Longhorn workload health, GitOps state and RBAC errors in logs | **PASS** |
| C12a | Alert rules installed; delivery records present | **PASS** |
| E | Evidence completeness at the evidence ref | **PASS** |
| D | Write continuity and the raw capture, re-derived from committed raw files | **NOT EXERCISED** |
