# Lean Operating Guide

**Version:** 1.3 · **Created:** 2026-10-25 · **Binding records:** ledger rows O132 (Tier B and C, version 1.0), O133 (ratifies O132; Tier A and no freeze, version 1.1), O142 (app lane, version 1.2), O144 and O145 (five functions, document tiers and the checklist tier) and O146 (Sessions, Start note and Close report, version 1.3) (`docs/evidence/gate-ledger.md`)
**In force:** from the owner's merge of the pull request that adds row O133, which ratifies row O132, until the
activation of a standard version that replaces this guide or 2027-01-31 23:59 UTC, whichever comes first.

This guide is how everyday work gets done. It is an owner-approved exception under
`docs/plan-and-phase-standard.md` Section 8. It lightens planning, review and record-keeping for
Tier A, Tier B and Tier C work. It keeps every authorization, security-control, recovery and evidence
rule listed in Sections 2A.8 and 3, except the authoring and merging authorization and the owner-only
merge that `AGENTS.md` (Section 12 and the lean-guide pointer in Plans and Phases) removes for the app
lane of Section 2B.

## 1. Pick the tier

Use `docs/plan-and-phase-standard.md` Section 10. When unsure, take the higher tier and say so.

- **Tier A:** any `AGENTS.md` Section 12 trigger, any security-controlling path (`AGENTS.md`
  Section 14 list), or anything else Section 10 puts in Tier A. **Section 2A applies, not Section 2.**
- **Tier B:** core services, APIs, business logic, established non-destructive GitOps boundaries, process documents.
  A process document stays Tier A when the change touches `AGENTS.md` Section 0, 4, 8, 12, 14 or 16,
  Governing Decisions or Agent Merges; Section 7, 10 or 12 of the standard; any file under `scripts/` or
  `.github/`; the agent-contract manifest; any pin; or any live security control. Changes that together
  alter one control or one `AGENTS.md` Section 12 trigger are one change, so splitting it cannot lower its tier.
- **Tier C:** documentation, mechanical changes, low-risk tests, metadata.

The reviewer checks the tier first and may raise it, never lower it. Lowering a tier still needs
an owner decision row (standard Section 10). Work that is wrongly tiered is not done: redo it at
the right tier.

Application code that touches auth, tenancy, RLS or migrations stays Tier A. When Section 2B
covers it, it follows the lighter app lane of Section 2B instead of Section 2A.

**Documents.** A document is tiered by what it controls, not by being a document.

| Document | Tier |
|---|---|
| Ordinary documentation (READMEs, explanations, notes) | C |
| Plans and evidence files | The tier of the unit they cover; always at least B when they claim Reconciled, Running or Verified |
| `agent-lessons/` entries | B (they steer agents; a lesson never lowers a control) |
| Agent-instruction and review-procedure documents (`docs/build-workflow.md`, `docs/governance/review-checklist.md`, skills, harness adapters) | B with a security review; A when the change touches an item of the process-document rule above |
| Ledger rows and pending decision files | A (they bind rules) |
| This guide, `AGENTS.md`, the standard | A |

**Comment-only edits.** A change that is Tier A only because of its path (`scripts/`, `.github/`) and
changes only comments, whitespace or documentation strings may use the rebuttal in standard Section 10:
Tier B with a security review, never Tier C. The reviewer shows by diff that no executable line, value,
permission or pin changed (for example by comparing the file with its comments stripped). If it cannot show
that, the change stays Tier A. A pin's own hash, this guide and `AGENTS.md` never qualify.

## 1A. The five functions

All work in this guide is done by five functions. A function is a duty, not a vendor, model or
session. They map onto the roles of `AGENTS.md` Agent Roles and add no authority: only the owner
authorizes, and no function grants, carries or relays an owner authorization (`AGENTS.md` Section 16).

