# Gate 32 closure — namespace operationalization

Status: **PASS / VERIFIED**

Closed: 2026-09-19 UTC  
Plan revision: `f3a94c6` (Gate 32 introduced at `64d80e6`)  
Tested repository revision: `758bbab0524f57146fcef07ca15a429294ae01d6`  
Target: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`; veridex-policy-test UID `75acbe48-0c4c-4c75-8e5a-098802ca82bf`

## Result

Gate 32 passes EG109–EG118. The namespace and workload-placement contracts are fail-closed and covered by adversarial tests. Active and planned namespace sources are separated; only active namespaces are reconciled. Namespace deletion is protected, AppProject destinations are exact, the default AppProject is disabled, and the policy-test namespace has restricted Pod Security, quota, LimitRange, tokenless identities and deny-by-default networking.

Authorized server-side dry-run admitted every Gate 32 manifest. All nine Argo CD Applications were `Synced` and `Healthy` at the tested revision, all five nodes were `Ready`, all desired active controllers were available, and all selected Services had ready EndpointSlices. Two independent policy-test runs passed permitted-flow and denied-flow assertions, retained Hubble `FORWARDED` and `POLICY_DENIED` observations, passed four negative admission tests, and left no labeled test residue.

## Evidence

- Build and exit-check mapping: `build-status.md`
- Immutable runtime package: `runtime/20260919T234612Z/`
- Context, Argo and focused runtime state: `00-context.txt`–`02-running.txt`
- Server-side admission: `03-server-dry-run.txt`
- Cluster-wide nodes, Argo, controllers, Services and EndpointSlices: `04-cluster-wide.txt`
- Negative admission tests: `10-wildcard-role.txt`–`13-quota.txt`
- Two functional runs and Hubble captures: `20-run-*.txt`, `21-hubble-*.json`
- Cleanup and post-run baseline: `22-cleanup-*.txt`, `30-baseline-after.yaml`
- Integrity manifest: `SHA256SUMS.txt`

The evidence package was scanned for secret-like material. The only token-string matches were non-secret `automountServiceAccountToken` field names. All recorded SHA-256 hashes validate.

## Scope statement

“Running” applies to the desired active namespace/workload set. Planned namespaces are intentionally absent from the active Argo source and are not misrepresented as deployed. Promotion remains a later gate-controlled action.

## Rollback

Do not delete an active Namespace as rollback. Revert the Git change through the reviewed GitOps path; after workloads or data exist, use the guarded namespace decommission procedure with explicit authorization and an empty-resource proof.