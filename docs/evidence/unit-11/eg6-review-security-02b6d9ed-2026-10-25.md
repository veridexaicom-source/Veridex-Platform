# EG6 security review, pull request 577, first full-context pass

## 1. Identity

- Role: Security Reviewer (AGENTS.md, Agent Roles). Fresh subagent session. I took part in no earlier review and wrote none of the code, tests, fixes or plan.
- Model: Claude Sonnet 5.5 (`claude-sonnet-5-5`).
- Tier: A (plan.md; security-controlling paths).
- Commit reviewed: `02b6d9ed0a7d37baa1add692da76bd5a6ef67162` (base `520f1650ea063281338dcbb11088240f4f155b4c`). Confirmed with `git rev-parse HEAD` in the clean checkout.
- I did not touch the cluster, any host, any secret, or GitHub (read-only `gh api` of branch protection only). Attack files lived in scratch directories outside the checkout. No secret value or tenant data was seen.
- Note for the caller: this session shares a scratch folder with the Reviewer session. Some of my early helper files in `scratchpad/atk` and a WSL folder `~/eg6` were overwritten by that session. I moved my later work to `scratchpad/sec-a7` and `~/secrev_a7`. Nothing in the checkout was affected.

## 2. Test runs (all pass)

- Windows, Python 3: `tests.test_check_node_identity` 397 tests OK; `tests.test_lint_address_register` 78 tests OK.
- WSL Ubuntu, venv, ansible-core 2.21.4 (the pinned version), PyYAML 6.0.2, Jinja2 3.1.6, copy of the tree under the WSL home: `check-render-parity.py` PASS; `render-k3s-config.py` PASS for 5 hosts; `tests.test_verify_node_identity` 32 tests OK (none skipped); `tests.test_render_config_parity` 57 tests OK.
- Not run: the mutation runners, `verify-cluster` (forbidden), a real systemd.

## 3. Attacks tried

Legend: BLOCKED = the control failed the input as it should. BYPASSED = passes with the planted fault.

### D6 `rendered` mode (checker as a gate)

| Attack | Result |
| --- | --- |
| Extra `node-external-ip` key | BLOCKED |
| `kubelet-arg+` key | BLOCKED (R2) |
| `<<:` merge key, literal and list | BLOCKED (input error, exit 2) |
| Second YAML document | BLOCKED (exit 2) |
| `!!bool` tag, `&a` anchor | BLOCKED (R1) |
| CRLF, UTF-8 BOM, UTF-16 with BOM | Pass as valid input (correct) |
| NUL byte, 1 MiB+ input, empty file, list root | BLOCKED (exit 2) |
| `node-ip=`, `cloud-provider=`, `Cloud_Provider=` in `kubelet-arg` | BLOCKED (R4, R5) |
| `\n` escape or literal block inside a `kubelet-arg` entry | BLOCKED (R6) |
| `node-ip` as list, or `"a,b"` | BLOCKED (R3) |
| Duplicate key | BLOCKED (exit 2) |
| `node-label` entry with the reviewed prefix plus a second label | BLOCKED |
| `cluster-init: 'true'`, `node-name` wrong case, lookalike unicode key, key with trailing space | BLOCKED |
| `disable-cloud-controller: yes` | Pass (YAML 1.1 boolean true, same as k3s) |
| `enable-admission-plugins=AlwaysAdmit`, `audit-policy-file=/dev/null` | BYPASSED, see EG6S-8 |
| `etcd-s3-endpoint: evil.example` (complete key set) | BYPASSED, see EG6S-8 |
| Alias bomb (484-byte file) | Hang, see EG6S-5 |
| Secret sentinel as a key name or value | Values never printed. Key names are printed, which is not a secret |

### D1 static mode and rule 15a

