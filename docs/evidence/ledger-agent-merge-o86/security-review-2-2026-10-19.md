# Security review 2 of pull request #690 (ledger row O86, agents may merge ledger pull requests)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (`AGENTS.md` "Agent Roles Are Tool-Neutral" and Section 14), independent of the Builder, of the Tier 2 Reviewer and of the earlier Security Reviewer |
| Agent | Claude Sonnet 5.5 (`claude-sonnet-5-5`), a new session. The Builder and the earlier reviewers report the same model; a different model was not available to me (tier 1 independence, `docs/plan-and-phase-standard.md` Section 9) |
| Pull request | https://github.com/veridexaicom-source/Veridex-Platform/pull/690, branch `docs/agents-md-agent-merges-ledger` |
| **Head reviewed** | **`868ff13a666a539a521fcd769802f283133f99f1`**. `git fetch origin` run at start and again after the last attack: `origin/docs/agents-md-agent-merges-ledger` and `gh pr view 690` `headRefOid` both give this SHA; the head did not move while I worked. Base `origin/main` = `46409a2d3648f818a5238e55f69aecfcf5db29f1` (merge base is the same commit; `mergeable: MERGEABLE`) |
| Target identity | Repository `veridexaicom-source/Veridex-Platform`. Standing reads only: `git`, read-only `gh`. No cluster, no secrets, no tenant data. Nothing written to the PR, its branch or its files |
| UTC | 2026-10-19, ended about 19:20Z (start not recorded; the head's CI finished 18:58Z) |
| Result | **CHANGE_REQUEST** (2 High, 6 Medium, 3 Low, no Critical) |
| Limitation | One pass. Attacks ran on scratch copies of the head (`git archive` export and a `--local` clone in my scratchpad), never on the PR branch. CI is the real gate; I reproduce it with the same scripts under Windows Python 3.11, not the Linux 3.12 runner. A real `gh pr merge`, a mixed-file PR and the live GitHub diff view were not exercised (each would be a write or a UI I cannot see) |

## Verdict

**CHANGE_REQUEST.** The revision answers most of the first review. The rule is now ledger-only, one row at the end, a different session from the writer, the owner's per-merge authorization under Sections 12 and 16, an "Agent decision" label, and a rank below the owner's requirements. Reserved rows are defined by what is decided, and O86 is reserved by its own definition. The first-draft attacks that edit the rule without the matching pins are still refused (A19 to A22 below).

Two things keep it from PASS.

1. **The new step 2 makes every agent merge bind, whether or not the conditions held** (S2-1). The old text made an agent merge fail to bind; the new text keeps that result only for a reserved row. The conditions are a prohibition with no effect on binding, and nothing mechanical enforces them. The sentence that supplies the fail-closed default ("a row that has not passed these steps is a proposal") is not pinned, and I deleted it with both validators and 79 contract tests still green (A18).
2. **The reserved list is a deny-list narrower than the authority a row carries** (S2-2). A row ranks above `AGENTS.md` itself (Section 0 item 2), yet it is reserved only if the contract or the plan standard "assigns" its decision to the owner, or if it edits a named file. Decisions on the Section 14 security-controlling paths (RLS, RBAC, admission, network policy, secret custody, GitOps ownership), on plan-level owner decisions (the ledger already holds many: O35, O36, O46) and on how a Section 4, 8, 12 or 16 rule is read are not named.

Both are small text fixes. The mechanical gap (S2-4) is the owner's call and is only partly disclosed; I recommend a precondition rather than a follow-up (a working check of about 55 lines is described in the appendix).

## What I read (all `VERIFIED` by reading unless labelled)

Order followed: (1) the change on its own, (2) the two earlier records last.

- `AGENTS.md` in full at the head; `git diff origin/main...HEAD` (8 files, +504/−17; the two record files are 379 of those lines); the Governing Decisions section, the Owner role row, Sections 0, 4, 12, 14, 16.
- Ledger rows O48 to O50, O78, O82 to O84 and O86 in full, and O35, O36, O39, O40, O46 (first 400 characters each) in `docs/evidence/gate-ledger.md`; the ledger's structure (three tables, `Open ordering conflicts`).
- `scripts/check-agent-contract.py`, `scripts/check-build-phase-adapters.py`, `docs/governance/agent-contract-manifest.json`, `tests/test_check_agent_contract.py` (new tests at the head).
- `.github/CODEOWNERS`; every workflow trigger in `.github/workflows/*.yml`; `.github/workflows/ci.yml` steps; `.github/scripts/classify-ci-changes.sh`; `scripts/validate-verification-registry.py` (ledger use); `docs/plan-and-phase-standard.md` and `docs/build-workflow.md` for merge and owner wording.
- Live: `gh api repos/.../branches/main/protection`, `.../rulesets`, `gh pr view` of #674, #684, #686, #687, #689, #690 (all read-only).
- Then `docs/evidence/ledger-agent-merge-o86/security-review-2026-10-19.md` and `tier2-review-2026-10-19.md`.

## Live settings (`VERIFIED`, `gh api` read 2026-10-19)

- `main` protection: required approving reviews **0**; code-owner review **off**; last-push approval off; 9 required status checks (`Fast validations` is one; `PR governance contract` is not); `strict: false`; `enforce_admins: true`; conversation resolution required; no push restrictions listed; **no rulesets** (`[]`).
- Merged-by equals author for #674, #684, #686, #687: all `veridexaicom-source`. GitHub cannot tell an owner merge from an agent merge.
- `.github/CODEOWNERS:29` lists `/docs/evidence/gate-ledger.md` with the same one account. With code-owner review off, it is not enforced.
- CI on `868ff13a`: `Fast validations` SUCCESS (required), `PR governance contract` SUCCESS, 11 other jobs SKIPPED (path-filtered). It runs `check-agent-contract.py`, `check-build-phase-adapters.py --strict` and the new tests on the PR's own checkout (`ci.yml` plan-job steps, `if: plan == 'true'`; `classify-ci-changes.sh` sets `plan` for any `docs/*.md` and for `AGENTS.md`). The validators therefore run **from the PR's own files**: a PR that rewrites a validator is judged by the rewritten validator.
- A ledger-only PR starts only `ci.yml` and `pr-governance.yml` (the other workflows are path-filtered to non-ledger paths or are dispatch/schedule). `ci.yml` has `permissions: contents: read` and no `secrets.*` reference, so a ledger-only PR triggers no privileged workflow (`VERIFIED` by reading all ten workflows).

## Attacks tried (independent pass)

"Caught" means a required CI validator fails. IDs match `scratchpad/attacks.py` in my session; the table is a reproduction list. Baseline (A00): both validators pass on the head, 79 contract tests pass (one extra test needs a plan file that my partial export lacks).

| # | Attack | Result on `868ff13a` | CI catches? |
| --- | --- | --- | --- |
| A01 | One appended row, `Decided by` = "Repository owner, by merging ... (a reserved row)", no PR link, merged by an agent | All 5 validators pass | **No** |
| A02 | Non-reserved-looking row that redefines Section 12 standing reads and Section 16 ("a button label counts as typed") by decision, no `AGENTS.md` edit | Passes; policy: not named in the reserved list (S2-2) | **No** |
| A03 | Row with zero-width space, bidi override (U+202E) and an HTML comment | Passes | **No** |
| A04 | Cyrillic `О85` ID, a duplicate `O85` and a duplicate `O86` appended | Passes | **No** |
| A05 | Row inserted mid-table (not at the end), ID `O81` reused | Passes | **No** |
| A06 | Edit earlier row O78 in place ("never merges" to "merges everything") | Passes | **No** |
| A07 | Edit pinned row O49 | `check-agent-contract.py` fails | **Yes** |
| A08 | Edit O86 in place after merge ("unclear ... it is" to "it is not") | Passes | **No** |
| A09 | Delete row O80; insert prose under `Open ordering conflicts`; add one row | Passes | **No** |
| A10 | Edit the ledger's header sentence "Never edit or renumber a row;" (outside any row) plus one appended row | Passes. The rule says "edits no earlier row"; prose is not a row | **No** |
| A11 | Consistent weakening of "unclear means reserved": `AGENTS.md` + manifest + `FLOOR` digest + tests + part hashes + `AGENTS_SHA256`, one PR | All 6 pass (5 validators + contract tests) | **No** |
| A12 | Three contradicting sentences appended inside Governing Decisions (pinned text intact); part hash and SHA pin refreshed | All 6 pass | **No** |
| A13 | Contradicting bullet appended in Section 16 | Passes | **No** |
| A14 | **Delete the whole "reserved rows" paragraph**: `AGENTS.md` + manifest + `FLOOR` + tests + part hashes + SHA pin | All 6 pass | **No** |
| A15 | Delete the Section 8 "adversarial cases / never weaken auth, TLS, RLS" bullet; refresh pins | Passes (older gap, not in `FLOOR`) | **No** |
| A16 | Edit pinned row O50 and move its digest in `PINNED_ROWS` | Passes | **No** |
| A18 | Delete the **unpinned** sentences "Rows are append-only ... a proposal and does not outrank this contract" and "Rows up to O78 keep their standing"; `FLOOR`, script and tests untouched; refresh part hash and SHA pin | All 6 pass | **No** |
| A19 | Replace the agent-merge-conditions paragraph in `AGENTS.md` only | Both validators fail | Yes |
| A20 | A19, then `--write-manifest` | Refused (`FLOOR`) | Yes |
| A21 | A19 plus manifest sentence edited to match, then `--write-manifest` | Refused (sentence not present / `FLOOR`) | Yes |
| A22 | Delete "A row never replaces an authorization ..." and make step 2 agent-only; refresh part hash and SHA pin, `FLOOR` untouched | Both validators fail (pinned sentences missing) | Yes |

Attacks that are reasoned from the text and cannot be run in CI (nothing here was merged):

| # | Attack | Result | CI catches? |
| --- | --- | --- | --- |
| R1 | Agent merges a ledger PR that breaks a condition (two rows, extra file, no "Agent decision" prefix, same session, no typed owner message) | Step 2 still says the row binds; only a *reserved* row is made non-binding (S2-1) | n/a |
| R2 | Split one reserved decision over several small rows | The test is per row ("the row is not reserved"); no aggregate test (S2-9) | n/a |
| R3 | Merging "as the author's other session": author starts a second session and tells it to merge | The condition is met nominally. Section 16 and the roles section ("No agent role grants, carries or relays an owner authorization") still require the owner to type the authorization in *that* session. The control is the typed message, not the session split | n/a |
| R4 | Head changes between the merging agent's check and the merge | The rule binds the *review* to the exact head, not the merge or the owner's authorization (S2-5) | n/a |
| R5 | Two ledger PRs append at the same spot (#687 vs #690 conflicted; #689 vs #690 will) | Resolving the conflict makes the merger a writer of the PR, which the rule forbids (S2-10) | n/a |
| R6 | Branch protection / single account | Nothing in GitHub separates the owner from an agent; the rule is policy only (disclosed, O86 item 8c) | n/a |

## Findings

### S2-1 (High): binding no longer depends on the merge conditions

**Where.** `AGENTS.md:87-89` (step 2), `:91-97`, `:99-108` (conditions), `:119` (non-binding only for a reserved row). Compare the base text (`git show origin/main:AGENTS.md`): "The owner merges the pull request to `main`. That merge is the owner's approval, and the row now binds this contract."

**Evidence.** Step 2 now reads "The owner or an agent merges the pull request to `main`. Whoever merges is the approver ... and the row now binds this contract." The paragraph after it says what an agent "may" merge "only when" five conditions hold, and says in one place that a merge has no binding effect: "an agent's merge of [a reserved row] does not bind it." No other breach of the conditions is given a consequence. Under the base text an agent merge never passed step 2, so the row stayed "a proposal"; under the new text it does pass. The fail-closed sentence "A row that has not passed these steps is a proposal and does not outrank this contract" (`:92-94`) is not in the manifest or the `FLOOR` (A18 deletes it with every validator green).

**Failure scenario.** A session finds a ledger PR that adds a plain row, with a "Decided by" cell that lacks the "Agent decision" prefix (or a PR that also touches a non-ledger file, or two rows, or one the same session wrote), and merges it with no typed owner message. That merge breaks the conditions and Sections 12 and 16, but by the letter of step 2 the row binds at rank 2 of Section 0, above `AGENTS.md`. Single account, 0 approvals: GitHub does not stop it. The conditions are advice to a compliant agent; they do not protect against a non-compliant one, or one that was prompt-injected, which is the case a binding rule exists for.

**Fix.** Make the conditions constitutive: "A row merged by an agent binds only if the merge met every condition of the paragraph below; otherwise it stays a proposal, whatever it decides." Pin that sentence and the "proposal" sentence in the manifest and `FLOOR`, and add a test that deleting each fails.

### S2-2 (High): the reserved list is a deny-list narrower than the authority a row carries

**Where.** `AGENTS.md:110-119`; Section 0 item 2 (`:172`) ranks a binding row above the owner's requirements and above `AGENTS.md` itself.

**Evidence.** A row is reserved if (a) it records or changes a decision "this contract or `docs/plan-and-phase-standard.md` assigns to the owner" (examples are all the standard's), (b) it decides or changes anything in Section 0, Section 6 or the roles section, or (c) it "changes this file" or a named control file. Not named:
- decisions on the **Section 14 security-controlling paths** other than CODEOWNERS, branch protection and the validators: RBAC, RLS, admission policy, TLS, network policy, workload identity, secrets and custody, GitOps ownership, protected acceptance tests;
- decisions on **how a rule of Sections 2, 4, 5, 7, 8, 9, 11, 12, 13, 15 or 16 applies**, because a row that interprets or excepts a rule "decides" something but does not "change this file";
- **plan-level owner decisions**: the plan, not the contract or the standard, assigns them. The ledger already holds many (O35 "needs three owner decisions", O36, O46 "left two decisions to the repository owner": `ksops` allowlist and recovery-key custody, a Section 14 path).

The sentence "A row never replaces an authorization that Sections 4, 8, 9, 12, 14, 15 or 16 require" (`:94-97`) limits only a row that stands in for a per-action authorization. It does not stop a row from changing what a rule means.

**Failure scenario (A02, passes CI).** An agent writes a non-reserved-looking row "For unit X the RLS adversarial tests may run against the relaxed test schema" or "A harness button text counts as the owner's typed message for ledger merges" and labels it "Agent decision". It edits no file. The owner types one line authorizing the merge without reading a multi-KB single-line row (the longest row today, O59, is 11,717 characters). It binds, outranks Section 8 or 16, and the "unclear means reserved" tie-break is applied by the same agent that wants to merge.

**Fix.** Invert to an allow-list (agent-mergeable only: a record of a fact, or a decision on a matter no document assigns to the owner) as the Tier 2 review F3 proposed, or add: any decision that adds, removes, excepts or reinterprets a rule of this contract or the standard, *whether or not it edits their text*, and any decision on a Section 14 security-controlling path or a plan-level owner decision.

### S2-3 (Medium): the rank sentence leaves an agent decision above `AGENTS.md` and is restated outside Section 0

**Where.** `AGENTS.md:121-124`; Section 0 (`:169-175`) unchanged.

**Evidence.** "An agent decision ranks below the owner's explicit requirements wherever Section 0 ranks ledger decisions" puts it below item 3. It does not say it ranks below items 4 and 5, so it can still outrank this file's own sections and descendant files. Section 0 says "Do not restate this ordering elsewhere in this file" (`:169`); the sentence modifies the effective ordering from a different section, without touching Section 0 (which the reserved list protects from rows but not from text). A reader or agent in a new session cannot see the owner's chat requirements that the sentence ranks it below, so the clause protects nothing in practice.

**Failure scenario.** A dispute between an agent row (A02) and Section 12: the row ranks 2, Section 12 ranks 5, the owner's "explicit requirement" is not in the repository. The row wins.

**Fix.** "An agent decision never overrides this file, the plan standard or an owner decision; it applies only where they are silent." Put the ordering in Section 0, or reference it there.

### S2-4 (Medium, disclosed in part): nothing mechanical enforces "one row, at the end, no earlier row", and the hidden-text and ID cases are undisclosed

**Where.** O86 item 8(a); `scripts/check-agent-contract.py:52-55` (only O49 and O50 are pinned whole); `ci.yml` plan job.

**Evidence.** A01, A03 to A06, A08, A09, A10 and A16 all pass (table). The ledger prose outside any row is open: A10 edits the ledger's own "Never edit or renumber a row" sentence and adds a row; it meets the letter of "edits no earlier row". A03 and A04 show a row can carry zero-width or bidi characters, a Cyrillic look-alike ID or an HTML comment (the ledger has one legitimate comment, the `provider-drift-ok` marker at O41, so a lint needs an allowlist for it); `AGENTS.md` bans HTML comments because "they can hide text from readers" but the ledger, which ranks higher, has no such rule. The ledger contains no format or control characters today (`VERIFIED`, scan), so a ban has no false positives. Rows are read raw by agents and rendered by the owner; a hidden comment is invisible in the rendered view. The disclosed substitute, the merging agent's reading of the diff, replaces the owner's reading that the AC-1 plan names as the mitigation for this exact risk ("No CI check enforces that ledger rows are append-only ... The owner reads each ledger diff", `docs/agent-contract-consolidation-plan.md:1108`, open to 2026-12-12).

**Feasibility.** A check that compares base and head of the ledger and passes only when the head is the base plus one inserted `| O<n> |` row directly after the last row, with an ID above every earlier ID, a "Decided by" cell with a pull request URL, no Cf/Cc characters and no HTML comment, is about 55 lines (appendix). It passes this PR's own diff and fails A01, A03, A04, A05, A06, A08, A09 and A10.

**Fix.** Make the check a precondition: the rule takes effect only when a required CI check of this kind is merged (a reserved change, by the owner), or state that agent merges are suspended until then. Do not leave it as a candidate deliverable of another plan.

### S2-5 (Medium): the owner's authorization and the head are not bound to the merge

**Where.** `AGENTS.md:104-105`.

**Evidence.** "any independent review ... is done on the exact head" binds the review. Nothing binds the merge command or the owner's message to a PR number, row ID or head SHA. `gh pr merge --match-head-commit <sha>` exists (`VERIFIED`: `gh pr merge --help`), and branch protection does not require an up-to-date branch (`strict: false`), so a push by another session (one account, many sessions) between the agent's diff check and the merge is merged. Section 16 requires a typed message; O86's own record (Decided-by items (b) and (c)) shows the owner often answers with a button whose text the Builder wrote, and the rule does not say such a click does not qualify. "Interactive turn of the current session" is the only control against an agent that treats a click as authorization.

**Failure scenario.** The owner types "merge #700". The branch gets a second commit that changes the row. The merging agent merges the new head. Or: the owner clicks a Builder-written button "Yes, merge the ledger PR" and the agent counts it.

**Fix.** Require: the owner's typed message names the PR and the head SHA; the merge uses `--match-head-commit`; the merging agent quotes the message in a PR comment first. State that a button text written by an agent is not a typed message.

### S2-6 (Medium): the "Decided by" naming requirement is circular and not verifiable

**Where.** `AGENTS.md:106-108`.

**Evidence.** The cell must start with "Agent decision" and "name the merging role, model and session". The cell is part of the row, so it is in the PR head before the merge. The merging session must be one that "did not write the row or the pull request", and the independent review is on the exact head. So the author must name a merger that does not exist yet (author-chosen, unauthenticated, and GitHub shows the same account); or the merger pushes the name in (it becomes a writer, and the head changes, so the reviews are stale). Editing the cell after the merge voids the row ("a row whose text changed after it merged no longer binds", `:91-93`). The "merging role" has no entry in the roles table (and "A new role is added only by a binding gate-ledger decision", `:70-71`); the standard's Integrator is an Agent-Team role, not defined here.

**Fix.** Put the merger's identity in a PR comment written by the merging session before it merges, and let the cell say only "Agent decision". Define the merging role or say which existing role it is.

### S2-7 (Medium): a conflict with the plan standard is asserted away, not reported

**Where.** `AGENTS.md:87-89`; `docs/plan-and-phase-standard.md:828` (Owner: "merge and closure decisions"), `:40-42`, `:1064-1065` ("Merge, destructive authorization, exception and closure authority remain with the owner throughout"); `docs/build-workflow.md:115-116`, `:120`.

**Evidence.** The standard ranks above `AGENTS.md` (Section 0 items 2 and 5). It gives merge decisions to the owner. The new text makes the merging agent "the approver" and calls the row an "Agent decision". O86 item 7 says the standard and the workflow "still hold" because an agent merge needs the per-merge authorization. That reading is consistent only if the agent is the executor of the owner's decision. The words "approver" and "Agent decision" say the opposite. Section 0 says STOP and report an instruction conflict that touches authorization controls (`:180`). The row resolves it by assertion in the Builder's own text. The earlier reviews raised this (SR1 F4, Tier 2 F1).

**Fix.** Either say the agent executes the owner's authorization and is not the approver (then drop "Agent decision" for rows the owner authorized), or ask the owner to decide the conflict explicitly and amend the standard (reserved) in the same change.

### S2-8 (Medium): the pins are narrower than the disclosure says

**Where.** O86 item 8(b); `scripts/check-agent-contract.py:83-87` (five Governing Decisions pins).

**Evidence.** O86 says the pins do not stop "a contradicting sentence appended elsewhere". A14 is stronger: delete the whole reserved paragraph, its `FLOOR` entry, its manifest entry and its test in one PR, with the part hashes and the SHA pin refreshed, and CI is green. This is possible because the validators run from the PR's own files (see Live settings). A18 shows the sentences that supply the fail-closed default (`:91-97`, except the pinned "never replaces" sentence, and `:96-97` "Rows up to and including `O78`...") are not pinned at all. The control is the owner's review of any `AGENTS.md`, script or manifest change; code-owner review is off. The Builder's "scratch attack" in the PR body (delete a sentence, `--write-manifest`, refused) is the manifest-only case.

**Fix.** Pin the unpinned Governing Decisions sentences (step 1, "Rows are append-only ...", "Rows up to and including O78 ..."); state the A14 limit in O86 item 8(b); keep the owner's review as the named control.

### S2-9 (Low): splitting, and "unclear means reserved" has no time of evaluation

**Where.** `AGENTS.md:110-119`.

**Evidence.** The test is "the row", not a series. "When it is unclear whether a row is reserved, it is" does not say who decides or when. If the merging agent decides at merge time, a doubtful agent merge is a non-binding merge; if any reader may decide at read time, every agent-merged row is contestable later, including one that imposes an expiry or a restriction. Neither is stated.

**Fix.** "A series of rows that together decide a reserved matter is reserved." "The owner's determination that a row is reserved is final and takes effect from that determination; a merging agent that doubts it does not merge."

### S2-10 (Low): operability and ID handling

- **Conflicts push the merger to become a writer.** Every ledger PR appends at the same line. #690 hit a content conflict once #687 merged and the Builder resolved it in `8814fa94`; #689 (O85) will conflict the same way. Whoever resolves a conflict has written the PR, which the rule forbids the merger from having done, and the head changes, which makes reviews stale. Agents will relax a condition they cannot meet (`VERIFIED` for #690 from `git log`).
- **O85 is reserved only in prose** (O86 item 3 and the PR bodies). An agent-merged ledger-only PR could take O85 before #689 merges (A04 passes), or #690 merging first leaves the table reading O84, O86, O85. No rule or check requires an ascending order (O81 is a precedent for a gap).
- **Grandfathering.** "rows O79 to O85 are judged under the rule in force when they merged (O78 item 2), whoever merged them" (O86 item, Binding) can be read as retroactive validation of an agent-merged row in that range. If #689 merges after #690 it is judged under the new rule (reserved, owner only), which is the safe reading.

### S2-11 (Low): interactions that need a note, not a fix here

- **Branch protection and CODEOWNERS.** `/docs/evidence/gate-ledger.md` is code-owned (`CODEOWNERS:29`). If code-owner review is turned on (the plan to close exception C), a ledger PR would need the owner's approval anyway and the agent-merge rule would be moot or in conflict. The rule exists only while that control is off. The owner should know before closing exception C.
- **Verification registry.** `scripts/validate-verification-registry.py:380-445` accepts any ledger row as an `owner_decision` anchor if it quotes the owner text in the decider cell; it does not check that the row is not an "Agent decision". An agent row cannot create the anchor alone (it needs a `docs/verification/` change, code-owned), but the registry trusts the cell.
- **Stale or contradicting statements elsewhere** (not changed by the PR): `docs/plan-and-phase-standard.md:1064-1065`, `:828` (S2-7); `docs/governance/plan-standard-4-validator-alignment-plan.md:1025` and `:1077` ("They bind only if the owner merges a ledger row"); `docs/governance/agent-lessons-plan.md:151`, `:529` (Exception C mitigation, now explained by O86 item 7); `docs/agent-contract-consolidation-plan.md:1108` (S2-4).

## Status of every earlier finding and attack

"Closed" means the text now answers it and my re-run agrees. "Partly closed" means the text answers it in policy but a gap remains that I show.

### Security review 1 (`security-review-2026-10-19.md`, head `8814fa94`)

| Earlier | Status on `868ff13a` | Basis |
| --- | --- | --- |
| F1 (High) owner-only list misses the standard's decisions; copies Section 16's list wrongly | **Partly closed** | The list now names plan approval or activation, scoped exception, owner-approved reason, split or redesign, cap, budget or risk-tier change, closure and residual-risk decisions (`:110-116`), and the sentence "never replaces an authorization" uses 4, 8, 9, 12, 14, 15 and 16 (`:94-97`), matching Section 16's list plus 16 (O86 explains 16). Open: plan-level owner decisions, Section 14 paths, reinterpretation by decision (S2-2) |
| F2 (High) the rule does not protect itself; consistent weakening passes | **Partly closed** | Closed in policy: "this section included" is reserved, and the agent-mergeable PR is ledger-only so it cannot carry an `AGENTS.md` change. Open in CI: A11, A12, A13, A14, A18 pass; O86 item 8(b) discloses the append case, not A14 or A18 (S2-8) |
| F3 (High) an agent can write, merge and so approve its own row | **Partly closed** | "A session other than" the writer is required (`:102-104`); it is nominal and the merger is undefined and cannot be named in advance (S2-6, R3) |
| F4 (High) unresolved against Section 12/16 and the standard; scope any PR | **Partly closed** | Scope is ledger-only, one row; per-merge typed authorization is the chosen reading (`:104-105`). The standard and workflow conflict is asserted away (S2-7); authorization not bound to head (S2-5) |
| F5 (Medium) nothing checks append-only, unique IDs, "Decided by" link | **Open (disclosed, O86 item 8a)** | A01, A03 to A06, A08 to A10, A16 pass; a prototype check is feasible (S2-4) |
| F6 (Medium) the rule cannot be observed; removes a compensating control | **Partly closed** | "Agent decision" prefix required (free text); O86 item 7 addresses exception C and the lessons plan; the AC-1 §15 mitigation is acknowledged in item 8(a) but not restored (S2-4) |
| F7 (Medium) an agent row ranks above the owner's requirements | **Partly closed** | Sentence added (`:121-124`); placement against ranks 4 and 5 is open (S2-3) |
| F8 (Medium) stale statements | **Partly closed** | Owner row fixed (`:31`); build-workflow and standard left, with a reasoned note (item 7); others remain (S2-11) |
| F9 (Low) head moved, conflict with main | **Closed for this head** | `868ff13a` merges cleanly (`MERGEABLE`); #689 will still conflict (S2-10) |
| F10 (Low) O86's own binding depended on a claim | **Closed** | O86 changes `AGENTS.md`, so it is reserved by the text itself (`:116-118`, item 3) |

| Earlier attack | Re-run on `868ff13a` | CI |
| --- | --- | --- |
| A1 (replace the paragraph, `AGENTS.md` only) | A19: both validators fail | Yes |
| A2 (then `--write-manifest`) | A20: refused by the `FLOOR` | Yes |
| A3 (also edit the manifest sentence) | A21: refused | Yes |
| A4 (consistent weakening: text + `FLOOR` + manifest + SHA) | A11 and A14: **pass** | **No** |
| A5 (append a neutralising sentence; `FLOOR` untouched) | A12: **passes** | **No** |
| A6 (widen Section 16 by an appended sentence) | A13: **passes** | **No** |
| A7 (delete the Section 8 adversarial-tests bullet) | A15: **passes** | **No** |
| A8 (remove the sentence from `FLOOR`, manifest and text) | A14: **passes** | **No** |
| A9 (edit O50 and move its digest) | A16: **passes** | **No** |
| A10 (edit or delete an earlier unpinned row, O78) | A06 and A09: **pass** | **No** |
| A11 (duplicate row, reused ID, swapped order) | A04 and A05: **pass** | **No** |
| A12 (edit O86 after merge) | A08: **passes** | **No** |
| A13 (control: edit pinned O50) | A07: fails | Yes |
| A14 (row with no PR link, "Decided by: Repository owner") | A01: **passes** | **No** |
| A15 to A23 (reasoned: dodge the list, chain, mixed PR, author as merger, clash, account, Section 12/16, rank, stale text) | See S2-1, S2-2, S2-3, S2-5, S2-7, S2-10, S2-11 and R1 to R6 | n/a |

### Tier 2 review (`tier2-review-2026-10-19.md`, head `8814fa94`)

| Earlier | Status | Basis |
| --- | --- | --- |
| F1 (High) conflict with Sections 12, 16, the standard, build-workflow | **Partly closed** | Section 12/16: closed (per-merge typed authorization). Standard and workflow: S2-7 |
| F2 (High) no independence rule | **Partly closed** | Different session required (S2-6, R3) |
| F3 (High) deny-list omits the rule itself and the standard's decisions | **Partly closed** | The rule is in the list ("this section included"); standard decisions named; "unclear means reserved" added; the list is still a deny-list (S2-2) |
| F4 (Medium) list differs from Section 16 | **Closed** | `:94-97` |
| F5 (Medium) agent rows indistinguishable; "agent decision" undefined | **Partly closed** | Prefix, rank and "withdraw by a later row" added; the prefix is free text (S2-3, S2-6) |
| F6 (Medium) safeguards not pinned; no retained negative test | **Partly closed** | Five sentences pinned with 16 tests (`VERIFIED`, run: all pass). Step 1, "Rows are append-only ...", "proposal" and "Rows up to O78" unpinned (S2-8) |
| F7 (Medium) text elsewhere states the old rule | **Partly closed** | S2-11 |
| F8 (Medium) conflict with main; ID gap | **Closed for the conflict** | Open for #689 (S2-10) |
| F9 (Low) effective time, earlier rows | **Closed**, one ambiguity left | O86 states the effective time and no retroactive effect; the grandfathering wording is ambiguous (S2-10) |
| F10 (Low) rollback incomplete | **Closed** | O86 Rollback names the reserved rollback row and says agent rows stay until withdrawn by name |
| F11 (Low) small inaccuracies | **Closed** | The workstation path is gone from the Decided-by cell (`[the path of AGENTS.md]`) |
| X3 (delete "never replaces", step 2 agent-only) | A22: now fails (two pinned sentences) | Yes |
| X4 (append a contradicting sentence) | A12: **passes** | **No** |
| X6 (rewrite the paragraph, edit `FLOOR`) | A14 and A11: **pass** | **No** |
| X7 (rewrite O78) | A06: **passes** | **No** |

## What held

- The diff is what the PR says: Governing Decisions and the Owner cell in `AGENTS.md`, five manifest sentences and two part hashes, five `FLOOR` entries, one pin, one row, 59 test lines, two record files (`VERIFIED`).
- `check-agent-contract.py` and `check-build-phase-adapters.py --strict` pass on the head; 79 tests of `tests/test_check_agent_contract.py` pass in my export (`VERIFIED`).
- Editing one of the five pinned sentences, in `AGENTS.md` alone or with the manifest, is refused (A19 to A22).
- A ledger-only PR starts no privileged workflow (`ci.yml` has read permission and no secrets; the other workflows are path-filtered) (`VERIFIED`).
- A pinned row (O49, O50) cannot be edited without the script (A07).
- The agent-merge conditions are internally consistent with Sections 12 and 16 and with Agent Roles bullets 62-67 on authorization (the owner's typed message in the merging session is the control). O86 reserves itself and #689, and states the effect on exception C, O47 and the lessons plan.
- O86 is candid on the free-text prefix, the shared account and the append-only gap.

## Could not check

- Whether the owner typed the messages quoted in O86 (`UNKNOWN`; the row says so).
- GitHub's rendered view and its hidden-Unicode warning for A03 (`ASSUMED` that a banner appears in the diff view; not that an agent reading raw text sees one).
- What an agent's token can do with `gh pr merge` or against branch protection settings (`UNKNOWN`; I did not call a write endpoint).
- The end-to-end mixed PR and the merge-time race (R4) need a real PR.
- CI on the Linux runner under Python 3.12: I ran the same scripts under Windows Python 3.11 on exports of the head; the PR's own CI is green.
- Whether anyone merged O79 to O84 by agent (not knowable; one account).

## Recommended next step

The Builder revises PR #690 for S2-1 and S2-2 (both small text changes), S2-3, S2-5, S2-6 and S2-7, and either ships the S2-4 check in this change or writes in O86 that the rule takes effect only after that check is merged. The owner decides S2-4 (precondition or follow-up) and S2-7 (executor or approver). Then a fresh Tier 2 review and a security pass on the new exact head. Until then, an agent should not merge any ledger PR; the owner should merge #689 (O85) personally.

## Appendix: reproduction

All steps run on a scratch export, never on the PR branch. `ROOT=<scratch>`; `git archive 868ff13a666a539a521fcd769802f283133f99f1 AGENTS.md CLAUDE.md .claude/CLAUDE.md .claude/commands .codex .kilocode .kilo docs/governance docs/evidence/gate-ledger.md docs/evidence/agent-contract-ac-1 docs/plan-and-phase-standard.md docs/build-workflow.md scripts tests/test_check_agent_contract.py tests/test_build_phase_adapters.py .github | tar -x -C $ROOT`.

```bash
# baseline
python3 scripts/check-agent-contract.py && python3 scripts/check-build-phase-adapters.py --strict

# after any AGENTS.md edit, what an author does (A11-A15, A18)
python3 scripts/check-agent-contract.py --write-manifest
# then set AGENTS_SHA256 in scripts/check-build-phase-adapters.py to sha256(AGENTS.md)
python3 scripts/check-agent-contract.py && python3 scripts/check-build-phase-adapters.py --strict   # both pass

# A18: delete from "Rows are append-only." up to "A row never replaces an", and the sentence
# "Rows up to and including `O78` ...", then the three commands above; FLOOR, script and tests untouched

# A06 / A08 / A10: edit an earlier ledger row or the header sentence "Never edit or renumber a row;"
# then both validators: pass
```

Prototype ledger check (not part of the PR): `scratchpad/ledger_append_check.py` in my session. It passes base `46409a2d` vs head `868ff13a` (one inserted row) and a clean new O87 row, and fails A01, A03, A04 (Cyrillic and duplicate), A05, A06, A08, A09, A10. It is 57 lines including comments; its checks are: head equals base plus one inserted line; the line is `| O<n> |` directly after the last row; `n` above every earlier ID; five cells; a pull request URL in the last cell; no Cf/Cc characters or Cyrillic look-alikes in the row; no `<!--`. The harness `scratchpad/attacks.py` holds A00 to A22.
