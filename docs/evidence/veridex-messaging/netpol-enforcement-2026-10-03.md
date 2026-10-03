# veridex-messaging network policy enforcement: evidence (2026-10-03)

**Result: PASS for T1, T2, T3 and T6.** T4 is covered by T3, T5 is replaced
by T6 (reasons below), and **T7, the web UI, is owner-pending.**

- **Procedure:** `docs/data-plane/veridex-messaging-network-policy-enforcement.md`.
- **Change:** PR #376 (`0458675`, merged 09:29:18Z), owner-confirmed
  ("merge 376"), with owner decision "A": kubelet probe ports admit
  `world`.
- **Probe:** PR #379 (`f9c74ef`) deployed the one-off T6 probe; the
  follow-up PR removed it.
- **Observed by:** Claude Opus, using read-only kubectl, the `vm-readonly`
  metrics route and the probe Job log. No break-glass.

## Results

| # | Test | Result | Evidence (UTC) |
|---|---|---|---|
| T1 | Objects present and valid | PASS | `wave6-safeguards` Synced/Healthy at `0458675`, about 09:33:53. 2 NetworkPolicies (`default-deny-ingress-egress`, `allow-coredns`) and 5 CiliumNetworkPolicies (`nats-peers`, `nats-clients`, `temporal-server`, `gate14-temporal-worker`, `temporal-web`), all `VALID=True`. |
| T2 | Pods healthy for 30 minutes | PASS | Checked every minute from 09:35 to 10:05: nats-0/1/2 and Temporal frontend, history, matching, web and worker all Ready with **0 restarts** (baseline 09:29: all 0). No kubelet probe was dropped. |
| T3 | Temporal end to end | PASS | The heartbeat chain ran 09:28 → 09:43: 16 ticks, at most 61s apart, no seq gap or duplicate, no WARN or ERROR. **Continue-As-New** (generation 5 → 6, seq 1199 → 1200) ran under enforcement. Frontend, matching, history and the `temporal` CNPG path all work. The only alert firing was `Watchdog`, which is always on. |
| T4 | Allowed client path (`veridex-workers` → 7233) | Covered by T3 | The worker reached the frontend throughout T3. The `temporal-workers` netprobe re-runs on that Application's next sync. |
| T5 | Unlabelled pod inside `veridex-messaging` | Not run | The Gate 33 check (`check-wave5-wave6-resolution.py`) allows only the Temporal and NATS workloads to be registered in this namespace, so a probe Job cannot be added there cleanly. T6 checks the same rule from outside. |
| T6 | Deny from another namespace | PASS | Job `drill-messaging-ingress-probe` in `monitoring` (no policy, open egress), 10:26:07-10:26:36. **Controls reachable:** `vmsingle.monitoring:8428`, `temporal-rw.veridex-database:5432`. **Blocked:** `nats:4222`, `temporal-frontend:7233`, `temporal-frontend:7243`, `temporal-history-headless:7234`, `temporal-web:8080`. `RESULT PASS` |
| T7 | Web UI through Traefik | Owner-pending | The owner opens the Temporal UI and sees the `veridex` namespace. `temporal-web` stayed Ready with 0 restarts throughout T2. |

## What this changes

- **O19's test-data-only bound on `veridex-messaging` is lifted.** The
  namespace is enforced, so this is no longer the blocker for Temporal T1a
  or for NATS use. Its other prerequisites still apply: client mTLS for T1a,
  and the unit 54 decision for NATS.
- **With the `world` rules in place, T2 saw no probe drops.** This does not
  show the rules were *necessary*: nothing was tested without them. The
  rules are revisited with Temporal client mTLS.

## Residual

- **Plaintext 7234/7235 admit `world`** (decision A) until client mTLS.
- **Temporal Server and NATS are not scraped by vmagent**, so they have no
  metrics or alerts of their own.
- **`veridex-database` and `veridex-object` are not enforced yet.**
