# Universal Build Workflow

**Version:** 1.1 · **Created:** 2026-10-22 19:22 UTC · **Revised:** 2026-10-22 22:14 UTC

> **Precedence note (AOG-1).** `AGENTS.md` is now the agents operating guide (version 3.0). It ranks above this document (guide 1.2), and this document applies only where the guide is silent. A citation below of "AGENTS.md Section N" uses the numbering of AGENTS.md 2.1; read it through the "Citation redirect" table in `docs/governance/agent-entry-points.md`.

Repository-owned entry point for building one approved plan phase or unit. Tool-neutral: Codex, Claude Code, Kilo Code, ChatGPT with repository access, humans, and other approved harnesses follow the same procedure (AGENTS.md, Agent Roles Are Tool-Neutral).

The authoritative policy is the [Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md). Repository authorization rules remain in AGENTS.md.

This file is a procedure and compatibility pointer (standard §8): it restates rules only to make them easy to follow and adds no policy of its own. The practice notes in the Test efficiently and Review efficiently subsections of workflow §7 are guidance on applying those rules well; they never override or narrow them.

If it conflicts with the standard or AGENTS.md, they control.

If no approved plan exists for the requested phase or unit, one is created using the framework in docs/plan-and-phase-standard.md before any build starts (§4 below).

Section references: "standard §N" is docs/plan-and-phase-standard.md; "profile §N" is the optional [Agent-Team Execution Profile](governance/agent-team-execution-profile-v6.md), which applies only when a packet explicitly opts in; "workflow §N" is a section of this file. In workflow §6 and §7, a bare "§N" is the packet section of that number in the v6 template; elsewhere a bare "§N" is a section of this file.

## 1. Invocation contract

Invoke with exactly one phase or unit identifier and, when not unambiguous from the repository, the governing plan path:

```
build-phase Phase 6a from docs/Engineering Documents/example-plan.md
build-phase Unit 15 from docs/plans/example-plan.md
```

Rules:

- Do not accept a range, `all`, or an implicit collection of phases. One unit per invocation (standard §2). If the identifier is absent or ambiguous, stop before changing files with outcome BLOCKED and request the single missing value. A missing identifier ends the run BLOCKED; it never waits open-ended and never guesses.
- The plan path is required when the identifier matches more than one packet anywhere in the repository; otherwise it may be omitted.

## 2. Authoritative inputs

Read completely before implementation:

1. AGENTS.md and every applicable descendant instruction file.
2. docs/plan-and-phase-standard.md and its packet template docs/templates/plan-and-closure-template-v6.md.
3. The governing parent plan, selected phase/unit packet, and every section it incorporates by reference.
4. The Agent-Team Execution Profile (docs/governance/agent-team-execution-profile-v6.md), when the packet opts into it.
5. Applicable decision-ledger rows (docs/evidence/gate-ledger.md), ADRs, contracts, process definitions, security rules, and repository validation commands referenced by the packet.

A harness adapter, chat history, status summary, or generated view is never authority over these inputs. Decisions exist only as binding ledger rows (AGENTS.md, Governing Decisions).

## 3. Roles and independence

Roles are defined in AGENTS.md (Agent Roles Are Tool-Neutral). This workflow uses them as follows; it creates no role. A new role is added only by a binding gate-ledger decision.

| Role | Who | Part in this workflow |
| --- | --- | --- |
| Owner | Human only | Approves plans by merging their pull request; authorizes mutations, credentialed reads, exceptions, cap changes and tier lowering; approves closure |
| Planner | Any approved agent running Claude Opus 5.5 (`claude-opus-5-5`) | Writes or materially revises the packet from the standard's scaffold (§4) |
| Builder | Any approved agent | Runs this workflow for exactly one phase or unit |
| Reviewer | Fresh session separate from the Builder's; the same agent or model may be used (AGENTS.md); a stronger reviewer is preferred where available | Adversarial plan review before Specified (Tier A/B) and review of the build candidate, including the final Verified checkpoint |
| Security Reviewer | Independent of Builder and Reviewer | Required security pass for Tier A, every AGENTS.md Section 12 trigger, every security-controlling path, and security-relevant Tier B work |

