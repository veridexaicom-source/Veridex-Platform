# MinIO operations runbook

Procedures for the four-domain MinIO server set in `veridex-object`. Every
section here exists because the situation it covers happened, or was found
latent, while building Gates 13, 22, 23 and 24 on 2026-09-21.

Each procedure is marked **Exercised** (done live, with the date) or
**Untested** (written from how the components behave, never run here). Treat
an Untested procedure as a plan, not a guarantee.

Governing rules: `AGENTS.md` 10.7 to 10.9 and 10.12 (an agent performs no emergency mutation; the
owner performs it and records it within 24 hours with reason, exact scope, blast
radius, rollback and expiry, and reconciles or reverts to zero drift)
and §15 (a hand-applied `kubectl` change is never the permanent fix).

---

## 1. Changing a MinIO setting

**Exercised 2026-09-21.**

Settings that MinIO **persists** in its config store are declared in
`kubernetes/platform/object-storage/06-bucket-policy.yaml` under
`server-config` and re-applied every five minutes by the
`minio-bucket-policy` CronJob. Today that is only `heal max_sleep`.

**Before adding a subsystem there, confirm every key persists:** set it, then
`mc admin config export <alias>` and check the key appears. `audit_webhook`
fails this test — its `enable` flag is not persisted — and putting it in
`server-config` made the reconciler switch audit on for one server and off for
the other three on every run (found 2026-09-21 with per-server canaries). A
dynamic `mc admin config set` applies to the server that handles it; peers
reload from the store. A value the store does not hold is lost on the peers
immediately and on every server at the next restart.

Audit logging therefore lives in the StatefulSet environment
(`MINIO_AUDIT_WEBHOOK_ENABLE`, `MINIO_AUDIT_WEBHOOK_ENDPOINT`), and changing
it follows §2.

1. Edit `server-config` in Git. One subsystem per line:
   `<subsystem> key=value key=value`.
2. Merge. Nothing restarts.
3. Within five minutes the CronJob applies it. Confirm from its log — it reads
   the value back from the server after setting it:
   ```
   kubectl logs -n veridex-object -l app.kubernetes.io/name=minio-bucket-policy --tail=40
   ```

**Do not** add it as a `MINIO_*` environment variable instead. CI refuses
that (`scripts/verify-minio-topology.py` allows exactly seven `MINIO_*` names: credentials, the KMS key and its auto-encryption switch, metrics auth, and the two audit variables),
and the reason is §2.

**If the CronJob fails with `REFUSING: <subsystem> requires a server
restart`**, the setting is not dynamic. The CronJob will not restart MinIO on
its own, deliberately — `mc admin service restart` bounces every server at
once. Decide whether the setting is worth a brief full outage, then restart
through §2's procedure at a quiet time.

---

## 2. A rollout is stuck: one pod at 0/1

**Exercised twice, 2026-09-21** (Gate 22's KMS key; Gate 13's audit webhook).

**Symptoms.** After a merge that touched the StatefulSet, the highest-ordinal
pod (usually `minio-3`) is `0/1 Running` and stays there. The Application is
`Progressing`. `MinIODrivesOffline` fires and `MinIOPodCountLow` goes pending.
The pod's log repeats:

```
Expected MINIO_* environment name and values across all servers to be same
```

**Cause.** MinIO refuses to join a set whose peers disagree on any `MINIO_*`
environment name or value. A StatefulSet rolling update is ordered — it
updates one pod, then waits for it to be Ready before touching the next —
regardless of `podManagementPolicy`. The updated pod cannot become Ready until
its peers carry the same environment. Nothing proceeds.

**It fails safe.** The other three pods keep serving on write quorum. There is
no data at risk; the update has stalled, not failed.

**Resolution.** Delete every pod that is still on the old revision, at once,
so they all come back on the new one:

```
kubectl delete pod minio-0 minio-1 minio-2 -n veridex-object
```

