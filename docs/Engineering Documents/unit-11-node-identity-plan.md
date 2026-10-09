# Unit 11 — Node Identity and Addressing (No Cloud Controller) — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` (revision 7, awaiting owner approval; revision 5 was the last approved revision) |
| Plan ID | `VERIDEX-UNIT-11-NODE-IDENTITY` |
| Plan revision | `7` (revision 1: PR #571 commit `da6d674`; revision 6: PR #577 commit `7a8d91f`) |
| Standard version | `VERIDEX-PLAN-STANDARD` `2.0.1` |
| Owner | Platform/SRE |
| Approver | Repository owner — approved revision 2 in session 2026-10-08 ("approve rev 2"). Authorizes building D1 and D2 only; D3 and D4 need separate go-ahead. Revision 3 approved in session 2026-10-08 ("approve plan revision 3") with the same authorization scope. Revision 4 approved in session 2026-10-08 ("approve fixes and plan rev 4"): authorizes fixing the Tier 2 findings in D1 and D2, writing revision 4, and a Tier 2 re-review; it does not authorize D3 or D4. Revision 5 approved in session 2026-10-08 ("approve fixes and plan rev 5"): authorizes fixing the re-review findings T2R-1 to T2R-9 in D1 and D2 and writing revision 5; it does not authorize D3 or D4. Revision 6: the owner instructed in session 2026-10-09 "fix T3-1 to T3-6 on the #577 branch"; that authorized those fixes only, and revision 6 was never approved. Revision 7: the owner instructed in session 2026-10-09 "i authorize the rewrite of the plan using context 7" after the review `docs/evidence/unit-11/tier2-review-577-head-7a8d91f-2026-10-09.md`. That authorizes writing this revision only. Building D6 to D10, changing the k3s or verify-cluster roles, and any run against the cluster each need separate owner approval |
| Created | 2026-10-08 |
| Last revised | 2026-10-09 (revision 7, from the review of PR 577 head `7a8d91f` (T4-1 to T4-8, reviewer `claude-opus-5-5`, verified from its transcript), which showed that a checker reading Ansible source text cannot cover every way Ansible sets a variable or writes a k3s file. Revision 7 keeps D1 static as a drift guard, freezes its rule set, and moves the node identity control to what is actually rendered and run: a rendered-config checker (D6), a CI render of both templates for every inventory host with the pinned ansible-core (D7), deploy-time assertions in the k3s roles on the rendered file, the effective k3s unit and the node object (D8), and the same outcome check in `verify-cluster` (D9), rolled out in check mode first (D10). New owner decision OD-6 (code-owner review is not enforced, T4-7). Facts from Context7 are labelled `DOCUMENTED`. Revision 6, from `docs/evidence/unit-11/tier3-review-577-2026-10-09.md` (T3-1 to T3-6): reviewed template expressions and variable values, `jinja2:` header ban, decoded-text checks 12 and 13, lint scans every tracked file with a 20-character reason, re-anchored mutants. Revision 5, from `docs/evidence/unit-11/tier2-rereview-d1-d2-2026-10-08.md`: check 12 allowlist, Jinja lexer, key walk, live-mode output hardening. Revision 4, from `docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md`: checks 12–14, output redaction, lint rule 9 fixes, committed mutation runners, OD-5. Revision 3: check 4 reuses `scripts/validate-inventory.py`; target UID check; drop-in rule. Revision 2: units 1–2 closed; OD-3 withdrawn; OD-4 and EG7 linked to unit 1 finding 2) |
| Target | netcup production cluster, `kube-system` namespace UID recorded in `verify_cluster_expected_kube_system_uid` (`ansible/inventory/production/group_vars/all.yml`); five inventory hosts in `ansible/inventory/production/hosts.yml` |
| Governing decisions | `docs/Engineering Documents/sequential-service-build-plan-v2.md` (IS-1, deliverable D2, EG2; ledger O42); `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (position 3); `docs/evidence/gate-ledger.md`; `.claude/CLAUDE.md` Sections 2, 5, 12 |
| Parent plan/register | `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (Unit register, unit 11) |
| Supersedes | None. Earlier revisions of this file are in Git history (revision 6 at `7a8d91f`). Historical source: `docs/Engineering Documents/archive/sequential-service-build-plan.md` unit 11 (line 79); historical evidence `docs/evidence/gates/gate-04/closure.md` and `docs/evidence/gates/gate-05/closure.md` stay unchanged |

Planner role: planning agent. Provenance: Claude Code (Opus 5.5). This plan
authorizes nothing. D3 is a read-only live run and needs the owner's go-ahead.
D4 is a destructive drill (CLAUDE.md Section 12) and needs its own explicit
authorization. D8 and D10 change and run the k3s roles, which CLAUDE.md
Section 12 lists as high risk, and need explicit authorization.

Independence note for EG6: the T3 and T4 reviews ran on `claude-opus-5-5`, and
this revision was written on the same model. The original D1 commit `b78034a`
is Opus 5.5 and the revision 4–6 fixes are Sonnet 5.5. A review that can satisfy
EG6 for D6–D9 must therefore use a model that wrote none of the code it reviews,
verified from its transcript, or a different harness (Section 13).

# Phase NI-1 — Node identity and addressing without a cloud controller

## 1. Objective

Prove, at one tested revision and target, that the cluster works with no cloud
controller manager:

- no node carries the `node.cloudprovider.kubernetes.io/uninitialized` taint,
  and nothing ever needs to clear it;
- every node's name and address come only from the Ansible address register,
  and the repository holds no node or VIP address outside it;
- a change that would give a node a different identity is stopped where it
  takes effect: in the config k3s will read, in the unit that starts k3s, and
  in the node object the API reports; and
- the kube-vip API VIP moves to another control-plane node when its holder is
  hard powered off, and the cluster returns to full redundancy.

Observable outcome: CI renders both k3s templates for every inventory host and
fails on any identity drift; the k3s roles refuse to finish when the rendered
config, the effective k3s unit or the node object disagrees with the register;
a read-only checker passes on the live cluster and fails on every planted fault;
a CI lint rejects any vLAN host address outside the register; a dated failover
drill shows the API back through the VIP within the approved threshold.

## 2. Preconditions and Dependencies

- Units 1–2 (IS-1 D1) are the only earlier units in the sequence. Both are
  closed: unit 1 on 2026-10-06 (`docs/evidence/unit-1/closure.md`, capture
  `20261006T125353Z/`, target UID equal to the register value) and unit 2
  (`docs/evidence/unit-2/closure.md`). `VERIFIED` in Git on `origin/main`.
  The unit 1 capture is evidence of its 2026-10-06 window, not of this unit's
  run: D3 re-checks the target UID itself.
- Unit 1 closure finding 2 assigns kube-vip's tag-only image pin to this unit.
  This plan keeps the pin as owner decision OD-4, and EG7 cannot pass until the
  pin is made or the owner records a dated deferral.
- No netcup cloud controller manager exists. k3s runs with
  `disable-cloud-controller: true` and without the external cloud-provider
  setting. `VERIFIED` in `ansible/roles/k3s-server/templates/config.yaml.j2`
  and `ansible/roles/k3s-agent/templates/config.yaml.j2` (comment only on the
  agent; no such key is set).
- Node name and address come from inventory: both templates set
  `node-name: {{ inventory_hostname }}` and `node-ip: {{ private_ip }}`; the
  server also sets `advertise-address: {{ private_ip }}`. `VERIFIED`.
- The address register is `ansible/inventory/production/group_vars/all.yml`
  (node block, `/16` prefix and the VIP) plus `private_ip` per host in
  `ansible/inventory/production/hosts.yml`. `VERIFIED`.
- kube-vip runs as the `kube-vip-ds` DaemonSet written by Ansible into the k3s
  auto-deploy manifest directory (`ansible/roles/kubevip`), image tag `v1.2.3`,
  ARP mode, leader election on lease `plndr-cp-lock`. `VERIFIED`.
- The k3s roles already contain part of a deploy-time guard. `VERIFIED` in
  `ansible/roles/k3s-server/tasks/main.yml`: the first task asserts the host
  name equals `inventory_hostname` and `private_ip` is set; after `meta:
  flush_handlers` the role reads the node's addresses and asserts `private_ip`
  is among them and `ansible_host` is not. That is a membership test: it misses
  an extra `ExternalIP` other than `ansible_host`, a set `providerID` and the
  uninitialized taint. `ansible/roles/k3s-agent/tasks/main.yml` has the first
  assert but no address check after restart. Both install playbooks run
  `serial: 1` with `any_errors_fatal: true`
  (`ansible/playbooks/install-k3s-servers.yml`, `install-k3s-agents.yml`), so a
  failed assert stops the rollout after one node. `VERIFIED`.
- The k3s roles write: `config.yaml` by `ansible.builtin.template` (server:
  `dest: "{{ k3s_config_file }}"`; agent: `"{{ k3s_agent_config_file }}"`, both
  `/etc/rancher/k3s/config.yaml`), a systemd drop-in
  `/etc/systemd/system/k3s.service.d/override.conf` by `ansible.builtin.copy`,
  and the k3s unit and its environment file through the installer
  (`curl ... | sh -` with `INSTALL_K3S_VERSION`, `INSTALL_K3S_SKIP_START`,
  `K3S_TOKEN`, and `K3S_URL` on agents). `VERIFIED`.
- The pinned controller is `ansible-core==2.21.4`
  (`ansible/requirements-python.txt`). `VERIFIED`.
- k3s configuration precedence, `DOCUMENTED` (Context7 `/k3s-io/docs`,
  `docs/installation/configuration.md` and `docs/upgrades/manual.md`):
  configuration is loaded from `/etc/rancher/k3s/config.yaml` and then from
  `/etc/rancher/k3s/config.yaml.d/*.yaml` in alphabetical order, the last value
  for a key wins and a key ending in `+` appends; CLI arguments take precedence
  over the config file; the path moves with `--config` or `K3S_CONFIG_FILE`;
  the install script writes `INSTALL_K3S_EXEC`, the `K3S_` variables and
  trailing shell arguments into the systemd unit and its environment file
  (usually `/etc/systemd/system/k3s.service.env` or `k3s-agent.service.env`).
  This upgrades the earlier `ASSUMED` residual about installer persistence to
  `DOCUMENTED`; it is not yet checked against the installed hosts.
- Ansible variable precedence, `DOCUMENTED` (Context7
  `/ansible/ansible-documentation`,
  `docs/docsite/rst/playbook_guide/playbooks_variables.rst`): 22 levels, from
  role defaults up to extra vars; registered vars and `set_fact`, role and
  include parameters, task and block vars, `include_vars` and extra vars all
  override inventory. Several of these exist only while a play runs, so no scan
  of repository files can list every source of a variable. This is the root
  cause of findings T3-1 to T3-4 and T4-1 to T4-5.
- `ansible.builtin.template` supports `validate`, a command run on the rendered
  temporary file (`%s`) before it is moved into place; the command runs without
  shell features. `DOCUMENTED` (Context7 `/ansible/ansible` devel
  `lib/ansible/modules/template.py`, which extends the `validate` fragment, and
  the 2.10 template module page). The `validate` command runs on the managed
  host, not the controller. Not yet tried with 2.21.4.
- Review history. D1 and D2 have had four adversarial reviews:
  `tier2-review-d1-d2-2026-10-08.md` (T2-1..14), `tier2-rereview-d1-d2-2026-10-08.md`
  (T2R-1..9), `tier3-review-577-2026-10-09.md` (T3-1..8) and
  `tier2-review-577-head-7a8d91f-2026-10-09.md` (T4-1..8), all under
  `docs/evidence/unit-11/`. Each fixed round exposed new bypasses of the static
  source checks. `VERIFIED` from those records.
- Live, read-only, 2026-10-08T17:35Z: five nodes, each with one `InternalIP`
  equal to its `private_ip`, no `ExternalIP`, empty `providerID`, no
  uninitialized taint, lease holder `veridex-server-2`, `kube-vip-ds` 3/3.
  `VERIFIED` by observation, but **not retained as evidence**, so it proves no
  maturity state.
- Existing read-only automation: `ansible/playbooks/verify-cluster.yml` checks
  node count and Ready (tag `gate4`) and the lease holder and API health
  through the VIP (tag `gate5`). It does not check the taint, node addresses or
  `providerID`. `VERIFIED` in `ansible/roles/verify-cluster/tasks/main.yml`.
- Historical Gate 5 hard power-off drill passed on 2026-09-14 (about 7.45 s
  interruption, no approved threshold). `DOCUMENTED` in
  `docs/evidence/gates/gate-05/closure.md`. Evidence of its own window only.
- Branch protection on `main` requires no approving review and no code-owner
  review (`require_code_owner_reviews: false`,
  `required_approving_review_count: 0`). `VERIFIED` by the T4 reviewer through
  the GitHub API on 2026-10-09; not re-checked by the planner. CODEOWNERS
  entries therefore name owners but enforce nothing (T4-7).

## 3. Scope

In: D1–D10. Out: kube-vip image digest pinning, continuous alerting, any change
to the values k3s or kube-vip is configured with.

### 3.1 In Scope

- D1: the read-only node identity checker's static mode (now a drift guard
  with a frozen rule set) and live mode, its tests, the committed mutation
  runner and the CI step. Remaining D1 work is limited to the small T4 items
  listed in Section 8.4.
