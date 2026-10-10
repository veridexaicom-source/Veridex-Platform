# Unit 11: finding closure matrix (2026-10-09)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 14 (supersedes the earlier versions of this matrix).
- **Purpose:** one place that shows, for every finding from the reviews so far, where the plan closes it, which deliverable and Exit Gate carry it, and which test proves it. A finding is not closed by plan text alone: the "State" column says whether it is closed in code, in plan text only, or open. `PLAN` means the design is written in revision 8 and nothing is built; no maturity state moves.
- **Role:** planning agent (Sonnet 5.5). Static record, proof class `static`. It proves no behaviour.
- **Review records:** `tier2-review-d1-d2-2026-10-08.md` (T2-), `tier2-rereview-d1-d2-2026-10-08.md` (T2R-), `tier3-review-577-2026-10-09.md` (T3-), `tier2-review-577-head-7a8d91f-2026-10-09.md` (T4-), `plan-rev7-review-2026-10-09.md` (R7-), `plan-rev8-review-iteration1-2026-10-09.md` (R8-), `plan-rev9-review-iteration2-2026-10-09.md` (R9-), `plan-rev10-review-iteration3-2026-10-09.md` (R10-), `plan-rev11-review-iteration4-2026-10-09.md` (R11-), `plan-rev12-review-iteration5-2026-10-09.md` (R12-).

## Revision 14 note: what "closed in plan text" means now

Revision 14 of the plan moved the deploy-time guard (D8, D10, capability C4, EG10, EG12, EG13) to a successor packet. Every row below whose test or closing section names D8, D10, EG10, EG12, EG13, steps (A) to (D) or the restore path is therefore **moved, not closed**: its design text is kept unchanged in `docs/evidence/unit-11/deploy-time-guard-design-record-2026-10-09.md` and nothing in unit 11 closes it. Rows about D1, D2, D6, D7, D9, the plan linters and the plan's own consistency stay with the plan. The state column is still `PLAN` (designed in text, nothing built) except where a row says built or moved. Built at repository head: rule 15a (R12-3, T4-1 partly), the colon form of `jinja2_*` (T4-8), the T4-6 tests, console-safe output (T3-8), exact reviewed fixture paths and the 20-character reason without padding (T3-6, T2R-8), and the plan linters' empty-run guard.

## R7 findings (plan revision 7 review) — closed in revision 8 text (rows corrected in revision 13)

