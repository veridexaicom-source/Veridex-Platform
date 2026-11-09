# Ingestion Service Migration, Cutover, and Rollback (D8)

| Field | Value |
| --- | --- |
| Deliverable | D8 of the Enterprise Ingestion Service plan; evidence for EG7 |
| Proof class | static (failure review) |
| Status | `APPROVED` by Daniel Gessel (`gesseld`) on 2026-10-02, by explicit reply "Approve D1, D4, D7 and D8". Approval covers the decisions, the 30-day rollback window, the shadow method, and the abort pre-authorization. |
| Depends on | D2 reuse matrix, D3 provenance, D4 threat model, D5 contracts, D6 SLOs, D7 failure matrix |
| Evidence label | Design decisions. Items marked `VERIFIED` were read in this repository; the rest are proposals. |

## What exists today

| Finding | Label |
| --- | --- |
| No ingestion service code exists in this repository. `kubernetes/applications/ingestion-service/` holds only a `.gitkeep`, and there is no `services/ingestion-service/`. | `VERIFIED` |
| The namespaces `veridex-apps` and `veridex-workers` are in the namespace map; the plan requires their promotion bundles before any workload starts. | `DOCUMENTED` (`docs/architecture/namespace-map.md`) |
| The K3s-HA ingestion service is a read-only reference. Whether it holds tenant documents that must move to this platform is not known. | `UNKNOWN` <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| The plan allows no production or tenant content before Phase IS-8 closes. | `VERIFIED` (plan Section 2) |

Because nothing is deployed here, the "legacy path" in the plan is the old
K3s-HA behavior, not a running Veridex service. Decisions M1 and M2 say what <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
that means.

## Decisions

| # | Decision | Status |
| --- | --- | --- |
| M1 | No data migration from K3s-HA by default. Compatibility is behavioral: upload and session identifiers, RFC 7807 error shape, and an additive status resource. If K3s-HA holds tenant documents that must move, a separate migration plan is required first (open decision O1). | Approved 2026-10-02 <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| M2 | There is no transitional service that carries both the synchronous saga and the new design. The saga is never ported (D2 row R2). D86 therefore means: show that the synchronous path is absent from the shipped image and from the routing configuration. | Approved 2026-10-02 |
| M3 | Shadow comparison (D83) runs the golden corpus against the new service and against the pinned K3s-HA source built in an isolated environment, then diffs the outcomes. It never sends traffic to the live K3s-HA cluster, which stays read-only. | Approved 2026-10-02 <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| M4 | Database changes are expand, migrate, contract. The first release is all expand: new tables only, nothing existing is touched. Contract steps wait for the rollback window. | Approved 2026-10-02 |
| M5 | Rollout is tenant-cohort based, one cohort at a time, with zero-tolerance and SLO-based abort triggers. Until Phase IS-8 closes only synthetic content is admitted (plan Section 2); real-tenant cohorts start after closure is authorized. | Approved 2026-10-02 |
| M6 | Before the first cohort there is no prior admission path. Rolling back then means admission off with status reads kept. | Approved 2026-10-02 |
| M7 | The rollback window is 30 days after the last real-tenant cohort is enabled. It matches the 30-day quarantine, soft-delete, and session-record retention. States with no 30-day bound (reconciliation flags, trusted documents) are covered by the mixed-version rules, not by the window. `ASSUMED`; approved with this record (O2). | Approved 2026-10-02 |
| M8 | Rollback never lowers a label or widens access. The previous version must enforce labels, or admission stays off. | From plan Section 14 |
| M9 | Rolling back traffic, an image, or a configuration never deletes data. Destructive actions need their own explicit authorization from Daniel Gessel. | From plan Section 14 |
| M10 | After a database restore, the orphan deleter stays disabled until reconciliation finishes (D1 restore rule). | Approved 2026-10-02 |

## Rollout stages

All changes reach the cluster through Git and Argo CD. Nothing is applied by
hand except a recorded, expiring emergency mutation.

