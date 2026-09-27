# Gate 22 — KMS key incident and rotation — build status

**Build record, not a closure record.** No ledger row is written by a build.

| | |
|---|---|
| Mode | `build` |
| Branch | `feat/gate-22-kms-incident` |
| Plan | `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c6`, sha256 `570f85ca…4d10f` (committed, clean) |
| Target identity | repository `github.com/caribrefresh-source/Veridex-Platform`; kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` |
| High-risk | **yes** — auth/secrets, and MinIO persistence (CLAUDE.md §12) |
| Deployed | **yes** — merged, reconciled, and verified live |
| Incident record | `docs/security/incident-2026-09-21-minio-kms-key.md` |

## 1. Dependency check

Gate 22's text makes it a precondition for Gates 13 and 24, not a dependent of
them. Per **O1** its dependencies are Gates 0–12 closed plus Gate 13 deployed.
`VERIFIED` against the ledger: Gates 0–12 all hold current rows, reopen log
empty; Gate 13 is deployed with six of six acceptance checks PASS.

## 2. Gate text

Part C gate, but unlike 23 and 24 it **does** state a stop condition.

**Objective** — *Plan states no End state; objective quoted from gate
introduction:*

> The earlier discovery of a plaintext MINIO_KMS_SECRET_KEY is carried forward
> as an open incident, not a closed one. This gate must complete before MinIO
> is approved for production, and before Gate 13 or Gate 24 can pass.

**Stop condition**, verbatim:

> MinIO approved for production, or Gate 13/24 marked PASS, while any step
> above is incomplete.

**Not triggered.** Gate 13 and Gate 24 are both built-not-closed and neither
is marked PASS; MinIO is not approved for production.

## 3. Checks — the eleven steps

| Check | Step | Status |
|---|---|---|
| G22-C1 | Treat the disclosed key as compromised | **Done** — treated as public; never copied here |
| G22-C2 | Identify encrypted data dependent on it | **Done — none here** (four checks, §4); **PASS, live** 2026-09-27: all 183 object versions inventoried, 0 under another key (closure.md EG132) |
| G22-C3 | Protect the old key for read recovery | **N/A here** — no dependent data |
| G22-C4 | Introduce the approved encrypted-secret mechanism | **Done before this gate** — SOPS + age (O5) |
| G22-C5 | Generate and activate a replacement key | **Done** — deployed; live on all four pods |
| G22-C6 | Verify old objects remain readable | **N/A here** — no objects under the old key; **PASS, live** 2026-09-27: all 181 pre-activation versions read back (closure.md EG136) |
| G22-C7 | Verify new objects use the replacement key | **PASS, live** — key id `arn:aws:kms:veridex-object-key-1` |
| G22-C8 | Remove plaintext from the current tree | **Done — nothing to remove** |
| G22-C9 | Decide whether and how to purge Git history | **Decided: no purge, none required here** |
| G22-C10 | Rotate adjacent credentials | **Done** — root credentials generated fresh at Gate 13, never disclosed |
| G22-C11 | Record a security incident | **Done** |

C7 was the only behavioural check and it now **passes live**. All eleven steps are complete, so Gate 22 no longer blocks Gates 23, 24 and 13.

## 4. Why this platform is unaffected — four independent checks

`VERIFIED` 2026-09-21:

| Check | Result |
|---|---|
| `git grep` for the key value, working tree | no match |
| `git log --all -S` for the value, all history | no match — never committed |
| `MINIO_KMS_*` env on the live StatefulSet | absent |
| MinIO KMS metrics in VictoriaMetrics | none exist |

MinIO's KMS was never configured here, so no object on this platform has ever
been encrypted under any key. That is an **absence**, not a positive
enumeration of every object's encryption status — recorded as a limitation.

## 5. Two findings from investigating rather than assuming

**It is the live key there, not a placeholder.** `minio-default-key` reads
like a default, and k3s-ha once carried a patch meant to override it from a <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
Secret. That repository's own comment records the patch sat at the wrong
nesting level for the Application CRD, was **silently invalid from the day it
was written**, and that "MinIO currently runs with the hardcoded literal key."
The same invalid block was also blocking every other change to that
Application from reaching the cluster — a second failure the first one hid.

**The value is in three files there, not one.** The source manifest plus two
rendered-output evidence files under `docs/build/phases/`. A purge that fixed
only the manifest would leave two copies behind; rendered evidence inherits
every literal its source contained.

## 6. What was built

| Artifact | Purpose |
|---|---|
| `kubernetes/platform/object-storage/minio-kms-key.enc.yaml` | The replacement key — 32 bytes from `os.urandom`, named `veridex-object-key-1`, SOPS-encrypted to both recipients |
| `kubernetes/platform/object-storage/ksops-generator.yaml` | Decrypts it at manifest generation |
| `kubernetes/platform/object-storage/04-statefulset.yaml` | `MINIO_KMS_SECRET_KEY` from the Secret, plus `MINIO_KMS_AUTO_ENCRYPTION=on` |
| `docs/security/incident-2026-09-21-minio-kms-key.md` | The incident record (C11) |
| `docs/security/secret-register.yml` | Registers the key and its loss consequence |

Plaintext never existed inside the repository: generated in the session
scratchpad, encrypted in place, verified as ciphertext, moved, staging copy
removed.

## 7. The decision worth challenging: auto-encryption

`MINIO_KMS_AUTO_ENCRYPTION=on` encrypts **every** new object, not only those
whose client requests it.

**For:** without it the key sits unused and C7 ("verify new objects use the
replacement key") cannot be demonstrated at all. It is also the stronger
posture — object data sits on root filesystems on four nodes, two of which are
control-plane.

**Against:** it makes every object depend on a single key. **Losing the key
loses the data**, not merely access. The mitigation is the offline recovery
recipient in `.sops.yaml`, and that recovery path has **never been exercised
in a restore on this platform**.

It also changes what Gate 25's B2 mirror will hold: replicated objects are
decrypted on read and stored under B2's own encryption, not under this key.
That needs verifying at Gate 25 rather than assumed here.

## 8. Known limitations

- **The rollout deadlocked before it completed.** A rolling update cannot
  change a `MINIO_*` value: MinIO refuses to join a set whose peers have
  different env, and StatefulSet updates are ordered regardless of
  `podManagementPolicy`, so the first updated pod could never become Ready.
  It fails safe — the other three kept serving on write quorum — but it took
  an operator deleting the three stale pods to clear. Documented in the
  StatefulSet; the alerts from Gates 23 and 24 detected it unprompted.
- **C7 proves the key NAME, not the key material.** MinIO reports
  `arn:aws:kms:veridex-object-key-1`; it does not fingerprint the secret, so
  the check cannot confirm the bytes match `minio-kms-key.enc.yaml`.
- **Objects written before activation are not encrypted.** The ~90 acceptance
  objects from Gate 13 predate the key and remain plaintext at rest. They are
  throwaway test data; no re-encryption was performed.
- Rotation of this key is materially harder than rotating a credential:
  changing the value does not re-encrypt existing objects. A real rotation
  means running the new key alongside the old, rewriting every object, then
  retiring the old one. Nothing here automates that.
- The offline recovery path for this key is untested.
- **k3s-ha remains exposed.** Its key is live, in three files, and this <!-- provider-drift-ok: names the read-only reference repository where this disclosure lives -->
  repository cannot change it. Recorded and handed to its owner; not
  remediated.
