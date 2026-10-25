# Security review, confirm pass on revision 5: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide Sections 2A.2, 2A.5 and 2A.6), the same subagent as the earlier passes, resumed; the harness has not shown it an agent id |
| Model | `claude-opus-5-5` (named in an earlier API error for this agent; the transcript was not otherwise inspected) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex `plan-v0.15-gap-closure-annex.md` |
| Head reviewed | `c296119d13b18f8d6f361b25546de46b181f43c8` (PR 752), confirmed by the reviewer with `git rev-parse HEAD`; one commit on top of `13aff36f`; it read the full plan and annex |
| Date | 2026-10-25 |
| Pass | The extra pass the owner allowed under Section 2A.5 for revision 5 (OD-7; reason quoted in the pull request) |
| Verdict | **FAIL**, on one medium finding (S39) whose fix is one phrase. Nothing else is material. |
| Independence | Did not read the other reviewer's output. |

Line numbers are in the annex unless another file is named.

## Does removing GC-01 weaken what remains? No.

Checked against revision 4: the allowlist (L17-20) is unchanged and "journal unreadable" now fails closed for entries (L20), the right closure once holds left this plan. The false-positive release (L16) keeps current verdict, every detection cited, heuristics refused, and cites the existing quarantine rescan (D39). Unchanged: the verdict order and zero-rules rule (L26), the YARA supply chain (L28), event fields and the daily usage event (L50-51), per-level hook staging and authorization (L55), EG77 for review age (L43). The journal stands alone (L11). RA-1 is stated honestly (plan L31), with OD-6 and a ledger row (L71). Reserved IDs (L80) do not collide with the IDs this plan uses (D107-D114, EG74-EG78, invariant 22, C17, C18, G9, A10, F-63 to F-65); D106, EG73, EG79 and invariant 21 stay as holes until the retro-rescan plan lands, acceptable under append-only numbering.

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| S39 | medium | Annex L16; plan L68 | OD-4a allows a release by "a human who is not the uploader and not an agent". It names no role, while architecture L96-98 says "an approver". Two ordinary accounts in one tenant: A uploads a sample that matches a named signature; B, an ordinary member, files the false-positive release citing every detection. As written the file reaches trusted storage under the new invariant 4 exception. The same applies to a tenant admin. EG74 does not test either case. | Require a named release role, such as `scan-exception-approver` or a named disposition-approver role, issued by the Auth Service and never to an agent. Keep the level clearance rule from Confidential up. Add "ordinary tenant user" and "tenant admin without the role" cases to EG74. |
| S37 | low | Annex L11 | The plan does not say whether a revocation goes to the journal before or after the database commit. The revocation commits, the process crashes before the journal write, and a later restore rebuilds the entry as active. It is suspended, but its creator may re-confirm it without knowing it was revoked. | Write revocations to the journal before the commit; a phantom revocation fails safe. Or have the reconciler backfill missing revocations from the database. |
| S38 | info | Plan L31 | RA-1 ends "when that plan reaches Verified", an event, not a date. If the retro-rescan plan is never built, the risk never expires. | Add a dated or phase expiry to the OD-6 row, for example before any real-tenant admission (IS-8). |

## Attacks tried that found nothing

Allowlist abuse by an agent, the uploader, a tenant admin or another tenant; heuristic classes; expired or revoked entries; revival through a restore; an unreadable journal. False-positive release citing one detection of several, or an old verdict. A clean verdict without a full scan (engine error or outage, zero rules, an unmapped heuristic, an encrypted or oversize file). YARA: tampered rules, compiled rules or modules; a second engine with egress. Event leaks (owner, actor or filename in status events; a tenant label on metrics; the usage floor oracle is accepted under OD-5). Hooks: forged, duplicated or lost calls; label taken from metadata; another tenant's session URL; a shared staging area. The 90-day appeal cap as a storage lever adds nothing material beyond normal quarantine retention. No dangling references to removed GC-01 IDs.

## Not checked

No code exists, so every attack is on paper. PR 753 (the retro-rescan plan) was not reviewed and the reviewer did not confirm it uses the reserved IDs. MinIO object-lock support and how tusd authorizes HEAD and PATCH remain `UNCONFIRMED`, each with an owner and an expiry.

## Reviewer's next step

Last pass. The owner either accepts S39 with a ledger row or has the author add the phrase.
