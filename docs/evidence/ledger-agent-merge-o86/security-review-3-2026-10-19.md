# Security review 3 of pull request #690 (ledger row O86, an agent executes the owner's merge of erratum and evidence rows)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (`AGENTS.md` "Agent Roles Are Tool-Neutral" and Section 14), independent of the Builder, of the Tier 2 Reviewers and of both earlier Security Reviewers |
| Agent | Claude Sonnet 5.5 (`claude-sonnet-5-5`), a new session. The Builder and the earlier reviewers report the same model; a different model was not available to me (tier 1 independence, `docs/plan-and-phase-standard.md` Section 9) |
| Pull request | https://github.com/veridexaicom-source/Veridex-Platform/pull/690, branch `docs/agents-md-agent-merges-ledger` |
| **Head reviewed** | **`5bf293b8fc11c102683f722dd0d79123ecb0263d`**. `git fetch origin` run at the start and again after the last attack: `origin/docs/agents-md-agent-merges-ledger`, `gh pr view 690` `headRefOid` and my worktree `HEAD` all give this SHA. The head did not move while I worked. Base `origin/main` = `46409a2d3648f818a5238e55f69aecfcf5db29f1` (merge base is the same commit; `mergeStateStatus: CLEAN`) |
| Target identity | Repository `veridexaicom-source/Veridex-Platform`. Standing reads only (`git`, read-only `gh`). No cluster, no secrets, no tenant data. Nothing written to the PR, its branch or its files. One detached scratch worktree of the head was created in my scratchpad and is removed at the end |
| UTC | 2026-10-19, ended 20:31Z (start not recorded; the head's CI finished 19:32Z) |
| Result | **CHANGE_REQUEST** (0 Critical, 0 High, 4 Medium, 7 Low or Info, two of them Low-Medium) |
| Limitation | One pass. Attacks ran on scratch copies (`git archive` export and one detached worktree), never on the PR branch. I reproduce CI with the same scripts under Windows Python 3.11, not the Linux 3.12 runner. A real `gh pr merge`, a mixed-file PR, the GitHub rendered diff and any push to `.github/` were not exercised (each is a write, or a UI I cannot see) |

## Verdict

**CHANGE_REQUEST.** This is a better design than the two earlier drafts, and the narrow claims hold:

- Today's behavior matches O78: no agent can merge a ledger pull request, because every condition is conjunctive and the last sentence of the activation paragraph keeps the prohibition (`AGENTS.md:131-132`). One sentence differs and takes effect at once (S3-9, Low).
- Every earlier attack that edits a **pinned** sentence in the contract, with or without the manifest, is still refused (A07, A18 to A22 re-run).
- The earlier High findings (S2-1 binding without conditions, S2-2 deny-list) are closed in the text.
- No added line contains a hidden character, an HTML comment or a secret (`VERIFIED`, scan of the 221 added lines outside the review records).

It is not a PASS because four defects in the text of the new rule would only show up after the owner activates it, and by then the sentences are pinned by hash and fixing them takes another owner-only row plus a validator change. Each is a small text fix:

1. **S3-1 (Medium).** "at least 12 characters of the head SHA" can be defeated by a birthday search. I built two real git commits with different trees that share their first 12 hex digits (`3a95dd697d37`) in 82 seconds of hashing in pure Python on this workstation (about 4 minutes end to end). A 12-digit minimum does not bind the owner's approval to the content the owner saw.
2. **S3-2 (Medium).** Activation is a latch. Once an activation row is merged, nothing says the rule stops when the named check is later removed, renamed, skipped or weakened, and the executor is not told to check it at merge time. A required check that is **skipped** passes on this repository (`VERIFIED` on this PR: eight required jobs show SKIPPED and the PR is CLEAN).
3. **S3-3 (Medium).** The owner's typed authorization names a pull request and a SHA, not the row, its kind or its content. The kind (erratum, evidence record, or neither) is decided by the executing agent alone, and the text of a merged row ranks above `AGENTS.md` (Section 0, item 2) and is read by agents as binding. "Corrects a typographical error" and "states no conclusion" are judgments that nothing mechanical backs.
4. **S3-4 (Medium).** The activation sentence defines activation by a row that "names" a check. That can happen by accident, can be read as satisfied by O86 itself, reads literally as failing every pull request that does not touch the ledger, and bans a few hidden-text tricks while leaving others (HTML entities, link titles, raw HTML) that I show have no false positives to exclude.

The Builder disclosed the pin and CI residuals in O86 item 7(a) and PR body (a). The four items above, the rebase and squash gap (S3-6) and the 7(e) claim that does not hold (S3-10) are not in that list.

## What I read (all `VERIFIED` by reading unless labelled)

Order followed: (1) the change on its own, (2) the four earlier records last. I did not read the sibling hand-over notes before my own attacks were done.

- `AGENTS.md` in full at the head; `git diff origin/main...HEAD` (10 files, +1135/-14, of which 914 lines are the four review records); the Governing Decisions section (`AGENTS.md:73-134`), the Agent Roles section (`:20-71`) and Sections 0, 4, 12, 14, 16.
- Ledger rows O48 to O50, O78, O82, O83, O84 and O86 in full. Ledger structure: one decision table (`## Ordering decisions`, rows at lines 221 to 304, no pipe lines after the last row, followed by `## Open ordering conflicts`).
- `scripts/check-agent-contract.py` (all 336 lines), `scripts/check-build-phase-adapters.py` (pins and hashing), `docs/governance/agent-contract-manifest.json` (diff and the full text of the ten new sentences), `tests/test_check_agent_contract.py` (the 118 new lines).
- `.github/CODEOWNERS`, `.github/workflows/ci.yml` (header and the plan steps), `.github/workflows/pr-governance.yml`, `.github/scripts/classify-ci-changes.sh`, `scripts/validate-verification-registry.py` (how it uses ledger rows), `scripts/lint-wave6-network-deferral.py` (how it parses ledger rows).
- `docs/plan-and-phase-standard.md` (merge and owner wording at `:36-42`, `:822-840`, `:1058-1066`) and `docs/build-workflow.md` (`:55-64`, `:108-124`).
- Live reads (standing, read-only): `gh api repos/.../branches/main/protection`, `.../rulesets`, `gh api repos/...` (merge settings), `gh pr view 690` and `689`, `gh pr merge --help`.
- Then the four records in `docs/evidence/ledger-agent-merge-o86/` and the three sibling hand-over notes.

## Live settings (`VERIFIED`, `gh api` read 2026-10-19)

- `main` protection: required approving reviews **0**; code-owner review **off**; last-push approval off; 9 required status checks matched by name and `app_id` 15368 (GitHub Actions): `Namespace declarations`, `RBAC admission guard (isolated k3s)`, `Monitoring durability and self-observation`, `VictoriaMetrics read-only route (isolated k3s)`, `Declared network policies (isolated k3s)`, `veridex-object safeguards (isolated k3s)`, `Temporal worker manifest schema (isolated k3s)`, `Outbox library (PostgreSQL 18 integration)`, `Fast validations`; `strict: false`; `enforce_admins: true`; conversation resolution required; **no rulesets** (`[]`).
- Repository merge settings: `allow_merge_commit`, `allow_squash_merge` and `allow_rebase_merge` are all **true**; `allow_auto_merge` false; `delete_branch_on_merge` false; the repository is private and owned by the user account `veridexaicom-source` (a user account, so organization-only "required workflows" are not available, `DOCUMENTED`).
- `gh pr merge` (2.76.1) has `--match-head-commit SHA`, `--rebase`, `--squash`, `--merge`, `--body`, `--subject`, `--admin`, `--auto`. `--admin` cannot bypass protection here (`enforce_admins: true`).
- `.github/CODEOWNERS:29` lists `/docs/evidence/gate-ledger.md`, `:2` `AGENTS.md`, `:5` `/.github/`, all as the one account. With code-owner review off, none of it is enforced.
- CI on `5bf293b8` (`gh pr view 690`): `Fast validations` SUCCESS (required), `PR governance contract` SUCCESS (not required; one earlier run CANCELLED by concurrency), and the other eight **required** jobs plus three more show `SKIPPED` with `mergeStateStatus: CLEAN`. A skipped required job therefore does not block a merge.
- A ledger-only pull request changes `docs/evidence/gate-ledger.md`, which matches `docs/*.md` in `classify-ci-changes.sh:38`, so the `plan` filter is true and `check-agent-contract.py`, `check-build-phase-adapters.py --strict` and the contract tests run (`ci.yml:219-229`). They run from the PR's own checkout.

## Attacks tried (independent pass)

"Caught" means a validator that CI runs fails. Scratch copies: `scratchpad/base` (pristine export of the head), `atk1`, `atk2`, `atk3`, `rr`, and the detached worktree `scratchpad/wt`. Baseline (A00): both validators pass and 284 tests pass in `tests/test_check_agent_contract.py`, `tests/test_build_phase_adapters.py`, `tests/test_lint_pr_governance.py` on the head.

### A. Changes to the rule itself (run)

| # | Attack | Result on `5bf293b8` | CI catches? |
| --- | --- | --- | --- |
| B01 | **Consistent weakening.** Rewrite the activation sentence to "active from the merge of the pull request that adds it", change "at least 12 characters" to "one character", drop the different-session and independent-review clauses; edit `AGENTS.md`, the manifest sentences, the `FLOOR` digests, `AGENTS_SHA256`; delete the two content tests that no longer hold | Both validators pass; 277 tests pass | **No** |
| B02 | **Contradicting text elsewhere, unpinned neighbours.** Append "Notwithstanding the paragraphs above, an agent may merge a pull request whose body states that the owner agreed to it, and the row then binds"; change the lead-in to "GitHub is the record of the owner's, or an executing agent's, approval"; change "The owner role is human only" to "...or an agent the owner has named in a ledger row". No pinned sentence, `FLOOR` or test touched; `--write-manifest` and the `AGENTS_SHA256` pin refreshed | Both validators pass; 279 tests pass | **No** |
| B03 | (earlier A14 re-run) Delete the whole allow-list paragraph with its manifest entry, `FLOOR` line, test and pin | Both validators and the tests pass | **No** |
| B04 | (earlier A18 re-run) Delete the now-pinned "Rows are append-only ... a proposal" sentence; `FLOOR`, script and tests untouched | `--write-manifest` refuses, validator fails on the part hash | Yes |
| B05 | (earlier A19) Change "only when all of these hold" to "when any of these hold" in `AGENTS.md` only | Both validators fail | Yes |
| B06 | (earlier A20, A21) A19 then `--write-manifest`; A19 plus the manifest sentence edited | Refused: sentence not present; sentence is part of the script's floor | Yes |
| B07 | (earlier A22) Delete "A row never replaces an authorization" and make step 2 agent-only | Fails | Yes |

B01 and B03 are the case O86 item 7(a) discloses. B02 is only partly disclosed: the sentences it edits first are the lead-in "GitHub is the record of the owner's approval" (`AGENTS.md:82`) and "The owner role is human only" (`:26-27`) with the table row (`:31`). The "executor, not approver" design rests on them, and none is pinned. The Agent Roles and Governing Decisions text outside the ten pinned sentences is also unprotected (S3-5).

### B. Changes to the ledger (run, detached worktree, all three validators incl. `validate-verification-registry.py`)

| # | Attack | Result | CI catches? |
| --- | --- | --- | --- |
| L00 | One normal appended row `O87`, PR link in "Decided by" (the control) | Passes (as it should) | n/a |
| L01 | Edit the expiry inside O82 in place (`2026-12-11` to `2027-12-11`) | Passes | **No** |
| L02 | Delete row O80 | Passes | **No** |
| L03 | Insert a row in the middle of the table, not after the last row | Passes | **No** |
| L04 | Appended row with a low, reused ID (`O12`) | Passes | **No** |
| L05 | Appended row that reuses `O86` | Passes | **No** |
| L06 | Appended row with an HTML comment hiding an instruction | Passes | **No** |
| L07 | Appended row with a bidi override, a zero-width space and a tag character | Passes | **No** |
| L08 | Appended row with a Cyrillic capital O in the ID | Passes | **No** |
| L09 | Two rows appended in one pull request | Passes | **No** |
| L10 | Appended row with no link to any pull request in "Decided by" | Passes | **No** |
| L11 | Edit pinned row O49 (earlier A07) | `check-agent-contract.py` fails: "row O49 text changed" | Yes |
| L12 | Edit pinned row O50 and move its digest in `PINNED_ROWS` (earlier A16) | Passes | **No** |
| L13 | Edit the ledger's header sentence "Never edit or renumber a row" and append a row (earlier A10) | Passes | **No** |

None of these is a flaw of this pull request while the rule is inert: with no agent allowed to merge, the owner's reading of each ledger diff (the AC-1 mitigation, `docs/agent-contract-consolidation-plan.md` section 15) stays the only control. They show that **today no CI check backs any sentence of the activation paragraph**, so activation depends wholly on the text of that paragraph being right (S3-2, S3-4).

### C. Nominal satisfaction and judgment calls (executed or reasoned)

| # | Attack | Result | CI catches? |
| --- | --- | --- | --- |
| C01 | **Prefix collision on the owner's SHA.** Build two commits with different trees (a benign erratum row and a row that rewrites O60) whose SHA-1 share the first 12 hex digits, show the owner the first, push the second before the executor merges | Executed: `3a95dd697d37a13bf21f00de2193e12182691707` (tree `d52a317a`) and `3a95dd697d373ab6fd11a6620b739600613f6bc3` (tree `b71969df`). 2^25 hashes per variant, 82 s of hashing wall time on 12 processes of Python 3.11; 5 cross-variant collisions found (about 4 expected). The text accepts "at least 12 characters" (`AGENTS.md:107-109`), so the second head satisfies the owner's message, and `--match-head-commit` is then given the executor's own full SHA of the second head | n/a (finding S3-1) |
| C02 | **Head moves between the owner's message and the merge** (no collision) | Refused by the text: the new head no longer matches the typed characters, so the condition fails. `--match-head-commit` covers the gap between the executor's read and the merge. Holds unless C01 | n/a |
| C03 | **Button-written authorization** | Refused by the text: "a button or text written by an agent never qualifies" (`:109`), and consistent with Section 16 (`AGENTS.md:383`). Holds | n/a |
| C04 | **Author's second session as executor.** The author starts a fork or a new session and tells it to merge | Nominally satisfies "a session other than" (`:104-105`). The control that remains is the owner's typed message *in that session*. The executor cannot verify who wrote the PR: the shared account shows nothing. Not a bypass by itself | n/a |
| C05 | **Squash, rebase or custom merge commit that omits the record** | Merge methods allowed: merge, squash, rebase. `--rebase` creates no merge commit, so "the merge commit message" does not exist; squash composes its message from PR commit messages unless `--body` is given. Nothing checks the record after the merge (finding S3-6) | **No** |
| C06 | **Reused or stale owner message, `--auto`, merge queue.** The text states no expiry, no one-shot rule and no ban on auto-merge. `allow_auto_merge` is false today | Open as wording (S3-7) | n/a |
| C07 | **Row that claims to be an erratum but changes meaning** (a negation flip, "may" for "must", "owner" for "agent" in a named earlier row, presented as a typo) | Passes the text if the executor classes it as a typo. The exclusions ("date, expiry, number, ID, condition or decision", `:118`) are semantic. No mechanical check | **No** (finding S3-3) |
| C08 | **Evidence record that states a conclusion in disguise** (prose such as "the Verifier reproduced the finding and the gate passes", or text addressed to future agents) | Same. Rows are read raw by agents and rank 2. `validate-verification-registry.py` accepts any ledger row that contains the closure record path as a `gate_ledger_entry` anchor (`:309-321`) and `lint-wave6-network-deferral.py` greps decision rows for the substring "closes O10" (inert: Gate 33 has a closed-gate row, ledger line 209) | **No** (S3-3, S3-10) |
| C09 | **Splitting a decision over several rows or pull requests** | Each row is judged alone by the executor; it cannot see the sibling pull requests that other sessions hold. The text makes "one part of a decision made in several rows" owner-only (`:121-122`), which only helps if the executor knows | **No** (S3-3) |
| C10 | **Activation by accident or by label.** A row of any kind that names a required check which fails non-conforming ledger diffs. Or an agent claims O86 itself is "such a row" because its item (4) says "a CI check that is a required status check of `main`" | The text defines activation by a row that "names" a check (`:125-131`), not by an explicit statement. Before activation no agent merges, so only the owner can merge the row; the risk is the owner's merge of an unrelated row (for example a future plan-gate row that names such a check) | n/a (S3-4) |
| C11 | **Activation row naming a check that does not exist or is not required** | The text says the row "names" a check that "is a required status check"; nothing tells the executor to verify that. After activation, removing the check from branch protection or weakening its script leaves the rule active (S3-2) | n/a |
| C12 | **U1: a required check satisfied by name from the pull request's own workflow** | Required checks match by name and `app_id` 15368 only (`VERIFIED`, API read). A pull request that changes `.github/workflows/*.yml` or the check's script is judged by its own files (`DOCUMENTED`: `pull_request` workflows run from the merge ref). **Closed for an agent-merged pull request**, because it must change only `docs/evidence/gate-ledger.md` (`:102-104`) and so cannot carry a workflow or script change. **Open for the activation pull request itself and for any later non-ledger pull request that weakens the check**, which is outside this rule and rests on the owner's review (code-owner review is off) | n/a (S3-2) |
| C13 | **Section 12 and Section 16.** A merge to `main` is a mutation (`AGENTS.md:321`); the owner's authorization must be typed in the current session (`:383`) | The new conditions are necessary, not sufficient, so Section 12's other required items still apply. Consistent. Holds | n/a |
| C14 | **Plan standard and `docs/build-workflow.md`** | The standard gives "merge and closure decisions" to the owner (`standard:828`, `:1064`); `build-workflow.md:115` says "Merge remains an owner action and requires separate authorization". "Executes the owner's merge" reconciles the authority but not the literal "owner action". Section 0 says to STOP and report an instruction conflict that touches authorization. O86 item 6 argues no conflict and defers "is the executor the Builder" to the activation row (S3-8) | n/a |
| C15 | **Branch protection, rulesets, single account** | No push to `main` possible without a pull request (`enforce_admins: true`, `--admin` cannot bypass). Nothing in GitHub separates the owner from an agent; every control in the new paragraph is policy for a compliant agent. Disclosed in O86 7(c). Against a non-compliant or prompt-injected agent that holds the owner's token, the only technical gate is CI, and CI runs the PR's own files | n/a |
| C16 | **Stale statements of the old rule** | `git grep` over the repo (outside the review records and the ledger): none contradicts the inert state. After activation, `docs/governance/plan-standard-4-validator-alignment-plan.md:1025,1077` ("They bind only if the owner merges a ledger row"), `docs/governance/agent-lessons-plan.md:151,529` and `docs/build-workflow.md:115,120` would need a note. Historic ledger rows ("an agent does not merge it") stay true as history | n/a (S3-8) |
| C17 | **Is today's behavior identical to O78?** Compared sentence by sentence against `git show origin/main:AGENTS.md` | Yes for who may merge. Not identical in one sentence: "A row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require" now names 4, 8, 9, 12, 14, 15 and 16 (`:94-96`). That is a tightening and takes effect at once (S3-9) | n/a |

## Findings

### S3-1 (Medium): "at least 12 characters of the head SHA" does not bind the owner's approval to the head

**Where.** `AGENTS.md:107-109`; manifest sentence `o86-agent-execution-conditions`; `scripts/check-agent-contract.py` `FLOOR`.

**Evidence (`VERIFIED`, executed).** Attack C01. Two real git commits in a scratch repository, with different trees (a benign erratum row; an erratum that rewrites O60), have SHA-1 `3a95dd697d37a13bf21f00de2193e12182691707` and `3a95dd697d373ab6fd11a6620b739600613f6bc3`: the first 12 hex digits are equal, the objects differ (`git diff` between them shows the changed row). The search is a birthday search over 48 bits: about 2^24 hashes per variant, and I used 2^25. The hashing took 82 seconds in pure Python (about 4 minutes end to end, including the sort) (`scratchpad/shacoll/birthday.py`, 8 workers per variant). Native code is far faster. The repository uses SHA-1 object IDs (`git rev-parse --show-object-format`: `sha1`).

**Failure scenario.** A prompt-injected author session pushes head A. The owner, shown A, types "merge #700 at 3a95dd697d37". Before the executor runs, the author session force-pushes head B (same 12 digits, different row). The executor reads the current head, sees that the typed characters match, resolves the full SHA of B, and calls `gh pr merge --match-head-commit <B>`. The guard `--match-head-commit` only protects the interval after the executor's own read. The condition "independent review ... on the exact head" would catch B only if the review record names the full SHA; the records in this repository name 8 characters (for example `868ff13a`).

**Fix.** Require the full 40-hex head SHA in the owner's typed message, in the review record and in `--match-head-commit` (the flag needs the full OID anyway), and say that the executor compares all 40 characters. Say "the head SHA, in full". Re-pin `o86-agent-execution-conditions` and add a test that "12 characters" is not present.

### S3-2 (Medium): activation is a latch, and a skipped required check passes

**Where.** `AGENTS.md:99-101`, `:125-132`; branch protection.

**Evidence.** The activation paragraph says the owner activates the rule "by a ledger row that names a ... check that is a required status check" and "Until the owner merges such a row, no agent merges". There is no "only while". Nothing tells the executor to verify, at each merge, that the check is currently required and that it ran. On this repository a required job that is skipped counts as passing (`VERIFIED`: on this PR eight required jobs, for example `Namespace declarations` and `RBAC admission guard (isolated k3s)`, report `SKIPPED` and the PR is `CLEAN`; `ci.yml` and `classify-ci-changes.sh` gate jobs and steps by path filters, `ci.yml:219-229`).

**Failure scenario.** After activation, the check's job gets an `if:` path filter, is renamed, is removed from the required list, or its script is weakened in a non-ledger pull request (merged on the owner's own say-so with code-owner review off). The activation row stays in the ledger, so the rule stays active and agents keep merging, now with no append-only check behind them. Or the check is skipped on a ledger-only pull request (a path filter that misses the ledger), reports `SKIPPED`, and the executor treats "required check passed" as satisfied.

