<!-- Saved verbatim by the planner session from the reviewer's final hand-back message, extracted from the subagent transcript (independent subagent session), 2026-10-21. Only this comment was added. The transcript shows 46 turns on `claude-sonnet-5-5` (plus the one hand-off line from the Opus planner), matching the model the report states. -->

# Security Review Record: capability-specification-method-plan 2.3.1 (security pass 5)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (security pass 5), independent of the planner (Opus 5.5) and of the parallel Tier 2 reviewer |
| Model | `claude-sonnet-5-5` (Sonnet 5.5, the model id I am running as) |
| PR / branch | #710 (draft), `docs/capability-spec-plan-rev2` |
| Exact head SHA | `cc087545ad3f54527089d516a7179f70f2675c38` |
| Date | 2026-10-21 |
| Pass position | 10th of 11 allowed Tier A review passes (standard 5.0.0 Section 7). Materiality rule applied strictly. |
| Scope | `docs/capability-specification-method-plan.md` revision 2.3.1 read with `git show` at that SHA. Compared with security pass 4 (`plan-review-security-4-2026-10-21.md` at the same SHA). Read from `origin/main`: `AGENTS.md` (as loaded in my instructions), `docs/plan-and-phase-standard.md` Sections 7, 8, 12, `docs/evidence/gate-ledger.md` rows O82, O84 and O90 (exceptions C and D), `.github/workflows/ci.yml` (`fast-validation`), `.github/scripts/classify-ci-changes.sh`, `.github/CODEOWNERS`, `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt`. Read-only `gh api .../branches/main/protection`. Tree scan of `origin/main` for tracked `.pyc`, `__pycache__`, `.pth`, `conftest.py`, root `.py` files and pytest config files (none; the only `.gitattributes` is the root one). |
| Not touched | No code (none exists), no cluster, no secrets, kubeconfigs or decoded material. No edits, commits, pushes, comments, approvals or merges. Standing reads only. Two small experiments in my own temp directory (below). Exception D coverage of the 5.1.0 activation (OD-3) and the pass 1 to 3 dispositions were not re-audited. |

## SEC4 status

| ID | Status | Basis |
| --- | --- | --- |
| SEC4-1 (comparer location) | Closed (design) | VERIFIED in the text: P12 says the comparison code lives inline in `ci.yml` or in a file under `.github/`, so changing it is a `.github/` change. EG5 has a static check for it. `AGENTS.md` reserves `.github/` to the owner (VERIFIED). The comparer's runtime isolation is a separate gap, SEC5-1. |
| SEC4-2 (bytecode, `.pth`, nested `.gitattributes`) | Closed (design) | P11 redirects the bytecode cache, with the unchecked-hash `.pyc` attack named and required to still run the source. P12 refuses any tracked `__pycache__`, `.pyc`, `.pth` or non-root `.gitattributes` anywhere, and forbids parsing diff text that attributes can change. Attack tests are named for each. The mechanism is not stated: SEC4 found that `PYTHONPYCACHEPREFIX` is ignored under `-I` and that `-X pycache_prefix` is needed. That is an implementation detail the named test will catch (SEC5-5). |
| SEC4-3 (later-install proof, no pip cache, no system site packages) | Closed | P11 names no system site packages, no pip cache, a canary proof for the later-install routes, and a step-order check. The EG5 threshold is split by branch type. The pip-cache residual row exists in Section 15. VERIFIED against `ci.yml`: only checkout, classify and `setup-python` precede the D5 slot, and the first install is "Install pinned lint dependencies". |
| SEC4-4 (`units.yaml` and ledger limits) | Closed | P1 applies the same structural refusals, typing rule and limits to `units.yaml` (strict UTF-8). It reads the ledger as bounded, linear-time text and names the alias-bomb, deep-nesting, tag, oversized-ledger and pathological-line tests. |
| SEC4-5 (expiry and ruling wiring) | Closed | OD-4b says the owner-merge hold returns by itself at 2027-01-31. OD-4a says a "material" ruling keeps every catalog pull request owner-merged. Both are preconditions of approval. One wording gap is in SEC5-3. |
| SEC4-6 (EG5 mutation mechanics) | Closed | D5 and EG5 specify non-draft "DO NOT MERGE" pull requests, closed unmerged, pushed only with the owner's authorization. The preflight table lists the `.github/` push class as `AUTHORIZATION_REQUIRED`. P14 binds the SHAs. |

