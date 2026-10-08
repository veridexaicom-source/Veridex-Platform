# Proposed ideal `gitops/` structure — Veridex-Platform

**Status:** Proposal only. Does not amend the Initial Stages Plan, the gate ledger, or any closed gate. Where this document and the plan disagree, the plan governs.

**Purpose:** A target structure for this repo's `gitops/` tree, grounded in what's actually built today (3 real Applications plus the `policies/` scaffold from an earlier pass), what the plan explicitly names as coming, and lessons from the K3s-HA comparison (`GitOps Structure Merge Assessment.md`, `argocd-omitempty-gotchas.md`). Revised twice since the first pass: once to account for the uploaded GPBRMS specification, and again (this pass) to reconcile this tree against K3s-HA's **full live Argo CD inventory** — not just the plan's own high-level workload list — after being asked how the 78-Application figure from this engagement's opening migration-opinion document is accounted for. Every entry is labeled by how solid its basis is — this repo is 12 gates into a 35-gate plan, so most of this tree is still a placeholder, not a fact. <!-- provider-drift-ok: historical source platform comparison -->

## Two decisions this structure must not violate

**Cilium and CoreDNS never appear under `gitops/`.** `docs/security/cilium-coredns-ownership.md` documents this as closing part of Gate 10's End State: both are bootstrap-path components owned by Ansible (Cilium) and k3s itself (CoreDNS), verified live against the actual cluster. `root-application.yaml`'s `directory.recurse: true` picks up *anything* placed under `gitops/` with no allow-list, so a future `gitops/infrastructure/cilium/` is explicitly called out in that document as a stop-condition violation, not a routine addition. This structure has no Cilium or CoreDNS directory anywhere, on purpose.

**No Velero, no cluster-wide backup Application.** The plan's backup design is per-producer, not a single backup layer: the etcd path is a pinned b2-CLI sidecar owned by Ansible (same bootstrap-path logic as Cilium — it's not GitOps-managed), CNPG uses its own Barman Cloud plugin, MinIO gets an object-level mirror, and the Backblaze B2 buckets themselves are "provisioned as a separate infrastructure-as-code stack outside the netcup cluster" (plan text) — explicitly stated to be un-triggerable by "the cluster's own GitOps root app" (Gate 31). Nothing in `gitops/` should ever declare a bucket, a bucket policy, or a whole-cluster backup Application. Each producer's backup config lives inline with that producer's own manifests under `platform/`. K3s-HA's `05-backup-cronjobs.yaml` (a generic cronjob-based backup mechanism) is **not** a template for anything here — it predates this per-producer design and would duplicate it, not fill a gap in it. <!-- provider-drift-ok: historical source platform comparison -->

## A naming caveat that applies to everything under `applications/` below

The plan has its **own** Wave 1–6 namespace-rollout vocabulary (Gate 32's "Namespace rollout order table"), and Gate 33's text confirms the plan already uses "Wave 5" for the specific role "Temporal workers and NATS clients" — a completely different thing from this document's own `wave-5-workflow-governance` grouping below. The `wave-N-*` directory names in this document are **this document's own descriptive grouping**, invented before Gate 32 closed, not a claim about what the plan's real Wave 1–6 namespaces will be named or numbered. Once `docs/architecture/namespace-map.md` exists (Gate 32's own acceptance evidence), expect these directory names to be revisited against it — possibly renamed, not necessarily renumbered to match. This is the same class of risk the GPBRMS naming collision below already called out; it turns out to also apply to the plan's own vocabulary, not just GPBRMS's.

## Full tree