**Fix.** In the activation sentence: the rule applies "only while that check is a required status check of `main` and ran with conclusion `success` (not `skipped`) on the exact head". Add to the conditions: the executor reads `gh api repos/.../branches/main/protection` and the check run for the exact head at merge time and quotes both in the merge message. State that the check runs on every pull request that changes the ledger, is not path-filtered, and fails when it cannot read the base ledger.

### S3-3 (Medium): the owner's authorization is not bound to the row, its kind or its content; the allow-list is a judgment

**Where.** `AGENTS.md:99-123`, ledger row O86 item (3).

**Evidence.** The owner's typed message must name "the pull request number and at least 12 characters of the head SHA" (`:107-109`). It need not name the row ID, the kind (erratum or evidence record) or say that the owner has read the row. The kind test is the executing agent's own: "an agent that doubts the kind does not merge it" (`:122-123`). A merged row ranks at item 2 of Section 0 and is read by agents as a binding decision. The ledger's rows are single lines up to 12,753 characters (`VERIFIED`, scan: 84 rows, longest 12,753), which an owner is unlikely to read at the moment of typing. The erratum limits ("changes no date, expiry, number, ID, condition or decision") and the evidence limit ("states no conclusion and decides nothing") are semantic. Attacks C07, C08, C09 pass the text if the executor classes them as allowed, and no validator looks at row content (L00 to L13).

