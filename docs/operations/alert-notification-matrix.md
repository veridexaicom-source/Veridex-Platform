# Alert notification matrix

Alertmanager owns grouping, inhibition, and channel selection. Grafana Cloud
IRM owns acknowledgement and escalation. Nothing may page unless a responder
can act from the notification or its linked runbook.

| Severity | Response | Active repository path | Target channels | Owner |
| --- | --- | --- | --- | --- |
| P0 | Immediate | `page`, 4h repeat | Telegram + IRM push; SMS 5m, voice 10m only after AM-4 | Primary on-call |
| P1 | Minutes | `ops-urgent`, 4h repeat | Telegram + IRM push for explicitly paged rules | Primary on-call |
| P2 | Same business day | `ops`, 12h repeat | Telegram | Platform Engineering |
| P3 | Review | `review`, 24h repeat | Audit only | Platform Engineering |

## Activation gates

The current receivers write to the in-cluster alert audit sink. External
channels remain disabled until their real sealed credentials and destination
IDs exist. Never commit plaintext tokens, placeholder SealedSecrets, or guessed
chat IDs. SMS and voice remain disabled until durable maintenance windows,
runbook coverage, severity review, and a week inside the paging budget are
recorded as passed.

Target escalation is push at 0 minutes, SMS after 5 unacknowledged minutes,
voice after 10, and the secondary responder after 20. Acknowledgement stops the
chain. Budget: at most 5 human pages per on-call per week and at most 3 paid
attempts per incident; review any breach within five business days.

