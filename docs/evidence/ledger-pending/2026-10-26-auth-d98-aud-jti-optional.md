# AUTH-D98 claims schema: aud and jti optional

Status: PENDING. A proposal; it binds only when the owner merges the batch pull request that appends it.
Date: 2026-10-26
Conflict: Plan AUTH-D98 revision 8 (docs/evidence/auth-d98-claims/plan.md, approved in pull request 757, rows O138 and O139) requires aud and jti in the ingestion D98 claims (C7). The build (pull request 758) leaves them optional in schemas/ingestion/auth-claims/v1/claims.schema.json, because the v1 compatibility guard forbids adding a required field. Build review findings R4 and S5.
Decision: The owner accepts aud and jti as optional in D98 claims schema v1, on one condition: ingestion's token verifier (IS-1, D16) checks the signature, requires aud to be ingestion and requires a non-empty jti, as docs/evidence/ingestion/phase-is-1/entry-conditions.md states. The Auth Service exchange always sets both, and gate AD-G2 asserts it. Scope: D98 claims schema v1 only; a v2 schema may make them required. Rollback: a later row that requires them, through a v2 schema.
Source: https://github.com/veridexaicom-source/veridex-platform/pull/758
