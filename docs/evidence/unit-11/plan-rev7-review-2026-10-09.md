# Unit 11 plan revision 7: adversarial plan review (2026-10-09)

- **Reviewed:** `docs/Engineering Documents/unit-11-node-identity-plan.md` at commit `ab68d5e` (PR #577 head), diffed against revision 6 at `7a8d91f`. Read-only throwaway worktree, removed. No repository, GitHub or cluster changes.
- **Plan author:** planning agent on Claude Opus 5.5.
- **Reviewer model: VERIFIED `claude-sonnet-5-5`** (36 messages in the saved subagent transcript, no other model). This is a different model from the plan author, so it is a fair plan review. It is **not** EG6-eligible for D1/D2, because Sonnet 5.5 wrote the revision 4–6 D1/D2 code.
- **Method:** read the standard, CLAUDE.md, the T4 review and the real Ansible roles and playbooks; some Ansible behaviour was tested on ansible-core 2.20.1 in WSL (the repo pins 2.21.4).
- **Proof class:** `static` (plan review), with a few `integration` probes of Ansible behaviour.
- **Saved by:** the planning session, condensed from the reviewer's hand-back; nothing weakened. The planner spot-checked R7-9 (`is_first_server` is also set in `ansible/roles/verify-cluster/tasks/main.yml`): VERIFIED.

## Verdict

**APPROVE AFTER FIXES.** The direction is right: check the render, the files and the node object, not the source text. Two design defects would break or mislead the first real run (R7-1, R7-2), and two gaps still let a wrong identity through (R7-3, R7-4).

## Findings

| ID | Sev | Section | Finding | Fix |
| --- | --- | --- | --- | --- |
| R7-1 | High | 8.1, D7 | The config template task carries `notify: restart k3s`. Moving it into a shared `render-config.yml` that D7 and D8 (a) also include either restarts k3s on every D8 (a) run (a temp file is always `changed`) and errors in D7 CI (no handler), or drops the notify so a real config change is never applied. | Keep the notify on the real write only (parameterised `notify`, or `apply:` on the include in `main.yml`); test that the real write notifies and D7/D8 (a) never do. |
| R7-2 | High | 8.1, D10 | Under `--check`, `tempfile` is skipped and a delegated `template` writes nothing (tested on 2.20.1), so D8 (a) has no file and D10's check-mode step fails. Making the render `check_mode: false` in the shared file would make the real write ignore check mode too. `delegate_to` is not a valid attribute of `include_role` (tested); it must be `apply: {delegate_to: localhost, become: false}`. With `apply`, role defaults and inventory vars do load (tested). `become: false` on a controller needing a sudo password was not tested. | Per-include `check_mode` expression with tests for both paths; correct the `include_role` wording; state `become: false`. |
| R7-3 | High | 8.1, 3.1 | D8 (c) can read the pre-restart node object: agents restart with `--no-block`, and a bad `node-ip` shows only after kubelet's first status sync. The plan also places (c) before the existing waits (8.1) but says it replaces the membership test that sits after them (3.1). | Retry (c) until the node Lease `renewTime` is later than the unit's `ActiveEnterTimestamp`; fix the placement contradiction. |
| R7-4 | High | 8.1, 8.4 R8 | (b) is not tied to what k3s starts with: a writer between (b) and the restart, or after it, passes (a)–(c) when its key is invisible on the node object (for example `advertise-address` or `kube-apiserver-arg=advertise-address=<public>`); R8 is a blacklist; the installer unit loads three env files (`/etc/default/%N`, `/etc/sysconfig/%N`, `k3s.service.env` — reviewer's recollection, `DOCUMENTED` at best, not checked here), not one; `systemctl cat` misses manager-level environment. | Hash the validated `config.yaml` at (b) and re-check after (c); no task between (b) and `flush_handlers`; R8 as a whitelist (`ExecStart` normalises to exactly `k3s server` or `k3s agent`); read all env files and check `K3S_URL`'s value; add `systemctl show -p Environment,EnvironmentFiles,DropInPaths,FragmentPath`. |
| R7-5 | Medium | 8.6, EG10 | "A clean run changes nothing" is false: `tempfile` and `file state=absent` report `changed=1` every run (tested). `--diff` on the render would print the config. | `changed_when: false` on temp, cleanup and render tasks; `diff: false` on the (a) render. |
| R7-6 | Medium | D10, EG12 | "No change to the unit" in check mode is vacuous (the installer task is skipped). The normal run also applies any other pending drift (audit policy, resolv-conf) and restarts k3s through their notifies. | Require an empty diff for every task of both roles, or list expected changes with owner sign-off before the real run. |
| R7-7 | Medium | 9, 14.4 | A bad file stays on disk after (a)/(b) fails; `Restart=always`, a crash or a reboot then loads it. Risk tier A rollback is not exercised. | `template backup: true` in a block/rescue that restores the old file; add a revert drill to D10 or record an owned residual risk. |
| R7-8 | Medium | 7, EG10, EG12 | Failure paths are proved only with synthetic input; D10 shows only the clean path, yet C4 can reach Verified. How a CI runner gets a fake k3s unit for `systemctl cat` is unstated. | Mark C4 "Verified (part)" or add a live negative test on a non-cluster VM; state how the unit test gets a unit. |
| R7-9 | Medium | 8.1, 15 | (a) does not see task keywords (`vars`, `loop_var`, `register`) on the include in `main.yml`; `is_first_server` is also set in `verify-cluster` (VERIFIED by the planner); Section 15 says D9 sees host drift, but D9 reads only the node object; the controller-has-the-checkout claim is unlabelled. | Forbid `vars`, `loop`, `when` on that include in rule 15 or soften the claim; handle the `verify-cluster` copy; add a read-only file/unit check to D9 or state the gap; use `ansible_playbook_python` and `role_path`, label `ASSUMED`. |
| R7-10 | Medium | 8.4 | D6 does not constrain `node-taint` (or `node-label`) values; a variable change could set the uninitialized taint and pass D6, D7 and (a). | Rule: `node-taint` values must not name that key; restrict `node-label` similarly. |
| R7-11 | Medium | 8.4 | A stale old node object with correct addresses passes the per-node (c) if the node name changed. | D8 (c) and D9 assert the node set and a fresh Ready or Lease, as D1 live check 5 does. |
| R7-12 | Medium | 3, 15 | D6–D10 widen the unit: D8/D10 change the production bootstrap roles (CLAUDE.md Sections 11, 12). The open decisions do not ask whether to build D8/D10 at all. | Add OD-8: build D8/D10, or stop at D6/D7/D9. |
| R7-13 | Low | various | `get.k3s.io` is unpinned and R8 depends on it; residual-risk expiries are not dates; invariant 6 says nothing writes but D7/D8 write controller temp files; OD-7 states no consequence (merging #577 as a drift guard leaves T4-1..T4-5 known-open in a required CI check). | Add a k3s version or installer change to the EG10/EG12 triggers; date the expiries; fix invariant 6; state OD-7's consequences. |

## T3/T4 closure as designed

T3-1..T3-3, T4-2, T4-3 (render forms): closed by D7 and (a) only once R7-1 and R7-2 are fixed; forms on the real write task are caught by (b) only. T4-1, T3-4, T4-4, T4-5 (other writers): caught by (b) only, with the R7-4 gaps; D7 cannot see them. T4-6..T4-8: plausible.

## What held

Role order, `serial: 1` with `any_errors_fatal`, the weak membership test and the missing agent post-restart check are described accurately (VERIFIED against the roles). ansible-core depends on Jinja2 and PyYAML (2.20.1 metadata). `include_role` with `apply:` loads role defaults and inventory vars (tested). The `validate:`-runs-on-host claim, the 16-section scaffold, cumulative D1–D10 and EG1–EG12, the evidence manifest fields and the six maturity columns conform; C4 "Running N/A" is defensible. The plan authorizes nothing and keeps D8/D10 behind CLAUDE.md Section 12; `integration` for D7/D8 is not overstated; the EG6 independence note is honest; the unretained observation is not counted as evidence.

## What this review does not prove

No cluster contact. k3s precedence, installer env files and `systemctl cat` behaviour were not checked on a real host. Ansible behaviour was tested on 2.20.1, not the pinned 2.21.4. The D1 script was read only for structure. `become` on a delegated controller task was not tested. This review does not clear EG6 for D1/D2.
