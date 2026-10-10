# Unit 3: root cause of the Argo CD restart counts (2026-10-10)

**Question:** `argocd-notifications-controller` shows 54 restarts and `argocd-server` 8 (closure summary 2026-10-08, "not root-caused"). Is that an ongoing fault?
**Method:** read-only. Pod status via the read-only identity; restart-counter history from VictoriaMetrics (`kube_pod_container_status_restarts_total`, `node_boot_time_seconds`) via the `vm-readonly` route; commit messages in Git. Loki was not used: its 14 day retention does not reach these events.
**Target identity:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`. **Captured:** 2026-10-10 about 14:00Z. **Result:** explained; not an ongoing fault.

## What the data shows (VERIFIED, read-only)

- **No restarts in 21 days.** The last restart of the notifications controller, `argocd-server` and `dex` was 2026-09-19. Their counts are cumulative history.
- **The 54 notifications restarts split as:** 12 before the metrics series begins (2026-09-15 15:20Z), 41 between 2026-09-15 15:32Z and 23:59Z (the last on that day in the 23:00 hour), and 1 at 2026-09-19 13:23Z.
- **The 2026-09-19 restarts are node reboots.** `node_boot_time_seconds`: veridex-agent-2 rebooted 11:29Z (argocd-server 7 to 8 and dex 0 to 1 at 11:35Z); veridex-agent-1 rebooted 13:21Z (notifications 53 to 54 at 13:23Z). Exit code 255, reason `Unknown`, is the signature of a node restart.
- **`argocd-server`:** 7 restarts clustered at 2026-09-16 00:05 to 00:15Z, then 1 on the 09-19 reboot.

## Cause of the 2026-09-15 storm (DOCUMENTED from the repository, not re-observed)

Git commit times are EDT (UTC-4); converted below. Commit `539303e4` (2026-09-15 16:24 EDT = 20:24Z, "admit kubelet health probes, root-causing a recurring stall") records that Cilium intermittently classified kubelet probe traffic as `world` instead of `host`, so Argo CD's upstream default-deny NetworkPolicies dropped the probes: pods unready, endpoints empty, restarts. It states notifications-controller had reached 40 restarts and argocd-repo-server 28. The compensating allow `argocd-allow-health-probes` (a CiliumNetworkPolicy) is live and Valid. Commit `cc3e588f` (2026-09-15 20:03 EDT = 2026-09-16 00:03Z) reverted a later L7 restriction that its message says made `argocd-server`, repo-server and the application controller fail their probes and restart; this matches the `argocd-server` restarts at 00:05Z to 00:15Z, and the notifications restarts in the 22:00 and 23:00 hours fall inside that regression window.

The timing is consistent with the repository account: the storm is bounded to 2026-09-15 and the first minutes of 2026-09-16, it stops after the revert, and nothing recurs for 21 days apart from the two node reboots. This is a consistency check against commit messages and metrics, not a replay; the pod logs from that day are gone.

## Findings and limits

1. **Not an ongoing fault.** The counters look alarming but are history; stability for 21 days is observed, not assumed.
2. **The compensating control is still in place and is a known workaround.** `539303e4` marks it "for removal once the misclassification itself is fixed". The misclassification has not been shown fixed. Open item for the Cilium owner, not changed here.
3. **Not covered:** why the 12 earlier restarts (before 2026-09-15 15:20Z) happened; the application controller's own restart history, which was reset by the 2026-10-09 drill.
4. **Recommended handling:** record the counts as explained in the unit 3 status; do not restart pods to reset them (that would destroy the history).
