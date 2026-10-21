<!-- Saved verbatim from the reviewer's final message (the corrected record; the reviewer's own on-disk copy kept older wording because its edits were denied), 2026-10-21. Only this comment was added. The reviewer ran as a separate headless `claude -p` process (session f06e49f8-8be0-4997-8f8a-4ec0ef6455c0, 34 turns) started from the planner session's shell on the owner's instruction, in its own worktree detached at 272cec4f. The CLI usage report shows `claude-haiku-5-5` for the review and a few dozen tokens of `claude-haiku-4-5` (a harness helper call, not review work). -->

# Security Review Record: capability-specification-method-plan 2.3.2 (security pass 6, final pass under O99)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (security pass 6 of 12 under ledger row O99; the last security pass) |
| Harness and model | Claude Code headless process (`claude -p`), model `claude-haiku-5-5` (as stated in the brief and the session environment; not independently verifiable from inside this session) |
| Session independence | A headless `claude -p` session started for this pass. Not a subagent or fork of the planner session, and shares no context with it; the pass brief was its only task input. Authored none of the plan, its revisions or row O99. Whether it took part in an earlier pass was not checked in this session |
| PR / branch | #710 (draft), `docs/capability-spec-plan-rev2` |
| Exact candidate head | `272cec4f` (matched at start). Plan blob `ed25859e` |
| Date | 2026-10-21 |
| Read | `docs/capability-specification-method-plan.md` at the head, in full (874 lines); `docs/evidence/capability-spec-cs1/plan-review-security-5-2026-10-21.md` (SEC5-1 to SEC5-6); `.github/workflows/ci.yml` at the head (lines 47 to 260 for the `fast-validation` job). The plan's ID registry and the pass 11 record were not read in full (not needed for the security scope). From `origin/main` as the brief lists, only what this record cites; no other files |
| Not touched | No cluster, no kubeconfig, no secrets, no tenant data, no network. No edits, commits, pushes, comments, approvals or merges. Standing reads only. One scratch experiment in a temporary directory (below). The `origin` URL check required by `AGENTS.md` Section "Shared Agent Lessons" was refused by the shell approval gate and was not completed; no lesson was read and no verdict depends on lessons |

## Status of SEC5 findings

| ID | Status in 2.3.2 | Basis |
| --- | --- | --- |
| SEC5-1 (root-level shadowing of steps that run before the pins) | **Closed in design, with one new gap in the same rule (SEC6-1)** | P11 now says every pre-pin step (environment creation, pip, the comparer) is a shell, `git` or `sha256sum` command, or a `.github/` script run by path under `python -I`, and no `-m`, `-c` or stdin Python runs without `-I`. Attack tests for root-level `hashlib.py`, `venv.py`, `json.py` and `pip.py` are named in P11 and EG5. Checked by experiment (below): `python -I <script>` ignores a root-level `hashlib.py` in the script's directory, and the same script run without `-I` loads it. The fix holds for the root-shadow route. The rule's own list still names pip as a pre-pin step, which exposes SEC6-1 |
| SEC5-2 (packet route wider than the owner's words) | **Not closed** | 2.3.2 P5 no longer names "any file outside `docs/capabilities/`", but the packet is "the file named as that unit's `governing_plan` or in `component_inventory.packets` in `units.yaml`, read from its head blob". `units.yaml` is read at the head, so the file that counts is whatever the same change names. See SEC6-2 |
| SEC5-3 to SEC5-6 | Not re-audited for closure here (non-material in pass 5); SEC5-5 test-list items are present in P5, P6, P11 and P12 | Not a security-controlling claim in this pass |

## New findings

### SEC6-1 [High, Material: Yes] Pinned requirements are read by `pip install` before any pin check, and the requirement files can carry a package index

- **Location:** P11 (the list of pre-pin steps names "pip"; "built ... only from the two pinned requirements files"); P12 (the requirement files are pinned by SHA-256 in `ci.yml`, with no order stated); Section 8.8 (the order names environment creation, then pin checks, then the validator and tests; no install step and no install position are stated); Section 15 row "Installs are pinned by version, not hash".
- **Finding:** P11 treats pip as a step that runs before the pins are verified. So the plan allows an install from the requirement files before the hash check on those same files. Those files are in `scripts/requirements-*.txt`, which a pull request can change. A pip requirements file can carry option lines such as `--index-url` and `--extra-index-url` (DOCUMENTED: pip "Requirements File Format"). A changed file therefore chooses the package source for the install. The check that catches a changed file runs after the install, so the install's effects are already in place.
- **Failure scenario (chain walked through from the plan text; not executed, because it needs an attacker-controlled index):**
  1. A pull request edits `scripts/requirements-lint.txt` to add `--index-url https://<attacker>/simple` and keeps the pinned names and versions.
  2. `pip install -r scripts/requirements-lint.txt` (before any pin check) installs a same-name, same-version PyYAML from the attacker's index. Its build code runs during the install (DOCUMENTED: pip runs an sdist's build backend during install).
  3. During that install, the same code writes the original bytes back to `scripts/requirements-lint.txt`.
  4. The pin check (P12, `sha256sum` of the checked-out bytes against `ci.yml`) reads the original bytes and passes. The package-list check (P11) compares names and versions only, and the same-name, same-version package passes.
  5. The validator imports the tampered PyYAML and the catalog's P1 to P5 checks run under attacker code. The required check `Fast validations` can pass for a catalog that breaks P5, with no `.github/` change in the pull request. Step 2 is the point of failure for the plan's stated control, because the install runs before the check that would catch it.
