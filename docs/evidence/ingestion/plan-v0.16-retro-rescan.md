# Ingestion plan v0.16: retro rescan, hold and recall (Tier A short plan)

| Field | Value |
| --- | --- |
| Amends | Enterprise Ingestion Service plan v0.14 (`docs/Engineering Documents/enterprise-ingestion-service-plan.md`, `PROPOSED`) |
| Status | `DRAFT` for plan review, revision 2 (answers review pass 1 on `437272c3`). This plan authorizes nothing. |
| Origin | This is item GC-01 of the gap-closure plan `plan-v0.15-gap-closure.md` (PR 752), split out by the owner's typed decision of 2026-10-25 after four review rounds found every remaining problem in this item. |
| Tier | A (security-controlling: the trusted-storage gate, scanner credentials and the hold that denies reads). Lean guide Section 2A applies. |
| Author | Planner session, Claude Sonnet 5.5, 2026-10-25, on `origin/main` `520f1650` |
| Evidence | Design rules and gates are in `plan-v0.16-retro-rescan-annex.md`, which is part of this plan. The gap is row GC-01 of `gap-confirmation-2026-10-25.md`. Reviews: `plan-review-v0.16-{reviewer,security}-pass1-2026-10-25.md`; the findings inherited from PR 752 are in `plan-review-v0.15-*-2026-10-25.md`. Annex section 9 maps every finding to its answer. |
| Depends on | Plan v0.15 (PR 752): the journal rules, the allowlist (a rescan hit consults it) and the verdict order. File Manager (unit 57), which has no packet yet; annex section 10 lists what its packet must carry. |
| Change type | Documents only. No code, no cluster change, no migration. |

## What changes and why

A document that was clean when scanned is never checked again once `AVAILABLE`: nothing rescans it when signatures change, `AVAILABLE` is terminal, and the scanner cannot read trusted bytes after the raw copy is deleted 24 hours to 7 days after promotion. This plan adds a retro rescan, a `scan_hold` that denies reads everywhere, and a recall that moves a confirmed hit from trusted storage to quarantine. Review pass 1 on revision 1 found 1 high and about 12 medium problems each from two fresh reviewers. Revision 2 answers them by two design choices that remove most of the attack surface: the rescan Job is a powerless worker that holds one token and nothing else, and recall needs a human decision, so a bad signature can cost read access but never a document.

| Change | Rule (annex section) | New |
| --- | --- | --- |
| Retro rescan of documents holding trusted bytes whose latest verdict is older than the current engine or ruleset version. Each rescan runs in a fresh Job in a per-level rescan namespace that holds no credential; the Job gets one token, a 5-minute single-object grant from a per-level signer, and returns its verdict against the token hash | 2 | D106, EG73, EG80 |
| `scan_hold`: reads denied on every path including File Manager and derived artifacts. Consumers prove freshness against a signed per-level beacon with commit time, an epoch and a snapshot bootstrap, or fail closed and page. Promotion refuses while a hold is set | 1 | D106, EG73, invariant 21 |
| Recall of a confirmed hit from trusted storage to quarantine, only after a human `confirm`. The recall worker reads through a grant and writes to quarantine write-only; File Manager hard-deletes on a signed recall record; the recalled document keeps trusted retention until a human disposition | 3 | D115, EG79 |
| Holds go to the journal before the database commit with their sequence; a hold exits only by a human disposition (recall or false-positive release) | 1, 4 | D106, EG73 |
| Alerts: hold age, scan-version age, stale consumer view, stale beacon, Job without a verdict, grant rate above the cap, more grants than Jobs | 6 | EG80 |

## Left out

The allowlist, false-positive release, multi-engine verdict and ClamAV settings: plan v0.15. Notification delivery: units 60 and 87. The File Manager design itself: unit 57. Building any of this: this plan only specifies it.

## Assets and trust boundaries touched

Boundary 3 (raw zone to scanner) gains a read of the trusted zone through a per-item grant. Boundary 4 (verdict to trusted promotion) gains two backwards paths: a trusted document can be held, and can be recalled to quarantine by a human decision. Boundary 6 (downstream) gains the hold: File Manager and every label-enforcing consumer must act on it. New assets: the per-level signer, orchestrator, verdict endpoint and recall identity, the rescan namespaces, the hold-head beacon and snapshot, and the hold sequence table. The scanner pods keep the C10 hardening; rescan Jobs carry no pool credential at all.

## Abuse cases and named bypass tests