- D2: the address-register lint, its allowlist, the three production literals
  removed, the nickname script reading the register first, the committed
  mutation runners, and CODEOWNERS entries.
- D3: one retained, read-only live run of D1 and of `verify-cluster` tags
  `gate4,gate5` against the locked target.
- D4: one owner-performed hard power-off drill of the current VIP holder.
- D5: the closure record and the register update.
- D6: a `rendered` mode in `scripts/check-node-identity.py` that checks one
  rendered k3s config (YAML) for one host: exact reviewed key set, required
  values equal to the expected node name and address, no identity keys in any
  form, no `+`-suffixed keys, and argument lists of reviewed names only.
- D7: a CI job that renders both templates for every inventory host through
  the roles' own template task, with the pinned ansible-core and the real
  inventory, writes the results to a temporary directory on the runner, and
  runs D6 on each. The reviewers' attack inputs become fixtures of this job.
- D8: deploy-time assertions in `roles/k3s-server` and `roles/k3s-agent`:
  (a) before writing, render the config on the controller and run D6 on it;
  (b) after writing and before the restart handler, read back the written
  `config.yaml`, assert that `config.yaml.d` does not exist, read the effective
  k3s unit (`systemctl cat`) and its environment file, and fail on any identity
  flag or `K3S_` name outside the reviewed list; (c) after `flush_handlers`,
  replace the membership test with an exact node check: one `InternalIP` equal
  to `private_ip`, no `ExternalIP`, empty `providerID`, no uninitialized taint.
  The agent role gets the same checks, delegated to the bootstrap server as its
  existing registration wait is.
- D9: the same node outcome check in `roles/verify-cluster` under tag `gate4`,
  for every node, so a read-only `verify-cluster` run proves it without
  converging anything.
- D10: the rollout of D8 to the cluster: a check-mode run (`--check --diff`) of
  both install playbooks that must show no change to `config.yaml`, the unit
  or the drop-in, then a normal run under the existing `serial: 1` and
  `any_errors_fatal: true`, with retained evidence.

