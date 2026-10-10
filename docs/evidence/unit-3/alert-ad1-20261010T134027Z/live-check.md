# AD-1 D3: live check of ArgoCDControllerDown (EG3)

**UTC:** 2026-10-10 about 13:34Z (merge) to 13:40Z (checks). **Captured by:** builder, read-only identity `veridex-access:veridex-operator` and the `vm-readonly` metrics route; nothing was changed.
**Commit:** PR #590 merged as `d216f5535f47ee6fdc8ca690fa1e946d1ff952a8` (plan #589 `556f2fc5`).
**Target identity:** kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.

## Result: PASS

| Check | Reading |
| --- | --- |
| Application | `monitoring` Synced and Healthy at `d216f5535f47ee6fdc8ca690fa1e946d1ff952a8` |
| ConfigMap | `vmalert-rules` contains `ArgoCDControllerDown` |
| Workload and EndpointSlice | Deployment `vmalert` 1/1; EndpointSlice for Service `vmalert`: `vmalert-7d8dc6f477-nbt67 ready=true` |
| Rule loaded | `vmalert_alerts_firing{alertname="ArgoCDControllerDown",group="argo-reconciliation"}` exists, value 0 |
| Rule health | `vmalert_alerting_rules_errors_total` 0; `vmalert_alerting_rules_last_evaluation_samples` 0 |
| Quiet | No `ALERTS{alertname="ArgoCDControllerDown"}` series (not pending, not firing) |
| Signal present | `up{job="argocd",instance="argocd-metrics.argocd.svc:8082"}` = 1 |
| Alert route | From Git (`alertmanager-deployment.yaml`): `severity="P1"` goes to `ops-urgent`, a webhook to the alert-sink only; only P0 also reaches the pager. The live Alertmanager config was not read separately |

The rule appeared in vmalert's metrics within about a minute of the Argo CD sync, with no pod restart.

## Limitation

This does not show the alert firing or being delivered: that needs a controller outage longer than about 4 minutes and its own authorization (plan AD-1 section 15). The failure tests are unit-level only (`vmalert-tool`). The vmalert rules API is not readable by the read-only identity (services/proxy is forbidden), so rule health comes from vmalert's own metrics.
