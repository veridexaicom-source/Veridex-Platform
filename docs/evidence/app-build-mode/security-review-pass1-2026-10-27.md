# PR 766 Security Review, pass 1

- Role: Security Reviewer (fresh agent session, not a fork; not the builder or the Reviewer)
- Tier: A
- Head commit: 44b50a7f77ee1ab7ab9090edfe80af37a1c5647d
- Base: 677c6828692e7fa7b74584708b18b67cacb1a137
- Date: 2026-10-27
- Verdict: CHANGES REQUIRED

## Verified as sound

- The GUIDE_SHA256 pin matches the guide at head.
- A merge does not deploy: the publish jobs push only `sha-<commit>` tags on main; there is no `:latest` and no image updater; images under `kubernetes/` are pinned by digest; migrations run in an init container on a digest change; no Argo CD source points at `apps/`, `services/` or `schemas/`.
- PR CI has `contents: read` and no secrets on these paths.
- A new table without forced RLS fails `rls_lint_integration_test.go`.

## Findings

| ID | Severity | Summary |
|---|---|---|
| S1 | medium | "Not covered" names only loosening of existing controls; additive weakening (rls-exempt marker, new permissive policy, GRANT, role, schema, view, unauthenticated route, token or hashing parameters) stays Tier B. |
| S2 | medium | Covered paths hold security controls: `schemas/inventory.schema.json` (governance validator input), NATS user permission declarations, `services/*/scripts/seed-admin.sh` (run by the owner with credentials), Dockerfiles, `schemas/ingestion/auth-claims/`. |
| S3 | medium | Unclear whether the independent security pass (Agent Roles, Section 14, standard Section 7) is replaced or kept. |
| S4 | medium | Row O142 conflicts with standard Section 10 (path-based Tier A) and Section 8 (exceptions may not bypass authorization; must name gates and a closure event). |
| S5 | medium | Deploy tier undefined; several Tier B PRs can ship in one digest bump with no review of the combined diff. |
| S6 | medium | Builder controls the reviewer session and brief; reviewer shopping is not prevented; no recorded verdict is required before merge. |
| S7 | medium | The path limit is not machine-checked; a mislabeled PR could include a digest bump that auto-sync deploys. |
| S8 | medium | An owner acceptance in a pending file is not binding when an agent merges. |
| S9 | medium (non-blocking) | No rule for new or upgraded dependencies. |
| S10 | low | `tests/conftest.py`, pytest config or shared fixtures could affect governance tests. |
| S11 | low | The auth-service image is public; a merge publishes it irreversibly. |
| S12 | info | Verified without checkpoint 2 review; the live request in the deploy note may need a Section 12 authorization. |

## Attacks tried

New table without RLS: blocked by CI. Rls-exempt table, permissive policy, GRANT, role or schema: not blocked (S1). SECURITY DEFINER: blocked by the list. Removing the audience check: blocked. TTL, skew, bcrypt cost, unauthenticated route, `==` compare, token logging: not blocked (S1). Dockerfile or script change: token not exposed, but the operator script is not blocked (S2). Loosening a schema: not blocked (S2). `:latest`, image updater, migration on merge: blocked. Mislabeled PR with a digest: not blocked (S7). Reviewer shopping: not blocked (S6). Split change: not blocked at deploy (S5). Dependencies: not covered (S9). Merge on a pending acceptance: not blocked (S8). Ambiguous security pass: not blocked (S3).
