# Unit 11 D9: first live run, 2026-10-10 (result: FAIL, checker defects found)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 14. Exit Gates EG3 (D3), EG11 (D9).
- **Run by:** the repository owner, in a WSL terminal, from a clean clone of the PR #577 head `4f054fa` (the owner's go-ahead: "go ahead"; the agent's own attempt was blocked by the tool's permission check and was not retried by another route). Command: `ansible-playbook playbooks/verify-cluster.yml --tags gate4`, default verbosity, run from `ansible/` with `ANSIBLE_CONFIG` set. Read-only: no change was made to a node or the cluster.
- **Window:** start 2026-10-10T12:21:45Z, end 2026-10-10T12:22:30Z, `exit=2`.
- **Role writing this record:** Builder. The owner pasted the result lines; the full output file stayed on the owner's machine and was not read by the agent.
- **Proof class:** `live_runtime` (read-only), but this run is a **failure of the checker**, not a clean pass, so it proves no Verified state.

## Result (as pasted)

| Node | ok | changed | unreachable | failed | rescued |
| --- | --- | --- | --- | --- | --- |
| veridex-server-1 | 38 | 0 | 0 | 1 | 1 |
| veridex-server-2 | 23 | 0 | 0 | 1 | 1 |
| veridex-server-3 | 23 | 0 | 0 | 1 | 1 |
| veridex-agent-1 | 18 | 0 | 0 | 1 | 1 |
| veridex-agent-2 | 18 | 0 | 0 | 1 | 1 |

Every node reported the same three host findings (the environment-file name differs by role):

1. `R8: the systemctl show text has no DefaultEnvironment`
2. `R8: the systemctl show text repeats EnvironmentFiles`
3. `R8: environment file '/etc/systemd/system/k3s.service.env' was given but the unit does not load it` (agents: `k3s-agent.service.env`)

## What this shows

- **`VERIFIED` (observed in this run):** all five nodes were reachable over SSH; nothing was changed (`changed=0`); the node-object block (checks 5 to 10) ran on the first server without a rescue, so the node set, addresses, taints, providerID, Ready state and node-lease age passed on the live cluster (inferred from the absence of a rescue for that block in the recap; the checker's own pass line was not pasted). Each node's `config.yaml` passed the rendered-config rules (no `R2` to `R7`, `R9` or `R10` finding appeared).
- **Findings 2 and 3 are one defect in the checker.** `systemctl show` prints one `EnvironmentFiles=` line per file, and the k3s unit lists more than one (the installer's unit has `-/etc/default/%N`, `-/etc/sysconfig/%N` and the `.service.env` file; the exact list on the nodes is `ASSUMED` until the raw output is read). The checker treated a repeated line as an error and then ignored the property. Fixed in the checker (`REPEATED_SHOW_PROPERTIES`, the lines are joined) with tests of the real shape and mutants.
- **Finding 1 is not yet understood.** `ASSUMED`: `DefaultEnvironment` is not a property of the manager object (the manager's setting appears as `Environment`), or `systemctl show` prints nothing for an empty value of it. It is not changed until the raw `systemctl show` output from one server and one agent has been read (`UNKNOWN`).
- **No unit-shape finding appeared** for `ExecStart`, `ExecStartPre`, `FragmentPath`, `DropInPaths`, `NeedDaemonReload`, the drop-in directory listing, the unit file or the reviewed drop-in. That does **not** yet fix the unit shape: the checker may have stopped short of other checks, and nothing was retained.

## Residual risks

- The run is not retained evidence of a pass. A clean rerun after the fixes is needed (D3).
- The raw `systemctl show` text and the list of environment files on the nodes were not retained; they are needed to fix the shape (D9's "retained observation").
- Tier 0 (builder) record; EG6 is unmet.
