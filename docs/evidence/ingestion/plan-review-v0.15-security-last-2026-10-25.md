# Security review, last confirm pass: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide Sections 2A.2, 2A.5 and 2A.6), the same subagent as the earlier passes, resumed; the harness has not shown it an agent id |
| Model | `claude-opus-5-5` (named in an earlier API error for this agent; the transcript was not otherwise inspected) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex `plan-v0.15-gap-closure-annex.md` |
| Head reviewed | `5c54a491699a55d11d6fc786f9de53fe30dc4974` (PR 752), confirmed by the reviewer with `git rev-parse HEAD`; it read the full annex and the diff against `80364f58` |
| Date | 2026-10-25 |
| Pass | The second extra pass the owner allowed under Section 2A.5 (reason quoted in the pull request) |
| Verdict | **FAIL**: all seven findings open from the last pass are fixed; the new protocol text raises three new medium findings (S32, S33, S35), one low, one info |
| Independence | Did not read the other reviewer's output. |

Line numbers are in the annex.

## Status of the open findings

| ID | Status | Evidence |
| --- | --- | --- |
| S25 | FIXED, residual in S32 | L26-28: the orchestrator offers the item, the pod claims it by compare-and-set, the signer checks a nonce, one grant per item, rate limit |
| S26 | FIXED, gap in S33 | L13: per-level counter row, contiguous watermark, a dead-letter stops the watermark |
| S28 | FIXED | L32: 1-in-10 minimum share, round-robin across tenants, capped at 1 per pool |
| S29 | FIXED | L53: current verdict, every detection cited, heuristics and Go rejections refused, invariant 4 exception; EG74 at L77 |
| S27 | FIXED, residual in S34 | L19: unique keys, object lock `UNCONFIRMED` with an owner and expiry, exits written after the commit |
| S30 | FIXED | L58 |
| S31 | FIXED | L89 |

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| S32 | medium | L26-28 | The signer can only identify the pool, and "a pod is discarded after every rescan" cannot be enforced against a pod whose identity nobody can verify. A scanner pod is silently compromised during an admission scan. It wins the claim race for every offered rescan item, presents its own nonces and receives every grant at exactly the allowed rate, so the rate alert never fires. Over its lifetime (the recycle count is self-counted and `UNKNOWN`) it reads every rescan object of its level across all tenants. The honest pods' claims just fail. | Run each rescan in a fresh pod or Job created by the orchestrator, with the item bound at creation through a one-time token and a hard `activeDeadlineSeconds`. Or alert on every claim whose lease expires without a verdict, and on claims that outnumber pod starts. |
| S33 | medium | L12-13 | A contiguous watermark proves there are no gaps, not that the view is current. The relay or NATS stops; hold N+1 commits; a consumer at watermark N sees no gap and keeps serving the held document for as long as the outage lasts. That reopens S19. Freshness "not a heartbeat" leaves the consumer no way to learn the current head of the sequence. | The consumer must learn the per-level head sequence, with a timestamp, within the lag by a path that does not depend on event delivery (a direct read of the ingestion head, or an authenticated beacon). The view is stale when the head is unknown, or when head is greater than the watermark for longer than the lag. Add NATS-stopped and relay-stopped cases to EG73. |
| S35 | medium | L46 | The recall identity can delete trusted objects of its level, and object-store policy cannot limit that to "the verified object". A compromised recall worker derives object keys from document IDs and deletes trusted objects of that level for every tenant, often the only durable copy (invariant 13). It also goes around File Manager, which owns the trusted objects. | File Manager performs the delete after the TX10 commit, or the trusted bucket is versioned with object lock or a delete-marker retention window so a recall delete can be recovered. Add an EG79 case: the recall identity tries to delete an object that is not being recalled. |
| S34 | low | L19, L58 | For holds, "written before it is acknowledged" does not fix the order against the database commit. A crash between the commit and the journal write, followed later by a restore to before that point, loses the hold. The restore path no longer gates reads on a rescan. | Write the hold journal record before the database commit (a phantom hold fails safe), or have the reconciler backfill missing hold records from the database, as it already does for exits. |
| S36 | info | L13 | One dead-lettered hold event stops the watermark for a whole level, so every tenant at that level is denied reads. Fail-closed and paged, but one tenant's problem becomes a platform-wide outage. | Mention it in F-62 and the runbook. |

## Attacks tried that found nothing

A second pod claiming an item already claimed (the compare-and-set and the one-grant flag stop it). Replaying a grant or a nonce (the nonce is stored only as a hash, the URL in memory only). A cross-level claim or grant (work tables and signers are per level). Advancing the watermark past a missing event (only contiguous numbers advance it; a counter row updated in the same transaction leaves no gaps on rollback, and the row lock keeps commit order equal to sequence order). Forging hold-class events (the relay is authenticated, E2). Denial of service against admission through the minimum share (capped at 1 rescan per pool, so admission waits at most one file's scan). A tenant filling the rescan queue (round-robin across tenants). A partial false-positive release, or one on an old verdict (refused by EG74). Journal overwrite, or an exit recorded before its commit (fixed). An unreadable journal after a restore (every read is denied). The usage floor as an oracle (accepted under OD-5).

## Not checked

No code exists, so every attack is on paper. Whether MinIO object lock works in our deployment. How tusd authorizes HEAD and PATCH (`UNCONFIRMED`; owner Client Sync; does not block).

## Reviewer's next step

Under Section 2A.6 the builder stops and the owner either accepts each finding with a ledger row or asks for the fixes.
