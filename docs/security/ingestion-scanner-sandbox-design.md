# Ingestion Scanner Sandbox Design (C10)

| Field | Value |
| --- | --- |
| Threat | C10 in `ingestion-threat-model.md`: a hostile file exploits the scanner or the inspection code and reaches data or the cluster |
| Deliverables | Informs D37 (scanner worker), D38 (quarantine isolation), D69 (network policies), D77 (manifests), D108 (second engine), D111 (ClamAV settings) |
| Gate | EG72 (containment test) |
| Status | `APPROVED`: the v0.15 amendment was approved by Daniel Gessel (`gesseld`) on 2026-10-26, by typed message naming pull request 754 and `bb287248906aae71042456d79eec42fb5d1c53fc` (https://github.com/veridexaicom-source/Veridex-Platform/pull/754#issuecomment-6406046552) (section 4b, YARA runner and pinned ClamAV settings). The earlier text was approved by Daniel Gessel (`gesseld`) on 2026-10-03, by explicit reply "approve C10 and G3". Design only; nothing is built or tested. |
| Evidence label | Design. Nothing here has been built or tested. |

## Goal

Assume a hostile file defeats the parser and runs code inside the scanner. The
design must still keep that code away from other tenants' data, other levels,
the cluster API, and the internet, and must let us notice it and discard the
worker.

## What the repository already gives us

| Fact | Label |
| --- | --- |
| No ClamAV manifests exist in the repository yet; this is a new build. | `VERIFIED` (search) |
| Namespaces use a default-deny ingress and egress `NetworkPolicy` with DNS only to CoreDNS (`kubernetes/cluster/auth-safeguards/05-netpol-baseline.yaml`). | `VERIFIED` |
| Workload hardening fields (no privilege escalation, read-only root filesystem, seccomp profile, no service-account token) are used in `gitops/vendor/nats/values.yaml`. | `VERIFIED` |
| Admission controls use native CEL `ValidatingAdmissionPolicy` with `failurePolicy: Fail`, bound by the `veridex.io/role` namespace label. | `DOCUMENTED` (`docs/architecture/gate-34-native-cel.md`) |
| No sandboxed container runtime (gVisor, Kata) is configured. | `VERIFIED` (search of `gitops` and `kubernetes`) |

## Design

### 1. One pool per level, one file at a time

- Scanner pods are split by level: one pool for Public and Internal, one for
  Confidential, one for Restricted, and one for Executive Only. A compromised pool cannot reach another
  pool's bytes, because each pool holds credentials for its own level only.
- Each pod runs the worker and `clamd` together. They talk over the pod's
  loopback address, so `clamd` has no network exposure.
- A worker handles one file at a time. After a crash, a timeout, a tripped
  limit, or an out-of-memory kill, the pod is discarded and replaced. It is
  never reused. It is also recycled after a fixed number of scans (the count is
  `UNKNOWN` until measured), which limits how long a silent compromise lasts.

### 2. Pod hardening (the baseline)

Every scanner pod must have:

- a non-root user, `allowPrivilegeEscalation: false`, all capabilities dropped,
  and the `RuntimeDefault` seccomp profile;
- a read-only root filesystem, with a size-limited memory-backed scratch volume
  as the only writable path;
- no service-account token (`automountServiceAccountToken: false`) and no
  Kubernetes RBAC;
- no host network, host path, host PID, or privileged mode;
- CPU, memory, ephemeral-storage, and process-count limits, so a bomb is killed
  instead of starving the node;
- an image pinned by digest (D79) and a read-only signature volume.

A native CEL admission policy on the scanner namespaces rejects any pod that
lacks these fields, with `failurePolicy: Fail`. The policy ships with D77.

### 3. Network

- The scanner namespaces keep the default-deny baseline plus DNS.
- Allowed egress is a short list: the object store (raw zone for the pool's
  level), the ingestion database through a non-owner role, and the internal
  signature mirror. Nothing else, and no ingress.
- The Kubernetes API, other namespaces, and the internet are unreachable.
- Signatures come from a separate updater pod, which is the only pod allowed to
  reach the public signature source. Scanners fetch from the in-cluster mirror
  and verify the signatures when `clamd` loads them. This needs fully qualified
  domain name rules on the updater. Whether Cilium's DNS-based egress policy
  works in this cluster is `UNKNOWN`; the fallback is an in-cluster egress proxy
  with an allowlist.

### 3b. Credentials

- Each pool has its own object-store credential: read on its own level's raw
  prefix, write on its own quarantine prefix, nothing on the trusted zone.
- The database role is non-owner and tenant-scoped. It can record a verdict and
  nothing else.
- Credentials come from SOPS and rotate on the D70 schedule. They are not
  mounted in any pod that handles file bytes except the scanner for that level.

### 4. Inspection limits

- Archives are inspected in memory. Entries are never written to disk by their
  path, and entries with traversal paths or symlinks are rejected.
- Explicit limits apply to scan size, file size, recursion depth, file count,
  and scan time, both in `clamd` and in the Go inspection code (D33). The
  numbers are `UNKNOWN` until measured. Hitting a limit is a rejection, never a
  clean verdict.

### 4b. Engines, rules and ClamAV settings (v0.15: D108, D111)

- A standalone YARA runner runs beside `clamd` in the same scanner pod, under the
  same hardening, with no credentials of its own. It shares the pod's network,
  so it can reach only what the scanner pod's egress list allows, and it makes
  no network calls by design. A second
  commercial engine may be added later behind the same interface (owner
  decision OD-1); it must run offline, with no cloud lookups and no sample
  submission.
- Result order: any named-signature FOUND from any engine gives `QUARANTINED`;
  otherwise every `Heuristics.*` name (and any name with no explicit mapping,
  which also alerts) and every Go inspection rejection gives `REJECTED`;
  otherwise any engine error, timeout, outage or zero loaded rules gives
  `retry_wait`, then `reconciliation_required` after exhaustion. Clean only
  when every engine enabled in Git at verdict time returns OK (invariant 22);
  the verdict records which engines were enabled.
- YARA rules live in Git, are compiled in CI, pinned by digest, loaded from the
  internal mirror and verified at load. Zero rules loaded is an error. No YARA
  modules by default; any module is named in an allowlist. Per-rule limits
  apply. Every verdict records every engine and every ruleset digest. The
  switch that turns the runner off is Git-only. Turning an engine off,
  removing, replacing or narrowing a ruleset, or setting any ClamAV value below
  looser than its pinned baseline is a Tier A security-control change that only
  the owner merges. The rules and settings live in this repository, and their
  paths go on the owner-only merge list before any engine is enabled. A CI
  check backs this up: it refuses such a change unless a ledger row naming it is
  already on the base branch, merged in an earlier pull request (D108).
- ClamAV settings are pinned in Git: the exceeds-maximum heuristic on,
  `alert-encrypted` on, `clamd` limits no looser than the Go inspection limits,
  `StreamMaxLength` at least the 100 MiB maximum file size, the `Scan*`
  options named, and all-match scanning on (`AllMatchScan`, with heuristic
  precedence set so a heuristic alert is never hidden by a signature match;
  `DOCUMENTED`, checked by fixture), so a release can cite every detection.
  Whether the exceeds-maximum heuristic covers the scan-time
  limit is `UNCONFIRMED` until a scan-time fixture settles it, before D111 is
  built.
- No sample leaves the cluster for Confidential and above; Public and Internal
  samples are not sent to a vendor either until a tenant policy allows it
  (owner decision OD-3).

### 5. Untrusted output

- The `clamd` reply and any name that came from inside a file are untrusted. The
  reply is parsed with a strict grammar and a length cap (D35). Names from inside
  archives are never copied into verdicts, logs, or events.

### 6. Quarantine move

- The transition and the move follow the D1 rule: copy to the quarantine zone,
  commit the state and the move together, then delete the raw copy. After the
  commit no raw copy remains, and raw credentials cannot read the quarantine
  zone.

### 7. Tripwires

Any of these raises an alert through D66 and discards the pod:

- a denied connection from a scanner pod (visible in Cilium flow records);
- an out-of-memory kill, a limit trip, or a parser panic;
- a failed read of another level's prefix (the object store logs the denial);
- a scanner pod restarting more often than its normal recycle rate.

## What this does not stop

- A kernel or runtime exploit that escapes the container is a node-level
  compromise. D4 treats that as out of scope (X1). A sandboxed runtime such as
  gVisor would reduce this risk. It is not configured today, and adopting it is a
  platform decision (`UNKNOWN`).
- A zero-day that runs code inside the pod can still read the one file in
  front of it. The pool split and one-file-at-a-time rule limit that to a single
  level and a single file.

## Tests (EG72)

Run in the isolated environment against a hostile corpus: an EICAR sample, a
zip bomb, deeply nested archives, archives with traversal and symlink entries,
and malformed containers.

| Check | Pass condition |
| --- | --- |
| Resource limits | The pod stays inside its limits, is discarded, and no verdict says clean |
| Network | Every attempt to reach the Kubernetes API, another namespace, or the internet is denied and alerted |
| Identity | No service-account token is mounted; the worker cannot read the Kubernetes API |
| Filesystem | Writes outside the scratch volume fail |
| Level isolation | A read of another level's object is denied with the scanner's credential |
| Quarantine move | After the transition commits, the raw copy is gone and the raw credential cannot read the quarantine copy |
| Admission policy | A scanner pod missing any required field is rejected |
| Recycle | A pod that trips a limit is replaced, not reused |
| YARA runner (v0.15) | The runner reaches nothing outside the scanner pod's egress list, holds no credential, refuses a ruleset whose digest does not verify, and never yields clean with zero rules |

## Open items

- Recycle count and inspection limit values: `UNKNOWN` until measured.
- Whether DNS-based egress policy works in this cluster, or an egress proxy is needed.
- Whether to adopt a sandboxed runtime.
