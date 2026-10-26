# Security review, third full-context pass (last): PR 754 (v0.15 build step)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.5), a fresh subagent session: no earlier pass, authored none of the change, did not read the Reviewer's files |
| Pass | Third full-context pass, the last this role may take without the owner's typed reason |
| Head reviewed | `622aaf1355ca505a0c751315826353f18273dc83` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-25 |
| Verdict | **FAIL**: BS1 to BS14 resolved (BS11 partly, gap carried as BS15); one new medium finding (BS15) |

Recorded by the builder from the reviewer's report; wording condensed, IDs, statuses and severities unchanged.

## Finding history

BS1 to BS10 and BS12 to BS14: resolved (the reviewer re-ran the BS10 attacks: holder as actor, a chain through two agents, an entry made through delegation; all fail against the fixed text). BS11: partly resolved; the owner-merge rule is real (lean guide 2A.8) but is a process rule only, and the CI backstop can be bypassed (BS15).

## New findings

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| BS15 | medium | D108, sandbox 4b, threat C18, EG75 | The owner-only merge depends on the merging agent calling the change Tier A; scanner settings are not on the `AGENTS.md` Section 14 list, and a path-based presumption can be argued down. The CI check (a) accepts "a ledger row names it", which an agent can add in the same pull request and merge under Agent Merges, and (b) ignores ruleset replacement and D111 loosening (for example `AllMatchScan` off). YARA-only detections then come out clean, RA-1 means they are never rescanned, and a non-all-match verdict lets an OD-4b entry release a file whose second detection was hidden. Whether branch protection can tell the owner from an agent: `ASSUMED` no (one GitHub account). | Cover all four kinds of change (off, removal, replacement or narrowing, any D111 value looser than a pinned baseline); accept only a row already on the base branch from a different pull request; put the scanner rules and settings paths on an owner-only merge list; or have the owner accept the gap with a row until D108 is built. |
| BS16 | low | D98, EG74 | The BS10 rule needs the upload record to keep the whole delegation chain; D98 does not say the claims contract carries the actor; EG74 lacks the holder-as-actor and two-agent cases. | Add "subject and actor chain, persisted with the upload" to D98 or D107; add both EG74 cases. |
| BS17 | info | access-model row 22 | Row 22 leaves out the floor and the delegation-chain uploader; a stated subset, not a contradiction. | Align when the row binds. |

Rows O134 and O135: closure conditions met in the text; both close only when the owner approves the amended records.

## Attacks that found nothing

Delegated entry creation; creator uploading through an agent; tenant admin raising a holder's clearance; entry as disposition at Confidential or above; partial coverage; below-floor verdict; heuristics and Go rejections; restore revival; unreadable journal; create or revoke with the journal down; actor in the status event; cross-tenant session URLs, shared staging, forged or lost hooks; protected list; no text weaker than the annex.

## Not checked

CI results; branch-protection settings and merge identity (`ASSUMED` single account); how the Auth Service records the actor (`UNKNOWN`); ClamAV AllMatchScan and heuristic precedence behaviour (`DOCUMENTED`); the IS-0 audit re-run (taken as reported); the Reviewer's records.
