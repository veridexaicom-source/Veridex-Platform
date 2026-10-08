# Unit 7 (Cilium core): closure

**Closed:** 2026-10-08, on the repository owner's instruction ("systematically close all units").
**Repository revision checked:** `origin/main` `f23c51c`. **Target:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (context `veridex-netcup`), read-only observation 2026-10-08.
**Rule applied:** plan crosswalk section 8: a unit is verified when the gate that owns it has closed, or its own section 3 evidence exists.
**Owning gate:** 6 (Cilium and cluster DNS), PASS 2026-09-14: `docs/evidence/gates/gate-06/closure.md` (EG32-EG37).
**Owner of the install:** Ansible (`ansible/roles/cilium`), by design: `docs/security/cilium-coredns-ownership.md`; gate 10 EG55 confirms no Argo CD Application owns it. Reconciled therefore does not apply as defined and is recorded as an exemption.

| Requirement | Result | Evidence |
|---|---|---|
| CNI running on every node | **Met** | Live: `cilium` DaemonSet 5/5, operator 2/2. |
| VXLAN + WireGuard | **Met** | Live `cilium-config`: `routing-mode=tunnel`, `tunnel-protocol=vxlan`, `enable-wireguard=true`, `kube-proxy-replacement=true`. |
| MTU auto-detect | **Documented** | `cilium_mtu: 0` in `group_vars/all.yml`; not re-measured. |
| Connectivity test | **Met, with disclosed gaps** | Gate 6 EG36: 27 L7/FQDN categories belong to gate 30; 1 historical drop counter investigated. |

Maturity: Specified, Coded, Declared, Running, Verified (gate 6). Reconciled: exempt.

## Residual risks

1. The plan asks for large single-datagram UDP to be verified separately. No such test is in the evidence. Not tested.
2. Default-deny and deterministic egress rules are namespace-scoped later work (gates 30, 32, 34), not proven cluster-wide here.
3. Cilium agents show 1 restart each on 3 nodes; not root-caused here.

## Evidence record

- Commit: `origin/main` `f23c51c`; this closure is on branch `docs/units-3-12-closure`.
- Target identity: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.
- Observed (UTC): 2026-10-08; the Hubble capture is stamped 18:40:58Z and the other live reads were taken in the same session.
- Result: Met with gaps.
- Failure path: gate 6 EG36 connectivity test with disclosed failures; gate 5 hard power-off drill (7.451 s API interruption, recovered).
- Limitation: point-in-time read-only observation; see the residual risks above for what was not tested.

## Rollback

Revert the commit that added this file. Nothing in the cluster changes.
