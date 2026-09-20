```yaml
gate: 12
check: G12-C5b (preflight: longhornctl check preflight, Longhorn v1.12.1)
captured_utc: 2026-09-20T11:33:08Z .. 2026-09-20T11:33:20Z
repo_commit: 3277119a87922b3d529a3b926b6dad5d3a9825bf   # main after PRs #107 and #106
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; run on veridex-server-1 against its local API (KUBECONFIG=/etc/rancher/k3s/k3s.yaml)
captured_by: agent (ssh to veridex-server-1, host keys checked against ansible/files/known_hosts)
command: longhornctl check preflight   # v1.12.1 linux-amd64; 'install preflight' was NOT run
exit_status: 0   # longhornctl reports findings in its output, not in its exit status
proof_class: live
result: run 1 (11:33Z) FAIL, one error on all five nodes (nfs kernel module not loaded); run 2 (12:02Z, after PR #109) PASS, 0 errors and 0 warnings on all five nodes
limitations: see the end of this file
```

> **Update, run 2.** PR #109 (merged as `249aa30`) loads and persists the `nfs` module through `roles/longhorn-host-prereqs`. The playbook was run twice: run 1 `changed=2` on every node (persisted file, `modprobe nfs`; `dm_crypt` skipped as already loaded), run 2 `changed=0` (`raw/nfs-module-playbook-2026-09-20.txt`). `longhornctl check preflight` was then re-run the same way (same binary, same verified digest, check only, binary removed afterwards): `raw/longhornctl-check-preflight-run2-after-nfs-2026-09-20.txt`, started 12:02:27Z. Result on each of `veridex-agent-1`, `-2`, `veridex-server-1`, `-2`, `-3`: **errors=0, warnings=0, info=11**, including `[KernelModules] nfs is loaded`, `[KernelModules] dm_crypt is loaded` and both multipathd lines inactive. The run-1 section below is kept as the record of what was found.

# `longhornctl check preflight`, Longhorn's own CLI

## How it was run

Longhorn's docs describe `longhornctl check preflight` as the preflight check for the cluster: it deploys a temporary preflight-checker DaemonSet, reads a per-node result, and cleans up. It does not change the nodes; `longhornctl install preflight` is the separate command that installs prerequisites, and it was **not** run.

There is no Windows build (v1.12.1 ships Linux and macOS), and the API tunnel on this workstation is bound to the Windows loopback and unreachable from WSL, so the Linux binary was run on `veridex-server-1`:

- Binary: `longhornctl-linux-amd64` v1.12.1, downloaded from the release URL and checked on the node against `c4845f9713f3cabf55c98ce09ec1f1667216fecfbe7cd9eb032affe918724db0`. That value is the `digest` field GitHub's release API reports for the asset and it equals the release's published `.sha256` file. `sha256sum -c` printed `longhornctl: OK`.
- The binary was removed from the node afterwards (`raw/longhornctl-check-preflight-2026-09-20.txt` ends `binary removed`). The checker DaemonSet was created and cleaned up by the tool ("Cleaning up preflight checker" twice in its log).
- Raw output: `raw/longhornctl-check-preflight-2026-09-20.txt`.

## Result (identical on veridex-agent-1, -2, veridex-server-1, -2, -3)

| Level | Finding |
|---|---|
| **error** | `[KernelModules] nfs is not loaded. (exit code: 1)` |
| info | `[MultipathService] multipathd.service is inactive` and `neither multipathd.service nor multipathd.socket is running` |
| info | `[IscsidService] Service iscsid is running` |
| info | `[KernelModules] dm_crypt is loaded` |
| info | `[NFSv4] NFS4 is supported`; packages `nfs-common`, `open-iscsi`, `cryptsetup`, `dmsetup` installed |
| info | `[KubeDNS] Kube DNS "coredns" is set with 2 replicas and 2 ready replicas` |

This independently confirms the multipathd and `dm_crypt` fixes (the CLI, not only Longhorn's node conditions, now sees multipathd inactive and `dm_crypt` loaded).

## The finding Longhorn's node conditions did not show

The `nfs` kernel module is not loaded on any node. Longhorn's `nodes.longhorn.io` conditions (`Ready`, `Schedulable`, `RequiredPackages`, `KernelModulesLoaded`, `Multipathd`) are all True, so this check is stricter than they are. The `nfs` module is needed for RWX volumes (Longhorn's share-manager exposes them over NFSv4) and for NFS backup targets. Every volume in this cluster is ReadWriteOnce (`ansible/inventory/production/group_vars/all.yml`, Storage section), so nothing needs it today, and the kernel normally loads it on the first NFS mount. It is a real preflight error by the CLI's own definition, and a decision is pending: load and persist `nfs` in `roles/longhorn-host-prereqs` (the `dm_crypt` precedent), or record it as not applicable to an RWO-only cluster.

## Limitations

- `longhornctl` was run once, from one node's API. It reports the node-level view of every node from that single run.
- Its exit status was 0 despite an error-level finding, so it cannot be used as an automated gate without parsing its output.
- Verifier independence: Tier 0.
