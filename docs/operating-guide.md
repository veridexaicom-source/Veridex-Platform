# Lean Operating Guide

**Version:** 1.0 · **Created:** 2026-10-25 · **Binding record:** ledger row O132 (`docs/evidence/gate-ledger.md`)
**In force:** from the owner's merge of the pull request that adds row O132, until a later standard
activation replaces it or 2027-01-31 23:59 UTC, whichever comes first.

This guide is how everyday work gets done. It is an owner-approved exception under
`docs/plan-and-phase-standard.md` Section 8. It lightens planning, review and record-keeping for
Tier B and Tier C work. It changes nothing for Tier A work and no security, authorization,
recovery or evidence rule.

## 1. Pick the tier

Use `docs/plan-and-phase-standard.md` Section 10. When unsure, take the higher tier and say so.

- **Tier A:** any `AGENTS.md` Section 12 trigger, any security-controlling path (`AGENTS.md`
  Section 14 list), or anything else Section 10 puts in Tier A. **Follow the standard and
  `docs/build-workflow.md` exactly as before. This guide does not apply.**
- **Tier B:** core services, APIs, business logic, non-destructive GitOps changes, process documents.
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
- the build procedure in Universal Build Phase and `docs/build-workflow.md`; and
- the review rounds of the Section 14 hardening loop.

It keeps the Section 11 validation order, including adversarial tests for Tier B.

1. **Short plan.** Write it in the pull request description. For a unit that spans several pull
   requests, put it in one file of at most about one page in `docs/plans/`. It says: what changes
   and why, the tier, what is left out, how it is tested, how to roll it back, and any decision
   that `AGENTS.md` reserves to the owner. No sixteen-section scaffold, identifier registry,
   Decisions section, capability table or approval record is needed.
2. **Owner decisions.** Ask the owner only for what `AGENTS.md` reserves to the owner. Record the
   answer in the pull request. Add a ledger row only when Section 4 of this guide requires one.
3. **Review.** Before asking for review, the builder passes every check that applies: tests,
   validators and the required CI checks. A failing check is fixed by the builder and is not a
   review. Tier B: one independent review in a fresh session, and a security review when the
   change is security-relevant. Tier C: one independent review, which may be the pull request
   review. A fresh session is a new session given only the plan, the diff and the evidence, never
   the builder's conversation; the same agent or model may do it. The builder fixes the findings
   once. If a material finding is still open after that,
   the builder stops and asks the owner in the pull request. No cap-raising ledger row is needed.
4. **Merge.** Required checks pass and the review is done. Agents may merge under `AGENTS.md`
   Agent Merges During App Build.
5. **Evidence and closure.** A unit closes with one evidence file in `docs/evidence/<unit>/`. It
   holds what was tested, the results and dated live outputs, plus the reviewer's one-line
   verdict on that file. The closure also updates the unit's row in
   `docs/evidence/maturity-register.md`. Status claims still follow `AGENTS.md` Sections 1
   and 10. Nothing is Reconciled, Running or Verified without dated live evidence.

## 3. What does not change

- Every rule in `AGENTS.md` Sections 0, 2, 4, 6, 7, 8, 9, 12, 13, 15 and 16. That includes
  owner authorization for Section 12 work, credentialed and tenant-data reads, emergency and test
  mutations, break-glass use and stop-on-discovery.
- Tier A planning, review, build and closure under the standard and `docs/build-workflow.md`.
- GitOps as the only path for permanent change, the required CI checks, branch protection, and
  the owner-only merges listed in `AGENTS.md`.
- The six maturity states and their order.
- Plans approved before this guide keep their approval. A Tier B or Tier C plan that is already
  in review may continue under this guide instead.

## 4. Ledger rows

Add a row only for: a rule change, an accepted risk or exception, a lowered tier, an ordering
decision, or a branch-protection or credential-custody decision. Do not add rows for review
passes, review caps, plan approvals, progress or closures. Those live in the pull request or the
evidence file.

## 5. Rule-change freeze

Until 2026-12-31 23:59 UTC, no pull request changes `AGENTS.md`, the standard,
`docs/build-workflow.md`, the plan templates, the execution profiles, or the governance validators
and their pins (`scripts/lint-plan-*.py`, `scripts/validate-plan-standard-*.py`,
`scripts/check-plan-approval.py`, `scripts/check-agent-contract.py` and its manifest,
`scripts/check-build-phase-adapters.py`, `scripts/lint-agent-lessons.py`, `scripts/ledger-batch.py`).
Validators for application or platform code are not frozen.
Three exceptions apply:

- an urgent safety or security fix;
- the one lean standard activation that replaces this guide; and
- a change the owner asks for by name.

Write process friction down as a GitHub issue with the `process` label instead. The next
activation collects those issues.

## 6. Withdrawn and paused work

- **`VERIDEX-PLAN-STANDARD-8-ACTIVATION`** is withdrawn without a build. Its approval records stay
  as history. The row O127 exception lapses unused. The row O131 acceptances cover the plan store,
  which is never set up, so they have nothing left to cover.
- **Governance-only plans** stay as they are and get no new work during the freeze, unless the
  owner names them. These are the doc-grounding plan, AL-1 revision 3 and CS-1b.
- **Priority** returns to the units of `docs/Engineering Documents/sequential-service-build-plan-v2.md`.