### 3.2 Out of Scope

- Pinning the kube-vip image by digest (owner decision OD-4, its own change).
- A continuous alert for the taint or address drift. Needs kube-state-metrics
  (unit 32) and VMAlert (unit 29); recorded in Section 15.
- Any change to the values in the k3s or kube-vip configuration. D8 adds checks
  around the existing tasks; it changes no rendered value.
- New D1 static rules beyond the small T4 items in Section 8.4. After the four
  reviews, static source checks are a drift guard, not the control.
- Enforcing code-owner review in branch protection. That is owner decision OD-6.
- Cilium, CoreDNS, Argo CD and Longhorn: units 7, 10, 3 and 12.
- Reaching the API by name or publishing it: stays private (Gate 4 decision).

### 3.3 Prohibited Shortcuts

- Citing the 2026-09-14 Gate 5 drill or the Gate 4 node listing as current
  Verified evidence.
- Treating the unretained 2026-10-08 observation in Section 2 as evidence.
- Clearing a taint, editing a node or changing `node-ip` by hand (`kubectl
  taint`, `kubectl edit`) to make a check pass. A fault is fixed in Ansible.
- Turning on the external cloud-provider setting or installing any cloud
  controller.
- Allowlisting a production literal instead of reading it from the register.
- A graceful `systemctl stop` presented as the hard power-off in D4.
- The agent powering off a node. Only the owner does that (Gate 5 precedent).
- Presenting D1 static as the node identity control or as a security boundary.
- Skipping the D10 check-mode run, or running D10 without a check-mode diff
  that shows no change to `config.yaml`, the unit and the drop-in.
- Adding `ignore_errors`, `failed_when: false` or a skip tag to a D8 assert to
  get a rollout through. A failing assert is fixed at its cause or the change
  is reverted.
- Writing a second copy of the D6 rules in Ansible `assert` expressions. D8
  calls D6 on the controller so there is one rule set.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| P1 Node identity drift guard (static) | Platform/SRE | Every CI run | k3s templates; files under `ansible/` | Pass/fail report | CI failure | `NEW` (D1) |
| P2 Node identity check (live) | Platform/SRE | Operator run (D3, D4) | `kubectl get namespace kube-system -o json`; `kubectl get nodes -o json`; `hosts.yml`; `group_vars/all.yml` | Pass/fail report, no credentials | Operator; unit stays below Verified | `NEW` (D1) |
| P3 Address-register lint | Platform/SRE | Every CI run | Tracked files; register CIDR; allowlist | Pass/fail | CI failure | `NEW` (D2) |
| P4 kube-vip VIP failover | Platform/SRE (Ansible `roles/kubevip`) | Lease holder loss | Lease `plndr-cp-lock` | New holder announces the VIP | Operator; Section 9 | Unchanged; proved by D4 |
| P5 CI render of the k3s config | Platform/SRE | Every CI run that touches `ansible/`, `scripts/check-node-identity.py` or the job itself | Real inventory; the roles' template task; pinned ansible-core | One rendered config per host and a D6 verdict for each | CI failure | `NEW` (D7) |
| P6 Deploy-time identity guard | Platform/SRE (Ansible `roles/k3s-server`, `roles/k3s-agent`) | Every run of the install playbooks | Rendered config; written config; effective unit and env file; node object | Play continues, or fails before restart (a, b) or after restart on the first node (c) | Operator; rollout stops (`serial: 1`, `any_errors_fatal`) | `NEW` (D8) |
| P7 Read-only identity verification | Platform/SRE (`roles/verify-cluster`) | `verify-cluster.yml --tags gate4` | Node objects; inventory | Pass/fail | Operator | `CHANGED` (D9) |

## 5. Invariants

1. No node carries the `node.cloudprovider.kubernetes.io/uninitialized` taint,
   at any effect, at any time after it joins.
2. The set of node names equals the set of inventory hosts in `k3s_servers` and
   `k3s_agents`, and each node's only `InternalIP` is its inventory
   `private_ip`. No node reports an `ExternalIP` or a `providerID`.
3. Every node and VIP address lives only in the address register. No tracked
   file outside `docs/` holds a vLAN host address unless the allowlist names
   the file, the literal and a reason, and only test fixtures may be listed.
4. Inventory addresses are unique, sit inside the register's node block, and
   the VIP sits inside the register network but outside the node block.
5. Exactly one control-plane node holds the VIP lease, and the API answers
   through the VIP, before and after a holder loss.
6. Every check in this unit is read-only, except that D8 runs inside the k3s
   roles and can stop a play. No check changes the cluster, a host or the
   repository.
7. The effective k3s configuration on every node is exactly what its role
   renders: one `config.yaml` that passes D6 for that host, no
   `config.yaml.d` directory, and no identity flag, `--config`, or `K3S_`
   name outside `K3S_TOKEN`, `K3S_URL`, `INSTALL_K3S_VERSION` and
   `INSTALL_K3S_SKIP_START` in the k3s unit, its drop-ins or its environment
   file.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | A read-only checker's static drift guard passes the repository, its live mode passes correct node JSON, and each fails its planted faults | Code + test | Platform/SRE | `scripts/check-node-identity.py`, `tests/test_check_node_identity.py`, `tests/mutation/run_mutants.py`, `tests/mutation/mutants_check_node_identity.py`, `scripts/requirements-lint.txt`, `.github/workflows/ci.yml` | None | B | M | Test Designer (not the D1 builder) | Baseline pass; one mutation per D1 check in Section 8.4; malformed input, duplicate keys and unreadable files exit 2; the committed mutation run reports no surviving mutant | Coded (verification tooling) | EG1, EG6 | Unit test, mutation output and CI log at merged SHA; `unit` | Revert the PR | Every D1 check has a failing mutation; no survivor; static mode passes from a clean checkout in CI |