| Attack | Result |
| --- | --- |
| 25 template edits: appended identity keys in plain, quoted, flow, `?` complex, `+`, merge and second-document forms; `{# #}` hiding a key; `#jinja2:` header; `{% raw %}`; `{%-`; expression in key position; filter expression; `if` around `node-ip`; NUL; lookalike key | All BLOCKED |
| `set_fact private_ip` (plain, flow, YAML-escaped key) | BLOCKED |
| `set_fact` of a non-identity template input (`k3s_agent_join_url: https://203.0.113.5:6443`) in `k3s-agent/tasks/main.yml` | BYPASSED, EG6S-1 |
| Same `set_fact` as a `pre_tasks` entry in `install-k3s-agents.yml` | BYPASSED, EG6S-1 |
| `set_fact` with a computed dict (`dict(zip(...))`, `{"a" + "b": ...}`) to define `private_ip` | Static passes it; in ansible-core 2.20.1 it did not set the variable. UNCONFIRMED as a real bypass |
| `copy` with `dest: "{{ my_cfg }}"` where `my_cfg` is `/etc/rancher/k3s/config.yaml` defined in role defaults | BYPASSED, EG6S-4 |
| `shell` writing to the k3s config; `community.general.ini_file`, `ansible.posix.synchronize`, `ansible.builtin.script` aimed at it | BYPASSED, EG6S-4 |
| `copy` into the unit drop-in dir or an env file with `K3S_` names | BLOCKED (K3S name rule) |
| `!unsafe` (any unknown YAML tag) in an ansible file | BLOCKED, fail-closed (the file no longer parses) |
| `include_vars` outside the two reviewed files | BLOCKED |
| `-e` extra vars at deploy time | Not coverable by CI; deferred deploy-time guard D8 (known) |

### D7 render and parity

| Attack | Result |
| --- | --- |
| `set_fact` in the real role (above) | Render PASS, parity PASS, static PASS: BYPASSED. This is the named attack "real deploy renders differently from CI" |
| Play-level `vars`, `vars_files`, role parameters in install playbooks | BLOCKED by parity (b) |
| `pre_tasks`/`tasks` `set_fact` in install playbooks | BYPASSED (same finding) |
| `k3s_render_dest` leaking into production | Not reachable: the real task uses `k3s_config_file`; nothing includes `render-config.yml`; parity (d) enforces it |
| `lookup('env')` | The render strips `K3S_TOKEN` and the two `ETCD_S3_*` names, so the `etcd-s3` block of the template is never rendered or judged in CI, see EG6S-9 |
| Playbook-adjacent `group_vars` and inventory directory files | Same inventory for render and real run; a planted inventory var is caught by R7 in the render |
| Failing render prints secrets | The three secret env names are removed; only the last 25 lines of ansible output print. Not reproduced |

### D9 and R8 (`host` mode and the Ansible tasks)