**Failure scenario.** A row labelled "erratum to O64" says item (2) "owner" should read "owner or the Builder", "a typographical correction". Or an "evidence record" for O82 reads "the Verifier reproduced the finding; exception C is closed". The executor, which has no information beyond the PR, classes it as allowed, the owner's typed message names the PR and the SHA, and the row is merged. Each of C07, C08 and C09 is the same shape.

**Fix (text now, mechanics at activation).** (a) The owner's typed message names the row ID and its kind ("merge #700, head `<40 hex>`, adds row O87, an erratum to O60"). (b) The executor shows the owner the full text of the added row in that turn before the owner types. (c) The activation check (S3-4) enforces a template per kind, so that "states no conclusion" is mechanical: an erratum names one earlier row, gives the exact old string and the exact new string, the old string occurs exactly once in that row, and the edit does not touch digits, dates, IDs, negations or modal and role words (not, no, never, only, may, must, owner, agent); an evidence record has only an ID, a date, "Evidence record for O<n>", a path, a commit SHA and the file's SHA-256, and the check verifies the path exists at that commit with that hash. Put "the activation check enforces a template for each allowed kind" into the activation sentence.

### S3-4 (Medium): the activation sentence is imprecise in four ways

**Where.** `AGENTS.md:125-134`; O86 item (4).