| Function | Does | `AGENTS.md` role | Must not |
|---|---|---|---|
| Orchestrator | Sets the tier (Section 1), splits the work, starts the other functions' sessions with their briefs (the coder's session may also set the tier and start the reviewers), runs Ready, Collect, Return, the pass-cap check and Close of the review loop as a session that is not the author of the change, tracks passes, findings and verdicts, and merges as the Merging bullet below allows | none (coordination) | Code, review or approve its own change; collect, rate or relay the verdicts of a change it authored; summarize, rate or rewrite a finding; start a pass beyond the caps; treat a merge as an approval |
| Planner | Writes the short plan (Section 2.1 or 2A.1) and revises it for findings | Planner | Build the change; confirm its own plan |
| Coder | Writes the code, ordinary tests and fixes for findings; passes tests, validators and CI before review | Builder | Write or edit a protected gate test (Section 2A.4, 2B.4); review its own work |
| Documenter | Writes the pull request description, evidence file, maturity register row, pending ledger file and lessons, from the code, the test results and dated live outputs | Builder (documents) | Edit code or tests; fill a maturity state without dated evidence; write a ledger row that decides anything |
| Reviewer | Confirms the tier and the plan, attacks the diff and the evidence, and posts a verdict. The Security Reviewer is this function in the security pass | Reviewer, Security Reviewer | Be a session that held any other function on the same change |

- **Sessions.** For Tier B and Tier C work one session may hold the planner, coder and documenter
  functions. The coder's session may set the tier and start the reviewers in every tier, including Tier A
  outside the app lane, posting the Start note of the review checklist (Section 7).
  Ready, Collect, Return, the pass-cap check and Close are held by a session that is not the author of the
  change under review (the planner for a plan pass, the coder for code) and held no other function on it, in
  every tier; for a Tier C change reviewed on the pull request the merging session does this unless it wrote
  that review, in which case only the owner merges it. For Tier A work the protected-gate roles of Section 2A.4 stay separate
  from the coder. In every tier, the reviewer function runs in a fresh session (Section 2.3) and the Security
  Reviewer stays separate from the Reviewer and the coder (Section 2A.2). The Start note, the Close report and
  the session IDs are self-attestation (the accepted residual of Section 2B): they make a gap visible to the
  owner at merge and do not prove independence.
- **Merging.** The orchestrator may merge a Tier B or Tier C pull request when `AGENTS.md` Agent Merges
  During App Build and rows O89 and O121 allow (Section 2.4), and an app lane pull request under Section
  2B.7. It is a fresh session that is not the coder of that change. It never merges what the owner alone
  merges, which includes every Tier A pull request outside the app lane and every deploy pull request. A
  merge is not an approval.
- **Review loop.** `docs/governance/review-checklist.md` Section 7 is the orchestrator's loop and lists
  where it must stop and tell the owner: a stalled session, a moved head, an incomplete verdict, an open
  material finding after the last pass, and a pass beyond the caps. In every tier the coder's session may
  start the reviewers and post the Start note (Section 2B.5 for the app lane) but does not collect, rate or relay their
  findings; a session that is not the author of the change under review and held no other function on it does
  that and posts the Close report.
- **Stalled reviewer.** A review session that has posted no verdict two hours after it started, or that
  ended without one, is stalled. The orchestrator tells the owner and starts no replacement. The owner may
  mark it failed by a typed message quoted in the pull request; the replacement then takes the same pass and
  the evidence lists the stalled session. Otherwise it uses up that role's pass (Section 2B.5).
- **Terms.** Where this guide or `AGENTS.md` says "builder", it means the coder, and where it says
  "author" of a document, it means the documenter or planner that wrote it. The pass counts, caps and
  verdict rules of Sections 2, 2A and 2B apply unchanged.
- **Adding roles.** `AGENTS.md` Agent Roles adds a role only by a binding ledger decision. The
  orchestrator and documenter roles are added by rows O144 and O145; the Sessions, Start note and Close
  report rules by row O146.

## 2. Tier B and Tier C work

For Tier B and Tier C work only, this section replaces:

- the plan scaffold rule in `AGENTS.md` Plans and Phases;
- the plan approval record in Governing Decisions;
- the Specified evidence and checkpoint 1 in the Maturity Register (the short plan and its review
  are the Specified evidence);
- the build procedure in Universal Build Phase and `docs/build-workflow.md`;
- the Tier B adversarial plan review before Specified and the Planner-model rule in Agent Roles (the
  review in step 3 replaces the first, and the planner function of Section 1A writes the short plan
  on any approved model); and
- the review rounds of the Section 14 hardening loop.

It keeps the Section 11 validation order, including adversarial tests for Tier B.

