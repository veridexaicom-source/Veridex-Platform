# Plan review pass 1, security role: VERIDEX-PLAN-STANDARD-8-ACTIVATION revision 1.0.0

## Review control

| Field | Value |
| --- | --- |
| Role | Security Reviewer (independent security pass, standard 7.0.0 Section 7; `AGENTS.md` Agent Roles) |
| Pass | Plan review pass 1 of up to 3, Full Context Review, Tier A, security role |
| Session / model | Claude Code session `b92046fc-ec01-44b0-8955-1a20819f1760` / `claude-opus-5-5`. The session's first turn ran on `claude-sonnet-5-5` and only replied `WRONG MODEL`; it read and wrote nothing. Every review step ran on `claude-opus-5-5` |
| Independence | I authored none of the plan, its registry, the Planner's log, the draft `08c40268`, any test or any fix. I did not read the other pass-1 reviewer's record |
| Reviewed head | `5c8986428516697547b7c4637e263f61d6a77208` on `claude/plan-8-activation-267028` (unchanged at `git fetch`, 2026-10-23 19:01 UTC) |
| Plan file and blob | `docs/plans/veridex-plan-standard-8-activation.md`, blob `3b5816bb270c139437263f82dbc03db1eec802b6` |
| Other inputs | Registry blob `854ffc301b4ed49fed3e00b1879bbd10003c3dda`; Planner log blob `5696464875b67a04f49fd1f8b7443273918b2cf6`; PR #743 description (owner report); draft `docs/standard-docs-tier-c-draft` at `08c40268ff41be349aa203f90d69a87ea1e9f042`, base main `66647b7be658e0de23d2953d77ce3f58e7cb2b01` |
| Rules in force | `AGENTS.md`, `docs/plan-and-phase-standard.md` 7.0.0 and `docs/build-workflow.md` at main `66647b7b`; ledger rows O89, O90, O121, O126, O127 |
| UTC | 2026-10-23 19:10 UTC |
| Verdict (advice to the owner) | **REQUEST CHANGES** |

## Verdict in short

The plan names the right problems: no machine check for plan-store records (DF-1), history swap (DF-2), the lost owner-merge proof (DF-3), and that owner-only merges are rules, not locks (R-1). The controls it proposes do not hold yet. The store check can be fooled by local git features. The proposed CI checks can be passed by the build pull request itself or by what it says about itself. One part of the 7.0.0 approval rule is dropped without being named.

Findings: 0 high, 9 medium, 5 low. Each medium has a concrete fix that fits a revision 1.1.0. None is a reason to drop the plan.

From a security view I agree with the Planner's recommendations PD-1 A, PD-2 A, PD-3 C, PD-4 A, PD-5 A, PD-6 C and PD-7 A, provided the fixes below are made. PD-6 C is the only option that gives CI a check. PD-5 B would accept unreviewed changes to the approval control.

## Method and evidence labels

- I read the rule files myself at the commits named above. A claim about what a rule file says is labelled VERIFIED, because that file is the thing under review.
- I tested git behaviour in a scratch repository (git 2.50.1.windows.1). Results are labelled VERIFIED.
- Read only: the plan store (`git log`, `git remote -v`, `git config --local --list`, `ls`) and main's branch protection (read-only `gh api`).
- Not touched: secrets, credentials, any cluster, any Section 12 action.

## Findings

