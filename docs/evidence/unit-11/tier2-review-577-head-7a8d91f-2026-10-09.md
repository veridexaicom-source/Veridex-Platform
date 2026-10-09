# Unit 11 D1 and D2: adversarial re-review of PR #577 head `7a8d91f` (2026-10-09)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 6. Exit Gates EG1, EG6.
- **Reviewed:** PR #577 head `7a8d91f808a73b510f25c230572a8203275b149d`, fetched from `pull/577/head`. Read-only, throwaway worktrees (removed). Renders used ansible-core 2.20.1 in WSL against localhost only (the repo pins 2.21.4).
- **Reviewer model: VERIFIED `claude-opus-5-5`.** The saved subagent transcript has 117 messages from `claude-opus-5-5` and none from another model. The builder of the revision 6 code was Sonnet 5.5, so the review is **different-model from the revision 6 code**. It is **not** independent of the original D1 commit `b78034a` (Opus 5.5 trailer: 192 of 772 lines of `scripts/check-node-identity.py`, mostly live mode and `main`), and the previous review (T3) was also Opus 5.5. A reviewer from a third model family would be cleaner for EG6. A Fable 5.1 reviewer was launched first and failed with "out of usage credits" before reviewing anything.
- **Proof class:** `unit`. Saved by the builder session, condensed from the reviewer's hand-back; nothing weakened.

## Verdicts

| Subject | Verdict |
| --- | --- |
| #577 at `7a8d91f` | **DO NOT MERGE** |
| EG1 | **NOT MET** (D1 static still passes inputs that render a node-identity key; see T4-1..T4-5) |
| EG6 | **NOT MET** (open material findings; independence only partly established) |

## T3 status at this head

T3-1 fixed. T3-2 partly (bypassed by T4-2). T3-3 partly (T4-3, T4-8). T3-4 partly (T4-5). T3-5 fixed: the reviewer re-ran the committed runners, D1 403/403, lint 84/84, nicknames 19/19 killed. T3-6 mostly fixed (a reason such as `aaa bbb ccc` padded with dots to 20 characters still passes rule 10, Low; CODEOWNERS is not enforced, T4-7). T3-7 fixed in tests. T3-8 open, as disclosed. The builder's disclosed "not fixed" list is accurate but **not complete**: T4-1 to T4-8 are all inside `ansible/` and none was disclosed.

## New findings

