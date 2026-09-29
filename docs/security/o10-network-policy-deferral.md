# O10 network-policy deferral: security model

> **Retired 2026-09-28 (ordering decision O19).** O10 ended when Gate 33 closed, and O19
> removed the controls this document describes: the O10 admission guard, the scheduled
> drift check and its alerts, the expiry workflow and the `deferred-O10` annotations.
> Kept as the record of how O10 was enforced. The archived guard is
> `tests/fixtures/o10-guard-2026-09-28.yaml`.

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
| **1. Review (prevention through Git)** | CODEOWNERS plus required code-owner review on the paths below | Stops a change that weakens the guard, or adds a policy, from reaching `main` without a named reviewer | Nothing against a change made directly on the cluster. **Not yet in place**, and deferred under ordering decision O14 (one human builder; until a second trusted human joins or 2027-03-31); see Gate 14 closure prerequisites below. |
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

5. **Self-heal timing in `argocd-cmd-params-cm`.** The application
   controller reads its self-heal timing and processor counts from this
   ConfigMap, not from `argocd-cm`. Semantics are `VERIFIED` from Argo CD
   v3.5.3, the version `roles/argocd-bootstrap` pins; a test fails if that
   pin moves.

   **Settings evaluated:**

   | Setting | Default | What `0` means |
   |---|---|---|
   | `controller.self.heal.timeout.seconds` | 0 | no wait |
   | `controller.self.heal.backoff.timeout.seconds` | 2 | backoff off; the fixed timeout applies |
   | `controller.self.heal.backoff.factor` | 3 | constant delay |
   | `controller.self.heal.backoff.cap.seconds` | 300 | **no cap** |
   | `controller.status.processors` | 20 | apps are never reconciled |
   | `controller.operation.processors` | 10 | no sync or self-heal runs |
   | `controller.sync.timeout.seconds` | 0 | **no operation timeout**: a stalled sync is never terminated and blocks every later operation, self-heal included |

   `controller.self.heal.backoff.cooldown.seconds` is deprecated and has no
   effect in v3.5.3, so it is noted, not failed.

   **How a missing ConfigMap or key is treated.** Each key is wired with
   `configMapKeyRef optional: true`, so a missing ConfigMap or key means the
   default. On a malformed or out-of-range value Argo CD falls back to the
   default, logs a warning and does not reject the write. B10 still FAILs
   such a value, because it indicates a mistake or tampering.

   **With backoff on**, attempt *n* waits `backoff × factor^(n−1)`. The cap
   applies after each step, so the **first delay is never capped**.

   **Bounds.** B10 fails on any of these:
   - a malformed, negative or non-integer value;
   - the fixed self-heal timeout above the objective while backoff is off
     (it is inert, and not bounded, while backoff is on);
   - the initial backoff above the objective;
   - a factor above 10;
   - a cap above the objective;
   - a cap of `0` when the factor is above 1 (unbounded);
   - zero status or operation processors;
   - a worst-case self-heal wait above the objective. It is computed by
     emulating Kubernetes `wait.Backoff` with Go's int64 nanosecond
     duration, where overflow counts as unbounded. `SelfHealAttemptsCount`
     carries forward across drift episodes, so the wait converges to the
     cap; the cap is the right worst case.

   A sync timeout of `0` (the upstream default) is **not** a failure by
   itself under O11. It means a stalled operation is never terminated, which
   B10-A models as scenario S.

   Unrelated `argocd-cmd-params-cm` keys are not failed.

#### The objective (decision O11, 2026-09-22)

> Within 600 seconds of unauthorized O10 guard drift, either the guard is
> automatically restored and verified, or a high-severity actionable
> incident alert is successfully delivered. An alert does not authorize
> continued deployment or make the missing guard acceptable; the affected
> rollout stops until protection is restored and verified.

It supplements O10 (`docs/evidence/gate-ledger.md`, row O11) and replaces
the earlier restoration-only reading. **No mechanism for meeting it is
approved**, including any value of `controller.sync.timeout.seconds`.

**An actionable alert** includes:
- the affected guard object and the detected difference;
- the cluster identity;
- the detection timestamp and elapsed time;
- the current Argo CD ownership and sync state;
- a link or reference to the recovery runbook;
- delivery to a monitored destination;
- tested missed-run detection;
- evidence that **delivery**, not merely generation, completed within
  600 s.

#### B10-A: guard recovery

B10-A is computed for the guard-owning Application only
(`scripts/check-o10-argocd-config.py --guard-application --appproject`). The
Argo CD v3.5.3 behaviour it rests on is `VERIFIED` from source.

