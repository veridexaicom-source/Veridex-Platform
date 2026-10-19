# Tier 2 plan review, pass 1: VERIDEX-PLAN-STANDARD-4-VALIDATORS (VA-1)

| Field | Value |
| --- | --- |
| Reviewed | PR #679, head `23bb7be9fce5e48de8738177c6d5c841e574802e`, plan revision 1 (`DRAFT`) |
| Base | `origin/main` at `42070026` (includes #677 and #680) |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review, pass 1 |
| Reviewer | Claude Code session, model Sonnet 5.5, separate from the planning session |
| Independence | Tier 1 proven (separate session). Tier 2 (different model from the planner) is `UNKNOWN`: the PR footer names a Claude Code session, not a model. The owner confirms before this review counts toward Specified |
| Date | 2026-10-19 (UTC time of day not captured) |
| Verdict | **CHANGES REQUESTED.** Not ready for Specified |

Scope: plan text only, read against `docs/plan-and-phase-standard.md` (Sections 6, 9, 11, 14, 15, 18, 19), `AGENTS.md`, `.github/CODEOWNERS`, `scripts/lint-plan-integrity.py`, and gate-ledger row O79, all on `origin/main`. No code exists to test. No Verifier session reproduced these findings; each is a trace the author can re-run by reading the cited source.

## Findings

| # | Sev | Finding | Evidence (label) | Required change |
| --- | --- | --- | --- | --- |
| F1 | High, material | The plan's premise is stale. It says 4.0.0 is `PENDING ACTIVATION`, 3.0.0 governs, and activation is a later plan. Ledger row O79 (merged in #680, `42070026`, 2026-10-19) says 4.0.0 is `ACTIVE` from that merge, with a scoped exception to Section 11 that expires on 2026-12-11 (builder-proposed) or when the validator alignment PR merges. The plan also issues `D<n>`/`EG<n>` IDs with `ID registry: None`, which 4.0.0 Section 6 forbids for new identifiers. Failure: the plan is reviewed and built under the wrong standard version, its "activation is out of scope" and Residual Risk rows are false, and it never cites O79 | `VERIFIED`: `gate-ledger.md` O79; plan Document Control, Section 3.2, Section 15 | Revise to 4.0.0: cite O79 as a governing decision, restate the objective as "close the O79 exception", drop the activation framing, and use scoped IDs with a registry (record how the registry bootstraps before its validator exists, since O79 makes those rules review-enforced until then). Add the 2026-12-11 expiry to the schedule |
| F1b | High, evidence conflict | The text of `docs/plan-and-phase-standard.md` on `main` still reads `PENDING ACTIVATION`, but O79 says `ACTIVE`. Two sources of record disagree | `VERIFIED`: standard Document control line 9 vs O79 | Per `AGENTS.md` Section 0 this goes to the owner. It is not a planner fix. Someone must correct the standard's Status text or O79 |
| F2 | High, material | The plan says each new script "needs independent CODEOWNER review" (Section 8.1). `.github/CODEOWNERS` covers `/scripts/lint-plan-*.py` and `/docs/governance/`, so `lint-plan-registry.py` and `lint-plan-integrity.py` are covered. It does **not** cover `scripts/lint-review-records.py` (name does not match), any of the three new test files (existing `tests/test_lint_plan_integrity.py` is also absent from the file), or `docs/evidence/plan-standard-4-validators/` (D5 record). Standard Sections 11 and 15 require independent CODEOWNER review of governance-validator and gate-test paths. Failure: the review-record validator and its mutation tests can merge with no code-owner review | `VERIFIED`: CODEOWNERS read from `origin/main` | Add a deliverable or extend D6 to update CODEOWNERS (a `.github/` change, so it needs the owner's typed authorization), or rename the script to match `lint-plan-*`. Add an EG that proves every validator and test path has an owner |
| F3 | High, material | The review-record validator trusts builder-declared facts. REV-2 decides whether a Delta Review is allowed from `fix_paths` and `finding_scope_paths`, which the record's author writes. D5 lists "a Delta Review that sets its own scope to hide changed paths" as an attack, but no rule detects it. EG5 therefore has an attack with no defence to test. REV-3 needs "the PR head recorded in the charter", but a frozen plan cannot contain a future PR head SHA, and the validator is not said to check `candidate_sha` against git | Plan Sections 6 (D5), 8.2, 8.4 REV-2, REV-3 (`VERIFIED` by reading) | Compute `fix_paths` from `git diff` between consecutive `candidate_sha` values and compare with the declared fields. Check that `candidate_sha` exists, is contiguous with the previous pass and, for the final pass, is the PR head supplied by CI. Remove the charter-SHA wording |
| F4 | Medium, material | Append-only (REG-6) has no defined base for (a) a brand-new registry, (b) a push to `main` (what is the base?), (c) a renamed or moved registry. "Missing base is an error" would reject every new registry; "skip when absent" would let a rename bypass the check. D5 lists the rename attack but no rule closes it | Plan 8.3, 8.4 REG-6 | Define the base for each case. Rename or removal of a registry path must fail. State the CI base for pull_request and push events |
| F5 | Medium, material | `--no-base` runs without the append-only check and exits 0 with a warning. This is a skip flag, which Section 3.3 and the failure table ("no skip flag") forbid. A mistaken CI call passes silently | Plan 8.3 vs 3.3 | Remove `--no-base`, or make it exit non-zero. D6 must also assert the CI command never passes it |
| F6 | Medium, material | INT-2 ("3.x output byte-identical") and the failure row "A 3.x plan's result changes → INT-2 fails" name a CI check, but no deliverable builds one. Comparing before and after needs the old linter from the base ref, and D6 only wires the three validators. EG3 proves it once by hand | Plan 8.4 INT-2, Section 9 failure table, Section 10 SLI "3.x regression", D3, D6 | Either add the base-ref comparison to D3/D6, or restate INT-2 as a one-time EG3 check and drop the SLI and the failure-table claim |
| F7 | Medium, material | The rule set misses deterministic 4.0.0 rules the objective promises: the `BLOCKED_OSCILLATION` stop (Section 18), the Tier A cap of 11 and Tier C escalation (Section 14), the 50%-of-budget rule for passes other than the 4th/5th (covered), "material needs a demonstration" (Section 9.2: REV-6 only counts Verifier attempts, not a confirmed result on a `material` finding), and Verifier independence from builder and reviewer. Each should be a rule or a listed reviewer duty. D1's closure condition says every rule maps, so EG1 would catch it late | Plan 8.4 vs standard Sections 9.2, 14, 18 | Add the rules or list them as reviewer duties in 8.4 now, so EG1 is checkable against the plan |
| F8 | Medium | The record schema (8.2) lacks fields the rules need: `owner_reason_ref` (REV-5), a residual-risk reference (REV-7), the Builder's class (REV-8). Rules and schema disagree | `VERIFIED` by reading 8.2 vs 8.4 | Add the fields, or change the rules |
| F9 | Medium | The plan says Agent-Team is not used (8.7 "Not applicable") yet REV-4/5/8 require a `loop_charter` and budget, and "fail when absent". Standard Section 14 makes the profile optional and the budget applies to "every Agent-Team packet". Failure: a conforming non-Agent-Team 4.x packet is rejected, or the plan's own review records could not pass its own validator | Plan 8.2 last paragraph, 8.7; standard Section 14 | Say which packets REV-4/5/8 apply to (opt-in via 8.7) and what a non-opt-in packet is checked for |
| F10 | Medium | D1 to D4 name "Test Designer (not the D_ author)" as gate-test owner. That role exists only in the Agent-Team profile, which this plan does not use, and `AGENTS.md` says a new role needs a binding ledger decision. Section 6 role table has no Test Designer | `VERIFIED`: `AGENTS.md` Agent Roles, standard Section 15 | Name an `AGENTS.md` role (a Reviewer in a separate session) or opt in to the profile |
| F11 | Low | EG2 says "each of the ten registry mutations" but REG-1, REG-2, REG-5 and the scope-removal part of REG-6 have none, while Invariant 5 and Section 3.3 demand one mutation per rule. Review-record immutability (Invariant 5) has no REV rule | Plan D2, EG2, 8.4 | Make EG2/EG4 count rule IDs, not a fixed ten. Add a REV rule for record immutability |
| F12 | Low | D5 is a review record with maturity transition `Coded`; D6 (a `.github/` workflow on a Tier A packet) is Class M. Both look inconsistent with Section 19 ("security: Class L") and with what a review record can transition | Plan Section 6 | Justify or correct |
| F13 | Low | The 2026-12-11 exception expiry (F1) is the planning deadline, but the plan has no schedule. Six deliverables with Tier A review loops may not fit | O79 | State the schedule, or ask the owner to move the expiry |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| Is the stated precondition (4.0.0 pending) true on current `main`? | Failed the plan: F1, F1b |
| Do the claimed CODEOWNER protections cover every new path? | Failed the plan: F2 |
| Can a builder dodge a Full Context Review by editing record fields? | Not blocked by any rule: F3 |
| Rewrite a registry by rename or move; first registry in a PR; push-to-main base | Undefined: F4 |
| Skip the append-only check by flag | Allowed by design: F5 |
| Does every promised failure-table detector exist as a deliverable? | INT-2 does not: F6 |
| Map standard Sections 6, 9, 11, 14, 18 deterministic rules to 8.4 | Gaps: F7 |
| Compare record schema with rules | Mismatch: F8 |
| Are Exit Gates falsifiable and bound to deliverables? | Mostly yes (EG2 to EG6 name commands, thresholds and proof classes); EG1 is checkable only after F7 is fixed |
| Is rollback viable? | Yes. Each deliverable reverts cleanly, no stateful change. No finding |
| Dependencies acyclic, contiguous, one phase, every D covered by an EG? | Yes. No finding. I did not run `lint-plan-integrity.py`; the PR body says it passed |
| Safe YAML, size caps, no network/clock, no new dependency (`pyyaml==6.0.2` already pinned) | Plan text is sound. Not testable until code exists |

## Not proven by this review

- Whether the planner and this reviewer are different models (Tier 2 independence).
- That the linters pass on the PR (taken from the PR body; not re-run).
- Anything about code, since none exists.

## Count

Review pass 1 of the five-iteration default (standard 3.0.0 Section 9; under 4.0.0 without the Agent-Team profile, the same default). Builder-side iterations are counted separately. The planner revises to revision 2; pass 2 is a fresh Full Context Review of the new exact SHA.
