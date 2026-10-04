# Temporal client-auth TA-3 PR 1: internal frontend — evidence (2026-10-04)

**Result: PASS. D12 is live and verified.** Temporal's own system worker
uses the internal frontend. The internal frontend accepts only internode
mTLS callers on gRPC, and clients cannot reach it at all. The authorizer is
still off (PR 2). Proof class: `live_runtime`, observed with read-only
kubectl and `vm-readonly`. No break-glass.

- **Plan:** `ta3-build-plan-2026-10-04.md`, PR 1 (D12).
- **Decisions:** gate ledger O28 (drop the `gate14` namespace Job, JWKS
  over in-cluster HTTP, build PR 1).
- **Changes,** each merged after the owner's confirmation:
  - **#426** (`bb096ce`, 17:16:13Z, "merge 426"): the internal frontend,
    the probe rule on 7236, the namespace Job dropped, and `render.py`
    asserts.
  - **#428** (`41dd012`, 17:37:16Z, "merge 428"): the one-off drill Jobs,
    removed by this PR.

## Hardening before merge

| Finding | Fix |
| --- | --- |
| The internal frontend grants every caller system admin (`NewInternalClaimMapper`). Its HTTP port 7246 uses the frontend TLS settings, which don't authenticate the client | Network policy admits 7246 only from Temporal's own server pods, which already hold the internode certificate. Accepted in O28; drill check 6 below |
| Kubelet probes on 7236 would be dropped | 7236 added to the probe rule with 7234 and 7235 |
| CI (namespace contract): with the internal frontend on, the chart re-pointed its `gate14` namespace Job at 7236. The Job holds no internode client certificate, so it would have failed and degraded the `temporal` sync | Job dropped per O28. `render.py` fails if it comes back, or if the internal-frontend service or Deployment goes missing, or `publicClient` returns (each mutation-checked) |
| Drill rehearsal: the reach classifier keyed on curl wording that 8.16 no longer prints, so the control check would have failed | Classifier now uses curl's `time_connect` and exit code; rehearsed against open, closed and black-holed ports and an mTLS server |

## Rollout (#426)

| # | Check | Result |
| --- | --- | --- |
| 1 | Argo CD | `temporal` Synced/Healthy at `bb096ce` |
| 2 | Pods | frontend, history, matching and worker restarted at 17:22. `temporal-internal-frontend-64b5d68c8b-2sfbg` Ready. 0 restarts on every server pod through 17:40 |
| 3 | Config | The live `temporal-config` has an `internal-frontend` service and no `publicClient` |
| 4 | Membership | The internal frontend joined at 17:22:12 and sees frontend, history, matching and worker |
| 5 | System worker | At 17:22:12 it started `temporal-sys-tq-scanner`, `temporal-sys-history-scanner`, `temporal-sys-processor-parent-close-policy`, `default-worker-tq`, the delete-namespace, migration and DLQ activity queues, and `temporal-sys-per-ns-tq` for `gate14`, `veridex` and `temporal-system`. With no `publicClient`, its only route is the internal frontend |
| 6 | Errors | Start-up only: frontend 17:22:12-13 ("not healthy yet"), history 17:22:18-20 (shard ownership). Dial warnings to the old history and matching pod IPs ended 17:23:11 |
| 7 | Heartbeat | Longest age 90s from 17:15 to 17:40 (alert at 180s for 2m). No Temporal alert fired |
| 8 | Namespace Job | Pruned. The `gate14` namespace's per-namespace worker still started (row 5) |

## Drill (#428), 17:40:22Z

| # | From | Check | Result |
| --- | --- | --- | --- |
| 1 | Temporal-component pod | 7236 without a client certificate | `MTLS_REQUIRED` |
| 2 | Temporal-component pod | 7236 with the internode certificate | `TLS_OK` |
| 3 | Temporal-component pod | 7246 without a certificate | `TLS_OK` (recorded, as expected: the O28 residual) |
| 4 | Client pod (web UI labels, no credentials) | frontend 7233 (control) | `REACHED` |
| 5 | Client pod | internal frontend 7236 | `BLOCKED` |
| 6 | Client pod | internal frontend 7246 | `BLOCKED` |

Both Jobs: `RESULT PASS`.

## Residual

- 7246 is open to Temporal's own server pods (O28).
- Temporal Server isn't scraped by vmagent, so there's no server-side
  alert yet (D15, PR 3).
- Live drift: Job `drill-temporal-internode-mtls-2` (TA-1, a PostSync hook,
  so not pruned) is still in `veridex-messaging`.
- Next: PR 2, the authorizer, JWKS, and frontend egress to auth-service.
