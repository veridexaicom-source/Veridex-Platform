```yaml
gate: 12
check: G12-C2 (replica anti-affinity, adversarial), G12-C6 (create PVC), G12-C7 (write data), G12-C8 (detach / reschedule)
captured_utc: 2026-09-20T12:55:04Z .. 2026-09-20T12:58:38Z
repo_commit: 249aa30c139a4ce06afa3044a697378a6a015960   # main after PR #109
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1; the capture prints the UID first)
captured_by: agent (script raw/c6c8-capture.sh; writes with the break-glass kubeconfig in namespace longhorn-acceptance and one temporary StorageClass)
command: bash raw/c6c8-capture.sh <kubeconfig>   # every command and its output are in raw/c6-c8-c2-capture-2026-09-20.txt, prefixed with UTC times
exit_status: 0
proof_class: live
result: PASS (C2, C6, C7, C8)
limitations: see the end of this file
```

# Fresh, scripted, saved capture of C6, C7, C8 and the C2 adversarial case

The earlier runs of these steps were shown in the session but not saved as files. This is a new run under a script whose complete output is committed unedited: `raw/c6-c8-c2-capture-2026-09-20.txt` (93 lines, single run, no interleaving). The script is `raw/c6c8-capture.sh`. It cleans up after itself; after the run 0 `c68`/`four` objects and 0 `acc-four-replica` StorageClasses remained.

## C6: create PVC

```text
[12:55:33Z] $ kubectl ... -n longhorn-acceptance get pvc acc-c68
NAME      STATUS   VOLUME                                     CAPACITY   ACCESS MODES   STORAGECLASS   AGE
acc-c68   Bound    pvc-73c15ff8-92c5-4bce-ad3e-71ae85fc67b9   1Gi        RWO            longhorn       27s
```

## C7: write data

A pod pinned to `veridex-agent-1` wrote 50 MiB of random data with `conv=fsync`, then a checksum:

```text
52428800 bytes (50.0MB) copied
WRITTEN 0021f9676d0ebdd5950142cab65e5145968e2743bd0bb529b735e578658e13ca blob
volume=pvc-73c15ff8-... state=attached robustness=healthy attachedTo=veridex-agent-1 replicas=2
  replica ...-r-2c1d7431 node= veridex-agent-1 state= running diskPath= /var/lib/longhorn/
  replica ...-r-65c0455f node= veridex-agent-2 state= running diskPath= /var/lib/longhorn/
```

## C8: detach, then reschedule onto a different node, checksum on the new node

The writer pod was deleted (12:55:41Z). 37 s later the volume was `state=detaching`. A reader pod **pinned to `veridex-agent-2`** (the writer had been on `veridex-agent-1`) attached the volume:

```text
c68-reader   1/1   Running   0   16s   10.44.3.193   veridex-agent-2
blob: OK
0021f9676d0ebdd5950142cab65e5145968e2743bd0bb529b735e578658e13ca  blob
volume=pvc-73c15ff8-... state=attached robustness=healthy attachedTo=veridex-agent-2 replicas=2
```

The checksum computed on the new node equals the one recorded before the detach.

## C2 adversarial: 4 replicas requested, three storage nodes exist

This is the case that discriminates. With three eligible nodes, a 3-replica volume lands on three distinct nodes whether or not anti-affinity is enforced, because capacity forces it. A 4-replica volume cannot be satisfied without co-locating two replicas, so what Longhorn does with the fourth shows whether the rule holds. Free space was ample (`raw/disk-capacity-at-c2-2026-09-20.txt`): 486 GiB on agent-1, 485 GiB on agent-2, 237 GiB on server-3 (servers 1 and 2 hold no disk), so capacity was not the reason.

```text
volume=pvc-b7a3cdd3-... state=attached robustness=degraded replicas=4
  replica ...-r-3c740d17 node= veridex-server-3 state= running
  replica ...-r-45585976 node= veridex-agent-2  state= running
  replica ...-r-70a68df3 node= veridex-agent-1  state= running
  replica ...-r-d27cb54c node= (unscheduled)    state= stopped
Scheduled= False reason= ReplicaSchedulingFailure message= disks are unavailable
nodeIDs: ['(unscheduled)', 'veridex-agent-1', 'veridex-agent-2', 'veridex-server-3'] | distinct scheduled nodes: 3 of 3 scheduled replicas
```

Three replicas on three distinct nodes; the fourth stays unscheduled rather than sharing a node. No two replicas of any volume share a node or a path.

## Limitations

- The volume was `attached/degraded` and a pod on it started: Longhorn does not refuse an under-replicated volume (`allow-volume-creation-with-degraded-availability=false` marks `Scheduled=False` only; see `results.md` findings). The claim here is about placement, not refusal.
- One run of each step. The pod on the 4-replica volume showed a transient `FailedMount` before `SuccessfulAttachVolume` and `Started` (in the pod events in the raw file).
- Writes here use the break-glass identity, as before; a read-only identity cannot reproduce them.
- Verifier independence: Tier 0 for this file.