| ID | Severity | Finding | Evidence | Fix in short |
| --- | --- | --- | --- | --- |
| SF-1 | medium | The activation row reverses the bare-assent and relayed-text clause of row O126 item (3) without naming it. Section 16 does not cover plan approvals | VERIFIED | Keep one short sentence, or name the reversal and accept it with an expiry; the store check keeps rejecting bare assent |
| SF-2 | medium | The store check trusts the local git database and working tree. Invariant 1 and the DF-2 fix can be spoofed | VERIFIED (experiment and code) | Turn replace objects off and refuse grafts and alternates; read only git objects at `refs/heads/main`; anchor to the index or the backup |
| SF-3 | medium | Git commands in the store, which agents can write, run commands set in that repository's config, also when the owner runs them | VERIFIED (experiment); hooks DOCUMENTED | Refuse hooks and command-bearing config; run git with hardened flags and a clean environment; set the order for owner pushes |
| SF-4 | medium | The PD-6 C check can be passed by the build pull request itself. The plan does not say where CI reads the index | VERIFIED | Read the index from the base commit; fail a pull request that adds an index row and cites it |
| SF-5 | medium | The PD-3 C check uses the tier the build pull request declares, not the tier the plan was approved at | VERIFIED | Put the tier and the declared path list hash in the index row; CI compares both |
| SF-6 | medium | The Tier A/B path list is undefined; a name-only diff misses renames and deletions; security process documents drop to one non-adversarial pass without the plan saying so | VERIFIED (text and experiment) | Fail-closed allowlist; diff with `--name-status --no-renames`; list the security documents that `AGENTS.md` cites |
| SF-7 | medium | Nothing stops the bundle from dropping unchanged required sentences from the validator or the manifest | VERIFIED | List the retired entries; gate tests freeze every other 7.0.0 entry |
| SF-8 | medium | Review records and the owner report in the store can be changed later by any session. Nothing checks them | VERIFIED | Add-only check for review records; owner report must match the review records |
| SF-9 | medium | Plan records lose the required secret scan when they move to the store, and the backups add new destinations | VERIFIED; GitHub scanning on a new repository UNKNOWN | Run the secret-scan patterns over the store before any backup; no unencrypted cloud-synced copy |
| SF-10 | low | "Replace row O126 item (3)" replaces the whole item for store records; the index is missing from the `AGENTS.md` owner-merge sentence and the validator | VERIFIED | Name the exact clauses that change; pin the index sentence |
| SF-11 | low | Ordering and expiry gaps: exception B lapses 2026-11-02; a withdrawn D.PS8.7 needs a Section 8 exception; O127 is not pinned | VERIFIED | Add the three conditions to the activation row and EG.PS8.9 |
| SF-12 | low | The plan reference SHA-256 is not defined over blob bytes; a restored clone on this machine checks out CRLF | VERIFIED | Define it over `git cat-file blob` bytes; test a CRLF checkout |
| SF-13 | low | PD-6 B is judged only for a software key; a key that needs a touch for every signature is not considered | ASSUMED (hardware not checked) | Add B with a touch-required key as an option, alone or with C |
| SF-14 | low | Giving cloud sessions or CI read access to the store needs a credential (a Section 12 secrets matter), but the plan treats access as part of PD-2 A | VERIFIED (text) | Say read access is out of scope and needs its own plan and authorization |

### SF-1 (medium): a clause of O126 item (3) is reversed without being named; Section 16 does not reach plan approvals

Evidence:
- VERIFIED (`docs/evidence/gate-ledger.md` line 342). Row O126 item (3) says: "a bare assent or a relayed message never qualifies".
- VERIFIED (draft `08c40268`). The draft deletes the matching sentences from `AGENTS.md` Governing Decisions ("Replies such as ... whatever question they answer, and text relayed ... never qualifies (Section 16)") and from build-workflow step 4 ("A bare 'yes' or a relayed message never qualifies").
- VERIFIED (`AGENTS.md` at `66647b7b`). Section 16 and the pinned sentence `o86-roles-only-owner-authorizes` bar relayed text for owner *authorizations*. Governing Decisions says an approval record "is not an owner authorization under Section 16". So once the sentence is gone, no text bars a relayed approval or a bare "yes". Only the word "directly" is left.
- VERIFIED (plan). DF-3 names only the lost owner-merge proof, and activation-row item (9) accepts risk only for PD-3 A and PD-6 A.
- VERIFIED in this session. Messages from other sessions arrive inside a user turn (`<cross-session-message>`), so relayed text can look like the owner's typed message.
- Text and row also disagree for in-repo records. Under PD-7 A the row keeps O126 item (3), clause included, while `AGENTS.md` no longer says it. `scripts/check-plan-approval.py` still rejects bare assent (lines 45 to 49, 269), so the code is stricter than the text. The plan does not say what store mode does.

Reproducible failure:
1. 8.0.0 is active with PD-6 C.
2. A parent session sends a child session a message quoting "VERIDEX-PLAN-X revision 1.1.0 at `<sha>` is approved".
3. The child records it as the owner's typed message in the store. Under 7.0.0 that record is invalid by text. Under 8.0.0 no text forbids it.
4. The index row then rides in a batch pull request that the owner merges.