- **Why it is material:** this is a required check whose verdict the pull request author can steer, through an input (the install source) that the plan does not pin. It is the same class the owner's direction 3 forbids (a validator change and a catalog change merged unchecked). The hash-pin residual in Section 15 covers index and wheel substitution, not a source chosen by the pull request.
- **Fix (before D5 is written):**
  - State the order: verify the SHA-256 of both requirement files and every other pinned file (`sha256sum`, a pre-pin step under P11) **before** any install. Then install.
  - Refuse any option line in the two requirement files (`-i`, `--index-url`, `--extra-index-url`, `-f`, `--trusted-host`, `-e`, `-r`, URL or local-path requirements). Pass the index on the pip command line, with `--isolated` and `--no-cache-dir`, so that the file cannot choose it.
  - Add attack tests to P11 and EG5: a requirement file with `--index-url`; with `--extra-index-url`; with an `-r` include; and a requirement line that is a URL. Each must fail before pip runs. Add a canary that a pip-run hook in a package does not run before the hash check.
  - Owner decision: `--require-hashes` (currently out of scope, Section 3.2) closes this more cleanly. If it stays out of scope, the order and the option refusal above are required.

### SEC6-2 [Medium, Material: Yes] The packet route of P5 accepts the catalog itself, and the packet is named by a file that the same change can edit

- **Location:** P5 (packet route); P5 test list (which names "citing the catalog itself" only for the ledger route); Section 15 row "`units.yaml` and the unit packets are read at the head"; OD-4b wording.
- **Finding:** P5 says the packet is "the file named as that unit's `governing_plan` or in its `component_inventory.packets` list in `units.yaml`, read from its head blob". Two consequences the plan does not exclude:
  1. **The catalog counts as a packet.** P5 excludes the catalog only as a ledger `change_ref` ("citing the catalog itself"). It does not exclude `docs/capabilities/catalog.yaml` from the packet candidates. The change being checked adds the ID to the catalog, so the catalog's own new entry line contains the ID as a whole token and satisfies the packet-line check with no packet edit.
  2. **`units.yaml` is head-read.** The same pull request can change `governing_plan` to any tracked, non-symlink file (P6 allows it). Section 15 names this risk as Low, while OD-4b's accepted residual names only "a packet line written in the same pull request".