1. **Short plan.** Write it in the pull request description. For a unit that spans several pull
   requests, put it in one file of at most about one page at `docs/evidence/<unit>/plan.md`, never in
   `docs/plans/` (the plan-template check treats every file there as a full plan). It says: what changes
   and why, the tier, what is left out, how it is tested, how to roll it back, and any decision
   that `AGENTS.md` reserves to the owner. No sixteen-section scaffold, identifier registry,
   Decisions section, capability table or approval record is needed.
2. **Owner decisions.** Ask the owner only for what `AGENTS.md` reserves to the owner. Record the
   answer in the pull request by quoting the owner's typed message in full; a paraphrase is not an
   answer. Add a ledger row only in the cases Section 4 of this guide lists.
3. **Review.** Before asking for review, the builder passes every check that applies: tests,
   validators and the required CI checks. A failing check is fixed by the builder and is not a
   review. Tier B: one independent review in a fresh session, and a security review when the
   change is security-relevant. Tier C: one independent review, which may be the pull request
   review. A fresh session is a new session without the builder's conversation. It gets the plan, the diff and
   the evidence and may read the rest of the repository; a security reviewer must. The same agent or
   model may do it. The reviewer first confirms the tier and that the short plan covers the change;
   that confirmation is the Specified evidence, and Specified is not claimed before it. A Tier C review
   is never the author's own text, and a material finding in it moves the work to Tier B. The reviewer,
   not the builder, decides whether a Tier B change is security-relevant; when unsure it is. The
   Specified cell of the maturity register is dated at the plan confirmation, and the Coded and later
   cells are filled only after it. The verdict goes in a pull request comment or in the evidence file and
   names the reviewer session, the tier, whether the change is security-relevant and whether a security
   review ran, and the head commit. The builder fixes the findings once and the
   reviewer confirms the fixes on the head commit; the merge happens at that commit. If a material finding is still open after that,
   the builder stops and asks the owner in the pull request. An owner acceptance of an open material
   finding is an accepted risk and needs a row (Section 4). No cap-raising ledger row is needed.
4. **Merge.** Required checks pass and the review is done at the head commit. Agents may merge only as
   `AGENTS.md` Agent Merges During App Build and ledger rows O89 and O121 allow. The owner alone merges
   a pull request that changes `.github/`, `scripts/lint-*`, `scripts/check-*`, the agent-contract
   manifest, CODEOWNERS or branch protection, and any pull request that changes this guide or its
   ledger rows.
5. **Evidence and closure.** A unit closes with one evidence file in `docs/evidence/<unit>/`. It
   holds what was tested, the results and dated live outputs, plus the reviewer's one-line
   verdict on that file. The closure also updates the unit's row in
   `docs/evidence/maturity-register.md`. Status claims still follow `AGENTS.md` Sections 1
   and 10. Nothing is Reconciled, Running or Verified without dated live evidence.

## 2A. Tier A work

Applies to Tier A work (Section 1): every `AGENTS.md` Section 12 trigger and every security-controlling
path. For Tier A work only, this section replaces: the plan scaffold rule of `AGENTS.md` Plans and
Phases; the plan approval record of Governing Decisions; the Specified evidence and checkpoint 1 of
the Maturity Register; the build procedure of Universal Build Phase and `docs/build-workflow.md`; the
Planner-model rule of Agent Roles; the plan-review and build-review passes, revisions and caps of
standard Sections 7 and 10; and the review rounds of the Section 14 hardening loop. Section 2A.8 lists
what it keeps.

1. **Short plan.** As in Section 2.1, plus: the assets and trust boundaries touched; the abuse cases and
   the named bypass tests; for a Section 12 trigger, the current state, blast radius, failure modes and
   validation plan; the recovery test for a stateful component or a Section 12 trigger; the rollback;
   the protected gates it touches, each with its assertion and threshold; and each owner authorization
   the work needs. At most about two pages. No sixteen-section scaffold, identifier registry or
   approval record file.
2. **Plan review (the Specified evidence).** Two fresh sessions, started together on the same plan
   commit, one pass each. The Reviewer attacks the plan: missing failure modes, untestable gates,
   unsafe rollback, wrong owning layer, wrong tier. The Security Reviewer attempts the bypasses of the
   security-controlling paths the plan touches. Neither is the author, and the Security Reviewer is
   separate from the Reviewer and the builder. The author fixes every material finding once and
   each reviewer confirms the fix on the new head commit. That is at most two passes per role.
   The Specified cell of the maturity register is dated at the later of the last plan review pass and
   the confirm.
