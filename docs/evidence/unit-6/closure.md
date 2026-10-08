# Unit 6 (RBAC and service accounts): closure

**Closed:** 2026-10-08, on the repository owner's instruction ("systematically close all units").
**Repository revision checked:** `origin/main` `f23c51c`. **Target:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (context `veridex-netcup`), read-only observation 2026-10-08.
**Rule applied:** plan crosswalk section 8: a unit is verified when the gate that owns it has closed, or its own section 3 evidence exists.
**Evidence:** gate 34 namespace verification (`docs/evidence/gates/gate-34/verification-closure-2026-09-19.md`, two consecutive PASS runs; **gate 34 has no row in the gate ledger**), gate 10 EG52 (Argo CD RBAC matrix), and the checks below. The crosswalk calls gate 34 only a partial match, so the unit's own evidence is added here.

## Checks run (2026-10-08, read-only)

- `pwsh scripts/audit-namespace-rbac.ps1`: **passed** (no wildcard rules, no non-`view` ClusterRole bindings, no cross-namespace subjects in data-classified namespaces). The inventory was kept only in the session scratchpad, not committed.
- Allowed: identity `veridex-access:veridex-operator`, `can-i list pods -n veridex-auth` = **yes**.
- Denied (adversarial): the same identity, `can-i` = **no** for `create pods -n veridex-auth`, `get secrets -n veridex-auth`, `create clusterrolebindings`, `patch applications.argoproj.io -n argocd`.
- Gate 34: native admission rejects wildcard Roles, privileged ClusterRole bindings and cross-namespace subjects (four negative admission tests passed).

Maturity: Specified, Coded, Declared, Reconciled, Running, Verified.

## Residual risks

1. The audit script covers only namespaces labelled `veridex.io/data-classification`. RBAC in `argocd`, `kube-system`, `longhorn-system`, `cert-manager` and `monitoring` is not audited here.
2. `can-i` is a policy query, not an attempted mutation.
3. Gate 34 is not in the ledger; adding a row is the owner's call.

## Evidence record

- Commit: `origin/main` `f23c51c`; this closure is on branch `docs/units-3-12-closure`.
- Target identity: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.
- Observed (UTC): 2026-10-08; the Hubble capture is stamped 18:40:58Z and the other live reads were taken in the same session.
- Result: Met.
- Failure path: the denied `can-i` checks and gate 34 negative admission tests above.
- Limitation: point-in-time read-only observation; see the residual risks above for what was not tested.

## Rollback

Revert the commit that added this file. Nothing in the cluster changes.