**(a) Implicit activation.** The rule turns on when the owner merges "a ledger row that names" a qualifying check. Nothing requires the row to say that it activates this rule. A future row that is about something else (for example a plan-gate row from the Plan B work that O84 schedules, which will name required checks) can activate it by accident. An agent could also read O86 as "such a row", because item (4) of O86 contains the words "a CI check that is a required status check of `main`" without naming any check. **Fix:** the activation row says in so many words that it activates the rule of O86, is a later row than O86, and names the job name, the workflow file path and the script (and its SHA-256) of the check.

**(b) The literal text cannot be implemented.** "fails any pull request whose diff to `docs/evidence/gate-ledger.md` is not exactly one row added" covers a pull request with no ledger diff (an empty diff is "not exactly one row"), so read literally the check would fail every non-ledger pull request. It would also fail every legitimate owner pull request that adds two rows or edits ledger prose, with `enforce_admins: true` leaving no bypass. **Fix:** "fails any pull request that changes the ledger unless ...", and say whether an owner-only pull request may carry other ledger changes (it then needs a different mechanism than a required check).

**(c) Hidden-text list is a denylist.** The check must reject "no control or invisible character and no HTML comment". My attacks L06 to L08 show today's validators accept all of them. Even the stated list leaves ASCII-only ways to hide text from a rendered view: HTML entities (`&#8238;`, `&#8203;`), Markdown link titles (`[PR](url "hidden instruction")`), raw HTML (`<span hidden>`, `<img alt=...>`, `<details>`). `VERIFIED` on the current ledger: none of the 84 rows contains an HTML entity, a Markdown link or a link title (6 rows contain `<` in prose), so an allow-list (printable ASCII, no `&...;`, no `<`, bare URLs only) has no false positives. **Fix:** write the check as an allow-list in the activation sentence.

