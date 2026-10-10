# Unit 11: independent review brief for EG6 (D1, D2, D6, D7, D9)

- **Purpose:** an adversarial review of PR #577 by a reviewer whose model wrote **none** of the code under review. The builder of D6, D7 and D9 and of the D1/D2 fixes was Claude Sonnet 5.5; earlier reviews were all Claude Opus or Sonnet family (Tier 1). A review by those models does not satisfy EG6.
- **Role of the reviewer:** `Reviewer` (AGENTS.md). Read-only on the repository except for its own report. Must not approve its own changes, must not merge, must not touch the cluster.
- **Written for:** the reviewer (and the repository owner, who decides on merge and closure).

## 1. What is frozen

| Item | Value |
| --- | --- |
| Governing plan | `docs/Engineering Documents/unit-11-node-identity-plan.md`, **revision 14**, status APPROVED |
| Candidate revision (code) | PR #577 branch `ci/unit-11-d1-t2r-fixes` at commit `cd94424e` (any later commit that only adds this brief or review reports is not part of the candidate) |
| Base | `origin/main` at the PR's merge base (`git merge-base origin/main cd94424e`) |
| Standard | `docs/plan-and-phase-standard.md` v2.0.1, `docs/build-workflow.md` |

A change to any byte of the candidate after you start makes your verdict stale. Report the exact commit you reviewed.

## 2. What to review

| Deliverable | Files |
| --- | --- |
| D1 static + live checker | `scripts/check-node-identity.py` (modes `static`, `live`) |
| D2 address-register lint | `scripts/lint-address-register.py`, `scripts/address-register-allowlist.txt` |
| D6 `rendered` and `host` modes | `scripts/check-node-identity.py` |
| D7 CI render + parity | `scripts/render-k3s-config.py`, `scripts/check-render-parity.py`, `ansible/playbooks/render-k3s-config.yml`, `ansible/roles/k3s-server/tasks/render-config.yml`, `ansible/roles/k3s-agent/tasks/render-config.yml`, `.github/workflows/ci.yml` |
| D9 read-only node checks | `ansible/roles/verify-cluster/tasks/node-identity.yml`, one `import_tasks` line in `.../main.yml` |
| Tests and mutation specs | `tests/test_check_node_identity.py`, `tests/test_lint_address_register.py`, `tests/test_render_config_parity.py`, `tests/test_verify_node_identity.py`, `tests/mutation/` |
| Evidence | `docs/evidence/unit-11/` (see section 5) |

Out of scope: the deferred deploy-time guard (D8/D10), D4 (the power-off drill), D5 (closure), and any production k3s install role.

## 3. Claims to test (each is the builder's claim; try to falsify it)

