# O10 network-policy deferral: security model

Ordering decision O10 (`docs/evidence/gate-ledger.md`) lets Gate 14 run
workloads in four Wave 6 namespaces before Gate 33 authorizes network
enforcement:

- `cnpg-system`
- `veridex-database`
- `veridex-messaging`
- `veridex-derived`

The guarantee O10 depends on is that **no network policy takes effect on
those namespaces while O10 is active**. On Cilium any policy that selects an
endpoint, including an allow, enforces default-deny for that direction, so
"no policy" is the only non-enforcing state.

This document states, without overstatement, which control provides that
guarantee and what each one does *not* prove.

## The layers

| Layer | What it is | What it does | What it does not do |
|---|---|---|---|
| **1. Review (prevention through Git)** | CODEOWNERS plus required code-owner review on the paths below | Stops a change that weakens the guard, or adds a policy, from reaching `main` without a named reviewer | Nothing against a change made directly on the cluster. **Not yet in place**; see Gate 14 closure prerequisites below. |
| **2. Admission guard (runtime prevention)** | `kubernetes/cluster/policies/o10-network-policy-deferral.yaml`: three ValidatingAdmissionPolicies, `failurePolicy: Fail`, binding action `Deny` | Runs in the API server on the final object, however it was produced (Argo CD, a List, a generator, server-side apply, patch, an operator, or a person) | Nothing against an actor who can alter or delete the guard itself, or change Argo CD's configuration. See *Residual risk*. |
| **3. Live checks (detection)** | Acceptance checks G14-B9 (guard live and equal to Git) and G14-B10 (Argo CD global configuration cannot suppress guard drift), run on a schedule | Detect a guard that is missing, weakened or drifted, and Argo CD configuration that would hide drift | Prevent anything. They only report. |
| **CI check (early warning)** | `scripts/lint-wave6-network-deferral.py`, `scripts/lint-network-policy-api-inventory.py` and their tests | Catch mistakes in a pull request before review: a policy rendered into a covered namespace, a weakened, duplicated or unrendered guard, an unclassified policy-capable API, an expired O10 | **Prove what Argo CD will apply.** It is best effort: a static model of Argo CD rendering, and Argo CD has more ways to change what is applied than any such model covers. |

### The CI check is best effort

Four independent review rounds (2026-09-21, recorded in
`docs/evidence/gates/gate-14/build-status.md`, findings R1, Q1, T1, T2 and
U1–U3) each found a construct the CI model did not handle:

- kustomize generators
- List objects
- a same-name duplicate in another file
- escaped kinds
- Jsonnet
- malformed files
- Argo CD's global `argocd-cm`

Each gap was fixed, but the class is open-ended. **A green CI run is evidence
that no known construct was found. It is not proof that nothing Argo CD will
apply weakens the guard.** No layer here proves Argo CD's complete behaviour
from repository contents.

### The admission guard is the enforcement boundary

**Isolated evidence.** `scripts/test-o10-admission.py` runs the committed
guard on a throwaway API server at the cluster's pinned Kubernetes version,
using the pinned Cilium and network-policy-api CRDs. 47 cases, all as
expected:

- create and update in all four namespaces, by client-side apply, label,
  merge patch, JSON patch and server-side apply
- List submission
- a service account that RBAC allows, but admission denies
- annotation removal and name-label tampering
- every pod-targeting and malformed cluster-wide policy shape
- a separate phase that loosens the CRD schema so the admission rule alone
  is exercised
- host-only policies allowed; `longhorn-system` and `site` unaffected;
  deletion allowed

**Attack rounds.** Two independent rounds, 3 and 4, attacked the guard
directly and did not bypass it.

**Proof class.** This is `isolated`, not live. Live proof is G14-B9 after
deployment.

### Mandatory checks

| Check | Before merging PR 1 | After deployment, and on every scheduled run |
|---|---|---|
| **G14-B9** guard live and unchanged | Server-side dry run (`kubectl apply --dry-run=server`) of the guard file succeeds against the live API, proving the pinned API server accepts it. The guard cannot yet deny anything live, because merging PR 1 is what deploys it. | The three policies and bindings exist live with a `spec` equal to Git's, and `status.typeChecking` reports no warnings. A server-side dry-run NetworkPolicy in each of the four namespaces is denied by the guard. |
| **G14-B10** Argo CD cannot suppress guard drift or its reconciliation | The live `argocd/argocd-cm` meets the B10 rules below, for both key families: diff suppression (`ignoreDifferences`, `exclusions`, `inclusions`, `compareoptions`) and reconciliation-trigger suppression (`ignoreResourceUpdates`). | Same, plus: no `argocd.argoproj.io/*` annotation on the live guard objects, including `argocd.argoproj.io/ignore-resource-updates`; the rendering Application is `Synced` with automated sync and `selfHeal: true`. |

