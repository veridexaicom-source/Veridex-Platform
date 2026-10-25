<!-- Saved verbatim by the planner session from the security reviewer's final report (independent subagent session), 2026-10-21. Only this comment was added. The subagent transcript shows 26 turns on `claude-sonnet-5-5` (plus the one hand-off line from the Opus planner), matching the model the report states. -->

# Security Review Record: capability-specification-method-plan 2.3.0 (security pass 4)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (security pass 4), independent of the planner and of the parallel Tier 2 reviewer |
| Model | `claude-sonnet-5-5` (Sonnet 5.5, the model id I am running as) |
| PR / branch | #710 (draft), `docs/capability-spec-plan-rev2` |
| Exact head SHA | `96a5cd21656844bc497342423ba1d49a553d9118` |
| Date | 2026-10-21 |
| Scope | `docs/capability-specification-method-plan.md` revision 2.3.0, read with `git show` at that SHA. Design decisions and properties P1-P14 judged against the changed basis (option B). Read from `origin/main`: AGENTS.md "Agent Merges During App Build", `docs/plan-and-phase-standard.md` Section 12, `.github/workflows/ci.yml` (`fast-validation`), `.github/scripts/classify-ci-changes.sh`, `.github/CODEOWNERS`, `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt`, `ansible/requirements-python.txt`. Also the read-only branch-protection API (9 required checks incl. `Fast validations`, `strict` false, 0 approvals, code-owner review off; VERIFIED) and the SEC3 record. |
| Not touched | No code (none exists), no cluster, no secrets, no edits, comments, pushes or merges. One local experiment in a temp dir (below). Sections 12 item 3 / exception D coverage (OD-3) and the pass 1-3 pass-1/2 dispositions in 2.2.0 were not re-audited. |

## SEC3 status

| ID | Status | Basis |
| --- | --- | --- |
| SEC3-1 | Closed (design), with SEC4-1 and SEC4-2 as residual gaps in the same family | P11: D5 steps run first, own venv from the two pinned files, full package list equals a pinned list, isolated interpreter, plugin autoload off. I verified in `ci.yml` that the only steps before the D5 slot are checkout, the `.github/` classify script and `setup-python`, so the ansible and `yamllint` installs (later, global interpreter) cannot reach a venv that already ran. Invariant 8 and Section 11 were reworded and now say honestly that GitHub does not enforce the owner rule. |
| SEC3-2 | Closed against SEC3's own recommendation; the remaining weakness is accepted and recorded | P5 uses the base ledger, a first-cell decision ID that names the entry, whole-token matching (P2), and forbids citing the catalog or tests. The cited-file route still needs only an added line naming the ID, which an agent can add anywhere outside the two excluded folders. The plan says in P5, OD-4b and Section 15 that this is form-only, and the two-step self-supply route (e) is in the Section 15 OD-4b row. Toggle (d) is only printed, not blocked. |
| SEC3-3 | Closed | P1 refuses block and folded scalars; P2 requires whole-value, ASCII-digit matching; tests include a trailing-LF ID. |
| SEC3-4 | Closed | P8 refuses runs of 32 or more hex characters; the only exemption is one whole line, with a test for a token appended after the hash. |
| SEC3-5 | Closed | P4: manual runs use the merge base with `main` and skip no rule; missing base, malformed SHA or a non-two-parent PR checkout fails closed. |
| SEC3-6 | Closed | Section 15 states the holds are plan text only and who owns them. I suggest, non-materially, that an owner-merged AGENTS.md carve-out remains the only mechanical option besides code-owner review. |
| SEC3-7 | Partly closed | Root `.gitattributes` is pinned and checked-out bytes must equal hashed blobs. Nested `.gitattributes` are not refused (SEC4-2). |
| SEC3-8 | Closed | Changed or new `owner_source` is a governed change needing a base-ledger `change_ref`; the head-`units.yaml` route is a recorded advice-level residual. |
| SEC3-9 | Closed | (a)-(c) are in Section 15 and D8's pointer names the method revision; (d) P7 captures child-process output. |

## New findings

