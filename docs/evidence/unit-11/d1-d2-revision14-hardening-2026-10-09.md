# Unit 11 D1 and D2: revision 14 hardening record (2026-10-09)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 14. Exit Gates EG1, EG2.
- **Trigger:** the disclosed gaps in the revision 13 plan (R12-3, T4-6, T4-8, T3-8, T2R-8, the `test_*` allowlist exemption) and the owner's instruction "fix and best as you decide" (2026-10-09).
- **Role:** builder (Claude Sonnet 5.5). This record is the builder's own evidence, **Tier 0**: it does not satisfy EG6, which needs a review by a model that wrote none of the code.
- **Proof class:** `unit`. Nothing here touches a cluster, k3s or kube-vip.
- **Branch:** `ci/unit-11-d1-t2r-fixes` (PR #577).

## What was built

| Item | Change | Where |
| --- | --- | --- |
| Plan linters (process fix) | `lint-plan-template.py` and `lint-plan-integrity.py` exit 2 when given no path (unless `--allow-empty`) and when a named path does not exist; the CI step passes `--allow-empty` explicitly. This closes the mistake that hid a failing CI check on PR #577 for days (the linter had been run without the plan path and so checked nothing). 5 tests; 4 fail without the guard. | `scripts/lint-plan-*.py`, `tests/test_lint_plan_template.py`, `.github/workflows/ci.yml` |
| Rule 15a (R12-3, T4-1 drift signal) | Any file-writing task in `ansible/` (13 modules, `dest`/`path`/`dst`, free-form arguments, looped `loop` and `with_*` values, nested blocks) naming a k3s config or unit path fails unless it is on `REVIEWED_K3S_WRITERS`, keyed on file, module, task name and the joined destinations (11 real tasks). Spoofed names, variable-based paths, looped paths, `get_url`, nested `lineinfile` and a second `dest`/`path` key on a reviewed task are all flagged; the firewall role's `nftables.service.d` write is not. | `scripts/check-node-identity.py` |
| T4-8 | `JINJA_HEADER` also matches the colon form (`jinja2_native: true`). Any key named `jinja2_*` is now a finding (a stricter rule; noted in Section 15). | same |
| T4-6 | Tests for an unreviewed expression inside `{% if %}` and `{% for %}`, and a leading quote in a value. | tests |
| T3-8 | ASCII-only output in the checker and the lint (`safe_text`), tested against a cp1252 console. | both scripts |
| T2R-8, T3-6 | The allowlist accepts only exact reviewed fixture paths (`REVIEWED_FIXTURES`, in the lint's code) instead of any `test_*` or `tests/` path; a reason must be 20 characters once punctuation is removed (`aaa bbb ccc.........` fails) and three distinct words. | `scripts/lint-address-register.py` |

## Results (builder runs, 2026-10-09)

| Check | Result |
| --- | --- |
| `python -m unittest` on the four D1/D2 suites | 365 tests OK |
| Plan-linter pytest files | 65 passed |
| `check-node-identity.py static`, `lint-address-register.py` | PASS on the real tree |
| Mutation runs (committed runners, one full confirmation pass after the last code change) | `check_node_identity` 475 of 475 killed; `lint_address_register` 99 of 99; `netcup_set_nicknames` 19 of 19; zero survivors, stale, invalid or timed-out |
| Plan linters on revision 14 and `docs/evidence/unit-11/*.md` | integrity, template and canonical checks pass **with the file arguments given** |
| `lint-provider-drift.py`, `validate-inventory.py` | pass |

## How the mutants were reached

The first full run on the new code killed 457 of 476 (19 survivors). Of those, 4 were equivalent and were removed: a non-string mapping key never equals a module name after `str()`; the pattern constants hold no whitespace, so squashing them was a no-op (a test now pins that and the squash was removed from the code); encoding to ASCII already leaves ASCII only, so decoding it as latin-1 gives the same text; and "destination key is the first" became moot when the key was changed to all destinations joined. The other 15 were test gaps: tests had iterated the module's own pattern and module tuples, so a mutant that dropped an entry dropped it from the test too; they now use hard-coded lists. A subset re-run found one more survivor (joining destinations without a separator), which a new test kills. A lint survivor (stripping capital letters from a reason) also got a test. The final full pass above has none.

## Residual risks and what this does not prove

- **Independence:** this is builder evidence (Tier 0). No reviewer of a model that wrote none of the code has reviewed D1, D2, D6, D7 or D9; EG6 stays NOT MET. Earlier reviews were Tier 1.
- **Not run:** CI on the pushed head (at the time of writing), an Ansible render of the tree, and anything on the cluster.
- **D1 static is a drift guard.** Rule 15a does not parse `shell` or `command` tasks and cannot see writes made at run time; T4-2 to T4-5 forms that reach neither a render nor a running file stay open until D7 and D9 exist.
- **Unbuilt:** D6 (`rendered` and `host` modes), D7 and D9 are plan text only.
- **Changed behaviour to know about:** any YAML key named `jinja2_*` anywhere under `ansible/` now fails D1 static; an allowlisted fixture must now be in `REVIEWED_FIXTURES` (four paths today); the plan linters now fail on an empty run.

## Rollback

Revert the commits that carry this record. The linter guard, rule 15a, the fixture rule and the console-safe output are independent edits and can be reverted separately.
