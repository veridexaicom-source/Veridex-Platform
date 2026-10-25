# Ingestion plan v0.15: gap closure (Tier A short plan)

| Field | Value |
| --- | --- |
| Amends | Enterprise Ingestion Service plan v0.14 (`docs/Engineering Documents/enterprise-ingestion-service-plan.md`, `PROPOSED`) |
| Status | `DRAFT` for plan review, revision 4 (answers the confirm passes on `06353304`). This plan authorizes nothing. |
| Tier | A (security-controlling: the scan verdict path, the trusted-storage gate and the quarantine release path). Lean guide Section 2A applies. |
| Author | Planner session, Claude Sonnet 5.5, 2026-10-25, on `origin/main` `520f1650` |
| Evidence | `gap-confirmation-2026-10-25.md` (full read of nine documents). Design rules and gates are in `plan-v0.15-gap-closure-annex.md`, which is part of this plan. Reviews: `plan-review-v0.15-{reviewer,security}-{pass1,confirm,final}-2026-10-25.md`. |
| Extra passes | The owner allowed one more revision and one more confirm pass per reviewer twice, in typed messages of 2026-10-25 (both quoted in the pull request). This is the second extension. |
| Change type | Documents only. No code, no cluster change, no migration. The amended documents change only after approval, in the build step. |

## What changes and why

The design is thorough (86 threats, 58 failure rows, 72 Exit Gates), but a full read found five confirmed gaps, four partial ones, one constraint and one deferral. The largest: a document that was clean when scanned is never checked again once `AVAILABLE`, and ClamAV can report `OK` for a file it skipped. Two review rounds then found that the new paths were not yet closed (a hold File Manager could miss, a rescan with no safe way to read bytes, a breaker that failed open, an undefined allowlist, a restore that lost holds). The annex closes each. Each item becomes one deliverable, appended after D105 and EG72. Three suspected gaps were refuted or already accepted and are dropped (admission idempotency, a deputy approver, signature-version stamping).

| Item | Change (rules in the annex section shown) | New | Amends |
| --- | --- | --- | --- |
| GC-01 | Retro rescan of documents holding trusted or releasable bytes when the signature or rule version changes; capped, coalesced, per level pool, never ahead of admission scans. Bytes through a per-level signer and a 5-minute single-object grant, issued only for the one item the orchestrator offers to a pool and claimed with a nonce, never persisted; rescan keeps a guaranteed share so a busy tenant cannot starve it. A hit sets `scan_hold`: File Manager and every label-enforcing consumer deny reads, with a view no older than the 5-minute lag or they fail closed. Hold-class events carry a per-level sequence so a dead-lettered event makes a consumer fail closed. Holds go to a durable journal outside the database. A confirmed hit recalls the document from trusted storage to quarantine under a per-level recall identity. A hold exits only by recall or a human disposition. (1, 2, 3) | D106, D115, EG73, EG79, invariants 21 and 22 | Architecture 8.2, D36, D39, D42, D44, D67, sandbox 3b |
| GC-02 | False positives: one state-only appeal that suspends retention expiry; a false-positive release path that must cite every detection of a current verdict (OD-4a); a per-tenant, per-level, hash-pinned, expiring allowlist for named signatures only, created by a human role; restore rebuilds entries from the journal and suspends them. (4) | D107, EG74 | EG69, access model |
| GC-03 | Multi-engine verdict: ClamAV plus a standalone YARA runner in the same sandbox pod; fixed result order; every `Heuristics.*` name rejected; rules pinned by digest; zero rules is an error; a second commercial engine behind the same interface is OD-1. (4a) | D108, EG75 | D35 to D37, invariant 5, C15 |
| GC-04, GC-05 | Status, hold, recall and daily usage events through the outbox, fixed field lists, partitioned by level. Usage is a daily tenant total, rounded and folded under 5 documents (OD-5). Delivery to people and billing belongs to units 60, 87, 88; polling (D28) stays until then. (6) | D109, EG76 | D28, D49, EG67 |
| GC-06 | Age alerts for quarantine review (24 h alert, 72 h page, `ASSUMED`), holds, scan-version age and a stale consumer view. | D110, EG77 | SLO table, D66 |
| GC-07 | ClamAV settings pinned: limit and encryption heuristics on, limits no looser than the Go code, `StreamMaxLength` at least 100 MiB. Fixtures: oversize file, encrypted zip and PDF, scan-time limit. (4a) | D111 | D35, D41, EG22, EG23 |
| GC-08 | Hook-based upload servers: hooks are triggers only; every request authorized against the session row; tenant and label from verified claims; one instance and staging area per level; lost hook recovered. (7) | D112 | D55 to D58, EG37 |
| GC-09 | Public API deprecation policy: 90 days notice (`ASSUMED`) and the `Sunset` header (RFC 8594). | D113, EG78 | D5, D28 |
| GC-10 | Anchor the custody chain head in audit WORM storage. Cannot be built before unit 86; stays a residual risk. | D114 (deferred) | Section 15 |

## Left out

Content disarm and reconstruction (GC-11): deferred until a tenant policy requires it. Automatic sensitivity classification of document content: no unit owns it yet, and this plan does not add one. Notification delivery and billing: units 60, 87, 88. Building any of the above: this plan only specifies it.

## Assets and trust boundaries touched

Boundary 3 (raw zone to scanner) gains a second engine and a rescan read of the trusted zone through a per-level signer. Boundary 4 (verdict to trusted promotion) gains the allowlist, a new integrity-critical asset, and two backwards paths: a trusted document can be held and can be recalled to quarantine. Boundary 6 (downstream) gains the hold: File Manager and every label-enforcing consumer must act on it. A new asset, the hold and revocation journal, sits outside the database. Scanner pods keep the C10 hardening; the YARA runner adds no network and no credentials.

