# Ingestion plan v0.16: retro rescan, hold and recall (Tier A short plan)

| Field | Value |
| --- | --- |
| Amends | Enterprise Ingestion Service plan v0.14 (`docs/Engineering Documents/enterprise-ingestion-service-plan.md`, `PROPOSED`) |
| Status | `DRAFT` for plan review, revision 1. This plan authorizes nothing. |
| Origin | This is item GC-01 of the gap-closure plan `plan-v0.15-gap-closure.md` (PR 752), split out by the owner's typed decision of 2026-10-25 after four review rounds found every remaining problem in this item. |
| Tier | A (security-controlling: the trusted-storage gate, scanner credentials and the hold that denies reads). Lean guide Section 2A applies. |
| Author | Planner session, Claude Sonnet 5.5, 2026-10-25, on `origin/main` `520f1650` |
| Evidence | Design rules and gates are in `plan-v0.16-retro-rescan-annex.md`, which is part of this plan. The gap is row GC-01 of `gap-confirmation-2026-10-25.md`. The findings this plan inherits (R1 to R41, S1 to S36) are in the review records of PR 752, `plan-review-v0.15-*-2026-10-25.md`; annex section 9 maps each to its answer. |
| Depends on | Plan v0.15 (PR 752): the journal rules, the allowlist (a rescan hit consults it) and the verdict order. File Manager (unit 57), which has no packet yet, for the hold check and the trusted-object delete. |
| Change type | Documents only. No code, no cluster change, no migration. |

## What changes and why

A document that was clean when scanned is never checked again once `AVAILABLE`: nothing rescans it when signatures change, `AVAILABLE` is terminal, and the scanner has no way to read trusted bytes after the raw copy is deleted 24 hours to 7 days after promotion. This plan adds a retro rescan, a `scan_hold` that denies reads everywhere, and a recall that moves a confirmed hit from trusted storage to quarantine. Earlier review rounds on this item, now carried in as design rules, found that the first drafts left these paths open. Revision 1 carries the three fixes of the last round.

| Change | Rule (annex section) | New |
| --- | --- | --- |
| Retro rescan of every document holding trusted or releasable bytes whose latest verdict is older than the current engine or ruleset version; capped, coalesced, with a guaranteed share so a busy tenant cannot starve it | 2 | D106, EG73 |
| Rescan bytes through a per-level signer and a 5-minute single-object grant. Each rescan runs in a fresh orchestrator-created Job bound at creation to one item by a one-time token, so there is no claim race and no pod to compromise across items | 2 | D106, EG73, EG80 |
| `scan_hold`: reads denied on every path including File Manager and derived artifacts. Consumers prove freshness against a per-level hold head read by a path that does not depend on event delivery, or fail closed and page | 1 | D106, EG73, invariant 21 |
| Recall: a confirmed hit moves from trusted storage to quarantine. File Manager, not the recall identity, deletes the trusted object after the commit | 3 | D115, EG79 |
| Holds go to the journal before the database commit; a hold exits only by recall or a human disposition | 1, 4 | D106, EG73 |
| Alerts: hold age, scan-version age, stale consumer view, rescan Job without a verdict, grant rate above the cap | 6 | EG80 |

## Left out

The allowlist, false-positive release, multi-engine verdict and ClamAV settings: plan v0.15. Notification delivery: units 60 and 87. Building any of this: this plan only specifies it.

## Assets and trust boundaries touched

Boundary 3 (raw zone to scanner) gains a read of the trusted zone through a grant. Boundary 4 (verdict to trusted promotion) gains two backwards paths: a trusted document can be held, and can be recalled to quarantine. Boundary 6 (downstream) gains the hold: File Manager and every label-enforcing consumer must act on it. New assets: the signer, the recall identity, the hold-head beacon and the hold sequence table. The scanner pods keep the C10 hardening; rescan Jobs use the same pod spec.

## Abuse cases and named bypass tests

