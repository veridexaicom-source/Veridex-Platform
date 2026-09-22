```yaml
gate: 14
check: post-deploy verification of PR #144 (G14-B10 and read-only status checks)
captured_utc: 2026-09-22T15:55Z (detection); 2026-09-22T16:37Z (resolution verified)
repo_commit: 60211296e5bc61569ec05431a5a8daab1649b9fa (deployed); 0e87665bc560fd58f4690830bc92612859d6c0d7 (fix)
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443, scripts/start-netcup-kube-tunnel.ps1)
captured_by: agent, default read-only identity system:serviceaccount:veridex-access:veridex-operator
proof_class: live (read-only)
result: INCIDENT, RESOLVED
```

# Post-deploy incident, 2026-09-22: `wave6-safeguards` failed to sync

## Summary

- **What failed:** merging PR #144 deployed Gate 14 PR 1. Everything reconciled except the `wave6-safeguards` Application.
- **Cause:** its four empty `workload-baseline` Roles were denied by the pre-existing admission policy `veridex-deny-wildcard-roles`. The policy's CEL expression errors on a Role whose `rules` is null, and `failurePolicy: Fail` turns the error into a denial.
- **Why it was not caught:**
  - PR #144's own *Before merge* list required a server-side dry run of every object ("the RBAC admission guard admitting the empty Roles").
  - The owner decided to merge without it, having been told explicitly that P2, a passing G14-B10 and the dry runs were all missing.
  - The dry run would have caught this failure.
- **Resolution:** PR #146 made the expression null-safe and added an isolated regression test. The failed sync then completed.
- **Impact:** low. The missing Roles would have granted nothing, and their RoleBindings pointed at absent Roles, which also grants nothing. The O10 admission guard, namespaces, quotas and limits were live throughout.

## Timeline (UTC, 2026-09-22)

| Time | Event | Evidence |
|---|---|---|
| ~15:40 | Owner instructs "merge". The agent reports the unmet pre-merge conditions and recommends against. The owner repeats the instruction | Session record |
| 15:44:58 | PR #144 merged, commit `60211296` | GitHub |
| 15:47:54 | `wave6-safeguards` automated sync starts | Argo CD `operationState.startedAt` |
| 15:48:06 | The four Wave 6 namespaces are created (PSA `restricted` v1.36, `deferred-O10`) | Namespace `creationTimestamp` |
| 15:53:08 | Sync `Failed` after 5 retries; the Application stays `OutOfSync` | Argo CD `operationState` |
| ~15:55 | Detected by the read-only post-deploy check; reported as an incident | This record |
| 16:34:22 | PR #146 merged, commit `0e87665b` | GitHub |
| 16:36:38 | `cluster-policies` and `wave6-safeguards` Synced/Healthy/Succeeded at `0e87665`, after one retry | Argo CD |

## Root cause

`VERIFIED` against the pinned k3s v1.36.4 in the isolated test.

- **The object:** the manifests declare `rules: []`. Argo CD applies Roles with `kubectl auth reconcile`, which sends `rules: null`. The API server also presents an omitted `rules` as null (test case R04).
- **The expression:** `!has(object.rules) || object.rules.all(...)`. `has()` is true for a present-but-null field, and `.all()` on null is an evaluation error: "got 'types.Null', expected iterable type".
- **The verdict:** `failurePolicy: Fail` makes the evaluation error a denial.
- **The message (live, `VERIFIED`):** `roles.rbac.authorization.k8s.io "workload-baseline" is forbidden: ValidatingAdmissionPolicy 'veridex-deny-wildcard-roles' ... resulted in error: got 'types.Null', expected iterable type (retried 5 times)`.
- **Why it did not recover by itself:** after its retries are exhausted, Argo CD does not start a new sync to the same revision. Only a new commit could recover it.

## Contributing factor