| ID | Plan section | Deliverable and gate | Test that will prove it | State |
| --- | --- | --- | --- | --- |
| R7-1 shared render file vs the restart notify | 8.1 "shared render file": no `notify` in the shared file; a separate `Request k3s restart` task with `changed_when` and `notify`; `include_tasks` carries no keyword (3.3) | D7, D8; EG9, EG10 | Controller test: the real write notifies the handler and the controller render never does (D8, EG10) | `PLAN` (mechanism `ASSUMED` until D7 proves it on 2.21.4) |
| R7-2 check mode and `include_role` delegation | 8.1: inside a role `include_tasks` with `apply: {delegate_to: localhost, become: false, check_mode: false}`; D7 (a playbook) uses `include_role` with `tasks_from` and no delegation; owner/group `omit` on a render (R8-1); new read-only commands `check_mode: false` | D7, D8; EG9, EG10 | Controller tests run (A) in check mode and normal mode on the pinned 2.21.4; the iteration 1 reviewer already tested the `apply` and check-mode parts | `PLAN` (partly tested by the reviewer) |
| R7-3 stale node object | 8.1 (C): Lease `renewTime` and Ready `lastHeartbeatTime` later than the unit's `ExecMainStartTimestamp` read after the flush, `MainPID` changed when a restart was expected, retried within the existing budget, fail not pass (R8-5); (C) sits where the old membership assert sits | D8, D9; EG10, EG11 | Synthetic node JSON with a stale Lease; fixed-timestamp unit tests | `PLAN` (Lease as heartbeat `ASSUMED`) |
| R7-4 (B) not tied to what k3s starts with | 8.1 (B), (D), 8.4 R8: whitelist `ExecStart`, one reviewed drop-in, every environment file listed by `EnvironmentFiles`, `DefaultEnvironment`; SNAPSHOT 1 and SNAPSHOT 2 compare; no write between (B) and (D) (rule 15) | D6 `host`, D8; EG8, EG13 | Scratch-host faults: write between (B) and (D), extra env file name, changed `ExecStart`; D1 rule 15 mutants | `PLAN` (unit shape `ASSUMED` until EG13) |
| R7-5 "clean run changes nothing" false | 8.6, 8.1: `changed_when: false` on tempfile, cleanup and read-only tasks; on the shared task `changed_when: _k3s_config_write.changed and k3s_render_dest is not defined` (R8-2); `diff: false`, with its effect on `--check --diff` stated | D7, D8; EG9, EG10, EG12 | Second run reports no change from the new tasks | `PLAN` |
| R7-6 weak check-mode criterion | 3.1 D10, EG12: empty `changed` set for every task of both roles, or owner-approved expected changes; 8.1 says the unit is covered by (B) and D9, not by check mode | D10; EG12 | D10 evidence | `PLAN` |
| R7-7 bad file left on disk, rollback unexercised | 8.1 restore: `backup: true` and a `rescue:` that restores the previous file; Section 9, 14.4; 15 records live restore as scratch-host only | D8; EG13 | Scratch-host test: failing (B) after a changed write restores the file and queues no restart | `PLAN` |
| R7-8 C4 Verified without failure tests | 7.6, 13: new EG13 (`isolated_runtime`, scratch host), C4 `Verified` only when EG10, EG13 and EG12 pass; OD-9 for the host | D8; EG13 | Scratch-host test | `PLAN` (needs OD-9) |
| R7-9 over-stated claims | 3.3 and 8.4 rule 15 (no keywords on the include); 8.1 `is_first_server` stated accurately; D9 reads host files (3.1, 8.1); controller checkout labelled `ASSUMED` | D8, D9; EG10, EG11 | Rule 15 mutants; D9 fixture host tree | `PLAN` |
| R7-10 taints and labels unconstrained | 8.4 R9 | D6; EG8 | One failing case per taint and label violation | `PLAN` |
| R7-11 stale object with correct addresses | 8.1 (C): this node's object, fresh, no node name outside the inventory, no other node object with this address; the full set and Ready are checked by D9 and D3 (R8-4); invariant 2 | D8, D9; EG10, EG11 | Synthetic JSON: renamed node, duplicate address | `PLAN` |
| R7-12 scope widens the unit | 3, 6, 15: D8 and D10 conditional on OD-8, with consequences stated | owner | none (a decision) | `PLAN`; owner decision OD-8 open |
| R7-13 low items | 2 and 13 triggers (installer URL or k3s version change); 15: every row now has a date (R8-13); invariant 6 reworded and made true for D9 (R8-3); OD-7 consequences | various | none (text) | `PLAN` |

## R8 findings (hardening-loop iteration 1 on revision 8) — closed in revision 9 text

