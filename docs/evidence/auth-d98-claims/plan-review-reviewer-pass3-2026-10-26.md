# Plan review, Reviewer, pass 3 (owner-allowed): AUTH-D98 revision 3 (PR 757)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the security records |
| Pass | 3, the confirm pass the owner allowed (PR 757 comment, 2026-10-26 03:34 UTC) |
| Head reviewed | `93389fc182a9597292bc24e029f083386321b37c` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **CHANGE_REQUEST**: PR10 to PR17 fixed; two new medium findings |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## Earlier findings

PR10, PR12 to PR16 fixed. PR11 fixed in design, but the marker is wrong (PR19). PR17 fixed in text, but not enforced (PR20). PR18 partly fixed (low): the main file is 1,962 words.

## New findings

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PR19 | medium | C10; annex section 2 | A system identifier plus timeline changes on an ordinary CNPG failover or switchover (`DOCUMENTED`, PostgreSQL behaviour), not only on a restore; restore mode then either demotes every subject in the 7-day stream or stays closed, and the annex never says how the restore point is found. | A marker only a restore changes (a random restore ID in a table) plus a comparison of the last relayed outbox `event_id` with the stream; events in the stream but missing from the restored outbox are the ones after the restore point; add `failover_not_restore`. |
| PR20 | medium | C9 | A standing read shows `require_code_owner_reviews: false` and 0 required approvals on main, so CODEOWNERS enforces nothing; an agent could change the owner pin or a service's clearance and agent-merge it; `owner_pin_codeowners` checks a proxy. | A required CI check that fails on any change to the C9 file without owner-only proof (for example an owner-signed commit against a pinned key), or an owner decision to enforce code-owner review for this path; test that an unsigned change fails. |
| PR21 | low | C4; annex section 2 | A committed but "pending" lowering lost in a PITR is not reported to anyone. | After a restore, tell tenant admins to redo lowerings shown as pending around that time. |
| PR22 | low | C3; assets | The external agent's client credential is a new secret path not listed as an asset or under Authorization 2. | List it, with SOPS custody, in assets and Authorization 2. |
| PR23 | info | C4; Section 12 | The `gate14` allow-list has a wider blast radius than a targeted deny. | Keep it; add a consumer inventory to the NATS pull request. |

## Attacks that found nothing

Acknowledge-after-JetStream is coherent; delegation closures each have a test; per-request MFA is honestly new work; rollback still works; the 300-second wait covers pre-restore tokens; retention gaps stay closed; no scope creep beyond PR23; no owner decision taken silently; tier and owning layer right.

## Not checked

The security records; live CNPG failover behaviour; the NATS consumer inventory.
