# Tier 2 plan review, pass 4: VERIDEX-PLAN-STANDARD-4-VALIDATORS (VA-1)

| Field | Value |
| --- | --- |
| Reviewed | PR #679, head `135ad6d610dcbaf549fb568b311fa8cd50517a39`, plan revision 2.3 (`DRAFT`), and its registry `docs/governance/plan-standard-4-validator-alignment-plan-id-registry.yaml` |
| Base | `origin/main` at `ad79a7e4` (fetched 2026-10-19; merge-base of the PR is `3a75f034`). `scripts/`, `AGENTS.md`, the standard and `docs/build-workflow.md` are byte-identical between the PR and `origin/main` (`git diff --stat`, empty) |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review (standard Section 9.1), pass 4 of 5 (default cap, standard Section 9) |
| Reviewer | Fresh Claude Code subagent session, model `claude-opus-5-5` (Opus 5.5). Did not write the plan and did not run passes 1 to 3. Pass 3 used the same model in another session, and the planner's model is `UNKNOWN` to me. So Tier 1 independence (separate context) holds; Tier 2 (different model from the planner) is not proven |
| Date | 2026-10-19, about 11:20 UTC |
| Verdict | **CHANGES REQUESTED.** Not ready for Specified. The 2.3 design closes H1, H2, M1, M4 and M5 and mostly closes H3, H4 and M3. But it still has nine material findings: one High and eight Medium. Two of them partly need owner decisions |

Scope: the plan and registry at the exact SHA; `AGENTS.md`; `docs/plan-and-phase-standard.md` 4.0.0 (Sections 6, 9, 9.1, 9.2, 11, 14, 18); `docs/build-workflow.md`; gate-ledger rows O79 and O80 (the only rows after O79 on `main`); `.github/CODEOWNERS`; `.github/workflows/ci.yml` and `.github/scripts/classify-ci-changes.sh`; `scripts/lint-plan-integrity.py`; `scripts/lint-plan-template.py`; and the pass 1 to 3 reports in the PR tree. I also did a standing read-only `gh api` of branch protection and repository merge settings. No credential other than the default `gh` identity was used.

## Mechanical checks (run from a throwaway worktree of the exact SHA, since removed)

| Check | Result |
| --- | --- |
| `git rev-parse pr-679-p4` | `135ad6d6…` (matches) |
| `lint-plan-template.py --require-canonical <plan>` | Pass |
| `lint-plan-integrity.py <plan>` | Pass. This is vacuous: the plan has no `D<n>` rows, as the plan itself says |
| `check-agent-contract.py` | Pass |
| `check-build-phase-adapters.py --strict` | Pass |
| Registry cross-check (script, PyYAML `safe_load`) | 14 entries, no duplicates, all `active`. D and EG are each contiguous 1..7, with 12 unique aliases. Every `D.VA`/`EG.VA` cited is registered, and every registry ID is cited. Outside fenced code, no other scoped ID is cited (`D.AUTH.1` and `D.EXAMPLE.1` appear only inside fences) |
| Every D has one EG and every EG maps to one D | Yes. No dependency cycle. The merge order in 8.1 (OO-2 row, then D.VA.5, then D.VA.2 to D.VA.4) matches the Depends-on cells |
| Branch protection for `main` (standing `gh api` read, 2026-10-19 ~11:20 UTC) | `strict: false`; 9 required contexts (no plan-validator check); `require_code_owner_reviews: false`; `required_approving_review_count: 0`; `enforce_admins: true`. Repository allows merge, squash and rebase merges |

## Git fixture (scratchpad, since removed; git for Windows, `core.autocrlf=false`)

| Test | Observed |
| --- | --- |
| T1: mode-only change `100644 -> 100755` | `git diff --no-renames --raw` lists the path, but the blob id is the same before and after (`b917a72`). A `path -> blob` manifest cannot see it |
| T2: rename `tests/test_gate.py -> tests/archive_gate.py` | The default `--name-only` lists only the new path. `--no-renames` lists both. M1's fix works |
| T3: plan revised on `main` after the code branch forked | `git merge-base main X` stays at the old base. The plan blob at the merge-base is the reviewed v1 blob, while `main` holds v2 (P2) |
| T4: two evidence branches from the same base, adding `L1-03-pr700.yaml` and `L1-03-pr701.yaml` | Both merge cleanly. `main` then holds two pass-3 records for one chain (P3) |
| T5: the same two branches, both adding `L1-03.yaml` | `CONFLICT (add/add)`. The second merge is refused |
| T6: commit force-pushed away, then gc | The old candidate object is gone. Later checks never need it, because fix paths come from the two manifests (H1 closed) |