```
gitops/
├── README.md                           # NEW — hierarchy map, sync-wave convention, the decisions and caveats above
│
├── bootstrap/                           # REAL, unchanged
│   ├── namespace.yaml                   # the argocd namespace — Ansible's sole bootstrap exception, explicitly excluded from root's recursion
│   └── root-application.yaml            # app-of-apps root; excludes bootstrap/** by design
│
├── projects/                            # REAL, unchanged
│   └── veridex.yaml                     # the one AppProject; RBAC roles, scoped sourceRepos/destinations
│
├── infrastructure/                      # "cluster services" (plan line 53). Provider-neutral. Never Cilium/CoreDNS.
│   ├── namespaces.yaml                  # REAL — cluster-namespaces Application, sync-wave 0
│   ├── ingress/
│   │   └── traefik.yaml                 # REAL (moved from top-level infrastructure/traefik.yaml) — makes room for cert-manager alongside it. K3s-HA's apps/ingress/ingress-nginx-app.yaml is NOT a second ingress controller to account for — its own header calls it "DEAD CODE — not deployed by any ArgoCD Application," confirmed unreachable there. Not ported. <!-- provider-drift-ok: historical source platform comparison -->
│   ├── cert-manager/                    # PLACEHOLDER — named in the plan's own workload list (line 606); not yet built. K3s-HA's DNS-01 solver config (cert-manager-hetzner-app.yaml) is Hetzner-specific and does not transfer — netcup needs its own solver config, not yet named by the plan as read. <!-- provider-drift-ok: historical source platform comparison -->
│   └── monitoring/                      # REAL content, NEW as a directory — promoted from the single monitoring.yaml before Gate 11 finishes adding Alertmanager, node-exporter, kube-state-metrics, and the rest of what that file's own comment already lists
│       └── monitoring-app.yaml          # renamed from infrastructure/monitoring.yaml
│
├── platform/                            # "data services" (plan line 53). Empty today — every entry below is a PLACEHOLDER named by Gates 12-14 and/or confirmed live in K3s-HA, not yet built here. <!-- provider-drift-ok: historical source platform comparison -->
│   ├── longhorn/                        # storage tiering — Gate 26 (node-count feasibility for longhorn-critical is still an open condition, see the capacity-budget.md conflict). Also stands in for whatever replaces Hetzner's CSI driver (hcloud-csi) — netcup's storage/CSI story is not yet named by the plan as read.
│   ├── cnpg/                            # CloudNativePG operator + cluster + Barman Cloud backup config to B2 — Gates 12, 27
│   ├── nats/                            # JetStream — Gates 14, 33 (Wave 5/Wave 6 overlap must resolve first, per Gate 33)
│   ├── temporal/                        # workflow engine server/operator itself — Gates 14, 33 (same overlap dependency as NATS). Temporal *worker* pods are a separate application-tier concern — see applications/temporal-nats-workers/ below.
│   ├── redis/                           # ephemeral cache/locks/heartbeats only — no durable workflow or session state, per the plan's own constraint
│   ├── minio/                           # exactly 4 server pods across 4 labelled failure domains, never described as "4 replicas" — Gates 13, 23, 24, with object-level mirror to B2
│   ├── qdrant/                          # NEW this pass — vector DB, confirmed live in K3s-HA (apps/data-plane/20-qdrant.yaml); missing from the prior pass of this document entirely <!-- provider-drift-ok: historical source platform comparison -->
│   ├── meilisearch/                     # NEW this pass — keyword search index, confirmed live in K3s-HA (apps/data-plane/21-meilisearch.yaml); same omission <!-- provider-drift-ok: historical source platform comparison -->
│   ├── memgraph/                        # NEW this pass — graph DB, confirmed live in K3s-HA (apps/data-plane/22-memgraph.yaml); same omission <!-- provider-drift-ok: historical source platform comparison -->
│   └── ollama/                          # NEW this pass — local LLM inference, confirmed live in K3s-HA (apps/data-plane/15-ollama.yaml); same omission <!-- provider-drift-ok: historical source platform comparison -->
│
├── applications/                        # "applications" (plan line 53). Empty today — grouped by this doc's own provisional labels (see the naming caveat above), not K3s-HA's flat numeric-prefix scheme, once anything lands. <!-- provider-drift-ok: historical source platform comparison -->
│   ├── wave-1-foundation/               # migration-runner, auth-service — namespace resolved at Gate 32
│   ├── wave-2-intake/                   # file-manager, ingestion-service, preview-service, data-consistency-service (NEW this pass — confirmed live as dip-data-consistency, K3s-HA sync-wave 1; grouped here provisionally as intake-pipeline-integrity, exact wave TBD at Gate 32) <!-- provider-drift-ok: historical source platform comparison -->
│   ├── wave-3-processing/               # ocr, nlp-preprocessing, embedding, cross-encoder
│   ├── wave-4-search-rag/               # search-gateway, rag-retriever/reranker/context-builder/orchestrator, litellm-gateway, search-service (NEW this pass — confirmed live and distinct from search-gateway: K3s-HA's own header comment describes it as "the platform's single public query entrypoint, routing to search-gateway (keyword) or rag-orchestrator (natural-language)" — depends on both, belongs with both) <!-- provider-drift-ok: historical source platform comparison -->
│   ├── wave-5-workflow-governance/      # hitl-service, processing-authorization(-reconciler/-mode-*), notification-service, client-sync-service. Renamed from "wave-5-governance" to stop colliding with gpbrms/'s unrelated use of "governance" — see the GPBRMS section below. (This name still isn't the plan's own "Wave 5" — see the naming caveat above.)
│   ├── temporal-nats-workers/           # NEW this pass — dip-temporal-workers, confirmed live in K3s-HA (apps/data-plane/10-temporal-workers.yaml, sync-wave 1). Broken out on its own rather than folded into another wave-N group because the plan's own Gate 32/33 text already names "Temporal workers and NATS clients" as a distinct namespace role — this is the one entry in this tree with a plan-native name to eventually match, once Gate 32 resolves it. <!-- provider-drift-ok: historical source platform comparison -->
│   └── gpbrms/                          # see "Accounting for the GPBRMS spec" below
│       ├── governance-service/          # GP-0/GP-1 — audit-reconciled LIVE in K3s-HA (2026-09-03), not yet migrated here <!-- provider-drift-ok: historical source platform comparison -->
│       ├── metadata-service/            # GP-2 — live in K3s-HA today <!-- provider-drift-ok: historical source platform comparison -->
│       ├── policy-service/              # GP-3 — live in K3s-HA today <!-- provider-drift-ok: historical source platform comparison -->
│       ├── rule-service/                # GP-4 — live in K3s-HA today; its own exit gate passed 100/100 on 2026-08-29 <!-- provider-drift-ok: historical source platform comparison -->
│       ├── decision-service/            # GP-5 — planned, not built anywhere yet
│       ├── compliance-service/          # GP-6 — planned; its evidence-collection exit gate is blocked on the DIP's own Phase 7, independently of this migration
│       └── governance-worker/           # GP-8 — planned Temporal worker, not built yet
│                                        # governance-portal (GP-7) is a frontend bundle addition, not a separate backend Application — it belongs wherever the DIP frontend itself lands, not its own directory here
│
├── policies/                            # "policies" (plan line 53). REAL, created in an earlier pass.
│   ├── README.md                        # documents what carried over from K3s-HA and what didn't (the two Rego stubs were non-functional and were not ported) <!-- provider-drift-ok: historical source platform comparison -->
│   └── consumer-capability-gates.yaml   # scaffold, gates: [] until the first interdependent service pair exists
│
├── secrets/                             # PLACEHOLDER — mechanism is an open plan decision, not assumed
│   └── README.md                        # states that secrets use SOPS + age only (the §6 conflict was resolved 2026-09-17, gate ledger O5), and that docs/security/secret-register.yml is the interim source of truth for what secrets exist and where they're held today
│
├── vendor/                              # PLACEHOLDER — empty until any chart/CRD needs pinning
│   └── (each subdirectory gets a VERSION file recording the exact upstream release it was extracted from — K3s-HA's 157 KB unpinned Velero CRD dump is the example of what not to do) <!-- provider-drift-ok: historical source platform comparison -->
│
└── templates/                           # PLACEHOLDER — empty until an example/reference manifest is needed
    └── (never mixed with live manifests — K3s-HA's grpc-ingressroute.yaml.example living next to real IngressRoutes is the example of what not to do) <!-- provider-drift-ok: historical source platform comparison -->
```

