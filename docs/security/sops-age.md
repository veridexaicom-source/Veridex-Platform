# SOPS + age: build specification

**Status (2026-10-08):** Specified, Coded and Declared for the decrypt mechanism (`VERIFIED` statically, `docs/evidence/unit-15/static-reverification-2026-10-08.md`); the `ksops` allowlist enforcement is not Coded to a passing state because of one open static defect: `scripts/verify-sops-age.py` passes 11 of 12 because two `ksops` Applications (`temporal-workers`, `temporal-nats-workers`) are not on its allowlist (completion document deliverable D8). Reconciled (`DOCUMENTED`: `sops-age-validation` Synced/Healthy at `f17bd1f`, baseline capture of 2026-10-06). Running and the functional path were proved live at `f6e3f7be8775afd1240e7d116272c8b092e02aa1` on 2026-09-21; the revision has changed, so Running is revalidated by deliverable D3 of the completion document. Not Verified: the recovery key has never independently decrypted a committed file; the owner states it is held in Bitwarden (`DOCUMENTED`, unverified), and whether it works is `UNKNOWN`. Maturity is per capability: the validation Application and canary decrypt are Reconciled; the `ksops` allowlist enforcement and the recovery key are Specified. The unit-level effective maturity is the lowest, Specified. The work still owed is tracked in `docs/Engineering Documents/unit-15-sops-age-plan.md`; this file stays the design record.
**Unit / gate:** sequential-plan unit 15; Gate 22 step 4 ("introduce the approved encrypted-secret mechanism"). This document does not close Gate 22 or write a ledger row.
**Decision of record:** gate ledger O5 (2026-09-17): SOPS + age is the single secret mechanism; Sealed Secrets is not adopted. `.claude/CLAUDE.md` §6.
**Owning layers (§5):** Ansible owns the Argo CD install and its bootstrap secrets (`ansible/roles/argocd-bootstrap`); Argo CD cannot manage its own repo-server. Git owns encrypted manifests, including the root-reachable `sops-age-validation` child Application that proves decryption after the Ansible bootstrap is enabled.

## 1. Truth-model status

Source: `docs/Engineering Documents/archive/sequential-service-build-plan.md` §1.

**Historical snapshot, 2026-09-20.** The table below is kept as written and is superseded by the status line at the top of this file and by section 7 of `docs/Engineering Documents/unit-15-sops-age-plan.md`. Where they differ (for example Reconciled, Running and key custody), the status line and the plan control.

| Component | Specified | Coded | Declared | Reconciled | Running | Verified |
| --- | --- | --- | --- | --- | --- | --- |
| age key pairs (cluster key, recovery key) | this doc | n/a | n/a | n/a | custody complete | recovery test pending |
| `.sops.yaml` creation rules | this doc | yes | current worktree | n/a | n/a | static and isolated tests pass |
| Operator tooling (`sops`, `age`) | this doc | n/a | n/a | n/a | no | no |
| Argo CD decryption path: repo-server overlay (shape B) | this doc | yes | Ansible-owned; feature off by default | no | no | isolated Argo CD only, section 11 |
| SOPS validation Application and canary | this doc | yes | root-reachable in current worktree | no | no | static and isolated tests only |
| Cluster key delivery (Ansible bootstrap tasks) | this doc | yes | no (feature off by default) | no | no | no |
| Escrow of the recovery key | this doc | n/a | n/a | n/a | intended USB unreadable; replacement deferred | not verified |
| Migration of `manual_only` secrets | out of scope (section 8) | no | no | no | no | no |

The repo-server overlay is intentionally Ansible-owned bootstrap state. "Declared" for the functional path means the encrypted canary and its opt-in child Application are reachable from the root Application; it does not falsely assign Argo CD ownership of its own repo-server.

## 2. Current state

`VERIFIED` 2026-09-20 unless stated:

- `.sops.yaml` exists at the repository root and contains the two public recipients generated on 2026-09-20. The earlier recipient pair was superseded before it protected any encrypted repository file.
- Argo CD is `quay.io/argoproj/argocd:v3.5.3`, installed by `ansible/roles/argocd-bootstrap` from a checksum-pinned `install.yaml` applied server-side with `--force-conflicts`. Live: `argocd-repo-server` runs one container, one replica, `RollingUpdate`, no PodDisruptionBudget in `argocd`.
- The repo-server pod already has `var-files` and `plugins` volumes (the volumes a config-management-plugin sidecar uses).
- The Argo CD install is not an Argo CD Application. Argo CD cannot repair its own repo-server through GitOps.
- `docs/security/secret-register.yml` still records `grafana-admin-credentials` and `route53-credentials` as `manual_only`; migration follows the live canary and is a separate change.
- No `sops`, `age` or `age-keygen` binary on the operator workstation (`route53-dns01.md`, 2026-09-18; not re-checked).

## 3. Pinned versions

`VERIFIED` 2026-09-20 from the GitHub releases API (`gh api repos/<repo>/releases/latest`), none a pre-release:

| Tool | Version | Published |
| --- | --- | --- |
| sops (getsops/sops) | v3.13.3 | 2026-07-23 |
| age (FiloSottile/age) | v1.3.2 | 2026-08-29 |
| KSOPS (viaduct-ai/kustomize-sops), image `viaductoss/ksops` | v4.5.1 | 2026-04-13 |