Independence minimums (standard §7–§8, AGENTS.md):

- No session approves its own substantive change. An agent merge is not an approval.
- Reviewer and Security Reviewer each run in a fresh session separate from the Builder's for that change. The same agent or model may be used (AGENTS.md); a stronger reviewer is preferred where available. Capability-class rules (`S`, `M`, `L`) apply only when the packet opts into the profile (profile §3; standard §11).
- The final Full Context Review uses a fresh reviewer: one that took part in no earlier review pass for that change and authored none of the packet, implementation, reviewed tests, or fixes. If none is available, stop; continuing needs a binding, expiring owner exception.
- Protected auth, tenancy, RLS, data-loss, migration, retry/idempotency, backup/recovery, rollback, governance, and evidence gates need a specification owner independent of the Builder; for Tier A and security-controlling gates, a gate-test implementer independent of both; and an approver independent of the feature Builder and the gate-test implementer (standard §8). The Builder never authors or modifies a protected executable gate test.
- Review records bind identity/session, independence, packet hash, and candidate SHA.

**Agent-Team profile.** When a packet opts in, profile §1 adds execution functions under these roles: Plan Reviewer, Test Designer, Gate-Test Implementer, Orchestrator, Verifier, Integrator, and Adversarial Reviewer. The Orchestrator is deterministic: it computes assignments, leases, counts, budgets, hashes, and stops from the approved packet and immutable event history, and never judges findings, changes code or gates, approves, merges, or uses target credentials (profile §4). Without opt-in, no orchestration, model-routing, or budget rules apply (standard §11).

## 4. Planning: when no approved packet exists

The Builder never builds from an unapproved or missing packet. When the selected phase or unit has none, the build run ends BLOCKED and planning runs separately:

1. **Write.** The Planner writes a complete plan from docs/templates/plan-and-closure-template-v6.md under docs/plan-and-phase-standard.md, as `docs/plans/<plan-id-in-lower-case>.md` (docs/plans/README.md). An outline or partial plan is not a valid Planner output. Review records and other evidence go in `docs/evidence/<plan-name>/`.
2. **Review.** For Tier A and Tier B, an independent Reviewer runs the adversarial Tier 2 plan review before the unit is marked Specified, reporting each attack and its result. The Planner revises until every material finding is closed or the plan-review cap is reached (standard §7: Tier A up to 3 passes and 2 revisions with the security role in the first and final pass, Tier B up to 2 passes and 1 revision, Tier C 1 pass); every revision gets a review pass. At the cap the owner approves the last reviewed revision with the open findings accepted (the Planner drafts the acceptance rows), allows one more revision and pass, or drops the plan. A plan that changes only repository process documents is Tier B for its plan review, except where standard §10 keeps it Tier A (authorization sections of AGENTS.md, standard §7, §10 and §12, `scripts/`, `.github/`, the manifest, any pin, any live security control, any Section 12 trigger). Tier C plans skip this AGENTS.md Tier 2 review, but their Specified proof still needs the independent adversarial plan-review record that standard §4 requires (one independent pass, standard §7).
3. **Report.** The Planner puts the owner report in the plan's pull request description and keeps it current: every finding ordered from most to least severe, with severity and status copied from the review records and linked to them, then every open decision with its options, their ramifications and a recommendation (standard §7). An accepted finding, a tier change or an exception is a ledger row in the same pull request.
4. **Approve.** After the review, the owner approves the plan by a message typed in an interactive session that names the plan ID, revision and commit SHA of the last reviewed revision; the agent in that session records it, quoted exactly, in `docs/evidence/<plan-name>/owner-approval-<UTC date>-rev<revision>.md` in the plan's pull request. The record also gives the UTC date and time of the message, the session, the plan file path, the full 40-character SHA and the plan blob at it, the standard version in force, whether the plan is created or revised, its Created and Revised date and time, the previously approved revision and full SHA (or "none"), the list of changes since then with their git diff range, and a copy of the owner report. The plan file is not edited at approval; its Status row keeps its reviewed value. A record that does not match the plan file at the named SHA is not an approval; `scripts/check-plan-approval.py` checks this in CI. The approval acknowledges every finding in the copied report. A bare "yes" or a relayed message never qualifies. Only the owner merges a pull request that adds or changes an approval record, and that merge also binds any ledger row in it (AGENTS.md, Plan approvals and review counts). The approval is not an authorization for any action. The review record holds the revision number and review-pass count.
5. **Build.** A later, separate build run uses the approved revision. A material revision (standard §1) stays in the same file and needs renewed review and approval.

