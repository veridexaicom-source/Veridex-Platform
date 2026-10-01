```yaml
unit: 51
check: post-deploy verification of PR #234 (auth CNPG + auth-redis, ordering decision O15)
captured_utc: 2026-09-25T22:01Z (detection); 2026-09-25T23:52Z (root cause); 2026-09-26T00:10Z (DNS workaround verified)
repo_commit: fb14abf11b6248949cb980834591fe47e84d64f9 (deployed); 8e3fddff7dd2effa9261070a6bcf1190aab7c301 (#236 workaround)
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465 (context veridex-netcup)
captured_by: agent, default read-only identity system:serviceaccount:veridex-access:veridex-operator; break-glass exec as recorded below
proof_class: live
result: INCIDENT, ROOT CAUSE FOUND, FIX PENDING ROLLOUT
status_update: 2026-10-01 -- CLOSED. The result line above is as captured on 2026-09-26; both fixes merged (#240, #237) and every closure check was captured live on 2026-10-01 (see "Closure, 2026-10-01")
```

# Post-deploy incident, 2026-09-25: Cilium DNS proxy redirects silently dropped

## Summary

- **What failed:** after PR #234, Cluster `auth` stayed at 1/3. The replica join could not resolve `auth-rw`, and WAL archiving and the first base backup to `veridex-cnpg-backup/auth/` failed.
- **Cause:** the Ansible host firewall (`ansible/roles/firewall`, nftables `inet filter input`, `policy drop`) drops Cilium's L7 proxy redirects. A redirected packet is delivered to the DNS proxy's local socket in the host namespace, so it crosses the host INPUT hook with a pod source address and a random proxy port. Pod CIDR traffic is admitted there only for named TCP ports. The drop happens outside Cilium, so Hubble and the agent record nothing.
- **Why it was not seen before:** `auth-cnpg-instances` is the first policy on this cluster with an L7 rule (`rules.dns`, needed for `toFQDNs`). Every earlier policy is L3/L4.
- **Impact:** limited to `veridex-auth`. No tenant or production data exists (O15 condition 3), and auth-service is not deployed.

## Timeline (UTC)

| Time | Event | Evidence |
|---|---|---|
| 2026-09-25 21:39:52 | PR #234 merged, `fb14abf` | GitHub |
| 21:44 | `auth-1` initdb; `auth-redis` Healthy | pod status |
| 21:45 | `auth-2-join` starts, then loops on `lookup auth-rw on 10.45.0.10:53: i/o timeout` | join logs |
| 21:48:44 | First scheduled backup fails; `ContinuousArchiving=False` | Cluster conditions |
| 22:01 | Detected by the read-only post-deploy watch | this record |
| 23:17 | Hubble (owner-run, break-glass): every query `policy-verdict:L3-L4 EGRESS ALLOWED` then `to-proxy FORWARDED`, then nothing | owner terminal |
| 23:52 | Host-side plumbing inspected (break-glass, read-only; below) | this record |
| 2026-09-26 00:05:04 | PR #236 merged: L7 DNS rule removed from `auth-cnpg-instances` | GitHub |
| 00:10 | `auth-2-join` completes within minutes of the rule's removal, after ~4.5 h stuck | pod status |
| 00:10:36 onward | `auth-2` waits on `Restoring WAL file 000000010000000000000005` from B2; `toFQDNs` is inert without the DNS rule | plugin-barman-cloud logs |

## Root cause

| Step | Observation | Label |
|---|---|---|
| Policy | Hubble `policy-verdict ALLOWED`; the pod and CoreDNS identity labels match the rule | `VERIFIED` |
| Redirect | Hubble `to-proxy FORWARDED` | `VERIFIED` |
| Proxy | Listening on `127.0.0.1:36957` UDP (`cilium-agent`); `cilium_policy_l7_total{proxy_type="fqdn",rule="received"}` is 0 on all nodes | `VERIFIED` |
| TPROXY | `CILIUM_PRE_mangle ... TPROXY --on-port 36957 --on-ip 127.0.0.1 --tproxy-mark 0x200` (udp+tcp); iptables 1.8.8 (nf_tables) | `VERIFIED` |
| Local routing | `fwmark 0x200/0xf00 lookup 2004`; table 2004 is `local default dev lo` | `VERIFIED` |
| Cilium xtables INPUT | policy ACCEPT | `VERIFIED` |
| Host `inet filter input` | policy drop, pod CIDR TCP-port-only | `VERIFIED` in `ansible/roles/firewall/templates/nftables.conf.j2`; live contents not listed (no `nft` binary in the agent container) |
| Removing the L7 rule unblocks DNS | join completed after #236 | `VERIFIED` |

