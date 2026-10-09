# Unit 11 D1 — builder hardening record (2026-10-08)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 3
  (revision 2 approved by the repository owner 2026-10-08; revision 3 proposed in
  PR #571 with the design changes this build found).
- **Deliverable:** D1, `scripts/check-node-identity.py`,
  `tests/test_check_node_identity.py`, CI step in `.github/workflows/ci.yml`.
- **Role:** builder. Provenance: Claude Code (Opus 5.5). Independence tier 0
  (self-check). This is not the EG6 Tier 2 review, which is still owed.
- **Proof class:** `unit`. Nothing here is live evidence. A read-only smoke run
  of live mode against the cluster passed during the build; it was not retained
  and proves no maturity state (D3 does that, with the owner's go-ahead).
- **Loop cap:** risk tier B, 3 builder iterations (standard Section 14).

## Iterations

| # | Finding | Path | Fix | Attack | Result | Remaining |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | A top-level `node-external-ip:` key passed: any key named after itself was exempt from the identity-override rule | `check_template` | Exempt only the role's own required keys | Mutation test `test_check3_node_external_ip` | Fails as intended | — |
| 1 | Plan check 4 duplicated `scripts/validate-inventory.py`, which already runs on every PR | Plan 8.4 | Dropped from D1; plan revision 3 cites the validator | Read validator lines 20–27, 269–310 | Covered | — |
| 1 | `ansible-inventory` would make D1 need Ansible (WSL on the owner's machine, the conditional Ansible CI step) | Plan 8.2, 8.3 | Read `hosts.yml` and `group_vars` with pinned PyYAML; static mode needs neither | Ran from Windows and in the always-on job | Works | — |
| 2 | Inline-comment stripping (`split(" #")`) could hide a setting placed after `#` inside a quoted YAML value | `strip_comments` | Strip only full-line YAML and Jinja comments; trim inline comments from required key values only | `test_hidden_after_hash_inside_quoted_value`; `test_inline_comment_on_required_key_still_passes` | Fails / passes as intended | — |
| 2 | An indented duplicate (`  node-ip: <literal>`) was exempt from the override rule | `check_template` | Exemption only for the column-0 key line | `test_indented_duplicate_key` | Fails | — |
| 2 | A Jinja `include`/`import` could pull identity settings from another file | `check_template` | Reject include/import/from/extends | `test_jinja_include` | Fails | — |
| 2 | k3s merges `/etc/rancher/k3s/config.yaml.d/*.yaml` over the template; a role could bypass every template check | `run_static` | Fail when any file under `ansible/` mentions the drop-in directory | `test_drop_in_directory_under_ansible` (fails, then passes once removed) | As intended | Files outside `ansible/` are not scanned; only Ansible writes host config (CLAUDE.md Section 5) |
| 2 | Live mode could compare nodes from an unidentified cluster | `run_live` | Check the kube-system UID against `verify_cluster_expected_kube_system_uid` first; on mismatch, check no node | `test_wrong_cluster_fails_before_node_checks` | Fails before checks 5–8 | Operator could pass namespace and node files from different clusters (plan Section 15 residual) |
| 3 | Mutation testing of the checker itself: 16 mutants (one per rule, guard and exit path). One survived: the check 6 tests reused the checker's taint constant, so a wrong key went unnoticed | `tests/test_check_node_identity.py` | Tests use the literal key | Re-ran all 16 mutants | 16/16 killed | — |

Iteration 3 found nothing else material. The loop stopped at the cap with no
open material finding.

## Commands and results

- `python3 -m unittest tests/test_check_node_identity.py`: 47 tests, OK.
- `python3 scripts/check-node-identity.py static`: PASS.
- Checker mutation run (scratch script, not committed): 16 mutants, 16 killed.
- `python3 scripts/lint-provider-drift.py`: 0 errors (the external setting
  string is built at runtime in the tests, never written literally).
- `python3 scripts/validate-inventory.py`: valid.
- Clean-checkout run and CI result: recorded in the PR.

## IIR

- **Immutable:** standard library plus PyYAML pinned in
  `scripts/requirements-lint.txt`; CI runs the merged SHA.
- **Idempotent:** the script runs no command, opens no network connection and
  writes nothing (`ReadOnlyTests` enforces it on the source).
- **Repeatable:** the two commands above from a clean checkout; no chat or
  workstation state.

## Correction after the Tier 2 review (plan revision 4, 2026-10-08)

`docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md` (Fable 5.1) found that the record above
overstated the result. The statements "16 of 16 mutants killed", "no new finding" and "tests are
tight" are superseded by this section. The 16-mutant list lived in an uncommitted scratch script, so
the count could not be repeated; the reviewer's own 66 mutants left 18 survivors.

Findings fixed in this revision (builder fixes in response to Tier 2 round 1; each has a test):

| Tier 2 | Fix |
| --- | --- |
| T2-1 | New check 12: no file under `ansible/` may name `INSTALL_K3S_EXEC`, `K3S_NODE_*`, `Environment=K3S_`, the node identity flags or the cloud-provider setting, except through the reviewed allowlist (empty today). Running it on the real tree exposed a false positive in my first pattern (`k3s_node_register_*` Ansible variables matched case-insensitively); environment names are now case-sensitive |
| T2-2 | New check 13: `private_ip`, `inventory_hostname`, `ansible_host` and `ansible_ssh_host` may be defined only in the register files |
| T2-3 | New check 14: each template is parsed as YAML after removing Jinja, with duplicate keys rejected; keys and `*-arg` entries must come from the reviewed lists; no backslash; no required key inside a Jinja block |
| T2-4 | An address outside the register network is printed as `<outside register network>`; the providerID value and UIDs are no longer printed |
| T2-8 | A test for every surviving mutant |
| T2-9 | `tests/mutation/run_mutants.py` and `mutants_check_node_identity.py` are committed: `python3 tests/mutation/run_mutants.py check_node_identity` reports 127 mutants, 127 killed, 0 survived, 0 stale (run on the working tree on top of `8d21eca`) |
| T2-14 | UTF-16 and UTF-8-with-mark input accepted; deep nesting and wrongly shaped input exit 2 |

Tests: 108 in `tests/test_check_node_identity.py`, all passing.

Still open: T2-10 (Test Designer or owner waiver, plan OD-5); a Tier 2 re-review of the fixed code is
required before EG6 can pass; inline comment text such as `# node-name` on a key line is a known false
positive of the line checks (Low, fails closed).
