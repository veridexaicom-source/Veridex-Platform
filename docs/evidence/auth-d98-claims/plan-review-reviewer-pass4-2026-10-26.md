# Plan review, Reviewer, pass 4 (owner-allowed): AUTH-D98 revision 4 (PR 757)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the security records |
| Pass | 4, on the owner's typed reason (PR 757 comment, 2026-10-26 06:08 UTC) |
| Head reviewed | `8f79ad60aea1a4d3c55dca39aafe161fc1e3c146` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **CHANGE_REQUEST**: PR19 to PR23 fixed; four new medium findings |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## Earlier findings

PR19 to PR23 fixed. PR18 (length) still over: about 2,300 words in the main file plus a 600-word annex.

## New findings

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PR24 | medium | C4, C10; annex section 2 | With last-event-per-subject retention and writes allowed before the first check, a restored, already-sent outbox row re-sent by the relay, or an admin write before the check, overwrites the lost lowering's event, and the check finds no gap. | Run the first check before the relay starts and before any admin write; the relay refuses an event whose epoch is not above the subject's last stream epoch (expected-last-subject-sequence); tests `relay_replays_stale_outbox`, `admin_write_before_check`. |
| PR25 | medium | C4; annex section 2 | Stream retention is 7 days, but `auth` backups sit under a 30-day Object Lock; restoring a 10-day-old backup misses a lowering from 8 days ago, and step 5 needs a restore point the app does not know. | Keep the last event per subject with no age limit, or store a stream sequence in Postgres and close exchange when the restored highest sequence is older than the stream's first; test a restore older than the retention. |
| PR26 | medium | C9 | Trust on first use returns after any database rebuild, and a PITR before a rotation brings back an old fingerprint; on an empty table auth-service trusts whatever key and file it finds, and CI verifies against the same repo key. | Pin the first fingerprint outside the database (image or SOPS under the custody row); refuse to start on disagreement; test an empty table with a swapped key. |
| PR27 | medium | OD-6; annex section 2 | R-1's window is not "seconds": it lasts as long as the relay or NATS is down, so a PITR during an outage loses every lowering in it; the owner would accept a smaller risk than the real one. | State the window as "until the relay delivers"; name the "failed, redo" alert as the compensating record. |
| PR28 | low | C9 | "Refuses to start" on a bad signature crash-loops pods and fails every login. | Keep the last good file, disable only privileged features, alert. |
| PR29 | low | Section 12 view, recovery test | Old wording ("pending", "restore gate") remains. | Align wording. |
| PR30 | low | C7 | Grant-bound WebAuthn is safe only if adding a WebAuthn credential to the owner account needs an existing WebAuthn assertion. | State it; add a test. |
| PR31 | low | Left out | "The signing key" is ambiguous now that C9 adds one. | Write "the token signing key and JWKS". |

## Attacks that found nothing

`user_roles` only; grant-bound WebAuthn binding; signed rotation; the failover test; the 60-second "failed, redo" and alert; rollback, the held NATS pull request, tier and owning layer; no scope creep; OD-6 and the custody row left to the owner.

## Not checked

The security records; live NATS and JetStream settings; whether the C9 file ships in the image or a ConfigMap.
