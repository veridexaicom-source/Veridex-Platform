# AOG-1 guide v0.6: review pass 1 (2026-11-01)

> Evidence record. Not a rule. Condensed from two reports; the finding text is shortened, not reinterpreted. Both reviewers ran as fresh read-only subagent sessions started by an orchestrator session at the owner's request. Neither wrote any part of the change. The orchestrator did not write the guide edits.

| | |
|---|---|
| Reviewed | PR 787 head `05a20637ff249e57e2b6810abeac39ba4edf2fc7` (documents only), stacked on PR 785 head `79aaba2c` |
| Not covered | `7cd46d17` (checklist text only: agent entry points), added after the reviews started |
| Reviewer | Adversarial Reviewer, findings R-01 to R-13 |
| Security Reviewer | Separate session, findings S-01 to S-12 |

## Verdicts

| Question | Reviewer | Security Reviewer |
|---|---|---|
| Merge PR 787 as a draft record (installs nothing) | APPROVE WITH FIXES (R-07, R-09 corrections) | APPROVE WITH FIXES (say it is not adoption; fix stale pending row, S-12) |
| Adopt v0.6 as the rule set in force, replacing `AGENTS.md` | CHANGES REQUIRED | CHANGES REQUIRED (blocking S-01 to S-05, S-09, S-10) |

Merging PR 787 alone puts nothing in force (both VERIFIED). It adds eight documents, its base is the 785 branch, and `AGENTS.md` 2.1, the lean guide and rows O89, O121, O132, O133 stay in force. PR 785 merged as it stands installs a v0.4-derived text, not v0.6.

## Reviewer findings

- **R-01 high, 1.1.4 and 1.2.** "Looser rule wins" repeals rows (O89, O121, O126, O144 to O146) without naming each item and contradicts 13.5. Fix: delete the clause; the adoption row names every superseded item; the stricter reading controls for the rest.
- **R-02 high, 7.5.** Contradicts plan standard 9.0.0 Section 8 (Builder must not write protected gate tests; exception needs an expiry) and O133 item 2. O141's independence rests on lean 2A.4, which adoption deletes. Fix: a standard activation or a time-limited exception row; keep independent implementers for Tier A and security gates.
- **R-03 medium, 8.6.** Drops three O89 merge conditions (non-empty required-check list, names from branch protection, list not shorter than last merge) and counts skipped checks as passes for every PR. B.10 says these were kept. Fix: restore them; skipped-as-pass for lane PRs only.
- **R-04 medium, 13.7.** A merge without the 8.9 line "is the owner's"; a forged-owner row could bind. Fix: a row binds only with an owner-merge statement and the owner's typed message.
- **R-05 medium, 2.3.2.** A bare "yes" can authorize merges of `.github/`, CODEOWNERS, pins, manifest, the guide, and break-glass or test mutations. Fix: require 2.3.1 for 8.5.2, 8.5.3, 10.11.
- **R-06 medium, 6.9 and 6.18.** Contradict on what a change after confirmation means. Fix: a no-code merge of main is not a pass; other changes go under 6.9.
- **R-07 medium.** Dropped protections not owned in the change log: adversarial tests and the validation order for Tier B; "never a fork"; the coder does not relay findings (reversed for Tier B/C by 3.12.1); fresh full pass on the merged commit; brief holds only PR, SHA, role; tier lowering without a row (4.4 puts non-destructive migrations in Tier B); CI-checked approval binding vanishes with 5.8.
- **R-08 medium.** The pending adoption row is written for v0.4 (draft 8.4/8.5, 5-round loop, SP1, A.20, A.29, A.30) and a daily ledger batch could append it; 1.1.5 gates on a non-binding row.
- **R-09 medium.** `plan.md` is untouched; its abuse table cites points that no longer exist; 6.22 voids approval only for plan text edits, and the approval names a commit SHA, not the plan blob.
- **R-10 medium, blocker.** 785's `check-agent-contract.py` refuses v0.6 (two fenced blocks at lines 466 and 474). Of 221 manifest-required points, 34 are gone and 132 changed. The 785 gate tests target v0.4.
- **R-11 low-medium.** 3.15.1 and 6.15 cover reviewer replacement only under A.7.
- **R-12 low.** Undefined "Start note" and "risk owner"; 6.4 table wording; 3.11 vs 4.1; 15.1 undated facts; 8.5 table vs 13.7; `[DATE]` in 10.16.
- **R-13 low-medium, 8.7.** Stale-head merge when main's commits touch none of the PR's files; strict mode is off; disjoint files are not semantic safety.