**Preconditions.** Any of these FAILs B10:
- automated sync absent, or `automated.enabled: false`;
- self-heal off;
- any Application `ignoreDifferences`;
- any deny window, or any allow window, on the Application's AppProject;
- system-level suppression (the rules above).

**Scenarios:**

| Scenario | What happens | Bound with observed settings |
|---|---|---|
| D1: guard deleted or changed, watch event seen | The self-heal sync starts after its backoff | sync starts ≤ 300 s. **Not verified**: only a live G14-B9 run (P1) verifies restoration. |
| D2: as D1, watch event missed | Periodic reconciliation (`timeout.reconciliation`, default **120 s**, plus up to `timeout.reconciliation.jitter`, default 60 s; `0` disables it), then self-heal | sync starts ≤ 480 s. **Not verified.** |
| F: the restoring apply fails (API, admission, missing dependency) | The operation retries: per `spec.syncPolicy.retry`, or, when none is set, with the **built-in auto-sync default** `RetryStrategy{Limit: 5}` and 5 s ×2 backoff (`appcontroller.go` `autoSync`). Retry *k* waits `min(d × f^k, max)`. After the last retry, auto-sync **never starts a new sync to the same revision**, and self-heal does not override that. | **Not guaranteed.** The live guard Application sets no retry policy, so the built-in 5 retries apply: 10, 20, 40, 80, 160 s (310 s). It is restored only if the failure clears within them. |
| S: an operation is already running or stalled | Blocks self-heal. `controller.sync.timeout.seconds: 0` never terminates it. | **Not bounded** (sync timeout 0) |

So scenarios F and S can only meet the objective through the **alert
branch**. D1 and D2 bound when the restoring sync *starts*; the objective
requires restoration to be *verified*, which only P1's live G14-B9 run
does.

- **Sync windows** apply when they match the Application in the way Argo
  CD's `SyncWindows.Matches` does: by application, cluster or namespace
  globs, OR-ed, or AND-ed with `andOperator`. A window that sets none of
  them matches nothing.
- **Fail closed:** an Application or AppProject rendered from outside
  `gitops/` fails the check.
- **Capability ordering:** the ordering check applies to the Application
  that renders the AppProject as well. Whether widening a project and
  using the new permission within one sync is race-free is `UNKNOWN` (not
  checked against Argo CD source), so that case is refused too. The alert branch is satisfied only by P1 evidence showing
delivery within 600 s, a high or critical severity, a monitored
destination, every actionable field above, and a passed missed-run test.
Until that evidence exists, B10 FAILs with:

> The 600-second guard recovery-or-alert objective is not yet demonstrated end to end.

#### B10-B: global timeout safety

B10-B stays **open** until all four inputs exist:
- the `cert-manager` 391 s root cause;
- CNPG measurements M1–M4;
- legitimate hook and wave durations;
- an Application retry-policy inventory.

A **nonzero** global sync timeout FAILs B10 while B10-B is open, because a
global timeout affects every Application.

#### Ordering: widen an AppProject, then use it

`scripts/lint-appproject-capability-ordering.py` runs in CI against the PR
base. It FAILs a change that both expands an AppProject (a whitelist entry,
destination or source repository) and introduces a resource depending on
that expansion through another Application.

- **The required pattern:** two staged deployments. The permission goes
  first and is verified live; the dependent resource follows in a later
  change.
- **No exception path exists.** A comment, an annotation or an ordinary
  sync wave does not count. An exception needs a reviewed change to the
  check, adding an enforceable and tested orchestration mechanism.
- **Replayed against the 2026-09-17 incident** (`d34e943`), the check
  refuses it.

**Live status.**
- The live `argocd-cmd-params-cm` has not been read.
- The guard Application fixture is the live `cluster-policies` Application
  read 2026-09-22.
- The AppProject input used in tests is the repository file, not a live
  read.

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
  binding are served on this cluster (read 2026-09-22), and so are
  `MutatingWebhookConfiguration` and `ValidatingWebhookConfiguration`. All
  four are classified `admission-control` in the inventory.
  - *Webhooks:* mutating webhooks also run before validating admission, and
    validation sees the resulting object, which supports the guard. A
    privileged webhook of either kind can still change admission behaviour
    broadly. A validating webhook with `failurePolicy: Fail` that is down
    can even block the guard's own reconciliation.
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
  - Neither webhook kind matches the inventory's keyword pattern. Both are
    therefore classified explicitly, and a test requires each to appear
    exactly once.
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
