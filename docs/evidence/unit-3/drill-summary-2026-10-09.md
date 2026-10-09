# Unit 3 Argo CD controller recovery drill: results (AR-1, 2026-10-09)

Authorized by the repository owner under `.claude/CLAUDE.md` section 12 (in session, 2026-10-09; expiry 2026-10-10 16:44 UTC). Target: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`. Harness on `main` at `7b55f21` for the passing runs.

| Run | Directory | Result |
| --- | --- | --- |
| Preflight | `drill-20261009T170204Z` | PASS (11 of 11 checks) |
| E1 crash recovery | `drill-20261009T171106Z` | PASS: Ready 14.9 s, 28 apps reconciled in 171 s |
| E2 first run | `drill-20261009T171832Z` | FAIL: harness EG3 flagged the controller's own +2 generation (see `e2-first-run-fail-2026-10-09.md`); retained |
| E2 rerun after PR #584 | `drill-20261009T182942Z` | PASS: outage 70.9 s, Ready 13.0 s, drift recreated 1.0 s after return, EG3 clean, end state clean. Found in the worktree while assembling this summary; it was not reported to the builder when it ran |
| E2 second rerun | `drill-20261009T184421Z` | PASS: outage 68.0 s, Ready 12.9 s, drift recreated 1.0 s after return by automation, EG3 clean, end state clean. EG5 was captured for this run |

## EG5 outage visibility (`drill-20261009T184421Z/visibility.json`, read-only identity via `vm-readonly`)

- `count(argocd_app_info)` stayed 28 through the outage. The count alone does not show a stopped controller.
- `max(time() - timestamp(argocd_app_info))` rose to 59.2 s during the outage. Only a staleness query shows it.
- No alert named `Argo*` fired in the window; the only firing alert was `Watchdog`. A stopped controller raised no alert (the expected gap; EG5 records it as a finding, not a failure).
- Window: outage start about 2026-10-09T18:42:45Z, controller returned 18:43:53Z. This outage was 68 s; the existing `ArgoAppReconciliationStale` rule needs 30 minutes OutOfSync, so it is blind to this case by design.

## Exit gates (builder's reading; the review decides)

EG1, EG2, EG3, EG4, EG6 met by the retained runs. EG5 recorded (finding: no alert for a stopped controller, already in plan section 15). EG7 met by `tests/test_drill_argocd_controller.py` (180 passed, 2 skipped). Maturity: this PR claims nothing; Verified for unit 3 is the owner's call after the Tier 2 review of the drill.

## Rollback

Revert this commit. The drill left the cluster unchanged apart from the controller StatefulSet generation (from the drill's own scale calls across all runs; live value read at commit time is in the PR) and one recreated ConfigMap.