A FAIL of either check before merge blocks the merge. A FAIL after deployment
is an incident: O10's guarantee is not being provided.

#### B10 rules for `argocd-cm`

Argo CD has two separate families of settings that can hide a change to the
guard:

- **Diff settings** stop Argo CD reporting a difference.
- **`ignoreResourceUpdates`** stops a change to a watched field from
  triggering reconciliation, which delays or prevents self-heal. See Argo CD's
  "Reconcile Optimization" documentation.

B10 covers both. The guard kinds are `ValidatingAdmissionPolicy` and
`ValidatingAdmissionPolicyBinding` in `admissionregistration.k8s.io`. A rule
*covers* them when it names that group or kind, or applies to all kinds (the
`.all` key, or a `*` group or kind).

1. **Diff suppression.** No `resource.customizations.ignoreDifferences.*`,
   `resource.exclusions`, `resource.inclusions` or `resource.compareoptions`
   entry covers the guard kinds. An exclusion of the guard kinds, or an
   inclusion list that leaves them out, is a FAIL.
2. **Reconciliation-trigger suppression.** Inspect every
   `resource.customizations.ignoreResourceUpdates.<group>_<kind>` entry that
   names a guard kind, and the `.all` entry.
   - **Allowed** only if every `jsonPointers` path and every
     `jqPathExpressions` expression is limited to a non-authoritative runtime
     field: `/status` or below, `/metadata/resourceVersion`,
     `/metadata/generation`, or `/metadata/managedFields`.
   - **FAIL** if a covering rule can ignore:
     - `/spec` or anything below it;
     - `/metadata` as a whole, or any annotation or label (they carry Argo
       CD's own tracking and sync options);
     - the whole object (`/` or `.`);
     - anything through a JQ expression that is not a plain path to one of
       the allowed fields. An ambiguous or computed expression is a FAIL,
       not a judgement call.
3. **Per-object annotation.** No live guard object carries
   `argocd.argoproj.io/ignore-resource-updates`, or any other
   `argocd.argoproj.io/*` annotation. The CI check refuses these annotations
   in Git as well.
4. **Every other `argocd-cm` key fails** until a reviewed rule covers it.
   `argocd-cm` also holds settings that change when and how Argo CD
   reconciles, for example:
   - `timeout.reconciliation` and `timeout.hard.reconciliation`
   - `application.instanceLabelKey`, which sets how Argo CD tracks the
     resources it owns

   A key B10 does not model is a FAIL, not a pass (focused review V1).
   `resource.customizations.knownTypeFields.*` covering the guard kinds is a
   FAIL, because it changes how their diff is computed. Health, action and
   Lua-library customizations are not drift settings and are allowed.
   JSON pointers are checked token by token: empty, `.` and `..` tokens
   fail.

**Not covered by B10: `argocd-cmd-params-cm`.** The application
controller's self-heal timing (for example
`controller.self.heal.timeout.seconds`) lives in that ConfigMap, not in
`argocd-cm`. A very long self-heal backoff there would delay self-heal
without changing anything B10 reads. It is recorded here as a gap and is
not yet a B10 criterion.

**Observed 2026-09-22 (read-only).**

- **ALLOWED:** `resource.customizations.ignoreResourceUpdates.all` with
  `jsonPointers: [/status]`. It covers the guard kinds, but only their
  `status`. The guard's enforcement lives in `spec` and the binding's `spec`,
  so a missed status update cannot hide a weakened guard. It is also
  upstream Argo CD's default.
- **Do not cover the guard kinds:** the other seven `ignoreResourceUpdates`
  entries. They name ConfigMap, Endpoints, ReplicaSet, Application, Rollout,
  HorizontalPodAutoscaler and EndpointSlice.
- **Does not cover the guard kinds:** `resource.exclusions`. It names core
  `Endpoints`/`EndpointSlice`, `Lease`, the authn/authz review kinds,
  `CertificateSigningRequest`, cert-manager `CertificateRequest`, Cilium
  identity and endpoint kinds, and Kyverno report kinds. It has no
  `admissionregistration.k8s.io` and no `*`.
- **Absent:** no `ignoreDifferences`, `inclusions` or `compareoptions`.
- **Unmanaged:** the config map carries no Argo CD tracking annotation.

## Gate 14 closure prerequisites

These are required for Gate 14 to close. They are not recommendations.

### P1. Scheduled drift check

G14-B9 and G14-B10 run on a schedule while O10 is active. The acceptance
evidence must identify all of these:

