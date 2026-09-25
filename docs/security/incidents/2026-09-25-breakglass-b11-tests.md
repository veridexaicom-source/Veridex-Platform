# Break-glass kubeconfig use, 2026-09-25: G14-B11 live tests

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | The repository owner's explicit authorization in session (2026-09-25): "I authorize break-glass for the three tests". The agent ran the commands |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml` (`system:admin`). Never printed |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, checked at 13:18:27Z before first use |
| Why | Proving the drift check's identity is read-only needs impersonation, and sending a test page needs `pods/exec` into Alertmanager. The read-only identity has neither |

## What changed

| Time (UTC) | Command |
|---|---|
| 13:18–13:19 | `kubectl --as=system:serviceaccount:monitoring:o10-drift-check auth can-i ...` (read-only queries) |
| 13:19:01 | As that ServiceAccount, four writes with `--dry-run=server`: create ConfigMap `monitoring/b11-denied-write-probe`, patch `argocd/argocd-cm`, patch VAP `veridex-o10-deny-namespaced-network-policy` (`failurePolicy: Ignore`), patch CronJob `monitoring/o10-drift-check` (`suspend: true`). All refused with 403 |
| 13:20:07 | In pod `monitoring/alertmanager-756c785cc5-94jvx`: `amtool alert add alertname=O10GuardDrift severity=P0 class=security namespace=monitoring source=o10-drift-check` with test annotations, `--end` 13:35:07 |
| 13:20–13:45 | Read-only queries of the Alertmanager API and `/metrics` through `kubectl exec ... wget` |

The CronJob suspension for the missed-run test went through Git (PRs #225 and
#226), not through this credential.

## Outcome

| | |
|---|---|
| Evidence | `docs/evidence/gates/gate-14/b11-2026-09-25.md` |
| Emergency mutation? | No. Only a test alert was created. The denied writes persisted nothing: at 13:19Z the probe ConfigMap did not exist, `argocd-cm` had no `b11-probe` key, the VAP kept `failurePolicy: Fail`, and the CronJob kept `suspend: false`. The drift check's 13:25 run resolved the test alert |
| Drift | None. Alertmanager is the same pod before and after (UID `ea35886d-a473-4402-8f3d-196fffc0e089`, 0 restarts). Monitoring is Synced/Healthy at `bfdab4c` (13:45Z) |
| Left behind | Resolved IRM alert groups for `O10GuardDrift` (test) and `O10DriftCheckMissed`, and the alert-sink log lines in Loki |