3. **Owner approval.** After the plan review, the owner approves the plan with a message typed in an
   interactive turn of the current session. The message names the plan (the pull request or the plan
   file) and the full 40-character SHA of the plan commit that the plan review confirmed, and says it
   is approved. Quote it in full in the pull request or plan file with its UTC date and time and the
   session. "Yes", "approve", "go ahead" and relayed text never qualify (`AGENTS.md` Section 16). A plan
   that changes after the approval needs a new confirm and a new approval. The approval authorizes no
   Section 12 action.
4. **Build.** The builder passes tests, validators and the required CI checks before asking for
   review. A failing check is the builder's fix and is not a review. Protected gates (auth, tenancy,
   RLS, data loss, migration, retry and idempotency, backup and recovery, rollback, governance,
   evidence) need three independent roles (standard Section 8): a specification owner who is not the
   builder (the owner, through the approval in 2A.3, or a session other than the builder), a gate-test
   implementer independent of the builder and the specification owner, and an approver independent of
   the builder and the implementer. The builder never writes or edits a protected gate test, and a fix to
   one comes from the independent implementer. The specification owner and the implementer take
   neither the Reviewer nor the Security Reviewer role for this change. A reviewer gets the frozen plan,
   the diff, the protected tests, the evidence and the finding history (every finding raised so far,
   with its status), with one brief per pass that names the exact head commit.
5. **Build review.** The Reviewer and the Security Reviewer each make a full-context first pass in a
   fresh session. The builder fixes every material finding once. Then each role makes a final
   full-context pass on the head commit in a fresh session. Fresh means a new session that took no
   earlier pass on this change and authored none of the packet, implementation, reviewed tests or
   fixes. When a fix is made after a role's final pass, or that final pass found a material finding, the
   fix goes into the head commit and that role makes one more full-context pass on the new head in a
   fresh session; a fix to a protected gate or a security control always forces it. At most three
   passes per role: the first, the final, and that further full pass. A pass beyond that needs the
   owner's reason, typed in an interactive turn of the current session before the pass and quoted with
   its UTC date and time in the pull request; relayed text never qualifies. The merge happens at a head
   commit that the last full-context pass of each role reviewed.
6. **Findings.** A reviewer reports every finding in one pass, each with one severity (high, medium,
   low, info) as in standard Section 7. Only a material finding (high or medium, with a reproducible
   failure scenario) blocks. Low and info findings are listed and never block or cause another pass.
   A finding that cannot be reproduced is kept as an UNCONFIRMED risk with an owner and an expiry, and
   an UNCONFIRMED finding rated high blocks until the owner accepts it. A finding about security,
   authorization, tenancy, secrets, data loss or a Section 12 trigger is at least medium. If a material
   finding is still open after the last pass, the builder stops and asks the owner in the pull request.
   An owner acceptance of an open material finding is an accepted risk and needs a row (Section 4),
   added in the same pull request.
7. **Evidence and closure.** One evidence file in `docs/evidence/<unit>/` as in Section 2.5, plus
   the adversarial, bypass and recovery test results the plan names. Each reviewer's verdict is a
   pull request comment or an evidence-file line that gives the role, the session identifier, the tier,
   whether the change is security-relevant, the full 40-character head SHA, and the finding IDs with
   their status. The unit's row in `docs/evidence/maturity-register.md` is updated. Nothing is
   Reconciled, Running or Verified without dated live evidence.
8. **Kept for Tier A.** Every independent Security Reviewer pass and a Security Reviewer separate from
   the Reviewer and the builder; a fresh final pass; protected-gate independence; adversarial tests
   and, where required, recovery tests; owner authorizations (`AGENTS.md` Sections 4, 8, 9, 12 and
   16), credentialed and tenant-data read rules and stop-on-discovery; evidence labels and the
   status ladder; the Section 11 validation order; the six maturity states and their order; GitOps;
   the required CI checks; branch protection; and the owner-only merges of Section 2.4. The owner alone
   merges every Tier A pull request, and the owner's merge confirms the quoted approval and the
   verdict comments.

## 2B. App lane

The app lane gives application code a lighter Tier A process. The work stays Tier A (standard
Section 10). Two things make it up, and row O142 records both:

- **A contract amendment.** `AGENTS.md` Section 12 ("App lane") removes the owner authorization for
  authoring and merging a lane pull request while row O142 is in force, and lets an agent merge it
  under item 7. This is a rule change in `AGENTS.md`, where the standard keeps authorization rules; it
  is not an exception that bypasses an authorization.