## Accounting for the full K3s-HA Argo CD inventory <!-- provider-drift-ok: historical source platform comparison -->

This pass re-listed K3s-HA's `gitops/` tree in full and counted every Argo CD `Application`/`ApplicationSet`-producing manifest, rather than relying on the plan's own named-workload list (which turns out to name only 9 of them explicitly: CNPG, NATS, Temporal, MinIO, Longhorn, Argo CD, monitoring, ingress, cert-manager — Gate 32's own text). The verified count today is **73**: 43 children of `dip-data-plane-root` plus that parent itself (44) in `apps/data-plane/`, 20 in `infra/`, 2 at the top of `apps/` (`ingress/`, `monitoring/`), and 7 in `bootstrap/` (`root-app`, `infra-app`, `observability-app`, `secrets-app`, plus 3 Applications generated by the `dip-scaling-appset` ApplicationSet). This is a figure verified directly against the live repo just now, not a reconciliation of the "78 live Argo CD Applications" figure cited earlier in this engagement's opening document — that document's own count wasn't re-derived line-by-line here, so the two numbers are close but not asserted to be the same count of the same things. <!-- provider-drift-ok: historical source platform comparison -->

Of those 73, this pass sorts every one into exactly one of four buckets:

**Already accounted for in this tree, before this pass:** `bootstrap/` (root, projects, namespaces), `infrastructure/{namespaces,ingress/traefik,monitoring}`, and roughly 21 of the ~34 real DIP application services across `wave-1` through `wave-5-workflow-governance` and `gpbrms/`.

**Newly added to this tree this pass, all confirmed live in K3s-HA and simply missing from the prior draft:** `qdrant`, `meilisearch`, `memgraph`, `ollama` (→ `platform/`); `data-consistency-service` (→ `wave-2-intake`); `search-service` (→ `wave-4-search-rag`); `temporal-workers` (→ new `temporal-nats-workers/`, called out separately for the plan-native-naming reason above). <!-- provider-drift-ok: historical source platform comparison -->

**Confirmed dead, legacy, or non-functional — deliberately excluded, not silently dropped:** `apps/ingress/ingress-nginx-app.yaml` (self-documented "DEAD CODE — not deployed by any ArgoCD Application," Traefik is the real ingress there too); `apps/monitoring/monitoring-app.yaml`'s legacy kube-prometheus-stack (already excluded in an earlier pass); `dip-scaling-{small,medium,large}` (ApplicationSet-generated, but pointing at overlays already confirmed empty — not real workloads to plan a home for yet); `05-backup-cronjobs.yaml` (predates and would duplicate the plan's per-producer B2 backup design — see the Velero decision above).