**Planner model.** The Planner runs on Claude Opus 5.5 (`claude-opus-5-5`) and records its model (standard §1; AGENTS.md role table). A packet planned on another model cannot be approved. If that model is unavailable, planning stops until it returns or the owner records an expiring exception in the decision ledger; the profile allows no substitute (profile §3).

## 5. Preflight

Before spending a build iteration or modifying the repository:

1. Identify yourself as the Builder. Harness/model provenance is optional; the repository role is required.
2. Confirm every prerequisite of the selected phase/unit is complete, with its closure record or required maturity evidence present, and that evidence is still valid: check each prerequisite Exit Gate's validity and revalidation triggers (standard §5). A changed commit, artifact, target, material configuration, dependency contract, or acceptance method invalidates affected evidence unless the packet defines a narrower evidenced rule. Then confirm the phase/unit itself is not already closed. If a prior build was partial, resume from the highest maturity state actually proved and record that you are resuming.
3. Confirm the packet was approved by an owner approval record on main that quotes the owner's message, names the packet's revision and full commit SHA, and passes `scripts/check-plan-approval.py`, by the owner's merge of its pull request after review (packets approved before the approval-record rule), or by a binding approval row already present in the ledger at commit `ac50bb9f8cdd641d7db04d2c29bb486003024e67` and not reversed by a later row (AGENTS.md, Plan approvals and review counts; Governing Decisions). The approved packet is the plan blob the approval record names (the file content at its SHA; the plan file is not edited at approval), the file content at the approving merge commit, or the commit or blob the row names. If the record's owner report lists an open material finding, confirm each acceptance row for it binds. Confirm it uses the scaffold of the standard version in force at that approval (standard §12): for a packet approved under 6.0.0 or later, the sixteen-section scaffold and Decisions section. For a packet on an earlier scaffold, read each bare §N in workflow §6 and §7 as that scaffold's matching section, and record a field that version did not require as N/A with a reason and its alternative proof. Confirm it defines the deliverable and Exit Gate identifiers that version requires. Otherwise go to §4. Stop if an open decision blocks the selected phase or unit, and confirm the binding record of each closed decision it relies on.
4. Record the exact packet blob and repository revision. The packet's current blob (`git rev-parse HEAD:<packet path>`) must equal the approved blob from step 3. A packet change invalidates the build input and requires renewed review and approval.
5. Inspect the worktree. Preserve unrelated changes and establish path and mutable-resource ownership before parallel work; parallel work is allowed only when paths and mutable resources are disjoint (standard §2).
6. Confirm authorization boundaries. Planning text never authorizes secrets, deployment, destructive tests, production mutation, merge, exception, or closure. Mutations, credentialed reads, and tenant-data reads need the owner's authorization (AGENTS.md Section 12). Authoring or executing AGENTS.md Section 12 trigger work also needs the owner's prior authorization; the packet grants none (standard §6).
7. Confirm the packet defines timeout, retry, failure, and rollback behavior (standard §6) and, for every deliverable, a viable rollback or forward repair with verification (standard §3). A deliverable with no viable rollback or forward repair is not buildable.
8. Check source drift, dependency availability, the required reviewer and security-reviewer availability, protected gate tests, evidence destinations, and, using standing reads only, reachability of every live-verification target (cluster API, Argo CD, observability). An unreachable target is a preflight finding: live states cannot be proved this run.
9. If any safety-critical input conflicts or a gate is defective or infeasible, stop. Do not silently reinterpret the packet. When the conflict touches security, legal, tenancy, or recovery controls, report to the owner before continuing (AGENTS.md Section 0).

