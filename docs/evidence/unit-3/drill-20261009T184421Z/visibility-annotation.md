# Annotation to visibility.json (successor record, 2026-10-10)

`visibility.json` is the operator capture as taken (restored to its original content; `captured` is its own timestamp). This file corrects how it was first read; it does not replace it.

- Query range 2026-10-09T18:38:00Z to 18:50:00Z, step 15 s, read-only identity via `vm-readonly`.
- `count(argocd_app_info)`: the captured series has 41 points (`n: 41`) against 49 steps. A later re-query returned 45 of 49. Both show a gap that includes 18:43:15 to 18:44:00, when the controller was stopped. The gap is the visible sign of the outage.
- `sample_age_s` (max age of the newest sample, about 59 s) is a 60 s scrape cycle that recurs before and after the outage. It is not an outage signal. The first reading of it was wrong.
- No `up` series for the Argo CD controller; no `Argo*` alert fired; only `Watchdog` was firing.
- The `outage_start_approx` field (18:42:45Z) agrees with the controller returning at 18:43:53Z after a 68.0 s outage.
