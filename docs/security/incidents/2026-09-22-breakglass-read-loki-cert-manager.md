# Break-glass kubeconfig use, 2026-09-22: read-only Loki query (cert-manager 391 s)

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | Claude Code agent, on the repository owner's explicit written authorization in session (2026-09-22), which fixed the identity rule, commands, window, limits, stop conditions and evidence handling |
| Least-privilege check | First, with the default identity: `auth can-i create pods/portforward -n monitoring` returned `no`, and `auth can-i get services/loki --subresource=proxy -n monitoring` returned `no` (2026-09-22T13:17:37Z). Neither complete read-only route existed, so break-glass was used as authorized. |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml`, identity `system:admin` (groups `system:masters`, `system:authenticated`). The file's contents were not printed or copied. |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, confirmed through this kubeconfig before use |
| Window | 2026-09-22T13:18:06Z to 13:18:15Z (authorized maximum: 5 minutes) |
| Why | Find the cause of the 391 s `cert-manager` sync on 2026-09-17 before Loki's 336 h retention removes it (about 2026-10-01). |
| Commands | `get namespace kube-system -o jsonpath={.metadata.uid}`; `auth whoami`; `-n monitoring port-forward --address 127.0.0.1 svc/loki 13100:3100`; HTTP GET `/ready`; HTTP GET `/loki/api/v1/query_range` twice (Q1, Q2; queries, range and limits in the evidence doc). The port-forward was then terminated. |
| What changed | **Nothing.** The complete command list above contains no mutating command: no create (other than the two access reviews), apply, patch, edit, delete, exec or scale, and no POST to Loki. The port-forward was a transient tunnel bound to 127.0.0.1, now closed. Whether the K3s audit log would independently confirm this is `UNKNOWN`. |
| Stop conditions | None triggered. UID and identity matched; the port-forward bound only to 127.0.0.1:13100; `/ready` returned `ready`; both queries returned HTTP 200 below the 5,000-line limit; no private material found. |
| Output | Q1: 489 lines, sha256 `1df46156ae92454fe6862e9790c8038865cf897c86e6762b20b805962c22e2ca`. Q2: 220 lines, sha256 `dbfee4aaa09736d8b9b96663b23ca6356cf2b091dd2ded8350c897d6cc1796ab`. **The raw responses were temporary and are not durably retained**, by owner decision, because logs can hold operationally sensitive material that a pattern-based scan may miss. A timeline with every omission marked is committed. Analysis: `docs/evidence/gates/gate-14/sync-duration-evidence-2026-09-22.md`. |
| Emergency mutation? | No. This was a read, so §4's expiry and zero-drift requirements for emergency mutations do not apply. |