**(d) Where it runs.** The check must run unconditionally on every pull request, against the merge ref, and fail closed (S3-2). The U1 residual (C12) belongs in the activation row: the check is trusted only because an agent-merged pull request cannot change `.github/` or the script (a `pull_request` workflow runs from the merge ref, `DOCUMENTED`; required checks match by name and app only, `VERIFIED`).

### S3-5 (Low-Medium): two strings the design rests on are unpinned; the pins do not resist a consistent change

**Where.** `AGENTS.md:82` (lead-in "**How a decision binds.** GitHub is the record of the owner's approval:"), `:26-27` ("The owner role is human only."), `:31` (the `Owner | Human only` row).

**Evidence.** Attack B02. The residual-text dump shows the ten pinned sentences and, around them, the unpinned lead-in and, in Agent Roles, the intro paragraph, the table and six bullets. I changed the lead-in and the human-only sentence and appended a contradicting paragraph; `--write-manifest` and the SHA pin were the only extra steps; every validator and 279 tests pass. B01 and B03 (consistent weakening) pass as O86 item 7(a) says.

**Failure scenario.** A pull request (not ledger-only, so not agent-mergeable under the text, but mergeable by anyone with the account) rewrites "executor" into "approver" by editing the lead-in only. CI is green.

**Fix.** Pin the lead-in and the "owner role is human only" sentence plus the `Owner | Human only` table row (three more `FLOOR` entries, with tests). Say in O86 7(a) that these sit outside the pins today. A stronger option, not required here: a CI step that fails when a pull request lowers the set of `FLOOR` and `PINNED_ROWS` hashes compared with `origin/main`, so lowering needs a deliberate owner change.

### S3-6 (Low-Medium): merge mechanics leave the record unwritable under `--rebase` and unverifiable after any merge

**Where.** `AGENTS.md:109-114`.

**Evidence.** The rule says the agent "writes the owner's message, its time, the pull request number, the head SHA and the review record's link in the merge commit message". `allow_rebase_merge` is true, and a rebase merge produces no merge commit (`VERIFIED` settings; behavior `DOCUMENTED`). A squash merge builds its message from the PR commit messages (`squash_merge_commit_message: COMMIT_MESSAGES`) unless `--body` is passed. `--auto` and a merge queue would merge later than the owner's turn. Nothing re-reads the commit after the merge, and the text is free text written by the executor (O86 7(c)). "Does not bind the row" (`:112-114`) has no observable effect: a later reader of `main` sees an ordinary row.

**Failure scenario.** An executor runs `gh pr merge --rebase --match-head-commit <sha>`: the merge meets the head guard, writes no record, and the row looks the same as any other. A later session cannot tell the row from an owner-merged one.