## 6. Closed-loop execution

Follow Section 2 of the standard in order: its ten steps run against the existing approved plan. Steps 1–3 were done by the Planner and proved by the plan review, so the Builder confirms them against the packet and does not redo them. Steps 4–10 are the build. Evaluate every step; record a step that cannot apply as N/A with a reason and alternative proof.

### 6.1 Confirm the approved plan (steps 1–3)

| Step | Where the approved packet already covers it | Builder confirms |
| --- | --- | --- |
| 1. Select | Document Control; §2 Preconditions and Dependencies; §3.4 Applicability; the unit's row in the parent's Unit Register; Execution authorization preflight | Approved by an owner approval record on main whose blob matches the packet (its Status row keeps its reviewed value), or, for a packet approved before the approval-record rule, Status is APPROVED (or ACTIVE when resuming) by the owner's merge; for a packet approved by an earlier ledger row, that row stands in for the Status cell (workflow §5, step 3); dependencies meet their required maturity; the unit row exists; every authority class the run needs is PRESENT in the current session, with that evidence kept in the run's evidence (workflow §6.3), not written into the packet |
| 2. Expand | §6 Deliverables; §13 Exit Gates; §14 Rollback; §16 Evidence Manifest destinations; the `<plan-stem>-id-registry.yaml` | Every deliverable and Exit Gate the run touches is identified (registered where the standard version in force at the packet's approval requires a registry; workflow §5, step 3), has an owner, test, evidence destination, IIR, and Repair entry |
| 3. Specify | §5 Invariants; §8 Technical Detail; §9 Failure Model; §10 Observability; §11 Security; §12 Migration; §7 Specified column | Specified is proved for each capability in scope, with its adversarial plan-review record |

Anything missing or wrong here is a planning defect, not build work. The run stops BLOCKED (CHANGE_REQUEST or PLANNING_BLOCKED under the profile) and the gap goes back to the Planner (workflow §4). A unit the parent plan lists but has not yet expanded into a packet is also Planner work.

### 6.2 Build (steps 4–10)

Honour the timeouts the packet defines: a timed-out step is recorded as a failure with elapsed time and last observed state, and is never retried silently.

4. Code one coherent, independently reversible deliverable at a time, as §6 Deliverables defines it.
5. Declare GitOps state and prove parent reachability when applicable.
6. Reconcile against the target named in Document Control, retaining target-bound revision, sync, health, identity, and UTC evidence. Check that Argo CD itself is healthy before trusting its verdict; a degraded Argo CD proves nothing.
7. Run and observe workloads and dependencies when applicable.
8. Verify each §13 Exit Gate by its stated method, proof class, and threshold, on the exact revision, including the failure, retry, restart, duplicate, security, isolation, recovery, and rollback behavior it requires.
9. Harden and obtain the required independent reviews (workflow §7).
10. Close only through a separate append-only closure record from the template (standard §9).

### 6.3 Where results are recorded

The packet is frozen for the build. The Builder never edits it, because any byte or packet change makes review verdicts stale (standard §7) and invalidates the build input (workflow §5, step 4). Results go outside the packet:

- evidence items, the review record of every pass, and the current-session authorization evidence, in the packet's evidence destinations, normally `docs/evidence/<plan-name>/` (workflow §8);
- the final report (workflow §10);
- the separate closure record, which holds the maturity table, Exit Gate results, Evidence Manifest, repair result, and review record (standard §9);
- docs/evidence/maturity-register.md (AGENTS.md, Maturity Register).

The parent plan's Unit Register row is updated from the closure record in a later change to the parent plan; that change never touches the frozen packet.

For every material capability in §7, report all six exact cumulative states: Specified, Coded, Declared, Reconciled, Running, Verified (standard §4). Repository inspection and local tests cannot prove Reconciled, Running, or live Verified. A justified N/A never proves a later state. Mirror stage in docs/evidence/maturity-register.md: the Builder records Reconciled and Running as dated standing-read snapshots; the Reviewer confirms Verified at the final checkpoint (AGENTS.md, Maturity Register).

## 7. Builder loop

The Builder works through the approved plan one deliverable at a time. Every step takes its instructions from the packet; the Builder adds nothing the plan does not say. A bare "§N" here is the packet section (see the reference rule at the top).

1. **Pick the next deliverable.** Take the next row of §6 Deliverables whose Dependencies are all met, in dependency order. Read its whole row: Outcome, Owner/layer/path, Risk/auth, Gate-test owner, Tests, Maturity, Exit Gate, Evidence, IIR, Repair, Closure. That row is the work order.
2. **Build exactly that row.** Implement only its Outcome, in its owning layer and paths. Respect §3.2 Out of Scope and §3.3 Prohibited Shortcuts and follow §8 Technical Detail and §5 Invariants. Anything the row does not cover is a change request back to the Planner, not extra build work.
3. **Write the tests the row names.** Add only its positive, negative, and failure-path tests, following Test efficiently below (§6 Tests, §9 Failure Model, §11 Security). Never author or modify a protected executable gate test: those belong to the owners named in §13 Protected Gate Ownership.
4. **Prove IIR as §8.6 describes.** Produce the Immutable, Idempotent, and Repeatable proof the row's IIR column requires, and write each item to the §6 Evidence destination (workflow §8).
5. **Self-check against the row's Exit Gates.** Run each §13 Exit Gate linked to the deliverable by its stated Method and Threshold. Each fix-and-rerun is one builder iteration, capped by the packet's risk tier: Tier A 5, Tier B 3, Tier C 1 (standard §7). At the cap, stop and report.
6. **Review cycle.** Repeat until a clean final Full Context Review or the review cap:

    1. Hand the Reviewer the frozen packet revision, the exact candidate revision and diff, the protected tests, and sanitized evidence.
    2. The Reviewer attacks the candidate against the plan: its §13 Exit Gates, §5 Invariants, §11 trust boundaries, and §14 Rollback. Where the packet is Tier A, §3.4 marks Security or an AGENTS.md Section 12 trigger, the diff touches a security-controlling path, or Tier B work is security-relevant, the Security Reviewer runs its pass too (Security review below).
    3. Fix each reproduced finding at its owning layer, attack the fix directly, and look for new weaknesses it introduced.
    4. Before the pull request opens, the owner acknowledges every material Tier A finding and every finding involving security, authorization, tenancy, secrets, or data loss; a finding accepted rather than fixed needs a separate acceptance row naming finding, scope, owner, expiry, compensating control, and closure condition (standard §7).
    5. Record every pass in the review record at the evidence destination (counter, pass type, packet hash, candidate SHA, reviewer and independence, findings, verdict), never in the frozen packet (workflow §6.3); the final passes' records go in the later change of step 7.

    Each pass uses a reviewer independent as workflow §3 requires (profile §3 routing when the packet opts in). Review caps by tier: A 11, B 5 (pass 4 or 5 needs a recorded owner-approved reason), C 1. The Section 7 cap is cumulative per packet and change. Counts follow the packet across sessions and reviewers; a packet correction does not reset them. Review is scaled by tier but never waived, and a required security pass is never removed by cap or budget exhaustion. At the cap, stop and report every open finding; continue only through an owner-approved recorded split, redesign, or higher cap. When the packet opts into the profile, its budget rules also apply (profile §2): budget exhaustion stops work (BLOCKED_BUDGET) and never removes a security pass, and a higher budget needs a recorded owner decision. Any byte or packet change makes the verdict stale.
7. **Record results outside the packet.** Write the deliverable's Exit Gate results, maturity states, evidence items, and review records to the destinations in workflow §6.3. The packet stays frozen. Write them before the final Full Context Review of step 6, so they are part of the exact candidate it sees. Any change after a final verdict, including adding a review record, makes that verdict stale (standard §7). So the records of the final Full Context Review and its security pass, each the reviewer's own report stored verbatim, and live evidence that can exist only after merge (Reconciled, Running, live Verified) go in a separate later change, never in the reviewed candidate. That change adds only these records and evidence, under the packet's evidence destinations and docs/evidence/maturity-register.md; it never edits an earlier record, and any other path makes it a new candidate that needs its own review. Each stored report names the reviewed SHA and packet hash it covers. The Reviewer checks that change at the Verified checkpoint, and no one cites it as a verdict before then.
8. **Hand over for merge.** Pass the exact reviewed candidate on for merge. Before merge, the pull request's head on GitHub (`gh pr view <n> --json headRefOid`) must equal the reviewed SHA, and an agent merge is pinned to it (`gh pr merge <n> --match-head-commit <reviewed SHA>`); any other head makes the verdict stale. Merge remains an owner action, except an agent merge under AGENTS.md "Agent Merges During App Build", which is a record only, not an approval. Then return to step 1 for the next deliverable.

The Builder must not change approved deliverable or Exit Gate semantics, weaken protected tests, approve its own work, infer live maturity, use target credentials without the owner's current-session authorization (AGENTS.md Section 12; the packet's Execution authorization preflight describes the planned boundary and never grants authority, and current-session evidence goes to workflow §6.3), or merge on behalf of the owner except under AGENTS.md "Agent Merges During App Build". The Builder never closes a phase or unit.

