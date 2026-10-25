# Lean Operating Guide

**Version:** 1.0 · **Created:** 2026-10-25 · **Binding record:** ledger row O132 (`docs/evidence/gate-ledger.md`)
**In force:** from the owner's merge of the pull request that adds row O132, until the activation of a
standard version that replaces this guide or 2027-01-31 23:59 UTC, whichever comes first.

This guide is how everyday work gets done. It is an owner-approved exception under
`docs/plan-and-phase-standard.md` Section 8. It lightens planning, review and record-keeping for
Tier B and Tier C work. It changes nothing for Tier A work and no security, authorization,
recovery or evidence rule.

## 1. Pick the tier

Use `docs/plan-and-phase-standard.md` Section 10. When unsure, take the higher tier and say so.

- **Tier A:** any `AGENTS.md` Section 12 trigger, any security-controlling path (`AGENTS.md`
  Section 14 list), or anything else Section 10 puts in Tier A. **Follow the standard and
  `docs/build-workflow.md` exactly as before. This guide does not apply.**
- **Tier B:** core services, APIs, business logic, established non-destructive GitOps boundaries, process documents.
  A process document stays Tier A when the change touches `AGENTS.md` Section 0, 4, 8, 12, 14 or 16,
  Governing Decisions or Agent Merges; Section 7, 10 or 12 of the standard; any file under `scripts/` or
  `.github/`; the agent-contract manifest; any pin; or any live security control. Changes that together
  alter one control or one `AGENTS.md` Section 12 trigger are one change, so splitting it cannot lower its tier.
- **Tier C:** documentation, mechanical changes, low-risk tests, metadata.

The reviewer checks the tier first and may raise it, never lower it. Lowering a tier still needs
an owner decision row (standard Section 10). Work that is wrongly tiered is not done: redo it at
the right tier.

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
   ledger row.
5. **Evidence and closure.** A unit closes with one evidence file in `docs/evidence/<unit>/`. It
   holds what was tested, the results and dated live outputs, plus the reviewer's one-line
   verdict on that file. The closure also updates the unit's row in
   `docs/evidence/maturity-register.md`. Status claims still follow `AGENTS.md` Sections 1
   and 10. Nothing is Reconciled, Running or Verified without dated live evidence.

## 3. What does not change

- Every rule in `AGENTS.md` Sections 0 to 13, 15 and 16 (except where Section 2 of this guide replaces a
  named rule), the other Agent Roles duties, Maturity Register states and order, and Agent Merges sections, and the
  parts of Section 14 that this guide does not replace. That includes
  owner authorization for Section 12 work, credentialed and tenant-data reads, emergency and test
  mutations, break-glass use and stop-on-discovery.
- Tier A planning, review, build and closure under the standard and `docs/build-workflow.md`.
- GitOps as the only path for permanent change, the required CI checks, branch protection, and
  the owner-only merges listed in `AGENTS.md`.
- The six maturity states and their order.
- Plans approved before this guide keep their approval. A Tier B or Tier C plan that is already
  in review may continue under this guide instead.

## 4. Ledger rows

Add a row only for: a rule change, an accepted risk or exception, an expiry, a lowered tier, an ordering
decision, or a branch-protection or credential-custody decision. Do not add rows for review
passes, review caps, plan approvals, progress or closures. Those live in the pull request or the
evidence file.

## 5. Rule-change freeze

Until 2026-12-31 23:59 UTC, no pull request changes `AGENTS.md`, the standard,
`docs/build-workflow.md`, `docs/operating-guide.md`, `docs/governance/`, `.github/CODEOWNERS`, the plan
templates, the execution profiles, or the governance validators
and their pins (`scripts/lint-plan-*.py`, `scripts/validate-plan-standard-*.py`,
`scripts/check-plan-approval.py`, `scripts/check-agent-contract.py` and its manifest,
`scripts/check-build-phase-adapters.py`, `scripts/lint-agent-lessons.py`, `scripts/ledger-batch.py`).
Validators for application or platform code are not frozen.
Three exceptions apply:

- an urgent safety or security fix that the owner classifies as such in a message typed in the
  current session;
- the one lean standard activation that replaces this guide, when the owner asks for it in a message
  typed in the current session; and
- a change the owner asks for by name, in a message typed in the current session that names the
  file. A relayed or paraphrased request does not count.

The freeze ends 2026-12-31. The exception and the accepted residual in row O132 run to 2027-01-31, so
from 2027-01-01 the only protection for this guide's text is the owner-only merge rule above.

Write process friction down as a GitHub issue with the `process` label instead. The next
activation collects those issues.

## 6. Withdrawn and paused work

- **`VERIDEX-PLAN-STANDARD-8-ACTIVATION`** is withdrawn without a build. Its approval records stay
  as history. The row O127 exception lapses unused. The row O131 acceptances cover the plan store,
  which is never set up, so they have nothing left to cover.
- **Governance-only plans** stay as they are and get no new work during the freeze, unless the
  owner names them. These are the doc-grounding plan, AL-1 revision 3 and CS-1b.
- **Priority** returns to the units of `docs/Engineering Documents/sequential-service-build-plan-v2.md`.