- **Failure scenario (reading the plan text; not run):** a pull request (a) adds a function `FN.CS.n` with `owner_basis: adopted` and owner unit 57, (b) sets unit 57's `governing_plan` in `units.yaml` to `docs/capabilities/catalog.yaml`, and (c) sets the new entry's `change_ref` to an existing base-ledger decision row whose text names `FN.CS.n`. The packet-line check passes on the catalog's own line. No packet of unit 57 was read, and the owner's third condition ("the packet must name the function") is met only in form.
- **Why it is material:** the owner's condition 3 is the check that is meant to tie a governed change to a unit's planning record. The plan's own text makes it pass without any planning record. The fix is small.
- **Fix:** exclude `docs/capabilities/` and the catalog from packet candidates in P5 and in the D3 tests (a named attack test: `governing_plan` set to the catalog must fail). Read `governing_plan` and `component_inventory.packets` from the **base** `units.yaml` (as for the ledger) so that the packet file cannot be chosen by the change under check. Keep the same-pull-request packet line as the OD-4b residual, and say in OD-4b that it covers a packet file that the same change adds or edits. Answer SEC5-2 in the same edit.

### SEC6-3 [Medium, Material: Yes, conditional] The isolated environment's location is unstated; if it is inside the checkout, a tracked file can run in it before the pins are checked

- **Location:** P11 (environment "without system site packages"; no path stated); P12 (refused files are limited to the root, `scripts/` and `tests/`, plus `.pth`, `.pyc`, `__pycache__` and `.gitattributes`); Section 8.8.
- **Finding:** P11 names no path for the virtual environment. If D5 creates it under the checkout (for example `python -I -m venv .venv`, a common default), the venv's `site-packages` is on `sys.path` for every later interpreter in that environment. The `site` module imports a `sitecustomize` module from `sys.path` at startup, and `-I` does not turn that off (DOCUMENTED: Python `site` and `sitecustomize` documentation; `-I` implies `-E`, `-s` and no script directory, not `-S`). A tracked `.venv/.../site-packages/sitecustomize.py` would then run on the first venv start, before the package-list check and before the validator and tests. P12 does not refuse `sitecustomize.py` or `usercustomize.py` in any location, and the tree-wide refusal covers `.pth` but not this.
- **Failure scenario:** a pull request commits `<env path>/lib/.../site-packages/sitecustomize.py` (or the Windows `Lib/site-packages` form). The package-list check does not see it (it is not a distribution). The validator, which runs in that environment, has its runtime changed without any pinned byte changing. The required check can pass with a catalog that breaks P5.
- **Status:** conditional. Whether the environment is inside the checkout is `UNKNOWN` (the plan does not say). The mechanism is `DOCUMENTED`. An experiment in a temporary venv that ran the interpreter with `-I` was blocked by the shell approval gate, so I did not execute the venv start. The root-shadow half of the mechanism was run (below).
- **Fix:** name the environment path in P11 as outside the workspace (for example under the runner temp directory), and assert it does not exist in the checkout before creation. In P12, refuse any tracked `sitecustomize.py` or `usercustomize.py` anywhere in the tree, and any tracked path under the environment path. Add an attack test: a committed `sitecustomize.py` in a path that the environment would use must not run and must fail the check.

## Attacks tried and results