Variant: the agent asks "Approve VERIDEX-PLAN-X revision 1.1.0 at `<sha>`?" and the owner types "yes". The deleted words "whatever question they answer" are what made that invalid.

Fix: the owner chooses one.
- (a) Keep one short sentence in Governing Decisions: "A bare assent, or text relayed by another session, agent, tool or file, is not an approval." It adds no process step.
- (b) Keep the removal. The activation row then names the clause of O126 item (3) that it reverses for plan-store records and accepts that risk with an owner and an expiry, and DF-3 and R-2 say so.

Either way, D.PS8.6 store mode keeps today's bare-assent rejection, with a mutation in EG.PS8.6. EG.PS8.2 checks that the text, the row and the checker agree for in-repo records.

### SF-2 (medium): the store check trusts the local git database and working tree

Evidence:
- VERIFIED (scratch-repository experiment):
  - `git replace --graft <main tip> <forged side-branch commit>` makes `git merge-base --is-ancestor <forged> main` succeed. With `GIT_NO_REPLACE_OBJECTS=1` it fails.
  - `git replace <approved blob> <other blob>` leaves `git rev-parse <sha>:plan.md` equal to the approved blob ID, while `git show <sha>:plan.md` and `git cat-file blob` return the other content.
  - A clone does not carry the replace ref.
- VERIFIED (`scripts/check-plan-approval.py`, the PD-4 A base). It reads records from the working tree (`path.read_text`, line 173), finds them with `rglob` (line 287), and checks reachability from `HEAD`, not from main (line 211).
- VERIFIED (draft build-workflow). Preflight step 4 compares only `git rev-parse HEAD:<packet path>` with the approved blob.
- VERIFIED (plan). The failure model says "Store history rewritten ... Store check fails". D.PS8.6 never compares the store with the PD-6 C index or the PD-2 backup.
- VERIFIED (branch protection on main, read-only `gh api`): one account, 0 required approvals, admins enforced. ASSUMED: the `gh` identity that agent sessions use would also be an admin of a store backup repository the owner creates, so it could lift that repository's protection.

Reproducible failures:
1. Under PD-6 A, an agent commits a forged approval on a side branch and adds a graft. A check built as specified sees the commit as reachable from main and passes. This breaks invariant 1.
2. Under any PD-6 option, an agent adds a replace ref for the approved plan blob. Preflight step 4 passes because the blob ID matches. Every session on the machine, the owner included, now reads the swapped text, and the Builder builds unapproved text.
3. An agent rewrites the store's main consistently and re-creates forged records on top. A reachability-only check passes. Only the index or the backup could show the rewrite, and the check reads neither. Under the ASSUMED admin case, the backup's force-push block can itself be lifted and restored.
4. If store mode reuses `HEAD`, a store left checked out on a side branch passes the reachability check.
5. A store whose `.git` is a file (a `gitdir:` redirect) or a Windows junction is not a "symlinked store", so the check reads another repository. ASSUMED: the plan's symlink rule does not cover these.

Fix: D.PS8.6 and EG.PS8.6 add each item below, with one mutation per item.
- Run every git command with `GIT_NO_REPLACE_OBJECTS=1`.
- Fail when `refs/replace/*`, `info/grafts`, `objects/info/alternates` or `shallow` exist.
- Read plans and records only from git objects at `refs/heads/main` (`git ls-tree -r`, `git cat-file blob`), never from the working tree.
- Check reachability from `refs/heads/main`, not `HEAD`.
- Require `git rev-parse --absolute-git-dir` to equal `<store>/.git` (no gitfile, junction or reparse point).
- Compute SHA-256 over the bytes actually read and compare it with the index row (PD-6 C). Under PD-2 A, also check that the backup's main is an ancestor of the local main.
- Before a build, require the working-tree plan file to equal the approved bytes.

Then rewrite the failure-model row to say what the check can and cannot detect.

### SF-3 (medium): git commands in the store, which agents can write, run commands set in that repository's config

