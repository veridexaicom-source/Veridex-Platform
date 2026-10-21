<!-- Saved verbatim by the planner session from the security reviewer's final report (independent subagent session), 2026-10-21. Only this comment was added. The subagent transcript shows 36 turns on `claude-sonnet-5-5` (plus the one hand-off line from the Opus planner), matching the model id the report states. -->

## Security Review Record: security pass 2 of CAPABILITY-SPEC-METHOD-PLAN 2.1.0

| Field | Value |
| --- | --- |
| Role | Security Reviewer (security pass 2), independent of the planner (Opus 5.5) and of the parallel Tier 2 reviewer |
| Model id | `claude-sonnet-5-5` (the id I am running as; same model as security pass 1 and Tier 2 pass 1, so not a different model) |
| Pull request | #710 (draft), branch `docs/capability-spec-plan-rev2` |
| Exact head | `d80bf1b1774907ec570bef9b263c229b8967e4f9` |
| Date | 2026-10-21 |
| Scope | `docs/capability-specification-method-plan.md` (revision 2.1.0) and its ID registry, read from Git at the head. Governing files read from `origin/main`: `AGENTS.md` (the agent-merge carve-out, line 123, and the Section 14 list), `.github/workflows/ci.yml` (the `fast-validation` job), `.github/scripts/classify-ci-changes.sh`, `.github/CODEOWNERS`, `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt`, `scripts/generate-verification-dashboard.py` (`_UniqueKeyLoader`), `docs/verification/units.yaml`, live branch protection (`gh api`, read-only). |
| Not touched | No edits, commits, pushes, comments, approvals or merges. No secrets, kubeconfig or cluster access. No secret value was seen. Only local PyYAML 6.0.2 experiments in a temp directory outside the repository. |

### Verified facts the verdict rests on
- VERIFIED (`gh api`): `main` requires 9 checks including `Fast validations`; `required_approving_review_count` is 0; `require_code_owner_reviews` is false; `strict` is false; `enforce_admins` is true. CODEOWNERS therefore enforces nothing. The owner-merge control is the text of `AGENTS.md` line 123 plus the required check.
- VERIFIED (`AGENTS.md` line 123): owner-merge triggers are `.github/`, `scripts/lint-*`, `scripts/check-*`, the contract manifest, CODEOWNERS and branch protection. `tests/`, `scripts/requirements-*.txt`, `docs/capabilities/`, `docs/evidence/gate-ledger.md` and `docs/verification/units.yaml` are not triggers. A separate reviewer is not a condition of an agent merge.
- VERIFIED (`ci.yml`): triggers, `fetch-depth: 0`, the draft-skip `if:` and `permissions: contents: read` are as the plan states. The existing lint steps run as `python3 scripts/x.py` and `python3 -m unittest tests/...`.
- VERIFIED (tree): no `conftest.py`, `pytest.ini`, `pyproject.toml` or `tox.ini` exists today, so a new one would be unpinned and unowned.
- VERIFIED (PyYAML 6.0.2 experiments, using the `_UniqueKeyLoader` pattern):
  - Plain `SafeLoader` resolves `1.5`, `.inf`, `~`, `null`, `2026-10-21` and `yes` to float, None, date and bool.
  - `<<` and `=` raise `ConstructorError` under that pattern. This fails closed, but only by accident, and the plan names no code for it.
  - Two `---` documents raise `ComposerError`.
  - 3,000-deep flow nesting raises `RecursionError` in the composer, before any post-parse depth check could run.
  - A 200,000-item flow list parses in about 3 s.
- VERIFIED: `docs/verification/units.yaml` has no anchors, tags or BOM. It is 68 KB, depth 6, about 4,300 nodes, and holds booleans and nulls that the strict loader will turn into strings. This is harmless for `state` and `id`.
- VERIFIED: the F1 to F33 source table lives under `docs/Engineering Documents/...`, a path with spaces and capitals.

