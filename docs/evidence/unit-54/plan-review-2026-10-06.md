# Unit 53–54 plan — Tier-2 adversarial review, 2026-10-06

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
Revision 2 has not been re-reviewed.