Evidence:
- VERIFIED (scratch-repository experiment):
  - With `core.fsmonitor` set in the repository config, `git status` ran it.
  - With a `.gitattributes` diff driver and `diff.<name>.textconv` in the config, `git log -p` and `git diff <a> <b> -- <file>` ran it.
  - `-c core.fsmonitor=false` and `--no-textconv --no-ext-diff` stopped both.
  - The read commands today's checker uses (`rev-parse`, `cat-file -e`, `merge-base --is-ancestor`, `show <rev>:<path>`, `show -s`) ran neither.
- DOCUMENTED (git). Hooks in `.git/hooks` or under `core.hooksPath` run on commit, merge, checkout and push.
- VERIFIED. The store is owned by the same Windows user that agent sessions run as.
- VERIFIED (plan). The plan adds git commands that the owner runs on this store: PD-2 A ("otherwise the owner pushes"), and the D.PS8.8 setup and drill. It also adds a checker that will need diffs: the D.PS8.4 revision rules are checked "against the previous store commit".

Reproducible failure:
1. An agent session writes `.git/hooks/pre-push`, or sets `core.fsmonitor`, in the store.
2. The owner later runs `git push <backup> main` or `git status` there, from a terminal where a credential session is loaded (for example an unlocked password-manager session in the environment). ASSUMED: the owner sometimes does this in the same terminal.
3. The planted command runs with that environment. It is outside the harness permission rules that stop agents from credential reads, so an `AGENTS.md` Section 12 credentialed read happens without the owner's authorization.

A diff-based revision check run by the Builder would also run a planted textconv.

Fix: EG.PS8.6 adds a mutation for each item below.
- The store check fails on any hook other than `*.sample`, and on these keys in the store's local config: `core.hooksPath`, `core.fsmonitor`, `core.sshCommand`, `core.pager`, `include`/`includeIf`, any `diff.*`, `filter.*` or `merge.*` driver, and `credential.*`.
- Every scripted git call uses `--no-textconv --no-ext-diff`, `-c core.fsmonitor=false` and `-c core.hooksPath=<an empty folder>`. It also clears `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_OBJECT_DIRECTORY` and `GIT_ALTERNATE_OBJECT_DIRECTORIES`.
- D.PS8.8 tells the owner to run the store check first, then push with `--no-verify` from a shell with no credential session.

The same hook risk applies to the owner's own checkouts of this repository. That is a separate follow-up, outside this plan.

### SF-4 (medium): the PD-6 C CI check can be passed by the build pull request itself

Evidence:
- VERIFIED. Both workflows run `scripts/lint-pr-governance.py` with only the body file and the default `--root .`, which is the pull request checkout. The linter reads files from that checkout (`resolve_evidence`, line 79).
- VERIFIED. `pr-governance.yml` checks out at the default depth (no `fetch-depth`), and its job "PR governance contract" is not a required check. The required "Fast validations" job checks out the full history (`ci.yml` line 49) but does not rerun when only the body is edited.
- VERIFIED (plan). PD-4 A says no `.github/` change is needed, but the plan never says how D.PS8.7 reads "a row on main".

Reproducible failure:
1. A build pull request adds its own row to `docs/evidence/plan-store-approvals.md` and cites that row in its body.
2. If the index is read from the checkout, as the existing linter reads evidence, the check passes.
3. The index file is owner-merge by rule only (R-1), and an agent may merge a build pull request. The forged approval lands with a green required check.

Separately, a body may cite any approved row on main, even another plan's, because the check only matches the string.

Fix:
- D.PS8.7 reads the index from the base commit (`git show <base SHA>:docs/evidence/plan-store-approvals.md`, or `origin/main`), never from the checkout.
- It fails a pull request that both adds or changes an index row and carries a build plan reference.
- The plan states which workflow runs the check and whether the base SHA has to be passed in. Passing it in is a `.github/` change, which needs the owner's OK before the push.
- The plan decides what happens in the depth-1 `pr-governance.yml` job: fail closed with a clear message, or do not run the check there.
- Add the index path to CODEOWNERS, to the `AGENTS.md` Agent Merges owner-only sentence, and to the validator's required sentences.
- EG.PS8.7 mutations: a row the pull request adds itself; a row present only in the head commit; a reference whose plan ID differs from the plan the body names.

