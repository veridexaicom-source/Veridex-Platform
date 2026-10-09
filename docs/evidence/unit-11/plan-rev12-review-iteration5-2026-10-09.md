# Unit 11 plan revision 12: hardening loop, iteration 5 review (2026-10-09)

- **Reviewed:** `docs/Engineering Documents/unit-11-node-identity-plan.md` at commit `ca74a5a` (PR #577 head), revision 12.
- **Reviewer model: VERIFIED `claude-opus-5-5`** (40 messages in the saved subagent transcript, no other model). Same model as iterations 1 to 4, so Tier 1. A Fable 5.1 reviewer failed three times for lack of credits, and a first Opus attempt was cut off by a session limit; this report is from the retry.
- **Method:** ansible-core 2.21.4 (WSL, localhost); rule 15a prototyped as a Python script over the real `ansible/` tree; a `render-config.yml` built from the plan's description rendered all five hosts through `include_role` with `tasks_from` and `connection: local` (`changed=0`). No cluster contact, no repository changes.
- **Proof class:** `static` (plan review) with `integration` probes.
- **Position in the loop:** iteration 5 of 5, the cap in standard Section 9. Remaining findings are reported, not closed silently. Revision 13 corrects them as text edits and has had no review.
- **Saved by:** the planning session, condensed from the reviewer's hand-back; nothing weakened.

## Verdict

**APPROVE AFTER FIXES, as a plan only, not for building.** No Critical or High finding. Three Medium and four Low. None blocks the owner approving the plan text. R12-1 should be fixed before D7 is built; R12-2 is the revision that OD-8 or OD-10 already needs.

## Findings

| ID | Sev | Finding | Fix |
| --- | --- | --- | --- |
| R12-1 | Medium | Parity test 15b compares only the one template task. D7 never runs `main.yml` or the install playbooks, so parity cannot see (a) a `block:` with `vars:` or `module_defaults` around the real task (block vars beat inventory), (b) play `vars`, `vars_files` or role parameters added to the install playbooks (none today, `VERIFIED`), (c) the server's `set_fact is_first_server` (in `main.yml` line 24 and a second copy in `render-config.yml`), which drives `cluster-init` and `server:`. Under the OD-10 split D7 is the pre-restart control and could pass while the deploy renders a different identity. | 15b also requires: the real task at top level or its blocks carry no vars, env or defaults keywords; the install playbooks set no vars, vars_files, role params or environment for the k3s roles; the `is_first_server` expression identical in both files. Add three cases to EG9. |
| R12-2 | Medium | Under OD-8 "stop" or OD-10 "split" the objective and risk rows are untrue: Section 1 still promises that the k3s roles refuse to finish and that drift is stopped "in the files that start k3s"; three Section 15 rows name D8 (A), (B) or D10; OD-8 and OD-10 say only that EG10, EG12 and EG13 are removed. | State the reduced objective (CI render, D9 after the fact, D1 live) and which Section 1 and Section 15 rows change. |
| R12-3 | Medium | Rule 15a: the script flagged 11 tasks (server: audit policy, resolver, config write, drop-in directory, `override.conf`; agent: config directory, resolver, config write, drop-in directory, `override.conf`); the plan's prose list omitted the agent "Ensure the config directory exists" task. The server's "Ensure config and audit directories exist" uses a looped `path: "{{ item }}"`, so a looped `dest` evades 15a. `get_url`, `assemble`, `patch`, `git` and `uri` (with `dest`) write files and are not covered. No false positive (the only other hit was a `grep` `command` in verify-cluster). | Match the pattern list against `loop` and `with_*` values; add those modules; correct the list text (the build re-derives the list). |
| R12-4 | Low | Matrix stale text: R7-1's test credited to D7/EG9 (belongs to D8/EG10); "except `daemon-reload` before (B)" (the plan says the order is unchanged); the R8-9 test "absent at `-vvv`" (contradicts R10-2); the guard described as `ansible_failed_task.name` (now `_k3s_b_started`); "D1 rule 15 mutants" for no write between (B) and (D) (that is 15c, D8); two "revision 8" labels. | Correct. |
| R12-5 | Low | Plan stale text: "each of three review iterations (R7, R8, R9 and R10)" lists four and R11 changed D8 too; "D7 renders every host through the shared task file" (under D7 the file is a parity copy nothing includes). | Correct. |
| R12-6 | Low | EG10 does not list rule 15c or the "existing task order unchanged" test that Section 8.4 assigns to it; EG13 does not list the manual recovery of installer-written files that Section 15 says it prototypes. | Add both. |
| R12-7 | Low | Open decisions listed out of order (OD-8, OD-10, OD-9). | Reorder. |

## Cross-reference and stale-phrase scan

Absent from the plan and matrix: "date +%s", "before `daemon-reload`", "set equality", "(or a different harness)". "k3s is not installed" appears only in the revision history; "restart mark" only as the R8-5 title in the matrix; "shared render task" only in 15c, correctly; "real write notifies" is credited to D8 and EG10 in the plan but to D7 and EG9 in the matrix (R12-4). All D1–D10, EG1–EG13, OD-1..10, R1–R10 and C1–C4 resolve.

## Scope questions

**D7 alone (OD-8 "stop"):** a working CI control for template and inventory drift (proved by rendering on 2.21.4). Not a deploy-time control: it misses deploy-time inputs (R12-1, `-e`, the environment) and other writers before a restart; only D9 catches those, after the fact. **D1–D7 plus D9 (OD-10 split):** closes unit 11 honestly only after R12-2 restates the objective. **Fit to approve as a plan:** yes. Blockers: none. Fixable after approval: R12-1 (before D7 is built), R12-2 (in the OD-8 or OD-10 revision), R12-3 to R12-7. Only the scratch host (EG13) can settle: the unit shape and whitelist, `--timestamp=unix` on the node's systemd, whether the Lease shows freshness, the restore path, recovery of installer-written files.

## Spot-checks

R10-1 to R10-9 closed in the plan text; R10-10 closed in the plan but the matrix kept the old "daemon-reload" wording (R12-4). R11-1 to R11-8 closed in the plan text; R11-4's list was incomplete (R12-3). R11-6 re-tested on 2.21.4: with `no_log: true` the failing task prints a censored body; the rescue still receives the checker's uncensored `stdout_lines`, and also `stderr` and `cmd`, so the plan's ban on templating anything more is needed; a final `fail` re-fails the play.

## What held

The D7 render design works on the pinned 2.21.4 with no network and no root. The allowed-difference list (`dest`, `owner`, `group`, `backup`, `register`, `changed_when`, `diff`, `notify`) is exactly the set of real differences between the copy and the real server or agent task; `src` and `mode` stay compared. verify-cluster runs on all hosts with `become: true`, so D9 can read the agents' root-only `config.yaml`.

## What this review does not prove

No k3s installer, systemd system unit or D8 task was run on a host. No mutation test of the 15a prototype, no parity test written or run, no live check. Every earlier reviewer was also Opus 5.5, so this is still Tier 1; EG6 needs a model that wrote none of the code.
