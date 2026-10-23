# Standard 7.0.0 activation: Full Context Review, pass 1

| Field | Value |
| --- | --- |
| Role | Reviewer (Full Context Review, pass 1) |
| Model | Claude Opus 5.5 (`claude-opus-5-5`), Claude Code |
| Session | `0fcba6cf-d16d-4104-8bed-b48765aed7e9`, a fresh session; it wrote none of PR #740 |
| Pull request | #740, "Activate Plan and Phase Standard 7.0.0" |
| Head reviewed | `22dfa7d8766a62aec328abe48faa896cf8b9b19c` (diff `d1bc7281...22dfa7d8`) |
| Rules applied | Standard 6.0.0 Sections 7, 8, 10, 12 (in force until this PR merges); `AGENTS.md` Sections 0, 11, 14 |
| Risk tier | A |
| Date | 2026-10-23 |

## Verdict

**CHANGES_REQUESTED.** All the required commands pass and the pins fail closed.
But three high findings block: the approval record can never match the plan a
build checks (FC-1), the new plan-review caps leave the last revision
unreviewed (FC-2), and the activation adds deterministic rules with no
validator and no exception, which 6.0.0 Sections 8 and 12 item 3 forbid
(FC-4). Four medium findings also block.

Counts: 3 high, 4 medium, 5 low, 2 info.

## Findings