(Adjust the list to whichever pods are still on the old revision — compare
each pod's `controller-revision-hash` label with the StatefulSet's
`status.updateRevision`.)

This is a brief **full** outage of the set while the pods restart. It is
unavoidable: the consistency requirement is MinIO's, not Kubernetes'.

**Confirm convergence** — all three must hold:

```
kubectl get sts minio -n veridex-object \
  -o jsonpath='{.status.currentRevision} {.status.updateRevision} {.status.readyReplicas}'
# the two revisions equal, readyReplicas 4

kubectl logs <each pod> -n veridex-object --since=3m | grep -c 'incorrect configuration'
# 0 on every pod
```

**Why the StatefulSet was not switched to `OnDelete`:** that would force this
procedure for every change, including routine image bumps. Moving the
tunables out of the environment (§1) makes §2 rare instead.

---

## 3. Rotating the root credentials

**Untested.**

1. Generate new values and write a new `minio-root-credentials.enc.yaml`,
   SOPS-encrypted to both recipients in `.sops.yaml`
   (`docs/security/sops-age.md`).
2. Update `veridex.io/secrets-checksum` on the StatefulSet's pod template. CI
   recomputes it and fails the PR until it matches, so this step cannot be
   forgotten.
3. Merge. The checksum change triggers a rollout, and the rollout **will
   stall** exactly as in §2. That is intended — see below.
4. Resolve with §2.
5. The `minio-bucket-policy` CronJob and anything else holding the old
   credentials picks up the new Secret on its next run, since every Job pod
   reads the Secret fresh.

**Why the checksum exists.** Credentials reach MinIO through `secretKeyRef`,
read once at container start. Without the checksum, rotating the Secret
changes no part of the pod spec: nothing rolls out, nothing looks wrong, and
the four pods keep the old values — until one restarts for an unrelated
reason (a node reboot, an eviction), comes up with the new value, disagrees
with its peers, and cannot rejoin. The checksum converts that silent, delayed
failure into a loud one at rotation time, when someone is watching.

---

## 4. Rotating the KMS key

**Untested, and harder than it looks. Read all of it first.**

With `MINIO_KMS_AUTO_ENCRYPTION=on`, every object written since Gate 22 is
encrypted under `veridex-object-key-1`. **Replacing the key does not
re-encrypt existing objects.** Swap the value in place and every existing
object becomes unreadable.

A real rotation is a migration, not a Secret edit:

1. Stand up the new key alongside the old one, so the server can still
   decrypt old objects.
2. Rewrite every object so it is re-encrypted under the new key.
3. Verify every object reads back under the new key.
4. Only then retire the old key.

MinIO's built-in single-key KMS (`MINIO_KMS_SECRET_KEY`) does not hold two
keys at once, so step 1 needs an external KMS (KES) or a full
copy-out/copy-in. **No procedure for this exists on this platform yet.** If
the key is ever believed compromised, treat it as an incident under
`docs/security/incident-2026-09-21-minio-kms-key.md`'s pattern and plan the
migration deliberately; do not edit the Secret.

---

## 5. A PersistentVolumeClaim was deleted

**Untested.**

**Symptoms.** A MinIO pod is `Pending`; its PVC `data-minio-N` is gone or
newly recreated and `Pending`; PV `minio-drive-N` is `Released`.

**Cause.** The StorageClass and PVs use `reclaimPolicy: Retain` — deliberately,
so releasing a claim never erases a drive. A `Retain` PV whose claim is
deleted moves to `Released` and keeps a stale `spec.claimRef` pointing at the
old claim's UID. It will not bind to a new claim until that reference is
cleared. The data on the node's path is untouched.

**Do not** delete the PV to "fix" it. Argo would recreate it from Git, but
confirm the node path first — the data is the thing being protected.

**Resolution.** This is an emergency mutation under `AGENTS.md` 10.7 to 10.9, performed by the
owner: record the reason, scope and expiry before doing it.