| ID | Plan section | Deliverable and gate | Test that will prove it | State |
| --- | --- | --- | --- | --- |
| R8-1 controller render fails on `chown` | 8.1 shared render task: `owner`/`group` `omit` when `k3s_render_dest` is defined | D7, D8; EG9, EG10 | D7 and D8 (A) run on a runner and controller without root | `PLAN` (fix tested by the reviewer on 2.21.4) |
| R8-2 render reported `changed` every run | 8.1: `changed_when` and `backup` keyed on `k3s_render_dest`; 8.6 | D7, D8; EG9, EG10, EG12 | Second run reports no change from the new tasks; the real write still notifies | `PLAN` (fix tested by the reviewer) |
| R8-3 D7 and D9 cannot use the in-role include | 8.1: D7 `include_role` with `tasks_from`; D9 judges each host's own `config.yaml`, no render; invariant 6 | D7, D9; EG9, EG11 | D7 job on 2.21.4; D9 fixture host tree | `PLAN` |
| R8-4 (C) breaks a fresh bring-up | 8.1 (C) and invariant 2: no Ready, no full set in D8; D9 and D3 keep both | D8, D9; EG10, EG11 | Bring-up cases pass (C): incomplete set, not-Ready node | `PLAN` |
| R8-5 restart mark taken before the restart | 8.1 (C): `ExecMainStartTimestamp` and `MainPID` after the flush | D8; EG10, EG13 | Fixed-timestamp unit tests; scratch-host run | `PLAN` (Lease semantics `ASSUMED`) |
| R8-6 SNAPSHOT 2 fails on a first install | 8.1 (D): listing covers only `config.yaml*`, names only | D8; EG13 | Scratch-host clean first install | `PLAN` |
| R8-7 order text contradicts the real roles | 8.1 order: the existing order is unchanged and (B) follows the existing `daemon-reload` (R9-2, R10-10); (A) at the top of the role | D8; EG10 | rule 15a baseline on the real tree (D1, EG1) and rule 15c with a test that the existing task order is unchanged (D8, EG10) | `PLAN` |
| R8-8 missing optional env files, `ExecStartPre`, distro drop-ins | 8.1 (B), 8.4 R8: `stat` first, optional files empty, whitelists recorded by EG13 | D6 `host`, D8; EG8, EG13 | Fixture host tree with a missing optional file | `PLAN` (unit shape `ASSUMED`) |
| R8-9 secrets in slurp output | 8.1 (B), 11, 3.3: `no_log: true` on every slurp, snapshot and checker task | D8, D9; EG10, EG13 | Test: `K3S_TOKEN` and `etcd-s3-*` values absent from a failing run with the installer skipped and verbosity below 3 (at `-vvv` the installer prints the token; R10-2) | `PLAN` |
| R8-10 rescue unspecified | 8.1 restore: block span, guard on `_k3s_b_started` (set at the start of (B)) and `backup_file is defined`, and an unconditional final `fail` (R9-1); 9, 15: unit and env files not restored | D8; EG13 | Scratch-host restore test | `PLAN` |
| R8-11 rule 15 fails on the current tree | 8.4 rule 15: tasks with write modules on exact paths, reviewed exempt list | D1; EG1 | Rule 15 baseline on the real tree plus mutants | `PLAN` |
| R8-12 scratch host has no register | 8.3, OD-9: `--register-file`, `tests/fixtures/unit-11-scratch/` | D6, D8; EG13 | Scratch run with its own inventory | `PLAN` (needs OD-9) |
| R8-13 low items | 15 dated rows; 8.1 `diff: false` effect and tempfile mode; 7.6 and OD-8 wording | various | none (text) | `PLAN` |

## R9 findings (hardening-loop iteration 2 on revision 9) — closed in revision 10 text

| ID | Plan section | Deliverable and gate | Test that will prove it | State |
| --- | --- | --- | --- | --- |
| R9-1 rescue can swallow failures | 8.1 Restore: unconditional final `fail`; restore tasks guarded by `_k3s_b_started` set at the start of (B); 9 | D8; EG13 | Scratch-host test: a non-(B) failure inside the block still fails the play | `PLAN` (failure shown by the reviewer on 2.21.4) |
| R9-2 (B) reads stale systemd state | 8.1 order and (B): (B) after the existing `daemon-reload`; `NeedDaemonReload=no`; drop-in directory on disk compared with `DropInPaths` and in both snapshots; rescue reloads; rule 15 | D8; EG13 | Scratch-host test: a drop-in written before the reload fails (B); a fresh install passes | `PLAN` (stale view shown by the reviewer on systemd 259) |
| R9-3 freshness inputs not implementable | 8.1 (C): `--timestamp=unix`, retry until started, two retry tasks for agents, MainPID rule skipped in check mode | D8; EG10, EG13 | Fixed-timestamp unit tests; check-mode run; scratch-host run | `PLAN` (`--timestamp=unix` support `ASSUMED`) |
| R9-4 wrong installer-condition claim | 8.1 Restore and 15 corrected to "whenever the unit is not active" | D8; EG13 | none (text); EG13 plants the fault | `PLAN` |
| R9-5 rule 15 contradicts the design, misses agent paths | 8.4 rule 15: separate task files `guard-render.yml`, `guard-files.yml`, `guard-node.yml`; agent patterns added | D1, D8; EG1 | Rule 15 baseline on the real tree and mutants | `PLAN` |
| R9-6 optional env file form | 8.1 (B): `(ignore_errors=yes)` form | D6 `host`; EG8 | Fixture with an optional file | `PLAN` |
| R9-7 stale text | Document Control, manifest revision labels, matrix rows, independence note, 8.1 | none (text) | none | `PLAN` |

