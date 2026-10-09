# Unit 11: finding closure matrix (2026-10-09)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 8.
- **Purpose:** one place that shows, for every finding from the reviews so far, where the plan closes it, which deliverable and Exit Gate carry it, and which test proves it. A finding is not closed by plan text alone: the "State" column says whether it is closed in code, in plan text only, or open. `PLAN` means the design is written in revision 8 and nothing is built; no maturity state moves.
- **Role:** planning agent (Sonnet 5.5). Static record, proof class `static`. It proves no behaviour.
- **Review records:** `tier2-review-d1-d2-2026-10-08.md` (T2-), `tier2-rereview-d1-d2-2026-10-08.md` (T2R-), `tier3-review-577-2026-10-09.md` (T3-), `tier2-review-577-head-7a8d91f-2026-10-09.md` (T4-), `plan-rev7-review-2026-10-09.md` (R7-).

## R7 findings (plan revision 7 review) — closed in revision 8 text

| ID | Plan section | Deliverable and gate | Test that will prove it | State |
| --- | --- | --- | --- | --- |
| R7-1 shared render file vs the restart notify | 8.1 "shared render file": no `notify` in the shared file; a separate `Request k3s restart` task with `changed_when` and `notify`; `include_tasks` carries no keyword (3.3) | D7, D8; EG9, EG10 | CI test: the real write notifies the handler and the controller render never does (EG9) | `PLAN` (mechanism `ASSUMED` until D7 proves it on 2.21.4) |
| R7-2 check mode and `include_role` delegation | 8.1: `include_tasks` with `apply: {delegate_to: localhost, become: false, check_mode: false}`; tempfile `check_mode: false`; new read-only commands `check_mode: false` | D7, D8; EG9, EG10 | Controller tests run (A) in check mode and normal mode | `PLAN` |
| R7-3 stale node object | 8.1 (C): fresh Lease `renewTime` later than the restart mark, retried within the existing budget, fail not pass; (C) sits where the old membership assert sits | D8, D9; EG10, EG11 | Synthetic node JSON with a stale Lease; fixed-timestamp unit tests | `PLAN` (Lease as heartbeat `ASSUMED`) |
| R7-4 (B) not tied to what k3s starts with | 8.1 (B), (D), 8.4 R8: whitelist `ExecStart`, one reviewed drop-in, every environment file listed by `EnvironmentFiles`, `DefaultEnvironment`; SNAPSHOT 1 and SNAPSHOT 2 compare; no write between (B) and (D) (rule 15) | D6 `host`, D8; EG8, EG13 | Scratch-host faults: write between (B) and (D), extra env file name, changed `ExecStart`; D1 rule 15 mutants | `PLAN` (unit shape `ASSUMED` until EG13) |
| R7-5 "clean run changes nothing" false | 8.6, 8.1: `changed_when: false` on tempfile, cleanup, render and read-only tasks; `diff: false` | D7, D8; EG9, EG10, EG12 | Second run reports no change from the new tasks | `PLAN` |
| R7-6 weak check-mode criterion | 3.1 D10, EG12: empty `changed` set for every task of both roles, or owner-approved expected changes; 8.1 says the unit is covered by (B) and D9, not by check mode | D10; EG12 | D10 evidence | `PLAN` |
| R7-7 bad file left on disk, rollback unexercised | 8.1 restore: `backup: true` and a `rescue:` that restores the previous file; Section 9, 14.4; 15 records live restore as scratch-host only | D8; EG13 | Scratch-host test: failing (B) after a changed write restores the file and queues no restart | `PLAN` |
| R7-8 C4 Verified without failure tests | 7.6, 13: new EG13 (`isolated_runtime`, scratch host), C4 `Verified` only when EG10, EG13 and EG12 pass; OD-9 for the host | D8; EG13 | Scratch-host test | `PLAN` (needs OD-9) |
| R7-9 over-stated claims | 3.3 and 8.4 rule 15 (no keywords on the include); 8.1 `is_first_server` stated accurately; D9 reads host files (3.1, 8.1); controller checkout labelled `ASSUMED` | D8, D9; EG10, EG11 | Rule 15 mutants; D9 fixture host tree | `PLAN` |
| R7-10 taints and labels unconstrained | 8.4 R9 | D6; EG8 | One failing case per taint and label violation | `PLAN` |
| R7-11 stale object with correct addresses | 8.1 (C): node-name set equals inventory and no other node object has this address; invariant 2 | D8, D9; EG10, EG11 | Synthetic JSON: renamed node, duplicate address | `PLAN` |
| R7-12 scope widens the unit | 3, 6, 15: D8 and D10 conditional on OD-8, with consequences stated | owner | none (a decision) | `PLAN`; owner decision OD-8 open |
| R7-13 low items | 2 and 13 triggers (installer URL or k3s version change); 15 dated expiries; invariant 6 reworded; OD-7 consequences | various | none (text) | `PLAN` |

