# Unit 3 Argo CD Controller-Down Alert — Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `APPROVED` 2026-10-10 for build of D1 and D2 (the rule and its tests) only. Tier 2 round 1 (REQUEST CHANGES) addressed. OD-1 resolved: severity P1, logged only. D3 (live check) follows the merge and sync. Nothing here changes the cluster until the build PR merges |
| Plan ID | `AD-1` |
| Plan revision | `2` (round 1 Tier 2 findings; revision 1 is in Git history) |
| Standard version | `VERIDEX-PLAN-STANDARD` 2.0.1 |
| Owner | Platform Engineering |
| Approver | Repository owner, 2026-10-10 ("proceed with recommendations", in session, answering the recommendation to choose P1 and accept that it is logged only, approve the plan, then build D1 and D2) |
| Created | 2026-10-10 |
| Last revised | 2026-10-10 |
| Target | netcup production cluster, kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, namespace `monitoring`, ConfigMap `vmalert-rules` |
| Governing decisions | AR-1 drill result (`docs/evidence/unit-3/drill-summary-2026-10-09.md`, the drill's outage-visibility gate: no alert fires for a stopped controller); plan AR-1 section 15 (residual risk, severity High); `.claude/CLAUDE.md` sections 4, 5, 10 |
| Parent plan/register | `sequential-service-build-plan-v2.md`, unit 3 |
| Supersedes | None |

This plan designs one alert rule and its tests. It authorizes nothing. The change reaches the cluster only when a reviewed pull request merges and Argo CD syncs it.

# Phase AD-1

## 1. Objective

When the Argo CD application controller is stopped or unscrapeable for more than about two minutes, an alert named `ArgoCDControllerDown` fires and reaches Alertmanager. At P1 it is routed to the alert-sink and lands in Loki; it does not page a person (section 8.1, OD-1). Today none does: during the 2026-10-09 drill a 68 s outage raised no alert, and the existing `ArgoAppReconciliationStale` needs an application to stay OutOfSync for 30 minutes, which a stopped controller does not cause.

## 2. Preconditions and Dependencies

- The `argocd` scrape job (static target `argocd-metrics.argocd.svc:8082`, `kubernetes/infrastructure/monitoring/vmagent-deployment.yaml`) exists. VERIFIED live 2026-10-10: `up{job="argocd"}` has a series, and it read 0 and 1 during the drill window.
- The `argocd-metrics` Service selects only the controller pods (`app.kubernetes.io/name: argocd-application-controller`) and its one endpoint is the controller pod. VERIFIED live 2026-10-10. So `up{job="argocd"} == 0` means the controller is down or unreachable, not another Argo CD component.
- vmalert re-reads rules every 30 s (`--configCheckInterval=30s`) and evaluates every 30 s. VERIFIED in `vmalert-deployment.yaml`.
- The unit-test harness exists: `scripts/validate-monitoring-configs.py` runs every `tests/vmalert/*.test.yml` with the pinned `vmalert-tool`.
- Alertmanager routing, VERIFIED in `kubernetes/infrastructure/monitoring/alertmanager-deployment.yaml`: `severity="P1"` goes to receiver `ops-urgent` (lines 64 to 68), a webhook to the alert-sink only (lines 137 to 140); only `severity="P0"` also reaches the Grafana IRM pager (lines 128 to 134: "P1 only for explicitly paged rules, and no rule is marked that way yet"). No inhibit rule swallows this alert (reviewed 2026-10-10). D3 records the live route.
- Note on evidence: the drill summary states "No `up` series exists for the Argo CD controller". That came from a query with the wrong selector; `up{job="argocd"}` exists (VERIFIED live 2026-10-10). The retained drill evidence is left unchanged and this note corrects it.

## 3. Scope

### 3.1 In Scope

- One alert rule, `ArgoCDControllerDown`, in the existing `argo-reconciliation` group of `vmalert-rules`, and the matching line in the file's header comment.
- A `vmalert-tool` unit test file for it.
- Live read-only checks that the rule is loaded, healthy and not firing.

### 3.2 Out of Scope

- A hung controller that still answers metrics (`up == 1`). There is no signal for it yet; see section 15.
- Liveness probe, resource limits, PodDisruptionBudget, Argo CD repo-server, server, notifications and Redis alerts.
- A live firing test. It needs an outage of about 4 minutes, which is beyond AR-1's harness cap and authorization; it is a separate phase (section 15).
- Alertmanager routing and receivers.

### 3.3 Prohibited Shortcuts

- Editing the rule in the cluster; the change goes through Git and Argo CD.
- Lowering `for:` to make a live test easier. The 2-minute delay exists so a routine restart does not fire the alert.
- Claiming Verified from the unit test alone.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Controller-down alerting | Platform Engineering | `up{job="argocd"}` is 0 or missing for 2 minutes | vmagent scrape result | Alert to Alertmanager at P1 | Alertmanager and the alert-sink | `NEW` |

## 5. Invariants

1. The rule fires only when the `argocd` job target is down or the job's series is gone, for at least 2 minutes. A single failed scrape during a routine restart does not fire it.
2. The rule carries `severity`, `class` and a `summary`, as `scripts/lint-monitoring-durability.py` (C5) requires.
3. Adding the rule changes no other rule. Every existing rule keeps its name, expression, `for:` and labels.
4. The rule file still parses with the pinned `vmalert`; one bad expression would silence every alert, so parsing is a gate.
5. No cluster object is edited by hand.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | `ArgoCDControllerDown` rule and header comment | GitOps manifest | Platform Engineering | `kubernetes/infrastructure/monitoring/vmalert-deployment.yaml` | None | B | S | Independent reviewer | `validate-monitoring-configs.py` (parse), `lint-monitoring-durability.py` (C5) | Declared | EG1 | static | Revert the commit | EG1 PASS |
| D2 | Unit tests for the rule | Test | Platform Engineering | `tests/vmalert/argocd-controller-down.test.yml` | D1 | B | S | Independent reviewer | `vmalert-tool unittest` over eight cases | Coded | EG2 | integration | Revert the commit | EG2 PASS |
| D3 | Live check that the rule is loaded, healthy and quiet | Evidence | Platform Engineering | `docs/evidence/unit-3/alert-ad1-<UTC stamp>/` | D1 merged and synced | B | S | Independent reviewer | Read-only queries | Running | EG3 | live_runtime | Revert D1 | EG3 PASS |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

Named in AR-1 section 15 and in the drill summary as an open finding. This plan adds the acceptance criteria in section 13.

### 7.2 Coded

Met 2026-10-10: D1 and D2 merged in PR #590 (`d216f553`).

### 7.3 Declared

Met 2026-10-10: the rule lives in the `vmalert-rules` ConfigMap inside `vmalert-deployment.yaml`, which the monitoring Application manages.

### 7.4 Reconciled

Met 2026-10-10: the `monitoring` Application is Synced and Healthy at the merge commit `d216f553`.

### 7.5 Running

Met 2026-10-10: vmalert loaded the rule with 0 errors and 0 firing; `vmalert` is 1/1 with a ready EndpointSlice (`docs/evidence/unit-3/alert-ad1-20261010T134027Z/live-check.md`).

### 7.6 Verified

Not claimed by this phase. The rule logic is tested with `vmalert-tool` (D2), but a live firing and delivery has not been shown. Verified needs the separate firing test in section 15.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Argo CD controller-down alert | Yes | Yes | Yes | Yes | Yes | No | `Running` | `Running` | `docs/evidence/unit-3/alert-ad1-20261010T134027Z/live-check.md` |

## 8. Technical Detail

### 8.1 Architecture and Ownership

The rule is added to the existing group, not a new one:

```yaml
- alert: ArgoCDControllerDown
  expr: up{job="argocd"} == 0 or absent(up{job="argocd"})
  for: 2m
  labels:
    severity: P1   # OD-1: P1 is logged only; P0 would page
    class: argo-reconciliation
  annotations:
    summary: "Argo CD application controller is down or not scraped -- no application is being reconciled and drift is not being repaired"
```

This is the repository's own pattern for a scrape-based "component down" alert (`KubeStateMetricsDown`: `up == 0 or absent(up)`). `up == 0` covers a target that fails to scrape; `absent(up{job="argocd"})` covers the scrape job being removed, when `== 0` would match nothing.

Why this signal and not `absent(argocd_app_info)`: both read true during the drill's outage (VERIFIED: `up{job="argocd"}` read 0 and 1, and `absent(argocd_app_info)` read 1 for four 15 s steps). `up` is the repository's standard signal, it distinguishes "target down" from "metric renamed", and the Service selects only the controller. `argocd_app_info` also disappears if an Argo CD upgrade renames it, which would page for the wrong reason.

Owning layer: Kubernetes manifests (the monitoring Application). Not Ansible, because the controller itself is installed by Ansible but its alerting is GitOps.

`for: 2m` and severity P1 are the proposal.

Timing (VERIFIED live 2026-10-10): the `argocd` job uses vmagent's default 60 s scrape interval (raw `up` samples exactly 60 s apart) and vmalert evaluates every 30 s. A stopped controller leaves one `up == 0` sample per minute. Two zero samples 60 s apart keep the rule pending for 90 s, one evaluation short of firing (simulated with the pinned `vmalert-tool`); three zero samples fire. So the rule fires for an outage longer than about 2 minutes, and the fire time is up to about 4 minutes after the stop once vmalert's evaluation delay is counted (the 30 s default is `DOCUMENTED`, not checked). The drill's 68 to 71 s outages left one or two zero samples and would not have fired; the last 30 days hold no span of zeros that would have fired (replayed against vmsingle, 2026-10-10). The two longer gaps in `absent()` (2026-09-15, 36 minutes; 2026-09-20, 27 minutes) coincide with vmagent's own series stopping and no `ALERTS` series being written, so the alert stack was not running and nothing would have fired (a reconstruction, not a replay).

Severity (OD-1): routing is VERIFIED. P1 is delivered to the alert-sink, which records it in Loki; it does not notify a person. P0 also reaches the Grafana IRM pager. A stopped Argo CD controller blocks GitOps and self-heal but does not by itself take a service down, so P1 matches `CoreDNSDown` and `ArgoAppDegraded` handling, but the finding that motivated this plan is only half closed unless someone watches the alert. The owner decides: P1 and accept the gap, or P0 and accept a page, before approval.

The two branches carry different labels: `up == 0` has `job` and `instance`, `absent` has `job` only. If the target goes from down to removed, the alert changes identity and its 2-minute timer restarts. Accepted.

### 8.2 State and Data Model

None. The rule is stateless; vmalert keeps alert state in memory and writes `ALERTS` series to vmsingle.

### 8.3 API and Event Contracts

The alert reaches Alertmanager with labels `alertname`, `severity`, `class`, `job` (from `absent`) or `job` and `instance` (from `up == 0`). No consumer parses `class: argo-reconciliation` beyond routing (ASSUMED; D3 checks the route).

### 8.4 Transactions, Idempotency, and Ordering

A ConfigMap edit applied by Argo CD is idempotent. vmalert picks up the file within 30 s of kubelet projecting the new ConfigMap. Until then the old rules run; nothing is lost.

### 8.5 Runtime and Capacity Model

One extra rule evaluated every 30 s against one series. Negligible against the vmalert limits (150m CPU, 128Mi).

### 8.6 Immutable, Idempotent, and Repeatable Delivery

The change is one Git commit. The unit test runs in CI with the `vmalert-tool` image pinned by digest, the same release as the deployed vmalert, so the test tracks the deployed version. Rollback is a revert.

### 8.7 Agent-Team Loop Charter

Not applicable: single-agent builder with a separate reviewer. Risk tier B. Minimum review tier is 2 (different model or independent reviewer).

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Bad expression in the rule file | vmalert cannot load rules; every alert is silent | CI fails before merge | Builder | `validate-monitoring-configs.py` parses with the pinned vmalert | CI |
| Controller restarts in 15 s, or any outage under about 2 minutes (one or two zero samples) | None | Rule stays quiet | Not applicable | Cases 3 and 4 of D2 | Not applicable |
| Controller down for over 2 minutes | Apps not reconciled | Alert fires at P1 | Operator | Restore the controller; check `scale` and node | This rule |
| Scrape job removed from vmagent config | `up` series disappears | Alert fires through `absent` | Operator | Restore the job | This rule |
| Metrics Service renamed or its selector changed so no pod matches | The static target stays configured, so `up` becomes 0 | Alert fires through `up == 0` (correct: the controller is not scrapeable) | Platform Engineering | Fix the Service | This rule |
| vmagent or vmalert itself is down | No alert | Silence | Operator | The existing Watchdog heartbeat route covers vmalert and Alertmanager | Watchdog |
| vmagent or vmsingle restarts or has a gap | `up` and `absent` briefly unreliable | At most a pending alert that clears (`for: 2m` absorbs a short gap; the absent-based `CapacityMetricsMissing` went pending after the 2026-09-20 recovery) | Not applicable | None needed | Not applicable |
| Early crash loop or flapping (pattern like zero, zero, one repeating) | Controller unstable | Rule never reaches 3 consecutive zeros and stays quiet; a steady CrashLoopBackOff with the 5 minute backoff would fire | Operator | Section 15 | None |
| Controller hung but still serving metrics | `up == 1` | No alert | Operator | Not covered; section 15 | None |
| Alertmanager route drops P1 for this class | Alert stuck at vmalert | Silence | Platform Engineering | D3 reads the route; delivery is shown by the Gate 11 path | None |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Time from controller stop to alert | At most about 4 minutes (derived from the 60 s scrape, 30 s evaluation and 2 minute `for`; not yet measured live) | Firing time minus scale-to-0 time in a future firing test | `ArgoCDControllerDown` | Alerts panel |
| False positives on routine restart | Zero in 30 days | `ALERTS{alertname="ArgoCDControllerDown"}` history | Not applicable | Not applicable |

## 11. Security and Privacy

- Authentication and authorization: no change. D3 uses the read-only identity and the `vm-readonly` route.
- Tenant isolation, network identity, secrets, personal data: not applicable. The rule reads one `up` series.
- Abuse controls: a noisy alert is limited by `for: 2m` and by Alertmanager grouping.
- Audit/custody: the change is a reviewed Git commit.

## 12. Migration and Compatibility

- Current-to-target transition: a new alert appears. No existing alert changes.
- If an Argo CD upgrade renames the `argocd-metrics` Service, the static target stays configured, `up` becomes 0 and the alert fires through `up == 0` until the scrape config is fixed; if the job is removed from the scrape config, it fires through `absent`. That is the intended failure direction.
- Cutover and point of no return: none; revert removes the rule.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The rule is declared and the file still parses | D1, INV-2, INV-3, INV-4 | Declared | `python scripts/validate-monitoring-configs.py --self-test` then without the flag; `python scripts/lint-monitoring-durability.py`; a diff check that no other rule changed | static | Both scripts exit 0; the diff shows one added rule and its header comment | CI run on the PR | Any change to the rules file | `PASS` (CI on PR #590: validate-monitoring-configs and lint-monitoring-durability; one rule added, none changed) |
| EG2 | The rule fires when it should and not otherwise | D2, INV-1 | Coded | `vmalert-tool unittest` via `validate-monitoring-configs.py` | integration | Eight cases pass at `interval: 1m` (the real scrape spacing): healthy quiet; a continuous outage fires with the expected labels (`job`, `instance`); exactly three zero samples fire; exactly two zero samples quiet; one zero sample quiet; a flapping pattern (zero, zero, one repeating) quiet; job removed fires with `job` only; another job down quiet | `tests/vmalert/argocd-controller-down.test.yml`, CI log | Rule or `vmalert-tool` version change | `PASS` (eight cases; CI on PR #590; 17 of 18 independent mutations caught, the survivor is equivalent) |
| EG3 | The rule is loaded, healthy and quiet in the live cluster | D3, INV-5 | Running | Read-only: the vmalert rules API through the `vm-readonly` route; `monitoring` Application status | live_runtime | Application Synced at the merge commit; the rule is listed with health `ok`; state `inactive`; `up{job="argocd"} == 1` at the time; the Alertmanager route for the chosen severity and class `argo-reconciliation` is recorded and matches the VERIFIED Git config | `docs/evidence/unit-3/alert-ad1-<UTC stamp>/` | New revision | `PASS` (docs/evidence/unit-3/alert-ad1-20261010T134027Z/live-check.md) |

## 14. Rollback

### 14.1 Triggers and Authority

Revert if the rule fires falsely twice in a week, or if CI shows it breaks the rule file. The owner authorizes the revert.

### 14.2 Application and GitOps Reversal

`git revert` the commit and merge. Argo CD syncs and vmalert reloads within about a minute.

### 14.3 Database and Data Handling

Not applicable. `ALERTS` series written by the rule expire with vmsingle retention.

### 14.4 Event, Workflow, and Object Handling

Not applicable.

### 14.5 Rollback Verification

The rules API no longer lists `ArgoCDControllerDown`; the other Argo rules are still listed and healthy.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Live firing and delivery not shown. Showing it needs a controller outage of about 4 minutes, longer than AR-1's harness dwell cap (165 s) and outside AR-1's authorization | Medium | The unit test proves the logic; Gate 11 proved the delivery path for the same class | Platform Engineering | Owner to set | A later phase `AD-2`, with its own `AGENTS.md` section 12 authorization (the owner's own interactive message, section 16) |
| A hung controller that still serves metrics raises no alert | Medium | None. A second rule on a reconcile-activity metric needs the metric name read from live `/metrics` first | Platform Engineering | Owner to set | A later phase |
| OD-1 (resolved 2026-10-10: P1 chosen, accepted by the owner): at P1 no person is notified; the alert is logged in Loki only. P0 would page through Grafana IRM | Medium | Operators check the alert-sink or Loki | Owner | Revisit when a paging rule policy exists | A later change |
| `for: 2m` was approved with the plan; tighten after a live firing test | Low | None | Owner | After the firing phase | A later phase |
| A flapping or early crash loop can keep the rule from firing (simulated: zero, zero, one repeating for 17 minutes never fired) | Low | A second rule on `avg_over_time(up{job="argocd"}[10m]) < 0.5` is an option for a later change | Platform Engineering | Owner to set | A later phase |
| Dependent on vmagent, vmalert and Alertmanager being up | Low | The Watchdog heartbeat | Operator | Not applicable | Not applicable |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `tests/vmalert/argocd-controller-down.test.yml` and the CI run | D2, EG1, EG2 | 2 | `integration` | `d216f553` | `vmalert-tool` digest pinned in `validate-monitoring-configs.py` | Not applicable (no cluster) | 2026-10-10 13:14Z to 13:34Z | CI | `validate-monitoring-configs.py` | Git blob in `d216f553` | Repository history | `PASS` | No live firing |
| `docs/evidence/unit-3/alert-ad1-20261010T134027Z/` | D3, EG3 | 2 | `live_runtime` | `d216f553` | Not applicable | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | 2026-10-10 13:34Z to 13:41Z | Builder | Read-only queries | Git blob once merged | Repository history | `PASS` | Does not show a live firing; rules API unreadable, health from vmalert metrics |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1 to EG3 `PASS`
- Required capability maturity: met (`Running`); Verified is not claimed
- Rollback viability: designed, not rehearsed
- Residual-risk authorization: pending
- Evidence Manifest: complete for AD-1; pending merge of the evidence PR
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet created
