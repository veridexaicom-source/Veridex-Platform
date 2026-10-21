<!-- Saved verbatim by the planner session from the reviewer's final report (independent subagent session), 2026-10-21. Only this comment was added. The subagent transcript shows 71 turns on `claude-haiku-5-5` (plus the one hand-off line from the Opus planner), matching the model the report states. -->

# Tier 2 adversarial plan review, pass 2: CAPABILITY-SPEC-METHOD-PLAN rev 2.1.0

| Field | Value |
| --- | --- |
| Role | Reviewer (independent Tier 2 adversarial plan review, pass 2; standard 5.0.0 Section 7; AGENTS.md "Agent Roles"). The security pass is not covered by this record. |
| Model | `claude-haiku-5-5` (Haiku 5.5), Claude Code subagent |
| PR / branch | #710 (draft), `docs/capability-spec-plan-rev2` |
| Exact head SHA | `d80bf1b1774907ec570bef9b263c229b8967e4f9` |
| Date | 2026-10-21 |
| Scope | `docs/capability-specification-method-plan.md` (rev 2.1.0, 780 lines) and `docs/capability-specification-method-plan-id-registry.yaml` (16 entries), read from Git at the head. Governing files read from `origin/main` (`3896a528`, the same commit the plan inspects). Linters run in a detached worktree at the head, removed afterwards. Pass-1 records read from the branch. |
| Independence | Separate session from the planner (Opus 5.5) and from pass 1 (`claude-sonnet-5-5`). Read the repository itself. Read-only: no edits, commits, pushes, PR comments, approvals or merges. Used only the default read-only `gh api` GET of branch protection and local git. No secrets, kubeconfig or cluster access. The GitHub account is shared, so independence rests on session and model. |

## Linter results (run at the head)

| Check | Result |
| --- | --- |
| `lint-plan-template.py --require-canonical docs/capability-specification-method-plan.md` | Pass (exit 0) |
| `lint-plan-integrity.py docs/capability-specification-method-plan.md` | Pass (exit 0), but vacuous. I called `check_text` directly and it returns `[]`. The 13-column D rows are rejected and then discarded (`if not deliverables: return []`, lint line 71), and the EG rows are never reached. Section 15 row 2 describes this correctly. |

## Branch protection (VERIFIED, `gh api` GET on `main` protection)

9 required checks, including `Fast validations`. `strict: false`. Required approving reviews 0. Code-owner review off. `enforce_admins: true`. This matches Section 15 and O90.

## Pass-1 findings: status in rev 2.1.0

