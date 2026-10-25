# Security review, confirm pass: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide Sections 2A.2, 2A.5 and 2A.6), the same subagent as pass 1, resumed; the harness has not shown it an agent id |
| Model | `claude-opus-5-5` (requested by the planner session; not verified from the transcript) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex `plan-v0.15-gap-closure-annex.md` |
| Head reviewed | `ca2a17f70ef8601fe5d427881362512647e3a40a` (PR 752), confirmed by the reviewer with `git rev-parse HEAD`; it read the plan, the annex and the evidence diff against `24038d40` |
| Date | 2026-10-25 |
| Pass | Final allowed pass for this role |
| Verdict | **FAIL**: 14 of 15 pass-1 findings fixed or narrowed; 5 new medium findings (S16 to S20), S9 still medium, S7 partly fixed |
| Independence | Did not open the other reviewer's pass-1 file. Did not re-read the nine source documents beyond the lines cited; the evidence-file diff only relabels items and adds no new security claim. |

Line numbers are in the annex unless another file is named.

## Status of S1 to S15

| ID | Status | Evidence |
| --- | --- | --- |
| S1 | FIXED | Annex L11-12 and L45 (invariant 21), EG73 at L52. The delivery timing gap is S19. |
| S2 | FIXED | Annex L22: a pre-signed grant per work item, no standing scanner credential, the ingestion worker writes the hold. S16 and S17 concern the grant. |
| S3 | FIXED | Annex L25 and plan L42. |
| S4 | FIXED | Annex L21, L23, L13-16. |
| S5 | FIXED | Annex L30-32 and OD-4 at plan L71. |
| S6 | FIXED | Annex L30 and L46. |
| S7 | PARTLY FIXED | Annex L34 and plan L60. Entries are suspended after a restore and holds are replayed, but the replay window has a gap (S18). |
| S8 | FIXED | Annex L41. |
| S9 | PARTLY FIXED | Annex L61-62: field lists fixed and events partitioned by level. Open: an hourly tenant total still gives the exact size of a single Restricted upload to a lower-clearance reader. The plan accepts it "with the owner and expiry of B14", but there is no owner decision and no ledger row (guide Section 4), and EG76 (annex L55) does not test usage events. **Medium.** |
| S10 | FIXED | Annex L66. The staging-area option is S20. |
| S11 | FIXED | Annex L24 and L56. |
| S12 | FIXED | Annex L39-40. The scan-time check stays `UNCONFIRMED` with an owner and expiry. |
| S13 | FIXED | Annex L41 and plan L64. |
| S14 | FIXED | Annex L88. |
| S15 | FIXED | Annex L24. |

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| S16 | medium | Annex L22 | The plan does not say how the pre-signed URL reaches the scanner. It is a bearer token (invariant 12). If the orchestrator passes it as a Temporal activity input or in a work-item row, an operator with Temporal UI access, or a compromised scanner pool of another level that can read the shared work table, copies the URL and fetches the object within 5 minutes: a content read without break-glass (EG66) and a cross-level read. | Deliver the URL only to the target pod over the authenticated channel. Never put it in Temporal payloads, database rows, logs or traces; redact it. Add a case to EG73 or EG66. |
| S17 | medium | Annex L22; plan L455 | Whoever signs the URL needs a standing trusted-read credential. As written that is the ingestion worker, which already holds raw-zone credentials. One compromise of that worker reads the trusted zone for every tenant and later every level. That breaks the separation of raw and trusted credentials and, from Confidential up, D101. | A separate signing identity per level, limited to reading single objects in that level's trusted prefix, with no list permission and no raw credential. Add it to D101 and EG65. |
| S18 | medium | Annex L34; plan L60 | Holds are replayed only from the 7-day stream. If the restore point is older than 7 days, holds set after it are lost, and the follow-up rescan can take more than 83 hours (annex L24) while the documents stay readable. Revocations live only in the database custody chain, so a restore loses them too, and a creator can re-confirm a revoked entry without knowing it was revoked. | Persist holds and revocations outside the database (for example as a trusted-object tag through File Manager, or in the custody export). Until reconciliation finishes, deny reads of documents whose verdict predates the restore point. |
| S19 | medium | Annex L12; EG73 at L52 | The hold reaches File Manager asynchronously through the outbox and NATS, and relay lag is unbounded by design (O40). With NATS down when the hold commits, File Manager serves the held file for the whole outage. EG73's "0 served while held" cannot be met. F-62 (annex L84) has no defined outcome. | File Manager checks holds on the read path and fails closed, or acknowledges the hold synchronously. Define F-62. Restate the EG73 threshold with a bounded lag and a page. |
| S20 | medium | Annex L66 | "Or a staging area" allows one shared bucket that holds in-progress uploads of every level. If the internet-facing tusd is compromised it reads Restricted uploads from the shared staging area, breaking separate storage, credentials and keys from Confidential up (D101). | Make the staging area per level too (prefix, credential and key), or remove the option. |
| S21 | low | Annex L14 | Confirm moves the file through TX9, which moves raw to quarantine, but a held `AVAILABLE` file has trusted bytes. It fails safe, because the hold stays. | Define a trusted-to-quarantine move and File Manager deregistration. |
| S22 | low | Annex L33 | A ruleset floor lets an entry suppress a redefined signature with the same name for up to 30 days. | Re-evaluate the entry when the signature body digest changes. |
| S23 | low | Annex L23 | "Errors change nothing about serving" conflicts with the failure matrix default "exhausted means deny". A file that crashes the new engine version stays served until a person acts on the 72-hour alert. | State the exception in the failure matrix and the runbook. |
| S24 | info | Architecture L96-98 | A release still has to cite a clean verdict, so a quarantined false positive can never be released. | Settle in OD-4 or in the amended architecture text. |

## Attacks tried that found nothing

Clearing a hold with a clean rescan, a flag, a rollback, a restore or an agent (blocked, annex L16 and L48). A storm used to suppress real detections (every hit is held). Self-approval by the sole operator (blocked by "not the uploader"; fails closed). Tenant-admin or cross-tenant allowlist entries (excluded). Allowlisting heuristic findings (excluded). A grant that allows listing or reading a different object version (excluded). Mixed verdict results (error plus FOUND, error plus heuristic) never end clean. Zero rules loaded, a tampered digest, YARA modules (covered). Owner, actor or filename in events, and a tenant label on metrics (excluded). Forged, duplicated or lost hook calls, label taken from upload metadata, another tenant's session URL (covered). Shared rescan slots across levels (excluded). The Section 12 trigger list for the build is complete.

## Not checked

No code exists, so every attack is on paper. The tusd and ClamAV behaviour is vendor documentation only.

## Reviewer's next step

Under Sections 2A.5 and 2A.6 this was the last pass. The builder must stop and ask the owner to accept each open finding (with a ledger row) or to allow one more pass.