### SEC4-1 [Medium, Material: Yes] The code that compares the pins has no stated protected location
- Location: P12, Section 8.8 ("check pins, refused files and the installed package list"), D5 row, Invariant 8, Section 11.
- Finding: P12 says `ci.yml` holds the SHA-256 values, but nothing says where the comparing program lives. If it is a repository script that is neither `scripts/lint-*` nor `scripts/check-*`, and is not on the pin list, an agent can weaken or replace it without touching `.github/`. AGENTS.md reserves only `.github/`, `scripts/lint-*`, `scripts/check-*`, the manifest, CODEOWNERS and branch protection to the owner. The whole P11/P12 chain, and the owner's direction, then rests on an unprotected comparer. As written, P12 would not stop that threat even if implemented exactly.
- Required fix (one sentence plus one test): P12 and 8.8 state that the pin comparison, refused-file check and package-list check live inline in `ci.yml` or in a file under `.github/` (CODEOWNERS-covered, owner-merge path), or are themselves pinned by hash in `ci.yml`. Add an EG5 mutation that weakens the comparer without changing `.github/` and must be impossible or red.

### SEC4-2 [Medium, Material: Yes] Tracked bytecode and nested attribute files can change what the tools execute without a `.github/` change
- Location: P11, P12 (refused-file list limited to root, `scripts/`, `tests/`), Invariant 8.
- Finding: VERIFIED in a temp dir (Python 3.11.9; PEP 552 behaviour, same in 3.12): a committed unchecked-hash `.pyc` at `scripts/__pycache__/lint-x.cpython-<tag>.pyc` is executed instead of the source when a test loads the tool in-process with `importlib.util.spec_from_file_location` under `-I`. Running the same file as a script uses the source. P11 requires the tests to "load the tools by file path", so the in-process route exists, the pyc is not on the pin list, and no refused-file rule names `__pycache__`, `*.pyc` or `*.pth`. A tracked `.gitattributes` in any subdirectory (`eol`, `ident`, `-diff`) is also not refused (only the root one is pinned), which affects bytes the tools read and any diff-text parsing. Invariant 8 ("nothing ... can change") is therefore false as stated. The impact is bounded (the catalog-checking run uses source, and D5 test steps run last), but it lets a PR make the EG3/EG4 tests green against different code, which is exactly the "validator changed unchecked" outcome the owner wants prevented.
- Required fix: P11 requires a pycache redirect for every in-process load and test run (`-X pycache_prefix=<empty temp dir>`; `PYTHONPYCACHEPREFIX` is ignored under `-I`). P12 refuses any tracked `__pycache__`, `*.pyc`, `*.pth` or `.gitattributes` other than the pinned root one, anywhere in the tree, and parsing of git output must not depend on diff text. Add the unchecked-hash-pyc and nested-`.gitattributes` cases to the attack list and to EG5 mutations.

