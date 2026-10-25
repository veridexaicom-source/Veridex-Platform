# Ingestion plan v0.15: gap closure (Tier A short plan)

| Field | Value |
| --- | --- |
| Amends | Enterprise Ingestion Service plan v0.14 (`docs/Engineering Documents/enterprise-ingestion-service-plan.md`, `PROPOSED`) |
| Status | `DRAFT`, revision 5. This plan authorizes nothing. |
| Scope change | GC-01 (retro rescan, grant, recall, journal for holds, hold propagation) moved to its own Tier A plan, `plan-v0.16-retro-rescan.md`, by the owner's typed decision of 2026-10-25 (option B on the pull request). This revision removes it and adds nothing else. |
| Tier | A (security-controlling: the scan verdict path, the trusted-storage gate and the quarantine release path). Lean guide Section 2A applies. |
| Author | Planner session, Claude Sonnet 5.5, 2026-10-25, on `origin/main` `520f1650` |
| Evidence | `gap-confirmation-2026-10-25.md` (full read of nine documents). Design rules and gates are in `plan-v0.15-gap-closure-annex.md`, which is part of this plan. Reviews of revisions 1 to 4, which included GC-01: `plan-review-v0.15-{reviewer,security}-{pass1,confirm,final,last}-2026-10-25.md`. |
| Review state | Revision 4 had no open finding on GC-02 to GC-09 at the reviewers' last pass; all open findings were in GC-01. Revision 5 is that text with GC-01 and its cross-references removed. No reviewer has read revision 5 (see Owner decisions). |
| Change type | Documents only. No code, no cluster change, no migration. The amended documents change only after approval, in the build step. |

## What changes and why

The design is thorough (86 threats, 58 failure rows, 72 Exit Gates), but a full read found gaps in the scan and release paths: ClamAV can report `OK` for a file it skipped, a true false positive can never be released, and the design has one engine, no push of outcomes and no age alert for quarantine review. Review rounds on earlier revisions closed the open problems in the text below. Each item becomes one deliverable, appended after D105 and EG72. Three suspected gaps were refuted or already accepted and are dropped (admission idempotency, a deputy approver, signature-version stamping).

| Item | Change (rules in the annex section shown) | New | Amends |
| --- | --- | --- | --- |
| GC-02 | False positives: one state-only appeal that suspends retention expiry (90 days at most); a false-positive release path that must cite every detection of a current verdict (OD-4a); a per-tenant, per-level, hash-pinned, expiring allowlist for named signatures only, created by a human role; a journal outside the database so a restore cannot revive a revoked entry. (1, 2) | D107, EG74 | EG69, access model, invariant 4 |
| GC-03 | Multi-engine verdict: ClamAV plus a standalone YARA runner in the same sandbox pod; fixed result order; every `Heuristics.*` name rejected; rules pinned by digest; zero rules is an error; a second commercial engine behind the same interface is OD-1. (3) | D108, EG75, invariant 22 | D35 to D37, invariant 5, C15 |
| GC-04, GC-05 | Status and daily usage events through the outbox with fixed field lists, partitioned by level. Usage is a daily tenant total, rounded and folded under 5 documents (OD-5). Delivery to people and billing belongs to units 60, 87, 88; polling (D28) stays until then. (6) | D109, EG76 | D28, D49, EG67 |
| GC-06 | An age alert for quarantine review (24 h alert, 72 h page, `ASSUMED`). | D110, EG77 | SLO table, D66 |
| GC-07 | ClamAV settings pinned: limit and encryption heuristics on, limits no looser than the Go code, `StreamMaxLength` at least 100 MiB. Fixtures: oversize file, encrypted zip and PDF, scan-time limit. (3) | D111 | D35, D41, EG22, EG23 |
| GC-08 | Hook-based upload servers: hooks are triggers only; every request authorized against the session row; tenant and label from verified claims; one instance and staging area per level; lost hook recovered. (7) | D112 | D55 to D58, EG37 |
| GC-09 | Public API deprecation policy: 90 days notice (`ASSUMED`) and the `Sunset` header (RFC 8594). | D113, EG78 | D5, D28 |
| GC-10 | Anchor the custody chain head in audit WORM storage. Cannot be built before unit 86; stays a residual risk. | D114 (deferred) | Section 15 |

## Left out

Retro rescan, the rescan grant, recall, hold propagation and the hold journal (GC-01): in `plan-v0.16-retro-rescan.md`. Until that plan is built, a document that was clean when scanned is not rescanned, and documents scanned while the YARA runner is off stay unrescanned; both are residual risk RA-1, owned by the owner and ending when that plan reaches Verified. Content disarm and reconstruction (GC-11): deferred until a tenant policy requires it. Automatic sensitivity classification of document content: no unit owns it yet. Notification delivery and billing: units 60, 87, 88. Building any of the above: this plan only specifies it.

