# Gate 13 — Four-domain MinIO — build status

**This is a build record, not a closure record.** No ledger row is written by a
build (skill §7.3), and Gate 13 cannot close until Gates 22, 23 and 24 close
first — ordering decision **O1**, which allows Gate 13 to be *built* once Gates
0–12 are closed and requires 22 → 23 → 24 to close before Gate 13 does.

| | |
|---|---|
| Mode | `build` |
| Branch | `feat/gate-13-four-domain-minio` |
| Plan | `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c6`, sha256 `570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f` (committed, clean) |
| Target identity | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`; API `https://127.0.0.1:16443` (SSH tunnel to veridex-server-1:6443) |
| High-risk | **yes** — MinIO persistence, PV creation, control-plane node scheduling (CLAUDE.md §12) |
| Deployed | **no** — nothing has been applied to the cluster; see §5. Deployment authorization not yet requested with its blast radius. |

## 1. Dependency check

`VERIFIED` against `docs/evidence/gate-ledger.md`: Gates 0–12 all hold a current
closed-gate row (plus Gate 32). The reopen log is empty, so none is reopened.
Gate 12's row carries **EG121 DEFERRED to Gate 13** under ordering decision O7 —
that criterion is discharged by check G13-C1 below.

Forward references in Gate 13's own text (Gates 22, 23, 24) are already decided
by **O1** and are closure blockers, not build blockers. The *Open ordering
conflicts* section names no conflict involving Gate 13.

## 2. Gate text, verbatim

> **End state.** One distributed MinIO deployment of four pinned server pods
> forms a single server set across four labelled node/storage domains. TLS,
> erasure coding, healing, quotas, lifecycle and audit logging are configured.
> Scheduling rules are enforced per Gate 23, capacity thresholds per Gate 24,
> and the disclosed MINIO_KMS_SECRET_KEY incident (Gate 22) is closed before
> this gate can pass.

> **Acceptance evidence.** Topology assertion; write/read/delete; multipart
> test; hard-stop one instance during I/O; read/write continues; restore; heal
> completes; checksum and object count match.

> **Stop condition.** Four pods on fewer than four nodes, shared storage path,
> Longhorn-backed data, unavailable service after one failure, incomplete heal,
> capacity below safety threshold, or the KMS key incident still open.

## 3. Checks

Decomposed from the acceptance evidence — nothing invented, nothing dropped.
All six are implemented in `tools/gate13-minio-acceptance/`.

| Check | Acceptance clause | Method |
|---|---|---|
| G13-C1 | Topology assertion | `-check G13-C1` — four pods, four distinct nodes, exactly four labelled domains, four unique local paths, none CSI/Longhorn-backed. Also discharges Gate 12's deferred EG121. |
| G13-C2 | Write / read / delete | `-check G13-C2` — round trip with sha256 verification; delete confirmed by `NoSuchKey`. |
| G13-C3 | Multipart test | `-check G13-C3` — 48 MiB in 16 MiB parts; composed ETag asserted so a single PUT cannot pass as multipart. |
| G13-C4 | Hard-stop one instance during I/O; read/write continues | `-check G13-C4 -allow-disruption` — pod deleted at grace period 0 with a writer in flight; writes must keep succeeding. **Destructive.** |
| G13-C5 | Restore; heal completes | `-check G13-C5` — same instance returns, set regains write quorum, verified write/read after. |
| G13-C6 | Checksum and object count match | `-check G13-C6` — every recorded object re-read byte-identical; server-side listing count reconciled against what was written. |

## 4. What was built

### Owning layer: Ansible (host / OS)

| Artifact | Purpose |
|---|---|
| `ansible/inventory/production/group_vars/all.yml` (MinIO section) | `minio_storage_nodes`, `minio_data_path`, ownership, domain label, advisory drive capacity |
| `ansible/roles/minio-node-storage/tasks/main.yml` | Creates `/var/lib/minio/data` on the four domains; asserts the path is outside `/var/lib/longhorn` and not on a Longhorn mount |
| `ansible/roles/minio-node-labels/tasks/main.yml` | Makes exactly four nodes carry `veridex.io/storage-domain=minio`; asserts the set is exactly four |
| `ansible/playbooks/prepare-minio-nodes.yml` | Runs both, before Argo first syncs |

### Owning layer: Kubernetes manifests

`kubernetes/platform/object-storage/`

| File | Purpose |
|---|---|
| `00-storageclass.yaml` | `minio-local`, no provisioner, WaitForFirstConsumer, Retain, explicitly not default |
| `01-persistentvolumes.yaml` | Four `local` PVs, one per domain, node affinity pinned |
| `02-tls.yaml` | Self-signed Issuer → CA → `minio-tls` covering every peer and client DNS name |
| `03-services.yaml` | Headless (with `publishNotReadyAddresses`) + ClusterIP S3 endpoint |
| `04-statefulset.yaml` | Four pods, Parallel management, required anti-affinity, node affinity, explicit tolerations, digest-pinned image |
| `05-poddisruptionbudget.yaml` | `minAvailable: 3` |

`kubernetes/cluster/namespaces/active/veridex-object.yaml` — promoted from
`planned/`, lifecycle label `planned` → `active`.

### Owning layer: GitOps

`gitops/platform/minio/application.yaml` — Argo CD Application, sync wave 2,
no `resources-finalizer` so deleting it never cascades into deleting the PVs.

### Acceptance harness (Go)

`tools/gate13-minio-acceptance/` — `minio-go/v7` + `client-go`, modelled on the
reference implementation in `caribrefresh-source/k3s-ha` <!-- provider-drift-ok: cites the read-only reference repository for client idioms only, deploys nothing there -->
(`services/file-manager/internal/store/minio.go`,
`services/preview-service/internal/minio/client.go`). It emits evidence files
carrying every field skill §5 requires, with credentials redacted from the
recorded command line.