## R10 findings (hardening-loop iteration 3 on revision 10) — closed in revision 11 text

| ID | Plan section | Deliverable and gate | Test that will prove it | State |
| --- | --- | --- | --- | --- |
| R10-1 `backup: true` breaks (B) and loops the restore | 8.1 (B), (D): only `*.conf` names count in the drop-in listing and both snapshots | D8; EG13 | Scratch-host case: a legitimate `override.conf` change on a correct node passes with its backup copy present | `PLAN` (failure shown by the reviewer on 2.21.4) |
| R10-2 false `-vvv` no-token claim | 8.1 output hygiene, 11, 3.3, 15: claim narrowed to runs with the installer skipped and verbosity below 3; evidence captured below `-vvv`; dated residual | D8, D10; EG10, EG12, EG13 | Leak test at each (B) task with the installer skipped | `PLAN` (token print shown by the reviewer) |
| R10-3 freshness reads stale values on agents | 8.1 (C): `MainPID` change and `ActiveState` not `deactivating` inside the `until` when a restart is expected; `@` stripped; `man systemctl` cited (`DOCUMENTED`) | D8; EG10, EG13 | Fixed-timestamp unit tests; scratch-host agent restart | `PLAN` (node systemd 255 `ASSUMED`) |
| R10-4 rule 15 flags the firewall role and the plan's own rescue | 8.4 rule 15: exact k3s unit paths, restore tasks reviewed by name, `shell` not parsed, script output recorded in EG1 evidence | D1; EG1 | Rule 15 baseline on the real tree | `PLAN` |
| R10-5 wrong recovery path | 8.1 Restore, 15: no existing procedure; manual, owner-authorized path prototyped by EG13 | D8; EG13 | EG13 prototype | `PLAN` |
| R10-6 `no_log` hides the checker reason | 8.1 output hygiene: rescue prints only `.msg` and the checker's `stdout_lines` | D8; EG10, EG13 | Leak and readability tests | `PLAN` |
| R10-7 EG6 loophole | 2 independence note, 13 EG6: model that wrote none of the code, whatever the harness | EG6 | Review record model check | `PLAN` |
| R10-8 plan too large, D8 keeps changing | 3 provisional-design paragraph; OD-10 (split D8/D10 into their own plan, prototype first); recommendation stated | owner | none (a decision) | `PLAN`; owner decision OD-10 open |
| R10-9 `_k3s_b_started` leaks between plays | 8.1 Restore: set `false` at the start of the block | D8; EG13 | Second-play test | `PLAN` |
| R10-10 consistency | D9 row Exit Gate column; (C) server/agent read split; "move daemon-reload" wording | D9, D8 | Reference check script | `PLAN` |

## R11 findings (hardening-loop iteration 4 on revision 11) — closed in revision 12 text

