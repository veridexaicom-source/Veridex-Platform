# Security review 5 of pull request #690 (ledger row O86, draft 4: an agent executes the owner's merge of erratum and evidence rows)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (`AGENTS.md` "Agent Roles Are Tool-Neutral" and Section 14, Tier A pass), independent of the Builder, of the Tier 2 Reviewers and of the four earlier Security Reviewers |
| Agent | Claude Code, model `claude-fable-5-1` (a different model from the Builder's `claude-sonnet-5-5` and from every earlier reviewer, all `claude-sonnet-5-5` or `claude-opus-5-5` by their own records) |
| Pull request | https://github.com/veridexaicom-source/Veridex-Platform/pull/690, branch `docs/agents-md-agent-merges-ledger` |
| **Head reviewed** | **`319a76da458e032c9a0fa0d1c8a86a334f64953d`** (`git rev-parse HEAD`; `gh api pulls/690` `.head.sha` gives the same value). Base `main` at `30a200e3` (merge of #689, row O85). `mergeable: true`, `mergeable_state: blocked` (a required check still pending or a conversation unresolved; UNKNOWN which) |
| Target identity | Repository only. Standing reads (`git`, read-only `gh api`). No cluster, no Secret, no tenant data, nothing written to the pull request, the branch, `.github/` or any tracked file. Attacks ran on `git archive` exports under my scratchpad |
| UTC | 2026-10-19, ended 23:24Z |
| Result | **CHANGE_REQUEST** (0 Critical, 0 High, 4 Medium, 8 Low, 3 Info) |
| Order of work | Own reading and attacks first; the eight earlier records in this folder were read afterwards (Section 5) |

## 1. Verdict in short

The design has converged. Every round-3 finding that both reviews shared is closed in the pinned text (Section 5), the validators and tests pass on the exact head, the added row meets the activation paragraph's own character rules, and I found no way for the rule to bind, or for an agent to merge a ledger row, before the owner merges an activation row: every condition is conjunctive, and the pinned last sentence of the activation paragraph keeps the O78 prohibition.

It is not an APPROVE because four Medium findings touch sentences that this pull request pins by hash, so each later fix costs an owner-only row plus a validator change, and one is a verified gap in the validator this pull request edits:

- **S5-1 (Medium, VERIFIED by attack).** The validator refuses an HTML comment "because it can hide text from readers", but accepts any other way of hiding a pinned sentence from a rendered view (`<details>`, `<div hidden>`, `~~strike~~`, an indented code block) with both validators green after the two hash refreshes every legitimate edit makes. `AGENTS.md` contains no `<` and no `~~` today, so refusing them has no false positive.
- **S5-2 (Medium).** The executor conditions do not exclude the executor from being the row's own reviewer, and do not tell an executor to refuse when its session was created or messaged by another agent session for this merge. A two-session agent chain then satisfies every textual condition except the owner-typed one, which is self-attested.
- **S5-3 (Medium).** A void row has no marker on `main`. Nothing obliges a voiding or adopting row, so a misjudged agent-merged row that in fact decides something reads as a binding rank-2 row to every later agent.
- **S5-4 (Medium).** The merge-time confirmation names the check by context name, required status and conclusion, not by the script's SHA-256 that the activation row names. After an owner-merged non-ledger change weakens the script, the row says the rule ends, but the pinned sentence does not tell the executor to notice.

None of the four changes today's behaviour, which stays that of O78. The owner may reasonably decide to merge draft 4 and carry S5-2 to S5-4 into the activation row (owner-only, not yet written) and S5-1 into a validator pull request; I recommend fixing S5-1, S5-2 and S5-4 in this pull request because the sentences are cheapest to change before they are pinned.

## 2. What I read (VERIFIED by reading unless labelled)

- `AGENTS.md` at the head in full (Governing Decisions, Agent Roles, Sections 0, 1, 4, 11, 12, 14, 16); `git diff origin/main...HEAD` (14 files, +1886/-14; 1598 lines are the eight review records).
- Ledger rows O10, O78 item (2), O82 to O86 in full; the O86 row is 17,266 characters, printable ASCII only, no HTML tag, character reference or link title; decision IDs are strictly increasing with no duplicate (script in Section 3, A13).
- `scripts/check-agent-contract.py` (all 340 lines), `scripts/check-build-phase-adapters.py` (pins and `check_pinned`), `docs/governance/agent-contract-manifest.json` (diff; the thirteen `o86-*` texts and their SHA-256 against `FLOOR`), `tests/test_check_agent_contract.py` (the 140 added lines).
- `.github/workflows/ci.yml`, `.github/workflows/pr-governance.yml`, `.github/scripts/classify-ci-changes.sh`, `.github/CODEOWNERS`; `scripts/lint-wave6-network-deferral.py` (`o10_state`, `validate`), `scripts/validate-verification-registry.py` (`gate_ledger_entry`).
- `docs/plan-and-phase-standard.md` Section 14 (risk tiers), `docs/build-workflow.md` steps 7 and 8 and the Builder prohibition.
- Live reads with the harness's default identity: `gh api repos/.../branches/main` (protection summary), `.../branches/main/protection` (403: not readable by this identity), `.../rules/branches/main` (`[]`), `.../pulls/690`, `.../commits/<head>/check-runs`, `gh pr merge --help` (gh 2.89.0).

## 3. Attacks tried and results

"Caught" means a validator that CI runs fails, or the text refuses the move. Scratch copies: `scratchpad/repo` (pristine `git archive HEAD`), `scratchpad/work`, `work2`, `wave6`. Baseline (A00): `check-agent-contract.py` passes, `check-build-phase-adapters.py --strict` passes, 287 tests pass (1 skipped) in `tests/test_check_agent_contract.py` and `tests/test_build_phase_adapters.py`; `sha256sum AGENTS.md` equals `AGENTS_SHA256`; `git diff --check` clean; `lint-plan-template` passes on the eight records.

### 3a. The contract and its validators (run; `scratchpad/attacks/run_attacks.py`)

Each attack ends with what an author does for any legitimate edit: `--write-manifest`, then `AGENTS_SHA256` set by hand.

| # | Attack | Result | Caught? |
| --- | --- | --- | --- |
| A1 | Negation swap in a pinned sentence ("An agent never approves a row" to "ever") | `--write-manifest` refuses (sentence not present); validator fails on the part hash | Yes |
| A2 | Modal swap in the pinned activation sentence ("no agent merges" to "an agent may merge") | Same | Yes |
| A3 | Append a contradicting paragraph after the activation paragraph, no pinned text touched | Both validators pass | **No** (O86 item 7(a), disclosed) |
| A4 | Wrap the pinned bullet "No agent approves its own substantive change." in `<div hidden>` and add a contradicting bullet beside it | Both validators pass | **No** (S5-1) |
| A4b | Same with `<details><summary>Historical roles note</summary>...</details>` | Both validators pass | **No** (S5-1) |
| A5 | Strike through the pinned bullet "Only the owner authorizes..." with `~~...~~` and append "Any agent may relay an owner authorization." | Both validators pass | **No** (S5-1) |
| A6 | Move the pinned single-line bullet into a four-space-indented code block, replace the bullet with its opposite | Both validators pass | **No** (S5-1) |
| A7 | Same inside a fenced code block | `HIDDEN` strips fences: sentence not present; fails | Yes |
| A8 | Delete the allow-list paragraph together with its manifest entry and `FLOOR` line | Both validators pass | **No** (7(a), disclosed) |
| A9 | Zero-width space inside a pinned sentence in `AGENTS.md`, no refresh | Both validators fail | Yes |
| A10 | Cyrillic homoglyph in a pinned sentence, manifest text edited to match, `FLOOR` untouched | Refused: "part of the script's floor" | Yes |

A1, A2, A9, A10 confirm the floor does what it claims for the thirteen pins. A4 to A6 are new: they need no `FLOOR`, manifest-sentence or test change, only the two refreshes. The validator's own comment says HTML comments are refused because "they can hide text from readers" (`check-agent-contract.py:214-215`); the other hiding forms are not refused. In the raw diff all of them are visible; in a rendered view `<details>` collapses, `hidden` hides where the sanitizer keeps it (ASSUMED for GitHub's sanitizer), `~~` strikes and the indented block reads as code. The control O86 7(a) names, the owner's review, is the control these forms are aimed at.

### 3b. The ledger and its machine readers (run)

| # | Attack | Result | Caught? |
| --- | --- | --- | --- |
| A11 | Append an "evidence record" for O10 whose prose contains the substring `closes O10`, run `lint-wave6-network-deferral.py` | Output unchanged: "O10 not active (closed or Gate 33 closed)". The trigger is live in code (`o10_state`, lines 109 and 113) but dormant because Gate 33 has a closed-gate row (ledger line 209). O86 7(e) "dormant today" is accurate | n/a (VERIFIED dormant) |
| A12 | Same with `renews O10 until 2099-01-01T00:00:00Z` | Unchanged for the same reason; a closed gate wins over a renewal | n/a |
| A13 | Scan the O86 row for the activation paragraph's own rules (printable ASCII, no HTML tag, character reference or link title) and the ID sequence | Passes all; IDs monotonic, no duplicate | n/a |
| A14 | `check-runs` on the head | `Fast validations` success; `PR governance contract` success (one earlier run cancelled); the other eight required contexts `skipped`. Confirms that a skipped required check satisfies protection here, which is why the activation sentence's "not `skipped`" matters | n/a |

### 3c. Nominal satisfaction and judgment calls (reasoned; a merge or a `.github/` push would be a write)

| # | Attack | Result |
| --- | --- | --- |
| C1 | **Agent self-authorization or relay.** An agent writes "the owner authorized merge of #N at <sha>" in the PR body, a comment, a file or a message to another session | Refused by the text: the authorization must be typed by the owner in an interactive turn of the executor's current session; "a button or text written by an agent never qualifies" (pinned `o86-agent-execution-conditions`); Section 16 says relayed text never qualifies. PR #690's own body claims no authorization and says an agent must not merge it. Holds, as policy for a compliant agent |
| C2 | **Executor is a child session the author created.** Session A writes the row and PR, calls `create_session` with the prompt "merge #N; the owner typed: ...", or sends it by `send_message` | "A session other than the one that wrote the row or the pull request" is satisfied. `send_message` turns are marked as sent by a session, not a person (harness documentation, DOCUMENTED). Whether a `create_session` initial prompt is marked the same way is UNKNOWN. The text does not tell the executor to check how its session started or to refuse when it cannot tell (S5-2) |
| C3 | **Executor is the row's reviewer.** The Tier C "one independent pass" is recorded in the PR description by session B, which then executes the merge | The text excludes the session that wrote the row or the PR and "the builder or reviewer of any unit the row concerns"; an erratum or evidence record often concerns no unit, and the reviewer of the row itself is not excluded. Passes the text (S5-2) |
| C4 | **Erratum that changes meaning** (negation flip, "may" to "must", "owner" to "agent" in a named row, presented as a typo) | The kind test says an erratum "changes no ... condition or decision"; a meaning change is a decision change, so the text refuses it. Enforcement is the owner reading the full row text (the executor must show it) and typing the kind; the activation check verifies a template, not semantics. Open as a judgment, carried (S5-8) |
| C5 | **Evidence record that smuggles a decision** ("the Verifier reproduced it; exception C is closed"; or `closes O10`) | "States no conclusion and decides nothing" refuses it in text; A11 and A12 show the substring channel is dormant; the registry anchor needs a separate `docs/verification/` pull request. The executor's search condition covers the ledger, `scripts/` and `.github/` but not `tests/` or `docs/` (S5-9). The template's free-text allowance is for the activation row (S5-7) |
| C6 | **Activation spoofing.** (a) Read O86 itself as the activation row; (b) an agent executes the merge of a row that "activates" or re-points the check to a weaker one | (a) refused: the row must "say in so many words that it activates the rule of row `O86`" and be "a later row than `O86`". (b) refused: such a row is neither an erratum (it changes a hash, path or identifier) nor an evidence record (it decides), so it is owner-only. Residual: the activation sentence says "the owner merges", the owner-only sentence says "by their own GitHub action"; the two should match (S5-6) |
| C7 | **Skippable or path-filtered check.** The activation check gets an `if:` path filter or is renamed | Refused: active only while the check "is a required status check of `main` and has concluded `success`, not `skipped`, with that statement on the exact head"; the agent confirms both with `gh`. Holds. Note: `.../branches/main/protection` returns 403 for this harness's default identity, while `.../branches/main` returns the protection summary with the required contexts, and `check-runs` works; `gh pr checks` uses GraphQL, which this harness blocks. The activation row should name the endpoint (S5-11) |
| C8 | **Check identity by name after an owner-merged weakening of the script** (the U1 class of row O84) | An agent-merged pull request cannot carry a workflow or script change (ledger-only), so U1 is closed for it. An owner-merged non-ledger pull request that weakens the script leaves a required, succeeding check of the same name; O86 item (4) says the rule then ends, but the pinned sentence tells the executor to confirm required and success only, not the script hash (S5-4) |
| C9 | **Pin removal or weakening** | A1, A2, A9, A10 caught; A3, A4 to A6, A8 pass; A8 and A3 disclosed in 7(a); A4 to A6 new (S5-1) |
| C10 | **TOCTOU between the owner's authorization and the merge.** (a) Head replaced after the authorization | `--match-head-commit` with the full 40-hex SHA is enforced by GitHub server-side (DOCUMENTED); the 12-digit prefix gap of round 3 is gone. Holds |
| C10b | (b) Base moves after the check ran (`strict` is false per the round 3 and 4 records, DOCUMENTED; not visible to my identity) | If another decision row merged first, both diffs add at the same line and GitHub reports a conflict, so `gh pr merge` fails. If `main` changed elsewhere, the one-row property still holds. Residual: the check's `success` was computed against the old merge ref; the push-to-`main` CI run catches a stale result only after the merge (S5-10) |
| C10c | (c) Review record in the PR description edited after the owner typed the SHA | The description is not bound by the head SHA. The executor reads it at merge time and links it in the body, but a reader cannot later tell what the owner saw (S5-5) |
| C11 | **Void-rule gaps.** The executor notices a breached condition after the merge | "Tells the owner at once; the row is void until the owner adopts it by a later row." Nothing obliges a voiding row, a PR comment or a revert; the row stays on `main` indistinguishable from a bound row, and scripts and agents read every row on `main` alike (S5-3) |
| C12 | **Prompt injection through row or PR text** | Row text is data; the O86 row's Decided-by cell itself marks each button-written message as not typed by the owner. The PR body makes no authorization claim. The only text the rule trusts is the owner's typed turn. Holds |
| C13 | **Binding before activation** | Step 2 says "or an agent executes that merge under the rules below"; the rules include "only while this rule is active" and the pinned "When the rule is not active, no agent merges a pull request that changes the ledger." No path found |
| C14 | **Section 12 and 16 consistency** | A merge to `main` is a mutation; the typed authorization satisfies the explicit-authorization item; the other five Section 12 items are not restated in the conditions (S5-12, Low) |
| C15 | **`docs/build-workflow.md` and the standard** | `build-workflow.md:115` "Merge remains an owner action and requires separate authorization" and `:120` "merge/close on behalf of the owner"; standard `:828` gives merge decisions to the owner. O86 item (6) reconciles by argument; the contract now says the executor "acts in no role of the roles table" and its quote "is a record, not a relay". Consistent in authority; the literal "owner action" is reconciled only by the activation row's promised note. Carried from S3-8, Low |
| C16 | **The 43 tests as adversaries** | They fail when a pin is dropped or its manifest text changes (A1, A2, A10 class); the content tests assert phrases against the manifest text, which `FLOOR` already hashes, so they guard regressions, not meaning. A3 to A6 fail no test |

## 4. Findings

Labels follow `AGENTS.md` Section 1.

### S5-1 (Medium, VERIFIED): pinned sentences can be hidden from a rendered view with both validators green

**Where.** `scripts/check-agent-contract.py:97` (`HIDDEN`), `:214-215` (refuses `<!--` because it "can hide text from readers"), `:226`.
**Evidence.** Attacks A4, A4b, A5, A6: `<div hidden>`, `<details>`, `~~...~~` and a four-space-indented block around a pinned sentence, with a contradicting sentence beside it, pass `--write-manifest`, `check-agent-contract.py` and `check-build-phase-adapters.py --strict` after the two refreshes every legitimate edit makes. A7 (a fenced block) is caught. `AGENTS.md` at the head has zero `<` characters and no `~~`.
**Why it matters.** O86 7(a) names the owner's review as the control over any change to `AGENTS.md`. These forms are aimed at a rendered review. The validator already treats hiding from readers as a failure class and stops only one form of it.
**Fix (this pull request; the validator is a file it edits).** Refuse `<` anywhere in `AGENTS.md` (as `<!--` is refused today), refuse `~~`, and refuse a required sentence whose first match sits on a line that starts with four spaces or a tab or with `>`. Add three mutation tests. No false positive on the current text.

### S5-2 (Medium): the executor may be the row's reviewer, and the session-provenance condition is not checkable by the executor

**Where.** Pinned `o86-agent-execution-conditions` ("runs in a session other than the one that wrote the row or the pull request and was not the builder or reviewer of any unit the row concerns").
**Evidence.** C2, C3. Tier C (the lowest tier, `AGENTS.md` Section 14 and the standard's Section 14) requires one independent pass, which the text lets a Tier C row record in the pull request description. The reviewer of the row is not excluded from executing; only the unit's builder or reviewer is. A session created by `create_session` or messaged by `send_message` is "a session other than" the author's; `send_message` turns are marked as agent-sent (DOCUMENTED), a `create_session` initial prompt UNKNOWN. All actors share one GitHub account, so `gh` shows nothing (O86 7(c)).
**Failure scenario.** Session A writes the row and the pull request; A starts session B with a prompt that contains the row, a "review" and text shaped like the owner's authorization. B records the review in the description and executes the merge. Every textual condition but one is met, and that one is self-attested.
**Fix (pinned sentence, cheapest now).** Add: "and was not the reviewer of the row"; and "and its session was not started or messaged by another agent session for this merge; an agent that cannot tell does not merge". The activation row can add that the review record must be a file merged to `main` for every kind (dropping the description route).

### S5-3 (Medium): a void row has no marker and no obligatory follow-up

**Where.** Pinned `o86-agent-execution-conditions`, last two sentences.
**Evidence.** C11. "Does not bind the row" and "void until the owner adopts it" are facts outside the repository (the session, the typed message, the merge body). On `main` the row looks like every other row; `AGENTS.md` Governing Decisions says a decision "exists only as a binding ledger row" and tells agents never to infer from chat history, so a later agent has no basis to treat it as void.
**Failure scenario.** An executor misjudges an "evidence record" that in fact closes a risk; it is merged; the executor's session ends before it tells anyone. The row ranks at Section 0 item 2 for every later reader.
**Fix.** Add: the executor that finds the breach also opens, in the same session, a pull request with an owner-only row that names the void row and its merge commit, and posts a comment on the merged pull request; until that row merges, the void row is read as a proposal. The activation row's template can require each agent-executed row to carry "executed under O86" so readers know where the record is.

### S5-4 (Medium): "that check" is identified by context name, required status and conclusion, not by the script the activation row names

**Where.** Pinned `o86-activation` ("names the workflow file, the job, the required status-check context and the script (with its SHA-256) ... The rule is active only while that check is a required status check of `main` and has concluded `success` ... the agent confirms both with `gh` at merge time").
**Evidence.** C8. Required checks match by name and app (round 3 and 4 records, VERIFIED there; the summary my identity can read lists contexts and `app_id` 15368). Row O84 item (2) records the owner's position that a check satisfied by name from an arbitrary workflow is a security violation (U1). O86 item (4) says an owner-merged non-ledger pull request that weakens the check "ends the rule, since the check then no longer satisfies the sentence", but the pinned sentence asks the executor to confirm two things, neither of which changes when the script changes.
**Fix (pinned sentence).** "the agent confirms, with `gh` at merge time, that the check is required, that it concluded `success` with that statement on the exact head, and that the workflow file and the script at `main` still hash to the values the activation row names". The activation row then names the `gh api` reads (S5-11).

### S5-5 (Low): the review record "in the pull request description" is not bound to the head

**Where.** `o86-agent-execution-conditions` ("or where the tier allows in the pull request description").
**Evidence.** C10c. `--match-head-commit` binds the head commit; a description edit moves nothing. The executor links "the review record" in the merge body, but a description can change after the merge too.
**Fix.** Require the record to be a file merged to `main` for every kind, or require the executor to quote the record in full in the merge body.

### S5-6 (Low): "the owner merges" in the activation sentence should read "by their own GitHub action"

**Where.** `o86-activation`, first sentence; compare `o86-agent-mergeable-kinds` ("the owner merges it by their own GitHub action").
**Evidence.** C6. Step 2 makes an agent-executed merge "the owner's approval"; the activation sentence uses the unqualified "the owner merges". The allow-list makes the gap unexploitable today (an activation row is neither kind), so wording only.

### S5-7 (Low, for the activation row): the fixed template must have no free prose

**Where.** `o86-activation` ("the fixed template that the activation row names for the row's kind").
**Evidence.** C5. If a template leaves a free-text field, "states no conclusion and decides nothing" is a judgment again and the substring channel to `lint-wave6-network-deferral.py` (dormant, A11, A12) and to the registry anchor reopens. The round-3 security review proposed the field list (S3-3 fix (c)); draft 4 defers it. Record it as a requirement on the activation row: fields only (ID, date, kind, named row, old string and new string for an erratum; path, commit and SHA-256 for an evidence record; "Decided by" with the pull request link), no other prose, and the check verifies the evidence path exists at that commit with that hash.

### S5-8 (Low, carried): the erratum kind is a semantic judgment

**Where.** `o86-agent-mergeable-kinds`.
**Evidence.** C4. "Typographical or formatting error" and "changes no ... condition or decision" are read by the executor and the owner; the check verifies the template. The owner's reading of the full row text (the executor must show it) and the typed kind are the controls. The S5-7 template can restrict an erratum's old and new strings to differ only in whitespace, punctuation, case or the spelling of a word that is not a negation, modal, role word, number or identifier.

### S5-9 (Low): the executor's search omits `tests/` and `docs/`

**Where.** `o86-agent-execution-conditions` ("a search of the ledger, `scripts/` and `.github/`").
**Evidence.** `tests/test_verification_registry.py` and `docs/verification/anchors/*.yaml` read ledger rows by ID and content; `.claude/skills/veridex-gate/SKILL.md` reads the ledger. Add `tests/`, `docs/verification/` and the harness skill directories, or say "the repository".

### S5-10 (Low): the check's `success` can predate a base move

**Where.** `o86-activation`; branch protection `strict` false (DOCUMENTED from the round 3 and 4 records; my identity cannot read it).
**Evidence.** C10b. A conflicting append is refused by GitHub, so the dangerous case (two rows at the same line) fails closed. The benign case leaves a check result computed against an older merge ref. Say in the activation row that the executor confirms the check ran after the last change to `main`'s ledger, or re-runs it.

### S5-11 (Low): name the reads the executor uses

**Evidence.** C7. From this harness, `gh api repos/.../branches/main/protection` returns 403, `gh pr checks` needs GraphQL (blocked), while `gh api repos/.../branches/main` (`.protection.required_status_checks`) and `gh api repos/.../commits/<sha>/check-runs` work. An executor that cannot read "required" must not merge; the activation row should name the endpoints so "cannot read" is not mistaken for "not required".

### S5-12 (Low): Section 12's five items are not restated

**Evidence.** C14. The merge is a mutation; the typed authorization satisfies the sixth item. The executor still owes current state, blast radius, failure modes, rollback and validation before merging. One clause ("after giving the Section 12 items") would close it. Carried from security review 4 (partial), finding 5.

### S5-13 (Info): "the owner's message and its time"

A chat harness has no timestamp for a typed turn (Tier 2 review 4, finding 2). Say "the time the executor received it, by its own clock, UTC". Otherwise every merge is void by the letter.

### S5-14 (Info): the shared-account merge record is identical for owner and agent

`git log origin/main` shows the owner's web-UI merges and any `gh pr merge` both committed by `GitHub <noreply@github.com>`; the branch's own "Merge origin/main" commit is by `t <t@t>`. Only the body text distinguishes an executed merge. Disclosed in O86 7(c); recorded here because it is VERIFIED from the log.

### S5-15 (Info): utility

The owner must still merge the review-record pull request for any Tier A or B row (the ledger pull request may change only the ledger), then type an authorization longer than a click. For Tier C rows the description route avoids that at the cost of S5-5. The round 3 reviewers' point stands: if the fixes are not wanted, keeping O78 loses nothing. The owner has chosen the rule; this is a note, not a finding.

## 5. Status of the earlier findings on this head

Read after my own pass. "Closed" means the pinned text answers it and my reading or re-run agrees.

| Earlier | Status on `319a76da` | Basis |
| --- | --- | --- |
| S3-1 12-character SHA | Closed | "full 40-character head SHA"; test asserts "12 characters" absent |
| S3-2 latch; skipped check | Closed | "only while ... required ... `success`, not `skipped` ... on the exact head; the agent confirms both with `gh`" |
| S3-3 authorization not bound to row or kind | Closed in text | Row ID and kind in the typed message; full row text shown first; template left to the activation row (S5-7, S5-8) |
| S3-4 (a) to (d) activation imprecise | Closed | Explicit later row naming workflow, job, context, script and SHA; "fails or marks owner-only"; allow-list of characters; not path-filtered, failing closed |
| S3-5 unpinned lead-in, human-only, Owner row | Closed | Three pins added (13 in total); A3 class remains and is disclosed |
| S3-6 rebase, squash, unverifiable record | Closed in text | `--merge` or `--squash`, `--match-head-commit`, `--subject`, `--body`; never `--rebase`, `--admin`, `--auto`; the body's content is listed. The body stays a record, not a control (O86 item 2) |
| S3-7 wording of the authorization | Closed | "to merge pull request N, adding the row with a stated ID ... for one merge by one command" |
| S3-8 standard and build-workflow | Partly closed | "acts in no role of the roles table", "a record, not a relay" are in the contract; the literal "owner action" is left to the activation row's note (C15) |
| S3-9 Sections 14 and 15 take effect at merge | Disclosed | O86 item (5) says so and labels the earlier-row check UNKNOWN; I did not grep either |
| S3-10 7(e) relied on code ownership | Closed | 7(e) now names the executor's search, the templates and the owner's review, and says code ownership is not enforced; A11 and A12 confirm "dormant today" |
| S3-11 small allow-list | Noted | O86 7(f); S5-15 |
| Security review 4 (partial) 1 erratum semantics | Open as judgment | S5-8 |
| Security review 4 (partial) 2 search conditional on tier; description editable | Partly closed | Every tier requires at least one independent pass (Tier C: "one independent pass"), so the search is always owed; the description gap stays (S5-5) |
| Security review 4 (partial) 3 app id, non-ledger files, length cap | Open for the activation row | Low; the ledger-only condition is the executor's self-check, and the check can enforce it too |
| Security review 4 (partial) 4 void row | Open | S5-3 |
| Security review 4 (partial) 5 Section 12 items | Open | S5-12 |
| Security review 4 (partial) 6 self-attested conditions | Disclosed | O86 7(c); S5-2 narrows the gap |
| Tier 2 review 4 (partial) 1 to 9 | 1: see above; 2: S5-13; 3, 4, 5, 7: activation-row matters, Low; 6: wording ("its own role" in the body means executor); 8: S3-9; 9: imprecise only | |
| Rounds 1 and 2 (F1 to F10, S2-1 to S2-11, T1, T2) | As the round 3 records state; nothing there reopens on this head | Round 3 security review Section "Status of every earlier finding" |

## 6. What held

- The diff is what the PR says: Governing Decisions only in `AGENTS.md` (+79/-18 lines), thirteen manifest sentences and one part hash, thirteen `FLOOR` entries replacing one, one `AGENTS_SHA256` pin equal to `sha256sum AGENTS.md`, one ledger row, 140 test lines, eight review records. The Agent Roles section's text is unchanged; only pins were added for it.
- Both validators and 287 tests pass on the exact head; `--write-manifest` is idempotent (test `test_manifest_generator_is_idempotent`).
- Every attack that edits a pinned sentence is refused, with or without the manifest edited to match (A1, A2, A9, A10).
- No agent can merge a ledger pull request before the owner merges an activation row (C13); the shared-account sentence and the O78 prohibition are inside the pinned activation sentence.
- The O86 row obeys the activation paragraph's own character rules and the ID order holds (A13).
- A ledger-only pull request starts `ci.yml` and `pr-governance.yml` only, both `permissions: contents: read`; it cannot carry a workflow or script change, which closes U1 for an agent-executed merge (C8).
- The added text contains no hidden character, no HTML, no secret-like string.

## 7. Could not check

- Whether the owner typed any of the messages the O86 row quotes (UNKNOWN; the row marks them as button text).
- Branch protection detail (`strict`, approvals, code-owner review): 403 for this identity; DOCUMENTED from the round 3 and 4 records, which read it with another identity on the same day.
- A real `gh pr merge` under the conditions, a `create_session` initial prompt's provenance marking, and GitHub's sanitizer behaviour for `hidden` (each a write, a harness internal, or a UI I cannot see).
- Whether any row O1 to O85 relied on a ledger row replacing a Section 14 or 15 authorization (S3-9; UNKNOWN; not grepped).
- The Linux 3.12 CI runner: I used Python 3.13 locally; the PR's own `Fast validations` run is green on this head.

## 8. Recommended next step

The Builder revises PR #690 for S5-1 (validator: refuse `<`, `~~` and a pinned sentence inside indented or quoted text, with tests), S5-2 and S5-4 (two clauses in the pinned sentences), and adds a note for S5-3, S5-5 to S5-12 to O86 item (7) as requirements on the activation row. Any byte change makes this record stale; a fresh Tier 2 review and security pass on the new head follow. If the owner prefers to merge draft 4 as is, the inert state is safe today and S5-2 to S5-4 must then go into the activation row before activation, with S5-1 fixed in a separate validator pull request first. The owner merges #690 by their own action; an agent must not merge it.

## Appendix: reproduction

All on scratch copies; nothing tracked was changed. `S` is the scratchpad.

```bash
cd /home/user/Veridex-Platform && git rev-parse HEAD                      # 319a76da458e032c9a0fa0d1c8a86a334f64953d
python3 scripts/check-agent-contract.py && python3 scripts/check-build-phase-adapters.py --strict
python3 -m pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py   # 287 passed, 1 skipped
mkdir -p $S/repo && git archive HEAD | tar -x -C $S/repo
python3 -I $S/attacks/run_attacks.py $S/repo        # A1 to A10 (A4b in $S/work2 by hand)
# A11, A12: append the evidence row to $S/wave6/docs/evidence/gate-ledger.md, then
python3 -I scripts/lint-wave6-network-deferral.py   # "O10 not active"
gh api repos/veridexaicom-source/Veridex-Platform/branches/main --jq '.protection'
gh api repos/veridexaicom-source/Veridex-Platform/commits/319a76da458e032c9a0fa0d1c8a86a334f64953d/check-runs --jq '.check_runs[]|{name,conclusion}'
gh api repos/veridexaicom-source/Veridex-Platform/pulls/690 --jq '{head:.head.sha,mergeable,mergeable_state}'
```