- **Where it runs:** the host, namespace or runner, and why that location
  is independent of what it checks.
- **How it authenticates read-only:** the identity, its permissions, and
  proof that it cannot write, for example a denied write attempt recorded in
  the evidence.
- **Where it alerts:** the alert destination, and a recorded test alert
  that reached it.
- **How a missed or failed run is detected:** a dead-man signal, such as an
  alert when no successful run has reported within the expected interval,
  plus a recorded test of that missed-run alert.

This is separately authorized work. It is not built by PR 1.

### P2. Enforceable review requirement

CODEOWNERS plus required code-owner review on `main` for:

- `kubernetes/cluster/policies/`
- `gitops/`
- `scripts/lint-wave6-network-deferral.py`,
  `scripts/lint-network-policy-api-inventory.py`, and
  `tests/test_wave6_network_deferral.py`,
  `tests/test_network_policy_api_inventory.py`
- `docs/security/network-policy-api-inventory.yaml`
- any Argo CD configuration that can change reconciliation behaviour.
  Today that is `ansible/roles/argocd-bootstrap/`, which installs Argo CD.
  `argocd-cm` is not managed from Git, and the CI check refuses to render
  one.

This is a repository-governance change, kept separate from PR 1.

- **Benefit:** a Git change that weakens the guard needs a named reviewer.
- **Cost:** it affects every future pull request on those paths, and
  emergency work then needs a defined bypass. The bypass should be the
  existing emergency-access process
  (`docs/security/emergency-access.md`), recorded and time-bound.

## Residual risk

An actor with enough privilege can still defeat O10:

- **Delete or alter the live guard.** Anyone who can write
  `admissionregistration.k8s.io` objects can do this, including Argo CD's
  controller, the break-glass identity, and anyone with k3s's built-in admin
  certificate. Argo CD's self-heal restores the guard from Git.
  - *Mitigated by:* restricted administrative access (default kubectl is
    read-only, `docs/security/kubectl-access.md`; the break-glass kubeconfig
    is held separately) and detection by the scheduled G14-B9.
- **Change Argo CD's configuration** so that drift is ignored or the guard is
  not reconciled: edit `argocd-cm` directly, disable self-heal, or add a
  sync window.
  - *Mitigated by:* restricted access and detection by the scheduled
    G14-B10.
- **A mutating admission mechanism.** `MutatingAdmissionPolicy` and its
  binding are served on this cluster (read 2026-09-22).
  `MutatingWebhookConfiguration` is also available.
  - *How mutation interacts with the guard:* mutating admission runs before
    validating admission, so the guard evaluates the object as mutated.
    That supports O10. A mutation cannot carry a denied policy past the
    guard, because the guard judges the final object.
  - *What stays at risk:* a privileged mutation policy is still a broad,
    cluster-wide security control. It can change any object it matches,
    including workloads in the four namespaces, and it is not an O10
    control.
  - *Repository evidence only* (not yet read live):
    `gitops/projects/veridex.yaml`'s `clusterResourceWhitelist` does not
    list `MutatingAdmissionPolicy` or `MutatingAdmissionPolicyBinding`, so
    Argo CD under that project should refuse to create them. It **does**
    list `MutatingWebhookConfiguration`, justified for cert-manager's
    webhook, whose rules were checked at v1.21.2 to cover only cert-manager
    resources.
  - *To be verified live:* the AppProject whitelist, recorded as part of B8.
  - *Mitigated by:* the AppProject whitelist, restricted administrative
    access, and inventory classification.
  - Neither webhook kind matches the inventory's keyword pattern, so a new
    webhook would not be flagged by the inventory check.
- **Write to etcd directly, or bypass admission.** This is outside what any
  admission control can stop.
  - *Mitigated by:* host access controls (Gates 1 and 3).
- **Steering APIs** classified in
  `docs/security/network-policy-api-inventory.yaml` (Envoy config, local
  redirect, egress gateway) and the Cilium agent configuration lever
  (`CiliumNodeConfig`, `cilium-config` `enable-policy`) are not denied by the
  guard.
  - *Mitigated by:* live check G14-B8, which requires their features off and
    no such object targeting the four namespaces.

Between runs of the scheduled check, a privileged change is undetected for up
to one interval. Choosing the interval is part of P1.

## Ending O10

O10 ends when Gate 33 closes, or when an appended ledger row closes it. It
expires `2026-10-31T23:59:59Z`. After that, CI fails until a row renews or
closes it. When O10 ends:

- the guard is removed in a reviewed change;
- the declared policies move under an Application's source path;
- the scheduled check is retired.
