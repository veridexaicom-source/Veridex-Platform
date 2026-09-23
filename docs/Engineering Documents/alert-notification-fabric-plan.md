# Alert Notification Fabric — World-Class Delivery Plan
## Telegram · Grafana Mobile Push · SMS · Voice (WhatsApp excluded)

Status: PROPOSED — plan only, nothing deployed.
Owner: Platform Engineering.
Applies to: `k3s/manifests/observability/alertmanager/`, `k3s/manifests/observability/apps/vmalert-app.yaml`,
`gitops/infra/cilium/network-policies.yaml`, `docs/runbooks/alerting-and-observability.md`.

---

## 0. Current state (evidence, origin/main)

- vmalert (chart `victoria-metrics-alert` 0.42.0) evaluates 66 rules in 13 groups, all inline under
  `server.config.alerts.groups` in `k3s/manifests/observability/apps/vmalert-app.yaml`.
- Alertmanager v0.28.1, single replica, `--cluster.listen-address=` (clustering off), `emptyDir` state.
- Receivers today: `grafana-irm` (webhook_configs → Grafana Cloud IRM, `send_resolved: true`),
  `default` and `platform-alerts` (slack_configs, `api_url_file` → sealed Slack Incoming Webhook).
- Routing: root group_by `[alertname, severity, namespace]`, group_wait 30s, group_interval 5m,
  repeat_interval 12h; critical → grafana-irm + platform-alerts; warning → platform-alerts.
- Secrets: `alertmanager-webhook-url` (Slack) and `alertmanager-grafana-irm-webhook`, both SealedSecrets,
  minted by `.github/workflows/seal-alertmanager-webhook.yml` and `seal-grafana-irm-webhooks.yml`.
- Egress: `allow-alertmanager-webhook-egress` (CiliumNetworkPolicy, ns observability,
  endpointSelector `app.kubernetes.io/name: alertmanager`, toEntities `world`, TCP 443) already
  covers every HTTPS provider in this plan — **no new egress policy is required**.
- Absent today: Telegram, SMS, voice, mobile push paging, dead-man's switch, per-channel delivery alerting
  beyond `integration="webhook"`, durable silences.

## 1. Architecture decision

**Alertmanager decides WHAT. An escalation engine decides WHO and HOW HARD to wake them.**

Alertmanager keeps grouping, dedupe, inhibition and resolution. It does not do "call until acknowledged" —
no Alertmanager receiver can escalate, retry against a human, or stop on acknowledgement.
Grafana Cloud IRM is already integrated (`grafana-irm` receiver + sealed URL + a live-verified
activation script) and provides mobile push, SMS and call routing with escalation chains — so it is the
escalation engine, not a new component.

| Decision | Chosen | Rejected alternative | Why |
|---|---|---|---|
| DR-1 SMS + voice | Grafana Cloud IRM escalation chain | Alertmanager → Twilio/Nexmo webhook shim service | A shim is a new deployment, new secrets, new failure mode, and still no acknowledgement/escalation model. Grafana documents Twilio-backed custom SMS/call routing *inside* IRM if routing control is needed later. |
| DR-2 "Mobile Grafana" | Grafana Cloud IRM mobile app push (escalation step) | Grafana-managed alert rules pushing to the Grafana mobile app | Grafana-managed rules would be a second alerting stack evaluating the same metrics — dual ownership, duplicate pages. Explicitly out of scope. |
| DR-3 Telegram | Alertmanager-native `telegram_configs` | Bot service / custom webhook shim | Native receiver in v0.28.1: `bot_token_file`, `chat_id`, `message_thread_id`, `parse_mode`, `send_resolved`. Zero new components. |
| DR-4 WhatsApp | Excluded | — | Requested exclusion; also has no native Alertmanager receiver, so including it would force exactly the shim DR-1 rejects. |

### Severity → channel matrix (target state)

| Severity | Telegram | Slack | IRM mobile push | SMS | Voice call | Meaning |
|---|---|---|---|---|---|---|
| critical | yes | yes | yes (0m) | yes (5m unacked) | yes (10m unacked) | Human action required within minutes; SLO burn or safety/security |
| warning | yes | yes | no | no | no | Action required in business hours; ticketed |
| info | optional | no | no | no | no | Context only; never pages |

