# Unit 11 — Node Identity and Addressing (No Cloud Controller) — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `APPROVED` (revision 5) |
| Plan ID | `VERIDEX-UNIT-11-NODE-IDENTITY` |
| Plan revision | `5` (revision 1: PR #571 commit `da6d674`) |
| Standard version | `VERIDEX-PLAN-STANDARD` `2.0.1` |
| Owner | Platform/SRE |
| Approver | Repository owner — approved revision 2 in session 2026-10-08 ("approve rev 2"). Authorizes building D1 and D2 only; D3 and D4 need separate go-ahead. Revision 3 approved in session 2026-10-08 ("approve plan revision 3") with the same authorization scope. Revision 4 approved in session 2026-10-08 ("approve fixes and plan rev 4"): authorizes fixing the Tier 2 findings in D1 and D2, writing revision 4, and a Tier 2 re-review; it does not authorize D3 or D4. Revision 5 approved in session 2026-10-08 ("approve fixes and plan rev 5"): authorizes fixing the re-review findings T2R-1 to T2R-9 in D1 and D2 and writing revision 5; it does not authorize D3 or D4. Revision 6: the owner instructed in session 2026-10-09 "fix T3-1 to T3-6 on the #577 branch" after the review `docs/evidence/unit-11/tier3-review-577-2026-10-09.md`; that instruction authorizes the fixes and this revision only, not D3 or D4, and revision 6 itself awaits owner approval |
| Created | 2026-10-08 |
| Last revised | 2026-10-09 (revision 6, from the review of PR 577 `docs/evidence/unit-11/tier3-review-577-2026-10-09.md`, whose reviewer independence is unproven: every `{{ }}` expression in the two templates must be on a reviewed list and every variable those expressions use must be a plain value or a reviewed Jinja string, so a rendered newline cannot add a key (T3-1, T3-2); a `jinja2:` header is rejected (T3-3); checks 12 and 13 also read the decoded keys and values of every YAML or JSON file, any extension, and reject a templated or oddly named `environment:` and Jinja concatenation (T3-4); the lint now scans binary extensions and needs a 20-character reason, CODEOWNERS covers the nickname script, its test, the runner's test and the lint requirements (T3-6, which also corrects revision 5 text that claimed these before the code did); the committed D1 mutants are re-anchored and extended (T3-5). Revision 5, from the re-review `docs/evidence/unit-11/tier2-rereview-d1-d2-2026-10-08.md`: check 12 becomes an allowlist (T2R-3); the templates are read with the real Jinja lexer and only `if`/`for` tags are allowed (T2R-1, T2R-2); check 13 also walks YAML keys and bans `vars_files` and unreviewed `include_vars` (T2R-4); live mode prints names with `repr()` and rejects duplicate JSON keys and non-list taints (T2R-5, T2R-6); the lint scans every tracked file and needs a 20-character reason (T2R-8); CODEOWNERS covers the nickname script (T2R-9); EG6 needs a review by a different model, verified from the session transcript, because the first review and the re-review turned out to be Tier 1. Revision 4, from the Tier 2 review `docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md`: D1 gains checks 12–14 and output redaction (T2-1 to T2-4, T2-14); D2 rule 9 closes the host-with-prefix and stray-byte holes and the nickname script reads the register before any write (T2-5 to T2-7); mutation runners are committed and EG1/EG2 require zero surviving mutants (T2-8, T2-9); plan text corrections (T2-13); new open decision OD-5 (T2-10). Revision 3, found while building D1: check 4 already exists in `scripts/validate-inventory.py`; D1 reads the inventory directly instead of through `ansible-inventory`; live mode checks the target UID; static mode also rejects Jinja includes and k3s config drop-ins. Revision 2: units 1–2 found closed; OD-3 withdrawn; unit 1 finding 2 linked to OD-4 and EG7) |
| Target | netcup production cluster, `kube-system` namespace UID recorded in `verify_cluster_expected_kube_system_uid` (`ansible/inventory/production/group_vars/all.yml`); five inventory hosts in `ansible/inventory/production/hosts.yml` |
| Governing decisions | `docs/Engineering Documents/sequential-service-build-plan-v2.md` (IS-1, deliverable D2, EG2; ledger O42); `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (position 3); `docs/evidence/gate-ledger.md`; `.claude/CLAUDE.md` Sections 2, 5, 12 |
| Parent plan/register | `docs/Engineering Documents/sequential-build-unit-sequence-addendum.md` (Unit register, unit 11) |
| Supersedes | None. Historical source: `docs/Engineering Documents/archive/sequential-service-build-plan.md` unit 11 (line 79); historical evidence `docs/evidence/gates/gate-04/closure.md` and `docs/evidence/gates/gate-05/closure.md` stay unchanged |

Planner role: planning agent. Provenance: Claude Code (Opus 5.5). This plan
authorizes nothing. Owner approval authorizes building D1 and D2 only. D3 is a
read-only live run and needs the owner's go-ahead. D4 is a destructive drill
(CLAUDE.md Section 12) and needs its own explicit authorization.

# Phase NI-1 — Node identity and addressing without a cloud controller

## 1. Objective

Prove, at one tested revision and target, that the cluster works with no cloud
controller manager:

- no node carries the `node.cloudprovider.kubernetes.io/uninitialized` taint,
  and nothing ever needs to clear it;
- every node's name and address come only from the Ansible address register,
  and the repository holds no node or VIP address outside it; and
- the kube-vip API VIP moves to another control-plane node when its holder is
  hard powered off, and the cluster returns to full redundancy.

Observable outcome: a read-only checker passes on the live cluster and fails on
every planted fault; a CI lint rejects any vLAN host address outside the
register; a dated failover drill shows the API back through the VIP within the
approved threshold.

## 2. Preconditions and Dependencies

- Units 1–2 (IS-1 D1) are the only earlier units in the sequence. Both are
  closed: unit 1 on 2026-10-06 (`docs/evidence/unit-1/closure.md`, capture
  `20261006T125353Z/`, target UID equal to the register value) and unit 2
  (`docs/evidence/unit-2/closure.md`). `VERIFIED` in Git on `origin/main`.
  Revision 1 of this plan wrongly said no evidence existed; it searched only
  `docs/evidence/sequential-build/`. The unit 1 capture is evidence of its
  2026-10-06 window, not of this unit's run: D3 re-checks the target UID itself.
- Unit 1 closure finding 2 assigns kube-vip's tag-only image pin to this unit.
  This plan keeps the pin as owner decision OD-4 (it changes a running
  control-plane component, CLAUDE.md Section 12), and EG7 cannot pass until
  the pin is made or the owner records a dated deferral.
- No netcup cloud controller manager exists. k3s runs with
  `disable-cloud-controller: true` and without the external cloud-provider setting.
  `VERIFIED` in `ansible/roles/k3s-server/templates/config.yaml.j2` (lines
  27–31) and `ansible/roles/k3s-agent/templates/config.yaml.j2` (lines 16–20,
  comment only; no such key is set).
- Node name and address come from inventory: both templates set
  `node-name: {{ inventory_hostname }}` and `node-ip: {{ private_ip }}`; the
  server also sets `advertise-address: {{ private_ip }}`. `VERIFIED` in the same
  files.
- The address register is `ansible/inventory/production/group_vars/all.yml`
  (lines 67–88: node block and `/16` prefix; line 107: the VIP) plus `private_ip` per host in
  `ansible/inventory/production/hosts.yml`. `VERIFIED`.
- kube-vip runs as the `kube-vip-ds` DaemonSet written by Ansible into the k3s
  auto-deploy manifest directory (`ansible/roles/kubevip`), image tag `v1.2.3`,
  ARP mode, leader election on lease `plndr-cp-lock`. `VERIFIED` in
  `roles/kubevip/defaults/main.yml` and `templates/kube-vip.yaml.j2`.
- Live, read-only, 2026-10-08T17:35Z, default read-only kubeconfig:
  `kube-system` UID matches the register value; five nodes; each node has one
  `InternalIP` equal to its inventory `private_ip`, no `ExternalIP`, empty
  `spec.providerID`; no node has the uninitialized taint (servers carry only
  `node-role.kubernetes.io/control-plane=true:PreferNoSchedule`); lease holder
  `veridex-server-2`; `kube-vip-ds` 3/3 ready. `VERIFIED` by observation, but
  **not retained as evidence**, so it proves no maturity state.
- Existing read-only automation: `ansible/playbooks/verify-cluster.yml` checks
  node count and Ready (tag `gate4`) and the lease holder and API health
  through the VIP (tag `gate5`). It does **not** check the taint, node
  addresses or `providerID`. `VERIFIED` in
  `ansible/roles/verify-cluster/tasks/main.yml` lines 265–365.
- Historical Gate 5 hard power-off drill passed on 2026-09-14 (about 7.45 s
  interruption, no approved threshold). `DOCUMENTED` in
  `docs/evidence/gates/gate-05/closure.md`. It is evidence of its own window
  and revision, not of the current one (standard Section 7).
- Hardcoded vLAN host addresses outside the register: `VERIFIED` 2026-10-08 by
  `git grep` over code, excluding `docs/`. Production code: `scripts/netcup-set-nicknames.py:177`
  (VIP literal), `ansible/roles/common/tasks/main.yml:44` (VIP literal as a
  `default()` fallback), `ansible/roles/k3s-server/defaults/main.yml:51`
  (comment). Test fixtures: `services/auth-service/internal/config/config_test.go:117`,
  `tests/test_capture_units_8_9_hubble.py:175-177`,
  `tools/gate14-c5-harness/harness_test.go:75`. Network-block CIDRs (the
  `/16`) also appear in `roles/firewall`, `roles/k3s-server/tasks`, a metrics
  values comment and `kubernetes/cluster/policies/host-ingress-policy.yaml`;
  those are network blocks, not node addresses.

## 3. Scope

In: D1-D5. Out: kube-vip image digest pinning, continuous alerting, any change
to how k3s or kube-vip is configured.

### 3.1 In Scope

- D1: a read-only node identity checker with a static mode (templates and
  the files under `ansible/`) and a live mode (node JSON against inventory),
  plus mutation tests, a committed mutation runner and a CI step for the static
  mode.
- D2: an address-register lint in CI, an allowlist for test fixtures with a
  reason per entry, removal of the three production literals listed in
  Section 2 (the nickname script reads the register before it changes
  anything), a committed mutation runner and CODEOWNERS coverage for the lint,
  the allowlist and the checker.
- D3: one retained, read-only live run of D1 and of `verify-cluster` tags
  `gate4,gate5` against the locked target.
- D4: one owner-performed hard power-off drill of the current VIP holder,
  following the Gate 5 method, with a post-recovery re-run of D1 live mode.
- D5: the closure record and the register update.

### 3.2 Out of Scope

- Pinning the kube-vip image by digest (today it is pinned by tag). It changes
  a running control-plane component; owner decision OD-4, its own change.
  Unit 1 assigned it here, so closure needs the pin or a recorded deferral.
- A continuous alert for the taint or address drift. Needs kube-state-metrics
  (unit 32) and VMAlert (unit 29); recorded in Section 15.
- Any change to the k3s or kube-vip configuration. The configuration is already
  correct by inspection; this unit proves it and guards it.
- Cilium, CoreDNS, Argo CD and Longhorn: units 7, 10, 3 and 12. They depend on
  this unit; they are not part of it.
- Reaching the API by name or publishing it: stays private (Gate 4 decision).

### 3.3 Prohibited Shortcuts

- Citing the 2026-09-14 Gate 5 drill or the Gate 4 node listing as current
  Verified evidence.
- Treating the unretained 2026-10-08 observation in Section 2 as evidence.
- Clearing a taint, editing a node or changing `node-ip` by hand (`kubectl
  taint`, `kubectl edit`) to make a check pass. A fault is fixed in Ansible.
- Turning on the external cloud-provider setting or installing any cloud controller.
- Allowlisting a production literal instead of reading it from the register.
- A graceful `systemctl stop` presented as the hard power-off in D4.
- The agent powering off a node. Only the owner does that (Gate 5 precedent).

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| P1 Node identity check (static) | Platform/SRE | Every CI run | k3s templates; files under `ansible/` | Pass/fail report | CI failure | `NEW` |
| P2 Node identity check (live) | Platform/SRE | Operator run (D3, D4, before units that depend on node identity) | `kubectl get namespace kube-system -o json`; `kubectl get nodes -o json`; `hosts.yml`; `group_vars/all.yml` | Pass/fail report, no credentials | Operator; unit stays below Verified | `NEW` |
| P3 Address-register lint | Platform/SRE | Every CI run | Tracked files; register CIDR; allowlist | Pass/fail | CI failure | `NEW` |
| P4 kube-vip VIP failover | Platform/SRE (Ansible `roles/kubevip`) | Lease holder loss | Lease `plndr-cp-lock` | New holder announces the VIP by ARP | Operator; Section 9 | Unchanged; proved by D4 |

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
6. Every check in this unit is read-only. None changes the cluster, a host or
   the repository.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | A read-only checker passes on the repository and on correct node JSON, and fails on each planted fault | Code + test | Platform/SRE | `scripts/check-node-identity.py`, `tests/test_check_node_identity.py`, `tests/mutation/run_mutants.py`, `tests/mutation/mutants_check_node_identity.py`, `scripts/requirements-lint.txt`, `.github/workflows/ci.yml` | None | B | M | Test Designer (not the D1 builder) | Baseline pass; one mutation per D1 check in Section 8.4 (1–3, 5–8, 12–14, the target guard and output redaction) and per re-review case (T2R-1 to T2R-6); malformed input, duplicate keys and unreadable files exit 2; the committed mutation run reports no surviving mutant | Coded (verification tooling) | EG1, EG6 | Pytest and CI log at merged SHA; `unit` | Revert the PR | Every D1 check in Section 8.4 has a failing mutation; the mutation run has no survivor; static mode passes from a clean checkout in CI |
| D2 | CI rejects any vLAN host address outside the register, and no production literal remains | Code + test + fix | Platform/SRE | `scripts/lint-address-register.py`, `scripts/address-register-allowlist.txt`, `tests/test_lint_address_register.py`, `tests/test_netcup_set_nicknames.py`, `tests/mutation/mutants_lint_address_register.py`, `tests/mutation/mutants_netcup_set_nicknames.py`, `.github/workflows/ci.yml`, `.github/CODEOWNERS`, the three files in Section 2 | D1 | B | M | Test Designer (not the D2 builder) | Baseline pass; mutations for rules 9–11 in Section 8.4 including the host-with-prefix, stray-byte and BOM-less UTF-16 cases; stale allowlist entry fails; the nickname script reads the register before any write; the committed mutation run reports no surviving mutant | Coded | EG2, EG6 | Pytest and CI log at merged SHA; `unit` | Revert the PR | Lint passes on main with only fixture entries allowlisted, each with a reason; the mutation run has no survivor |
| D3 | The live cluster passes the checker and the VIP checks at the locked target | Evidence | Platform/SRE | `docs/evidence/unit-11/d3-live-<UTC date>.md` | D1 | B | M | Verifier (read-only) | D1 live mode; `verify-cluster.yml --tags gate4,gate5` | Verified (part) | EG3, EG4 | Evidence file; `live_runtime` | Nothing to revert (read-only) | Both runs PASS at a recorded target UID, SHA and UTC window |
| D4 | The API returns through the VIP after a hard power-off of the holder, and identity holds after recovery | Evidence (drill) | Repository owner (power action); Platform/SRE (observation) | `docs/evidence/unit-11/d4-failover-<UTC date>.md` | D1, D3 | A | L | Repository owner (Tier 4) | Sustained VIP probe; new holder; node rejoins; 3 etcd voters; D1 live mode after recovery | Verified | EG5 | Evidence file; `live_runtime` | Power the node back on (Section 14) | Interruption within the OD-2 threshold and every post-recovery check PASS |
| D5 | The unit has a closure record and a correct register row | Closure record | Platform/SRE | `docs/evidence/unit-11/closure-<UTC date>.md`, addendum register | D1, D2, D3, D4 | C | S | Repository owner | Static check against standard Section 10 | Verified (recorded) | EG7 | Closure record; `static` | Append a reopen record; never edit | Every Section 10 field present; register row matches the record |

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
register (C2) and `roles/kubevip` (C3). D1 and D2 add verification tooling;
they do not change the capability.

### 7.3 Declared

`N/A` for all three capabilities. Ansible owns host configuration, k3s
bootstrap and kube-vip (CLAUDE.md Section 5). kube-vip is written into the k3s
auto-deploy directory by Ansible, not through Argo CD. The alternative
mechanism is Ansible convergence plus the D1 static check in CI.

### 7.4 Reconciled

`N/A` for the same reason: no Argo CD `Application` owns these resources. The
alternative is the live target identity check that `verify-cluster` runs
before any other read, plus D1 live mode.

### 7.5 Running

C1 and C2: `N/A`. They are node properties, not workloads; D3 observes them
directly. C3: applicable for the `kube-vip-ds` DaemonSet (desired = ready = 3).
The EndpointSlice part is `N/A`: there is no Service; the VIP is announced by
ARP and proved by API health through the VIP (EG4).

### 7.6 Verified

C1 and C2 by EG3 and, after a reboot, EG5. C3 by EG4 and EG5. Nothing is
Verified today.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| C1 No-CCM node initialization (no uninitialized taint) | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | k3s templates at `origin/main` `ef72904`; EG3, EG5 pending |
| C2 Node names and addresses only from the register | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | Templates, `hosts.yml`, `all.yml`; EG2, EG3 pending |
| C3 kube-vip API VIP and failover | Yes | Yes | N/A | N/A | No | No | `Verified` | `Coded` | `roles/kubevip`; EG4, EG5 pending |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- Ansible owns every part of this unit (CLAUDE.md Section 5). A fault found by
  D1 or D3 is fixed in the inventory or the role and converged, never patched
  on a node.
- Why no cloud controller: netcup has none. With the external cloud-provider setting,
  kubelet adds the uninitialized taint and waits for a controller that never
  comes, so nothing schedules. k3s's built-in controller is also disabled, so
  `providerID` stays empty. That empty value is the live sign that no
  controller ran.
- D1 is a separate script, not more Ansible asserts, because its logic must be
  mutation-tested in CI without a cluster, and because the live mode can run
  from the operator's read-only kubeconfig without SSH. `verify-cluster` keeps
  its existing gate4/gate5 role; D1 does not duplicate those checks.
- D1 never calls `kubectl` or Ansible itself. The operator pipes their output
  in. So the script holds no credentials and cannot write.
- Rejected: adding a cloud controller stub to clear the taint (it hides the
  fault this unit is meant to catch); a GitOps-managed kube-vip (moves a
  bootstrap dependency of Argo CD under Argo CD).

### 8.2 State and Data Model

No durable state. D1 inputs are the k3s templates, the files under
`ansible/`, `hosts.yml` and `group_vars/all.yml` read directly with PyYAML
(pinned in `scripts/requirements-lint.txt`), and the operator's `kubectl get`
output. Reading the inventory directly is safe because
`scripts/validate-inventory.py` already fails CI if any other file overrides
`private_ip` or defines hosts. (`ansible-inventory --list` does merge
`group_vars`: `VERIFIED` 2026-10-08 from WSL; revision 3 does not use it, so the
checker needs no Ansible install.) D2's allowlist has one entry per line:
`path<TAB>literal<TAB>reason`.

### 8.3 API and Event Contracts

- `check-node-identity.py static` and
  `check-node-identity.py live --kube-system <json> --nodes <json>`, where the
  inputs are `kubectl get namespace kube-system -o json` and
  `kubectl get nodes -o json`. Live mode compares the kube-system UID with
  `verify_cluster_expected_kube_system_uid` first and checks no node when it
  differs.
- Exit codes: 0 pass, 1 one or more checks failed, 2 unreadable or malformed
  input. Output: one `FAIL:` line per failed check naming the check and the
  node, then a one-line summary (`PASS` or `FAIL (n finding(s))`). It prints node
  names and addresses inside the register network only; any other reported
  address is shown as `<outside register network>`, and `ansible_host` is never
  read. Node names and taint effects are printed with `repr()`, shortened to 80
  characters, so a hostile name cannot add lines. Input files may be UTF-8, UTF-8 with a byte-order mark, or UTF-16 (the
  PowerShell 5.1 redirect form); duplicate JSON keys, a non-list `spec.taints`, an unreadable file and
  any other shape exit 2.
- Static mode and the tests need only the standard library, PyYAML and Jinja2 (both
  pinned in `scripts/requirements-lint.txt`), so they run on every PR in the always-on
  "Fast validations" job.
- `lint-address-register.py` takes no arguments, scans `git ls-files`, exits 0
  or 1. It needs only the standard library, so it runs on every CI run.

### 8.4 Transactions, Idempotency, and Ordering

D1 static checks (each with a mutation test):

1. Server template sets `disable-cloud-controller: true`.
2. Neither template sets `cloud-provider` as a key or inside any `*-arg` list
   (comments ignored).
3. Both templates set `node-name: {{ inventory_hostname }}` and
   `node-ip: {{ private_ip }}`, each exactly once; the server also sets
   `advertise-address: {{ private_ip }}`. A literal address fails. No other
   line names an identity setting (`node-ip`, `node-name`,
   `hostname-override`, `advertise-address`, `node-external-ip`,
   `bind-address`, `provider-id`), no template pulls in another template, and
   no file under `ansible/` mentions the k3s `config.yaml.d` drop-in
   directory, which k3s would merge over the template. Revision 4 closes the
   spellings the text match missed through checks 12 and 14 below.
12. Identity is set only in the templates, and check 12 is an allowlist. In every
    file under `ansible/` other than the two templates, outside comment lines:
    (a) any upper-case `K3S_*` or `INSTALL_K3S_*` name must be one of `K3S_TOKEN`,
    `K3S_URL`, `INSTALL_K3S_VERSION` or `INSTALL_K3S_SKIP_START` (the names the
    real tree uses; k3s flags and `K3S_*` variables override `config.yaml`);
    (b) a line that pipes to a shell, runs `k3s server` or `k3s agent`, or names
    `ExecStart`, `EnvironmentFile` or `INSTALL_K3S_EXEC` must be one of the
    reviewed lines in the checker's allowlist (today the two `curl ... | sh -`
    install commands); (c) none of the node identity, address, config-file,
    controller-manager or cloud-provider flags may appear: `--node-ip`,
    `--node-name`, `--node-external-ip`, `--hostname-override`,
    `--advertise-address`, `--bind-address`, `--config`, `--kubelet-arg`,
    `--with-node-id`, `--disable-cloud-controller`,
    `--kube-cloud-controller-manager-arg` and the cloud-provider flag.
    Revision 6 (T3-4): the same rules also run on the decoded keys and string values
    of every file under `ansible/` that loads as YAML or JSON, whatever its
    extension (an escape such as `INSTALL_K3S_EXEC` is resolved first); a
    decoded task title (the value of a `name` key) is not a k3s run; an
    `environment:` must be a mapping of plain names; a Jinja `~`
    concatenation in a value fails; and a `config.yaml` path followed by Jinja
    fails (it could hide the drop-in directory). A new `.j2` file is checked like
    any other file.
13. `private_ip`, `inventory_hostname`, `ansible_host`, `ansible_ssh_host` and
    `ansible_default_ipv4` are defined only in the register files. A line match
    (`key:` or `name=`) over every file under `ansible/` is joined by a YAML key
    walk over every `.yml` and `.yaml` file (it sees multi-line flow keys and
    complex keys) and by a failure for any key that holds a Jinja expression.
    `vars_files` fails everywhere, and `include_vars` fails outside the two
    reviewed files that load sibling role defaults. Ansible lets play and role
    variables override inventory host variables (`VERIFIED` in WSL 2026-10-08).
    The path argument inside those two reviewed files is not checked (residual).
    Revision 6 (T3-4): the key walk now covers every file that loads as YAML or
    JSON, any extension (so `host_vars/<host>.json` and a no-extension `vars/main`
    are read), and a `.json`, `.yml` or `.yaml` file that does not parse fails.
14. Template structure, read with the real Jinja lexer (`jinja2`, pinned). Only
    the tags `if`, `elif`, `else`, `endif`, `for` and `endfor` are allowed, and
    they must balance; `raw`, `set`, `macro`, `include` and every other tag
    fails. Comments are dropped as Jinja drops them, so an expression holding the
    characters `{#` is read as an expression, never as a comment. Each
    `{{ ... }}` becomes a placeholder, and the result must parse as YAML with no
    duplicate key; its top-level keys must all be in the checker's reviewed key
    list; every entry of a `*-arg` list must start with a reviewed argument
    name; each required key (checks 1 and 3) must appear exactly once and
    outside any block; and a backslash fails. A new key or argument therefore
    needs a one-line edit to the checker, which a reviewer confirms does not set
    node identity.
    Revision 6 (T3-1 to T3-3): a placeholder hides what an expression renders, so
    every `{{ }}` expression (whitespace collapsed) must be on the checker's
    reviewed expression list, which today equals exactly the expressions the two
    templates use (a test pins this). Every variable those expressions use, and
    every variable the reviewed Jinja definitions behind them use (read with
    Jinja's parser), may be defined anywhere under `ansible/` only as a number, a
    boolean, a list of such values, a plain string of letters, digits and
    `_ . / : , = < > % @ + *`, space and `-` that starts with a letter, digit,
    `_` or `/`, or one of five reviewed Jinja strings; a newline, quote,
    backslash, `#`, `|` or a leading `*`, `&` or `!` could add a key, an argument
    or a block scalar to the rendered config. Values read from the process
    environment at run time (`lookup('env', ...)`) are outside static reach
    (residual). A `#jinja2:` header, in any file under `ansible/`, or a
    `jinja2_*` setting fails, because it changes the delimiters Ansible renders
    with.
4. Inventory: every k3s host has a `private_ip`; all are unique; all are inside
   `private_node_allocation_block`; the VIP is inside `private_network_cidr`,
   outside the node block, and equal to no host address. Already enforced on
   every PR by `scripts/validate-inventory.py` (`VERIFIED`, lines 20–27 and
   269–310), so D1 does not repeat it.

D1 live checks (each with a mutation test):

5. Node name set equals the inventory k3s host set (extra node fails; missing
   node fails).
6. No node has a taint with key `node.cloudprovider.kubernetes.io/uninitialized`,
   at any effect.
7. Each node has exactly one `InternalIP`, equal to its `private_ip`; no
   `ExternalIP`. A reported address outside `private_network_cidr` is never
   printed.
8. `spec.providerID` is absent or empty on every node.

D2 lint rules (each with a mutation test):

9. A dotted IPv4 literal inside the register's `private_network_cidr` in any
   tracked file outside `docs/` and the register files fails unless
   allowlisted. `a.b.c.d/nn` is exempt only when it is a network
   (`ip_network(strict=True)`, prefix below 32): `10.2.1.10/16` and any `/32`
   are host addresses and fail. Files are scanned as bytes, in two views
   (UTF-8 with replacement and, when the file holds NUL bytes, the same with the
   NULs removed, which reads UTF-16 with or without a mark), so one stray byte
   cannot hide a file; every tracked file is scanned, whatever its extension. A literal preceded by a letter and a dot
   (`host.10.2.1.10`) is matched.
10. An allowlist entry without a reason (at least 20 characters and three
    distinct words of three or more letters), outside a test path, with other than three non-empty
    tab-separated fields, or whose literal no longer appears in its file, fails
    (no stale or blanket entries). An unreadable allowlist fails.
11. The register CIDR is read from `all.yml`; if it cannot be read, the lint
    fails rather than passing.

D2 also changes `scripts/netcup-set-nicknames.py` so that `register_vip()` runs
once at the top of `main()`, before authentication and any write, and a
malformed register value raises the script's own error, not a traceback.

All checks are read-only and stateless, so reruns give the same result for the
same inputs. Order does not matter.

### 8.5 Runtime and Capacity Model

D1 and D2 run in the existing CI job in seconds (`ASSUMED`; measured in D1/D2).
D3 makes one `get nodes` call and the existing `verify-cluster` reads. D4
removes one control-plane node for minutes; etcd keeps quorum with two of three
voters (Gate 5 precedent).

### 8.6 Immutable, Idempotent, and Repeatable Delivery

| Deliverable | Immutable | Idempotent | Repeatable |
| --- | --- | --- | --- |
| D1 IIR | Python standard library only; CI runs it at the merged SHA | Read-only; no writes anywhere | `python3 -m unittest tests/test_check_node_identity.py`, `python3 tests/mutation/run_mutants.py check_node_identity` and the static command from a clean checkout |
| D2 IIR | Standard library only; the allowlist is versioned | Read-only | `python3 scripts/lint-address-register.py` and `python3 tests/mutation/run_mutants.py lint_address_register` (and `netcup_set_nicknames`) from a clean checkout |
| D3 IIR | Evidence is append-only, bound to SHA and target UID | Read-only; rerun gives a new dated file, never an edit | Commands recorded in full in the evidence file |
| D4 IIR | Append-only evidence | Not idempotent by nature (a power-off). Control: one drill per authorization, owner-performed, with a recorded stop rule (Section 14) | Method follows Gate 5's seven steps, recorded in the evidence |
| D5 IIR | Append-only closure record | Reopen creates a new record | Section 10 field list |

### 8.7 Agent-Team Loop Charter

Not applicable. This unit uses single-builder execution. Independence comes
from a Test Designer who did not build D1/D2, a Tier 2 reviewer at EG6, and the
owner performing D4 (Tier 4).

Claims in this plan carry `VERIFIED`, `DOCUMENTED`, `ASSUMED` or `UNKNOWN`
labels where they matter.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A node joins with the uninitialized taint | Node object | D1 live FAIL; pods do not schedule there | Platform/SRE | Find the config source in Ansible, fix, converge that node | None yet (Section 15); D1 run |
| A node's address differs from the register | Node object, host netplan | D1 live FAIL | Platform/SRE | Fix inventory or `roles/common`, converge | None yet; D1 run |
| A literal address added to code | Git | CI FAIL (D2) | PR author | Read the value from inventory | CI |
| VIP holder lost | Lease | API through VIP pauses briefly | kube-vip (automatic) | New holder takes the lease | Section 10 |
| VIP does not move | Lease | API unreachable through VIP | Owner + Platform/SRE | Power the node back on; investigate kube-vip; reopen Gate 5 lineage | Drill stop rule (Section 14) |
| Power-off node does not return | etcd 2/3 voters | Cluster runs without redundancy | Owner | netcup console; `maintain-node.yml`; etcd member check | Drill stop rule |
| Wrong cluster targeted | None | D3/D4 FAIL before reads | Verifier | `verify-cluster` UID check runs first | Immediate |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Nodes with uninitialized taint | 0 | D1 live mode | None yet (Section 15) | None |
| Node address drift from register | 0 nodes | D1 live mode | None yet | None |
| API interruption through VIP on holder loss | Owner-set threshold (OD-2) | D4 sustained TCP probe | None | None |
| VIP lease holders | Exactly 1, in `k3s_servers` | `verify-cluster --tags gate5` | None yet | None |

## 11. Security and Privacy

- Authentication and authorization: D1 and D2 hold no credentials. D3 uses the
  default read-only kubeconfig and Ansible's pinned `known_hosts`. Negative
  test: none of the D1/D2 test fixtures is a real kubeconfig.
- Tenant isolation: not applicable; no tenant data is read.
- Network/workload identity: the node addresses here are the underlay for
  Cilium and etcd. Invariant 2 stops a node from joining on the public
  interface.
- Secrets/encryption: none handled. Evidence files must not contain tokens or
  kubeconfig contents.
- Data/PII: none. Evidence omits public addresses (`ansible_host`).
- Abuse controls: an allowlist entry needs a reason and a test path, so the
  lint cannot be silenced by a blanket entry (rule 10).
- Audit/custody: evidence is append-only under `docs/evidence/unit-11/`.

## 12. Migration and Compatibility

- Current-to-target transition: nothing in the cluster changes. D1 and D2 add
  CI checks; D2 replaces three production literals with register values.
- Database evolution: not applicable.
- Mixed-version behavior: not applicable.
- API/event compatibility: `verify-cluster` is unchanged.
- Backfill and reconciliation: not applicable.
- Cutover and point of no return: none. D4 is reversible by powering on.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The checker passes the repository and correct node JSON, and fails every planted fault | D1; INV 1, 2, 4 | Coded (tooling) | `python3 -m unittest tests/test_check_node_identity.py`; `python3 tests/mutation/run_mutants.py check_node_identity`; static mode in CI; `scripts/validate-inventory.py` for check 4 | unit | All pass; one failing mutation per check 1–3, 5–8 and 12–14, the target guard, output redaction and each re-review case (T2R-1 to T2R-6); the mutation run reports zero survivors, no invalid and no timed-out mutant; malformed input, duplicate keys and unreadable files exit 2 | D1 test and mutation output and CI log at merged SHA | Change to D1, a k3s template or the inventory | `PENDING` |
| EG2 | The lint passes main and fails every planted literal | D2; INV 3 | Coded | `python3 -m unittest tests/test_lint_address_register.py tests/test_netcup_set_nicknames.py`; `python3 tests/mutation/run_mutants.py lint_address_register` and `python3 tests/mutation/run_mutants.py netcup_set_nicknames`; lint in CI | unit | All pass; one failing mutation per rule 9–11 and per Tier 2 case; the mutation run reports zero survivors; no production file allowlisted | D2 test and mutation output and CI log at merged SHA | Change to D2, allowlist or register | `PENDING` |
| EG3 | The live cluster has no uninitialized taint and node identity matches the register | D3; INV 1, 2, 6 | Verified (part) | `kubectl get namespace kube-system -o json` and `kubectl get nodes -o json` into D1 live mode | live_runtime | PASS on all checks 5–8 at the locked target UID | D3 evidence file | New SHA of D1, templates or inventory; any node join, rebuild or rename; target change | `PENDING` |
| EG4 | One control-plane node holds the VIP and the API answers through it | D3; INV 5, 6 | Running (C3), Verified (part) | `ansible-playbook playbooks/verify-cluster.yml --tags gate4,gate5` (ANSIBLE_CONFIG set); `kube-vip-ds` ready count | live_runtime | Play PASS; desired = ready = 3 | D3 evidence file | kube-vip version or config change; control-plane node change | `PENDING` |
| EG5 | After a hard power-off of the VIP holder, the API returns through the VIP within the threshold, and identity holds after recovery | D4; INV 1, 2, 5 | Verified | Gate 5 method: identify holder, sustained probe, owner power-off, measure, new holder, power-on, etcd voters, then D1 live mode | live_runtime | Interruption within OD-2; new holder in `k3s_servers`; 3 non-learner voters; D1 live PASS | D4 evidence file | kube-vip version, lease timings, control-plane membership or k3s version change | `PENDING` |
| EG6 | A Tier 2 adversarial review of D1 and D2 ends with no open material finding | D1, D2; INV 3, 6 | Coded | Standard Section 9 loop (≤ 3 builder iterations), then Tier 2 review; a review by a different model than the builders is required after the revision 5 fixes, and its model is verified from the session transcript (the reviews so far are Tier 1) | unit | Zero open material findings | `docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md` (first review, model unverified: MERGE AFTER FIXES, T2-1 to T2-14), `docs/evidence/unit-11/tier2-rereview-d1-d2-2026-10-08.md` (re-review, same model as the builder: MERGE AFTER FIXES, T2R-1 to T2R-9), `docs/evidence/unit-11/tier3-review-577-2026-10-09.md` (review of PR 577, model unproven so Tier 1: DO NOT MERGE, T3-1 to T3-8) and the Tier 2 report | Any D1 or D2 change after the latest review | `PENDING` |
| EG7 | The closure record is complete and matches the register | D5 | Verified (recorded) | Compare record to standard Section 10 and 12.1 | static | Every field present; register row matches; OD-4 resolved (pin made or dated deferral recorded) | D5 closure record | Any reopen | `PENDING` |

Minimum review tier: EG5 Tier 4 (owner performs the power action); EG6 Tier 2.

## 14. Rollback

### 14.1 Triggers and Authority

D1/D2: a false failure that blocks CI. The owner may revert. D4: stop the
drill when the API through the VIP is down longer than twice the OD-2
threshold, when a second node goes NotReady, or when etcd drops below two
voters. The owner decides and acts.

### 14.2 Application and GitOps Reversal

D1 and D2 revert by PR, including their CI steps. D3 changes nothing. Nothing
in Argo CD is touched.

### 14.3 Database and Data Handling

Not applicable for D1–D3. D4: if the powered-off node's etcd member does not
rejoin, follow the Gate 4/5 lineage (`roles/k3s-server` voter assertion,
`playbooks/maintain-node.yml`). An etcd snapshot restore is a separate
high-risk operation and is not part of this rollback.

### 14.4 Event, Workflow, and Object Handling

No in-flight work is owned by this unit. Workloads on the powered-off node are
rescheduled by Kubernetes as in any node loss.

### 14.5 Rollback Verification

After D4: the node is Ready, 3 non-learner etcd voters, one lease holder,
`healthz` through the VIP is `ok`, and D1 live mode passes. After a D1/D2
revert: CI is green on main.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| No continuous alert for the uninitialized taint or address drift; detection only when D1 runs | Medium | Run D1 live before each dependent unit (7, 10, 3, 12) and after any node change | Platform/SRE | Units 29 and 32 | Unit 29 (VMAlert) |
| kube-vip pinned by tag, not digest (IIR immutability gap) | Medium | Tag `v1.2.3` recorded; `imagePullPolicy: IfNotPresent` | Platform/SRE | OD-4 decision | Separate change |
| No approved API interruption threshold exists (Gate 5 measured about 7.45 s) | Medium | D4 cannot pass until OD-2 is decided | Repository owner | Before D4 | NI-1 |
| Rule 9 may flag a four-part version string that looks like a vLAN address in a non-test file, which the allowlist cannot accept | Low | Word-boundary match inside the register CIDR only; a real case needs an owner exception, never a blanket allowlist | Platform/SRE | D2 merge | NI-1 |
| D2 matches only dotted IPv4 literals; hex, integer, concatenated, URL-encoded and IPv6 spellings, `docs/` content of every file type, and a `test_*` file name anywhere are not covered | Low | Disclosed; the lint is a drift guard, not a security boundary; PR review and CODEOWNERS cover the allowlist | Platform/SRE | Unit closure | NI-1 |
| D1 static is a reviewed-list check: a template edit that adds a key or argument needs a checker edit | Low | Intended; the reviewer confirms the new key does not set node identity | Platform/SRE | Unit closure | NI-1 |
| D1 static also fails closed on harmless text under `ansible/` (T2R-7): `private_ip=$(...)` in a shell block, a flag name in a non-comment line or README | Low | Reword the text, or add a reviewed allowlist entry with a reason | Platform/SRE | Unit closure | NI-1 |
| Check 13 does not read the path argument inside the two reviewed `include_vars` files, files outside `ansible/` that Ansible reads (extra-vars files), or `ansible.cfg` (covered by `validate-inventory.py`) | Low | Disclosed; extra vars are an operator input | Platform/SRE | Unit closure | NI-1 |
| The template-variable value rule (check 14) reads definitions under `ansible/` only: extra variables passed with `-e` or from a file outside `ansible/`, and values read from the process environment (`lookup('env', ...)`, which the real `etcd_s3_*` defaults use), are outside static reach; the rendered config is not compared with live k3s | Medium | Disclosed; D3 compares live node identity with the register; the operator sets the environment | Platform/SRE | D3 | NI-1 |
| That the k3s installer persists `K3S_*` variables to the service environment and that flags and environment override `config.yaml` is `ASSUMED` (installer script not read; no live proof) | Low | The checks are stricter than needed, not looser | Platform/SRE | D3 | NI-1 |
| D1 trusts the operator to pipe real `kubectl` output | Low | Evidence records the full command and target UID; Verifier reruns | Platform/SRE | Unit closure | NI-1 |

Open decisions (owner):

- OD-1: run D4 as a hard power-off (recommended; it is the only real holder
  loss) or accept a weaker drill. A weaker drill cannot claim EG5.
- OD-2: the API interruption threshold for EG5. Proposal: 30 s (about four
  times the Gate 5 measurement). `ASSUMED` acceptable; the owner decides.
- OD-3: withdrawn in revision 2. Units 1–2 are closed, so nothing to decide.
- OD-4: pin kube-vip by digest now (separate high-risk change) or record a
  dated deferral. Unit 1 closure finding 2 assigns this to unit 11.
- OD-5: the plan names a Test Designer (not the builder) as gate-test owner for
  D1 and D2, and none has acted (Tier 2 finding T2-10). Either an independent
  Test Designer pass is recorded, or the owner records a scoped waiver. EG1 and
  EG2 cannot be marked `PASS` before one of the two.

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| CI log for D1 | D1 / EG1 | 4 | unit | Pending | N/A | N/A | Pending | CI | Section 13 EG1 | GitHub run ID | GitHub retention | Pending | No live proof |
| CI log for D2 | D2 / EG2 | 4 | unit | Pending | N/A | N/A | Pending | CI | Section 13 EG2 | GitHub run ID | GitHub retention | Pending | No live proof |
| `docs/evidence/unit-11/d3-live-<UTC date>.md` | D3 / EG3, EG4 | 4 | live_runtime | Pending | kube-vip tag `v1.2.3` (digest UNKNOWN) | Pending (UID check) | Pending | Verifier | Section 13 EG3, EG4 | Git blob | Permanent | Pending | Window only |
| `docs/evidence/unit-11/d4-failover-<UTC date>.md` | D4 / EG5 | 4 | live_runtime | Pending | As above | Pending | Pending | Owner + Verifier | Section 13 EG5 | Git blob | Permanent | Pending | One holder, one drill |
| `docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md` (first review, reviewed #572 `b78034a8` and #576 `b1aa1827`) | D1, D2 / EG6 | 3 | unit | `b78034a8`, `b1aa1827` | N/A | N/A | 2026-10-08 about 20:22–20:38 | Separate-context reviewer, Tier 1 (model unverified) | Standard Section 9 | Git blob | Permanent | `PARTIAL` (MERGE AFTER FIXES) | Not an independent-model review; invalidated by the revision 4 fixes |
| `docs/evidence/unit-11/tier2-rereview-d1-d2-2026-10-08.md` (re-review, reviewed #572 `9d0ffdb4` and #576 `6e2fb166`) | D1, D2 / EG6 | 4 | unit | `9d0ffdb4`, `6e2fb166` | N/A | N/A | 2026-10-08 about 22:20–23:08 | Separate-context reviewer on `claude-sonnet-5-5`, Tier 1 (same model as the builder) | Standard Section 9 | Git blob | Permanent | `PARTIAL` (MERGE AFTER FIXES) | Not an independent-model review; invalidated by the revision 5 fixes |
| Tier 2 review report (different model, verified) | D1, D2 / EG6 | 5 | unit | Pending | N/A | N/A | Pending | Tier 2 reviewer | Standard Section 9 | Git blob | Permanent | Pending | No review proves correctness |
| `docs/evidence/unit-11/closure-<UTC date>.md` | D5 / EG7 | 4 | static | Pending | N/A | Pending | Pending | Platform/SRE | Section 13 EG7 | Git blob | Permanent | Pending | As stated in the record |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1–EG7 `PENDING`
- Required capability maturity: not met (all three capabilities `Coded`)
- Rollback viability: not yet exercised
- Residual-risk authorization: Pending (owner)
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: none
