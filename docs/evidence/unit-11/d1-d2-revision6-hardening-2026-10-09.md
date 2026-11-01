# Unit 11 D1 and D2: revision 6 hardening record (2026-10-09)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 6 (awaits owner approval).
- **Trigger:** the review of PR #577, `docs/evidence/unit-11/tier3-review-577-2026-10-09.md` (findings T3-1 to T3-8). The owner instructed "fix T3-1 to T3-6 on the #577 branch" on 2026-10-09.
- **Role:** builder (Claude Sonnet 5.5). This record is the builder's own evidence. It is **Tier 0**: it does not satisfy EG1's independence needs or EG6, which need a review by a different model, verified from the session transcript.
- **Proof class:** `unit`. Nothing here touches a cluster, k3s or kube-vip.
- **Branch:** `ci/unit-11-d1-t2r-fixes` (PR #577).

## What was fixed

| ID | Change | Where |
| --- | --- | --- |
| T3-1 | Every `{{ }}` expression in the two templates (whitespace collapsed) must be on `ALLOWED_EXPRESSIONS`, which a test pins to exactly the expressions the templates use. A `format`, `~` or filter expression no longer passes as a placeholder. | `scripts/check-node-identity.py` `normalize_expression`, `jinja_views` |
| T3-2 | Every variable the templates use, and every variable the five reviewed Jinja value strings use, may be defined under `ansible/` only as a number, boolean, a list of such values, a plain string matching `SAFE_VALUE`, or one of `ALLOWED_VALUE_EXPRESSIONS`. A newline, quote, backslash, `#`, `\|`, or a leading `*`, `&` or `!` fails. | `template_variables`, `definitions`, `value_failures` |
| T3-3 | A `#jinja2:` line (any spacing or case) or a `jinja2_*` setting in any file under `ansible/`, and in either template, fails. | `JINJA_HEADER`, `check_template`, `scan_ansible` |
| T3-4 | Checks 12 and 13 run on the decoded keys and string values of every file that loads as YAML or JSON, whatever its extension; an unparsable `.yml`, `.yaml` or `.json` fails; `environment:` must be a mapping of plain names; a Jinja `~` in a decoded value fails; a `config.yaml` path followed by Jinja fails. | `decoded_strings`, `text_failures`, `environment_failures`, `scan_ansible` |
| T3-5 | The committed D1 mutants were re-anchored for the restructured code and extended (see below). | `tests/mutation/mutants_check_node_identity.py` |
| T3-6 | The lint scans every tracked file whatever its extension (the binary-extension skip is gone); an allowlist reason needs 20 characters and three distinct words; CODEOWNERS covers `scripts/netcup-set-nicknames.py`, `tests/test_netcup_set_nicknames.py`, `tests/test_run_mutants.py` and `scripts/requirements-lint.txt` (a test pins this); the plan text now matches the code and records revision 6. | `scripts/lint-address-register.py`, `.github/CODEOWNERS`, plan |
| T3-7 | Tests added for a new `.j2` unit-file template (check 12 applies), `.yaml` and list-item key walks, a template with invalid UTF-8 (exit 2), and a lexer failure (one finding, no structure noise). | `tests/test_check_node_identity.py` |
| T3-8 | **Not fixed.** Out of the requested scope; a fullwidth-digit literal still raises `UnicodeEncodeError` on a Windows console, and the lint still fails closed (exit 1). | open |

## Attacks run against the fixed code (builder, throwaway edits, reverted)

The 14 inputs the reviewer used were re-run on the fixed checker; each is blocked:

| Input | Result |
| --- | --- |
| `write-kubeconfig-mode: {{ ("0600%cnode-%s-ip: 203.0.113.9" \| format(10, "external")) }}` | FAIL, expression not reviewed |
| `disable-cloud-%s: false` through a `format` expression | FAIL |
| `k3s_cluster_cidr: "10.44.0.0/16\nnode-external-ip: 203.0.113.9"` in `all.yml` | FAIL, value could add a key |
| `k3s_cluster_cidr` with a quote breakout and a new list item | FAIL |
| `k3s_service_cidr: "\| \n  node-external-ip: x"` (block scalar) | FAIL |
| `k3s_flannel_backend: "{{ x \| format(1) }}"` | FAIL, Jinja value not reviewed |
| `#jinja2:` header in the server template | FAIL |
| `#jinja2:` header in another `.j2` file | FAIL |
| `"INSTALL_K3S\x5fEXEC"` as an environment name | FAIL, decoded |
| `"agent \x2d-node-external-ip=203.0.113.9"` as an environment value | FAIL, decoded |
| `host_vars/<host>.json` with `private_ip` | FAIL |
| extension-less `roles/x/vars/main` with `"private\x5fip"` | FAIL |
| `environment: "{{ {} \| combine({'INSTALL_K3' ~ 'S_EXEC': 1}) }}"` | FAIL, not a plain mapping |
| `config.yaml{{ '.d' }}` path, and an escaped `Environ\x6dent="K3S\x5fNODE_NAME=x"` | FAIL |

The real tree still passes static (`node identity static: PASS`) and the lint (`address register lint: PASS`).

## Tests

D1: 242 tests in `tests/test_check_node_identity.py` (the file had 147 at the reviewed head). Lint and nicknames: 71 tests in `tests/test_lint_address_register.py` plus the nickname tests (unchanged). One failing mutation exists per new rule; the mutants are listed in the spec.

## Mutation runs (committed runners, builder's runs, 2026-10-09)

| Spec | Mutants | Killed | Survived | Stale | Invalid | Timeout |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `check_node_identity` | 403 | 403 | 0 | 0 | 0 | 0 |
| `lint_address_register` | 84 | 84 | 0 | 0 | 0 | 0 |
| `netcup_set_nicknames` | 19 | 19 | 0 | 0 | 0 | 0 |

The first run on the restructured D1 code showed 31 survivors and 24 stale mutants; a second showed 35 survivors and 1 invalid one. They were closed by new tests (not by deleting mutants) except the equivalent ones below. Three of the second run's survivors came from a test that never reset its file between subtests (a later subtest passed because an earlier file was still there); those tests now remove each file.

One test edit was made after these runs: two literals in `tests/test_check_node_identity.py` were rebuilt from `CLOUD_PROVIDER` so the required `lint-provider-drift` check passes. The 242 tests were re-run and pass; the mutation runs were not repeated for that edit.

### Mutants removed as equivalent or retired

| Mutant | Why it is removed |
| --- | --- |
| `required: duplicate at top level accepted` (`len(at_top) < 1`) | The earlier branch `len(anywhere) != 1` already rejects a duplicate, so the mutated branch cannot change a result. |
| `line: blank lines kept` | A blank line matches no rule. |
| `expr: tab and newline kept` | `.split()` removes surrounding whitespace whether or not `strip` does. |
| `decoded: empty strings skipped` | An empty string matches no rule. |
| 24 stale mutants of the revision 5 scan loop | Their anchors went with the restructure into `text_failures`, `check_yaml_keys` and `scan_ansible`; each rule is covered by a new mutant with the same intent (name suffix "revision 6"). |

## Residual risks and what this does not prove

- **Independence:** nothing here has been reviewed by a different model. The review of #577 was Tier 1 (its transcript was empty, so its model is unverified). EG6 stays **NOT MET** until a verified different-model review of the final head, in another harness as the owner plans.
- **Static reach:** values read from the environment at run time (`lookup('env', ...)`, which the real `etcd_s3_*` defaults use), variables passed with `-e`, and files outside `ansible/` are not seen. Plan section 15 records it. The rendered config is never compared with live k3s (that is D3).
- **A fixed list is the control:** `ALLOWED_EXPRESSIONS`, `ALLOWED_VALUE_EXPRESSIONS`, `SAFE_VALUE`, the key and argument lists and the allowed `K3S_*` names are reviewed lists. A legitimate template edit needs a one-line checker edit; this is intended and false positives fail closed.
- **Open earlier findings:** T3-8; T2-10 (OD-5, no Test Designer pass or waiver); T2R-7 (false positives, disclosed); the `test_*` allowlist and path-based exemptions in the lint (disclosed).
- **Not run:** CI on the pushed head, Ansible renders of the fixed tree (the reviewer's WSL render was ansible-core 2.20.1; the repo pins 2.21.4), and any live cluster check.

## Rollback

Revert the commit that carries this record; it removes the checker, lint, test, mutant and plan changes together. The earlier head `6e67b58` is the previous state of the branch.