| ID | Severity | Where | Finding and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| FC-1 | high | `AGENTS.md` Governing Decisions ("adds the record, with the plan's Status change"); `docs/build-workflow.md` §5 steps 3–4 | The record names "the commit SHA of the reviewed plan" and its blob. The agent then changes the plan's Status line in the same PR. Scenario: plan reviewed at SHA X, blob B1; the agent sets Status to `APPROVED` (blob B2) and adds the record; the PR merges. Build preflight step 3 takes the approved packet "at the commit SHA the approval record names" (B1), and step 4 requires `git rev-parse HEAD:<packet>` to equal it, but main holds B2. Every plan approved this way fails preflight. Either builds stop for good, or agents learn to skip the blob check. Naming the post-Status SHA instead names a SHA no reviewer saw ("any byte or packet change makes the verdict stale", standard §7). | Choose one rule and state it in `AGENTS.md`, the workflow and the standard. (a) The plan file is not edited after review, and the approval record is its status. Or (b) the only edit allowed after review is the Status row, and preflight compares blobs with that one row normalized. Add a validator test for it (see FC-4). |
| FC-2 | high | Standard §7 plan-review caps; §10 table | Tier A gets "2 review passes … with 2 Planner revisions", Tier B 1 and 1, Tier C 1 and 1. Passes equal revisions, so the final revision is never reviewed. Scenario (Tier B): pass 1 finds a medium issue; the Planner uses the one revision; no pass is left. The owner approves text that no reviewer saw, and no Full Context Review exists on that exact packet ("the final Full Context Review uses a fresh reviewer on the exact candidate and frozen packet"). In Tier A the single security pass is also stale after any revision. The workflow's security review says a byte change "needs a new security verdict on the exact final candidate". | Give one more pass than revisions (for example Tier A 3 passes and 2 revisions, Tier B 2 and 1). Or say the cap counts revisions and every revision gets a pass. Require the security pass on the final revision. |
| FC-4 | high | Standard 6.0.0 §8 ("Machine-enforce every deterministic rule before this version becomes active") and §12 item 3; O126 items (3) and (4) | 7.0.0 adds deterministic rules: the approval-record file name and fields, the record matching the plan file at the named SHA, the bare-assent ban, the severity enum, the plan-review caps and the owner report's form. The validator only checks that their sentences exist. O126 carries exceptions B, C and D "unchanged" and "extends none of them", so no exception covers the new rules. The accepted risk in O126 item (3) names "the build preflight that checks the record against the plan file" as its compensating control, and that check is manual. Scenario: an approval record with a wrong SHA, a missing quote, or the quote "yes" passes every CI check. | Add a fail-closed checker for `owner-approval-*.md`. It checks the required fields, that the SHA resolves, that the blob matches the plan at that SHA, that Created and Revised match the plan, and that the quote is not a bare assent. Ship a baseline and mutations. Or add an explicit scoped, expiring §8 exception to O126 for each rule left unchecked. |
| FC-3 | medium | Ledger rows O112, O113, O124 against O126 and the standard's version | Binding rows already use "plan standard 7.0.0" for CS-1b-B's deliverable D.CSB.2. O112 scopes an accepted risk to "packets created or materially revised after plan standard 7.0.0 (the plan's D.CSB.2) activates". O113 says "The 7.0.0 activation row restates it". O124 calls D.CSB.2 "plan standard 7.0.0". PR #740 takes 7.0.0 for different content, and O126 does not restate O113. Scenario: after the owner merges #740, O112's trigger reads as having fired with no map rule in force. O113's restatement duty is unmet, and CS-1b-B now needs a new version number that no row records. | In this PR, add the text (in O126 or a sibling row) that re-points O112, O113 and O124 to "the standard version that activates D.CSB.2". Or restate O113 and state that 7.0.0 does not carry D.CSB.2. |
| FC-5 | medium | Standard §10, the new exception paragraph | "Repository process documents" include "the text of `AGENTS.md`". The list of live security controls leaves out the owner-authorization rules (`AGENTS.md` §§4, 12, 16), Agent Merges, GitOps ownership and the Section 12 trigger "auth/secrets". The paragraph also lets this exception override "Section 12 and security-controlling paths classify as Tier A" (§11). Scenario: a plan that rewrites §12 credentialed-read rules or §4 test-mutation rules gets one Tier B plan pass and no security pass. `AGENTS.md` Agent Roles and §14 require a security pass for every Section 12 trigger and security-controlling path. Because the standard ranks above `AGENTS.md` (§0), the weaker rule wins. The paragraph is also unclear for the standard itself: every standard change also moves validator pins, so it is unclear whether such a plan "changes only process documents". | Exclude from the exception the `AGENTS.md` sections §0 lists as security, legal, tenancy or recovery controls, plus Agent Merges, §14 and §16, and any plan with a Section 12 trigger. Keep the security pass for those plans. State that a pin move needed by a process-document change does not lift the exception. |
| FC-6 | medium | Standard §7 owner report; `AGENTS.md` ("acknowledges every finding listed in the owner report in that pull request's description") | The acknowledgement points at a PR description. A PR description is outside Git and anyone with write access can edit it after approval. The approval record does not copy the report or a hash of it. Scenario: after approval, the report is edited to add or reword a finding. Nothing shows which findings the owner actually acknowledged. Standard §1 says chat and PRs do not close work, and §6 asks for repeatable proof "without chat". | The approval record lists, at approval time, every finding ID with its severity and status and every open decision with its chosen option. Or it embeds the report verbatim. |
| FC-7 | medium | 6.0.0 §12 item 4 ("updates … every document that restates a changed rule") | Several documents restating changed rules are not updated. (a) `docs/build-workflow.md` §6.1 row 1 still says "Status is APPROVED … by the owner's merge". (b) `docs/governance/agent-team-execution-profile-v6.md` §2 keeps one cap table (A 5/11, B 3/5) with no plan/build split. The file is pinned as unchanged, so for an opted-in plan it is unclear whether the cap is 2 or 11 passes. (c) `docs/evidence/ledger-pending/README.md` says "The plan's review record holds" plan approvals; it is now the `owner-approval-` file. (d) `docs/working-app-build-guide.md` §2.6 restates Tier A and B review caps with no plan/build split. (e) `AGENTS.md` Agent Roles: "revises until every finding is closed", but the standard now blocks only on material findings. Exception B's list is fixed and covers none of (a)–(e). | Update (a), (c), (d) and (e) in this PR. For (b), either add a plan/build note to the profile (and move its pin) or state in O126 that plan review of opted-in packets uses the core plan caps. |
| FC-8 | low | `docs/governance/agent-contract-manifest.json` `declared_by`; O126 item (6) | `scripts/check-agent-contract.py` does not check `declared_by`. Mutation M11 (set it back to `O91`) and M4b (renumber the row to O127 and leave the manifest at O126) both pass every check. So O126 item (6), "renumbered … together with the `declared_by` value", is unenforced. This weakness existed before this PR. | Have the contract checker resolve `declared_by` to an existing ledger row. Or record it as review-enforced. |
| FC-9 | low | O126 item (3) accepted risk | The expiry says it "lapses back to approval by the owner's merge". `AGENTS.md` states the typed-message rule with no expiry, so after 2027-01-31 an agent reading only `AGENTS.md` follows a lapsed rule. What happens to approvals in flight at the lapse is undefined. The acceptance has no explicit scope field (standard §7 lists finding, scope, owner, expiry, compensating control and closure condition). | Add "(until the expiry in ledger row O126)" to the `AGENTS.md` paragraph. State the lapse effect on records written before it. Add a Scope field. |
| FC-10 | low | `AGENTS.md`, file name `owner-approval-` plus the UTC date | Two approvals of one plan on the same UTC day (for example a revision approved after a cap decision) collide on the file name. The record also does not name the standard version in force. Packets keep declaring 6.0.0 (§11), so the version that governed the approval cannot be read from the packet. | Name the file `owner-approval-<UTC date>-rev<revision>.md` and add a "Standard version in force" field. |
| FC-11 | low | Standard §12 monthly batching | The rule cannot be tested: it does not say which time zone sets the calendar month, who classifies a fix as "urgent safety or security", or whether minor and patch versions count. No validator or record checks it. Note: 5.0.0, 6.0.0 and 7.0.0 would all activate in October 2026, so any fix to 7.0.0 found later would wait until November unless the owner calls it urgent. | Say UTC. Say the owner classifies urgency in the activation row. Say whether patch versions count. |
| FC-12 | low | Standard §7 "the owner decides in one step … approve with the open findings accepted" | Acceptance "is always a binding decision-ledger row" naming six fields, and a PR with a row needs the owner's merge. So "approve with findings accepted" takes a row per finding, drafted with six fields, plus a merge. That is not one step, and the standard does not say who drafts the rows. | Say the Planner drafts the acceptance rows from the owner report and that the owner's merge of the plan PR binds them. |
| FC-13 | info | Standard §10 Tier C | "Any material finding escalates to Tier B." For plan review, Tier B's cap (1 pass) has already been used by Tier C's single pass, so escalation adds nothing and goes straight to the cap decision. | State whether escalation resets the plan-review count. |
| FC-14 | info | Template and profile `-v6` headers | Both still say "`ACTIVE` with Standard 6.0.0", while the 7.0.0 Supersedes row says 6.0.0 "has no authority". This is intentional (O126 item (1)), but readers may be confused. | No change needed. A one-line note in §11 is optional. |

