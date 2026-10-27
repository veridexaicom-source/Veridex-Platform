# PR 768 review pass 3 (2026-10-27)

Head commit: ab31d8d32c575f4047f9d12e7b2cb158d3391ac5. Tier A. Both roles in fresh agent sessions, not forks; each verdict quotes its brief. The Reviewer confirmed R3-1 and R3-2 against a throwaway local PostgreSQL container.

## Reviewer: CHANGES REQUIRED (material: R3-1, R3-2)

| ID | Severity | Summary | Status in revision 4 |
|---|---|---|---|
| R3-1 | medium | The `(?!\s*=)` exemption let `SET role = x` (and `LOCAL`, `SESSION`, `ALTER DATABASE ... SET role =`, function `SET role =`) pass; `SET session_authorization = x` and `set_config('session_authorization', ...)` were missed. | Fixed: exemption removed; `session_authorization` and both `set_config` names caught |
| R3-2 | medium | Dollar-quote tags and identifiers were ASCII only; `$é$` or `€$$` hid a real `GRANT`. | Fixed: non-ASCII and `$` count as identifier characters, as in PostgreSQL's scan.l |
| R3-3 | low | Rewriting an existing statement in place kept the count. | Fixed: statements are compared word for word, and an existing migration may not change at all |
| R3-4 | info | Grouped `import ( "C" )` passed. | Fixed |

## Security Reviewer: CHANGES REQUIRED (material: S3-1 to S3-4)

| ID | Severity | Summary | Status in revision 4 |
|---|---|---|---|
| S3-1 | medium | A lone CR ends a `--` comment in PostgreSQL but not in the lexer. | Fixed |
| S3-2 | medium | Same as R3-2. | Fixed |
| S3-3 | medium | Count comparison let a statement be rewritten or swapped (regression from revision 2). | Fixed as R3-3 |
| S3-4 | medium | Same as R3-1 (regression from revision 2). | Fixed |
| S3-5 | low | `standard_conforming_strings` off in an earlier file changes string parsing. | Fixed: `standard_conforming_strings` and `backslash_quote` are tokens |
| S3-6 | low | `import\t"C"` and grouped cgo imports passed. | Fixed |
| S3-7 | info | Removing RLS lines, deleting a migration, `CREATE SCHEMA ... AUTHORIZATION`. | Fixed for existing migrations (no change allowed) and `AUTHORIZATION`; removing RLS lines from another SQL file stays a review duty |
| S3-8 | info | Guide and code disagreed on `SET role`. | Fixed |

Against the 86 existing migrations read as new files, the 13 that match are unchanged: real grant, role, `SECURITY DEFINER` or RLS changes, except 027 (the word "revoke" inside a `COMMENT ON` text).