## Closure check of earlier findings

| Finding | Result at `135ad6d6` |
| --- | --- |
| F1, F2, F4 to F13 | Still closed. F10: the gate-test owners are `AGENTS.md` Reviewers. F12: D.VA.6 has maturity `None`; D.VA.7 is Class L |
| F1b / OO-1 | Open owner item, stated correctly as owner-in-progress |
| F3 | Closed. `fix_paths` is derived from the manifests and git-checked when a record is added |
| G1 | Closed. Records are merged to `main` in their own evidence PR; PR text is out of the trust path |
| G2 | Closed in intent by REV-13 and D.VA.7. But the gate runs code that the gated PR controls, so the PR can turn it off (P1) |
| G3 | Closed (REV-5 `owner_reason_ref`) |
| G4, G5, G6, G7, G9, G10 | Closed (Section 16 shows 2.3) |
| G8 | Closed for PR text. P1 is the same trust failure, for PR code |
| H1 force-push | **Closed.** Manifests make later checks object-free (T6). A gone candidate blocks only the new record, never the chain |
| H2 pass-count reset | **Closed** for abandon-and-reopen. The chain is keyed on `(plan, deliverable)`, and a capped loop continues only with `owner_reason_ref`. But keeping `pr<code_pr>` in the file name creates a new race (P3) |
| H3 computable trigger set | **Closed** for decidability: there is a grammar, `gated_plans` lists one plan, and the contract is read at the base. It is not closed for completeness (P5) or for deadlock (P3 can block a chain for good) |
| H4 repo-wide procedure, Section 18 order | **Partly closed.** The repository-wide part is removed (OO-7). The order part is reasoned away by a wrong statement (P9). Narrowing also leaves Section 11 unmet for other packets (P8) |
| M1 rename hiding | **Closed** (GEN-1, REV-2 and REV-13 all use `--no-renames`; T2). Mode-only changes are still invisible to the manifest (non-material N1) |
| M2 | Closed (charter-only rules; a no-charter Tier B 4-pass baseline must pass) |
| M3 | Fields added and closed. The staleness check does not work: it compares at the merge-base, not at current `main` (P2) |
| M4 | Closed (own workflow file, no `paths:` or `if:`, required-check read in EG.VA.7) |
| M5 | Closed (fenced code ignored; parent registry is read-only) |
| M6 | Closed (the OO-2 ledger row is a closure condition of D.VA.2 to D.VA.5) |
| N1 to N6 (pass 3) | Closed. N7 (schedule) is restated; see N6 below |

## Answers to the owner's questions

### 1. Does the 2.3 design close H1, H2, H3, H4 and M1?

H1, H2 and M1 are closed. H3 is closed for decidability but not for completeness or deadlock. H4 is only partly closed. The new design brings three new gate defects (P1 to P3):

- **Force-push after the last record.** The head changes, so REV-13 no longer finds `candidate_sha == --pr-head` and fails. A new pass on the new head is needed. If the old candidate is gone, REV-2 forces a `full` pass. There is no permanent block. Closed.
- **Abandon and reopen.** The chain continues under `(plan, deliverable)`, and the cap and `owner_reason_ref` carry over. Closed. One side effect (non-material N7): a passing stop followed by new commits to the same PR opens a fresh loop with a fresh count.
- **Forged or inconsistent manifest.** When a record is added, the evidence-PR job checks it against git. It fetches `refs/pull/<n>/head`, requires `candidate_sha` to be that head or its ancestor, and recomputes `files`, `base_sha` and `candidate_tree`. Later checks compare records only, plus `candidate_sha == --pr-head`. Because the SHA is pinned and the evidence check is required, this is sound. Two gaps remain. (a) The plan never says what `base_sha` is recomputed against (merge-base with which ref?), so a base chosen to shrink the manifest is not clearly rejected (N2). (b) The forgery check is only as good as the code that runs it, and a mixed PR can replace that code (P1).
- **Rename, mode change, symlink, submodule, case-only rename.**
  - Rename: caught (T2).
  - Deleting a gated path: caught. The path is listed and its manifest value is `null`.
  - Mode change: the path is listed in the gate diff, so the gate triggers. But the manifest maps path to blob only, so REV-2 fix paths miss a mode-only change (T1, N1).
  - Symlink swap: the blob id changes in practice (the content becomes the link target text), but the manifest does not record the mode.
  - Submodule gitlink: it has a 40-hex id and passes the "blob id" check as written. Record `mode` too.
  - Case-only rename: under `--no-renames` the old path counts as deleted, so it is caught on Linux CI. A new differently-cased path does not change what CI runs. Not material.
