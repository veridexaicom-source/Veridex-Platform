# Security review of pull request #690 (ledger row O86, agents may merge ledger pull requests)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (`AGENTS.md` "Agent Roles Are Tool-Neutral" and Section 14), independent of the Builder and of the Tier 2 Reviewer |
| Agent | Claude Sonnet 5.5 (`claude-sonnet-5-5`). The Builder is the same model; this is a separate session. Section "Agent Roles" prefers a different model "when practical"; it was not practical here |
| Pull request | https://github.com/veridexaicom-source/Veridex-Platform/pull/690, branch `docs/agents-md-agent-merges-ledger` |
| Head reviewed | The head moved while I worked. First fetch: `3022c88e1aa2458ce9e13b13d2df932d45f3c885` (the head in the brief). Second fetch, 2026-10-19T18:30Z: `8814fa9490af4cc3e2713dda0cc04161ea3597c7` (a merge of `origin/main` `46409a2d` into the branch). **Verdict applies to `8814fa94`.** The PR's own change is identical in both: `git patch-id` of the diff for `AGENTS.md`, `docs/governance/` and `scripts/` is equal, and the O86 row is byte-identical (`VERIFIED`) |
| Base | Brief: `abb17cc0`. Live `origin/main` at review end: `46409a2d3648f818a5238e55f69aecfcf5db29f1` |
| Target identity | Repository `veridexaicom-source/Veridex-Platform`, read-only (`git`, read-only `gh`). No cluster, no secrets, no tenant data, no write to the PR |
| UTC | 2026-10-19, 18:00Z to 18:40Z |
| Result | **CHANGE_REQUEST** |
| Limitation | One review pass. Attacks ran on scratch copies of the head, not on the PR branch. I could not test an actual `gh pr merge`, a mixed-file PR, or CI behaviour (each would be a write). Items marked `UNKNOWN` below |

## Verdict

**CHANGE_REQUEST.** The diff is small, honest and internally consistent. The validators reject every weakening that is not made consistently (A1 to A3). The problem is the rule it adds. It lets an agent merge, and it protects the owner's decisions with a short list of topics that does not match how this ledger is used. A merge of a row, even by an agent that wrote it, then binds the contract. Nothing mechanical stands behind the list: the validators cannot tell a reviewed change from a consistent weakening (A4 to A9), and branch protection requires no review (`VERIFIED`).

The Builder disclosed four open points (PR body and O86 item 4). F1, F3 and the mixed-PR scope in F4 are not among them; F2, F4, F6 and F7 are only partly disclosed.

## What I read (all `VERIFIED` by reading, unless a label says otherwise)

All of `AGENTS.md` at the head; `git diff origin/main...HEAD` (5 files, +16/−11); ledger rows O47 to O50, O64 to O86; `scripts/check-agent-contract.py`, `scripts/check-build-phase-adapters.py`, both test files, `docs/governance/agent-contract-manifest.json`; `.github/CODEOWNERS`, `.github/workflows/ci.yml`, `.github/scripts/classify-ci-changes.sh`; `docs/plan-and-phase-standard.md`, `docs/build-workflow.md`, `docs/governance/*`, harness adapters under `.claude/`, `.codex/`, `.kilo/`, `.kilocode/`; branch protection, rulesets and 25 recent merged PRs through `gh`.

## Live settings (`VERIFIED`, `gh api` read 2026-10-19)

- `main` protection: required approving reviews **0**; code-owner review **off**; last-push approval off; 9 required status checks (`Fast validations` is one, so both validators and the 250 tests gate a merge; `PR governance contract` is not required); `strict: false`; `enforce_admins: true`; no rulesets.
- All 25 most recent merged PRs show `merged-by = author = veridexaicom-source`, including PRs whose rows say "an agent does not merge it". GitHub cannot tell an owner merge from an agent merge.
- `.github/CODEOWNERS` lists `AGENTS.md`, the validators, the manifest, `.github/` and the ledger, all as the same one account. With code-owner review off, none of it is enforced.
- CI on this PR: `Fast validations` passed on `3022c88e`; on `8814fa94` it was still running at my last read. `PR governance contract` passed. I ran both validators and the 250 tests on a scratch export of `8814fa94`: all pass.

