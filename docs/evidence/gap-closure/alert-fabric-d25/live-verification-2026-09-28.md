# Alert fabric D25: live verification, 2026-09-28

**Result: the D25 dead-man's switch is live and the heartbeat path works.**
Alertmanager pings the Grafana IRM heartbeat every 2 minutes, IRM accepts
every ping, no notification failed in any window checked, and IRM shows the
heartbeat alive with a 10-minute timeout.

**EG17 (added 2026-09-29): a stopped heartbeat pages, about 9–10 minutes
after the last ping.** The drill silenced the Watchdog rule (#302) rather than
stopping a component; the three component-stop variants are still open. See
"EG17 drill" below.

This record covers the notification-fabric plan (AM-5, D25), not a numbered
gate. Evidence labels per `.claude/CLAUDE.md` §1.

## What changed

| PR | Merged | Change |
| --- | --- | --- |
| #286 | `bfeaebc`, 2026-09-27 | vmsingle requests/limits raised; `AlertEvaluationPathDown` and `AlertmanagerNotificationDeliveryFailing` moved P1 → P0 |
| #292 | `8d866aa`, 2026-09-27 22:48Z | Watchdog → IRM heartbeat (`heartbeat-url` key); Watchdog route 5m/5m → 1m/1m; lint check C7 |
| #298 | `5c06e9f`, 2026-09-28 00:43Z | `--enable-feature=receiver-name-in-metrics`; `scripts/check-alert-delivery.py` and the **Alert delivery check** workflow |

The `alertmanager-irm-webhook` Secret with keys `url` and `heartbeat-url` was
produced by IRM bootstrap run
[36352228835](https://github.com/veridexaicom-source/Veridex-Platform/actions/runs/36352228835)
(`apply=true`, 2026-09-27 21:34Z) and committed in #292.

## Evidence

| # | Claim | How it was observed | Label |
| --- | --- | --- | --- |
| E1 | IRM objects exist and match: chain `veridex-platform`, important `notify_persons` step, integration `veridex-alertmanager`, default route, heartbeat link present. No writes. | IRM bootstrap dry run [36365642862](https://github.com/veridexaicom-source/Veridex-Platform/actions/runs/36365642862), 01:21Z, against the IRM API | VERIFIED |
| E2 | Alertmanager is up, its last reload succeeded, no notification failed on any receiver, `heartbeat-audit` sends about 1 per minute, and no 10-minute stretch had fewer than 2 sends. | Alert delivery check, live VictoriaMetrics through Grafana (table below) | VERIFIED |
| E3 | The merged configs of #292 and #298 are what runs in the cluster. | E2 sees the `receiver_name` label, which exists only with #298's flag. It also sees about 1 send per minute, which exists only with #292's route and second webhook (the old config sent 0.1 per minute). | VERIFIED, inferred from live metrics |
| E4 | The Argo CD `monitoring` Application shows Synced/Healthy at the merged commit. | Not observed: no cluster access from the session that wrote this. E3 shows the result, not the Argo CD status. | UNKNOWN |
| E5 | IRM shows the `veridex-alertmanager` heartbeat alive, with interval 10 minutes. | Owner screenshots of IRM → Integrations (green heart in the Heartbeat column) and the Heartbeat panel, 2026-09-28. The endpoint URL is not reproduced here. | VERIFIED, owner-provided screenshot |

### Alert delivery check runs

All on `main`, all exit 0. A pod restart after #298 reset the counters, which
is why the 01:21 run's worst 10-minute stretch (H2) is lower.

| Run | Window (UTC) | A1 up | A2 reload | A3 failed | H1 sends (min) | H2 worst 10m (min) |
| --- | --- | --- | --- | --- | --- | --- |
| [36364908239](https://github.com/veridexaicom-source/Veridex-Platform/actions/runs/36364908239) | 00:49–01:09 (20m) | 1 | 1 | 0 | 20 (16) | 4 (2) |
| [36365640892](https://github.com/veridexaicom-source/Veridex-Platform/actions/runs/36365640892) | 00:51–01:21 (30m) | 1 | 1 | 0 | 30 (24) | 4 (2) |
| [36366169877](https://github.com/veridexaicom-source/Veridex-Platform/actions/runs/36366169877) | 00:59–01:29 (30m) | 1 | 1 | 0 | 30 (24) | 10 (2) |

What A3 = 0 proves: every heartbeat ping was accepted by IRM (HTTP 2xx).
Alertmanager counts a failed webhook in `notifications_failed_total` once its
retries end, which was measured at about 60 s on the pinned v0.34.0 binary.

## EG17 drill: silenced Watchdog, 2026-09-28

PR #302 (`87af133`, merged 02:01:29Z) set the Watchdog rule to
`vector(1) == 0` so it never fires. PR #303 (`d80aee6`, merged 2026-09-29) restored
`expr: vector(1)`. The drill ran about 36 hours because #303 was not merged
when the page arrived.

| Time (UTC) | Event | Source | Label |
| --- | --- | --- | --- |
| 02:01:29 | #302 merged | GitHub | VERIFIED |
| 02:03:30 | Last `ALERTS{alertname="Watchdog",alertstate="firing"}` sample | VictoriaMetrics range query, 30s step | VERIFIED |
| 02:06–02:07 | Last webhook sends (`alertmanager_notifications_total{integration="webhook"}`, 1m increase) | VictoriaMetrics range query, 60s step | VERIFIED |
| 02:16 | IRM alert group #266 `OnCallHeartBeatMissing` created (22:16 −04:00), escalation chain `veridex-platform`; page delivered to the owner's phone | Owner screenshots of IRM web and mobile | VERIFIED, owner-provided screenshot |
| 2026-09-29 14:32:23 | Argo CD `monitoring` Synced/Healthy at `d80aee6` | `kubectl get application` | VERIFIED |
| 2026-09-29 14:33:44 | Watchdog firing again | VictoriaMetrics | VERIFIED |
| 2026-09-29 14:34 | #266 resolved (10:34 −04:00); 12 webhook sends in the next 15m, 0 failed | Owner screenshot; VictoriaMetrics | VERIFIED |

**Result: PASS for this variant, with no margin.** From the last ping to the
page took about 9–10 minutes, against the 10-minute target. IRM shows minutes
only, so the seconds are UNKNOWN. From the rule going silent to the page took
about 12.5 minutes. Alertmanager kept pinging for about 3 minutes after the
rule stopped firing. The likely reason is that the alert stays active until
its end time passes, and `send_resolved: false` sends nothing at that point
(ASSUMED, not checked against the code). So the end-to-end time from a failure
to a page is about 13 minutes, not 10.

**Not covered:** stopping Alertmanager, vmalert or vmsingle (open item 1).

## Stage

| Stage | Status |
| --- | --- |
| Specified | Yes: D25/EG17 in `docs/Engineering Documents/alert-notification-fabric-plan.md` |
| Coded | Yes: #286, #292, #298 merged with green CI |
| Declared | Yes: `kubernetes/infrastructure/monitoring/` ← `gitops/infrastructure/monitoring/monitoring-app.yaml` ← `gitops/bootstrap/root-application.yaml` (recursive) |
| Reconciled | Yes by effect (E3); the Argo CD status itself is unobserved (E4) |
| Running | Yes (E2: A1, A2) |
| Verified | Partly: the heartbeat path works (E2, E5); EG17 passed for a silenced Watchdog rule; the component-stop variants are open |

## Open items

1. **EG17 component-stop variants, not run.** The silenced-rule variant
   passed on 2026-09-28 (above). In an approved maintenance window, stop
   Alertmanager, then vmalert, then vmsingle, one at a time, and record the
   time to an external page against the 10-minute target. Steps:
   `docs/runbooks/alert-notifications.md`, "Dead-man's switch (D25)".
2. **Integration token exposed, not rotated.** On 2026-09-28 a screenshot of
   the IRM Heartbeat panel showing the full endpoint URL was shared in an AI
   assistant conversation. The URL carries the integration token, which the
   `page` webhook shares. Anyone holding it could send pings that keep the
   heartbeat alive, or page on-call. The owner decided on 2026-09-28 not to
   rotate it. Rotating means a new token in IRM, re-running IRM bootstrap with
   `apply=true`, and committing the new Secret.
3. **E4, closed 2026-09-29.** Argo CD `monitoring` was Synced/Healthy at
   `d80aee6`, which is later than `5c06e9f`.
4. **The page time has no margin.** From a failure to a page takes about 13
   minutes end to end. If the target is 10 minutes from the failure, not from
   the last ping, then the IRM heartbeat timeout or the Watchdog alert's end
   time needs shortening. Not decided.
5. **31 alert groups firing in IRM (2026-09-29).** The IRM Alert groups page
   showed 31 firing groups over the last 30 days, while the owner's mobile
   view showed 0 assigned to them. Not investigated.
