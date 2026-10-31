# Reviewer, confirm pass: ingestion plan v0.16 retro rescan, hold and recall

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide Sections 2A.2 and 2A.6), the same subagent as pass 1, resumed; the harness shows it no agent id |
| Model | `claude-opus-5-5` (requested by the planner session; not verified from the transcript) |
| Plan | `docs/evidence/ingestion/plan-v0.16-retro-rescan.md` and its annex `plan-v0.16-retro-rescan-annex.md` |
| Head reviewed | `93c9fe4413f80b06104632282d9459636d5de1b2` (PR 753), confirmed by the reviewer with `git rev-parse HEAD`; it read the plan and annex in full plus the diff from `437272c3` |
| Date | 2026-10-25 |
| Pass | The last pass for this role under Section 2A.2 (two passes per role) |
| Verdict | **CHANGE_REQUEST**: of the twenty pass-1 findings, 19 are fixed and Q2 is partly fixed; revision 2 adds five new medium findings (Q21 to Q25) and six low |
| Tier | A still holds; the change is security-relevant; the plan still fits the short-plan shape |
| Independence | Did not open the Security Reviewer's file. Did not read the pass-1 record files or the PR comments. |

P is the plan file; A is the annex.

## Status of Q1 to Q20

Q1, Q3, Q4, Q5, Q6, Q8, Q10, Q11, Q13, Q14, Q15, Q16, Q17, Q18, Q19, Q20: FIXED. Q2: PARTLY FIXED (a dead writer and a replayed beacon now go stale; the case of more than one missed hold is Q21). Q7: FIXED, with one leftover wording clash (Q26). Q9: FIXED, with a gap for other Job-creating identities (Q27). Q12: FIXED; the arithmetic checks: 10,000 x 90 s = 900,000 s, about 250 h on one slot (125 h on two), still over 72 h, so EG43 decides.

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| Q21 | medium | A:15, A:19 | The beacon carries only the commit time of the head, but the freshness rule needs the commit time of watermark+1. NATS is down; hold W+1 commits at T0, and a storm commits W+2, W+3 and so on every minute. The consumer cannot know when W+1 committed. If it uses the head's commit time, the clock resets each minute and it serves W+1's held document indefinitely. As written, the rule cannot be implemented for head greater than W+1. | Put the commit time of each sequence inside the lag window into the beacon or the snapshot. Otherwise time staleness from the oldest unseen sequence, and fail closed when that time is unknown. Add a multi-hold stall case to EG73. |
| Q22 | medium | A:35, A:43 | Rescan Jobs run at low priority by design, so admission pods preempt them. Preemption and the 10-minute deadline look like a failed attempt with no verdict. Under a sustained admission load a clean 100 MiB document is preempted twice, counts as "crashes twice", is held, gets `reconciliation_required`, and its reads are denied and paged. | Count an attempt only when the engine itself fails. Ignore preemption, eviction and node loss (the pod's disruption condition). Add this case to EG73. |
| Q23 | medium | A:22, A:72 | The plan does not say the post-restore snapshot is published only after the journal rebuild finishes. Restore to point P; hold H exists only in the journal. The hold service bumps the epoch and publishes a snapshot of the database holds alone. Consumers load it, reach head, count as fresh, and serve H's document until the reconciler re-applies H. | Publish the new-epoch snapshot only after the journal replay completes, and refuse all serving at the new epoch until then. Add this ordering to EG71. |
| Q24 | medium | A:37-38, A:41-42 | The orchestrator creates every token and the signer has no pod identity. Signer ingress is not limited to the rescan namespace. A compromised orchestrator redeems its own token before the Job does and gets a pre-signed GET for any trusted object at its level, across tenants. The residual at A:42 says it can only "mint items". Each theft does trip an alert (more grants than Jobs, or a Job without a verdict). | Allow signer and verdict-endpoint ingress only from the level's rescan namespace and the recall worker. State the read residual honestly. Add this attack to `orchestrator_scope`. |
| Q25 | medium | P:61; migration M8 | Rollback locks the flags but does not cover reverting the image. In the 30-day rollback window, Git reverts ingestion or File Manager to a version without hold enforcement while holds exist. That version ignores `scan_hold` and serves held documents. "Admission off" (M8) does not stop reads. | Require the previous image to enforce `scan_hold` and the `recalled` markers. If it cannot, content reads stay denied for held documents. Add this to EG53 and the mixed-version rules. |
| Q26 | low | A:23 vs A:59 | "Permanent marker ... until every consumer has acknowledged" contradicts "kept permanently". | Delete the "until" clause. |
| Q27 | low | A:35 | The admission policy applies only to the orchestrator identity, so another identity allowed to create Jobs or pods in a rescan namespace skips it. The namespace holds no credential, so the gain is small. | Bind the C10 hardening policy to the namespace, as sandbox section 2 does. |
| Q28 | low | A:14 | A database definer function cannot write a journal object. As worded it also holds the level's counter row lock across an object-store write. | The function returns (epoch, n), the worker writes the journal record, then commits. |
| Q29 | low | A:57; P:32; A:115 | Ingestion's new quarantine-read credential, used for checksum verification, is in neither the asset list nor the Section 12 list. | Add it, one per level. |
| Q30 | low | A:23; build plan F8 | "Share links live no longer than the lag" conflicts with unit 57's share links with expiry. | Every share-link use re-checks the hold, and issued download URLs last no longer than the lag. Record this in A:113. |
| Q31 | low | A:17, A:40 | The clock-skew bound has no value. Keeping Secret bodies out of the audit log is stated as a fact, not listed as a build item. | Give the skew bound a value. List the audit-policy setting as a build item. |
| Q32 | info | A:8 | F-68 to F-71 and C20 are outside the v0.15 reservation (section 11). They collide with nothing today. | Add them to the v0.15 reservation note. |

## Attacks that found nothing

A compromised rescan Job reaching a pool credential, a verdict for another item, another level or a list operation (it holds none). Token replay (atomic compare-and-set, one attempt per grant). Token or URL leaking through Temporal, database rows or the Job spec. The admission policy bypassed through the service account, `envFrom`, a projected volume or the image (all blocked). A replayed old beacon or a dead writer (both age out after 90 seconds). A forged beacon (needs the signing key). Consumers reading another level's beacon or the journal. An automatic recall (impossible without `recall_pending`). A forged recall record from the recall worker (it lacks the key, and the definer function checks the verified checksum). A user restoring a recalled document (hard delete). A bad signature costing a document (it costs read access only). Policy outcomes now have an exit. A batch release sweeping in other detections (refused). Promotion of a held document (refused). A recall racing a level move (excluded). Phantom sequence gaps (filled). Starving a level of rescan (rotation reaches every level within four turns). Section 12 view: no authorization is needed now. Unit 57 preconditions cover hold checking, snapshot, tombstone, marker, URL lifetime and the hard delete.

## Not checked

No code exists. No Kubernetes checks: the job controller's identity versus the admission policy binding, and how preemption shows in pod status, come from the reviewer's knowledge. MinIO versioning and object-lock support remains `UNCONFIRMED` (owner Platform; expiry before D101).

## Reviewer's next step

Under Section 2A.6 the open material findings go to the owner: one more revision with a reason typed by the owner, or acceptance with a ledger row.
