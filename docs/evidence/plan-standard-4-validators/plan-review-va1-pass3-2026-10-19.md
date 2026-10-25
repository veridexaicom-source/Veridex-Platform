# Tier 2 plan review, pass 3: VERIDEX-PLAN-STANDARD-4-VALIDATORS (VA-1)

| Field | Value |
| --- | --- |
| Reviewed | PR #679, head `16f8c9db3a428c54f01c346db59923353eebeb09`, plan revision 2.2 (`DRAFT`), and its registry `docs/governance/plan-standard-4-validator-alignment-plan-id-registry.yaml` |
| Base | `origin/main` at `25af342e` (fetched 2026-10-19; merge-base of the PR is `3a75f034`). Context files read from `origin/main` |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review (standard Section 9.1), pass 3 of 5 (default cap, standard Section 9) |
| Reviewer | Fresh Claude Code subagent session, model `claude-opus-5-5` (Opus 5.5). Did not write the plan and did not run passes 1 or 2 (those were run by a Sonnet 5.5 session). Planner model is `UNKNOWN` to this reviewer, so Tier 2 independence (different model from the planner) is not proven here; Tier 1 (separate context) is |
| Date | 2026-10-19 (UTC time of day not captured) |
| Verdict | **CHANGES REQUESTED.** Not ready for Specified. Pass 1 and pass 2 findings are closed in text, but the 2.2 record-first redesign introduces new material findings (4 High, 6 Medium) |

Scope: the plan and registry at the exact SHA; `AGENTS.md`; `docs/plan-and-phase-standard.md` 4.0.0 (Sections 1, 6, 9, 9.1, 9.2, 11, 13.1, 14, 15, 18, 19, 20, 21); `docs/build-workflow.md`; gate-ledger row O79; `.github/CODEOWNERS`; `.github/workflows/ci.yml`; `scripts/lint-plan-integrity.py`; `scripts/lint-plan-template.py`; the Status and Section 6 path cells of the approved plans on `main`. No code exists yet; findings are about the plan as a build specification.

## Mechanical checks (run from a worktree of the exact SHA, since removed)

| Check | Result |
| --- | --- |
| `git rev-parse pr-679-p3` | `16f8c9db…` (matches) |
| `lint-plan-template.py --require-canonical` | Pass |
| `lint-plan-integrity.py` | Pass (vacuous: no `D<n>` rows, as the plan states) |
| `check-agent-contract.py` | Pass |
| `check-build-phase-adapters.py --strict` | Pass |
| Registry cross-check (script, PyYAML safe load) | 14 entries, no duplicates, all `active`, scope `VA` declared, D and EG numbering contiguous 1..7, 12 unique aliases. Every `D.VA`/`EG.VA` cited is registered; every registry ID is cited. **But** the plan also cites `D.AUTH.1` and `D.EXAMPLE.1` (Section 8.2 examples), which are not registered (see M5) |
| Every D has one EG; every EG maps to one D | Yes (D.VA.n ↔ EG.VA.n); no dependency cycle; D.VA.5 before D.VA.2 to D.VA.4 is consistent with Section 8.1 |

## Closure check of earlier findings

| Finding | Result at `16f8c9db` |
| --- | --- |
| F1 stale premise | Closed. O79 cited; 4.0.0 basis; scoped IDs with registry |
| F1b Status text conflict | Open as owner item OO-1 (correctly not a planner fix) |
| F2 CODEOWNERS | Closed in plan (D.VA.5, EG.VA.5) |
| F3 trusted fields | Closed for `fix_paths` (git-derived). New object-availability defect in the same rule: H1 |
| F4 base cases | Closed (8.4 base rules) |
| F5 `--no-base` | Closed (GEN-1) |
| F6 INT-2 | Closed (one-time EG.VA.3) |
| F7 rule gaps | Closed (REV-5, REV-6, REV-9, REV-10) |
| F8 schema fields | Closed for the three named fields; other Section 9 MUST fields are still missing: M3 |
| F9 which packets | Partly regressed: the answer applies Agent-Team-only rules (Tier B pass 4/5 reason, Delta Routing) to packets without a charter: M2 |
| F10 to F13 | Closed |
| G1 records in PR description | Closed: records are merged to `main` in their own evidence PR; the description is out of the trust path |
| G2 opt-in by presence | Closed in intent by REV-13, but the trigger set is not decidable and can deadlock (H3), can be dodged by a rename (M1), and the CI wiring can still skip it (M4) |
| G3 cap continuation | Closed for the stop-label route. A new bypass (open a new PR number) resets the count: H2 |
| G4 Tier A path list | Closed (built-in `governed_paths`) |
| G5 silent default base | Closed (GEN-1) |
| G6 CODEOWNERS claim | Closed (wording plus EG.VA.5 read) |
| G7 deliverable binding | Partly closed: `deliverable` field added, but REV-13 matches "registered paths" and registry entries have no path field (H3) |
| G8 script injection | Closed (no PR text input; grep in EG.VA.7) |
| G9 Verifier role / size | Closed |
| G10 revision label, R order | Closed (Section 16 shows 2.2; R1 to R9 in order) |