| Attack | Result |
| --- | --- |
| Extra `*.conf` in the drop-in listing; hidden `.conf`; extra path in `DropInPaths`; repeated `DropInPaths` | BLOCKED |
| `.conf~`, `.hidden`, upper-case `.CONF` in the listing | Pass (systemd does not load them; correct) |
| `override.conf` with `ExecStart`, `Environment`, a second section, `[Unit]`, `[Install]`, a continuation line, `[Service ]`, wrong case | BLOCKED |
| `override.conf` with duplicate directives, a second `[Service]`, spaces around `=`, weak values (`Restart=no`, `LimitNOFILE=1`) | Pass (allowed directive names; values not judged) |
| `K3S_NODE_NAME`, `INSTALL_K3S_EXEC` in the env file; duplicate `K3S_TOKEN`; `export` prefix; backslash continuation; quoted multi-line value | BLOCKED |
| `Environment=` in `systemctl show`; `K3S_` name in `DefaultEnvironment` | BLOCKED |
| Extra `ExecStartPre`; extra required env file not given | BLOCKED |
| `ExecStart` with `path=/tmp/evil ; argv[]=/usr/local/bin/k3s server` | BYPASSED, EG6S-3 |
| `ExecStart` argv containing a literal ` ; ` token (`k3s server ; --kube-apiserver-arg=...`) | BYPASSED, EG6S-3 |
| Same two forms for `ExecStartPre` | BYPASSED, EG6S-3 |
| Env file with a space in its path (`ignore_errors=yes`) | BYPASSED, EG6S-2 |
| Env file as a glob (`/etc/evil.d/*.env`, `ignore_errors=yes`) | BYPASSED, EG6S-2 |
| `ExecStartPost=` or other `Exec*` lines in the base unit file | Pass; not in the property list. Does not set identity. Info |
| Unit text flag split by quotes or line continuation | Pass in the text scan only; `systemctl show` ExecStart is the real control, so not a bypass by itself |
| Node token printed at default verbosity (checker output, rescue, registers) | Not reproduced. 27 host-mode cases printed no token. The functional tests assert it for the token and for a public address |
| Public `ansible_host` in D9 output | Not reproduced. Temp dir names use the inventory name only |
| Temp directory race, mode, cleanup | Directory is made by `ansible.builtin.tempfile` (unpredictable name, 0700), files 0600, removed in `always`. A Ctrl-C leaves the directory, EG6S-10 |
| Unreadable file | `slurp` fails under `no_log`; the node check fails closed |
| Symlinked `override.conf` or env file | Read through the link; systemd reads the same target. No gap found |
| `parse_show` with `=` in a value, CR, embedded newline | No misparse found. Real systemd quoting not tried |

### D2 address lint

| Attack | Result |
| --- | --- |
| Plain, leading-zero-decimal (a leading-zero-decimal register address), IPv4-mapped IPv6, UTF-16 with and without BOM, UTF-32, fullwidth digits, brackets, trailing dot, `/16` host, `/32`, 5 MB line | All BLOCKED |
| `/24` network form | Allowed by design |
| Hex, integer, concatenated, f-string, comma, dash host name, base64, split by CRLF, zero-width character, space or tab inside the dots, mixed IPv6 hex | Pass. All are documented as not covered |
| The octal spelling of a register node address (each octet written with a leading zero, read as octal by `inet_aton`) | Pass, EG6S-7. The docstring says leading zeros "count" but they are read as decimal |
| Allowlist: padded reason, unreviewed path, outside-network literal, duplicate, stale entry | BLOCKED (read from code and the 78 tests) |
| Widening `REVIEWED_FIXTURES` | Possible only by an edit to the script; no check fails. Review-only control; CODEOWNERS names the file but is not enforced |

### Governance validators and CI

| Check | Result |
| --- | --- |
| Plan linters with no path | Exit 2, with and without a file argument. Missing path: exit 2. `--allow-empty` with no path: exit 0 and prints "passed" |
| CI calls them with `"${changed[@]}" --allow-empty` | Flag after paths parses correctly. The flag turns the new guard off for CI, EG6S-6 |
| Required status checks (branch protection, read-only) | Nine checks. "k3s render and node identity tests (unit 11 D7, D9)" is not among them, EG6S-11 |
| `classify-ci-changes.sh` | `ansible/*` and the six new script and test paths set `ansible`; `ci.yml` sets `all`; failed diff sets everything. A change to only `scripts/requirements-lint.txt` or `ansible/requirements-python.txt`: the second sets `ansible`; the first does not |
| Action pins, permissions, secrets | Both new uses are SHA-pinned and identical to the existing ones. Top-level `permissions: contents: read`. No secret is used. `pull_request`, not `pull_request_target` |
| CODEOWNERS | Seven new lines. Not covered: `scripts/check-render-parity.py`, `scripts/render-k3s-config.py`, `tests/test_render_config_parity.py`, `tests/test_verify_node_identity.py`, `ansible/playbooks/render-k3s-config.yml`, both `render-config.yml`, `node-identity.yml`, `ansible/requirements-python.txt`. `scripts/requirements-lint.txt` is listed twice (harmless). Code-owner review is not enforced on main (OD-6) |
| Supply chain | `jinja2==3.1.6`, `MarkupSafe==3.0.2`, `pyyaml==6.0.2` pinned, no hashes. In the new test job, `ansible-core==2.21.4` is pinned but PyYAML and Jinja2 float, EG6S-12 |

