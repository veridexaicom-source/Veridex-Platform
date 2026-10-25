# Security review, final confirm pass: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide Sections 2A.2, 2A.5 and 2A.6), the same subagent as passes 1 and 2, resumed once after a usage-limit interruption; the harness has not shown it an agent id |
| Model | `claude-opus-5-5` (the API error text names this model; the transcript was not otherwise inspected) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex `plan-v0.15-gap-closure-annex.md` |
| Head reviewed | `06353304c77c983ca655e1bfbe6cd9ae6914f274` (PR 752), confirmed by the reviewer with `git rev-parse HEAD`; it read the plan, the annex and the diff against `ca2a17f7` |
| Date | 2026-10-25 |
| Pass | The extra pass the owner allowed under Section 2A.5 (reason quoted in the pull request) |
| Verdict | **FAIL**: every finding open from the last pass is fixed; the new paths have 4 new medium findings (S25, S26, S28, S29), 2 low, 1 info |
| Independence | Did not open either reviewer-confirm file. |

Line numbers are in the annex unless another file is named.

## Status of the open findings

| ID | Status | Evidence |
| --- | --- | --- |
| S7 | FIXED | Annex L18, L53, L79 |
| S9 | FIXED | Annex L84 (daily total, rounded, 5-document floor); OD-5 at plan L76; EG76 at annex L74 |
| S16 | FIXED | Annex L25; EG73 at L71 |
| S17 | FIXED | Annex L24 |
| S18 | FIXED | Annex L18, L53, L79 |
| S19 | FIXED | Annex L12, L64; EG73; EG77 |
| S20 | FIXED | Annex L88 |
| S21 | FIXED | Annex section 3 (recall, TX10, K14, K15, EG79) |
| S22 | FIXED | Annex L49 |
| S23 | FIXED | Annex L28 |
| S24 | FIXED | Annex L48 (OD-4a) |

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| S25 | medium | Annex L25 | The signer checks that "this work item is assigned to this pod", but the plan does not say who assigns items. Workers normally lease their own items (F-16). A zero-day in a Public or Internal scanner pod leases items one after another and asks for a grant for each, reading every trusted object of that level across all tenants: the blast radius S2 was meant to stop. The plan also does not say how the pod authenticates to the signer: scanner pods mount no service-account token and mTLS is undecided (S4). | The orchestrator assigns items, never the pod. At most one live grant per pod. Rate-limit grants per pod and alert on excess. Recycle the pod after each rescan. Name the pod's credential to the signer and record it as a Section 12 secret. |
| S26 | medium | Annex L12, L41; plan D50 (O40) | Under O40, poison events at consumers go to `DEADLETTER` while the consumer carries on. File Manager or search fails to process one `document.held.v1` or `document.recalled.v1`, so it is dead-lettered. The consumer's view still looks fresh on a heartbeat or newer events but lacks that hold or recall, and it serves the document or its extracted text indefinitely. Breaks invariant 21 and EG79's "0 served after recall". | Prove view freshness by a gap-free outbox sequence watermark per level; any dead-lettered hold or recall makes the view stale and the consumer fails closed. Keep the hold, or a permanent recalled marker, in the view until every consumer has acknowledged withdrawal. |
| S28 | medium | Annex L29 | A rescan runs only while the pool has no admission work waiting. One tenant streaming small files within its own limits (10 MiB/s, 4 concurrent uploads) keeps the level's admission queue permanently non-empty. Retro rescan for every tenant at that level never runs, and planted malware keeps being served past the 72-hour bound; the only response is a page. | Guarantee a minimum rescan share (for example 1 in N scans, or ageing) with fairness across tenants, instead of strict lowest priority. |
| S29 | medium | Annex L48, L22 | The OD-4a release cites "the detection name". The verdict holds ClamAV X (a false positive) and YARA Y (real), and a human releases the file citing only X. Separately, a false-positive release may cite a verdict at old versions (L22 "or by section 4") although newer signatures now find more. | A false-positive release must cite a verdict made at the current versions, must cite every detection in it, and is refused if any detection is a `Heuristics.*` name or a Go rejection. Add both cases to EG69 and EG74. |
| S27 | low | Annex L18 | "Write-only" does not stop an overwrite of the same key; in a versioned bucket the latest version wins. Writing a hold exit to the journal before its disposition commits could lift a hold after a restore. | Object lock or unique keys, and the reconciler reads every version. Write holds and revocations first; apply an exit on restore only when a matching committed disposition exists. |
| S30 | low | Annex L53, L79 | After a restore every verdict "predates the restore point", so as written all reads are denied. That fails closed but is probably not the intent. | Say "predates the signature version current at restore". |
| S31 | info | Annex L84 | A day with a fifth upload publishes and a day with four folds, so the count still hints at a hidden upload. Covered by OD-5. | Mention it in the OD-5 row. |

## Attacks tried that found nothing

Grant theft from Temporal, a database row, a log or another level's work table (excluded by L25 and EG73). A signer reading another level or listing objects (excluded by L24). A NATS outage delaying a hold (bounded at 5 minutes, then fail closed). Kill points during recall, K14 and K15 (the quarantine copy is verified before the trusted copy is deleted). Clearing a hold through a flag, a rollback, a restore or an agent (blocked). A storm hiding real hits (every hit is held). Reviving an allowlist entry or a revocation through a restore (rebuilt from the journal, then suspended). A shared hook staging area (removed). An unmapped heuristic name ending clean (maps to `REJECTED` with an alert). The poison-file rule as a lever against another tenant's documents (no path found). A tenant admin, an agent or the uploader creating an allowlist entry (excluded).

## Not checked

No code exists, so every attack is on paper. How tusd authorizes HEAD and PATCH stays `UNCONFIRMED` (owner: Client Sync; expiry: before D55); it is rated medium, so it does not block. MinIO object-lock support on our deployment was not checked.

## Reviewer's next step

Under Section 2A.6 the builder stops and the owner either accepts each finding with a ledger row or asks for the fixes.