Sequencing constraint: **SMS and voice are not enabled in production until Phase AM-4's noise controls
(severity re-triage, inhibition proof, durable maintenance windows, paging budget) have passed.**

## 2. Processes Activated

Registered names below match the Service Index in `eng-design/sequential build/00 - Overview & Reference.md`
by **name, never by number** (registry numbers collide across phases).

| Process | Registry status today | This plan |
|---|---|---|
| 133 Incident Response | Activated (Phase 3a #61, Phase 8a #61) | Extended: from notify-only to paging-grade delivery with acknowledgement and escalation |
| 166 Async Notification Delivery | Not scheduled as this item | Activated: the channel-agnostic delivery fabric, its failure detection and its SLO |
| 143 Planned Maintenance Management | Not scheduled | Activated: durable silences / maintenance windows (prerequisite for voice paging) |
| 132 Budget Burn Tracking | Activated (Phase 3e #62, combined) | Consumed: burn-rate alerts become the primary page source once the SLO recording rules are restored |
| 131 SLO Monitoring | Not scheduled as a discrete item | Dependency (see §4): page-worthy alerting needs real SLIs; tracked separately |
| 139 Resource Quota Monitoring | Activated | Consumed: capacity alerts feed the fabric |
| Excluded | 168 Mobile Push Notifications, 169 Web Push Notifications | Product/user-facing channels (Phase 2.5 client surface), not platform ops paging. Kept separate deliberately: different audience, different failure semantics. |

---

## Phase AM-1 — Notification model, routing skeleton, safe change control

**Objective.** One declarative notification model (severity × channel × response expectation) and a
change-control gate that makes every later channel edit safe to merge into selfHeal-enabled Applications.

**Scope.** In: severity taxonomy, routing tree, inhibition model, CI validation, per-receiver
delivery-failure alerting, removal of dead config. Out: any new channel; IRM escalation design; SLO work.

**Processes Activated.** 166 (Async Notification Delivery).

**Deliverables.**
- **D1** `docs/operations/alert-notification-matrix.md` — severity × channel × response-time matrix, owner per row, and the rule "nothing pages that a human cannot act on".
- **D2** Routing refactor in `k3s/manifests/observability/alertmanager/config.yaml`: `matchers:` instead of legacy `match:`; per-severity sub-routes with `repeat_interval` 4h (critical) / 12h (warning); explicit watchdog route reserved (populated in AM-5).
- **D3** Inhibition model: add a shared `alertgroup` label to warning/critical pairs (cert expiry, cilium identities, container memory/OOM) and switch to `source_matchers`/`target_matchers` with `equal: [alertgroup, namespace]`. Label must exist on **both** sides — an absent label matches empty, which over-suppresses. **Naming conflict (2026-09-23):** vmalert already sets `alertgroup` on every alert to its rule-group name (`-disableAlertgroupLabel` is off), so this label needs a different name, e.g. `inhibit_group`, or it is live on every rule the moment an `equal: [alertgroup, …]` inhibit rule exists.
- **D4** CI validation job: render the Alertmanager ConfigMap → `amtool check-config`; render vmalert rules → `vmalert -dryRun -rule=/dev/stdin` against a **pinned image digest**. Merge-blocking.
- **D5** Per-receiver delivery-failure alerting: `increase(alertmanager_notifications_failed_total{integration=~"slack|telegram|webhook"}[5m]) > 0`.
- **D6** Runbook sync: `docs/runbooks/alerting-and-observability.md` channel section + regenerate the group index from the rules file (it currently lists 6 of 13 groups).
- **D7** Cleanups: remove the dead `smtp_smarthost: localhost:25` global, remove the `alertmanager-noop` Deployment/Service **after** it has been used once as the failure-injection fixture in EG3.

**Technical detail.** The 4 unbound `kube_job_status_failed > 0` rules (`VaultBackupCronJobFailed`,
`MemgraphBackupCronJobFailed`, `QdrantBackupCronJobFailed`, `MeilisearchBackupCronJobFailed`) are fixed in
this phase with `and (time() - kube_job_status_start_time{...} < N)`; with `failedJobsHistoryLimit: 3` a
single transient failure otherwise keeps a **critical** firing for days. `OutboxDeadLetterQueueNonEmpty`
moves to the `docintel_dlq_depth` gauge (the lifetime counter latches forever). The sticky restart rules
(`CiliumAgentRestarting`, `ContainerOOMKilled`) get a shorter lookback window — **not** a larger `for:`,
which would only delay detection while leaving the hour-long tail in place.

**Exit Gate.**
- **EG1** CI fails on a deliberately malformed Alertmanager fixture and passes on the real config (negative + positive test, both recorded).
- **EG2** A synthetic critical + warning pair proves inhibition: the warning is suppressed while the critical is active, and appears after the critical resolves.
- **EG3** A deliberately failing receiver (the noop endpoint, before deletion) produces an increase in `alertmanager_notifications_failed_total` and fires D5 within 5 minutes, while Slack/IRM delivery continues unaffected.
- **EG4** `amtool` route-tree assertion: no route falls through to a receiver that was not explicitly intended.

**Rollback.** Single commit revert. Alertmanager's last-good config continues serving if a new config fails
to load — verify this behaviour on the pinned v0.28.1 image before relying on it, and record the result.
No persistent state is touched.

---

## Phase AM-2 — Telegram channel

**Objective.** A free, rich, fast, human-readable channel for warnings and criticals that requires no new component.

**Scope.** In: bot, sealed token, receiver, routing, message format, chat topology, rotation, verification.
Out: SMS/voice; escalation; product-facing push.

**Processes Activated.** 166 (continues).

**Deliverables.**
- **D8** `docs/runbooks/telegram-notifications.md` — bot creation (@BotFather), chat and topic IDs, adding the bot to the chat, least-privilege notes, and the rotation procedure.
- **D9** `.github/workflows/seal-telegram-bot-token.yml` modelled on `seal-alertmanager-webhook.yml` (repo secret `TELEGRAM_BOT_TOKEN` → SealedSecret `alertmanager-telegram-bot`, ns observability), producing `k3s/manifests/observability/alertmanager/telegram-bot-secret.yaml`.
- **D10** Receiver `telegram` in the Alertmanager config (fields below), wired to critical + warning routes.
- **D11** Deployment volume + mount (`/etc/alertmanager-telegram`, readOnly) and kustomization entry.
- **D12** Chat topology decision: one chat with `message_thread_id` per severity, or two chats — recorded with rationale (topic IDs are configuration, not secrets).
- **D13** Verification evidence: `alertmanager_notifications_total{integration="telegram"}` increments for firing and resolved; screenshots/IDs recorded in the phase record.

**Technical detail — receiver (fields verified against Alertmanager v0.28.1 docs).**
```yaml
- name: 'telegram'
  telegram_configs:
    - bot_token_file: '/etc/alertmanager-telegram/bot_token'   # mutually exclusive with bot_token
      chat_id: <CHAT_ID>
      message_thread_id: <TOPIC_ID>        # optional; omit if single-thread chat
      parse_mode: 'HTML'                   # MarkdownV2 | Markdown | HTML | plain
      send_resolved: true                  # default true
      message: |-
        <b>{{ .CommonLabels.alertname }}</b> ({{ .CommonLabels.severity }})
        {{ range .Alerts }}{{ .Annotations.summary }}
        ns: {{ .Labels.namespace }} | status: {{ .Status }}
        {{ end }}
      http_config: {}
```
Egress: no change needed — `allow-alertmanager-webhook-egress` already permits `world:443` for the
Alertmanager pod, which covers `api.telegram.org`.

**Exit Gate.**
- **EG5** Synthetic warning and synthetic critical both arrive in Telegram within 60s of the Alertmanager send, with correct severity rendering; the resolved notification for each is observed.
- **EG6** Telegram delivery failure is detected by D5 within 5 minutes of an induced failure (revoked/invalid token in a scratch receiver), and Slack/IRM delivery is unaffected.
- **EG7** CI validation passes; the `alertmanager` ArgoCD Application is Synced + Healthy after merge; pod restart count unchanged.

**Rollback.** Remove the `telegram` route from the routing tree (one commit) — delivery to Slack/IRM is
unaffected because the receiver is additive. Then remove the receiver, the mount, and the SealedSecret.
Rotate/revoke the bot token in Telegram; no data loss.

---

## Phase AM-3 — Grafana Cloud IRM paging: mobile push → SMS → voice

**Objective.** Wake the right human when it matters, stop when they acknowledge, and prove it works end to end.

**Scope.** In: IRM integrations, on-call schedule, escalation chain, notification policy, device registration, PII handling, cost guardrails, live verification. Out: product push (168/169); WhatsApp; Alertmanager-installed escalation logic.

**Processes Activated.** 133 (Incident Response — extended to paging-grade).

**Deliverables.**
- **D14** IRM configuration record; escalation policy as code where the Grafana Terraform provider supports it (pin the provider version and confirm resource names against that version's docs before writing HCL — do not assume names).
- **D15** Alertmanager routing: critical → `grafana-irm` remains the sole paging path; payload carries `severity`, `namespace`, `runbook_url` and a dashboard link so the page is actionable on the phone.
- **D16** Escalation chain table: push at 0m → SMS at 5m unacknowledged → voice at 10m → secondary at 20m; acknowledge stops the chain. Recorded as expected timings, per severity.
- **D17** Contact/PII handling record: on-call phone numbers stored in Grafana Cloud; who can read them, least-privilege, retention and offboarding, and the fact that this is third-party processing. Reviewed before the first number is added.
- **D18** Cost guardrails: per-channel cost table, monthly SMS/voice budget, per-incident page cap, and a rule alerting on abnormal notification volume.
- **D19** `docs/runbooks/grafana-cloud-irm-operations.md` extended with the paging-path test, the escalation timing table, and the acknowledgement drill.

**Exit Gate.**
- **EG8** One synthetic critical, run in a maintenance window, produces: mobile push ≤60s, SMS ≤5m if unacknowledged, voice call ≤10m if unacknowledged — with timestamps recorded from that single run.
- **EG9** Acknowledgement within 60s halts escalation at the acknowledged step (proved by a run in which only push fires).
- **EG10** The resolved payload closes the IRM alert group; zero residual open alerts after the test.
- **EG11** A deliberately noisy multi-alert event produces exactly one page (grouping + inhibition proof).
- **EG12** Every production page in the first month has a written post-page review within 5 business days.

**Rollback.** Disable the SMS and voice escalation steps in IRM (configuration, immediate) — push and every
Alertmanager channel keep working. Then revert the routing commit. No data loss; phone numbers can be
deleted from IRM.

---

## Phase AM-4 — Noise, cost and maintenance-window controls (gate for voice)

**Objective.** Make paging proportional to impact, and make planned work silent by construction.

**Scope.** In: severity re-triage, alert-quality CI gate, runbook coverage, durable silences/maintenance windows,
paging budget and reporting. Out: new channels.

**Processes Activated.** 143 (Planned Maintenance Management).

**Deliverables.**
- **D20** Rule-quality gate in CI: every rule carries `severity`, `summary`, `runbook_url`; no lifetime-counter latching; `for:` present unless allowlisted; pageable pairs carry `alertgroup`.
- **D21** Runbook coverage: `runbook_url` added to every pageable rule (today 0 of 66 have one, and 55 of 66 reference no doc at all).
- **D22** Durable maintenance windows: decide and implement — Alertmanager state on a PVC vs IRM maintenance windows. Today silences live in `emptyDir` and are lost on every pod restart, which is unacceptable once a silence is the only thing standing between maintenance and a 3am phone call.
- **D23** Paging budget: target maximum pages per on-call per week, a weekly report, and a rule that fires on abnormal paging volume.
- **D24** Severity re-triage: the current 39 critical / 27 warning split is not a paging taxonomy — re-triage to the set that genuinely requires human action within minutes, with a written rationale per remaining paging rule.

**Exit Gate.**
- **EG13** A silence (or IRM maintenance window) survives an Alertmanager pod restart and continues to suppress SMS/voice for its duration — measured, not assumed.
- **EG14** CI fails when a pageable rule lacks `runbook_url`; the real ruleset passes.
- **EG15** Re-triage complete: the page-worthy set is enumerated with rationale, and the reduction from 39 criticals is recorded.
- **EG16** One week of production paging volume measured and within the D23 budget.

**Rollback.** Revert individual commits. Severity changes are label-only and reversible; the PVC change is
the only structural item — revert to `emptyDir` if it causes scheduling problems, accepting silence loss.

---

## Phase AM-5 — Assurance: dead-man's switch, meta-monitoring, channel SLOs

**Objective.** Prove the fabric is alive, and detect channel-level degradation before a human notices.

**Scope.** In: watchdog + external heartbeat, self-monitoring of the evaluation path, per-channel delivery SLO,
quarterly game day, documentation regeneration. Out: alertmanager HA clustering (deliberately deferred).

**Processes Activated.** 166 (closes the loop), 133 (drill).

**Deliverables.**
- **D25** Watchdog alert (`vector(1)`) + a **dedicated route that matches it first**, with a short `repeat_interval` (~5m) aligned to the heartbeat interval and `continue: false` so it never reaches Slack — otherwise a 5m repeat spams the channel or a heartbeat integration expecting 5m pings false-pages. New sealed heartbeat URL + workflow; IRM-side Heartbeat integration creation documented as an operator step.
- **D26** Meta-monitoring: scrape annotations for **vmalert and vmagent** (neither is scraped today — the charts' default `podAnnotations` is empty), `up == 0` / `absent()` rules for vmalert, vmagent, VictoriaMetrics, Alertmanager, kube-state-metrics, node-exporter, plus a **loaded-rules-count guard**. `vmalert_config_last_reload_successful` alone is insufficient: the day-one incident was a *successful* reload of `groups: []`.
- **D27** Per-channel delivery SLO and weekly channel-health report derived from `alertmanager_notifications_total/failed_total` by `integration`.
- **D28** Quarterly game-day runbook: scale Alertmanager (and separately vmalert) to zero in a maintenance window; verify the external page arrives; verify every channel still delivers; record evidence in the phase record.
- **D29** Alert index regeneration job so the runbook's group/alert table is generated from the rules file and cannot drift again.

**Exit Gate.**
- **EG17** Stopping the watchdog heartbeat produces an external page within 10 minutes (drill evidence).
- **EG18** Scaling Alertmanager to zero in a maintenance window produces an external page and misses no real alert (drill evidence).
- **EG19** Emptying the rules ConfigMap in a test triggers the loaded-rules guard (negative test).
- **EG20** 30 consecutive days of green channel-health report with zero unnoticed delivery failures.

**Rollback.** Remove the watchdog route and receiver (one commit); remove the meta-rules group. The drill is
inherently reversible (scale back up).

---

## 3. Cross-phase risks

| Risk | Mitigation |
|---|---|
| A bad Alertmanager commit rolls out immediately (selfHeal + prune on both Applications) | D4 CI validation in AM-1 lands before any routing edit |
| Paging fatigue / 3am call storms erode trust in the channel | AM-4 gates production SMS/voice; paging budget; severity re-triage |
| Cost surprise from SMS/voice | D18 budget + volume rule; per-incident cap |
| PII (personal phone numbers) in a SaaS | D17 review before the first number is registered |
| New channel silently never delivers (the day-one rules incident class) | D5 per-channel failure alert + D27 channel SLO + EG5/EG6 |
| Total alerting outage (vmalert/Alertmanager down) | D25 watchdog + D26 self-monitoring; AM-5 drills |
| Registry drift (this plan's process names vs the Service Index) | Names above are from `00 - Overview & Reference.md`; re-resolve by name at brief time |

## 4. Dependencies and out-of-scope

- **SLO dependency:** paging-grade alerting is only as good as what it pages on. The documented SLO program
  (`docs/operations/platform-slo-catalog.md`, 13 recording rules + burn alerts) is **not present in
  `origin/main`** and the dashboard queries series nothing produces. Restoring it is a separate workstream;
  until then, paging fires on threshold rules only.
- **Not in this plan:** Alertmanager HA clustering (single replica is acceptable while the dead-man's switch
  covers total outage), Grafana-managed alert rules, WhatsApp, a bespoke Twilio/Nexmo shim service, and any
  change to product-facing push notifications (processes 168/169).

## 5. Success measures

MTTA per severity; pages per on-call per week; percentage of pageable alerts with a runbook; per-channel
delivery latency and failure rate; watchdog drill pass rate; number of undocumented alert-path changes
(target: zero — CI-enforced).