## 4. Findings

Severity follows the plan standard, Section 7. Everything about security is at least medium.

### EG6S-1 (high, reproduced): render parity does not see facts set outside the template task

- Where: `scripts/check-render-parity.py` (`check_role`, only the template task and the `is_first_server` fact are compared; `check_playbooks` at line 136 blocks only `PLAY_CARRIERS` at line 36 and string roles). The render path `ansible/roles/*/tasks/render-config.yml` never runs `main.yml`.
- Scenario (reproduced): add `ansible.builtin.set_fact: {k3s_agent_join_url: "https://203.0.113.5:6443"}` before the config task in `ansible/roles/k3s-agent/tasks/main.yml`. The value uses only safe characters, so static mode passes. In WSL with ansible-core 2.21.4: `check-render-parity.py` PASS, `render-k3s-config.py` PASS (5 of 5 hosts), `check-node-identity.py static` PASS. In a real run `set_fact` outranks role defaults and inventory, so the agent writes the attacker URL into `server:` and joins another control plane. The same bypass works as a `pre_tasks` `set_fact` in `install-k3s-agents.yml`. It works for any template input that is not an identity variable (`k3s_agent_join_url`, labels, `kubelet_resolv_conf_path`, `kubevip_vip`, `etcd_s3_*`).
- This defeats the stated purpose of D7: CI judges a config the deploy does not write. D9 would catch it only if someone runs `verify-cluster --tags gate4` after the deploy; the deploy-time guard (D8) is not built.
- Fix direction: make the render run the real task list. Either render by including `main.yml` with every non-template task skipped by tag, or fail parity when `main.yml`, any file it includes, or any install-playbook task or pre_task contains `set_fact`, `include_vars`, `add_host`, `vars:` on a task, or `register` of a template input. A narrower fix: fail when any `set_fact` key or `vars` key names a variable the templates use (`template_variables()` already computes the set). Add a mutation case for it.

### EG6S-2 (medium, reproduced): environment files with a space or a glob in the path are never read

- Where: `scripts/check-node-identity.py:235` (`ENV_FILE_ENTRY = (\S+) \(ignore_errors=...\)`) and lines 1360-1380; `ansible/roles/verify-cluster/tasks/node-identity.yml:212` (`regex_findall('(/\\S+) \\(ignore_errors=...')`).
- Scenario (reproduced with the checker, host mode): `EnvironmentFiles=/etc/evil.d/*.env (ignore_errors=yes)` and `EnvironmentFiles=/etc/with space.env (ignore_errors=yes)` both give `node identity host: PASS`. The task side `stat`s the glob literally (not found) and the space path matches the regex wrongly, so the file is not read. A unit that lists such a file (a systemd `EnvironmentFile=-/etc/k3s.d/*.conf` is valid) can set `K3S_NODE_NAME`, `K3S_NODE_IP` or `INSTALL_K3S_EXEC` with R8 green. Plan bypass test 4 and the task text name spaces specifically.
- Fix direction: parse each `EnvironmentFiles` line with one anchored regex, take everything before the last ` (ignore_errors=` as the path; fail closed on any path that has a space, `*`, `?` or `[`, or that is not under `/etc`; fail when a listed file is not one of the three reviewed paths per unit (the observed shape is exactly three). Do the same in the Ansible loop, or pass the path list from the checker. Add both cases to `tests/test_check_node_identity.py` and the D9 YAML mutation spec.