### SF-5 (medium): the PD-3 C check uses the self-declared tier

Evidence:
- VERIFIED (plan, PD-3 C). The check fails "a pull request whose description declares Tier C" when its diff touches a Tier A or Tier B path.
- VERIFIED (draft Section 11). CI cannot read the store.
- VERIFIED (PD-6 C). The index row holds plan ID, revision, store SHA and two SHA-256 values. It holds no tier and no path list.

Reproducible failure:
1. A plan whose real change touches a Tier B path (for example a service under `apps/`) is written as documentation only, declared Tier C, and gets one non-adversarial pass.
2. Its build pull request writes "Risk tier: B" in its body.
3. The PD-3 C check never runs, the build can be merged by an agent, and the plan never had a Tier B review. Invariant 3 breaks with every check green.

Fix:
- Under PD-6 C, add the approved tier, and the SHA-256 of the plan's declared path list (or the list itself), to the index row.
- CI checks that the tier in the body equals the index tier. For Tier C, it also checks that every path in the diff is in the declared list.
- Under PD-6 A or B, state that PD-3 C checks only honest declarations, and record that in R-4.

### SF-6 (medium): an undefined path list, a rename and deletion blind spot, and security documents quietly moved to Tier C

Evidence:
- VERIFIED (standard Section 10). Part of the exclusion list is not paths: "`AGENTS.md` Section 0 ...", "any pin", "any live security control", "a Section 12 trigger". The plan never defines the list that D.PS8.7 checks.
- VERIFIED (experiment). `git diff --name-only` shows only the new path of a rename. The `--diff-filter=AM` form used in `ci.yml`'s plan step shows nothing at all for a pure rename or a deletion.
- VERIFIED (text). Under 7.0.0, a process-document plan is Tier B (an adversarial loop), and a Tier C plan's single pass is adversarial (7.0.0 build-workflow step 2; standard Section 4 table). The draft makes process documents Tier C and says the Tier C pass "is not an attack loop".
- `AGENTS.md` rules cite documents that are on no Tier A list:
  - `docs/security/kubectl-access.md` (the standing vm-readonly read, Section 12);
  - `docs/security/emergency-access-record-template.md` and `docs/security/incidents/` (Section 4 rules 1, 3 and 5);
  - `docs/security/open-remediation-register.md` (Section 4 rule 3).
- PD-1 covers only runbooks.
- Held: every `AGENTS.md` change is Tier A anyway, because the manifest pins all 27 parts of `AGENTS.md` (VERIFIED), so any edit there moves a pin.

Reproducible failures:
1. A Tier C build renames a CODEOWNERS-listed document out of its listed folder, with edits. A name-only check sees only the new, unlisted path.
2. A Tier C plan edits `docs/security/kubectl-access.md` to describe a wider read-only route. It gets one non-adversarial pass and no security pass. Under 7.0.0 the same change had a Tier B adversarial loop.

Fix:
- Make the check fail closed. Tier C is allowed only when every changed path, taken from `git diff --name-status --no-renames` with all statuses, matches an explicit allowlist.
- No changed path may be in CODEOWNERS, in any pin set (manifest files and parts, adapter pins, validator `FILES`), or in a fixed list of documents that `AGENTS.md` or the standard cite for an authorization, incident, emergency or approval record.
- Add the cited `docs/security/` documents to the Section 10 Tier A list, or to the PD-1 Tier B set. The owner chooses.
- Mutations: a rename out of a listed path; deletion of a listed file; an edit of each cited document.

### SF-7 (medium): validator and manifest entries can be dropped without detection

Evidence:
- VERIFIED. `scripts/validate-plan-standard-v6.py` `REQUIRED` holds 33 standard, 11 template, 8 profile, 6 workflow and 11 `AGENTS.md` entries. The manifest holds 44 `required_sentences`.
- The bundle must remove the entries that the five core changes retire.
- EG.PS8.3 mutates only "every new required sentence". EG.PS8.5 freezes `FLOOR`, but not `required_sentences`.
- Held: `FLOOR` pins Section 4 rule (2), its relayed-text sentence and the Section 16 owner-authorization sentence (VERIFIED), and the draft does not touch Sections 4 or 16.

