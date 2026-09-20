# NodePort 32538 (Traefik `grafana-https`) closure

Change: PR #118, merged 2026-09-20T17:20:35Z (merge commit on `main`). Removed the
Service port, the DaemonSet entrypoint and containerPort, the Cilium host-policy
entry and the Ansible firewall entry. 32537 (Argo CD) is untouched.

Target: the five-node netcup cluster, probed from the operator workstation over
the public internet and through the break-glass kubeconfig. Captured by the
agent in the session that made the change; not independently re-verified.

## Before (2026-09-20T17:17:05Z) -- VERIFIED

| Node public IP | 32537 | 32538 | 443 |
|---|---|---|---|
| 152.53.177.26 | open | open | closed |
| 152.53.140.210 | open | open | closed |
| 152.53.142.131 | open | open | closed |
| 159.195.197.136 | open | open | open |
| 159.195.197.40 | open | open | open |

HTTPS on 32538 returned 404 (no route since Grafana moved to
`grafana.veridexeai.com`).

## After (2026-09-20T17:27:27Z) -- VERIFIED

| Node public IP | 32537 | 32538 | 443 |
|---|---|---|---|
| 152.53.177.26 | open | refused/filtered | closed |
| 152.53.140.210 | open | refused/filtered | closed |
| 152.53.142.131 | open | refused/filtered | closed |
| 159.195.197.136 | open | refused/filtered | open |
| 159.195.197.40 | open | refused/filtered | open |

Method: TCP connect with a 6 s timeout (`exec 3<>/dev/tcp/<ip>/<port>`). "refused/
filtered" does not distinguish a refusal from a drop.

Live objects (`kubectl`, break-glass, read only):

- `Service kube-system/traefik` ports: `websecure:32537` only.
- `DaemonSet traefik-ingress-ds` arguments containing `grafana-https`: 0.
- `CiliumClusterwideNetworkPolicy veridex-host-baseline`: 0 mentions of 32538,
  2 of 32537.
- Argo CD applications `traefik`, `monitoring`, `cluster-policies`: Synced, Healthy.
- Traefik pods replaced at 17:20:40Z and 17:21:02Z (one worker at a time), 0
  restarts, both Ready.

## Disruption during the rollout -- VERIFIED, sampled

150 probes of `https://grafana.veridexeai.com/login` (one about every 2.7 s,
starting immediately after the merge and spanning both pod replacements): 150
returned 200, 0 failed. Argo CD on 32537 (one worker) returned 200 at every
sample taken. Limitation: a gap shorter than the probe interval would not show.
Certificate verified (`ssl_verify_result` 0) on the Grafana probe.

## Not covered

- The netcup provider firewall (D1) is documented as not applied
  (`docs/security/provider-firewall-d1-runbook.md`), so no provider rule for
  32538 is known to exist. `DOCUMENTED`, not checked against netcup. If D1 was
  applied since, its 32538 rule must be deleted at netcup.
- The Ansible firewall role was not re-run: the nftables entry has no effect on
  NodePorts (documented in the role), so live hosts still carry the stale
  allowance until the next firewall role run.

## Rollback

Revert PR #118; Argo CD restores the Service port and the entrypoint.