| Stage | What happens | Entry condition | Exit evidence | Rollback | Plan items |
| --- | --- | --- | --- | --- | --- |
| S0 | Prerequisites | Phases IS-1 to IS-6 Verified; D6 thresholds set; counsel confirms retention before any real classified content | Gate evidence retained | None; nothing is deployed | EG14 to EG48 |
| S1 | Namespace promotion bundle: safeguards before any pod | S0 | No interval with an unprotected pod; named owner, purpose, and one Argo CD path per namespace | Revert the commit; no workloads exist | D76, EG49 |
| S2 | Argo CD AppProject permission change, alone in its own change | S1 reconciled | Permission live and reviewed before any dependent Application | Revert the commit | D78 |
| S3 | Application with digest-pinned images, admission disabled | S2 | Synced and Healthy at the intended revision; workloads and endpoints ready | Revert the revision | D77, D79, EG50, EG51 |
| S4 | Database expand migration | S3 | New tables present; no existing table changed | Forward repair; never reverse a released migration that holds data | D80 |
| S5 | Dark deployment: service running, external admission off | S4 | Health, metrics, and alerts live | Scale to zero or keep admission off | D81 |
| S6 | Synthetic canary: admission, scan, promotion, event, and workflow, no external traffic | S5 | One complete trace for each path, including a rejected and a quarantined file | Stop the canary; keep data | D82, EG52 |
| S7 | Shadow comparison against the pinned K3s-HA behavior (M3), no duplicate identities | S6 | Every difference dispositioned | None needed; no live traffic | D83, D85, EG54 <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| S8 | Progressive ramp with synthetic content only | S7 | Each ramp step holds for its observation window without tripping an abort trigger | Admission to zero; reconcilers keep running | D84, EG53 |
| S9 | Real-tenant cohorts, one at a time | Phase IS-8 closed and closure authorized; the sole-operator exception ended for any level above Internal; counsel confirmed retention | Each cohort holds for its observation window without tripping an abort trigger | Admission to zero for that cohort; reconcilers keep running | D84, EG56 to EG62 |
| S10 | Prove the synchronous path is absent (M2) | All real-tenant cohorts enabled | Image and routing inspection retained | Re-enable the previous cohort routing | D86 |
| S11 | Contract cleanup | The rollback window has ended and a restore drill passed | Cleanup recorded after a validated backup | Restore by the single approved mechanism | D87, D88, EG55 |

## Cohorts

| Cohort | Who | Levels allowed |
| --- | --- | --- |
| C0 | Synthetic canary tenant (Phases IS-7 and IS-8) | All five, with synthetic data only |
| C1 | The platform owner's own tenant, after Phase IS-8 closes | Public and Internal |
| C2 and later | Real tenants, named one at a time, after Phase IS-8 closes (`UNKNOWN`: none are named yet) | Up to the highest level the exception allows |

Executive Only is not admitted in any cohort until a second human approver and a
compliance reviewer exist (access model decision 3).

## Abort triggers and authority

Hard triggers stop the rollout at once:

- any cross-tenant or access-control violation;
- any acknowledged document lost;
- any unsafe promotion (unscanned, infected, or unknown content in trusted
  storage);
- any false scan verdict;
- a duplicate document identity;
- reconciliation that does not converge on a bounded path;
- incompatible client behavior.

Soft triggers are SLO burn, backlog, or capacity beyond the limits that D84
sets. Their numbers are `UNKNOWN` until D6 thresholds are set.

### Detectors

Each hard trigger needs a detector. These are added to the D66 alert list.

| Trigger | Detector |
| --- | --- |
| Cross-tenant or access-control violation | The D104 probes run continuously as a canary, plus an audit query; any hit pages at once |
| Acknowledged document lost | Compare acknowledged IDs against database rows and objects, on a schedule and after every restore |
| Unsafe promotion | Audit that every trusted object has a clean verdict bound to its object version and checksum |
| False scan verdict | Known-bad and known-clean samples scanned each interval; any wrong verdict aborts |
| Duplicate document identity | Unique-constraint violation counter and a duplicate-ID query |
| Reconciliation not converging | State-age alerts against the D6 thresholds (`UNKNOWN` until set) |
| Incompatible client behavior | Canary client contract test against the current API version |

### Authority and pre-authorization

Daniel Gessel authorizes traffic rollbacks. Approved on 2026-10-02: this record also records a standing authorization for the abort automation to
set admission to zero through the version-controlled control. Applying it is a
Git change made by the automation identity, so the "reviewed in Git" guard
holds. The mechanism is open decision O6. Restoring admission always needs a
person. A destructive data action always needs its own explicit authorization.

## Rollback by layer

