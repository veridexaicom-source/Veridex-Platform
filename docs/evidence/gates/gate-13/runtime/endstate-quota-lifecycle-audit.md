gate: 13
check: G13-ENDSTATE (quotas, lifecycle, audit logging -- End state items the Tier 2 review found absent)
captured_utc: 2026-09-21T13:17:00Z
repo_commit: 3f7cb30
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: see each section
exit_status: 0
proof_class: live
result: PASS
limitations: Quota and lifecycle are applied to the only bucket that exists (gate13-acceptance); Gate 18 owns the real bucket set. The quota's refusal behaviour at 5 GiB was not exercised -- the check is that the server holds the setting, not that it rejected a write over it. Audit events are held in MinIO's in-memory queue while Fluent Bit is unreachable and are lost if MinIO restarts during that outage (no queue_dir: the only writable path is an emptyDir).

# Gate 13 End state — quotas, lifecycle, audit logging

The Tier 2 review (`tier2-review.md`, finding 1) found three of Gate 13's six
End state items absent. All three are now built (PRs #137, #138) and observed
live. TLS, erasure coding and healing were already proven by G13-C1..C6.

| End state item | Status | Evidence below |
|---|---|---|
| TLS | PASS | G13-C2/C3 verified against the CA, `insecure_skip_verify` never set |
| Erasure coding | PASS | `erasure-distribution.md` — ~25M per drive for one 48 MiB object |
| Healing | PASS | G13-C5 |
| **Quotas** | **PASS** | §1 |
| **Lifecycle** | **PASS** | §1 |
| **Audit logging** | **PASS** | §2, §3 |

## 1. Quotas and lifecycle — the server's own read-back

The `minio-bucket-policy` CronJob re-applies bucket state every five minutes
and reads it back from the server in the same run, so its log is evidence of
applied state rather than of intent. First run, unedited:

```
== gate13-acceptance
Bucket created successfully `veridex/gate13-acceptance`.
Successfully set bucket quota of 5.0 GiB on `gate13-acceptance`
Lifecycle configuration imported successfully to `veridex/gate13-acceptance`.
Bucket `gate13-acceptance` has hard quota of 5.0 GiB
│ ID                           │ STATUS  │ PREFIX │ TAGS │ DAYS TO EXPIRE │ EXPIRE DELETEMARKER │
│ expire-acceptance-objects-7d │ Enabled │ -      │ -    │              7 │ false               │
```

Uses `mc ilm rule import`, which replaces the lifecycle configuration, not
`mc ilm rule add`, which appends a rule on every run and would have piled up
duplicates in a five-minute loop. Caught before shipping.

These values also close **Tier 2 finding 6**: the acceptance harness never
deletes what it writes, on filesystems two of which hold etcd. Objects now
expire after 7 days and the bucket cannot exceed 5 GiB.

## 2. Audit logging — events reach Loki

MinIO's S3-request audit log never reaches stdout; it goes only to a
configured target. MinIO posts to a Fluent Bit `http` input behind the
`fluent-bit-audit` Service, which routes to Loki as `{job="minio-audit"}`.

MinIO accepted the configuration — `mc admin config get … audit_webhook`:

```
# MINIO_AUDIT_WEBHOOK_ENABLE=on
# MINIO_AUDIT_WEBHOOK_ENDPOINT=http://fluent-bit-audit.monitoring.svc.cluster.local:9880
```

First query of Loki, 15-minute window: **12 audit events**, by API:

```
GetBucketLocation 3, PutBucket 1, PutBucketQuotaConfig 1,
PutBucketLifecycle 1, GetBucketQuotaConfig 1, GetBucketLifecycle 1,
GetConfigKV 1, (internal) 1
```

These are the CronJob's writes and the `mc admin` read made to check the
config — i.e. the audit trail recorded the very actions that configured it.

## 3. The audit trail was leaking replayable signatures — fixed

Checking the events rather than assuming them safe:

| | First 12 events |
|---|---|
| Root password present | **0** — SigV4 never transmits the secret |
| `Authorization` header recorded | **11** |
| …containing the root access key id | yes |
| …containing the request signature | **yes** |

MinIO accepts a signed request for roughly 15 minutes. Loki is ClusterIP with
no authentication and there is no NetworkPolicy in front of it, so anything in
the cluster able to query Loki could have replayed a **root** request inside
that window. Introduced by PR #137; fixed in PR #138 by a Lua filter on the
`minio.audit` stream only, which rewrites `Signature=<hex>` and
`X-Amz-Signature=<hex>` to `REDACTED` before the event leaves the node.

Verified after the fix, events generated after 13:15:46Z:

```
events after the fix:            5
events with Authorization:       5
  raw hex signature present:     0
  Signature=REDACTED present:    5
  access key id still recorded:  5
```

The access key id is kept deliberately — it is the "who" an audit trail
exists to record. Fluent Bit rolled across all five nodes with zero restarts,
so the filter loaded cleanly; a Lua error would have crash-looped the whole
log pipeline, which `maxUnavailable: 1` would have contained to one node.

## 4. Tier 2 finding 7 resolved

`MINIO_HEAL_MAX_SLEEP` is recognized, not legacy: `mc admin config get … heal`
lists `# MINIO_HEAL_MAX_SLEEP=1s` as an active env override.

A first attempt to answer this by grepping the pinned binary for the literal
name returned 0 for every variable — **including `MINIO_KMS_AUTO_ENCRYPTION`,
which is known to work** because it made G22-C7 pass. That known-good control
is what showed the method was invalid: MinIO builds env names from its config
tables at runtime rather than storing them as literals.

## 5. Deployment cost

The audit env is a `MINIO_*` change, and a StatefulSet rolling update
deadlocks on those (MinIO refuses a set whose peers disagree on `MINIO_*`
env; updates are ordered regardless of `podManagementPolicy`). `minio-3`
stalled at 0/1 exactly as predicted, the other three kept serving on write
quorum, and the operator deleted `minio-0/1/2` to converge. All four returned
Ready and the Application Synced/Healthy.
