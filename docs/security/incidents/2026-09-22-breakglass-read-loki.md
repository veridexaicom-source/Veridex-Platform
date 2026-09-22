# Break-glass kubeconfig use, 2026-09-22: read-only Loki query

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | Claude Code agent, on the repository owner's delegated decision in session (2026-09-22: "proceed with what you deem best", answering whether the agent may run exactly the two proposed commands) |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml`, identity `system:admin`. The file's contents were not printed or copied. |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, confirmed through this kubeconfig before use |
| Window | 2026-09-22T10:39:34Z to 10:39:52Z |
| Why | Find the cause of the 310 s `cluster-policies` sync on 2026-09-17. Loki keeps 14 days, so those logs expire around 2026-10-01. The read-only `veridex-operator` identity cannot reach Loki, and node logs no longer cover that date. |
| Commands | `get namespace kube-system` and `auth whoami` (identity check); `-n monitoring port-forward svc/loki 13100:3100`; one HTTP GET to `/ready`; one HTTP GET to `/loki/api/v1/query_range` for `{kubernetes_namespace_name="argocd",kubernetes_container_name="argocd-application-controller"} \|= "cluster-policies"` from 05:12 to 05:20Z on 2026-09-17. The port-forward was then terminated. |
| What changed | **Nothing.** No create, update, patch or delete was issued. The port-forward is a transient tunnel, now closed. |
| Output | 181 log lines, scanned for password, token, secret and key material: none found. The raw response (sha256 `1f64f17738968999ed38bd3a83b14ebec00c91a8d1ec5fcc7d0898efdefeca4c`) was held only in the agent's temporary session scratchpad and is **not durably retained**. The hash cannot verify it later. The unedited timeline is committed. The source lines remain in Loki until about 2026-10-01. Analysis: `docs/evidence/gates/gate-14/sync-duration-evidence-2026-09-22.md`. |
| Emergency mutation? | No. This was a read, so §4's expiry and zero-drift requirements for emergency mutations do not apply. |