| D2 | CI rejects any vLAN host address outside the register, and no production literal remains | Code + test + fix | Platform/SRE | `scripts/lint-address-register.py`, `scripts/address-register-allowlist.txt`, `tests/test_lint_address_register.py`, `tests/test_netcup_set_nicknames.py`, `tests/mutation/mutants_lint_address_register.py`, `tests/mutation/mutants_netcup_set_nicknames.py`, `.github/workflows/ci.yml`, `.github/CODEOWNERS`, the three files in Section 2 | D1 | B | M | Test Designer (not the D2 builder) | Baseline pass; mutations for rules 9–11; stale allowlist entry fails; the nickname script reads the register before any write; no surviving mutant | Coded | EG2, EG6 | Unit test, mutation output and CI log at merged SHA; `unit` | Revert the PR | Lint passes on main with only fixture entries allowlisted; no survivor |
| D3 | The live cluster passes the checker and the VIP checks at the locked target | Evidence | Platform/SRE | `docs/evidence/unit-11/d3-live-<UTC date>.md` | D1 | B | M | Verifier (read-only) | D1 live mode; `verify-cluster.yml --tags gate4,gate5` | Verified (part) | EG3, EG4 | Evidence file; `live_runtime` | Nothing to revert (read-only) | Both runs PASS at a recorded target UID, SHA and UTC window |
| D4 | The API returns through the VIP after a hard power-off of the holder, and identity holds after recovery | Evidence (drill) | Repository owner (power action); Platform/SRE (observation) | `docs/evidence/unit-11/d4-failover-<UTC date>.md` | D1, D3 | A | L | Repository owner (Tier 4) | Sustained VIP probe; new holder; node rejoins; 3 etcd voters; D1 live mode after recovery | Verified | EG5 | Evidence file; `live_runtime` | Power the node back on (Section 14) | Interruption within the OD-2 threshold and every post-recovery check PASS |
| D5 | The unit has a closure record and a correct register row | Closure record | Platform/SRE | `docs/evidence/unit-11/closure-<UTC date>.md`, addendum register | D1–D4, D6–D10 | C | S | Repository owner | Static check against standard Section 10 | Verified (recorded) | EG7 | Closure record; `static` | Append a reopen record; never edit | Every Section 10 field present; register row matches the record |
| D6 | One rendered k3s config can be judged for one host by a single rule set | Code + test | Platform/SRE | `scripts/check-node-identity.py` (`rendered` mode), `tests/test_check_node_identity.py`, `tests/mutation/mutants_check_node_identity.py` | D1 | B | M | Test Designer (not the D6 builder) | Baseline pass on renders of the real templates; one failing case per rule R1–R8 in Section 8.4; every T3 and T4 render result reproduced by the reviewers fails; malformed YAML, duplicate keys, a non-mapping and an unreadable file exit 2; zero surviving mutants | Coded (verification tooling) | EG8, EG6 | Unit test and mutation output at merged SHA; `unit` | Revert the PR | Every rule has a failing case; no survivor |
| D7 | CI renders both templates for every inventory host through the roles' own template task and rejects identity drift | Code + CI + test | Platform/SRE | `ansible/roles/k3s-server/tasks/render-config.yml`, `ansible/roles/k3s-agent/tasks/render-config.yml`, `ansible/playbooks/render-k3s-config.yml`, `scripts/render-k3s-config.sh` (or `.py`), `tests/fixtures/unit-11-render/`, `.github/workflows/ci.yml` | D6 | B | M | Test Designer (not the D7 builder) | Baseline: the real tree renders five configs and all pass; each reviewer attack applied to a temporary copy of the repository (T3-1 to T3-4, T4-1 to T4-5 where they reach a render) makes the job fail; the job needs no network and no host | Coded | EG9, EG6 | CI log at merged SHA; attack fixture results; `integration` | Revert the PR (removes the job and the shared task files) | Real tree passes; every applicable attack fixture fails; runs from a clean checkout with only `ansible/requirements-python.txt` |
| D8 | The k3s roles stop before restart when the rendered or written config or the effective unit is wrong, and stop after restart when the node object is wrong | Ansible role change + test | Platform/SRE | `ansible/roles/k3s-server/tasks/main.yml`, `ansible/roles/k3s-agent/tasks/main.yml`, the render task files from D7, `tests/fixtures/unit-11-render/` | D6, D7 | A | L | Test Designer (not the D8 builder) | Isolated tests on the controller against a temporary root: a clean written config, unit and env file pass; a `lineinfile` edit, an extra drop-in in `config.yaml.d`, an `ExecStart` or env-file `K3S_` addition, and a template task with changed delimiters each fail at (a) or (b); synthetic node JSON for (c) with an `ExternalIP`, a `providerID`, the taint, or a second `InternalIP` each fail | Coded | EG10, EG6 | Test output at merged SHA; `integration` | Revert the PR | Every case fails at the expected step; a clean run changes nothing |
| D9 | `verify-cluster --tags gate4` proves invariants 1 and 2 for every node | Ansible role change + test | Platform/SRE | `ansible/roles/verify-cluster/tasks/main.yml` | D6 | B | M | Test Designer | Synthetic node JSON cases as in D8 (c), run through the same D1 live logic on the controller | Coded | EG11 | Test output at merged SHA; `integration` | Revert the PR | Each fault fails the tag; a clean list passes |
| D10 | D8 is live on every node without changing the k3s configuration | Rollout + evidence | Repository owner (authorization); Platform/SRE (run) | `docs/evidence/unit-11/d10-rollout-<UTC date>.md` | D8, D9, D3 | A | L | Repository owner (Tier 4) | Check-mode diff of both install playbooks shows no change to `config.yaml`, the unit or the drop-in on any node; then the normal run passes on every node; then D3 is repeated | Verified (part) | EG12 | Evidence file; `live_runtime` | Revert D8 and re-run the playbooks in check mode to confirm no drift (Section 14) | Check-mode diff empty for those files; normal run PASS on all five nodes; D3 repeat PASS |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan, the archived unit 11 text and the IS-1 D2 row. Behavior, invariants
and acceptance criteria are in Sections 5, 8 and 13.

### 7.2 Coded

`VERIFIED` present: the k3s server and agent templates (C1, C2), the address
register (C2) and `roles/kubevip` (C3). C4 is not yet coded: the roles contain
only the partial checks described in Section 2.

### 7.3 Declared

`N/A` for all four capabilities. Ansible owns host configuration, k3s
bootstrap, kube-vip and the deploy-time guard (CLAUDE.md Section 5). The
alternative mechanism is Ansible convergence plus CI (P1, P3, P5).

### 7.4 Reconciled

`N/A` for the same reason: no Argo CD `Application` owns these resources. The
alternative is the target identity check that `verify-cluster` runs before any
other read, plus D1 live mode.

### 7.5 Running

C1, C2 and C4: `N/A`. C1 and C2 are node properties, not workloads; C4 runs
inside a playbook, not as a workload. D3 and D10 observe them directly. C3:
applicable for the `kube-vip-ds` DaemonSet (desired = ready = 3). The
EndpointSlice part is `N/A`: there is no Service; the VIP is announced by ARP
and proved by API health through the VIP (EG4).

### 7.6 Verified

C1 and C2 by EG3 and, after a reboot, EG5. C3 by EG4 and EG5. C4 by EG10 and
EG12. Nothing is Verified today.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| C1 No-CCM node initialization (no uninitialized taint) | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | k3s templates at `origin/main`; EG3, EG5 pending |
| C2 Node names and addresses only from the register | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | Templates, `hosts.yml`, `all.yml`; EG2, EG3 pending |
| C3 kube-vip API VIP and failover | Yes | Yes | N/A | N/A | No | No | `Verified` | `Coded` | `roles/kubevip`; EG4, EG5 pending |
| C4 Deploy-time node identity guard in the k3s roles | Yes | No | N/A | N/A | N/A | No | `Verified` | `Specified` | This plan; D8, EG10, EG12 pending |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- Ansible owns every part of this unit (CLAUDE.md Section 5). A fault found by
  any check is fixed in the inventory or the role and converged, never patched
  on a node.
- Why no cloud controller: netcup has none. With the external cloud-provider
  setting, kubelet adds the uninitialized taint and waits for a controller that
  never comes, so nothing schedules. k3s's built-in controller is also
  disabled, so `providerID` stays empty; that empty value is the live sign that
  no controller ran.
- Why revision 7 changes the control. Ansible resolves a template variable from
  22 precedence levels, several of which exist only during a run (Section 2),
  and k3s merges `config.yaml`, its drop-in directory, CLI arguments and the
  installer's environment file. A checker that reads repository text has to
  predict all of that, and four reviews each found a new gap. Revision 7 checks
  the three places where the result is concrete:
  1. **The rendered config** (D6 rules). In CI, D7 renders every host through
     the roles' own template task with the pinned ansible-core and the real
     inventory, so variable precedence and template options are Ansible's own.
     At deploy time, D8 (a) renders on the controller before the write.
  2. **The effective k3s start-up on the host** (D8 b). After the template and
     copy tasks and before the restart handler, the role reads back the
     written `config.yaml`, requires that `config.yaml.d` does not exist, and
     reads `systemctl cat k3s` (or `k3s-agent`) and the unit's environment
     file. Any writer, from any task, is caught here, including
     `lineinfile` and `copy` (T4-1), changed template delimiters (T4-3) and
     override units built from comments or Jinja (T4-4, T4-5).
  3. **The node object** (D8 c, D9, D1 live). After `flush_handlers`, the role
     checks the node as the API reports it. This is the outcome every bypass
     must change to matter, so it catches what 1 and 2 miss.
  D1 static stays as a cheap drift guard that fails early in CI, with its rule
  set frozen. It is not the control.