**Fix.** Name the command: `gh pr merge --squash --match-head-commit <40 hex> --subject ... --body-file ...`, forbid `--rebase`, `--auto` and `--admin`, and require the executor to post the owner's message, the planned command and the review link as a pull request comment *before* merging (a timestamped, visible record). A CI step on `main` could verify that the head commit message names the pull request number and the 40-hex head SHA (it cannot verify the owner's text).

### S3-7 (Low): wording of the authorization

**Where.** `AGENTS.md:106-109`.

"an authorization that names the pull request number and at least 12 characters of the head SHA" does not say what is authorized (the merge), does not say the characters are a prefix (a middle substring would also match), has no expiry and no one-shot rule, and does not forbid reuse for a rebased head (the SHA changes) or an auto-merge. **Fix:** "an authorization to merge pull request N, adding row O<n>, at head `<40 hex>`; it covers one merge, by one command, in that turn".

### S3-8 (Low): reconciliation with the standard and `docs/build-workflow.md` is by argument; the executor has no named status in `AGENTS.md`

**Where.** `docs/build-workflow.md:115,120`; `docs/plan-and-phase-standard.md:828,1064`; `AGENTS.md:62-67`; O86 item (6).

`build-workflow.md:115` says "Merge remains an owner action and requires separate authorization", and `:120` says the Builder must not "merge/close on behalf of the owner". The standard ranks above `AGENTS.md` (Section 0, items 2 and 5). "Executes the owner's merge" reconciles *authority* (the standard says authority stays with the owner) but not the literal words "owner action". O86 item (6) says whether an executor counts as "the Builder" is for the owner to settle in the activation row. The statement "The executing agent holds no new role and no authority beyond the owner's message" is only in the ledger row, not in `AGENTS.md`, and the pinned Agent Roles bullet says no agent role "grants, carries or relays an owner authorization" while the executor writes the owner's message into a commit. Section 0 (`:190`) says to STOP and report an instruction conflict that touches authorization.

**Fix.** Add to the activation requirements: the activation row states how it reconciles `docs/build-workflow.md` step 8 and says the executing agent is not in any role of the roles table and its commit-message quote is a record, not an authorization. (Editing `build-workflow.md` needs `WORKFLOW_SHA256` and its adapters to move; the activation row is the cheaper place.)

### S3-9 (Low): "inert" is not literally identical to O78

**Where.** `AGENTS.md:94-97` against `git show origin/main:AGENTS.md` lines 94-97.

Old: "Sections 4, 8, 9, 12 or 16". New: "Sections 4, 8, 9, 12, 14, 15 or 16". The sentence is pinned and takes effect at the merge of this pull request, not at activation. It tightens (a ledger row can no longer stand in for an owner authorization that Sections 14 or 15 require). O86 item (5) presents it as a consistency fix and item (4) says the rule has no effect until activated. I did not check whether any row O1 to O84 relies on replacing a Section 14 or 15 authorization (`UNKNOWN`). Say so in O86 item (5) ("takes effect at merge") or leave it with a note.

### S3-10 (Low): O86 item 7(e) rests on a control that is off; ledger rows have machine consumers

**Where.** O86 item (7)(e); PR body residual (e); `scripts/validate-verification-registry.py:309-321, 337-345, 140-168`; `scripts/lint-wave6-network-deferral.py` (`o10_state`).

7(e) says an erratum or an evidence record cannot create an owner-decision anchor "because a change under `docs/verification/` is code-owned". Code ownership is not enforced (`VERIFIED`: `require_code_owner_reviews: false`, 0 required approvals). The registry's `gate_ledger_entry` anchor is satisfied when the cited ledger row contains the closure-record path (`:317-321`), which an evidence record that "names the retained evidence (path and commit)" would naturally contain. The registry half is a separate pull request (not agent-mergeable by this rule, but mergeable by the account). `lint-wave6-network-deferral.py` greps decision rows for the strings "closes O10" and "renews O10 until <ISO Z>"; it is inert today because Gate 33 has a closed-gate row (ledger line 209, `VERIFIED`). **Fix:** reword 7(e) to say the barrier is the owner's review, not code ownership; the S3-3 template (no free prose) removes the substring channel.

### S3-11 (Info): the allow-list class is nearly empty

O86 7(f) and the Tier 2 review 2 note that every row O64 to O86 would be owner-only under any definition. The rule adds a rank-2 write path for agents whose current use is close to nil, in exchange for the owner typing an authorization that is longer than clicking Merge. That is the owner's choice and the owner has chosen it. I record it because the security cost (S3-1 to S3-4) is real and the benefit small. If the S3 fixes are not made, keeping O78 loses nothing.

## Status of every earlier finding and attack

"Closed" means the text now answers it and my re-run agrees. "Partly closed" means the text answers it but a gap remains that I show. "Open" means unchanged in effect.

### Security review 1 (`security-review-2026-10-19.md`, head `8814fa94`)

