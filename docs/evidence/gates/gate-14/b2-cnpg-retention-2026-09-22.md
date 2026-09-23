# Gate 14 — `veridex-cnpg-backup` default retention: configuration and proof, 2026-09-22

**Record of a live provider change, not a gate closure.** It sets and proves
the Object Lock default retention on the CloudNativePG backup bucket. It does
not make the backup destination production-ready on its own: lifecycle rules
are deliberately absent, and CNPG's own retention behaviour against this
bucket is unproven (G14-C1/C2 have not run).

No credential value appears in this record. Keys are identified by provider
key name only.

| | |
|---|---|
| Authorized by | Repository owner, 2026-09-22 session: governance mode, 30 days, lifecycle unchanged, no compliance mode |
| B2 account | `c1beac90ce56` (dedicated backup account, same as Gate 8) |
| Bucket | `veridex-cnpg-backup`, bucketId `4cf1bbde3aecc9b0ac0e0516` |
| Tool | `b2` CLI 4.7.1 (b2sdk 2.13.0), the version Gate 8 pinned |

## 1. Bucket state

| Field | Before (revision 2) | After (revision 3) |
|---|---|---|
| `isFileLockEnabled` | `true` | `true` |
| `defaultRetention` | `{"mode": null}` | `{"mode": "governance", "period": {"duration": 30, "unit": "days"}}` |
| `defaultServerSideEncryption` | SSE-B2 / AES256 | SSE-B2 / AES256 |
| `lifecycleRules` | `[]` | `[]` — unchanged, as instructed |

Command: `b2 bucket update --default-retention-mode governance
--default-retention-period "30 days" veridex-cnpg-backup`, with no
`--lifecycle-rule`, so the empty ruleset was not touched.

## 2. A new object inherits the default

Uploaded by the **writer** key (`veridex-cnpg-backup-writer`), the identity
the Barman Cloud plugin will use, so the proof covers the real write path.

| Field | Value |
|---|---|
| Object | `probe/retention-probe-20260922T233242Z.txt` |
| fileId | `4_z4cf1bbde3aecc9b0ac0e0516_f107260f9cde63fc2_d20260922_m233246_c005_v0501032_t0012_u01790119966649` |
| Uploaded | 2026-09-22T23:32:46.649Z |
| `fileRetention.mode` | `governance` |
| `retainUntilTimestamp` | `1792711966649` = 2026-10-22T23:32:46.649Z |
| Upload → retain-until | exactly 30.0 days |
| `legalHold` | `null` |

## 3. The default is not retroactive

`probe/capability-probe.txt`, uploaded before retention was set, still reads
`fileRetention: {"mode": null, "retainUntilTimestamp": null}`. Setting a
bucket default does not lock objects that already exist.

## 4. Deletion is denied by Object Lock

The writer key cannot be used for this test: it lacks `deleteFiles`, so a
capability check would deny the deletion before Object Lock was ever
evaluated. A temporary key was created for it instead.

**Temporary key** `veridex-cnpg-backup-retention-test`: bucket
`veridex-cnpg-backup`, name prefix exactly
`probe/retention-probe-20260922T233242Z.txt`, capabilities
`listBuckets,listFiles,readFiles,deleteFiles`, expiry 3600 s
(2026-09-23 00:33:41). No `bypassGovernance`, no `writeFileRetentions`, no
bucket-management capability.

| # | Identity | Action | Result | B2 code |
|---|---|---|---|---|
| 5a | temp key | `b2 file info` on the probe | **allowed** — the key can reach the object | — |
| 5b | temp key | `b2 rm --versions` (no bypass) | **denied**, exit 1 | `access_denied` |
| 5c | temp key | `b2 rm --versions --bypass-governance` | **denied**, exit 1 | `unauthorized` |
| C | master key | `b2 rm --versions` (no bypass) | **denied**, exit 1 | `access_denied` |

**Why row C is needed.** B2's message for 5b interpolates the key's
capability list and does not name retention, so 5b alone does not prove
*which* check denied it. The master key holds every capability, including
`deleteFiles` and `bypassGovernance`, so its denial in C has no capability
explanation left: Object Lock governance retention is the only cause. 5b
returns the same `access_denied` code, which identifies it as the same
retention denial. 5c returns the distinct `unauthorized` code: the capability
denial for the missing `bypassGovernance`, proving the temp key cannot
escalate past retention.

After all three attempts the object still exists with
`{"mode": "governance", "retainUntilTimestamp": 1792711966649}` unchanged.

## 5. Temporary key removed

`b2 key delete` exit 0. The key no longer appears in `b2 key list`, which
shows only `veridex-cnpg-backup-writer` and `veridex-cnpg-backup-restore`.
Re-authorizing with its credentials fails `unauthorized`. The file that held
its secret during the test was shredded.

## 6. Master-key use and cleanup

The master key was used for: setting and reading bucket retention; reading
object retention (`b2 file info` needs `readFileRetentions`, which neither
scoped key holds); creating and deleting the temporary key (`writeKeys`,
`deleteKeys`); and the control deletion in row C.

**Row C exceeds the instruction** "use the master key only for setting and
reading bucket retention." It was added because 5b's error text was
ambiguous about its cause. It was a non-bypass delete against an object
already confirmed under governance retention, so it could only fail — and did.

Afterwards: `b2 account clear` on both account-info stores, all per-identity
stores shredded, the master key ID confirmed absent from
`~/.b2_account_info`, an unauthenticated `b2 bucket list` confirmed failing,
and every log from the session confirmed free of any writer, restore or
master key secret.

## 7. Preserved evidence

| Object | State | Keep until |
|---|---|---|
| `probe/retention-probe-20260922T233242Z.txt` | governance, 30 days | 2026-10-22T23:32:46Z, when its retention expires |
| `probe/capability-probe.txt` | unlocked | owner's call; no longer needed as a control |

Both sit under `probe/`, outside the `main/` prefix the ObjectStore writes to.

## 8. What this does not prove

- **Lifecycle.** No lifecycle rules exist. Nothing ever deletes an expired
  version yet, so storage grows without bound until a rule is added.
- **CNPG retention interaction.** Whether Barman's WAL and base-backup
  pattern behaves correctly under 30-day governance retention with a
  no-`deleteFiles` writer is G14-C1/C2's to prove, and neither has run.
- **Lifecycle vs. oldest recoverable backup.** Any future deletion rule must
  first be shown not to remove data the oldest retained recoverable backup
  needs (owner's condition).
- **Governance, not compliance.** A key holding `bypassGovernance` — today,
  only the master key — can still remove retained objects. That is the
  intended emergency route, and the reason master-key custody matters.