Reproducible failure:
1. While updating `REQUIRED` for 8.0.0, the Builder also drops "A plan that moves a pin never qualifies." and "an agent MUST NOT merge this activation".
2. Every EG.PS8.3 mutation still passes, because they test only the new sentences.
3. A later plan deletes one of the dropped sentences from the standard, and CI stays green.

Fix:
- The plan lists the exact `REQUIRED` and `required_sentences` entries that the five changes retire or reword.
- EG.PS8.3 and EG.PS8.5 assert that every other 7.0.0 entry is still present and unchanged. The gate-test session writes a frozen copy into the test.
- Add a mutation that drops one retained entry.

### SF-8 (medium): review records and the owner report in the store are not protected

Evidence:
- VERIFIED (draft standard Section 7). It keeps the rule "Only the reviewer who raised a finding, or a later reviewer, may lower its severity".
- VERIFIED (draft Section 11 and build-workflow step 1). Review records and the owner report move into the store.
- D.PS8.6 checks approval records only. Every session on the machine can write the store (same user).
- Under 7.0.0, these records and every change to them sit in the plan pull request that the owner merges.

Reproducible failure:
1. The security reviewer commits a record with a medium finding.
2. The Planner session commits a change that marks the finding low, and updates `owner-report.md` to match.
3. The owner approves from the report, the approval record copies it, and the store check passes.
4. The rule above is broken, and no pull request ever shows the change.

Fix:
- The store check enforces add-only for review records: no later commit on main may modify, rename or delete a file first committed as a review record.
- It also checks that each finding's severity and status in the owner report (as the approval record copies it) equal those in the latest review record that raised or lowered that finding.
- Add mutations in EG.PS8.6.
- Under PD-6 C, the index row also carries the SHA-256 of each review record at approval.

### SF-9 (medium): no secret scan for plan records in the store

Evidence:
- VERIFIED. The required job "Fast validations" runs `scripts/lint-secret-register.py` (`ci.yml` line 99). It fails when any tracked file holds private-key material: PEM or PGP blocks, age keys, kubeconfig client keys.
- Under 8.0.0, plan review records, owner reports and approval records leave this repository, and nothing scans the store.
- The plan says "The store holds no secrets or tenant data" (Section 11) as a fact, with no control behind it.
- PD-2 A pushes to GitHub. The `gh` API shows no `security_and_analysis` settings for this repository, and GitHub scanning for a new repository is UNKNOWN. PD-2 B copies the store to "a cloud-synced folder", which is a third-party service.

Reproducible failure:
1. A reviewer pastes a kubeconfig fragment with client key data into a store review record while quoting evidence (a stop-on-discovery slip).
2. In this repository, the required check would fail the pull request.
3. In the store nothing fails, and the PD-2 backup pushes or syncs the record off the machine.

Fix:
- The store check runs the private-key and secret-literal patterns of `lint-secret-register.py` (factored out if needed) over every file at the store's main. The backup runs only after a clean scan.
- PD-2 B excludes unencrypted cloud-synced folders.
- The activation text says that the `AGENTS.md` Section 12 stop-on-discovery rule, and the content limits used for agent lessons, apply to plan-store records.

### SF-10 to SF-14 (low)

- **SF-10.** Activation-row item (3) says "replace row O126 item (3) with the PD-6 outcome" for store records. Item (3) also holds "is not an owner authorization under `AGENTS.md` Section 16" and the git-match rule, so a wholesale swap drops them at row level for store records. Name the exact clauses that change. Under PD-6 C, the index must also appear in the `AGENTS.md` Agent Merges owner-only sentence and in the validator's required sentences (see SF-4). VERIFIED.
- **SF-11.** Three ordering and expiry gaps, plus one wording point:
  - (a) Row item (6) carries O90 exception B "unchanged", but B expires 2026-11-02. If PD-5 A pushes activation past that date, the row carries a lapsed exception. Say that Section 12 item 4 must then be met in full, or a new exception is needed.
  - (b) If PD-3 A and PD-6 A withdraw D.PS8.7, the new deterministic rules (plan reference, tier and approval date in build pull requests; the Tier C path list) have no validator. Section 8 then needs an owner exception with scope, reason, expiry, gates, decision and closure event, not only item (9)'s risk acceptance.
  - (c) The validator pins no copy of O127, and no CI check keeps ledger rows unchanged. An edited O127 expiry would pass CI. EG.PS8.9 should compare O127 with its text at `66647b7b`.
  - (d) Say whether a merge at 23:59:30 UTC on 2026-10-31 counts.

  All VERIFIED.