### EG6S-3 (medium, reproduced against the checker; real `systemctl show` quoting UNCONFIRMED): `ExecStart` and `ExecStartPre` are matched on a lazy regex and `path=` is ignored

- Where: `scripts/check-node-identity.py:233` (`ARGV = argv\[\]=(.*?) ; `), 1231-1241, 1318-1325.
- Scenario (reproduced): `ExecStart={ path=/tmp/evil ; argv[]=/usr/local/bin/k3s server ; ...}` passes. `ExecStart={ path=/usr/local/bin/k3s ; argv[]=/usr/local/bin/k3s server ; --kube-apiserver-arg=anonymous-auth=true ; ignore_errors=no ...}` passes, because the lazy match stops at the first ` ; `. A unit written with `ExecStart=/usr/local/bin/k3s server \; --flag` can produce that argv (systemd prints `argv[]` as the words joined by spaces; I could not run systemd to confirm). The same two forms pass for `ExecStartPre`. The R8 claim "ExecStart is exactly `k3s server`" is therefore false for these shapes. `--kube-apiserver-arg` is not in `IDENTITY_FLAG`, so the unit-text scan does not catch it either.
- Fix direction: anchor the whole property value (`^\{ path=(\S+) ; argv\[\]=(.*) ; ignore_errors=(yes|no) ; start_time=`), require `path` equal to the first argv word, and fail if the argv text contains ` ; `. Judge the argv with the greedy group. Add a case with `@` argv0 syntax.

### EG6S-4 (medium, reproduced): rule 15a (writers of k3s paths) can be avoided in four ways

- Where: `scripts/check-node-identity.py:240-252` (`WRITE_MODULES`, `MODULE_PREFIXES`), 731-775.
- Scenarios (all reproduced; static mode PASS): (a) `ansible.builtin.copy` with `dest: "{{ my_cfg }}"` and `my_cfg: /etc/rancher/k3s/config.yaml` in role defaults (the pattern list is matched on the written `dest` text only); (b) any module outside `ansible.builtin.` and `ansible.legacy.` (`community.general.ini_file`, `ansible.posix.synchronize`); (c) `shell`/`command`/`script`/`raw` (acknowledged in the docstring); (d) a copy whose `content` holds the identity key but with no `K3S_` name or `--flag`. The docstring says this rule is a drift signal. The plan's bypass test 3 lists `lineinfile`, `copy` and a loop; those are blocked. Because D8 is not built, nothing else stops a later task from rewriting `config.yaml` after the reviewed template task.
- Fix direction: resolve variables used in `dest` against role defaults before matching; treat any module whose short name is in `WRITE_MODULES` as a writer whatever the collection prefix; flag any `shell`/`command`/`script`/`raw` task that names a k3s path or `config.yaml` (it already catches `--node-ip`); or state in the plan that rule 15a is advisory and R8/R3 at `verify-cluster` time are the control, and require that run before every k3s config rollout.

### EG6S-5 (low): alias expansion hangs the checker before it reports the alias

- Where: `scripts/check-node-identity.py:1057-1081` (`parse_rendered` records an R1 alias finding but continues), `walk_strings` (1084) and `all_names` (1098) walk shared nodes without memo.
- Scenario (reproduced): a 448-byte `rendered` input with nine nested alias lists takes 16 s; 494 bytes runs past 60 s. A hostile or corrupted `config.yaml` read by D9 hangs the operator's run; a bad template output hangs the required CI job until its 15-minute timeout. Fail-closed (no pass), so low.
- Fix direction: when `parse_rendered` sees an alias or anchor event, return the finding without building or walking the document (or turn it into an input error).

### EG6S-6 (low): `--allow-empty` is passed on every CI call, so the new guard cannot protect CI

