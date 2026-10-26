# Plan review, Reviewer, pass 7 (owner-allowed): AUTH-D98 revision 7 (PR 757)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the security records |
| Pass | 7, on the owner's typed reason (PR 757 comment, 2026-10-26 06:28 UTC) |
| Head reviewed | `2bec4b3fbbc34062c578a105039edf86722bf83c` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **CHANGE_REQUEST, narrowly**: PR37 to PR39 fixed; one medium finding, about disclosure only |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## Earlier findings

PR37, PR38 and PR39 fixed. PR40 (length, low) still open: about 2,040 words plus a 450-word annex.

## New findings

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PR41 | medium (security, so at least medium; disclosure only) | C1; OD-7 | "Target must already hold `tenant-admin`" does not stop a superadmin, who can give a controlled user `tenant-admin` and then `internal`; Internal is tenant-wide (decision 8), so that operator account reads every Internal document in the tenant without break-glass. OD-7 does not disclose this path. | Say it in OD-7; optionally refuse the platform set when the target's `tenant-admin` was granted by the same superadmin, with a test. |
| PR42 | low | C6 | The reserved-name block is re-checked only at startup, so a renamed tenant stays blocked until a restart. | Re-check on rename or periodically. |
| PR43 | low | Authorization 1 | The 60-second skew requirement sits in an authorization bullet, which does not bind IS-1. | Record it in the IS-1 entry conditions or D16 text, or as a pending ledger file, and point to it. |
| PR44 | low | Recovery test; OD-6 | The exchange-off flag is a human runbook step; a restore that skips it reopens exchange at once. | Say in OD-6 that protection depends on following the runbook until AUTH-D98-B. |

## Attacks that found nothing

No path reaches `confidential` or above; fail-closed reserved-name check; runbook ordering; OD-7's synthetic-content statement matches IS-1; 240 s plus 60 s skew; rollback, tier, owning layer and mapping unchanged; no scope creep.

## Not checked

The security records; the handler that lets a superadmin assign `tenant-admin` (PR41 assumes it).