## New findings

| # | Sev | Finding | Evidence (label) | Required change |
| --- | --- | --- | --- | --- |
| H1 | High, material | **The force-push path the plan claims to handle makes the gate fail closed forever.** REV-2 runs `git diff <previous candidate_sha> <candidate_sha>` and REV-13 re-runs REV-1 to REV-10 "for the whole chain". CI fetches only `main` and `+refs/pull/*/head` (8.3). After a force-push or rebase the earlier `candidate_sha` is on no ref, so it is not in the CI clone; REV-2 cannot run, the chain fails, and no append-only record can repair it. The only way out is a new PR number (which then becomes H2). Push-to-`main` runs fetch no PR refs at all, so REV-3's reachability check on a newly merged record cannot resolve there. Section 8.6 also claims results reproduce "from a clean checkout with full history", but a clone has no `refs/pull/*` and no force-pushed-away commits | `VERIFIED`: plan 8.2 (force-push bullet), 8.3 (fetch list), 8.4 REV-2, REV-3, REV-13, 8.6. Demonstrated with a local git fixture: commit A pushed as branch and `refs/pull/1/head`, branch force-pushed to B, then a fetch of `+refs/heads/*` and `+refs/pull/*/head` gives "A (earlier candidate_sha) is MISSING", B present (git 2.50.1). That GitHub would serve A by explicit SHA until GC is `ASSUMED` and is not in the plan's inputs anyway | Make every candidate durable and fetchable, e.g. the reviewer pushes an immutable `refs/review/<plan>/<deliverable>/<NN>` ref per pass and CI fetches `refs/review/*`; or store what later passes need (the computed path set and a tree hash) so revalidation never needs an unreachable object. When the new head is not a descendant, require `full` without needing the old object. Define the fetch set for push events. Add a fixture test: force-push mid-loop, then continue to a passing stop |
| H2 | High, material | **The review count resets by opening a new PR.** Passes are numbered and capped per (`plan`, `code_pr`) (REV-1, REV-5, REV-12, file name `<code_pr>-<NN>`). Standard Section 9 says the count and finding history belong to the packet and its change and are cumulative across reviewers and candidate SHAs; Section 18 lets a capped packet continue only with an owner-approved split, redesign or higher cap. Scenario: Tier A deliverable reaches pass 5 with a material finding on PR #700 (`BLOCKED_REVIEW_CAP`); the builder opens PR #701 with the same diff; records restart at `701-01`; one clean full pass gives `stop: passing`; REV-13 passes with no `owner_reason_ref`. Oscillation history (REV-9) resets the same way | `VERIFIED`: plan 8.2 path and schema, 8.4 REV-1, REV-5, REV-9, REV-12; standard Section 9 step 5, Section 18 | Key the chain by packet and deliverable (`plan`, `deliverable`), with `code_pr` and `candidate_sha` as per-record attributes; REV-13 reads the latest chain for each touched deliverable; a new PR continues the count. Add a mutation test "abandon PR, reopen as new PR, restart at pass 1" that must fail |
| H3 | High, material | **REV-13's trigger set cannot be computed deterministically, and as written it deadlocks ordinary PRs.** (a) It reads "the `Repository path` cells of the Section 6 rows of every approved plan". Those cells are prose, not paths: agent-lessons D4 `review-al1-<UTC date>.md`, context7 D1 has parenthetical prose, multi-agent-governance D1 is "`scripts/`, `tests/`, CI" and D5 "GitHub branch protection", this plan's D.VA.6 has `<UTC date>`. No grammar is defined. (b) "Approved" is not limited to 4.x plans; `APPROVED`/`ACTIVE` 3.x plans exist (agent-lessons, context7, multi-agent-governance). Their deliverables cannot be named in a record (REV-1 requires an active registry `D.` entry), so any PR touching `scripts/` or `tests/` would need a record that cannot exist, and fails forever. (c) REV-13 requires a `deliverable` "whose registered paths the diff touches", but registry entries have no path field. (d) For `deliverable: null` there is no defined `plan` value, yet `plan` is required | `VERIFIED`: plan 8.4 REV-13, REV-1; registry keys are `id,title,scope,claimed_by,status,alias_of` (script); Status rows and Section 6 cells of `docs/governance/agent-lessons-plan.md`, `docs/context7-doc-grounding-plan.md`, `docs/governance/multi-agent-governance-plan.md` on `origin/main` | Define a path grammar the contract owns (backticked repository-relative paths or globs only; placeholders and prose are a validation error in a 4.x plan), restrict trigger plans to approved plans that declare 4.0.0 or later and have a registry, add a `paths` field to registry `D.` entries (or state exactly how a Section 6 row maps), and define the `plan` value for `deliverable: null`. Add mutation tests for each |
| H4 | High, material | **The gate makes a repository-wide normative change outside the standard, and conflicts with the standard's review-before-PR order.** REV-12 and REV-13 require, for every PR touching `governed_paths` (which R5 says must cover all `AGENTS.md` Section 14 security-controlling paths: RBAC, RLS, admission, TLS, network policy, secrets, CODEOWNERS, protected tests) one docs-only evidence PR per review pass, in a fixed YAML layout keyed by PR number. That binds every packet in the repository, including 3.x packets, and is not in the standard or `docs/build-workflow.md` (steps 7 and 8 review the candidate, then hand it to the Integrator), which Section 3.2 says this plan will not edit. The standard's Document control says a new normative requirement, lifecycle step or evidence field MUST be a major version. Also: records need a `code_pr` and `refs/pull/<n>/head`, so the PR must be open before any review can be recorded; standard Section 18 (for opt-in packets) says only a clean exact-SHA verdict permits opening the PR, and requires the owner's `UNCONFIRMED` acknowledgement "before the PR opens" (applied to all packets through Section 9.2), which REV-7 moves to "before the passing record" | `VERIFIED`: plan 3.2, 8.2, 8.4 REV-7, REV-12, REV-13, R5; standard Document control lines 32-37, Sections 9.2, 14 (first paragraph), 18; `docs/build-workflow.md` lines 102-111 on `origin/main` | Either scope REV-12/REV-13 to packets whose approved plan adopts the record format (plan-level opt-in that a PR author cannot drop), or take the repository-wide format to the owner as a ledger decision plus a standard and build-workflow change (an instruction conflict under `AGENTS.md` Section 0). Key records to `candidate_sha` and a fetched branch or review ref rather than a PR number, so the review can finish before the PR opens; keep REV-7's acknowledgement point aligned with Section 18 |
| M1 | Medium, material | **A rename hides a governed path from REV-13 and REV-2.** The plan does not say how the diff is computed. Default `git diff --name-only` uses rename detection and lists only the new path. Scenario: a PR moves a protected gate test from a governed path to an ungoverned one and weakens it in the same commit; REV-13 sees only the new path and passes with no record; REV-2 likewise sees no Tier A path and allows a Delta Review. The plan already distrusts rename detection for REG-6 and REV-11 but not here | `VERIFIED`: plan 8.4 REV-2, REV-13 (no diff method); local fixture: `git diff --name-only main HEAD` listed `f`, `tests/archive_gate.py` only, while `--no-renames` also listed `tests/test_gate.py` | Require `--no-renames` (or a two-tree path comparison) for every diff in REV-2, REV-12 and REV-13, and add a mutation test "rename governed file to ungoverned path" |
| M2 | Medium, material | **Agent-Team-only rules are applied to packets without a charter, so conforming records are rejected.** Standard Section 14: the profile is optional and "human and single-agent execution remain conformant when they satisfy Sections 1–13". The plan makes only the budget and the Tier A/C caps charter-dependent; the Tier B "fourth and fifth passes need `owner_reason_ref`" rule (Sections 14, 18) and Delta Routing (REV-8, Section 19) apply to every record. Scenario: a single-agent Tier B packet runs a 4th pass, which `AGENTS.md` Section 14 allows (up to 5 review iterations); REV-5 rejects it. This breaks the Objective ("a conforming one is accepted") | `VERIFIED`: plan 8.2 "Which packets these rules cover", 8.4 REV-5, REV-8; standard Section 14 first paragraph; `AGENTS.md` Section 14 Tier B | Make every Section 14 to 21 rule charter-dependent, or record an owner decision that applies them to all 4.x packets; add a no-charter Tier B 4-pass baseline that must pass |
| M3 | Medium, material | **A passing record survives a packet change, and the schema cannot carry the fields Section 9 requires.** The record has no packet revision or hash, so REV-13 still passes after the plan is revised on `main` while the code PR head is unchanged, although standard Section 18 and build-workflow step 7 say any byte or packet change makes the verdict stale (`STALE_REVIEW`). Section 9 also requires each iteration record to name the fix, the attack or mutation, the result, the independence tier and the verdict; the schema has none of these, and REV-1 rejects unknown keys, so a record that meets Section 9 is rejected | `VERIFIED`: plan 8.2 schema, 8.4 REV-1, REV-13; standard Sections 9 (lines 325-345), 18 (line 981), 21 (`STALE_REVIEW`); `docs/build-workflow.md` line 109 | Add `packet: {path, revision, blob_sha}` and make REV-13 compare it with the plan blob at `--base`; add the Section 9 fields (or a required `report_ref` to an append-only report) and make them required |
| M4 | Medium, material | **The CI wiring can meet every EG.VA.7 check and still fail open.** (a) Existing plan steps in `ci.yml` run only under `if: steps.filter.outputs.all == 'true' \|\| steps.filter.outputs.plan == 'true'`; a new step placed the same way skips REV-13 for PRs the classifier does not flag, and EG.VA.7 does not assert the step runs unconditionally. (b) No Exit Gate proves the check is a required status check; standard Section 11 says branch protection MUST require these checks. EG.VA.5 reads protection only for code-owner review. OO-2 still ends the O79 exception at D.VA.7 merge regardless | `VERIFIED`: `.github/workflows/ci.yml` lines 215-242 on `origin/main`; plan D.VA.7, EG.VA.5, EG.VA.7, Section 15 OO-2; standard Section 11 last paragraph | EG.VA.7: assert the new step has no `if:` beyond the event type and that the job's check name is in `required_status_checks` (dated API read); state in Section 15 that the O79 exception cannot end on D.VA.7 alone if the check is not required |
| M5 | Medium, material | **REG-5 rejects this plan and cannot handle cross-plan citations.** REG-5: "every identifier cited in the plan is an active registry entry". This plan cites `D.AUTH.1` and `D.EXAMPLE.1` in its Section 8.2 examples, which are not registered, so the finished D.VA.2 rejects its own plan unless the builder invents an unplanned exemption. A child packet citing its parent's IDs (Section 6: packet Exit Gates roll up to parent gates; Section 1: the parent owns the registry) fails against its own registry, and REG-1's `<plan-stem>-id-registry.yaml` naming conflicts with a parent-owned registry | `VERIFIED`: registry cross-check script on the exact SHA (other scoped IDs: `D.AUTH.1`, `D.EXAMPLE.1`); plan 8.4 REG-1, REG-5; standard Sections 1, 6 | Define the citation scope (for example, ignore fenced code as `lint-plan-integrity.py` already does with `without_fenced_code`, or reserve an `EXAMPLE` scope), define how foreign scopes resolve (a declared parent registry), and add baseline tests for both |
| M6 | Medium, material | **The O79 exception can end before any rule is enforced.** The binding text of O79 ends the exception "earlier when the validator alignment PR merges". OO-2 (end only at D.VA.7) is not yet a ledger row and is `DOCUMENTED` only. Nothing stops D.VA.2 (a validator alignment PR) merging first; on the binding text that ends the exception while REV and most REG rules are unenforced, breaking standard Section 11 for an `ACTIVE` standard | `VERIFIED`: gate-ledger O79 on `origin/main`; plan Sections 1, 2, 15 OO-2; D.VA.2 Depends on (D.VA.1, D.VA.5 only) | Make "OO-2 ledger row merged" a precondition in Section 2 and a dependency of the first validator PR |

