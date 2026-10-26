# Plan review, Security Reviewer, pass 5 (owner-allowed): AUTH-D98 revision 5, narrowed (PR 757)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the Reviewer's records |
| Pass | 5, on the owner's typed decision and reason (PR 757 comment, 2026-10-26 06:13 UTC, option A2) |
| Head reviewed | `347ecf93a7af6e8e9876b1f3e5e426934b450842` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **FAIL, narrowly**: the narrowing works and nothing still needed was moved out; four medium findings, all wording and test fixes, none high |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## Finding check

Kept findings PS2, PS5, PS6, PS8, PS9, PS10 and PS19 are resolved. Each moved finding belongs to a removed or refused part: exchange refuses every `actor_token`, so PS1 and PS13 cannot arise, and no approver role exists, so PS3, PS12, PS20, PS21, PS22 and PS25 have no target. One gap: PS3's question of who sets tenant admins' clearance still applies (PS29).

## New findings

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PS27 | medium | C4, C5, OD-3 | Worst-case lag is 300 s plus verifier clock skew (this repo's own verifier allows 30 s, `workloadidentity/verifier.go`), over the 5-minute lag; D98's "applied on the next read, nothing waits for token expiry" is not met and not recorded. | Cap at `300 - skew` (for example 240 s) or require zero skew; record in OD-3 that "applied on next read" is not met until AUTH-D98-B. |
| PS28 | medium | C6 | Reserving names on Create and Update does nothing for existing rows; a tenant-owned row already named `department-admin`, `classification-approver` or `superadmin` keeps working, and the system-tenant-by-ID rule was dropped; whether such rows exist live is `UNKNOWN`. | Restore the system-tenant-by-ID rule; a migration that fails closed or reports a count of reserved-name tenant roles; filter at issuance too; test `preexisting_reserved_row_not_issued`. |
| PS29 | medium | C1; annex section 1 | Which granter limit applies is unclear; nobody is named to set tenant admins' clearance (today any superadmin, unlimited); the `department-admin` grant path is not gated. | The granter's limit is their own `max_assignable_level`; name the platform path for tenant admins' clearance with a limit, audit and test; gate the `department-admin` grant. |
| PS30 | medium | Recovery test; OD-6 | The audit log (`audit_intake`, `audit_logs`, migration 037) is in `auth` and lost by the restore; a copy outside is `UNKNOWN`; "bounded by the backup schedule" leans on an unproven RPO. | Name a re-check source outside `auth` and verify it, or say none exists; state the bound as the actual backup and WAL interval, unmeasured; test the re-check source. |

## Attacks that found nothing

Service, ingestion or impersonation subject tokens; re-exchange; cross-tenant values; cutoffs not loaded; any `actor_token`; `actor_type` spoofing; group escalation; rename to `superadmin` (now reserved); every lowering path raises the epoch; logout handled by the 041 cutoffs.

## Not checked

Live reserved-name role rows (a tenant-data read); an audit copy outside `auth`; SCIM code; ingestion's clock skew.
