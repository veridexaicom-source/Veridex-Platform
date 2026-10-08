# Unit 15 — SOPS + age: Completion Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Plan ID | `PLAN-UNIT-15-SOPS-AGE` |
| Plan revision | `1.0.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 2.0.1 (`docs/plan-and-phase-standard.md`) |
| Owner | Platform Engineering |
| Approver | Pending (repository owner) |
| Created | 2026-10-08 |
| Last revised | 2026-10-08 |
| Target | netcup production cluster (kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`); Argo CD `argocd` namespace |
| Governing decisions | Gate ledger O5 (SOPS + age is the single secret mechanism); build plan v2 unit 15 (`docs/Engineering Documents/sequential-service-build-plan-v2.md`, addendum position 13); `.claude/CLAUDE.md` sections 6, 8, 9, 12 |
| Parent plan/register | `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (D3, unit 15) |
| Supersedes | None. The design specification `docs/security/sops-age.md` and the evidence in `docs/evidence/unit-15/` stay the historical record; this plan adds the work still owed. |

This plan finishes unit 15. The mechanism is built and, on retained evidence,
reconciled. It is not Verified because the recovery key has never decrypted
anything independently, and its runtime evidence predates the current revision.

# Phase SA-0 — Complete unit 15

## 1. Objective

Unit 15 reaches `Verified` when both statements hold on the identified target:

- the cluster key decrypts every committed SOPS file through the Argo CD KSOPS
  path, and a deliberate failure (wrong key, tampered file, unlisted
  Application) is refused; and
- the recovery key, held outside the cluster, independently decrypts a committed
  file, so Git is recoverable after loss of the cluster key.

## 2. Preconditions and Dependencies

- Unit 3 (Argo CD control plane) `Reconciled`: the 2026-10-06 baseline capture
  lists `root` Synced/Healthy at `f17bd1f0339d984d9676534a6dfab16a7a1f4b1e`
  (`docs/evidence/unit-1/20261006T125353Z/argocd-applications.json`). `DOCUMENTED`.
- Ledger O5 decision of record: SOPS + age only. `VERIFIED` in
  `docs/evidence/gate-ledger.md`.
- The recovery-key custody decision (`docs/security/sops-age.md` section 9) is open: see section 15 and deliverable D4.
- Units 13 and 14 depend on this unit; they must not claim Verified before D5.

## 3. Scope

In: D1-D8. Out: withdrawn units, Ansible host secrets, key rotation and the Gate 21 and 22 steps listed in 3.2.

### 3.1 In Scope

- Reconcile `docs/security/sops-age.md` with the six-state maturity model (D1).
- Static re-verification at the current revision (D2).
- Live revalidation of the decrypt path at the current revision (D3).
- Replacing the lost recovery-key escrow and proving an independent decrypt (D4, D5).
- Migrating the two `manual_only` Secrets that waited for this mechanism (D6).
- Resolving the two unreviewed `ksops` Applications found by the static verifier (D8).
- Closure record (D7).

### 3.2 Out of Scope

- Reflector, Vault, Vaultwarden: withdrawn (gate ledger O43, O44).
- SOPS in Ansible host secrets (`community.sops`): separate change, owner Platform Engineering.
- A key rotation procedure: specified after D5, owner Platform Engineering.
- Gate 22 MinIO KMS incident steps and Gate 21 B2 key handling: they consume this mechanism and close under their own gates.

### 3.3 Prohibited Shortcuts

- Printing, pasting, committing or logging any private key, or testing recovery by copying the key into the cluster.
- Marking the recovery decrypt `PASS` from the cluster key's result.
- Running `sops updatekeys` against live files without the D4 decision and authorization.
- Reporting Reconciled or Running from repository inspection.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| KSOPS decrypt in repo-server sidecar | Platform Engineering | Argo CD renders an Application with `plugin.name: ksops` | `.enc.yaml` files, cluster age key | Rendered Kubernetes Secrets | Application `Degraded`; sidecar logs | `MODIFIED` (revalidated, not changed) |
| Recovery decrypt drill | Platform Engineering with a second custodian | D5, then each key rotation | Recovery key from escrow, one committed `.enc.yaml` | Dated evidence of a match | Drill `FAIL`: escrow replaced and drill repeated | `NEW` |
| Re-keying (`sops updatekeys`) | Platform Engineering | D4 option B only | Cluster key, new recovery public key | Re-encrypted files, new `.sops.yaml` | Revert the commit; old files remain valid | `NEW` |

## 5. Invariants

1. Every committed SOPS file is encrypted to exactly the two recipients in `.sops.yaml`.
2. No private key appears in Git, a log, evidence or chat.
3. The cluster key is mounted only in the `ksops` sidecar, never in the main `argocd-repo-server` container.
4. Only reviewed Applications may select `plugin.name: ksops`. Not true today: see D8.
5. Losing the cluster key alone leaves Git decryptable through the recovery key; this holds only after D5 passes.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | The spec's status block states the six states truthfully and links this plan | runbook | Platform Engineering | `docs/security/sops-age.md` | None | C | M | Independent reviewer | `lint-plan-template`, `lint-plan-integrity` | Specified (validates) | EG1 | Merged diff; `static` | Revert the PR | EG1 `PASS` |
| D2 | Static facts re-proved at the current revision | evidence | Platform Engineering | `docs/evidence/unit-15/static-reverification-2026-10-08.md` | None | C | M | Independent reviewer | Recipient and MAC scan of all `.enc.yaml`; private-key scan; `lint-ksops-overlay`; `lint-secret-register`. The static verifier is reported but gated by EG8 | Coded, Declared (validates) | EG2 | The evidence file; `static` | Delete nothing; a later file supersedes | EG2 `PASS` |
| D3 | Live decrypt path revalidated at the current `main` revision | evidence | Platform Engineering (operator) | `docs/evidence/unit-15/live-verification-<UTC>.md` | D2 | A | L | Independent security reviewer | `python3 scripts/verify-sops-age.py` against the target; negative cases: wrong key, tampered file, unlisted Application | Running, Verified (functional); refreshes Reconciled | EG3 | Script output; `live_runtime` | No cluster change; read-only | EG3 `PASS` on the exact revision |
| D4 | A held recovery key whose custody is documented and tested to be readable | runbook and operator action | Repository owner and a second custodian | `docs/evidence/unit-15/recovery-escrow-<date>.md`; `.sops.yaml` if re-keyed | None | A | L | Independent security reviewer | Custody attestation; read-back test of the medium; if re-keyed, decrypt of every file with the new recipients | Specified (validates) | EG4 | Attestation; `integration` | Option B: revert the re-key commit; files encrypted before it stay readable by the cluster key | EG4 `PASS` |
| D5 | The recovery key independently decrypts a committed file | evidence | Platform Engineering with the second custodian | `docs/evidence/unit-15/recovery-decrypt-<UTC>.md` | D4 | A | L | Independent security reviewer | Decrypt the committed canary with the recovery key on a machine that has no cluster key; compare to the cluster-key result by hash only | Verified (recovery) | EG5 | Command, hash of result, no plaintext; `integration` | None needed; read-only | EG5 `PASS` |
| D6 | `route53-credentials` and `grafana-admin-credentials` managed as SOPS manifests | manifest | Platform Engineering | `kubernetes/infrastructure/cert-manager/`, `kubernetes/infrastructure/monitoring/`, `docs/security/secret-register.yml` | D3 (live check) | A | L | Independent security reviewer | Render check; both issuers `Ready`; Grafana login; negative: Application without `ksops` cannot render them | Declared, Reconciled, Running | EG6 | Argo capture; `live_runtime` | Remove the manifests; re-apply the Secrets directly as an authorized emergency mutation | EG6 `PASS` and register entries no longer `manual_only` |
| D7 | Unit 15 closure record | evidence | Platform Engineering | `docs/evidence/unit-15/closure.md` | D1, D3, D5, D6, D8 | C | L | Repository owner | Section 10 checks | Verified | EG7 | The record | Append a reopen record | Verdict `PASS` |
| D8 | Only reviewed Applications select `ksops`, and CI enforces it: `temporal-workers` and `temporal-nats-workers` are security-reviewed and added to `KSOPS_APPLICATIONS`, or their secrets move elsewhere first; `verify-sops-age.py` static and `tests/test_verify_sops_age.py` run in CI (neither does today, `.github/workflows/ci.yml:199`) | manifest and test | Platform Engineering | `scripts/verify-sops-age.py`; `gitops/applications/temporal-workers.yaml`; `gitops/applications/temporal-nats-workers.yaml` | D2 | A | L | Independent security reviewer | `python3 scripts/verify-sops-age.py` (static) 12 of 12; `pytest tests/test_verify_sops_age.py`; a CI run that executes both; negative: an unlisted Application makes the verifier fail | Declared (validates) | EG8 | Script output; `static` | Revert the allowlist, manifest or CI change | EG8 `PASS` and the owner has recorded the decision. Removing the opt-in alone is not an option: both Applications render `.enc.yaml` inputs, so their Secrets would disappear |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

`docs/security/sops-age.md` records the design, blast radius, failure modes and
validation plan; ledger O5 records the decision. `VERIFIED` by reading both.

### 7.2 Coded

`.sops.yaml`, the KSOPS overlay under `ansible/roles/argocd-bootstrap`, the
bootstrap key-delivery tasks, `scripts/lint-ksops-overlay.py`,
`scripts/test-sops-age.py`, `scripts/test-argocd-ksops.py` and
`scripts/verify-sops-age.py` exist. `VERIFIED`: 34 `.enc.yaml` files carry both
recipients and a MAC; `lint-ksops-overlay` passes 17 of 17; `verify-sops-age.py`
static mode passes 11 of 12 and fails on two unreviewed `ksops` Applications
(`docs/evidence/unit-15/static-reverification-2026-10-08.md`, check 4).

### 7.3 Declared

`gitops/infrastructure/sops-age-validation.yaml` points at
`kubernetes/cluster/sops-age-validation/` and is reachable from the root
Application. The repo-server overlay is Ansible-owned bootstrap state by design,
so it is not an Argo CD Application. `VERIFIED` statically.

### 7.4 Reconciled

The 2026-10-06 baseline capture lists `sops-age-validation` Synced/Healthy at
`f17bd1f0339d984d9676534a6dfab16a7a1f4b1e`
(`docs/evidence/unit-1/20261006T125353Z/argocd-applications.json`). `DOCUMENTED`.
Observation is two days old. The claim stands because
`git diff --stat f17bd1f 9d86f0c -- .sops.yaml ansible/roles/argocd-bootstrap gitops/ kubernetes/cluster/sops-age-validation`
is empty (`VERIFIED`): none of the paths that define this Application changed. D3 refreshes it.

### 7.5 Running

`docs/evidence/unit-15/live-verification.md` proves the canary Deployment
available, one ready EndpointSlice and the key mounted only by the sidecar, at
revision `f6e3f7be8775afd1240e7d116272c8b092e02aa1` on 2026-09-21. The revision
has since changed, so under the standard the claim is not carried forward; D3
re-proves it.

### 7.6 Verified

The functional decrypt path passed live on 2026-09-21 and in isolation on
2026-09-20. The recovery path never passed. Verified therefore stays `No` until
D3 and D5 pass.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| KSOPS decrypt path (sidecar, key delivery, validation Application) | Yes | Yes | Yes | Yes | No | No | `Verified` | `Reconciled` | `docs/evidence/unit-15/static-reverification-2026-10-08.md`; `docs/evidence/unit-1/20261006T125353Z/argocd-applications.json`; Running revalidation owed by D3 |
| `.sops.yaml` recipients (repository configuration) | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | Static re-verification. Declared, Reconciled and Running are `N/A`: the file is read by tooling and has no workload; the alternative proof is that the cluster key decrypts through the Argo CD path (D3) and the recovery key decrypts (D5) |
| Cluster-key delivery (Ansible-owned Secret mounted only in the `ksops` sidecar) | Yes | Yes | N/A | N/A | No | No | `Verified` | `Coded` | `ansible/roles/argocd-bootstrap/tasks/main.yml` (key Secret and overlay), `lint-ksops-overlay` 17 of 17. Declared and Reconciled are `N/A`: Ansible, not Argo CD, owns the Secret by design (`sops-age.md` section 4.4), so there is no Argo `Application`; the alternative mechanism is the D3 check that only the sidecar mounts the key. Running: `No` until D3. Caveat: the role ships disabled (`argocd_ksops_enabled: false`, `ansible/roles/argocd-bootstrap/defaults/main.yml:79`, enforced by `lint-ksops-overlay`) and no tracked inventory enables it, so a rebuild from Git does not deliver the key or the sidecar unless the operator passes `-e argocd_ksops_enabled=true` (see section 15) |
| Recovery-key escrow | Yes | N/A | N/A | N/A | N/A | No | `Verified` | `Specified` | `docs/evidence/unit-15/escrow-media-format-incident.md`; `key-custody-attestation.md`; custody `UNKNOWN`; no code or cluster object applies, so `N/A`; the proof is D5 |
| Migration of `manual_only` Secrets to SOPS | Yes | No | No | No | No | No | `Verified` | `Specified` | `docs/security/secret-register.yml` (`route53-credentials`, `grafana-admin-credentials`) |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Ansible owns the Argo CD install and key delivery. Git owns encrypted manifests
and the validation Application. The sidecar shape (shape B) keeps the cluster
key out of the main repo-server container; the rejected alternative, a global
upstream KSOPS patch, would expose the key to every render. Full reasoning:
`docs/security/sops-age.md` section 4.3. `DOCUMENTED`.

### 8.2 State and Data Model

No database. State is: two age key pairs, `.sops.yaml` recipients, 34 encrypted
files under `kubernetes/`, and the cluster Secret that carries the cluster key.
Encrypted fields are `data` and `stringData` only. `VERIFIED` statically.

### 8.3 API and Event Contracts

Not applicable: no API or event. The contract is the `.sops.yaml` creation rule
and the Argo CD plugin name `ksops`.

### 8.4 Transactions, Idempotency, and Ordering

Rendering is a pure function of the file and the key. Re-applying the overlay
keeps the sidecar (`DOCUMENTED`, isolated Argo CD, `sops-age.md` section 11).
A re-key (D4 option B) is one commit; decrypting before it still works until
the commit is merged.

### 8.5 Runtime and Capacity Model

One repo-server replica carries the sidecar. A repo-server restart pauses
manifest generation for every Application until the pod is ready. No capacity
change in this plan. `DOCUMENTED` (`sops-age.md` section 5).

### 8.6 Immutable, Idempotent, and Repeatable Delivery

| Deliverable | Pins and identity | Safe rerun | Clean-build reproduction | Exception |
| --- | --- | --- | --- | --- |
| D1 and D2 (static) | Commit SHA recorded in the evidence file | Rerun yields the same counts at the same commit | The commands in the D2 evidence file | None |
| D3 (live check) | Expected revision and Argo CD digest checked by `verify-sops-age.py` | Read-only | `python3 scripts/verify-sops-age.py` with the operator context | Needs a live target and operator credentials; not reproducible from a clean checkout alone |
| D4 and D5 (recovery) | Public recipients in `.sops.yaml`; age v1.3.2 and sops v3.13.3 pinned in `sops-age.md` section 3 | Decrypt is read-only; re-key converges on the same recipients | Operator runbook in the D4 evidence file | The private key is by design not reproducible; custody is the control |
| D6 (migration) | Manifests in Git, Argo CD reconciles | Same state on re-sync | `kustomize build` with the plugin | None |

### 8.7 Agent-Team Loop Charter

Not applicable. This plan is executed by a human operator and single agents; the
Agent-Team profile is not opted into.

Label key: `VERIFIED` (observed in this repository), `DOCUMENTED` (a retained
record), `ASSUMED`, `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Cluster key Secret missing or wrong | Encrypted files unchanged | Plugin Applications fail to render | Platform Engineering | Redeliver the key by running the Ansible bootstrap with `-e argocd_ksops_enabled=true` and the key source; the default play skips the KSOPS block | Application `Degraded` more than 5 minutes |
| Sidecar crash loop | Repo-server not Ready | Every Application refresh queues | Platform Engineering | Roll back the overlay (`sops-age.md` section 10) | Repo-server not Ready more than 5 minutes |
| Recipient typo in `.sops.yaml` | A file encrypted to a key nobody holds | Decrypt fails | Platform Engineering | Re-encrypt to the right recipients | CI recipient scan fails |
| Recovery key unreadable or lost | None: files still decrypt with the cluster key | No effect until the cluster key is also lost | Repository owner | D4, then D5 | Drill `FAIL` |
| Both keys lost | Every encrypted secret unreadable | All SOPS Applications fail | Repository owner | Reissue each secret at its source | Not detectable in advance; D5 is the control |
| Plaintext secret committed | Secret exposed in Git history | None visible | Platform Engineering | Rotate at the source; history stays exposed | `lint-secret-register` fails in CI |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| `sops-age-validation` Application health | Synced and Healthy | Argo CD status | Existing Argo CD application alert | Argo CD UI |
| Repo-server availability | Ready | Pod readiness | Existing pod alert | Grafana |
| Recovery drill age | At most 90 days after D5 | Date of the latest `recovery-decrypt-*.md` | None today; a calendar owner is set at D5 | None |

