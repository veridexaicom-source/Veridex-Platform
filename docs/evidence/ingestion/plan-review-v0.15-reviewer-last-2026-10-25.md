# Reviewer, last confirm pass: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide Sections 2A.2, 2A.5 and 2A.6), the same subagent as the earlier passes, resumed; the harness did not show it an agent id |
| Model | `claude-opus-5-5` (named in an earlier API error for this agent; the transcript was not otherwise inspected) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex `plan-v0.15-gap-closure-annex.md` |
| Head reviewed | `5c54a491699a55d11d6fc786f9de53fe30dc4974` (PR 752), confirmed by the reviewer with `git rev-parse HEAD`; it read the full annex and the diff from `80364f58` |
| Date | 2026-10-25 |
| Pass | The second extra pass the owner allowed under Section 2A.5 (reason quoted in the pull request) |
| Verdict | **CHANGE_REQUEST**: all six earlier findings fixed; one new medium finding (R38) and three low |
| Independence | Did not open the Security Reviewer's files. |

P is the plan; A is the annex.

## Status of earlier findings

| ID | Status | Where |
| --- | --- | --- |
| R33 | FIXED: per-level recall identity (single-object read, write to that level's quarantine, delete after verify, no list); its own account; EG65 and EG79 cases; listed as a Section 12 secret | A:46, A:79 (EG79), section 8 (EG65), section 10 |
| R34 | FIXED: the orchestrator offers one item per pool; the claim is a compare-and-set storing the hash of a nonce; the signer checks claim, nonce, lease and one grant per item; grants are rate-limited and alerted. Identity is per pool until S4 is decided; the plan states that residual and bounds it by the offer cap. | A:26-28 |
| R27 | FIXED: an open appeal suspends expiry for at most 90 days, then the operator is paged; bytes are never deleted automatically | A:52 |
| R35 | FIXED: retention follows the D6 custody rule; records hold opaque IDs only | A:19 |
| R36 | FIXED: reconciliation is the journal replay; held or recalled documents stay denied; an unreadable journal means every read is denied | A:58; P recovery section |
| R37 | FIXED: invariant 4 gets the matching exception; release must cite every detection of a current verdict; `Heuristics.*` names and Go rejections are refused | A:53 |

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| R38 | medium | A:13; EG73 at A:71 | "Freshness is proved by a gap-free watermark, not a heartbeat." Contiguity proves there is no gap among the events a consumer has received. It cannot prove the consumer has seen the newest one. File Manager's JetStream consumer stalls (paused, deleted, or NATS stopped as in EG73's own case) at sequence 100. Ingestion then commits hold 101. File Manager's watermark is still contiguous at 100 and nothing marks its view stale, so it keeps serving the held file indefinitely. That breaks invariant 21 (A:64) and the R24 fix. As written, EG73's "NATS stopped, fails closed" case cannot pass. | Define view age as the time since the consumer last confirmed that its watermark equals the producer's per-level head sequence, fetched by pull from ingestion (or signed head ticks) within the lag. The view is stale when that confirmation is older than the lag, or when head is greater than watermark for longer than the lag. Add the case to EG73. |
| R39 | low | P GC-01 row vs A:32 | The plan row still says "never ahead of admission scans". A:32 now guarantees rescan at least 1 in 10 scan starts even when admission work is waiting. | Align the wording. |
| R40 | low | A:13 | A single dead-lettered hold event stalls the watermark for its whole level. Every consumer then fails closed for every tenant at that level until the operator acts. Closed, but a large blast radius. | Name it in F-62 and the runbook, with a page. |
| R41 | low | A:13 | The per-level counter row is shared across tenants. Under forced RLS with a transaction-local tenant it needs an explicit tenantless policy and a serialization note. | State the table's RLS policy in D99 or D115. |

## Attacks that found nothing

No new identifier collisions (the revision adds none). A compromised pod in a pool can take only the one offered item; it cannot enumerate or reach another level, and a second grant for the same item is refused. The nonce and URL never enter Temporal, the database (only the hash), logs or traces. The recall identity cannot cross levels. A crash between a disposition commit and its journal exit record leaves the document held and the reconciler finishes it. Restoring the database to before a disposition is consistent with the journal. A false-positive release citing only one of several detections, or an old verdict, is refused. A busy admission queue cannot starve rescan, and round-robin offers stop one tenant monopolising it. The 90-day appeal cap ends in an operator decision, never automatic deletion. The journal holds opaque IDs with a defined retention. Tier A is still correct; security-relevant: yes. Still the short-plan shape (plan plus annex).

## Not checked

Whether MinIO object lock and versioned-bucket replication are available, and what their recovery point is (`UNCONFIRMED` in the plan, owner Platform). tusd HEAD and PATCH authorization (`UNCONFIRMED`, with an owner and an expiry). Whether the scan-time heuristic exists (`UNCONFIRMED`, same). No live checks.

## Reviewer's next step

Under Section 2A.6 the builder raises R38 with the owner in PR 752: authorize the one-sentence head-sequence fix plus a confirm, or accept R38 with a ledger row.