The pre-merge server-side dry run was skipped by owner decision. The same failure mode, a guard object being denied, was listed in the PR as a merge prerequisite (*Before merge*, item 3).

## Resolution (PR #146)

- **Change:** `kubernetes/cluster/policies/rbac-guard.yaml` now also accepts `type(object.rules) == null_type`. A null list holds no wildcard, so the policy denies exactly what it denied before.
  - The shorter `object.rules == null` behaves correctly but fails type checking on the pinned API server ("no matching overload"), so it was rejected.
- **Test:** `scripts/test-rbac-guard-admission.py` runs as a CI job against isolated k3s pinned by digest.
  - It replays the policy as deployed at `60211296` and fails unless the incident still reproduces.
  - It asserts that a second apply of the policy is a no-op and that there are no type-check warnings.
  - 22 cases cover empty Roles by every client path, including the repository's own wave6 Roles through `kubectl auth reconcile`. Every wildcard variant and every privileged or cross-namespace RoleBinding is still denied.
  - Results: 28/28 on the fixed policy; 24/28 on the unfixed policy, where exactly the four empty-Role cases fail.
- **Review:** one independent read-only review found no HIGH or MEDIUM findings.
- **No manual cluster mutation** was made. The fix went through Git and Argo CD.

## Verification after the fix (read-only, 16:37Z)

- All 13 Argo CD Applications are Synced/Healthy/Succeeded.
- The four `workload-baseline` Roles exist, each with its RoleBinding.
- The live `veridex-deny-wildcard-roles` equals Git (expression, failurePolicy, message, match rules). The API server added only its default `scope: '*'`. Generation 2 is observed, with no type-check warnings.
- *Not explained:* `root` still reported revision `6021129` while the other Applications reported `0e87665`. It was Synced/Healthy, and #146 changed nothing it renders. The reason is `UNKNOWN`.

## What this does not show

- **G14-B9 in full** (a server-side dry run of the guard with a create-capable identity) has not been run.
- **G14-B10 is still `FAIL`.** P1's alert-delivery evidence does not exist.
- **P2** (required code-owner review) is not in place.
- **Other has()-on-null patterns:** whether other policies share this pattern on a field that can be null was not surveyed beyond `rbac-guard.yaml`. The RoleBinding `subjects` check in that file is unaffected, because `subjects` is `omitempty` in the RBAC API type.

## Follow-ups

1. Treat the pre-merge server-side dry run as a hard gate for any PR that adds objects governed by an admission policy. Skipping it is an owner decision recorded as such, as here.
2. ~~Survey the other admission policies for `has(x) || x.all(...)` on a field without `omitempty`.~~ **Done 2026-09-22: no other exposure found.**

   Every `has()`-guarded field in `kubernetes/cluster/policies/` was submitted as an explicit `null` against the pinned k3s v1.36.4, with the committed policies applied (`VERIFIED`, isolated):

   | Field | Result |
   |---|---|
   | `Pod.spec.containers` | Rejected by validation before admission ("Required value") |
   | `Pod.spec.initContainers`, `.ephemeralContainers`, container `.ports` | Admitted, no evaluation error |
   | `CiliumClusterwideNetworkPolicy.spec` / `.specs` | Rejected by the CRD schema ("spec or specs must be provided") |
   | `PersistentVolume.spec.hostPath` / `.local` | Admitted, no evaluation error |
   | `Role.rules` | Admitted (the fixed case) |

   The rule that explains all of it: a null value reaches a policy only when the field's Go API type has no `omitempty` **and** an empty value is valid. `Role.rules` is the only guarded field that meets both. Elsewhere the API server normalises null to absent, so `has()` is false, or rejects the object before the policy runs.
3. The remaining Gate 14 prerequisites are unchanged by this incident. G14-B9 has since passed (`b9-2026-09-22.md`); P1 and P2 are recorded as blocked (`docs/security/p1-scheduled-drift-check.md`, `docs/security/p2-code-owner-review.md`).
