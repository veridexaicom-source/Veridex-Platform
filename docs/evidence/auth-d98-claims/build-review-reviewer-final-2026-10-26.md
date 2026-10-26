# AUTH-D98 build review: Reviewer, final pass

- **PR:** 758, head `2eedd003da75356d22ae357120ab39a18f42c224`
- **Role:** Reviewer, final full-context pass, in a fresh session independent of the builder and the earlier reviewers (lean guide 2A.5)
- **Date:** 2026-10-26
- **Verdict:** APPROVE WITH FIXES. The build matches plan revision 8, C1 to C7, and every blocking first-pass finding is closed or honestly recorded.

## First-pass findings

| ID | Status |
| --- | --- |
| R1 | Closed in code; the plain-user-then-promote remainder is open and recorded for the planner or owner. Only `AdminGuard` assigns roles. |
| R2 | Closed as a record: builder commits touch no gate test; the three implementer transcripts show only `claude-opus-5-5`. Independence is the owner's call. |
| R3 | Open and recorded: a deploy precondition, not enforced in code. The counter-before-audit claim is accurate. |
| R4, S5 | Open and recorded; the owner decides. The IS-1 entry conditions require `aud` and `jti`. |
| R5 | Closed by `TestAuthD98_ADG1_ReservedNameBlockReached`. |
| R6, S2 | Closed; lookalike names open and recorded. |
| R7, R8 | Closed. |
| R9 | Open and recorded (low). |
| R10 | Accepted. |
| S1 | Closed for tokens; partly open (F1). |
| S3, S4, S6 | Closed. |
| S7, S8 | Recorded. |

## New findings

- **F1 (low to medium, conditional):** `internal/handler/internal_service.go:195-200` (`GetUserPrincipal`) returns every role name unfiltered, and hitl-service's break-glass revalidation trusts those names. A tenant role renamed to `superadmin` or `tenant-admin` before this PR, if one exists, would still be reported as that role. Fix: apply `store.IssuableInToken` there, with a gate case, or record it open next to S1. Related, info only: `GetUserIDsByRoleName` matches by name but only picks notification recipients in the same tenant.
- **F2 (info):** the R2 provenance paragraph says "Neither" about three subagents; it should say "None".

## Checks that found nothing

- `IssuableInToken` drops no legitimate role: the seeded `superadmin`, `tenant-admin` and `department-admin` rows are system-tenant `is_system` rows, and non-reserved names pass unchanged.
- The tenant-admin target refusal blocks no path the plan allows; the audience check is an exact trimmed match; `search_path` on the CHECK and trigger functions only stops inlining.
- The new gate cases in `087458ef` each name their mutation and carry a positive control, so none passes vacuously.
- `go build`, `go vet` (both tag sets) and the unit tests pass; integration suites not rerun (no Docker).