### SEC4-3 [Low, Material: No] Expected outcomes of the P11 "later install" attacks are undefined
- Location: P11 attack list, EG5 threshold ("every mutation branch fails with its expected code").
- Finding: for the `.pth`, plugin and same-name-package routes through `ansible/requirements-python.txt` the correct result is that the D5 steps run first and stay unaffected, not that the job fails at D5. "Fails with its expected code" cannot be true for them, and a green run alone proves nothing. Also not stated: `--no-cache-dir` (the `setup-python` pip cache is restored before D5; a main-scope cache poisoned by an earlier main run would be used, since installs are not hash-checked, a recorded residual), and that the venv has no system site packages.
- Fix: define per attack what proves it (a canary that the hostile package ran later in the global environment while D5's log and package list were clean; an assertion that the D5 steps precede every install), and add `--no-cache-dir` and no-system-site-packages to P11.

### SEC4-4 [Low, Material: No] P1 limits are not stated for `units.yaml` and the ledger
- Location: P1, P5.
- Finding: P1's alias, depth and size limits are listed for the catalog. For `units.yaml` it says only duplicate keys and strict UTF-8, and the attack list has no alias bomb there. The ledger is parsed for P5 tokens with no linear-time or size test. An agent-mergeable edit could hang or crash the required check (fail closed, availability only). A malformed `units.yaml` also loads through YAML 1.1 typing (`1:30`, `0x39`); no gain to an attacker, but it should be refused.
- Fix: apply the P1 event-stream limits and numeric rule to `units.yaml`, and add oversized-ledger and pathological-line tests under P5.

### SEC4-5 [Low, Material: No] Expiry and ruling outcomes of OD-4 are not wired to the hold
- Location: Section 2 OD-4a, OD-4b; Section 6.2; Section 15.
- Finding: the acceptance has all the fields standard Section 7 needs (finding, scope, owner, expiry 2027-01-31, compensating control, closure condition). It does not say what happens at expiry (the owner-merge hold should return automatically), nor what follows if the owner rules under OD-4a that governed changes are material, which would require a reviewer that the "Agent Merges During App Build" section does not make a merge condition.
- Fix: one sentence each.

### SEC4-6 [Low, Material: No] EG5 mutation-branch mechanics
- Location: EG5, P14, preflight table.
- Finding: CI runs on non-draft `pull_request`, `push` to `main` and dispatch only, so mutation branches need non-draft PRs (which must never be merged and need the `.github/` push authorization) or dispatch runs (which run on the head commit, not a merge commit, and interact with SEC3-5). Not stated.
- Fix: state the mechanism and the "never merge" rule in the D5 pull request.

## Attacks tried and results

| Attack | Result |
| --- | --- |
| Change validator, selector, tests, schema, requirements, pytest config or fixtures without touching `.github/` | Stopped by P12 pins, provided the comparer is protected (SEC4-1). |
| Poison the environment before D5: earlier steps, `GITHUB_ENV`, `GITHUB_PATH` | Not reachable: only checkout, the `.github/` classify script and `setup-python` precede D5; job env is only `ANSIBLE_ROLES_PATH` (VERIFIED in `ci.yml`). |
| `.pth`, plugin or hostile package via `ansible/requirements-python.txt` or unpinned `yamllint` | Neutralised by order plus venv; the proof design is weak (SEC4-3). |
| `setup-python` pip cache keyed on the three requirements files | A PR cannot write to the main cache scope; poisoning would need an earlier main-run write. Residual, not material; add `--no-cache-dir`. |
| Shadow modules (`yaml.py`, `conftest.py`) | Stopped by P11 (`-I`, importlib import mode, empty config) and the P12 refused list. |
| Committed unchecked-hash `.pyc`, nested `.gitattributes` | Not stopped (SEC4-2); `.pyc` exploit VERIFIED locally. |
| Change what the tools read as rules: schema, banned list, catalog, `units.yaml`, ledger | Schema and code are pinned. The catalog is governed by P5. `units.yaml` and head-ledger reads are recorded residuals. |
| P5 bypass: cite the catalog, a head-only ledger row, a substring match, a non-added line | Stopped by P5 and P2. Supply a record you wrote yourself (new docs line, record-only ledger row) | Not stopped, honestly recorded as form-only (OD-4b, Section 15). |
| Pass governed fields via delete and re-add, rename, or `feature`/`kind` edits | Stopped by P4 (IDs and kind/feature frozen) and P5 (owner, status, contract, dependencies). Ungoverned additions (new proposed functions, titles) are recorded. |
| Manual `workflow_dispatch` standing in for a failed PR run | Closed by P4 merge-base rule. |
| Output injection (`::error::`, ANSI, newline) | Covered by P7 and P1. |
| Draft PR skips the required check | Recorded; AGENTS.md forbids merging drafts. |

P5 is sound as a design for what it claims (form of a governed change, delta printed) and the plan does not claim more. P1, P2, P6, P7 and P8 are complete apart from SEC4-4. The OD-4a/OD-4b split and the hold are honest: the hold is stated as text only, every pull request touching `docs/capabilities/` is owner-merged until the rows bind, and the owner's direction is described as "cannot merge without breaking a written rule", not as a mechanical lock. It is met by design once SEC4-1 and SEC4-2 are fixed, and not overstated. I found no wrong authority statement: Section 12 items 3, 5 and 6 and the AGENTS.md owner-merge list match `origin/main`.

## Left open

All accepted or deferred items are in Section 15, honestly: no code-owner review and 0 approvals (High, owner setting, exception D 2026-12-11), text-only holds, the OD-4b residual, `units.yaml` and ledger head reads, P8 best effort, hash-less installs, lossy post-merge check (concurrency, `strict` off), draft skip, and D8 versus Section 12 item 3 (OD-3). Not in Section 15 and should be added with the SEC4 fixes: the pip-cache residual (SEC4-3), expiry behaviour (SEC4-5). The D3, D4 and D5 pull requests still owe their own security pass on real code, and that pass must also test SEC4-1 and SEC4-2.

Verdict: REQUEST CHANGES
