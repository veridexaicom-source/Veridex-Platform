# PR 768 review pass 1 (2026-10-27)

Head commit: 8ef9b342490a00a4714baa940447d9d60b7821d7. Tier A. Both roles in fresh agent sessions, not forks; each verdict quotes its brief.

## Reviewer: CHANGES REQUIRED (material: R1-1, R1-2)

| ID | Severity | Summary | Status |
|---|---|---|---|
| R1-1 | medium | The SQL check missed equivalent forms (`CREATE`/`ALTER USER ... SUPERUSER`, `SET LOCAL ROLE`, `SET SESSION AUTHORIZATION`, `REASSIGN OWNED`, `ALTER`/`DROP POLICY`) and migration files without a `.sql` extension, which golang-migrate loads. | Fixed in revision 2 |
| R1-2 | medium | Ordinary migrations failed on English words in SQL comments (027, 030, 041, 043). | Fixed: comments are removed before matching; words inside string literals still count and the guide says to reword them |
| R1-3 | low | Tokens split over lines or by a comment passed. | Fixed: added lines of a file are joined and comments removed |
| R1-4 | low | 2B.7 names CI steps with `if:` conditions; a skipped step leaves the job green. | Fixed: the merging session quotes the step's own conclusion |
| R1-5 | info | Binary detection is git's NUL heuristic plus the file name. | Documented in 2B.1 |

## Security Reviewer: APPROVE WITH NON-MATERIAL FINDINGS

| ID | Severity | Summary | Status |
|---|---|---|---|
| S1-1 | low | A `.sql` path with a space ends its `+++` header with a TAB, so the SQL check skipped it. | Fixed, with a test |
| S1-2 | low | Same SQL forms as R1-1, plus split tokens and `.pgsql`. | Fixed with R1-1 and R1-3 |
| S1-3 | low | `.hxx`, `.for`, `.f90` cgo inputs passed. | Fixed |
| S1-4 | info | An ELF named `.png`, or a binary with a long text prefix, passes. | Documented in 2B.1 |
| S1-5 | info | Same as R1-4. | Fixed |
| S1-6 | info | Messages said "adds" for changed symlinks, gitlinks and binaries. | Fixed: "adds or changes" |

Revision 2 also lets a down migration undo its own RLS (`DROP POLICY`, `DISABLE`/`NO FORCE ROW LEVEL SECURITY`), so ordinary down files pass. All other SQL tokens, and `USING (true)`, still fail in down files. Against the 86 existing migrations, the 12 that still hit are real grant, role or RLS changes, except 027 (the word "revoke" inside a `COMMENT ON` text).