## 5. Not done — this gate is not deployed

Nothing above has been applied to the cluster. The repo's root Application
syncs automatically with `prune` and `selfHeal`, so **merging the Application
to `main` is itself the deployment**, and that is a high-risk mutation needing
explicit authorization under CLAUDE.md §12 / skill §6. That authorization has
not been given and is not implied by `build`.

Remaining build items, each named rather than quietly dropped:

1. ~~**`minio-root-credentials` Secret.**~~ **Done 2026-09-20.** `sops` 3.13.3
   and `age` 1.3.2 installed to `~/bin` under the authorization given in this
   session; the sops binary was verified against the release's own checksums
   file. Credentials generated with crypto-grade randomness and encrypted to
   both `.sops.yaml` recipients. Plaintext never entered the repository — it
   was staged in the session scratchpad, encrypted in place, verified as
   ciphertext, moved, and the staging copy removed. The Application now uses
   the ksops plugin source, with `kustomization.yaml` coverage asserted so no
   manifest can be silently undeployed.
   **Still owed:** an entry in `docs/security/secret-register.yml`. That file
   carries uncommitted Unit 15 changes, so adding to it now would mix unrelated
   work into a Gate 13 commit.
2. **A fresh KMS key.** The disclosed `MINIO_KMS_SECRET_KEY` from the reference
   cluster must never be carried over — it is the subject of Gate 22 and is
   treated as compromised. No KMS key is configured in the StatefulSet yet;
   Gate 22 owns introducing the replacement.
3. **Audit logging.** Gate 13's End state requires it. Fluent Bit already ships
   every node to Loki, so the intended path is MinIO's audit webhook into a
   Fluent Bit HTTP input — an additive change to the Gate 11 monitoring stack,
   not yet made.
4. **Quotas and lifecycle.** Also named in the End state. Bucket-level quota and
   lifecycle rules depend on the bucket architecture Gate 18 defines; only the
   Object Lock API is enabled here so that Gates 18–19 can create locked buckets
   correctly the first time.
5. **CI topology guard and the "fewer than four pods/nodes" alert** (Gate 23
   items 7 and 8).

## 5a. Adversarial hardening loop

**Iterations run: 1.** Verifier independence: **Tier 0** — the same context that
wrote the change. Skill §6 requires **Tier 2 or higher** for a high-risk gate to
PASS, so this is disclosed as insufficient for closure, not presented as done.
An independent review of this branch is owed before Gate 13 closes.

| # | Finding | Fix | Attack tried | Outcome |
|---|---|---|---|---|
| 1 | Certificates mounted at `/opt/minio/certs` but MinIO never told to look there; it defaults to `$HOME/.minio/certs`, which does not exist for uid 1000 on a read-only root filesystem. TLS would not load and the `https://` peer URLs would never form the set. | Explicit `--certs-dir /opt/minio/certs` (`55ef89a`) | Checked whether a missing certificate could now fail *quietly*: with an explicit certs-dir and https peer URLs it cannot — startup fails loudly instead. | Fixed |
| 2 | `fsGroup: 1000` with no `fsGroupChangePolicy` makes the kubelet recursively chown the whole drive on every start — minutes of churn per restart on a 150Gi member, running during exactly the recovery G13-C5 measures. | `fsGroupChangePolicy: OnRootMismatch` (`55ef89a`) | Considered the case where the path root is already correct but files beneath it are not: `OnRootMismatch` would skip the walk and MinIO could fail to write. `roles/minio-node-storage` owns the root, so the root is authoritative. Accepted, recorded. | Fixed |
| 3 | G13-C6 reconciled a **bucket-wide** listing against this run's record, so leftovers from an earlier run inflated the count — and could mask an object this run actually lost. | Per-run key prefix, listing scoped to it (`4089555`) | Two runs starting in the same second would share a timestamp prefix. Closed by adding a random nonce to the prefix. | Fixed |

Re-identification after the fixes surfaced one new issue, deliberately not
fixed: nothing deletes acceptance objects afterwards, so the bucket grows by
one prefix per run. Automatic teardown is a delete loop against a bucket and
should be an explicit operator action, not something a test does on its own.

**IIR check.** *Immutable* — every fix committed on the branch, image pinned by
digest, chart-free manifests, `minio-go` and `client-go` pinned in `go.mod`.
*Idempotent* — both Ansible roles report `changed=0` on a rerun by construction
(file state and `kubectl label --overwrite`), though this has **not been
executed**, so it is `ASSUMED`, not `VERIFIED`. *Reproducible* — `go build` and
`go vet` are clean from a clean module cache; the manifests validate against the
live API under `--dry-run=server`.

## 6. Open risks found during the build

- **`VERIFIED` — MinIO shares a filesystem with etcd on two domains.** Every
  node has a single virtio disk with one root partition and no free extents, so
  the four domains are dedicated *paths*, not dedicated devices. On
  veridex-server-1 and veridex-server-2 that filesystem also holds etcd. PV
  `capacity` is advisory and enforces nothing, so object growth that fills the
  root filesystem would stop an etcd voter. Gate 24's write-stop threshold is
  the control; until it exists this is unmitigated.
- **`VERIFIED` — heterogeneous domains.** The two agents have 462–464 GiB free;
  the two control-plane nodes 229–230 GiB. MinIO sizes an erasure set by its
  smallest drive, so all four PVs are set to an equal 150 GiB and the agents'
  extra capacity is unused. Gate 24 owns whether that is the right number.
- **`DOCUMENTED` — Gate 12's EG121 is still open** until G13-C1 runs live.
