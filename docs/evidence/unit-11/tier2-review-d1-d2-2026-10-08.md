# Unit 11 D1 and D2 — Tier 2 adversarial review (2026-10-08)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 3. Exit Gate EG6.
- **Reviewer:** Claude Fable 5.1 (`claude-fable-5-1`), Tier 2, separate context, read-only.
  Independent of both builders: D1 was built by Opus 5.5 and D2 by Sonnet 5.5.
- **Reviewed (exact commits):** plan PR #571 head `04898ae4a2b012126d1c7a27c037f4fa87c8b748`;
  D1 PR #572 head `b78034a8831e0f3a0ef26efa93ce20f8bd7e5662`;
  D2 PR #576 head `b1aa182700d00d8b088e75e0b63e0879fb556a0b`.
- **Review window:** 2026-10-08, about 20:22 to 20:38 UTC.
- **Method:** diff and source first, then attacks and mutants on throwaway clones. No repository
  edits, no PR comments, no cluster calls.
- **Proof class:** `unit`. This report is a review record, not live evidence.
- **Saved by:** the builder session, from the reviewer's hand-back. The findings below are the
  reviewer's, condensed; nothing was weakened. The builder's own reproduction is in the next section.

## Verdicts

| Subject | Verdict at the reviewed commit |
| --- | --- |
| #572 D1 | **MERGE AFTER FIXES** (T2-1 and T2-2 High; T2-3 and T2-4 Medium) |
| #576 D2 | **MERGE AFTER FIXES** (T2-5 High; T2-6 and T2-7 Medium) |
| #571 plan | **MERGE** after the text fixes in T2-13 and T2-14 |
| EG6 | **NOT MET.** Material findings are open and evidence claims are overstated (T2-9, T2-10, T2-11) |

Nothing found is Critical.

## Builder reproduction (2026-10-08, D2 head `b1aa182`)

Scratch script, not committed. Result: T2-3 reproduced (an escaped spelling of the external
cloud-provider setting in a quoted kubelet argument passes check 2; a required key inside a false
Jinja block passes). T2-4 reproduced (a public-looking InternalIP is printed back). T2-5 reproduced
(`<host>/24` and `<host>/32` pass the lint). T2-6 reproduced (one invalid byte or one NUL byte hides
a file). T2-1, T2-2 and T2-7 were not independently reproduced by the builder; they rest on the
reviewer's reproduction.

## Findings

| ID | Sev | PR | Where | Finding and fix |
| --- | --- | --- | --- | --- |
| T2-1 | High | #572 | `scripts/check-node-identity.py` `run_static` | Node identity can be set outside the templates and D1 still passes: `INSTALL_K3S_EXEC`, `K3S_NODE_IP`, `K3S_NODE_NAME` in an installer `environment:`, or `Environment=K3S_...` in the `k3s.service.d/override.conf` content that `roles/k3s-server/tasks/main.yml` already writes. k3s flags and environment override `config.yaml`. **Fix:** scan `ansible/` for these tokens (`INSTALL_K3S_EXEC`, `K3S_NODE_*`, `--node-ip`, `--node-name`, `--node-external-ip`, `--hostname-override`, `--kubelet-arg`, `--cloud-provider`, `Environment=K3S_`), allow only the known existing lines with a test, or assert the exact `environment:` key set of the two install tasks. |
| T2-2 | High | #572 | D1 static | `private_ip` or `inventory_hostname` can be redefined above the register and D1 trusts the variable name. Reviewer verified in WSL that play `vars:` beat inventory host vars. A play-level `private_ip: "{{ ansible_host }}"` renders the public address into `node-ip` on every node; D1, `validate-inventory.py` and the address lint all pass. **Fix:** fail on any definition of `private_ip`, `inventory_hostname` or `ansible_host` under `ansible/` outside `inventory/production/{hosts.yml,group_vars/all.yml}` (scan `vars:`, role `defaults/` and `vars/`, `set_fact`, `-e`), or add a pre-flight assert that the rendered `private_ip` equals the raw inventory value. |
| T2-3 | Med | #572 | `check_template` | Textual matching is bypassed by YAML and Jinja forms: `\x2d` and `-` escapes, a double-quoted line continuation, `{{ 'cloud-' ~ 'provider' }}`, `- "{{ extra_kubelet_arg }}"`, `with-node-id: true`, `kube-cloud-controller-manager-arg`, and required keys wrapped in `{% if false %}`. **Fix:** parse instead of regex: strip Jinja control blocks, fail if one encloses a required key, `yaml.safe_load` the result and check decoded keys and values; at minimum fail on any `{% %}` around a required key and on a backslash inside a quoted value in these templates. |
| T2-4 | Med | #572 | `check_nodes` | A wrong InternalIP is printed in full, so a public address reaches evidence files; this contradicts the docstring, plan 8.3, Section 11 and the PR text. **Fix:** print an address only if it is inside `private_network_cidr`, else `<outside register network>`; add a test with a public InternalIP. |
| T2-5 | High | #576 | `IPV4` regex, rule 9 | A host address followed by `/nn` is exempt, so `10.2.1.10/16`, `/24` and `/32` pass; `all.yml` itself says interfaces are configured as `10.2.1.10/16`. **Fix:** exempt `a.b.c.d/nn` only when it parses as `ip_network(strict=True)` with prefix below 32; add tests; update plan rule 9. |
| T2-6 | Med | #576 | `read_text` | One stray byte hides a whole file: one invalid UTF-8 byte, one NUL byte, or UTF-16 without a mark. **Fix:** scan raw bytes with a bytes regex, or decode with `errors="replace"` and treat a file as binary only by extension; handle BOM-less UTF-16. |
| T2-7 | Med | #576 | `scripts/netcup-set-nicknames.py` | `register_vip()` is called after the PATCH calls, so with `--apply` a register line the regex rejects fails after the account is already changed; a malformed value raises an uncaught `AddressValueError`. **Fix:** call it once at the top of `main()` before authentication and any write; use `yaml.safe_load` or convert `ValueError` to `DiscoveryError`. |
| T2-8 | Med | both | tests | Mutants the authors' lists did not cover survive (below); "tests are tight" is overstated. **Fix:** add a test per survivor. |
| T2-9 | Low-Med | both | hardening records | The "16/16" and "19/19" mutant counts come from scratch scripts that are not committed and could not be reproduced (test counts 47 and 35 were reproduced). The reviewer's 66 mutants left 18 survivors. **Fix:** commit the mutation runners and mutant lists, then reword the claims. |
| T2-10 | Low-Med | both | process | The plan names a Test Designer (not the builder) as gate-test owner for D1 and D2; the records show builder-only Tier 0 tests. **Fix:** record a Test Designer pass or an owner waiver before EG1 and EG2 are called met. |
| T2-11 | Low | both | PR text | #572 says "output never contains a public address" (false, T2-4); #576 says the lint fails on any dotted literal in any tracked file (false, T2-5 and T2-6); the D2 residual list omits the host-with-prefix hole. |
| T2-12 | Low | #576 | misc | Not detected: `host.10.2.1.10` (dot-prefixed), `.` JSON-escaped form, leading-zero octets. `test_*` file names are allowlistable anywhere (disclosed). A reason like `a b c` passes the three-word rule. `docs/` is excluded for every file type, including a tracked `.sh`. `CODEOWNERS` does not cover the lint, the allowlist or the checker. **Fix:** add them to CODEOWNERS; optionally tighten the reason rule. |
| T2-13 | Low | #571 | plan text | Plan 8.3 says one line per check with PASS/FAIL, but the code prints only FAIL lines plus a summary. Plan Section 2 cites `all.yml` lines 67-88 for the VIP, which is at line 107. EG2 names `pytest`, but CI uses `unittest`. |
| T2-14 | Low | #572 | D1 live | A UTF-16 file (PowerShell 5.1 redirect) exits 2 with an unhelpful message; deep JSON nesting raises an uncaught `RecursionError` that exits 1. **Fix:** accept `utf-16` in `load_json`; catch `RecursionError` and `AttributeError` and return 2; document the PowerShell redirect. |