- **A process exception under standard Section 8.** For lane work this section replaces Section 2A
  items 1 to 5 and 7, the owner-only merge of Section 2A.8, and the same-pull-request acceptance row
  of Section 2A.6. It keeps everything else in Sections 2A.6, 2A.8 and 3, and it uses the
  fresh-session rule of Section 2.3.

1. **Covered paths.** Every changed file is under `apps/`, `services/` or `schemas/ingestion/`. Files
   under `tests/` are never in the lane; application tests live next to the code. These are never in
   the lane, at any depth and in any letter case: any `Dockerfile`, `Containerfile`, `.dockerignore` or
   `Makefile`; any `go.mod`, `go.sum`, `go.work`, `go.work.sum`, `vendor/`, `package.json`, lockfile,
   `.npmrc` or `.yarnrc`; any `nginx` configuration; any agent instruction file (`AGENTS.md`,
   `AGENTS.override.md`, `CLAUDE.md`, `CLAUDE.local.md`, `GEMINI.md`) or harness directory (`.claude/`,
   `.codex/`, `.kilo/`, `.kilocode/`, `.cursor/`, `.github/`); `services/*/scripts/`;
   `services/*/cmd/hashpw/`, `services/*/cmd/generate-users/`, `services/*/cmd/migrate/`,
   `services/*/cmd/auditworm/`, `services/*/internal/wormjob/`, `services/*/internal/livecheck/`,
   `services/*/internal/testutil/` and any other tool that a script under `scripts/` or a runbook runs
   on the operator's machine with live credentials or against a live system; `services/nats-jetstream/declarations/` and
   `services/nats-jetstream/internal/declarations/`; `schemas/ingestion/auth-claims/`; build, test and
   lint configuration (any `*.config.*` or `*.workspace.*` file, `eslint`, `prettier` and other
   dot-`rc` files, `.golangci*`, `tsconfig*.json`, `.pnpmfile*`, `.nvmrc`, `.node-version`,
   `.go-version`, `.tool-versions`), `.gitattributes`, `.gitmodules`, `.env` files, any `*.conf` file,
   `Pipfile` and any other lockfile or requirements file; native code and objects (`*.c`, `*.h`,
   `*.cc`, `*.cxx`, `*.cpp`, `*.hh`, `*.hpp`, `*.hxx`, `*.m`, `*.s`, `*.sx`, `*.f`, `*.for`, `*.f90`,
   `*.swig`, `*.swigcxx`, `*.syso`, `*.o`, `*.a`, `*.so`, `*.dll`, `*.dylib`, `*.wasm`, `*.node`); and
   Python test
   configuration (`conftest.py`, `pytest.ini`, `setup.cfg`, `tox.ini`, `pyproject.toml`). Other
   application code (for example `packages/` and `tools/`) keeps its normal
   tier. `scripts/check-app-lane-paths.py` enforces the file patterns named in this list; code that an
   operator-run tool reaches through a lane package is a review duty (item 5). Local test harnesses
   under `scripts/tests/` (for example `Test-AuthSuperadminE2E.ps1`, which builds and runs
   `cmd/server`) run lane code on the operator's machine just as `go test` does; they are not
   operator-run tools, and item 5 covers them. The check fails a lane
   pull request that changes any other path; a body line that starts like the marker but is not the exact marker; and an
   added line that names a CI runner file (`GITHUB_ENV`, `GITHUB_PATH`, `GITHUB_OUTPUT`,
   `GITHUB_STEP_SUMMARY`), a `//go:debug` or `//go:linkname` directive, or a cgo import (`"C"`, alone
   or grouped); a path that git quotes (non-ASCII, quote or control characters); a change to or
   deletion of an existing file in a `migrations` folder (write a new migration instead); and a changed
   SQL file (`.sql`, `.pgsql`, `.psql`, a `.sql.` template, or any file in a `migrations` folder) with a
   statement, read with PostgreSQL's quoting and comment rules, that is not already in its base version
   word for word and holds one of: `GRANT`, `REVOKE`, `BYPASSRLS`, `SUPERUSER`, `SECURITY DEFINER`,
   `AUTHORIZATION`, `ALTER DEFAULT PRIVILEGES`, `CREATE`, `ALTER` or `DROP` `ROLE`, `USER` or `GROUP`,
   `ALTER POLICY`, `TO PUBLIC`, `SET [LOCAL | SESSION] ROLE` (with `TO` or `=`), `session_authorization`,
   `set_config('role' | 'session_authorization', ...)`, `REASSIGN OWNED`, `OWNER TO`,
   `standard_conforming_strings`, `backslash_quote`, `USING` or `WITH CHECK` with `(true)` or `(1 = 1)`,
   or, outside a down migration, `DROP POLICY`, `DISABLE` or `NO FORCE ROW LEVEL SECURITY`. A SQL file
   with an unterminated quote or comment also fails. A down migration is a file in a `migrations`
   folder whose name golang-migrate reads as down (the last `.down.` or `.up.` wins). A word inside a
   string literal, such as a `COMMENT ON` text, also counts: reword it; quote a column named `role`,
   `user`, `group` or `authorization`. A down migration can still drop policies or turn RLS off on any
   table, so review checks it undoes only its own up migration. An added or changed
   symlink, submodule, or binary file other than an image or font (git's binary test, so a binary
   named as an image passes). The pull request governance
   job runs the base branch's copy of it. That job is not a required check, and the content check
   matches literal strings only, so both are tripwires. The path control is the merging session's run
   of item 7; the control against code that tampers with CI is review (item 5).
