# Monitoring durability and self-observation — build status

**Updated:** 2026-09-22

This record covers a remediation of the `monitoring` Argo CD Application, not a
numbered gate. Gate 11 built the stack and closed honestly; what follows are
four defects found by reading the live namespace on 2026-09-22, each of which
was a valid manifest that no existing check could have rejected.

Evidence labels per `.claude/CLAUDE.md` §1.

## What was found

| # | Finding | Evidence | Label |
|---|---|---|---|
| 1 | Loki kept all logs in a hostPath on `veridex-agent-2`, pinned there by a `nodeSelector`. That store holds container logs, Kubernetes events, every delivered alert, and MinIO's S3 audit trail. Losing that node loses 14 days of all four and Loki cannot reschedule. | `loki-deployment.yaml` at `345845d`; live pod `loki-5698cc5764-8mdfc` on `veridex-agent-2` | VERIFIED |
| 2 | Loki ran within ~57Mi of an OOMKill. `ContainerMemoryNearLimit` (>85% of a 384Mi limit) fired and resolved 18 times in the 24h to 2026-09-22T16:44Z. | `alert-sink` delivery log, 24h window | VERIFIED |
| 3 | node-exporter was CPU-throttled on all five nodes. `ContainerCPUThrottlingHigh` fired 74 times in the same 24h — 74 of the 93 firing notifications in that window, so anything real competed with its noise. | `alert-sink` delivery log, 24h window | VERIFIED |
| 4 | The stack monitored everything except its own log pipeline. Fluent Bit was not scraped at all, so no `fluentbit_*` series existed: "logs stopped arriving from a node" and "the MinIO audit webhook stopped being received" were both unobservable. | `vmagent-deployment.yaml` scrape jobs at `345845d` | VERIFIED |

Two further observations are recorded but **not** changed here — see Residual
risks.

Worth naming, because it explains why nothing caught finding 1: the cluster
already bans hostPath **PersistentVolumes** (`kubernetes/cluster/policies/
pv-host-paths.yaml`, admission-enforced). Loki did not use one. A `hostPath`
volume declared inline in a PodSpec is a different object that policy never
sees, so the control that looks like it covers this case does not. The new
lint works on the PodSpec, which is where the gap was.

## What changed

| Change | File | Why |
|---|---|---|
| Loki moves to a 20Gi Longhorn PVC; `nodeSelector` removed, worker-preferred affinity added; root `chown` init container replaced by `fsGroup: 10001` | `loki-pvc.yaml` (new), `loki-deployment.yaml` | Finding 1. The same migration vmsingle made on 2026-09-20, following that file's pattern deliberately. |
| Loki memory 128Mi/384Mi → 256Mi/1Gi | `loki-deployment.yaml` | Finding 2 |
| node-exporter CPU 20m/100m → 50m/250m | `node-exporter-daemonset.yaml` | Finding 3 |
| `fluent-bit` scrape job, `role: pod` in `monitoring`, `metrics_path: /api/v2/metrics/prometheus` | `vmagent-deployment.yaml` | Finding 4 |
| `vmagent-pod-discovery` Role and RoleBinding in `monitoring` | `rbac.yaml` | The existing Role covers `kube-system` only; without this the new job would have been refused by the API server and discovered nothing. Found by adversarial review of the change itself, not by the original analysis. |
| `log-pipeline` alert group: `LokiDown`, `LokiScrapeMissing`, `LogShippersNotScraped`, `LogDeliveryFailing`, `LogIngestionStalled`, `LogIngestionPaused`, `LogPipelineMetricsMissing` | `vmalert-deployment.yaml` | Finding 4 |
| kubelet reads its own resolver file (`--resolv-conf`), written per node with a declared 2-entry nameserver list; `search`/`options` from the node are preserved | `ansible/roles/k3s-{server,agent}/*`, `group_vars/all.yml` | Host-layer DNS noise (below) |
| `lint-monitoring-durability.py` + 17 mutation tests; `validate-monitoring-configs.py` + self-test; both wired into CI | `scripts/`, `tests/`, `.github/workflows/ci.yml` | So the four findings cannot come back silently |

### Host DNS