## T4 findings (review of head `7a8d91f`)

| ID | Where closed | Deliverable and gate | State |
| --- | --- | --- | --- |
| T4-1 Critical, other tasks write `config.yaml` | 8.1 (B) and (D) read the written file and any writer is caught; D1 rule 15 as drift signal | D8, D9, D1; EG10, EG13, EG1 | `PLAN`; D1 rule 15 not yet built |
| T4-2 High, variables from task keywords, unparsable files | D7 render with Ansible's own precedence; D8 (A) render at deploy; (B) | D7, D8; EG9, EG10 | `PLAN` |
| T4-3 High, template delimiter options | D7 and (A) render through the shared task, so the options apply; R2, R4 on the result; rule 15 keeps the include keyword-free | D6, D7; EG8, EG9 | `PLAN` |
| T4-4 High, `{# #}`-prefixed unit lines | (B) reads the unit and drop-ins the unit actually lists, not source text | D8; EG13 | `PLAN` |
| T4-5 Medium, Jinja-built names, `+` concatenation | Same: the effective files and rendered config are judged, not the source | D6, D8; EG8, EG13 | `PLAN` |
| T4-6 Medium, test gaps | 8.4 D1 items: expression inside `{% if %}`, leading quote | D1; EG1 | open (code) |
| T4-7 Medium, CODEOWNERS unenforced | 2, 11, 15, OD-6 | owner | open (owner decision) |
| T4-8 Low, `jinja2_native:` colon form; plan header | 8.4 D1 item; this plan's Document Control | D1; EG1 | open (code); header fixed in text |

## T3 findings

| ID | State |
| --- | --- |
| T3-1, T3-2, T3-3, T3-4 | closed in code at `7a8d91f` for the reviewer's inputs; the remaining forms are covered by the T4 rows above |
| T3-5 mutation survivors | closed: D1 403/403, lint 84/84, nicknames 19/19 (builder run); re-run is an EG1/EG2 revalidation trigger |
| T3-6 plan text and CODEOWNERS | closed in code and text; CODEOWNERS does not enforce (T4-7) |
| T3-7 | closed in tests |
| T3-8 console `UnicodeEncodeError` | open, Low, in Section 15 |

## T2 and T2R findings

Closed in code across revisions 4–6 (see `d1-hardening-2026-10-08.md`, `d2-hardening-2026-10-08.md` and `d1-d2-revision6-hardening-2026-10-09.md`), with these still open and carried in Section 15: T2-10 (OD-5, no Test Designer pass), T2R-7 (disclosed false positives), the `test_*` allowlist exemption and the padded-reason gap in rule 10.

## What this matrix does not prove

It maps findings to plan text and planned tests. Nothing in a `PLAN` row is built or tested. An independent review of revision 8 (Section 13, EG6) and the builds of D6 to D10 are still owed.
