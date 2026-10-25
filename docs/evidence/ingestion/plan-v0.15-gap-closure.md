# Ingestion plan v0.15: gap closure (Tier A short plan)

| Field | Value |
| --- | --- |
| Amends | Enterprise Ingestion Service plan v0.14 (`docs/Engineering Documents/enterprise-ingestion-service-plan.md`, `PROPOSED`) |
| Status | `DRAFT` for plan review. This plan authorizes nothing. |
| Tier | A (security-controlling: the scan verdict path, the trusted-storage gate and the quarantine release path). Lean guide Section 2A applies. |
| Author | Planner session, Claude Sonnet 5.5, 2026-10-25, on `origin/main` `520f1650` |
| Evidence | `gap-confirmation-2026-10-25.md` (full read of nine documents; every item below is confirmed or partial there) |
| Change type | Documents only. No code, no cluster change, no migration. The amended documents change only after approval, in the build step. |

## What changes and why

The design is thorough (86 threats, 58 failure rows, 72 Exit Gates) but a full read found five confirmed gaps, five partial ones, one constraint and one deferral. The largest: a document that was clean when scanned is never checked again once `AVAILABLE`, and ClamAV can report `OK` for a file it skipped. Each gap becomes one deliverable, appended after D105 and EG72 (the plan's append-only numbering). Three suspected gaps were refuted and are dropped: admission idempotency (D22, D28), a deputy approver (reviewer #2 conditions) and signature-version stamping (invariant 5).

| Item | Change | New | Amends |
| --- | --- | --- | --- |
| G1 | Retro rescan: when the signature or rule database version changes, rescan `AVAILABLE` documents per tenant, in the document's own level pool, at lowest priority and capped at 1 of the 4 global scan slots (`ASSUMED`). A hit sets a `scan_hold` overlay flag (content reads denied, state unchanged) and emits a status event. A storm breaker holds the batch and pages if one update flags more than 1% of a tenant's documents or more than 50 (`ASSUMED`). | D106, EG73, invariant 21, threat C16, failure rows F-59 to F-61 | Architecture 8.2 flags, D36, D39, D67, SLO capacity table |
| G2 | False positives: the uploader may file an appeal that carries state only. Release stays a recorded disposition by someone other than the uploader. An allowlist entry is pinned to one SHA-256 plus the engine and ruleset versions, expires within 30 days (`ASSUMED`), and never turns an engine error or a limit hit into clean. No sample leaves the cluster for Confidential and above. | D107, EG74, invariant 22 | EG69, access model |
| G3 | Multi-engine verdict: ClamAV plus a standalone YARA runner (ClamAV's own YARA is a limited subset) in the same sandbox pod and pool. The worst result wins, an engine error or outage is `Scan held` (never clean), and each verdict records every engine and ruleset version. A second commercial engine sits behind the same interface and is decision OD-1. | D108, EG75 | D35 to D37, invariant 5, sandbox design |
| G4, G8 | Status and usage events through the outbox: `document.status.changed.v1` (IDs and state only) and an hourly per-tenant `ingestion.usage.v1` (counts and bytes). Delivery to people and billing belongs to units 60, 87 and 88; polling (D28) stays until they exist. | D109, EG76 | D28, D49, invariant 18 |
| G6b | A state-age threshold for `QUARANTINED` awaiting disposition: alert at 24 h, page at 72 h (`ASSUMED`, provisional like the others), and an alert in D66. | D110, EG77 | SLO table, D66 |
| G11, C-a | ClamAV configuration: the exceeds-maximum heuristic and `alert-encrypted` on; `clamd` limits no looser than the Go inspection limits; `StreamMaxLength` at least the 100 MiB maximum file size. Fixtures: an oversize file, an encrypted zip and an encrypted PDF. | D111 | D35, D41, EG22, EG23 |
| C-d | If a hook-based upload server (for example tusd) is chosen for D55 to D58, hooks are triggers and never the source of truth: a lost `post-finish` is recovered by the reconciler and finalization stays exactly-once. | D112 | D55 to D58, EG37, failure row F-62 |
| G9 | Public API deprecation policy: minimum notice period and a `Sunset` header (RFC 8594) on every deprecated route. | D113 | D5, D28 |
| G7 | Anchor the custody chain head in the audit WORM store. Cannot be built before unit 86; recorded as a residual risk until then. | D114 (deferred) | Section 15 |

## Left out

Content disarm and reconstruction (G10): deferred until a tenant policy requires it. Sensitivity detection of content: units 94 to 96. Notification delivery and billing: units 60, 87, 88. Building any of the above: this plan only specifies it.

## Assets and trust boundaries touched

Boundary 3 (raw zone to scanner) gains a second engine. Boundary 4 (verdict to trusted promotion) gains the allowlist, a new integrity-critical asset. A new path leaves boundary 4 backwards: `AVAILABLE` to `scan_hold`. Boundary 6 gains two events. Scanner pods keep the C10 hardening; the YARA runner adds no network and no credentials.

## Abuse cases and named bypass tests

| Abuse | Test (gate) | Pass threshold |
| --- | --- | --- |
| Forge or broaden an allowlist entry: by an uploader, an agent, a file type, a second hash, or after expiry | `allowlist_bypass` (EG74) | 0 of all attempts honoured |
| Storm: a bad signature flags a tenant's whole library | `rescan_storm_breaker` (EG73) | Batch held and paged; 0 documents flagged past the limit; admission scan latency stays within the SLO |
| Make one engine fail so the other's `OK` stands | `engine_error_not_clean` (EG75) | 100% end as `Scan held`; 0 clean |
| Skip scanning through size or encryption | `limit_and_encrypted_not_clean` (EG23) | 100% not clean |
| Leak names, owners or content through status or usage events | `event_residue` (EG76, EG67) | 0 prohibited fields |
| Lose the upload hook | `hook_loss_exactly_once` (EG37) | 1 document, 1 raw object |
| Cross-tenant: a rescan or usage job reads another tenant | `rescan_tenant_scope` (EG73) | 0 cross-tenant reads |

## Protected gates touched

EG22, EG23, EG24, EG25, EG37, EG67, EG69, each keeping its assertion and threshold; the changes only add cases. New gates EG73 to EG77 are protected (verdict path, release path, tenancy). Under Section 2A.4 they need a specification owner who is not the builder, an independent gate-test implementer and an independent approver.

## Section 12 view

Current state: nothing built; design records only. Blast radius of this plan: the nine ingestion documents. Failure mode: the amended text contradicts an approved record; the build step runs the repository's document checks and the reviewer reads the diffs. Later builds touch scanner pods, network policy and admission policy, which are Section 12 triggers and need the owner's authorization at that time.

## Recovery test (stateful additions)

The allowlist and rescan state survive a restore without resurrecting an expired entry (expiry is evaluated at use). A restored database resumes retro rescan idempotently, keyed by document and database version. Extends EG71 and K13.

## Rollback

Revert the plan and amendment commits. Nothing runs, so nothing unwinds. In later builds retro rescan, the second engine and the events each sit behind a flag; switching them off falls back to ClamAV-only admission scanning, and never to a clean verdict without a scan.

## Owner decisions

- OD-1: add a second commercial engine (licence and cost), or ship ClamAV plus YARA only. Options: add now; add later behind the interface (recommended); never.
- OD-2: the provisional numbers above (1 of 4 scan slots, 1% and 50, 24 h and 72 h, 30-day allowlist).
- OD-3: whether a Public or Internal sample may go to a vendor for a false-positive report. Recommended: no, until a tenant policy allows it.
- Approval of this plan, by a typed message naming the plan and its full 40-character commit SHA.

Owner authorizations needed for this plan: none.
