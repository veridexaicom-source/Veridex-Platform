# Break-glass kubeconfig use, 2026-09-23: Longhorn strict-local placement test

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | Claude Code agent, on the repository owner's explicit authorization in session (2026-09-23, "Placement test first"), which fixed the scope: one test PVC on `longhorn-strict-local` plus one pod pinned to `veridex-server-3`, confirm the replica's node, then delete both and the Longhorn volume |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml`, identity `system:admin`. The file's contents were not printed or copied |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, and `auth whoami` = `system:admin`, both confirmed through this kubeconfig before any write |
| Window | 2026-09-23T00:41:43Z to 00:43:23Z (100 seconds) |
| Why | Gate 14 step 4: prove the StorageClass's `ASSUMED` single-replica placement before the three-instance CNPG Cluster depends on it. Creating a PVC and pod needs write permission; the default identity is read-only |
| Commands | `get namespace kube-system -o jsonpath={.metadata.uid}`; `auth whoami`; `create -f` of one PVC and one pod in `veridex-database`; then `delete pod`, `delete pvc`, `delete pv pvc-57781490-df89-4331-8953-f4be6dd69a2a`, `delete volumes.longhorn.io pvc-57781490-df89-4331-8953-f4be6dd69a2a -n longhorn-system` |
| What changed | A PVC, a pod, the PV and Longhorn volume they provisioned, all created and deleted inside the window. No other object was created, patched or deleted. Every observation used the default read-only identity |
| Result | PASS: `docs/evidence/gates/gate-14/longhorn-strict-local-placement-2026-09-23.md` |
| Stop conditions | Target UID or identity mismatch; any admission denial; pod not Running within 5 minutes; any object outside `veridex-database` and the test volume in `longhorn-strict-local`. None triggered |
| Emergency mutation? | A test mutation, not a permanent change. It left zero drift: PVC, pod and PV counts in `veridex-database` returned to 0, the Longhorn volume set and replica count (6 and 14) are identical to before, and all 14 Applications are Synced/Healthy. §4's expiry requirement is met by the removal inside the window |
