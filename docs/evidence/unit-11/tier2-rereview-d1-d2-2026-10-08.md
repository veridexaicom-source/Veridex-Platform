# Unit 11 D1 and D2 — adversarial re-review (2026-10-08)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 4. Exit Gate EG6.
- **Reviewed (exact commits):** plan PR #571 head `dd754290ae13a4156f28664ba67ef18003131157`;
  D1 PR #572 head `9d0ffdb43cbc493740e7ff758331da7ed95509e4`;
  D2 PR #576 head `6e2fb16642d4062ad4ab6e1a9ad6c3c225d1e320`.
- **Window:** 2026-10-08, about 22:20 to 23:08 UTC. Read-only; throwaway clone, deleted afterwards.
- **Proof class:** `unit`.
- **Reviewer independence: Tier 1, NOT Tier 2.** The reviewer ran in a separate context but on
  `claude-sonnet-5-5`, the same model that wrote the fixes. The session transcript shows 90 assistant
  messages from `claude-sonnet-5-5` and none from another model, even though the launch asked for
  `fable`; the override did not take effect. The reviewer's own text says it could not confirm its model.
  This report is therefore a useful independent-context attack record but does **not** satisfy EG6, which
  needs a different model (standard Section 9, Tier 2). The previous report is subject to the same doubt;
  see the correction appended to `tier2-review-d1-d2-2026-10-08.md`.
- **Saved by:** the builder session, condensed from the reviewer's hand-back. Nothing was weakened.
  The builder reproduced T2R-1, T2R-2, T2R-3 and T2R-5 on the D2 head (below).

## Verdicts

| Subject | Verdict at the reviewed commit |
| --- | --- |
| #571 plan | MERGE (text matches what was built) |
| #572 D1 | **MERGE AFTER FIXES** (T2R-1, T2R-2 Medium or higher; T2R-3 Medium) |
| #576 D2 | **MERGE AFTER FIXES** (inherits D1's findings; T2R-8 Low) |
| EG6 | **NOT MET.** Open material findings, and no independent-model review yet |

## What held

Tests re-run in a fresh clone: 108 (D1), 66 (lint), 10 (nicknames), 184 total. The committed runner
reports 127/127, 79/79 and 19/19 mutants killed. D1 static takes 0.16 s and the lint 0.85 s on the real
tree. `lint-provider-drift`, `validate-inventory`, both plan linters and the Ansible syntax checks pass.
CI steps are unconditional in "Fast validations". The removed production literals are gone. Test counts,
mutant counts, "CI green" and the plan text are accurate; no `VERIFIED` label checked was false; no
maturity beyond `Coded`/`unit` is claimed; OD-5 correctly blocks EG1 and EG2.

## Builder reproduction (D2 head `6e2fb16`, 2026-10-08)

| Finding | Result of the builder's run |
| --- | --- |
| T2R-1 | **Reproduced.** A Jinja string literal holding the comment opener makes the checker see a comment where Jinja renders live keys; `check_template` returned no failure for a template that sets a controller-manager argument and `node-external-ip` |
| T2R-2 | **Reproduced.** A required key inside `{% set %}...{% endset %}`, and inside an `{% if false %}` whose `{% endif %}` is hidden in a `{# #}` comment, both pass |
| T2R-3 | **Reproduced.** `K3S_CONFIG_FILE`, `K3S_KUBELET_ARG`, `sh -s - -i <addr>`, an `ExecStart=` line and `EnvironmentFile=` all pass check 12 |
| T2R-5 | **Reproduced.** A node name containing a newline plus `PASS: node identity live` puts a forged `PASS:` line in the failure text |
| T2R-4, T2R-6 to T2R-9 | Not independently reproduced; they rest on the reviewer's runs |

## New findings

