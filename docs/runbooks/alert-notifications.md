# Alert notification operations

## Safe change procedure

1. Run `python scripts/validate-monitoring-configs.py`; all three pinned images
   must accept their rendered ConfigMap data, and the route test must confirm
   Watchdog terminates at `heartbeat-audit`.
2. Run `python scripts/validate-monitoring-configs.py --self-test`; after a
   clean pass, exactly the broken Alertmanager and PromQL fixtures must be
   rejected.
3. Merge only after CI passes. Confirm the monitoring Application is Synced and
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

## Planned MinIO full restart

A change to any `MINIO_*` variable needs all four MinIO pods deleted at once
(see the comment in `kubernetes/platform/object-storage/04-statefulset.yaml`).
The set then has no write quorum for longer than `MinIOWriteQuorumLost`'s
1-minute hold, so the P0 page fires by design. Lower-severity MinIO alerts
(`MinIODrivesOffline`, `MinIOPodCountLow`) may also fire. How long the set
takes to re-form has not been measured.

This procedure is **unproven**: no restart under an IRM maintenance window has
been run and recorded yet (`docs/operations/alert-notification-implementation-status.md`,
"Durable IRM maintenance-window restart proof: Live evidence required"). The
first real run is that proof; record it as evidence.

Deleting every pod of a stateful set is a high-risk operation (`AGENTS.md`
Section 12). The owner performs it, or an agent performs it only as an
owner-authorized test mutation under `AGENTS.md` Section 4 rule (2) (the owner's
own typed message naming the commands, namespace, resource kinds, identity and
expiry). Record who gave the authorization with the change.

1. Before deleting any pod, open an IRM maintenance window on the
   `veridex-alertmanager` integration. Keep it short (30 minutes at most) and
   state the reason. It mutes **every** P0 page from Alertmanager while it is
   open, so watch Alertmanager yourself until it closes. The Watchdog
   heartbeat uses the same integration: in IRM, open `veridex-alertmanager` →
   Heartbeat and confirm it is still receiving pings while the window is
   open. Whether a maintenance window also mutes a missed-heartbeat alert has
   not been checked; until it has, treat the alert path as dark for the
   window.
2. Delete the pods:
   `kubectl delete pod minio-0 minio-1 minio-2 minio-3 -n veridex-object`.
3. Wait until all four pods are Ready and `MinIOWriteQuorumLost` has resolved
   in Alertmanager.
4. Close the window early, and record its start, end and reason with the
   change.

Do not use an Alertmanager silence instead. Silences live in an `emptyDir`
and are lost if Alertmanager restarts (see above). The alerts still reach
the in-cluster audit sink during the window, which is the record of the
restart.

## Grafana IRM bootstrap

`scripts/irm-bootstrap.py` is the only writer of the Veridex IRM objects:
escalation chain `veridex-platform` (one important `notify_persons` step) and
Alertmanager integration `veridex-alertmanager` routed to it. It creates what
is missing, changes nothing that already matches, and exits 2 on drift rather
than overwriting a change made in IRM. It never prints the webhook URL or the
heartbeat URL. It reads the integration's heartbeat link (IRM creates the
heartbeat with the integration) and exits 1 without writing a Secret if the
link is missing or is not `<integration link>heartbeat/`.

1. Prerequisites: the `GRAFANA_IRM_TOKEN` Actions secret (service account
   `veridex-irm`, IRM roles only, with an expiry) and the responder's IRM
   username. Phone verification and personal notification rules are done by
   each responder in IRM; no API sets them.
2. Actions → **IRM bootstrap** → run with the API URL from IRM → Settings →
   Admin & API and `apply` unchecked. Read the dry-run plan.
