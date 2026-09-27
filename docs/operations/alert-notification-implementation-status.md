# Alert notification fabric status

Repository controls are implemented against the actual `monitoring` baseline:
Alertmanager 0.34.0, 54 alert rules plus three fabric rules, and 16 groups.

| Capability | Status |
| --- | --- |
| Pinned Alertmanager, vmalert, and vmagent config validation | Implemented |
| Negative validation fixtures | Implemented |
| Severity routing and reserved non-fallthrough watchdog route | Implemented (route test in CI) |
| Notification-failure and vmagent-down meta-alerts | Implemented |
| Detection of vmalert or Alertmanager down, or zero rules loaded | Coded on branch `claude/veridex-irm-heartbeat-u60fwd` (Watchdog → IRM heartbeat). Blocked on an `apply` run of IRM bootstrap to produce the `heartbeat-url` Secret key; not live |
| Telegram sealed credentials and live delivery | Operator-blocked |
| Grafana IRM escalation chain and integration (API bootstrap) | Applied 2026-09-24 (run 36030674755); re-run converges with no writes (run 36030732181) |
| IRM webhook wired into the P0 `page` receiver (monitoring app on ksops) | Live (PR #188, `ca1ffb3`). Delivery to the owner's phone verified 2026-09-25, owner-attested (`docs/evidence/gates/gate-14/p1-receiver-test-2026-09-25.md`) |
| P1 paging to IRM | Not started: no rule is marked as explicitly paged yet |
| Durable IRM maintenance-window restart proof | Live evidence required |
| One-week budget and 30-day channel SLO gates | Elapsed-time evidence required |

Operator-blocked means no credential, destination identifier, Grafana stack ID,
or approved phone-number processing record exists in this repository. These are
intentional fail-closed conditions, not successful exit gates.