## New findings

### SEC5-1 [Medium, Material: Yes] Nothing requires the venv-creation step and the comparer to be immune to repository-root module shadowing

- **Location:** P11, P12, Section 8.8, Invariant 8.
- **Finding:** P12 allows the comparer to live "inline in `ci.yml`". P11 says "the interpreter runs isolated" and lists attacks that shadow `yaml` from `scripts/` and `tests/`. It names no isolation or shadow-proofing requirement for the two steps that run before any check can refuse anything: creating the virtual environment, and the pin, refused-file and package-list comparer. The refused-file rule for the repository root is itself enforced by the comparer. If an attacker's root-level file shadows what the comparer or bootstrap imports, the comparer never runs its refusal. In effect the pin check, the refused-file check and the package-list check are void, with no `.github/` change.
- **Proof of concept (VERIFIED, local temp dir, Python 3.11.9, same import-path behaviour as 3.12):** with `hashlib.py` and `venv.py` in the working directory:
  - `python -m venv x` executed the shadow `venv.py` and did not create a venv.
  - `echo 'import hashlib' | python -` (the form of an inline `python3 - <<EOF` comparer) loaded the shadow `hashlib.py`.
  - `python -I -m venv y` and `python -I -` loaded the real modules.
  - `python ../elsewhere/c.py` (a script run by path) loaded the real `hashlib`.
  - Existing practice in `ci.yml` is `python3 -m pip install ...` at line 217, run from the repository root.
- **Why it is material:** a builder could implement P11 and P12 exactly as written (a plain `python -m venv`, an inline `python3 -` comparer, `-I` only on the tool and pytest runs) and pass every listed attack test. The test lists use `scripts/yaml.py` and `tests/yaml.py`, which a script-path run ignores anyway. No test puts a stdlib-named file in the root against the bootstrap or the comparer. An agent could then add a root `hashlib.py` or `venv.py`, change the validator or catalog freely, and the required check would not notice. That breaks the owner's direction and the "cannot merge without breaking a written rule" claim of Section 11 in practice. It is the same class as SEC4-1, one level down.
- **Required fix (one sentence and one test):**
  - State in P11 and P12 that every D5 step that runs before the pins are verified (venv creation, pip, the comparer) is either a shell, `git` and `sha256sum` check, or runs a script file located under `.github/` by path under `python -I`. No `-m`, `-c` or stdin Python without `-I` runs from the repository root, and a root-level file cannot change what those steps import.
  - Add to the P11 and P12 attack list: a root-level `hashlib.py`, `venv.py`, `json.py` and `pip.py`, each against the bootstrap and the comparer, which must still fail closed with `PIN_MISMATCH`, or be proven irrelevant by the step's invocation. Add the same cases to EG5 mutations.

### SEC5-2 [Low, Material: No] P5's packet route is wider than the owner's wording

- **Location:** Document Control owner direction item 4; P5; OD-4b finding.
- **Finding:** the owner's words are "the packet must name the function", and the plan says both routes of P5 come from that direction. P5 accepts "a file outside `docs/capabilities/` and `tests/`" to which the change adds a line, so any file in the repository qualifies. Against a determined agent the difference is small, because a packet line can also be written in the same pull request, and OD-4b says so honestly. It is still wider than the direction.
- **Fix:** in P5, restrict route 2 to unit packet or plan files (a path pattern fixed in D3 and listed in the README), or add a sentence to OD-4b that the owner accepts the wider "any file" route.

### SEC5-3 [Low, Material: No] Exception C scope and the 6.2 expiry wording