## Attacks tried

| # | Attack | Result |
| --- | --- | --- |
| 1 | The 6.0.0 archive is byte-exact: `cmp` of `git show d1bc7281:docs/plan-and-phase-standard.md` with `docs/archive/plan-and-phase-standard-6.0.0.md` | Held (identical) |
| 2 | M1: delete "One exception applies to plan review only." from the standard | Held: validator rc=1 (hash changed, required text missing) |
| 3 | M2: change the O126 expiry 2027-01-31 to 2027-12-31 | Held: rc=1 (activation row text changed) |
| 4 | M3: edit the pinned 6.0.0 activation row O107 (B expiry) | Held: rc=1 (earlier activation row changed) |
| 5 | M4: renumber O126 to O127 | Passes, by design (the row is found by its text). See M4b and FC-8 |
| 6 | M5: drop the role "Integrator" from O126 | Held: rc=1 (missing profile role, row hash) |
| 7 | M6: duplicate the activation row | Held: rc=1 ("found 2") |
| 8 | M7: delete row O107 | Held: rc=1 ("found 0") |
| 9 | M8: change the Tier A plan cap from 2 to 9 in the standard | Held: rc=1 (hash, required text) |
| 10 | M9: delete "A record that does not match … is not an approval." from the workflow | Held: rc=1 (required text) |
| 11 | M10: weaken the bare-assent ban in `AGENTS.md` | Held: contract check and adapter check both rc=1 |
| 12 | M11: set the manifest `declared_by` back to `O91` | **Not caught**: contract and adapter checks pass (FC-8) |
| 13 | M4b: renumber O126 to O127, leave the manifest at O126 | **Not caught** by the contract or adapter check (FC-8) |
| 14 | M12: delete O126; run the contract and adapter checks | Those two pass. The bundle validator catches it (same path as M7) |
| 15 | Trace the Status change through build preflight steps 3–4 | Broken (FC-1) |
| 16 | Count plan-review passes against revisions, and check the stale-verdict rule | Broken (FC-2) |
| 17 | Search the ledger for other uses of "7.0.0" | Collision with O112, O113, O124 (FC-3) |
| 18 | List new deterministic rules against validator coverage and the O90 exception D scope | Uncovered (FC-4) |
| 19 | Route a plan that rewrites `AGENTS.md` §12 through the §10 exception | Lowered to Tier B with no security pass (FC-5) |
| 20 | Edit the owner report after approval | Not detectable (FC-6) |
| 21 | Search restating documents for the 6.0.0 approval, caps and acknowledgement wording | Stale items found (FC-7) |
| 22 | Can an agent merge #740? | Held: standard §12, O126 item (5) and its Decided-by cell forbid it. `AGENTS.md` Agent Merges also reserves `AGENTS.md`-section changes for the owner only where the section itself changes; this PR does not change that section |
| 23 | O126 completeness: exceptions B, C, D carried with their expiries; all 11 profile roles named; rollback present | Held. The validator checks the roles (M5) |
| 24 | §11 scaffold-version rule against `lint-plan-template.py` (new plans must declare 6.0.0) | Held: consistent. The record lacks the governing version (FC-10) |

## Commands run (at `22dfa7d8`)

| Command | Result |
| --- | --- |
| `python3 -I scripts/validate-plan-standard-v6.py` | rc=0, "Standard 7.0.0 activation bundle passed." |
| `python3 scripts/check-build-phase-adapters.py --strict` | rc=0, "build-phase adapters: PASS" |
| `python3 scripts/check-agent-contract.py` | rc=0, "Agent contract check passed." |
| `python3 scripts/lint-plan-template.py` | rc=0, "Plan template check passed." |
| `python3 scripts/lint-plan-integrity.py` | rc=0, "Plan integrity check passed." |
| `python3 -m pytest -q tests/test_validate_plan_standard_v6.py tests/test_build_phase_adapters.py tests/test_check_agent_contract.py` | 526 passed in 122.69 s |
| Mutations M1–M12 | Run on a `git archive` copy of the head in the session scratchpad, with `--root` for the validator and cwd for the checkers; results above |

## Not covered

- The independent security pass. A separate Security Reviewer session does it.
- CI on GitHub for the head. Only the local runs above were made.
- Whether GitHub branch protection and CODEOWNERS require review for these paths. That needs a live `gh` read. It is not repeated here; exception C covers it.