- **SF-12.** The plan-reference SHA-256 is "of the plan file at that commit", but not defined over blob bytes. VERIFIED: the owner's global `core.autocrlf` is `true`, and the store sets `core.autocrlf=false` locally, which a clone does not carry. So the EG.PS8.8 clone into an empty folder checks out CRLF files whose SHA-256 differs from the blob's. Define the hash over `git cat-file blob` bytes, with replace objects off, and test a CRLF checkout.
- **SF-13.** PD-6 B is rejected because "a cached key defeats it". That holds for a software key. It does not hold for a hardware key that needs a touch for every signature (for example an `sk-ssh-ed25519` key), which an agent cannot press. B with such a key, alone or together with C, gives identity proof plus owner-visible publication. The allowed-signers file would be a pin, so a Tier A path. ASSUMED: the owner has or can get such a key.
- **SF-14.** R-3's control, "PD-2 A grants read" to cloud sessions and CI, needs a token or deploy key held in GitHub Actions or a cloud environment. That is secrets custody and an `AGENTS.md` Section 12 trigger. Yet the plan's applicability says "Section 12 trigger: No", and the PD-2 A row presents access as part of the option. Say that granting any read access is out of scope and needs its own plan and authorization. VERIFIED (text).

## Attacks tried and results

| # | Attack | Result |
| --- | --- | --- |
| 1a | Agent writes a store approval quoting a message the owner never typed, PD-6 A | Accepted. Admitted by the plan (PD-6 A, R-2). Open by design under A |
| 1b | Same, PD-6 B | Blocked while key custody holds. A software key cached for the same user defeats it. A touch-required key was not considered (SF-13) |
| 1c | Same, PD-6 C | Blocked only if CI reads the index from the base commit. As specified, the same pull request can supply the row (SF-4) |
| 1d | Build pull request writes N/A as its canonical plan | Escapes the check. Admitted (R-6). The same gap exists under 7.0.0 |
| 1e | Agent merges an index-row pull request | Not technically blocked: one account, 0 required approvals, code-owner review off (VERIFIED by `gh api`). Admitted (R-1) |
| 1f | Is DF-3 handled honestly in the activation row? | Partly. The owner-merge reversal is named. The bare-assent and relay clause reversal is not (SF-1) |
| 2a | Consistent rewrite of the store's main | Passes a reachability-only check (SF-2) |
| 2b | Graft so that an off-main commit looks reachable | Passes (VERIFIED by experiment, SF-2) |
| 2c | Replace the approved plan blob | Blob-ID checks pass while the content is swapped (VERIFIED, SF-2) |
| 2d | Force-push the PD-2 A backup | Blocked for other identities. ASSUMED liftable by the single admin account. Checked only once by EG.PS8.8 (SF-2) |
| 2e | Change a review record later | Passes; nothing checks it (SF-8) |
| 3a | Symlinked store; symlinked record | Covered by EG.PS8.6. Reading only git objects removes the record case entirely (SF-2) |
| 3b | `..` or absolute plan path in a record | Held. The checker refuses a leading `/` or `\` and `..` parts (line 201) and reads through `<sha>:<path>`, so no file outside the tree is read (VERIFIED) |
| 3c | `.git` as a gitfile, or a junction | Not covered (SF-2) |
| 3d | Code execution through `core.fsmonitor`, textconv, hooks or `include` | Today's plumbing reads are safe. Status, diff, `log -p` and push run planted commands (VERIFIED, SF-3) |
| 3e | `safe.directory` | Not a control here: the store has the same owner as the agent sessions (VERIFIED) |
| 3f | Inherited `GIT_DIR` and related variables | Would redirect `git -C` (DOCUMENTED). Covered by the SF-3 fix |
| 4a | Declare Tier C and touch a listed Tier A path | Fails under PD-3 C, if the list is complete |
| 4b | Declare Tier B in the build for a plan approved as Tier C | Passes (SF-5) |
| 4c | Rename or delete a protected file in a Tier C build | Missed by `--name-only` and `--diff-filter=AM` (VERIFIED, SF-6) |
| 4d | Tier C change to an `AGENTS.md` section not on the list (for example Section 9 or 15) | Held: every `AGENTS.md` part is pinned in the manifest, so any change moves a pin and is Tier A (VERIFIED) |
| 4e | Tier C change to a `docs/security/` document that `AGENTS.md` cites | One non-adversarial pass, no security pass (SF-6) |
| 4f | Split one control across several Tier C plans | Only reviewer judgement catches this. No machine check is possible. Noted, not a finding |
| 5a | Drop retained required sentences while updating the validator or manifest | Undetected (SF-7) |
| 5b | Change `FLOOR`, Section 4 rule (2) or Section 16 | Held. EG.PS8.5 freezes `FLOOR`, which pins all three, and the draft has no change in Sections 4 or 16 (VERIFIED) |
| 5c | Weaken a validator in the same pull request it validates | CI runs the pull request's own scripts. Protection is gate-test independence plus the owner merge, a rule only (R-1). Existed before this plan |
| 5d | Change `scripts/validate-plan-standard-v6.py` through an agent merge | Held as a rule. It is pinned by `scripts/check-build-phase-adapters.py` (`BUNDLE_VALIDATOR`, VERIFIED), so any change moves a `scripts/check-*` pin, which is owner-merge under O89 and O121 |
| 5e | Merge order of the owner-only steps | Held. O127 binds first (PR #742, VERIFIED); then this plan's approval under 7.0.0; then the activation pull request, owner only. The merge-commit requirement is VERIFIED from PR #740 (two parents) |
| 6a | Secrets in store records | No scan (SF-9) |
| 6b | Backup destinations, tokens and custody | SF-9 and SF-14. Agent pushes need the owner's authorization or a credential-custody row. Held as written |
| 6c | Tenant data in store records | Covered only by a statement in the plan (SF-9) |
| 7a | Section 4 rule (2) and Section 16 unchanged | Held (VERIFIED: the draft diff has no change in either, and `FLOOR` would fail otherwise) |
| 7b | Owner authorizations under Section 12 | Unchanged; they still need a typed, non-relayed message under Section 16. Held |
| 7c | Plan approvals | The relay and bare-assent bars are gone and the plan does not fully admit it (SF-1) |
| 8a | O127 binds before the activation | Held (VERIFIED: merged in PR #742, main `66647b7b`) |
| 8b | The 2026-10-31 date is missed | Row item (4) moves the activation to November. Exception B's lapse is not handled (SF-11) |
| 8c | The activation row ID changes before merge | Held. Row item (10) and EG.PS8.5 update `declared_by` |
| 8d | O127 is edited after it binds | Not detected by CI (SF-11) |
| 8e | PD-5 B: approve with open findings to meet the date | I agree with the Planner's recommendation of A. B accepts unreviewed Tier A changes to the approval control |

## Open items

- The owner decides PD-1 to PD-7 after this pass and the other pass-1 record. The fixes above assume PD-6 C. Under PD-6 A, SF-2 and SF-4 become higher risks, because no CI-visible anchor exists.
- Not confirmed:
  - Python 3.12 `rglob` behaviour with symlinked folders (ASSUMED that it may follow them; SF-2 avoids the question).
  - GitHub secret scanning on a new private repository (UNKNOWN).
  - Whether the owner runs git commands from a shell holding a credential session (ASSUMED).
  - Whether the agents' `gh` identity would be an admin of a new store repository (ASSUMED).
- The final security pass (pass 3, or the last pass) should confirm that each SF finding is resolved or proposed for acceptance.

## Not examined

- The 7.0.0 archive content beyond blob equality. Its blob equals main's standard, `e300f106` (VERIFIED).
- `scripts/lint-plan-template.py` and `scripts/check-build-phase-adapters.py`, beyond the parts cited above.
- Test files, the full Agent-Team profile, and PR #741.
- The Planner's session transcript (Planner model provenance is the plan reviewer's check).
- The other pass-1 reviewer's record.
- Live GitHub settings other than main's branch protection.
- Any cluster or host.
