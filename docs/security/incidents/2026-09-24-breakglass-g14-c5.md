# Break-glass kubeconfig use, 2026-09-24: G14-C5 Temporal restart test

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | Claude Code agent, on the repository owner's explicit authorization in session (2026-09-23, "yes"), which covered one G14-C5 run of `tools/gate14-c5-harness` with the break-glass kubeconfig, including deleting the Temporal history, matching and frontend pods |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml`. Its contents were not printed or copied; the evidence file names it by file name only |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (the ledger's cluster), read by the harness through this kubeconfig before any write; API reached through the operator tunnel at `https://127.0.0.1:16443` |
| Window | 2026-09-24T00:10:44Z to 00:12:53Z (2 min 9 s) |
| Why | Gate 14 acceptance check G14-C5 ("Temporal workflow completes after component restart", `acceptance-spec.md`). Creating the test Job and deleting pods needs write permission; the default identity is read-only |
| Commands | One run of `gate14-c5-harness -allow-disruption` (full command line in the evidence file). It made these API calls: `get namespace kube-system`; `create job g14-c5-20260924t001044z-004d7562 -n veridex-messaging`; `delete pod temporal-history-5f555669cd-lx7dd`, then `temporal-matching-796d95cc9f-fg4dj`, then `temporal-frontend-59fc65d89d-n9rfp` (each only after the previous component's replacement was Ready); `delete job g14-c5-20260924t001044z-004d7562` (background propagation); plus reads (pods, pod logs, the Job) |
| What changed | One Job and its pod, both created and deleted inside the window. Three Temporal Server pods deleted; their Deployments replaced them. No object was created, patched or deleted outside `veridex-messaging`, and no other object inside it |
| Result | PASS: `docs/evidence/gates/gate-14/g14-c5-20260924t001044z-004d7562.txt` |
| Stop conditions | Wrong cluster UID; `-allow-disruption` absent; image not digest-pinned; the worker's timer not started within 5 min; a component not replaced and Ready within 5 min; any deletion outside the three Temporal components. None triggered |
| Emergency mutation? | A test mutation, not a permanent change. Zero drift afterwards (read-only identity): frontend, history, matching and worker each 1/1 Running; no object labelled `veridex.io/check=G14-C5` remains; all 19 Applications Synced/Healthy |