### SEC-1 to SEC-16 status

| ID | Status | Evidence |
| --- | --- | --- |
| SEC-1 | Partly closed | Tools renamed under `scripts/lint-*` and `scripts/check-*`, and the pin step exist, as designed. Open: the import closure and the other inputs are unpinned (SEC2-1, SEC2-2), the manifest hash is undefined (SEC2-3), and Section 11 overclaims (SEC2-4). Section 15 row 1 honestly records the branch-protection gap. |
| SEC-2 | Closed | The loader contract is specified, and the VERIFIED claims match my runs. Notes: SEC2-9 (merge-key and multi-document codes, depth check before composition). |
| SEC-3 | Closed | `YAML_ALIAS`, `LIMITS`, iterative graph passes and the `INTERNAL` wrapper. See SEC2-9 for where depth must be enforced. |
| SEC-4 | Closed | The schema is pinned, `SCHEMA_INTEGRITY` exists, CI arguments are literal, and the non-default banner is in 8.3. |
| SEC-5 | Partly closed | `GOVERNANCE_DELTA` exists, but a delta can be satisfied by any ledger ID or a trivial docs edit, and by an agent-authored ledger row (SEC2-5). New functions and feature `disposition` are ungoverned (SEC2-6). |
| SEC-6 | Closed (with notes) | Per-event bases, the existence assertion, no creation exemption, `env:` only. Hardening in SEC2-10. |
| SEC-7 | Partly closed | `OWNER_SOURCE` accepts any `docs/` path or any ledger ID, and `proposed` to `adopted` is satisfied by SEC2-5. The weakness is recorded in Section 15, but the delta route is not (SEC2-5). |
| SEC-8 | Partly closed | The selector rules are sound. Gaps: validator output, `EXT:`/`source_ids` charset, comments, `--verify-map` echo (SEC2-7, SEC2-8, SEC2-11). |
| SEC-9 | Partly closed | `DATA_HYGIENE` is specified but has no thresholds or exemptions, and it self-conflicts with hash-bearing fixtures (SEC2-8). |
| SEC-10 | Closed | `--verify-map` plus the header binding selector, schema, catalog, registry and commit. A path-argument note is in SEC2-11. |
| SEC-11 | Closed | D6 and EG6 are withdrawn; the registry marks `D.CS.6` withdrawn and keeps the IDs. |
| SEC-12 | Closed (with notes) | D8 lists the validator, archive and adapter work, the obligation checklist, the insertion test and the owner-only merge. OD-3 and the exception D conflict are honestly open. |
| SEC-13 | Closed | Steps are unconditional, `env:` only, evidence is committed and authorization is per push. |
| SEC-14 | Partly closed | The `PATH` regex handles Windows forms and case. It rejects the real seed paths because of spaces, which will push builders to relax it, and it allows option-looking segments (SEC2-12). |
| SEC-15 | Closed | `[0-9]` patterns, numeric ID order and type rules. |
| SEC-16 | Closed | Limits and rule order are set. Hash-pinned requirements are a recorded Low residual. |

### New findings

