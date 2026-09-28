```yaml
gate: 33
check: G33-C2
captured_utc: 2026-09-28T12:38:32Z
repo_commit: 8661df581adba14bc8c416ab6a35b87a9a012ea8
plan_commit: 3059e184e8c09bdcccaad4163c984ca74355a9b7
plan_sha256: b40c8f2362aa7b0e3bc11b099853d898e6b570e1b396e176c97d6e70ff6e11c4
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: PYTHONIOENCODING=utf-8 sh -c python3 -m unittest tests/test_check_wave5_wave6_resolution.py 2>&1 && python3 -c "import sys;[print(l) for l in open(sys.argv[1],encoding=\"utf-8\").read().splitlines() if l.startswith((\"Wave\tNamespaces\",\"5\tTemporal\",\"6\tData\"))]" "docs/Engineering Documents/Initial Stages Plan.txt" && grep -n "^| [0-9]" docs/architecture/namespace-map.md
exit_status: 0
proof_class: live
result: PASS
limitations: The plan rows are pinned by exact text; a script cannot judge reworded prose, so a reword fails CI until reviewed.
```

```text
..
----------------------------------------------------------------------
Ran 2 tests in 14.473s

OK
Wave	Namespaces or services	Reason
5	Temporal workers and NATS clients — client side only, namespace veridex-workers; no NATS or Temporal server runs here (Gate 33)	Adds asynchronous and redelivery paths.
6	Data‑plane namespaces — backing infrastructure only; NATS JetStream and Temporal Server run in veridex-messaging, with no application workers (Gate 33; docs/architecture/wave5-wave6-resolution.md)	CNPG, NATS, Temporal, MinIO and Longhorn only after component‑specific failure testing.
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
