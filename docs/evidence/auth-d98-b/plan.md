# Auth Service D98 revocation feed and restore check (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-D98-B`, revision 1, `DRAFT`. This plan authorizes nothing. The event mapping, the check algorithm, the NATS permissions, the bypass tests and the drill steps are in `plan-annex.md`, which is part of this plan |
| Tier | A (lean operating guide Section 2A): `AGENTS.md` Section 12 triggers (auth, secrets, CNPG persistence, NATS JetStream persistence) and security-controlling paths (RLS, network policy, secrets). The change is outside the app lane of Section 2B: it needs `GRANT` and `REVOKE`, `go.mod`, a `.github/` workflow edit and `kubernetes/` manifests |
| Author | Planner function (guide 1A), session `6101d5ab-7d1f-435e-9320-23eef0b26694`, Claude Sonnet 5.5 (`claude-sonnet-5-5`; guide 1A lets any approved model plan), 2026-10-31, on `origin/main` `9ff53666`. No live system was read: every `VERIFIED` below is a read of Git at that commit |
| Unit | An additive change to unit 51 (`services/auth-service`) plus messaging (`services/nats-jetstream`, `kubernetes/platform/messaging/nats`). It is the "Left out" part of plan `AUTH-D98` (`docs/evidence/auth-d98-claims/plan.md`, revision 9) |
| Contract | `schemas/ingestion/auth-claims/v1/revocation.schema.json` (ingestion D98) |
| Siblings | Plan `AUTH-D98-C` (owner-granted roles, owner identity, agents, delegation, service allow-list, grant-bound MFA) is written in parallel by another session. This plan does not edit or duplicate it. Interactions are in annex section 9 |
| Ledger | Row O139 (OD-6, accepted until B is Verified, 2027-01-31 23:59 UTC at the latest) and row O148 (IS-1 must not claim "next read" before B) |

## What changes and why

Today a revocation reaches ingestion only by token expiry (240 s plus 60 s of skew, OD-3), and a point-in-time restore or a failover of the `auth` database can bring back an access change that was made after the restore point. The only control is the runbook `docs/runbooks/auth-restore.md`, which depends on a person following it (O139). This plan makes the Auth Service publish every revocation as an event, and makes it notice by itself, before it issues an ingestion token, that its database is behind the event log.