- **Location:** Section 2 "Exception C (dependency of D3, D4 and D5)"; Section 15 row 1; Section 6.2.
- **Finding (exception C):** O82 item 4 states the scope of exception C as "the standard, its validators and the governance adapters (including the build-phase adapters)". O90 carries it with "the same scope". The plan states as fact that the new catalog validator, selector and CI steps fall under it and "may merge under it". They are validators of a capability catalog, not obviously "its validators". Standard 5.0.0 Section 8's MUST on independent ownership review ("this standard, validators, and adapters") is broader. Whether C reaches the new tools is the owner's reading (UNKNOWN to me). The practical risk is small because D3 to D5 are owner-merged anyway, and the lapse consequence in Section 15 is stated correctly (O82 item 4).
- **Finding (6.2):** the Section 6.2 hold row says "until D5 has merged and OD-4a and OD-4b bind". It does not carry the OD-4b expiry return.
- **Fix:** add the question "does exception C's scope reach D3 to D5" to OD-5, or word it as "if the owner confirms". Add "and again from 2027-01-31" to the 6.2 last row.

### SEC5-4 [Info, Material: No] Acknowledgement rows cover only the residuals

- **Location:** Section 2 first bullet.
- **Finding:** standard 5.0.0 Section 7 says the owner acknowledges "every Tier A such finding and every finding involving security" before the pull request is opened, and that acknowledgement and acceptance are separate ledger rows. The plan asks for an acknowledgement of only R2-1, R2-2 and SEC2-5, and the pull request is already open (as a draft). I read this as the planner's choice: resolved findings need no separate row, and "preconditions of approval" is the plan's gate. The owner should confirm the reading, or take one acknowledgement row that lists all finding IDs of passes 1 to 5.

### SEC5-5 [Low, Material: No] Test-list additions for D3 and D5 security passes

Each is an implementation or test detail, listed so the D3 to D5 passes try them:

- **Bytecode mechanism.** `PYTHONPYCACHEPREFIX` is ignored under `-I` (documented behaviour; relied on in the SEC4 record). Use `-X pycache_prefix=<empty temp dir>` and keep the committed-pyc test, including for pytest's assertion-rewrite cache of the test files.
- **Symlinked inputs.** P6's "non-symlink" wording applies to repository paths named in the catalog. Add tests where the catalog, `units.yaml` or the ledger path is itself a symlink or a gitlink.
- **P5 line-add check.** Compute "adds a line naming the ID" by comparing the base blob and head blob line sets (as P12 already says, not by parsing diff output). Add a test with a diff-hiding attribute (`binary`, `-diff`) to prove it. Nested `.gitattributes` is already refused, but the check should not depend on that.
- **P5 decision table.** Take decision IDs only from the decision-table rows. Add a test for an ID that appears only in the closed-gates or reopen tables.

### SEC5-6 [Info, Material: No] Two residuals not in Section 15

- **Prompt injection through catalog text (LLM01 class).** The selector output is pasted into packets and read by planning agents. P1 and P7 block Markdown structure and label the values as data. They cannot stop natural-language instructions inside a title or reason. Consider adding a Section 15 row (Low): the label is a mitigation, not a control, and the output is advice.
- **Faked required status (pre-existing, outside this plan).** Branch protection requires check names with no app binding (I read 9 contexts, `strict` false, 0 approvals, code-owner review off, `enforce_admins` true). With the shared account, a commit-status API call could stand in for a check. This is the platform risk behind the first Section 15 row, not something this plan adds. The O84 U1 note on required-check naming is the closest record.

## Attacks tried and results

