# CS-1b plan review, revision 2.4.0, pass 5 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 2.4.0 (blob `a314bd89ea3862b4c862baa48285b13e3d8678a8`) |
| Packet commit | `b68f0f4607f1739b5a8ec493a689fbace8f0c80a` (PR #723) |
| Pass | Tier A review pass 5 of 11; Full Context Review, intended as the final one |
| Reviewer | Reviewer role; top-level session `1a4eacb7-45b3-454f-878d-be3820c3541c` started by the owner (row O120); `claude-opus-5-5`; took part in no earlier pass and wrote none of the packet |
| Date | 2026-10-23 |
| Verdict | `CHANGE_REQUEST`: 12 material findings; this pass cannot be the final Full Context Review |

The report was pasted to the planner session by the owner; the reviewer's session was read-only. Checks: both plan lints and the bundle validator pass, also with `--base` at e87e5483, 4ae1cc97, 2d270d3a and de959392; the planner model is VERIFIED from transcript `f83b1812…` (809 `claude-opus-5-5` entries, 2 harness `<synthetic>`, no other model, contains b68f0f46); PD-1 to PD-14 records exist with the cited merge times; step placement holds against ci.yml; archive blob `b89cb718` VERIFIED; exception B expires 2026-11-02, C and D 2026-12-11.

## Material findings

| ID | Severity | Section | Finding | Fix |
| --- | --- | --- | --- | --- |
| F1 | Medium-High | 3.1, Inv 10, 12, 14, EG.CSB.4 | After rollback the active version is 6.0.0, so "same or active" lets a 7.0.0 plan move to 6.0.0, which EG.CSB.4 expects to fail; the revert deletes the 6.0.0 archive and never archives 7.0.0, so 7.0.0 becomes unknown; a renamed 7.0.0 plan is forced to 6.0.0; standard Section 12 says removing a requirement raises the major version | `VERSION_CHANGE` allows the active version only when later than the base; the rollback archives the exact 7.0.0 bytes and keeps 7.0.0 known, or the rollback is 8.0.0; fixtures for a renamed 7.0.0 plan and the archive |
| F2 | Medium | Inv 6, 3.1, 8.1 | The Preflight duty "no function of the selected deliverable is `BLOCKED`" cannot be run: the map does not link functions to deliverables | Add a Deliverable column checked by `MAP_COLUMNS`, or stop on any `BLOCKED` row; use the chosen wording in the allowlist |
| F3 | Medium | 2, 3.1, 12, 15 | Exception B expires 2026-11-02, before D.CSB.2 can activate; restating it "with expiries unchanged" restates an expired exception or extends it silently; extending only D leaves C to lapse | Precondition: before activation a row closes B by recording each item's action, or extends it; any extension covers C and D together |
| F4 | Medium | EG.CSB.1 | With a valid catalog, a pytest.ini `addopts=--co` and a force-pass conftest give the same result with and without the defences | Run each step environment case with a broken catalog and require failure at the named check; assert the number of tests that ran |
| F5 | Medium-Low | EG.CSB.2 (3) | Only a 6.0.0 deleted-decision mutation; a lint still keyed to "6.0.0" would drop base checks for 7.0.0 plans | Add 7.0.0 mutations: deleted, reopened or re-worded decision; revised time not moving forward |
| F6 | Low-Medium | EG.CSB.2 (1), (5) | The allowlist covers six files; other activation files can gain a rule; "historical mention" has no criteria | Allowlist every non-code file in the activation set; the gate-test session commits the historical list before the edit, with a reason class per entry |
| F7 | Low-Medium | 3.1 | Moving pins to `-v7` drops the `-v6` hash pins, so "frozen" is not enforced | Keep every pin; add `-v6` template, `-v6` profile and the 6.0.0 archive to `HISTORICAL`, each with a mutation |
| F8 | Low | 8.3 | The lint checks the template and the standard's scaffold as plans; placeholders would fail `MAP_SHA` and `MAP_EMPTY` | Scaffold: heading, placement and columns only; a mutation |
| F9 | Low | 8.3 | `VERSION_ROW_MISSING` can never fire as triggered | Trigger on a plan whose raw text has a version row of 6.0.0 or later but whose visible text has none; a mutation |
| F10 | Low | 15 (T2-10) | R6-1 to R6-6, R6-8, R6-9, SEC6-2, SEC6-3 and SEC5-2 are acknowledged, not accepted, so they block closure | An owner row withdraws them from this packet to the selector plan |
| F11 | Low | Planner note, 16 | 2.4.0 is not in the provenance record; Seq 1, 2 and 4 lack agent IDs; packet hash `N/A` has no reason | Add the 2.4.0 row; name the agents; record the plan blob per pass |
| F12 | Low | 13, 3.3 | The EG.CSB.3 fixture location is unstated; the fresh session can read the builder's committed list | Fixture outside the protected files or written by the gate-test session; re-derivation from a checkout of the inputs SHA made before the builder's commit |

Optional: pin the known-version set in the validator; check the "Ready now?" cell form; one map per phase or per packet; rename the stale "Disposition in 2.3.0" header; check `MAP_SHA` resolves; add `T` to `--diff-filter`.

This record is not an approval, a ledger row or a maturity claim.
