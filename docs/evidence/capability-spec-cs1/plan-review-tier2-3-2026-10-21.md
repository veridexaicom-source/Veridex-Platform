<!-- Saved verbatim by the planner session from the reviewer's final report (independent subagent session), 2026-10-21. Only this comment was added. The subagent transcript shows 143 turns on `claude-haiku-5-5` (plus the one hand-off line from the Opus planner), matching the model the report states. -->

# Tier 2 adversarial plan review, pass 3: CAPABILITY-SPEC-METHOD-PLAN rev 2.2.0

| Field | Value |
| --- | --- |
| Role | Reviewer (independent Tier 2 adversarial plan review, pass 3; standard 5.0.0 Section 7; AGENTS.md "Agent Roles"). The security pass is not covered by this record. |
| Model | `claude-haiku-5-5` (Haiku 5.5), Claude Code subagent session |
| PR / branch | #710 (draft), `docs/capability-spec-plan-rev2` |
| Exact head reviewed | `085db2a956d37f21bc2c9b494308f6e70ec281fe` (as requested) |
| PR head when this review finished | `e4f8e96df741b238e642242adb00e75c48bc9f50`. It adds only `docs/evidence/capability-spec-cs1/plan-review-security-3-2026-10-21.md` (94 lines). The plan and the registry are byte-identical at both commits (`git diff --stat 085db2a9 e4f8e96d`). The verdict covers both commits. |
| Date | 2026-10-21 |
| Scope | `docs/capability-specification-method-plan.md` (rev 2.2.0, 971 lines) and `docs/capability-specification-method-plan-id-registry.yaml` (16 entries), read from Git. Governing files from `origin/main` (`3896a528`, the commit the plan inspects): `AGENTS.md`, `docs/plan-and-phase-standard.md`, `docs/templates/plan-and-closure-template-v5.md`, `docs/build-workflow.md`, `docs/evidence/gate-ledger.md` (O90, O91), `.github/workflows/ci.yml`, `.github/CODEOWNERS`, `.gitattributes`, `scripts/validate-plan-standard-v5.py`, `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py`, `scripts/validate-verification-registry.py`, `docs/verification/units.yaml`, `scripts/requirements-*.txt`, `docs/Engineering Documents/sequential-service-build-plan-v2.md` (IS-1). Pass 1 and pass 2 records read from the branch. |
| Independence | Separate session from the planner (Opus 5.5) and from the pass 1 and pass 2 reviewers. I did not read the security pass 3 record on `e4f8e96d`. The GitHub account is shared, so independence rests on session and model. |
| Actions | Read-only. Default `gh` identity, GET of branch protection and repository reads only. No edits, commits, pushes, PR comments, approvals or merges. No secrets, kubeconfig or cluster access. Experiments ran only in my own scratch directory, which holds a pinned PyYAML 6.0.2, jsonschema 4.26.0 and pytest 8.3.4 install. The detached worktree at the head was removed afterwards. |

## Linter results (run at `085db2a9` in a detached worktree)

| Check | Result |
| --- | --- |
| `python -I scripts/lint-plan-template.py --require-canonical docs/capability-specification-method-plan.md` | Pass (exit 0) |
| `python -I scripts/lint-plan-integrity.py docs/capability-specification-method-plan.md` | Pass (exit 0), but vacuous. `check_text` returns `[]`. The 13-column D rows are rejected and then discarded (`if not deliverables: return []`). The EG rows have 11 columns, which the lint also does not accept (6 or 10 allowed), but they are never reached. VERIFIED by probe. |

## Verified facts used in the verdict