| Finding | Status | Evidence / residual |
| --- | --- | --- |
| F1, SEC-12 (D8 scope) | Closed, with one gap (see R2-13) | D8 path list (Section 6) now covers the validator logic, archive, adapters, AGENTS.md, template-fence rule and the Section 2 exemption (Sections 6, 12, EG8). |
| F2 (pilot precondition, OD-2) | Partly closed | Trigger, precondition and end date exist (Sections 2, 9). Pilot planner is not named (OD-1 names the unit only). `PARTIAL` is not a closure status in standard 5.0.0 or the template (template gate results are `PASS`/`FAIL`/`BLOCKED`) (R2-16). |
| F3 (readiness undefined) | Closed | Sections 8.2 and 8.3 steps 3 to 5 define deferred, withdrawn and every unit state, numeric ID order, and per-unit feature counts. `DEPENDENCY_INACTIVE` added. |
| F4 (status vs no-status invariant) | Closed | Invariant 1 reworded. `MATURITY_FIELD` replaces `STATUS_FIELD`. |
| F5 (`SEED_COVERAGE`) | Closed | "At least once" (Section 8.2). |
| F6 (rule gaps and overlaps) | Closed | New rules `DUPLICATE_KEY`, `OWNER_SOURCE`, `PATH`, `FEATURE_INACTIVE`, `FROZEN_FIELD`, `GOVERNANCE_DELTA`. Rule order defined. The new `PATH` regex has its own defect (R2-7). |
| F7, SEC-6, SEC-13 (CI base, `if:`, per-event base) | Closed | Section 8.8 steps 2 and 3: no `if:`, per-event base, fail closed, `env:` only, no creation exemption, committed evidence. |
| F8, SEC-1 (tool names, pins, owner merge) | Partly closed | Tools renamed under `lint-*` and `check-*`. Pins in `ci.yml`. Merge table 6.2. Still open: `scripts/requirements-lint.txt` is unpinned and unowned (R2-3); imported helper modules are not pinned and the directory can be shadowed (R2-4); the catalog-only agent-merge path (R2-1); and the pre-D5 window (R2-6). |
| F9, SEC-11, F14 (D6 withdrawn) | Closed | Withdrawal allowed by standard Section 3 ("IDs ... remain in the registry when withdrawn"). Registry entries `D.CS.6` and `EG.CS.6` are `withdrawn`. No dangling references: every mention of D6 or EG6 says withdrawn. |
| F10, SEC-12 (obligation test, EG8) | Partly closed | Checklist and adversarial insertion test added. Keyword list is still the primary check, and the insertion variant's author is not specified (R2-14). |
| F11 (review pointer) | Closed | Document Control points to the Review Manifest (Section 16) and standard Section 7. |
| F12 (unit register) | Closed | Section "Unit Register" names the maturity-register row and columns. |
| F13 (integrity lint mechanism) | Closed | Section 15 row 2 now describes the discard-errors behavior. The lint is still vacuous for this plan (see linter table). |
| F14 (scope) | Partly closed | D6 removed. Seed kept with a stated reason (Section 3.1). Open scope questions are listed under R2-19. |
| F15 (rollback order) | Partly closed | "D5 first for D3 or D4" is stated (Section 14). Catalog-reference check is a manual list in the revert pull request, not a link check. |
| SEC-2 (loader, YAML typing) | Closed | Section 8.2 loader contract. Typing claims are VERIFIED (see below). New typing gap for `units.yaml` ids (R2-8). |
| SEC-3 (aliases, depth, iteration, wrapper) | Closed | Section 8.2 and 8.5. |
| SEC-4 (schema pin, literal arguments, banner) | Closed | Pinned schema, `SCHEMA_INTEGRITY`, literal CI arguments, non-default banner. |
| SEC-5 (immutability, blocked-becomes-ready) | Partly closed | `GOVERNANCE_DELTA` exists, but its `change_ref` can be satisfied within the same change (R2-1). |
| SEC-7 (owner_source, proposed to adopted) | Closed | `OWNER_SOURCE` and the governance delta. Section 8.1 states that the catalog is authoritative for function ownership only. Residual: existence, not decision (Section 15). |
| SEC-8 (injection) | Closed | `TEXT` rule, code spans, data label, fixed line prefix, ASCII JSON. |
| SEC-9 (data hygiene) | Closed | `DATA_HYGIENE` covers the catalog and selector fixtures. |
| SEC-10 (verify-map, binding) | Partly closed | `--verify-map` exists, but the header commit makes it fail by construction (R2-5). |
| SEC-14 (`SOURCE_PATH`) | Closed | `PATH` rule, exact-case `git ls-files`, mode 120000 from git, `EXT:` never opened. The regex rejects spaces, which breaks the IS-1 path (R2-7). |
| SEC-15 (digits, order, types) | Closed | `[0-9]`, numeric sort, `owner_unit` type rules. |
| SEC-16 (resource bounds, precedence, requirements) | Closed | Section 8.2 limits, rule order, residual row. |

## New findings