Digests, `VERIFIED` 2026-09-20: Argo CD `quay.io/argoproj/argocd@sha256:dd3f47d5a5e4da563a7a398506e892481b358a7cec50abdf320c71aa55904bfa` (read from the live repo-server pod's `imageID`); KSOPS `viaductoss/ksops@sha256:4def9fdd4e2f850265740ebe9592c5455d19b76891e88e602df8b52d74b95334` (from `docker image inspect` after pull). sops linux-amd64 SHA-256 `e5bec334...` matches the release's own `checksums.txt`. age publishes no checksum file, so its digest is trust on first use. Promoted manifests pin digests, not tags (sequential plan §2).

## 4. Design

### 4.1 Two recipients on every encrypted file

Every SOPS file is encrypted to two age recipients:

- **`cluster`**: its private key lives in the cluster, mounted only where decryption happens (§4.3).
- **`recovery`**: its private key is never in the cluster. It is escrowed offline under dual control, so Git can be decrypted on a rebuilt cluster with no dependency on the lost cluster's key (O5 reason 2; Initial Stages Plan recovery row for "SOPS age keys").

Losing the cluster key alone is then recoverable. Losing both is not: every encrypted secret is unreadable and must be reissued at its source.

### 4.2 `.sops.yaml`

One file at the repository root. Rules scope encryption by path, and `encrypted_regex` limits encryption to `data` and `stringData` so metadata stays readable and diffs stay reviewable. The two recipient public keys (`age1...`) are committed; private keys never are. The encrypted canary records both recipients in its SOPS metadata.

### 4.3 Decryption in Argo CD

Two shapes exist. They differ in where the private key is exposed.

| | A. Upstream KSOPS patch | B. CMP sidecar (what O5 planned) |
| --- | --- | --- |
| Source | KSOPS README, "KSOPS Repo Server Patch" (`DOCUMENTED`) | Argo CD CMP docs plus KSOPS as the generator; not documented upstream as a combination (`ASSUMED`) |
| Mechanism | init container copies `ksops` and `kustomize` into `argocd-repo-server`; `kustomize.buildOptions: --enable-alpha-plugins --enable-exec` in `argocd-cm` | separate sidecar container running `argocd-cmp-server`; `plugin.yaml` runs `kustomize build`; Applications opt in with `spec.source.plugin.name` |
| Age private key exposed to | the main repo-server container, which also renders every Helm and Kustomize source | the sidecar only |
| Kustomize exec plugins enabled | globally, for every Application | only inside the sidecar |
| Argo CD config touched | `argocd-cm`, repo-server Deployment | repo-server Deployment, a plugin ConfigMap, opt-in per Application |
| Proof burden | low: it is the documented path | high: must be proven in an isolated Argo CD before touching the live one |

**Decided: B**, by the repository owner on 2026-09-20 (D1, section 9). B matches O5's stated plan and CLAUDE.md §8 (least privilege). It confines the key and the exec-plugin capability to one container. Its cost is that no upstream document shows the combination, so B must pass the isolated test in §7 first. If it cannot, falling back to A is a deviation from O5 and needs a recorded decision.

The change is delivered by Ansible, as an overlay applied after the pinned `install.yaml`, like the existing RBAC overlay. Re-applying `install.yaml` with `--force-conflicts` keeps the sidecar: `VERIFIED` in the isolated Argo CD (section 11).

### 4.4 Cluster key delivery

The `cluster` private key reaches the cluster as a Kubernetes Secret created by the Ansible bootstrap, read from the control node's environment or a root-only file and never passed as an argument. It follows `repo-credential.yaml.j2`: server-side apply, `no_log`, rendered to a `0600` file removed in an `always` block. It is a bootstrap secret because Argo CD cannot decrypt it out of the repository it is meant to decrypt (the same argument as the repository credential in `tasks/main.yml`).

### 4.5 Key generation and custody

`age-keygen` runs on a trusted operator workstation, never on a cluster node and never in an agent session. The private keys must never appear in a chat transcript, a log, an evidence file, or Git. The cluster key is held in the operator-only workstation path. On 2026-10-08 the owner stated that the recovery key is held in Bitwarden and that the entry holds both keys (`DOCUMENTED`, unverified; see `docs/Engineering Documents/unit-15-sops-age-plan.md` section 6.1). The recovery key was written to a USB intended for the office vault under dual control by Gessl Daniel and Natasha Daniel, but a subsequent read attempt found the medium inaccessible; recovery custody is therefore `UNKNOWN`, not complete. Replacement was explicitly deferred by the repository owner on 2026-09-20. Dropbox was closed during generation, and the superseded OneDrive key was removed locally and from OneDrive cloud/recycle-bin history. Evidence records paths and custody only, never private-key contents.

**Procedure.** `scripts/New-SopsAgeKeys.ps1`, run by the operator (D2 recommendation adopted 2026-09-20: both keys generated on the operator's workstation):

- It downloads age v1.3.2 to a temp folder, checks a pinned SHA-256, runs it from there and deletes it. Nothing is installed.
- It writes both private keys, readable and deletable only by the running user, and prints only the two public keys. The `recovery` path is mandatory with no default. Both paths are refused if inside this repository, in a cloud-synced folder, already existing, or identical. Both on one drive prompts for confirmation.
- Tested 2026-09-20 with throwaway keys: each refusal fires, no private key text reaches the output, and a key file can be deleted normally afterwards. The throwaway keys were deleted and were never used.
- After it runs: move the `recovery` key offline and delete the local copy, back up the `cluster` key file, and hand the two `age1...` public keys to whoever writes `.sops.yaml`.

## 5. Blast radius

- **Argo CD repo-server restart.** One replica. A restart pauses manifest generation for every Application until the new pod is ready. Running workloads are unaffected; syncs and refreshes queue.
- **Wrong decryption behaviour.** An Application that opts into the plugin and fails to render goes `Unknown` or `Degraded`. Applications that do not opt in are unaffected.
- **Key loss** (§4.1): total loss of both keys makes every SOPS file permanently unreadable.
- **Key exposure.** Anyone with the `cluster` private key can decrypt every file in Git history encrypted to it. Rotation re-encrypts current files but cannot un-expose history.
- **KSOPS opt-in is a decryption authority, not a sandbox boundary.** The plugin runs Kustomize exec functions inside the key-bearing sidecar. A reviewed path allowed to select `plugin.name: ksops` can ask the sidecar to decrypt repository ciphertext and must therefore be trusted like any other secret consumer. `scripts/verify-sops-age.py` fails unless every opt-in Application is on its reviewed allowlist (`KSOPS_APPLICATIONS`), its function path is exactly `ksops`, and every generator input is an existing `*.enc.yaml` file. This is a review/CI control, not protection against a malicious change that can bypass main-branch controls.
- **Decrypted secrets live in Argo CD's cache.** `DOCUMENTED` (Argo CD, Secret Management): "Argo CD stores generated manifests in plaintext in its Redis cache", and they are also served by the repo-server API, so anyone with access to Redis or the repo-server can read them. This is inherent to decrypting at manifest-generation time, which is what KSOPS does. It is a different exposure from the age key. Bounded by Argo's Redis being in-cluster and password-protected, and by the repo-server's mTLS. Reviewed for this purpose 2026-09-20: section 5.1. Decision D4 (section 9), now accepted.
- **Key changes are not instant, and `selfHeal` can re-create a secret after its key is revoked.** `VERIFIED` in the isolated Argo CD (section 11, findings 1 and 2). Rotation must be followed by a hard refresh of every Application using the plugin, plus rotation of the secret value at its source.

### 5.1 D4 connectivity review (2026-09-20)

`VERIFIED` this date against the live netcup cluster (node set `10.2.1.10/.11/.12/.100/.101`). Policy and configuration were read with the read-only context; the probes below were run with `kubectl exec` into **existing** pods under the breakglass context. No pod was created, no fixture was left behind, no cluster state was changed, and no secret value was printed. Raw evidence: `docs/evidence/unit-15/step2-3-connectivity.md`.

**Controls verified.**

| Control | Evidence |
| --- | --- |
| Redis authentication enabled | `--requirepass $(REDIS_PASSWORD)`, password from Secret `argocd-redis/auth`. Unauthenticated `PING` and `GET` both return `NOAUTH Authentication required.`; authenticated `PING` returns `PONG`. |
| Snapshot persistence disabled | `CONFIG GET save` returns empty at runtime, not only in args. |
| AOF disabled | `CONFIG GET appendonly` returns `no`. |
| No persistent volume | Deployment declares no volumes or volumeMounts; no PVC exists in `argocd`; `dir` is `/data` and `/data` is empty, with no `.rdb` or `.aof`. |
| Service is ClusterIP-only | `argocd-redis` is ClusterIP `10.45.178.223`, port 6379/TCP only, one endpoint. |
| Legitimate clients enumerated | Exactly `argocd-server`, `argocd-repo-server`, `argocd-application-controller` carry `REDIS_SERVER`/`REDIS_PASSWORD`. `NetworkPolicy argocd-redis-network-policy` admits exactly those three. `CLIENT LIST` shows authenticated connections from those three pod IPs and no other. The three sets match exactly. |
| Unrelated connectivity denied | `applicationset-controller` and `dex-server` (neither allowlisted, both with unrestricted egress) are BLOCKED to `argocd-redis:6379`. `dex-server` is BLOCKED to `argocd-repo-server:8081`. Controls prove this is policy and not a broken path: `dex-server` reaches `argocd-repo-server:8084` and `applicationset-controller` reaches `argocd-repo-server:8081`, both OPEN. |

Pods in `veridex-policy-test` were deliberately **not** used as negative-test sources: it is the only namespace with an egress default-deny, so a failure from there would prove its own egress rule rather than the Redis ingress allowlist.

**Residual risk accepted.** Decrypted manifests may exist transiently in Redis memory and in the repo-server API response path. Any component authorized to reach them — `argocd-server`, `argocd-repo-server`, `argocd-application-controller`, plus the four callers allowed to the repo-server API on 8081 — can read them, so compromise of any one of those components exposes decrypted secret material. The network controls bound *who* can reach the cache; they do not encrypt its contents. Port 8084 on the repo-server is reachable namespace-wide and, via `argocd-allow-health-probes`, from `world`; that is the health and metrics port and does not serve manifests.

## 6. Failure modes

| Failure | Consequence | Detection |
| --- | --- | --- |
| Cluster key Secret missing or wrong | plugin apps fail to render | Application health; repo-server sidecar logs in Loki |
| `.sops.yaml` recipient typo | file encrypted to a key nobody holds | isolated decrypt test in CI |
| Sidecar crash loop | plugin apps fail; repo-server pod not Ready, so *all* apps affected | rollout status and probes |
| Plaintext committed by mistake | secret exposed in history | existing scan (`scripts/lint-secret-register.py`, gate-00 secret scan) |
| Repo-server restart during a sync | sync retries | Argo retry policy |

## 7. Validation plan

In order (CLAUDE.md §11). The first four run with no cluster mutation.

1. **Static.** `.sops.yaml` parses. Every SOPS file in Git has a `sops:` block and encrypts `data`/`stringData`. Both recipients appear in every file's metadata. No `age-secret-key-1...` string anywhere in the tree.
2. **Unit.** `sops --decrypt` with the `cluster` key, then separately with the `recovery` key, yields identical plaintext for a throwaway test secret.
3. **Integration, isolated.** A throwaway Argo CD (not the live one) with the chosen §4.3 shape renders an Application containing a SOPS secret into a correct Kubernetes Secret.
4. **Adversarial, isolated.**
   - A file encrypted to a third, unrelated key does not decrypt.
   - A file with a tampered MAC or ciphertext is rejected.
   - An Application that does not opt into the plugin cannot trigger decryption (shape B).
   - A repo path outside the encrypted-file rules cannot cause plaintext to be committed or rendered from an unencrypted `Secret` without failing lint.
   - The `cluster` private key is not readable from the main `argocd-repo-server` container (shape B).
5. **Live, needs authorization (§12).** Apply the overlay. Verify repo-server Ready, an existing Application still Synced/Healthy, then one test secret reconciled and decrypted. Sync the identical revision a second time: no diff.
6. **Recovery.** Independently of the cluster key, use the escrowed `recovery` key to decrypt a test secret from Git. Dated, evidence retained. Until this is done, recovery is unproven (CLAUDE.md §2).

## 8. Out of scope

- Migrating `grafana-admin-credentials` and `route53-credentials` off `manual_only` (follows a passed live test, then a separate change).
- Gate 22's MinIO KMS incident steps and Gate 21's B2 key handling. They consume this mechanism but are separate gates.
- SOPS use in Ansible host secrets (`community.sops`). O5 names it as a second layer; it is a separate change.
- Key rotation procedure (specified after first delivery).
- Units 16 (Reflector), 17 (Vault) and 18 (Vaultwarden) are withdrawn (gate-ledger O43, O44).

## 9. Decisions needed before Coded

| # | Decision | Recommendation | Owner |
| --- | --- | --- | --- |
| D1 | Argo CD integration shape (§4.3) | B, with a recorded fallback rule | **Decided 2026-09-20: B.** The fallback rule (falling back to A deviates from O5) still needs to be recorded if B fails the section 7 step 3 test. |
| D2 | Who generates and holds each private key, and where `recovery` is escrowed before Gate 18 exists | generate both on the operator workstation; `cluster` to Ansible bootstrap input only; `recovery` offline, two holders | **REOPENED / DEFERRED 2026-09-20.** Gessl Daniel holds the working operator cluster key. The intended recovery USB became unreadable before an independent recovery decrypt could pass. The repository owner explicitly deferred replacement to a later date; recovery remains unverified. |
| D3 | Authorization for the live overlay apply (§7 step 5) | ask again at that step; not granted by this document | repository owner |
| D4 | Accept that decrypted manifests are held in plaintext in Argo CD's Redis cache and repo-server API (section 5), or choose a different mechanism for the secrets that matter most | accept, with the mitigations reviewed first: Redis reachable only from Argo CD components, Redis auth on, no Redis persistence, repo-server mTLS on. | **ACCEPTED 2026-09-20** by the repository owner, conditional on the connectivity review in section 5.1. That review ran and passed the same day, so the condition is met and D4 is closed. |

## 10. Rollback

- **Before the live apply:** delete the branch. Nothing else changed.
- **After the live apply:** first remove every KSOPS child Application from the root declaration and let its foreground finalizer prune all decrypted resources while the plugin still works; verify those resources are absent. Only then apply `templates/ksops-repo-server-rollback.yaml.j2` under field manager `veridex-ksops-overlay`, delete ConfigMap `argocd-cmp-ksops`, and delete Secret `argocd-ksops-age-key`. Removing the plugin first is unsafe because Argo CD retains the last successfully rendered resources after a ComparisonError. The rollback manifest states the Deployment with no spec, so server-side apply removes every field that manager owned. Dropping the overlay task alone leaves the sidecar in place. The corrected sequence is exercised in the isolated Argo CD test: Application and decrypted Secret pruned first, sidecar/init/volumes removed, stock repo-server healthy, and the complete path re-applied afterwards.
- **Irreversible:** publishing a private key. Rotate both keys and re-encrypt every file. Git history stays exposed.

## 11. Evidence so far (isolated, no cluster)

`scripts/test-sops-age.py`, run 2026-09-20 on Docker 29.8.0, throwaway keys deleted on exit: **16 of 16 checks pass.** Images: Argo CD `sha256:dd3f47d5...` (identical to the live repo-server) and KSOPS `sha256:4def9fdd...`. Containers ran with `--network none`, uid 999, read-only root, all capabilities dropped, no-new-privileges.

- Two-recipient encryption works via `.sops.yaml`: plaintext absent from the file, Secret metadata readable, both recipients recorded.
- The `cluster` key and the `recovery` key each decrypt independently.
- Adversarial, all rejected: an unrelated key, no key, tampered ciphertext, KSOPS given a file that is not SOPS-encrypted.
- The shape-B generate command (`kustomize build --enable-alpha-plugins --enable-exec`) renders the decrypted Secret in the sidecar's security context and never emits plaintext when decryption fails.
- KSOPS installs itself and kustomize into a volume when run as uid 999 with a read-only root.

`scripts/lint-ksops-overlay.py`: 17 of 17 static checks pass, and `--self-test` shows each of six deliberate mutations (key mounted in the main container, privileged sidecar, tag instead of digest, global exec plugins, key in env, auto-discover) is caught.

### Isolated Argo CD (added 2026-09-20)

`scripts/test-argocd-ksops.py`: **27 of 27 checks pass** after the rollback correction. It starts a throwaway k3s (v1.36.4+k3s1, the production version, digest-pinned) in Docker, installs the same checksum-pinned Argo CD v3.5.3 the role installs, applies the role's real templates, and drives a real Application from an in-cluster git server. Every call uses an explicit kubeconfig and the script refuses to run unless that API server is on 127.0.0.1. The corrected rollback first foreground-deletes the Application and proves its decrypted Secret is absent, then removes the plugin and key, and finally re-applies the complete path. Four scratch directories from older versions had retained throwaway key files; they were deleted 2026-09-20. The current script removes its scratch directory in `finally`; the 27/27 run left no `veridex-argocd-ksops-*` directory in `%TEMP%`.

This clears four of the five `ASSUMED` items the spec carried:

- The sidecar serves the plugin: an Application with `plugin.name: ksops` reaches Synced and Healthy and the decrypted Secret appears with the right value.
- Re-applying the pinned `install.yaml` server-side with `--force-conflicts`, exactly as the role does, **keeps** the sidecar, init container and volumes, and the repo-server stays healthy.
- The rollback works: applying `ksops-repo-server-rollback.yaml.j2` under the same field manager removes the sidecar, init container and volumes and leaves stock Argo CD healthy; re-applying the overlay afterwards works end to end.
- The key file at mode 0444 is readable by uid 999 in a real pod, and the init container completes with exit 0 under a read-only root filesystem.

Adversarial results:

- The main `argocd-repo-server` container can see neither `/age` nor any `SOPS_AGE_*` variable.
- An Application that does **not** opt in cannot use the plugin: `external plugins disabled; unable to load external plugin 'ksops'`. This is the direct proof that exec plugins were not enabled globally.
- With an unrelated key the Application fails to render with a decryption error, and the plaintext never appears in any container log or in the Application status.
- Restoring the correct key recovers automatically.
- Re-applying the overlay is a no-op: the Deployment generation does not change.

**Two findings, both about Argo CD's cache rather than decryption:**

1. After the key was swapped for an unrelated one and the repo-server restarted, a deleted Secret was **re-created from Argo CD's manifest cache**, with no re-render. A revoked or rotated key does not take effect for an Application until its cache entry is re-rendered.
2. With `selfHeal` enabled, self-healing re-synced from that cache while the plugin was erroring (`autoHealAttemptsCount` rising against a failing generate). selfHeal can therefore re-create a decrypted Secret after its key is revoked.

Consequence for operations: revoking or rotating the age key is **not** sufficient to stop a decrypted secret from being re-applied. Rotation must be followed by a hard refresh of every Application that uses the plugin, and the secret's own value must be rotated at its source. This belongs in the rotation procedure (section 8, still to be written).

**Still `ASSUMED`:**

- Behaviour against the live cluster, which has real Applications, real load and Cilium network policy. The isolated Argo CD had none of these.
- age's release has no checksum file; its tarball digest in the test is trust-on-first-use. It only makes throwaway test keys.