3. Re-run with `apply` checked. Download the `alertmanager-irm-webhook`
   artifact: it is already SOPS-encrypted and expires after one day. Commit it
   at `kubernetes/infrastructure/monitoring/alertmanager-irm-webhook.enc.yaml`
   in a reviewed PR. The Secret carries two keys: `url`, read by the `page`
   (P0) receiver, and `heartbeat-url`, read by `heartbeat-audit`. CI check C7
   (`scripts/lint-monitoring-durability.py`) fails any change whose
   Alertmanager config reads a key the committed Secret lacks, so the
   heartbeat receiver and the regenerated Secret must land in the same PR. The
   `page` (P0) receiver reads `url` via `url_file`; the
   monitoring Application renders through ksops, so the directory's
   `kustomization.yaml` must list every manifest (CI enforces this).
4. Re-running with `apply` is safe: same Secret value, new ciphertext (sops
   re-encrypts each run). On `DRIFT`, reconcile the named object in IRM or change the script;
   do not delete and recreate the integration, which issues a new URL.

## Dead-man's switch (D25)

The Watchdog alert is sent to the IRM heartbeat of `veridex-alertmanager`
every 2 minutes (route `group_interval: 1m`, `repeat_interval: 1m`; Alertmanager
only resends on the tick after the repeat interval has passed, so equal values
send every second tick). If pings stop for the heartbeat timeout, IRM raises an
alert on that integration and the `veridex-platform` chain pages.

1. In IRM, open `veridex-alertmanager` → Heartbeat and confirm the timeout is
   10 minutes. The public API cannot set it, so this is a UI setting; record
   who set it and when.
2. After the monitoring Application syncs, confirm the heartbeat shows as
   alive. IRM enforces a heartbeat only after its first ping.
3. EG17 drill, in a maintenance window: stop the pings (scale Alertmanager to
   zero, and separately vmalert, and separately vmsingle) and record the time
   until the external page. The target is 10 minutes. Expect up to the timeout
   plus IRM's check interval (2 minutes in the OnCall source), plus, when
   vmalert or vmsingle stops, the time Alertmanager keeps the last Watchdog
   before it expires.

## Alert delivery check

`scripts/check-alert-delivery.py`, run by Actions → **Alert delivery check**,
proves from live metrics that Alertmanager is delivering. It is read only: GET
instant queries against VictoriaMetrics through Grafana's data source proxy.
Over the chosen window (default 30m) it requires:

| Check | Meaning |
| --- | --- |
| A1 | Alertmanager is up |
| A2 | Its last config reload succeeded |
| A3 | No notification failed on any receiver, IRM heartbeat and `page` included |
| H1 | `heartbeat-audit` sends at the D25 rate: about 1 per minute (2 webhooks, each every 2 minutes). The pre-D25 config sent 0.1 per minute |
| H2 | No 10-minute stretch with fewer than 2 `heartbeat-audit` sends, the gap that makes IRM page |

No data counts as a failure. H1 and H2 need the `receiver_name` label, which
Alertmanager adds only with `--enable-feature=receiver-name-in-metrics`.
Counters restart with the Alertmanager pod, so run the check at least one
window after a rollout. A failed send is counted only after Alertmanager's
retries give up, about one `group_interval` later.

The check shows the pings are sent and accepted (HTTP 2xx). It cannot show that
IRM counts the heartbeat as alive, or the heartbeat timeout: IRM's public API
does not expose either. Read those in the IRM UI.

One-time setup:

1. In Grafana (grafana.veridexeai.com) → Administration → Users and access →
   Service accounts → **Add service account**: name `alert-delivery-check`,
   role **Viewer**.
2. **Add service account token** with an expiry. Copy it once into a local
   file.
3. `gh secret set GRAFANA_READ_TOKEN < token-file`, then delete the file.
4. Run the workflow. HTTP 401/403 means a wrong or expired token, or a role
   below Viewer.

## Quarterly game day

During an approved maintenance window, stop the external heartbeat, then test
vmalert and Alertmanager outages separately. Record timestamps, expected and
actual channels, acknowledgement, resolution, open-incident count, and restore
steps. Never mark the gate passed from configuration review alone.
