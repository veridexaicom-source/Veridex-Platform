# Alert notification operations

## Safe change procedure

1. Run `python scripts/validate-monitoring-configs.py --self-test`; both broken
   Alertmanager and PromQL fixtures must be rejected.
2. Run `python scripts/validate-monitoring-configs.py`; all three pinned images
   must accept their rendered ConfigMap data.
3. Inspect the route tree with the pinned image's `amtool config routes` and
   confirm Watchdog terminates at `heartbeat-audit`.
4. Merge only after CI passes. Confirm the monitoring Application is Synced and
   Healthy and record delivery timestamps without copying secret values.

## Telegram activation

Create the bot with BotFather, add it to a private operations chat with only the
permissions required to post, and retrieve the numeric chat ID. Prefer one chat
with P0/P1 and P2 topics. Store `bot_token` and `chat_id` in a SealedSecret;
Alertmanager 0.34 supports both `bot_token_file` and `chat_id_file`. Mount the
secret read-only, then add the receiver and routes in the same reviewed change.
The message must iterate `.Alerts` and include status, severity, namespace,
summary, and runbook. Test firing and resolved notifications, then invalidate a
scratch token and prove the failure alert fires while other routes still work.
Rotate by resealing a newly created token, waiting for healthy reconciliation,
testing it, and revoking the old token.

## IRM, privacy, and maintenance

Store on-call numbers only in Grafana Cloud IRM. Access is limited to on-call
administrators; remove numbers during offboarding and review Grafana as a
third-party processor before enrollment. Configure push → SMS → voice →
secondary timing from the matrix and verify acknowledgement stops escalation.
Use IRM maintenance windows as the durable source of truth; do not depend on
Alertmanager's `emptyDir` silences across pod restarts.

## Quarterly game day

During an approved maintenance window, stop the external heartbeat, then test
vmalert and Alertmanager outages separately. Record timestamps, expected and
actual channels, acknowledgement, resolution, open-incident count, and restore
steps. Never mark the gate passed from configuration review alone.