| Attack | Result |
| --- | --- |
| Change validator, selector, tests, schema, requirements files, pytest config or fixtures without touching `.github/` | Stopped by P12 pins, and independently by `AGENTS.md`: `scripts/lint-*` and `scripts/check-*` are owner-merge paths. VERIFIED paths match the D3 and D4 file names. Holds provided the comparer runs (SEC5-1). |
| Weaken or replace the comparer without a `.github/` change | Stopped by P12 (comparer under `.github/`). |
| Root-level stdlib shadow (`hashlib.py`, `venv.py`) against the venv bootstrap and the inline comparer | VERIFIED in a temp dir: runs attacker code. Not covered by P11, P12 or their tests (SEC5-1). |
| Committed unchecked-hash `.pyc`, `.pth`, nested `.gitattributes` | Refused anywhere and the cache redirected (P11, P12). Closed. Mechanism: SEC5-5. |
| `conftest.py`, pytest ini files, plugin entry points, `PYTEST_*` | Autoload off, `-c` pinned empty file, `conftest` refused, import mode that leaves `sys.path` alone. Not reachable from a pull request. The tree has none today (VERIFIED). |
| Hostile package or `.pth` via `ansible/requirements-python.txt` or unpinned `yamllint` | Runs later in the global interpreter, after D5 has finished in its own venv. D5 results cannot be altered afterwards. Canary proof defined. Closed. |
| `setup-python` pip cache poisoning | Recorded residual; the venv is built without the cache. Closed. |
| Earlier-step poisoning (`GITHUB_ENV`, `GITHUB_PATH`, job env) before D5 | VERIFIED not reachable: checkout, `.github/` classify script and `setup-python` precede D5; the job env is only `ANSIBLE_ROLES_PATH`. |
| Skip or condition the D5 steps (path filters, draft, `continue-on-error`, `if: always()`) | P13 requires unconditional steps. Any change to them is a `.github/` change. Draft skip is a recorded residual. |
| Change what the tools read as rules: schema, banned list | Schema pinned; banned list lives in pinned code. |
| Change what the tools read as rules: catalog, `units.yaml`, ledger | Catalog governed by P5. `units.yaml` (unit states) and head-read ledger are recorded residuals, with closure paths printed. |
| P5 bypass: cite the catalog, a head-only ledger row, a substring, a non-added line | Stopped by P5 and P2. |
| P5 bypass: self-supplied record (same-PR packet line, earlier agent-merged record-only ledger row) | Not stopped. Honestly disclosed in P5, OD-4b and Section 15 as form-only. SEC5-2 narrows the route. |
| New function with a proposed owner and dependencies, titles, source-gap IDs, new features | Ungoverned by design. Printed, advisory, listed in Section 15. |
| Delete and re-add, rename, or change kind or feature to dodge immutability | Stopped by P4, with `CATALOG_MISSING` for a missing catalog. |
| `workflow_dispatch` standing in for a failed pull request run | Closed by the P4 merge-base rule. |
| Output injection (`::error::`, ANSI, newline, Markdown structure) and YAML bombs, YAML 1.1 typing | Covered by P1 and P7 with named tests. Natural-language prompt injection is not preventable (SEC5-6). |
| Hide data in the P10 header exemption | The exemption is a whole fixed-form line in pinned expected-output fixtures only. The catalog has none. Closed. |
| Owner direction "an agent must not merge a validator change together with the catalog unchecked" | Met by design except SEC5-1. The plan states honestly (Section 11, Section 15) that it is a written-rule lock, not a mechanical one. |
| Authority statements | Checked against `AGENTS.md` and O82/O90. They match, except the exception C scope reading (SEC5-3) and acknowledgement coverage (SEC5-4). |

## Left open

Section 15 records all of the following honestly and with dated owners:

- No code-owner review and 0 approvals (High; exception C, expiry 2026-12-11).
- Text-only holds and the OD-4b form-only residual.
- `units.yaml` and ledger head reads.
- Ungoverned additions.
- P8 best effort.
- Version pins without hashes, and the pip cache.
- Lossy post-merge detective check.
- Draft skip.
- D8 against Section 12 item 3 (OD-3).
- Plan-linter blindness to v5 table widths.

Not recorded and suggested: the SEC5-6 prompt-injection note. SEC5-1 is not recorded anywhere and needs a one-sentence property fix plus the named attack test, as above. The D3, D4 and D5 pull requests still owe their own security pass on real code, which must also try SEC4-1, SEC4-2 and SEC5-1.

## Verdict

REQUEST CHANGES (one material finding, SEC5-1; SEC5-2 to SEC5-6 are non-material). The fix is one sentence in P11 and P12 plus the named root-level shadow tests. Everything else in 2.3.1 closes SEC4-1 to SEC4-6.