| ID | Plan section | Deliverable and gate | Test that will prove it | State |
| --- | --- | --- | --- | --- |
| R11-1 D7 edits production roles without high-risk treatment | 3.1 D7 and D8, 6 D7 row, 8.1 stages: D7 owns new `render-config.yml` files that no `main.yml` includes, edits neither role, and keeps each equal to the real template task by a parity test; D8 alone moves the real write | D7, D8; EG9, EG10 | Parity test passes on the real tree and fails on a planted difference (EG9) | `PLAN` |
| R11-2 rule 15 dependency cycle | 8.4: rule 15 split into 15a (D1, valid today), 15b (D7), 15c (D8); EG1 covers 15a only | D1, D7, D8; EG1, EG9, EG10 | 15a baseline on the real tree; 15b parity; 15c includes and order | `PLAN` |
| R11-3 `no_log` does not hide `msg` | 8.1 Failure messages: ban secrets in `msg`/`fail_msg`; leak test per task | D8; EG10, EG13 | Leak test at each task of (A) to (D) and the rescues | `PLAN` (behaviour shown by the reviewer on 2.21.4) |
| R11-4 spoofable exemption, missing path patterns | 8.4 15a: list keyed on file, module, task name and exact `dest`; patterns `k3s_config_dir`, `k3s_agent_config_dir`, `kubelet_resolv_conf_path` | D1; EG1 | 15a mutants: a spoofed task name and variable-path writers are flagged | `PLAN` |
| R11-5 Section 12 facts scattered, expected-change list after the fact | 12.1 box; 3.1 D10 and EG12: the expected-change list is committed and approved before the check-mode run | D8, D10; EG12 | D10 evidence | `PLAN` |
| R11-6 no way to show the checker's `FAIL:` lines | 8.1 Failure messages: each guard file's rescue prints `stdout_lines`; (D) is an assert on hashes without `no_log` | D8; EG10 | Readability test | `PLAN` |
| R11-7 stale text | EG6 row; 3.1 (B); Section 2 version note | none (text) | none | `PLAN` |
| R11-8 new `register`s for `_k3s_restart_expected` | 3.1 D8 | D8; EG10 | none (text) | `PLAN` |

## R12 findings (hardening-loop iteration 5 on revision 12) — closed in revision 13 text

| ID | Plan section | Deliverable and gate | Test that will prove it | State |
| --- | --- | --- | --- | --- |
| R12-1 parity test misses wrapping vars, play vars and a differing `is_first_server` | 3.1 D7, 8.4 15b: three extra conditions | D7; EG9 | Planted failing case for each | `PLAN` |
| R12-2 objective and risk rows untrue under OD-8 stop or OD-10 split | 1, OD-8, OD-10: reduced objective and the Section 15 rows that change | owner | none (decisions) | `PLAN`; owner decisions open |
| R12-3 rule 15a misses looped values, some modules, one agent task | 8.4 15a: looped and `with_*` values, `get_url`, `assemble`, `patch`, `git`, `uri`; 11 flagged tasks listed | D1; EG1 | 15a baseline on the real tree | `PLAN` |
| R12-4 stale matrix text | this matrix | none (text) | none | `PLAN` |
| R12-5 stale plan text | 3 provisional-design paragraph; 8.1 item 1 | none (text) | none | `PLAN` |
| R12-6 EG10 and EG13 omit assigned items | 13 EG10 (rule 15c, task-order test), EG13 (manual recovery) | D8; EG10, EG13 | as listed | `PLAN` |
| R12-7 open decisions out of order | 15 order OD-8, OD-9, OD-10 | none (text) | none | `PLAN` |

## T4 findings (review of head `7a8d91f`)

| ID | Where closed | Deliverable and gate | State |
| --- | --- | --- | --- |
| T4-1 Critical, other tasks write `config.yaml` | 8.1 (B) and (D) read the written file and any writer is caught; rule 15a as drift signal (D1) | D8, D9, D1; EG10, EG13, EG1 | `PLAN`; rule 15a not yet built |
| T4-2 High, variables from task keywords, unparsable files | D7 render with Ansible's own precedence; D8 (A) render at deploy; (B) | D7, D8; EG9, EG10 | `PLAN` |
| T4-3 High, template delimiter options | D7 and (A) render through the shared task, so the options apply; R2, R4 on the result; rule 15 keeps the include keyword-free | D6, D7; EG8, EG9 | `PLAN` |
| T4-4 High, `{# #}`-prefixed unit lines | (B) reads the unit and drop-ins the unit actually lists, not source text | D8; EG13 | `PLAN` |
| T4-5 Medium, Jinja-built names, `+` concatenation | Same: the effective files and rendered config are judged, not the source | D6, D8; EG8, EG13 | `PLAN` |
| T4-6 Medium, test gaps | 8.4 D1 items: expression inside `{% if %}`, leading quote | D1; EG1 | built at revision 13 (tests added; mutants pending) |
| T4-7 Medium, CODEOWNERS unenforced | 2, 11, 15, OD-6 | owner | open (owner decision) |
| T4-8 Low, `jinja2_native:` colon form; plan header | 8.4 D1 item; this plan's Document Control | D1; EG1 | built at revision 13 (colon form); header text fixed |

