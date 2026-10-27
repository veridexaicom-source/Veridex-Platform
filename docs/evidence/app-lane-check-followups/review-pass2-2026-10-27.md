# PR 768 review pass 2 (2026-10-27)

Head commit: 1c0b55fe62db00ab37ba545d81030ebb38715bb6. Tier A. Both roles in fresh agent sessions, not forks; each verdict quotes its brief.

## Reviewer: CHANGES REQUIRED (material: R2-1, R2-2)

| ID | Severity | Summary | Status in revision 3 |
|---|---|---|---|
| R2-1 | medium | Comment stripping ignored quotes: `'--'`, `'/*' ... '*/'` or `"--"` hid real SQL. Regression from revision 1. | Fixed: a PostgreSQL lexer keeps `'...'`, `E'...'`, `"..."` and `$tag$...$tag$` and fails on an unterminated quote or comment |
| R2-2 | medium | `.down.` anywhere in the name gave the down allowance; golang-migrate reads `104_x.down.up.sql` as up. | Fixed: golang-migrate's own name rule, inside a `migrations` folder only |
| R2-3 | low | `UPDATE ... SET role =` matched `SET ROLE`. | Fixed for `SET role =`; the guide says to quote a `role`, `user` or `group` column in `DROP` |
| R2-4 | low | `set_config('role', ...)`, `USING ((true))`, `USING (1=1)`, `TO PUBLIC` passed. | Fixed |
| R2-5 | info | Inline cgo not checked. | Fixed: `import "C"` added to the content tripwire |
| R2-6 | info | `.pgsql` and `.sql.tmpl` outside `migrations` not scanned; misleading message for quoted paths. | Fixed |
| R2-7 | info | Owner merges (O89, O121). | Noted |

## Security Reviewer: CHANGES REQUIRED (material: S2-1, S2-2)

| ID | Severity | Summary | Status in revision 3 |
|---|---|---|---|
| S2-1 | medium | Same as R2-1, plus dollar quotes. | Fixed |
| S2-2 | medium | Same as R2-2. | Fixed |
| S2-3 | low | Only added lines were read, so an unchanged line could close an added comment. | Fixed: each changed SQL file is read whole at HEAD and at the base, and fails when a token's count rises |
| S2-4 | low | A real down migration can drop policies or turn RLS off on any table. | Open, documented in 2B.1 as a review duty |
| S2-5 | info | Word-match limits (`AS PERMISSIVE` policies, `CREATE VIEW`, dynamic `EXECUTE`, SQL in Go). | Open by design: the check is a tripwire, review is the control |
| S2-6 | info | Binary heuristic (same as S1-4). | Documented |

Against the 86 existing migrations, read whole, the 13 that match are real grant, role, `SECURITY DEFINER` or RLS changes, except 027 (the word "revoke" inside a `COMMENT ON` text).