### Test efficiently

Test exactly what the plan requires, once, at the cheapest level that proves it. Never cut a required test to save time.

- **Scope.** Write a test only for an assertion the row or its §13 Exit Gates make, or a failure listed in §9 Failure Model. Areas §3.4 marks No get no tests. Nothing out of scope is tested.
- **One test per assertion.** Each test proves one Exit Gate assertion or invariant and names it. Don't write two tests that prove the same thing, and test the invariant itself, not a proxy for it (AGENTS.md Section 11).
- **Reuse first.** Extend an existing test that already covers the path instead of adding a near-copy. Protected gate tests are run, never duplicated.
- **Lowest sufficient proof class.** Use the proof class the Exit Gate states and no higher: static before unit before integration before isolated_runtime before live_runtime. Live checks run only where a gate needs Reconciled, Running, or live Verified. Never report a lower class as a higher one.
- **Cheap first, stop on failure.** Run in AGENTS.md Section 11 order (static, unit, integration, adversarial, recovery) and stop at the first failure; don't run expensive stages on a candidate that already failed.
- **Rerun only what a fix touches.** After a fix, rerun the tests for the fix and every affected caller, consumer, contract, gate, and invariant. Run the full Exit Gate set once on the final candidate, and again if the candidate changes.
- **No lowering.** Tier A work, security-controlling paths, protected gates, and recovery tests keep every test the standard requires; efficiency never removes them.

