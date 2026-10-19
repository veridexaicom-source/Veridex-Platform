# Proposal: fix the agent-lessons plan's citations of unregistered identifiers

Status: a short proposal written by the planner of `VERIDEX-PLAN-ID-REGISTRY` for the owner. It is not part of Plan A, edits no agent-lessons file on the Plan A branch, and binds nothing. The owner can send it as its own pull request. This text is evidence, not a plan.

## Problem (`VERIFIED`, read on `origin/main` and in the open pull request list)

`docs/governance/agent-lessons-plan.md` (`VERIDEX-AGENT-LESSONS`, Section 6.1) says that any new deliverable or gate uses `D.AL.7` or `EG.AL.7` "and later". Neither identifier is in `docs/governance/agent-lessons-plan-id-registry.yaml`, which registers `D.AL.1` to `D.AL.6` and `EG.AL.1` to `EG.AL.6` only. Standard Section 6 says every identifier MUST be claimed in the registry before it is referenced "in any plan, packet, evidence record, or PR". The existence half of that rule is deterministic. Plan A's validator checks it only in the Section 6 and 13 table cells (rule `REG-5`), so the prose citation does not turn CI red; the current state is carried as a grandfathered entry of exception A3 until 2027-01-31 (Plan A Section 1.1). The owner mandated a separate, immediate fix.

Other references to the same two identifiers exist in evidence reports; evidence is append-only history and is not edited.

## Options

| Option | Change | Effect on the append-only registry | Cost |
| --- | --- | --- | --- |
| A (simplest) | In Section 6.1 of the plan, replace "uses `D.AL.7` or `EG.AL.7` and later" by wording that names no identifier, for example "uses the next scoped identifier of scope `AL`, registered in the plan's registry before it is referenced". Nothing else changes | None. The registry file is untouched | A plan revision (a one-sentence edit) |
| B | Append two entries to the registry, `D.AL.7` and `EG.AL.7`, as `active` placeholders, and keep the plan text | Two appended entries (allowed: append-only, new numbers); no existing entry changes. The plan then has registered but unused identifiers; Plan A's `INT-1` contiguity treats a registered entry with no row as acceptable only if the validator is told so, which the contract does not currently allow | A registry change plus the plan revision, and a rule decision about unused entries |

Recommended: option A. It removes the unregistered citation without inventing deliverables, touches only prose, and leaves the registry append-only history intact.

## Process the owner must follow (the planner does not do any of it)

1. The agent-lessons plan is under owner approval: pull request #689 (ledger row for AL-1 revision 2) is open at the time of writing, and revision 2 is the revision it approves. A text edit to an approved plan is a new revision (2.1) with its own review and owner approval, so send this fix after #689 merges, as a revision of the plan, not as a quiet edit.
2. Open one pull request that changes only `docs/governance/agent-lessons-plan.md` Section 6.1 (option A) and bumps the plan revision. Per the plan's own rules it needs the same independent review as any plan revision; the plan reviewer should check that no other sentence cites a `D.AL.7` or `EG.AL.7`.
3. After it merges, Plan A's grandfathered A3 entry for this case can be struck from the successor row; the A3 expiry of 2027-01-31 stays for the other A3 rules.
4. Registry: no change under option A. Under option B the registry is append-only and the two appended entries need their claims-index line to exist already (`AL`, seeded by Plan A's `D.IDR.2`).
