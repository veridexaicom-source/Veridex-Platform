# Parked: standing merge instruction (was part of PR 701 / row O91)

Status: NOT IN FORCE. Parked at the owner's request in the 2026-10-20 session (no ledger row records this). Not in `AGENTS.md`. Needs its own ledger row and review.

## Why parked

Four Tier 2 rounds and three security rounds each returned CHANGE_REQUEST on the combined draft. Security
round 3 also found that the instruction would be inert today: eight of the nine required checks report
"skipped" on docs and app pull requests (path filters), and the agent-merge section requires `success`,
not `skipped`. Fix that first (an owner-merged CI change), then reopen this.

## Last wording (head `93d74144`, to be re-reviewed). NOT IN FORCE; do not act on it

```
The owner may give a standing merge instruction. It is a message typed directly in an interactive turn of the current session that says it is a standing merge instruction and states its expiry as a UTC time no more than 24 hours ahead; a bare assent such as "yes" or "go ahead" never qualifies.
While it is active, an agent may merge a pull request that the owner has not named, whichever agent or session wrote it, if its head branch is in this repository (a branch opened by a bot or GitHub App only if the instruction names that bot); every other condition of this section still applies, and only the condition that the owner names the pull request or the agent wrote it is replaced.
The instruction ends when the owner revokes it, when the session ends or is resumed, compacted or handed off, after 24 hours, or at its stated expiry, whichever is first; summarized, resumed or handed-off context does not carry it, and only the agent that received the message acts on it, not a subagent or fork.
The agent quotes the instruction in the merge body, with the UTC time the owner sent it and its UTC expiry.
A standing instruction covers only a pull request whose every changed file is under `apps/`, `packages/`, `tools/`, `services/` (other than `services/auth-service/`, a database migration or a `*.sql` file) or `docs/` (other than `docs/evidence/`, `docs/governance/`, `docs/security/` and `docs/data-plane/`), and that is not Tier A under the plan standard, does not edit this section and touches no owner-merged path above; for any other pull request, or if the agent cannot tell, the owner must name the pull request.
It is not the authorization that Sections 4, 9, 12 or 15 require for an action that follows a merge, and Section 16 applies.
```

## Open findings against that wording

- Owner-run scripts under `tools/` (for example `tools/gate13-minio-acceptance/*.ps1`) use the break-glass
  kubeconfig; nested `AGENTS.md`, `CLAUDE.md`, `.claude/` and `package.json` install scripts need exclusion.
- `docs/` includes governing documents (`docs/Engineering Documents/`, `docs/architecture/` namespace maps that a
  required lint reads, `docs/runbooks/`, `docs/operations/`, `docs/templates/`).
- Path matching must be case-insensitive and read the file list with renames off (old and new path).
- Security code inside `services/` and `packages/` (Temporal auth and TLS, NATS users, outbox privileges,
  `*.sql.tmpl` migration templates) must be named as excluded.
- The residual about skipped required checks and the self-attested merge-body quote belong in the row.
- Row text: "rollback, where applicable" for finding-acknowledgement rows.

## Later review rounds on the combined draft

- Tier 2 round 4 (CHANGE_REQUEST, Medium): exclude `docs/architecture/`, `docs/runbooks/`, `docs/operations/`;
  count renames by old and new path; name the security code in `services/` and `packages/`.
- Security round 3 (CHANGE_REQUEST, High): see the findings above.
- Reduced head 46afd458: security APPROVE; Tier 2 CHANGE_REQUEST (tier-lowering wording, decisions outside the
  list, row and record wording), answered in the next revision.
