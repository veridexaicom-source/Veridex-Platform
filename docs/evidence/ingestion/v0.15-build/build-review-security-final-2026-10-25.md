# Security review, final full-context pass: PR 754 (v0.15 build step)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.5), a fresh subagent session: no earlier pass, authored none of the change, did not read the Reviewer's files |
| Pass | Final full-context |
| Head reviewed | `16f351592385c165308b6c7688c46ee3f4d7e15c` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-25 |
| Verdict | **FAIL**: BS1 to BS6, BS8 and BS9 resolved, BS7 mostly resolved; two new medium findings (BS10, BS11) |

Recorded by the builder from the reviewer's report; wording condensed, IDs, statuses and severities unchanged.

## Finding history

| ID | Status at this head |
| --- | --- |
| BS1 | Resolved; re-attacks (admin self-grant, admin-to-admin grant, admin raising a holder's clearance) blocked because an admin can never hold the role |
| BS2 | Resolved; partial coverage, creator-later-uploads and above-Internal re-attacks refused |
| BS3, BS4, BS6, BS8, BS9 | Resolved |
| BS5 | Resolved in the sandbox design, D111, EG69 and EG72; the plan's Section 11 still says the runner "has no network" (BS13) |
| BS7 | Partly resolved (low): invariant 18 names the extra fields, but which overlay flags may be published is not limited |

## New findings

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| BS10 | medium | access model ("the uploader is the authenticated identity") with the scan-exception rules, invariant 4, D107, EG74 | Self-release through an agent: holder H has an agent upload file X on a delegated token; the recorded uploader is the agent, so "not the uploader" passes and H releases X, or creates an entry for X's hash that then serves as the disposition. | Define the uploader for these checks as every principal in the delegation chain; add an EG74 case. |
| BS11 | medium | plan Section 11 and RA-1; sandbox 4b; D108, D111 | The YARA off switch, the rules and the D111 settings are "Git-only", but nothing says who may merge them; under the agent-merge rule an agent could merge a change that turns YARA off or disables all-match scanning, and files only YARA would catch come out clean and, under RA-1, are never rescanned. | Make these changes owner-merge only, or require an owner ledger row for turning off or weakening an engine, checked in CI. |
| BS12 | low | invariant 4; EG74 | The OD-4b clause in invariant 4 omits the ruleset floor and the creator check; EG74 has no below-floor case. | Add both; add the case. |
| BS13 | low | plan Section 11 versus sandbox 4b | "No network" versus "shares the pod network": a wording conflict with no failure path. | Reword the plan. |
| BS14 | info | invariant 18 versus annex section 6 | "And nothing more" leaves out envelope fields the annex allows. | Allow the D49 envelope fields. |

Rows O134 and O135: closure conditions met; both take effect only when the owner approves the amended records.

## Attacks that found nothing

Heuristic overridden by FOUND; release of heuristics, Go rejections or unmapped names; zero rules or bad digest; YARA off outside Git; non-all-match verdict release; old verdict; single-holder release at Executive Only (matches the annex); holder without clearance; restore revival and unreadable journal; cross-tenant or cross-level entries; usage "one Restricted upload" test; EG67 and EG76 protected; cross-tenant session URLs, forged or lost hooks, shared staging; protected list; statuses `PROPOSED`.

## Not checked

ClamAV AllMatchScan and HeuristicScanPrecedence behaviour (`DOCUMENTED`); CI results; Argo CD auto-sync for scanner manifests; how the Auth Service records a delegated token's subject and actor (`UNKNOWN`); the IS-0 audit re-run (taken as reported); the Reviewer's records.
