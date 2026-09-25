# Gate 14 criterion change: G14-B12 deferred while the repository has one builder

**Decision (2026-09-25):** the repository owner chose to defer G14-B12 with an
expiry. The owner's words in session were "option B", after stating that they
build alone for now and may add a second person later. The full decision is
ordering decision **O14** in `docs/evidence/gate-ledger.md`.

This record follows the acceptance spec's rule for changing a criterion after a
live run: state the old and new criterion, why it changed, and whether any run
had already been observed. It is a separate commit, and it records no result.

## Old criterion

G14-B12 (closure prerequisite P2): `main` requires code-owner review on the
protected paths, proved by the branch-protection settings and a test pull
request that cannot merge without owner approval. "B11 and B12 are
prerequisites for Gate 14 closure. They are not recommendations."

## New criterion

G14-B12 is unchanged in what it requires. What changes is when it must pass:

- While O14 is active, Gate 14 may close with B12 recorded as **DEFERRED**
  under O14. DEFERRED is not PASS, and the closure record must say so.
- O14 ends when a second trusted human accepts write access (P2 is then
  enabled as `docs/security/p2-code-owner-review.md` describes, and B12 is
  run), or at **2027-03-31T23:59:59Z**, whichever comes first.
- When O14 ends without a renewing row, B12 is a closure prerequisite again.
  If Gate 14 has already closed, it is reopened with B12 as the trigger.

Nothing else changes. B11 (P1) is still a closure prerequisite and is not
deferred. No substitute for review is counted as meeting B12.

## Why

- The repository has one human, who authors and merges every pull request.
  GitHub does not let an author approve their own pull request, and
  `enforce_admins` is `true`. B12 therefore cannot pass
  (`docs/security/p2-code-owner-review.md`, `VERIFIED` 2026-09-22).
- Without this change Gate 14 cannot close, and through O10 and Gate 33 that
  holds Gate 15.
- **What is lost meanwhile:** separation of duties on the P2 paths. A Git
  change that weakens the O10 guard can reach `main` on its author's judgement
  alone. The remaining controls (ten required CI checks, `enforce_admins`, the
  admission guard, and B9/B10 once P1 schedules them) prevent or detect some
  of these changes but are not review. O14 lists them.

## Run already observed

No. G14-B12 has never run. It was recorded as BLOCKED on 2026-09-22
(`gate-status-2026-09-22.md`), and that record stays as it is.
