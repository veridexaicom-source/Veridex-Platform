# Ingestion plan v0.15: gap closure (Tier A short plan)

| Field | Value |
| --- | --- |
| Amends | Enterprise Ingestion Service plan v0.14 (`docs/Engineering Documents/enterprise-ingestion-service-plan.md`, `PROPOSED`) |
| Status | `DRAFT` for plan review, revision 2 (answers review pass 1). This plan authorizes nothing. |
| Tier | A (security-controlling: the scan verdict path, the trusted-storage gate and the quarantine release path). Lean guide Section 2A applies. |
| Author | Planner session, Claude Sonnet 5.5, 2026-10-25, on `origin/main` `520f1650` |
| Evidence | `gap-confirmation-2026-10-25.md` (full read of nine documents). Design rules and gates are in `plan-v0.15-gap-closure-annex.md`, which is part of this plan. Review pass 1: `plan-review-v0.15-reviewer-pass1-2026-10-25.md` and `plan-review-v0.15-security-pass1-2026-10-25.md`. |
| Change type | Documents only. No code, no cluster change, no migration. The amended documents change only after approval, in the build step. |

## What changes and why

The design is thorough (86 threats, 58 failure rows, 72 Exit Gates), but a full read found five confirmed gaps, four partial ones, one constraint and one deferral. The largest: a document that was clean when scanned is never checked again once `AVAILABLE`, and ClamAV can report `OK` for a file it skipped. Review pass 1 then found that the first draft left the new paths open (a hold that File Manager could not see, a rescan with no way to read the bytes, a breaker that failed open, an undefined allowlist). This revision closes those in the annex. Each item becomes one deliverable, appended after D105 and EG72. Three suspected gaps were refuted or already accepted and are dropped (admission idempotency, a deputy approver, signature-version stamping).

| Item | Change (rules in the annex section shown) | New | Amends |
| --- | --- | --- | --- |
| GC-01 | Retro rescan of documents holding trusted or releasable bytes when the signature or rule version changes; per-level pool, lowest priority, coalesced; bytes via a pre-signed single-object grant, no standing scanner credential. A hit sets `scan_hold`: reads denied everywhere, including File Manager and derived artifacts. A breaker pauses auto-quarantine and pages, but never suppresses a hold. A hold exits only by a confirmed hit (quarantine) or a human disposition. (1, 2) | D106, EG73, invariants 21 and 22 | Architecture 8.2, D36, D39, D42, D44, D67, sandbox 3b |
| GC-02 | False positives: state-only appeal that suspends retention expiry; a per-tenant, per-level, hash-pinned, expiring allowlist for named signatures only, created by a human role; restore suspends entries. (3) | D107, EG74 | EG69, access model |
| GC-03 | Multi-engine verdict: ClamAV plus a standalone YARA runner in the same sandbox pod; fixed result order; rules pinned by digest; zero rules is an error; a second commercial engine behind the same interface is OD-1. (4) | D108, EG75 | D35 to D37, invariant 5, C15 |
| GC-04, GC-05 | Status, hold and usage events through the outbox with fixed field lists, partitioned by level; usage as tenant totals only. Delivery to people and billing belongs to units 60, 87, 88; polling (D28) stays until then. (6) | D109, EG76 | D28, D49, EG67 |
| GC-06 | Age alerts for quarantine review (24 h alert, 72 h page, `ASSUMED`), holds and scan-version age. | D110, EG77 | SLO table, D66 |
| GC-07 | ClamAV settings pinned: limit and encryption heuristics on, limits no looser than the Go code, `StreamMaxLength` at least 100 MiB; `Heuristics.*` names map to `REJECTED`. Fixtures: oversize file, encrypted zip and PDF, scan-time limit. (4) | D111 | D35, D41, EG22, EG23 |
| GC-08 | Hook-based upload servers: hooks are triggers only; every request authorized against the session row; tenant and label from verified claims; lost hook recovered. (7) | D112 | D55 to D58, EG37 |
| GC-09 | Public API deprecation policy: 90 days notice (`ASSUMED`) and the `Sunset` header (RFC 8594). | D113, EG78 | D5, D28 |
| GC-10 | Anchor the custody chain head in audit WORM storage. Cannot be built before unit 86; stays a residual risk. | D114 (deferred) | Section 15 |

## Left out

Content disarm and reconstruction (GC-11): deferred until a tenant policy requires it. Automatic sensitivity classification of document content: no unit owns it yet, and this plan does not add one. Notification delivery and billing: units 60, 87, 88. Building any of the above: this plan only specifies it.