**Real, live, and still genuinely unaccounted for in this document — flagged, not placed, because neither this repo nor the plan (as read) has made a decision about them yet:**

- Hetzner-specific, needs a netcup equivalent the plan hasn't named: `hcloud-ccm` (Hetzner Cloud Controller Manager), `hcloud-csi` (Hetzner Cloud CSI driver), the cert-manager Hetzner DNS-01 solver config.
- Security/operations tooling with no corresponding gate at all in the 35-gate plan as read: Vault, Vaultwarden, CrowdSec, Headlamp, KEDA, Reflector, Sealed Secrets, and the audit-logging stack (fluent-bit + rclone-to-B2 sync). All seven are real, currently live in K3s-HA, and none of them appear in the plan's Gate 32 named-workload list or anywhere else grepped in `Initial Stages Plan.txt`. This document does not invent a location for them under `infrastructure/` or `platform/` — doing so would be a structural decision this doc isn't positioned to make silently. **Update 2026-10-08 (gate-ledger O43, O44): Vault, Vaultwarden, Reflector and Headlamp are withdrawn and will not be built on netcup; CrowdSec and KEDA are deferred. This paragraph is the historical gap record and its mentions of them are not a to-do.** Surfacing the gap is the deliverable here; closing it needs its own gate-style decision (mechanism, and whether each is even wanted on netcup at all, e.g. Vaultwarden and Headlamp may simply not be needed there). <!-- provider-drift-ok: historical source platform comparison -->

## Accounting for the GPBRMS spec

The uploaded Enterprise Governance, Policy & Business Rules Architecture Specification was read in full before the pass that introduced `gpbrms/` above. It **is not a Veridex-Platform or netcup document** — it explicitly scopes itself to the current Hetzner cluster: "Current cluster: 6× CPX32 (24 vCPU / 48 GB RAM)" (§19, corrected 2026-09-03 from an earlier 5×CPX32 figure), namespace placement into the existing `docintel` namespace (§3.3), and migration numbering tied to `services/dip-migration-runner/migrations/` — all K3s-HA-repo paths and figures. So it doesn't hand this repo a netcup-specific fact the way the Initial Stages Plan does. Its relevance is indirect but real: it's more migration inventory bound for this repo eventually, the same way the DIP application services accounted for in `wave-1` through `temporal-nats-workers/` already are. <!-- provider-drift-ok: historical source platform comparison -->

Three things from it changed this document when it was first incorporated:

1. **What "governance-service" actually is.** The tree before that pass listed a bare `governance-service` under `wave-1-foundation`, inherited from an earlier, less specific pass. The spec's own audit-reconciliation note (2026-09-03) states plainly that GP-0 through GP-4 — governance-service, metadata-service, policy-service, and rule-service — are **executed and live** in K3s-HA today, with GP-5 through GP-8 (decision-service, compliance-service, governance-portal, governance-worker) still planned. The `gpbrms/` group reflects that split accurately instead of one vague name standing in for four-to-eight real services. <!-- provider-drift-ok: historical source platform comparison -->
2. **A naming collision this repo would otherwise walk into.** This document's own `applications/` tree already had a `wave-5-governance` group for HITL and processing-authorization services — an entirely different thing from GPBRMS's "governance" (artifact lifecycle, ownership, policy-to-rule traceability). That group was renamed `wave-5-workflow-governance` specifically to keep the two apart. (This turned out to be the first instance of a pattern that recurred again this pass — see the naming caveat above.)
3. **A namespace precedent worth carrying forward.** GPBRMS's own §3.3 explicitly considered and rejected a dedicated `governance` namespace, deploying all eight services into the same namespace as the DIP execution plane they govern, because the existing RLS + Cilium NetworkPolicy model already provides whatever isolation a separate namespace would exist for. This repo's own namespace map isn't decided until Gate 32, but this is a documented precedent against giving `gpbrms/` its own isolated namespace by default when that gate is reached.

Two things from it did **not** change this document, on purpose:

- **Capacity.** The spec states GPBRMS adds "~2.4 vCPU / 2.8 GB RAM requests (~10% of the 6-node cluster capacity)" — a Hetzner-specific figure, measured against a 6×CPX32 fleet this repo doesn't have. It's additive to whatever this repo's own Gate 26 capacity conflict (MinIO's four failure domains vs. Longhorn's three replicas on a two-worker fleet, already flagged in `capacity-budget.md`) has to resolve — not a substitute for that math, and not something to bake into this tree as a number.
- **An internal contradiction in the spec itself is not this repo's problem to fix.** Its own §17 reconciliation note claims "there is no separate policy-service," which contradicts both its own §3.1 service list and the live K3s-HA repo state (a `policy-service` Deployment does exist there — confirmed by reading `gp3/deployment.yaml` directly in an earlier pass). Worth remembering when `gpbrms/` actually gets populated here, so the migration doesn't quietly inherit that contradiction, but not something this structure document resolves. <!-- provider-drift-ok: historical source platform comparison -->

## What's confirmed vs. what's a placeholder

Confirmed real today: `bootstrap/`, `projects/veridex.yaml`, `infrastructure/namespaces.yaml`, `infrastructure/ingress/traefik.yaml` (path changes only — content unchanged), `policies/` (created in an earlier pass). Everything under `platform/` and `applications/` — including all of `gpbrms/` and the four platform entries added this pass — is a placeholder directory name inferred from the plan's own workload list, the namespace rollout order, and (for `gpbrms/`) the governance spec's own phase numbering, or from a direct inventory match against K3s-HA's live Applications — not a commitment to that exact layout once Gates 12-14 and 32 actually close. `secrets/`, `vendor/`, and `templates/` are placeholders for patterns worth having ready, not directories this repo needs today. The Hetzner-specific and security/ops items listed in the inventory-accounting section above are deliberately **absent** from the tree — that absence is the flag, not an oversight. <!-- provider-drift-ok: historical source platform comparison -->

## Migration notes

Only two real moves are proposed against what exists today — everything else is either already correct or doesn't exist yet to move:

1. `infrastructure/traefik.yaml` → `infrastructure/ingress/traefik.yaml` (update `root-application.yaml`'s recursive watch needs no change — it already recurses all of `gitops/` — but confirm no other manifest hardcodes the old path).
2. `infrastructure/monitoring.yaml` → `infrastructure/monitoring/monitoring-app.yaml` (same recursion note; do this before Gate 11 adds the rest of the observability stack, not after).

Everything else — `secrets/README.md`, `gitops/README.md`, and every `platform/`/`applications/` subdirectory (`gpbrms/`, `temporal-nats-workers/`, and the four new `platform/` entries included) — is additive scaffolding with no existing file to move, so there's no sync risk in creating it ahead of the services that will eventually populate it. The Hetzner-specific and security/ops gap items are not scaffolding to create yet at all — they need a decision first.