| ID | Severity | Location | Finding | Required fix |
| --- | --- | --- | --- | --- |
| SEC2-1 | High | 8.8 step 1; 6.2; Invariant 8 | The pin covers named files only. An agent can add a file that the pinned tools import or load, and AGENTS.md line 123 does not match it: `scripts/yaml.py` or `scripts/jsonschema.py` (script-directory import shadowing; the repo-root equivalent applies under `python3 -m unittest`), a `tests/conftest.py`, a `pytest.ini`, `pyproject.toml` or `tox.ini`, or a `scripts/` helper module. This changes what the pinned validator or its tests do, with no `.github/` change and no `PIN_MISMATCH`. That defeats the owner's claim. | Run the tools and tests as `python3 -I` (and `-m pytest --noconftest -c /dev/null -p no:cacheprovider`, or `-m unittest`). Pin or forbid extra importable files: the pin step also asserts that `scripts/` and the repository root contain no `yaml*`, `jsonschema*`, `referencing*`, `attrs*`, `rpds*`, `sitecustomize*` or `usercustomize*` and no `conftest.py` or pytest/tox/pyproject config. Add a mutation branch for each to EG5. |
| SEC2-2 | High | 8.8; Section 11 "Supply chain"; 6.2 | `scripts/requirements-lint.txt` and `scripts/requirements-plan-tests.txt` (versions of `pyyaml`, `jsonschema`, `pytest`) are not pinned and do not match the agent-merge carve-out. CODEOWNERS covers them but is unenforced (VERIFIED). An agent can bump `pyyaml`, downgrade `jsonschema` or drop a transitive pin in an ordinary agent-merged PR. The pinned validator then runs with different parser or schema semantics, and `PIN_MISMATCH` stays green. | Add both requirements files to the SHA-256 pin list. The step also asserts that the installed `pyyaml`, `jsonschema` and `pytest` versions equal the pinned ones before the validator runs. |
| SEC2-3 | Medium | 8.8 step 1 ("one manifest hash") | The manifest hash is undefined: contents only, or paths too; tracked files only or the working tree; how modes, symlinks and `.gitattributes` transformations are treated. A concatenated-contents hash lets an empty file be added or files renamed unnoticed. A working-tree hash is affected by `.gitattributes` (not covered by owner rules). | Define it as `git ls-tree -r HEAD -- <dirs> \| sha256sum` (path, mode and blob ID), plus a `git cat-file blob HEAD:<path> \| sha256sum` per file. Fail on a missing file or a mode other than 100644. Test: empty-file add, rename, symlink swap. |
| SEC2-4 | Medium | Section 11 ("cannot pass without the owner"); 6.2; Invariant 8; Section 15 row 1 | The control is overstated. VERIFIED: nothing in GitHub stops a PR that edits `ci.yml` and the pins together from being merged by an agent. The stop is the `AGENTS.md` owner-merge rule, which an agent can break, and an agent's PR does not need any reviewer. The pin only turns a silent tool change into a visible `.github/` change. | Reword: such a change "cannot pass the required check unless it also edits `.github/`, which `AGENTS.md` reserves to the owner; the mechanical enforcement is code-owner review on branch protection, an owner setting (recommended for `/scripts/lint-*`, `/scripts/check-*`, `/tests/*capability*`, `/docs/capabilities/`)". Keep Section 15 row 1 at High. |
| SEC2-5 | Medium | 8.2 `GOVERNANCE_DELTA`, `OWNER_SOURCE`; Section 15 row | An agent-merged catalog PR can make any governed change and pass. (a) `change_ref: O1` (any existing ledger ID) satisfies the rule. (b) An existing `change_ref` can stay unchanged across later deltas. (c) A "packet under `docs/`" that the PR also modifies is satisfied by a one-byte edit to any docs file. (d) The same PR can append a ledger row (agent merges of ledger rows are allowed as records only), and the rule checks the head ledger. (e) The printed delta is a "mandatory review item" but an agent merge needs no reviewer (VERIFIED). Section 15 records that records are not content-checked, but not that an agent can self-supply them. | (1) The ledger ID must be present in the base ledger, or the delta must fail. (2) The `change_ref` value must differ from the base value for each delta. (3) Define "packet" as a file that contains the function ID, not any docs file. (4) State plainly that agent-merged catalog PRs carry no human check of governed deltas, and either require owner merge when the validator prints a governed delta (an owner-merged D8 or AGENTS.md line) or record it as an accepted High-to-Medium residual with an owner. |
| SEC2-6 | Medium | 8.2 `GOVERNANCE_DELTA`, `FROZEN_FIELD` | Only changes to existing functions' `owner_unit`, `owner_basis`, `status` and `depends_on` are governed. A new function with `owner_basis: adopted`, any `owner_unit` and any `docs/` path as `owner_source` needs no `change_ref`, so a catalog PR can add scope to a unit's map. Feature `disposition` changes to `proposed` or `deferred`, `contract`, `source` and `source_ids` changes are also ungoverned. Map output is advice (Invariant 7), but the plan's own flow pastes it into packets. | Treat a new `adopted` function, any feature `disposition` change and any `contract` or `source` change on an existing ID as governed deltas needing a `change_ref`, or restrict new functions to `owner_basis: proposed`. |
| SEC2-7 | Medium | 8.3 rule 9; 8.2 `TEXT`, `PATH` | Output-injection rules cover the selector only. The validator prints offending values, and by definition the failing ones may contain newlines, escapes or `::` workflow-command text. `EXT:<id>@<version>` and `source_ids` (`F5`) have no stated charset or length, so a backtick or markup could pass `TEXT` (which covers `title` and the `open:` reason only). | Apply to the validator the selector's rules: print values through `ascii()`, truncated, behind a fixed prefix. Give `EXT:` and `source_ids` regexes (`^EXT:[A-Za-z0-9._-]{1,64}@[A-Za-z0-9._-]{1,32}$`, `^F[1-9][0-9]{0,2}$`). |
| SEC2-8 | Medium | 8.2 `DATA_HYGIENE` | No entropy threshold or token-prefix list. It scans values only, not YAML comments, which the loader discards but agents read (including bidirectional-control text). It cannot catch names, tenant IDs, internal hostnames, decimal or hex IPs, or obfuscated emails. Fixture conflict: expected selector output holds 64-hex SHA-256 header values, which fail a "32+ characters high entropy" rule unless exempted, and an exemption is a hole. | Specify the thresholds and prefix list in the plan. Reject any non-ASCII or control byte (other than LF) in the raw catalog and fixtures, which closes comments. Allow hashes only in a fixed, anchored `sha256:` header position. List the rule as best effort in Section 15. |
| SEC2-9 | Low | 8.2 loader contract | Gaps in the spec, not the intent: `<<`, `=` and multi-document inputs fail only by `ConstructorError` or `ComposerError` with no named code, and depth must be counted on the parse-event stream before composition (VERIFIED: deep flow nesting hits `RecursionError` in the composer). The type contract is only a custom implicit resolver, and PyYAML's default resolves 1.1 floats, nulls, timestamps and booleans. | Add mutation tests for `<<`, `=`, `---` twice, `.inf`, `~`, a date and `on`, expecting a named code. Count depth and nodes from `yaml.parse` events before `compose`. |
| SEC2-10 | Low | 8.8 step 2 | Hardening for the base comparison: the SHA from `env:` should be checked against `^[0-9a-f]{40}$` before use. Assert that the merge commit has exactly two parents. If the merge ref were ever not a merge commit, `HEAD^1` would be an earlier commit of the PR itself. Push to `main` covers a whole range, so the comparison is net only. | Add the regex and two-parent assertions. Note the net-range limit. |
| SEC2-11 | Low | 8.3 `--verify-map <packet-path>` | The packet path is read and the first difference is printed. Pointed at a non-docs or secret file, it echoes an arbitrary local file. | Restrict to a `PATH`-valid tracked file under `docs/`, print the difference through `ascii()`, capped at 200 characters. |
| SEC2-12 | Medium | 8.2 `PATH`; D2 seed | VERIFIED: IS-1 Section 8.7 lives in `docs/Engineering Documents/...`; the `PATH` regex `^[A-Za-z0-9._/-]+$` rejects spaces, so the seed fails its own validator (also `owner_source` and `units.yaml` governing plans). The shortcut is to loosen the regex. Also, a leading-`-` segment can reach `git` as an option if `--` is omitted. | Allow a single ASCII space inside a segment (no leading or trailing space, still exact `git ls-files -z` match), or use the `EXT:` form for the seed. Require `--` before every path passed to git and test `-x` and `--output=x` style segments. |