## T3 findings

| ID | State |
| --- | --- |
| T3-1, T3-2, T3-3, T3-4 | closed in code at `7a8d91f` for the reviewer's inputs; the remaining forms are covered by the T4 rows above |
| T3-5 mutation survivors | closed: D1 403/403, lint 84/84, nicknames 19/19 (builder run); re-run is an EG1/EG2 revalidation trigger |
| T3-6 plan text and CODEOWNERS | closed in code and text; CODEOWNERS does not enforce (T4-7) |
| T3-7 | closed in tests |
| T3-8 console `UnicodeEncodeError` | built at revision 13 for the lint and the checker (ASCII-only output, tested with a cp1252 console) |

## T2 and T2R findings

Closed in code across revisions 4–6 for T2-1 to T2-9, T2-11 to T2-14 and T2R-1 to T2R-6, T2R-8 and T2R-9 (see `d1-hardening-2026-10-08.md`, `d2-hardening-2026-10-08.md` and `d1-d2-revision6-hardening-2026-10-09.md`), with these still open and carried in Section 15: T2-10 (OD-5, no Test Designer pass), T2R-7 (disclosed false positives), the `test_*` allowlist exemption and the padded-reason gap in rule 10.

## What this matrix does not prove

It maps findings to plan text and planned tests. Nothing in a `PLAN` row is built or tested. The hardening loop stopped at its cap of five iterations at revision 12 (no Critical or High finding at iteration 5); revision 13 corrects the iteration 5 findings and has had no review. A review by a model that wrote none of the code (Section 13, EG6) and the builds of D6 to D10 are still owed.

## Update 2026-10-09 (D6 and D7 built)

D6 (`rendered` and `host` modes) and D7 (CI render of both templates for five hosts, rule 15b parity) are built and tested at Tier 0; see `d6-d7-build-2026-10-09.md`. Effect on the rows above: T4-2, T4-3 and T4-5 move from `PLAN` to built for the rendered half (D7 renders with Ansible's own precedence and D6 judges the result); the running-file half stays with D9, which is not built. T4-1 and T4-4 stay `PLAN` (they depend on D9 and the deferred deploy-time guard). Nothing here is reviewed by a model that wrote none of the code, and CI has not yet run the D7 job on the pushed head.

## Update 2026-10-09 (D9 built)

D9 (read-only node-object checks 5-10 and the per-node host check, `verify-cluster --tags gate4`) is built and tested at Tier 0; see `d9-build-2026-10-09.md`. Effect: T4-1 and T4-4 (writers and unit text on a running node) now have a check that reads the running files, but only after the fact and only against fixtures; they stay `PLAN` for the deploy-time half (the deferred packet) and are not closed. D9 has never run on a real node, its unit-shape assumption is unverified, and its YAML has no mutation result.

## Update 2026-10-10 (first live D9 runs)

The first live run (`d9-first-live-run-2026-10-10.md`) failed on two checker defects (repeated `EnvironmentFiles` lines; `DefaultEnvironment` is not a manager property), both fixed and recorded in `d9-unit-shape-2026-10-10.md`. A clean full run of `verify-cluster --tags gate4` at branch head `25d819fa` then passed on all five nodes (`d3-live-gate4-2026-10-10.md`). This is point-in-time evidence at an unmerged SHA for `gate4` only; `gate5`, D4 and D5 are not done, and no row above moves to closed on this evidence.