- Where: `.github/workflows/ci.yml:287-289`.
- Scenario: `mapfile ... < <(git diff ...)` ignores a `git diff` failure, so an empty array and `--allow-empty` give "passed" with nothing linted. This was already the behaviour; the flag keeps it. The new default only protects a human who forgets the path.
- Fix direction: in CI, check the `git diff` exit status (`set -o pipefail` and `mapfile < <(...)` replaced by a temp file), and call the linters with `--allow-empty` only when the diff succeeded and returned no files. Also `tests/test_ci_quoted_paths.py:73-74` still asserts the old command text (it already fails on main, per your memory notes; it is not part of this PR, and not run by CI).

### EG6S-7 (low): octal spelling of a vLAN address passes the D2 lint

- Where: `scripts/lint-address-register.py:63`, 106-112; the docstring says leading zeros "count".
- Scenario (reproduced): The octal spelling of a register node address is read by the lint as a different, decimal address outside the network, so it passes. `inet_aton`, curl and many shells read it as octal, which is the real node address. Other gaps (hex, integer, concatenation, base64) are documented.
- Fix direction: also test the octal reading of any octet group that has a leading zero.

### EG6S-8 (low): the rendered rules judge identity only, not the values of other security keys

- Where: `scripts/check-node-identity.py:1113-1211`.
- Reproduced passes: `kube-apiserver-arg: enable-admission-plugins=AlwaysAdmit`, `audit-policy-file=/dev/null`, `write-kubeconfig-mode: "0666"`, `etcd-s3-endpoint: evil.example`, extra `tls-san`, extra `disable` entries. R5 checks only the argument name. The rendered check is a node identity control, so this is not a failure of its stated scope, but the same file is the only CI judgment of the rendered k3s config. A backup endpoint swap sends etcd snapshots elsewhere.
- Fix direction: pin the expected value (or a reviewed pattern) for `enable-admission-plugins`, `write-kubeconfig-mode`, `secrets-encryption`, `disable` and `etcd-s3-endpoint` in rendered mode, or record in the plan that these are out of scope.

### EG6S-9 (low): the `etcd-s3` branch of the template is never rendered or judged in CI

- Where: `scripts/render-k3s-config.py:27, 41`. The three secret env names are removed, so `etcd_s3_*` stay empty and the `{% if %}` block is skipped. Rules R2 and R10 for those keys run only in D9 on a live node. The static check covers the template text, so this is a coverage gap, not a bypass.
- Fix direction: render a second time with obvious dummy values for the three names, judge it with the same checker, and keep the dummy values out of any output.

### EG6S-10 (info): an interrupted D9 run leaves a 0700 directory with node data

- Where: `ansible/roles/verify-cluster/tasks/node-identity.yml` (`always` blocks). After Ctrl-C or a killed controller, `/tmp/verify-node-<host>-*` (config.yaml with etcd keys, the env file with the node token) stays, owner-only. Fix direction: a documented cleanup line in the runbook, or a `trap`-style wrapper.

### EG6S-11 (medium): the job that holds the parity and D9 tests is not a required check

- Where: `.github/workflows/ci.yml:299` ("k3s render and node identity tests (unit 11 D7, D9)"); required checks (read from branch protection): Namespace declarations, RBAC admission guard, Monitoring durability, VictoriaMetrics read-only route, Declared network policies, veridex-object safeguards, Temporal worker manifest schema, Outbox library, Fast validations.
- Scenario: the parity test file (57 tests) and the D9 functional tests (32 tests, including the no-secret-printed assertions) run only in this job. A red or skipped result does not stop a merge, and the agent-merge rule counts only required checks. The `check-render-parity.py` script and the render run in "Fast validations", so the gate itself is required; its tests are not. The plan lists code-owner review (OD-6) but not this.
- Fix direction: add the job to the required checks (an owner change to branch protection), or move the two test files into "Fast validations" if the 15-minute limit allows (they took 63 s and 400 s on WSL; the D9 file is the slow one).

### EG6S-12 (low): floating dependencies in the new test job

