# Unit 11 D9: retained observation of the real unit shape (2026-10-10)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 14, D9 ("one retained, read-only observation of the real unit shape on each node, which fixes rule R8's whitelist").
- **Run by:** the repository owner, in a WSL terminal, with the script `d9-observe.sh` the builder wrote (three read-only `systemctl show` calls through Ansible ad-hoc `command`/`shell` modules). Nothing was changed on any node.
- **Nodes observed:** `veridex-server-1` (unit `k3s`) and `veridex-agent-1` (unit `k3s-agent`). The other three nodes were **not** observed directly; their shape is inferred from the first full D9 run (`d9-first-live-run-2026-10-10.md`), where they raised the same findings as these two. `ASSUMED` for server-2, server-3 and agent-2 until a clean full run.
- **Role writing this record:** Builder. The output below was pasted by the owner. It holds paths and `ExecStart` fields only; no secret. Tier 0.

## Observed (server, unit `k3s`)

```text
ExecStartPre={ path=/sbin/modprobe ; argv[]=/sbin/modprobe br_netfilter ; ignore_errors=yes ; ... }
ExecStartPre={ path=/sbin/modprobe ; argv[]=/sbin/modprobe overlay ; ignore_errors=yes ; ... }
ExecStart={ path=/usr/local/bin/k3s ; argv[]=/usr/local/bin/k3s server ; ignore_errors=no ; ... }
EnvironmentFiles=/etc/default/k3s (ignore_errors=yes)
EnvironmentFiles=/etc/sysconfig/k3s (ignore_errors=yes)
EnvironmentFiles=/etc/systemd/system/k3s.service.env (ignore_errors=yes)
FragmentPath=/etc/systemd/system/k3s.service
DropInPaths=/etc/systemd/system/k3s.service.d/override.conf
NeedDaemonReload=no
```

Agent (`k3s-agent`): the same, with `argv[]=/usr/local/bin/k3s agent`, `/etc/default/k3s-agent`, `/etc/sysconfig/k3s-agent`, `/etc/systemd/system/k3s-agent.service.env`, `FragmentPath=/etc/systemd/system/k3s-agent.service` and `DropInPaths=/etc/systemd/system/k3s-agent.service.d/override.conf`.

Manager (server): `systemctl show --property=DefaultEnvironment` prints **nothing**; `systemctl show --property=Environment` prints `Environment=LANG=en_US.UTF-8 PATH=...` (cut at 80 characters by the command; no `K3S_` name was visible in the shown part, the rest of the line was **not** seen).

## What this fixes, and what it does not

| Assumption in the checker | Observed | Result |
| --- | --- | --- |
| `ExecStart` is exactly `/usr/local/bin/k3s <role>` | yes | confirmed |
| `ExecStartPre` is the two `modprobe` lines with errors ignored | yes | confirmed |
| `FragmentPath` is `/etc/systemd/system/<unit>.service` | yes | confirmed |
| `DropInPaths` is the one reviewed `override.conf` | yes | confirmed |
| `NeedDaemonReload=no` | yes | confirmed |
| The unit lists environment files | three, one `EnvironmentFiles=` line each | **checker was wrong** (it treated the repeat as an error); fixed in `0adfdf22` |
| `DefaultEnvironment` is a property of the manager | it is not | **D9 was wrong**; now reads the manager's `Environment` and passes it as `DefaultEnvironment=` (`5409c58f`) |
| Whether the unit also loads `/etc/default/%N` and `/etc/sysconfig/%N` (plan Section 2, `ASSUMED`) | yes, both, optional (`ignore_errors=yes`) | confirmed; D9 reads every listed file |

Not observed here: the contents of the three environment files per node (read by the full D9 run, and judged by the checker); the manager `Environment` beyond its first 80 characters; the three other nodes.

## Residual risks

- The corrected D9 has **not yet been run on the cluster**. A clean full run after `7afdb122` is the next step (D3 evidence). Until then the live state is "found two checker defects", not "passes".
- One server and one agent were observed; the rest is inference.