## 11. Security and Privacy

- Authentication and authorization: only reviewed paths may select `plugin.name: ksops`; negative test in D3 and `lint-ksops-overlay`.
- Tenant isolation: not applicable; no tenant data.
- Network/workload identity: Redis reachable only from Argo CD components (`sops-age.md` section 5.1, `DOCUMENTED`).
- Secrets/encryption: age with two recipients; the cluster key lives only in the sidecar; the recovery key stays offline under dual control.
- Data/PII: none. Evidence contains no key or plaintext.
- Abuse controls: decrypted manifests sit in Argo CD's Redis cache; accepted by the owner on 2026-09-20 (`sops-age.md` section 9).
- Audit/custody: custody attestation per key; the recovery drill is recorded with date and custodians.

## 12. Migration and Compatibility

- Current-to-target transition: D1 and D2 are documentation and evidence only. D4 option B changes recipients; D6 moves two Secrets into Git.
- Database evolution: not applicable.
- Mixed-version behavior: a file encrypted before a re-key stays readable by the cluster key until `sops updatekeys` rewrites it.
- API/event compatibility: not applicable.
- Backfill and reconciliation: after D6, `secret-register.yml` entries stop being `manual_only`, and the register linter must still pass.
- Cutover and point of no return: publishing a private key is irreversible; rotate both keys and re-encrypt every file.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The spec status block matches the six-state table and links this plan | D1 | Specified | Read the diff; `python3 scripts/lint-plan-template.py` | static | Linters pass; reviewer agrees | Merged PR | Any edit to the status block | `PENDING` |
| EG2 | Every `.enc.yaml` has exactly the two recipients and a MAC, and no private key is tracked | D2, INV1, INV2 | Coded, Declared | Scan in the evidence file; `lint-ksops-overlay`; `lint-secret-register` | static | 0 deviations; 17 of 17; register passes | `docs/evidence/unit-15/static-reverification-2026-10-08.md` | A new `.enc.yaml` or a `.sops.yaml` change | `PASS` for checks 1 to 3; the static verifier (check 4) is owned by EG8 and fails today |
| EG3 | The decrypt path works at the current revision and refuses the three bad cases | D3, INV3, INV4 | Running, Verified; refreshes Reconciled | `python3 scripts/verify-sops-age.py` plus negative cases | live_runtime | All checks pass; Application Synced/Healthy at the tested revision | `docs/evidence/unit-15/live-verification-<UTC>.md` | New `main` revision touching the overlay or `.sops.yaml`; new repo-server image digest; new target | `PENDING` |
| EG4 | The recovery key is held on a medium that reads back, with two named custodians | D4 | Specified | Read-back test; attestation | integration | Test passes; attestation complete | `docs/evidence/unit-15/recovery-escrow-<date>.md` | Any medium change | `BLOCKED` on the owner decision |
| EG5 | The recovery key alone decrypts a committed file to the same result as the cluster key | D5, INV5 | Verified | Decrypt the canary with the recovery key off-cluster; compare hashes | integration | Hashes match; no plaintext retained | `docs/evidence/unit-15/recovery-decrypt-<UTC>.md` | Any recipient change; 90 days | `BLOCKED` on EG4 |
| EG6 | The two `manual_only` Secrets render from Git and both issuers and Grafana work | D6 (migration) | Declared, Reconciled, Running | Argo capture; issuer `Ready`; Grafana login; unlisted Application cannot render them | live_runtime | All pass | Argo capture and test record | New revision; key rotation | `PENDING` |
| EG7 | Closure record exists and states what it does not prove | D7 | Verified | Section 10 of the standard | static | EG1 to EG6 and EG8 `PASS`; reviewer independent | `docs/evidence/unit-15/closure.md` | Any reopened gate | `PENDING` |
| EG8 | No Application selects `ksops` unless reviewed and listed | D8, INV4 | Declared | `python3 scripts/verify-sops-age.py` static; `pytest tests/test_verify_sops_age.py`; add an unlisted Application and confirm failure | static | Verifier 12 of 12; the negative case fails closed | `docs/evidence/unit-15/ksops-allowlist-<date>.md` | Any new `plugin.name: ksops` | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

