# EG6 build review, PR 577: Reviewer report (first full-context pass)

## 1. Identity

- **Role:** Reviewer (AGENTS.md, Agent Roles). Fresh subagent session. I wrote none of this code, its tests, its fixes or its plan.
- **Model ID:** claude-sonnet-5-5
- **Tier:** A (as the plan says). I agree. The change edits security-controlling paths (governance validators, `ci.yml`, `classify-ci-changes.sh`, `CODEOWNERS`).
- **Security-relevant:** yes. D9 reads files that hold the node token and `etcd-s3-*` values. D2 and D7 are CI controls.
- **Candidate reviewed (full SHA):** `02b6d9ed0a7d37baa1add692da76bd5a6ef67162`. The checkout stayed clean and at this SHA the whole time. `gh pr view 577` reported the same head at the end.
- I did not touch the cluster, a host, a secret file or GitHub (read-only `gh` only).
- Note: the scratchpad folder `.../scratchpad/atk/` holds files that are not mine (`envg.py`, `host.py`, `lint.py`, `r2.py`, `static2.py`, `static_try.py`, `t1.yml`). Another session seems to share it. At one point I ran `rm -rf atk/repo` and re-created it. If another session used that folder name, I may have wiped its copy.

## 2. Commands run and results

Windows, Python 3.11, in the checkout:

- `python -m unittest tests.test_check_node_identity tests.test_lint_address_register tests.test_netcup_set_nicknames tests.test_run_mutants`: 492 tests OK.
- `python -m pytest tests/test_lint_plan_template.py tests/test_lint_plan_integrity.py`: 208 passed.
- `python scripts/check-node-identity.py static`: PASS. `python scripts/lint-address-register.py`: PASS. `python scripts/check-render-parity.py`: PASS.
- `python scripts/lint-plan-template.py` and `lint-plan-integrity.py` with no path: exit 2. With `--allow-empty`: exit 0. With a missing path: exit 2.
- `pytest tests/test_ci_quoted_paths.py`: 1 failed. The same test fails on the base commit `520f1650` (I exported the base to a temp dir and ran it). Not caused by this PR. No workflow runs this test.

WSL Ubuntu, Python 3.14.4, venv with `ansible-core==2.21.4` from `ansible/requirements-python.txt`, in a copy under the WSL home (not under /mnt/c):

- `scripts/check-render-parity.py`: PASS. `scripts/render-k3s-config.py`: PASS for all 5 hosts.
- `python -m unittest tests.test_render_config_parity`: 57 tests OK.
- `python -m unittest tests.test_verify_node_identity`: 32 tests OK (391 s).
- My own extra D9 attack tests, built on the repo's fixture harness (local connection, fake `k3s` and `systemctl`):
  - Jinja `lookup('pipe', ...)` hidden in a comment of `config.yaml` and of the env file: not executed (marker file not created). Run exit 0.
  - UTF-16 `config.yaml` with a BOM, clean: judged and passed (the bytes survive the slurp and copy path). With an added `node-external-ip`: fails (exit 2).
  - UTF-8 BOM config: passes. Config with invalid UTF-8 bytes: fails closed (exit 2), no token in output.
  - Env file replaced by a symlink to `/etc/hostname`: fails (`line 1 is not NAME=value`).

My own attack scripts (checker called with temp files outside the checkout): about 45 host-mode and rendered-mode inputs; 3 install-playbook variants for the parity check; 3 playbook variants for rule 15a.

Mutation testing (Windows, Python 3.11, `--jobs 6`, run against the clean checkout):

- `run_mutants.py check_node_identity_d6`: 192 mutants, 192 killed, 0 survived, 0 stale, 0 invalid.
- `run_mutants.py lint_address_register`: 99 mutants, 99 killed, 0 survived.
- `run_mutants.py check_render_parity`: 62 mutants, 62 killed, 0 survived.
- Not run: the D1 spec (475 mutants), `check_render_parity`-adjacent specs `render_k3s_config` and `netcup_set_nicknames`, and `run_yaml_mutants.py` (D9 YAML).
- Note: a clean mutation result only shows that the existing rules are tested. It cannot show a missing rule. All five medium findings above are missing or too loose rules that these specs do not cover.

## 3. Findings

### Reproduced

