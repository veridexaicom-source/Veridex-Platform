# Gate 12 recapture 20260920T114257Z

repo HEAD `8092df02a94ac9f82318b40100c7ec549ab3fe6f`; identity via `--kubeconfig`.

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
| D | Write continuity and recorded checksums, re-derived from committed raw files | **NOT EXERCISED** |