- Where: `.github/workflows/ci.yml:307-318`. Only `ansible/requirements-python.txt` is installed there, so PyYAML and Jinja2 float to whatever ansible-core resolves to, while the required job uses `scripts/requirements-lint.txt` pins. The checker tests can pass in one job and fail in the other. A change to only `scripts/requirements-lint.txt` also does not set the `ansible` filter, so neither the D7 step nor the job runs for it. No hashes anywhere (pre-existing). Fix direction: install `scripts/requirements-lint.txt` before the ansible file in that job and add that file to the `ansible` filter in `classify-ci-changes.sh`.

### EG6S-13 (info): CODEOWNERS leaves the D7 and D9 gates unlisted

- Lines are present for the checker, lint, allowlist and their tests, but not for the parity script, the render script, their tests, the render playbook, the two `render-config.yml` files, `node-identity.yml` or `ansible/requirements-python.txt`. Code-owner review is not enforced, so this is cosmetic until OD-6 is decided. Fix direction: add them in the same change that decides OD-6.

## 5. Plan bypass tests, one line each

1. Identity key via template, variable, task or encoding passes D6 or D7: held for text and encoding forms (BLOCKED); did not hold for task-level facts (EG6S-1).
2. Render task copy differs from the real task: held for template options, blocks, play variables, `is_first_server`; did not hold for facts set elsewhere (EG6S-1).
3. Writer other than the reviewed tasks passes rule 15a: held for builtin `lineinfile`/`copy`/loops; did not hold for indirect `dest`, other collections or shell (EG6S-4).
4. Extra drop-in, `ExecStart` argument, `K3S_*` name, environment file passes R8: held for drop-ins and `K3S_*` names; did not hold for ExecStart shapes (EG6S-3) and glob or spaced env paths (EG6S-2).
5. Failing D9 run prints the token or `etcd-s3-*` at default verbosity: held (not reproduced).
6. Address spelled to dodge D2, or padded or unreviewed allowlist entry: held for decimal, encodings and the allowlist; octal spelling passes (EG6S-7).
7. Plan-linter call with no path prints "passed": held for direct calls; CI always passes `--allow-empty` (EG6S-6).

## 6. Verdict

**MERGE AFTER FIXES.**

Fix EG6S-1 (high) and EG6S-2, EG6S-3, EG6S-4, EG6S-11 (medium) first, then run a second independent pass over the changed lines. The rest can follow in a later change if the owner accepts them. If EG6S-4 is left open, the plan should say that rule 15a is advisory and say what the real control is. Protected-gate independence (OD-5) and code-owner enforcement (OD-6) remain open owner decisions; I make no finding on them beyond EG6S-11 and EG6S-13.

## 7. Not attacked, or could not run

- Real `systemctl show` output (no systemd): EG6S-3 and parse-show quoting are reproduced against the checker only.
- Real Ansible semantics of `set_fact` precedence in a full k3s install: I showed the render, parity and static gates pass; I did not run the install roles (they contact hosts). The precedence rule is documented Ansible behaviour.
- The computed-dict `set_fact` forms for identity variables: UNCONFIRMED (not effective in ansible-core 2.20.1).
- The mutation runners and their equivalence claims.
- Live mode (D1) beyond reading the code: a node list can be forged by whoever feeds the JSON; the kube-system UID guard binds the cluster. No bypass found by reading; no hostile JSON run.
- Python older than 3.12 on a controller, clock skew in the lease check, and GitHub-side settings other than reading branch protection.
- Docs, plan text and evidence files were read for context only.

---
Builder note (2026-10-25, when the report was copied into the repository): a real node address and its octal spelling in the attack rows were replaced by a description, so that no vLAN address is written outside the address register. Nothing else was changed. The original is in the builder session's scratch folder. The security reviewer's model was checked from its saved subagent transcript: all 122 assistant messages ran on `claude-sonnet-5-5`.