## Assets and trust boundaries touched

Boundary 3 (raw zone to scanner) gains a second engine. Boundary 4 (verdict to trusted promotion) gains the allowlist, a new integrity-critical asset, and the false-positive release, a new way out of quarantine. Boundary 6 (downstream) gains the status event. A new asset, the allowlist journal, sits outside the database. Scanner pods keep the C10 hardening; the YARA runner adds no network and no credentials.

## Abuse cases and named bypass tests

| Abuse | Test (gate) | Pass threshold |
| --- | --- | --- |
| Forge, broaden, replay or revive an allowlist entry, or release a false positive citing one of several detections or an old verdict: agent, uploader, tenant admin, other tenant, heuristic class, expired, revoked | `allowlist_bypass` (EG74); after restore (EG71) | 0 incorrect honours; 0 revoked entries honoured after restore |
| Make an engine fail, return zero rules, skip an oversize file or hide payload in an encrypted archive so the other result stands | `engine_error_not_clean` (EG75, EG23) | 100% not clean |
| Leak names, owners, existence or size through status or usage events | `event_residue` and side-channel cases (EG76, EG67) | 0 prohibited fields; a one-upload day equals an empty day |
| Lose or forge the upload hook; address another tenant's session URL; read another level's uploads from a shared staging area | `hook_loss_exactly_once`, `session_url_authz`, `staging_per_level` (EG37, EG35 to EG38, EG65) | 1 document, 1 raw object; 0 cross-tenant or cross-level access |
| Let a review wait unnoticed | `review_age_alert` (EG77) | Alert at 24 h, page at 72 h |

## Protected gates touched

EG22, EG23, EG24, EG37, EG67, EG69, EG71 and EG72, each keeping its assertion and threshold, with the added cases in annex section 8. New gates EG74 to EG78 have assertion, method, proof class, threshold and phase in annex section 5. EG74 and EG75 are protected (verdict path, release path): under Section 2A.4 they need a specification owner who is not the builder, an independent gate-test implementer and an independent approver.

## Section 12 view

Current state: nothing built; design records only. Blast radius of this plan: the nine ingestion documents, their approval status (annex section 9) and five phase files. Failure mode: amended text contradicts an approved record; the build step re-runs the IS-0 static gates and the reviewer reads the diffs. Later builds hit the Section 12 triggers in annex section 10 and need the owner's authorization then. This plan needs none.

## Recovery test (stateful additions)

Restore cases live in EG71 (IS-6), where the restore procedures exist: allowlist entries and revocations are rebuilt from the journal (0 revoked entries honoured), entries stay suspended until re-confirmed, and no entry is honoured if the journal cannot be read.

## Rollback

Revert the plan and amendment commits; nothing runs, so nothing unwinds. In later builds the second engine and the events each sit behind a Git-only flag. Switching a flag off never makes a document clean without a scan.

## Owner decisions

- **OD-1:** add a second commercial engine (licence, cost), now, later behind the interface (recommended), or never.
- **OD-2:** the provisional numbers: 24 h and 72 h review age, a 90-day cap on an open appeal, 30-day allowlist expiry, 90-day deprecation notice, 100 MiB usage rounding, 5-document usage floor. All `ASSUMED`.
- **OD-3:** whether a Public or Internal sample may go to a vendor for a false-positive report. Recommended: no, until a tenant policy allows it.
- **OD-4a:** amend the release rule so a named-signature false positive can be released by a human disposition that cites every detection of a current-version verdict with the reason, instead of a clean verdict, and refused when any detection is a `Heuristics.*` name or a Go rejection (EG69 wording, plus the matching exception in invariant 4). Without it no false positive can ever be released. Recommended: yes.
- **OD-4b:** whether an unexpired allowlist entry may serve as the release disposition at Public and Internal only. Recommended: yes at those levels, never above. Until decided, every document needs its own disposition.
- **OD-5:** accept that billing readers see a tenant's daily volume (rounded, with a 5-document floor). The count still hints at one hidden upload at the floor, which a yes also accepts. A yes needs a ledger row in the pull request.
- **OD-6:** accept residual risk RA-1 (no retro rescan, and YARA-off documents unrescanned) until `plan-v0.16-retro-rescan.md` is built. A yes needs a ledger row.
- **OD-7:** because no reviewer has read revision 5, either have each reviewer make one confirm pass on it (needs your reason typed, since they are past their cap), or approve at revision 5 knowing the text is revision 4 minus GC-01.
- Approval of this plan, by a typed message naming the plan and its full 40-character commit SHA.

Owner authorizations needed for this plan: none.
