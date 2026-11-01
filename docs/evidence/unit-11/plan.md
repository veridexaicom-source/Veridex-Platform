# Unit 11 node identity: short Tier A plan (lean operating guide, Section 2A)

- **Plan:** `VERIDEX-UNIT-11-NODE-IDENTITY`, short plan for pull request 577. Written 2026-10-25 22:15 UTC by the builder session `513bae53-d40d-48fe-9eca-6a26d64a9823` (Claude Opus 5.5).
- **Rule set:** `docs/operating-guide.md` Section 2A (rows O132, O133). It replaces the sixteen-section scaffold for this work. The full design stays in revision 14 of `docs/Engineering Documents/unit-11-node-identity-plan.md` at commit `576ca5d1939a6e0df098b2b09e75c6aee75b290d` (blob `61bd702c8de356d22d24b3fd898efe92bce028b3`). That revision was approved by the owner on 2026-10-09 and keeps its approval (guide Section 3). This pull request leaves the plan file at its `main` text (revision 4), so revision 14 is kept only in Git history.
- **Tier:** A. The change adds or edits governance validators (`scripts/lint-address-register.py`, `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py`), `.github/workflows/ci.yml`, `.github/scripts/classify-ci-changes.sh` and `.github/CODEOWNERS`. All of these are security-controlling paths (`AGENTS.md` Section 14). It is not a Section 12 trigger: nothing changes k3s, Cilium, kube-vip or any host.

## What changes and why

The cluster runs with no cloud controller manager. A node that joins with the external cloud-provider setting, or with an address that is not in the register, stays tainted or joins on the wrong interface. Four code reviews showed that scanning template text cannot cover Ansible's variable precedence or k3s's config merge, so the control checks results instead of text:

| ID | What it is | Files |
| --- | --- | --- |
| D1 | Static drift guard (frozen rules) and live mode for node objects | `scripts/check-node-identity.py` |
| D2 | Lint: no vLAN host address outside the address register; three production literals removed | `scripts/lint-address-register.py`, `scripts/address-register-allowlist.txt`, `scripts/netcup-set-nicknames.py`, two Ansible files |
| D6 | `rendered` and `host` checker modes (rules R1 to R10) | `scripts/check-node-identity.py` |
| D7 | CI renders every host's k3s config with pinned ansible-core 2.21.4 and judges each file; a parity check keeps the render task equal to the real task | `scripts/render-k3s-config.py`, `scripts/check-render-parity.py`, `ansible/playbooks/render-k3s-config.yml`, two `render-config.yml` task files that no role includes |
| D9 | Read-only node and host checks under `verify-cluster --tags gate4` | `ansible/roles/verify-cluster/tasks/node-identity.yml` |
| Linters | Both plan linters exit 2 when given no path (unless `--allow-empty`) | `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py`, CI step |

Left out: D4 (the hard power-off drill, a Section 12 stateful failover that needs its own owner authorization), D5 (closure), the deploy-time guard D8 and D10 (design record `deploy-time-guard-design-record-2026-10-09.md`), kube-vip digest pinning, and continuous alerting. No k3s install role (`roles/k3s-server`, `roles/k3s-agent` `main.yml`) changes.

## Assets, trust boundaries and abuse cases

- **Assets:** the reviewed lists that decide what CI accepts (D1 rules, D6 key and argument lists, `REVIEWED_FIXTURES`, the allowlist); the node token and `etcd-s3-*` values that D9 reads on nodes; the plan linters' pass or fail.
- **Trust boundaries:** pull request author to required CI check; the controller to the nodes (D9, `become`); the checker's input (untrusted YAML, `systemctl show` text, node JSON).
- **Named bypass tests (each already in the suite; the security reviewer re-runs and extends them):**
  1. A template, variable or task that adds an identity key (`node-external-ip`, `cloud-provider`, `provider-id`, `+`-appended keys, a second YAML document, tags, anchors, duplicate keys, UTF-16 or BOM input) passes D6 or D7.
  2. A copy of the render task that differs from the real task (a template option, a block with `vars` or `environment`, play variables, a different `is_first_server`) passes the parity check.
  3. A writer other than the reviewed tasks (`lineinfile`, `copy`, a loop) into a k3s path passes rule 15a.
  4. An extra drop-in, `ExecStart` argument, `K3S_*` name or environment file on a node passes R8.
  5. A failing D9 run prints the node token or an `etcd-s3-*` value at default verbosity.
  6. An address literal spelled to dodge D2, or an allowlist entry with a padded reason or an unreviewed path, passes.
  7. A plan-linter call with no path prints "passed".