| Item | Change |
| --- | --- |
| B1 Events | Every rise of `user_clearances.revocation_epoch` (all paths of AUTH-D98 annex section 1, the migration 043 reset, the B5 remedy, and any later writer, including C's role paths) writes, in the same transaction, one `public.outbox` row and one `revocation_log` row. One `AFTER` trigger on `user_clearances` (migration 045) is the only emitter, so no writer can forget it. Subject `veridex.auth.revocation.v1`; payload IDs, one enum, integers and a timestamp only. The trigger sets `app.current_tenant_id` to the subject's tenant for its own insert and puts the old value back, because the outbox insert policy needs it to equal the row's tenant and platform-scope writes carry none (`VERIFIED`: `packages/go/outbox/migrations/outbox.up.sql.tmpl`, `internal/store/db.go`). The revocation schema gains one `kind`, `role_removed` (PR12); the v1 guard lets enums grow |
| B2 Stream and users | Stream `AUTH_REVOCATION`, declared in Git: exact subject, 3 replicas, file store, no age limit, 256 MiB, `discard: new`, so a full stream fails publishing loudly instead of dropping history (PR25). One NATS user `auth-service`: publish the one subject and read the one stream by sequence, nothing else. `gate14` has no permissions block today (`VERIFIED`: `gitops/vendor/nats/values.yaml`), so it can publish any subject and purge any stream in its account (`DOCUMENTED`: NATS permission semantics). It is restricted or retired (PS7, PS15, OD-B4). No user but the reconciler can create or update a stream, and none can delete or purge one or delete a message |
| B3 Relay | The unit 53 and 54 relay (`packages/go/outbox`, ledger O39) runs inside `auth-service`, as the `auth_outbox_relay` role and the `auth-service` NATS user, each with its own connection. Both roles are CNPG managed roles; both secrets are SOPS. The relay publishes with `Nats-Msg-Id` set to the outbox ID; consumers dedupe by it. Metrics of `Relay.Stats()` are exported by this plan (the library's D6 is not built) |
| B4 Consumer contract | What ingestion must do with the feed (not built here): keep a floor per `(tenant_id, subject_id)` = highest epoch seen; refuse a token whose `revocation_epoch` is below its floor; dedupe by event ID; accept any order; never lower a floor. B ships a contract test and fixtures that ingestion's D102 must pass |
| B5 Restore and failover check | The Auth Service compares its database with the stream by itself: at start, then every 10 s, and at once after a database connection error. A stream event whose ID is missing from `revocation_log` means the database is behind the stream (restore, or failover to a lagging replica). Exchange stays closed until the first check passes. For each affected subject the service sets `review_required`, raises the epoch above every missing event and writes an audit entry. It never changes a level, role, department or status. Exchange refuses a flagged subject until a tenant admin re-confirms its levels (annex sections 3 and 4) |
| B6 Outage policy | The Postgres write is the record, and the feed only accelerates it. A lowering is never blocked by NATS or the relay. Exchange fails closed: it is refused if the last successful check is older than 30 s. Login and every other token path are untouched. The reason is that while the check cannot run, the service cannot show that its database is not behind the stream, and the cost is small: ingestion carries synthetic content only until IS-8. A feed outage therefore costs new ingestion tokens, not safety, and tokens already issued expire within 240 s |
| B7 Alerts and records | Owner alerts (vmalert rules) on: oldest unpublished row over 30 s, parked rows, stream over 80% full, check stale, any `review_required` subject, truncated stream, an event whose tenant does not match its subject. The restore report lists every affected subject, so the effect is "listed afterwards" (O139 said it could not be) |
| B8 Runbook | `docs/runbooks/auth-restore.md` is deleted after the live drill passes. One conditional manual rule stays in the restore method note: if the metrics show the unpublished backlog over 60 s in the 24 h before a database loss, run the old step 5 review for that window (residual R-1, OD-B1) |

## Worst-case lag, and what ingestion may claim

| Feed state | A revocation applies at ingestion | Basis |
| --- | --- | --- |
| Healthy | Relay waits at most `Idle` = 1 s (`VERIFIED`: `relay.go` default) plus the publish ack (5 s timeout) plus consumer delivery. Target p99 of 5 s end to end; `ASSUMED` until gate AB-G4 measures it | B1, B3, B4 |
| Relay or NATS down or slow | No later than the old bound: token life 240 s plus 60 s skew = 300 s (OD-3, unchanged). Exchange re-reads Postgres, so a new token already carries the new epoch | the token cap stays |
| Check stale (B6) | No new ingestion token; tokens already issued expire within 240 s | B5, B6 |

IS-1 may claim "a revocation applies within the feed lag while its consumer is connected and caught up, and within 300 s otherwise". It may not claim more. The 240 s cap is not retired.

## Ledger conditions this plan lets the owner retire

| Condition | Retired when | Evidence the owner checks |
| --- | --- | --- |
| Row O139 (OD-6): a restore revives later access changes; control is the runbook; closes when B is Verified | B is Verified and the owner's R-1 row (OD-B1) is merged | Retained drill output of AB-G8 (dated, with the restore report and the flagged subjects), AB-G5 and AB-G6 results in CI, the B-4 pull request that deletes `docs/runbooks/auth-restore.md`, and the `Verified` cell of the register row filled by a reviewer who is not the builder |
| Row O148 clause: IS-1 must not claim "revocation applies on the next read" before B | B is Verified | The same evidence, plus an edit to the "Update 2026-10-26" bullet of `docs/evidence/ingestion/phase-is-1/entry-conditions.md` that says the Auth side is met from that date and ingestion still has to pass the B4 contract test itself |
| OD-3 (ingestion tokens last 240 s) | **Not retired.** It stays as the bound whenever the feed is down (the 300 s row above). Raising it is a new decision | AB-G6 shows the bound holds in an outage |
| O138 (PR45) | Not this plan's. It belongs to AUTH-D98-C | none |

O139 lapses on 2027-01-31 23:59 UTC and then blocks ingestion IS-8 and any real-tenant admission. The long items on the way there are Authorizations B2 to B4, the two sealed secrets and the live drill, so they should be asked for as soon as the plan is approved.

## Left out

- AUTH-D98-C: owner-granted roles, the owner identity and signing key, agents and `model_locality`, delegation, the service allow-list, grant-bound MFA.
- Ingestion's consumer (D16, D102) and its own restore story (EG71). B declares no consumer of `AUTH_REVOCATION`.
- Automatic re-application of deactivations, role removals or levels after a restore. The event carries no value, because JetStream here is not encrypted at rest and events carry IDs only (worker scope section 2.1 rule 2). So B fails closed per subject and reports; it does not guess a value (PR10, PS11). Ordinary login and RBAC access that a restore revives stay under the existing recovery rule, with the list from B5 as the new input.
- A delivery status in the lowering response. The app role cannot read the outbox, and giving the app handlers the relay's read role widens them (PR21, PS17). Alerts and the report replace it.
- Synchronous replication of the `auth` Cluster (OD-B5).
- Any deployment, any secret value, any cluster write.

## Assets and trust boundaries

- **Assets:** `user_clearances`, the new `revocation_log` and `outbox` rows (tenant data in the `auth` database); the `AUTH_REVOCATION` stream (IDs only); the NATS and database credentials of the relay.
- **Boundaries:** tenant admin or superadmin to the admin API (a lowering); `auth_app` to the outbox (insert only); relay role to the outbox and to NATS; every other NATS user to the subject and the stream; Auth Service to ingestion (events and tokens); operator to the restore.
- New secrets: the `auth_outbox_relay` database password and the `auth-service` NATS password. Neither value is in this plan.

## Abuse cases and bypass tests

All must be refused (0 accepted). The named tests are in annex section 6. They cover: forged or replayed events; a publish to the subject or a purge of the stream by every other NATS user; a cross-tenant outbox or log row from the trigger under every scope; an epoch rise that emits nothing, or emits twice; a restore that serves the old level, with a write or a relay re-send before the first check; a failover that serves a lagging replica; NATS or relay down at start and later; a stale or reordered event; an event naming another tenant's subject; clearing a review flag without authority; a tenant admin clearing their own flag or a peer's.

## Section 12 view

- **Current state (`VERIFIED` in Git at `9ff53666`; the live image and schema were not read):**
  - Migrations end at 043. No service runs the relay (`CONTRACT.md`). The `auth` Cluster has three instances and no synchronous replication setting, so replication is asynchronous (`DOCUMENTED`: CloudNativePG default). Its image is PostgreSQL 18.6; `auth-service` CI runs PostgreSQL 16 (`.github/workflows/auth-service.yml`), so the D98 gate suite has not run on the production major version. The outbox needs 18 (`uuidv7()`).
  - The auth-service image build context is `services/auth-service` only, and no module imports `packages/go/outbox` (no `replace` exists anywhere in the repo).
  - `auth-service` has no NATS egress, and NATS admits clients only from labelled pods in `veridex-messaging` and the mover in `veridex-workers`.
  - The NATS Application auto-syncs with `selfHeal` (`gitops/platform/nats/application.yaml`): merging a NATS manifest is the deploy (PR13).
- **Blast radius:** every epoch-raising write (login is untouched), the `auth` database, the NATS cluster's users and one stream, and ingestion token issuance.
- **Failure modes:** a trigger error fails the write that raised the epoch (a lowering is refused and can be retried, rather than committed with no event; session revocation by access cutoff, migration 041, does not use the trigger); a missing relay role or secret leaves rows unpublished and, after 30 s, exchange closed; a stream that is full, truncated or unreadable closes exchange; a wrong NATS config reload could affect all three NATS peers (`UNKNOWN`: whether a users change reloads in place through the `reloader` sidecar or rolls the pods; both are `VERIFIED` to exist in `nats.yaml`).
- **Validation:** unit tests; integration tests on PostgreSQL 18.6 with `auth_app` as `NOSUPERUSER NOBYPASSRLS`; an embedded `nats-server`; the library's own suite; every annex test; a mutation test per protected gate; the isolated-runtime drill below.

## Recovery test (stateful; this plan exists for it)

Test `revocation_restore_drill`, annex section 7, in an isolated runtime with a real CNPG point-in-time restore and a real failover to a lagging replica, a real NATS, and the real image. It must show, with no operator step:

1. After a restore to a point before a lowering, exchange is closed until the check passes, then open for unaffected subjects and refused for the affected one.
2. The affected subject's epoch ends above the lost event's, and its first token after review is accepted by the B4 fixture consumer while a token from before the restore is refused.
3. The same holds after a failover. A restore older than the 7-day outbox sweep cannot be made live without a week-old backup, so that case runs in CI with aged rows (`restore_older_than_sweep`).
4. With NATS down at start, exchange stays closed and recovers on its own.
5. D98's AD-G6 steps 2 to 6 (restore, columns, RLS, values, epoch rule on restored data) hold, and its steps 1 and 7 to 11 (turning exchange off by hand, the manual runbook) are replaced by 1 to 4 (annex section 7 says how `restore-test-plan.md` is amended).

The drill needs the owner's own authorization (Section 12: CNPG persistence, credentialed reads, break-glass identity). Known remaining effect, R-1: a lowering committed and not yet delivered at the instant the database is lost is in neither place. It is bounded by the relay lag (about 1 s healthy), alerted at 30 s, and made conditional-review by the metrics rule in B8.

## Rollback

- Migrations 044 and 045 are expand-only; none is reversed in production. The outbox down file drops unpublished events (`CONTRACT.md`), so it is never run.
- `AUTH_REVOCATION_FEED_ENABLED=false` stops the relay and the check. With it false, exchange is refused (it cannot prove the restore case), so the flag is a stop switch, not a downgrade. The previous image (D98 only) ignores the new tables and keeps working under the runbook (O139).
- NATS: the stream and user are removed by a later Git change (reconciler never deletes, so a stream removal is an owner break-glass step); the previous config is restored by reverting the NATS pull request, which is a deploy and is the owner's. The NATS pull request lands only after the sealed secret key exists (PR13).
- Per-pull-request rollback is in section "Files and build order".

## Protected gates (guide 2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AB-G0 | The D98 gate suite (AD-G1 to AD-G5) passes on PostgreSQL 18.6 | 100% of the existing tests |
| AB-G1 | Every epoch rise, by any writer, writes exactly one outbox row and one log row in its own transaction; a rollback leaves none | 0 rises without an event; 0 events without a rise; 0 duplicates |
| AB-G2 | Each event maps to a schema-valid D98 revocation event; payload holds IDs only; kinds follow annex section 1; epochs per subject rise strictly | 100% valid; 0 free text |
| AB-G3 | Only `auth-service` can publish the subject; no user can purge, delete or update the stream or delete a message; `gate14` cannot | 0 accepted, live and in the embedded broker |
| AB-G4 | Delivery is at least once, idempotent and order-free; a 10,000-user tenant suspension drains | 0 lost; consumer fixture ends with one effect per event; drain time recorded (`ASSUMED` under 60 s) |
| AB-G5 | The check finds every missing event for restore, failover, reordered publish, write-before-check and re-send; flags exactly those subjects; opens only after the check | 0 missed gaps; 0 tokens before the first check; 0 tokens for a flagged subject |
| AB-G6 | NATS or relay down: lowerings still commit, exchange closes within 30 s and reopens by itself | 0 blocked lowerings; 0 tokens while stale |
| AB-G7 | Tenant isolation of outbox and log under tenant, platform, mixed and unscoped contexts | 0 cross-tenant rows |
| AB-G8 | `revocation_restore_drill` passes live, with retained output | Pass |

Each gate needs three roles (standard Section 8): a specification owner (the owner, through approving this plan), a gate-test implementer independent of the builder, and an approver independent of both. The builder never writes these tests.

## Findings moved to this plan

| ID | Closed by | Note |
| --- | --- | --- |
| PR1, PS4 | B5, B4, AB-G5 | A restored database cannot serve the old level: the subject is flagged, the epoch jumps above the lost event, ingestion refuses older tokens by floor |
| PR8 (low) | B3, B2, authorizations | Relay role, NATS user and secrets are named |
| PR10, PS11 | B5, Left out | No value in the event, by design; fail closed per subject; schema not amended with values |
| PR11, PS14 | B5, AB-G5 | By-effect detection at start and every 10 s, no operator step; `undetected_restore_closed` |
| PR12 | B1, annex 1 | `role_removed` added; every path mapped |
| PR13 | Files and build order, Rollback | NATS changes are their own pull request, merged by the owner only after the secret key exists |
| PR19, PS16, PS23 | B5, annex 3 | Detection by missing event ID, not by system identifier or timeline, so restore and failover use one path; per subject, not highest epoch; a truncated stream (first sequence not 1), or an empty one while the outbox holds published rows, fails closed |
| PR21 (low), PS17 | B7, B8, R-1, Left out | Alert at 30 s, restore report, conditional manual rule; delivery status in the response is left out (reason above) |
| PR23 (info) | B2, annex 8 | Consumer inventory is in annex 8; `gate14` restricted |
| PR24 | B5, annex 3 and 4 | The stream keeps every event, so a re-send cannot overwrite; detection is by event ID, so a write before the check cannot hide a gap; exchange is closed until the first check |
| PR25 | B2, OD-B3 | No age limit, so a restore of any age is covered; truncation fails closed |
| PR27, PS26 | Worst-case lag, B6, B7, R-1 | The window is "until the relay delivers"; owner alert at 30 s; "redo" is not needed because the row is durable and the relay retries (O40) |
| PS7 | B2, AB-G3 | Dedicated publisher; forged-publish test; `gate14` restricted |
| PS15 | B2, AB-G3 | No delete, purge or message-delete right for anyone but break-glass |
| PS24 | annex 3 and 4 | Stream read first and the log second, so an event seen in the stream always has a committed log row unless lost; a gap is acted on only if it persists on a second read 2 s later; owner-granted roles never touched |

## Files, tables and manifests, and build order

| PR | Contents | Merged by |
| --- | --- | --- |
| B-0 plumbing | `.github/workflows/auth-service.yml` (PostgreSQL 18.6, path filter, `VerifyPrivileges` step, build context), `services/auth-service/Dockerfile`, `go.mod` and `go.sum` (the outbox module), no behaviour change; AB-G0 | Owner (`.github/`) |
| B-1 code | migrations `044` (rendered outbox) and `045` (log table, `review_required`, kind variable, emit trigger, bump function overload); `internal/store` (clearance, log, check), `internal/service` (exchange gate, remedy), `internal/handler` (clearance review), `cmd/server`, `internal/config`, `internal/router`; `schemas/ingestion/auth-claims/v1/revocation.schema.json` and `tests/test_ingestion_classification_schemas.py`; `docs/evidence/ingestion/phase-is-1/entry-conditions.md` (a line) | Owner (Tier A, outside the lane) |
| B-2 messaging | `services/nats-jetstream/declarations/streams/AUTH_REVOCATION.json`, `declarations/users/auth-service.json` (and `gate14`), `gitops/vendor/nats/values.yaml`, rendered `kubernetes/platform/messaging/nats/`, reconciler image digest in the CronJob, `veridex-messaging-netpol-10-nats.yaml`, `nats-users` key | Owner (merge is the deploy) |
| B-3 auth manifests | `kubernetes/platform/databases/auth/10-cluster.yaml` (two managed roles) and secrets, `kubernetes/applications/auth-service/` (env, secret, image digest), `kubernetes/cluster/auth-safeguards/10-netpol-auth-service.yaml` (NATS egress), `kubernetes/infrastructure/monitoring/vmalert-deployment.yaml` (rules) | Owner (deploy) |
| B-4 evidence | drill output, `maturity-register.md` row, `restore-test-plan.md` amendment, runbook deletion, ledger pending files for R-1 and closure | Owner (rows) |

Order: B-0, then B-1; B-2 and B-3 in either order, both before the feed flag is set; the drill after B-2 and B-3; B-4 last. Until the feed flag is set, exchange is refused, so a deploy in the wrong order fails closed.

**With AUTH-D98-C (annex section 9):** B takes migrations 044 and 045 and C starts at 046; the later pull request to merge renumbers. Both edit `ingestion_exchange.go`, `clearance_store.go` and `cmd/server/main.go`; C's role paths use B's trigger and need nothing else. Neither plan needs the other to be deployed first. B first is recommended, because C's revocation of an owner-granted role then rides on a feed that exists.

**With other open work:** `AUTH-SC-1` (PR 776) also edits `auth-service.yml`; `AUTH-ROLE-1` (PR 764) edits `go.mod` and handlers; ingestion D9 to D15 will add its own outbox, NATS user and stream, and render the same `nats.yaml`. Merge those in turn and rebase. Whichever service closes first with the relay live inherits the live-proof preconditions of row O39 (OD-B6).

## Owner decisions and authorizations

Decided in this plan (the planner's choices, open to the owner's objection): reuse the shared outbox library (O39) rather than a second relay; trigger-based emission through one chokepoint; the stream as a detector, not a record (Postgres stays the record, `AGENTS.md` Section 7); exchange fails closed, lowerings never do; review-flag instead of auto-demotion; `role_removed`; one NATS user.

- **OD-B1 (ledger row):** accept residual R-1 (a lowering undelivered at the instant of a database loss, including during a feed outage, is in neither place; mitigated by the 30 s alert and the metrics rule) in place of O139's wider wording, so that O139 can close at Verified. Recommended: accept. It needs a row at approval.
- **OD-B2 (ordering row):** the order of deploys. Recommended: do not hold the D98 deploy (migrations 042 and 043 with the runbook) for B; B's image replaces it, with exchange refused until the feed is live. If the owner prefers to hold the D98 deploy for B, IS-1's D16 and EG12 wait longer.
- **OD-B3:** keep revocation IDs in the stream without an age limit (256 MiB, about 600 thousand events, `ASSUMED`; IDs only, pseudonymous). Recommended: yes, because any age limit lets an old restore pass unseen. If the owner sets a limit, the check must fail closed when the restored database is older than the first kept event, and a deletion needs a row.
- **OD-B4:** retire `gate14` or restrict it to an allow-list. `UNKNOWN` whether the Gate 14 harness is still run (not read). Recommended: restrict now by allow-list; retire when the harness is retired.
- **OD-B5:** synchronous replication for the `auth` Cluster, which would remove the failover case at the cost of write availability. Recommended: not in B; B5 covers failover; revisit in the DR runbook.
- **OD-B6:** confirm that B may be the first live user of the relay before unit 55, and so inherits O39's live preconditions (EG1 to EG7 and EG16 live, a live refused-publish check, the CNPG restore step). Recommended: yes; the drill covers them.
- **Authorization B1 (Section 12, before authoring):** write and test B-0 to B-4 locally and in CI only. No cluster write, no secret read.
- **Authorization B2:** NATS changes (the B-2 deploy, the reconciler run, the sealed `nats-users` key). It needs its own typed message naming the namespaces, resource kinds, identity and an expiry.
- **Authorization B3:** `auth` Cluster managed roles, their sealed secrets, the auth-service manifests and image deploy (B-3).
- **Authorization B4:** the live restore and failover drill in an isolated runtime (break-glass identity, credentialed reads, B2 restore key).
- **Secret custody:** two new sealed values (the relay database password and the `auth-service` NATS password) are created and sealed by the owner or by an authorized operator; no agent prints or reads them.

## Could not verify

- Live state of every system (no cluster, NATS or database read was made): `UNKNOWN`.
- Whether a NATS users change reloads in place or rolls the pods: `UNKNOWN`.
- Whether the Gate 14 harness still needs the `gate14` user: `UNKNOWN`.
- `last_by_subj` and by-sequence reads from a user limited to `$JS.API.STREAM.MSG.GET.<stream>`: `DOCUMENTED`; the embedded-broker test in AB-G3 and AB-G5 proves it.
- Stream capacity and relay lag figures: `ASSUMED` until AB-G4.
- CloudNativePG adds managed roles without restarting instances: `DOCUMENTED`.
