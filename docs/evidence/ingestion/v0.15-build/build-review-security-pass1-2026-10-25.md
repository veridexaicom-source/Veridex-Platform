# Security review, first full-context pass: PR 754 (v0.15 build step)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.5), a fresh subagent session separate from the builder and the Reviewer |
| Pass | First full-context |
| Head reviewed | `c319151e4c46326e61fdc599c25c0e8c4bc7975e` (confirmed by the reviewer) |
| Tier | A (verdict path, release path, trusted-storage gate) |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-25 |
| Verdict | **FAIL**: 6 medium findings, each fixable in text; nothing is built |

Recorded by the builder from the reviewer's report. The wording is condensed; IDs, severities, locations and scenarios are unchanged.

Rows O134 and O135: the reviewer found the closure conditions met as written, but BS1 leaves a hole that S39 was meant to close.

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| BS1 | medium | access model (scan exceptions); plan Section 11; access-model decision 13 | The annex and the plan say tenant admins cannot read or create entries; the access model says "tenant admins without the role", so an admin may hold it, and no text says who grants the role. Decision 13 lets tenant admins set clearance. A tenant admin grants themself the role and clearance and releases the tenant's own flagged sample. EG74 has no self-grant or delegated-token case. | Name the grantor (platform owner only); never grant the role to a tenant admin; restore the absolute wording; add EG74 cases for self-grant and an agent on a delegated token. |
| BS2 | medium | architecture (false-positive release); plan invariant 4; EG74 | The OD-4b path is not tied to the release rules: no requirement that entries cover every detection of a current verdict at or above the floor, and no uploader check at the time of use. A document with two detections, one allowlisted, could be released; an approver who creates an entry and later uploads that hash releases their own upload. | State the OD-4b rule in full and add four EG74 cases (no clearance, above Internal, partial coverage, creator later uploads). |
| BS3 | medium | failure matrix F-68 (builder deviation 4) | "Takes effect only after the journal write" fails open for revokes: with the journal down, a poisoned entry cannot be revoked. | Revoke suspends the entry in the database at once; acknowledge after the journal write; add a "journal down during revoke" EG74 case. Also settles S37. |
| BS4 | medium | plan D107 dependencies (builder deviation 3) | Without D52, D107 no longer states hash-chained custody, the alert or the journal; EG74 tests neither, so IS-3 can close with unchained allowlist records. | Depend on D105 (IS-3, hash-chained audit); write custody, alert and journal into D107; add a tamper case to EG74. |
| BS5 | medium | sandbox section 4b; plan invariant 4 | Release cites "every detection", but ClamAV reports all matches only with AllMatchScan on, and heuristic alerts may be deferred behind a signature match (`DOCUMENTED`, ClamAV configuration documentation; not tested). A file with a known false-positive signature and an encrypted payload reports only the signature and is released. Also, a YARA container in the scanner pod shares the pod network, so "reaches no network" cannot hold. | Pin AllMatchScan and heuristic precedence in D111; refuse release unless the verdict was made in all-match mode; restate the YARA network claim as "no egress beyond the pod's list" and add EG72 cases, or use its own pod. |
| BS6 | medium | plan EG76 and D112; threat A10 | (a) Usage totals include Restricted uploads, so "a day with one Restricted upload equals a day with none" cannot pass; the usage event has no level, yet EG76 says partitioned by level. (b) D112 and A10 shrink the annex rule (own instance, staging prefix, credential and key; no shared staging bucket), and no gate carries the cross-tenant session-URL or per-level staging cases. | (a) Say whether Confidential and above count in usage and align EG76 with row O136. (b) Restore the annex wording; add both cases to a protected gate. |
| BS7 | low | plan invariant 18; annex section 6 | The status event carries tenant, state and flag names, beyond invariant 18's "at most" list; a flag name may reveal a legal hold. | List the status-event fields in invariant 18 and which flags may be published. |
| BS8 | low | plan invariant 22; sandbox 4b | With the YARA runner off its ruleset is "missing", which invariant 22 says is never clean, yet RA-1 implies clean verdicts while it is off. | Define "every engine" as the engines enabled in Git at verdict time and record the off state in the verdict. |
| BS9 | info | plan EG73; is-3 gates | The EG73 placeholder is safe, but IS-3 closure should say it excludes EG73. | State that IS-3 closure excludes EG73. |

## Attacks that found nothing

Agent holding the role; uploader self-release of an existing upload; release of `Heuristics.*`, Go rejections or unmapped names; an old verdict; restore revival of revoked entries; unreadable journal; forged journal records; zero rules or a bad digest; FOUND versus REJECTED order; second-engine cloud lookups; YARA off switch outside Git; appeal as an indefinite hold; tenant metric labels; protected list includes EG76; placeholders counted as passed; statuses back to `PROPOSED`.

## Not checked

ClamAV AllMatchScan and heuristic precedence behaviour (`DOCUMENTED` only); CI results; the owner approval comment text on PR 752; the IS-0 audit re-run (taken as reported); unchanged parts of the phase files; the Reviewer's output (not read, for independence).