Every host-network pod on every node emits `DNSConfigForming` continuously:
netcup's delivered resolver list exceeds the 3 nameservers kubelet may pass to
a pod, so it truncates and re-warns on every pod sync (7,900+ events per pod
object by 2026-09-22 — VERIFIED from the live event stream). The node's own
`/etc/resolv.conf` is deliberately **not** touched: this points kubelet at a
file of our own, so the blast radius stays inside kubelet and host resolution
(apt, SSH) is unchanged.

**This is not applied by merging.** It takes effect only when
`install-k3s-servers.yml` / `install-k3s-agents.yml` are next run, and k3s
restarts per node as that rolls. Owner decision, 2026-09-22: write it now,
apply deliberately later.

## Validation performed

Pre-merge, all local. No live cluster state was changed.

| Check | Result | Label |
|---|---|---|
| `lint-monitoring-durability.py` against this branch | 5 checks pass | VERIFIED |
| Same lint against `origin/main` | **10 violations** — it reproduces all four findings, which is the proof it is not vacuous | VERIFIED |
| `tests/test_monitoring_durability.py` | 17/17 pass, each reintroducing a real mistake and requiring rejection | VERIFIED |
| `vmalert:v1.152.0 -dryRun` on the rendered `rules.yml`, at the pinned digest | parses; PromQL and annotation templates accepted | VERIFIED |
| Same, with a deliberately invalid expression | rejected: `bad MetricsQL expr` — the validator can fail | VERIFIED |
| `vmagent:v1.152.0 -promscrape.config.dryRun` on the rendered `scrape.yml` | `-promscrape.config is ok` | VERIFIED |
| `kubectl apply --dry-run=client --validate=strict` on all six changed manifests | accepted | VERIFIED |
| `yamllint -d relaxed ansible/ kubernetes/ gitops/` | exit 0 | VERIFIED |
| `lint-appproject-resource-permissions`, `lint-namespaces`, `lint-namespace-contract`, `lint-provider-drift`, `lint-secret-register`, `lint-wave6-network-deferral`, `lint-network-policy-api-inventory` | all pass | VERIFIED |
| Ansible playbook syntax checks (server, agent, prepare-hosts) + inventory graph | pass at ansible-core **2.21.4**, the version `ansible/requirements-python.txt` pins, in a clean container. The local WSL control node runs 2.20.1, so it was not trusted for this | VERIFIED |
| `ansible-lint` 26.9.0 on both k3s roles at the pinned core | 8 findings, all pre-existing (`curl`/`systemctl` in `command`, shell pipefail, role naming); **none** in the tasks added here | VERIFIED |
| Resolver file rendered from the role's own task content against a simulated netcup `/etc/resolv.conf` | 2 nameservers, `search`/`options` preserved, no stray blank lines. Byte-identical at ansible-core 2.20.1 and 2.21.4 | VERIFIED |
| Same render run twice | `changed=0` on the second run, at both core versions — idempotent | VERIFIED |
| vmagent reloads scrape config without a restart | `--promscrape.configCheckInterval=30s` is already set, so the new job starts within ~30s of the ConfigMap landing | VERIFIED |
| Longhorn has room for the new 20Gi volume | 237–483 GiB available across three storage nodes; 16 GiB scheduled today | VERIFIED |
| RBAC guard admits the new Role/RoleBinding | `monitoring` carries `veridex.io/data-classification`, so both policies apply; no wildcards, `roleRef.kind: Role`, same-namespace subject | VERIFIED by reading the CEL |

## Not verified

- **Sizing.** 20Gi for Loki, 1Gi memory and 250m CPU are reasoned from alert
  behaviour and upstream defaults, not from measurement: reading
  `container_cpu_usage_seconds_total` or Loki's own ingestion rate needs
  metrics access the read-only `veridex-operator` identity does not have, and
  break-glass was not used for a sizing question. `PVCUsageHigh` (75%),
  `ContainerMemoryNearLimit` and `ContainerCPUThrottlingHigh` are the
  verification: if a number is wrong, it says so again. ASSUMED.
- **`fluentbit_input_ingestion_paused`** is DOCUMENTED from the Fluent Bit
  manual, not confirmed against 5.1.2. If absent, `LogIngestionPaused` is
  inert — which is why `LogPipelineMetricsMissing` exists.
- **Live behaviour of anything here.** Nothing has been applied.

