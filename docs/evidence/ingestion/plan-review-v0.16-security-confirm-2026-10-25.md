# Security review, confirm pass: ingestion plan v0.16 retro rescan, hold and recall

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide Sections 2A.2 and 2A.6), the same subagent as pass 1, resumed; the harness shows it no agent id |
| Model | `claude-opus-5-5` (requested by the planner session; not verified from the transcript) |
| Plan | `docs/evidence/ingestion/plan-v0.16-retro-rescan.md` and its annex `plan-v0.16-retro-rescan-annex.md` |
| Head reviewed | `93c9fe4413f80b06104632282d9459636d5de1b2` (PR 753), confirmed by the reviewer with `git rev-parse HEAD`; it read the full plan and annex, the diff against `437272c3` and its own pass-1 record |
| Date | 2026-10-25 |
| Pass | The last pass for this role under Section 2A.2 (two passes per role) |
| Verdict | **FAIL**: revision 2 closes most of pass 1 including the high finding T1. Four medium findings stay open: T3 and T4 partly fixed, T15 and T16 new. |
| Independence | Did not open the Reviewer's file. |

Line numbers are annex lines unless marked P.

## Status of pass-1 findings

| ID | Status | Evidence and residual |
| --- | --- | --- |
| T1 | FIXED | L34-35, L42. The orchestrator is per level, the rescan namespace holds nothing else, and a CEL policy is bound to the orchestrator. Residual is T15. |
| T2 | FIXED | L34, L39. The Job has only its token and no database role; the verdict is accepted once, against the token hash. |
| T3 | PARTLY FIXED (medium) | L17-19. The beacon age check and the epoch are fixed. Open: "commit time of watermark+1" cannot be computed, because the beacon carries only the commit time of the head and the event at watermark+1 is the missing one. An implementer will use the head's commit time. Then, with the relay stopped and a new hold committing every 4 minutes or less (a storm), now minus commit(head) stays under 5 minutes, and hold N+1 is served for as long as the stream continues. Fix: time staleness from the head's commit time in the first beacon that showed head greater than watermark, which is within one beacon interval of watermark+1. Add the stream case to EG73. |
| T4 | PARTLY FIXED (medium) | L14, L72. The epoch is "bumped" from restored state. If both the database and the journal are restored behind the latest epoch (for example the journal replica lags after an object-store loss), the new epoch equals the one consumers already hold. The "head below watermark" check then fails closed only until head climbs back to the watermark. The reused sequence numbers are dropped as duplicates and those held documents are served. Fix: an epoch that is never reused (random ID or derived from the clock); consumers reload on any epoch change. |
| T5 | FIXED | L22 |
| T6 | FIXED | L50, L57-58. Low residual: a write-only recall credential can overwrite a quarantine copy after it has been checked. Version the quarantine prefix or use object lock. |
| T7 | PARTLY FIXED (low) | L57. The plan says "same mechanism as 2.4" but not who creates the recall item and token. State that the signer issues a recall grant only for a document in `recall_pending`, to an item that ingestion creates. |
| T8, T9, T11, T12, T13 | FIXED | L61; L45; L24; L15; L24 |
| T10 | FIXED | L28; P L61. Info: `recalled` markers are permanent, so these flags can effectively never be switched off. |
| T14 (capacity) | FIXED | L44. Low: rescan Jobs are preemptible and the minimum share was dropped, so saturated nodes starve rescan again. Reserve capacity for rescan. |
| L1 | FIXED | L14. Low: a database function cannot write the object-store journal "in one transaction". Define the order: reserve n, journal, commit, then fill any gap. |
| L2, L3, L5, L6 | FIXED | L38, L96, L29 with P L66, L35 |
| L4 | FIXED | L23. Low: a URL issued just before the view updates adds up to one lag to the served bound. Count it in EG73. |
| Info | FIXED | P L68 (OD-R4); L76 |

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| T15 | medium | L35, L39, L42 | **A compromised orchestrator can write false clean verdicts.** The CEL policy pins the image digest but not `command` or `args`, init containers or ephemeral containers. A compromised level orchestrator creates Jobs from the allowlisted image with a shell command. Each Job posts a "clean at current versions" verdict with its token, and does so without a grant (nothing requires one). Each document leaves selection unscanned, and the scan-version-age alert, the only detector, is satisfied. The pass-1 residual names reads only, not this suppression. | Pin command, args and every container's image in the CEL policy. Accept a verdict only if a grant was issued for that attempt. Alert when the time from grant to verdict is under the minimum scan time. State the suppression residual. |
| T16 | medium | L57-58 | **An old signed recall record can still delete a released document.** The record is bound only to a checksum, with no object version ID, no attempt ID and no consumed-record list. Sequence: recall, then a false-positive release, then re-promotion with the same checksum, then the K15 retry or a replay of the dead-lettered event or snapshot after an epoch change. File Manager then hard-deletes the newly released trusted object, which users cannot restore and whose delete marker is `UNCONFIRMED`. Data loss (invariant 13). | Bind the record to the trusted object version ID and the recall attempt. File Manager stores consumed record IDs. Release and re-promotion refuse to run while a File Manager delete is pending. Add an EG79 case. |
| low | low | Section 10 | The recall-record signing key is missing from the Section 12 triggers. | Keep it separate from the beacon and snapshot key and use domain separation. |

## Attacks that found nothing

A Job reading other objects, other tokens, the API or another level (no credential, no service account, egress limited to its own level). Token theft or replay (one atomic compare-and-set; Secrets audited at Metadata level only). An orchestrator reaching another level (per-level Role, signer and network policy). An arbitrary Secret mounted (the namespace holds only tokens). Forged or replayed beacon or snapshot (signed; 90-second age check; snapshot must be at or past head). Selective blocking of beacon reads (fails closed). Standalone increment of the counter (single function, `REVOKE PUBLIC`). Promotion during a hold; a level move racing a recall. Automatic mass recall (needs a human confirm). A batch release sweeping in other detections. Manual recall used to keep malware readable (held content stays denied). Denying service to another tenant through holds or the poison rule (only an insider can affect its own tenant's documents). Leaking hold counts across levels.

## Not checked

No code exists, so every attack is on paper. Kubernetes RBAC and CEL semantics come from documentation the reviewer already knew, not re-fetched. MinIO versioning and object lock, and the unit 57 design, are unverified.

## Reviewer's next step

Under Section 2A.6 the builder stops and the owner decides on T3, T4, T15 and T16: accept them with a ledger row, or allow one more fix pass.
