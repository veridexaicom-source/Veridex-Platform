# Review round 2: Tier 2 and security, PR 701 head `b82bf647`

> Describes the withdrawn combined draft (it included a standing merge instruction). Superseded by the reduced head of PR 701; statements here about that instruction, its pins and the supersession of O88/O89 do not hold at the reduced head.

Reviewers: Tier 2 reviewer and security reviewer, each Claude Code, claude-opus-5-5, read-only, separate
sessions from each other and from the Builder (claude-sonnet-5-5). Both returned CHANGE_REQUEST.
(A first security review attempt on claude-fable-5-1 failed on a usage limit and produced no findings.)
Summary kept by the Builder; the full reports went to the Builder session.

| # | Source | Severity | Finding | Answer in revision 2 |
| --- | --- | --- | --- | --- |
| 1 | Tier 2, security | High | Section 12/14 exclusion depended on the agent's judgment; Tier A work not excluded | Concrete path list, Tier A excluded, "if the agent cannot tell, the owner must name the pull request" |
| 2 | Tier 2 | Medium | Row O91 example `services/` includes auth and RLS paths | Example changed to `apps/`, `packages/`, non-auth `services/` |
| 3 | Tier 2, security | Medium/Low | Scope, quote and ledger-paragraph sentences unpinned; review record overstated | Three more sentences pinned with tests; round-1 record corrected |
| 4 | Tier 2, security | Medium | 24-hour cap not auditable; session, resume, compaction, hand-off undefined | UTC expiry required; UTC time sent and expiry in the merge body; resume, compaction and hand-off end the instruction |
| 5 | Security | Medium | Another agent's ledger PR could land under a standing instruction | `docs/evidence/gate-ledger.md` excluded |
| 6 | Tier 2, security | Low | Row summary omitted end conditions and had no effective time | Row completed; effective time added |
| 7 | Tier 2 | Low | Bot or GitHub App branches not addressed | Covered only if the instruction names the bot |

Open (UNKNOWN): whether real compaction or resume keeps the owner's original turn visible; whether image-digest
bumps for `services/` count as auth trigger areas in practice. Residual: required checks run the PR's own
non-carved-out test code (O89 residual (b)). A fresh Tier 2 and security review of revision 2 are owed.

## Round 3 (Tier 2) and security round 2, head `ab322bd4`: both CHANGE_REQUEST

One High from both: the deny-list left out agent-harness config (`.claude/settings.json` hooks, `.mcp.json`,
skills, commands), `agent-skills/`, `agent-lessons/`, owner-run credential scripts under `scripts/`, and
`tests/`. Lows: ledger field list ("at least"), "rest of O88 stands" wording, residuals, branch-protection and
credential-custody decisions not named, follow-on-authorization sentence unpinned.
Answer in revision 3: the deny-list is replaced by an allow-list (`apps/`, `packages/`, `tools/`, non-auth
`services/`, `docs/` minus evidence, governance, security, data-plane), so every unlisted path needs the owner to
name the pull request; the Low items are fixed and the follow-on sentence is pinned. Fresh reviews are owed.