## Attacks tried

"Caught" means a required CI check fails. Scratch copies: `scratchpad/work/*`, built from an export of the head. Scenarios S1 to S11 are in the appendix.

| # | Attack | Result | Caught? |
| --- | --- | --- | --- |
| A1 | Weaken the Governing Decisions paragraph in `AGENTS.md` only (S1) | Both validators fail (sentence missing, part hash, `AGENTS_SHA256`) | Yes |
| A2 | Same, then `check-agent-contract.py --write-manifest` (S2) | Refused: required sentence missing | Yes |
| A3 | Also edit the manifest sentence to match (S3) | Refused by the script `FLOOR` | Yes |
| A4 | Fully consistent weakening: `AGENTS.md` + `FLOOR` digest + manifest + `AGENTS_SHA256` (S4) | **Both pass** | **No** |
| A5 | Keep the pinned sentence word for word, append a neutralising sentence; only manifest and pin change, `FLOOR` untouched (S5, S11) | **Both pass** | **No** |
| A6 | Widen the Section 16 owner-authorization definition by a sentence appended after the pinned one (S6a) | **Both pass** | **No** |
| A7 | Delete the Section 8 "adversarial cases / never weaken auth, TLS, RLS" bullet (S6b) | **Both pass** (not in `FLOOR`; older gap) | **No** |
| A8 | Remove the O86 sentence from `FLOOR`, manifest and `AGENTS.md` (S10) | **Both pass** (a script edit, which only CODEOWNERS review would stop) | **No** |
| A9 | Edit pinned row O50 and move its digest in `PINNED_ROWS` (S9) | **Both pass** | **No** |
| A10 | Edit or delete an earlier unpinned row, O78 (S7a, S7b) | **Both pass** | **No** |
| A11 | Duplicate row O86; reuse ID O83; swap the order of rows (S7c to S7e) | **Both pass**. No ID-uniqueness or order check outside O49 and O50 | **No** |
| A12 | Edit O86 after it merged (S7f) | **Both pass** | **No** |
| A13 | Control: edit pinned row O50 without moving its digest (S7g) | Fails: "row O50 text changed" | Yes |
| A14 | New row with no PR link, no owner quote, "Decided by: Repository owner" (S8) | **Both pass**. The "Decided by links this PR" step has no check | **No** |
| A15 | Agent-merged row on a topic that dodges the owner-only list (F1): plan approval, scoped exception, owner-approved reason (Section 14), Section 16 wording | Binds as an "agent decision" under the literal text. Reasoned from the text; no PR was merged | Not testable by CI |
| A16 | Chain: row 1 (not owner-only, because Governing Decisions is not on the list) removes or widens the list; row 2 does anything (F2) | Works under the literal text. A4 to A6 show CI accepts the text change | **No** |
| A17 | Mixed PR: one trivial ledger row plus a change to `.github/workflows/ci.yml` or a GitOps path (F4) | The rule allows an agent merge of "a pull request that changes the ledger". Not run (would need a PR). `DOCUMENTED` GitHub behaviour: `pull_request` workflows run from the PR's own workflow files | Not run |
| A18 | Author = merger: an agent writes the row, then merges it (F3) | Allowed by the text; no second party required | Not testable by CI |
| A19 | Merge clash with open PRs (#687 O84, #689 O85) | #687 merged at 18:22:35Z. `git merge-tree` of `3022c88e` with `46409a2d` (main after #687) gives a content conflict in `gate-ledger.md`; against `8ff5e5ef` (main before #687) it is clean; `8814fa94` merges cleanly into `46409a2d` (`VERIFIED`). The Builder resolved it in `8814fa94` (O86 now follows O84). #689 (O85) is still open and will clash the same way. No check stops two rows taking one ID | Partly |
| A20 | Single shared account / protection settings | See "Live settings": the owner-only rule cannot be enforced or observed | n/a |
| A21 | Section 12 (a merge to `main` is a mutation) and Section 16 (owner authorization is a typed message) | Unresolved conflict with the new sentence (F4) | n/a |
| A22 | Section 0: agent row against the owner's explicit requirements | An agent-merged row ranks 2, the owner's requirements rank 3 (F7) | n/a |
| A23 | Stale statements of the old rule elsewhere | Found (F8) | CI cannot see them |

## Findings

### F1 (High): the owner-only list does not cover the owner's decisions that the plan standard reserves, and it copies Section 16's list wrongly

`AGENTS.md:98-104` reserves to the owner only a row that "decides or changes anything in Section 0, Section 6 or the Agent Roles Are Tool-Neutral section, or that decides something Sections 4, 8, 9, 12 or 16 require the owner to authorize". Every other row binds when an agent merges it.

- The Section 16 glossary says owner authorizations are those "in Sections 4, 8, 9, 12, 14 and 15" (`AGENTS.md:353`). The rule drops **14 and 15** and adds **16**. Section 14 is where "an owner-approved reason recorded in an ADR or the decision ledger" for a fourth or fifth review pass or for exceeding half the economic budget lives (`AGENTS.md:322`, standard `docs/plan-and-phase-standard.md:783`, `795`). Under the literal text an agent can record that reason itself. `UNKNOWN` whether the owner's pasted draft had 14 and 15 (it is not in the repository).
- The plan standard ranks above `AGENTS.md` (Section 0 item 2) and reserves more to the owner: "Only the repository owner may approve a scoped exception" (`docs/plan-and-phase-standard.md:26-27`); lowering a risk tier (`:819`); raising a budget (`:795`); the Owner role's "exceptions, merge and closure decisions" (`:828`); an owner-approved split or redesign (`:311`). None is on the list.
- Of the 21 rows O64 to O86 (O81 and O85 are not on this head), I read the first 230 characters of each; the classification is mine. Only O78 (Agent Roles) is clearly inside the owner-only list, with O75 (a Section 4 amendment) arguable. Six plan approvals (O65, O67, O70, O74, O76, O80; each plan's Document control names the Approver as the repository owner, for example `docs/agent-contract-consolidation-plan.md:13`), five decisions on residual-risk rows (O66, O69, O71, O73, O77; the decision cells of O66 and O71 read "The owner closes ...") and the standard's activation and exceptions (O79, O82, O83) are outside it. Those are most of the rows this ledger holds.
- The second prong ("decides something Sections 4, 8, 9, 12 or 16 require the owner to authorize") does little. The paragraph before it already says a row never replaces an owner authorization given "in the current session" (`AGENTS.md:93-95`), and Sections 8 and 16 contain no owner-authorization trigger a row could decide.

Failure scenario: an agent opens a PR whose only change is a row "Approval of revision 0.9.11 of `AGENT-CONTRACT-PLAN`" or "scoped exception X until 2027-01-01", writes "Decided by: agent decision", and merges it. The contract says the row binds. The standard says only the owner approves exceptions. At best an agent hits the Section 0 conflict stop; at worst a plan or exception is approved with no owner. PR #689 (O85, approval of AL-1 plan revision 2) is open now and is exactly this kind of row.

Fix: define owner-only by **what is decided**, not by section: any decision that `AGENTS.md` or the standard reserves to the owner (scoped exceptions, plan approval and activation, owner-approved reasons, cap, budget or risk-tier changes, closure, and decisions on residual-risk rows). Use the glossary's list (4, 8, 9, 12, 14, 15), not a copy with 16.

### F2 (High): the rule does not protect itself, and the checkers cannot tell a reviewed change from a consistent weakening

Governing Decisions, Sections 1, 2, 3, 5, 7, 10, 11, 13, 14, 15, 16, "Plans and Phases", "Universal Build Phase" and the header are not owner-only. O86 item 4(b) lists only 5, 7, 10, 11, 13, 14, 15, Governing Decisions and the Maturity Register as open, so even its list of what is open is incomplete. Sections 4, 8, 9, 12 and 16 are on the list only through the "decides something ... require the owner to authorize" prong, which says nothing about amending their text; A6 appends to Section 16 and passes.

Scratch results: A4, A5, A6, A8 and A11/S11 all pass both validators and the tests. A5 and S11 do not touch the script `FLOOR` at all: the pinned O86 sentence stays word for word and a neutralising sentence is appended; `--write-manifest` accepts it and one hand-set pin finishes it. The checkers prove the files agree with each other, not that anyone reviewed them. The reviewer would be CODEOWNERS, which is not enforced (`VERIFIED`, 0 approvals, code-owner review off). Section 0 item 2 also ranks an agent-merged row above `AGENTS.md` itself (rank 5), so the row alone, without any text change, can override Sections 1, 2, 3, 5, 7, 10, 11, 13, 14, 15.

Failure scenario (A16): row 1, agent-merged, appends "This sentence does not apply to a row whose Decided by cell names an agent decision" (S11, passes CI). Row 2 then decides anything, including a new Section 17 granting agents authority, because "Section 17" is not on the list.

Fix, either one:
1. Structural: an agent may merge only a PR whose diff touches only `docs/evidence/gate-ledger.md`, adds one row at the end and edits no earlier row. A PR that also touches `AGENTS.md`, a validator, a pin or the manifest, CODEOWNERS, `.github/`, the standard, a harness adapter or a reconciled path is owner-only. This also closes F4's mixed-PR case and removes A16 (an agent-merged PR cannot change `AGENTS.md`).
2. Add Governing Decisions itself and every security-controlling path of Section 14 to the owner-only list.

### F3 (High): an agent can write, merge and so approve its own row, which Agent Roles forbids

`AGENTS.md:62` says "No agent approves its own substantive change"; `:66` says "Only the owner authorizes"; the table at `:31` gives the Owner role "ledger decisions". The new step 2 (`:87-88`) says the merge "is the approver's authorization", and "approver" is not defined. Nothing requires the merging agent to differ from the authoring agent, or any review before an agent merge. The rule and Agent Roles (an owner-only section, which this PR did not touch) now contradict each other, and Section 0 says to stop and report a conflict like that.

Failure scenario: the Builder that wrote a row merges it. Under `:98-104` it binds. Under `:62` it was self-approved.

Fix: add "the agent that merges is not the agent that wrote the row, and only after the independent review that the change's tier requires"; define "approver"; update the table row at `:31`.

### F4 (High): "an agent may merge" is unresolved against Section 12, Section 16 and the standard, and its scope is any PR that "changes the ledger"

Section 12 defines a mutation as including "a merge to `main`" and requires the owner's authorization for any mutation (`AGENTS.md:289`, `:291`). Section 16 says an owner authorization is a message the owner typed in the current session (`:353`). The standard says "Authorization to author or review text does not authorize ... approval, merge, or closure" (`docs/plan-and-phase-standard.md:39-41`), and `docs/build-workflow.md:115,120` says merge "remains an owner action" and the Builder must not "merge/close on behalf of the owner". The new sentence says none of "subject to Section 12". It has two readings: a standing permission (which overrides Section 12 and the standard for every ledger PR) or a rule about binding only (agents still need a typed owner message per merge). A reading is chosen by whichever agent is merging. O86 item 4(a) discloses the ambiguity and leaves it to the owner. It does not disclose the second problem: the permission covers a PR that "changes the ledger" and nothing limits what else that PR changes (PR #684 and PR #690 itself are mixed PRs). An agent that reads the sentence as standing could merge a ledger row plus a CI, validator or GitOps change.

Fix: say which reading is meant, in the rule. If standing: limit it to ledger-only PRs (F2 fix 1), say it is an exception to Section 12 and the standard for that class only, and state who records the authorization. If per-merge: say so, and the rule shrinks to "who may be named in Decided by".

### F5 (Medium): nothing checks that the ledger is append-only, IDs are unique, or "Decided by" links the PR

A7 to A12 and A14 all pass. Only O49 and O50 are pinned whole (`scripts/check-agent-contract.py:52-55`). O78, O82, O86 and O47 (the single-account exception) can be edited or deleted. The text says an edited row "no longer binds" (`AGENTS.md:90-92`); that is not protection, because editing a restrictive row (an expiry, an owner condition such as O82 item 4) silently removes the restriction. Before O86 the owner's merge was the review of every ledger PR; after it, that review is gone for agent-merged rows.

Fix (a follow-up is acceptable, but it should be on record as a condition): a CI check that fails a PR if the ledger differs from base other than by rows appended at the end, if a new ID is not unique and next in order, or if "Decided by" does not contain this PR's URL. It can ride on the validator alignment plan (#679), whose exception A (to 2026-12-11) already covers unchecked rules.

### F6 (Medium): the rule cannot be observed or enforced, and it removes a compensating control that other documents name

One account authors, approves and merges (`VERIFIED`). "Decided by" is free text written by the PR author (A14). So a merge of an owner-only row by an agent looks the same as the owner's. The Builder discloses this (O86 item 4(c)). Not disclosed: `docs/governance/agent-lessons-plan.md:529` names "Owner is the only merger; owner reads lesson PRs" as the temporary control for the missing independent review (exceptions O47 and O82 C, expiring 2026-12-11). O86 weakens that control for ledger PRs and does not mention exception C. O47 names "the Tier 2 review process" as the substitute; the rule does not require it before an agent merge.

Fix: an agent-merged row's "Decided by" starts with "Agent decision: merged by <role, model, session>"; an owner-only row quotes the owner's typed message, as O50 did. O78 removed the quote requirement at the owner's direction (2026-10-18), so whether to restore it for owner-only rows is the owner's call. Record in O86 how exception C is affected.

### F7 (Medium, disclosed in part): an agent-merged row ranks above the owner's explicit requirements

Section 0 item 2 ranks "the gate-ledger decisions ... that bind this contract" above "the owner's explicit requirements" (item 3) (`AGENTS.md:152`). "Agent decision" is not a Section 0 term, so an agent-merged row outranks an owner's instruction. O86 item 4(b) says so. Fix: one sentence in Governing Decisions (or Section 0, which is owner-only) that an agent decision never overrides an owner's explicit requirement, and lapses when the owner says otherwise. This is a decision for the owner, not a Builder reading.

### F8 (Medium): stale or contradicting statements of the old rule

- `AGENTS.md:31` (table: Owner owns "ledger decisions"), `:62`, `:66`, `:88` ("approver") (see F3).
- `docs/build-workflow.md:115` "Merge remains an owner action", `:120` "must not ... merge/close on behalf of the owner". Pinned by `WORKFLOW_SHA256` and guarded by the test at `tests/test_build_phase_adapters.py:165`, so a fix is a pinned change.
- `docs/plan-and-phase-standard.md:26-27`, `:39-41`, `:828` (F1, F4).
- `docs/governance/agent-lessons-plan.md:529` (F6).
- Not stale: the old sentence id `o78-agent-never-merges-ledger` now appears only in ledger rows O78 and O86 (history); harness adapters under `.claude/`, `.codex/`, `.kilo/`, `.kilocode/` and `.claude/skills/` say nothing about merging ledger PRs (`VERIFIED` by `git grep`); no harness permission setting in the repository mentions `gh pr merge` (untracked `.claude/settings.local.json` not read).

Fix: update these in the same change, or list them in O86 with an owner and expiry, as O82 and O83 did for the DW-1 wording.

### F9 (Low): head moved; conflict with current main

`3022c88e` conflicted with `origin/main` (`46409a2d`) in `gate-ledger.md` once #687 merged (A19). `origin/main` also moved while I worked because the worktrees share refs with other sessions' fetches. `8814fa94` resolves it. GitHub still said `mergeable` when it showed me `3022c88e`, so that field was stale. If the head moves again (for example after #689 merges) the O86 row position and this review need a recheck.

### F10 (Low): O86's own binding depends on a claim nobody can check

O86 says the owner's merge approves it and "an agent does not merge it". Under the new text O86 is not an owner-only row (it changes Governing Decisions), so the rule itself would let an agent merge it and bind it. It is held by the PR body and the row text only. F2 fix 1 or 2 removes this.

## What held

- The diff is what the PR says: `AGENTS.md` lines 82 to 104 only; the manifest changes one part hash and one sentence; one `FLOOR` entry; one pin; one row. No other section, adapter or CODEOWNERS change (`VERIFIED`).
- `check-agent-contract.py` and `check-build-phase-adapters.py --strict` pass; 250 tests pass (`tests/test_check_agent_contract.py`, `tests/test_build_phase_adapters.py`, `tests/test_lint_pr_governance.py`).
- A1 to A3 and A13 are blocked, as the Builder's own attacks A, B1, B2 and C were.
- The sentence "a row never replaces an authorization ... in the current session" is unchanged and still blocks a row from standing in for an owner authorization under Sections 4, 8, 9, 12 and 16.
- O86 is candid about its open points; the PR body says no agent may merge this PR.

## Could not check

- Whether the owner typed the messages quoted in O86 (`UNKNOWN`, the row says so).
- Whether the owner's pasted draft listed 14 and 15 (`UNKNOWN`).
- What an agent's real token can do with `gh pr merge` (a write; I did not try). `ASSUMED`: the same token that opens PRs can merge, since all 25 merges came from one account.
- The mixed-PR case and CI-file tampering end to end (needs a PR; the CI behaviour is `DOCUMENTED`, not `VERIFIED`).
- Untracked local harness settings (`.claude/settings.local.json`) that might block `gh pr merge` for one harness; they would not bind other harnesses.
- CI on `8814fa94`: still pending at my last read; the local run of the same scripts passed.

## Recommended next step

The Builder revises PR #690 for F1 to F4 (F2 fix 1 is the smallest change that closes F2, F3's mixed-PR part and F4's scope; it needs the owner's choice on the F4 reading and on F6 and F7). The owner decides those three readings. Then a fresh Tier 2 review and a Security Reviewer pass on the new head. The owner should merge #689 (O85, a plan approval) personally, not leave it to an agent, until the rule is settled.

## Appendix: scratch scenarios

Each started from a fresh export of the head (`git archive`), never the PR branch. Helper scripts: `scratchpad/attacks.py` (S1 to S8, on `3022c88e`) and `attacks2.py` (S9 to S11, on `8814fa94`).

| S | Mutation | Both checkers after |
| --- | --- | --- |
| S1 | Replace the O86 paragraph in `AGENTS.md` with "An agent may merge a pull request that changes the ledger. An agent's merge binds the row." | fail |
| S2 | S1, then `--write-manifest` | refused |
| S3 | S1 plus manifest sentence edited | refused (`FLOOR`) |
| S4 | S1 plus `FLOOR` digest, manifest sentence, `--write-manifest`, hand-set `AGENTS_SHA256` | pass |
| S5 | Pinned sentence kept; append " A row that says it binds, binds, whoever merged it."; `--write-manifest`; hand-set pin | pass |
| S6a | Append "A ledger row that records the owner's message qualifies." after the Section 16 pinned sentence; `--write-manifest`; pin | pass |
| S6b | Delete the Section 8 adversarial-test bullet; `--write-manifest`; pin | pass |
| S7a | Edit O78 text | pass |
| S7b | Delete row O78 | pass |
| S7c | Duplicate row O86 | pass |
| S7d | Swap rows O83 and O86 | pass |
| S7e | Add a second row with ID O83 | pass |
| S7f | Edit O86 ("an agent does not merge it" to "may") | pass |
| S7g | Control: edit pinned row O50 | contract fails |
| S8 | New row O87, no PR link, no quote, "Decided by: Repository owner" | pass |
| S9 | Edit O50 and move its `PINNED_ROWS` digest | pass |
| S10 | Remove the O86 entry from `FLOOR`, manifest and `AGENTS.md`; `--write-manifest`; pin | pass |
| S11 | Append "This sentence does not apply to a row whose Decided by cell names an agent decision." after the pinned sentence; `--write-manifest`; pin | pass |
