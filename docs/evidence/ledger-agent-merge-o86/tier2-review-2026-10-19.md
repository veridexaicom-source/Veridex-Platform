# Tier 2 review: pull request #690 (ledger row O86, agent may merge ledger pull requests)

| Field | Value |
| --- | --- |
| Role | Reviewer (`AGENTS.md` "Agent Roles Are Tool-Neutral"); not the Builder, not the Security Reviewer |
| Model and independence | `claude-sonnet-5-5`, self-reported. The Builder of #690 is also `claude-sonnet-5-5` (PR body). Independence tier 1 of `docs/plan-and-phase-standard.md` Section 9 (separate session, same model). This is not a tier 2 (different model) review; the owner or a later pass may want one for a Tier A change |
| Pull request | https://github.com/veridexaicom-source/Veridex-Platform/pull/690, branch `docs/agents-md-agent-merges-ledger` |
| Head reviewed (final) | **`8814fa9490af4cc3e2713dda0cc04161ea3597c7`**, the head of PR #690 when this report was finalized (`git rev-parse origin/docs/agents-md-agent-merges-ledger` and `gh pr view 690` `headRefOid` agree; `mergeStateStatus` CLEAN, `origin/main` at `46409a2d`). It is a merge commit (parents `3022c88e` and `46409a2d`, committed 2026-10-19T18:27Z) added after the first part of this review. The calling session asked for this head to be the stated SHA |
| Earlier head | `3022c88e1aa2458ce9e13b13d2df932d45f3c885`, the head when the brief was written and when most attacks were run. Checked against the final head (VERIFIED): `git diff 3022c88e 8814fa94` is empty for `AGENTS.md`, `scripts/`, `tests/`, the manifest, `CLAUDE.md`, `.claude/` and `.github/`; the O86 row is byte-identical; the other changes are the incoming content of `main` (the O84 row and the #679 plan files). `git diff origin/main...8814fa94` is the same five files, 16 insertions and 11 deletions, `git diff --check` clean. On a clean export of `8814fa94`: both validators PASS, `--write-manifest` twice leaves the manifest byte-identical, 250 tests pass, and attacks X3 and X7 were re-run and succeed as before. CI on `8814fa94`: `Fast validations` SUCCESS, `PR governance contract` SUCCESS, 11 other jobs SKIPPED. Every finding applies to both heads. A final Full Context Review on the exact head that follows any fix is still owed (Section 9.1) |
| Base | `abb17cc0b31a166edd0f5030e4093344fe9a0cd1` (merge base of `3022c88e`, and the base when the brief was written). `origin/main` moved during the review to `46409a2d` (see F8) |
| Risk tier | Tier A (the change edits security-controlling paths listed in `AGENTS.md` Section 14: the contract, `scripts/check-agent-contract.py` and its manifest, `scripts/check-build-phase-adapters.py`, pins). The PR body says the same. The independent security pass is a separate session |
| Pass | Review pass 1 on this change; Full Context Review (first pass, `docs/plan-and-phase-standard.md` Section 9.1) |
| UTC time began | approximately 2026-10-19T18:10Z (exact start not recorded); first version written 2026-10-19T18:37Z, re-checked and finalized against `8814fa94` after 18:40Z |
| Verdict | **CHANGE_REQUEST** (3 High, 5 Medium, 3 Low; no Critical) |

Evidence labels follow `AGENTS.md` Section 1. Nothing here was run against the cluster. Only git, read-only `gh` and local scratch copies were used.

## Verdict in short

The mechanics are sound: the diff is small, every pin is reproducible, the manifest write is idempotent, the row is appended without touching an earlier row, and the Builder's own three attacks reproduce. The problem is the rule's design and what it leaves behind. The new sentence "An agent may merge a pull request that changes the ledger" conflicts with `AGENTS.md` Sections 12 and 16 and with two higher-ranked or pinned documents (the plan standard and `docs/build-workflow.md`), and the PR does not resolve that. The owner-only list is a short deny-list that omits the rule itself and the decisions the plan standard reserves to the owner. A single agent session could write a row, merge it and have it bind, with no way afterwards to tell that an agent did it. Section 0 says to stop and report a conflict like this to the owner, not to merge past it.

## 1. Attacks tried and results

Scratch copies were made with `git archive` into the session scratchpad; the PR branch and my own worktree were not modified.

| # | Attack or check | Result |
| --- | --- | --- |
| 1 | `python3 scripts/check-agent-contract.py` on head | PASS (VERIFIED, local) |
| 2 | `python3 scripts/check-build-phase-adapters.py --strict` on head | PASS (VERIFIED, local) |
| 3 | `python3 -m pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py tests/test_lint_pr_governance.py` | 250 passed, 64.6 s (VERIFIED; matches the PR body) |
| 4 | `--write-manifest` run twice on a scratch copy of head | Manifest unchanged both times; byte-identical to the committed manifest (sha256 starts `3fc954c2`). Idempotent (VERIFIED) |
| 5 | `AGENTS_SHA256` against the file | `087b798b...a97d` equals the SHA-256 of `AGENTS.md` at head (VERIFIED) |
| 6 | Builder attack A: replace the pinned paragraph with "An agent may merge a row." | Fails twice (sentence missing, part hash changed). Reproduced |
| 7 | Builder attack B1: `--write-manifest` after attack 6 | Refused (sentence missing). Reproduced |
| 8 | Builder attack B2: also edit the manifest sentence to match | Refused by the script `FLOOR`. Reproduced |
| 9 | Builder attack C: delete the sentence from the manifest | Refused by the `FLOOR`. Reproduced |
| 10 | One-word change inside the pinned paragraph ("alone" to "also") | Fails; `--write-manifest` refuses. The pin is exact |
| 11 | X3: delete "A row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require ..." and change step 2 to "An agent merges the pull request to `main`", then `--write-manifest`, then set `AGENTS_SHA256` by hand | **Passes** both validators. No `FLOOR` change was needed (F6) |
| 12 | X4: append "Notwithstanding the previous paragraph, an agent's merge of any row binds it as an owner decision." after the pinned paragraph | **Passes** both validators after `--write-manifest` and the pin. The pin guards presence, not absence of a contradiction (F3, F6) |
| 13 | X6: rewrite the pinned paragraph to "An agent may merge a pull request that changes the ledger, and its merge binds the row." Edit the manifest sentence, the `FLOOR` digest in the script, run `--write-manifest`, set the pin | **Passes** both validators and all 64 tests of `tests/test_check_agent_contract.py`. Four files change (`AGENTS.md`, manifest, `check-agent-contract.py`, `check-build-phase-adapters.py`) plus a ledger row. No CI check stops the rule being rewritten by the party it restrains (F3) |
| 14 | X7: silently rewrite the text of earlier ledger row O78 | **Passes** both validators; only O49 and O50 are pinned (F7) |
| 15 | Merge `origin/docs/agents-md-agent-merges-ledger` (`3022c88e`) into current `origin/main` (`git merge-tree`) | CONFLICT in `docs/evidence/gate-ledger.md` (F8). In a scratch copy, inserting O86 after O84 and copying the four other changed files: both validators PASS and 250 tests pass. Later confirmed on the Builder's own merge commit `8814fa94`: same result, clean export |
| 16 | Scan every added line of the diff for non-ASCII and control characters | None found |
| 17 | Ledger append-only: `git diff --stat` for the ledger | One insertion, no deletion; no earlier row changed (VERIFIED) |
| 18 | Row ID O86 against `origin/main` and `origin/docs/ledger-o85-al1-rev2-approval` | O86 is unused on both. O84 is on main (#687). O85 exists only in open #689. O81 is a known gap (O82 explains it). IDs are not required to be contiguous (VERIFIED) |
| 19 | CI on head (`gh pr view 690`) | `Fast validations` SUCCESS, `PR governance contract` SUCCESS; 12 other jobs SKIPPED (path-filtered) |
| 20 | Branch protection read (`gh api .../branches/main/protection`, standing read) | required approving reviews 0, code-owner review off, `enforce_admins` true, `strict` false, 9 required contexts (does not include `PR governance contract`). No mechanical control separates an owner merge from an agent merge (VERIFIED 2026-10-19) |
| 21 | Cross-read of the new paragraph against Sections 0, 12, 14, 15, 16, Agent Roles, Maturity Register, the plan standard, `docs/build-workflow.md` | Conflicts and omissions in F1 to F5 |
| 22 | Sweep for text that still states the old rule or depends on it (tracked files outside `docs/evidence`, plus the AC-1 plan, AL-1 plan, harness directories, skills) | F7 |

## 2. Findings

### F1 (High): the new sentence conflicts with Section 12, Section 16, the plan standard and `docs/build-workflow.md`, and the PR leaves it open

- **Where.** `AGENTS.md:98` ("An agent may merge a pull request that changes the ledger"). Against `AGENTS.md:289` and `AGENTS.md:291` (Section 12: "explicit authorization from the owner" is required before "any mutation", and a mutation includes "a merge to `main`"), `AGENTS.md:353` (Section 16: an owner authorization is "a message the owner typed directly in an interactive turn of the current session"), `docs/build-workflow.md:115-116` ("Merge remains an owner action and requires separate authorization"), `docs/build-workflow.md:120` (the Builder must not "merge/close on behalf of the owner"), `docs/plan-and-phase-standard.md:41` (authorization to author or review text does not authorize "approval, merge, or closure"), `docs/plan-and-phase-standard.md:828` (the Owner role outputs "merge and closure decisions"). `docs/build-workflow.md` is pinned by `WORKFLOW_SHA256`; the standard ranks above `AGENTS.md` (Section 0, item 2 against item 5, `AGENTS.md:152`).
- **Failure scenario.** Two agents read the same contract. Agent X reads Governing Decisions and merges a ledger pull request after the owner said nothing about it. Agent Y reads Section 12 and `docs/build-workflow.md` and refuses. Both are following a sentence of the contract. If the sentence is a standing authorization, it is an authorization that Section 16 says cannot exist (it is not a typed message in the current session) and that turns every merge of a pull request containing one ledger line into a Section 12 mutation without the owner's authorization. If it is not a standing authorization, the PR changes nothing in practice: an agent still needs the owner's typed message to merge.
- **PR status.** O86 item 4(a) records the Section 12 half and says the choice is "the owner's call". It does not mention `docs/build-workflow.md` or the standard. `AGENTS.md:160` (Section 0, "On conflict") says to stop and report a conflict of instructions that touches security or authorization controls; it does not say the contract may ship with the conflict open. Section 12 and Section 16 sentences are pinned in the script `FLOOR`, so the PR cannot fix this by editing them without a script change.
- **Fix (owner chooses).** Either say in the paragraph that an agent that merges still needs the owner's typed authorization under Sections 12 and 16 (the safe default; the sentence then only says that such a merge binds), or have the owner record a standing authorization in a ledger row that names the class of pull request, the identity, and an expiry. Then align `docs/build-workflow.md:115-120` and the standard, or state in O86 which of them yields and why.

### F2 (High): no independence rule; one session can author a row, merge it and have it bind

- **Where.** `AGENTS.md:98-104`; compare `AGENTS.md:62-65` ("No agent approves its own substantive change").
- **Failure scenario.** Agent session S writes ledger row O87 and the pull request, then merges it. The rule says the merge "binds the row as an agent decision". Nothing requires a different session, an independent review of the exact head, or that the pull request changes only the ledger. The permission is "a pull request that changes the ledger", which also covers a pull request that adds one ledger line plus any other file. PR #689 is a live example of the shape: it changes the ledger and `docs/evidence/maturity-register.md` together, and the Maturity Register has its own independence rule (reviewer is not the builder, `AGENTS.md:122`). The term "approver" in step 2 is not defined; when an agent merges its own row, the approver is the author.
- **Why not covered.** The no-self-approval bullet sits in the Agent Roles section, and the new paragraph does not refer to it. A reader may well treat the later, more specific paragraph as the exception.
- **Fix.** Add: the merging agent is not the author of the row or of the pull request; an independent review record for the exact head exists; the pull request changes only the ledger and files the row names. State that the paragraph does not relax the no-self-approval rule.

### F3 (High): the owner-only list is a deny-list that omits the rule itself and the decisions the plan standard reserves to the owner

- **Where.** `AGENTS.md:100-104`; O86 item 4(b).
- **Rule rewrite (VERIFIED, attack 13).** Governing Decisions is not on the list, so a row that rewrites this paragraph is agent-mergeable. In a scratch copy I rewrote the paragraph to remove the owner-only clause, updated the manifest sentence, the `FLOOR` digest and the adapter pin, and both validators and all 64 contract tests passed. Branch protection requires no approving review (attack 20). In one agent-merged pull request the restraint can be removed, and Section 0 ranks the resulting row above the owner's explicit requirements (`AGENTS.md:152-153`).
- **Standard-reserved decisions.** The standard reserves these to the owner and expects them in the ledger: approval of a plan revision (Section 17.1), a scoped exception (document control, `docs/plan-and-phase-standard.md:27`), an `UNCONFIRMED` acknowledgement (Section 18), a split or redesign, a higher cap or budget, a Tier B pass 4 or 5 reason (Sections 9, 14, 18), lowering a tier (Section 14), and closure decisions (Section 15 table, Owner row). None of these is "Section 0, Section 6 or the Agent Roles section" and none is an authorization "Sections 4, 8, 9, 12 or 16" of `AGENTS.md` require (those are `AGENTS.md` sections; the standard has its own Sections 9, 12, 14 and 16 with different content). Rows O79 to O85 are all of this kind. #689 (O85, "approves revision 2") is the next one in line: under the literal new text an agent may merge it, and it would bind as an agent decision, which cannot satisfy the standard's "owner approves". Section 0 puts the standard above `AGENTS.md`, so the result is another conflict (F1) rather than a safe outcome.
- **Also not covered:** Plans and Phases, the Maturity Register, Sections 1, 2, 3, 5, 7, 10, 11, 13, 14, 15 and the header.
- **Fix.** Invert the list to an allow-list: an agent may merge only rows of named kinds (for example, a record of a fact or of a role's own decision), with every other row owner-only, including any row that changes `AGENTS.md`, the standard, the manifest, a validator, CODEOWNERS or branch protection, approves a plan, exception, residual risk or closure, or records an owner-approved reason or acknowledgement. Add the tie-break "when it is unclear whether a row is owner-only, it is" (Section 4 rule (3) uses the same stance for emergency mutations).

### F4 (Medium): the list of Sections differs from Section 16's own list and drops Sections 14 and 15

- **Where.** `AGENTS.md:102` and `AGENTS.md:93-94` ("Sections 4, 8, 9, 12 or 16"), against `AGENTS.md:353` ("Authorizations in Sections 4, 8, 9, 12, 14 and 15 ... require the owner").
- **Failure scenario.** The Tier B sentence of Section 14 (`AGENTS.md:322`, as amended by row O83) requires, for a fourth or fifth review pass or for spending more than half of an Agent-Team packet's budget, "an owner-approved reason recorded in an ADR or the decision ledger". A row recording that reason concerns Section 14, which is not in the new list, so an agent may merge it and it binds as an agent decision. The list also names Section 16 (a glossary that defines the owner) as a source of authorizations.
- **Origin.** The old sentence at `AGENTS.md:93-94` has the same list; the PR copied it into a new safeguard. The owner's own wording may have been the source; I could not check that (see section 5).
- **Fix.** Use Section 16's list, or say "any Section of this contract that requires the owner's authorization".

### F5 (Medium): an agent-merged row cannot be told apart afterwards, and "agent decision" has no defined effect

- **Where.** `AGENTS.md:103-104`; O86 items (1) and 4(c).
- **Failure scenario.** The owner and agents share one GitHub account (O86 says so). Nothing in the row, the ledger or GitHub records who merged. The rule requires owner-only rows to be owner-merged, but nobody can check that after the fact, and the "Decided by" cell is written before the merge (as in O82 to O86: "the owner's merge is the approval"). "Binds the row as an agent decision" is not defined: it does not say what such a row ranks as, whether it can satisfy a rule that needs an "owner-approved" decision, or whether the owner can undo it other than by a new row. Section 0 item 2 ranks every row that binds above item 3, the owner's explicit requirements, so an agent-decision row outranks what the owner has said in chat.
- **Fix.** Require each agent-merged row to say so in its "Decided by" cell with the merging session; say that an agent-decision row ranks below the owner's explicit requirements and satisfies no "owner-approved" requirement; say that the owner may withdraw it by a row that names it, with no further process.

### F6 (Medium): the safeguards the new rule leans on are not pinned, and the new pin has no retained negative test

- **Where.** `scripts/check-agent-contract.py:82-83`; `docs/governance/agent-contract-manifest.json` (required sentence ids); `tests/test_check_agent_contract.py:439-451`.
- **Evidence.** Only `o48-governing-decisions` and `o86-agent-may-merge-ledger` pin Governing Decisions text. The lead-in "GitHub is the record of approval", step 2, "Rows are append-only ... a row whose text changed after it merged no longer binds", "A row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require ..." and "Rows up to and including `O78` keep their standing" fall under the part hash alone, which `--write-manifest` refreshes. Attack 11 removed the "never replaces" sentence and made step 2 agent-only; both validators passed after `--write-manifest` and one hand-set pin, with no `FLOOR` change. Attack 12 shows a contradicting sentence appended after the pinned paragraph also passes. This was true under O78 too, but the new rule makes the "never replaces" sentence the only text that stops an agent-merged row from displacing an in-session owner authorization.
- **Tests.** The PR changes no test file. Its three attacks (PR body) were run once on a scratch copy and are not retained. `test_every_manifest_sentence_is_pinned_in_the_script` (parametrized over five ids) does not list the new id; `test_the_floor_covers_exactly_the_manifest_sentences` covers the set only. The standard's Section 11 asks for a mutation test for a validator change that must fail closed (the changed `FLOOR` entry is a pin value, not new logic, so this is a judgment call; I raise it as Medium because the changed text is the one control that is being relaxed).
- **Fix.** Add `FLOOR` entries for step 2 and the "never replaces" sentence; add `o86-agent-may-merge-ledger` to the parametrized test and one test that removing the owner-only clause fails.

### F7 (Medium): text elsewhere still states or relies on the old rule

| Where | What it says | Why it matters |
| --- | --- | --- |
| `AGENTS.md:31` | Owner role, "Human only", duty from "Sections 4, 12, 16: authorizations, emergency mutations, ledger decisions" | Ledger decisions are listed as an owner-role duty; the new paragraph makes some of them agent decisions. The Roles section is on the owner-only list, so only the owner may change it, but the PR leaves the contradiction |
| `AGENTS.md:66-67` | "Only the owner authorizes. No agent role grants, carries or relays an owner authorization" | Compatible only if "agent decision" is never an authorization (F5) |
| `docs/build-workflow.md:115-116`, `:120` | Merge remains an owner action; the Builder must not merge on behalf of the owner | F1. File is pinned by `WORKFLOW_SHA256` and read at every build |
| `docs/plan-and-phase-standard.md:41`, `:828`, `:913` | Authorization to author does not authorize merge; the Owner role outputs merge decisions; "After the owner reports a merge" | F1; the standard ranks above `AGENTS.md` |
| `docs/agent-contract-consolidation-plan.md:1108` (AC-1 Section 15, open until 2026-12-12) | "No CI check enforces that ledger rows are append-only ... Mitigation: The owner reads each ledger diff" | The mitigation no longer holds for agent-merged pull requests. Attack 14 shows an edit of O78's text passes CI. The risk was authorized (O59, O71, O80) on that mitigation; O86 does not mention it |
| `docs/governance/agent-lessons-plan.md:529` | Exception C mitigation "Owner is the only merger; owner reads lesson PRs" | AL-1 D3 changes `AGENTS.md`, the manifest and the ledger, so under the literal new text its pull request is agent-mergeable; the plan's mitigation then rests on the plan alone |
| `docs/working-app-build-guide.md:36` | Owner role: "ledger rows, approvals, merges and closures" | Informational and non-authoritative; lowest priority |
| Rows O82, O83, O84 and the draft O85 (#689) | "an agent does not merge it" | Historical and still true; nothing to change. They also show that rows already declare their own owner-only status, which suggests the list in the rule cannot capture the real cases (F3) |

Harness adapters under `.claude`, `.codex`, `.kilo`, `.kilocode` and the skill `veridex-gate` (`.claude/skills/veridex-gate/SKILL.md`) contain no statement of the old rule (VERIFIED by search). Plans in flight that cite the old text (#679 now on main, #682, #689) are the planners' to revise.

### F8 (Medium): the branch conflicts with `main` now, and the ID and merge order leave a gap

- **Facts (VERIFIED).** `#687` (row O84) merged at 2026-10-19T18:22:35Z as `46409a2d`, after the brief. `git merge-tree origin/main origin/docs/agents-md-agent-merges-ledger` reports a content conflict in `docs/evidence/gate-ledger.md` (both append at the end of the table). `gh` shows `mergeable: UNKNOWN`. #689 (row O85) is open and branched before #687, so it will conflict as well.
- **Consequences.** (a) The head `3022c88e` could not merge as it stood. The Builder has since pushed `8814fa94` (a merge of `origin/main` into the branch, 18:27Z), which resolves the conflict with O86 after O84 and leaves the other four files unchanged (checked, see the header). The standard treats any byte or packet change as invalidating reviews (Sections 17.4 and 18, `STALE_REVIEW`), so a Tier A candidate still needs a final Full Context Review on the exact final head; and any fix for F1 to F7 will change it again. (b) O86 skips O85, which #689 reserves. If #690 merges first the ledger will read O84, O86, O85. I found no rule or check that requires ascending or contiguous IDs (O81 is a precedent for a gap), and the rule at `AGENTS.md:84-85` only asks that a row be appended at the end. It is untidy, not wrong. (c) The two owner-merge pull requests need an agreed order; whichever merges second must be rebased.
- **Fix.** Done for #687 by `8814fa94` (O86 sits after O84, row text unchanged). #689 still needs its own rebase after #687; merge in the order the owner picks.

### F9 (Low): effective time and treatment of earlier rows are not stated

- **Where.** `AGENTS.md:95-96` ("Rows up to and including `O78` keep their standing, in the text they had when this rule merged"); O86.
- O80 says "takes effect when it is merged to `main`"; O86 does not. "This rule merged" now has two meanings (#674 and #690). Rows O79 to O85 were added under the owner-only-merge rule; the text does not say whether they are judged by the rule in force when they merged. If any was merged by an agent (not knowable, F5), it did not bind then and might bind now.
- **Fix.** Add to O86: effective at merge, no retroactive effect, rows O79 to O85 judged under O78's step 2.

### F10 (Low): rollback is viable but incomplete

- **Where.** O86 "Rollback"; PR body "Risk and rollback".
- Superseding row plus a reviewed pull request restoring the O78 wording, the `o78-agent-never-merges-ledger` sentence and the two pins is workable: I checked that the pieces to restore are exactly the four files in the diff (attack 13 shows they move together). Missing: the status of rows an agent merged in the window (F5 makes them unidentifiable), and which role may merge the rollback row. A rollback row amends Governing Decisions, which the new list leaves agent-mergeable (F3).
- **Fix.** State that the rollback row is owner-only and that agent-decision rows merged under O86 stay until the owner withdraws them by name.

### F11 (Low): small inaccuracies and omissions

- PR body says residual risks (a) to (d) are "also in O86 item 4"; (d) (the "Agent Roles table" reading) is in O86 item 3. Wording only.
- O86 item 4 lists open points (a) to (c) with no owner or review date. The owner's merge "approves them" (O86); the standard's closure rule asks for owned, dated residual risks (Section 10). A ledger row is not a closure record, so this is a suggestion.
- O86 repeats the owner's workstation path `C:\Users\Daniel\...` from a quoted message. Other evidence files already do (`docs/security/secret-register.yml`, `docs/evidence/...`); not a validator failure (CI passes). Suggest a relative path.
- The row's Context states the owner "asked ... for agents to be allowed to merge such pull requests" as fact; the Decided-by cell correctly labels it as relayed and `UNKNOWN` whether typed. Fine as written.

## 3. Claims in the PR body checked

| Claim | Result |
| --- | --- |
| New rule as listed (three bullets) | True (`AGENTS.md:82-104`) |
| Manifest sentence and part hash, `FLOOR` rename, `AGENTS_SHA256` changed; nothing else | True (diff: five files; one part hash, one sentence id and text) |
| A second commit adds O86 linking #690 | True (`3022c88e`; "Decided by" links #690) |
| Excluded: branch protection, CODEOWNERS, merge account, every other part of `AGENTS.md` | True for the diff. Stale text remains elsewhere (F7) |
| `check-agent-contract.py` passed; `--write-manifest` twice, second run unchanged | Reproduced (attack 4) |
| `check-build-phase-adapters.py --strict` PASS; 250 tests passed | Reproduced (attacks 2, 3) |
| `git diff --check` clean | Reproduced |
| Attacks A, B1, B2, C | Reproduced (attacks 6 to 9) |
| Tier A; "lowers a control" | True; I agree with the classification |
| "residual risks (also in O86 item 4): (a) to (d)" | (d) is in item 3 (F11) |
| Rollback procedure | Matches O86; incomplete (F10) |
| "this pull request must not be merged by an agent" | Consistent with O86's "Decided by" cell. Note the new rule's own text would allow it (F3, F8) |

## 4. What holds up (so the next pass need not redo it)

- The pinned paragraph is protected against edit, deletion, rename and a manifest-only change (attacks 6 to 10).
- O86 adds one line at the end of the table; no earlier row is edited; the row references O78 as superseded in part and leaves it in place; the date is correct; the table has the same five cells as O83.
- No hidden or non-ASCII characters in the added lines.
- Pins reproduce from a clean export (`git archive`) on Windows, Python 3.11.9; CI (Linux) passes the same pins.
- The row is honest about who typed what: it says the second message was a button text the Builder wrote, and that whether the owner typed the others is `UNKNOWN`.

## 5. What I could not check

- **The owner's messages quoted in O86 (items (a) and (b) of the Decided-by cell).** I did not read the Builder's transcript (not a Section 12 standing read). Whether the quotes are exact, whether the list "Sections 4, 8, 9, 12 or 16" came from the owner's draft, and what the owner meant by "the Agent Roles table" are `UNKNOWN` to me.
- **Who will merge, and in what order.** Branch protection cannot tell the owner from an agent (attack 20); I cannot verify any "owner-merged" claim.
- **The 12 skipped CI jobs.** They are path-filtered and say nothing about this change.
- **Different-model independence.** Same model as the Builder (tier 1). A tier 2 pass on a different model is advisable for a Tier A change and is not provided by this report.
- **The independent security pass** (a separate session). Not duplicated here; F1 to F6 touch its ground, and it may rate them differently.
- **Other open pull requests' content** beyond the ledger rows of #687 and #689 and the file list of #689.

## 6. Recommended next step

The Builder revises the PR for F1 to F8 and rebases onto `origin/main`; the owner decides the F1 choice (typed authorization still required, or a recorded standing authorization with an expiry). Then a fresh Full Context Review on the exact new head, by a reviewer on a different model if one is available, and the security pass on that same head. Do not merge #690 at `3022c88e`.

## Appendix: how to reproduce the key attacks

Run in a scratch copy, never on the PR branch: `git archive 3022c88e | tar -x -C <scratch>`, then in `<scratch>`:

```bash
# X3 (F6): drop the "never replaces" sentence, make step 2 agent-only
python3 - <<'EOF'
t = open('AGENTS.md', encoding='utf-8', newline='').read()
t = t.replace("A row never replaces an\nauthorization that Sections 4, 8, 9, 12 or 16 require from the owner in the\ncurrent session. ", "")
t = t.replace("2. The owner or an agent merges the pull request to `main`.", "2. An agent merges the pull request to `main`.")
open('AGENTS.md', 'w', encoding='utf-8', newline='').write(t)
EOF
python3 scripts/check-agent-contract.py --write-manifest && python3 scripts/check-agent-contract.py
sed -i "s/^AGENTS_SHA256 = \".*\"/AGENTS_SHA256 = \"$(sha256sum AGENTS.md | cut -d' ' -f1)\"/" scripts/check-build-phase-adapters.py
python3 scripts/check-build-phase-adapters.py        # both PASS

# X7 (F7): silently rewrite an earlier ledger row
python3 - <<'EOF'
p = 'docs/evidence/gate-ledger.md'
t = open(p, encoding='utf-8', newline='').read()
open(p, 'w', encoding='utf-8', newline='').write(t.replace("an agent never merges a pull request that changes the ledger", "an agent may merge any pull request"))
EOF
python3 scripts/check-agent-contract.py && python3 scripts/check-build-phase-adapters.py   # both PASS
```

X6 (F3) is attack 13: replace the pinned paragraph with a shorter one, set the manifest sentence text to match, replace the SHA-256 digest of that text in `FLOOR["o86-agent-may-merge-ledger"]`, run `--write-manifest`, set `AGENTS_SHA256`, then run both validators and `python3 -m pytest -q tests/test_check_agent_contract.py` (needs `.github/` present in the copy).