- One rule set. D6 is a mode of the existing checker. D7 runs it in CI; D8 runs
  it on the controller with `delegate_to: localhost` (the operator runs Ansible
  from a checkout of this repository, so the script is present), passing the
  rendered or read-back content on standard input. D1 live mode, D8 (c) and D9
  share one node-check function. The checker needs PyYAML and Jinja2 on the
  controller; ansible-core itself depends on both (`ASSUMED`; D8 pins and
  checks them through `ansible/requirements-python.txt`).
- `validate:` on the template task was considered. It runs on the managed host
  (`DOCUMENTED`), so it would need the checker and PyYAML on every node.
  Rejected in favour of the controller-side render plus the read-back in (b),
  which together cover the same write without a host dependency.
- How D8 (a) renders: the role runs its own `render-config.yml` a second time
  with `delegate_to: localhost` into a private temporary directory on the
  controller (mode `0700`, removed in an `always:` block), exactly as D7 does
  in CI, then runs D6 on the result. This uses the same task, options and
  variables as the real write, including any run-time values.
- Order inside each role (server and agent): existing identity assert → D8 (a)
  render and check → template task → other copies → installer task (it writes
  the unit and its environment file) → D8 (b) read-back and unit check →
  systemd reload and start → `flush_handlers` (restart) → D8 (c) node check →
  the existing waits and checks. `systemctl cat` prints the unit files on disk
  even before a reload (`ASSUMED`; confirmed in D8's tests on a host with
  systemd, or replaced by reading the unit files directly).
- `is_first_server` is set by `set_fact` inside the roles today. It moves into
  `render-config.yml` so that D7, D8 (a) and the real write compute it the same
  way; it may not be set anywhere else.
- Check mode: D8's read-only commands (`slurp`, `stat`, `systemctl cat`, the
  `kubectl get` and the controller-side checker) set `check_mode: false` so
  that the D10 check-mode run executes them. They change nothing. (a) and (b) run before the restart
  handler, so a bad config written to disk is never started by this play.
  Because `any_errors_fatal: true` with `serial: 1`, a failure stops the whole
  rollout at the first node. A bad file left on disk is still read on the next
  k3s restart or reboot; Section 9 covers that.
- D7 shares the template task with production. Each role gets a task file
  `render-config.yml` that holds the one `ansible.builtin.template` task for
  `config.yaml`, with `dest` taken from a variable. The role's `main.yml`
  includes it with the real destination; the D7 playbook includes the same file
  with `delegate_to: localhost` and a temporary destination. A change to the
  template task's options therefore reaches CI. A change that stops `main.yml`
  from using the shared file is caught by D8 (b) at deploy time and by a D1
  static rule (Section 8.4).
- Rejected: adding a cloud controller stub to clear the taint (it hides the
  fault this unit catches); a GitOps-managed kube-vip (moves a bootstrap
  dependency of Argo CD under Argo CD); more static source rules as the control
  (four reviews show it does not converge).

### 8.2 State and Data Model

No durable state. D1 and D6 read files and standard input; D7 writes rendered
configs only to a temporary directory on the CI runner and deletes it; D8 reads
files on the host (`slurp`, `stat`, `systemctl cat`) and writes nothing beyond
what the role already writes. D2's allowlist has one entry per line:
`path<TAB>literal<TAB>reason`.

### 8.3 API and Event Contracts

- `check-node-identity.py static`;
  `check-node-identity.py live --kube-system <json> --nodes <json>`; and
  (new, D6) `check-node-identity.py rendered --role server|agent --node-name
  <name> --node-ip <address> [--file <path> | -]`, which reads one rendered
  config from a file or standard input. D8 (b) uses the same mode for the
  read-back file and adds `--unit -` for the `systemctl cat` text plus the
  environment file.
- Exit codes for every mode: 0 pass, 1 one or more checks failed, 2 unreadable
  or malformed input. Output: one `FAIL:` line per finding, then a one-line
  summary. Node names and addresses are printed with `repr()` and shortened;
  addresses outside the register network print as `<outside register
  network>`; `ansible_host` is never printed.
- D7 playbook: `ansible-playbook -i inventory/production/hosts.yml
  playbooks/render-k3s-config.yml -e render_dir=<tmp>` run with
  `ANSIBLE_CONFIG` set to the repository `ansible.cfg`, `connection: local`,
  no fact gathering from hosts, and no network. It writes
  `<render_dir>/<inventory_hostname>.yaml` per host.
- `lint-address-register.py` is unchanged: no arguments, scans `git ls-files`,
  exits 0 or 1.

### 8.4 Transactions, Idempotency, and Ordering

D1 static checks (drift guard, frozen; each with a mutation test): checks 1–3
and 12–14 as built at revision 6 (`7a8d91f`), described in
`docs/evidence/unit-11/d1-d2-revision6-hardening-2026-10-09.md`. Revision 7
adds only these items and then freezes the rule set:

- T4-8: `JINJA_HEADER` also matches the `jinja2_*: value` colon form.
- T4-6: a test for an unreviewed expression inside `{% if %}` (R42) and for a
  leading quote in a value (R02).
- New rule 15: each k3s role's `main.yml` includes `render-config.yml` and
  contains no other task whose `dest`, `path` or `src` names
  `k3s_config_file`, `k3s_agent_config_file`, `/etc/rancher/k3s/` or a
  `k3s*.service*` path, except the reviewed tasks (the drop-in `override.conf`
  copy and the directory tasks). Any other file under `ansible/` that names
  those paths fails. This is a drift signal; D8 (b) is the control.

Check 4 (inventory) stays in `scripts/validate-inventory.py`.

D1 live checks (each with a mutation test): 5 node set equals inventory; 6 no
uninitialized taint at any effect; 7 exactly one `InternalIP`, equal to
`private_ip`, and no `ExternalIP`; 8 empty or absent `providerID`. D8 (c) and D9
run these same checks.

D6 rendered-config rules (each with a mutation test):

- R1. The text parses as one YAML mapping with no duplicate key; `!`-tags and
  anchors are rejected.
- R2. Top-level keys are exactly a subset of the role's reviewed key list, and
  every required key is present. No key ends in `+` (k3s appends with it).
- R3. `node-name` equals the expected node name; `node-ip` equals the expected
  address; on the server, `advertise-address` equals it too and
  `disable-cloud-controller` is the boolean `true`.
- R4. No key or argument names `node-external-ip`, `hostname-override`,
  `provider-id`, `bind-address`, `cloud-provider`, `with-node-id` or
  `kube-cloud-controller-manager-arg`, in any spelling the YAML loader
  produces.
- R5. Every `*-arg` value is a list of strings, each starting with a reviewed
  argument name followed by `=`.
- R6. Every string value is a single line.
- R7. `server:` on a joining server or agent is `https://` plus a register
  address or the VIP, and the API port; nothing else.
- R8. For `--unit`: the effective unit text (all `ExecStart` lines and every
  drop-in) and the environment file contain no identity flag, no `--config`,
  no `K3S_` name outside the four reviewed names, and no `EnvironmentFile`
  other than the installer's own.

D8 order is fixed (Section 8.1). (a) and (b) are read-only on the host; (c) is
read-only on the API. Reruns give the same result for the same inputs.

D2 lint rules 9–11 are unchanged from revision 6: every tracked file outside
`docs/` and the register, scanned as bytes in two views; network notation only
for `ip_network(strict=True)` with a prefix below 32; allowlist entries need
three tab-separated fields, a test path, a reason of at least 20 characters and
three distinct words, and a literal still present; an unreadable register fails.
D2 also keeps the nickname script reading the register before any write.