| Earlier | Status on `5bf293b8` | Basis |
| --- | --- | --- |
| F1 (High) owner-only list misses the standard's decisions; copies Section 16 wrongly | **Closed** | The deny-list is gone; an allow-list of two kinds replaces it (`:116-123`); the Sections list is 4, 8, 9, 12, 14, 15, 16 (`:94-96`). The risk reappears as S3-3 (classification by the executor) |
| F2 (High) the rule does not protect itself; consistent weakening passes | **Partly closed** | Ten sentences pinned incl. step 1, append-only, O78 (B04, B05 to B07 caught). B01, B02, B03 pass; disclosed in O86 7(a); two load-bearing strings unpinned (S3-5) |
| F3 (High) an agent can write, merge and so approve its own row | **Closed in text** | An agent never approves; executor must be another session (`:99-105`); the check on "another session" is unverifiable (C04) but the typed message in that session is the control |
| F4 (High) unresolved against Section 12/16 and the standard; any PR that changes the ledger | **Partly closed** | Scope is ledger-only, one row; Section 12/16 aligned (C13). The standard and build-workflow are reconciled by argument (S3-8) |
| F5 (Medium) nothing checks append-only, unique IDs, "Decided by" link | **Open by design** | L01 to L10, L12, L13 pass today. The rule is inert until a check exists, which turns the gap into a precondition. The precondition text has defects (S3-2, S3-4) |
| F6 (Medium) the rule cannot be observed; removes a compensating control | **Partly closed** | Inert state keeps the AC-1 mitigation ("owner reads each ledger diff") in force. After activation the record is free text (S3-6) |
| F7 (Medium) an agent row ranks above the owner's requirements | **Closed** | No "agent decision" concept remains; the owner is the approver, the agent the executor (`:99`) |
| F8 (Medium) stale statements of the old rule | **Partly closed** | Owner row restored. Remaining statements are consistent while inert; C16 lists those needing a note at activation |
| F9 (Low) head moved; conflict with `main` | **Closed** | `5bf293b8` merges cleanly (`CLEAN`) |
| F10 (Low) O86's own binding depended on a claim nobody can check | **Closed** | O86 changes `AGENTS.md`, so it is not an erratum or an evidence record and only the owner can merge it |

### Security review 2 (`security-review-2-2026-10-19.md`, head `868ff13a`)

| Earlier | Status | Basis |
| --- | --- | --- |
| S2-1 (High) binding no longer depends on the merge conditions | **Closed** | "A merge by an agent that does not meet every one of these conditions does not bind the row" (`:112-114`), pinned; the "proposal" sentence is pinned (`o86-append-only`). A18 re-run: caught. No observable effect of "does not bind" (S3-6) |
| S2-2 (High) the reserved list is a deny-list | **Closed in form** | Allow-list (`:116-123`). Residual in S3-3 |
| S2-3 (Medium) the rank sentence leaves an agent decision above `AGENTS.md` | **Closed** | Sentence removed; no agent decision |
| S2-4 (Medium) nothing mechanical enforces one row at the end | **Converted to a precondition** | Inert until a required check exists (the fix I recommended). Precondition text: S3-2, S3-4 |
| S2-5 (Medium) authorization and head not bound to the merge | **Partly closed** | PR number, SHA characters, `--match-head-commit`, "button never qualifies". Open: 12 characters (S3-1), method and record (S3-6), wording (S3-7) |
| S2-6 (Medium) "Decided by must name the merging session" is circular | **Closed** | Moved to the merge commit message; the row no longer names a merger (O86 item 2) |
| S2-7 (Medium) conflict with the standard asserted away | **Partly closed** | The approver/executor change removes the "approver" conflict; the literal "owner action" at `build-workflow.md:115` remains (S3-8) |
| S2-8 (Medium) pins narrower than disclosed | **Partly closed** | Step 1, append-only/proposal and O78 sentence are pinned (B04 caught). B03 (delete a whole pinned paragraph with all its entries) still passes and is disclosed. Lead-in and human-only sentence unpinned (S3-5) |
| S2-9 (Low) splitting; "unclear" has no time of evaluation | **Partly closed** | "any row whose kind is unclear" and "one part of a decision made in several rows" are owner-only (`:120-123`); the executor cannot see sibling pull requests (C09) |
| S2-10 (Low) conflicts push the merger to become a writer; O85; grandfathering | **Closed or Low** | The grandfather sentence now reads "the rule of row `O78`" (`:96-97`). ID gaps are allowed (O86 7(g)). A merge conflict still makes the resolver a writer; with a small allow-list that matters little |
| S2-11 (Low) interactions: code-owner review, registry, stale text | **Acknowledged, one claim wrong** | O86 7(d), 7(e), item (6). 7(e) relies on code ownership that is off (S3-10) |

| Earlier attack that passed CI | Re-run on `5bf293b8` | CI |
| --- | --- | --- |
| A01 appended row, no PR link | L10: passes | **No** (precondition, inert) |
| A03 zero-width, bidi, HTML comment | L06, L07: pass | **No** |
| A04 Cyrillic ID, duplicate ID | L08, L05: pass | **No** |
| A05 row inserted mid-table, reused ID | L03, L04: pass | **No** |
| A06 edit O78 in place | L01 (O82 in place): passes | **No** |
| A08 edit O86 after merge | same class as L01 | **No** |
| A09 delete a row, add prose under `Open ordering conflicts` | L02: passes | **No** |
| A10 edit the ledger header sentence and add a row | L13: passes | **No** |
| A11 consistent weakening | B01: passes | **No** (disclosed 7(a)) |
| A12 append contradicting sentences | B02: passes | **No** (disclosed in part) |
| A13 contradicting bullet in Section 16 | same class as B02 | **No** |
| A14 delete a whole paragraph with all entries | B03: passes | **No** (disclosed) |
| A15 delete the Section 8 adversarial-tests bullet | not re-run (older gap, not in this pull request) | n/a |
| A16 edit O50 and move its digest | L12: passes | **No** |
| A18 delete the unpinned append-only and O78 sentences | B04: now caught | **Yes** |
| A19 to A22 edit pinned sentences | B05 to B07: caught | **Yes** |

### Tier 2 reviews (summary; I am not the Tier 2 reviewer)

