# Security incident — disclosed MINIO_KMS_SECRET_KEY

**Status:** **CLOSED** for Veridex-Platform. **Open for the k3s-ha reference <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
cluster**, which this repository cannot change.

| | |
|---|---|
| Recorded | 2026-09-21 |
| Gate | 22 (KMS key incident and rotation) |
| Class | Plaintext cryptographic key committed to a Git repository |
| Affected platform | `caribrefresh-source/k3s-ha` (Hetzner reference cluster) | <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
| This platform | `caribrefresh-source/Veridex-Platform` (netcup) — **never affected** |
| Severity here | None — the key was never used by this platform |
| Severity there | **High** — it is the live encryption key, confirmed below |

## 1. What was disclosed

A MinIO server-side encryption key, committed as a literal in an Argo CD
Application manifest:

```
gitops/apps/data-plane/02-minio.yaml
  environment:
    MINIO_KMS_SECRET_KEY: "minio-default-key:<32 bytes, base64>"
```

The value is not reproduced in this document. It is recoverable from the
k3s-ha repository by anyone with read access, which is the incident. <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->

**Three files in k3s-ha carry the value**, not one — a purge that fixed only <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
the manifest would leave two copies behind:

| File | Why it has the key |
|---|---|
| `gitops/apps/data-plane/02-minio.yaml` | the source manifest |
| `docs/build/phases/evidence/phase-2.1B/iteration1-raw-kustomize-dataplane.yaml` | rendered-output evidence |
| `docs/build/phases/evidence/phase-2.1B/iteration7-impl-kustomize.txt` | rendered-output evidence |

The two evidence files are the more easily missed: rendered manifests captured
as build evidence inherit every literal the source contained.

## 2. It is the live key, not a placeholder

This was checked rather than assumed. The name `minio-default-key` reads like
a placeholder, and `02-minio.yaml` once carried a patch intended to override
it from a `dip-minio-kms` Secret. That repository's own comment records what
actually happened:

> a top-level `spec.patches` block was here, intended to override
> `MINIO_KMS_SECRET_KEY` with the real value from the `dip-minio-kms` Secret
> instead of the hardcoded literal in this file's
> `environment.MINIO_KMS_SECRET_KEY` value above. It was placed at the wrong
> nesting level for the ArgoCD Application CRD … and so had been silently
> invalid and never applied since it was written. … **MinIO currently runs
> with the hardcoded literal key** (unchanged by this removal either way).

So the intended control never engaged. Every object that cluster encrypted
server-side is encrypted under a key that is readable in Git.

The same comment notes the invalid block was *also* silently blocking every
other change to that Application from reaching the cluster — a second failure
the first one hid.

## 3. Impact on Veridex-Platform: none

`VERIFIED` 2026-09-21, four independent checks:

| Check | Result |
|---|---|
| `git grep` for the key value in the working tree | no match |
| `git log --all -S` for the value across all history | no match — never committed |
| `MINIO_KMS_*` env on the live StatefulSet | absent |
| MinIO KMS metrics in VictoriaMetrics | none exist |

MinIO's KMS was never configured on this platform, so **no object here has
ever been encrypted under any key, compromised or otherwise.** There is no
dependent data, nothing to recover, and nothing to purge from this repository's
history.

## 4. The eleven steps

| # | Step | Status here |
|---|---|---|
| 1 | Treat the disclosed key as compromised | **Done.** Treated as public. Never copied into this platform; the manifests and the Secret carrying its replacement both say so explicitly. |
| 2 | Identify encrypted data dependent on it | **Done — none here.** No KMS ever configured (§3). Unknown for k3s-ha; that cluster's operator must enumerate its SSE objects. | <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
| 3 | Protect the old key for read recovery | **N/A here** — no data depends on it. For k3s-ha it must be retained until its objects are re-encrypted, since destroying it there destroys the data. | <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
| 4 | Introduce the approved encrypted-secret mechanism | **Done, before this gate.** SOPS + age (ledger decision O5), proven end to end at unit 15 and carrying `minio-root-credentials.enc.yaml` since Gate 13. |
| 5 | Generate and activate a replacement key | **Done.** `minio-kms-key.enc.yaml`, 32 bytes from `os.urandom`, named `veridex-object-key-1`, SOPS-encrypted to both recipients, activated via `MINIO_KMS_SECRET_KEY` + `MINIO_KMS_AUTO_ENCRYPTION=on`. Plaintext never existed inside the repository. |
| 6 | Verify old objects remain readable | **N/A here** — there are no objects encrypted under the old key on this platform. |
| 7 | Verify new objects use the replacement key | **Done, verified live 2026-09-21.** An object written with no client-side encryption request came back `x-amz-server-side-encryption: aws:kms`, key id `arn:aws:kms:veridex-object-key-1`, and read back byte-identical. Evidence: `docs/evidence/gates/gate-22/g22-c7.txt`. |
| 8 | Remove plaintext from the current tree | **Done — nothing to remove.** §3 confirms the value has never been in this tree. |
| 9 | Decide whether and how to purge Git history | **Decided: no purge here, none required.** §3 confirms it was never committed. For k3s-ha see §5. | <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
| 10 | Rotate adjacent credentials | **Done.** The MinIO root credentials were generated fresh at Gate 13 and have never been disclosed; they are not a rotation of a compromised value but were never compromised. No other credential on this platform shares a blast radius with the disclosed key. |
| 11 | Record a security incident | **This document.** |

## 5. What this repository cannot fix

The disclosure lives in **k3s-ha**, which is a read-only reference for this <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
platform. Nothing here can rotate that cluster's key or rewrite that
repository's history. Handed to that repository's owner as a recommendation,
in dependency order:

1. **Treat the key as public.** It is readable by anyone with repository
   access and has been for months.
2. **Do not delete the old key before re-encrypting.** Objects encrypted under
   it become unrecoverable the moment it is gone. Stand up a replacement
   alongside it, rewrite the objects, then retire the old one.
3. **Purge all three files**, not just the manifest — the two rendered-evidence
   files carry the same value.
4. **A history purge invalidates every commit SHA** in that repository, breaks
   every fork and clone, and does not retract copies already taken. Rotation
   is the control that actually helps; purging only reduces future exposure.
5. **Re-check the override.** The mechanism that was supposed to prevent this
   was silently invalid for months, and it also blocked unrelated changes from
   reaching the cluster. Whatever replaces it should fail loudly.

## 6. What this gate does not prove

- Step 7 was verified live on 2026-09-21 (§4). This bullet said "not yet
  verified" until 2026-09-27; it predated the deployment.
- The claim "no object on this platform was ever encrypted under the old key"
  first rested on the KMS never having been configured (§3), an absence. On
  2026-09-27 it was checked positively: G22-C2 read the encryption headers of
  every object version on the server (183; 0 under any key but the
  replacement), and G22-C6 read back all 181 that predate the key change.
  Evidence: `docs/evidence/gates/gate-22/runtime/`.
- Nothing here establishes the state of the k3s-ha cluster. Its exposure is <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
  recorded, not remediated.
- `MINIO_KMS_AUTO_ENCRYPTION=on` is a real behaviour change: every new object
  becomes dependent on a single key whose loss is total data loss. The
  mitigation is the offline recovery recipient in `.sops.yaml`, which has
  never been exercised in a restore on this platform.
