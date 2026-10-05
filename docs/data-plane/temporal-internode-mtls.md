# Temporal internode mTLS — test procedure and rollback

Phase TA-1 of `docs/Engineering Documents/temporal-client-auth-plan.md`
(deliverables D5-D7, gate EG2). It is a high-risk change under CLAUDE.md
section 12 (networking, auth and secrets): **merging it is the change.**

## What changes

| Object | Change |
| --- | --- |
| `kubernetes/platform/workflow/temporal/04-internode-tls.yaml` | **New** Certificate `temporal-internode-tls` from the existing `temporal-ca` Issuer. Usages serverAuth and clientAuth. SAN `temporal-internode.veridex-messaging.svc`. 90-day lifetime, renewed 30 days before expiry. Sync-wave -2. |
| `gitops/vendor/temporal/values.yaml` | `global.tls.internode`: server `requireClientAuth: true` with the internode CA; client `serverName` and the same CA. The internode Secret is mounted whole into every server pod. |
| `kubernetes/platform/workflow/temporal/temporal.yaml` | Re-rendered by `render.py`. The config gains the `internode` block, and the 4 server Deployments gain the mount and a new config checksum, so **all four restart**. The web UI, the schema Job and the namespace Job are unchanged. |
| `gitops/vendor/temporal/render.py` | New assertion: the rendered config requires internode client certificates; every server Deployment mounts the whole internode Secret at `/etc/temporal/tls/internode`; the schema Job and web UI never reference it. |

**Unchanged:**
- Frontend TLS stays server-only (gate ledger O22, D3: tokens, not client
  certificates).
- No new CA, and `temporal-ca`'s key stays in `veridex-messaging`.
- The network policies already admit all ports between Temporal pods.

## Facts relied on

- **DOCUMENTED** (Temporal configuration reference, `tls`): with internode
  client authentication, the internode server certificate is also the
  client certificate between services. It must therefore carry both
  serverAuth and clientAuth, and be on every role.
- **VERIFIED** (render, 2026-10-03): the rendered config and pod specs are as
  in the table above, and every `render.py` assertion passes.
- **VERIFIED** (Temporal v1.31.2 source and the live probe, 2026-10-03):
  ringpop membership (6933-6939) is **not** covered by the internode block.
  - `common/membership/ringpop/factory.go` opens a plain TCP listener unless
    the dynamic-config setting `system.enableRingpopTLS` is true. Its default
    is `false` (`common/dynamicconfig/constants.go`), and our dynamic config
    was empty.
  - The first T4 run agreed: 6934 never answered a TLS ClientHello.
- **The follow-up change** sets `system.enableRingpopTLS: true`, which uses
  the same internode TLS config. The setting is read once at start-up, and
  the chart's pod checksum covers only the main config. So `render.py` now
  also stamps every server pod with `checksum/dynamic-config`, and a
  dynamic-config change restarts the services.

## Current state (2026-10-03, before TA-1)

- Temporal 1.31.2: frontend, history, matching and worker, 1 replica each.
- Internode traffic is plaintext.
- `veridex-messaging` is enforced, and admits `world` on 7234/7235 (decision
  "A").
- The heartbeat worker (generation 6) is the only client.

**Since then (2026-10-04):** internode mTLS is live (TA-1, EG2 PASS). The
internal frontend (7236) was added (TA-3). History, matching and the
internal frontend probe their own port over loopback (TA-4a). `world` is no
longer admitted on 7234/7235/7236; it stays on 7233 only (TA-4b). See
`docs/evidence/temporal-auth/`.

## Failure modes

| Failure | Symptom | Response |
| --- | --- | --- |
| Pods on old and new config overlap during the restart | Brief internal RPC errors; heartbeat ticks delayed by up to a few minutes | Expected. It converges once all four run the new config. |
| Certificate not issued | Argo CD waits at wave -2 (Certificate not Ready); Temporal is untouched | Fix the Certificate; nothing else changed |
| Certificate missing a usage, or wrong SAN | Services cannot reach each other; workflows stall; `TemporalWorkerHeartbeatStale` | Revert |
| A service config error | A pod crash-loops | Revert |

**Blast radius:** Temporal Server only. Workflow history is in PostgreSQL and
is not touched.

## Live test (after `temporal` is Synced at the merge commit)

| # | Test | Pass condition |
| --- | --- | --- |
| T1 | Certificate | `temporal-internode-tls` Ready. Its Secret holds a certificate with serverAuth, clientAuth and the SAN, signed by `temporal-ca`. |
| T2 | Services healthy | Frontend, history, matching and worker Ready, and restarts settle to 0 new, for 30 minutes |
| T3 | Workflows continue | The heartbeat resumes after the restart with no seq gap or duplicate; no TemporalWorker alert fires |
| T4 | mTLS enforced (re-run as a PostSync hook after ringpop TLS, so it tests the restarted pods) | A one-off probe Job, curl 8.16.0 pinned by digest, classifies each port's TLS handshake as follows. The classifier was rehearsed locally on 2026-10-03 against `openssl s_server -Verify 1`. **History 7234 and matching 7235:** without a client certificate `MTLS_REQUIRED`; with the internode certificate `TLS_OK`. **Frontend 7233:** without a client certificate `TLS_OK` (server-only by design). **Membership 6933/6934/6935:** without a client certificate `MTLS_REQUIRED`; 6934 with the internode certificate `TLS_OK`. |

## Rollback

Revert the pull request. The four services restart without internode TLS,
and the Certificate and its Secret are pruned. Workflow history is
unaffected.
