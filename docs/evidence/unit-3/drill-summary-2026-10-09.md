# Unit 3 Argo CD controller recovery drill: results (AR-1, 2026-10-09)

Authorized by the repository owner under `.claude/CLAUDE.md` section 12 (in session, 2026-10-09; expiry 2026-10-10 16:44 UTC). Target: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`. Harness at `8b06932` for preflight and E1, and at `7b55f21` (PR #584 merged 17:43:57Z) for the passing E2 runs.

**Target identity:** kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.
**Limitations:** controller restart and a 68 to 71 s outage only; hung controller, outages over 165 s and node loss are not proven (see the review notes below).

| Run | Directory | Result |
| --- | --- | --- |
| Preflight | `drill-20261009T170204Z` | PASS (11 of 11 checks) |
| E1 crash recovery | `drill-20261009T171106Z` | PASS: Ready 14.9 s, 28 apps reconciled in 171 s |
| E2 first run | `drill-20261009T171832Z` | FAIL: harness EG3 flagged the controller's own +2 generation (see `e2-first-run-fail-2026-10-09.md`); retained |
| E2 rerun after PR #584 | `drill-20261009T182942Z` | PASS: outage 70.9 s, Ready 13.0 s, drift recreated by automation, EG3 clean, end state clean. Found in the worktree while assembling this summary; it was not reported to the builder when it ran |
| E2 second rerun | `drill-20261009T184421Z` | PASS: outage 68.0 s, Ready 12.9 s, drift recreated by automation (see note below on the 1.0 s figure), EG3 clean, end state clean. EG5 was captured for this run |

## EG5 outage visibility (`drill-20261009T184421Z/visibility.json`, as captured; corrections in `visibility-annotation.md`; hashes in `VISIBILITY-SHA256.txt`)

Corrected after the Tier 2 review (the first reading of this section was wrong).

- `count(argocd_app_info)` at 15 s steps has no data at 18:43:15, 18:43:30, 18:43:45 and 18:44:00 (the captured series has 41 points; a later re-query returned 45 of 49). A gap in the series is the visible sign of a stopped controller. An `absent(argocd_app_info)` style rule would see it; no such rule exists.
- `max(time() - timestamp(argocd_app_info))` peaks at about 59 s every minute before and after the outage (a 60 s scrape cycle). It does not show the outage and is not a usable signal.
- No `up` series exists for the Argo CD controller (the `controller_up` query returned nothing).
- No alert named `Argo*` fired in the window; the only firing alert was `Watchdog`. A stopped controller raised no alert. EG5 records this as a finding, not a failure. `ArgoAppReconciliationStale` needs 30 minutes OutOfSync, so it cannot catch an outage like this.
- Query range 2026-10-09T18:38:00Z to 18:50:00Z, step 15 s. The controller returned at 18:43:53Z after a 68.0 s outage, so it was stopped from about 18:42:45Z.

## Exit gates (builder's reading; the review decides)

EG1, EG2, EG3, EG4, EG6 met by the retained runs. EG5 recorded (finding: no alert for a stopped controller, already in plan section 15). EG7 met by `tests/test_drill_argocd_controller.py` (180 passed, 2 skipped). Maturity: the capability "Argo CD controller recovery" moves Running to Verified in the plan, with the limits in the review notes. Unit 3 as a whole is not claimed Verified; that stays the owner's call.

## Rollback

Revert this commit. The drill left the cluster unchanged apart from the controller StatefulSet generation (from the drill's own scale calls across all runs; live value read at commit time is in the PR) and one recreated ConfigMap.

## Notes from the Tier 2 review (2026-10-09)

- **The 1.0 s repair time is a measurement artefact.** The harness waits for the pod to be Ready, then polls for the ConfigMap, so a repair that already happened reads as one poll. Live: the pod was created 18:43:39Z, the ConfigMap was recreated 18:43:43Z, the pod became Ready 18:43:51Z. The repair came about 4 s after the controller started. EG4 still holds: absence was seen during the outage and the automated operation finished after the pod was created. The first run's 32.7 s is a different timing, not a different behaviour.
- **Not proven:** a hung controller (no liveness probe), an outage longer than the 165 s dwell, node loss, repeat runs under load, leader election. The 28 of 28 Synced read comes 9 to 10 s after return, and some apps still showed pre-outage reconcile times then; the live read afterwards (28 of 28 Synced and Healthy at `7b55f21`) backs it.
- **Main freeze deviation.** PR #584 (harness, docs and evidence only; no manifest) merged between E1 (on `8b06932`) and the passing E2 runs (on `7b55f21`), and all 28 apps synced the new revision. Each run is internally valid. E1 and E2 did not share one frozen window. Resolved 2026-10-09: the owner stated in session, verbatim, "I accept in writing that #584 merged between E1 and E2; it changed no manifests".
- **Run `182942Z` provenance.** It was not reported when it ran. Resolved 2026-10-09: the owner stated in session, verbatim, "I ran 182942Z at the keyboard,and i authurized both reruns".
- **Evidence gaps.** `visibility.json` is not listed in `SHA256SUMS.json`; `end-state.json` carries no timestamp, so it is not bound to its run by content; the absolute authorization expiry (2026-10-10T16:44:51Z, 24 hours after the D3 merge at 16:44:51Z) is recorded here rather than at merge time.
- **Unit 3 is not Verified.** The other unit 3 items stay open: repository authentication, retry policy (16 of 28), sync windows, the notifications-controller restarts and tag-pinned images. The "Argo CD controller recovery" row of the plan's maturity table is now `Verified`, after both owner rulings above.