### Review efficiently

Spend review effort where it finds defects at the lowest cost. Efficiency never removes a required review, security pass, protected gate, or recovery test (standard §7, §10).

**Before any review**

1. **Catch defects in the plan.** A defect fixed in the plan costs one edit; fixed after the build it costs code, tests, evidence, and re-review. Use the strongest available reviewer for the adversarial plan review. Batch it: all findings in one pass, all corrections approved in one owner merge.
2. **Machines first.** Run CI, validators, linters, and static checks before any model review. They count as zero review passes; a reviewer never spends a pass on what CI catches.
3. **Small candidates.** One focused pull request per deliverable (standard §3). Review cost grows with diff size, and every re-review repeats it.
4. **Hand over everything up front.** The Reviewer gets the frozen packet revision, exact candidate SHA and diff, protected tests, sanitized evidence, and the finding history.
5. **Freeze before the final review.** Any byte change makes the verdict stale, so finish formatting, renames, and cleanups before the final Full Context Review.

**During review**

6. **Full, delta, full.** The first and final passes are Full Context Reviews. Passes between them are Delta Reviews of the fix and every affected caller, consumer, contract, gate, and invariant. The next pass is full when a fix expands scope, touches a Tier A area, or changes a protected gate, migration, or security control (standard §7); otherwise a Delta Review may be used.
7. **Match the reviewer to the pass.** Use the strongest available reviewer for Full passes; Delta passes may use the same agent or model; the final pass uses a fresh reviewer (workflow §3). Under the profile, follow profile §3 routing (for example, a Tier B Delta Review may use class M when independent and not weaker than the Builder).
8. **All findings, one pass.** The Reviewer reports every finding it can find; the Builder fixes them all before the next pass.
9. **Findings come with a reproducer.** A material finding states a reproducible failure scenario (standard §7) and, where possible, a failing test or script anyone can run, so reproduction is mechanical and decided by neither side alone. A finding that does not reproduce is retained as UNCONFIRMED with an owner and expiry and is not fixed blindly. Under the profile, a security, authorization, tenancy, secret-custody, or data-loss finding first gets a second attempt by a different method (profile §5).
10. **Re-attack only what changed.** After a fix, rerun only the affected tests (Test efficiently above). Run the full Exit Gate set once on the final candidate, and again if the candidate changes.
11. **Security pass in parallel.** Where required, run the security review on the final candidate alongside the final Full Context Review. Reserve its pass inside the cap from the start. Any byte change after it needs a new security verdict on the exact final candidate.

