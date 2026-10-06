# Unit 53–54 plan — Tier-2 adversarial reviews, 2026-10-06

## Pass 1 (revision 1)

Subject: `docs/Engineering Documents/unit-53-54-outbox-relay-plan.md`, revision 1
(PR #529, commit `2396b4a`), against `origin/main` `4b188c0`.
Reviewer: an independent adversarial agent, read-only, with every claim
labelled per CLAUDE.md §1. It read the nats.go v1.51.0 source from the local
module cache.

## Verdict

**FAIL as written. Fixable in the document; no redesign needed.** There were
5 High, 9 Medium and 8 Low findings. Both plan lints passed on revision 1;
they check structure only, so they caught none of these.

## High findings

- **H1 — application role could bypass the outbox rules.** The application
  role had table-wide `INSERT`, so it could insert rows already marked
  published, or with oversize or free-text data. That is a silent breach of
  invariant 3.
- **H2 — refused publishes could stall all publishing.** nats.go v1.51 has no
  default async ack timeout. Refused publishes stay pending, and after 4,000
  every publish fails with `ErrTooManyStalledMsgs`. The plan author checked
  this against `jetstream/publish.go` lines 318–356 and `jetstream.go`
  line 485.
- **H3 — the duplicate model was incomplete.** Late acks plus backoff of more
  than 2 minutes let the stream keep extra copies with no crash at all.
- **H4 — the live drill was a bigger change than stated.** Adding a NATS user
  rolls all three NATS servers twice. The plan's rollback wrongly said the
  reconciler regenerates users. Cleanup also depended on the `gate14` user.
- **H5 — OD-1 conflict understated.** Ingestion deliverable 50 and exit
  gate 32 explicitly require the relay to "move poison events to DLQ". The
  plan author confirmed this at lines 232 and 527. A "one-line clarification"
  could not resolve it.

## Medium and Low findings

M1–M9 and L1–L8 are listed with their dispositions in section 17 of the
plan's revision 2.

## OD-1 (independent recommendation)

**No relay-side DLQ survives**, with these controls:

- a per-message ack timeout and pending-map hygiene;
- alerts by age and by attempt count, per failure class;
- an owner-only, audited park action;
- database constraints against bad rows;
- a ledger decision that also rewords ingestion deliverable 50 and exit
  gate 32.

The plan author independently chose the same answer, on the same industry
practice: source connectors stop rather than dead-letter, and poison handling
belongs to consumers.

## Claims that held up

- Build context is the service directory, and no `replace` directives exist
  today.
- Stream duplicate window is 120 s and `max_age` is 7 days.
- `031` grants and default privileges target `auth_app`, which is a CNPG
  managed role with `bypassrls: false`.
- PostgreSQL is 18.6, and no transaction or statement timeouts are set on the
  app clusters.
- No-stream produces `ErrNoStreamResponse`.
- Permission violations keep the connection open.
- The user generator enforces an own-inbox subscribe.
- JetStream has no encryption at rest configured.

## Disposition

All 22 findings are applied in revision 2 of the plan (section 17). The live
drill (D12, EG13) is withdrawn, and the first live proof moves to unit 55.
Revision 2 was re-reviewed in pass 2, below.

## Pass 2 (revision 2, commit `304c3ef`)

Reviewer: a second independent adversarial agent, read-only. It ran the
plan's §8.2 schema in a throwaway `postgres:18` (18.6) container, with owner,
app and relay roles and a `031`-style default grant. The container was then
removed. It also read nats.go v1.51.0 and nats-server v2.14.7 from the module
cache. Nothing in the repository or the cluster was written.

### Verdict

**FAIL. Fixable in the document.** Four revision 2 fixes were broken or
bypassable: H3, M1, M3 and L1. Two of them allowed a silent drop or skip of a
row, which breaks invariant 3. Both were **proven on PostgreSQL 18.6**.

### High findings

- **R2-01 — park functions open to everyone.**
  - The park functions were executable by `PUBLIC`, because new functions
    default to `PUBLIC EXECUTE`.
  - They had no fixed `search_path`.
  - Result: the app and relay roles could park rows, and a `pg_temp` shadow
    table took the audit row instead of the real audit table.
- **R2-02 — relay could drop or hide rows.**
  - The relay role could backdate `published_at`, then delete an unpublished
    row.
  - It could also set `next_attempt_at = 'infinity'`.
- **R2-03 — refused rows starve good rows.** A batch waits on its slowest
  row, and claims are ordered by retry time. EG7 could not pass: about 400 s
  instead of 30 s.
- **R2-04 — the duplicate window does not move.** It runs from first store
  and is never refreshed. The plan author checked this in nats-server
  2.14.7: `checkMsgId` only reads. So revision 2's "every retry is inside the
  window" was false.

### Medium and Low findings

R2-05 to R2-16 are listed with their dispositions in section 17.2 of
revision 3.

### Fixes confirmed sound

The reviewer confirmed these revision 2 fixes:

- H1, column-level INSERT under FORCE RLS (proved on 18.6);
- H2, the timeout drains pending futures;
- H4 and H5;
- the order of the M2 revoke;
- the M4 falsifier;
- M5–M9 and L2–L8;
- `clock_timestamp()` in a policy;
- marking rows published under the relay UPDATE policy.

### Framing

**"Integration-class Verified" is honest** if it is recorded as "Verified
(integration class; no live target exists)" and the live gates become unit 55
closure preconditions in the ledger. Both are applied.

## Disposition (pass 2)

All 16 findings are applied in revision 3 (plan section 17.2). The relay
changes design: a short lease transaction replaces the long one, fresh rows
go first, and a per-subject circuit breaker caps the cost of refused rows.
Revision 3 was re-reviewed in pass 3, below.

## Pass 3 (revision 3, commit `ceaee49`)

The reviewer agent stopped on an API session limit and produced nothing. As
agreed with the owner, the plan author ran the pass inline. The plan's section
8.2 was implemented literally in throwaway `postgres:18` (18.6) containers,
which were removed afterwards. Nothing in the repository or the cluster was
written.

**Verdict: FAIL, fixable in the document.** The pass found two High defects,
both introduced by revision 3 and both proven on 18.6:

- **R3-01:** the relay update policy had no explicit `WITH CHECK`. PostgreSQL
  then applied `USING (published_at IS NULL ...)` to the new row, so every
  attempt to mark a row published failed with "new row violates row-level
  security policy". The relay could never publish anything.
- **R3-02:** the time-bound ID CHECK reads `clock_timestamp()`. Reloading a
  row whose ID was older than 5 minutes failed with `outbox_id_check`, so any
  logical restore would fail.

Lower findings:

- **R3-03** (Low, proven): `TRUNCATE` emptied the append-only audit table.
- **R3-04** (Medium, reasoned): a shared or superuser breakglass login defeats
  the `session_user` audit.
- **R3-05** (Low, reasoned): the relay is trusted to publish before marking.
- **R3-06** (Low, reasoned): EG17 needs a `max_age` alongside its 2 s window.

**Fixes, proven on 18.6:**

- An explicit `WITH CHECK (parked_at IS NULL)` lets the relay mark rows
  published, while un-publishing is still refused.
- The time bound now lives in the application role's insert policy. The owner
  reloads a 1-hour-old row, and the application role is still refused.
- A statement-level `BEFORE TRUNCATE` trigger blocks truncation of the audit
  table.

**Held under attack:**

- every real migrated event and aggregate name passes the format CHECKs;
- the relay setting the park flag itself still cannot touch `parked_at`;
- backdating is blocked;
- the application and relay roles cannot call park;
- `session_user` keeps the person's login under `SET ROLE`.

**Not attacked in this pass, and therefore reasoned only:**

- the relay timing arithmetic;
- breaker behaviour;
- EG7, EG14 and EG17 runtime behaviour.

These are proven only when D7 and D8 run.

**Disposition:** all six findings are applied in revision 4 (plan section
17.3). Revision 4 has not been re-reviewed.