| ID | Sev | PR | Finding and fix |
| --- | --- | --- | --- |
| T2R-1 | Med-High | #572 | `strip_comments` and `template_yaml` remove `{#...#}` before expressions, so `{{ ('{#')|replace('{#','') }}` followed later by `{# end #}` hides keys from the text view while Jinja and YAML see them. **Fix:** reject `{#`, `#}`, `{%`, `%}` inside any `{{ }}` expression in these templates; or use the real Jinja lexer (pin `jinja2` in `scripts/requirements-lint.txt`); test this exact input |
| T2R-2 | Med | #572 | `jinja_depth_at` ignores `set`/`endset`, and its tag regex runs over comment and raw text, so a required key can be hidden three ways. The reviewer's mutants removing `macro`, `raw`, `with`, `block`, `filter` or `call` from `BLOCK_OPEN` all survived. **Fix:** fail on any `{%` tag other than `if`/`elif`/`else`/`endif`/`for`/`endfor`; compute depth after removing comments and raw blocks; a test per block type |
| T2R-3 | Med | #572 | Check 12 is a denylist with gaps: `K3S_CONFIG_FILE`, `K3S_KUBELET_ARG`, lowercase names, installer arguments (`-i`, `--advertise-address`, `--bind-address`, `--config`, `-c`, `--disable-cloud-controller=false`, `--with-node-id`, `--kube-cloud-controller-manager-arg`), a split flag, `ExecStart=`, `EnvironmentFile=`, a new `*.service.j2`, folded scalars. The installer persisting `K3S_*` into the service environment is `ASSUMED` (installer script not read). **Fix:** invert to an allowlist: the real tree uses only `K3S_TOKEN`, `K3S_URL`, `INSTALL_K3S_VERSION`, `INSTALL_K3S_SKIP_START`; fail on any other `K3S_*`/`INSTALL_K3S_*` name and on any `ExecStart`, `EnvironmentFile`, `k3s server` or `k3s agent` argument outside a reviewed line list |
| T2R-4 | Low-Med | #572 | Check 13 misses a multi-line flow key, a complex `? private_ip` key, a Jinja-built key, `vars_files`/`include_vars` of a file outside `ansible/`, and `ansible_default_ipv4`. **Fix:** fail on `vars_files`, `include_vars` and `lookup('env'` under `ansible/`; parse YAML keys instead of regexing lines |
| T2R-5 | Low | #572 | A node name or taint effect containing a newline is printed raw (forged `PASS:` line; a 50,000-character name printed in full). Exit code and last line stay FAIL. **Fix:** print names and effects with `repr()`, truncated to 80 characters |
| T2R-6 | Low | #572 | Duplicate JSON keys are accepted (a second `"spec": {}` hid the taint, result PASS); `spec.taints` as a string iterates characters; an unreadable file raises an uncaught `OSError` (exit 1, not 2) and the four `OSError` handlers are untested. **Fix:** `object_pairs_hook` rejecting duplicate keys; type-check `taints`; catch and test read errors |
| T2R-7 | Low | #572 | False positives that fail closed: `private_ip=$(...)` in a shell block, a comment or README under `ansible/` containing `--node-ip`, a new key or `max-pods=150` argument. **Fix:** document in the plan |
| T2R-8 | Low | #576 | A tracked text file with a binary extension (`.bin`, `.exe`, `.so`, `.pdf`, ...) is skipped; the reason `aaa bbb ccc` passes the word rule; any `test_*` name or `tests/` file is allowlistable (disclosed); the reviewer's 39 new lint mutants left 26 survivors (cosmetic or equivalent except an unbounded-read case). **Fix:** tighten and test as the owner decides |
| T2R-9 | Low | #576 | CODEOWNERS does not cover `tests/test_netcup_set_nicknames.py` or `scripts/netcup-set-nicknames.py`, though the D2 record says it covers "their tests"; one mutant is mis-named; the PR line "one failing test per check and per Tier 2 case" is overstated (BLOCK_OPEN members and reviewed-argument lists are unpinned) |

## First-round findings, status

T2-1 partially fixed (class remains open: T2R-3). T2-2 fixed for the original attack, partially for the
class (T2R-4). T2-3 partially fixed (T2R-1, T2R-2). T2-4 fixed. T2-5 fixed (a valid `/31` network is
exempt, disclosed). T2-6 fixed. T2-7 fixed. T2-8 partially fixed. T2-9 fixed. T2-10 accepted as residual
and correctly kept as a blocker. T2-11 partially fixed (T2R-9). T2-12 partially fixed. T2-13 fixed.
T2-14 fixed.

## Mutation results

Committed runner, reviewer's runs: 127/127, 79/79, 19/19 killed, none stale. The reviewer's 86 new
mutants: D1 47 (14 killed, 33 survived, of which 14 cosmetic or equivalent), lint 39 (13 killed, 26
survived). The material D1 survivors are the `BLOCK_OPEN` members, the reviewed-list additions, the
read-error handlers, the `None`-metadata guards and the first-match-only behavior of `scan_ansible`.
Runner notes: it mutates only temp clones of HEAD plus the working-tree overlay; a stale anchor is
reported STALE and exits 1; a timeout counts as killed (safe for finding gaps, but a hanging mutant hides
as a kill); the baseline is run in one clone; a syntax-error mutant counts as killed.

## What this review does not prove

The live cluster; that real k3s honors the assumed precedence (environment and flags over `config.yaml`,
installer persisting `K3S_*`); CI log contents (check states only); symlink, submodule and LFS handling;
that the fixed code has no other bypass (the lists above are a sample); and, per the independence note,
it is not a Tier 2 review.