## Assets and trust boundaries touched

Boundary 3 (raw zone to scanner) gains a second engine and a rescan read of the trusted zone, by a pre-signed single-object grant. Boundary 4 (verdict to trusted promotion) gains the allowlist, a new integrity-critical asset, and a backwards path: a trusted document can be held. Boundary 6 (downstream) gains the hold event: File Manager and every label-enforcing consumer must act on it. Scanner pods keep the C10 hardening; the YARA runner adds no network and no credentials.

## Abuse cases and named bypass tests

| Abuse | Test (gate) | Pass threshold |
| --- | --- | --- |
| Read a held document through File Manager, search or a derived artifact | `hold_all_read_paths` (EG73) | 0 reads served while held |
| Scanner zero-day lists or reads other trusted objects during a rescan | `rescan_scanner_containment` (EG72, EG73) | 0 objects readable beyond the one granted version |
| Storm: a bad signature, or planted files timed to trip the breaker | `rescan_storm_breaker` (EG73) | Every hit held and read-denied; batch paged; admission scan latency within the SLO |
| Forge, broaden, replay or revive an allowlist entry: agent, uploader, tenant admin, other tenant, heuristic class, expired, revoked, after restore | `allowlist_bypass` (EG74) | 0 incorrect honours |
| Make an engine fail, return zero rules, skip an oversize file or hide payload in an encrypted archive so the other result stands | `engine_error_not_clean` (EG75, EG23) | 100% not clean |
| Leak names, owners, existence or size through status, hold or usage events | `event_residue` and a side-channel case (EG76, EG67) | 0 prohibited fields; identical responses |
| Lose or forge the upload hook; address another tenant's session URL | `hook_loss_exactly_once`, `session_url_authz` (EG37, EG35 to EG38) | 1 document, 1 raw object; 0 cross-tenant access |
| Cross-tenant or cross-level rescan or usage job | `rescan_tenant_scope` (EG73) | 0 cross-tenant or cross-level reads |
| Clear a hold with a clean rescan, a flag change, a rollback or an agent | `hold_exit_only_by_disposition` (EG73) | 0 holds cleared otherwise |

## Protected gates touched

EG22, EG23, EG24, EG25, EG37, EG67, EG69, EG71 and EG72, each keeping its assertion and threshold, with the added cases listed in annex section 8. New gates EG73 to EG78 have assertion, method, proof class, threshold and phase in annex section 5. EG73 to EG77 are protected (verdict path, release path, tenancy): under Section 2A.4 they need a specification owner who is not the builder, an independent gate-test implementer and an independent approver.

## Section 12 view

Current state: nothing built; design records only. Blast radius of this plan: the nine ingestion documents, their approval status (annex section 9) and the four phase files. Failure mode: amended text contradicts an approved record; the build step re-runs the IS-0 static gates and the reviewer reads the diffs. Later builds hit Section 12 triggers listed in annex section 10 and need the owner's authorization then. This plan needs none.

## Recovery test (stateful additions)

The allowlist and hold tables survive a restore: entries are suspended until re-confirmed, revocations stay honoured (0 honoured), holds are replayed from the event stream within its 7-day window, and a rescan at current versions follows. Rescan resumes idempotently, keyed by document and version. Extends EG71 and kill point K13.

## Rollback

Revert the plan and amendment commits; nothing runs, so nothing unwinds. In later builds retro rescan, the second engine and the events each sit behind a Git-only flag. Switching a flag off stops new rescans and events, never lifts an existing hold, and never makes a document clean without a scan.

## Owner decisions

- **OD-1:** add a second commercial engine (licence, cost), now, later behind the interface (recommended), or never.
- **OD-2:** the provisional numbers: 1 reserved rescan slot per level pool, 5-minute grant, 72-hour scan-version bound, `max(5, 1%)` breaker, 1-hour hold page, 24 h and 72 h review age, 30-day allowlist expiry, 90-day deprecation notice. All `ASSUMED`.
- **OD-3:** whether a Public or Internal sample may go to a vendor for a false-positive report. Recommended: no, until a tenant policy allows it.
- **OD-4:** whether an unexpired allowlist entry may serve as the release disposition at Public and Internal only. Recommended: yes at those levels, never above. Until decided, every document needs its own disposition.
- Approval of this plan, by a typed message naming the plan and its full 40-character commit SHA.

Owner authorizations needed for this plan: none.