| Abuse | Test (gate) | Pass threshold |
| --- | --- | --- |
| Read a held document through File Manager, search or a derived artifact | `hold_all_read_paths` (EG73) | 0 reads served while held |
| Stall a consumer, stop NATS, stop the relay or dead-letter a hold event so a consumer keeps serving | `hold_stale_view`, `hold_dead_letter` (EG73) | The consumer fails closed within the 5-minute lag and a page is raised |
| Steal or replay the grant or the one-time token from Temporal, a row, a log or another pod; a compromised admission pod or a second Job tries to use it | `grant_residue`, `token_single_use`, `grant_cross_level` (EG73) | 0 residue; 0 second use; 0 cross-level reads; Jobs and grants never exceed the cap |
| A rescan Job reads more than its one object | `rescan_job_containment` (EG72, EG73) | 0 objects readable beyond the granted version |
| Storm: a bad signature, or planted files timed to trip the breaker | `rescan_storm_breaker` (EG73) | Every hit held and read-denied; batch paged |
| Starve rescan with a busy admission queue | `rescan_share` (EG73) | At least 1 in 10 scan starts goes to rescan while rescan is queued; admission within the SLO |
| Crash during recall so a document is lost or served; delete a trusted object through the recall identity; ask File Manager to delete without a committed recall | `recall_kill_points`, `recall_delete_scope` (EG79, EG65) | 0 lost; 0 served; 0 unauthorized deletes |
| Clear a hold with a clean rescan, a flag, a rollback, a restore or an agent | `hold_exit_only_by_disposition` (EG73, EG71) | 0 holds cleared otherwise |

## Protected gates touched

EG25, EG65, EG67, EG71 and EG72, each keeping its assertion and threshold, with the added cases in annex section 7. New gates EG73, EG79 and EG80 are in annex section 6. EG73 and EG79 are protected (trusted-storage gate, tenancy): under Section 2A.4 they need a specification owner who is not the builder, an independent gate-test implementer and an independent approver.

## Section 12 view

Current state: nothing built; design records only. Blast radius of this plan: the ingestion documents named in annex section 8 and their approval status. This plan needs no authorization. The build touches Section 12 triggers listed in annex section 10 (RBAC for the orchestrator, scanner and recall credentials, network policy, admission policy, the trusted bucket, CloudNativePG tables) and needs the owner's authorization then.

## Recovery test (stateful additions)

Holds are rebuilt from the journal for any restore point (0 lost); if the journal cannot be read, every content read is denied until it can be (fail closed); a restored database resumes rescan idempotently, keyed by document and version. The hold sequence table is rebuilt from the journal's highest sequence. Extends EG71 and kill point K13.

## Rollback

Revert the plan and amendment commits; nothing runs. In later builds retro rescan, the hold-head check and the events sit behind Git-only flags. Switching a flag off stops new rescans, never lifts an existing hold, and never makes a document clean without a scan. A recall in progress is idempotent and resumes; it is never reversed by rollback.

## Owner decisions

- **OD-R1:** the provisional numbers: 5-minute hold lag and grant, 30-second beacon write and 60-second read, 10-minute Job deadline, at most 1 rescan Job per pool and 2 in total, at least 1 in 10 scan starts to rescan, 72-hour scan-version bound, `max(5, 1%)` storm breaker, 1-hour hold page, 7-day delete-marker window. All `ASSUMED`.
- **OD-R2:** when the hold-head beacon is stale (the writer is down, or blocked), consumers fail closed at every level (recommended), or serve Public and Internal content with a page. Failing closed couples File Manager reads to the ingestion hold writer, which must therefore be highly available.
- **OD-R3:** accept that one dead-lettered hold event stalls its level for every tenant until an operator repairs it. It is paged and fails closed.
- Approval of this plan, by a typed message naming the plan and its full 40-character commit SHA.

Owner authorizations needed for this plan: none.