- **Squash or rebase merge.** Only reviewer duty R8 covers this. Strict mode is off and all three merge methods are allowed (VERIFIED), so the merged tree on gated paths can differ from every reviewed candidate while every check stays green. This is decidable from the manifest (P4).
- **Evidence PR in the wrong order.** It fails REV-12, since it must be the next record on its base tree. A rerun does not help, because the merge-base does not move; the PR must be rebased. This fails closed and is not a defect.
- **Concurrent evidence PRs for one deliverable.** If the file names differ in `pr<n>`, both merge (T4). The result is a duplicate pass on `main` that append-only rules forbid removing (P3).
- **Records edited between passes.** Merged records are protected by REV-11. Edits before merge are reviewer duty R6, with REV-2 recomputing scope. Acceptable.
- **A deliverable path outside the map.** Nothing requires `gated_deliverables` to cover each deliverable's paths, or the files they import or execute (P5).
- **Skipping the gate through the choice of workflow or event.** `workflow_dispatch` is removed, and push runs fail on a non-ancestor `before`. But under `pull_request`, GitHub runs the PR's own workflow file and the PR's own scripts. A PR can therefore edit `lint-review-records.py` or `plan-standard-validators.yml` and pass its own gate (P1).

### 2. New findings from the manifest, the workflow or the scoping?

Yes: P1 to P7. On GitHub Actions security:

- `pull_request` with `contents: read`, no secrets, a full-depth checkout, and PR numbers checked against `^[0-9]+$` are all sound.
- A fork PR gets a read-only token and no secrets, so there is no privilege gain.
- The expression-injection rule is sound for PR text. Two gaps remain:
  - The grep in EG.VA.7 lists only `title`, `body` and `head_ref`. It should cover all `github.event.*` string fields (for example `head.label`, and `head_commit.message` on push).
  - File names taken from the diff should be read with `-z` and rejected when they do not match the record pattern.
- Required-status claim: correctly `UNKNOWN` and an owner action. As of today the check is not required (VERIFIED). Required checks match by context name only (VERIFIED: `checks[].context` with Actions `app_id`), so the job name must be unique across workflows.
- Is the workflow file a gated or owned path? It is owned: `/.github/` is in CODEOWNERS. It is not stated to be gated (P5). Even if it were gated, the gate cannot protect it (P1).

### 3. Internal consistency, schedule, EG testability, rollback, preconditions

- **Consistency.** Sections 2, 6, 8 and 13 agree on deliverables, order and gates. The leftovers are wording only (N4):
  - 7.2, 12, the D.VA.7 Rollback cell, and Sections 9 and 10 still say "workflow step", "CI step" and "Fast validations" for the new workflow.
  - REV-3 names `refs/remotes/origin/pr/<code_pr>`, while 8.3 fetches `refs/pull/<n>/head` (N3).
- **Schedule.** By the plan's own estimates, D.VA.2 to D.VA.4 merge on 2026-11-24, which is after the 2026-11-20 checkpoint. So "behind on 11-20" has no defined test. After the checkpoint, one week of slack remains against 2026-12-11 (N6).
- **EG testability.** EG.VA.2 to EG.VA.5 and EG.VA.7 name commands and thresholds. EG.VA.1 and EG.VA.6 are static reviews with a zero-unmapped or zero-open threshold, which is acceptable. EG.VA.1 has no check that the gated map is complete (P5).
- **Rollback.** The D.VA.7 rollback as written cannot run once the check is required (P7).
- **Preconditions.** OO-1 is owner-in-progress. The OO-2 ledger row is a precondition and is not assumed done. OO-3 and OO-4 are stated correctly as not authorized and needing the owner's typed message. All of these are stated correctly.

### 4. Owner decisions versus planner defects

These need the owner:

