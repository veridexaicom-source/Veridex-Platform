# Gate 14 status, 2026-09-22: BLOCKED

**BLOCKED, not failed.** The implementation has reached external governance
dependencies. Everything that can be built and verified inside this repository
and cluster has been; what remains needs two owner inputs that cannot be
fabricated without weakening the controls they exist to provide.

## Where each criterion stands

| Criterion | State | Evidence |
|---|---|---|
| G14-B9 — admission guard live and unchanged | **PASS** (2026-09-22T17:31Z, live revision `0e87665`) | `b9-2026-09-22.md` |
| G14-B10 — Argo CD config cannot suppress guard drift | **FAIL**, on one reason only: P1's alert-delivery evidence does not exist. No configuration rule fails | `sync-duration-evidence-2026-09-22.md`, and the B10 evaluator |
| G14-B11 / P1 — scheduled drift check | **BLOCKED**: no approved human notification destination | `docs/security/p1-scheduled-drift-check.md` |
| G14-B12 / P2 — enforceable code-owner review | **BLOCKED**: no independent reviewer with write access | `docs/security/p2-code-owner-review.md` |

## The two owner inputs

1. **A real notification destination for P1**, preferably the established
   operational email, Slack or Teams channel. Every live Alertmanager receiver
   currently delivers to the in-cluster `alert-sink` webhook, which reaches no
   human.
2. **A trusted, independent GitHub reviewer for P2**, a second human with write
   access, not an alternate account of the author.

## Standing rules while blocked

- **P1 is not complete on alert generation alone.** A human must actually
  receive the test alert, within 600 seconds, per decision O11.
- **P2 is not enabled** until a distinct trusted reviewer has accepted write
  access and the harmless test pull request has proved the whole merge path.
- **No cosmetic substitutes.** An owner-applied label is not independent
  review; a log line is not a delivered alert. Neither may be recorded as
  closing its prerequisite.
- **Admin enforcement stays on** (`enforce_admins: true`).
- **O10 remains active** and expires `2026-10-31T23:59:59Z`. Until P1 exists,
  guard drift is detected only when someone runs G14-B9 and G14-B10 by hand.

## What is not blocked

The deployed state is healthy and verified: the O10 admission guard is live and
matches Git, the four Wave 6 namespaces carry their safeguards, and all Argo CD
Applications are Synced and Healthy. Gate 14's remaining build work (the CNPG
operator and cluster, NATS, Redis and the acceptance harness) is unaffected by
these two dependencies.
