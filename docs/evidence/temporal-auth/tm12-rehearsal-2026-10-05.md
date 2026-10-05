# TM-12 rehearsal: auth-service signing-key rotation (2026-10-05)

**Result: PASS. TM-12 is now `VERIFIED`.** auth-service's signing key was
rotated live in three GitOps steps:
- No client call was refused.
- No token refresh failed.
- The Temporal worker never lost its token.
- No Temporal or worker pod restarted.

**One finding:** step 2 stalled on its first attempt, a script defect. The
step-1 pods kept serving, so clients never saw it. It was fixed forward in
Git (#468).

Proof class: `live_runtime`. Read-only kubectl and `vm-readonly` only; no
break-glass, no manual `kubectl` change. The owner ran the script with their
age key and approved every merge. Plan, tool and hardening record:
`tm12-plan-2026-10-05.md`.

## Keys

| | kid |
| --- | --- |
| Retired | `ef51Aj-7E2Y-VxI_ynJxP16dLU_4UlOYCmAKymmwJ7M` |
| Current (only published key) | `ek_gYn4LTdUNrP56D3m6fLUyvNs6-tdtLcmdkfoZ5c0` (RSA-3072) |

## Timeline (UTC)

| Time | Event |
| --- | --- |
| 07:37:56 | Baseline: JWKS 1 kid (`ef51Aj`); refresh failures 33/37 (left over from TM-11); 0 refused calls; 0 restarts |
| 07:50:42 | Step 1, pre-publish (#463, `c8ba887`) merged |
| 07:52:19 | Step 1 rollout done; JWKS `ef51Aj` + `ek_gYn4`. Worker tokens refreshed normally from the new pods |
| 08:12:15 | Step 2, switch (#465, `806f59b`) merged |
| about 08:16 | The first step-2 pod crash-loops (finding below). The step-1 pods keep serving and signing with `ef51Aj` |
| 08:54:59 | Fix forward (#468, `abccb8a`) merged: script fix plus `repair` of the Secret |
| 08:58:07 | Step 2 rollout done. Signing with `ek_gYn4`; JWKS `ek_gYn4` + `ef51Aj` |
| 08:58-09:18 | 20-minute overlap watch: clean |
| 11:10:07 | Step 3, retire (#470, `d4b1b7d`) merged. The owner merged later than the earliest safe time, so the overlap ran about 2h12m |
| 11:12:30 | Step 3 rollout done; JWKS `ek_gYn4` only |
| 11:12-11:43 | 30-minute watch: clean |

## Pass criteria

| Criterion | Result |
| --- | --- |
| No call refused | PASS: `service_errors_unauthorized` increase 0 at every sample; no authorizer-error series |
| No token refresh failure | PASS: `temporal_worker_token_refresh_failures_total` flat at 33/37 throughout |
| Tokens signed with the new key are accepted | PASS: from 08:58:07 every worker token came from step-2 pods; it refreshed about every 2.5 minutes and Temporal accepted each one |
| JWKS correct at each step | PASS: 1 kid, then 2, then 2 (swapped roles), then 1 |
| No heartbeat gap | PASS. Largest age since the last tick: 104s once, just after the switch; otherwise at most 96s. Earlier watches peaked at 95-98s. The alert threshold is 180s |
| No restarts | Temporal worker and frontend 0. auth-service: 0 on every serving pod. The stalled step-2 pod restarted 13 times before the fix; it never served |
| No alert | PASS: only Watchdog and ContainerCPUThrottlingHigh, both present at baseline |

**Correction to the plan:** its validation step 4 said "no gap over 70s".
That bar is below the normal heartbeat age (95-98s at baseline), so it was
set wrong. The real measure is "the heartbeat keeps ticking at its normal
cadence", and that held.

## Finding: step 2 stalled (script defect, fixed)

- **Symptom:** the first step-2 pod failed at start: `build JWKS:
  JWT_NEXT_PUBLIC_KEY_PEM is the same key as the current signing key`
  (VERIFIED, pod log).
- **Cause:** the script deleted the `next_*` keys from the Secret's
  `stringData`. Argo CD's client-side apply never removes a key that
  disappears from `stringData`, so the live Secret kept the stale `next`
  key, which by then was the signing key. The read-only identity can't read
  the Secret, so this is inferred from the log line (ASSUMED, strongly
  supported). The fix made the error go away, which supports it further.
- **Fix:** #468.
  - The script never deletes a slot; it writes `""`.
  - `repair` blanks dropped slots.
  - A test replays the rotation through a simulated client-side apply.
- **Lesson:** removing a Secret key through GitOps needs an explicit empty
  value here. This is in the runbook.

## Residuals

- The waits between steps are not enforced by code; the operator keeps them.
- The worker token's time left dipped to about 68-78s at times (alert at
  under 90s for 1 minute; it never fired). This is the known long-poll dip
  (TM-11 note), not caused by the rotation.
- Token-validation failures still emit no metric (`closure.md`, open items).
  Refused calls were measured with the authorizer counters and the heartbeat.
- The empty slots stay in the Secret as `""`. They do no harm, and keeping
  them is what makes the next rotation safe.