## Security Reviewer findings

- **S-01 high, 1.1.4 and 1.2.** Same defect as R-01. Lost-force list if applied as written: O89, O121, O126, O132 and O133 item 2, O142 items 3 and 4, O144, O145, O94, parts of O86 and O88. O141 is kept. Unknown: other rows citing `AGENTS.md`.
- **S-02 high, 13.7.** Binding is decided by the merger's omission of a line; an agent with one "yes" could make a row bind. Fix: a row binds only if its Decided-by cell quotes the owner's typed message naming the row ID; ledger-row merges stay owner-click.
- **S-03 high, 8.4 and 8.5.** Owner-only merge becomes self-attested text. Branch protection: 0 required approvals, code-owner review off, strict off, 9 required checks; CODEOWNERS names the account the agents use. Fix: owner-click merge for the guide, ledger rows, `.github/`, CODEOWNERS, branch protection, manifest, pins, check scripts, the four governance files and deploy PRs; longer term a separate agent identity and code-owner review.
- **S-04 medium.** Agents may merge deploy PRs; O142(4) says the owner merges; a Security Reviewer is required only for some changes; the O142 expiry (2027-01-31) is dropped.
- **S-05 medium, 2.3.2, 10.11, 10.14, 11.4.** A bare "yes" to an agent-written item can authorize break-glass use, test mutations, Secret reads and tenant-data reads; `AGENTS.md` sections 4 and 16 require the owner's own scoped message. Fix: exclude those four classes.
- **S-06 medium.** Harness files (`.claude/` settings and hooks, `.mcp.json`, `.codex/`, `.kilo/`, `CLAUDE.md`, skills, `agent-lessons/`) are Tier B and agent-mergeable. Already true today. Fix: add to 8.5.2.
- **S-07 medium, 7.5.** Coder-written protected tests with self-reported proof. Fix: the Security Reviewer re-runs the control removal; independent authors for RLS, auth, admission tests.
- **S-08 medium.** An UNCONFIRMED security medium stops blocking once its risk owner writes a plan. Fix: owner acceptance for those; add a design-flaw class.
- **S-09 medium.** Annex A authorizations have no default expiry; Start notes are forgeable PR comments; 45 minutes is short for a Tier A review; the checker (A.10) is optional and does not exist. Fix: 24-hour or next-head expiry; liveness check before declaring a stall.
- **S-10 medium.** Stage 2 rewrites the checker, manifest and pins in the PR they protect; CI runs the PR's own copy. Fix: run the base-branch copy; land the floor list in its own owner-merged PR first.
- **S-11 medium.** Duties sit in uninstalled, unpinned `drafts/` files; the lane exclusion list would disappear. Fix: the lane is unavailable unless the procedures file is present at the head.
- **S-12 low.** Pending adoption row cites v0.4 numbering and its gate 7 conflicts with 1.1.4; `[DATE]` placeholder; 8.7 categories not file lists; the Orchestrator can brief a fix and then start reviewers.

Held in both reviews: the credential and tenant-data read rules (same substance as `AGENTS.md` Section 12); the contract check and `AGENTS_SHA256` pin fail closed on v0.6; the unfilled placeholder is caught.

## Blockers to in-force adoption (merged from both reports)

1. The v0.6 text must pass a rewritten contract check, manifest, floor list, tests and both pins, in one adoption PR (do not install v0.4 first).
2. The four governance files and `docs/platform-facts.md` exist and are pinned.
3. A rewritten adoption row that names each superseded item, resolves R-01, R-02, the tier lowering (R-07) and S-01 to S-05, merged by the owner before the adoption PR.
4. A plan revision, a refreshed source table, and a new owner approval naming the plan blob SHA (R-09, 6.22).
5. A vehicle for the plan-standard conflict (R-02).
6. The floor list lands before the text change, and the base-branch checker runs against the PR head (S-10).
7. Reviews or a confirmation pass at the final head.

Can follow: the stack row (16.12 fails closed), PR template headings, review-checklist text, the `docs/build-workflow.md` decision, script comments, `platform-facts` dates.