- OO-1 (the standard's Status text).
- The OO-2 ledger row.
- The OO-3 and OO-4 typed authorizations.
- Making the new check required.
- Section 11's "independent ownership review" MUST. Branch protection today has `require_code_owner_reviews: false` and 0 approvals (VERIFIED). With one account (`ASSUMED` from O79's O47 note and this repository's history), required code-owner review cannot be satisfied, because GitHub does not let an author approve their own PR (`DOCUMENTED`, GitHub docs). See N9.
- The scope of Section 11 enforcement for other 4.x packets after narrowing (P8).
- Whether the UNCONFIRMED acknowledgement may fall after the PR opens outside the Agent-Team profile (P9).
- Removing the required check before a D.VA.7 revert (part of P7).

P1 to P7 are planner defects.

## New findings

| # | Sev | Finding | Evidence (label) | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| P1 | High | **The gate runs code that the gated PR controls, so the PR can disable it.** Under `pull_request`, GitHub runs the workflow file and the checked-out scripts from the PR's merge commit. Scenario: after D.VA.7 merges, a PR changes `scripts/lint-review-records.py` (a gated path) so that `main()` returns 0, or edits `plan-standard-validators.yml` to drop the REV-13 call. The gate is triggered, but the modified code reports success. The required check, matched by name, is green, and with 0 approvals and code-owner review off, the PR can merge with no record. This breaks the D.VA.4 and D.VA.7 outcomes and Invariant 8. The plan reads the contract "at the base tree, never from the PR" but executes the PR's validator. D.VA.6's attack list and EG.VA.4/EG.VA.7 never try this | `DOCUMENTED`: GitHub Actions docs, `pull_request` event (`GITHUB_SHA`/`GITHUB_REF` is the PR merge ref; the workflow file comes from that commit). `VERIFIED`: plan 8.3 (no base-version execution), REV-13; `ci.yml` runs checked-out scripts (`bash .github/scripts/classify-ci-changes.sh`); branch protection read above. Trace: on a branch, insert `raise SystemExit(0)` at the top of the validator; the D.VA.7 step command `python3 scripts/lint-review-records.py --base … --pr-head … --records-ref …` exits 0 whatever the records say | Run the gate with the validator, contract and any helper taken from the base or records ref, never from the PR. For example, `git show origin/main:scripts/lint-review-records.py > "$RUNNER_TEMP/…"` and run that copy against the PR diff as data. Close the workflow-file route too: use a workflow that runs from the default branch and only reads git objects (`pull_request_target` with no PR code executed, or a repository ruleset that requires the workflow from `main`), or have the push-to-`main` run fail when a gated or workflow path changed without a matching record. Add EG.VA.4/EG.VA.7 mutation tests ("PR edits the validator to pass", "PR edits the workflow") and a D.VA.6 attack | Yes |
| P2 | Medium | **Staleness and the trigger set are read at the merge-base, not at current `main`.** REV-13 compares `packet.blob_sha` with the plan blob "at `--base`" (the merge-base), and reads `gated_deliverables` there. The merge-base does not move when `main` advances (T3), and branch protection does not require up-to-date branches (`strict: false`). Scenario: a passing record names head X for plan revision 2.3. Revision 2.4 then merges to `main` and changes a deliverable's requirements. The code PR is not rebased, so the blob at `--base` is still 2.3, REV-13 passes, and the code merges against a superseded packet. That contradicts 8.2 ("if the plan changes on `main` afterwards … the record is stale") and standard 18 ("any … packet change invalidates") | `VERIFIED`: plan 8.2 and REV-13; fixture T3; branch protection `strict: false` | Compare `packet.blob_sha` and read the contract at `--records-ref` (current `main` fetched at job time). Add a mutation test: "plan revised on `main` after the passing record, code PR not rebased" must fail. Also re-check on push to `main` |
| P3 | Medium | **Concurrent evidence PRs can break a chain for good.** The file name `L<loop>-<NN>-pr<code_pr>.yaml` differs per PR. Two evidence PRs from the same base, for one deliverable but different code PRs (for example two maintenance PRs, or one abandoned and its replacement), each pass REV-12 as "the next record on the base tree". They add different paths, so git does not conflict (T4), and strict mode is off. Both merge, and `main` holds two `L1-03` records. REV-1 contiguity then fails on every later run, and REV-11 forbids removing a merged record. So no append-only correction exists, and REV-13 for that deliverable fails forever. That contradicts 8.2 ("never a permanent block of the chain") | `VERIFIED`: plan 8.2 path, REV-1, REV-11, REV-12; fixture T4 (both merge) and T5 (a fixed name gives an `add/add` conflict); `strict: false` | Drop `pr<code_pr>` from the file name (`L<loop>-<NN>.yaml`), so a race becomes a git conflict, and keep `code_pr` as a field. Or define an append-only `void` record that the chain rules honor. Add a fixture test for two evidence PRs from one base |
| P4 | Medium | **Merged bytes on gated paths are never compared with the reviewed candidate, though this is decidable.** R8 calls "merged tree equals reviewed candidate" not machine-decidable. Invariant 2 keeps only undecidable rules as reviewer duties, and Section 11 requires deterministic rules to be enforced. The manifest makes this rule decidable: on a push to `main`, each gated path changed by `before..sha` must have the blob given in the latest passing record's `files`. Scenario: PR A gets passing record L1 and a green check. PR B, for the same deliverable, then gets loop 2 passing on a tree without A's change. A's check is never rerun and stays green. The owner merges both (strict off; merge, squash and rebase all allowed). `main` now holds an A+B combination that no one reviewed, and every check is green | `VERIFIED`: plan R8, Invariant 2, 8.3 (push runs check records only); branch protection and merge settings read above; standard 18 ("any byte or packet change invalidates both reviews") | Add a push-to-`main` rule (call it REV-14) comparing the gated blobs at `github.sha` with the latest passing record's manifest. It fails on `main` and is fixed forward with a new record. Keep R8 only for anything that is truly undecidable |
| P5 | Medium | **Nothing requires the gated map to be complete.** The `gated_deliverables` example lists only D.VA.1 and D.VA.2. D.VA.1's closure condition and EG.VA.1 do not require every Repository-path cell of D.VA.1 to D.VA.5 and D.VA.7 to be covered, nor the files the validators import or execute (helper modules, `tests/conftest.py`, `scripts/requirements-lint.txt` with the `pyyaml` pin, the new workflow file). Scenario: the builder splits shared code into `scripts/plan4_common.py`, or a later PR changes the `pyyaml` pin. Neither path is gated, so validator behavior changes with no record. EG.VA.1 still passes, so its threshold cannot catch this | `VERIFIED`: plan 8.3 grammar, D.VA.1 closure, EG.VA.1 threshold; `classify-ci-changes.sh` line 38 shows `requirements-lint.txt` drives the plan linters today | Make completeness a contract rule with a test: every Section 6 path of the gated deliverables, the workflow file, and every module the validators import must match a gated glob. Add it to EG.VA.1 or EG.VA.4 as a failing mutation (removing a path from the map fails) |
| P6 | Medium | **The new tests, including the CODEOWNERS guard, run in no CI job.** `ci.yml` runs a fixed pytest list (line 221) that does not include `test_lint_plan_registry.py`, `test_lint_review_records.py` or `test_codeowners_validators.py`. The plan does not edit `ci.yml` (3.2), and D.VA.7 says only that "the three validators run". 8.3 relies on that test to guard the ungated `.github/CODEOWNERS`, and the Section 9 failure row says "`tests/test_codeowners_validators.py` fails". Scenario: after D.VA.7, a PR removes the `/scripts/lint-review-records.py` CODEOWNERS line. CODEOWNERS is not gated and the test never runs, so the PR is green. Invariant 7 is broken with no signal, and later regressions to the mutation suites are invisible too (Section 11: validators with mutation tests) | `VERIFIED`: `ci.yml` line 221 on `origin/main`; plan 3.2, 8.3, D.VA.7, Section 9 and Section 10 SLI rows | D.VA.7's workflow also runs `python3 -m pytest -q` for the three new test files and `tests/test_codeowners_validators.py`, with no condition. EG.VA.7 checks this with a grep and a mutation (delete one CODEOWNERS line: red) |
| P7 | Medium | **D.VA.7 rollback as written cannot be merged once the check is required.** 14.2 says "revert the PR". A revert deletes `plan-standard-validators.yml`. Under `pull_request` the deleted workflow does not run, so the required context is never reported and the revert PR waits forever. `enforce_admins: true` means the owner cannot override it either. Forward repair also runs through the PR's own copy (which is what P1 exploits). Standard 10 requires a viable rollback | `VERIFIED`: `enforce_admins: true`; plan 14.2, 14.5, EG.VA.7 ("is a required status check"). `DOCUMENTED`: GitHub docs, a required check that never reports leaves the PR in "Expected — Waiting for status to be reported" | 14.2: the owner first removes the context from required status checks (an owner action under the branch-protection rule), then the revert merges, then 14.5 records that the protection change was reverted or kept. Also put this in the Section 9 failure table: once required, a validator false-reject blocks every PR in the repository |
| P8 | Medium (owner decision) | **Narrowing leaves Section 11 unmet for every other 4.x packet, yet the plan says the exception can end.** The Objective says Section 11 "is satisfied for an `ACTIVE` standard", and OO-2 ends O79's exception when D.VA.7 merges. But after OO-7 (owner decision H4), the record path and `gated_plans` cover only this plan. No other 4.x plan's review loop (pass type, delta scope, cost, Verifier attempts, cap stop: standard 11, bullet 6) is checked. Scenario: after D.VA.7 merges, a 4.x Tier B plan runs a fourth review pass with no owner reason, and nothing rejects it, while O79's exception has ended. This is an instruction conflict between OO-7, OO-2 and Section 11 | `VERIFIED`: plan Objective, 3.2, 8.2 record path, 8.3 `gated_plans`, OO-2 and OO-7 rows; standard Section 11; O79 exception scope | State in Sections 1 and 15 which Section 9, 14 and 18 rules stay unenforced for other packets after D.VA.7. Ask the owner, through a ledger row, to choose: a narrowed O79 exception that continues for those rules (with an expiry), or a later 4.1.0 change. Do not claim that Section 11 is satisfied |
| P9 | Medium (owner decision or planner) | **The UNCONFIRMED acknowledgement point is moved after PR opening, and the plan calls that "no later".** Standard 9.2 applies the Section 18 UNCONFIRMED handling, "with the same … owner acknowledgement", to non-Agent-Team reviews. Section 18 requires that acknowledgement "before the PR opens" for Tier A. Every deliverable here is Tier A, and under 2.3 the review needs `refs/pull/<n>/head`, so it can only start after the PR is open. Scenario: a D.VA.4 pass raises a security-area finding that two attempts cannot reproduce, so it is UNCONFIRMED. The PR is already open, so the MUST cannot be met. The plan's sentence "no later than the standard's point" is false | `VERIFIED`: plan 8.2 "Pre-PR order", REV-7; standard 9.2 (last paragraph), 18 (UNCONFIRMED paragraph) | Either review a pushed branch or SHA before the PR opens (the evidence job fetches that ref; P3's file-name fix removes the need for `code_pr`), or get an owner ruling, through a ledger row, that the acknowledgement point for non-Agent-Team packets is the passing record. Correct the sentence either way |

Non-material (deferrable; they affect no Exit Gate or trust boundary as written):

| # | Finding | Evidence | Suggested change |
| --- | --- | --- | --- |
| N1 | The manifest maps path to blob only, so a mode-only change (or a submodule gitlink) is invisible to the REV-2 fix-path computation | Fixture T1 | Record `{mode, oid}` per path |
| N2 | The recomputation of `base_sha` names no second operand (merge-base with which ref, at what time) | Plan 8.2, REV-2 | Define it, for example `git merge-base <candidate> <records-ref>` |
| N3 | REV-3 says `refs/remotes/origin/pr/<code_pr>`; 8.3 fetches `refs/pull/<n>/head` | Plan 8.3, 8.4 | Give one refspec |
| N4 | Stale wording: 7.2 "workflow step", 12 "CI step", D.VA.7 Rollback cell "step removal", Section 10 SLI "Fast validations" | Plan | Align with the new workflow file |
| N5 | "The gate job is rerun" does not say who does it; a rerun is a GitHub write | Plan 8.2, EG.VA.7 | Name the owner, or an authorized action, as the rerun actor |
| N6 | The 2026-11-20 checkpoint has no test: by the plan's own estimates D.VA.2 to D.VA.4 land on 11-24 | Plan Section 1 | Define the checkpoint state, for example D.VA.1 and D.VA.5 merged and D.VA.2 to D.VA.4 each with a pass 1 record |
| N7 | After `stop: passing`, new commits on the same PR start a fresh loop and count; the standard counts per packet and change | Plan 8.2, REV-1 | State whether that is intended, or continue the count until the PR merges |
| N8 | REV-5 has no continuation rule after `BLOCKED_OSCILLATION` | Plan REV-5, REV-9 | Require `owner_reason_ref`, as for the cap |
| N9 | Section 11 requires independent ownership review. Live settings show it off with 0 approvals, and with one account it cannot be turned on usefully. EG.VA.5 records this honestly | Branch protection read | Owner item. Add it to the Section 15 row beside the required-check note |
| N10 | PRs branched before D.VA.1 merged have no contract at `--base` and will fail closed on the repository-wide workflow | Plan 8.3, Invariant 4 | State this, and the rebase remedy |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| Force-push after the last record, then continue | New head fails REV-13 until a new full pass; chain intact (H1 closed; T6) |
| Abandon PR at cap, reopen with same diff | Count continues; `owner_reason_ref` required (H2 closed) |
| Forge a `files` map or `candidate_tree` | Rejected at evidence-PR time by git recomputation; `base_sha` operand unspecified (N2); bypassable only via P1 |
| Rename a gated file out of the set | Caught with `--no-renames` (T2) |
| Mode-only change on a Tier A path between passes | Gate triggers; REV-2 manifest misses it (T1, N1) |
| Symlink, submodule, case-only rename | Caught as path changes on Linux; manifest lacks mode (N1) |
| Delete a gated path | Listed, gated; `null` manifest value |
| Squash or rebase merge after main advanced | Unreviewed merged bytes, all green (P4) |
| Two code PRs on one deliverable, both green | Combined tree never reviewed (P4) |
| Two evidence PRs, same pass, different `pr<n>` | Both merge; permanent chain failure (P3, T4) |
| Evidence PR out of order | Fails REV-12; rebase needed. Fail closed |
| Edit a merged record | REV-11 blocks |
| Plan revised on `main` after passing record, no rebase | REV-13 still passes (P2, T3) |
| PR edits the validator or workflow to pass itself | Passes its own gate (P1) |
| Add a helper module or change the `pyyaml` pin | Not gated (P5) |
| Remove a CODEOWNERS line after D.VA.7 | No CI runs the guard test (P6) |
| Revert D.VA.7 once required | Revert PR cannot merge (P7) |
| `workflow_dispatch` or push with a non-ancestor `before` | Removed or fails (closed) |
| `pull_request_target`, fork PR, secret exposure | Not used; read-only token; no secrets (sound) |
| PR text injection | Blocked by design; grep should cover all `github.event.*` strings (Q2) |
| Fourth review pass on another 4.x Tier B plan after D.VA.7 | Not checked (P8) |
| Tier A UNCONFIRMED finding during a pass | Acknowledgement "before PR opens" is impossible under the flow (P9) |
| Registry rename, new-registry masquerade, base equal to head | Blocked (REG-6, GEN-1) |
| Example IDs in fences (pass 3 M5) | Ignored; cross-check clean |

## Not proven by this review

- The planner's model, so Tier 2 independence is not proven for this pass. Tier 1 holds.
- GitHub server behavior for reruns (same `GITHUB_SHA`, fresh `git fetch`), required-check matching with duplicate job names, and how a deleted workflow behaves under a required check. These are `DOCUMENTED` or `ASSUMED`, not exercised.
- Whether the account set-up allows any useful code-owner approval (`ASSUMED` single account).
- Behavior of code that does not exist yet.
- No separate Verifier session re-ran these checks. P2 and P3 (and N1) have fixture demonstrations recorded above. P1, P6 and P7 are step-by-step traces from the cited files and GitHub documentation that any reader can re-execute.

## Count

This is pass 4 of 5 (default cap, standard Section 9; the count is cumulative). It found nine material findings and ten non-material ones:

- Material: P1 High; P2 to P7 Medium; P8 and P9 Medium, with owner decisions needed.
- Non-material: N1 to N10.

Some findings share a fix:

- P1, P5 and P6 are one theme: what code and paths the gate trusts, and what CI actually runs.
- P2 and P4 are another: comparing against current `main` and merged bytes.
- The P3 fix (no `code_pr` in the file name) also unlocks the P9 fix.

One pass remains. If revision 2.4 does not close these findings, pass 5 ends at `BLOCKED_REVIEW_CAP`, and the owner decides whether to approve a higher cap, a split, or a redesign.
