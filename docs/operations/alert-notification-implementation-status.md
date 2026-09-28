# Alert notification fabric status

Repository controls are implemented against the actual `monitoring` baseline:
Alertmanager 0.34.0, 54 alert rules plus three fabric rules, and 16 groups.

| Capability | Status |
| --- | --- |
| Pinned Alertmanager, vmalert, and vmagent config validation | Implemented |
| Negative validation fixtures | Implemented |
| Severity routing and reserved non-fallthrough watchdog route | Implemented (route test in CI) |
| Notification-failure and vmagent-down meta-alerts | Implemented |
| Detection of vmalert or Alertmanager down, or zero rules loaded | Live (PR #292, `8d866aa`): Watchdog → IRM heartbeat, alive with a 10-minute timeout, pings every 2 minutes, all accepted (`docs/evidence/gap-closure/alert-fabric-d25/live-verification-2026-09-28.md`). EG17 failure drill not yet run |
| Live alert delivery check (A1–A3, H1–H2) | Implemented (PR #298, `5c06e9f`); manual workflow **Alert delivery check**, passed 2026-09-28 |
| Telegram sealed credentials and live delivery | Operator-blocked |
| Grafana IRM escalation chain and integration (API bootstrap) | Applied 2026-09-24 (run 36030674755); re-run converges with no writes (run 36030732181) |
| IRM webhook wired into the P0 `page` receiver (monitoring app on ksops) | Live (PR #188, `ca1ffb3`). Delivery to the owner's phone verified 2026-09-25, owner-attested (`docs/evidence/gates/gate-14/p1-receiver-test-2026-09-25.md`) |
| P1 paging to IRM | Not started: no rule is marked as explicitly paged yet |
| Durable IRM maintenance-window restart proof | Live evidence required |
| One-week budget and 30-day channel SLO gates | Elapsed-time evidence required |

Operator-blocked means no credential, destination identifier, Grafana stack ID,
or approved phone-number processing record exists in this repository. These are
intentional fail-closed conditions, not successful exit gates.
