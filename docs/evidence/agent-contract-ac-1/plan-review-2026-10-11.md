# Tier 2 Plan Review — Agent Contract Consolidation Plan (iteration 1)

| Field | Value |
| --- | --- |
| Role | Tier 2 Plan Reviewer (independent, adversarial, read-only) |
| Target | `docs/agent-contract-consolidation-plan.md` revision `0.1.0` |
| Plan SHA-256 | `e9e603e201e0bf475df1585fe360d0e7cf2c89447760f4c7db239c075288d024` |
| Baseline | `origin/main` 5f0eedd3 (fetched 2026-10-11); no change to the governing files since 331ec2e9 |
| Verdict | **FAIL** (bound to revision 0.1.0) |
| Iteration | 1. The cap is 5 under the non-profile Section 9 loop; finding F10 says the Agent-Team cap would be 11 |
| Independence limit | Reviewer was Opus 5.5, the same model family as the plan's main drafter. This gives separate-context independence only (standard Section 9 tier 1), not model diversity. A different-model or human review is still needed |
| Verified by the session lead afterwards | F5 (checker pin on `AGENTS.md` at `scripts/check-build-phase-adapters.py:45`), F13 (O47 exists on `origin/feat/unit-15-d6-sops-migration`, not on `origin/main`), F14 (the plan's citation counts do not match the repository) |

Labels follow `VERIFIED` / `DOCUMENTED` / `ASSUMED` / `UNKNOWN`. Findings are the
reviewer's, reproduced here; the session lead independently confirmed only
those named above.

## Blocking findings

**F1 — Section 12 authorization narrowed to "mutation" (plan §8.3 row 12, §12).**
v1.5 §12 requires authorization "before proceeding". The plan requires it only
before executing a mutation and lets read-only inspection proceed.
- Scenario A: under the auth/secrets trigger an agent may decode a Secret, run
  `sops -d`, run `b2 account authorize` or `SELECT` tenant rows without
  authorization, because each is "read-only". The standard's preamble
  (lines 40-43) says authorization to author or review does not authorize
  credential use. The repository has a record of secret exposure through
  agent-directed reads (B2 key, 2026-09-29; DOCUMENTED, private memory).
- Scenario B: "mutation" is undefined. Repo docs say merging a GitOps change
  is the deployment (`docs/data-plane/veridex-derived-network-policy-enforcement.md:7`),
  so an agent with merge rights could merge a Cilium change believing no
  Section 12 authorization applied.
- Citations depend on the old meaning (for example
  `temporal-worker-service-plan.md:306`, `unit-52-forwardauth-plan.md:18`).
- Fix: keep "before proceeding" for authoring, merging and deploying. Define
  mutation to include git push or merge to reconciled paths, Ansible runs,
  workflow dispatch, DNS and cloud changes. Do not exempt credentialed or
  tenant-data reads.

**F2 — Redirects keep pointers, not meaning (Invariant 4, §3.2, §12).**
Revised sections change meaning for existing citations: §0 (OD-2; for example
`.claude/skills/veridex-gate/SKILL.md:118`, `docs/security/route53-dns01.md:36`),
§12 (F1), §14 (nine-part response, hardening loop) and §1 (labels narrowed).
§3.2's premise that redirects make citing-file edits unnecessary is false for
every revised section. Fix: EG2 must classify each citation of a revised
section and confirm the meaning survives, or edit or annotate the file.

## Major findings

**F3 — "Word for word" claim exceeds its coverage (Invariant 2 vs §11).**
Invariant 2 covers sections 2, 6, 7, 8, 9, 13, 15. §11 claims all security,
GitOps and recovery rules are word for word. §4, §12 and §0's "must not weaken"
sentence are not covered, and all three are revised. §8 is word for word but
OD-3 changes its practical effect (F4). §3.3 already forbids the claim without
the D4 diff.

**F4 — OD-3 makes emergency mutations operable and is rated too low (§15).**
v1.5 leaves the authorizer blank, which fails closed. Naming the owner makes
`kubectl patch` and cluster-admin emergencies possible on one chat line, in a
single-account setup (approvals = 0; DOCUMENTED). The rationale is wrong: the
standard's scoped-exception power (lines 26-31) cannot "bypass required
authorization, or override platform safety constraints". The plan does not say
where the record lives or that relayed or agent-sent authorization is invalid.
Fix: rate it Major; require the owner's own message, written to an append-only
location before execution, with an expiry, and recorded in the ledger before it
takes effect.

**F5 — The adapter checker pins `AGENTS.md` and the adapter wording (D3/EG2, §3.1).**
`scripts/check-build-phase-adapters.py:45` pins `AGENTS_SHA256`; CI runs it with
`--strict` (`ci.yml:223`). Mutation test: appending to `AGENTS.md` fails with
"differs from the pinned revision"; a redirect row in `.claude/CLAUDE.md` that
mentions "Universal Build Phase" fails with "mentions build-phase". The script
and its test are in no deliverable path, so EG2 cannot pass as scoped. Fix: add
the pin update to D1/D3 (CODEOWNER path) and forbid build-phase wording in the
redirect table.

**F6 — Precedence list drops levels and contradicts itself (§8.3 row 0, Invariants 3 and 5, Preamble D).**
It drops v1.5 level 5 "Repo policies / ADRs" and descendant instruction files
(`agent-skills/AGENTS.md`, `agent-skills/CLAUDE.md` exist; `build-workflow.md:31`
names descendants). It says adapters "may add" in §0 but "tool paths only" in
Invariant 5. `veridex-gate/SKILL.md` copies the §12 trigger list (:229), adds a
stricter per-action rule (:233-237) and calls `.claude/CLAUDE.md` "the
repository contract" (:11), but `.claude/skills/` is outside D3.

**F7 — OD-2 "minor conflict" is undefined (OD-2).**
"Note it and follow the higher source" is meaningless for evidence conflicts
(repo vs live, ledger vs evidence), which v1.5 §0 covers. The §12 trigger list
omits RLS, RBAC, admission policies, TLS and Argo/GitOps, and repo docs already
stretch it (`docs/security/p1-scheduled-drift-check.md:99`). The agent decides
what is minor. Scenario: a plan uses a relaxed RLS test configuration contrary
to §8, and the agent notes it and proceeds. Fix: always stop on evidence
conflicts and on conflicts touching §4/§8/§9/§13/§15; say who classifies minor.

**F8 — OD-6 narrows hardening too far (OD-6).**
An ad hoc edit to `kubernetes/cluster/policies/rbac-guard.yaml` or an admission
policy, not a literal §12 trigger, would be recommended with no attack pass.
This also conflicts with the owner's recorded preference to harden any coding
step (DOCUMENTED, private memory). Cross-references to the removed one-question
cap dangle (`.claude/CLAUDE.md:142`, `:131`).

**F9 — Decisions rest on chat; the ledger row comes after the build (§8.1, D1, D5).**
The standard says chat is not a system of record (lines 62-63) and decisions
belong in the ledger (64-65); the local Governing Decisions text forbids
inferring decisions from chat. Fix: merge D5 first, or make it the first
reviewed commit, before D1 is built.

**F10 — Risk tier and review structure (§6, §8.7, §11).**
Tier B scope is core services and APIs. This change rewrites the controls that
gate Tier A work (standard line 651). Recommend Tier A for D1/D2 with a
security-specialist pass. §8.7 says the Agent-Team profile is not used yet
cites Tier B and a Tier 2 review; the "5" is the non-profile Section 9 cap while
standard §14/§18 gives 11. "Tier ≥ 1, different model" is self-contradictory
(tier 1 is the same model). §11 requires a security review but no deliverable,
gate or reviewer is assigned. D3 is Tier C though it edits governance adapters
(standard lines 349-350).

**F11 — Rollback claims are wrong in two cases (§14).**
If D1 carries the Governing Decisions section (allowed by §2), a revert deletes
the O17 ledger-authority rule; `main` has only three sections. "Point of no
return: none" is wrong: documents written after merge that cite
"AGENTS.md §N" dangle after a revert, and §14.5 does not check for them. The
revert must also restore the checker pin (F5).

**F12 — Overlap with other plans (Document Control "Parent plan: None").**
The plan overlaps the ACTIVE `docs/governance/multi-agent-governance-plan.md`
(its D2 owns `CLAUDE.md` and `agent-entry-points.md`) and the AL-1 agent-lessons
plan, which defers precedence to `AGENTS.md` (`agent-lessons-plan.md:80-81`).
`agent-entry-points.md:9` and `artifact-authority.md:5` become stale and are
out of scope.

## Minor findings

- **F13 — O47 is not free.** O47 already exists on
  `origin/feat/unit-15-d6-sops-migration` (open PR #591). The plan's assumption
  is wrong, not just unconfirmed.
- **F14 — Citation counts are wrong.** `git grep -l` on `origin/main`: "CLAUDE.md §"
  matches 84 files (27 evidence, 57 other); including "Section/section/Sec."
  forms, 125 files (42 evidence, 83 other). Fifteen ledger rows cite CLAUDE.md
  (O5, O12, O13, O16, O18, O19, O22, O23, O35-O38, O40, O43, O44), not three.
  Python scripts also cite it (`scripts/lint-ksops-overlay.py:7`,
  `scripts/test-object-safeguards-admission.py:280`). The plan's "62 + 27"
  matches neither pattern.
- **F15 — OD-1 rationale is a misreading.** Standard line 492 is a placeholder
  inside the scaffold's §8.7, a rule for plan text; it does not forbid labelling
  every claim. Narrowing to "material" is a relaxation, and "material" is
  undefined.
- **F16 — §8.3 inventory gaps.** Missing: §0 "do not restate this ordering
  elsewhere"; the §12 authorizer ("from the user" vs owner) and ranking for
  non-owner users; §14 "only then give the recommendation; it still needs
  authorization where Section 12 applies". EG1 is measured against an
  incomplete checklist.
- **F17 — Gate testability.** D4's diff pins no v1.5 source SHA, extraction
  command or normalization rule, and the "listed fixes" list is empty or
  undefined. EG2 "resolves correctly" cannot be falsified for meaning. EG4 is
  reviewed by the same owner who authors D5. No CI check prevents renumbering
  of §0-16.
- **F18 — Harness claims.** `agent-entry-points.md` says Kilo needs
  configuration and Cursor/Copilot need a thin adapter; none exists for Copilot
  or Cursor on `main`. `.codex/config.toml` and `.kilocode/mcp.json` are MCP
  configs, not instruction adapters. Gemini commands exist under
  `agent-skills/.gemini` (the harness reads `GEMINI.md`; DOCUMENTED). The
  `agent-skills` commands are vendored upstream code.
- **F19 — OD-4 Terraform.** The ledger on `main` has no Terraform mention
  (VERIFIED), so the UNKNOWN can be resolved. The only source is private memory,
  so D5 needs a fresh owner confirmation.
- **F20 — Evidence and sizing.** The manifest omits the second and third review
  records, this review record and CI run IDs. The "about 10%" size target is
  untestable (combined size today 2,302 + 15,956 bytes). The validation-order
  relaxation leaves stage choice to the agent for ad hoc work with no Exit Gates.

## Attacks that found no problem

- Governing files unchanged between 331ec2e9 and 5f0eedd3.
- `main` has three `AGENTS.md` sections; root `CLAUDE.md` holds only two imports.
- The eight `agent-skills` `.toml` adapters exist; latest ledger ID on `main` is O46.
- Standard line 159 defines Repeatable; line 492 is the label line;
  `build-workflow.md:77` requires a closure record.
- Governing Decisions exists only in the local checkout.
- `main`'s `lint-plan-template` (including `--require-canonical`) and
  `lint-plan-integrity` both pass on the plan.
- CI path filters (`classify-ci-changes.sh:33,36`) run the plan job for
  `AGENTS.md`, `CLAUDE.md` and `.claude/*`; CODEOWNERS covers all three.
- VR-1 anchors hash ledger rows one at a time, so appending D5 does not stale them.
- v1.5 contains no old-provider name, so carry-over will not trip `lint-provider-drift`.
- Combined size 18.3 KB is under Codex's documented 32 KiB default.
- §15 has 10 prohibitions as stated; the DR runbook is still absent on `main`.
- Placing owner requirements below the standard and ledger fits the standard's
  controls clause and O17.

## Claims not verified

- The owner's chat approval of OD-1 to OD-7 — UNKNOWN (no record).
- Contents of the earlier second and third reviews — UNKNOWN.
- Whether Kilo, Cursor and Copilot load `AGENTS.md` at runtime — DOCUMENTED/ASSUMED.
- Live branch protection and whether CODEOWNER review is independent with one
  account — UNKNOWN (standard lines 684-685).
- Whether the Terraform decision is recorded outside the ledger — UNKNOWN.

## Recommended disposition

Planner revises the plan to 0.2.0, fixing F1-F12 first, then a different-model
reviewer reviews it. The plan stays `DRAFT`; no build may start.