### 8.5 Runtime and Capacity Model

D1, D2 and D6 run in seconds in the existing CI job. D7 runs ansible-core
locally for five hosts: `ASSUMED` under one minute, measured in D7. D8 adds a
few controller-side commands and three reads per node to each install run.
D3 makes one `get nodes` call and the existing `verify-cluster` reads. D4
removes one control-plane node for minutes; etcd keeps quorum with two of three
voters (Gate 5 precedent). D10 runs both install playbooks twice (check mode,
then normal) with `serial: 1`.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

| Deliverable | Immutable | Idempotent | Repeatable |
| --- | --- | --- | --- |
| D1 IIR | Library versions pinned in `scripts/requirements-lint.txt`; CI runs at the merged SHA | Read-only | Unit tests, mutation runner and static command from a clean checkout |
| D2 IIR | Standard library only; allowlist versioned | Read-only | Lint and mutation runners from a clean checkout |
| D3 IIR | Evidence append-only, bound to SHA and target UID | Read-only; a rerun gives a new dated file | Commands recorded in full |
| D4 IIR | Append-only evidence | Not idempotent by nature (a power-off). Control: one drill per authorization, owner-performed, stop rule in Section 14 | Gate 5 method recorded |
| D5 IIR | Append-only closure record | Reopen creates a new record | Section 10 field list |
| D6 IIR | Same pins as D1 | Read-only, stdin or file in, verdict out | Unit tests and mutation runner from a clean checkout |
| D7 IIR | ansible-core pinned in `ansible/requirements-python.txt`; inventory and templates versioned | Writes only to a temporary directory it removes | One command from a clean checkout; no network, no host |
| D8 IIR | Role code versioned; the checker runs from the same checkout | Asserts change nothing; a clean run reports no change from the new tasks | The isolated tests run on the controller against a temporary root |
| D9 IIR | Role code versioned | Read-only | `verify-cluster.yml --tags gate4` |
| D10 IIR | Evidence append-only, bound to SHA and target UID | Check mode first; the normal run must report no change to `config.yaml`, the unit or the drop-in | Commands recorded in full |

### 8.7 Agent-Team Loop Charter

Not applicable. This unit uses single-builder execution. Independence comes
from a Test Designer who did not build the deliverable, a Tier 2 reviewer at
EG6 whose model wrote none of the code under review, and the owner performing
D4 and authorizing D10 (Tier 4).

Claims in this plan carry `VERIFIED`, `DOCUMENTED`, `ASSUMED` or `UNKNOWN`
labels where they matter.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A node joins with the uninitialized taint | Node object | D8 (c) stops the rollout; D1 live and D9 FAIL | Platform/SRE | Find the config source in Ansible, fix, converge that node | None yet (Section 15) |
| A node's address differs from the register | Node object, host netplan | D8 (c) stops the rollout; D1 live and D9 FAIL | Platform/SRE | Fix inventory or `roles/common`, converge | None yet |
| A template change or variable value would add or drop an identity key | Git | D7 CI FAIL; D8 (a) stops before the write | PR author | Fix the template or variable | CI |
| Another task writes `config.yaml`, a drop-in, the unit or its env file | File on host | D8 (b) stops before the restart; D1 static rule 15 flags it in CI | Platform/SRE | Remove the writer; converge | Play failure |
| A bad file is left on disk after D8 (a) or (b) fails | `config.yaml` or unit file on that node | k3s is not restarted by this play, but would read the file on its next restart or reboot | Platform/SRE | Revert the cause and re-run the play on that node at once; do not reboot it first | Play failure |
| D8 fails on a correct cluster (false positive) | None | Rollout stops at the first node | Platform/SRE | Fix the rule in D6 with a test; never skip the assert | Play failure |
| A literal address added to code | Git | CI FAIL (D2) | PR author | Read the value from inventory | CI |
| VIP holder lost | Lease | API through VIP pauses briefly | kube-vip | New holder takes the lease | Section 10 |
| VIP does not move | Lease | API unreachable through VIP | Owner + Platform/SRE | Power the node back on; investigate kube-vip | Drill stop rule (Section 14) |
| Powered-off node does not return | etcd 2/3 voters | Cluster runs without redundancy | Owner | netcup console; `maintain-node.yml`; etcd member check | Drill stop rule |
| Wrong cluster targeted | None | D3, D4, D10 FAIL before reads | Verifier | `verify-cluster` UID check runs first | Immediate |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Nodes with uninitialized taint | 0 | D8 (c), D9, D1 live mode | None yet (Section 15) | None |
| Node address drift from register | 0 nodes | D8 (c), D9, D1 live mode | None yet | None |
| Rendered configs failing D6 | 0 of 5 | D7 in CI; D8 (a) at deploy | CI | None |
| Nodes whose effective unit or env file fails R8 | 0 | D8 (b) | Play failure | None |
| API interruption through VIP on holder loss | Owner-set threshold (OD-2) | D4 sustained probe | None | None |
| VIP lease holders | Exactly 1, in `k3s_servers` | `verify-cluster --tags gate5` | None yet | None |

## 11. Security and Privacy

- Authentication and authorization: D1, D2, D6 and D7 hold no credentials. D8
  runs with the privileges the k3s roles already use; it adds reads only. D9
  and D3 use the existing read paths (`verify-cluster` and the default
  read-only kubeconfig). D10 needs the operator's existing install access and
  the owner's authorization.
- Tenant isolation: not applicable; no tenant data is read.
- Network/workload identity: node addresses are the underlay for Cilium and
  etcd. Invariants 2 and 7 stop a node from joining on the public interface.
- Secrets/encryption: the rendered `config.yaml` holds the etcd S3 keys when
  set (`etcd-s3-access-key`, `etcd-s3-secret-key`). D7 renders with those
  values empty (they come from the environment, `lookup('env', ...)`), and
  D6, D7 and D8 never print a value of a key whose name contains `key`,
  `token` or `secret`. D8 passes read-back content to the checker on standard
  input, never on a command line or in a log, and the tasks use `no_log: true`.
  D8 (a) renders with the real deploy-time values, so its controller-side file
  holds those keys: it lives in a private temporary directory (`0700`), is
  never logged, and is removed in an `always:` block even when a check fails.
  A negative test proves the directory is gone after a failing run.
  Evidence files must not contain tokens, keys or kubeconfig contents.
- Data/PII: none. Evidence omits public addresses (`ansible_host`).
- Abuse controls: an allowlist entry needs a reason and a test path (rule 10).
  A rule change in D1 or D6 is a code change. Code-owner review is not
  enforced on `main` (Section 2, OD-6), so today only CI and the plan's
  review gates protect the rules.
- Audit/custody: evidence is append-only under `docs/evidence/unit-11/`.

## 12. Migration and Compatibility

- Current-to-target transition: D1, D2, D6, D7 and D9 add CI or read-only
  checks. D8 adds checks to the k3s roles and moves the `config.yaml` template
  task into `render-config.yml` without changing its options or output. D10
  proves "without changing its output" with a check-mode diff before any real
  run.
- Database evolution: not applicable.
- Mixed-version behavior: during D10 one node at a time runs the new role
  (`serial: 1`); the rendered files are unchanged, so nodes are compatible.
- API/event compatibility: `verify-cluster` keeps its tags; `gate4` gains
  checks.
