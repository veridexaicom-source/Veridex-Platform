# Argo CD app-of-apps ordering

**State (2026-09-25): live.** Proven on an isolated clean rebuild
(2026-09-24) and applied to the cluster (2026-09-25,
`docs/evidence/gates/gate-14/argocd-ordering-live-apply-2026-09-25.md`). It
addresses the remediation finding "App-of-apps sync waves do not order
Application contents" (`docs/security/open-remediation-register.md`).

## The problem

The `root` Application creates every child Application in sync waves
(`namespaces` and `cluster-policies` in wave 0, `wave6-safeguards` in wave 1,
and so on). Argo CD moves to the next wave only when the resources of the
current wave are Healthy. An Application object has no health of its own in
Argo CD 3.5.3, so it counts as Healthy the moment it exists. The waves
therefore order the Application objects, not what those Applications
create.

`VERIFIED` on 2026-09-22 (G14-E1): the StorageClass landed before the
namespaces, and the namespaced quotas and LimitRanges were applied only on
Argo CD's retry. On a clean rebuild, a slow wave 0 could exhaust the retries
and leave `wave6-safeguards` Failed on that revision. Workloads could then
start without quotas or LimitRanges, which breaks the O10 invariant.

## The fix

A health rule for `argoproj.io/Application` in `argocd-cm`
(`ansible/roles/argocd-bootstrap/files/application-health.lua`). A child
Application counts as Healthy only when it is **Synced**, **Healthy** and
**not running a sync operation**. In every other state it reports
**Progressing**, so the root waits.

`VERIFIED` in Argo CD 3.5.3's sync code
(`gitops-engine/pkg/sync/sync_context.go`): a running task in a multi-wave
sync stays running until its health is Healthy (then the wave completes)
or Degraded (then the sync fails). Anything else keeps the root waiting.

The rule never reports Degraded. A Degraded child makes the root **wait**,
not fail. A failed root sync spends its retries and then stays Failed on that
revision until the next commit. A wait ends by itself once the child
recovers, for example after a CloudNativePG switchover, which Argo CD briefly
shows as Degraded.

### Owning layer

The Ansible layer, in the `argocd-bootstrap` role. `argocd-cm` is not in
Git: it comes from the pinned install manifest, and the role already
overlays `argocd-rbac-cm` the same way. The role applies one key with its
own server-side-apply field manager (`veridex-app-health`), so it never
takes or removes a field the install manifest set. The role runs a
`kubectl diff` first, so a rerun changes nothing.

### Effect on G14-B10

None. `scripts/check-o10-argocd-config.py` already treats
`resource.customizations.health.*` as a health setting, not a drift or
reconciliation setting (test `test_health_customization_is_not_a_drift_setting`).

## Trade-offs

- **A stuck child holds the root.** While a child in wave N is not
  Synced + Healthy, the root's sync stays open. `VERIFIED` in isolation
  (`docs/evidence/gates/gate-14/argocd-ordering-isolated-proof-2026-09-24.md`,
  scenario held): until it closes, the root starts no new sync, so it
  applies no new Application and no edit to an existing one. Children keep
  reconciling their own contents as before.
  - The cause is already alerted: `ArgoAppDegraded` (P1, 5 min) or
    `ArgoAppReconciliationStale` (P2, 30 min) fires for that child.
  - There is no sync timeout: the owner has not authorized
    `controller.sync.timeout.seconds`.
- **The root's health changes meaning.** It shows Progressing while any
  child is not Synced + Healthy. Before, it was always Healthy.
  `VERIFIED`: no script or alert in the repository reads the root's health.
- It applies to every Application, including any future
  app-of-apps.

## Unsticking a held root

1. Fix the child named in the root's status message. The root then
   continues by itself.
2. If the child cannot be fixed in time, end the root's operation with
   `argocd app terminate-op root` (`DOCUMENTED`, Argo CD CLI). This is
   an emergency action under `AGENTS.md` §4, performed by the owner (rule (1)),
   and it needs a record.

## Rollback

Set `argocd_app_health_ordering: false` and run the `argocd-bootstrap`
play. The same field manager then applies no key, and server-side apply
removes it. The rollback render was checked with Ansible 2.20.1.

## Validation

| Stage | What | State |
| --- | --- | --- |
| Static | The rule, run by Argo CD 3.5.3's own health code (`argocd admin settings resource-overrides health`) on 16 child states, plus a self-test that fails if the rule is not applied. CI job `argocd-app-health`, CLI pinned by the role's sha256. | Passing |
| Static | The role's render task, run by Ansible 2.20.1 for both states: the key is byte-identical to the file apart from the lookup's stripped trailing newline, the rollback render has no key, and a rerun reports no change. Playbook syntax check passes. | Passing (local) |
| Isolated | A clean rebuild on a throwaway cluster: Argo CD 3.5.3 with this rule and a copy of the root's waves. `wave6-safeguards` must be created only after `namespaces` is Synced + Healthy, with no retry needed. Harness `scripts/test-argocd-app-ordering-isolated.py` (control without the rule, rule, held). | **Passing** 2026-09-24, Tier 0 (`docs/evidence/gates/gate-14/argocd-ordering-isolated-proof-2026-09-24.md`) |
| Live | Apply with the `argocd-bootstrap` play, then read `argocd-cm` back and compare it with Git. | **Passing** 2026-09-25, Tier 0 (`docs/evidence/gates/gate-14/argocd-ordering-live-apply-2026-09-25.md`) |