## Surviving mutants (reviewer's own list; need tests)

- **D1, 14 survivors:** `bind-address` removed from the override list; `provider-id` removed; `node-name`
  removed; the Jinja include pattern losing `-?`; the include pattern limited to `include`; a multi-line
  Jinja comment without the dot-all flag; `utf-8-sig` to `utf-8`; the dict check in `load_json` removed;
  the cross-group duplicate-host check removed; the empty-group check removed; the Namespace `kind`
  check removed; the empty-UID check removed; `value_of` keeping quotes; the non-dict taint guard removed.
- **D2, 12 survivors:** lookbehind without the dot; `tests/` prefix loosened; the `test_` prefix dropped;
  `_test.py` dropped; reason minimum 3 to 2; `parts != 3` to `< 3`; the non-empty-parts check dropped;
  `docs` prefix without the slash; allowlist matched by path suffix; only the first literal per line
  reported; comment-line indent; read errors caught only for `FileNotFoundError`.

## Held (checked, no finding)

No production hardcoded vLAN literal remains outside the three allowlisted test fixtures. Ansible syntax
passes for the two affected playbooks; the removed `default()` still renders. Both new CI steps run
unconditionally in "Fast validations", PyYAML is installed first, D1 live mode is exercised only by unit
tests, and no Ansible is needed. D1 live mode runs no command or network call and writes nothing. The
kube-system UID guard fails closed. Exit-2 behavior is correct for bad JSON, an empty file, NaN, a non-list
`items`, a Pod item and a single Node object. The allowlist resisted 11 abuse variants. Both PRs claim no
maturity change, and proof class stays `unit`.

## What this review does not prove

The live cluster state; k3s precedence behavior (only Ansible variable precedence was demonstrated, in
WSL); CI results at the merged commit (the reviewer saw the check states, not the logs); symlink, submodule
and LFS handling (reasoned, not tested); kube-vip, D3, D4, D5 and OD-4. With T2-5 and T2-6 open, the D2
lint is a drift guard, not a security boundary.

## Correction: reviewer identity (appended 2026-10-08, after the re-review)

The header above names the reviewer "Claude Fable 5.1, Tier 2". That was copied from the reviewer's own
statement and from the launch request (`model: fable`); the builder did not verify it. When the re-review was launched the same way,
the session transcript showed it ran on `claude-sonnet-5-5`, the builder's model, so the launch override
is not reliable. The first review's transcript could not be read afterwards (its output file is empty),
so its model is **unverified**; the session model had been switched to Sonnet immediately before it was
launched, which makes a same-model run likely. Treat the first review as **Tier 1** (separate context,
model unverified) until proven otherwise. Its findings stand on their own evidence: the builder
reproduced T2-3 to T2-6, and every finding was fixed with a test. It does not count toward EG6.
