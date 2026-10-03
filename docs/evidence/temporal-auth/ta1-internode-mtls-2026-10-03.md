# Temporal client-auth TA-1: internode mTLS — evidence (2026-10-03)

**Result: PASS. EG2 is met.** All traffic between Temporal services, gRPC
and ringpop membership alike, now uses TLS and requires a client
certificate from the Temporal CA. Workflows ran through both restarts with
no lost or duplicated tick.

- **Plan:** `docs/Engineering Documents/temporal-client-auth-plan.md`, Phase
  TA-1 (D5-D7, EG2).
- **Procedure:** `docs/data-plane/temporal-internode-mtls.md`.
- **Changes**, each merged after explicit owner confirmation:
  - **#387** (`91fa820`, "merge 387"): Certificate `temporal-internode-tls`
    and `global.tls.internode` with `requireClientAuth: true`.
  - **#390** (`c954972`, "merge 390"): `system.enableRingpopTLS: true`, and
    `render.py` stamps `checksum/dynamic-config` so a dynamic-config change
    restarts the services.
- **Probes:** #389 ran the one-off T4 probe; #390 re-ran it as a PostSync
  hook; the follow-up PR removed it.
- **Observed by:** Claude Opus, using read-only kubectl (pods, logs, the
  Certificate, Argo CD status). No break-glass.

## The membership finding

The first T4 run showed ringpop membership (6934) **did not answer a TLS
ClientHello**. Owner asked to "verify conclusively". VERIFIED from the
Temporal v1.31.2 source and the deployed config:

- `common/membership/ringpop/factory.go` uses `tls.Listen` only if dynamic
  config `system.enableRingpopTLS` is true, and `net.Listen("tcp")`
  otherwise.
- The default is `false` (`common/dynamicconfig/constants.go`), and the
  `temporal-dynamic-config` ConfigMap was empty.

So internode TLS covered gRPC but not membership. #390 closed the gap.

A trap fixed along the way: the chart's pod checksum covers only the main
config, and this setting is read once at start-up, so on its own the change
would have deployed and done nothing. `render.py` now stamps and asserts
`checksum/dynamic-config`. Removing the stamp fails the render (checked).

## Results

| # | Test | Result | Evidence (UTC) |
|---|---|---|---|
| T1 | Certificate | PASS | Certificate `temporal-internode-tls` is Ready, notAfter 2027-01-01T14:28:10Z, issued from `temporal-ca` (the spec asks for serverAuth, clientAuth and SAN `temporal-internode.veridex-messaging.svc`). The issued certificate was not read directly: read-only access cannot read Secrets. Its properties are proven by T4 instead: curl verified the server against the CA and SAN (server use), and the servers accepted it as a client certificate (client use). |
| T2 | Services healthy for 30 minutes | PASS, both restarts | **#387:** frontend, history, matching and worker restarted 14:28:15; 0 restarts to 14:59, and 0 errors and 0 TLS errors from 14:30. **#390:** restarted 16:30:29; 0 restarts to 17:01, and 0 errors and 0 TLS errors from 16:31:30. |
| T3 | Workflows continue | PASS, both restarts | Heartbeat at most 61s between ticks across each restart, no seq gap or duplicate. 32 ticks for #387 and 33 for #390 in the windows checked. |
| T4 | mTLS enforced | PASS | PostSync probe `drill-temporal-internode-mtls-2`, 16:30:35 (curl 8.16.0 / OpenSSL 3.5.2; classifier rehearsed locally against `openssl s_server -Verify 1`). gRPC: history 7234 and matching 7235 give `MTLS_REQUIRED` without a certificate and `TLS_OK` with the internode certificate. Frontend 7233 gives `TLS_OK` without one (server-only by design, O22 D3). Membership: frontend 6933, history 6934 and matching 6935 give `MTLS_REQUIRED` without a certificate; 6934 gives `TLS_OK` with it. `RESULT PASS`. |

## Transient errors during the first restart (#387), all explained

Between 14:28:16 and 14:29:16, while old and new pods overlapped:

- `tls: first record does not look like a TLS handshake`: new TLS clients
  dialled the old plaintext matching pod. This also showed the new pods
  require TLS.
- `dial tcp 10.44.4.142:7235: i/o timeout`: the old matching pod lingered in
  the membership ring for about a minute.
- `shard status unknown`: normal while history starts.

Nothing recurred after 14:29:16. The second restart (#390) logged no errors
after 16:31:30.

## Residual and follow-ups

- **Temporal warns** "Not using any authorizer and flag `--allow-no-auth` not
  detected" and that future versions will require one or the other. Phase
  TA-3 adds the authorizer; until then, check this before any Temporal
  upgrade.
- **The internode private key is mounted on all four server pods** (the same
  pattern as the frontend key; same ServiceAccount and namespace).
- **The `world` admission on 7234/7235** can now be removed (TM-3). That is
  Phase TA-4, after the authorizer.
- **Not in scope:** Temporal to PostgreSQL TLS without server verification
  (`enableHostVerification: false`), already tracked in the values file.
