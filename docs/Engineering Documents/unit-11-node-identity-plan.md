# Unit 11 — Node Identity and Addressing (No Cloud Controller) — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` (revision 13, awaiting owner approval; revision 5 was the last approved revision; revision 13 has had no review, because the hardening loop reached its cap of five iterations at revision 12) |
| Plan ID | `VERIDEX-UNIT-11-NODE-IDENTITY` |
| Plan revision | `13` (revision 1: PR #571 commit `da6d674`; revision 6: PR #577 commit `7a8d91f`; revision 7: `ab68d5e`; revision 8: `52fb639`; revision 9: `2671c7b`; revision 10: `5f13f69`; revision 11: `b72b77d`; revision 12: `ca74a5a`) |
| Standard version | `VERIDEX-PLAN-STANDARD` `2.0.1` |
| Owner | Platform/SRE |
| Approver | Repository owner — approved revision 2 in session 2026-10-08 ("approve rev 2"). Authorizes building D1 and D2 only; D3 and D4 need separate go-ahead. Revision 3 approved in session 2026-10-08 ("approve plan revision 3") with the same authorization scope. Revision 4 approved ("approve fixes and plan rev 4"): authorizes fixing the Tier 2 findings in D1 and D2, writing revision 4, and a Tier 2 re-review. Revision 5 approved ("approve fixes and plan rev 5"): authorizes fixing T2R-1 to T2R-9 and writing revision 5. Revision 6: the owner instructed "fix T3-1 to T3-6 on the #577 branch" (2026-10-09); revision 6 was never approved. Revision 7: the owner instructed "i authorize the rewrite of the plan using context 7" (2026-10-09). Revision 8: the owner instructed "proceed with the best methodology to ensure all fixes done" (2026-10-09) after the review `docs/evidence/unit-11/plan-rev7-review-2026-10-09.md`. Revisions 9 to 13 are the same instruction applied to the iteration 1 to 5 reviews `docs/evidence/unit-11/plan-rev8-review-iteration1-2026-10-09.md`, `plan-rev9-review-iteration2-2026-10-09.md`, `plan-rev10-review-iteration3-2026-10-09.md`, `plan-rev11-review-iteration4-2026-10-09.md` and `plan-rev12-review-iteration5-2026-10-09.md`. Those instructions authorize writing and hardening plan text only. Building D6 to D10, changing the k3s or verify-cluster roles, creating or using a scratch host, and any run against the cluster each need separate owner approval, and D8 and D10 are built only if the owner decides OD-8 "build" |
| Created | 2026-10-08 |
| Last revised | 2026-10-09 (revision 13, from hardening-loop iteration 5 on revision 12, `docs/evidence/unit-11/plan-rev12-review-iteration5-2026-10-09.md` (R12-1 to R12-7, verdict APPROVE AFTER FIXES, no Critical or High finding, reviewer `claude-opus-5-5` verified from its transcript): the parity test 15b also requires that the real config task sits where nothing wraps it in variables, that the install playbooks set no variables, role parameters or environment for the k3s roles, and that the `is_first_server` expression is identical in both files (R12-1); OD-8 and OD-10 state the reduced objective and the rows that change (R12-2); rule 15a also matches looped and `with_*` values, covers more file-writing modules and lists the agent config-directory task (R12-3); matrix and plan stale text corrected (R12-4, R12-5); EG10 and EG13 carry what Sections 8.4 and 15 assign to them (R12-6); open decisions are listed in order (R12-7). The loop stopped at its cap of five iterations, so revision 13 is not reviewed: the edits are text corrections of the reviewer's findings. Revision 12, from hardening-loop iteration 4 on revision 11, `docs/evidence/unit-11/plan-rev11-review-iteration4-2026-10-09.md` (R11-1 to R11-8, verdict APPROVE AFTER FIXES, reviewer `claude-opus-5-5` verified from its transcript, tested on ansible-core 2.21.4): D7 no longer edits the production k3s roles; it owns new `render-config.yml` files that no `main.yml` includes and a parity test that keeps each one equal to the role's real template task, and the move of the real write into the shared file belongs to D8 only (R11-1); rule 15 is split into 15a (D1, valid on today's tree), 15b (D7, parity) and 15c (D8, includes and order), which removes the D1-D7/D8-D6-D1 dependency cycle (R11-2); `no_log` does not hide a failed task's `msg` on 2.21.4, so templated values are banned in the failure messages of the guard tasks and each guard file has a rescue that prints only the checker's `stdout_lines` (R11-3, R11-6); the exemption list of rule 15 is keyed on file, module, task name and exact `dest`, with more path patterns (R11-4); one CLAUDE.md Section 12 summary for D8 and D10 and an expected-change list committed before the check-mode run (R11-5); stale text fixed (R11-7); the new `register`s that `_k3s_restart_expected` needs are stated (R11-8). Revision 11, from hardening-loop iteration 3 on revision 10, `docs/evidence/unit-11/plan-rev10-review-iteration3-2026-10-09.md` (R10-1 to R10-10, verdict REJECT, reviewer `claude-opus-5-5` verified from its transcript, tested on ansible-core 2.21.4 and systemd 259): the drop-in check compares only `*.conf` names so the `backup: true` copy of `override.conf` no longer fails (B) and loops the restore (R10-1); the false claim that a `-vvv` run shows no `K3S_TOKEN` is withdrawn, because the existing installer task prints it, and the exposure becomes a dated residual with evidence captured below `-vvv` (R10-2); freshness waits for `MainPID` to change and `ActiveState` to leave `deactivating` whenever a restart is expected, strips the `@` from `--timestamp=unix` and cites `man systemctl` (R10-3); rule 15 uses exact k3s unit paths, lists the rescue's restore tasks and no longer claims it passes (R10-4); the recovery path for installer-written files is stated as manual and owner-authorized, because `maintain-node.yml` restarts nothing (R10-5); the rescue prints only `.msg` and the checker's `stdout_lines` (R10-6); EG6 needs a model that wrote none of the code whatever the harness (R10-7); new owner decision OD-10 recommends splitting D8 and D10 into their own plan and prototyping on the scratch host first (R10-8); `_k3s_b_started` is reset at the start of the block (R10-9); cross-reference and wording fixes (R10-10). Revision 10, from hardening-loop iteration 2 on revision 9, `docs/evidence/unit-11/plan-rev9-review-iteration2-2026-10-09.md` (R9-1 to R9-7, reviewer `claude-opus-5-5` verified from its transcript, tested on ansible-core 2.21.4): the rescue ends with an unconditional `fail` and its restore tasks are guarded by a fact set at the start of (B), so a failure that is not at (B) cannot be swallowed (R9-1); `daemon-reload` moves before (B) and (B) requires `NeedDaemonReload=no` and compares the drop-in directory on disk, because `systemctl show` is stale until a reload (R9-2); freshness uses `--timestamp=unix`, retries until the unit has started, is split into two retry tasks for agents and skips the `MainPID` rule in check mode (R9-3); the installer runs whenever the unit is not active, not only when k3s is not installed (R9-4); the D8 tasks live in their own task files so rule 15 no longer contradicts the design, and its patterns cover the agent paths (R9-5); the optional-file form printed by `systemctl show` is stated (R9-6); stale text, matrix rows and the independence note are corrected (R9-7). Revision 9, from hardening-loop iteration 1 on revision 8, `docs/evidence/unit-11/plan-rev8-review-iteration1-2026-10-09.md` (R8-1 to R8-13, reviewer `claude-opus-5-5` verified from its transcript, behaviour tested on the pinned ansible-core 2.21.4): the controller render sets owner and group only for the real write (R8-1); the shared task reports `changed` only for the real write and keeps `backup` for it only (R8-2); D7 uses `include_role` with `tasks_from`, and D9 judges each host's own `config.yaml` instead of rendering (R8-3); step (C) no longer requires Ready or the full node set, which would block a first build (R8-4); freshness uses the unit's `ExecMainStartTimestamp` and `MainPID` (R8-5); the snapshot listing covers only `config.yaml*` (R8-6); the existing task order is kept (R8-7); optional environment files, `ExecStartPre` and distro drop-ins are handled (R8-8); every slurp and checker task is `no_log` (R8-9); the restore block, its guard and its residual are specified (R8-10); rule 15 is limited to write tasks on exact paths (R8-11); the scratch host has its own inventory and register (R8-12); every residual-risk row is dated and wording is made consistent (R8-13). Revision 8, from the adversarial review of revision 7, `docs/evidence/unit-11/plan-rev7-review-2026-10-09.md` (R7-1 to R7-13, reviewer `claude-sonnet-5-5` verified from its transcript). Every finding is closed in the plan text and traced to a section, deliverable and test in `docs/evidence/unit-11/finding-closure-matrix-2026-10-09.md`: the shared render file carries no restart notify and the real write notifies through its own task (R7-1); the controller render uses `include_tasks` with `apply` and its own check-mode setting, not `include_role` (R7-2); the node check waits for a fresh node Lease and replaces the old membership test at the existing position (R7-3); the written files are snapshotted and re-compared, the unit check is a whitelist and reads every environment file (R7-4); new tasks report no change (R7-5); the check-mode criterion covers every task and an expected-change list (R7-6); a failed check restores the previous file from `backup: true` (R7-7); C4 reaches Verified only with a scratch-host test (R7-8, new EG13, OD-9); the include in `main.yml` takes no keywords and D9 also reads host files (R7-9); D6 constrains taints and labels (R7-10); the node check asserts the node set and no duplicate address (R7-11); D8 and D10 depend on owner decision OD-8 (R7-12); dated expiries, an exact invariant 6 and OD-7 consequences (R7-13). Revision 7, from `docs/evidence/unit-11/tier2-review-577-head-7a8d91f-2026-10-09.md` (T4-1 to T4-8): D1 static frozen as a drift guard and D6–D10 added. Earlier revisions: see Git history and the review records in `docs/evidence/unit-11/`) |
| Target | netcup production cluster, `kube-system` namespace UID recorded in `verify_cluster_expected_kube_system_uid` (`ansible/inventory/production/group_vars/all.yml`); five inventory hosts in `ansible/inventory/production/hosts.yml` |
| Governing decisions | `docs/Engineering Documents/sequential-service-build-plan-v2.md` (IS-1, deliverable D2, EG2; ledger O42); `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (position 3); `docs/evidence/gate-ledger.md`; `.claude/CLAUDE.md` Sections 2, 5, 12 |
| Parent plan/register | `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (Unit register, unit 11) |
| Supersedes | None. Earlier revisions of this file are in Git history. Historical source: `docs/Engineering Documents/archive/sequential-service-build-plan.md` unit 11 (line 79); historical evidence `docs/evidence/gates/gate-04/closure.md` and `docs/evidence/gates/gate-05/closure.md` stay unchanged |

Planner role: planning agent. Provenance: Claude Code (Sonnet 5.5 for revisions 8 to 13; Opus 5.5 for revision 7). This plan
authorizes nothing. D3 is a read-only live run and needs the owner's go-ahead.
D4 is a destructive drill (CLAUDE.md Section 12) and needs its own explicit
authorization. D8 and D10 change and run the k3s roles, which CLAUDE.md
Section 12 lists as high risk, and need explicit authorization.

Independence note for EG6: models that wrote or reviewed code or text here so
far: Opus 5.5 wrote the original D1 commit `b78034a` and plan revision 7 and
ran the T3 and T4 reviews and the hardening-loop iterations 1 to 5; Sonnet 5.5
wrote the revision 4–6 checker and lint fixes, plan revisions 8 to 13 and the
revision 7 plan review. A review that can
satisfy EG6 for D6–D9 must use a model that wrote none of the code under
review, verified from the saved subagent transcript, whatever the harness (a
change of harness alone does not make a reviewer independent of the model that
wrote the code)
(Section 13).

# Phase NI-1 — Node identity and addressing without a cloud controller

## 1. Objective

Prove, at one tested revision and target, that the cluster works with no cloud
controller manager:

- no node carries the `node.cloudprovider.kubernetes.io/uninitialized` taint,
  and nothing ever needs to clear it;
- every node's name and address come only from the Ansible address register,
  and the repository holds no node or VIP address outside it;
- a change that would give a node a different identity is stopped where it
  takes effect: in the config k3s will read, in the files that start k3s, and
  in the node object the API reports; and
- the kube-vip API VIP moves to another control-plane node when its holder is
  hard powered off, and the cluster returns to full redundancy.

If OD-8 is "stop" or OD-10 is "split", the third bullet above and the
second half of the observable outcome narrow: the deploy-time refusal and the
files-that-start-k3s check move to the later packet, and unit 11 closes on CI
render (D7), `verify-cluster` after the fact (D9), D1 live and the lint (D2).

Observable outcome: CI renders both k3s templates for every inventory host and
fails on any identity drift; the k3s roles refuse to finish when the rendered
config, the written files or the node object disagree with the register; a
read-only `verify-cluster` tag checks the same on a live cluster; a CI lint
rejects any vLAN host address outside the register; a dated failover drill
shows the API back through the VIP within the approved threshold.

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
- Task layout of the k3s roles. `VERIFIED` by reading
  `ansible/roles/k3s-server/tasks/main.yml` and
  `ansible/roles/k3s-agent/tasks/main.yml` on 2026-10-09:
  server order is an identity assert (hostname equals `inventory_hostname`,
  `private_ip` set); directories; audit policy template; resolver file copy;
  the config template task (`dest: "{{ k3s_config_file }}"`, mode `0600`,
  `notify: restart k3s`); the installer (`curl ... | sh -` with
  `INSTALL_K3S_VERSION`, `INSTALL_K3S_SKIP_START`, `K3S_TOKEN`); the systemd
  drop-in directory; the drop-in `override.conf` by `ansible.builtin.copy`
  (`notify: restart k3s`); `daemon-reload`; start; `meta: flush_handlers`;
  the `/healthz` and node-registration waits; a node-address membership assert
  (`private_ip` in the node's addresses and `ansible_host` not); certificate and
  etcd checks. The agent role has the same identity assert, a config template
  (`notify: restart k3s-agent`), the installer with `K3S_URL`, a drop-in, a
  start without waiting, `flush_handlers`, a registration wait delegated to the
  first server, a label task and a version check; it has no address check after
  restart. `is_first_server` is set by `set_fact` in `roles/k3s-server`
  (and in `cilium`, `coredns`, `kubevip`, `etcd-s3-backup`, `argocd-bootstrap`
  and `verify-cluster`, each for its own use). Both install playbooks run
  `serial: 1` with `any_errors_fatal: true`.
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
  `ASSUMED` (the review's recollection of the installer, not read here); D8
  therefore reads every environment file the unit lists instead of naming one.
- Ansible variable precedence, `DOCUMENTED` (Context7
  `/ansible/ansible-documentation`,
  `docs/docsite/rst/playbook_guide/playbooks_variables.rst`): 22 levels, from
  role defaults up to extra vars; registered vars, `set_fact`, role and include
  parameters, task and block vars, `include_vars` and extra vars all override
  inventory. Several exist only while a play runs, so no scan of repository
  files can list every source of a variable. This is the root cause of
  findings T3-1 to T3-4 and T4-1 to T4-5.
- `ansible.builtin.template` supports `validate` (a command run on the managed
  host against the rendered temporary file) and `backup` (keep the previous
  file). `DOCUMENTED` (Context7 `/ansible/ansible` devel
  `lib/ansible/modules/template.py`, which extends the `validate` and `backup`
  fragments, and the 2.10 template and copy module pages). Not yet tried with
  2.21.4.
- Behaviour first reported by the plan reviewer on ansible-core 2.20.1 in WSL
  and re-tested on the pinned 2.21.4 by the hardening-loop reviewers of
  iterations 1 to 4 (so each is `VERIFIED` by a reviewer's run, not by the
  planner; D7 and D8's tests re-prove them): under `--check`, `tempfile` is
  skipped and a delegated `template` does not write its file; `delegate_to` is
  not a valid attribute of `include_role`; `include_role` with `apply:` loads
  role defaults and inventory variables; `tempfile` and `file state=absent`
  report `changed` on every run unless `changed_when: false` is set.
  `become: false` in `apply` overrides the play's `become: true` (tested; a
  controller that needs a sudo password was not tested).
- Review history. D1 and D2 have had four adversarial reviews
  (`tier2-review-d1-d2-2026-10-08.md` T2-1..14, `tier2-rereview-d1-d2-2026-10-08.md`
  T2R-1..9, `tier3-review-577-2026-10-09.md` T3-1..8,
  `tier2-review-577-head-7a8d91f-2026-10-09.md` T4-1..8) and plan revision 7 one
  (`plan-rev7-review-2026-10-09.md` R7-1..13), all under
  `docs/evidence/unit-11/`. Each fixed round of the static source checks
  exposed new bypasses. `VERIFIED` from those records.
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
  entries therefore name owners but enforce nothing (T4-7, OD-6).
- No disposable systemd host exists in the repository's tooling. `UNKNOWN`
  whether the owner has one; EG13 and C4's Verified state depend on it (OD-9).

## 3. Scope

In: D1-D10. Out: kube-vip image
digest pinning, continuous alerting, any change to the values k3s or kube-vip
is configured with. D8 and D10 are built only if owner decision OD-8 is
"build".

D8's mechanics were changed by each of four review iterations (R7 to R11
findings), and two iterations found fixes that failed when run. They are a
design hypothesis until the scratch-host prototype (EG13) has run them. Any
change the prototype requires is made by a plan revision before D8 is built,
not during the build. Owner decision OD-10 recommends splitting D8 and D10 into
their own plan.

### 3.1 In Scope

- D1: the read-only node identity checker's static mode (a drift guard with a
  frozen rule set) and live mode, its tests, the committed mutation runner and
  the CI step. Remaining D1 work is the T4-6, T4-8 and rule 15a items in
  Section 8.4.
- D2: the address-register lint, its allowlist, the three production literals
  removed, the nickname script reading the register first, the committed
  mutation runners, and CODEOWNERS entries.
- D3: one retained, read-only live run of D1 and of `verify-cluster` tags
  `gate4,gate5` against the locked target.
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
  includes `render-config.yml` until D8, so D7 changes no production role. The
  template task in `render-config.yml` is a copy of the role's real config
  template task, and a parity test (rule 15b) fails when the two differ in any
  option other than `dest`, `owner`, `group`, `backup`, `register`,
  `changed_when`, `diff` and `notify`. The parity test (15b) also fails when
  (a) the real config task is wrapped in a `block:` that carries `vars`,
  `environment` or `module_defaults`, (b) either install playbook sets `vars`,
  `vars_files`, role parameters or `environment` for the k3s roles (today they
  set none; `VERIFIED`), or (c) the `is_first_server` expression in
  `main.yml` differs from the one in `render-config.yml`. D7 never runs
  `main.yml`, so without these three conditions it could pass while the deploy
  renders a different identity. The reviewers' attack inputs become fixtures of
  this job.
- D8 (only if OD-8 is "build"): deploy-time checks in `roles/k3s-server` and
  `roles/k3s-agent`, in the order of Section 8.1:
  (A) render on the controller with the real deploy-time values and run D6
  `rendered` before any write;
  (B) after the role's last file write and the existing `daemon-reload`,
  require `NeedDaemonReload=no`, run D6 `host` on the node, then
  record a snapshot (SHA-256 of `config.yaml`, the unit, the drop-in and every
  environment file, the names of `config.yaml*` (without the `backup: true`
  copies) and the `*.conf` names of the unit's drop-in directory);
  (C) after the restart and the existing registration wait, replace the old
  node-address membership assert with an exact check of this node's object,
  its freshness (later than the unit's own start time, read as a Unix
  timestamp) and the uniqueness of its address, without requiring Ready or the
  full node set;
  (D) after (C), snapshot again and fail if anything differs from (B);
  and a rescue that restores the previous config and drop-in from
  `backup: true` copies when (B) fails. D8 is also the deliverable that moves
  the real config write into the shared `render-config.yml` (and adds the
  restart-request task) and that adds a `register` to the audit-policy,
  resolver and `override.conf` tasks, which have none today, so that
  `_k3s_restart_expected` can be computed (R11-8). It changes no rendered
  value.
- D9: the node-object check (with Ready and the full node set, which D8 (C)
  cannot require during a build) and a read-only host check (D6 `host`, which
  applies D6 `rendered` to each host's own `config.yaml`; no render) in
  `roles/verify-cluster` under tag `gate4`, for every node, so a read-only
  `verify-cluster` run after Cilium proves invariants 1, 2 and 7 without
  converging anything.
- D10 (only if OD-8 is "build"): the rollout of D8 to the cluster: a check-mode
  run (`--check --diff`) of both install playbooks with an empty `changed` set
  for every task of both roles, or only changes on an expected-change list that
  is committed to the repository and approved by the owner before the
  check-mode run; then a
  normal run under the existing `serial: 1` and `any_errors_fatal: true`; then
  a second normal run that reports no change from the new tasks; with retained
  evidence.

### 3.2 Out of Scope

- Pinning the kube-vip image by digest (owner decision OD-4, its own change).
- A continuous alert for the taint or address drift. Needs kube-state-metrics
  (unit 32) and VMAlert (unit 29); recorded in Section 15.
- Any change to the values in the k3s or kube-vip configuration. D8 adds checks
  and a restore path around the existing tasks and moves the config template
  task into a shared file; it changes no rendered value.
- New D1 static rules beyond the items in Section 8.4. After four reviews,
  static source checks are a drift guard, not the control.
- Enforcing code-owner review in branch protection (OD-6).
- Pruning the `backup: true` copies that D8 keeps on each node.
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
- Skipping the D10 check-mode run, or running D10 without the check-mode result
  in Section 3.1.
- Adding `ignore_errors`, `failed_when: false` or a skip tag to a D8 or D9
  assert to get a run through. A failing assert is fixed at its cause or the
  change is reverted.
- Writing a second copy of the D6 rules in Ansible `assert` expressions. D8 and
  D9 call D6 on the controller so there is one rule set.
- Putting `vars`, `loop`, `when`, `with_*`, `notify` or `apply` keywords on the
  `include_tasks` of `render-config.yml` inside a role's `main.yml`. Only the
  controller-side includes (D7 through `include_role`, D8 (A) through
  `include_tasks` with `apply`) set them.
- Using `include_role` together with `delegate_to` (not a valid attribute);
  inside a role D8 (A) uses `include_tasks` with `apply`, and D7, a playbook,
  uses `include_role` without delegation.
- Reading an environment file with a plain `slurp` before `stat`ing it, or any
  `slurp`, snapshot or checker task without `no_log: true`.
- Capturing D10 or EG13 evidence at verbosity 3 or higher (`-vvv`), which prints
  the installer task's `K3S_TOKEN` command line.
- Running D8 or D10 on the cluster before the scratch-host test (EG13) passes.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| P1 Node identity drift guard (static) | Platform/SRE | Every CI run | k3s templates; files under `ansible/` | Pass/fail report | CI failure | `NEW` (D1) |
| P2 Node identity check (live) | Platform/SRE | Operator run (D3, D4) | `kubectl get namespace kube-system -o json`; `kubectl get nodes -o json`; `hosts.yml`; `group_vars/all.yml` | Pass/fail report, no credentials | Operator; unit stays below Verified | `NEW` (D1) |
| P3 Address-register lint | Platform/SRE | Every CI run | Tracked files; register CIDR; allowlist | Pass/fail | CI failure | `NEW` (D2) |
| P4 kube-vip VIP failover | Platform/SRE (Ansible `roles/kubevip`) | Lease holder loss | Lease `plndr-cp-lock` | New holder announces the VIP by ARP | Operator; Section 9 | Unchanged; proved by D4 |
| P5 CI render of the k3s config | Platform/SRE | Every CI run that touches `ansible/`, `scripts/check-node-identity.py` or the job itself | Real inventory; `render-config.yml` (parity-checked copy of the real template task); pinned ansible-core | One rendered config per host and a D6 verdict for each | CI failure | `NEW` (D7) |
| P6 Deploy-time identity guard | Platform/SRE (Ansible `roles/k3s-server`, `roles/k3s-agent`) | Every run of the install playbooks | Rendered config; written files; node object | Play continues, or fails before restart ((A), (B)) or after it ((C), (D)) on the first node | Operator; rollout stops (`serial: 1`, `any_errors_fatal`) | `NEW` (D8, only if OD-8 "build") |
| P7 Read-only identity verification | Platform/SRE (`roles/verify-cluster`) | `verify-cluster.yml --tags gate4` | Node objects; host files; inventory | Pass/fail | Operator | `CHANGED` (D9) |

## 5. Invariants

1. No node carries the `node.cloudprovider.kubernetes.io/uninitialized` taint,
   at any effect, at any time after it joins.
2. The set of node names equals the set of inventory hosts in `k3s_servers` and
   `k3s_agents`, and each node's only `InternalIP` is its inventory
   `private_ip`. No node reports an `ExternalIP` or a `providerID`, and no
   other node object carries that address. D3 and D9 verify the whole set and
   Ready after Cilium; D8 (C) checks this node and uniqueness only, because
   nodes join one at a time and agents cannot be Ready before Cilium.
3. Every node and VIP address lives only in the address register. No tracked
   file outside `docs/` holds a vLAN host address unless the allowlist names
   the file, the literal and a reason, and only test fixtures may be listed.
4. Inventory addresses are unique, sit inside the register's node block, and
   the VIP sits inside the register network but outside the node block.
5. Exactly one control-plane node holds the VIP lease, and the API answers
   through the VIP, before and after a holder loss.
6. No check in this unit changes the cluster or the repository. D1, D2, D3 and
   D9 write nothing. D7 and D8 write only to a private temporary directory
   (mode `0700`) that they remove; D8 also writes what the k3s roles already
   write, plus `backup: true` copies of the config and drop-in on a node.
7. The effective k3s configuration on every node is exactly what its role
   renders: one `config.yaml` that passes D6 for that host, no
   `config.yaml.d` directory, a unit whose `ExecStart` is exactly `k3s server`
   or `k3s agent`, only the reviewed drop-in, and no `K3S_` name outside the
   reviewed list in its environment files.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | A read-only checker's static drift guard passes the repository, its live mode passes correct node JSON, and each fails its planted faults | Code + test | Platform/SRE | `scripts/check-node-identity.py`, `tests/test_check_node_identity.py`, `tests/mutation/run_mutants.py`, `tests/mutation/mutants_check_node_identity.py`, `scripts/requirements-lint.txt`, `.github/workflows/ci.yml` | None | B | M | Test Designer (not the D1 builder) | Baseline pass; one mutation per D1 check in Section 8.4; malformed input, duplicate keys and unreadable files exit 2; no surviving mutant | Coded (verification tooling) | EG1, EG6 | Unit test, mutation output and CI log at merged SHA; `unit` | Revert the PR | Every D1 check has a failing mutation; no survivor; static mode passes from a clean checkout in CI |
| D2 | CI rejects any vLAN host address outside the register, and no production literal remains | Code + test + fix | Platform/SRE | `scripts/lint-address-register.py`, `scripts/address-register-allowlist.txt`, `tests/test_lint_address_register.py`, `tests/test_netcup_set_nicknames.py`, `tests/mutation/mutants_lint_address_register.py`, `tests/mutation/mutants_netcup_set_nicknames.py`, `.github/workflows/ci.yml`, `.github/CODEOWNERS`, the three files in Section 2 | D1 | B | M | Test Designer (not the D2 builder) | Baseline pass; mutations for rules 9–11; stale allowlist entry fails; the nickname script reads the register before any write; no surviving mutant | Coded | EG2, EG6 | Unit test, mutation output and CI log at merged SHA; `unit` | Revert the PR | Lint passes on main with only fixture entries allowlisted; no survivor |
| D3 | The live cluster passes the checker and the VIP checks at the locked target | Evidence | Platform/SRE | `docs/evidence/unit-11/d3-live-<UTC date>.md` | D1 | B | M | Verifier (read-only) | D1 live mode; `verify-cluster.yml --tags gate4,gate5` | Verified (part) | EG3, EG4 | Evidence file; `live_runtime` | Nothing to revert (read-only) | Both runs PASS at a recorded target UID, SHA and UTC window |
| D4 | The API returns through the VIP after a hard power-off of the holder, and identity holds after recovery | Evidence (drill) | Repository owner (power action); Platform/SRE (observation) | `docs/evidence/unit-11/d4-failover-<UTC date>.md` | D1, D3 | A | L | Repository owner (Tier 4) | Sustained VIP probe; new holder; node rejoins; 3 etcd voters; D1 live mode after recovery | Verified | EG5 | Evidence file; `live_runtime` | Power the node back on (Section 14) | Interruption within the OD-2 threshold and every post-recovery check PASS |
| D5 | The unit has a closure record and a correct register row | Closure record | Platform/SRE | `docs/evidence/unit-11/closure-<UTC date>.md`, addendum register | D1–D4, D6, D7, D9 and (if built) D8, D10 | C | S | Repository owner | Static check against standard Section 10 | Verified (recorded) | EG7 | Closure record; `static` | Append a reopen record; never edit | Every Section 10 field present; register row matches the record |
| D6 | One rendered k3s config and the files on one node can each be judged by a single rule set | Code + test | Platform/SRE | `scripts/check-node-identity.py` (`rendered` and `host` modes), `tests/test_check_node_identity.py`, `tests/mutation/mutants_check_node_identity.py` | D1 | B | M | Test Designer (not the D6 builder) | Baseline pass on renders of the real templates and on a fixture host tree; one failing case per rule R1–R10 in Section 8.4; every T3 and T4 render result fails; malformed YAML, duplicate keys, a non-mapping and an unreadable file exit 2; zero surviving mutants | Coded (verification tooling) | EG8, EG6 | Unit test and mutation output at merged SHA; `unit` | Revert the PR | Every rule has a failing case; no survivor |
| D7 | CI renders both templates for every inventory host with the pinned ansible-core and rejects identity drift, without changing any production role | Code + CI + test | Platform/SRE | `ansible/roles/k3s-server/tasks/render-config.yml` (new, not included by `main.yml`), `ansible/roles/k3s-agent/tasks/render-config.yml` (new, same), `ansible/playbooks/render-k3s-config.yml`, `scripts/render-k3s-config.sh` (or `.py`), `tests/fixtures/unit-11-render/`, `.github/workflows/ci.yml`; neither role's `main.yml` is edited | D6 | B | M | Test Designer (not the D7 builder) | Baseline: the real tree renders five configs and all pass; each reviewer attack applied to a temporary copy of the repository (T3-1 to T3-4, T4-1 to T4-5 where they reach a render) makes the job fail; the parity test (rule 15b) passes on the real tree and fails on a planted difference in a template option; the job needs no network and no host; a second run reports no change from the new tasks | Coded | EG9, EG6 | CI log at merged SHA; attack fixture results; `integration` | Revert the PR (removes the job and the two new task files; no role was changed) | Real tree passes; every applicable attack fixture fails; the parity test works both ways; runs from a clean checkout with only `ansible/requirements-python.txt` |
| D8 | The k3s roles stop before restart when the rendered or written files are wrong, and stop after restart when this node's object, its freshness or its address uniqueness is wrong, and restore the previous file | Ansible role change + test | Platform/SRE | `ansible/roles/k3s-server/tasks/main.yml`, `ansible/roles/k3s-agent/tasks/main.yml`, the render task files from D7, `tests/fixtures/unit-11-render/`, `tests/fixtures/unit-11-host/` | D6, D7 | A | L | Test Designer (not the D8 builder) | Controller tests: (A) cases (attack fixtures, check mode on and off, temp directory removed after a failing run); synthetic node JSON for (C); scratch-host tests (EG13) for (B), (D) and the restore | Coded | EG10, EG13, EG6 | Test output at merged SHA; `integration` and `isolated_runtime` | Revert the PR | Every case fails at the expected step; a clean run reports no change from the new tasks; the restore test passes |
| D9 | `verify-cluster --tags gate4` proves invariants 1, 2 and 7 for every node, read-only | Ansible role change + test | Platform/SRE | `ansible/roles/verify-cluster/tasks/main.yml` | D6 | B | M | Test Designer | Synthetic node JSON as in D8 (C) plus Ready and the full node set; fixture host tree through D6 `host` (D6 `rendered` on the host's own `config.yaml`); an incomplete set and a not-Ready node fail D9 | Coded | EG11, EG6 | Test output at merged SHA; `integration` | Revert the PR | Each fault fails the tag; a clean node list and tree pass |
| D10 | D8 is live on every node without changing the k3s configuration | Rollout + evidence | Repository owner (authorization); Platform/SRE (run) | `docs/evidence/unit-11/d10-rollout-<UTC date>.md` | D8, D9, D3, EG13 | A | L | Repository owner (Tier 4) | Check-mode run (Section 3.1), then the normal run on every node, then a second normal run, then D3 repeated | Verified (part) | EG12 | Evidence file; `live_runtime` | Revert D8, run both install playbooks in check mode to confirm no drift (Section 14) | Check-mode result as Section 3.1; normal run PASS on all five nodes; second run reports no change from the new tasks; D3 repeat PASS |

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
inside a playbook, not as a workload. D3, D9 and D10 observe them directly.
C3: applicable for the `kube-vip-ds` DaemonSet (desired = ready = 3). The
EndpointSlice part is `N/A`: there is no Service; the VIP is announced by ARP
and proved by API health through the VIP (EG4).

### 7.6 Verified

C1 and C2 by EG3 and, after a reboot, EG5. C3 by EG4 and EG5. C4 by EG10,
EG13 (failure paths on a scratch host) and EG12 (the clean path live). C4 is
`Verified` only when all three pass. If OD-8 is "stop", C4 is removed from
this unit's required capabilities. If OD-8 is "build" but there is no scratch
host (OD-9), C4 stays at `Coded` at most and the unit's closure says so.
Nothing is Verified today.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| C1 No-CCM node initialization (no uninitialized taint) | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | k3s templates at `origin/main`; EG3, EG5 pending |
| C2 Node names and addresses only from the register | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | Templates, `hosts.yml`, `all.yml`; EG2, EG3 pending |
| C3 kube-vip API VIP and failover | Yes | Yes | N/A | N/A | No | No | `Verified` | `Coded` | `roles/kubevip`; EG4, EG5 pending |
| C4 Deploy-time node identity guard in the k3s roles | Yes | No | N/A | N/A | N/A | No | `Verified` (only if OD-8 "build") | `Specified` | This plan; D8, EG10, EG12, EG13 pending |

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
- Why revision 7 and 8 change the control. Ansible resolves a template variable
  from 22 precedence levels, several of which exist only during a run, and k3s
  merges `config.yaml`, its drop-in directory, CLI arguments and the
  installer's environment files (Section 2). A checker that reads repository
  text has to predict all of that, and four reviews each found a new gap. The
  control therefore checks the three places where the result is concrete:
  1. **The rendered config** (D6 `rendered`). D7 renders every host through a parity-checked copy of the
     shared task file in CI with the pinned ansible-core and the real
     inventory, so variable precedence and template options are Ansible's own.
     D8 (A) renders on the controller at deploy time with the real values.
  2. **The files k3s starts from** (D6 `host`). After the role's last file
     write, D8 (B) reads the written `config.yaml`, requires that
     `config.yaml.d` does not exist, reads the unit file and every drop-in and
     environment file it names, and applies the whitelist in R8. Any writer, by
     any task, is caught here, including `lineinfile` and `copy` (T4-1) and
     override units built from comments or Jinja (T4-4, T4-5). D9 runs the same
     read-only check on demand.
  3. **The node object** (D8 (C) for this node; D9 and D1 live for the
     whole set). Checked after the restart and fresh. This is the outcome every bypass must
     change to matter, so it catches what 1 and 2 miss.
  D1 static stays as a cheap drift guard that fails early in CI with its rule
  set frozen. It is not the control.
- One rule set. D6 is two modes of the existing checker. D7, D8 and D9 all run
  it on the controller (`delegate_to: localhost`, `become: false`) with content
  on standard input (D9) or a `0600` temporary file (D7, D8), so there is one rule set and no
  second copy in Ansible expressions. The checker needs PyYAML and Jinja2 on
  the controller; ansible-core itself depends on both (reported by the reviewer
  from the ansible-core 2.20.1 metadata; D8 pins and checks them through
  `ansible/requirements-python.txt`). That the controller holds this
  repository's checkout is `ASSUMED`; the tasks locate the script from
  `playbook_dir`, and a missing script fails the play. D6 takes the register
  as a flag (`--register-file`, default the production `all.yml`) so a scratch
  inventory can be judged against its own register (EG13).
- The shared render file (R7-1, R7-2, R7-9, R8-1, R8-2, R8-3, R11-1). Items
  marked "tested" were tested by the iteration 1 reviewer on ansible-core
  2.21.4, the pinned version, and are re-proved by D7 and D8's tests. Stages:
  with D7 only, `render-config.yml` exists in each role but no `main.yml`
  includes it, the real write stays where it is today and a parity test keeps
  the copy equal to it (rule 15b); with D8, `main.yml` includes the file, the
  copy becomes the real write and rule 15c replaces the parity test.
  - `roles/<role>/tasks/render-config.yml` holds the one
    `ansible.builtin.template` task for `config.yaml` and, for the server, the
    `set_fact` of `is_first_server` that the role sets today. The task is:
    `dest: "{{ k3s_render_dest | default(k3s_config_file) }}"` (agent:
    `k3s_agent_config_file`); `owner` and `group`: `"{{ omit if k3s_render_dest
    is defined else 'root' }}"` and `mode: "0600"` (a render with `become:
    false` cannot chown; tested); `backup: "{{ k3s_render_dest is not defined
    }}"`; `register: _k3s_config_write`; `changed_when:
    _k3s_config_write.changed and k3s_render_dest is not defined` (so a render
    reports ok on every run while the real write still reports changed and
    notifies; tested); `diff: false`; and no `notify`. `diff: false` also hides
    the real write's diff in a `--check --diff` run, so D10 judges the `changed`
    state, not diff text. `is_first_server` is also set by other roles for
    their own use (Section 2); the render file is the only place inside the
    k3s roles that sets it, and the plan does not claim more.
  - A role's `main.yml` includes it with `include_tasks:` and no other keyword
    (Section 3.3), at the position of the current config write. Directly after
    it, a task `Request k3s restart when the config changed` has
    `ansible.builtin.debug`, `changed_when: _k3s_config_write is changed` and
    `notify: restart k3s` (agent: `restart k3s-agent`). So the real write
    notifies exactly as before (first install, a change, `--check`, not on an
    unchanged rerun, not when the write fails; tested), and the controller
    render, which never runs that task, never does.
  - D8 (A), inside the role, includes the same file with `include_tasks:
    render-config.yml`, `vars: {k3s_render_dest: <temp>/config.yaml}` and
    `apply: {delegate_to: localhost, become: false, check_mode: false}`.
    Inside the role, role defaults and inventory variables are already loaded,
    `inventory_hostname`, `private_ip` and `is_first_server` resolve for the
    original host, and `apply: {check_mode: false}` writes in a `--check` run
    while the real write keeps respecting check mode (all tested). No
    `include_role` and no `delegate_to` on an include is used here.
  - D7, a playbook, cannot use a bare `include_tasks` of a role's file (the
    role's `templates/` is not searched and role defaults are not loaded;
    tested). It uses `include_role: {name: k3s-server | k3s-agent, tasks_from:
    render-config}` with `connection: local`, no delegation and the same
    `vars`. `include_role` is banned only together with `delegate_to`
    (Section 3.3).
  - D9 does not render. It judges each host's own `config.yaml` with D6
    `rendered` directly (the rules in R1–R10 apply to any config, not to a
    comparison with a render), because `verify-cluster` loads only the server
    defaults, through `include_vars`, which override inventory variables and so
    would give a different render from the deploy (tested).
  - The temporary directory comes from `ansible.builtin.tempfile` with
    `check_mode: false` and `changed_when: false`, followed by an explicit `file`
    task setting mode `0700` (`tempfile` has no `mode` option; `mkdtemp`
    already gives `0700`, `DOCUMENTED`/`ASSUMED`), and is removed in an
    `always:` block with `changed_when: false`.
- Order inside each role (server and agent), new steps in capitals. The real
  server order is facts, directories, audit policy, asserts, resolver file,
  config write, installer, drop-in directory, `override.conf`, `daemon-reload`,
  start, `flush_handlers`, waits (`VERIFIED`, Section 2). The existing order is
  not changed: the existing `daemon-reload` already follows `override.conf`
  (server `main.yml` line 217), and (B) is placed after it, because `systemctl
  show` reports the loaded state, which is stale until a reload (R9-2). A
  reload restarts nothing and changes no file.
  Existing identity assert → (A) at the top of the role, in its own task file
  `guard-render.yml`: tempfile, controller render, D6 `rendered` on the result,
  so that nothing has been written to the node yet and a failure leaves
  nothing on disk → the existing tasks in their existing order, with the
  config write replaced by the shared include and the restart-request task, and
  with `backup: true` on the `override.conf` copy → the existing `daemon-reload`
  → (B) in its own task file `guard-files.yml`, which first sets the fact
  `_k3s_b_started: true`, then runs D6 `host` on the node and records
  SNAPSHOT 1 → start → read `systemctl show -p MainPID,ActiveState` and record
  it (`check_mode: false`) → `meta: flush_handlers` → the existing `/healthz`
  and registration waits → (C) in `guard-node.yml`, which replaces the existing
  membership assert at that position → (D) SNAPSHOT 2, compared with
  SNAPSHOT 1. No task that writes a k3s file may sit between (B) and (D); a
  test and rule 15c enforce that. The `systemd enabled: true` of
  the start task and the handler change symlinks under
  `multi-user.target.wants`, which no snapshot covers, so they are allowed.
  The server's own registration wait runs locally on the server; an agent's
  runs delegated to the first server (`VERIFIED`), and (C) follows the same
  split. `meta: flush_handlers` must stay outside the restore block (tested by
  the iteration 2 reviewer).
- What (B) checks (R8, a whitelist), after the existing `daemon-reload`:
  - `config.yaml` exists and passes D6 `rendered` for this host; the directory
    `config.yaml.d` does not exist; no other file in `/etc/rancher/k3s/` is
    named `config.yaml*` except the `backup: true` copies (Ansible names them
    `<name>.<pid>.<YYYY-MM-DD@HH:MM:SS>~`; tested by the iteration 3 reviewer).
  - The unit: `systemctl show -p NeedDaemonReload,
    FragmentPath,DropInPaths,ExecStart,ExecStartPre,Environment,EnvironmentFiles`
    must report `NeedDaemonReload=no` (else FAIL), then `FragmentPath` and each
    path are read directly with `slurp`, not `systemctl cat`. `ExecStart`
    normalises to exactly the k3s binary plus `server` or `agent` and nothing
    else; `ExecStartPre` is exactly the installer's reviewed set recorded by
    EG13; `DropInPaths` is the reviewed `override.conf` plus any distro-wide
    drop-in recorded by EG13, and `override.conf` has only the directives
    `OOMScoreAdjust`, `LimitNOFILE`, `Restart` and `RestartSec`; `Environment`
    is empty. The `*.conf` files in the unit's drop-in directory on disk
    (`/etc/systemd/system/<unit>.service.d/`, with the unit name from
    `k3s_service_name` or `k3s_agent_service_name`) must equal the reviewed
    set; only `*.conf` names count, because systemd loads only those, and the
    `backup: true` copy of `override.conf` (`override.conf.<pid>.<date>~`) is
    not a `*.conf` file. A drop-in that `DropInPaths` has not loaded yet
    therefore cannot hide, and a legitimate `override.conf` change on a correct
    node still passes (R10-1; EG13 plants exactly that case).
  - Environment files: `systemctl show` prints each as `EnvironmentFiles=<path>
    (ignore_errors=yes)` for an optional file and `(ignore_errors=no)` for a
    required one, not with a leading `-` (tested by the iteration 2 reviewer).
    Each entry is `stat`ed first. A missing optional file counts as empty; a
    missing required file is a FAIL. Each file that exists is read and every
    name in it must be on the reviewed list (`K3S_TOKEN`; on agents `K3S_URL`,
    whose value must equal `k3s_agent_join_url`; proxy variables the installer
    may copy are added only after the scratch-host run shows them) and nothing
    else. The manager-level `DefaultEnvironment` (`systemctl show
    --property=DefaultEnvironment`) must hold no `K3S_` name.
  - The exact unit shape (binary path, argument form, `ExecStartPre`, drop-ins
    and env file names, which env files are optional, whether the installer
    already reloads systemd) is `ASSUMED` until the scratch-host run (EG13)
    records it; the whitelist is then fixed by a reviewed edit, and an unknown
    shape fails closed.
  - Output hygiene (R8-9, R10-2, R10-6). Every task of (A), (B), (C) and (D)
    that reads `config.yaml`, an environment file, a snapshot or the checker's
    input sets `no_log: true`. A failing `no_log` task hides the checker's own
    `FAIL:` lines, so the rescue prints exactly two things and nothing else from
    `ansible_failed_result`: its `.msg`, and its `stdout_lines` when the failed
    task is a D6 checker task (the checker's output is redaction-safe by
    design; Section 8.3). `ansible_failed_result` also holds the uncensored
    `stdout`, `stderr` and `cmd`, so no rescue task may template more than
    those two. A test proves `K3S_TOKEN` and any `etcd-s3-*` value are absent
    from the output of a failing run for a failure at each (B) task, in a run
    where the installer task is skipped and at verbosity below 3. At `-vvv`
    Ansible prints the installer task's `K3S_TOKEN=<value>` command line
    whether or not `no_log` is set (tested by the iteration 3 reviewer; the
    existing installer task does this today and this plan does not change it),
    so D10 and EG13 evidence is captured at verbosity below 3 and the exposure
    is a dated residual risk (Section 15).
- Failure messages (R11-3, R11-6). On ansible-core 2.21.4 `no_log: true` hides
  a task's result body but not the `msg` of a failing `assert` or `fail`, which
  is printed at the default verbosity as `Task failed: Action failed: <msg>`
  (tested by the iteration 4 reviewer on `assert`, a looped `assert`, `fail`,
  `slurp` of a missing path and an `assert` inside a rescued block). So no task
  of (A) to (D) or of a rescue templates a secret, a file content or a token
  into a `msg` or `fail_msg`: those messages name only the node, the check and
  the file path. A failing `no_log` command shows only its return code, so each
  guard file has its own `rescue:` that prints only the checker's
  `stdout_lines` (the checker's output is redaction-safe by design) and
  re-fails; the (D) comparison is an `assert` on hash strings and file names
  (not secret), without `no_log`, whose message names the files that differ.
  The leak test covers a failure at each task of (A), (B), (C), (D) and the
  rescues.
- What (C) checks, deliberately less than the cluster-wide invariant, because
  nodes join one at a time and the agent role must not wait for Ready (no CNI
  until Cilium; see the header of `ansible/roles/k3s-agent/tasks/main.yml`):
  for this node, exactly one node object by name, with exactly one `InternalIP`
  equal to `private_ip`, no `ExternalIP`, empty `providerID`, no uninitialized
  taint (any effect); for the cluster, no node name outside the inventory and
  no other node object reporting this node's address. A server reads through
  its own `k3s kubectl`; an agent's read is delegated to the first server, as
  the existing registration wait is. (C) does not require Ready and does not
  require the node-name set to equal the inventory set; D9 and D3, which run
  after Cilium, do both (invariant 2).
  - Fresh (R8-5, R9-3, R10-3). A restart is expected when any task that
    notifies the restart handler (the config write, `override.conf`, the audit
    policy and the resolver file) reported `changed`; a fact
    `_k3s_restart_expected` records that before the flush. On the node, after
    `flush_handlers`, run `systemctl show --timestamp=unix -p
    ExecMainStartTimestamp,MainPID,ActiveState` for the k3s unit and retry
    (`check_mode: false`) until all of these hold: `MainPID` is not `0`;
    `ActiveState` is not `deactivating`; the timestamp is set; and, when
    `_k3s_restart_expected` is true and the run is not a `--check` run,
    `MainPID` differs from the value recorded before the flush. Reading the
    values without that condition returns the old process for about 4 seconds
    after a `restart --no-block` of a notify unit (`ActiveState=deactivating`,
    old `MainPID`, old timestamp; tested by the iteration 3 reviewer), which
    would let the Lease comparison use the old epoch. `--timestamp=unix` prints
    `ExecMainStartTimestamp=@<epoch>` with a leading `@`, which the task strips;
    the default output is in the host's local time zone and whole seconds and
    cannot be parsed by Python `%Z` (tested). `--timestamp=` was added in
    systemd 251 (`DOCUMENTED`, `man systemctl`), and Ubuntu 24.04 ships 255
    (`ASSUMED` for the node image; EG13 records it, and an unsupported option
    fails closed). A second retry task, delegated for an agent as above, then
    waits for the node's Lease (`kube-node-lease/<node>`) `renewTime` and the
    node's Ready condition `lastHeartbeatTime` to be later than that epoch (two
    reads on two hosts cannot be one `until` loop for an agent). When no restart
    is expected, the epoch is that of the unchanged process and (C) checks the
    current object only; the plan does not call that a restart check. Both
    retries stay within the existing registration budget and fail, never pass,
    if no fresh value appears. That a fresh Lease renew follows the kubelet's
    first status sync, that kubelet patches node status at start, and that an
    agent's `restart --no-block` has taken effect by the time `MainPID` is read
    are `ASSUMED` until D8's tests and D10 show them.
- What (D) checks: SHA-256 of `config.yaml`, the unit file, `override.conf` and
  every environment file, the sorted names of `/etc/rancher/k3s/config.yaml*`
  (without the backup copies), and the sorted `*.conf` names of the unit's
  drop-in directory on disk, equal SNAPSHOT 1. The listing deliberately covers
  only those names, never `k3s.yaml` (k3s writes it on first start), mtime or
  size. A difference means something wrote a k3s file during the restart; the
  play fails and names the file.
- Restore (R7-7, R8-10, R9-1, R9-4, R10-9). A `block:` spans the shared config
  write through `override.conf`, the `daemon-reload` and step (B); the
  installer (which writes the unit and environment file) sits inside the span,
  and `flush_handlers` sits outside it. The first task of the block sets
  `_k3s_b_started: false`, because a fact set in one play is still true in the
  next (tested), and the first task of (B) sets it to `true`. The `rescue:` has
  two parts. First, restore tasks, each guarded by `_k3s_b_started` (so the
  guard covers every (B) task, not one task name) and by that write's
  registered result having `backup_file` defined (returned only when the file
  changed and an older file existed; tested): they copy the backup back over
  `config.yaml` and `override.conf` with `remote_src: true` and run a
  `daemon-reload`. Second, and unconditionally, a final `fail` task that
  repeats `ansible_failed_result.msg` and the checker `stdout_lines` as
  described under output hygiene, so that a failure that is not at (B), for
  example the existing "Refuse to bootstrap over a running cluster" task or an
  installer failure inside the span, still stops the play. Without that final
  task a rescued failure marks the host `rescued` and the play goes on to
  `daemon-reload` and the handler flush, which restarts k3s on a config nobody
  checked (tested by the iteration 2 reviewer). Handlers are not flushed on
  the failure (`any_errors_fatal`, no `force_handlers`; tested), so this play
  does not restart k3s, and a later restart or reboot reads the previous config
  and drop-in, not the bad ones. A test makes a non-(B) failure inside the span
  and requires the play to fail. Residual: the unit and environment files are
  written by the installer and are not restored, so a failure of (B) on them
  leaves them as written. The installer runs whenever the unit is not active
  (servers: also when the node holds no token; `VERIFIED`,
  `ansible/roles/k3s-server/tasks/main.yml` line 188 and
  `ansible/roles/k3s-agent/tasks/main.yml` line 146), which is exactly when an
  operator re-runs the role on a broken node, so this residual is not rare
  (Section 15). There is no existing recovery procedure for it:
  `playbooks/maintain-node.yml` runs only `check`, `drain` and `return` and
  states that it restarts nothing. The only path today is manual and
  owner-authorized each time (CLAUDE.md Section 12): stop k3s on that node
  deliberately and re-run the install playbook limited to that node, which
  reruns the installer because the unit is not active, then (B) judges the
  result. EG13 prototypes and records that path. On a first install there is no
  backup and nothing is running yet (the installer uses
  `INSTALL_K3S_SKIP_START` and (B) runs before the start), so the play fails
  with the bad file on a node that has no k3s process. The restore path is
  proved on a scratch host (EG13). Each `backup: true` copy keeps the mode and
  owner of its source (`0600` root).
- Check mode (R7-2, R7-6). Every new read-only command (`slurp`, `stat`,
  `systemctl show`, `kubectl get`, the controller checker) sets
  `check_mode: false` and `changed_when: false` so a `--check` run executes
  them. The installer task is skipped in check mode, so the check-mode run
  cannot show the unit changing; the unit is covered by (B) on the normal run
  and by D9. The check-mode criterion is therefore about every task of both
  roles (Section 3.1), not only three files.
- `validate:` on the template task was considered. It runs on the managed
  host, so it would need the checker and PyYAML on every node. Rejected in
  favour of the controller-side render plus the read-back in (B).
- Rejected: adding a cloud controller stub to clear the taint (it hides the
  fault this unit catches); a GitOps-managed kube-vip (moves a bootstrap
  dependency of Argo CD under Argo CD); more static source rules as the control
  (four reviews show it does not converge); a second rule set written as
  Ansible `assert` expressions.

### 8.2 State and Data Model

No durable state beyond what the roles already write. D1 and D6 read files and
standard input. D7 writes rendered configs only to a temporary directory on
the CI runner and deletes it. D8 (A) writes a rendered config to a private
controller directory (mode `0700`) and removes it in an `always:` block; D8 (B)
and (D) read files on the host and keep two snapshots in memory (Ansible
facts), not on disk. D2's allowlist has one entry per line:
`path<TAB>literal<TAB>reason`.

### 8.3 API and Event Contracts

- `check-node-identity.py static`;
  `check-node-identity.py live --kube-system <json> --nodes <json>`; and (new,
  D6) `check-node-identity.py rendered --role server|agent --node-name <name>
  --node-ip <address> [--file <path> | -]`, which reads one rendered config; and
  `check-node-identity.py host --role server|agent --node-name <name>
  --node-ip <address> --config <path> --config-dir-absent --unit <path>
  --dropin <path> --env-file <path> ...` plus `--show -` for the `systemctl
  show` text, all read from files or standard input on the controller (D8
  fetches them with `slurp`, after `stat`). Both modes take `--register-file
  <path>` (default `ansible/inventory/production/group_vars/all.yml`) so a
  scratch inventory and register can be judged against themselves. The checker
  never runs a command itself.
- Exit codes for every mode: 0 pass, 1 one or more checks failed, 2 unreadable
  or malformed input. Output: one `FAIL:` line per finding, then a one-line
  summary. Node names and addresses are printed with `repr()` and shortened;
  addresses outside the register network print as `<outside register
  network>`; `ansible_host` is never printed; a value of a key whose name
  contains `key`, `token` or `secret` is never printed.
- D7 playbook: `ansible-playbook -i inventory/production/hosts.yml
  playbooks/render-k3s-config.yml -e render_dir=<tmp>` run with
  `ANSIBLE_CONFIG` set to the repository `ansible.cfg`, `connection: local`,
  no fact gathering from hosts and no network. It writes
  `<render_dir>/<inventory_hostname>.yaml` per host, then D6 `rendered` runs on
  each.
- `lint-address-register.py` is unchanged: no arguments, scans `git ls-files`,
  exits 0 or 1.

### 8.4 Transactions, Idempotency, and Ordering

D1 static checks (drift guard, frozen; each with a mutation test): checks 1–3
and 12–14 as built at revision 6 (`7a8d91f`), described in
`docs/evidence/unit-11/d1-d2-revision6-hardening-2026-10-09.md`. Revision 7 and 8
add only these items and then freeze the rule set:

- T4-8: `JINJA_HEADER` also matches the `jinja2_*: value` colon form.
- T4-6: tests for an unreviewed expression inside `{% if %}` and for a leading
  quote in a value.
- New rule 15, in three parts so that each part is owned by the deliverable
  that creates what it checks (R11-2); it applies to tasks, not to every file
  that mentions a path (today `group_vars/all.yml`, the cilium and
  argocd-bootstrap defaults, both k3s role defaults and the kube-vip template
  name `/etc/rancher/k3s/` without writing it, and the firewall role writes
  `/etc/systemd/system/nftables.service.d/`, which is not a k3s path).
  - 15a (D1, valid on today's tree): any task in `ansible/` whose module is
    `copy`, `template`, `lineinfile`, `blockinfile`, `replace`, `file`,
    `ini_file`, `unarchive`, `get_url`, `assemble`, `patch`, `git` or `uri`
    and whose `dest`, `path` or looped item (`loop`, `with_*`) contains
    `k3s_config_file`, `k3s_agent_config_file`, `k3s_config_dir`,
    `k3s_agent_config_dir`, `kubelet_resolv_conf_path`, `/etc/rancher/k3s`,
    `/etc/systemd/system/k3s`, `/etc/systemd/system/{{ k3s_service_name }}`,
    `/etc/systemd/system/{{ k3s_agent_service_name }}` or
    `/etc/systemd/system/k3s-agent` fails unless it is on the reviewed list.
    The list is keyed on the file, the module, the task name and the exact
    `dest` or `path` string together (a name alone can be spoofed: an extra
    task named like an existing one is not exempt; tested by the iteration 4
    reviewer). Today it holds, per the iteration 5 script, 11 tasks: on the server the
    audit policy, resolver, config write, drop-in directory and `override.conf`
    tasks; on the agent the config directory, resolver, config write, drop-in
    directory and `override.conf` tasks. The server's "Ensure config and audit
    directories exist" task writes through a looped `path: "{{ item }}"`, which
    is why the rule reads looped values. `shell` and `command` tasks are not parsed for paths (that
    cannot be done statically); D8 (B) and (D) cover them. The build runs the
    rule as a script over the real tree, records the output in the EG1 evidence
    and fixes the list from it.
  - 15b (D7): the parity test described under D7, including its three extra
    conditions; EG9 plants a failing case for each.
  - 15c (D8, only if OD-8 is "build"): each k3s role's `main.yml` includes
    `render-config.yml` with no keyword other than the file name and includes
    the D8 task files `guard-render.yml`, `guard-files.yml` and
    `guard-node.yml` by name (those includes may carry `vars` and `apply`,
    because they are separate files, not the real write); the reviewed list of
    15a gains the shared render task, the rescue's restore tasks (destinations
    `config.yaml` and `override.conf`) and the read-only tasks of (A) to (D)
    and D9, each keyed as above; between the (B) task and the (D) task of a
    role only read-only tasks, the start and the handler flush may appear
    (`systemd enabled` changes symlinks under `multi-user.target.wants`, which
    no snapshot covers).
  Rule 15 is a drift signal; D8 (B) and (D) are the control. EG1 covers 15a;
  EG9 covers 15b; EG10 covers 15c.

Check 4 (inventory) stays in `scripts/validate-inventory.py`.

D1 live checks (each with a mutation test): 5 node set equals inventory; 6 no
uninitialized taint at any effect; 7 exactly one `InternalIP`, equal to
`private_ip`, and no `ExternalIP`; 8 empty or absent `providerID`. D9 runs
checks 5–8 through the same shared function and adds Ready, freshness and
address uniqueness. D8 (C) runs checks 6–8 for this node, the "no node outside
the inventory" half of check 5, freshness and address uniqueness; it leaves
out "no inventory host missing" and Ready, because they cannot hold during a
build (Section 8.1).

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
- R9 (R7-10). `node-taint` entries are exactly the reviewed control-plane taint
  and never name `node.cloudprovider.kubernetes.io/uninitialized`;
  `node-label` entries each start with a reviewed prefix (`veridex.io/`).
- R10. The `etcd-s3*` keys appear only as a complete set and, when the endpoint
  is empty, not at all; their values are never printed.

D6 `host` rules:

- R8 (whitelist, Section 8.1 (B)). `config.yaml` passes the `rendered` rules for
  this host; `config.yaml.d` is absent; the unit `ExecStart` is exactly the
  binary plus `server` or `agent`; the only drop-in is the reviewed
  `override.conf` with only the four reviewed directives; `Environment` is
  empty; every environment file names only reviewed `K3S_` variables; no
  `--config`, identity flag or `K3S_CONFIG_FILE` anywhere; `DefaultEnvironment`
  holds no `K3S_` name; `ExecStart` is exactly the binary plus `server` or
  `agent`, `ExecStartPre` and any distro drop-in are exactly the reviewed
  entries recorded by EG13; and a helper judges node-object freshness by
  comparing a Lease `renewTime` and the Ready `lastHeartbeatTime` with the
  unit's `ExecMainStartTimestamp` (unit-tested with fixed timestamps).

D8 order is fixed (Section 8.1). (A) and (B) read and render on the controller
and read the host; (C) reads the API; (D) reads the host. Reruns give the same
result for the same inputs.

D2 lint rules 9–11 are unchanged from revision 6: every tracked file outside
`docs/` and the register, scanned as bytes in two views; network notation only
for `ip_network(strict=True)` with a prefix below 32; allowlist entries need
three tab-separated fields, a test path, a reason of at least 20 characters and
three distinct words, and a literal still present; an unreadable register fails.
D2 also keeps the nickname script reading the register before any write.

### 8.5 Runtime and Capacity Model

D1, D2 and D6 run in seconds in the existing CI job. D7 runs ansible-core
locally for five hosts: `ASSUMED` under one minute, measured in D7. D8 adds a
few controller-side commands and about ten reads per node to each install run.
D3 makes one `get nodes` call and the existing `verify-cluster` reads. D4
removes one control-plane node for minutes; etcd keeps quorum with two of three
voters (Gate 5 precedent). D10 runs both install playbooks three times (check
mode, normal, normal) with `serial: 1`.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

| Deliverable | Immutable | Idempotent | Repeatable |
| --- | --- | --- | --- |
| D1 IIR | Library versions pinned in `scripts/requirements-lint.txt`; CI runs at the merged SHA | Read-only | Unit tests, mutation runner and static command from a clean checkout |
| D2 IIR | Standard library only; allowlist versioned | Read-only | Lint and mutation runners from a clean checkout |
| D3 IIR | Evidence append-only, bound to SHA and target UID | Read-only; a rerun gives a new dated file | Commands recorded in full |
| D4 IIR | Append-only evidence | Not idempotent by nature (a power-off). Control: one drill per authorization, owner-performed, stop rule in Section 14 | Gate 5 method recorded |
| D5 IIR | Append-only closure record | Reopen creates a new record | Section 10 field list |
| D6 IIR | Same pins as D1 | Read-only; file or stdin in, verdict out | Unit tests and mutation runner from a clean checkout |
| D7 IIR | ansible-core pinned in `ansible/requirements-python.txt`; inventory and templates versioned | Writes only to a temporary directory it removes; the new tasks set `changed_when: false`, so a second run reports no change from them | One command from a clean checkout; no network, no host |
| D8 IIR | Role code versioned; the checker runs from the same checkout | The new tasks report no change (`changed_when: false`); the only new durable write is a `backup: true` copy when the config or drop-in changes, which is Ansible's own behaviour | Controller tests and the scratch-host test from a clean checkout |
| D9 IIR | Role code versioned | Read-only | `verify-cluster.yml --tags gate4` |
| D10 IIR | Evidence append-only, bound to SHA and target UID | Check mode first; the second normal run must report no change from the new tasks | Commands recorded in full |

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
| A node joins with the uninitialized taint | Node object | D8 (C) stops the rollout; D1 live and D9 FAIL | Platform/SRE | Find the config source in Ansible, fix, converge that node | None yet (Section 15) |
| A node's address differs from the register, or another node object carries it | Node object, host netplan | D8 (C) stops the rollout; D1 live and D9 FAIL | Platform/SRE | Fix inventory or `roles/common`, converge | None yet |
| A template change or variable value would add or drop an identity key | Git | D7 CI FAIL; D8 (A) stops before any write | PR author | Fix the template or variable | CI |
| Another task writes `config.yaml`, a drop-in, the unit or an environment file | File on host | D8 (B) stops before the start and restores the previous file; D8 (D) catches a write during the restart; rule 15a flags a new writer in CI | Platform/SRE | Remove the writer; converge | Play failure |
| D8 (B) fails after a changed write | `config.yaml` or drop-in on that node | The rescue restores the `backup: true` copy of `config.yaml` and `override.conf` where one exists; no restart is queued; a later restart reads the previous config and drop-in. A failure that is not at (B) still fails the play (the rescue ends with an unconditional `fail`). The unit and environment files are installer-written and not restored (Section 15). On a first install nothing runs yet | Platform/SRE | Fix the cause; re-run that node | Play failure |
| D8 (C) cannot see a fresh Lease within the retry budget | None | The play fails; it does not pass on a stale object | Platform/SRE | Check the node and kubelet; re-run | Play failure |
| D8 fails on a correct cluster (false positive) | None | Rollout stops at the first node | Platform/SRE | Fix the rule in D6 with a test; never skip the assert | Play failure |
| The controller temp directory is left behind | Controller disk | A test proves it is removed after a failing run; a leftover is a defect | Platform/SRE | Remove it; fix the `always:` block | Test |
| A literal address added to code | Git | CI FAIL (D2) | PR author | Read the value from inventory | CI |
| VIP holder lost | Lease | API through VIP pauses briefly | kube-vip | New holder takes the lease | Section 10 |
| VIP does not move | Lease | API unreachable through VIP | Owner + Platform/SRE | Power the node back on; investigate kube-vip | Drill stop rule (Section 14) |
| Powered-off node does not return | etcd 2/3 voters | Cluster runs without redundancy | Owner | netcup console; `maintain-node.yml`; etcd member check | Drill stop rule |
| Wrong cluster targeted | None | D3, D4, D10 FAIL before reads | Verifier | `verify-cluster` UID check runs first | Immediate |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Nodes with uninitialized taint | 0 | D8 (C), D9, D1 live mode | None yet (Section 15) | None |
| Node address drift from register | 0 nodes | D8 (C), D9, D1 live mode | None yet | None |
| Rendered configs failing D6 | 0 of 5 | D7 in CI; D8 (A) at deploy | CI | None |
| Nodes whose files or unit fail R8 | 0 | D8 (B), (D) and D9 | Play failure | None |
| API interruption through VIP on holder loss | Owner-set threshold (OD-2) | D4 sustained probe | None | None |
| VIP lease holders | Exactly 1, in `k3s_servers` | `verify-cluster --tags gate5` | None yet | None |

## 11. Security and Privacy

- Authentication and authorization: D1, D2, D6 and D7 hold no credentials. D8
  runs with the privileges the k3s roles already use; it adds reads, a
  controller-side render and a restore of files the role already owns. D9 and
  D3 use the existing read paths (`verify-cluster` and the default read-only
  kubeconfig). D10 needs the operator's existing install access and the
  owner's authorization.
- Tenant isolation: not applicable; no tenant data is read.
- Network/workload identity: the node addresses here are the underlay for
  Cilium and etcd. Invariants 2 and 7 stop a node from joining on the public
  interface.
- Secrets/encryption: the rendered `config.yaml` holds the etcd S3 keys when
  set (`etcd-s3-access-key`, `etcd-s3-secret-key`; today the endpoint is
  asserted blank, so they are absent). D7 renders with those values empty (they
  come from the environment, `lookup('env', ...)`). D8 (A) renders with the
  real deploy-time values on the controller, so its file may hold them: it
  lives in a private temporary directory (`0700`), is never logged
  (`no_log: true`, `diff: false`), and is removed in an `always:` block even
  when a check fails; a negative test proves the directory is gone after a
  failing run. Every `slurp`, snapshot, environment-file read and checker
  task sets `no_log: true` (the slurp of `config.yaml` and of the environment
  file would otherwise show the S3 keys and `K3S_TOKEN` in failure output and
  with `-v`), and a test proves neither value appears in the output of a
  failing run in which the installer task is skipped and verbosity is below 3.
  The existing installer task passes `K3S_TOKEN` through `environment:`, and
  Ansible prints that command line at `-vvv` whether or not `no_log` is set
  (tested); this plan does not change that, so D10 and EG13 evidence is
  captured below `-vvv` and Section 15 records the exposure. D6 never prints a value of a key whose name contains `key`,
  `token` or `secret`. D8 passes file content to the checker on standard input
  or a `0600` temp file, never on a command line. `backup: true` copies keep
  the source mode (`0600` root). Evidence files must not contain tokens, keys
  or kubeconfig contents.
- Data/PII: none. Evidence omits public addresses (`ansible_host`).
- Abuse controls: an allowlist entry needs a reason and a test path (rule 10).
  A rule change in D1 or D6 is a code change. Code-owner review is not
  enforced on `main` (Section 2, OD-6), so today only CI and the plan's review
  gates protect the reviewed lists.
- Audit/custody: evidence is append-only under `docs/evidence/unit-11/`.

## 12. Migration and Compatibility

- Current-to-target transition: D1, D2, D6, D7 and D9 add CI or read-only
  checks. D8 adds checks to the k3s roles and moves the `config.yaml` template
  task into `render-config.yml` without changing its options or output; the
  restart notify moves to a separate task that fires on the same condition.
  D10 proves "without changing its output" with a check-mode result over every
  task before any real run.
- Database evolution: not applicable.
- Mixed-version behavior: during D10 one node at a time runs the new role
  (`serial: 1`); the rendered files are unchanged, so nodes are compatible.
- API/event compatibility: `verify-cluster` keeps its tags; `gate4` gains
  checks.
- Backfill and reconciliation: not applicable.
- Cutover and point of no return: none. D8 is reverted by PR; D4 by powering
  on.

### 12.1 High-risk operation summary (CLAUDE.md Section 12) for D8 and D10

This box exists so a decision-maker can read the Section 12 facts in one place.
D4 (the power-off drill) has its own authorization and is not covered here.

- Current state: the k3s roles are as in Section 2; the live cluster has five
  nodes with correct identity (observed 2026-10-08, not retained as evidence).
  D8 is not built and nothing has run.
- Blast radius: D7 and D9 change no role behaviour (D9 only reads). D8 changes
  the two k3s install roles and D10 runs them on the cluster one node at a time
  (`serial: 1`, `any_errors_fatal`). A check-mode run changes nothing. A normal
  run restarts k3s on a node only when a task that already notifies the
  restart handler reports a change, as today, and the expected-change list is
  empty for the k3s files. A failed first node stops the rollout and leaves
  the other nodes on their old role and configuration.
- Failure modes: Section 9 (false positive on a correct node, a restore that
  cannot restore the unit or environment files, a bad file left for the next
  restart, a stale node object).
- Rollback: Section 14. Revert D8 by PR, then a check-mode run of both install
  playbooks must show no change; the restore of `config.yaml` and
  `override.conf` is proved on a scratch host (EG13).
- Validation: EG10 (controller), EG13 (scratch host), EG12 (live, clean path
  only), then D3 again.
- Authorization: none given. D8 and D10 each need the owner's explicit approval
  (OD-8 for building them, then a go-ahead for the first run), and the
  expected-change list is committed and approved before the check-mode run.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The checker's static drift guard passes the repository and live mode passes correct node JSON, and each fails its planted faults | D1; INV 1, 2, 4 | Coded (tooling) | `python3 -m unittest tests/test_check_node_identity.py`; `python3 tests/mutation/run_mutants.py check_node_identity`; static mode in CI; `scripts/validate-inventory.py` for check 4 | unit | All pass; one failing mutation per check 1–3, 5–8, 12–14, rule 15a, the target guard and output redaction; zero survivors, no invalid and no timed-out mutant; malformed input exits 2. EG1 does not claim that static mode finds every source of node identity | D1 test and mutation output and CI log at merged SHA | Change to D1, a k3s template or the inventory | `PENDING` |
| EG2 | The lint passes main and fails every planted literal | D2; INV 3 | Coded | `python3 -m unittest tests/test_lint_address_register.py tests/test_netcup_set_nicknames.py`; the two mutation runners; lint in CI | unit | All pass; one failing mutation per rule 9–11 and per review case; zero survivors; no production file allowlisted | D2 test and mutation output and CI log at merged SHA | Change to D2, allowlist or register | `PENDING` |
| EG3 | The live cluster has no uninitialized taint and node identity matches the register | D3; INV 1, 2, 6 | Verified (part) | `kubectl get namespace kube-system -o json` and `kubectl get nodes -o json` into D1 live mode | live_runtime | PASS on checks 5–8 at the locked target UID | D3 evidence file | New SHA of D1, templates or inventory; any node join, rebuild or rename; target change | `PENDING` |
| EG4 | One control-plane node holds the VIP and the API answers through it | D3; INV 5, 6 | Running (C3), Verified (part) | `ansible-playbook playbooks/verify-cluster.yml --tags gate4,gate5` (ANSIBLE_CONFIG set); `kube-vip-ds` ready count | live_runtime | Play PASS; desired = ready = 3 | D3 evidence file | kube-vip version or config change; control-plane node change | `PENDING` |
| EG5 | After a hard power-off of the VIP holder, the API returns through the VIP within the threshold, and identity holds after recovery | D4; INV 1, 2, 5 | Verified | Gate 5 method, then D1 live mode | live_runtime | Interruption within OD-2; new holder in `k3s_servers`; 3 non-learner voters; D1 live PASS | D4 evidence file | kube-vip version, lease timings, control-plane membership or k3s version change | `PENDING` |
| EG6 | An adversarial review of D1, D2, D6, D7, D8 (if built) and D9 ends with no open material finding | D1, D2, D6–D9; INV 3, 6, 7 | Coded | Standard Section 9 loop, then a review by a model that wrote none of the code under review with the model verified from the saved subagent transcript and recorded; a harness change alone never qualifies | unit | Zero open material findings; the reviewer re-runs every T3 and T4 attack against D7 and D8 | Review reports in `docs/evidence/unit-11/` (rows in Section 16) | Any change to D1, D2 or D6–D9 after the latest review | `PENDING` |
| EG7 | The closure record is complete and matches the register | D5 | Verified (recorded) | Compare record to standard Section 10 and 12.1 | static | Every field present; register row matches; OD-4 resolved; C4 stated at its real state | D5 closure record | Any reopen | `PENDING` |
| EG8 | The rendered-config and host checkers pass real inputs and fail every rule violation | D6; INV 2, 7 | Coded (tooling) | Unit tests; `python3 tests/mutation/run_mutants.py check_node_identity` | unit | One failing case per rule R1–R10; every T3/T4 render result fails; zero survivors; malformed input exits 2 | Test and mutation output at merged SHA | Change to D6 or a template | `PENDING` |
| EG9 | CI renders all five host configs through `render-config.yml` with the pinned ansible-core, passes the real tree and fails every applicable reviewer attack | D7; INV 2, 7 | Coded | The D7 job in CI; the attack fixtures | integration | Five renders, five PASS; every applicable T3-1..T3-4 and T4-1..T4-5 fixture FAIL; the parity test (15b) passes on the real tree and fails on a planted difference in a template option, a variable-carrying block, a play variable and a differing `is_first_server`; no network used; second run reports no change from the new tasks | CI log at merged SHA | Change to a template, a role's real config template task or its `render-config.yml`, the inventory, D6, D7 or the ansible-core pin | `PENDING` |
| EG10 | The k3s roles' controller-side and API-side checks stop at the right step for every planted fault and change nothing on a clean run | D8; INV 2, 6, 7 | Coded | Controller tests with the pinned ansible-core: rule 15c and a test that the existing task order is unchanged; the real write notifies the restart handler and the controller render never does (first install, a change, `--check`, an unchanged rerun, a failed write); (A) with every attack fixture, in check mode and normal mode, temp directory removed after a failing run; (C) with synthetic node JSON (extra `ExternalIP`, `providerID`, the taint, a second `InternalIP`, a stale Lease or Ready heartbeat, a duplicate address, a node name outside the inventory); a bring-up with an incomplete node set and a not-Ready node passes (C) | integration | Each fault fails at (A) or (C); the bring-up cases pass; a clean run reports no change from the new tasks | Test output at merged SHA | Change to D6, D8, either k3s role, the ansible-core pin, or a k3s version or installer URL change | `PENDING` |
| EG11 | `verify-cluster --tags gate4` fails each node and host fault and passes a clean node list and tree | D9; INV 1, 2, 7 | Coded | Isolated test with synthetic node JSON and a fixture host tree | integration | Each fault FAIL, including an incomplete node set and a not-Ready node; clean PASS | Test output at merged SHA | Change to D1 live logic, D6 or D9 | `PENDING` |
| EG12 | D8 is live on every node and the k3s configuration did not change | D10; INV 1, 2, 7 | Verified (part, C4) | Check-mode `--diff` run of both install playbooks, the normal run, a second normal run, then D3 again | live_runtime | Check-mode result as Section 3.1 (empty `changed` set for every task of both roles, or only changes on the expected-change list committed and approved before the run); normal run PASS on all five nodes; second run reports no change from the new tasks; D3 repeat PASS | D10 evidence file | Any change to D8, a k3s role or the inventory; any node join, rebuild or rename; a k3s version or installer URL change | `PENDING` |
| EG13 | On a disposable systemd host that is not part of the cluster, (B) and (D) fail every planted file fault, restore the previous file, and pass a clean install | D8; INV 7 | Coded, Verified (part, C4) | The D8 roles run against the scratch host from the controller with the scratch inventory and register (OD-9): clean first install (`k3s.yaml` appears between (B) and (D) and must not fail); a `lineinfile` edit of `config.yaml`; a `config.yaml.d` directory; an extra drop-in; an `ExecStart` change; an extra `K3S_` name in each environment file the unit lists; a write between (B) and (D); a drop-in written before the reload; a legitimate `override.conf` content change on a correct node (must pass, with its `backup: true` copy present); a failing (B) after a changed write; a non-(B) failure inside the block (must still fail the play); the manual recovery of installer-written files, prototyped and recorded | isolated_runtime | Each fault fails at (B) or (D); after a failing (B) the previous file is back, systemd was reloaded and no restart was queued; a non-(B) failure fails the play; the clean run records the real unit shape (binary, `ExecStartPre`, drop-ins including any distro-wide one, which environment files exist and which are optional), which then fixes the R8 whitelist by a reviewed edit | Test output and the recorded unit shape at merged SHA | Change to D6 `host`, D8, either k3s role, the installer URL or the k3s version; a different base OS image for the scratch host | `PENDING` |

Minimum review tier: EG5 and EG12 Tier 4 (the owner performs the power action
and authorizes the rollout); EG6 Tier 2 with the model rule above. EG13 needs
the scratch host from OD-9; without it, EG13 stays `PENDING` and C4 cannot
reach Verified.

## 14. Rollback

### 14.1 Triggers and Authority

D1, D2, D6, D7 and D9: a false failure that blocks CI or a read-only run; the
owner may revert. D8 and D10: a D8 assert that fails on a correct node (a false
positive), or any unexpected `changed` in the check-mode result; the run stops
and the owner decides between a D6 fix with a test and a revert of D8. D4: stop
the drill when the API through the VIP is down longer than twice the OD-2
threshold, when a second node goes NotReady, or when etcd drops below two
voters.

### 14.2 Application and GitOps Reversal

Every deliverable reverts by PR, including its CI steps and role tasks. After a
D8 revert, run both install playbooks in check mode to confirm the role still
renders the same `config.yaml` and unit (the move into `render-config.yml` and
the separate restart-request task are the only structural changes). Nothing in
Argo CD is touched.

### 14.3 Database and Data Handling

Not applicable for D1–D3 and D6–D10. D4: if the powered-off node's etcd member
does not rejoin, follow the Gate 4/5 lineage (`roles/k3s-server` voter
assertion, `playbooks/maintain-node.yml`). An etcd snapshot restore is a
separate high-risk operation and is not part of this rollback.

### 14.4 Event, Workflow, and Object Handling

No in-flight work is owned by this unit. If D8 (B) stops a play after a file
was written, the rescue restores the previous file and no restart is queued
(Section 8.1); if the restore itself fails, the play says so and the owner
restores the `backup: true` copy by hand before any reboot of that node.
Workloads on a powered-off node are rescheduled as in any node loss.

### 14.5 Rollback Verification

After D4: the node is Ready, 3 non-learner etcd voters, one lease holder,
`healthz` through the VIP is `ok`, and D1 live mode passes. After a D8 revert:
the check-mode result of both install playbooks is empty for every task and D3
passes. The restore path is exercised on a scratch host (EG13), not live;
section 15 records that. After any other revert: CI is green on main.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| No continuous alert for the uninitialized taint or address drift; detection only when D8, D9 or D1 live runs | Medium | Run D9 before each dependent unit (7, 10, 3, 12) and after any node change | Platform/SRE | 2026-12-31 or the start of unit 29 (VMAlert), whichever is first | Unit 29 |
| Code-owner review is not enforced on `main` (T4-7): a PR can widen a reviewed list in D1, D6 or the allowlist with no review | Medium | CI must pass; plan review gates; OD-6 | Repository owner | 2026-11-15 (before D6 merges) | Separate change |
| A file changed on a host outside Ansible (by hand) is seen only at the next D8 or D9 run, or by the unit's own failure at the next restart | Medium | D9 after any node work; D3 before closure | Platform/SRE | 2026-12-31 | Unit 29 alerting |
| D7 renders with repository values and with `lookup('env', ...)` values empty; values supplied at run time (`-e`, the environment) are seen only by D8 (A) at deploy | Medium | D8 (A) and (B) check the deploy-time values; the operator sets the environment | Platform/SRE | At D10, not later than 2027-01-31 | NI-1 |
| D1 static is a drift guard with a frozen rule set; its known gaps (the forms in T4-2 to T4-5 that reach neither a render nor a file D8 reads) are accepted because D7, D8 and D9 check the effect | Low | D7, D8, D9 | Platform/SRE | Unit closure, not later than 2027-01-31 | NI-1 |
| k3s merge and installer behaviour is `DOCUMENTED`; the unit shape, `ExecStartPre`, distro drop-ins, optional environment files and Lease use as heartbeat are `ASSUMED` until EG13 and D10 record them | Medium | R8 fails closed on an unknown shape; EG13 fixes the whitelist | Platform/SRE | EG13, not later than 2027-01-31 | NI-1 |
| The D8 restore path is exercised on a scratch host, not on the live cluster | Medium | EG13; backup copies kept on each node; Section 14.4 manual restore | Platform/SRE | At D10, not later than 2027-01-31 | NI-1 |
| The unit and environment files are written by the installer and are not restored when D8 (B) fails on them; the installer runs whenever the unit is not active, which is when an operator re-runs the role on a broken node, so this is not rare. No existing procedure recovers it (`maintain-node.yml` restarts nothing) | Medium | EG13 plants this fault and prototypes a manual, owner-authorized path (stop k3s on that node deliberately, re-run the install playbook limited to that node); the owner authorizes each use (CLAUDE.md Section 12) | Platform/SRE | EG13, not later than 2027-01-31 | NI-1 |
| `backup: true` copies accumulate in `/etc/rancher/k3s/` and `/etc/systemd/system/k3s.service.d/` when content changes; pruning is out of scope | Low | Copies keep `0600` root; only on change | Platform/SRE | 2026-12-31 or the first prune request | Separate change |
| The existing installer task passes `K3S_TOKEN` through `environment:`, so Ansible prints it in the command line at verbosity 3 (`-vvv`), with or without `no_log` (tested); the public `ansible_host` is printed too. D8 does not change this | Medium | D10 and EG13 evidence is captured below `-vvv`; operators do not run the install playbooks at `-vvv` | Platform/SRE | 2026-12-31, or an owner decision to pass the token by file in a separate role change | Separate change |
| The k3s installer is fetched unpinned from `k3s_install_url` (`get.k3s.io`) and R8's whitelist depends on its output | Medium | The k3s version is pinned (`INSTALL_K3S_VERSION`); a version or installer URL change is an EG10, EG12 and EG13 trigger | Platform/SRE | Next k3s upgrade, not later than 2027-03-31 | Upgrade runbook |
| kube-vip pinned by tag, not digest (IIR immutability gap) | Medium | Tag `v1.2.3` recorded; `imagePullPolicy: IfNotPresent` | Platform/SRE | OD-4 decision, not later than 2026-12-31 | Separate change |
| No approved API interruption threshold (Gate 5 measured about 7.45 s) | Medium | D4 cannot pass until OD-2 is decided | Repository owner | Before D4, not later than 2026-12-31 | NI-1 |
| Rule 9 may flag a four-part version string that looks like a vLAN address | Low | Owner exception only, never a blanket allowlist | Platform/SRE | 2026-12-31 | NI-1 |
| D2 matches only dotted IPv4 literals; hex, integer, concatenated, URL-encoded and IPv6 spellings, `docs/` content, and a `test_*` file name anywhere are not covered; a padded reason such as `aaa bbb ccc.........` passes rule 10 | Low | Disclosed; the lint is a drift guard | Platform/SRE | 2026-12-31 | NI-1 |
| D1 static fails closed on harmless text under `ansible/` (T2R-7) | Low | Reword the text or add a reviewed entry with a reason | Platform/SRE | 2026-12-31 | NI-1 |
| The lint raises `UnicodeEncodeError` printing a fullwidth-digit finding on a Windows console (T3-8); it still fails closed | Low | Run in CI or with `PYTHONIOENCODING=utf-8` | Platform/SRE | 2026-12-31 | NI-1 |
| D1 live trusts the operator to pipe real `kubectl` output | Low | Evidence records the full command and target UID; D8 (C) and D9 read the API directly | Platform/SRE | 2026-12-31 | NI-1 |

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
- OD-6: enable code-owner review on `main` for the paths in
  `.github/CODEOWNERS`, or record that CI and the plan's review gates are the
  accepted control for changes to the reviewed lists. Without it, the reviewed
  lists in D1 and D6 can change with no human review.
- OD-7: merge #577 now as D1 and D2 in their drift-guard form, with D6–D10 in
  follow-up PRs, or hold #577 until D6 and D7 are built. Consequence of
  merging now: T4-1 to T4-5 stay known-open in a required CI check that the
  plan labels a drift guard, and D1 static runs on every PR with its frozen
  rules; the new control arrives only with D6 and D7. Consequence of holding:
  D1 and D2 stay unmerged, the three production literals stay, and the lint
  guards nothing until a later merge.
- OD-8 (new): build D8 and D10, which change the production bootstrap roles
  (CLAUDE.md Section 12), or stop at D1, D2, D6, D7 and D9. Consequence of
  stopping: C4 is removed from this unit's required capabilities, EG10, EG12 and EG13 are removed by a plan revision,
  and the control is CI render (D7) plus read-only verification (D9) plus D1
  live; a bad file written by another task is then seen by D9 after the fact,
  not before the restart. Under "stop", Section 1's third bullet and the
  deploy-time half of its observable outcome are not met by this unit, and
  these Section 15 rows change: the rows about D8 (A) and (B), the restore path
  and the installer-written files no longer apply, and a new row records that
  nothing stops a bad file before a restart.
- OD-9 (new): provide a disposable systemd host (a VM or container with systemd
  that is not in the inventory) for EG13, or accept that C4 reaches `Coded`
  only. D8 is not run on the cluster before EG13 passes. The scratch host is
  driven from a scratch inventory and register kept under
  `tests/fixtures/unit-11-scratch/` (its own `hosts.yml` and `all.yml`, with a
  scratch node address and block); D6 takes `--register-file` for it. The
  checks that change on the scratch host are R3 and R7 (they read the scratch
  register); D1 static, the D2 lint and `validate-inventory.py` still judge only
  the production files.
- OD-10 (new, R10-8): split D8 and D10 (and C4, EG10, EG12, EG13) into their
  own plan packet, prototype D8 on the scratch host first, and close unit 11 on
  D1 to D7 and D9 (C1 to C3), or keep everything in this unit. Recommendation:
  split. One unit now holds ten deliverables, thirteen exit gates and a long
  plan; the D8 mechanics changed in every review iteration; and a prototype
  costs less than another plan revision. Consequence of splitting: unit 11
  closes sooner, with the control being the CI render (D7) and read-only
  verification (D9) plus D1 live; C4 and the deploy-time guard move to the new
  packet and need their own owner approval; Section 1's third bullet and the
  deploy-time half of its observable outcome move with them, and the same
  Section 15 rows change as under OD-8 "stop". Consequence of keeping: D8's
  design is still provisional until EG13, and the plan stays large.
## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CI log for D1 | D1 / EG1 | 12 | unit | Pending | N/A | N/A | Pending | CI | Section 13 EG1 | GitHub run ID | GitHub retention | Pending | No live proof |
| CI log for D2 | D2 / EG2 | 12 | unit | Pending | N/A | N/A | Pending | CI | Section 13 EG2 | GitHub run ID | GitHub retention | Pending | No live proof |
| `docs/evidence/unit-11/d1-d2-revision6-hardening-2026-10-09.md` | D1, D2 / EG1, EG2 | 6 | unit | `7a8d91f` | N/A | N/A | 2026-10-09 | Builder (Sonnet 5.5), Tier 0 | Recorded in the file | Git blob | Permanent | Builder evidence: 403/403, 84/84, 19/19 mutants killed | Tier 0; superseded in part by the T4 review |
| `docs/evidence/unit-11/d3-live-<UTC date>.md` | D3 / EG3, EG4 | 12 | live_runtime | Pending | kube-vip tag `v1.2.3` (digest UNKNOWN) | Pending (UID check) | Pending | Verifier | Section 13 EG3, EG4 | Git blob | Permanent | Pending | Window only |
| `docs/evidence/unit-11/d4-failover-<UTC date>.md` | D4 / EG5 | 12 | live_runtime | Pending | As above | Pending | Pending | Owner + Verifier | Section 13 EG5 | Git blob | Permanent | Pending | One holder, one drill |
| CI log and fixture results for D6 and D7 | D6, D7 / EG8, EG9 | 12 | unit, integration | Pending | N/A | N/A | Pending | CI | Section 13 EG8, EG9 | GitHub run ID | GitHub retention | Pending | Renders with repository values only |
| Test output for D8 (controller) and D9 | D8, D9 / EG10, EG11 | 12 | integration | Pending | N/A | N/A | Pending | CI or builder | Section 13 EG10, EG11 | GitHub run ID or Git blob | Permanent | Pending | No live proof |
| `docs/evidence/unit-11/d8-scratch-host-<UTC date>.md` | D8 / EG13 | 12 | isolated_runtime | Pending | N/A | Scratch host identity | Pending | Platform/SRE | Section 13 EG13 | Git blob | Permanent | Pending | Needs OD-9; one OS image |
| `docs/evidence/unit-11/d10-rollout-<UTC date>.md` | D10 / EG12 | 12 | live_runtime | Pending | N/A | Pending (UID check) | Pending | Operator + Verifier | Section 13 EG12 | Git blob | Permanent | Pending | One rollout window |
| `docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md` | D1, D2 / EG6 | 3 | unit | `b78034a8`, `b1aa1827` | N/A | N/A | 2026-10-08 about 20:22–20:38 | Separate-context reviewer, model unverified | Standard Section 9 | Git blob | Permanent | `PARTIAL` (MERGE AFTER FIXES) | Invalidated by later fixes |
| `docs/evidence/unit-11/tier2-rereview-d1-d2-2026-10-08.md` | D1, D2 / EG6 | 4 | unit | `9d0ffdb4`, `6e2fb166` | N/A | N/A | 2026-10-08 about 22:20–23:08 | Reviewer on `claude-sonnet-5-5`, Tier 1 | Standard Section 9 | Git blob | Permanent | `PARTIAL` (MERGE AFTER FIXES) | Same model as the builder; invalidated by later fixes |
| `docs/evidence/unit-11/tier3-review-577-2026-10-09.md` | D1, D2 / EG6 | 5 | unit | `fb2fc9a` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (88 messages, verified from transcript) | Standard Section 9 | Git blob | Permanent | `FAIL` (DO NOT MERGE, T3-1..T3-8) | Shares a model with the original D1 commit; invalidated by revision 6 |
| `docs/evidence/unit-11/tier2-review-577-head-7a8d91f-2026-10-09.md` | D1, D2 / EG6 | 6 | unit | `7a8d91f` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (117 messages, verified from transcript) | Standard Section 9 | Git blob | Permanent | `FAIL` (DO NOT MERGE, T4-1..T4-8) | Different model from the revision 6 code; same model as the original D1 commit |
| `docs/evidence/unit-11/plan-rev7-review-2026-10-09.md` | plan / EG6 (plan text only) | 7 | static | `ab68d5e` | N/A | N/A | 2026-10-09 | Reviewer on `claude-sonnet-5-5` (36 messages, verified from transcript) | Standard Section 9 | Git blob | Permanent | `PARTIAL` (APPROVE AFTER FIXES, R7-1..R7-13) | Reviewed the plan, not code; Sonnet 5.5 wrote the revision 4–6 D1/D2 code |
| `docs/evidence/unit-11/plan-rev8-review-iteration1-2026-10-09.md` | plan / EG6 (plan text only) | 8 | static, integration | `52fb639` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (43 messages, verified from transcript); behaviour tested on ansible-core 2.21.4 | Standard Section 9 | Git blob | Permanent | `FAIL` (REJECT, R8-1..R8-13) | Same model as the revision 7 author and the original D1 commit; no real systemd host or k3s installer run |
| `docs/evidence/unit-11/plan-rev9-review-iteration2-2026-10-09.md` | plan / EG6 (plan text only) | 9 | static, integration | `2671c7b` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (37 messages, verified from transcript); behaviour tested on ansible-core 2.21.4 and systemd 259 (a user unit) | Standard Section 9 | Git blob | Permanent | `PARTIAL` (APPROVE AFTER FIXES, R9-1..R9-7) | Same model as the revision 7 author, the original D1 commit and iteration 1; no real k3s installer unit tested |
| `docs/evidence/unit-11/plan-rev10-review-iteration3-2026-10-09.md` | plan / EG6 (plan text only) | 10 | static, integration | `5f13f69` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (68 messages, verified from transcript); behaviour tested on ansible-core 2.21.4 and systemd 259 (a user unit) | Standard Section 9 | Git blob | Permanent | `FAIL` (REJECT, R10-1..R10-10) | Same model as iterations 1 and 2, the revision 7 author and the original D1 commit; a Fable 5.1 reviewer failed twice for lack of credits; no real k3s installer unit tested |
| `docs/evidence/unit-11/plan-rev11-review-iteration4-2026-10-09.md` | plan / EG6 (plan text only) | 11 | static, integration | `b72b77d` | N/A | N/A | 2026-10-09 | Reviewer on `claude-opus-5-5` (37 messages, verified from transcript); behaviour tested on ansible-core 2.21.4 | Standard Section 9 | Git blob | Permanent | `PARTIAL` (APPROVE AFTER FIXES, R11-1..R11-8) | Same model as iterations 1 to 3 (Tier 1); no real k3s installer or systemd system unit tested |
| `docs/evidence/unit-11/finding-closure-matrix-2026-10-09.md` | all / EG6 | 12 | static | Pending | N/A | N/A | 2026-10-09 | Planning agent | Section 13 | Git blob | Permanent | Maps every finding to its closing section, deliverable and test | A traceability aid; it proves no behaviour |
| EG6 review report for D1, D2, D6–D9 | D1, D2, D6–D9 / EG6 | 12 | unit | Pending | N/A | N/A | Pending | Reviewer whose model wrote none of the code | Standard Section 9 | Git blob | Permanent | Pending | No review proves correctness |
| `docs/evidence/unit-11/closure-<UTC date>.md` | D5 / EG7 | 12 | static | Pending | N/A | Pending | Pending | Platform/SRE | Section 13 EG7 | Git blob | Permanent | Pending | As stated in the record |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1–EG13 `PENDING` (EG10, EG12 and EG13 only if OD-8 is "build")
- Required capability maturity: not met (C1–C3 `Coded`, C4 `Specified`)
- Rollback viability: not yet exercised
- Residual-risk authorization: Pending (owner)
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: none