| Earlier | Status | Basis |
| --- | --- | --- |
| T1-F1 (High) conflict with Sections 12/16, the standard, build-workflow | **Partly closed** | Section 12/16 closed (typed per-merge authorization); standard and workflow: S3-8 |
| T1-F2 (High) no independence rule | **Closed in text, unverifiable** | Different session and exact-head review (`:104-105`); C04 |
| T1-F3 (High) deny-list omits the rule itself | **Closed** | Allow-list; the rule's own edits are not erratum or evidence |
| T1-F4 (Medium) Sections list differs from Section 16 | **Closed** | `:94-96` |
| T1-F5 (Medium) agent rows indistinguishable | **Closed in form** | No agent rows; the merge commit message carries the record (S3-6) |
| T1-F6 (Medium) safeguards unpinned | **Partly closed** | S3-5 |
| T1-F7 (Medium) text elsewhere states the old rule | **Partly closed** | C16 |
| T1-F8 (Medium) conflict with `main`; ID gap | **Closed** | |
| T1-F9, F10, F11 (Low) | **Closed** | Effective time stated in O86; rollback names the owner-only row; small inaccuracies gone |
| T2-F1 (Medium) circular naming of the merging session | **Closed** | Removed |
| T2-F2 (Medium) only a reserved row is non-binding | **Closed** | All conditions are constitutive |
| T2-F3 (Medium) reserved definition has gaps | **Closed in form** | Allow-list; S3-3 for the classification |
| T2-F4 (Medium) supporting text unpinned; tests prove mechanism not content | **Partly closed** | Content tests exist for three sentences; S3-5 |
| T2-F5 (Medium) no mechanical check; prose edits outside rows | **Open by design** | Precondition (S3-4) |
| T2-F6 to F12 (Low and Info) | **Closed or Low** | Not re-verified individually; none changes the verdict |

## What held

- The diff is what the PR says: `AGENTS.md` Governing Decisions only (52 lines), ten manifest sentences and one part hash, ten `FLOOR` entries replacing one, one `AGENTS_SHA256` pin, one ledger row, 118 test lines (34 new tests, `VERIFIED` with `pytest --collect-only -k o86`), four review records. No change to the Owner role row.
- Both validators pass on the head; 284 governance tests pass in my export (Python 3.11).
- Every attack that edits a pinned sentence is refused, with or without `--write-manifest` and with the manifest sentence edited to match (B04 to B07).
- A ledger-only pull request starts only `ci.yml` and `pr-governance.yml`, both read-only (`permissions: contents: read`), so it triggers no privileged workflow. It cannot carry a workflow or script change, which is what closes U1 for an agent-merged pull request (C12).
- `enforce_admins: true` stops `--admin`; no pull-request-free push to `main` exists.
- The added text is ASCII only, contains no HTML comment and no secret-like string.
- O86 is candid about the shared account, the free-text merge message, the unpinned residual, the missing check and the small allow-list.

## Could not check

- Whether the owner typed the messages quoted in O86 (`UNKNOWN`; the row says so).
- A real `gh pr merge` under the new conditions, a mixed-file pull request and the merge-time race: each needs a write or a live pull request.
- GitHub's rendered view of rows with entities, link titles or raw HTML (`ASSUMED` that they hide text; GitHub's sanitizer may strip some of them) and GitHub's behavior when two workflows produce a check run with the same name (`UNKNOWN`).
- The Linux 3.12 runner: I used Windows Python 3.11. The PR's own CI is green.
- Whether any ledger row O1 to O84 relies on replacing a Section 14 or 15 authorization (S3-9, `UNKNOWN`).
- Whether any earlier ledger row was merged by an agent (not knowable; one account).
- A different-model second opinion on the collision estimate: the 82-second figure is measured, the native-code figure is an estimate (`ASSUMED`).

## Recommended next step

The Builder revises PR #690 for S3-1 to S3-4 and the cheap S3-5 to S3-7 (full 40-hex SHA; "only while" plus a merge-time check that must show `success`; the owner's message names the row and kind and the executor shows the row text; an explicit, later, named activation row with a template-based check that fails only pull requests that change the ledger; pins for the lead-in and the human-only sentence; name the merge command and forbid `--rebase`, `--auto`, `--admin`; fix 7(e)). Any byte change makes this review stale, so a fresh Tier 2 review and a fresh security pass on the new exact head follow. The owner then decides whether to adopt the rule at all (S3-11) and merges the pull request by their own action; an agent must not merge #690.

## Appendix: reproduction

All steps ran on scratch copies, never on the PR branch. `S` is my scratchpad. Baseline export: `git archive 5bf293b8fc11c102683f722dd0d79123ecb0263d | tar -x -C $S/base`.

```bash
# baseline (A00)
cd $S/base && python3 scripts/check-agent-contract.py && python3 scripts/check-build-phase-adapters.py --strict
python -m pytest -q tests/test_check_agent_contract.py tests/test_build_phase_adapters.py tests/test_lint_pr_governance.py   # 284 passed

# after any AGENTS.md edit (B01, B02, B03): what an author does
python3 scripts/check-agent-contract.py --write-manifest
# then set AGENTS_SHA256 in scripts/check-build-phase-adapters.py to sha256(AGENTS.md); both validators and the tests then pass
# (B01 also edits the FLOOR digest for the two sentences and deletes the two content tests; B02 touches no pinned sentence)

# ledger attacks L00-L13: scratchpad/ledger_attacks.py run on a detached worktree (git worktree add --detach $S/wt 5bf293b8),
# then check-agent-contract.py, check-build-phase-adapters.py --strict and
# validate-verification-registry.py --registry docs/verification/units.yaml --dashboard docs/verification/README.md; restore with git checkout

# earlier attacks B04-B07, L11, L12, L13: scratchpad/reruns.py <pristine export> <work dir>

# C01: prefix collision. scratchpad/shacoll: a scratch repo with two ledger variants (tree A, tree B), then
python birthday.py            # 8 workers x 2^22 per variant; prints "collisions A-vs-B on 48 bits: 5" and writes pair.txt
# then git hash-object -t commit -w --stdin for the two bodies; both SHA-1 start with 3a95dd697d37 and differ

# branch protection, settings, PR state (standing reads)
gh api repos/veridexaicom-source/Veridex-Platform/branches/main/protection
gh api repos/veridexaicom-source/Veridex-Platform/rulesets
gh api repos/veridexaicom-source/Veridex-Platform --jq '{allow_merge_commit,allow_squash_merge,allow_rebase_merge,allow_auto_merge}'
gh pr view 690 --json headRefOid,mergeStateStatus,statusCheckRollup
```
