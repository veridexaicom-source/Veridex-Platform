# Unit 11: deploy-time guard design record (a record, not authority)

- **Date:** 2026-10-09. **Source:** `docs/Engineering Documents/unit-11-node-identity-plan.md` revisions 7 to 13 (Git history, last full text at commit `2e07a3a`).
- **Purpose:** keep, in one place, the deploy-time guard design (D8, D10, capability C4) that five review iterations shaped, so that unit 11's plan can stay small. Revision 14 of the unit 11 plan moves this work to a successor packet (owner decision OD-10, "split", applied under the owner's instruction "fix and best as you decide" of 2026-10-09).
- **Status:** a **design hypothesis**. It has never been built. Three of five review iterations changed its mechanics, and two found fixes that failed when run on ansible-core 2.21.4. Nothing here is approved, nothing here authorizes a change to a k3s role or a run on the cluster, and the text below is copied unchanged from revision 13 (its labels, section references and wording are those of revision 13; "Section 8.1", "Section 15" and so on refer to that revision).
- **How to use it:** the successor packet must be written with the canonical scaffold (`docs/plan-and-phase-standard.md` Section 12), start from this record, and prototype D8 on a disposable systemd host (EG13 below) before any role is changed. Every `tested` item below was tested by a review agent on ansible-core 2.21.4 or systemd 259 in a lab, never on a real k3s unit.
- **Reviews that shaped it:** `docs/evidence/unit-11/plan-rev7-review-2026-10-09.md`, `plan-rev8-review-iteration1-2026-10-09.md`, `plan-rev9-review-iteration2-2026-10-09.md`, `plan-rev10-review-iteration3-2026-10-09.md`, `plan-rev11-review-iteration4-2026-10-09.md`, `plan-rev12-review-iteration5-2026-10-09.md` (all Tier 1; the reviewer was `claude-opus-5-5` except the first, `claude-sonnet-5-5`).

## 1. Scope text (from Section 3.1 of revision 13)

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

- D10 (only if OD-8 is "build"): the rollout of D8 to the cluster: a check-mode
  run (`--check --diff`) of both install playbooks with an empty `changed` set
  for every task of both roles, or only changes on an expected-change list that
  is committed to the repository and approved by the owner before the
  check-mode run; then a
  normal run under the existing `serial: 1` and `any_errors_fatal: true`; then
  a second normal run that reports no change from the new tasks; with retained
  evidence.

## 2. Mechanics (from Section 8.1 of revision 13)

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

## 3. Prohibited shortcuts specific to D8 and D10 (from Section 3.3)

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

## 4. High-risk operation summary (from Section 12.1)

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

## 5. Exit Gates that moved with it (from Section 13)

- **EG10**
  - Assertion: The k3s roles' controller-side and API-side checks stop at the right step for every planted fault and change nothing on a clean run
  - D/invariant: D8; INV 2, 6, 7
  - Maturity transition: Coded
  - Method/command: Controller tests with the pinned ansible-core: rule 15c and a test that the existing task order is unchanged; the real write notifies the restart handler and the controller render never does (first install, a change, `--check`, an unchanged rerun, a failed write); (A) with every attack fixture, in check mode and normal mode, temp directory removed after a failing run; (C) with synthetic node JSON (extra `ExternalIP`, `providerID`, the taint, a second `InternalIP`, a stale Lease or Ready heartbeat, a duplicate address, a node name outside the inventory); a bring-up with an incomplete node set and a not-Ready node passes (C)
  - Proof class: integration
  - Pass threshold: Each fault fails at (A) or (C); the bring-up cases pass; a clean run reports no change from the new tasks
  - Evidence: Test output at merged SHA
  - Validity/revalidation triggers: Change to D6, D8, either k3s role, the ansible-core pin, or a k3s version or installer URL change
  - Result: `PENDING`
