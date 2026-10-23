# CS-1b plan review, revision 2.2.0, pass 1 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 2.2.0 |
| Packet commit | `2d270d3a0acbf4364074c67e4c339b22eb356517` (PR #723) |
| Pass | Tier A review pass 1 of 11 (fresh counts under the RS-2 record); Full Context Review |
| Reviewer | Reviewer role, fresh session that took part in no earlier pass and authored none of the packet; model `claude-opus-5-5` (same model as the planner, separate session, standard Section 7) |
| Date | 2026-10-23 |
| Verdict | `CHANGE_REQUEST`: 15 material findings (2 High), 6 optional suggestions |

Checks run by the reviewer: `lint-plan-template.py --require-canonical` (also with `--base de959392` and `--base 49978b2f`), `lint-plan-integrity.py` and `validate-plan-standard-v6.py` pass; PD-1 to PD-9 binding records exist on main at the cited merge times; a scratch probe with `tests/yaml.py` under `python -I` and pytest 7.4.3 (default import mode) shadowed PyYAML.

## Material findings

| ID | Severity | Where | Finding | Required fix |
| --- | --- | --- | --- | --- |
| M1 | High | 3.1, 8.3, EG.CSB.2 | The lint's 6.0.0 field and base checks are keyed to the literal "6.0.0" and `CURRENT_VERSION`; moving to 7.0.0 as specified silently drops them | Generalise every 6.0.0 rule to "6.0.0 or later"; add mutations for a 7.0.0 packet missing each 6.0.0 marker and for a deleted PD on revision |
| M2 | High | 13, EG.CSB.1, 3.3, row O116 | The checks and the protected negative cases live in one test file, so the builder or the gate-test session crosses roles; spec owner, builder and gate-test sessions are not required to differ | Put the checker in its own module written by the builder; keep the protected cases in the test file; require planner, builder and gate-test sessions to differ and be named in evidence |
| M3 | Medium-High | 11, 15 (T2-6) | `-I` does not stop a `tests/yaml.py` from shadowing PyYAML under pytest's prepend import mode (reproduced) | `--import-mode=importlib`; assert `yaml` and `jsonschema` load from site-packages; add a shadow case to EG.CSB.1; reopen T2-6 |
| M4 | Medium-High | 15, PD-3 | Row O111 acknowledges security records only to rev134; rev135 (`17399461`) and rev136 (`d8563725`, R136-1 to R136-6) are unacknowledged | Owner acknowledgement row for rev135 and rev136; state how R136-1 to R136-3 are answered |
| M5 | Medium | Invariant 6, 3.1, 3.3, EG.CSB.2 | Scope promise contradicts the Preflight duty and capability-row citation; the allowlist omits required 7.0.0 hunks (intro, Document Control, Section 12) and does not cover the template or workflow | Enumerate every allowed hunk; run the allowlist and obligation count over the template and `build-workflow.md`; list or drop the extra duties |
| M6 | Medium | 3.1, 12, 13 | Version shift incomplete: v6 template and profile freeze or v7 copies; exceptions B, C, D (O90, O107) and O113 to restate; exception D expires 2026-12-11; stale CI step label | State the v7 file plan and pins; list every exception to restate; activation precondition before 2026-12-11 or after an extension; rename or accept the CI label |
| M7 | Medium | 14, standard 9 | Rollback is not tested by any gate; after rollback a 7.0.0 packet loses the 6.0.0 field rules | Add a rollback gate on a scratch branch with a 7.0.0 packet fixture |
| M8 | Medium | registry | Registry titles are stale (6.0.0, 15 variants, independent reviewer) | Update the registry before merge |
| M9 | Medium | EG.CSB.1 | The red-commit CI run may never complete (drafts skip CI; runs are cancelled in progress) | Specify: ready PR, red commit pushed alone, completed run recorded before green |
| M10 | Medium | EG.CSB.2 (2), (5) | Line-based obligation count gives false failures on wrapped text; unscoped grep matches unrelated 6.0.0 strings | Count normalised sentences from a word diff; scope the grep and pin the 6.0.0 blob and commit |
| M11 | Medium | EG.CSB.3, EG.CSB.0 (4) | The builder cold re-checks its own work, though O112 and O113 rely on EG.CSB.3 | Re-derivation by a fresh session that has not seen the first result |
| M12 | Medium | 2, 16, row O101 | O101 item (3) seed security review is not assigned; a D.CSB.0 change to what D2's schema depends on is not handled | Assign the seed review to the D.CSB.1 security pass; add a failure row and a Section 2 check for D2 re-approval |
| M13 | Medium (owner) | Document Control, Planner note | Planner model is self-asserted, not session provenance; 2.0.0 content came from an unrecorded model | Attach planner session evidence for 2.1.0 and 2.2.0; the owner rules whether adopting 2.0.0 content counts as planned on another model |
| M14 | Medium-Low | 15, 8.3 | T2-10, T2-13, T2-20 still open: R6 and SEC carried findings, `DEFERRED` owners, which `WITHDRAWN` field, missing parent P3 checks, no closed-schema check | Dispose of each carried finding; name the field; add a `DEFERRED` rule and a closed-schema check with a negative case |
| M15 | Low-Medium | 8.3, 15 | A legacy plan outside `docs/plans/` revised to 7.0.0 skips `MAP_MISSING` | Apply the map checks to every file the lint treats as a plan that declares 7.0.0 |

## Optional suggestions

S1 restore `### 8.5 Runtime and Capacity`; S2 align PD-5 scope with O112 ("created or materially revised"); S3 rename F-32/F-33 or F1 to F33 to avoid the clash; S4 eg2 evidence target is the PR head, not protected main; S5 Unit Register Updated (UTC) needs a time; S6 note that `VERSION_ROW_AMBIGUOUS` is stricter than today's behaviour.

This record is not an approval, a ledger row or a maturity claim.