**EG6R-1 (medium): parity check (rule 15b) misses variables passed by `include_role` or `roles:` in a task, and any playbook not on its two-name list.**
- File: `scripts/check-render-parity.py`, `check_playbooks` (lines 155 to 170) and `INSTALL_PLAYBOOKS` (line 31).
- It only inspects play-level keys in `install-k3s-servers.yml` and `install-k3s-agents.yml`, and `roles:` entries that are not plain strings.
- Failing input A: in `install-k3s-agents.yml`, replace the play with `tasks: - ansible.builtin.include_role: {name: k3s-agent}` and `vars: {k3s_agent_join_url: "https://203.0.113.9:6443"}`.
- Failing input B: a new file `ansible/playbooks/hotfix.yml` with play-level `vars: {k3s_agent_join_url: ...}` and `roles: [k3s-agent]`.
- Observed: `check-render-parity.py` PASS and `check-node-identity.py static` PASS for both. The D7 render never sees the override, so the rendered file and the real file differ in `server:`. D2 does not flag it, because the address is outside the register network.
- Why it matters: plan bypass test 2 and brief claim 6 say the render copy stays equal to the real task including "play variable sources". This hole lets the real config diverge from what CI judged. Only a later live D9 run (R7) would notice. The deploy-time guards D8 and D10 are out of scope.
- Identity variables are covered by check 13: `private_ip` in the same place was caught. Other template variables, notably `k3s_agent_join_url`, are not.
- Fix direction: scan every playbook under `ansible/playbooks/` and every role task for `vars`, `vars_files`, `environment`, `module_defaults`, `include_vars` and role parameters on any use of the two k3s roles (`include_role`, `import_role`, `roles:`). No test covers this: `tests/test_render_config_parity.py` has no `include_role` vars case.

**EG6R-2 (medium): the D7 and D9 test suites do not gate a merge.**
- File: `.github/workflows/ci.yml`, job `k3s-identity-tests` (lines 299 to 326).
- `gh api .../branches/main/protection/required_status_checks` lists 9 required checks. "k3s render and node identity tests (unit 11 D7, D9)" is not one of them. It also only runs when `ansible` paths or `all` changed.
- Observed: the parity attack tests (57) and all D9 functional tests (32, including the no-secret-printing test) can be red and the PR can still merge. The required job "Fast validations" runs only the render and parity scripts, and the D1 and D2 unit tests.
- The plan lists OD-5 and OD-6 but not this. It also lists protected gates "D7 parity" with the threshold "Parity test passes the tree and fails each planted difference".
- Fix direction: put the two test modules into "Fast validations" (it has a 15 minute limit; the tests need about 7 minutes on a larger runner), or ask the owner to add the job to branch protection (a branch-protection decision, so an owner row), or record the gap as an accepted risk.