## Protected gates touched

| Gate | Assertion | Threshold |
| --- | --- | --- |
| D2 lint (governance) | Every tracked file outside `docs/` and the register is free of vLAN host literals, except reviewed fixtures | Lint passes on the tree; every mutant in `tests/mutation/mutants_lint_address_register.py` killed |
| D1 and D6 checker (governance) | Each rule fails its planted fault and passes the real tree and real renders | Zero surviving mutants in the D1 and D6 specs; malformed input exits 2 |
| D7 parity (governance) | The render task equals the real task except the reviewed options | Parity test passes the tree and fails each planted difference |
| Plan linters (governance) | A run with no path exits 2 | `tests/test_lint_plan_template.py` passes |

Protected-gate independence (guide 2A.4, standard Section 8) is **not met**. The same builder sessions wrote these checks and their tests, which is decision OD-5 below.

## How it is tested

- Static and unit tests: `python -m unittest` for `tests/test_check_node_identity.py`, `tests/test_lint_address_register.py`, `tests/test_netcup_set_nicknames.py`, `tests/test_run_mutants.py`; `pytest tests/test_lint_plan_template.py tests/test_lint_plan_integrity.py`.
- Integration: `tests/test_render_config_parity.py` and `tests/test_verify_node_identity.py` with pinned ansible-core (CI job "k3s render and node identity tests").
- Mutation: `tests/mutation/run_mutants.py` (D1, D6, D2, render, parity, nickname specs) and `tests/mutation/run_yaml_mutants.py` (D9). Results so far are in `d1-d2-revision6-hardening-2026-10-09.md`, `d6-d7-build-2026-10-09.md` and `d9-build-2026-10-09.md`. The full D9 YAML run has not been repeated since its last tests were added.
- Live, read-only, owner-run: `verify-cluster --tags gate4` and `--tags gate5` were clean on 2026-10-10 at unmerged commits `25d819fa` and `6348fab7` (`d3-live-gate4-2026-10-10.md`). These are point-in-time records. They are not Verified evidence of the merged tree.
- Recovery test: not applicable. The change is CI and read-only checks with no stateful component.

## Review (guide 2A.2 and 2A.5)

- **Plan review:** a fresh Reviewer session and a fresh Security Reviewer session, on the same commit of this file. Not yet run.
- **Build review (EG6 of revision 14):** a fresh Reviewer and a fresh Security Reviewer, each a new session that took no part in an earlier review and wrote none of the code, tests, fixes or this plan. The owner chose Claude Sonnet for this review, in the message quoted below. That replaces revision 14's rule that the EG6 reviewer use a model that wrote none of the code. The guide (2A.5) and `AGENTS.md` Agent Roles allow the same model in a fresh session. Earlier passes T2, T2R, T3 and T4 reviewed D1 and D2 only, at older heads. D6, D7 and D9 have had no review.
- Owner message, typed in session `513bae53-d40d-48fe-9eca-6a26d64a9823` on 2026-10-25 (the exact minute was not captured; this record was written at 22:15 UTC): "bring the branch up to date with main, move the plan to standard 7.0.0 and fix the PR text.  make EG6 review  cLaude sonnet give authorization fo this". In the same session, after the builder asked, the owner picked the option "Lean guide 2A (Recommended)" instead of the full 7.0.0 scaffold. That pick was a selected option, not typed text, so this plan treats it as the owner's technical direction only, not as an approval.

## Rollback

Revert the pull request. Every deliverable adds files, CI steps or read-only tasks. D9 is one new task file plus one `import_tasks` line. No k3s role, node or cluster object changes, so there is no live rollback to rehearse. After a revert, CI must be green on `main`.

## Owner decisions and authorizations

- **OD-5 (open):** protected-gate independence. Either a gate-test implementer independent of the builders re-derives the D1, D2, D6 and D7 gate tests, or the owner accepts the gap as a risk (a ledger row, guide Section 4).
- **OD-6 (open):** code-owner review is not enforced on `main`, so the CODEOWNERS lines in this pull request name an owner but enforce nothing. Either enable it (a branch-protection decision) or accept it with a row.
- **Plan approval:** after the plan review, the owner types a message that names this plan and the full SHA of the commit the review confirmed (guide 2A.3).
- **Merge:** the owner alone (Tier A; `.github/` and `scripts/lint-*`).
- **Push with `.github/` changes:** covered by the owner message quoted above for this session.
- **D4 and any further live run:** each needs its own owner authorization. Nothing here grants one.