### Attacks tried

| # | Attack | Result |
| --- | --- | --- |
| 1 | Change a pinned tool, test, schema or fixture without touching `.github/` | Blocked by `PIN_MISMATCH` for the named files. NOT blocked for new importable or config files (SEC2-1) or requirements (SEC2-2). |
| 2 | Delete a pinned file, a fixture directory or the catalog | Blocked in design: missing file fails the pin, and the catalog assertion fails. The manifest definition must be fixed (SEC2-3). Delete or edit the step or `ci.yml`: only the `AGENTS.md` owner-merge text stops it (SEC2-4). |
| 3 | Catalog-only PR with a governed change | Passes the validator: ledger ID `O1`, a one-byte docs edit or an agent-added ledger row satisfy `change_ref` (SEC2-5). New functions are ungoverned (SEC2-6). Not safe to treat as a human-checked merge. |
| 4 | Is the carve-out wording matched by the tools? | `scripts/lint-capability-catalog.py` matches `scripts/lint-*` and `scripts/check-phase-capabilities.py` matches `scripts/check-*` (VERIFIED). Tests, fixtures and the schema match nothing except the pin and unenforced CODEOWNERS. |
| 5 | YAML 1.1 typing, merge keys, multi-document, tabs, deep nesting (PyYAML run) | Types become strings under the specified contract. Merge, `=` and `---` fail closed, tabs are rejected by PyYAML, and deep nesting raises `RecursionError` (SEC2-9). |
| 6 | `GOVERNANCE_DELTA` via a trivial unrelated packet edit | Succeeds (SEC2-5c). |
| 7 | `OWNER_SOURCE` pointing at an unrelated docs path or ledger ID | Succeeds by design, recorded in Section 15. The self-supplied variant is not recorded (SEC2-5d). |
| 8 | Per-event base: merge-ref parent, `base.sha`, push `before`, dispatch | No fail-open found. Dispatch skips three rules but is not a merge gate. Hardening in SEC2-10. |
| 9 | Command injection through branch, SHA or file names | Blocked in design by `env:` only. Add the SHA regex. |
| 10 | Selector output injection | Selector rules hold. Gaps in validator output and `EXT:`/`source_ids` (SEC2-7) and `--verify-map` (SEC2-11). |
| 11 | `PATH` with Windows forms, UNC, ADS (`:`), `..`, backslash, case, symlink dir | Blocked by the regex plus exact `ls-files` match. Spaces wrongly rejected, and `-` segments (SEC2-12). |
| 12 | `DATA_HYGIENE` evasion and false positives | Evaded by comments, names, tenant IDs and non-dotted IPs. False positive on SHA-256 fixtures (SEC2-8). |
| 13 | D8 normative effect | The checklist, insertion test and owner-only merge are adequate. D8 touches `AGENTS.md` and the validator, which are Section 12 items and owner-merged. OD-3 is honestly open. |
| 14 | Registry consistency | `D.CS.6` and `EG.CS.6` are withdrawn and IDs kept. No issue. |

### Left open
- All findings above that remain unmet.
- Recorded in Section 15: no code-owner enforcement (High), `OWNER_SOURCE` and `GOVERNANCE_DELTA` prove existence only, unhashed requirements, D8 against exception D (OD-3).
- Not recorded in Section 15 and should be added: agent-supplied `change_ref` and ledger rows (SEC2-5); no human check on agent-merged catalog PRs (SEC2-5e); `DATA_HYGIENE` is best effort (SEC2-8); an owner-merged route for governed deltas is absent.

### Positive observations
- The owner's direction was taken seriously: tool renames, per-file SHA-256 pins, unconditional steps, `env:` only, per-event fail-closed bases and no creation exemption.
- The loader contract is concrete and its typing claims are VERIFIED. Section 15 maps each review finding and states residuals honestly. D6 is withdrawn cleanly. The Section 11 attack list is a good test charter.

**Verdict: REQUEST CHANGES**