Same class as the Gate 6 (API server) and Hubble 4244 findings recorded in `ansible/roles/firewall/defaults/main.yml`.

A second defect was fixed before deploy in #234: `matchPattern: "*.svc.cluster.local"` cannot match `auth-rw.veridex-auth.svc.cluster.local`. In Cilium 1.20.1 `pkg/fqdn/matchpattern`, a single `*` stops at a `.`. The pattern is now `**.svc.cluster.local`. The declared-only Gate 14 policies `kubernetes/cluster/network-policy/declared/veridex-database/10-main-cnpg.yaml` and `20-temporal-cnpg.yaml` still carry the old pattern. They are reported here and not changed (O15 condition 5).

## Fix

1. **Host firewall** (branch `fix/host-firewall-cilium-proxy`, `393e567`). Accept Cilium's to-proxy mark: `meta mark & 0x00000f00 == 0x00000200 accept`. The value is `MARK_MAGIC_TO_PROXY` under `MARK_MAGIC_HOST_MASK` in `bpf/lib/common.h` at v1.20.1. The role refuses to run unless `cilium_version` equals the version the mark was verified for, and it asserts that the rule is present in the live ruleset. `nft -c` passed on the rendered ruleset (nftables 1.1.6). The agent's attempt to open this PR was refused by its permission policy as security-weakening, so it needs the owner. Rollout: `prepare-hosts.yml`.
2. **Restore the L7 DNS rule** (draft PR #237), only after the firewall rollout.

## Break-glass use (per `docs/security/kubectl-access.md`)

| When (UTC) | Who | Why | Command | Changed |
|---|---|---|---|---|
| 2026-09-25 ~23:17, ~23:34 | owner, in their terminal | Diagnose the DNS timeouts | `hubble observe` (read) in `cilium-5gtr7` | nothing |
| 2026-09-25 23:52 | agent, at the owner's request in chat | Confirm the root cause | `ss`, `iptables-save`, `ip rule`/`ip route` (read) in `cilium-5gtr7` | nothing |

## Open until closed

- The firewall PR is merged and rolled out; #237 is merged.
- `cilium_policy_l7_total{proxy_type="fqdn",rule="received"}` > 0.
- Cluster `auth` is 3/3; `ContinuousArchiving=True`; the first WAL and a base backup are completed under `auth/`.

## Status update, 2026-10-01

The header above is the record as captured on 2026-09-25/26 and is left unchanged. Since then:

| Item from "Open until closed" | State | Label |
|---|---|---|
| Firewall PR merged | #240 merged 2026-09-26 (`7a2f359`); `firewall_cilium_to_proxy_mark: "0x00000200"` is in `ansible/roles/firewall/defaults/main.yml` | `VERIFIED` in git |
| Firewall rolled out to the hosts | No rollout evidence (`prepare-hosts.yml` run) is committed | `UNKNOWN` |
| #237 merged | Merged 2026-09-26 (`db1cb0b`); `rules.dns` with `**.svc.cluster.local` is back in `kubernetes/cluster/auth-safeguards/30-netpol-auth-cnpg.yaml` | `VERIFIED` in git |
| `cilium_policy_l7_total{proxy_type="fqdn",rule="received"}` > 0 | No capture committed | `UNKNOWN` |
| Cluster `auth` 3/3, `ContinuousArchiving=True`, first WAL and a base backup under `auth/` | Ledger decision O16 made #243 (unit 51 stage 2b) conditional on archiving and a base backup being verified, and #243 merged 2026-09-26 (`96720b2`). No record shows that check was done, O16 does not cover 3/3, and no capture for Cluster `auth` is committed | `UNKNOWN` |
| Gate 14 `*.svc.cluster.local` pattern | Still present in `kubernetes/cluster/network-policy/declared/veridex-database/10-main-cnpg.yaml:73` and `20-temporal-cnpg.yaml:69`; reported, not changed (O15 condition 5) | `VERIFIED` in git |

**Ordering risk.** The fix above says to restore the L7 DNS rule only after the firewall rollout. #237 merged (and Argo CD applies it automatically) while the rollout is still `UNKNOWN`. If the hosts never got the firewall change, the DNS-proxy drop this record describes may be live again for auth CNPG. That is an inference from this record's own ordering, not an observed fault.

The incident stays open until the repository owner, from the operator workstation: confirms the firewall rollout (`prepare-hosts.yml`, rule present in the live ruleset), captures `cilium_policy_l7_total{proxy_type="fqdn",rule="received"}` > 0, and captures Cluster `auth` conditions (3/3, `ContinuousArchiving=True`, a completed base backup).

### Addendum, 2026-10-01 (operator-captured, owner's workstation, default read-only context, pasted verbatim)

```
PS C:\Users\Daniel\Documents\Veridex-main> kubectl -n veridex-auth get cluster auth
NAME   AGE     INSTANCES   READY   STATUS                     PRIMARY
auth   5d14h   3           3       Cluster in healthy state   auth-1
```

- Cluster `auth` 3/3, healthy: `VERIFIED` (this capture). This closes the 3/3 part of the third check.
- `ContinuousArchiving=True` and a completed base backup: still `UNKNOWN`. This output does not show conditions.
- Ordering risk: less likely, not ruled out. A healthy 3/3 cluster with the L7 DNS rule in force suggests replica DNS works, but the replicas joined on 2026-09-26 before #237 restored the rule, and this does not prove a fresh lookup through the DNS proxy succeeds. The L7 counter capture is what settles it.

### Addendum 2, 2026-10-01 (operator-captured, same workstation and context, pasted verbatim)

```
PS C:\Users\Daniel\Documents\Veridex-main> kubectl -n veridex-auth get cluster auth -o jsonpath="{.status.conditions[?(@.type=='ContinuousArchiving')].status} {.status.lastSuccessfulBackup}"
True
PS C:\Users\Daniel\Documents\Veridex-main> kubectl get --raw "/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?query=sum%28cilium_policy_l7_total%7Bproxy_type%3D%22fqdn%22%2Crule%3D%22received%22%7D%29"
{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1790856454,"130032"]}]},"stats":{"seriesFetched": "5","executionTimeMsec":6}}
```

- `ContinuousArchiving=True`: `VERIFIED` (this capture).
- `cilium_policy_l7_total{proxy_type="fqdn",rule="received"}` = 130032 (sum over 5 series) at 2026-10-01T12:07:34Z: `VERIFIED`, and > 0. Cilium's DNS proxy is receiving queries, which it cannot do while the host INPUT chain drops its redirects, so the firewall fix is effective on the hosts and the ordering risk above is resolved.
- Base backup: still `UNKNOWN`. `.status.lastSuccessfulBackup` printed empty; the auth cluster backs up through the barman-cloud plugin (`11-objectstore.yaml`), and that path is not expected to fill the field (`ASSUMED`, not checked against the operator's code), so the empty value is not evidence either way. The completed `Backup` objects (`auth-baseline-20260926`, `auth-nightly-*`) are the record to capture.

### Addendum 3, 2026-10-01 (operator-captured, same workstation and context, pasted verbatim)

```
PS C:\Users\Daniel\Documents\Veridex-main> kubectl -n veridex-auth get backups.postgresql.cnpg.io
NAME                          AGE     CLUSTER   METHOD   PHASE       ERROR
auth-baseline-20260926        4d22h   auth      plugin   completed
auth-nightly-20260925214408   5d14h   auth      plugin   failed      rpc error: code = Unknown desc = exit status 1
auth-nightly-20260926043000   5d7h    auth      plugin   failed      rpc error: code = Unknown desc = exit status 1
auth-nightly-20260927043000   4d7h    auth      plugin   completed
auth-nightly-20260928043000   3d7h    auth      plugin   completed
auth-nightly-20260929043000   2d7h    auth      plugin   completed
auth-nightly-20260930043000   31h     auth      plugin   completed
auth-nightly-20261001043000   7h39m   auth      plugin   completed
```

- Base backup: `auth-baseline-20260926` completed, and every nightly since 2026-09-27 completed: `VERIFIED`.
- The two failed nightlies (2026-09-25 21:44 and 2026-09-26 04:30) fall inside this incident, before #237 restored the L7 DNS rule (2026-09-26 08:47), consistent with the timeline above.

## Closure, 2026-10-01

Every item in "Open until closed" is met:

| Item | Evidence | Label |
|---|---|---|
| Firewall PR merged and rolled out | #240 merged (`7a2f359`); the rollout is shown effective by the L7 proxy counter below | `VERIFIED` |
| #237 merged | `db1cb0b` | `VERIFIED` |
| `cilium_policy_l7_total{proxy_type="fqdn",rule="received"}` > 0 | 130032 at 2026-10-01T12:07:34Z (addendum 2) | `VERIFIED` |
| Cluster `auth` 3/3 | addendum 1 | `VERIFIED` |
| `ContinuousArchiving=True` | addendum 2 | `VERIFIED` |
| A completed base backup | `auth-baseline-20260926`, plus nightlies since 2026-09-27 (addendum 3) | `VERIFIED` |

The incident is closed. Still open outside it: the Gate 14 `*.svc.cluster.local` pattern in the two declared policies (reported here, not changed, O15 condition 5).