| Layer | Rollback action | Must not touch | Guard | Verification |
| --- | --- | --- | --- | --- |
| Traffic | Set admission to zero through the version-controlled routing or feature control; keep status reads and reconcilers | Documents, objects, queues | The control is in Git and reviewed | Admission returns 503 with Retry-After; status reads work |
| Application | Revert the revision in Git; Argo CD reconciles | Namespace, database, buckets | Previous image enforces labels, or admission stays off (M8) | Synced and Healthy; no drift |
| Database | Prefer forward repair; reverse only unreleased, disposable migrations | Admitted identities, events, verdicts, custody, label history | Expand-only schema keeps the previous image compatible | Row counts and identities unchanged |
| Events and workflows | Stop new admission; let workers and reconcilers drain | Outbox rows, DLQ, Temporal histories | Consumers tolerate events from before the rollback | Outbox converges; no lost event |
| Objects | None. Cleanup only after the reconciler proves an object is an orphan | Raw, quarantine, and trusted objects with a database row | Identity and checksum match | No admitted object missing |

## Data preserved by every rollback (EG7)

| Data | Traffic | Application | Database | Events and workflows | Objects |
| --- | --- | --- | --- | --- | --- |
| Raw and quarantine objects | Kept | Kept | Kept | Kept | Kept |
| Document rows and identities (`document_id`, `upload_id`) | Kept | Kept | Kept | Kept | Kept |
| Trusted objects and registrations | Kept | Kept | Kept | Kept | Kept |
| Outbox rows and DLQ entries | Kept | Kept | Kept | Kept | Kept |
| Temporal histories | Kept | Kept | Kept | Kept | Kept |
| Custody, label history, and approvals | Kept | Kept | Kept | Kept | Kept |

No rollback layer deletes any row above. The only deleting steps are retention
deletion and contract cleanup. Retention deletion runs by rule and never
removes the only copy of an admitted document (invariant 13). Contract cleanup
needs a validated backup, a passed restore drill, and separate authorization.

## Mixed-version rules

- A new version writes only expand-only columns and tables. The previous version
  ignores them and reads what it needs.
- The previous version must still check labels on every read. If it cannot,
  admission stays off.
- Events carry a schema version. Consumers accept the previous version for the
  whole rollback window.
- Before the first release there is no previous version (M6).
- Temporal: workflows use versioning. A revert must leave the previous worker
  able to replay every in-flight history, and a worker rollback is blocked while
  a history exists that only the newer worker can replay.
- Compatibility tests for these rules, including replay on the reverted worker,
  are part of EG53.

## Backups and restore

- Take and validate a backup before any irreversible step.
- Each data set has exactly one authoritative restore mechanism. Never restore
  the same database volume with both a volume-level restore and point-in-time
  recovery.
- After a database restore, the orphan deleter is disabled until reconciliation
  finishes, so an acknowledged object with no restored row is never deleted
  (D1 restore rule; D7 rows F-50 and kill point K13).
- A restore re-applies erasure and retention and keeps legal holds (D7 rows
  F-51, F-54).

## Client compatibility

- Keep upload and session identifiers and the RFC 7807 error shape.
- Add the asynchronous `202` response and status resource as a new API version.
  The old synchronous response is not offered (M2).
- Provide browser queue fixtures so a client mid-upload resumes correctly (D62).

## Rollback verification

After any rollback, show that: the supported cohort is served or admission is
cleanly off; status reads work; no admitted object is missing; no document
identity is duplicated; no unsafe object was promoted; the outbox and queues
converge; Argo CD is Synced and Healthy; and there is no unauthorized drift.

## EG7 argument

EG7 needs a design with no data-loss rollback path. Every rollback action in
the table above touches traffic, a Git revision, expand-only schema, or the
drain of queues, and none deletes admitted data. Deletion happens only through
retention and contract cleanup, each with its own guard and authorization.
This is a design review. It becomes evidence for a running system only through
the rollout drill (EG53) and the restore drill (EG57).

## Open decisions

| # | Decision | Needed before |
| --- | --- | --- |
| O1 | Resolved 2026-10-02: Daniel Gessel stated the cluster is new and still being built, so no tenant documents exist to move. No migration plan is needed and M1 stands. | none |
| O2 | Resolved 2026-10-02: the 30-day rollback window (M7) is approved with this record. | none |
| O3 | Resolved 2026-10-02: the shadow method (M3) is approved with this record. | none |
| O4 | Name the real tenants for cohort C2 and later. | S9 |
| O5 | Set the abort-threshold numbers in D84 from the D6 thresholds. | S8 |
| O6 | Choose the version-controlled mechanism that sets admission to zero (routing weight or feature control). | S5 |

## Review history

- 2026-10-02: advisory LLM review by a fresh-context general-purpose subagent
  (Sonnet 5.5), kept as evidence and not an approval. It reported 15 findings
  against D1, D4, D7, and D8. Daniel Gessel approved the recommended fixes the
  same day. This revision applies them. The document stayed `PROPOSED` until
  Daniel Gessel approved it on 2026-10-02 (see Status).