## Applying and rolling back

Merging to `main` applies the Kubernetes half: the `monitoring` Application
has `automated: {prune: true, selfHeal: true}`, so there is no separate
approval step. Expected sequence:

1. PVC `loki-data` is created and binds (Longhorn `longhorn`, immediate).
2. Loki's Deployment rolls with `strategy: Recreate` — the old pod stops
   before the new one starts, so there is a short gap in log ingestion.
3. Loki starts on an empty volume. **Pre-cutover history stops being
   queryable**, including `{job="minio-audit"}`. Nothing is deleted:
   `/var/lib/monitoring/loki-data` on `veridex-agent-2` is left in place as
   the offline copy, exactly as vmsingle's was.
4. node-exporter rolls one node at a time (default `maxUnavailable: 1`).
5. vmagent picks up the new scrape job within ~30s; vmalert reloads rules on
   its 30s `configCheckInterval`.

**Rollback** is `git revert` of the merge: Loki returns to the hostPath, with
its pre-cutover history still there. The PVC is annotated
`Prune=false,Delete=false`, so a revert does **not** delete the volume or the
logs written after cutover.

**Failure mode to watch:** if the PVC does not bind, Loki stays `Pending` and
all log ingestion stops (the hostPath pod is gone by then). Capacity was
checked; if it happens anyway, revert.

## Post-merge validation

Not yet done. In order:

1. `kubectl -n monitoring get pvc loki-data` — `Bound`.
2. `kubectl -n monitoring get pods -o wide` — Loki `1/1 Running`, and on a
   node of the scheduler's choosing rather than pinned.
3. Loki ingesting: new lines queryable for a recent window.
4. `up{job="fluent-bit"} == 1` for all five pods, and `fluentbit_*` series
   present in vmsingle. If the scrape is wrong, `LogShippersNotScraped` fires
   within 10m — that is the designed signal, not a surprise.
5. 24h later: `ContainerCPUThrottlingHigh` no longer firing for
   node-exporter, `ContainerMemoryNearLimit` no longer firing for Loki. If
   either still fires, the sizing was wrong and needs the next increment.
6. Longhorn reports the volume healthy with its replicas.

## Residual risks

1. **Log history gap.** Pre-cutover logs, including MinIO audit events, are
   offline from the moment Loki restarts. Accepted by the owner on
   2026-09-22; recoverable by hand from the old directory.
2. **Off-cluster backup.** Loki's PVC has the same gap vmsingle's does:
   Longhorn replicas survive a node, not the cluster. Backupstore to B2 is
   Gates 17-21.
3. **No alert reaches a person.** Alertmanager's receivers are deliberately
   no-op; `alert-sink` makes alerts durable and searchable but pages nobody.
   This is a documented Gate 11 limitation needing an authorized credential,
   and is untouched here. Every alert added in this change inherits it.
4. **Monitoring singletons share a node.** vmsingle, vmagent, Grafana,
   Alertmanager and kube-state-metrics were all scheduled on
   `veridex-agent-1` on 2026-09-22. Losing it interrupts metrics, alert
   routing and dashboards together. They would reschedule — Longhorn volumes
   detach and reattach — so this is an interruption, not a loss. Deliberately
   out of scope: the fix is one placement policy for the stack, not five
   ad-hoc affinity blocks.
5. **Fluent Bit downstream timeouts.** `[downstream] connection … timed out
   after 10 seconds (IO timeout)` recurs about every 15 minutes on the audit
   HTTP input, consistent with idle keepalive connections from MinIO being
   reaped. No change made: whether any audit event is actually lost was not
   answerable without the input metrics this change adds. Re-evaluate against
   `fluentbit_input_records_total{name=~"http.*"}` once it has history.
6. **The DNS change is written but not applied**, so the warning flood
   continues until the playbooks are next run.
7. **The new CI job pulls two images from Docker Hub.** Anonymous pulls from
   GitHub-hosted runners are rate-limited per source IP, so this job can fail
   for a reason that has nothing to do with the change under test. That is
   deliberate rather than overlooked: the alternative is skipping validation
   when the image cannot be fetched, which would make "not checked" look
   exactly like "checked and fine". If it becomes a recurring flake, mirror
   the two images rather than softening the check.
