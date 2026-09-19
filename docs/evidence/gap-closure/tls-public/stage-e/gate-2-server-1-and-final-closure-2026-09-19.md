# Gate 2 — `veridex-server-1` and final Stage E closure

| | |
|---|---|
| **Verdict** | **PASS** |
| **Transition anchor (UTC)** | `2026-09-19T18:36:04.7443291Z` |
| **Formal final gate (UTC)** | `2026-09-19T21:31:54.7246717Z` |
| **Observed duration** | More than 60 minutes |
| **Target** | `veridex-server-1`; private `10.2.1.10`; public `152.53.177.26` |
| **Runtime target** | pod `cilium-b5t8s`; host endpoint `3183` |

## Preconditions and recovery

- A fresh, separately named, non-disruptive K3s etcd snapshot was created:
  `stage-e-server1-pre-enforcement-20260919T181750Z-veridex-server-1-1789841871`.
- Snapshot size was `24,420,384` bytes and its SHA-256 was
  `2b2cc62136db1a6ab86cb6d9e485d6069080be52b06da12a6fcebc957ea6552a`.
- Independent root SSH and an authenticated Netcup SCP Screen console were
  established and held before the transition.
- The console dynamically resolved the current Cilium container and host
  endpoint `3183`, then proved `PolicyAuditMode: Enabled`.
- The fallback console rollback was prepared as:

  ```text
  crictl exec "$(crictl ps --name cilium-agent -q | head -n1)" \
    cilium-dbg endpoint config 3183 PolicyAuditMode=Enabled
  ```

Server-1 was deliberately last because both workstation kubeconfigs used a
local SSH tunnel terminating on this node.

## Baseline and transition

The pre-transition gate established:

- all five nodes Ready and all nine applications Synced/Healthy;
- `/readyz?verbose` passed, including `etcd` and `etcd-readiness`;
- all three etcd members healthy and aligned at raft/applied index `3860563`;
- server-2 remained etcd leader and kube-vip holder, so server-1 held neither
  elevated role;
- the private API VIP returned the expected unauthenticated HTTP `401`;
- Cilium reported `OK`, endpoint `3183` was in audit mode, and all six worker
  public probes passed;
- the five-minute verdict baseline allowed peer etcd TCP `2380` and VXLAN UDP
  `8472`, with no legitimate internal denial.

After explicit endpoint-specific approval, the only state change was:

```text
cilium-dbg endpoint config 3183 PolicyAuditMode=Disabled
```

The command returned `Endpoint 3183 configuration updated successfully`, and
the immediate readback reported `PolicyAuditMode: Disabled`. The Kubernetes
tunnel remained operational. No policy manifest was applied or reverted.

## Observation and final cluster-wide gate

Timed checkpoints through 33.35 minutes reported zero non-Ready nodes, zero
unhealthy or OutOfSync applications, API readiness `ok`, a stable kube-vip
holder, and endpoint `3183` still enforcing. The uninterrupted verdict stream
continued to allow legitimate internal etcd and VXLAN traffic; denials were
unsolicited public scans. No internal stop condition occurred.

The 60-minute period elapsed before the formal final gate. The local tunnel
and held SSH process had ended by the later verification session, so both were
re-established rather than treating loss of a local client process as cluster
failure. The provider console remained the independent recovery path.

At `2026-09-19T21:31:54.7246717Z`, the final cluster-wide gate proved:

- K3s active on server-1 and endpoint `3183` still enforcing;
- all five nodes Ready;
- all nine applications Synced/Healthy;
- `/readyz?verbose` passed, including `etcd` and `etcd-readiness`;
- all three etcd members healthy, non-learners, and exactly aligned at
  raft/applied index `3949872`, with server-2 still leader;
- server-2 still held kube-vip and the private VIP returned HTTP `401`;
- Cilium on server-1 reported `OK`;
- all five dynamically checked host endpoints reported
  `PolicyAuditMode: Disabled`;
- TCP `443`, `32537`, and `32538` passed on both worker public IPs.

## Result

`veridex-server-1` passed and remains in enforcement mode. No rollback was
performed. All five host endpoints now enforce the Stage D policies, all five
per-node observation gates passed, and the final cluster-wide Stage E gate
passed. Evidence still requires review and merge before the documentation
ladder may mark Stage E fully Verified.