## Abuse cases and named bypass tests

| Abuse | Test (gate) | Pass threshold |
| --- | --- | --- |
| Read a held document through File Manager, search or a derived artifact; keep reading during a NATS outage | `hold_all_read_paths`, `hold_stale_view` (EG73) | 0 served beyond the 5-minute lag; stale view fails closed |
| Steal or replay the rescan grant or claim nonce from Temporal, a database row, a log, or another level's pool; claim items as a second or compromised pod | `grant_residue`, `grant_cross_level`, `grant_claim_race` (EG73) | 0 residue; 0 cross-level reads; grant rate within the offer cap |
| Dead-letter a hold or recall event so a consumer keeps serving; starve rescan with a busy admission queue | `hold_dead_letter`, `rescan_share` (EG73, EG79) | Consumer fails closed and pages; at least 1 in 10 scan starts goes to rescan |
| Scanner zero-day lists or reads other trusted objects | `rescan_scanner_containment` (EG72, EG73) | 0 objects readable beyond the one granted version |
| Storm: a bad signature, or planted files timed to trip the breaker | `rescan_storm_breaker` (EG73) | Every hit held and read-denied; batch paged; admission scan latency within the SLO |
| Forge, broaden, replay or revive an allowlist entry, or release a false positive citing one of several detections or an old verdict: agent, uploader, tenant admin, other tenant, heuristic class, expired, revoked | `allowlist_bypass` (EG74); after restore (EG71) | 0 incorrect honours; 0 revoked entries honoured after restore |
| Make an engine fail, return zero rules, skip an oversize file or hide payload in an encrypted archive so the other result stands | `engine_error_not_clean` (EG75, EG23) | 100% not clean |
| Leak names, owners, existence or size through status, hold, recall or usage events | `event_residue` and side-channel cases (EG76, EG67) | 0 prohibited fields; a one-upload day equals an empty day |
| Lose or forge the upload hook; address another tenant's session URL; read another level's uploads from a shared staging area | `hook_loss_exactly_once`, `session_url_authz`, `staging_per_level` (EG37, EG35 to EG38, EG65) | 1 document, 1 raw object; 0 cross-tenant or cross-level access |
| Crash during recall so a document is lost or served; use the recall identity across levels | `recall_kill_points`, `recall_identity_scope` (EG79, EG65) | 0 lost; 0 served after recall; 0 cross-level access |
| Cross-tenant or cross-level rescan or usage job | `rescan_tenant_scope` (EG73) | 0 cross-tenant or cross-level reads |
| Clear a hold with a clean rescan, a flag change, a rollback, a restore or an agent | `hold_exit_only_by_disposition` (EG73, EG71) | 0 holds cleared otherwise |

## Protected gates touched

EG22, EG23, EG24, EG25, EG37, EG65, EG67, EG69, EG71 and EG72, each keeping its assertion and threshold, with the added cases in annex section 8. New gates EG73 to EG79 have assertion, method, proof class, threshold and phase in annex section 5. They are protected (verdict path, release path, tenancy): under Section 2A.4 they need a specification owner who is not the builder, an independent gate-test implementer and an independent approver.

## Section 12 view

Current state: nothing built; design records only. Blast radius of this plan: the nine ingestion documents, their approval status (annex section 9) and five phase files. Failure mode: amended text contradicts an approved record; the build step re-runs the IS-0 static gates and the reviewer reads the diffs. Later builds hit the Section 12 triggers in annex section 10 and need the owner's authorization then. This plan needs none.

## Recovery test (stateful additions)

Restore cases live in EG71 (IS-6), where the restore procedures exist: entries and holds are rebuilt from the journal for any restore point (0 holds lost, 0 revoked entries honoured), entries stay suspended until re-confirmed, and every content read is denied if the journal cannot be read. Rescan resumes idempotently, keyed by document and version. Extends kill point K13.

## Rollback

Revert the plan and amendment commits; nothing runs, so nothing unwinds. In later builds retro rescan, the second engine and the events each sit behind a Git-only flag. Switching a flag off stops new rescans and events, never lifts an existing hold, and never makes a document clean without a scan.

## Owner decisions

- **OD-1:** add a second commercial engine (licence, cost), now, later behind the interface (recommended), or never.
- **OD-2:** the provisional numbers: 5-minute hold-view lag and grant, at most 1 rescan per pool and 2 in total, a minimum rescan share of 1 in 10 scan starts, a 90-day cap on an open appeal, 72-hour scan-version bound, `max(5, 1%)` breaker, 1-hour hold page, 24 h and 72 h review age, 30-day allowlist expiry, 90-day deprecation notice, 100 MiB usage rounding, 5-document usage floor. All `ASSUMED`.
- **OD-3:** whether a Public or Internal sample may go to a vendor for a false-positive report. Recommended: no, until a tenant policy allows it.
- **OD-4a:** amend the release rule so a named-signature false positive can be released by a human disposition that cites every detection of a current-version verdict with the reason, instead of a clean verdict, and refused when any detection is a `Heuristics.*` name or a Go rejection (EG69 wording, plus the matching exception in invariant 4). Without it no false positive can ever be released. Recommended: yes.
- **OD-4b:** whether an unexpired allowlist entry may serve as the release disposition at Public and Internal only. Recommended: yes at those levels, never above. Until decided, every document needs its own disposition.
- **OD-5:** accept that billing readers see a tenant's daily volume (rounded, with a 5-document floor). The count still hints at one hidden upload at the floor, which a yes also accepts. A yes needs a ledger row in the pull request.
- Approval of this plan, by a typed message naming the plan and its full 40-character commit SHA.

Owner authorizations needed for this plan: none.