**Counting and stopping**

12. **Tier honestly.** Take the higher tier when unsure; a reviewer may raise it (AGENTS.md Section 14; standard §10). Never lower a tier to save cost; lowering needs a binding decision-ledger row (standard §10; AGENTS.md, Governing Decisions).
13. **Stop loops early.** If the same finding returns after two fixes, stop and escalate to the owner instead of spending passes (BLOCKED_OSCILLATION under the profile).
14. **Caps are ceilings, not targets.** Stop at the first clean final Full Context Review.

Illustration, not a target:

| Tier | Usual shape | Passes used |
| --- | --- | --- |
| C | CI, then one Full Context Review by a fresh reviewer | 1 of 1 |
| B | CI, Full (strongest available), fix all, Delta, final Full (fresh); security pass in parallel if relevant | about 3 of 5 |
| A | CI, Full (strongest available), fix all, Deltas (a Tier A fix forces Full), final Full (fresh) plus the independent security pass | as few as findings allow, of 11 |

### Security review

**When:** Tier A, every AGENTS.md Section 12 trigger, every security-controlling path (AGENTS.md Section 14), and security-relevant Tier B. **Who:** the Security Reviewer, independent of Builder and Reviewer, in a fresh session, reading the repo and plan itself.

1. **Scope.** Start from the controls §3.4 and §11 name and the security-controlling paths the diff touches, then attack any other control the change could affect. A control the plan omits is reported as a planning defect (standard §7).
2. **CI first.** Secret scanning, pins, security lints, RLS and negative/mutation tests run in CI and cost no pass.
3. **At the end.** Run on the final candidate, in parallel with the final Full Context Review. Its slot is reserved inside the cap and never dropped. Any byte change after it needs a new security verdict on the exact final candidate, counted inside the cap.
4. **Attack.** Run §11's named bypass tests, then try to defeat each control in scope. Report every attack and its result.
5. **Reproduce.** Each finding ships a failing test or script where possible. A security, authorization, tenancy, secret-custody, or data-loss finding that does not reproduce gets a second attempt by a different method before it is marked UNCONFIRMED (profile §5, when opted in). An UNCONFIRMED security finding is still retained with an owner and expiry and acknowledged by the owner (standard §7).
6. **Fix and close.** Re-check the fix and every control it affects on the new exact candidate. The owner acknowledges security findings as decision-ledger rows before the pull request opens (standard §7).