| ID | Sev | Location | Finding | Required fix |
| --- | --- | --- | --- | --- |
| R2-1 | High | Section 6.2 (lines 274-277), Section 8.2 `GOVERNANCE_DELTA` and `OWNER_SOURCE`, Section 11 | The plan says a catalog-only pull request may be agent-merged. The validator accepts an ownership, status or dependency change when `change_ref` is either a ledger ID present in `gate-ledger.md` or a `docs/` path the same change modifies. An agent can therefore reassign a function to another unit in one pull request, citing a line it adds to a `docs/` file in that pull request. `OWNER_SOURCE` accepts any `docs/` path. A row an agent merged is non-binding (AGENTS.md "Agent Merges", last paragraph), but the validator checks only presence. The agent-merge path has no reviewer (AGENTS.md: a reviewer is not a condition). Section 11 says governance manipulation is stopped, which is not true on this path. Residual risk (Section 15) rates it Medium and says the plan reviewer checks the cited record, but no plan reviewer runs on an agent merge. | Remove owner_unit, owner_basis, status and depends_on changes from agent merge: add `docs/capabilities/catalog.yaml` ownership changes to the owner-merge row of 6.2 and state it in Section 11. Alternatively, make the validator accept only a ledger row that the owner merged (check `git log` authorship or the row's merge) and a `change_ref` that is not in the same change. Correct the Section 11 claim and the Section 15 row. |
| R2-2 | High (conflict, to owner) | Section 6.2 vs standard 5.0.0 Section 7 and AGENTS.md "Agent Merges During App Build" | Standard Section 7 (precedence 2) says "for every material change" an independent Full Context Review is required, and a reviewer is separate from the builder. AGENTS.md (precedence 5) says a separate reviewer is not a condition of an agent merge. The plan's catalog-only agent-merge path relies on the AGENTS.md rule. Whether a unit planner's function-ownership edit is "material" is a judgment. Under AGENTS.md Section 0 this is a conflict of instructions in a review rule. Stop and report. This review does not resolve it. | Owner decides: (a) whether catalog edits that change ownership, status or dependencies count as material under standard Section 7, which would require an independent review and an owner-merge; or (b) a ledger row that accepts the agent-merge path with an expiry. Until then, 6.2 should not invite agent merges of those edits. |
| R2-3 | High | Section 8.8 step 1, Section 11 "Supply chain", Section 6.2; `scripts/requirements-lint.txt`; `.github/workflows/ci.yml` lines 85-86, 280 | The required job installs `scripts/requirements-lint.txt` (VERIFIED). That file is not in the pin set and does not match the owner-merge globs (`scripts/lint-*`, `scripts/check-*`). A pull request can change a pinned version or add a package, and the validator then runs with different code. No pinned file changes, so `PIN_MISMATCH` does not fire. This defeats the owner direction ("protect the tools") and the Section 11 claim of "no new dependency". | Add `scripts/requirements-lint.txt` to the 8.8 pin set and to CODEOWNERS. Add it to the owner-merge list in 6.2. State that the version pins are not hash pins (Section 15 keeps this as residual). |
| R2-4 | High | Section 8.3 (command line), Section 8.8 step 3, EG3/EG4 commands | `python3 scripts/<tool>.py` puts `scripts/` first on `sys.path`. A pull request that adds `scripts/yaml.py` (or `scripts/jsonschema.py`, `scripts/sitecustomize.py`) changes what the pinned validator imports. No pinned file changes, the owner-merge globs do not match, and `PIN_MISMATCH` does not fire. VERIFIED in a scratch test on this machine (Python 3.11.9): a shadow `scripts/yaml.py` was loaded in place of PyYAML; `python -P` loads the real module. `python3 -m pytest` from the repository root has the same exposure. | Run every tool and test with `python3 -P` (or `-I` with an explicit site path) and write that into Section 8.8 step 3 and the EG3 and EG4 commands. Add a mutation branch for a shadow module in EG5. |
| R2-5 | High | Section 8.3 step 8 (header carries `git rev-parse HEAD`), step 10 (`--verify-map` exits 4 on any byte difference), Invariant 6, EG4, EG7 | A map pasted into a packet records the commit before the packet commit. Any later commit changes the header, so `--verify-map` fails on any checkout other than the one that produced the map. EG7 requires exit 0. Invariant 6 says output depends on input bytes only, but the header includes the commit. This is a structural failure, not a bug to fix later. | Keep the commit out of the compared bytes (print it on an informational line that `--verify-map` ignores, or bind the header only to the tool, schema, catalog and registry hashes). Say exactly which bytes `--verify-map` compares. Add to EG4 a test that the output differs only in the commit line across two commits. |
| R2-6 | Medium | Section 6.2 (D2 row), Section 6 D2 "checked by D3 once D5 runs", Section 8.8 | No required check covers catalog pull requests until D5 merges. D2 is agent-mergeable, so the seed lands unchecked. Any agent-merged catalog edit between D3 and D5 is also unchecked. The owner's direction (no unchecked catalog change through the tools) is not met in that window. | Require D5 to merge before D2 merges (or make D2 owner-merged). Forbid catalog pull requests between D3 and D5 by a stated rule, or put D5's step in the same pull request as D3. |
| R2-7 | Medium | Section 8.2 `PATH` rule `^[A-Za-z0-9._/-]+$`; Section 8.2 feature `source`; Section 2 (VERIFIED basis, line 62) | The IS-1 source the plan cites is `docs/Engineering Documents/sequential-service-build-plan-v2.md` (VERIFIED in `git ls-files`). It contains a space. The regex rejects it (evaluated with Python `re`: no match). `EXT:` is for external documents only, and this document is in the repository. The seed's `source` and any `owner_source` that cites it cannot pass `PATH`. D2's Exit Gate (33 of 33 source gaps) cannot be met as written. | Decide the rule: allow spaces in this one character class with a test, or name a repository alias for the document. State the choice in Section 8.2 and add a seed-coverage fixture that uses the real path. |
| R2-8 | Medium | Section 8.2 loader contract (integers only for `^[1-9][0-9]{0,2}$`), `OWNER_UNKNOWN`, Section 8.3 unit N; `docs/verification/units.yaml` | VERIFIED: `units.yaml` stores unit ids as quoted strings (for example `id: '57'`, and the file has 102 units). The loader keeps `'57'` as a string, while `owner_unit` is an integer. `OWNER_UNKNOWN` and the selector's comparison with unit N therefore never match unless the plan defines normalization. | Define in Sections 8.2 and 8.3 that `owner_unit`, the selector's N and `units.yaml` ids are compared as the decimal string of the integer. Add a fixture with `'57'` and `57`. |
| R2-9 | Medium | Section 8.8 step 1 ("one manifest hash"), pin scope | The fixture-directory "manifest hash" is not defined (how files are listed, sorted, hashed, and whether added or removed files change it). The pin set is a list of files, and it does not cover modules the tools import or other files they read. | Define the manifest algorithm (sorted relative paths, byte hash per file, added and removed files change the result). Pin every module the tools import, or the whole `scripts/` set the tools can load (with R2-4). Add an EG5 branch that adds a new fixture file. |
| R2-10 | Medium | Section 8.2 (`GOVERNANCE_DELTA` scope), Section 8.3 readiness | `GOVERNANCE_DELTA` covers function owner, owner_basis, status and depends_on only. Feature `disposition`, `title`, `source_ids` and `feature` changes are printed, not gated, so a feature can move from `proposed` to `adopted` silently. The printed output is a review item, and on the agent-merge path there is no reviewer (R2-1). | Add feature `disposition` to `GOVERNANCE_DELTA`, or state explicitly that feature disposition is not an input to readiness. |
| R2-11 | Medium | Section 12 (Migration), standard Section 2 step 2 and Section 12 items 2 and 5 | Standard Section 2 step 2 requires every packet to create a "capability list". D8 defines that list in 5.1.0 as the optional map. Defining the content of a required packet field may count as a required-field change, which Section 12 classes as major. The plan asserts "minor" without analysis. Section 12 item 5 (optional-profile roles stated in the binding row) is not in D8's list. | Add to Section 12 (or EG8) a short analysis of why defining the "capability list" is not a required-field change, or move that part to 6.0.0. Add item 5 to D8's path list and EG8. |
| R2-12 | Medium | EG5 mutation branches; EG3 "every Section 11 attack has a test" | EG5's five branches do not include the owner's named case: a pull request that changes the validator and the catalog together, and one that adds a file under a pinned directory. Several Section 11 attacks (pull request edits validator and catalog together; `if:` added to the step) are CI-level and cannot be tested by EG3's unit tests, yet EG3 claims every attack. | Name the owner's case as an EG5 branch. Restrict EG3's "every attack" to attacks that a unit test can run, and list the rest under EG5. |
| R2-13 | Medium | EG7, EG8 thresholds | EG7 has no minimum: an all-ready or empty pilot map passes "100%". OD-1's rationale (unit 57 exercises the blocked path) is not a threshold. EG8's obligation test is a keyword search plus a reviewer-judged insertion test with one variant, and the variant's author is unspecified. | EG7: require at least one ready and one blocked function, and at least one ranked tie-break, or record why not. EG8: name who writes the insertion variant (not the D8 builder), and use a fixed set of variants. |
| R2-14 | Low | Section 8.5 vs EG3; Section 10 vs EG3 | Section 8.5 says EG3 measures against the 15-minute job timeout, but EG3's threshold is 60 s. Section 10 says "100% of the rules in Section 8.2", but EG3 excludes `PIN_MISMATCH`. The unblock-count bound (memoized unit sets over 5,000 nodes and 20,000 edges) is unmeasured. | Align the thresholds and the SLI wording. State the measured maximum-size runtime in the EG3 record. |
| R2-15 | Medium | Section 2 (OD-2), Section 9 (failure model), Section 14; standard 5.0.0 Section 9 and template | `PARTIAL` is not a closure status in standard 5.0.0 or the template. Gate results are `PASS`, `FAIL` or `BLOCKED`. OD-1 names no pilot planner. | Use `BLOCKED` (or define `PARTIAL` in the plan's closure record, with the standard's agreement). Name the pilot planner as an owner decision in OD-1 or state who names it. |
| R2-16 | Low | Section 14 (rollback order), Invariant 11 | Rollback order omits D7 (a review record). Invariant 11 says reverting any deliverable "leaves every existing plan and packet valid", but reverting D1 removes the method document that packets link. | Add D7 to the rollback order as "record only". Limit Invariant 11 to link validity, or add a link check to the revert pull request. |
| R2-17 | Low | Section 3.2, Section 8.2 (registry), standard Section 3 and Section 8 | The ID registry is not checked by any validator or CI step (no `*id-registry*` reference in `scripts/` or `ci.yml`). Standard Section 3 says IDs are unique, contiguous and never reused, and Section 8 says such rules are machine-enforced before activation. The plan relies on review. | Note it as a residual risk with an owner and expiry, or add a small registry check to D3's scope with its own mutation tests. |
| R2-18 | Low | Section 6 D7 dependencies | D7 lists only D5, but its pilot uses the selector (D4) and `--verify-map`. D4 is reached only through D5. | List D4 explicitly in D7's dependencies. |
| R2-19 | Low | Sections 3.1, 8.2 (`--verify-map`, JSON output, 24 rules), Section 11 | Scope questions for the owner, not acted on: the 24-rule validator, the `--verify-map` mode, JSON output and `DATA_HYGIENE` over fixtures go beyond the owner's request (a per-phase capability function, staged). Some are needed by the owner's "protect the tools" direction and by security findings. | Owner to confirm each as in scope, or defer it to a later plan. Record the answer in the review manifest. |

## Attacks tried and results

| # | Attack or check | Method | Result |
| --- | --- | --- | --- |
| 1 | Both linters at head | Run from detached worktree | Pass. Integrity lint vacuous (`check_text` returns `[]`). |
| 2 | Dangling D6 or EG6 references, registry consistency | grep plan and registry | None dangling. 16 registry entries; D6 and EG6 withdrawn. |
| 3 | Dependency graph: D7 on D5, D8 on D1-5 and D7 | Read Section 6 | Acyclic. D7 reaches D4 only through D5 (R2-18). |
| 4 | Catalog-only pull request reassigns ownership with `change_ref` set to a `docs/` file the same change edits | Read rule text (no validator exists to run) | Passes by the rule as written (R2-1). |
| 5 | Shadow module `scripts/yaml.py` | Scratch test, Python 3.11.9 | Shadow loaded; `python -P` loads the real module (R2-4). |
| 6 | Edit `scripts/requirements-lint.txt` without touching pinned files | Check pin set and owner globs | Not pinned, not owner-merged (R2-3). |
| 7 | Edit validator and catalog in one pull request | Read 8.8 and 6.2 | Blocked on paper: pinned literals in `ci.yml` plus owner-merge of `.github/`. Holds after D5. |
| 8 | Catalog-only pull request that touches no pinned file | Read 8.8 | Passes the pin check, so a legitimate catalog-only pull request is not blocked by the pins. Workable. |
| 9 | Catalog change before D5 | Read 6.2 and 8.8 | Unchecked (R2-6). |
| 10 | `--verify-map` after a later commit | Read 8.3 steps 8 and 10 | Fails by construction (R2-5). |
| 11 | IS-1 source path in `source` | Evaluate the `PATH` regex | Rejected (R2-7). |
| 12 | Unit state flip in `units.yaml` (CLOSED without evidence) | Read `validate-verification-registry.py` lines 269-276 and `check_closure`; CI path filter (ci.yml line 121) | Blocked for CLOSED entries that lack a closure path. Runs only when the `verification` filter fires. Mitigated; not a finding. |
| 13 | Quoted unit ids vs integer `owner_unit` | Read `units.yaml` | Type mismatch (R2-8). |
| 14 | YAML typing and duplicate-key claims | `yaml.safe_load` (PyYAML 6.0.2) on this machine | `057` to 47, `0x39` to 57, `1:30` to 90, `1_0` to 10, `yes` to True, duplicate key keeps the last value. Section 8.2 claims hold. |
| 15 | Exception D expiry | grep `gate-ledger.md` | 2026-12-11 (O90) holds. |
| 16 | Branch protection facts | `gh api` GET | Holds (see table above). |
| 17 | Pass-1 SEC and F items | Read section text | See the status table. |
| 18 | Stale verdict or claims on `origin/main` | Compare plan inspection commit `3896a528` with `origin/main` | Same commit. Claims apply. |
| 19 | Owner-direction coverage | Read Section 1 vs the 2026-10-21 direction | Staged, "owned, ready, ranked", drop of the worked example and tool protection are present. Tool protection has the gaps in R2-1, R2-3, R2-4 and R2-6. |
| 20 | Standard-hash precondition (Section 2) | Read | Recording location for the SHA-256 is not named. Low, folded into R2-17. |

## Left open

- R2-2 is an instruction conflict between standard Section 7 and AGENTS.md. Stop-and-report applies. The owner must decide before any catalog agent merge.
- The security pass for rev 2.1.0 is not part of this record. R2-1, R2-3, R2-4 and R2-5 should go to it.
- OD-1, OD-2 and OD-3 remain owner decisions. The plan correctly does not decide them.
- No tests exist for the tools yet, so no runtime validation was possible. Results above are from reading the text, the repository, two scratch checks (shadowing and the regex), and the linters.
- Review cap: this is pass 2 of the Tier A plan. Per standard Section 7, the Tier A review cap is 11, and the counts carry forward.

## Verdict

REQUEST CHANGES
