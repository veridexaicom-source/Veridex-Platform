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

This plan finishes unit 15. The decrypt mechanism is built and, on retained
evidence, its validation Application is reconciled. The `ksops` allowlist
enforcement is not in a passing state (D8). The unit is not Verified because the
recovery key has never decrypted anything independently, and its runtime
evidence predates the current revision. Maturity is stated per capability in
section 7; the unit-level effective maturity is the lowest of them.

# Phase SA-0 — Complete unit 15

## 1. Objective

Unit 15 reaches `Verified` when all three statements hold on the identified target:

- the cluster key decrypts every committed SOPS file through the Argo CD KSOPS
  path, and a deliberate failure (wrong key, tampered file, an Application
  that did not opt in) is refused live. An Application that opts in but is not
  on the allowlist is caught statically (EG8): no live control blocks it;
- the recovery key, held outside the cluster, independently decrypts a committed
  file, so Git is recoverable after loss of the cluster key; and
- only reviewed Applications select `ksops`, the two manual Secrets render from
  Git, and every exit gate EG1 to EG8 passes (closure, D7).

## 2. Preconditions and Dependencies

- Unit 3 (Argo CD control plane) `Reconciled`: the 2026-10-06 baseline capture
  lists `root` Synced/Healthy at `f17bd1f0339d984d9676534a6dfab16a7a1f4b1e`
  (`docs/evidence/unit-1/20261006T125353Z/argocd-applications.json`). `DOCUMENTED`.
- Ledger O5 decision of record: SOPS + age only. `VERIFIED` in
  `docs/evidence/gate-ledger.md`.
