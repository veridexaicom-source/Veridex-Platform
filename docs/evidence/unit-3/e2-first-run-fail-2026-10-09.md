# Unit 3 drill: E2 first run FAILED on the harness EG3 check (2026-10-09)

Run `drill-20261009T171832Z`, result **FAIL** (retained, not replaced). E1 `drill-20261009T171106Z` PASS; preflight `drill-20261009T170204Z` PASS.

- Experiment measures: outage 70.0 s (cap 300), Ready 12.8 s after return, drift ConfigMap absent during the outage, recreated 32.7 s after return by automation, 28/28 Synced and Healthy, replicas 1, spec unchanged.
- Cause of FAIL: EG3 flagged `StatefulSet/argocd/argocd-application-controller` generation 1 -> 3. E2's own two scale calls (0, then 1) each bump the generation, so a rise of exactly 2 is expected. No pod, PVC or resource-count change.
- Classification: harness defect in the EG3 comparison, not a cluster fault. Spec and replicas are unchanged (end-state PASS); the StatefulSet generation went 1 -> 3 from the drill's own two scales.
- Fix: `compare_snapshots` takes an allowed rise; E2 passes 2, which covers only that StatefulSet and only a rise of exactly 2. E1 allows none. Any other object, or any other amount, still fails. Tests added; the suite fails if the allowance is off, accepts any rise (`<` instead of `!=`), or matches any StatefulSet in `argocd`.
- The rerun of E2 is a new run in a new directory, after Tier 2 review of the fix. This FAIL stays on record.