- Backfill and reconciliation: not applicable.
- Cutover and point of no return: none. D8 is reverted by PR; D4 by powering
  on.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The checker's static drift guard passes the repository and live mode passes correct node JSON, and each fails its planted faults | D1; INV 1, 2, 4 | Coded (tooling) | `python3 -m unittest tests/test_check_node_identity.py`; `python3 tests/mutation/run_mutants.py check_node_identity`; static mode in CI; `scripts/validate-inventory.py` for check 4 | unit | All pass; one failing mutation per check 1–3, 5–8, 12–15, the target guard and output redaction; zero survivors, no invalid and no timed-out mutant; malformed input exits 2. EG1 no longer claims that static mode finds every source of node identity | D1 test and mutation output and CI log at merged SHA | Change to D1, a k3s template or the inventory | `PENDING` |
| EG2 | The lint passes main and fails every planted literal | D2; INV 3 | Coded | `python3 -m unittest tests/test_lint_address_register.py tests/test_netcup_set_nicknames.py`; the two mutation runners; lint in CI | unit | All pass; one failing mutation per rule 9–11 and per review case; zero survivors; no production file allowlisted | D2 test and mutation output and CI log at merged SHA | Change to D2, allowlist or register | `PENDING` |
| EG3 | The live cluster has no uninitialized taint and node identity matches the register | D3; INV 1, 2, 6 | Verified (part) | `kubectl get namespace kube-system -o json` and `kubectl get nodes -o json` into D1 live mode | live_runtime | PASS on checks 5–8 at the locked target UID | D3 evidence file | New SHA of D1, templates or inventory; any node join, rebuild or rename; target change | `PENDING` |
| EG4 | One control-plane node holds the VIP and the API answers through it | D3; INV 5, 6 | Running (C3), Verified (part) | `ansible-playbook playbooks/verify-cluster.yml --tags gate4,gate5` (ANSIBLE_CONFIG set); `kube-vip-ds` ready count | live_runtime | Play PASS; desired = ready = 3 | D3 evidence file | kube-vip version or config change; control-plane node change | `PENDING` |
| EG5 | After a hard power-off of the VIP holder, the API returns through the VIP within the threshold, and identity holds after recovery | D4; INV 1, 2, 5 | Verified | Gate 5 method, then D1 live mode | live_runtime | Interruption within OD-2; new holder in `k3s_servers`; 3 non-learner voters; D1 live PASS | D4 evidence file | kube-vip version, lease timings, control-plane membership or k3s version change | `PENDING` |
| EG6 | An adversarial review of D1, D2, D6, D7, D8 and D9 ends with no open material finding | D1, D2, D6–D9; INV 3, 6, 7 | Coded | Standard Section 9 loop, then a review by a model that wrote none of the code under review (or a different harness), with the model verified from the saved transcript and recorded | unit | Zero open material findings; the reviewer re-runs every T3 and T4 attack against D7 and D8 | Review reports in `docs/evidence/unit-11/` (rows in Section 16) | Any change to D1, D2 or D6–D9 after the latest review | `PENDING` |
| EG7 | The closure record is complete and matches the register | D5 | Verified (recorded) | Compare record to standard Section 10 and 12.1 | static | Every field present; register row matches; OD-4 resolved | D5 closure record | Any reopen | `PENDING` |
| EG8 | The rendered-config checker passes renders of the real templates and fails every rule violation | D6; INV 2, 7 | Coded (tooling) | Unit tests; `python3 tests/mutation/run_mutants.py check_node_identity` | unit | One failing case per rule R1–R8; every T3/T4 render result fails; zero survivors; malformed input exits 2 | Test and mutation output at merged SHA | Change to D6 or a template | `PENDING` |
| EG9 | CI renders all five host configs through the roles' own task with the pinned ansible-core, passes the real tree and fails every applicable reviewer attack | D7; INV 2, 7 | Coded | The D7 job in CI; the attack fixtures | integration | Five renders, five PASS; every applicable T3-1..T3-4 and T4-1..T4-5 fixture FAIL; no network used | CI log at merged SHA | Change to a template, a role's render task, the inventory, D6, D7 or the ansible-core pin | `PENDING` |
| EG10 | The k3s roles stop at the right step for every planted fault and change nothing on a clean run | D8; INV 2, 6, 7 | Coded | Isolated tests on the controller against a temporary root and synthetic node JSON | integration | Each fault fails at (a), (b) or (c) as Section 6 states; a clean run passes with no change reported by the new tasks | Test output at merged SHA | Change to D6, D8 or either k3s role | `PENDING` |
| EG11 | `verify-cluster --tags gate4` fails each node fault and passes a clean node list | D9; INV 1, 2 | Coded | Isolated test with synthetic node JSON | integration | Each fault FAIL; clean PASS | Test output at merged SHA | Change to D1 live logic or D9 | `PENDING` |
| EG12 | D8 is live on every node and the k3s configuration did not change | D10; INV 1, 2, 7 | Verified (C4) | Check-mode `--diff` run of both install playbooks, then the normal run, then D3 again | live_runtime | Check-mode diff shows no change to `config.yaml`, the unit or `override.conf` on any node; normal run PASS on all five nodes; D3 repeat PASS | D10 evidence file | Any change to D8, a k3s role or the inventory; any node join, rebuild or rename | `PENDING` |

Minimum review tier: EG5 and EG12 Tier 4 (the owner performs the power action
and authorizes the rollout); EG6 Tier 2 with the model rule above.

## 14. Rollback

### 14.1 Triggers and Authority

D1, D2, D6, D7 and D9: a false failure that blocks CI or a read-only run; the
owner may revert. D8 and D10: a D8 assert that fails on a correct node (a false
positive), or any change in the check-mode diff; the run stops and the owner
decides between a D6 fix with a test and a revert of D8. D4: stop the drill
when the API through the VIP is down longer than twice the OD-2 threshold,
when a second node goes NotReady, or when etcd drops below two voters.

### 14.2 Application and GitOps Reversal

Every deliverable reverts by PR, including its CI steps and role tasks. After a
D8 revert, run both install playbooks in check mode to confirm the role still
renders the same `config.yaml` and unit (the move into `render-config.yml` is
the only structural change). Nothing in Argo CD is touched.

### 14.3 Database and Data Handling

Not applicable for D1–D3 and D6–D10. D4: if the powered-off node's etcd member
does not rejoin, follow the Gate 4/5 lineage (`roles/k3s-server` voter
assertion, `playbooks/maintain-node.yml`). An etcd snapshot restore is a
separate high-risk operation and is not part of this rollback.

### 14.4 Event, Workflow, and Object Handling

No in-flight work is owned by this unit. If D8 (a) or (b) stops a play after a
file was written, that node keeps running its old configuration until k3s
restarts; Section 9 says to fix the cause and re-run that node before any
reboot. Workloads on a powered-off node are rescheduled as in any node loss.

### 14.5 Rollback Verification