- The recovery-key custody decision (`docs/security/sops-age.md` section 9) is open: see section 15 and deliverable D4. The repository owner stated on 2026-10-08 that the recovery key is held in Bitwarden on the owner's laptop and that the Bitwarden entry holds both keys. `DOCUMENTED` as an owner statement only: no agent has seen the vault, and the untracked owner draft `docs/security/bitwarden-sops-age.md` that makes the same claim is not in Git. Whether the key works is `UNKNOWN` until D5.
- Units 13 and 14 depend on this unit; they must not claim Verified before the closure gate EG7 passes (not only D5: unit 14's issuers rely on the hand-applied `route53-credentials` that D6 migrates).

## 3. Scope

In: D1-D8. Out: withdrawn units, Ansible host secrets, key rotation and the Gate 21 and 22 steps listed in 3.2.

### 3.1 In Scope

- Reconcile `docs/security/sops-age.md` with the six-state maturity model (D1).
- Static re-verification at the current revision (D2).
- Live revalidation of the decrypt path at the current revision (D3).
- Confirming or replacing the recovery-key escrow, and proving an independent decrypt (D4, D5).
- Migrating the two `manual_only` Secrets that waited for this mechanism (D6).
- Resolving the two unreviewed `ksops` Applications found by the static verifier (D8).
- Closure record (D7).

### 3.2 Out of Scope

- Reflector, Vault, Vaultwarden: withdrawn (gate ledger O43, O44).
- SOPS in Ansible host secrets (`community.sops`): separate change, owner Platform Engineering.
- A key rotation procedure: specified after D5, owner Platform Engineering.
- Declaring `argocd_ksops_enabled: true` for production in the Ansible inventory: deferred with an owner and expiry in section 15.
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
| Re-keying (`sops updatekeys`) | Platform Engineering | D4 option C only | Cluster key, new recovery public key | Re-encrypted files, new `.sops.yaml` | Revert the commit; old files remain valid | `NEW` |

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
| D3 | Live decrypt path revalidated at the current `main` revision | evidence | Platform Engineering (operator) | `docs/evidence/unit-15/live-verification-<UTC>.md` | D2, D8 | A | L | Independent security reviewer | `python3 scripts/verify-sops-age.py --live --expected-revision <sha> --output <evidence file>` against the target (the script runs its static checks first and exits 1 on any failure, so it cannot pass before D8); Argo CD image digest and kube-system UID captured separately, read-only; a read-only Argo CD capture showing every `plugin.name: ksops` Application (13 today) Synced/Healthy at the tested revision; negative cases: wrong key, tampered file, and an Application that does not opt in cannot decrypt (the live control; an opted-in Application missing from the allowlist is a review and CI control, caught by D8, not blocked live) | Running, Verified (functional); refreshes Reconciled | EG3 | Script output; `live_runtime` | No cluster change; read-only | EG3 `PASS` on the exact revision |
| D4 | A held recovery key whose custody is documented and tested to be readable (options A to C, section 6.1; the repository owner chooses) | runbook and operator action | Repository owner and a second custodian | `docs/evidence/unit-15/recovery-escrow-<date>.md`; `.sops.yaml` if re-keyed | None | A | L | Independent security reviewer | Custody attestation; read-back test of the medium; the owner's written acceptance of any interim custody, as a field in `recovery-escrow-<date>.md`; if re-keyed, decrypt of every file with the new recipients | Specified (validates) | EG4 | Attestation; `integration` | Option C: revert the re-key commit; earlier versions in Git keep their old recipients | EG4 `PASS` |
| D5 | The recovery key independently decrypts a committed file | evidence | Platform Engineering with the second custodian | `docs/evidence/unit-15/recovery-decrypt-<UTC>.md` | D4 | A | L | Independent security reviewer | Decrypt the committed canary with the recovery key on a machine that has no cluster key; compare to the cluster-key result by hash only | Verified (recovery) | EG5 | Command, hash of result, no plaintext; `integration` | None needed; read-only | EG5 `PASS` |
| D6 | `route53-credentials` and `grafana-admin-credentials` managed as SOPS manifests | manifest | Platform Engineering | `kubernetes/infrastructure/cert-manager/`, `kubernetes/infrastructure/monitoring/`, `docs/security/secret-register.yml`, `gitops/infrastructure/cert-manager.yaml`, `scripts/verify-sops-age.py`, `tests/test_verify_sops_age.py` | D3, D8 | A | L | Independent security reviewer | Render check; both issuers `Ready`; Grafana login; negative: Application without `ksops` cannot render them. The cert-manager Application has no `plugin.name: ksops` today, so D6 adds one, which needs an invariant 4 allowlist entry and security review under D8 (the `monitoring` Application is already on the allowlist), and D6 re-triggers EG8. `kubernetes/infrastructure/cert-manager/` has no `kustomization.yaml` and holds about 1 MB of vendored CRDs, so wrapping it would route them through the key-bearing sidecar: weigh a dedicated small Application for `route53-credentials`. Both Secret manifests carry `argocd.argoproj.io/sync-options: Prune=false` from the start | Declared, Reconciled, Running | EG6 | Argo capture; `live_runtime` | Both Applications have `prune: true` and `selfHeal: true` (DOCUMENTED Argo CD behaviour, not tested here), so a direct re-apply while the manifests are in Git is reverted, and removing a manifest without `Prune=false` deletes the live Secret and breaks issuance and Grafana login. The `Prune=false` annotation ships with D6; to roll back, remove the manifests (the Secrets stay), then re-apply the previous values directly if needed as an authorized emergency mutation (CLAUDE.md section 4) | EG6 `PASS` and register entries no longer `manual_only` |
| D7 | Unit 15 closure record | evidence | Platform Engineering | `docs/evidence/unit-15/closure.md` | D1, D3, D5, D6, D8 | C | L | Repository owner | Standard section 10 (Closure) checks | Verified | EG7 | The record | Append a reopen record | Verdict `PASS` |
| D8 | Only reviewed Applications select `ksops`, and CI enforces it: `temporal-workers` and `temporal-nats-workers` are security-reviewed and added to `KSOPS_APPLICATIONS`, or their secrets move elsewhere first; `verify-sops-age.py` static and `tests/test_verify_sops_age.py` run in CI (neither does today, `.github/workflows/ci.yml:199`) | manifest and test | Platform Engineering | `scripts/verify-sops-age.py`; `gitops/applications/temporal-workers.yaml`; `gitops/applications/temporal-nats-workers.yaml` | D2 | A | L | Independent security reviewer | `python3 scripts/verify-sops-age.py` (static) 12 of 12; `pytest tests/test_verify_sops_age.py`; a CI run that executes both; negative: an unlisted Application makes the verifier fail | Declared (validates) | EG8 | Script output; `static` | Revert the allowlist, manifest or CI change | EG8 `PASS` and the owner has recorded the decision. Removing the opt-in alone is not an option: both Applications render `.enc.yaml` inputs, so their Secrets would disappear |

### 6.1 D4 options (the repository owner decides)

- **Option A: confirm the Bitwarden-held recovery key.** The operator, on the laptop, derives the public recipient from the key in the Bitwarden note without printing or pasting the private key, and compares it with the recovery recipient in `.sops.yaml` (`age1u9zkv6lw...0udv`). A match is followed by D5 (on a machine or session that holds only the recovery item, never the cluster key), then an independent offline copy under dual control (`sops-age.md` section 4.5). The derive-and-compare is run by the operator outside any agent session (`sops-age.md` section 4: key handling never runs in an agent session). If, as `ASSUMED`, the vault is cloud-synced with one holder, that contradicts section 4.5; the owner records the interim acceptance as a field in `recovery-escrow-<date>.md`. Both keys in one vault is also a common-mode failure: one compromise or lockout of that vault hits both recipients, which defeats their independence until the offline copy exists. No re-key.
- **Option B: recover the old USB escrow** (`docs/evidence/unit-15/escrow-media-format-incident.md`). No re-key.
- **Option C: generate a new recovery key, change `.sops.yaml`, run `sops updatekeys` on all 34 files, replace each data key with `sops rotate -i`, then D5.** `updatekeys` alone re-wraps the same data key, so an old recovery key plus any old Git version still decrypts the current values (`DOCUMENTED`, sops README, not run here). Git history keeps the old ciphertext either way: if the old key's confidentiality is in doubt, rotate the source secrets too. High-risk operation under CLAUDE.md section 12: current state, blast radius, failure modes, rollback and explicit owner authorization first.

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
(`docs/evidence/unit-15/static-reverification-2026-10-08.md`, check 4), and
`tests/test_verify_sops_age.py` has one failing test. The allowlist enforcement
therefore does not count as Coded until EG8 passes (section 7.6 table).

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
the closure gate EG7 passes (it needs D3, D5, D6 and D8).

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| KSOPS validation Application and canary decrypt (`sops-age-validation`) | Yes | Yes | Yes | Yes | No | No | `Verified` | `Reconciled` | `docs/evidence/unit-15/static-reverification-2026-10-08.md` (checks 1 to 3); `docs/evidence/unit-1/20261006T125353Z/argocd-applications.json`; Running revalidation owed by D3 |
| `ksops` opt-in allowlist and its CI enforcement (invariant 4) | Yes | No | No | N/A | N/A | No | `Verified` | `Specified` | Check 4 of `static-reverification-2026-10-08.md` fails 11 of 12 and `tests/test_verify_sops_age.py` has one failing test, so Coded is `No`, and the cumulative states above it stay `No`. Reconciled and Running are `N/A`: a script and a CI step, no workload. Owned by D8 and EG8 |
| `.sops.yaml` recipients (repository configuration) | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | Static re-verification. Declared, Reconciled and Running are `N/A`: the file is read by tooling and has no workload; the alternative proof is that the cluster key decrypts through the Argo CD path (D3) and the recovery key decrypts (D5) |
| Cluster-key delivery (Ansible-owned Secret mounted only in the `ksops` sidecar) | Yes | Yes | N/A | N/A | No | No | `Verified` | `Coded` | `ansible/roles/argocd-bootstrap/tasks/main.yml` (key Secret and overlay), `lint-ksops-overlay` 17 of 17. Declared and Reconciled are `N/A`: Ansible, not Argo CD, owns the Secret by design (`sops-age.md` section 4.4), so there is no Argo `Application`; the alternative mechanism is the D3 check that only the sidecar mounts the key. Running: `No` until D3. Caveat: the role ships disabled (`argocd_ksops_enabled: false`, `ansible/roles/argocd-bootstrap/defaults/main.yml:79`, enforced by `lint-ksops-overlay`) and no tracked inventory enables it, so a rebuild from Git does not deliver the key or the sidecar unless the operator passes `-e argocd_ksops_enabled=true` (see section 15) |
| Recovery-key escrow | Yes | N/A | N/A | N/A | N/A | No | `Verified` | `Specified` | `docs/evidence/unit-15/escrow-media-format-incident.md`; `key-custody-attestation.md`; custody `DOCUMENTED` as an owner statement (Bitwarden, both keys; unverified) and readability `UNKNOWN`; no code or cluster object applies, so `N/A`; the proof is D5 |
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
A re-key (D4 option C) is one commit. `sops updatekeys` rewrites the recipients
and `sops rotate -i` replaces the data key: afterwards the cluster key and the
new recovery key decrypt the current file. Old versions in Git history stay
decryptable by the old recovery key.

### 8.5 Runtime and Capacity Model

One repo-server replica carries the sidecar. A repo-server restart pauses
manifest generation for every Application until the pod is ready. No capacity
change in this plan. `DOCUMENTED` (`sops-age.md` section 5).

### 8.6 Immutable, Idempotent, and Repeatable Delivery

| Deliverable | Pins and identity | Safe rerun | Clean-build reproduction | Exception |
| --- | --- | --- | --- | --- |
| D1 and D2 (static) | Commit SHA recorded in the evidence file | Rerun yields the same counts at the same commit | The commands in the D2 evidence file | None |
| D3 (live check) | Expected revision checked by `verify-sops-age.py --live --expected-revision`. The script checks no image digest and identifies the target by node names, not the kube-system UID; the Argo CD image digest and the UID are captured separately, read-only, and recorded in the evidence file | Read-only | `python3 scripts/verify-sops-age.py --live --expected-revision <sha>` with the operator context | Needs a live target and operator credentials; not reproducible from a clean checkout alone |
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
| Cluster key Secret missing or wrong | Encrypted files unchanged | Plugin Applications fail to render | Platform Engineering | Redeliver the key by running the Ansible bootstrap with `-e argocd_ksops_enabled=true` and the key source; the default play skips the KSOPS block | Application `Degraded` more than 5 minutes (gap: the existing `ArgoAppDegraded` rule fires only on `Degraded`, and render failures often show as `Unknown`, `sops-age.md` section 5) |
| Sidecar crash loop | Repo-server not Ready | Every Application refresh queues | Platform Engineering | Roll back the overlay (`sops-age.md` section 10) | Repo-server not Ready more than 5 minutes (gap: no repo-server readiness rule exists in `vmalert-deployment.yaml`) |
| Recipient typo in `.sops.yaml` | A file encrypted to a key nobody holds | Decrypt fails | Platform Engineering | Re-encrypt to the right recipients | No automated detection today (gap): the recipient scan exists only as a manual script in the D2 evidence; D8 puts the verifier, not a recipient scan, into CI |
| Recovery key unreadable or lost | None: files still decrypt with the cluster key | No effect until the cluster key is also lost | Repository owner | D4, then D5 | Drill `FAIL` |
| Both keys lost | Every encrypted secret unreadable | All SOPS Applications fail | Repository owner | Reissue each secret at its source | Not detectable in advance; D5 is the control |
| Plaintext secret committed | Secret exposed in Git history | None visible | Platform Engineering | Rotate at the source; history stays exposed | `lint-secret-register` runs in CI (`.github/workflows/ci.yml:98`) and fails on literal Kubernetes Secret values and on private-key material, including age keys. Gap: a plaintext value outside those patterns is not detected |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| `sops-age-validation` Application health | Synced and Healthy | Argo CD status | `ArgoAppDegraded` fires only on `Degraded`, not `Unknown` (gap) | Argo CD UI |
| Repo-server availability | Ready | Pod readiness | None specific to the repo-server (gap) | Grafana |
| Recovery drill age | At most 90 days after D5 | Date of the latest `recovery-decrypt-*.md` | None today; a calendar owner is set at D5 | None |

## 11. Security and Privacy

- Authentication and authorization: only reviewed paths may select `plugin.name: ksops`; negative tests in D3 and D8 (`verify-sops-age.py`); `lint-ksops-overlay` checks the overlay, not Applications. No live control blocks an Application that opts in but is missing from the allowlist: the allowlist is a review and CI control (`sops-age.md` section 5), and the AppProject does not restrict plugins.
- Tenant isolation: not applicable; no tenant data.
- Network/workload identity: Redis reachable only from Argo CD components (`sops-age.md` section 5.1, `DOCUMENTED`).
- Secrets/encryption: age with two recipients; the cluster key lives only in the sidecar; policy (`sops-age.md` section 4.5) is that the recovery key stays offline under dual control. Today it is `DOCUMENTED` (owner statement, unverified) as held in Bitwarden; whether that vault is cloud-synced and how many people hold it are `ASSUMED` (cloud-synced, one holder), and the owner must accept the interim state in writing in `recovery-escrow-<date>.md` (D4).
- Data/PII: none. Evidence contains no key or plaintext.
- Abuse controls: decrypted manifests sit in Argo CD's Redis cache; accepted by the owner on 2026-09-20 (`sops-age.md` section 9).
- Audit/custody: custody attestation per key; the recovery drill is recorded with date and custodians.

## 12. Migration and Compatibility

- Current-to-target transition: D1 and D2 are documentation and evidence only. D4 option C changes recipients; D6 moves two Secrets into Git.
- Database evolution: not applicable.
- Mixed-version behavior: a file not yet rewritten by `sops updatekeys` keeps its old recipients (cluster key and old recovery key); after `sops updatekeys` and `sops rotate -i` the cluster key and the new recovery key decrypt the current file, while old versions in Git history stay decryptable by the old recovery key.
- API/event compatibility: not applicable.
- Backfill and reconciliation: after D6, `secret-register.yml` entries stop being `manual_only`, and the register linter must still pass.
- Cutover and point of no return: publishing a private key is irreversible; rotate both keys and re-encrypt every file.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The spec status block matches the six-state table and links this plan | D1 | Specified | Read the diff; `python3 scripts/lint-plan-template.py` | static | Linters pass; reviewer agrees | Merged PR | Any edit to the status block | `PENDING` |
| EG2 | Every `.enc.yaml` has exactly the two recipients and a MAC, and no private key is tracked | D2, INV1, INV2 | Coded, Declared | Scan in the evidence file; `lint-ksops-overlay`; `lint-secret-register` | static | 0 deviations; 17 of 17; register passes | `docs/evidence/unit-15/static-reverification-2026-10-08.md` | A new `.enc.yaml` or a `.sops.yaml` change | `PASS` for checks 1 to 3; the static verifier (check 4) is owned by EG8 and fails today |
| EG3 | The decrypt path works at the current revision and refuses the wrong-key, tampered-file and non-opted-in cases | D3, INV3, INV4 | Running, Verified; refreshes Reconciled | `python3 scripts/verify-sops-age.py --live --expected-revision <sha>` plus negative cases, after EG8 | live_runtime | All checks pass; every `plugin.name: ksops` Application (13 today) Synced/Healthy at the tested revision | `docs/evidence/unit-15/live-verification-<UTC>.md` | New `main` revision touching the overlay or `.sops.yaml`; new repo-server image digest; new target | `PENDING` |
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

D1 to D2, D7: before merge, revert the PR; after merge, append a superseding record, because committed evidence is append-only. D8: revert the allowlist or manifest commit. D4 option C: revert the re-key commit. D6: the Secret manifests carry
`Prune=false` from the start; remove the manifests (the Secrets stay), then
re-apply the previous values directly only if needed, recorded as an emergency
mutation with reason, scope, blast radius and expiry (CLAUDE.md section 4).
Both Applications have `prune: true` and `selfHeal: true`, so never re-apply
directly while the manifests are still in Git.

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
| Recovery key custody: a recovery key was written to a USB that later could not be read, and replacement was deferred by the owner on 2026-09-20. On 2026-10-08 the owner stated both keys are in Bitwarden (`DOCUMENTED`, unverified). If Bitwarden is cloud-synced with one holder (`ASSUMED`), that is against `sops-age.md` section 4.5 (offline, dual control), and both keys in one vault is a common-mode failure. Whether the key works is `UNKNOWN` | High | The cluster key still decrypts everything; the cluster key file is on one operator workstation and, per the owner, in Bitwarden | Repository owner | Owner to set; proposed 2026-11-08 | D4 and D5 (recovery) |
| The cluster key has a single human holder (workstation, and per the owner a Bitwarden note, unverified); losing the cluster and that holder loses all secrets | High | Cluster copy delivered by the Ansible bootstrap | Repository owner | With D5 | D4 |
| `route53-credentials` and `grafana-admin-credentials` are still applied by hand | Medium | Both recorded `manual_only` in the register with a review date | Platform Engineering | With D6 | D6 (migration) |
| Running evidence is tied to a superseded revision | Medium | Argo status from 2026-10-06 shows Synced/Healthy | Platform Engineering | With D3 | D3 (live check) |
| A cluster rebuilt from Git does not restore decryption: `argocd_ksops_enabled` defaults to `false` and no tracked inventory sets it, so all 13 `ksops` Applications would fail to render until the operator enables the role (live enablement is `DOCUMENTED` in `docs/evidence/gates/gate-14/argocd-ordering-live-apply-2026-09-25.md`) | High | The live sidecar exists from an earlier run; the cluster key is held on the operator workstation | Platform Engineering | Proposed 2026-11-08; the repository owner confirms, or promotes it to a new deliverable | Deferred, outside this plan: a separate Ansible inventory change (D8 does not cover it) |
| Two `ksops` Applications (`temporal-workers`, `temporal-nats-workers`) are not in the verifier's allowlist, so invariant 4 fails and the static verifier reports 11 of 12 | High | None: both are on `main` and decrypt with the cluster key | Platform Engineering with an independent security reviewer | Owner to set | D8 |
| Decrypted manifests are held in Argo CD's Redis cache and repo-server API (accepted 2026-09-20, `sops-age.md` section 5) | Medium | Redis auth, no persistence, ClusterIP only, allowlisted clients | Platform Engineering | Review with D3 | D3 |
| No key rotation procedure exists | Medium | Keys are unrotated since 2026-09-20 | Platform Engineering | Specify after D5 | After D5 |
| `docs/security/secret-register.yml` says Argo CD cannot decrypt SOPS yet, which is now false and is the stated reason for two `manual_only` Secrets | Low | Register entries carry a review date | Platform Engineering | With D6 | D6 |
| `scripts/test-sops-age.py` was not rerun in this environment | Low | Last pass 2026-09-20 at the pinned digests | Platform Engineering | With D3 | D3 (live check) |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/unit-15/static-reverification-2026-10-08.md` (checks 1 to 3) | D2, EG2 | 1.0.0 | `static` | `e5b21755315685ae59b9872d3a8eb1991fe6da53` | N/A | N/A (repository only) | 2026-10-08T20:30Z to 20:50Z | Claude Code session (builder) | Recipient scan (script embedded in the evidence file); `git grep`; `lint-ksops-overlay.py`; `lint-secret-register.py` | Immutable by append-only path | Life of the repository | `PASS` | The builder's summaries of printed results; raw output was not saved. Proves nothing about the cluster or the recovery key |
| `docs/evidence/unit-15/static-reverification-2026-10-08.md` (check 4) | D2, EG2, EG8 | 1.0.0 | `static` | `9d86f0cb295fd289764e3d7b3e5afeb8c433a742` (reproduced by the Tier 2 reviewers at `c92030e43de7616d9e6720729c10069aa70794d9` and at `be9ec836e734730403fc213a9929b8768f47ff28`) | N/A | N/A (repository only) | About 2026-10-08T21:05Z | Claude Code session (builder); reproduced by Tier 2 reviewers | `verify-sops-age.py` static; `pytest tests/test_verify_sops_age.py` | Immutable by append-only path | Life of the repository | `FAIL` | 11 of 12 checks pass and one test fails; owned by D8 and EG8. Summaries, not saved raw output |
| `docs/evidence/unit-15/live-verification.md` (2026-09-21) | EG3 (superseded by D3) | Predates this plan | `live_runtime` | `f6e3f7be8775afd1240e7d116272c8b092e02aa1` | None recorded in this file (the Argo CD digest `sha256:dd3f47d5...` is in `step1-baseline.txt` and `sops-age.md` section 3) | Node names only; no kube-system UID recorded | 2026-09-21T01:44Z | `verify-sops-age.py` run; operator identity not recorded in the file | `verify-sops-age.py` | Immutable by append-only path | Life of the repository | `PASS` | Revision has changed; weak target identity; counts only as history |
| `docs/evidence/unit-1/20261006T125353Z/argocd-applications.json` | Preconditions | Predates this plan | `live_runtime` | `f17bd1f0339d984d9676534a6dfab16a7a1f4b1e` | N/A | `veridex-netcup` per its identity file | 2026-10-06T12:53Z | Operator | `capture-unit1-baseline.py` | `a92703a1738dc17b54bb68799f2be1655ccbaceebf060a34e4bdb73d50c7d8be` | Life of the repository | `PASS` | Shows Application state only, not workload readiness |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG2 `PASS` (checks 1 to 3 only); EG1, EG3, EG6, EG7, EG8 `PENDING`; EG4, EG5 `BLOCKED`
- Required capability maturity: not met (per capability in section 7; unit-level effective maturity is the lowest, `Specified`, required `Verified`)
- Rollback viability: documented in section 14; not yet exercised
- Residual-risk authorization: Pending (repository owner)
- Evidence Manifest: incomplete
- Readiness: `BLOCKED`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet created