| ID | Sev | Finding and fix |
| --- | --- | --- |
| T4-1 | Critical | Nothing checks what other tasks write into `/etc/rancher/k3s/config.yaml`. A `lineinfile` with `path: "{{ k3s_config_file }}"` and `line: "node-external-ip: 203.0.113.9"`, one with `regexp: "^disable-cloud-controller"` and `line: "disable-cloud-controller: false"`, or a `copy: content:` to that file, all pass; Ansible rendered `node-external-ip: 203.0.113.9` and `disable-cloud-controller: False`. **Fix:** fail on any module other than the one reviewed `template` task whose `dest` or `path` resolves to `k3s_config_file`, `/etc/rancher/k3s/`, or a `k3s*.service*` path. |
| T4-2 | High | Variables defined by task keywords are never checked: `loop` with `loop_control: {loop_var: private_ip}` rendered `node-ip` and `advertise-address` as 203.0.113.9; `loop_var: k3s_cluster_cidr` with a newline item rendered `node-external-ip`; free-form `set_fact: >-` with `k3s_service_cidr="...\nnode-external-ip:\x20..."` rendered it; an extension-less `roles/k3s-server/vars/main` holding `!unsafe "...\n..."` cannot be loaded by PyYAML so `scan_ansible` skips it silently (and `validate-inventory.py` passes it); `register: private_ip` passes check 13. **Fix:** treat `loop_var`, `register`, free-form `set_fact` and `add_host` arguments, and any file under `ansible/` that cannot be parsed (any extension, register files included) as definitions or failures; better, render both templates with the pinned ansible-core and the real inventory in CI, then `yaml.safe_load` the result and check its keys. |
| T4-3 | High | The template task accepts `comment_start_string: "node-ip:"` with `comment_end_string: "}}"`; Ansible rendered the config with no `node-ip`. `variable_start_string` and the other delimiter options also pass. **Fix:** put the k3s template tasks on a reviewed exact-text list, and fail any `*_start_string`, `*_end_string`, `trim_blocks` or `lstrip_blocks` under `ansible/`. |
| T4-4 | High | `scan_ansible` skips whole lines that start with `#` or `{#`, and `.j2` files are never loaded: `templates/k3s-override.conf.j2` holding `{# reviewed #}ExecStart=/usr/local/bin/k3s server --node-external-ip=...` plus a task deploying it to `/etc/systemd/system/k3s.service.d/` passes; Jinja renders the ExecStart line. **Fix:** strip Jinja comments with the lexer before the line scan; add `k3s.service.d` to the drop-in rule. |
| T4-5 | Medium | `JINJA_CONCAT` knows only `~`. `K3S_NAME` needs a character after `K3S_`, so `K3S_{{ 'NODE_EXTERNAL_IP' }}=...` written to `k3s.service.env` passes. `Exec{{ 'Start' }}=` and `{{ '--node-' + 'external-ip' }}` pass. **Fix:** fail on any `{{` or `{%` inside a line that also names `K3S_`, `Exec`, `Environment` or `--`. |
| T4-6 | Medium (tests) | Of the reviewer's 50 new mutants, 46 were killed and 4 survived. Real gap: an unreviewed expression inside `{% if %}` is not tested (R42). Low-impact gap: SAFE_VALUE allowing a leading quote (R02). Equivalent or near-equivalent: dropping `ansible_ssh_host` and `ansible_default_ipv4` from the key walk (R48, the line regex covers simple keys), whitespace-only value (R50). |
| T4-7 | Medium (honesty) | The CODEOWNERS entries enforce nothing: `gh api .../branches/main/protection/required_pull_request_reviews` shows `require_code_owner_reviews: false` and `required_approving_review_count: 0` (VERIFIED by the reviewer). The plan and the T3-6 fix present CODEOWNERS as a control without saying so, so a PR can widen `ALLOWED_EXPRESSIONS` or `SAFE_VALUE` with no review. |
| T4-8 | Low | `JINJA_HEADER` misses `jinja2_native: true` (configparser accepts `:`); the plan header still says "Plan revision `5`" and "APPROVED (revision 5)" while the body is revision 6; the builder's reason for retiring `expr: tab and newline kept` is imprecise (`strip` stops at an inner newline; the mutant matters only for invalid Jinja, so it is effectively equivalent). The other three retired mutants are equivalent. |

## Claims checked

330 tests pass (242 + 71 + 10 + 7). Test and mutant counts match the record. `static` and the lint pass on the real tree with no new false positive. CI at the head: "Fast validations" and "PR governance contract" pass (the first run was cancelled by a PR-body edit and re-run). Maturity stays Coded/`unit`; labels are used correctly. The plan's rule 9, rule 10 and check 12-14 text matches the code, except that check 14 says a `jinja2_*` setting fails and the colon form passes (T4-8). The residual-risk rows omit T4-1 to T4-5.

## What this review does not prove

The live cluster; that k3s honours the rendered keys or drop-ins (ASSUMED; only Ansible-side behaviour was VERIFIED, on ansible-core 2.20.1); symlinked directories (`rglob` does not follow them), LFS and submodules; that no other bypass exists (the lists are a sample); and independence from the original D1 author model.

## Reviewer's recommended next step

The builder fixes T4-1 to T4-4 on #577. The reviewer prefers a CI render-and-parse of both templates with the pinned ansible-core plus a reviewed list of writers to the k3s paths. A reviewer of a different model family then re-runs the attacks above. (Attack harnesses are in the session scratchpad `attacks\`, `render\` and `mutants_reviewer.py`; they are not committed.)