After D4: the node is Ready, 3 non-learner etcd voters, one lease holder,
`healthz` through the VIP is `ok`, and D1 live mode passes. After a D8 revert:
the check-mode diff of both install playbooks is empty for `config.yaml`, the
unit and `override.conf`, and D3 passes. After any other revert: CI is green on
main.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| No continuous alert for the uninitialized taint or address drift; detection only when D1, D8 or D9 runs | Medium | Run D9 before each dependent unit (7, 10, 3, 12) and after any node change | Platform/SRE | Units 29 and 32 | Unit 29 (VMAlert) |
| Code-owner review is not enforced on `main` (T4-7): a PR can widen a reviewed list in D1, D6 or the allowlist with no review | Medium | CI must pass; plan review gates; OD-6 | Repository owner | OD-6 decision | Separate change |
| A file changed on a host outside Ansible (by hand) is seen only at the next D8 run, D9 run or k3s restart outcome | Medium | D9 after any node work; D3 before closure | Platform/SRE | Unit 29 alerting | Unit 29 |
| D7 renders with the values in the repository and with `lookup('env', ...)` values empty; values supplied at run time (`-e`, the environment) are seen only by D8 (a) at deploy | Medium | D8 (a) and (b) check the deploy-time values; the operator sets the environment | Platform/SRE | D10 | NI-1 |
| D1 static is a drift guard with a frozen rule set; its known gaps (T4-2 to T4-5 forms that do not reach a render or a file D8 reads) are accepted because D8 and D9 check the effect | Low | D7, D8, D9 | Platform/SRE | Unit closure | NI-1 |
| k3s merge and installer behaviour is `DOCUMENTED`, not checked on the installed hosts | Low | D8 (b) reads the actual unit, drop-ins and env file on each host | Platform/SRE | D10 | NI-1 |
| kube-vip pinned by tag, not digest (IIR immutability gap) | Medium | Tag `v1.2.3` recorded; `imagePullPolicy: IfNotPresent` | Platform/SRE | OD-4 decision | Separate change |
| No approved API interruption threshold (Gate 5 measured about 7.45 s) | Medium | D4 cannot pass until OD-2 is decided | Repository owner | Before D4 | NI-1 |
| Rule 9 may flag a four-part version string that looks like a vLAN address | Low | Owner exception only, never a blanket allowlist | Platform/SRE | Unit closure | NI-1 |
| D2 matches only dotted IPv4 literals; hex, integer, concatenated, URL-encoded and IPv6 spellings, `docs/` content, and a `test_*` file name anywhere are not covered; a padded reason such as `aaa bbb ccc.........` passes rule 10 | Low | Disclosed; the lint is a drift guard | Platform/SRE | Unit closure | NI-1 |
| D1 static fails closed on harmless text under `ansible/` (T2R-7) | Low | Reword the text or add a reviewed entry with a reason | Platform/SRE | Unit closure | NI-1 |
| The lint raises `UnicodeEncodeError` printing a fullwidth-digit finding on a Windows console (T3-8); it still fails closed | Low | Run in CI or with `PYTHONIOENCODING=utf-8` | Platform/SRE | Unit closure | NI-1 |
| D1 live trusts the operator to pipe real `kubectl` output | Low | Evidence records the full command and target UID; D8 (c) and D9 read the API directly | Platform/SRE | Unit closure | NI-1 |

Open decisions (owner):

- OD-1: run D4 as a hard power-off (recommended) or accept a weaker drill. A
  weaker drill cannot claim EG5.
- OD-2: the API interruption threshold for EG5. Proposal: 30 s. The owner
  decides.
- OD-3: withdrawn in revision 2.
- OD-4: pin kube-vip by digest now (separate high-risk change) or record a
  dated deferral.
- OD-5: a Test Designer pass for D1, D2 and D6–D9, or a scoped owner waiver.
  EG1, EG2 and EG8–EG11 cannot pass before one of the two.
- OD-6 (new): enable code-owner review on `main` for the paths in
  `.github/CODEOWNERS`, or record that CI and the plan's review gates are the
  accepted control for changes to the reviewed lists.
- OD-7 (new): merge #577 now as D1 and D2 in their drift-guard form (with the
  T4-6 and T4-8 items and rule 15 added and this revision's labels), with D6–D10
  in follow-up PRs; or hold #577 until D6 and D7 are built.

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CI log for D1 | D1 / EG1 | 7 | unit | Pending | N/A | N/A | Pending | CI | Section 13 EG1 | GitHub run ID | GitHub retention | Pending | No live proof |
| CI log for D2 | D2 / EG2 | 7 | unit | Pending | N/A | N/A | Pending | CI | Section 13 EG2 | GitHub run ID | GitHub retention | Pending | No live proof |
| `docs/evidence/unit-11/d1-d2-revision6-hardening-2026-10-09.md` | D1, D2 / EG1, EG2 | 6 | unit | `7a8d91f` | N/A | N/A | 2026-10-09 | Builder (Sonnet 5.5), Tier 0 | Recorded in the file | Git blob | Permanent | Builder evidence: 403/403, 84/84, 19/19 mutants killed | Tier 0; superseded in part by the T4 review |
| `docs/evidence/unit-11/d3-live-<UTC date>.md` | D3 / EG3, EG4 | 7 | live_runtime | Pending | kube-vip tag `v1.2.3` (digest UNKNOWN) | Pending (UID check) | Pending | Verifier | Section 13 EG3, EG4 | Git blob | Permanent | Pending | Window only |
| `docs/evidence/unit-11/d4-failover-<UTC date>.md` | D4 / EG5 | 7 | live_runtime | Pending | As above | Pending | Pending | Owner + Verifier | Section 13 EG5 | Git blob | Permanent | Pending | One holder, one drill |
| CI log and fixture results for D6 and D7 | D6, D7 / EG8, EG9 | 7 | unit, integration | Pending | N/A | N/A | Pending | CI | Section 13 EG8, EG9 | GitHub run ID | GitHub retention | Pending | Renders with repository values only |
| Test output for D8 and D9 | D8, D9 / EG10, EG11 | 7 | integration | Pending | N/A | N/A | Pending | CI or builder | Section 13 EG10, EG11 | GitHub run ID or Git blob | Permanent | Pending | No live proof |
| `docs/evidence/unit-11/d10-rollout-<UTC date>.md` | D10 / EG12 | 7 | live_runtime | Pending | N/A | Pending (UID check) | Pending | Operator + Verifier | Section 13 EG12 | Git blob | Permanent | Pending | One rollout window |
| `docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md` | D1, D2 / EG6 | 3 | unit | `b78034a8`, `b1aa1827` | N/A | N/A | 2026-10-08 about 20:22–20:38 | Separate-context reviewer, model unverified | Standard Section 9 | Git blob | Permanent | `PARTIAL` (MERGE AFTER FIXES) | Invalidated by later fixes |
| `docs/evidence/unit-11/tier2-rereview-d1-d2-2026-10-08.md` | D1, D2 / EG6 | 4 | unit | `9d0ffdb4`, `6e2fb166` | N/A | N/A | 2026-10-08 about 22:20–23:08 | Reviewer on `claude-sonnet-5-5`, Tier 1 | Standard Section 9 | Git blob | Permanent | `PARTIAL` (MERGE AFTER FIXES) | Same model as the builder; invalidated by later fixes |
| `docs/evidence/unit-11/tier3-review-577-2026-10-09.md` | D1, D2 / EG6 | 5 | unit | `fb2fc9a` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (verified from transcript) | Standard Section 9 | Git blob | Permanent | `FAIL` (DO NOT MERGE, T3-1..T3-8) | Shares a model with the original D1 commit; invalidated by revision 6 |
| `docs/evidence/unit-11/tier2-review-577-head-7a8d91f-2026-10-09.md` | D1, D2 / EG6 | 6 | unit | `7a8d91f` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (117 messages, verified from transcript) | Standard Section 9 | Git blob | Permanent | `FAIL` (DO NOT MERGE, T4-1..T4-8) | Different model from the revision 6 code; same model as the original D1 commit and this plan revision |
| EG6 review report for D1, D2, D6–D9 | D1, D2, D6–D9 / EG6 | 7 | unit | Pending | N/A | N/A | Pending | Reviewer whose model wrote none of the code | Standard Section 9 | Git blob | Permanent | Pending | No review proves correctness |
| `docs/evidence/unit-11/closure-<UTC date>.md` | D5 / EG7 | 7 | static | Pending | N/A | Pending | Pending | Platform/SRE | Section 13 EG7 | Git blob | Permanent | Pending | As stated in the record |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1–EG12 `PENDING`
- Required capability maturity: not met (C1–C3 `Coded`, C4 `Specified`)
- Rollback viability: not yet exercised
- Residual-risk authorization: Pending (owner)
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: none
