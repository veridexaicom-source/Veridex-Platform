# Unit 5 (Namespaces and security labels): closure

**Closed:** 2026-10-08, on the repository owner's instruction ("systematically close all units").
**Repository revision checked:** `origin/main` `f23c51c`. **Target:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (context `veridex-netcup`), read-only observation 2026-10-08.
**Rule applied:** plan crosswalk section 8: a unit is verified when the gate that owns it has closed, or its own section 3 evidence exists.
**Owning gate:** 32 (Namespace operationalization), PASS 2026-09-19: `docs/evidence/gates/gate-32/closure.md` (EG109-EG118).

| Requirement | Result | Evidence |
|---|---|---|
| Deterministic namespace set | **Met** | Gate 32 map and fail-closed validator; unit 2 part 4. Live: 19 namespaces, all listed in `namespace-map.yaml` (`cilium-secrets` as a component namespace). |
| Pod Security `restricted` on application namespaces | **Met** | Live: `cnpg-system`, `veridex-auth`, `-database`, `-derived`, `-messaging`, `-object`, `-policy-test`, `-workers` all enforce `restricted`. |
| Quotas and LimitRanges | **Met** for those 8 | Live: one ResourceQuota and one LimitRange in each. |
| Forbidden names rejected | **Met** | Unit 2 closure adversarial test (`docintel` rejected). |
| Namespace deletion protected | **Met** | Gate 32 result. |

Maturity: Specified, Coded, Declared, Reconciled, Running, Verified.

## Residual risks

1. These namespaces carry no quota or LimitRange and no `restricted` enforcement: `argocd`, `kube-system`, `cilium-secrets`, `cert-manager`, `longhorn-system`, `monitoring`, `site`, `veridex-access` (and the Kubernetes defaults). Several run privileged or host-level components by design. Gate 32 did not require them. Not tested here.
2. Labels were read live; the namespace validator was not re-run in this closure.

## Evidence record

- Commit: `origin/main` `f23c51c`; this closure is on branch `docs/units-3-12-closure`.
- Target identity: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.
- Observed (UTC): 2026-10-08; the Hubble capture is stamped 18:40:58Z and the other live reads were taken in the same session.
- Result: Met.
- Failure path: unit 2 closure adversarial test (a forbidden namespace name was rejected); gate 32 negative admission tests.
- Limitation: point-in-time read-only observation; see the residual risks above for what was not tested.

## Rollback

Revert the commit that added this file. Nothing in the cluster changes.