- VERIFIED (`gh api` GET of `main` protection): 9 required checks including `Fast validations`; `required_approving_review_count` 0; `require_code_owner_reviews` false; `strict` false; `enforce_admins` true.
- VERIFIED (`origin/main` `units.yaml`): 102 units; all 102 `id` values are unquoted integers; `state` counts CLOSED 10, NOT_STARTED 80, IN_PROGRESS 2, BLOCKED 1, DEFERRED 2, WITHDRAWN 7. R2-8's rejection is correct.
- VERIFIED (PyYAML 6.0.2, `-I`): `057` to 47, `0x39` to 57, `1:30` to 90, `1_0` to 10, `yes` to True, `~` to None, `.inf` to inf, duplicate key keeps the last value.
- VERIFIED (`python -I scripts/validate-verification-registry.py --registry docs/verification/units.yaml`): passes, 102 units.
- VERIFIED (scratch test): a `scripts/yaml.py` shadow is loaded by a plain `python scripts/t.py` and by `-P`. Under `-I` the shadow is not loaded (the script directory is not on the path). R2-4 is closed.
- VERIFIED (scratch install of `pytest==8.3.4` alone): pip also resolved unpinned `pluggy 1.7.0`, `iniconfig 2.3.1` and `packaging 26.3`. `scripts/requirements-plan-tests.txt` pins only `pytest==8.3.4`.
- VERIFIED (scratch run, Windows): `pytest -c /dev/null` exits 2. `-c NUL` fails at collection. `-c <empty file>` passes. The Linux CI behaviour of `-c /dev/null` is ASSUMED.
- VERIFIED (tree at head): no tracked file matches the refused-file patterns of Section 8.8 today.
- VERIFIED (`.gitattributes`): `* text=auto eol=lf`, plus `*.yaml` and `*.yml` `text eol=lf`.
- VERIFIED (`ci.yml`): triggers `pull_request` (types opened, synchronize, reopened, ready_for_review), `push` to `main`, `workflow_dispatch`; `permissions: contents: read`; `fast-validation` checks out with `fetch-depth: 0`, skips drafts, runs on `ubuntu-slim`, and sets up Python 3.12 (line 63). Its existing plan steps run `python3 -I scripts/validate-plan-standard-v5.py` and `python3 -m pytest -q tests/...` (no `-I`, no `--noconftest`).
- VERIFIED (`ci.yml` line 159 onward): `yamllint` covers only `ansible/`, `kubernetes/` and `gitops/`, not `tests/`.
- VERIFIED (`scripts/lint-plan-template.py`): `is_plan` excludes paths under `evidence`, `templates` and `incidents`, so the review records do not trip the plan linter.
- VERIFIED (`scripts/generate-verification-dashboard.py` line 109): `_UniqueKeyLoader(yaml.SafeLoader)` exists.
- VERIFIED (`docs/evidence/gate-ledger.md` O90, item 3): exception D's scope names "the validator requirement of 4.0.0 Section 13.1 bullet 1 and of 5.0.0 Section 12 item 3". Expiry 2026-12-11.
- VERIFIED (standard 5.0.0 Section 7, final paragraphs): "Acknowledgement and acceptance are separate binding decision-ledger rows; acceptance names finding, scope, owner, expiry, compensating control, and closure condition."
- VERIFIED (`docs/Engineering Documents/sequential-service-build-plan-v2.md`, Section 8.7 document control): "The 2026-10-07 revision of Sections 8.6 and 8.7 ... are PROPOSED until the repository owner approves the pull request that carries them." Current approval status: UNKNOWN from this record.
- VERIFIED (IS-1 Section 8.7.1): F5 maps to units 59, 55 and 57; F22 and F26 are deferred; F32 and F33 are out of scope; several rows are **Proposed** owners. The plan's description is accurate.
- VERIFIED (`scripts/validate-plan-standard-v5.py`): pins the 5.0.0 hashes, the 4.0.0 archive and the activation text. It checks for "exact 16-section scaffold".
- VERIFIED (PR #694): merged 2026-10-20T20:56:55Z (`afbb8d6d`). The standard 5.0.0 `ACTIVE` statement holds.

## Prior findings: status in rev 2.2.0

| Finding | Pass-2 status | Status now | Evidence and residual |
| --- | --- | --- | --- |
| R2-1 (High) | Not closed | Partly closed | The owner's option 2 is written into Sections 6.2, 8.2, 11 and 15, and the cited-record check is now limited to base-ledger IDs and docs files that contain the ID. Still open: the "fresh" `change_ref` is met by any unrelated base-ledger ID; the ledger route does not require the cited row to name the function, which the owner's direction does ask for; the docs route is a substring test. See R3-3. The residual is accepted only if OD-4 binds (R3-2). |
| R2-2 (High, conflict) | Reported to owner | Reporting closed; hold partly closed | The conflict is reported in Document Control and OD-4. The hold is stated in three places with three scopes (Section 2 "every catalog pull request", 3.3 "a catalog pull request", 6.2 "catalog-only pull requests"). The narrowest one leaves the normal route open. See R3-1. |
| R2-3 (High) | Not closed | Closed | Both requirements files are in the pin set (8.8 step 1). The CODEOWNERS lines exist (unenforced). Transitive pytest dependencies are not pinned (R3-10). |
| R2-4 (High) | Not closed | Closed | `-I` on every run, `--import-mode=importlib`, refused files, EG5 branches 5 to 8. Verified by scratch test that `-I` blocks the script-directory shadow. |
| R2-5 (High) | Not closed | Closed | The commit line is separate and `--verify-map` ignores it (8.3 step 8 and 10, Invariant 6, EG4). Rule text only; runtime evidence waits for D4. |
| R2-6 (Medium) | Not closed | Partly closed | D2 is owner-merged; no catalog pull request is agent-merged before D5 and OD-4. The hold does not cover mixed packet pull requests (R3-1). |
| R2-7 (Medium) | Not closed | Closed | `PATH` allows single inner spaces; the regex matches the IS-1 path by hand (letters, `/`, `-`, `.`, one space). The real path is a required passing test (Section 11). |
| R2-8 (Medium) | Rejected with evidence | Closed (rejection upheld) | Verified: 102 unquoted integer ids. The comparison as integers is stated. |
| R2-9 (Medium) | Not closed | Closed | `git ls-tree -r HEAD --` for each fixture folder (mode, blob, path); per-file blob hashes; any mode other than `100644` fails. Literals are not computable until D5. |
| R2-10 (Medium) | Not closed | Partly closed | Governed: function `owner_unit`, `owner_basis`, `status`, `depends_on`, `contract`; new adopted functions; feature `disposition` and `source`. Ungoverned: `owner_source`, new `proposed` functions, new features, `title`, `source_ids` (R3-19). |
| R2-11 (Medium) | Not closed | Partly closed | The argument is in Section 12. D8's path list names the ledger row with item 5. EG8 does not test the role preservation (R3-24). |
| R2-12 (Medium) | Not closed | Closed | EG5 has 11 branches, including the owner's case (1) and branches 5 to 8. EG3 is limited to unit-test attacks. Two EG5 branches have no expected code (R3-7). |
| R2-13 (Medium) | Not closed | Closed | EG7 minimum with a "recorded reason" escape (the reviewer judges it). EG8 writer named as a separate session, 3 variants. |
| R2-14 (Low) | Not closed | Closed | 60 s in 8.5 and EG3; SLI excludes `PIN_MISMATCH`. |
| R2-15 (Medium) | Not closed | Closed | `BLOCKED` replaces `PARTIAL`; OD-1 has the owner name the pilot planner. |
| R2-16 (Low) | Not closed | Closed | D7 is a record and is never reverted; Invariant 11 is limited to CI and listed links. |
| R2-17 (Low) | Not closed | Closed | Residual row with owner and expiry 2026-12-11 (exception D's scope includes identifier-registry checks, O90 item 3). |
| R2-18 (Low) | Not closed | Closed | D7 depends on D4 and D5. |
| R2-19 (Low) | Not closed | Closed | OD-5 asks the owner to confirm scope. JSON output is not covered by it (R3-16). |
| F2 | Partly closed | Closed | OD-1 names the owner's decision on the pilot planner; `BLOCKED` verdict. |
| F8 | Partly closed | Partly closed | Tool and pin items closed. Open: R2-1 residual (R3-3) and the hold scope (R3-1). |
| F10 | Partly closed | Closed | Insertion writer named; 3 variants. The keyword check remains the first check. |
| F14 | Partly closed | Closed | OD-5 scope question. |
| F15 | Partly closed | Partly closed | The catalog-reference list for a rollback is still a manual list in the revert pull request (Section 14). |
| Standard hash precondition (pass-2 attack 20) | Folded into R2-17 | Not closed | Section 2 requires the SHA-256 of standard Sections 2, 3, 4 and 9, but gives no extraction rule and no record location (R3-18). |

## New findings

Material means: the finding would make a gate untestable, a control ineffective, or a claim false.

| ID | Sev | Material | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| R3-1 | High | Yes | Section 6.2 row "Later catalog-only pull requests"; Section 3.3; Section 2 OD-4; Sections 8.1 and 8.4 | The hold on agent merges of catalog changes covers only "catalog-only" pull requests in 6.2. But Sections 8.1 and 8.4 put each unit's catalog functions in that unit's packet pull request, and the pilot packet (Section 2) adds functions too. Those mixed pull requests touch no owner-trigger path, so `AGENTS.md` lets an agent merge them. The R2-2 hold therefore does not reach the normal route for catalog edits. | State the hold as: any pull request that changes `docs/capabilities/catalog.yaml` or `catalog.schema.json`, whatever else it changes, is owner-merged until D5 merges and OD-4 binds. Use the same wording in 6.2, 3.3, Section 2 and Section 11. Add the pilot packet to the table. |
| R3-2 | High | Yes | Section 2 OD-4; Section 15 accepted-residual row; Document Control | The owner's ruling and the acceptance of the residual are proposed as one approval row. Standard 5.0.0 Section 7 requires separate acknowledgement and acceptance rows, and an acceptance that names finding, scope, owner, expiry, compensating control and closure condition. The residual's expiry is "6.0.0 plan, or the end of the agent-merge period, whichever is first", which is not a dated expiry, and the closure condition is not stated. | Split OD-4 into an acknowledgement row and an acceptance row. Give the acceptance a calendar expiry (for example 2026-12-11, aligned with exception D, or 2027-01-31, aligned with OD-2). State the closure condition. |
| R3-3 | Medium | Yes | Section 8.2 `GOVERNANCE_DELTA`; Section 8.2 Invariant 5; Section 11; Section 15 accepted-residual row | Three points weaken the "fresh change_ref" control as described. (a) "Differs from the base value" is satisfied by any unrelated base-ledger ID, so a new `change_ref` costs nothing. (b) The ledger route does not require the cited row to name the function; the owner's direction asks for "a cited packet that names the function". (c) "Whose head content contains the changed entry's ID" is a substring test, so `FN.X.1` matches `FN.X.12`. Section 15 describes the validator as proving the `change_ref` is "fresh". | Require a whole-token match for the ID. Require the packet route to name the ID as a whole token. Either require the ledger route to name the ID, or state that a base-ledger row is accepted as any unrelated row. Reword "fresh" to "differs from the base value". Add tests for (a) to (c). |
| R3-4 | Medium | Yes (claim false) | Section 2, VERIFIED bullet on O90 ("its scope names 5.0.0 only") | O90 item 3 names two scopes: the validator requirement of 4.0.0 Section 13.1 bullet 1 and of 5.0.0 Section 12 item 3. The plan's VERIFIED claim is wrong. The OD-3 conclusion stands. | Correct the sentence to name both scopes. |
| R3-5 | Medium | Yes | Section 8.2 rule `MATURITY_FIELD` | The banned keys and values are not listed ("this rule names the banned words for clear errors", but no list appears). EG2 depends on the rule. `status: active` for a function and `disposition: ACTIVE` for a unit in `units.yaml` overlap, and the plan does not say whether `active` is banned. | List the banned keys and values in the rule. State whether `active` is allowed as a function status. |
| R3-6 | Medium | Yes (untestable) | EG1 threshold and D1 fixture `docs/reviews/fixtures/capability-function-ownerless.md` | EG1 requires that "fixture fails with `OWNER_REQUIRED`". `OWNER_REQUIRED` is a catalog-validator code, but the fixture is a Markdown method example, and the validator reads catalog YAML. As written, the gate cannot be run. | Either make the ownerless fixture a catalog YAML file that the validator runs, or name a checklist failure code and state that the check is a reviewer checklist. |
| R3-7 | Medium | Yes (untestable) | EG5 branches (10) "catalog deleted" and (11) "catalog renamed"; Section 8.8 step 2 | The step asserts that `docs/capabilities/catalog.yaml` exists in base and head and fails otherwise. No code is defined for that failure, in the Section 8.2 table or in 8.8. EG5 requires "11 of 11 fail with the expected code", so two expectations are undefined. | Name the code (for example `CATALOG_MISSING`) in Section 8.2 and 8.8, and state it in EG5 for branches 10 and 11. |
| R3-8 | Medium | Yes | Section 7 "Required" column versus Section 6 "Maturity" column | Section 7 requires "Verified (static and unit)" for the catalog and "Verified (unit)" for the selector, and "Verified (static)" for the method. The deliverables stop short: D1 "Specified to Coded"; D2 "Specified to Coded"; D3, D4 and D5 "Coded". EG3 and EG4 are the unit tests that the standard's Verified state needs, but no deliverable targets Verified. Standard 3 requires each deliverable to record its maturity transition and required final state. | Make each deliverable's maturity column match the Section 7 required state (for example D3 "Coded to Verified", D4 "Coded to Verified"), or lower the Section 7 requirement with its reason. |
| R3-9 | Medium | Yes | Sections 8.2, 8.3 and 11; Section 9 row "units.yaml state is stale" | The selector treats units with state `CLOSED` as met dependencies. `units.yaml` is not in `GOVERNANCE_DELTA`, and a state change there is not an owner-merge trigger in `AGENTS.md`. The closure check in `scripts/validate-verification-registry.py` (`check_closure`, lines 183 to 208) checks only the form of a closure file: the path, a `**Closed:**` line, and unit numbers. An agent can add such a file in a docs-only pull request. R2 attack 12 called this "mitigated; not a finding", which overstates the check. Section 11 does not list `units.yaml` as an input that can steer readiness. | Add `units.yaml` state changes to Section 11 as a readiness input. Either make them owner-merged (CODEOWNERS is unenforced, so this needs a stated rule), or add a state-transition check. If neither, record the residual with an owner and expiry. |
| R3-10 | Medium | Yes | Section 8.8 step 1 and Section 11 "Supply chain"; Section 8.6 ("pinned dependencies") | `scripts/requirements-plan-tests.txt` pins only `pytest==8.3.4`. A scratch install resolved unpinned `pluggy 1.7.0`, `iniconfig 2.3.1` and `packaging 26.3` (VERIFIED). `scripts/requirements-lint.txt` pins its transitive dependencies, which is the repository's own convention. The plan says the pytest environment is pinned, so a clean run can use different test-runner code, and the version check does not cover the transitive packages. | Pin the transitive dependencies in `requirements-plan-tests.txt` (pluggy, iniconfig, packaging, and any marker-conditional package the resolver adds). Add them to the version check and to the pin list, or state the residual. |
| R3-11 | Medium | Yes | Section 8.8 step 3 (`-c /dev/null`); EG3 and EG4 commands; Section 8.8 "local evidence commands use -P or a virtual environment" | The documented pytest command uses `-c /dev/null`. VERIFIED on this Windows workstation: `-c /dev/null` exits 2, `-c NUL` fails at collection, `-c <empty file>` passes. The plan allows local evidence runs, so the documented command cannot be run on the workstation. Linux CI behaviour is ASSUMED. | Use a committed empty ini file that is pinned and not on the refused list, or restrict the EG3 and EG4 evidence to a Linux run and say so. |
| R3-12 | Medium | Yes | EG5 evidence (Section 13 row, Section 16 row, Section 8.8 end: "committed log excerpts with their SHA-256") | Committing the EG5 evidence to the D5 branch changes the head. The evidence then describes an earlier SHA, which breaks the standard's binding of evidence to the exact tested commit (Section 5, Section 11 "verdict binding"). | Record the tested head SHA and each mutation branch's head SHA in the evidence. Put the evidence in a later pull request, or define the evidence-only commit and require a fresh required-check run on the final head. |
| R3-13 | Medium | Yes | Section 8.8 (fixture folders), Section 8.2 (`ENCODING`, `YAML_ALIAS`, `DATA_HYGIENE` over both fixture folders), Section 11 attack list | The attack inputs include a 9-level alias bomb, `!!python/object`, a BOM, a UTF-16 file, an IP address, an email, a token and deep nesting. If any of them is committed under the two fixture folders, the validator's default run fails on its own fixtures, because it scans those folders for `ENCODING`, `YAML_ALIAS` and `DATA_HYGIENE`. The plan does not say where the mutation inputs live. | State that hostile and mutation inputs are generated in test temporary directories. Committed fixtures hold only clean baselines. Add a test that the default run passes on the committed folders. |
| R3-14 | Medium | Yes | Section 2 VERIFIED bullet on IS-1 Section 8.7; Section 8.1 (seed) | IS-1 Section 8.7's document-control text on `origin/main` says the 2026-10-07 revision is PROPOSED pending owner approval. The plan's seed draws on that section for `adopted` dispositions and VERIFIED mappings, and does not say so. Current approval status is UNKNOWN from this record. | Disclose the status. Either make the seed wait for the approved IS-1 revision, or mark the affected dispositions `proposed`. |
| R3-15 | Medium | Yes (control) | Section 8.2 `DATA_HYGIENE` exemption ("a line ... that starts with `sha256:` followed by exactly 64 lowercase hexadecimal characters") | The exemption does not require the line to end after the hash. A line such as `sha256:<64 hex> <token>` would be exempt on its whole length, so a token or address placed after the hash passes. This is the hole pass 2 (SEC2-8) asked to close. | Exempt only the complete line `^sha256: [0-9a-f]{64}$` in the fixed header position. Add an adversarial test: a token or address after the hash on the same line must fail. The security pass should confirm. |
| R3-16 | Low | No | Section 8.3 (`--format markdown\|json`); Section 4 ("Markdown and JSON") | No gate, consumer or pilot step uses JSON output. It is beyond the owner's direction, and `AGENTS.md` Section 11 forbids unrequested features. | Remove JSON output, or put it under OD-5 as a scope question. |
| R3-17 | Low | No | EG3 and EG4 (both cite "the Section 8.8 pytest command") | Each EG cites the same command, which runs both test files. | Give each EG its own per-file command. |
| R3-18 | Low | No | Section 2 precondition ("records the SHA-256 of standard Sections 2, 3, 4 and 9") | There is no extraction rule for "Sections 2, 3, 4 and 9", and no record location. This is pass-2 attack 20, still open. | Define the extraction (heading boundaries, line endings) and name the record file. |
| R3-19 | Low | No | Sections 8.2 and 11; Section 15 | Several inputs that change maps are ungoverned: new `proposed` functions (ranked and listed for the unit), new features (any disposition), `owner_source` changes on existing functions, and `title` and `source_ids` (printed only). Section 11 lists the governed set accurately, but Section 15 does not name these as residuals. | Name them in Section 15 as residuals with owner and expiry, or extend `GOVERNANCE_DELTA`. |
| R3-20 | Low | No | Section 8.3 (`--registry`); Section 6.1 and EG table (EG.CS.2 title) | `--registry` is the units registry (`units.yaml`), but "registry" also means the plan ID registry (Section 6.1). The registry file's title for EG.CS.2 says "with no status field", while the schema has a function `status` field. | Define `--registry` as the path of `units.yaml`. Reword the EG.CS.2 title to match the schema. |
| R3-21 | Low | No | Section 15 row on `lint-plan-integrity.py` | The row says the lint rejects 13-column rows. VERIFIED: the EG tables (11 columns) are also rejected by the lint, which accepts 6 or 10. | Say both in the row. |
| R3-22 | Low | No | Section 8.8; Section 16 | CI's `fast-validation` uses Python 3.12 (`ci.yml` line 63). The planner's experiments cite Python 3.11.9. | State that all EG evidence runs under 3.12 in CI, and re-run the experiments there. |
| R3-23 | Low | No | Section 8.8 step 1 (pins from `git cat-file blob`) | The pin step hashes Git blobs, but the tools execute the checked-out bytes. `.gitattributes` is repository-controlled (`* text=auto eol=lf`) and is not pinned or owner-reserved, so it can change checked-out bytes. | After checkout, assert that the working-tree files equal the blobs (`git diff --exit-code`, or a hash of the working files). Pin `.gitattributes` or list it as an owner-merged path. |
| R3-24 | Low | No | EG8; Section 12 item 5 | EG8 does not check that the 5.1.0 ledger row preserves the optional-profile roles, although D8's path list names the row. R2-11 is partly closed. | Add the role-preservation check to EG8. |
| R3-25 | Low | No | Section 8.2 (exit codes) and EG3 | Only selector exit codes are defined (0, 1, 2, 3, 4). The validator's exit code for a rule failure is not stated, but CI and EG3 depend on a non-zero exit. | Define the validator's exit codes. |

## Attacks tried and results

| # | Attack or check | Method | Result |
| --- | --- | --- | --- |
| 1 | Plan linters at head | Detached worktree at `085db2a9`, `python -I` | Template lint passes. Integrity lint passes but is vacuous (`check_text` returns `[]`). |
| 2 | Branch protection facts | `gh api` GET | Holds: 9 checks, 0 approvals, code-owner review off, strict off. |
| 3 | PR head movement | `gh pr view 710`; `git diff --stat` | Head is now `e4f8e96d`, which adds only a security record. Plan and registry unchanged. |
| 4 | `units.yaml` id types and states | `grep`; PyYAML load; registry validator | 102 integer ids; validator passes. R2-8 rejection upheld. |
| 5 | YAML typing and duplicate keys | PyYAML 6.0.2, `-I` | Matches the plan's VERIFIED claims. |
| 6 | Script-directory shadow | Scratch `scripts/yaml.py` | Loaded by plain run and `-P`; not loaded under `-I`. R2-4 closed. |
| 7 | Pytest config flag | Scratch run with `-c /dev/null`, `-c NUL`, `-c empty.ini` | `/dev/null` and `NUL` fail on Windows; empty ini passes (R3-11). |
| 8 | Pytest transitive dependencies | Scratch install of `pytest==8.3.4` | Unpinned `pluggy`, `iniconfig`, `packaging` resolved (R3-10). |
| 9 | Refused-file rule on the current tree | `git ls-files` | No tracked file matches; the rule cannot fail today. |
| 10 | Agent-merge hold coverage | Read 3.3, Section 2, 6.2, 8.1, 8.4 | Hold omits mixed packet and pilot pull requests (R3-1). |
| 11 | `GOVERNANCE_DELTA` by reading | Unrelated base-ledger ID; substring ID; fresh values | Passes as written (R3-3). |
| 12 | Owner-trigger wording | `AGENTS.md` line 123 | Plan's description matches. |
| 13 | Exception D scope | O90 item 3 | Claim is wrong (R3-4). |
| 14 | Acknowledgement and acceptance rows | Standard 5.0.0 Section 7 | Plan combines them (R3-2). |
| 15 | Maturity consistency | Section 7 versus Section 6 maturity column | Required states not reached by any deliverable (R3-8). |
| 16 | Banned-word list | `grep` for "banned" | No list in the plan (R3-5). |
| 17 | EG1 fixture | D1 path and EG1 threshold | Markdown fixture cannot produce `OWNER_REQUIRED` (R3-6). |
| 18 | EG5 expected codes | Section 8.2 table; 8.8 step 2 | No code for missing or renamed catalog (R3-7). |
| 19 | Fixture location | Section 8.8 and 11 against Section 8.2 scope | Committed hostile fixtures would fail the validator's own default run (R3-13). |
| 20 | CLOSED steering | `check_closure` and state rules (lines 183 to 208, 269 to 276) | Form-only check; not governed (R3-9). |
| 21 | IS-1 status | IS-1 document control on `origin/main` | Section 8.7 PROPOSED (R3-14). |
| 22 | DATA_HYGIENE exemption | Read rule text | Whole-line hole (R3-15). |
| 23 | CI trigger and checkout facts | `ci.yml` lines 1 to 50, 159 to 257 | Matches the plan; new steps have no gating; `fetch-depth: 0`. |
| 24 | Plan-linter scope in CI | `ci.yml` line 237 onward; `lint-plan-template.py` `is_plan` | Evidence directory excluded; the plan's new files are not linted as plans. |
| 25 | Line endings | `.gitattributes`; `git ls-files --eol` | LF enforced. No CRLF issue for the ASCII rule. |
| 26 | Registry consistency | Read `registry.yaml` | 16 entries; D6 and EG6 withdrawn; titles consistent except EG.CS.2 (R3-20). |
| 27 | Mutation branch EG5 pushes | Section 16 preflight against AGENTS Section 12 | Authorization statement is consistent with AGENTS. |
| 28 | Scope creep (AGENTS Section 11) | Owner direction versus new items | JSON output is unrequested (R3-16). Other additions are owner-directed or flagged as OD-5. |

## Left open

- R2-2 ruling and the OD-1 to OD-5 decisions are owner decisions. I did not decide them.
- The security pass for `e4f8e96d` is not covered by this record. R3-10, R3-11, R3-13, R3-15 and R3-23 touch security-controlling paths and should go to the security pass.
- Runtime behaviour of the validator, selector, CI steps and mutation branches cannot be tested until D3 to D5 exist. Determinism, rule, and CI claims are reading-only, apart from the scratch experiments above.
- CI behaviour of `-c /dev/null` on Linux is ASSUMED.
- The registry check (R2-17) is not run by any validator.
- Scratch experiments used Windows Python 3.11.9. CI uses 3.12 (R3-22).

## Verdict

REQUEST CHANGES

Material findings: R3-1, R3-2, R3-3, R3-4, R3-5, R3-6, R3-7, R3-8, R3-9, R3-10, R3-11, R3-12, R3-13, R3-14, R3-15. No Critical findings.