- **EG12**
  - Assertion: D8 is live on every node and the k3s configuration did not change
  - D/invariant: D10; INV 1, 2, 7
  - Maturity transition: Verified (part, C4)
  - Method/command: Check-mode `--diff` run of both install playbooks, the normal run, a second normal run, then D3 again
  - Proof class: live_runtime
  - Pass threshold: Check-mode result as Section 3.1 (empty `changed` set for every task of both roles, or only changes on the expected-change list committed and approved before the run); normal run PASS on all five nodes; second run reports no change from the new tasks; D3 repeat PASS
  - Evidence: D10 evidence file
  - Validity/revalidation triggers: Any change to D8, a k3s role or the inventory; any node join, rebuild or rename; a k3s version or installer URL change
  - Result: `PENDING`
- **EG13**
  - Assertion: On a disposable systemd host that is not part of the cluster, (B) and (D) fail every planted file fault, restore the previous file, and pass a clean install
  - D/invariant: D8; INV 7
  - Maturity transition: Coded, Verified (part, C4)
  - Method/command: The D8 roles run against the scratch host from the controller with the scratch inventory and register (OD-9): clean first install (`k3s.yaml` appears between (B) and (D) and must not fail); a `lineinfile` edit of `config.yaml`; a `config.yaml.d` directory; an extra drop-in; an `ExecStart` change; an extra `K3S_` name in each environment file the unit lists; a write between (B) and (D); a drop-in written before the reload; a legitimate `override.conf` content change on a correct node (must pass, with its `backup: true` copy present); a failing (B) after a changed write; a non-(B) failure inside the block (must still fail the play); the manual recovery of installer-written files, prototyped and recorded
  - Proof class: isolated_runtime
  - Pass threshold: Each fault fails at (B) or (D); after a failing (B) the previous file is back, systemd was reloaded and no restart was queued; a non-(B) failure fails the play; the clean run records the real unit shape (binary, `ExecStartPre`, drop-ins including any distro-wide one, which environment files exist and which are optional), which then fixes the R8 whitelist by a reviewed edit
  - Evidence: Test output and the recorded unit shape at merged SHA
  - Validity/revalidation triggers: Change to D6 `host`, D8, either k3s role, the installer URL or the k3s version; a different base OS image for the scratch host
  - Result: `PENDING`

## 6. Failure and risk rows that moved with it (from Sections 9 and 15)

| A node joins with the uninitialized taint | Node object | D8 (C) stops the rollout; D1 live and D9 FAIL | Platform/SRE | Find the config source in Ansible, fix, converge that node | None yet (Section 15) |
| A node's address differs from the register, or another node object carries it | Node object, host netplan | D8 (C) stops the rollout; D1 live and D9 FAIL | Platform/SRE | Fix inventory or `roles/common`, converge | None yet |
| Another task writes `config.yaml`, a drop-in, the unit or an environment file | File on host | D8 (B) stops before the start and restores the previous file; D8 (D) catches a write during the restart; rule 15a flags a new writer in CI | Platform/SRE | Remove the writer; converge | Play failure |
| D8 (B) fails after a changed write | `config.yaml` or drop-in on that node | The rescue restores the `backup: true` copy of `config.yaml` and `override.conf` where one exists; no restart is queued; a later restart reads the previous config and drop-in. A failure that is not at (B) still fails the play (the rescue ends with an unconditional `fail`). The unit and environment files are installer-written and not restored (Section 15). On a first install nothing runs yet | Platform/SRE | Fix the cause; re-run that node | Play failure |
| D8 (C) cannot see a fresh Lease within the retry budget | None | The play fails; it does not pass on a stale object | Platform/SRE | Check the node and kubelet; re-run | Play failure |
| The controller temp directory is left behind | Controller disk | A test proves it is removed after a failing run; a leftover is a defect | Platform/SRE | Remove it; fix the `always:` block | Test |
| D7 renders with repository values and with `lookup('env', ...)` values empty; values supplied at run time (`-e`, the environment) are seen only by D8 (A) at deploy | Medium | D8 (A) and (B) check the deploy-time values; the operator sets the environment | Platform/SRE | At D10, not later than 2027-01-31 | NI-1 |
| The unit and environment files are written by the installer and are not restored when D8 (B) fails on them; the installer runs whenever the unit is not active, which is when an operator re-runs the role on a broken node, so this is not rare. No existing procedure recovers it (`maintain-node.yml` restarts nothing) | Medium | EG13 plants this fault and prototypes a manual, owner-authorized path (stop k3s on that node deliberately, re-run the install playbook limited to that node); the owner authorizes each use (CLAUDE.md Section 12) | Platform/SRE | EG13, not later than 2027-01-31 | NI-1 |
| D1 live trusts the operator to pipe real `kubectl` output | Low | Evidence records the full command and target UID; D8 (C) and D9 read the API directly | Platform/SRE | 2026-12-31 | NI-1 |