2. **Not in the lane (full Section 2A).** A change that does any of these, wherever it is:
   - widens who can read, write or act on any row, object, endpoint or message subject, including a
     new permissive RLS policy;
   - adds or changes a `GRANT`, role, default privilege, ownership, PostgreSQL schema or view, or adds
     an `rls-exempt` or `rls-platform-only` marker, `BYPASSRLS`, `SECURITY DEFINER` or a superuser
     connection;
   - registers a route or handler outside the auth middleware;
   - weakens token issue or validation, key handling, password hashing or a comparison: a longer
     lifetime, a wider clock skew, a changed issuer, audience or algorithm, a lower cost, a
     non-constant-time compare, or logging of a token or secret;
   - weakens or removes any other authentication, authorization, session, audit, rate-limit,
     input-validation or tenant-isolation control, for example: MFA or step-up checks, lockout, rate
     limits, trusted-proxy or client-IP handling, CORS, CSRF or cookie flags, redirect and return-URL
     allowlists, audit events, quota and entitlement checks, a default that fails open, writing
     tenant data to logs, or fetching a URL a user supplies;
   - changes TLS versions, trust roots, server names, certificate verification or a plaintext
     fallback, or workload-identity verification;
   - deletes or purges data at run time, or changes a retention period or the scope of a purge;
   - reads or writes CI runner files or variables, changes what a test or build step runs, or adds a
     `//go:debug`, `//go:linkname`, cgo or similar directive that changes run-time or crypto behaviour;
   - adds native code, assembly or a prebuilt object, inline cgo (`import "C"`), a symlink or a
     submodule;
   - deletes, skips or loosens an existing test, assertion, test helper or fixture in a protected-gate
     category of standard Section 8 (auth, tenancy, RLS, data loss, migration, retry and idempotency,
     backup and recovery, rollback, governance, evidence) or an admission test;
   - adds a migration that drops, truncates, renames or rewrites existing data, or that cannot be
     reversed without data loss;
   - edits a released migration (never allowed, `AGENTS.md` Section 4), or reads or changes secret
     material.

   Split the pull request when the other part can stand alone. The reviewers decide; when unsure, it
   is out of the lane.
3. **Pull request description.** In the sections the pull request template requires, with the
   explicit None row for maturity claims: what changes and why; the current state, blast radius and
   failure modes (`AGENTS.md` Section 12); how it is tested; how to roll it back; the changed-path
   list; the protected-gate record of item 4; and the line "App lane (operating guide 2B)" exactly,
   on its own line, outside any HTML comment, quote or code block. For a migration, the gate-test implementer adds an integration test that runs the
   migrations up, down and up again against the real schema; that test is the lane's recovery test. No
   plan file, plan review, approval record or evidence file.
