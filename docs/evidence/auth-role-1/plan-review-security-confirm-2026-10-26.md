# AUTH-ROLE-1 plan review: Security Reviewer, confirm pass

- **PR:** 763, head `6d97f0ffa63ff9efd27c667ca754703f49ef6dd2` (revision 2)
- **Role:** Security Reviewer, the same session as pass 1 (2A.2 confirm)
- **Date:** 2026-10-26
- **Verdict:** APPROVE WITH FIXES. AR-Q1 to AR-Q9 closed (AR-Q3 partly); one new medium finding, AR-Q10.

## Pass-1 findings

| ID | Status |
| --- | --- |
| AR-Q1 | Closed: the one-statement ordered lock and upsert has no cycle with `SetForTarget`; the retry applies nothing twice and fits the 10 s router timeout. Wording: the live transition path is `TransitionAtomic`, so the retry must wrap it with its advisory lock and re-run `decide`. |
| AR-Q2 | Closed |
| AR-Q3 | Partly closed (AR-Q10) |
| AR-Q4, AR-Q5, AR-Q7, AR-Q9 | Closed |
| AR-Q6 | Closed; note: refusing Cf also refuses ZWNJ and ZWJ (U+200C, U+200D), used by Persian and Indic names (a product choice) |
| AR-Q8 | Closed; Unicode lookalikes reach `roles` and the principal endpoint unfiltered, granting nothing in the Auth Service; outside consumers stay ASSUMED |

## New findings

| ID | Severity | Finding | Fix asked |
| --- | --- | --- | --- |
| AR-Q10 | Medium | A permission `action` holding a comma (`y,admin:*`) passes the `resource_type` rule, and ForwardAuth joins `X-Roles` with commas, so a backend that splits sees `admin:*`. `service`/`documents` and `processing-authorization`/`halt` also reproduce issued scopes in `X-Roles`. | Limit `resource_type` and `action` to `[a-z0-9._-]` on both create paths; apply the platform-scope-name predicate to `resource_type`; tests and S1. |
| AR-Q11 | Low | No single normalization function: R2 uses NFKC and case folding, the predicate says "normalized", `IsReservedRoleName` uses `TrimSpace` and `ToLower`, so a legacy fullwidth `ａdmin` could pass the issuance skip. | One function for all four uses (`golang.org/x/text` becomes direct); derive the platform-scope-name list from the issued-scope constants. |
| AR-Q12 | Info | Cross-tenant assignment refusal breaks no flow found; existing cross-tenant assignments are harmless after R1 (S1 could count them). Fix the run count of the deadlock test so AR-G3 is not flaky. | - |
