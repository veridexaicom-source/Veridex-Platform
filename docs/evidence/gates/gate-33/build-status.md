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

## Decisions and limitations

- The resolved rollout table is `docs/architecture/namespace-map.md`, as at
  Gate 32. The plan's own table text is not edited; changing the plan
  mid-gate would be source drift.
- Found, not fixed here (enforcement work, after O10 ends): the declared
  Temporal policy has no kubelet-probe rule and does not admit the G14-C5
  test worker. Recorded in the resolution document.