```
kubectl patch pv minio-drive-N --type json \
  -p '[{"op":"remove","path":"/spec/claimRef"}]'
```

The PV returns to `Available`; the StatefulSet's claim binds to it; the pod
schedules onto the PV's node. Git is unchanged — `claimRef` is set by the
binder at runtime and is not part of the declared PV — so there is no drift
to reconcile afterwards.

**Why this is not in Git:** the claim binding is runtime state that Kubernetes
owns. The permanent protections are `Retain` (the data survives) and the PV's
node affinity (it can only ever rebind on the right node).

---

## 6. Audit events have stopped arriving

**Partly exercised 2026-09-21** (the pipeline was verified end to end; an
outage of it was not).

MinIO → `fluent-bit-audit` Service (`monitoring`, port 9880) → Fluent Bit
`http` input → Loki as `{job="minio-audit"}`.

1. Is audit enabled on **every** server? It is configured by environment, so
   check each pod carries `MINIO_AUDIT_WEBHOOK_ENABLE=on`. Then prove
   delivery per server: from each pod, make a request naming a unique bucket
   (`mc ls <alias>/canary-<pod>-<time>` against `127.0.0.1`) and confirm each
   canary appears in Loki. One server delivering does not mean all do — that
   exact partial failure happened on 2026-09-21.
2. Is Fluent Bit up on every node? `kubectl get pods -n monitoring -l
   app.kubernetes.io/name=fluent-bit`.
3. Query Loki: `{job="minio-audit"}`.

While Fluent Bit is unreachable, MinIO holds events in an in-memory queue of
100,000. They are **lost** if MinIO restarts during that outage — there is no
persistent queue, because the only writable path in the pod is an emptyDir.

Signatures are redacted in Loki (`Signature=REDACTED`) by a Lua filter in
Fluent Bit; the access key id is kept. If raw signatures ever appear in
`{job="minio-audit"}`, the filter is not running and the audit trail is again
recording replayable root requests — treat that as a security issue.

---

## 7. Taking a MinIO node out for maintenance

**Built 2026-09-27 (Gate 23). The guard is tested against a simulated cluster
(`tests/test_node_maintenance.py`); a real drain and return has not yet been
run through it.**

Always drain a node with the playbook, never with `kubectl drain` by hand.
Run from `ansible/`, one node at a time:

```
ansible-playbook playbooks/maintain-node.yml -e maintain_node=<node> -e maintain_action=check
ansible-playbook playbooks/maintain-node.yml -e maintain_node=<node> -e maintain_action=drain
# ... maintenance ...
ansible-playbook playbooks/maintain-node.yml -e maintain_node=<node> -e maintain_action=return
```

**Why the PodDisruptionBudget is not enough.** It stops a second drain while
a drive is *offline*. It does not stop one while a returned drive is still
*healing*: the readiness probe is `/minio/health/cluster`, a healing drive
counts toward quorum, so the returned pod is Ready and the budget allows the
next eviction. Objects written while the first node was away would then be
down to their last spare shard.

**What the playbook does on a MinIO domain:**

- `drain` calls `/minio/health/cluster?maintenance=true` for the node's pod.
  MinIO excludes that node's drives and answers 200 only if the rest hold
  write quorum and none is healing, otherwise 412. Anything but 200 stops the
  run before a pod is evicted.
- `return` uncordons, waits for the pod to be Ready, then waits until every
  one of the four pods passes the same check. Each check excludes only its
  own drives, so all four passing means no drive is healing anywhere. Only
  then is the next MinIO node safe to drain. The default wait is one hour.

If `return` times out, the node is back but still healing. Do not drain
another MinIO node; re-run `return` until it passes.

The check and the drain are two steps. If something changes between them,
the budget still holds the offline case.

Run the playbook whole. `--start-at-task` or `--step` can skip the input
check and the MinIO check that the drain depends on.