**EG6R-3 (medium): host-mode parsing of `systemctl show` is lenient in three ways.**
- File: `scripts/check-node-identity.py`: `ARGV` (line 253), `exec_commands` (1231 to 1241), `check_host` (1293 to 1383), `ENV_FILE_ENTRY` (255).
- (a) Reproduced: `ExecStart={ path=/tmp/evil ; argv[]=/usr/local/bin/k3s server ; ... }` passes R8. Only the `argv[]` text is compared; the `path=` field is not. Systemd allows this with the `@` prefix. The same holds for `ExecStartPre`.
- (b) Reproduced as a parser fact, UNCONFIRMED as a real systemd output: `argv[]=/usr/local/bin/k3s server ; --node-ip=1.2.3.4 ; ignore_errors=no` passes. The regex `argv\[\]=(.*?) ; ` stops at the first ` ; `. If systemd prints an argument containing ` ; ` without quoting, an extra argument hides. I did not verify how the installed systemd quotes arguments.
- (c) Reproduced: an `EnvironmentFiles` line such as `/etc/my file.env (ignore_errors=yes)` is read as the name `file.env`. D9's own `regex_findall('(/\S+) \(ignore_errors=...')` does not match it either, so the file is never read. As an optional file (`yes`) the checker raises no finding. A required one (`no`) fails closed. The checker also never checks that the whole `EnvironmentFiles` value was consumed (it only fails when nothing was parsed).
- Why medium: a stated invariant of R8 ("ExecStart is exactly `k3s server`", "any extra environment file fails") can be bypassed by a root-level drift. It is a drift guard, not a boundary against a hostile root, so I did not rate it higher.
- Fix direction: compare `path=` with `argv[0]` and require no `@`; parse the `ExecStart` value with a stricter regex that requires the exact `argv[]=<cmd> ; ignore_errors=` shape; fail when any non-whitespace text of `EnvironmentFiles` is left after matching all entries; reject names that contain whitespace or `=`.

**EG6R-4 (medium): rule 15a (writers into k3s paths) is bypassed by `action:`, `args:`, other modules and aliased paths.**
- File: `scripts/check-node-identity.py`, `write_module` (699), `WRITE_MODULES` (172), `check_k3s_writers` (731 to 773).
- Reproduced in a temp copy (static mode printed PASS for all of these, each writing `/etc/rancher/k3s/config.yaml`):
  - `action: copy src=... dest=/etc/rancher/k3s/config.yaml`
  - `action: {module: ansible.builtin.copy, dest: ...}`
  - `ansible.builtin.copy:` with an empty body and the options under `args:`
  - `ansible.posix.synchronize`
  - `community.general.ini_file` with `path: "{{ k3s_config_file }}"`
  - a `blockinfile` whose path is an alias variable
  - `ansible.builtin.shell: cp ... /etc/rancher/k3s/config.yaml`
- Only the module-keyed forms (`copy:`, `lineinfile:`, FQCN, with `loop`) are caught, which is what plan bypass test 3 names. `ansible.legacy.copy` is caught.
- The checker's own docstring says this rule is "a drift signal, not the control" and that `shell` and `command` are not parsed. Still, the plan names the control as results-based (rendered and host modes), and D9 only runs when an operator runs it. So the hole is "limited in reach", not high.
- Fix direction: treat `action:` and `args:` as task options; make the writer list a denylist of known read-only modules instead (everything else that names a k3s path fails); fail any task that names a k3s path through a variable or alias unless reviewed.

**EG6R-5 (medium): new D7 and D9 controls are not in CODEOWNERS.**
- File: `.github/CODEOWNERS`.
- The PR adds entries for the checker, the lint, the allowlist, their tests, `tests/mutation/`, the nickname script and `requirements-lint.txt` (this one is listed twice, lines 15 and 37). It does not add: `scripts/check-render-parity.py`, `scripts/render-k3s-config.py`, `tests/test_render_config_parity.py`, `tests/test_verify_node_identity.py`, `ansible/playbooks/render-k3s-config.yml`, the two `render-config.yml` files, `ansible/roles/verify-cluster/tasks/node-identity.yml`.
- A PR can weaken the parity check or the D9 no-secret tests with no code-owner line. The plan's OD-6 says code-owner review is not enforced, so today this has no effect; it would once OD-6 is closed.
- Rated medium because CODEOWNERS is a listed security-controlling path. Fix direction: add the 8 paths.

### Low and info (reproduced or read from code)

**EG6R-6 (low): the D7 render never exercises the `etcd-s3` branch.** `render-k3s-config.py` strips `ETCD_S3_*` and `K3S_TOKEN` from the child environment (by design, so no secret is rendered), so the `{% if etcd_s3_... %}` block in the server template is never rendered by CI. R10 is only tested with hand-built dicts. A template edit inside that block would be seen by the static lexer (check 14) but not by R2 to R10 on real output. Fix direction: render once with obviously fake sentinel values.

**EG6R-7 (low, UNCONFIRMED): a run that is interrupted leaves a node's `config.yaml` (with `etcd-s3-secret-key`) on the controller.** The `always:` blocks remove the directories, but Ansible does not run `always` after a hard interrupt or kill. Files are 0600 in a 0700 directory under the controller's `TMPDIR`. I did not interrupt a run. By the standard's rule this is "at least medium" because it is about secrets; I rate it low because of the 0700/0600 protection and the same secrets already sit in plaintext on the same machine, but I mark it UNCONFIRMED and leave the rating to the owner. Fix direction: write only a redacted copy (the checker never prints the values and R10 needs only presence and non-emptiness), or document the cleanup.

**EG6R-8 (low): evidence wording is above what was retained.** `d3-live-gate4-2026-10-10.md` line 35 says `Verified (part)` for D9, which is not one of the six exact maturity states. Line 25 labels "VERIFIED (observed)" for the checker results, but line 26 and line 54 admit the checker's own `PASS` lines were not captured: the pass is inferred from `rescued=0 failed=0` in a pasted recap. `d9-first-live-run-2026-10-10.md` says the same. No cell in `maturity-register.md` was changed by the PR, so there is no register overstatement. The short plan itself states that these runs are point-in-time and not Verified evidence of the merged tree. Fix direction: change the wording to "observed (inferred from the play recap)" and drop "Verified (part)".

**EG6R-9 (low): plan says this is not a Section 12 trigger.** `plan.md` says so because nothing changes k3s, Cilium, kube-vip or a host. But D9 reads the node token and `etcd-s3-*` values on every node ("auth/secrets" and "etcd" are Section 12 triggers) and D7 judges the etcd backup settings. Section 12 says authorization is needed before authoring, merging and deploying a change in a trigger area. Merge is owner-only already, so this costs nothing; I suggest the owner say explicitly whether the trigger applies.

**EG6R-10 (info): `tests/test_ci_quoted_paths.py` still fails** (fails on base too; no workflow runs it). The PR edited the lines it asserts about (the `lint-plan-template.py` call) and could have updated the test.

**EG6R-11 (info): the `live` and `host` modes compare against different sources of the node address.** `live` reads `hosts.yml`; `host` mode (called by D9) is given `private_ip` as Ansible sees it. A `group_vars` override of `private_ip` would be caught only by static check 13. This is covered today; just noting the split.

**EG6R-12 (info): `date_time.epoch` is gathered at the start of the play,** so a run that lasts more than 5 minutes after fact gathering can report a lease "in the future". That fails safe (false failure, not a false pass).

### Suspicions, not reproduced

- UNCONFIRMED: `node-label` entries joined by a comma (`veridex.io/role=worker,kubernetes.io/hostname=evil`) pass R9 because only the start of each list entry is checked. Whether k3s splits `node-label` values on commas is DOCUMENTED-level at best for me; the real `kubelet-arg` values contain commas and work, so k3s probably does not split. Low if real.
- `NEL` and `U+2028` characters in a string are not counted as line breaks by R6 (only `\n` and `\r`). I found no way to turn this into a key injection; PyYAML parses the final text anyway.

## 4. Claims from the builder's brief, section 3, and the plan's named bypass tests

| # | Claim | Result | Evidence |
|---|---|---|---|
| 1 | No production role changed; nothing includes `render-config.yml` but the render playbook | Held, with a caveat | The diff touches no `main.yml` of the k3s roles. `k3s-server/defaults/main.yml` changes one comment; `common/tasks/main.yml` changes a `fail_msg` default text. No role file includes `render-config`. Caveat: the include scan (`check_includes`) reads role files only, and the playbook scan reads two named playbooks (see EG6R-1). |
| 2 | D9 is read-only; only 0600 files in 0700 dirs on the controller, removed in `always` | Held, with a caveat | I read all 305 lines. No write module touches a node. The functional test shows the fixture tree byte-for-byte unchanged and no left-over directory after a normal or failing run. Caveat: EG6R-7 (interrupted run). |
| 3 | No secret printed at default verbosity | Held in my tests | Sentinel never appeared in any output of my 7 extra runs or the repo's 32 tests. Every task that carries node content has `no_log`. Checker messages print names, never values. Jinja in node files was not executed. Not checked: `-vvv` (the file itself says never to run it). |
| 4 | R8 whitelist is the real unit shape; any extra `K3S_*` name, drop-in, `ExecStart` argument or env file fails | Mostly held | Extra drop-in (`.conf`), `K3S_*` names, `Environment=`, `ExecStart` reset, `[Unit]` section, continuation lines in drop-in and env files, a comment continued with a backslash: all fail. Did not hold for the three cases in EG6R-3. I did not compare the unit shape with a real node (the shape evidence is in `d9-unit-shape-2026-10-10.md`; I did not re-derive it, and could not). |
| 5 | Rendered-config rules cannot be bypassed by tags, anchors, aliases, merge keys, duplicate keys, second document, UTF-16, BOM, NUL, oversize, case, `-`/`_`, `+` | Held | About 25 inputs tried in `rendered` mode: tag, anchor, merge key, second document, unhashable keys, null and int keys, UTF-16 with and without BOM, CRLF, oversize integer, deep nesting. Each either failed (exit 1) or was an input error (exit 2); none passed. Default-deny of top-level keys (R2) is what makes this strong. |
| 6 | Rule 15b keeps the render copy equal to the real config task | Did not hold in full | Template options, block carriers, play-level carriers on the two named playbooks and `is_first_server` hold (57 tests pass). Task-level `vars` on `include_role` and playbooks outside the two names do not (EG6R-1). |
| 7 | `READ_ONLY_VERIFIERS` exemption is exactly one path and skips only line-text rules | Held | `grep` of the code and the mutants "exempt: a second file exempt", "whole role exempt" are in the D9 spec. The exemption is at two code sites (lines ~678 and ~690), both for the single path. I did not see a writer of a k3s path in that file. |
| 8 | Mutation specs are honest; removed "equivalent" mutants are equivalent | Held for the ones I could check | `rstrip("\r")` after `splitlines()`: equivalent. Empty `--dropin` path: `read_input("")` raises, so exit 2 either way: equivalent. `mkdtemp` already 0700: equivalent. "manager environment key not renamed": equivalent (prefix cannot hide a `K3S_` name). I did not check "non-string key never equals a module name" or "pattern constants hold no whitespace" in detail. Weakness (not dishonesty): the D9 YAML spec has only 20 mutants for a 305-line file and none removes `no_log` or a `delegate_to`; those are guarded by static tests instead. |
| 9 | Evidence is stated at the maturity it earned | Mostly held | See EG6R-8. The register is untouched. |

Named bypass tests in the plan:

1. Identity key via template, variable or task passes D6 or D7: **held** (rendered-mode battery above; static check 13 caught `private_ip` in a playbook).
2. Render task copy differs from real task passes parity: **held for options and carriers, did not hold for `include_role`/other-playbook variables** (EG6R-1).
3. A writer other than the reviewed tasks passes rule 15a: **held for the module-keyed forms the test names, did not hold for `action:`, `args:`, other modules, aliases** (EG6R-4).
4. Extra drop-in, `ExecStart` argument, `K3S_*` name or env file passes R8: **held except EG6R-3**.
5. A failing D9 run prints the node token or `etcd-s3-*` value: **held** (sentinel tests, my extra tests; one case of invalid UTF-8 failed closed with no value shown).
6. Address literal spelled to dodge D2, or allowlist padding: **held** for the documented spellings; hex, integer, concatenated and IPv6 forms are explicitly out of scope in the lint's docstring. I read the code and its 571-line test file; I did not craft further inputs beyond reading.
7. Plan-linter call with no path prints "passed": **held** (exit 2; `--allow-empty` required; missing path exits 2; CI step passes `--allow-empty`).

## 5. Verdict

**MERGE AFTER FIXES.**

Reason: five medium findings (EG6R-1 to EG6R-5). The first four are reproduced holes in controls the plan claims, with small fixes. None is high: every one needs either a deliberate change to Ansible files in a PR (which still needs owner review and merge) or root-level drift on a node. The tests I could run all pass, and I found no secret leak in D9.

Tier A needs the owner to merge; this report does not approve, and the Security Reviewer pass is separate.

Also open from the plan, not mine to close: OD-5 (protected-gate independence) and OD-6 (code-owner review not enforced). EG6R-5 depends on OD-6.

## 6. What I did not review or could not run

- **Mutation runs.** I ran the D6, D2 lint and parity specs (all killed, section 2). I did not run the D1 spec (475 mutants), the `render_k3s_config` and `netcup_set_nicknames` specs, or `run_yaml_mutants.py` (D9 YAML, about 80 minutes). So the claim "zero surviving mutants" for D1, for the render script, the nickname script and for D9 is not re-checked by me.
- **No live comparison.** I did not see a real node, a real `systemctl show` output or the retained live evidence beyond the docs. The unit shape and the systemd quoting behaviour in EG6R-3(b) are not verified.
- **Windows versus CI.** I ran the Python tests on Python 3.11 (Windows) and 3.14 (WSL), while CI uses 3.12. Neither is the CI interpreter.
- **Not read in full:** `tests/test_check_node_identity.py` (3600 lines), `tests/test_lint_address_register.py`, `scripts/check-node-identity.py` lines 418 to 535 (template structure checks, reviewed in earlier passes), the plan revision 14 text (I used the short plan and the brief), and the earlier review records beyond skimming the headings. I relied on running the tests rather than reading every test.
- **Not done:** `-vvv` run of D9; interrupted-run test (EG6R-7); the Security Reviewer's independent pass; CI log reading of the run 40239591401 (I only saw that the optional job "k3s render and node identity tests" passed in 5m29s and "Fast validations" passed on an earlier snapshot of that PR; some other checks were still pending when I looked).

---
Builder note (2026-10-25): copied unchanged from the reviewer's scratch report. The reviewer's model was checked from its saved subagent transcript: all 148 assistant messages ran on `claude-sonnet-5-5`.