## 8. Evidence

Write durable, sanitized, revision-bound evidence to the destinations declared by the packet, normally `docs/evidence/<plan-name>/`. Evidence must contain the fields and proof classes required by Sections 5 and 9 of the standard. Every retained evidence item records:

- packet path and revision;
- tested commit and image digest when applicable;
- target identity and UTC window;
- exact sanitized invocation;
- proof class (static, unit, integration, isolated_runtime, or live_runtime), complete safe result, sanitization metadata, and verdict;
- limitations and retention; and
- SHA-256 or immutable location when needed.

Never report a lower proof class as a higher one. Evidence never contains secrets or production tenant data; on unexpected discovery, apply AGENTS.md stop-on-discovery and do not retain, repeat, or quote the value. Corrections create successor evidence; they never rewrite retained output. When resuming, link the evidence the new items supersede.

## 9. Outcomes

Stop with one truthful outcome:

- **PASS** — every mandatory gate in scope passed at its required proof class; required maturity is proved; the required independent reviews passed on the exact candidate; rollback or forward repair is viable and tested to the required risk, as the packet defines (standard §9); and the evidence manifest is complete for the exact tested revision.
- **PARTIAL** — authorized work produced valid progress, but one or more gates or later maturity states remain open. State the highest maturity actually proved and what is missing.
- **BLOCKED** — a missing or unapproved packet, dependency, authorization boundary, safety conflict, defective gate, isolation conflict, unreachable live target, unavailable required reviewer, routing requirement under the profile, review stop condition, or evidence failure prevents safe progress.

**Stop codes.** When the packet opts into the Agent-Team profile, report the matching profile §7 code (for example PLANNING_BLOCKED, BLOCKED_DEPENDENCY, BLOCKED_REVIEW_CAP, BLOCKED_BUDGET, STALE_REVIEW, AUTHORIZATION_REQUIRED). Otherwise state the reason in plain words; this file defines no codes of its own.

PASS means build readiness only. It does not mean merged, live, or closed. Closure needs the separate closure record with human repository-owner approval (standard §9).

## 10. Required final report

1. Builder role and selected phase/unit.
2. Frozen packet path/revision and tested repository revision.
3. Outcome: PASS, PARTIAL, or BLOCKED, with the profile stop code when one applies.
4. Deliverables changed and tests run.
5. Six-state capability maturity table.
6. Exit Gate results with proof classes and evidence paths.
7. Hardening, independent-review, and security-review findings, fixes, attacks, tier, pass counts, and verdict.
8. IIR attestation.
9. Rollback or forward-repair result, against the packet's Repair method.
10. Residual risks, authorization needs, and limitations, with factual claims labelled per AGENTS.md Section 1 where a decision or gate relies on them.
11. Exact next owner action. Never claim merge or closure without its evidence.

## 11. Harness adapters and changing this file

Harness adapters are discovery and argument-passing layers only. They link to AGENTS.md, the standard, and this file, and never copy or redefine lifecycle, maturity, evidence, review, authorization, or closure rules. Conformance is machine-enforced: scripts/check-build-phase-adapters.py pins each adapter to an exact template and rejects any other harness or instruction file that mentions build-phase.

This file is pinned by SHA-256 in that checker. Any change to it must update the pin in the same reviewed change. The checker is a security-controlling path (AGENTS.md Section 14), so that change is Tier A work with an independent security review. A change to the standard that alters a rule restated here updates this file in the standard's activation pull request (standard §12).
