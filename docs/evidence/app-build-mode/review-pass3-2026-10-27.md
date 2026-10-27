# PR 766 review pass 3 (final allowed pass, both roles)

- Head commit: dfa36b0310013faaf830d1764f45248149092e2b
- Date: 2026-10-27
- Reviewer verdict: CHANGES REQUIRED (material R3-1 to R3-5)
- Security Reviewer verdict: CHANGES REQUIRED (material S3-1 to S3-5)
- Pass 2 status: Reviewer R2-2 to R2-12 closed, R2-1 and R2-13 partly closed; Security S2-2, S2-4, S2-6 to S2-11, S2-13 closed, S2-1, S2-3, S2-12 partly closed, S2-5 accepted residual.

| ID | Severity | Summary |
|---|---|---|
| R3-1 / S3-4 / S3-5 | medium | The path check passes silently when the marker is mistyped, cased differently or hidden, and the workflow runs the PR's own copy of the checker. |
| R3-2 / S3-2 | medium | `go.work`, `go.work.sum`, `vendor/`, `.npmrc`, `.dockerignore`, `Makefile` pass the check; a `go.work` replace swaps a dependency in the image (reproduced). |
| R3-3 | medium | Nested `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.github/` under lane paths pass the check. |
| R3-4 / S3-1 | medium | Any `tests/**/test_*` file passes, including governance and admission tests; 2B.2 omits governance, evidence and admission tests. |
| R3-5 | medium | O89's "owner asked or the agent wrote it" condition blocks the fresh-session merge under the stricter reading. |
| S3-3 | medium | TLS settings, workload-identity verification and runtime purge or retention code are not in 2B.2. |
| R3-6 | low | No up-down-up migration test runs in CI today. |
| R3-7 | low | The new script and test are not in the CI plan filter. |
| R3-8 | low | `cmd/migrate`, `cmd/auditworm`, `apps/site/nginx.conf` not named. |
| R3-9 | low | 2B.8 should say it replaces 2A for a deploy PR; "its base" is ambiguous. |
| S3-6 | low | Diff against the merge commit's first parent, not `base.sha`. |
| S3-7 | low | Services without a main publish run cannot meet 2B.8. |
| S3-8 | low | Reviewer briefs are self-attested; verdicts could quote them. |
| R3-10 to R3-12, S3-9 | info | Agent Merges pointer; quoted paths; pre-existing `test_ci_quoted_paths` failure; no shared migration harness. |