Roll back when a change breaks decryption for any Application, or the repository
owner withdraws approval. The repository owner authorizes any action on the live
cluster.

### 14.2 Application and GitOps Reversal

D1 to D2, D7: before merge, revert the PR; after merge, append a superseding record, because committed evidence is append-only. D8: revert the allowlist or manifest commit. D4 option B: revert the re-key commit. D6: remove
the new manifests, then re-apply the two Secrets directly, recorded as an
emergency mutation with reason, scope, blast radius and expiry (CLAUDE.md
section 4).

### 14.3 Database and Data Handling

Not applicable: no database. Encrypted files are not destroyed by any step here.

### 14.4 Event, Workflow, and Object Handling

Not applicable: no events or workflows. In-flight Argo CD syncs retry on the
next refresh.

### 14.5 Rollback Verification

After any rollback: repo-server Ready, `sops-age-validation` Synced/Healthy, and
the canary decrypts with the cluster key. The result is recorded as a new
evidence file.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Recovery key custody is `UNKNOWN`: a recovery key was written to a USB that later could not be read, and replacement was deferred by the owner on 2026-09-20 | High | The cluster key still decrypts everything; the cluster key file is on one operator workstation | Repository owner | Owner to set; proposed 2026-11-08 | D4 and D5 (recovery) |
| The cluster key has a single holder; losing the workstation and the cluster loses all secrets | High | Cluster copy delivered by the Ansible bootstrap | Repository owner | With D5 | D4 |
| `route53-credentials` and `grafana-admin-credentials` are still applied by hand | Medium | Both recorded `manual_only` in the register with a review date | Platform Engineering | With D6 | D6 (migration) |
| Running evidence is tied to a superseded revision | Medium | Argo status from 2026-10-06 shows Synced/Healthy | Platform Engineering | With D3 | D3 (live check) |
| A cluster rebuilt from Git does not restore decryption: `argocd_ksops_enabled` defaults to `false` and no tracked inventory sets it, so all 13 `ksops` Applications would fail to render until the operator enables the role (live enablement is `DOCUMENTED` in `docs/evidence/gates/gate-14/argocd-ordering-live-apply-2026-09-25.md`) | High | The live sidecar exists from an earlier run; the cluster key is held on the operator workstation | Platform Engineering | Owner to set | D8 (declare the production setting in inventory under its own change) |
| Two `ksops` Applications (`temporal-workers`, `temporal-nats-workers`) are not in the verifier's allowlist, so invariant 4 fails and the static verifier reports 11 of 12 | High | None: both are on `main` and decrypt with the cluster key | Platform Engineering with an independent security reviewer | Owner to set | D8 |
| Decrypted manifests are held in Argo CD's Redis cache and repo-server API (accepted 2026-09-20, `sops-age.md` section 5) | Medium | Redis auth, no persistence, ClusterIP only, allowlisted clients | Platform Engineering | Review with D3 | D3 |
| No key rotation procedure exists | Medium | Keys are unrotated since 2026-09-20 | Platform Engineering | Specify after D5 | After D5 |
| `docs/security/secret-register.yml` says Argo CD cannot decrypt SOPS yet, which is now false and is the stated reason for two `manual_only` Secrets | Low | Register entries carry a review date | Platform Engineering | With D6 | D6 |
| `scripts/test-sops-age.py` was not rerun in this environment | Low | Last pass 2026-09-20 at the pinned digests | Platform Engineering | With D3 | D3 (live check) |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/unit-15/static-reverification-2026-10-08.md` | D2, EG2 | 1.0.0 | `static` | `e5b21755315685ae59b9872d3a8eb1991fe6da53` | N/A | N/A (repository only) | 2026-10-08T20:30Z to 20:50Z | Claude Code session (builder) | Recipient scan (script embedded in the evidence file); `git grep`; `lint-ksops-overlay.py`; `lint-secret-register.py`; `verify-sops-age.py` static; `pytest tests/test_verify_sops_age.py` | Immutable by append-only path | Life of the repository | `PARTIAL` | Checks 1 to 3 pass; the static verifier fails 11 of 12 (D8). Proves nothing about the cluster or the recovery key |
| `docs/evidence/unit-15/live-verification.md` (2026-09-21) | EG3 (superseded by D3) | Predates this plan | `live_runtime` | `f6e3f7be8775afd1240e7d116272c8b092e02aa1` | None recorded in this file (the Argo CD digest `sha256:dd3f47d5...` is in `step1-baseline.txt` and `sops-age.md` section 3) | Node names only; no kube-system UID recorded | 2026-09-21T01:44Z | `verify-sops-age.py` run; operator identity not recorded in the file | `verify-sops-age.py` | Immutable by append-only path | Life of the repository | `PASS` | Revision has changed; weak target identity; counts only as history |
| `docs/evidence/unit-1/20261006T125353Z/argocd-applications.json` | Preconditions | Predates this plan | `live_runtime` | `f17bd1f0339d984d9676534a6dfab16a7a1f4b1e` | N/A | `veridex-netcup` per its identity file | 2026-10-06T12:53Z | Operator | `capture-unit1-baseline.py` | `a92703a1738dc17b54bb68799f2be1655ccbaceebf060a34e4bdb73d50c7d8be` | Life of the repository | `PASS` | Shows Application state only, not workload readiness |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG2 `PASS` (checks 1 to 3 only); EG1, EG3, EG6, EG7, EG8 `PENDING`; EG4, EG5 `BLOCKED`
- Required capability maturity: not met (effective maturity `Reconciled`, required `Verified`)
- Rollback viability: documented in section 14; not yet exercised
- Residual-risk authorization: Pending (repository owner)
- Evidence Manifest: incomplete
- Readiness: `BLOCKED`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet created
