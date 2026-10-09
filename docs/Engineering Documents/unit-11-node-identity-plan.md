# Unit 11 — Node Identity and Addressing (No Cloud Controller) — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `APPROVED` (revision 14, by the owner on 2026-10-09: "approve plan revision 14"; revision 14 has had no independent review, because it is a restructure written after the five-iteration hardening loop ended at revision 12, which the owner accepted by approving it) |
| Plan ID | `VERIDEX-UNIT-11-NODE-IDENTITY` |
| Plan revision | `14` (revision 1: PR #571 commit `da6d674`; revision 6: `7a8d91f`; revision 7: `ab68d5e`; revision 8: `52fb639`; revision 9: `2671c7b`; revision 10: `5f13f69`; revision 11: `b72b77d`; revision 12: `ca74a5a`; revision 13: `2e07a3a`) |
| Standard version | `VERIDEX-PLAN-STANDARD` `2.0.1` |
| Owner | Platform/SRE |
| Approver | Repository owner. Revisions 2 to 5 were approved in session 2026-10-08 ("approve rev 2", "approve plan revision 3", "approve fixes and plan rev 4", "approve fixes and plan rev 5"); they authorize building D1 and D2 and fixing review findings in them, not D3 or D4. Revisions 6 to 14 were written on these 2026-10-09 instructions: "fix T3-1 to T3-6 on the #577 branch", "i authorize the rewrite of the plan using context 7", "proceed with the best methodology to ensure all fixes done", and "fix and best as you decide". They authorize plan text and the repository-only fixes listed in Section 3.1 for D1, D2 and the linters; they do not approve any revision after 5. Revision 14 approved in session 2026-10-09 ("approve plan revision 14"): this authorizes building D6, then D7, then D9, one deliverable at a time, and nothing else. It does not authorize a merge, a change to branch protection, a change to a k3s install role, any run against the cluster (D3, D4 and D9's first live observation each need their own go-ahead), or the deferred deploy-time guard |
| Created | 2026-10-08 |
| Last revised | 2026-10-09 (revision 14: the deploy-time guard (D8, D10, capability C4, EG10, EG12, EG13) moves to a successor packet, and this plan keeps D1 to D7 and D9. Why: five hardening iterations changed the guard's mechanics each time, and two found fixes that failed when run on ansible-core 2.21.4, so it is a design hypothesis that needs a disposable systemd host before any role is changed; the full text is kept in `docs/evidence/unit-11/deploy-time-guard-design-record-2026-10-09.md`. D1's rule 15a, the colon form of `jinja2_*` settings (T4-8) and the console-safe output (T3-8) are built; the lint now accepts only exact reviewed fixture paths and a reason that is 20 characters after punctuation is removed; the plan linters refuse a run that names no file. Decisions applied under "fix and best as you decide": OD-10 split, OD-8 build later through the successor packet, OD-7 recommended (Section 15). Review history, revisions 1 to 13: Git history and `docs/evidence/unit-11/`, summarised in `docs/evidence/unit-11/finding-closure-matrix-2026-10-09.md`) |
| Target | netcup production cluster, `kube-system` namespace UID recorded in `verify_cluster_expected_kube_system_uid` (`ansible/inventory/production/group_vars/all.yml`); five inventory hosts in `ansible/inventory/production/hosts.yml` |
| Governing decisions | `docs/Engineering Documents/sequential-service-build-plan-v2.md` (IS-1, deliverable D2, EG2; ledger O42); `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (position 3); `docs/evidence/gate-ledger.md`; `.claude/CLAUDE.md` Sections 2, 5, 12 |
| Parent plan/register | `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (Unit register, unit 11). Unit 11 is recorded `NOT CLOSED` in `docs/evidence/sequential-build/units-3-12-closure-2026-10-08.md` (`VERIFIED`) |
| Supersedes | None. Earlier revisions of this file are in Git history (revision 13 at `2e07a3a`). Historical source: `docs/Engineering Documents/archive/sequential-service-build-plan.md` unit 11 (line 79); historical evidence `docs/evidence/gates/gate-04/closure.md` and `docs/evidence/gates/gate-05/closure.md` stay unchanged |

Planner role: planning agent. Provenance: Claude Code (Sonnet 5.5 for revisions
8 to 14; Opus 5.5 for revision 7). This plan authorizes nothing. D3 is a
read-only live run and needs the owner's go-ahead. D4 is a destructive drill
(CLAUDE.md Section 12) and needs its own explicit authorization. D8 and D10
(the deploy-time guard) are not part of this unit.

Independence note for EG6: Opus 5.5 wrote the original D1 commit `b78034a` and
plan revision 7 and ran the T3 and T4 code reviews and hardening iterations 1
to 5; Sonnet 5.5 wrote the revision 4 to 13 checker and lint fixes, plan
revisions 8 to 14 and the revision 7 plan review. A review that can satisfy EG6
must use a model that wrote none of the code under review, verified from the
saved subagent transcript, whatever the harness (a change of harness alone
does not make a reviewer independent of the model that wrote the code)
(Section 13). A Fable 5.1 reviewer could not be obtained (out of usage
credits, three times), so no such review exists yet.

# Phase NI-1 — Node identity and addressing without a cloud controller

## 1. Objective

Prove, at one tested revision and target, that the cluster works with no cloud
controller manager:

- no node carries the `node.cloudprovider.kubernetes.io/uninitialized` taint,
  and nothing ever needs to clear it;
- every node's name and address come only from the Ansible address register,
  and the repository holds no node or VIP address outside it;
- a change that would give a node a different identity is caught before it is
  merged (CI renders both k3s templates for every host) and on the running
  cluster (a read-only check of the node objects, the written config, the k3s
  unit and its environment files); and
- the kube-vip API VIP moves to another control-plane node when its holder is
  hard powered off, and the cluster returns to full redundancy.

Not in this unit: stopping a bad file before the k3s roles restart k3s on a node.
That deploy-time guard (D8, D10) is deferred to a successor packet. Until it
exists, nothing stops such a file before a restart; D9 finds it afterwards
(Section 15).

Observable outcome: CI renders both k3s templates for every inventory host and
fails on any identity drift; a read-only `verify-cluster` tag checks the node
objects and each host's files on a live cluster; a CI lint rejects any vLAN
host address outside the register; a dated failover drill shows the API back
through the VIP within the approved threshold.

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
- Task layout of the k3s roles, `VERIFIED` by reading
  `ansible/roles/k3s-server/tasks/main.yml` and
  `ansible/roles/k3s-agent/tasks/main.yml` on 2026-10-09: the server role runs
  an identity assert, directories, the audit policy, the resolver file, the
  config template task (`dest: "{{ k3s_config_file }}"`, mode `0600`,
  `notify: restart k3s`), the installer (`curl ... | sh -`), the systemd drop-in
  directory, `override.conf`, `daemon-reload`, start, `meta: flush_handlers`,
  the `/healthz` and registration waits and a node-address membership assert
  (`private_ip` among the node's addresses, `ansible_host` not). The agent role
  has the same assert, a config template, the installer with `K3S_URL`, a
  drop-in, a start without waiting, `flush_handlers` and a registration wait
  delegated to the first server; it has no address check after restart. Both
  install playbooks run `serial: 1` with `any_errors_fatal: true`.
  `is_first_server` is set by `set_fact` in `roles/k3s-server`. D7 and D9 change
  none of these tasks.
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
  Whether the unit also loads `/etc/default/%N` and `/etc/sysconfig/%N` is
  `ASSUMED`; D9 therefore reads every environment file the unit lists.
- Ansible variable precedence, `DOCUMENTED` (Context7
  `/ansible/ansible-documentation`,
  `docs/docsite/rst/playbook_guide/playbooks_variables.rst`): 22 levels, from
  role defaults up to extra vars; registered vars, `set_fact`, role and include
  parameters, task and block vars, `include_vars` and extra vars all override
  inventory. Several exist only while a play runs, so no scan of repository
  files can list every source of a variable. This is the root cause of
  findings T3-1 to T3-4 and T4-1 to T4-5, and why D1 static is a drift guard
  and the control is D7 (the rendered result) and D9 (the running result).
- Ansible behaviour first reported on ansible-core 2.20.1 and re-tested on the
  pinned 2.21.4 by review agents in a lab (`VERIFIED` by a reviewer's run, not
  by the planner; D7 and D9's tests re-prove it): under `--check`, `tempfile` is
  skipped and a delegated `template` does not write its file; `delegate_to` is
  not a valid attribute of `include_role`; `include_role` with `apply:` loads
  role defaults and inventory variables; a bare `include_tasks` of a role's
  file from a playbook does not search the role's `templates/` and loads no
  role defaults, so D7 uses `include_role` with `tasks_from`; `tempfile` and
  `file state=absent` report `changed` on every run unless `changed_when: false`
  is set; on 2.21.4 `no_log: true` hides a task's result body but not the `msg`
  of a failing `assert` or `fail`; at `-vvv` Ansible prints the installer task's
  `K3S_TOKEN=<value>` command line whether or not `no_log` is set.
- Review history. D1 and D2 have had four adversarial code reviews
  (`tier2-review-d1-d2-2026-10-08.md` T2-1..14, `tier2-rereview-d1-d2-2026-10-08.md`
  T2R-1..9, `tier3-review-577-2026-10-09.md` T3-1..8,
  `tier2-review-577-head-7a8d91f-2026-10-09.md` T4-1..8) and the plan has had
  six adversarial reviews (`plan-rev7-review-2026-10-09.md` to
  `plan-rev12-review-iteration5-2026-10-09.md`), all under
  `docs/evidence/unit-11/` and all Tier 1 (the same model family as the
  author or the builder). `VERIFIED` from those records. Each fixed round of the
  static source checks exposed new bypasses.
- Live, read-only, 2026-10-08T17:35Z: five nodes, each with one `InternalIP`
  equal to its `private_ip`, no `ExternalIP`, empty `providerID`, no
  uninitialized taint, lease holder `veridex-server-2`, `kube-vip-ds` 3/3.
  `VERIFIED` by observation, but **not retained as evidence**, so it proves no
  maturity state.
- Existing read-only automation: `ansible/playbooks/verify-cluster.yml` checks
  node count and Ready (tag `gate4`) and the lease holder and API health
  through the VIP (tag `gate5`). It does not check the taint, node addresses,
  `providerID` or any host file. `VERIFIED` in
  `ansible/roles/verify-cluster/tasks/main.yml`. `verify-cluster` runs on all
  hosts with `become: true` (reported by a reviewer), so D9 can read root-only
  files.
- Historical Gate 5 hard power-off drill passed on 2026-09-14 (about 7.45 s
  interruption, no approved threshold). `DOCUMENTED` in
  `docs/evidence/gates/gate-05/closure.md`. Evidence of its own window only.
- Branch protection on `main` requires no approving review and no code-owner
  review (`require_code_owner_reviews: false`,
  `required_approving_review_count: 0`). `VERIFIED` by the T4 reviewer through
  the GitHub API on 2026-10-09; not re-checked by the planner. CODEOWNERS
  entries therefore name owners but enforce nothing (T4-7, OD-6).

## 3. Scope

In: D1-D10. Out: kube-vip image digest pinning, continuous alerting, any change
to the values k3s or kube-vip is configured with. D8 and D10 are listed so that
identifiers stay contiguous; they are deferred rows, not work in this unit.

### 3.1 In Scope

- D1: the read-only node identity checker's static mode (a drift guard with a
  frozen rule set) and live mode, its tests, the committed mutation runner and
  the CI step. Built at revision 13 (repository head of PR #577): rule 15a, the
  T4-6 test gaps, the T4-8 colon form and the console-safe output.
- D2: the address-register lint, its allowlist (exact reviewed fixture paths
  only), the three production literals removed, the nickname script reading the
  register first, the committed mutation runners, and CODEOWNERS entries.
- Plan linters: both plan linters refuse a run that names no file (built; it
  closes the mistake that hid a failing CI check for days).
- D3: retained, read-only live evidence at the locked target: D1 live mode and
  `verify-cluster` tags `gate4,gate5` run after D9 is merged, so that D9's
  checks are exercised on the live cluster.
- D4: one owner-performed hard power-off drill of the current VIP holder.
- D5: the closure record and the register update.
- D6: a `rendered` mode in `scripts/check-node-identity.py` that judges one
  rendered k3s config for one host (rules R1–R7, R9, R10 in Section 8.4), and
  a `host` mode that judges the files on one node: the written config, the
  absence of `config.yaml.d`, the k3s unit, its drop-ins and its environment
  files (rule R8).
- D7: a CI job that renders both templates for every inventory host with the
  pinned ansible-core and the real inventory, into a temporary directory on
  the runner, and runs D6 `rendered` on each. The job uses a new task file
  `render-config.yml` in each role (by `include_role` with `tasks_from`,
  `connection: local`). D7 does not edit either `main.yml`: nothing in a role
  includes `render-config.yml`, so D7 changes no production role. The template
  task in `render-config.yml` is a copy of the role's real config template
  task, and a parity test (rule 15b) fails when the two differ in any option
  other than `dest`, `owner`, `group`, `backup`, `register`, `changed_when`,
  `diff` and `notify`. The parity test also fails when (a) the real config
  task is wrapped in a `block:` that carries `vars`, `environment` or
  `module_defaults`, (b) either install playbook sets `vars`, `vars_files`, role
  parameters or `environment` for the k3s roles (today they set none;
  `VERIFIED`), or (c) the `is_first_server` expression in `main.yml` differs
  from the one in `render-config.yml`. D7 never runs `main.yml`, so without
  these three conditions it could pass while the deploy renders a different
  identity. The reviewers' attack inputs become fixtures of this job.
- D9: in `roles/verify-cluster` under tag `gate4`, for every node and read-only:
  the node-object check (the whole node set equals the inventory, Ready, one
  `InternalIP` equal to `private_ip`, no `ExternalIP`, empty `providerID`, no
  uninitialized taint, no duplicate or unregistered address) and a host check
  (D6 `host` on each host's own `config.yaml`, the k3s unit, its drop-ins and
  its environment files). D9 includes one retained, read-only observation of
  the real unit shape on each node, which fixes rule R8's whitelist; that
  observation needs the owner's go-ahead.
- D8 and D10: deferred to the successor packet (Section 3.2).

### 3.2 Out of Scope

- The deploy-time guard: D8 (checks inside the k3s install roles before and
  after the restart, with a restore path), D10 (its rollout), capability C4 and
  Exit Gates EG10, EG12 and EG13. They move to a successor packet that must be
  written with the canonical scaffold, start from
  `docs/evidence/unit-11/deploy-time-guard-design-record-2026-10-09.md`,
  and prototype D8 on a disposable systemd host before any k3s role is
  changed. It needs the owner's approval and a CLAUDE.md Section 12 authorization
  of its own (OD-8, OD-9, OD-10).
- Pinning the kube-vip image by digest (owner decision OD-4, its own change).
- A continuous alert for the taint or address drift. Needs kube-state-metrics
  (unit 32) and VMAlert (unit 29); recorded in Section 15.
- Any change to the values in the k3s or kube-vip configuration.
- New D1 static rules beyond the items in Section 8.4. After four reviews,
  static source checks are a drift guard, not the control.
- Enforcing code-owner review in branch protection (OD-6).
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
- Presenting D7 or D9 as a deploy-time guard: they do not stop a bad file before
  a restart.
- Adding `ignore_errors`, `failed_when: false` or a skip tag to a D9 assert to
  get a run through. A failing assert is fixed at its cause or the change is
  reverted.
- Writing a second copy of the D6 rules in Ansible `assert` expressions. D7 and
  D9 call D6 on the controller so there is one rule set.
- Putting `vars`, `loop`, `when`, `with_*`, `notify` or `apply` keywords on an
  include of `render-config.yml` inside a role's `main.yml` (nothing includes it
  in this unit), or using `include_role` together with `delegate_to`.
- Reading an environment file with a plain `slurp` before `stat`ing it, or any
  `slurp`, file-read or checker task in D9 without `no_log: true`.
- Capturing D9 or D3 evidence at verbosity 3 or higher (`-vvv`).
- Changing a k3s role's tasks in this unit.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| P1 Node identity drift guard (static) | Platform/SRE | Every CI run | k3s templates; files under `ansible/` | Pass/fail report | CI failure | `NEW` (D1) |
| P2 Node identity check (live) | Platform/SRE | Operator run (D3, D4) | `kubectl get namespace kube-system -o json`; `kubectl get nodes -o json`; `hosts.yml`; `group_vars/all.yml` | Pass/fail report, no credentials | Operator; unit stays below Verified | `NEW` (D1) |
| P3 Address-register lint | Platform/SRE | Every CI run | Tracked files; register CIDR; allowlist | Pass/fail | CI failure | `NEW` (D2) |
| P4 kube-vip VIP failover | Platform/SRE (Ansible `roles/kubevip`) | Lease holder loss | Lease `plndr-cp-lock` | New holder announces the VIP by ARP | Operator; Section 9 | Unchanged; proved by D4 |
| P5 CI render of the k3s config | Platform/SRE | Every CI run that touches `ansible/`, `scripts/check-node-identity.py` or the job itself | Real inventory; `render-config.yml` (parity-checked copy of the real template task); pinned ansible-core | One rendered config per host and a D6 verdict for each | CI failure | `NEW` (D7) |
| P7 Read-only identity verification | Platform/SRE (`roles/verify-cluster`) | `verify-cluster.yml --tags gate4` | Node objects; host files; inventory | Pass/fail | Operator | `CHANGED` (D9) |

(P6, the deploy-time identity guard, belongs to the successor packet; its number
is not reused.)

## 5. Invariants

1. No node carries the `node.cloudprovider.kubernetes.io/uninitialized` taint,
   at any effect, at any time after it joins.
2. The set of node names equals the set of inventory hosts in `k3s_servers` and
   `k3s_agents`, and each node's only `InternalIP` is its inventory
   `private_ip`. No node reports an `ExternalIP` or a `providerID`, and no
   other node object carries that address. D3 and D9 verify the whole set and
   Ready after Cilium.
3. Every node and VIP address lives only in the address register. No tracked
   file outside `docs/` holds a vLAN host address unless the allowlist names
   the file, the literal and a reason, and only reviewed fixture paths may be
   listed.
4. Inventory addresses are unique, sit inside the register's node block, and
   the VIP sits inside the register network but outside the node block.
5. Exactly one control-plane node holds the VIP lease, and the API answers
   through the VIP, before and after a holder loss.
6. No check in this unit changes the cluster or the repository. D1, D2, D3, D6
   and D9 write nothing; D7 writes only to a private temporary directory on the
   CI runner that it removes.
7. The effective k3s configuration on every node is exactly what its role
   renders: one `config.yaml` that passes D6 for that host, no
   `config.yaml.d` directory, a unit whose `ExecStart` is exactly `k3s server`
   or `k3s agent`, only the reviewed drop-in, and no `K3S_` name outside the
   reviewed list in its environment files. D9 checks this on the running
   nodes, after the fact; nothing in this unit enforces it before a restart.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | A read-only checker's static drift guard passes the repository, its live mode passes correct node JSON, and each fails its planted faults | Code + test | Platform/SRE | `scripts/check-node-identity.py`, `tests/test_check_node_identity.py`, `tests/mutation/run_mutants.py`, `tests/mutation/mutants_check_node_identity.py`, `scripts/requirements-lint.txt`, `.github/workflows/ci.yml` | None | B | M | Test Designer (not the D1 builder) | Baseline pass; one mutation per D1 check in Section 8.4; malformed input, duplicate keys and unreadable files exit 2; no surviving mutant | Coded (verification tooling) | EG1, EG6 | Unit test, mutation output and CI log at merged SHA; `unit` | Revert the PR | Every D1 check has a failing mutation; no survivor; static mode passes from a clean checkout in CI |
| D2 | CI rejects any vLAN host address outside the register, and no production literal remains | Code + test + fix | Platform/SRE | `scripts/lint-address-register.py`, `scripts/address-register-allowlist.txt`, `tests/test_lint_address_register.py`, `tests/test_netcup_set_nicknames.py`, `tests/mutation/mutants_lint_address_register.py`, `tests/mutation/mutants_netcup_set_nicknames.py`, `.github/workflows/ci.yml`, `.github/CODEOWNERS`, the three files in Section 2 | D1 | B | M | Test Designer (not the D2 builder) | Baseline pass; mutations for rules 9–11; stale allowlist entry fails; an unreviewed fixture path and a padded reason fail; the nickname script reads the register before any write; no surviving mutant | Coded | EG2, EG6 | Unit test, mutation output and CI log at merged SHA; `unit` | Revert the PR | Lint passes on main with only reviewed fixtures allowlisted; no survivor |
| D3 | The live cluster passes the checker, the VIP checks and D9's checks at the locked target | Evidence | Platform/SRE | `docs/evidence/unit-11/d3-live-<UTC date>.md` | D1, D9 | B | M | Verifier (read-only) | D1 live mode; `verify-cluster.yml --tags gate4,gate5` run after D9 is merged | Verified (part) | EG3, EG4 | Evidence file; `live_runtime` | Nothing to revert (read-only) | Both runs PASS at a recorded target UID, SHA and UTC window |
| D4 | The API returns through the VIP after a hard power-off of the holder, and identity holds after recovery | Evidence (drill) | Repository owner (power action); Platform/SRE (observation) | `docs/evidence/unit-11/d4-failover-<UTC date>.md` | D1, D3 | A | L | Repository owner (Tier 4) | Sustained VIP probe; new holder; node rejoins; 3 etcd voters; D1 live mode after recovery | Verified | EG5 | Evidence file; `live_runtime` | Power the node back on (Section 14) | Interruption within the OD-2 threshold and every post-recovery check PASS |
| D5 | The unit has a closure record and a correct register row | Closure record | Platform/SRE | `docs/evidence/unit-11/closure-<UTC date>.md`, addendum register | D1–D4, D6, D7, D9 | C | S | Repository owner | Static check against standard Section 10 | Verified (recorded) | EG7 | Closure record; `static` | Append a reopen record; never edit | Every Section 10 field present; register row matches the record |
| D6 | One rendered k3s config and the files on one node can each be judged by a single rule set | Code + test | Platform/SRE | `scripts/check-node-identity.py` (`rendered` and `host` modes), `tests/test_check_node_identity.py`, `tests/mutation/mutants_check_node_identity.py` | D1 | B | M | Test Designer (not the D6 builder) | Baseline pass on renders of the real templates and on a fixture host tree; one failing case per rule R1–R10 in Section 8.4; every T3 and T4 render result fails; malformed YAML, duplicate keys, a non-mapping and an unreadable file exit 2; zero surviving mutants | Coded (verification tooling) | EG8, EG6 | Unit test and mutation output at merged SHA; `unit` | Revert the PR | Every rule has a failing case; no survivor |
| D7 | CI renders both templates for every inventory host with the pinned ansible-core and rejects identity drift, without changing any production role | Code + CI + test | Platform/SRE | `ansible/roles/k3s-server/tasks/render-config.yml` (new, not included by `main.yml`), `ansible/roles/k3s-agent/tasks/render-config.yml` (new, same), `ansible/playbooks/render-k3s-config.yml`, `scripts/render-k3s-config.sh` (or `.py`), `tests/fixtures/unit-11-render/`, `.github/workflows/ci.yml`; neither role's `main.yml` is edited | D6 | B | M | Test Designer (not the D7 builder) | Baseline: the real tree renders five configs and all pass; each reviewer attack applied to a temporary copy of the repository (T3-1 to T3-4, T4-1 to T4-5 where they reach a render) makes the job fail; the parity test (rule 15b) passes on the real tree and fails on a planted difference in a template option, a variable-carrying block, a play variable and a differing `is_first_server`; the job needs no network and no host; a second run reports no change from the new tasks | Coded | EG9, EG6 | CI log at merged SHA; attack fixture results; `integration` | Revert the PR (removes the job and the two new task files; no role was changed) | Real tree passes; every applicable attack fixture fails; the parity test works both ways; runs from a clean checkout with only `ansible/requirements-python.txt` |
| D8 | (Deferred to the successor packet; not part of unit 11.) The deploy-time guard inside the k3s install roles | Ansible role change + test | Platform/SRE | Successor packet; design in `docs/evidence/unit-11/deploy-time-guard-design-record-2026-10-09.md` | D6, D7 | A | L | Successor packet | Defined by the successor packet, including a disposable systemd host | None in this unit | EG10, EG13 | None in this unit; `static` (the design record) | Not applicable here | Not a condition of unit 11 closure |
| D9 | `verify-cluster --tags gate4` proves invariants 1, 2 and 7 for every node, read-only | Ansible role change + test | Platform/SRE | `ansible/roles/verify-cluster/tasks/main.yml`, `tests/fixtures/unit-11-host/`, `docs/evidence/unit-11/d9-unit-shape-<UTC date>.md` | D6 | B | M | Test Designer | Synthetic node JSON (an incomplete set, a not-Ready node, an `ExternalIP`, a `providerID`, the taint, a second `InternalIP`, a duplicate address, a name outside the inventory); a fixture host tree through D6 `host` (a `config.yaml.d` directory, an extra drop-in, an `ExecStart` change, an extra `K3S_` name, a missing required environment file); a clean node list and tree pass; a run with `no_log` leaks neither `K3S_TOKEN` nor an `etcd-s3-*` value | Coded | EG11, EG6 | Test output at merged SHA; `integration` | Revert the PR | Each fault fails the tag; a clean node list and tree pass; R8's whitelist matches the recorded unit shape |
| D10 | (Deferred to the successor packet; not part of unit 11.) The rollout of D8 to the cluster | Rollout + evidence | Repository owner (authorization); Platform/SRE (run) | Successor packet | D8, D9 | A | L | Repository owner (Tier 4) | Defined by the successor packet | None in this unit | EG12 | None in this unit; `static` (the design record) | Not applicable here | Not a condition of unit 11 closure |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan, the archived unit 11 text and the IS-1 D2 row. Behavior,
invariants and acceptance criteria are in Sections 5, 8 and 13.

### 7.2 Coded

`VERIFIED` present: the k3s server and agent templates (C1, C2), the address
register (C2) and `roles/kubevip` (C3). D1 and D2 add verification tooling at
the head of PR #577; they do not change the capabilities.

### 7.3 Declared

`N/A` for all three capabilities. Ansible owns host configuration, k3s
bootstrap and kube-vip (CLAUDE.md Section 5). The alternative mechanism is
Ansible convergence plus CI (P1, P3, P5).

### 7.4 Reconciled

`N/A` for the same reason: no Argo CD `Application` owns these resources. The
alternative is the target identity check that `verify-cluster` runs before any
other read, plus D1 live mode.

### 7.5 Running

C1 and C2: `N/A`; they are node properties, not workloads, and D3 and D9
observe them directly. C3: applicable for the `kube-vip-ds` DaemonSet (desired
= ready = 3), and not yet observed (`No`). The EndpointSlice part is `N/A`:
there is no Service; the VIP is announced by ARP and proved by API health
through the VIP (EG4).

### 7.6 Verified

C1 and C2 by EG3 and, after a reboot, EG5. C3 by EG4 and EG5. Nothing is
Verified today. The deploy-time guard capability (C4) is not part of this unit.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| C1 No-CCM node initialization (no uninitialized taint) | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | k3s templates at `origin/main`; EG3, EG5 pending |
| C2 Node names and addresses only from the register | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | Templates, `hosts.yml`, `all.yml`; EG2, EG3 pending |
| C3 kube-vip API VIP and failover | Yes | Yes | N/A | N/A | No | No | `Verified` | `Coded` | `roles/kubevip`; EG4, EG5 pending |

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
- Why the control is the rendered result and the running result, not the
  source text. Ansible resolves a template variable from 22 precedence levels,
  several of which exist only during a run, and k3s merges `config.yaml`, its
  drop-in directory, CLI arguments and the installer's environment files
  (Section 2). A checker that reads repository text has to predict all of that,
  and four code reviews each found a new gap. So the unit checks:
  1. **The rendered config** (D6 `rendered`): D7 renders every host through
     `render-config.yml` in CI with the pinned ansible-core and the real
     inventory, so variable precedence and template options are Ansible's own.
  2. **The running node** (D6 `host`, D9): the written `config.yaml`, the
     absence of `config.yaml.d`, the unit, its drop-ins and its environment
     files, and the node objects. Any writer, by any task, is caught here,
     including `lineinfile` and `copy` (T4-1), but after the fact.
  D1 static stays as a cheap drift guard that fails early in CI with its rule
  set frozen. It is not the control. Nothing in this unit stops a bad file
  before a restart; that is the deferred guard (Section 3.2).
- One rule set. D6 is two modes of the existing checker. D7 and D9 run it on
  the controller (`delegate_to: localhost`, `become: false`) with content on
  standard input or a `0600` temporary file, so there is one rule set and no
  second copy in Ansible expressions. The checker needs PyYAML and Jinja2 on
  the controller; ansible-core depends on both (reported by a reviewer; D7
  checks them through `ansible/requirements-python.txt`). That the controller
  holds this repository's checkout is `ASSUMED`; the tasks locate the script
  from `playbook_dir`, and a missing script fails the play. D6 takes the
  register as a flag (`--register-file`, default the production `all.yml`).
- D7's render file. `roles/<role>/tasks/render-config.yml` holds one
  `ansible.builtin.template` task for `config.yaml` that is a copy of the
  role's real task and, for the server, the `set_fact` of `is_first_server`.
  Differences from the real task, all on the allowed list of rule 15b:
  `dest: "{{ k3s_render_dest | default(k3s_config_file) }}"` (agent:
  `k3s_agent_config_file`); `owner` and `group` set to `"{{ omit if
  k3s_render_dest is defined else 'root' }}"` (a render with `become: false`
  cannot chown; tested); `backup: "{{ k3s_render_dest is not defined }}"`;
  `register`; `changed_when: <registered>.changed and k3s_render_dest is not
  defined` (so a render reports ok on every run; tested); `diff: false`; and no
  `notify`. D7's playbook includes it with `include_role: {name: k3s-server |
  k3s-agent, tasks_from: render-config}`, `connection: local`, no delegation and
  `vars: {k3s_render_dest: <temp>/<host>.yaml}`, and renders with
  `lookup('env', ...)` values empty. The temporary directory comes from
  `ansible.builtin.tempfile` (`changed_when: false`; `tempfile` has no `mode`
  option, so a `file` task sets `0700`) and is removed in an `always:` block.
  No `main.yml` includes `render-config.yml`, so no production role changes;
  the parity test keeps the copy equal to the real task.
- D9's checks. The node-object check reads `kubectl get nodes -o json` through
  the first server's admin kubeconfig (as the existing registration wait does)
  and runs D1's live checks 5–8 plus Ready, a Lease `renewTime` within five
  minutes (`ASSUMED` threshold; kubelet renews about every ten seconds) and
  address uniqueness. The host check, on every host, `stat`s each file, reads it
  with `slurp` under `become`, reads `systemctl show -p
  NeedDaemonReload,FragmentPath,DropInPaths,ExecStart,ExecStartPre,Environment,EnvironmentFiles,DefaultEnvironment`
  and passes all of it to D6 `host`. Every task that reads `config.yaml`, an
  environment file or the checker's input sets `no_log: true`,
  `check_mode: false` and `changed_when: false`; the failure message of every
  such task names only the node, the check and the file path (`no_log` hides a
  result body, not an `assert` or `fail` message); a rescue prints only the
  checker's `stdout_lines`, which the checker keeps free of secrets. D9 is
  read-only, so it has no restore path.
- Rejected here: adding a cloud controller stub to clear the taint (it hides
  the fault this unit catches); a GitOps-managed kube-vip (moves a bootstrap
  dependency of Argo CD under Argo CD); more static source rules as the control
  (four reviews show it does not converge); a second rule set written as
  Ansible `assert` expressions; and building the deploy-time guard in this unit
  (Section 3.2).

### 8.2 State and Data Model

No durable state. D1, D6 and D9 read files and standard input. D7 writes
rendered configs only to a temporary directory on the CI runner and deletes it.
D2's allowlist has one entry per line: `path<TAB>literal<TAB>reason`.

### 8.3 API and Event Contracts

- `check-node-identity.py static`;
  `check-node-identity.py live --kube-system <json> --nodes <json>`; and (new,
  D6) `check-node-identity.py rendered --role server|agent --node-name <name>
  --node-ip <address> [--file <path> | -]`, which reads one rendered config; and
  `check-node-identity.py host --role server|agent --node-name <name>
  --node-ip <address> --config <path> --config-dir-absent --unit <path>
  --dropin <path> --env-file <path> ...` plus `--show -` for the `systemctl
  show` text, all read from files or standard input on the controller. Both new
  modes take `--register-file <path>` (default
  `ansible/inventory/production/group_vars/all.yml`). The checker never runs a
  command itself.
- Exit codes for every mode: 0 pass, 1 one or more checks failed, 2 unreadable
  or malformed input. Output: one `FAIL:` line per finding, then a one-line
  summary, ASCII-only (a narrow console cannot crash it). Node names and
  addresses are printed with `repr()` and shortened; addresses outside the
  register network print as `<outside register network>`; `ansible_host` is
  never printed; a value of a key whose name contains `key`, `token` or
  `secret` is never printed.
- D7 playbook: `ansible-playbook -i inventory/production/hosts.yml
  playbooks/render-k3s-config.yml -e render_dir=<tmp>` run with
  `ANSIBLE_CONFIG` set to the repository `ansible.cfg`, `connection: local`,
  no fact gathering from hosts and no network. It writes
  `<render_dir>/<inventory_hostname>.yaml` per host, then D6 `rendered` runs on
  each.
- `lint-address-register.py` takes no arguments, scans `git ls-files`, exits 0
  or 1.
- The plan linters `lint-plan-template.py` and `lint-plan-integrity.py` exit 2
  when given no path (unless `--allow-empty`) or a path that does not exist.

### 8.4 Transactions, Idempotency, and Ordering

D1 static checks (drift guard, frozen; each with a mutation test): checks 1–3
and 12–14 as described in
`docs/evidence/unit-11/d1-d2-revision6-hardening-2026-10-09.md`, plus these,
built at revision 13: the `jinja2_*` colon form (T4-8); tests for an
unreviewed expression inside `{% if %}` and for a leading quote in a value
(T4-6); ASCII-only output (T3-8); and rule 15a.

- Rule 15a (D1, valid on today's tree; R12-3): any task in `ansible/` whose
  module is `copy`, `template`, `lineinfile`, `blockinfile`, `replace`, `file`,
  `ini_file`, `unarchive`, `get_url`, `assemble`, `patch`, `git` or `uri` and
  whose `dest`, `path` or looped item (`loop`, `with_*`) contains
  `k3s_config_file`, `k3s_agent_config_file`, `k3s_config_dir`,
  `k3s_agent_config_dir`, `kubelet_resolv_conf_path`, `/etc/rancher/k3s`,
  `/etc/systemd/system/k3s`, `/etc/systemd/system/{{ k3s_service_name }}` or
  `/etc/systemd/system/{{ k3s_agent_service_name }}` fails unless it is on the
  reviewed list. The list is keyed on the file, the module, the task name and
  the exact `dest` or `path` together (a name alone can be spoofed). It holds
  the 11 real tasks: on the server the audit policy, resolver, config write,
  drop-in directory, `override.conf` and the looped "Ensure config and audit
  directories exist" task; on the agent the config directory, resolver, config
  write, drop-in directory and `override.conf` tasks. `shell` and `command`
  tasks are not parsed for paths (that cannot be done statically); D9 covers
  them after the fact. It does not flag the firewall role's
  `/etc/systemd/system/nftables.service.d/`, which is not a k3s path.
- Rule 15b (D7): the parity test described under D7, with its three extra
  conditions; EG9 plants a failing case for each.
- Rule 15c (a task-order rule for the deploy-time guard) belongs to the
  successor packet.

Rule 15 is a drift signal; D7 and D9 are the control. Check 4 (inventory)
stays in `scripts/validate-inventory.py`.

D1 live checks (each with a mutation test): 5 node set equals inventory; 6 no
uninitialized taint at any effect; 7 exactly one `InternalIP`, equal to
`private_ip`, and no `ExternalIP`; 8 empty or absent `providerID`. D9 runs
checks 5–8 through the same shared function and adds Ready, the Lease age and
address uniqueness.

D6 `rendered` rules (each with a mutation test):

- R1. The text parses as one YAML mapping with no duplicate key; tags and
  anchors are rejected.
- R2. Top-level keys are exactly a subset of the role's reviewed key list and
  every required key is present. No key ends in `+`.
- R3. `node-name` equals the expected node name; `node-ip` equals the expected
  address; on the server, `advertise-address` equals it too and
  `disable-cloud-controller` is the boolean `true`.
- R4. No key or argument names `node-external-ip`, `hostname-override`,
  `provider-id`, `bind-address`, `cloud-provider`, `with-node-id` or
  `kube-cloud-controller-manager-arg`, in any spelling the YAML loader
  produces.
- R5. Every `*-arg` value is a list of strings, each starting with a reviewed
  argument name followed by `=`, and the reviewed argument names do not include
  any identity argument (for example `kube-apiserver-arg` may not carry
  `advertise-address`).
- R6. Every string value is a single line.
- R7. `server:` on a joining server or agent is `https://` plus a register
  address or the VIP, and the API port; nothing else.
- R9. `node-taint` entries are exactly the reviewed control-plane taint and
  never name `node.cloudprovider.kubernetes.io/uninitialized`; `node-label`
  entries each start with a reviewed prefix (`veridex.io/`).
- R10. The `etcd-s3*` keys appear only as a complete set and, when the endpoint
  is empty, not at all; their values are never printed.

D6 `host` rule:

- R8 (a whitelist). `config.yaml` passes the `rendered` rules for this host;
  `config.yaml.d` is absent; `NeedDaemonReload` is `no`; the unit `ExecStart` is
  exactly the k3s binary plus `server` or `agent`; `ExecStartPre` and any
  distro-wide drop-in are exactly the reviewed entries recorded by D9's
  observation; the only other drop-in is the reviewed `override.conf` with only
  `OOMScoreAdjust`, `LimitNOFILE`, `Restart` and `RestartSec`; the `*.conf`
  names in the unit's drop-in directory equal the reviewed set (a
  `backup: true` copy such as `override.conf.<pid>.<date>~` is not a `*.conf`
  file and is ignored); `Environment` is empty; each environment file is
  `stat`ed first (a missing optional file, shown as `(ignore_errors=yes)`, is
  empty; a missing required file fails), and names only reviewed `K3S_`
  variables (`K3S_TOKEN`; on agents `K3S_URL`, whose value equals
  `k3s_agent_join_url`); no `--config`, identity flag or `K3S_CONFIG_FILE`
  anywhere; and `DefaultEnvironment` holds no `K3S_` name. The exact unit shape
  (binary path, argument form, `ExecStartPre`, drop-ins, env file names, which
  are optional, the node image's systemd version) is `ASSUMED` until D9's
  observation records it; an unknown shape fails closed.

D2 lint rules 9–11 as built: every tracked file outside `docs/` and the
register, scanned as bytes in two views; network notation only for
`ip_network(strict=True)` with a prefix below 32; allowlist entries need three
tab-separated fields, a path in `REVIEWED_FIXTURES` (exact paths, in the lint's
code, so adding one is a reviewed code change), a reason of at least 20
characters once punctuation is removed and three distinct words, and a literal
still present; an unreadable register fails. D2 also keeps the nickname script
reading the register before any write.

All checks are read-only and stateless, so reruns give the same result for the
same inputs. Order does not matter.

### 8.5 Runtime and Capacity Model

D1, D2 and D6 run in seconds in the existing CI job. D7 runs ansible-core
locally for five hosts: `ASSUMED` under one minute, measured in D7. D9 adds
reads of about ten files and one `systemctl show` per node to the `gate4` tag.
D3 makes one `get nodes` call and the `verify-cluster` reads. D4 removes one
control-plane node for minutes; etcd keeps quorum with two of three voters
(Gate 5 precedent).

### 8.6 Immutable, Idempotent, and Repeatable Delivery

| Deliverable | Immutable | Idempotent | Repeatable |
| --- | --- | --- | --- |
| D1 IIR | Library versions pinned in `scripts/requirements-lint.txt`; CI runs at the merged SHA | Read-only | Unit tests, mutation runner and static command from a clean checkout |
| D2 IIR | Standard library only; allowlist and `REVIEWED_FIXTURES` versioned | Read-only | Lint and mutation runners from a clean checkout |
| D3 IIR | Evidence append-only, bound to SHA and target UID | Read-only; a rerun gives a new dated file | Commands recorded in full |
| D4 IIR | Append-only evidence | Not idempotent by nature (a power-off). Control: one drill per authorization, owner-performed, stop rule in Section 14 | Gate 5 method recorded |
| D5 IIR | Append-only closure record | Reopen creates a new record | Section 10 field list |
| D6 IIR | Same pins as D1 | Read-only; file or stdin in, verdict out | Unit tests and mutation runner from a clean checkout |
| D7 IIR | ansible-core pinned in `ansible/requirements-python.txt`; inventory and templates versioned | Writes only to a temporary directory it removes; the new tasks set `changed_when: false`, so a second run reports no change from them | One command from a clean checkout; no network, no host |
| D8 IIR | Deferred (successor packet) | Deferred | Deferred |
| D9 IIR | Role code versioned | Read-only; every task `changed_when: false` | `verify-cluster.yml --tags gate4` |
| D10 IIR | Deferred (successor packet) | Deferred | Deferred |

### 8.7 Agent-Team Loop Charter

Not applicable. This unit uses single-builder execution. Independence comes
from a Test Designer who did not build the deliverable, a Tier 2 reviewer at
EG6 whose model wrote none of the code under review, and the owner performing
D4 (Tier 4).

Claims in this plan carry `VERIFIED`, `DOCUMENTED`, `ASSUMED` or `UNKNOWN`
labels where they matter.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A node joins with the uninitialized taint, or its address differs from the register, or another node object carries it | Node object | D1 live and D9 FAIL after the fact; pods do not schedule on a tainted node | Platform/SRE | Find the config source in Ansible, fix, converge that node | None yet (Section 15) |
| A template change or variable value would add or drop an identity key | Git | D7 CI FAIL | PR author | Fix the template or variable | CI |
| Another task writes `config.yaml`, a drop-in, the unit or an environment file | File on host | Rule 15a flags a new writer in CI; D9 FAIL on the running node, after the fact. Nothing stops it before the next restart | Platform/SRE | Remove the writer; converge | CI, D9 run |
| D9 fails on a correct cluster (false positive) | None | `verify-cluster` FAIL | Platform/SRE | Fix the rule in D6 with a test; never skip the assert | D9 run |
| A literal address added to code | Git | CI FAIL (D2) | PR author | Read the value from inventory | CI |
| VIP holder lost | Lease | API through VIP pauses briefly | kube-vip | New holder takes the lease | Section 10 |
| VIP does not move | Lease | API unreachable through VIP | Owner + Platform/SRE | Power the node back on; investigate kube-vip | Drill stop rule (Section 14) |
| Powered-off node does not return | etcd 2/3 voters | Cluster runs without redundancy | Owner | netcup console; `maintain-node.yml`; etcd member check | Drill stop rule |
| Wrong cluster targeted | None | D3, D4 FAIL before reads | Verifier | `verify-cluster` UID check runs first | Immediate |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Nodes with uninitialized taint | 0 | D9, D1 live mode | None yet (Section 15) | None |
| Node address drift from register | 0 nodes | D9, D1 live mode | None yet | None |
| Rendered configs failing D6 | 0 of 5 | D7 in CI | CI | None |
| Nodes whose files or unit fail R8 | 0 | D9 | `verify-cluster` failure | None |
| API interruption through VIP on holder loss | Owner-set threshold (OD-2) | D4 sustained probe | None | None |
| VIP lease holders | Exactly 1, in `k3s_servers` | `verify-cluster --tags gate5` | None yet | None |

## 11. Security and Privacy

- Authentication and authorization: D1, D2, D6 and D7 hold no credentials. D9
  and D3 use the existing read paths (`verify-cluster` with `become`, and the
  default read-only kubeconfig); D9's file reads need the operator's existing
  host access and the owner's go-ahead for the first live run.
- Tenant isolation: not applicable; no tenant data is read.
- Network/workload identity: the node addresses here are the underlay for
  Cilium and etcd. Invariants 2 and 7 stop a node from joining on the public
  interface.
- Secrets/encryption: the rendered `config.yaml` holds the etcd S3 keys when
  set (today the endpoint is asserted blank, so they are absent). D7 renders
  with those values empty (they come from the environment, `lookup('env', ...)`)
  into a temporary directory on the runner. D9 reads `config.yaml` and the
  environment file, which hold the S3 keys and `K3S_TOKEN`: every such task is
  `no_log: true`, its failure message names no content, content reaches the
  checker on standard input or a `0600` temporary file and never a command
  line, and a test proves neither value appears in the output of a failing
  run. On 2.21.4 `no_log` does not hide an `assert` or `fail` message, so those
  messages name only the node, the check and the path. D6 never prints a value
  of a key whose name contains `key`, `token` or `secret`. Evidence files must
  not contain tokens, keys or kubeconfig contents, and D3 and D9 evidence is
  captured below `-vvv`, because Ansible prints the existing installer task's
  `K3S_TOKEN=<value>` command line at that verbosity whatever `no_log` says
  (Section 15).
- Data/PII: none. Evidence omits public addresses (`ansible_host`).
- Abuse controls: an allowlist entry needs a reason and a reviewed fixture
  path (rule 10). A rule change in D1 or D6 is a code change. Code-owner
  review is not enforced on `main` (Section 2, OD-6), so today only CI and the
  plan's review gates protect the reviewed lists.
- Audit/custody: evidence is append-only under `docs/evidence/unit-11/`.

## 12. Migration and Compatibility

- Current-to-target transition: D1, D2, D6 and D7 add CI checks and new files
  that no role includes. D9 adds read-only tasks to `verify-cluster` under tag
  `gate4`. No k3s install role changes.
- Database evolution: not applicable.
- Mixed-version behavior: not applicable.
- API/event compatibility: `verify-cluster` keeps its tags; `gate4` gains
  checks, so an earlier `gate4` result (for example a Gate 4 listing) does not
  cover the new checks.
- Backfill and reconciliation: not applicable.
- Cutover and point of no return: none. D4 is reversible by powering on.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The checker's static drift guard passes the repository and live mode passes correct node JSON, and each fails its planted faults | D1; INV 1, 2, 4 | Coded (tooling) | `python3 -m unittest tests/test_check_node_identity.py`; `python3 tests/mutation/run_mutants.py check_node_identity`; static mode in CI; `scripts/validate-inventory.py` for check 4 | unit | All pass; one failing mutation per check 1–3, 5–8, 12–14, rule 15a, the target guard and output redaction; zero survivors, no invalid and no timed-out mutant; malformed input exits 2. EG1 does not claim that static mode finds every source of node identity | D1 test and mutation output and CI log at merged SHA | Change to D1, a k3s template or the inventory | `PENDING` |
| EG2 | The lint passes main and fails every planted literal | D2; INV 3 | Coded | `python3 -m unittest tests/test_lint_address_register.py tests/test_netcup_set_nicknames.py`; the two mutation runners; lint in CI | unit | All pass; one failing mutation per rule 9–11 and per review case; zero survivors; no production file allowlisted; an unreviewed fixture path and a padded reason fail | D2 test and mutation output and CI log at merged SHA | Change to D2, allowlist or register | `PENDING` |
| EG3 | The live cluster has no uninitialized taint, node identity matches the register, and D9's checks pass | D3; INV 1, 2, 6, 7 | Verified (part) | `kubectl get namespace kube-system -o json` and `kubectl get nodes -o json` into D1 live mode; `verify-cluster.yml --tags gate4` | live_runtime | PASS on checks 5–8 and on D9 at the locked target UID | D3 evidence file | New SHA of D1, D9, the templates or the inventory; any change to `verify-cluster`; any node join, rebuild or rename; target change | `PENDING` |
| EG4 | One control-plane node holds the VIP and the API answers through it | D3; INV 5, 6 | Running (C3), Verified (part) | `ansible-playbook playbooks/verify-cluster.yml --tags gate4,gate5` (ANSIBLE_CONFIG set); `kube-vip-ds` ready count | live_runtime | Play PASS; desired = ready = 3 | D3 evidence file | kube-vip version or config change; control-plane node change | `PENDING` |
| EG5 | After a hard power-off of the VIP holder, the API returns through the VIP within the threshold, and identity holds after recovery | D4; INV 1, 2, 5 | Verified | Gate 5 method, then D1 live mode | live_runtime | Interruption within OD-2; new holder in `k3s_servers`; 3 non-learner voters; D1 live PASS | D4 evidence file | kube-vip version, lease timings, control-plane membership or k3s version change | `PENDING` |
| EG6 | An adversarial review of D1, D2, D6, D7 and D9 ends with no open material finding | D1, D2, D6, D7, D9; INV 3, 6, 7 | Coded | Standard Section 9 loop, then a review by a model that wrote none of the code under review with the model verified from the saved subagent transcript and recorded; a harness change alone never qualifies | unit | Zero open material findings; the reviewer re-runs every T2 to T4 attack | Review reports in `docs/evidence/unit-11/` (rows in Section 16) | Any change to D1, D2 or D6, D7, D9 after the latest review | `PENDING` |
| EG7 | The closure record is complete and matches the register | D5 | Verified (recorded) | Compare record to standard Section 10 and 12.1 | static | Every field present; register row matches; OD-4 resolved; the deferred deploy-time guard recorded as out of scope | D5 closure record | Any reopen | `PENDING` |
| EG8 | The rendered-config and host checkers pass real inputs and fail every rule violation | D6; INV 2, 7 | Coded (tooling) | Unit tests; `python3 tests/mutation/run_mutants.py check_node_identity` | unit | One failing case per rule R1–R10; every T3 and T4 render result fails; zero survivors; malformed input exits 2 | Test and mutation output at merged SHA | Change to D6 or a template | `PENDING` |
| EG9 | CI renders all five host configs through `render-config.yml` with the pinned ansible-core, passes the real tree and fails every applicable reviewer attack | D7; INV 2, 7 | Coded | The D7 job in CI; the attack fixtures | integration | Five renders, five PASS; every applicable T3-1..T3-4 and T4-1..T4-5 fixture FAIL; the parity test (15b) passes on the real tree and fails on a planted difference in a template option, a variable-carrying block, a play variable and a differing `is_first_server`; no network used; second run reports no change from the new tasks; no `main.yml` edited | CI log at merged SHA | Change to a template, a role's real config template task or its `render-config.yml`, the inventory, D6, D7 or the ansible-core pin | `PENDING` |
| EG10 | (Deferred to the successor packet.) The deploy-time guard's controller-side and API-side checks stop at the right step for every planted fault | D8; INV 2, 7 | None in this unit | Defined by the successor packet | integration | Not required for unit 11 closure; see `docs/evidence/unit-11/deploy-time-guard-design-record-2026-10-09.md` | Design record | Not applicable in this unit | `DEFERRED` |
| EG11 | `verify-cluster --tags gate4` fails each node and host fault and passes a clean node list and tree | D9; INV 1, 2, 7 | Coded | Isolated test with synthetic node JSON and a fixture host tree; the recorded unit shape | integration | Each fault FAIL, including an incomplete node set and a not-Ready node; clean PASS; the whitelist equals the recorded unit shape; no secret in a failing run's output | Test output at merged SHA; `docs/evidence/unit-11/d9-unit-shape-<UTC date>.md` | Change to D1 live logic, D6 or D9; a k3s version or installer URL change | `PENDING` |
| EG12 | (Deferred to the successor packet.) The deploy-time guard is live on every node and the k3s configuration did not change | D10; INV 1, 2, 7 | None in this unit | Defined by the successor packet | live_runtime | Not required for unit 11 closure; see the design record | Design record | Not applicable in this unit | `DEFERRED` |
| EG13 | (Deferred to the successor packet.) On a disposable systemd host, the deploy-time guard fails every planted file fault, restores the previous file and passes a clean install | D8; INV 7 | None in this unit | Defined by the successor packet | isolated_runtime | Not required for unit 11 closure; see the design record | Design record | Not applicable in this unit | `DEFERRED` |

Minimum review tier: EG5 Tier 4 (the owner performs the power action); EG6
Tier 2 with the model rule above. Gates EG10, EG12 and EG13 are not conditions
of unit 11 closure (OD-8, OD-10).

## 14. Rollback

### 14.1 Triggers and Authority

D1, D2, D6, D7 and D9: a false failure that blocks CI or a read-only run; the
owner may revert. D4: stop the drill when the API through the VIP is down longer
than twice the OD-2 threshold, when a second node goes NotReady, or when etcd
drops below two voters.

### 14.2 Application and GitOps Reversal

Every deliverable reverts by PR, including its CI steps and task files. D7
removes only new files; D9 removes only read-only tasks from `verify-cluster`.
No k3s install role is changed, so no role rollback exists to rehearse. Nothing
in Argo CD is touched.

### 14.3 Database and Data Handling

Not applicable for D1–D3, D6, D7 and D9. D4: if the powered-off node's etcd
member does not rejoin, follow the Gate 4/5 lineage (`roles/k3s-server` voter
assertion, `playbooks/maintain-node.yml`). An etcd snapshot restore is a
separate high-risk operation and is not part of this rollback.

### 14.4 Event, Workflow, and Object Handling

No in-flight work is owned by this unit. Workloads on a powered-off node are
rescheduled as in any node loss.

### 14.5 Rollback Verification

After D4: the node is Ready, 3 non-learner etcd voters, one lease holder,
`healthz` through the VIP is `ok`, and D1 live mode passes. After any revert:
CI is green on main.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Nothing stops a bad k3s config, unit, drop-in or environment file before the k3s roles restart k3s on a node; D7 sees the rendered template and D9 sees the running node after the fact. The deploy-time guard is deferred (Section 3.2) | Medium | Run D9 before each dependent unit (7, 10, 3, 12) and after any node work; D1 rule 15a flags a new writer in CI | Platform/SRE | The successor packet is approved or 2027-01-31, whichever is first | Successor packet |
| No continuous alert for the uninitialized taint or address drift; detection only when D9 or D1 live runs | Medium | Run D9 before each dependent unit and after any node change | Platform/SRE | 2026-12-31 or the start of unit 29 (VMAlert), whichever is first | Unit 29 |
| Code-owner review is not enforced on `main` (T4-7): a PR can widen a reviewed list in D1, D6 or `REVIEWED_FIXTURES` with no review | Medium | CI must pass; plan review gates; OD-6 | Repository owner | 2026-11-15 (before D6 merges) | Separate change |
| A file changed on a host outside Ansible (by hand) is seen only at the next D9 run, or by the unit's own failure at the next restart | Medium | D9 after any node work; D3 before closure | Platform/SRE | 2026-12-31 | Unit 29 alerting |
| D7 renders with repository values and with `lookup('env', ...)` values empty; values supplied at run time (`-e`, the environment) are seen only by D9 on the running node | Medium | D9 checks the running config; the operator sets the environment | Platform/SRE | At D3, not later than 2027-01-31 | NI-1 |
| D1 static is a drift guard with a frozen rule set; its known gaps (the forms in T4-2 to T4-5 that reach neither a render nor a running file) are accepted because D7 and D9 check the effect | Low | D7, D9 | Platform/SRE | Unit closure, not later than 2027-01-31 | NI-1 |
| k3s merge and installer behaviour is `DOCUMENTED`; the unit shape, `ExecStartPre`, distro drop-ins, optional environment files and the Lease threshold are `ASSUMED` until D9's observation records them | Medium | R8 fails closed on an unknown shape | Platform/SRE | D9, not later than 2027-01-31 | NI-1 |
| The existing installer task passes `K3S_TOKEN` through `environment:`, so Ansible prints it in the command line at verbosity 3 (`-vvv`), with or without `no_log` (tested); the public `ansible_host` is printed too. This unit does not change it | Medium | D3 and D9 evidence is captured below `-vvv`; operators do not run the install playbooks at `-vvv` | Platform/SRE | 2026-12-31, or an owner decision to pass the token by file in a separate role change | Separate change |
| kube-vip pinned by tag, not digest (IIR immutability gap) | Medium | Tag `v1.2.3` recorded; `imagePullPolicy: IfNotPresent` | Platform/SRE | OD-4 decision, not later than 2026-12-31 | Separate change |
| No approved API interruption threshold (Gate 5 measured about 7.45 s) | Medium | D4 cannot pass until OD-2 is decided | Repository owner | Before D4, not later than 2026-12-31 | NI-1 |
| Every review so far is Tier 1 (the same model family as the author or the builder); no reviewer of another model family could be obtained | Medium | EG6 stays open until a model that wrote none of the code reviews D1, D2, D6, D7 and D9 | Repository owner | Before unit closure | NI-1 |
| Rule 9 may flag a four-part version string that looks like a vLAN address | Low | Owner exception only, never a blanket allowlist | Platform/SRE | 2026-12-31 | NI-1 |
| D2 matches only dotted IPv4 literals; hex, integer, concatenated, URL-encoded and IPv6 spellings and `docs/` content are not covered | Low | Disclosed; the lint is a drift guard | Platform/SRE | 2026-12-31 | NI-1 |
| D1 static fails closed on harmless text under `ansible/` (T2R-7), including any key named `jinja2_*` | Low | Reword the text or add a reviewed entry with a reason | Platform/SRE | 2026-12-31 | NI-1 |
| D1 live trusts the operator to pipe real `kubectl` output | Low | Evidence records the full command and target UID; D9 reads the API directly | Platform/SRE | 2026-12-31 | NI-1 |

Owner decisions:

- OD-1: run D4 as a hard power-off (recommended) or accept a weaker drill. A
  weaker drill cannot claim EG5. Open.
- OD-2: the API interruption threshold for EG5. Proposal: 30 s. Open.
- OD-3: withdrawn in revision 2.
- OD-4: pin kube-vip by digest now (separate high-risk change) or record a
  dated deferral. Open.
- OD-5: a Test Designer pass for D1, D2 and D6, D7, D9 (recommended), or a
  scoped owner waiver. EG1, EG2, EG8, EG9 and EG11 cannot pass before one of
  the two. Open.
- OD-6: enable code-owner review on `main` for the paths in
  `.github/CODEOWNERS`, or record that CI and the plan's review gates are the
  accepted control for changes to the reviewed lists. Without it, the reviewed
  lists in D1, D2 and D6 can change with no human review. Open: it is a
  repository setting, and a required approval needs a second reviewer identity
  (recorded 2026-10-08 that a single account authors and merges).
- OD-7: merge PR #577 as D1 and D2 in their drift-guard form, with D6, D7 and
  D9 in follow-up PRs, or hold it until D6 and D7 exist. Recommended and
  recorded under "fix and best as you decide" (2026-10-09): merge, after the
  fixes in Section 3.1, because holding a long-lived branch blocks the address
  lint, which is sound on its own. Consequence: T4-1 to T4-5 stay known-open in
  a required CI check that this plan labels a drift guard. The planning agent
  does not perform the merge; the owner's normal merge process does.
- OD-8: build the deploy-time guard (D8, D10) at all. Decided "build later, not
  in unit 11" under the same instruction: it is built only through the
  successor packet, after its own owner approval and a CLAUDE.md Section 12
  authorization. Consequence: this unit closes without C4; a bad file written
  by another task is seen by D9 after the fact, not before the restart.
- OD-9: provide a disposable systemd host (a VM or container with systemd that
  is not in the inventory) for the successor packet's prototype. Open (owner);
  the successor packet's D8 is not run on the cluster before its prototype
  passes.
- OD-10: split D8 and D10 (with C4, EG10, EG12, EG13) out of this unit. Decided
  "split" under the same instruction. Consequence: unit 11 closes sooner on D1
  to D7 and D9; Section 1's deploy-time half and the Section 9 and 15 rows for
  the guard moved to the design record.

The owner may reverse any decision above that this section records as decided
under the instruction; they are recorded so that the plan is consistent, not to
bind the owner.

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CI log for D1 | D1 / EG1 | 14 | unit | Pending | N/A | N/A | Pending | CI | Section 13 EG1 | GitHub run ID | GitHub retention | Pending | No live proof |
| CI log for D2 | D2 / EG2 | 14 | unit | Pending | N/A | N/A | Pending | CI | Section 13 EG2 | GitHub run ID | GitHub retention | Pending | No live proof |
| `docs/evidence/unit-11/d1-d2-revision6-hardening-2026-10-09.md` | D1, D2 / EG1, EG2 | 6 | unit | `7a8d91f` | N/A | N/A | 2026-10-09 | Builder (Sonnet 5.5), Tier 0 | Recorded in the file | Git blob | Permanent | Builder evidence: 403/403, 84/84, 19/19 mutants killed at that commit | Tier 0; superseded in part by the T4 review and by revision 13 changes |
| `docs/evidence/unit-11/d3-live-<UTC date>.md` | D3 / EG3, EG4 | 14 | live_runtime | Pending | kube-vip tag `v1.2.3` (digest UNKNOWN) | Pending (UID check) | Pending | Verifier | Section 13 EG3, EG4 | Git blob | Permanent | Pending | Window only |
| `docs/evidence/unit-11/d4-failover-<UTC date>.md` | D4 / EG5 | 14 | live_runtime | Pending | As above | Pending | Pending | Owner + Verifier | Section 13 EG5 | Git blob | Permanent | Pending | One holder, one drill |
| CI log and fixture results for D6 and D7 | D6, D7 / EG8, EG9 | 14 | unit, integration | Pending | N/A | N/A | Pending | CI | Section 13 EG8, EG9 | GitHub run ID | GitHub retention | Pending | Renders with repository values only |
| Test output for D9 | D9 / EG11 | 14 | integration | Pending | N/A | N/A | Pending | CI or builder | Section 13 EG11 | GitHub run ID or Git blob | Permanent | Pending | No live proof |
| `docs/evidence/unit-11/d9-unit-shape-<UTC date>.md` | D9 / EG11 | 14 | live_runtime | Pending | N/A | Pending (UID check) | Pending | Verifier (read-only) | Section 13 EG11 | Git blob | Permanent | Pending | Needs the owner's go-ahead; one observation window |
| `docs/evidence/unit-11/deploy-time-guard-design-record-2026-10-09.md` | D8, D10 / EG10, EG12, EG13 (deferred) | 14 | static | N/A | N/A | N/A | 2026-10-09 | Planning agent | Copied from revision 13 | Git blob | Permanent | A design hypothesis; nothing built | Not authority; never built or tested on a real k3s unit |
| `docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md` | D1, D2 / EG6 | 3 | unit | `b78034a8`, `b1aa1827` | N/A | N/A | 2026-10-08 about 20:22–20:38 | Separate-context reviewer, model unverified | Standard Section 9 | Git blob | Permanent | `PARTIAL` (MERGE AFTER FIXES) | Invalidated by later fixes |
| `docs/evidence/unit-11/tier2-rereview-d1-d2-2026-10-08.md` | D1, D2 / EG6 | 4 | unit | `9d0ffdb4`, `6e2fb166` | N/A | N/A | 2026-10-08 about 22:20–23:08 | Reviewer on `claude-sonnet-5-5`, Tier 1 | Standard Section 9 | Git blob | Permanent | `PARTIAL` (MERGE AFTER FIXES) | Same model as the builder; invalidated by later fixes |
| `docs/evidence/unit-11/tier3-review-577-2026-10-09.md` | D1, D2 / EG6 | 5 | unit | `fb2fc9a` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (88 messages, verified from transcript) | Standard Section 9 | Git blob | Permanent | `FAIL` (DO NOT MERGE, T3-1..T3-8) | Shares a model with the original D1 commit; invalidated by revision 6 |
| `docs/evidence/unit-11/tier2-review-577-head-7a8d91f-2026-10-09.md` | D1, D2 / EG6 | 6 | unit | `7a8d91f` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (117 messages, verified from transcript) | Standard Section 9 | Git blob | Permanent | `FAIL` (DO NOT MERGE, T4-1..T4-8) | Different model from the revision 6 code; same model as the original D1 commit |
| `docs/evidence/unit-11/plan-rev7-review-2026-10-09.md` to `plan-rev12-review-iteration5-2026-10-09.md` (six plan reviews) | plan / EG6 (plan text only) | 7 to 12 | static, integration | `ab68d5e` to `ca74a5a` | N/A | N/A | 2026-10-09 | Reviewers on `claude-sonnet-5-5` (rev 7) and `claude-opus-5-5` (the five hardening iterations), each verified from its transcript; behaviour tested on ansible-core 2.21.4 and systemd 259 | Standard Section 9 | Git blob | Permanent | Verdicts: APPROVE AFTER FIXES, REJECT, APPROVE AFTER FIXES, REJECT, APPROVE AFTER FIXES, APPROVE AFTER FIXES (no Critical or High at iteration 5) | All Tier 1; they reviewed plan text (revisions 7 to 12), not this revision 14; no real k3s installer unit was tested |
| `docs/evidence/unit-11/finding-closure-matrix-2026-10-09.md` | all / EG6 | 14 | static | Pending | N/A | N/A | 2026-10-09 | Planning agent | Section 13 | Git blob | Permanent | Maps findings to their closing text and tests; rows about D8 now point to the design record | A traceability aid; it proves no behaviour |
| EG6 review report for D1, D2, D6, D7, D9 | D1, D2, D6, D7, D9 / EG6 | 14 | unit | Pending | N/A | N/A | Pending | Reviewer whose model wrote none of the code | Standard Section 9 | Git blob | Permanent | Pending | No review proves correctness |
| `docs/evidence/unit-11/closure-<UTC date>.md` | D5 / EG7 | 14 | static | Pending | N/A | Pending | Pending | Platform/SRE | Section 13 EG7 | Git blob | Permanent | Pending | As stated in the record |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1–EG9 and EG11 `PENDING`; EG10, EG12 and EG13 are `DEFERRED` to the successor packet and are not conditions of this unit's closure
- Required capability maturity: not met (C1–C3 `Coded`; nothing `Verified`)
- Unit status: not closed (`NOT CLOSED` in `docs/evidence/sequential-build/units-3-12-closure-2026-10-08.md`); effective maturity `Coded`
- Rollback viability: no k3s role is changed, so there is no role rollback to rehearse; the D4 power-on rollback is not yet exercised
- Residual-risk authorization: Pending (owner)
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: none