4. **Build and protected tests.** The builder writes the code and its ordinary tests. Protected-gate
   tests keep the three roles of standard Section 8:
   - the Reviewer is the specification owner: in its first pass it posts on the pull request the
     protected assertions the change needs, including at least one cross-tenant or privilege bypass
     case when auth, tenancy or data access changes;
   - a gate-test implementer that meets every condition of row O141 writes those tests against the
     real schema and policies. Its brief links the Reviewer's posted list and quotes it unchanged.
     Each of its commits carries the trailer `Gate-Test-Implementer: <agent ID>`;
   - the Security Reviewer is the approver.

   The builder never writes or edits a protected test, or a helper or fixture a protected test uses.
   The pull request description is the O141 build evidence: the implementer's agent ID, model and
   commits. A schema change is a new forward migration with its down migration.
5. **Review.** The builder starts a Reviewer and a Security Reviewer together, each a fresh agent that
   is never a fork. A reviewer's brief holds only the pull request number, the head SHA and the role;
   the reviewer reads the description, the diff, the code and the finding history itself. Each role
   makes a full-context first pass. After the builder's fixes and the protected tests land, each role
   makes a second full-context pass in a fresh session on the new head. It covers the whole change and
   names `git diff <first-pass head>..<new head>`. The Security Reviewer reviews every protected test in
   full before it approves. When the change touches a package that an operator-run tool or script of
   item 1 imports, directly or not (today `internal/auth` for `cmd/hashpw`, and `internal/worm` and
   `internal/model` for `cmd/auditworm`), the Security Reviewer also checks the tool's behaviour and
   says so in its verdict. Both roles treat lane code that a local test harness under `scripts/tests/`
   builds and runs as code that will run on the operator's machine. Both roles look for code that
   runs in CI and could change the result of another step. At most two passes per role; a third needs the owner's reason as in Section
   2A.5. A started review session that posts no verdict uses up that role's pass and blocks an agent
   merge. Each verdict quotes the brief its session was given, word for word.
6. **Verdicts.** Every review session started for the pull request posts its verdict on the pull
   request: the role, the harness session or agent ID, the full head SHA, the finding IDs with severity
   and status, the bypass attempts and their results, and the changed-path list it checked. A material
   finding closes only by a fix and a later pass, never by a newer review session of the same pass. If
   a material finding is still open after the second pass, the builder stops and asks the owner in the
   pull request. An owner acceptance goes in its own row pull request, which the owner merges, and then
   the owner merges the lane pull request; an agent never merges it.
7. **Merge.** A fresh session that is not the builder may merge, under `AGENTS.md` Agent Merges During
   App Build and rows O89 and O121 as row O142 amends them, when all of these hold:
   - it runs the `origin/main` copy of the check on the head commit,
     `python -I <main copy> <body file> --base $(git merge-base origin/main HEAD) --require-lane`, and
     quotes its line "App lane path check passed: N file(s)" in the merge commit body;
   - the governance job's app lane check passed on the head commit;
   - every check that ran on the head commit succeeded, and the test job for each changed lane folder
     ran on the head commit and succeeded; the merging session lists them; for a lane pull request, a
     required check that the path classifier skipped does not block, and the merging session quotes
     the classifier's outputs for the head commit to show it. The test jobs are:
     - `services/auth-service/`: workflow `auth-service`, job "Test (unit + integration, -race)";
     - `services/nats-jetstream/`: workflow `nats-jetstream`, job "Test (fmt, vet, unit +
       embedded-NATS integration)";
     - `services/temporal-worker/`: workflow `temporal-worker`, job "Test worker (unit, replay,
       dev-server integration)";
     - `apps/site/`: workflow `CI`, job "Fast validations", step "Verify public site";
     - `schemas/ingestion/`: workflow `CI`, job "Fast validations", step "Unit-test the plan linters and
       ingestion contracts".

     Where a step is named, the merging session quotes that step's own conclusion, which must be
     success, not skipped. A pull request that changes a lane folder not listed here is not merged by
     an agent until this list names that folder's test job;
   - each role's last verdict names that head commit and gives a session or agent ID;
   - no material finding is open; and
   - it merges with `gh pr merge --match-head-commit <head SHA>`, so a push after its checks stops the
     merge (row O89).

   The owner may also merge it. Merging publishes an image (the auth-service package is public and
   cannot be made private again); it does not deploy.