| Attack | Result |
| --- | --- |
| Root-level `hashlib.py` shadow, run by path with `python -I <script>` (script in the same directory) | **Blocked.** Experiment in a temporary directory (local Python, not 3.12, the plan's target): `-I` loads the stdlib `hashlib`. The shadow file printed "ROOT SHADOW ... RAN" only in the run without `-I` |
| Root-level `hashlib.py` shadow with `python <script>` (no `-I`) | **Succeeds** (experiment). This is the route P11 forbids ("no `-m`, `-c` or stdin Python runs without `-I`") and the reason SEC5-1 was raised. The rule holds only if the builder follows it; EG5 must test it |
| Root-level shadow with `python -m venv` or stdin Python without `-I` | Not run (the plan forbids both). Pass 5 showed `-m` and stdin load the shadow (SEC5-1 record); not re-run here |
| `sitecustomize.py` in a venv's `site-packages`, run with `-I` | **Not executed** (shell approval gate). DOCUMENTED path; see SEC6-3 |
| Requirement file with `--index-url`, installed before its hash check, with the file restored by install-time code | **Not executed** (needs an attacker index). Walked through the plan text; see SEC6-1. P11's own pre-pin list names pip |
| Change a pinned file (validator, schema, tests, fixtures, requirements, pytest config) without a `.github/` change | Stopped by the P12 comparison, **if** the comparison runs before any install and before the validator (see SEC6-1) |
| Change `ci.yml` hashes or the comparer to match an edited file | Requires a `.github/` change. `AGENTS.md` makes that owner-merged. Not a mechanical lock (Section 11 says so; no approvals and no code-owner review, per pass 5) |
| Remove the D5 steps, add a condition or `continue-on-error`, or skip on draft | A `.github/` change (owner-merged, same caveat). P13 names the forms; the draft skip is a disclosed residual |
| EG5 mutation branch used to publish a commit status or check named `Fast validations` | **Blocked.** `ci.yml` job `permissions` is `contents: read` (VERIFIED in the head file). A status or check-run write needs a broader grant. Status injection with a shared account is the disclosed SEC5-6 residual |
| EG5 mutation branch run with a secret | Not possible from `ci.yml` as read: the job has no `secrets:` use (VERIFIED in the `fast-validation` steps) |
| EG5 mutation branch opened as a pull request and merged by an agent | Blocked by the plan (no pull request; deleted after its run; owner authorization per Section 16). The authorization is text-only; disclosed |
| `pull_request` run with a first parent not equal to the event base (P4) | Covered by P4's fail-closed rule; not re-tested |
| Packet-line check satisfied by the catalog's own entry (`governing_plan` set to the catalog) | **Succeeds on the plan text.** SEC6-2 |
| `governing_plan` redirected to a file the same change creates | **Succeeds on the plan text.** SEC6-2; disclosed as Low in Section 15, and OD-4b names only the same-PR packet line |
| `change_ref` citing an existing base-ledger row that names the ID but does not decide the change | Not machine-checked (OD-4b residual, disclosed) |
| Agent merges a catalog pull request before D5 with no `.github/` or `scripts/` change | Allowed by `AGENTS.md` (its owner-merge list does not include `docs/capabilities/`). The plan's hold (Section 6.2) is text only, and Section 15 says so. Disclosed |
| `setup-python` `cache: pip` restores a cache before the D5 slot | Restored from the `main` scope or the pull request's own scope (cache scope rules, DOCUMENTED). The D5 environment is to be built without the cache (P11). Disclosed residual; not a new route on its own |
| `classify-ci-changes.sh` (in `.github/`, before the D5 slot) | Owner-merged path. Not changed in this review |
| Unpinned `yamllint` and `ansible/requirements-python.txt` (later installs) | Run after D5; canary route in P11. Not a pre-pin route |

## Left open

- SEC6-1 (High, material). The owner must accept or the plan must change the install order and the option-line rule (or move hash pins into scope).
- SEC6-2 (Medium, material). P5 must exclude the catalog from packet candidates and read the packet pointers from the base `units.yaml`. SEC5-2 stays open with it.
- SEC6-3 (Medium, material, conditional on an unstated environment path). P11 must name the path and P12 must refuse `sitecustomize.py` and `usercustomize.py`.
- Residuals in Section 15 that this pass did not re-audit: branch protection with no approvals or code-owner review (High, exception C); text-only holds; the OD-4b residual; P8 best effort; the pip cache; the draft skip; the faked required status (SEC5-6).
- The `origin` URL check and the lessons read (`AGENTS.md`) were not completed in this session; no verdict depends on them.

## Verdict

**REQUEST CHANGES.** Three material findings (SEC6-1, SEC6-2, SEC6-3). SEC5-1 is closed for the root-level shadow route, which is the route the pass 5 record tested; SEC5-2 is not closed.

Under O99 item (4), this is the last security pass and it leaves material findings, so the packet stops and every open finding goes to the owner.

**Corrections not yet on disk:** the saved file still has the old session-independence wording, the old head and blob line with full hashes, "Python 3.11.9", and "lines 19 to 21" for the `ci.yml` permissions. The four edits were denied. Grant edit permission to `docs/evidence/capability-spec-cs1/plan-review-security-6-2026-10-21.md`, or apply the text above yourself.

**Next step (owner):** decide whether SEC6-1 to SEC6-3 go into revision 2.3.3 or the packet stops here. If you grant edit permission, I will apply the four corrections to the saved file.
