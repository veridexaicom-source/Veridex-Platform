# Pending ledger decisions

A holding area so that decisions do not each need their own ledger pull request.
The rule is in `AGENTS.md` Section 13 (Ledger).

- A file here is a **proposal**. It is not a decision and no agent may rely on it as one.
- A batch pull request, normally once a day, appends the files to the end of the
  ordering decisions table in `docs/evidence/gate-ledger.md` and deletes them. The
  decision binds when the owner merges that pull request.
- Anything that must bind sooner still uses its own ledger row pull request.
- Plan approvals, review-pass counts and cap changes do not belong here or in the
  ledger (`AGENTS.md` 13.3). Under `AGENTS.md` 5.8 and 6.21 a plan approval is the
  owner's reply to an A-item, recorded in the pull request; an `owner-approval-`
  record file belongs only to a full plan written under the plan standard before
  this guide was adopted.

## File format

Name: `YYYY-MM-DD-short-slug.md` (lower case letters, digits, hyphens). Content, one
line per field, no `|` character:

    # Short title

    Status: PENDING. A proposal; it binds only when the owner merges the batch pull request that appends it.
    Date: 2026-10-22
    Conflict: What was in question, with the plan, section and pull request it concerns.
    Decision: What is decided, its scope, its rollback where it has one.
    Source: Pull request link where the decision was proposed (optional).

## Running the batch

1. Branch from `main`, commit nothing yet, and open a draft pull request to get its number.
2. `python scripts/ledger-batch.py --apply --pr-url <that pull request link>`
3. Commit the changed ledger and the deleted files, push, and mark the pull request ready.
4. The owner merges it.

`python scripts/ledger-batch.py --check` validates the pending files without changing anything.