1. **No production role changed.** `git diff <base>..cd94424e -- ansible/roles/k3s-server/tasks/main.yml ansible/roles/k3s-agent/tasks/main.yml ansible/playbooks/install-k3s-*.yml` is empty, and nothing includes `render-config.yml` except the render playbook.
2. **D9 is read-only.** No task in `node-identity.yml` changes a node or a cluster object; the only writes are 0600 files in 0700 directories on the controller, removed in `always`.
3. **No secret is printed.** The node token and `etcd-s3-*` values never reach stdout, stderr, a failure message, a diff or a register that is printed, at default verbosity; `no_log` is set on every task that carries node content. (Ansible 2.21.4 does not hide an `assert`/`fail` message under `no_log`; `-vvv` prints the installer's `K3S_TOKEN`.)
4. **Rule R8's whitelist is the real unit shape**, and any extra `K3S_*` name, drop-in, `ExecStart` argument or environment file on a node fails.
5. **The rendered-config rules (R1 to R7, R9, R10) cannot be bypassed** by YAML tags, anchors, aliases, merge keys, duplicate keys, a second document, encoding tricks (UTF-16, BOM), NUL bytes, oversize input, case, `-`/`_` spelling or an appended `+` key.
6. **Rule 15b parity** really keeps the render copy equal to the real config task: a difference in any template option, a block carrying `vars`/`environment`/`module_defaults`, play-level variable sources, or a differing `is_first_server` expression fails.
7. **The `READ_ONLY_VERIFIERS` exemption is exactly one path** and skips only the line-text rules.
8. **The mutation specs are honest:** every removed "equivalent" mutant really is equivalent (listed with a reason at the end of each spec).
9. **Evidence is stated at the maturity it earned** (Tier 0 builder runs; live read-only runs at an unmerged SHA; nothing Reconciled/Running/Verified beyond that).

## 4. How to run what you need (all local; no cluster, no node, no secret)

```bash
# 1. a clean checkout of the frozen commit, in the WSL/Linux home (not under /mnt/c)
git clone <repo> review && cd review && git checkout --detach cd94424e
# 2. python tests and static checks (Python 3.12, PyYAML, Jinja2)
python3 scripts/check-node-identity.py static
python3 scripts/lint-address-register.py
python3 -m unittest tests.test_check_node_identity tests.test_lint_address_register
# 3. the Ansible-driven tests need ansible-core 2.21.4 (pip install -r ansible/requirements-python.txt)
python3 scripts/check-render-parity.py && python3 scripts/render-k3s-config.py
python3 -m unittest tests.test_render_config_parity tests.test_verify_node_identity
# 4. mutation testing (re-run, or sample)
python3 tests/mutation/run_mutants.py check_node_identity_d6 --jobs 2
python3 tests/mutation/run_yaml_mutants.py --jobs 2      # NOT run by the builder: please run it
```

Do not run `playbooks/verify-cluster.yml` against the real inventory: it contacts the production nodes. The functional tests use a local connection and fake `systemctl`/`k3s`.

## 5. Evidence to read first (all sanitized)

`docs/evidence/unit-11/`: `finding-closure-matrix-2026-10-09.md` (which findings are claimed closed, and which are not), `d6-d7-build-2026-10-09.md`, `d9-build-2026-10-09.md`, `d9-first-live-run-2026-10-10.md`, `d9-unit-shape-2026-10-10.md`, `d3-live-gate4-2026-10-10.md`, plus the earlier review records `tier2-review-*`, `tier3-review-577-2026-10-09.md` and `tier2-review-577-head-7a8d91f-2026-10-09.md`. Do not rely on a conclusion in them; re-derive it.

## 6. Attacks the builder has not tried (start here)

- A node file that differs only in encoding (UTF-16 `config.yaml`, a BOM, CRLF line endings) through the D9 `slurp` and `copy` path, not only through the checker's CLI.
- A `systemctl show` property value containing an `=` or a newline that `parse_show` could misparse; an `EnvironmentFiles` path with spaces.
- An environment file path that resolves outside `/etc` (a symlink) and what `slurp`/`stat` do with it; an unreadable file (permission) and the opaque `no_log` failure.
- A drop-in directory containing a file that systemd loads but `find` with `patterns: "*"` and `hidden: true` does not list (symlink to a directory, a name ending in `.conf~`).
- The controller temporary directory: a race, a predictable name, a leftover after `SIGINT`, behaviour under `become` or a different `TMPDIR`.
- `ansible_playbook_python` pointing at an interpreter without PyYAML on a real controller; the checker's behaviour on a Python older than 3.12.
- D7: `lookup('env', ...)` values supplied at run time (`-e`, environment) that make the real deploy differ from the rendered file; the `k3s_render_dest` variable leaking into a production run.
- The CI job split: is "k3s render and node identity tests" required anywhere? A red result there does not block a merge today.
- Time: the lease-age check uses the first server's clock (`date_time.epoch` fact) against the API's `renewTime`; clock skew between a node and the API server.

## 7. What to deliver

A report at `docs/evidence/unit-11/tier2-review-577-head-cd94424e-<UTC date>.md` (or in your own tool and pasted to the owner) with, in this order:

1. **Reviewer identity and model.** State your model id. The owner will verify it from the harness transcript, not from this line.
2. The exact commit reviewed and the commands you ran.
3. Findings, each with: ID, severity (Critical / High / Medium / Low), file and line, the failing input or state, the observed wrong behaviour, and the fix direction. Findings you reproduced are separate from suspicions.
4. For each claim in section 3: held / did not hold / not checked, with the evidence.
5. A verdict: `MERGE`, `MERGE AFTER FIXES`, or `DO NOT MERGE`, for the drift guard (OD-7), and separately whether EG6 can be treated as met for D1, D2, D6, D7 and D9.
6. What you did not review or could not run.

Do not edit the candidate. Do not copy the builder's evidence as your own.

## 8. Limits of this brief

The builder wrote it from the plan and its own records; it can omit an attack surface the builder did not think of. Treat section 6 as a starting list, not a boundary.
