```yaml
gate: 12
check: G12-C5 (preflight: Longhorn node conditions)
captured_utc: 2026-09-20T10:08:00Z .. 2026-09-20T10:42:00Z
repo_commit: feat/gate-12-disable-multipathd (PR #107, NOT merged), branched from 2e722a96966caff2da5ddbaf5db5ce39ed712719
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; hosts veridex-server-1/2/3, veridex-agent-1/2 (SSH host keys checked against ansible/files/known_hosts with StrictHostKeyChecking=yes)
captured_by: agent
command: ansible-playbook playbooks/prepare-longhorn-hosts.yml (ansible-core 2.21.4, ansible.cfg enforced, run twice)
exit_status: 0
proof_class: live
result: PASS (with the limitation that `longhornctl check preflight` itself was not run)
limitations: see the end of this file
```

# multipathd disabled and masked; Longhorn node conditions cleared

## Why the blacklist was replaced

After PR #105 the host daemon carried an `sd*` blacklist (asserted with `multipathd show config` on all five nodes) and Longhorn still reported `Multipathd=False`, reason `MultipathdIsRunning`, `lastTransitionTime 2026-09-20T07:53:37/44Z`, across two of its own re-checks, including one on server-3 after its manager restarted. Longhorn's guidance is to disable multipath when it is not needed, and its check warns whenever the service is running.

## Pre-check, read-only, every node, 2026-09-20

```text
root source: /dev/vda3            mpath-type devices in lsblk: 0
multipath -ll lines: 0            dm multipath targets: No devices found
multipathd.service enabled   multipathd.socket enabled   multipath-tools-boot.service masked
backing disk of /var/lib: /dev/vda3
```

Identical on veridex-server-1, -2, -3, veridex-agent-1 and -2.

## Rollout (`raw/multipathd-disable-playbook-2026-09-20.txt`)

| Run | Result on each of the 5 nodes |
|---|---|
| 1 | `ok=15 changed=3 failed=0`: assertions passed, socket and service stopped and disabled, both masked, stock `multipath.conf` restored |
| 2 (idempotency) | `ok=14 changed=0 failed=0 skipped=2`: already-masked units skipped, no error |

The role re-asserts on every run that root is not on `/dev/mapper`, no `mpath` block device exists, and `dmsetup ls --target multipath` reports "No devices found", and it refuses to proceed otherwise.

## Longhorn's own view (`nodes.longhorn.io`, 10:41Z)

| Node | Ready | Schedulable | RequiredPackages | KernelModulesLoaded | Multipathd |
|---|---|---|---|---|---|
| agent-1 | True | True | True | True | **True** (since 10:23:37Z) |
| agent-2 | True | True | True | True | **True** (since 10:23:44Z) |
| server-1 | True | True | True | True | **True** (since 10:23:37Z) |
| server-2 | True | True | True | True | **True** (since 10:23:37Z) |
| server-3 | True | True | True | True | **True** (since 10:17:23Z) |

`KernelModulesLoaded` had cleared earlier (08:53Z) after `dm_crypt` was loaded. Longhorn re-runs this environment check on its own schedule (observed transitions at :53 and :23 past the hour); no manager restart was needed.

## Functional check with multipathd masked

Volume `acc-degrade`: the writer pod was deleted (volume detached). A pod pinned to `veridex-agent-2` attached it, printed `blob: OK` and wrote 5 lines, then was deleted. A pod pinned to `veridex-server-1` attached it again, printed `blob: OK` and wrote 5 lines, then was deleted, leaving the volume `detached`. Baseline `sha256 125ef94b793dde479331ccf5c55bed5ddcb169902a6b08c725cec3d65666354a`. The earlier tests (degradation, rebuild) also ran with multipathd already masked from about 10:10Z.

## Limitations

- `longhornctl check preflight` was **not run**. `longhornctl` v1.12.1 ships Linux and macOS builds only; this workstation is Windows and cannot reach the API from a container (the tunnel is bound to 127.0.0.1). Longhorn's node conditions are the manager's own environment checks, but they are not the CLI's output. Running `longhornctl-local` on a node needs a binary downloaded onto a production host and was not attempted.
- PR #107 is not merged; the hosts hold the change but `main` still contains the blacklist role until it merges.
- The reattach test wrote to the volume but did not re-read the `reattach.log` lines afterwards; the check is the checksum and the successful attach and write on two different nodes.
- Verifier independence: Tier 0.