Non-material (deferrable; affect no Exit Gate or trust boundary as written):

| # | Finding | Evidence | Suggested change |
| --- | --- | --- | --- |
| N1 | `ci.yml` also runs on `workflow_dispatch`; the plan defines inputs only for `pull_request` and `push` | `VERIFIED` `ci.yml` line 13 | State that the steps fail closed or do not run on dispatch |
| N2 | EG.VA.7 does not assert the trigger stays `pull_request` (never `pull_request_target`) and `permissions: contents: read` | `VERIFIED` `ci.yml` lines 3-16 (true today) | Add both to the EG.VA.7 grep |
| N3 | Rolling back D.VA.7 after OO-2 has ended the exception leaves an `ACTIVE` standard with no enforcement and no exception | Plan 14.2 | Rollback of D.VA.7 needs a new ledger exception row |
| N4 | Fetching `+refs/pull/*/head` pulls every PR head in the repository (hundreds) on every run; 8.5 calls the work "small" | Plan 8.3, 8.5 | Fetch only the refs the records name |
| N5 | D.VA.2 Tests cell lists `REG-1` to `REG-8` without `GEN-1`; EG.VA.2 includes it | Plan Sections 6, 13 | Align |
| N6 | Section 15 has both "approvals 0 (`DOCUMENTED`)" and "branch protection `UNKNOWN`" rows | Plan Section 15 | Merge into one row |
| N7 | Schedule: seven Tier A deliverables, each pass an owner-merged evidence PR, by 2026-12-04 is `ASSUMED`; the 2026-11-20 checkpoint is the control | Plan Section 1 | None beyond the checkpoint |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| Force-push the code PR mid-loop, then continue to a passing record | Gate can never pass again (old candidate not fetchable): H1, demonstrated with a git fixture |
| Hit the cap, open a new PR with the same diff | Count restarts; cap and oscillation bypassed: H2 |
| Compute the REV-13 trigger set from approved plans on `main` | Not decidable (prose cells, placeholders); 3.x `ACTIVE` plan makes `scripts/` and `tests/` gated with no possible record: H3 |
| Match a record's deliverable to "registered paths" | Registry has no path field: H3 |
| Follow `docs/build-workflow.md` for a unit touching RBAC after D.VA.7 | No documented evidence-PR procedure; review must happen after the PR opens: H4 |
| Rename a governed test to an ungoverned path and weaken it | Not seen by a default `--name-only` diff: M1, demonstrated |
| Single-agent Tier B packet, 4th pass, no charter | Rejected by REV-5: M2 |
| Revise the plan on `main` after the passing record | REV-13 still passes: M3 |
| Write a Section 9-complete record (fix, attack, result, tier) | Rejected by REV-1 known-keys: M3 |
| Put the new step under the existing path filter | Satisfies EG.VA.7 as written, skips the gate: M4 |
| Merge D.VA.2 first under O79's binding text | Exception ends early: M6 |
| Run REG-5 over this plan | Fails on `D.AUTH.1`, `D.EXAMPLE.1`: M5 |
| Script injection through PR title, body or branch name | Blocked by design (no PR text input; EG.VA.7 grep); existing PR-body step already uses `env:` |
| Fork PR or `pull_request_target` privilege | Workflow uses `pull_request` with `contents: read`; records only reach `main` by owner merge. Not asserted by an EG (N2) |
| Evidence PR mixing a record with code, or editing a merged record | Blocked by REV-12, REV-11 as written |
| Registry rename, move, removal, new-registry masquerade | Blocked by the 8.4 base rules |
| Base equal to head, missing `--base` | Blocked by GEN-1 |
| Deadlock between evidence PRs and the D.VA.7 PR itself | None found: evidence PRs are classified first and need no record; the D.VA.7 PR runs its own workflow version |
| Rollback viability | Each PR reverts; see N3 for the exception interaction |

## Not proven by this review

- Planner model, so Tier 2 independence for this pass is unproven (Tier 1 is).
- GitHub's server behaviour for fetching unreachable commits by SHA (`ASSUMED`); the H1 failure holds for the fetch set the plan states.
- Live branch protection and required status checks (`UNKNOWN`; not read, no credentials used).
- Behaviour of code that does not exist yet.
- No Verifier session re-ran these; H1 and M1 have local git fixture demonstrations (script steps recorded above), the rest are traces from the cited files.

## Count

Pass 3 of 5 (default cap, standard Section 9; the count is cumulative). Ten material findings (H1 to H4, M1 to M6), seven non-material. H1, H2 and H4 are one design question (what a review chain is keyed on and where its candidates live) and should be fixed together; H3 and M1 together define the gate's trigger set. H4 and M6 need the owner. Two passes remain; if the next revision does not close these, the loop reaches `BLOCKED_REVIEW_CAP` at pass 5 and the owner decides.
