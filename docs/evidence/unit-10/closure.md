# Unit 10 (CoreDNS): closure

**Closed:** 2026-10-08, on the repository owner's instruction ("systematically close all units").
**Repository revision checked:** `origin/main` `f23c51c`. **Target:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (context `veridex-netcup`), read-only observation 2026-10-08.
**Rule applied:** plan crosswalk section 8: a unit is verified when the gate that owns it has closed, or its own section 3 evidence exists.
**Owning gate:** 6 (Cilium and cluster DNS), PASS 2026-09-14: `docs/evidence/gates/gate-06/closure.md` (D30, EG32-EG37).
**Owner:** Ansible (`ansible/roles/coredns`), by design (`docs/security/cilium-coredns-ownership.md`). Reconciled is exempt, as for unit 7.

| Requirement | Result | Evidence |
|---|---|---|
| Replicas available | **Met** | Live: `coredns` 2/2. |
| Service has ready endpoints | **Met** | Live: `kube-dns` EndpointSlice with 2 endpoints on 53 and 9153; ClusterIP `10.45.0.10`. |
| DNS resolves in the cluster | **Met** | Gate 6 EG33-EG35; gate 11 DNS alert test. |

Maturity: Specified, Coded, Declared, Running, Verified (gate 6). Reconciled: exempt.

## Residual risks

1. DNS was not re-queried in this closure; Running is a live read and Verified rests on gate 6.
2. One CoreDNS pod shows 1 restart; not root-caused here.

## Evidence record

- Commit: `origin/main` `f23c51c`; this closure is on branch `docs/units-3-12-closure`.
- Target identity: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.
- Observed (UTC): 2026-10-08; the Hubble capture is stamped 18:40:58Z and the other live reads were taken in the same session.
- Result: Met.
- Failure path: gate 11 DNS alert test; gate 6 DNS checks. No new failure injection in this closure.
- Limitation: point-in-time read-only observation; see the residual risks above for what was not tested.

## Rollback

Revert the commit that added this file. Nothing in the cluster changes.
