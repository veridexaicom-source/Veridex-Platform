# Lean Operating Guide

**Version:** 1.2 · **Created:** 2026-10-25 · **Binding records:** ledger rows O132 (Tier B and C, version 1.0), O133 (ratifies O132; Tier A and no freeze, version 1.1) and O142 (app build mode, version 1.2) (`docs/evidence/gate-ledger.md`)
**In force:** from the owner's merge of the pull request that adds row O133, which ratifies row O132, until the
activation of a standard version that replaces this guide or 2027-01-31 23:59 UTC, whichever comes first.

This guide is how everyday work gets done. It is an owner-approved exception under
`docs/plan-and-phase-standard.md` Section 8. It lightens planning, review and record-keeping for
Tier A, Tier B and Tier C work. It keeps every authorization, security-control, recovery and evidence
rule listed in Sections 2A.8 and 3.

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

Application code that Section 2B covers is Tier B under row O142, even where it touches auth,
tenancy, RLS or migrations. Section 2B says what it covers and what stays Tier A.

## 2. Tier B and Tier C work

For Tier B and Tier C work only, this section replaces:

- the plan scaffold rule in `AGENTS.md` Plans and Phases;
- the plan approval record in Governing Decisions;
- the Specified evidence and checkpoint 1 in the Maturity Register (the short plan and its review
  are the Specified evidence);
- the build procedure in Universal Build Phase and `docs/build-workflow.md`;
- the Tier B adversarial plan review before Specified and the Planner-model rule in Agent Roles (the
  review in step 3 replaces the first, and a short plan has no Planner role); and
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

## 2B. App build mode

Applies to a pull request that changes only application code and its tests: files under `apps/`,
`services/` and `schemas/`, and test files under `tests/` that exercise only those paths. For that work only, row O142 lowers the tier to Tier B, and this section
replaces Sections 2 and 2A, the protected-gate roles of standard Section 8, and the `AGENTS.md`
Section 12 owner authorization for authoring and merging (never for deploying).

1. **Not covered (stays Tier A, Section 2A).** A pull request that also changes any other path
   (`kubernetes/`, `gitops/`, `ansible/`, `scripts/`, `.github/`, `docs/`, the root files), or that:
   deletes, skips or loosens an existing test or assertion about auth, tenancy, RLS or migrations
   (adding cases is fine); removes or loosens an existing RLS policy, grant, role check, auth check or
   tenant filter; adds `BYPASSRLS`, `SECURITY DEFINER` or a superuser connection; edits a released
   migration (never allowed, `AGENTS.md` Section 4); or reads or changes secret material. Split the
   pull request instead when the extra part can stand on its own. The reviewer decides; when unsure
   it is Tier A.
2. **Pull request description.** What changes and why, how it is tested, how to roll it back, and the
   line "App build mode (operating guide 2B)", in the sections the pull request template requires,
   with the explicit None row for maturity claims. No plan file, no approval record, no evidence file.
3. **Build.** The builder writes the code and its tests, including the auth, tenancy and RLS tests. A
   change to auth, authorization, tenancy or data access includes at least one test that attempts a
   cross-tenant or privilege bypass against the real schema and policies (`AGENTS.md` Section 8). A
   schema change is a new forward migration with its down migration. The builder passes every
   required CI check before asking for review.
4. **Review.** One independent review in a fresh session (Section 2.3) on the head commit. The
   reviewer first confirms that this section applies. When the change touches auth, authorization,
   tenancy or data access, the reviewer also tries at least one cross-tenant or privilege bypass of
   its own, by reading the code paths and running or writing a test, and reports the attempt and its
   result. Findings use the severities of Section 2A.6. The builder fixes the findings once and the
   reviewer confirms the fixes on the new head commit. If a material finding is still open, the builder
   stops and asks the owner in the pull request; an owner acceptance goes in a file in
   `docs/evidence/ledger-pending/` (Section 4).
5. **Merge.** Required checks pass and the review is confirmed at the head commit. An agent may merge
   as `AGENTS.md` Agent Merges During App Build and rows O89 and O121 allow. Merging builds and pushes
   an image only; it does not deploy.
6. **Deploy.** Changing the image digest or any manifest under `kubernetes/` or `gitops/` is a
   separate pull request outside this section, at its own tier. Every deploy needs the owner's
   authorization, typed in an interactive turn of the current session (`AGENTS.md` Section 16),
   whether or not `AGENTS.md` Section 12 applies.
7. **Deploy note and maturity register.** After the deploy, one small pull request adds a deploy note
   at `docs/evidence/<unit>/deploy-<UTC date>.md` and updates the unit's row in
   `docs/evidence/maturity-register.md`. The note is a few lines, not a report: the commit and image
   digest, the target identity (cluster, namespace, Argo CD application), the UTC date and time, the
   result (the application's sync and health status, ready pods, ready EndpointSlices, and one real
   request that exercises the change), and any limitation. It satisfies the evidence fields that
   `scripts/lint-pr-governance.py` requires. In the register row, Specified links the app pull request
   and its review, Coded the merge commit, Declared the manifest path, and Reconciled and Running the
   note. Verified is filled only when the note also shows a failure case behaving correctly. The note
   gets no separate review. Cells filled before row O142 stay as they are.
8. **Ledger.** No row for building, merging or deploying. A row only when the owner accepts a risk or
   an exception, through `docs/evidence/ledger-pending/`.

Everything in Section 3 still applies, except where this section replaces a named rule.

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
rows O132 and O133 are append-only under row O89.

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
