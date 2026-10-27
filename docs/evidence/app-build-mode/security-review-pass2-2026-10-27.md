# PR 766 Security Review, pass 2 (final full-context)

- Role: Security Reviewer (fresh agent session, not a fork)
- Tier: A
- Head commit: 48dfa7e782924ed994d11f9e7e6b7d80df139d36
- Date: 2026-10-27
- Verdict: CHANGES REQUIRED (material: S2-1 to S2-8)

Pass 1 status: S1, S3, S11, S12 closed; S2, S4, S5, S6, S7, S8, S9, S10 partly closed.

| ID | Severity | Summary |
|---|---|---|
| S2-1 | medium | 2B.2 misses MFA, rate limit and lockout, client-IP trust, CORS, CSRF, cookies, redirect allowlists, audit removal, quotas, tenant data in logs, SSRF, fail-open defaults. |
| S2-2 | medium | Operator-run Go tools (`cmd/hashpw`, `cmd/generate-users`) are in the lane. |
| S2-3 | medium | Dependency rule too narrow: any module in auth-service runs with its keys; go.mod replace/toolchain; apps/site npm runs in the governance CI job. |
| S2-4 | medium | A confirm does not bound the fix commit; the gate approver sees protected tests only in a confirm. |
| S2-5 | medium | One GitHub account for owner and agents: verdicts, owner merges and session counts cannot be verified; builder writes briefs. |
| S2-6 | medium | The deploy PR has no scope limit and no fixed base for the combined diff; agent merge contradicts 2A.8. |
| S2-7 | medium | Destructive migrations are in the lane; the deploy authorization names only a digest. |
| S2-8 | medium | O141 conditions cannot be recorded; the builder relays the protected assertions. |
| S2-9 | medium (not material) | O142 rests on Section 8 for the authorization change; say it is the AGENTS.md amendment. |
| S2-10 | low | Go test helpers and fixtures used by protected tests are unprotected. |
| S2-11 | low | AGENTS.md App lane wording on reads during authoring. |
| S2-12 | low | The path limit is checked by hand; add CI or record a residual. |
| S2-13 | info | "Schema" in 2B.2 is ambiguous. |