| D7 renders with repository values and with `lookup('env', ...)` values empty; values supplied at run time (`-e`, the environment) are seen only by D8 (A) at deploy | Medium | D8 (A) and (B) check the deploy-time values; the operator sets the environment | Platform/SRE | At D10, not later than 2027-01-31 | NI-1 |
| k3s merge and installer behaviour is `DOCUMENTED`; the unit shape, `ExecStartPre`, distro drop-ins, optional environment files and Lease use as heartbeat are `ASSUMED` until EG13 and D10 record them | Medium | R8 fails closed on an unknown shape; EG13 fixes the whitelist | Platform/SRE | EG13, not later than 2027-01-31 | NI-1 |
| The D8 restore path is exercised on a scratch host, not on the live cluster | Medium | EG13; backup copies kept on each node; Section 14.4 manual restore | Platform/SRE | At D10, not later than 2027-01-31 | NI-1 |
| The unit and environment files are written by the installer and are not restored when D8 (B) fails on them; the installer runs whenever the unit is not active, which is when an operator re-runs the role on a broken node, so this is not rare. No existing procedure recovers it (`maintain-node.yml` restarts nothing) | Medium | EG13 plants this fault and prototypes a manual, owner-authorized path (stop k3s on that node deliberately, re-run the install playbook limited to that node); the owner authorizes each use (CLAUDE.md Section 12) | Platform/SRE | EG13, not later than 2027-01-31 | NI-1 |
| `backup: true` copies accumulate in `/etc/rancher/k3s/` and `/etc/systemd/system/k3s.service.d/` when content changes; pruning is out of scope | Low | Copies keep `0600` root; only on change | Platform/SRE | 2026-12-31 or the first prune request | Separate change |
| The existing installer task passes `K3S_TOKEN` through `environment:`, so Ansible prints it in the command line at verbosity 3 (`-vvv`), with or without `no_log` (tested); the public `ansible_host` is printed too. D8 does not change this | Medium | D10 and EG13 evidence is captured below `-vvv`; operators do not run the install playbooks at `-vvv` | Platform/SRE | 2026-12-31, or an owner decision to pass the token by file in a separate role change | Separate change |
| The k3s installer is fetched unpinned from `k3s_install_url` (`get.k3s.io`) and R8's whitelist depends on its output | Medium | The k3s version is pinned (`INSTALL_K3S_VERSION`); a version or installer URL change is an EG10, EG12 and EG13 trigger | Platform/SRE | Next k3s upgrade, not later than 2027-03-31 | Upgrade runbook |

## 7. Owner decisions that applied to it (from Section 15)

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

## 8. Reviewer-reported facts to re-prove on the scratch host

- The unit shape: binary path and argument form of `ExecStart`, `ExecStartPre`, drop-ins (including any distro-wide drop-in), which environment files exist and which are optional, whether the installer reloads systemd, the node image's systemd version and `--timestamp=unix` support.
- Whether an agent's `restart --no-block` merges with a running start job, and whether a node Lease renew and a node-status heartbeat follow a restart.
- The manual recovery path for installer-written files (`maintain-node.yml` restarts nothing; there is no existing procedure).
- The real `NeedDaemonReload` behaviour after the installer runs.
- That the installer's `K3S_TOKEN` command line appears at `-vvv` (tested in a lab) and that no evidence is captured at that verbosity.