| Abuse | Test (gate) | Pass threshold |
| --- | --- | --- |
| Read a held document through File Manager, search or a derived artifact | `hold_all_read_paths` (EG73) | 0 reads served once the consumer's view reflects the hold |
| Keep a consumer serving: stop NATS or the relay, kill the beacon writer, replay an old beacon, stall a consumer, dead-letter a hold event, restore the database, start a consumer without a snapshot | `hold_stale_view`, `hold_dead_letter`, `beacon_replay`, `consumer_bootstrap`, `restore_epoch` (EG73) | The consumer fails closed within the lag plus the beacon interval and a page is raised |
| Steal or replay the token or grant from Temporal, a row, a log, the Job spec, the audit log or another pod; use a token twice | `grant_residue`, `token_single_use`, `grant_cross_level` (EG73) | 0 residue; 0 second use; 0 cross-level reads |
| A rescan Job reads or writes more than its one item: other objects, other items' verdicts, pool credentials | `rescan_job_containment`, `verdict_token_bound` (EG72, EG73) | 0 objects beyond the granted version; 0 verdicts without the token hash |
| A compromised orchestrator or a user with Job-create rights runs an arbitrary pod or mounts another Secret | `orchestrator_scope` (EG73, EG65) | 0 admissions outside the CEL policy; 0 cross-level reach |
| Storm: a bad signature across tenants, or planted files timed to trip the breaker; a batch release that sweeps in other detections | `rescan_storm_breaker`, `batch_release_scope` (EG73) | Every hit held and read-denied; batch paged; a batch release covers only the batch signature |
| Crash or race during recall so a document is lost or served; recall without a human decision; a recall racing a level move; a forged recall record; a user restoring a recalled document | `recall_kill_points`, `recall_gate`, `recall_forged_record`, `recall_not_restorable` (EG79, EG65) | 0 lost; 0 served; 0 automatic recalls; 0 unauthorized deletes |
| Clear a hold with a clean rescan, a flag, a rollback, a restore or an agent; switch off hold propagation while a hold exists | `hold_exit_only_by_disposition`, `hold_flags_locked` (EG73, EG71) | 0 holds cleared otherwise; 0 propagation flags switched off while a hold exists |

## Protected gates touched

EG25, EG65, EG66, EG67, EG71 and EG72, each keeping its assertion and threshold, with the added cases in annex section 7. New gates EG73, EG79 and EG80 are in annex section 6. EG73 and EG79 are protected (trusted-storage gate, tenancy): under Section 2A.4 they need a specification owner who is not the builder, an independent gate-test implementer and an independent approver. The added cases for EG25, EG65, EG66, EG67 and EG72 run inside EG73 and EG79 at IS-4, where the signer, Jobs and recall identity are built.

## Section 12 view

Current state: nothing built; design records only. Blast radius of this plan: the ingestion documents named in annex section 8 and their approval status. This plan needs no authorization. The build touches Section 12 triggers listed in annex section 10 (RBAC and namespaces for the orchestrator, signer and recall credentials, network policy, admission policy, the trusted bucket, CloudNativePG tables) and needs the owner's authorization then.

## Recovery test (stateful additions)

Holds are rebuilt from the journal for any restore point (0 lost), the epoch is bumped so consumers reload a snapshot, phantom sequence numbers are filled, and a lost TX10 after File Manager's delete is recovered; if the journal cannot be read every content read is denied until it can be (fail closed). Rescan resumes idempotently, keyed by document, version and attempt. Extends EG71 and kill point K13.

## Rollback

Revert the plan and amendment commits; nothing runs. In later builds retro rescan sits behind a Git-only flag that stops new rescans. The flags for hold events and the hold-head check cannot be switched off while any hold exists or any hold event is undelivered, and a hold is never lifted by a flag. A recall in progress is idempotent and resumes; it is never reversed by rollback.

## Owner decisions

- **OD-R1:** the provisional numbers: 5-minute hold lag, 5-minute grant, 30-second beacon write and 90-second beacon age limit, 10-minute Job deadline, at most 2 rescan Jobs at once with rotation across levels, 72-hour scan-version bound, `max(5, 1%)` per tenant and 20 per signature storm breaker, 1-hour hold page, 7-day delete-marker window, 60-second clamd cold start. All `ASSUMED`.
- **OD-R2:** when a beacon is stale or the object store is down, consumers fail closed at every level (recommended), or serve Public and Internal content with a page. Failing closed couples File Manager reads to the hold writer and the beacon bucket, which must therefore be highly available.
- **OD-R3:** accept that a bad signature denies reads until a person decides (recall is manual), and that one dead-lettered hold event stalls its level for every tenant until an operator repairs it. Both fail closed and page.
- **OD-R4:** accept that a recall cannot pull back copies already synced to clients.
- Approval of this plan, by a typed message naming the plan and its full 40-character commit SHA.

Owner authorizations needed for this plan: none.