8. **Deploy.** For a deploy pull request this item replaces Section 2A. It applies to a service whose main
   publish job publishes that service's image with the `org.opencontainers.image.revision` label, and
   only when the digest currently pinned in Git also carries that label; any other deploy follows
   Section 2A. The deploy pull request changes only image digest references under
   `kubernetes/`. The diff base is the commit in the revision label of the digest currently pinned in
   Git. A Security Reviewer in a fresh session reviews the combined source change
   (`git diff <diff base>..<new commit> -- services/<service>`), lists every migration in it, confirms
   the new digest comes from the main publish run for that commit, reviews the deploy pull request's own
   diff, and posts its verdict. The owner merges the deploy pull request; that merge is the deploy and
   the owner's own act, and an agent never merges it. Any other manifest change is a separate pull
   request at its own tier.
9. **Deploy note and maturity register.** After the deploy, one Tier C pull request adds
   `docs/evidence/<unit>/deploy-<UTC date>.md`, updates the unit's row in
   `docs/evidence/maturity-register.md`, and claims the new states in its maturity table with the
   note's path, so `scripts/lint-pr-governance.py` checks the note. The note uses these labels:
   `Commit:` (source commit and image digest), `Target identity:` (cluster, namespace, Argo CD
   application), `UTC:`, `Result:` (the application's sync and health status, ready pods, ready
   EndpointSlices, and one real request that exercises the change), `Limitation:`, and, for Verified,
   `Failure:` (the unit's failure tests and their results). A live request that needs a credential or
   reads tenant data needs the owner's authorization (`AGENTS.md` Section 12). In the register row,
   Specified links the app pull request and its verdicts, Coded the merge commit, Declared the manifest
   path, and Reconciled and Running the note. Verified is filled only when a reviewer who is not the
   builder confirms the failure tests (checkpoint 2) in that pull request's review. Cells filled before
   row O142 stay as they are.
10. **Ledger.** No row for building, merging or deploying. A row only for an owner-accepted risk or
    exception, through `docs/evidence/ledger-pending/` or its own row pull request.

**Accepted residual (row O142).** The owner and the agents use one GitHub account, so GitHub cannot
show who posted a verdict or merged a pull request. The session and agent IDs in verdicts, the
implementer trailers and the rules above limit this; they do not remove it.

Where this section and row O142 differ, the stricter reading controls.

## 3. What does not change

- Every rule in `AGENTS.md` Sections 0 to 13, 15 and 16 (except where Section 2, 2A or 2B of this guide
  replaces a named rule), the other Agent Roles duties, Maturity Register states and order, and Agent
  Merges sections, and the parts of Section 14 that this guide does not replace. That includes
  owner authorization for Section 12 work, credentialed and tenant-data reads, emergency and test
  mutations, break-glass use and stop-on-discovery.
- The Tier A controls kept by Section 2A.8.
- GitOps as the only path for permanent change, the required CI checks, branch protection, and
  the owner-only merges listed in `AGENTS.md`.
- The six maturity states and their order.
- Plans approved before this guide keep their approval. A plan that is already in review may
  continue under this guide instead, and passes already used count against the limits of Section 2A.

## 4. Ledger rows

Add a row only for: a rule change, an accepted risk or exception, an expiry, a lowered tier, an ordering
decision, or a branch-protection or credential-custody decision. Do not add rows for review
passes, review caps, plan approvals, progress or closures. Those live in the pull request or the
evidence file.

## 5. No rule-change freeze

The rule-change freeze of version 1.0 is withdrawn by row O133. Rule changes follow the tier of the
change (Section 1). This guide is pinned by SHA-256 in `scripts/check-build-phase-adapters.py`, so an
edit to it also edits a `scripts/check-*` file, which only the owner merges (rows O89 and O121), and
rows O132, O133 and O142 are append-only under row O89.

Write process friction down as a GitHub issue with the `process` label. The next activation
collects those issues.

## 6. Withdrawn and paused work

- **`VERIDEX-PLAN-STANDARD-8-ACTIVATION`** is withdrawn without a build. Its approval records stay
  as history. The row O127 exception lapses unused. The row O131 acceptances cover the plan store,
  which is never set up, so they have nothing left to cover.
- **Governance-only plans** stay as they are and get no new work unless the owner names them.
  These are the doc-grounding plan, AL-1 revision 3 and CS-1b. The `VERIDEX-TEST-EFFICIENCY` plan is
  shelved: this guide replaces its review-pass goals, and its Phase 1 test work is not covered and
  stays shelved with it.
- **Priority** returns to the units of `docs/Engineering Documents/sequential-service-build-plan-v2.md`.
