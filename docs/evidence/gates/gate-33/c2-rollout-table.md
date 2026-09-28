```yaml
gate: 33
check: G33-C2
captured_utc: 2026-09-28T11:56:48Z
repo_commit: 85ac954ea6a2acdc6811a92cfa5a8b55c42f6248
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: sh -c python3 -m unittest tests/test_check_wave5_wave6_resolution.py 2>&1 && grep -n "^| [0-9]" docs/architecture/namespace-map.md
exit_status: 0
proof_class: live
result: PASS
limitations: The resolved rollout table is docs/architecture/namespace-map.md (Gate 32 precedent). The plan's own table text is unchanged.
```

```text
..
----------------------------------------------------------------------
Ran 2 tests in 7.256s

OK
20:| 1 | `veridex-policy-test` | Permanent policy regression harness; no production data | Disposable contents; retain namespace |
21:| 2 | `veridex-edge` | Frontend, viewer/portal, public callback adapters | Redeploy |
22:| 3 | `veridex-auth` | Auth service, auth CNPG/Redis, audit verifier and auth migrations | Isolated restore contract |
23:| 4 | `veridex-apps` | Request-driven document, governance and search APIs | Redeploy |
24:| 5 | `veridex-workers` | Temporal/NATS **clients**: workflow and activity workers, NATS publishers and consumers, reconcilers. No NATS or Temporal server. Initially zero replicas | Redeploy |
25:| 5 | `veridex-ai` | OCR, NLP, embeddings, RAG, LiteLLM and Ollama | Redeploy; repull cache |
26:| 6 | `cnpg-system` | CloudNativePG operator | Reconcile |
27:| 6 | `longhorn-system` | Longhorn storage controllers | Reconcile |
28:| 6 | `veridex-database` | Main CNPG, pooler and PITR resources | PITR |
29:| 6 | `veridex-object` | Four-domain MinIO and B2 mirroring | Restore or remirror |
30:| 6 | `veridex-messaging` | NATS JetStream and Temporal Server **backing infrastructure** only (Temporal's internal `temporal-worker` service included). No application workers or consumers | Durable restore |
31:| 6 | `veridex-derived` | Qdrant, Meilisearch, Memgraph and shared cache Redis | Rebuild/replay is authoritative; snapshots may accelerate |
```
