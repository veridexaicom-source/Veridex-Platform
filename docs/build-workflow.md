# Universal Build Workflow

This is the repository-owned entry point for building one approved plan phase
or unit. It is intentionally tool-neutral. Codex, Claude Code, Kilo Code,
ChatGPT with repository access, humans, and other compatible harnesses use the
same procedure.

The authoritative policy is the
[Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md).
If this entry point or a harness adapter conflicts with that standard, the
standard controls.

## Invocation contract

Invoke the workflow with exactly one phase or unit identifier and, when it is
not unambiguous from the repository, the governing plan path. Examples:

```text
build-phase Phase 6a from docs/Engineering Documents/example-plan.md
build-phase Unit 15 from docs/governance/example-plan.md
```

Do not accept a range, `all`, or an implicit collection of phases. If the
identifier is absent or ambiguous, stop before changing files and request the
single missing value.

## Authoritative inputs

Read these inputs completely before implementation:

1. `AGENTS.md` and every applicable descendant instruction file.
2. `docs/plan-and-phase-standard.md`.
3. The governing parent plan, selected phase or unit packet, and every section
   that it incorporates by reference.
4. Applicable ADRs, contracts, process definitions, security rules, and
   repository validation commands referenced by the packet.

Never treat a harness adapter, chat history, status summary, or generated view
as authority over these inputs.

## Preflight

Before spending a build iteration or modifying the repository:

1. Identify yourself as the `Builder` role. Harness or model provenance is
   optional; the repository role is required.
2. Confirm every prerequisite of the selected phase/unit is complete, with
   its closure record or required maturity evidence present. Then confirm,
   from the closure record and evidence, that the phase/unit itself is
   not already completed. If a prior build was partial, resume from the
   highest maturity state actually proved instead of restarting, and
   record that you are resuming.
3. Confirm its packet uses the standard's complete sixteen-section scaffold,
   has an approved revision, and defines cumulative deliverable and Exit Gate
   identifiers.
4. Record the exact packet revision and current repository revision. A packet
   change invalidates the build input and requires renewed review/approval.
5. Inspect the worktree. Preserve unrelated changes and establish path and
   mutable-resource ownership before parallel work.
6. Confirm authorization boundaries. Planning text never authorizes secrets,
   deployment, destructive tests, production mutation, merge, or closure.
7. Check source drift, dependency availability, required model/reviewer class,
   protected gate tests, rollback viability, and evidence destinations.
8. If any safety-critical input conflicts or a gate is defective or
   infeasible, stop with the standard's applicable stop code; do not silently
   reinterpret the packet.

## Closed-loop execution

Follow Section 3 of the standard in order:

1. Select.
2. Expand.
3. Specify.
4. Code one coherent, independently reversible deliverable at a time.
5. Declare GitOps state and prove parent reachability when applicable.
6. Reconcile against the identified Argo CD target when applicable.
7. Run and observe workloads and dependencies when applicable.
8. Verify positive, negative, failure, retry, restart, security, isolation,
   recovery, and rollback behavior required by the Exit Gates.
9. Harden and obtain the required independent review.
10. Close only through a separate append-only closure record.

For every material capability, report all six exact cumulative states:
`Specified`, `Coded`, `Declared`, `Reconciled`, `Running`, and `Verified`.
Repository inspection and local tests cannot prove `Reconciled`, `Running`, or
live `Verified`. Use a per-state justified `N/A` only as permitted by the
standard.

## Builder loop

For each deliverable whose prerequisites are complete:

1. Implement only the approved outcome and paths.
2. Add positive, negative, and applicable failure-path tests.
3. Produce Immutable, Idempotent, and Repeatable delivery attestations and
   evidence.
4. Run the risk-tier-bounded self-check defined by the packet.
5. Give an independent Verifier the frozen packet revision, exact candidate
   revision/diff, protected tests, and sanitized evidence.
6. Fix reproduced findings at their owning layer and attack each fix directly.
7. Run the required independent adversarial review against the exact candidate
   revision. The Section 9 cap (five iterations by default, or the Section 14
   tier cap when the packet opts into the Agent-Team profile) is cumulative per
   packet and change. In an Agent-Team packet, a Tier B packet needs an
   owner-approved reason recorded in an ADR or the decision ledger before a
   fourth or fifth Tier 2 pass and before it spends more than half of its
   economic budget (Sections 14 and 18). At the cap or at an Agent-Team
   packet's economic budget, stop and report every remaining finding
   (`BLOCKED_REVIEW_CAP` or `BLOCKED_BUDGET` in an Agent-Team packet); continue
   only as Section 9 allows: an owner-approved split or redesign, or an
   owner-authorized higher cap or budget. A packet correction continues the
   same count.
   Any byte or packet change makes that verdict stale.
8. Hand the exact candidate to the Integrator. Merge remains an owner action
   and requires separate authorization, except an agent merge under
   `AGENTS.md` "Agent Merges During App Build".

The Builder must not change approved deliverable or Exit Gate semantics,
weaken protected tests, approve its own work, infer live maturity, use target
credentials outside its authorization, or merge/close on behalf of the owner (except as that section allows).

## Evidence and outcomes

Write durable, sanitized, revision-bound evidence to the locations declared by
the packet. Evidence must contain the fields and proof classes required by
Sections 7 and 16 of the standard. Never retain secrets or production tenant
data.

Stop with one truthful outcome:

- `PASS`: every mandatory gate in scope passed at its required proof class;
  required maturity is proved; independent review passed; rollback is viable;
  and the evidence manifest is complete for the exact tested revision.
- `PARTIAL`: authorized work produced valid progress, but one or more gates or
  later maturity states remain open. State the highest maturity actually
  proved and what is missing.
- `BLOCKED`: a dependency, authorization boundary, safety conflict, defective
  gate, isolation conflict, routing requirement, review stop condition, or
  evidence failure prevents safe progress. Include the applicable standard
  stop code when one exists.

`PASS` means build readiness only. It does not mean merged, live, or closed
unless the required independent evidence and separate closure record prove
those claims.

## Required final report

Report:

1. Builder role and selected phase/unit.
2. Frozen packet path/revision and tested repository revision.
3. Outcome: `PASS`, `PARTIAL`, or `BLOCKED`.
4. Deliverables changed and tests run.
5. Six-state capability maturity table.
6. Exit Gate results with proof classes and evidence paths.
7. Hardening and independent-review findings, fixes, attacks, tier, and verdict.
8. IIR attestation.
9. Rollback or forward-repair result.
10. Residual risks, authorization needs, and limitations.
11. Exact next owner action; never claim merge or closure without its evidence.

## Harness adapters

Harness adapters are discovery and argument-passing layers only. They must link
to this file and the standard, and must not copy or redefine the lifecycle,
maturity states, evidence rules, gates, or closure semantics.
