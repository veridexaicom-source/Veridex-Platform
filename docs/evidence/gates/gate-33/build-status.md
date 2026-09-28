# Gate 33 — build status

Built 2026-09-28 under ordering decision O18. **Not closed.** Closure needs
an independent review (skill Sec.6: Tier 0, the author's own review, is not
sufficient) and then the closure record and ledger row.

| Check | Acceptance item (plan, Gate 33) | Method | Evidence | Result |
|---|---|---|---|---|
| G33-C1 | `wave5-wave6-resolution.md` states same-namespace-in-error or deliberate split, and why | `check-wave5-wave6-resolution.py` + the document | `c1-resolution-document.md` | PASS (live capture) |
| G33-C2 | Rollout table rewritten to reflect the resolution; no namespace under two waves unexplained | table parse + 17 adversarial cases | `c2-rollout-table.md` | PASS |
| G33-C3 | Resolution matches the actual Argo CD Applications for NATS/Temporal | `--live` against Argo CD | `c3-argocd-agreement.md` | PASS |

Stop condition (verbatim): "The rewritten table still lists a namespace under
two waves without an explicit note explaining the split, or the resolution
document disagrees with the live Argo CD application definitions."
Triggered: no — C2 and C3.

## Hardening loop (Tier 0, author)

| # | Finding | Fix | Attack | Outcome |
|---|---|---|---|---|
| 1 | Resolution document said NATS used four probe entities; the declared NATS policy admits only `host, remote-node` | corrected text | re-read `10-nats.yaml` | fixed |
| 2 | Table parser saw only backticked namespaces, so an unquoted or shared-cell duplicate row escaped | parse every token in every numbered row | duplicate row without backticks; two namespaces in one cell | both now fail |
| 3 | A templated ApplicationSet could render onto a messaging path unseen | refuse templated ApplicationSets | `{{path}}` ApplicationSet | now fails |

Iterations: 2. Nothing open in the checker.

## Tier 2 review (2026-09-28)

Reviewer: Claude Sonnet 5, clean context, read-only, given the diff and the
plan text only (author: Claude Opus 5.5).

| # | Severity | Finding | Fix | Attack | Outcome |
|---|---|---|---|---|---|
| T2-1 | blocking | A chart-sourced (pathless) Application was invisible to the check, so it could install a NATS/Temporal server anywhere | refuse any source with `chart` or no `path` | reviewer's exact reproduction, into `veridex-workers` and into `veridex-messaging` | now fails |
| T2-2 | blocking | A backing workload (`nats-jetstream`) registered in `veridex-workers` passed | symmetric rule: backing workloads only in `veridex-messaging` | reviewer's exact reproduction | now fails |
| T2-3 | should-fix | The plan's own "Namespace rollout order" table is unedited; `namespace-map.md` stands in for it | owner chose to amend the plan (`3059e18`); the check now also requires the plan rows to name the split | plan rows reverted, or Wave 5 naming `veridex-messaging`; the pre-amendment plan | all fail |
| T2-5 | blocking | (second pass, after the T2-1/T2-2 fixes) an Application wrapped in `kind: List` was invisible | unwrap `*List` items, nested, anchor-safe | reviewer's reproduction; nested List | now fails; both new cases shown to fail on the pre-fix script |
| T2-6 | blocking | (third pass) the plan-row check used substring tests, so a row naming `veridex-workers` only in a negation passed | pin both plan rows' exact wording | reviewer's negation row; reverted rows; Wave 5 naming `veridex-messaging` | all fail; negation case shown to fail on the previous script |
| T2-7 | blocking | (fourth pass) only `.yaml`/`.yml` under `gitops/` were scanned; Argo CD's directory source also renders `.json` and Jsonnet | scan `.json`; refuse any Jsonnet | reviewer's `.json` Application; a `.jsonnet` file | both fail; both shown to fail on the previous script |
| T2-8 | should-fix | (fifth pass, unconfirmed against Argo CD) a top-level bare array was silently skipped | refuse any non-map top-level document under `gitops/` | bare JSON array; bare YAML sequence | both fail; both shown to fail on the previous script |
| T2-4, T2-9, T2-10 | minor / none | Document claims all verified true; O18 does not weaken O10; evidence headers complete; tests lacked cases for T2-1/T2-2 | cases added (20 total) | — | closed |

Review passes: 5. The fifth pass found no bypass confirmed against live Argo CD behaviour; its one unconfirmed case (T2-8) was closed anyway. Iterations of the loop overall: 7, under the cap of 11. Loop ended: nothing open.

Residual limit, stated plainly: the check models what Argo CD renders from `gitops/`; it cannot prove it. Its backstops are `lint-namespace-contract.py` (destinations, planned namespaces, workload registry), the AppProject destination list, and `--live`, which compares against Argo CD itself.

Mitigation that already existed: in CI, `lint-namespace-contract.py` would
have caught both T2-1 and T2-2 reproductions, but T2-1 only because
`veridex-workers` is still `planned`.

## Decisions and limitations

- The rollout table is rewritten in both places: the plan's own Namespace
  rollout order table (commit `3059e18`, owner decision on T2-3) and
  `docs/architecture/namespace-map.md`. The plan edit is a separate
  `docs(plan)` commit made before evidence capture, so the evidence cites
  the amended plan commit; no source drift within a capture.
- Found, not fixed here (enforcement work, after O10 ends): the declared
  Temporal policy has no kubelet-probe rule and does not admit the G14-C5
  test worker. Recorded in the resolution document.
