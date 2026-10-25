# Plan 0.9.3 security review, round 2 (2026-10-16)

Append-only. Independent security-specialist review, round 2, of `AGENT-CONTRACT-PLAN` revision 0.9.3.

| Field | Value |
| --- | --- |
| Reviewed head | `9bbf9935` (previous reviewed head `29489717`; base `origin/main` `5578b864`) |
| Reviewer | Subagent with model override `opus`; self-reported `claude-opus-5-5` (not authenticated); Builder `claude-sonnet-5-5`; read-only; saw no secret value or tenant data |
| Verdict | REQUEST CHANGES (two material findings, both low severity, docs-only) |

Condensed from the reviewer's report.

- **M-1 (VERIFIED).** The #648 disclosure undercounted: "two findings today" was true only at `5578b864`. At the reviewed head the linter reported 5 errors without the marker; 3 were in the round-1 security record, added by this revision. So this revision's own provider-drift pass relied on #648. The open-ended scope was re-confirmed with planted files (an `AGENTS.md` and a Python file in a subdirectory, all reported HISTORICAL, exit 0).
- **M-2 (VERIFIED).** Line 1172 still had a present-tense "EG3 is `PENDING`" for revisions 0.9.1 and 0.9.2, and called 0.9.2 a DRAFT although O61 approved it. Same defect class as round-1 M-1.
- **N-1.** "Accepted by the merge" names no acceptor; #628 was merged by `veridexaicom-source` (also used by agents) with 0 reviews; O62 item (5) says the owner accepts the record separately.
- **N-2.** The Approver cells drop O61's "(as relayed to the Builder)" qualifier.
- **N-3 (DOCUMENTED, PR #647 comments).** The #647 wording left out that the check removal was temporary (about 6 seconds, restored at 17:38:42Z); the authorization is known only from agent-written PR comments quoting the owner, and the comments conflict about who merged.
- **N-4 (informational).** "Closure effective 2026-10-16T17:38:40Z" is earlier than the record's own merge at 18:47:46Z; the plan copies the record faithfully.
- **N-5 (informational).** Section 16 had no rows for the 0.9.3 review records.

## Clean (reviewer)

Section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` identical at `origin/main`, the branch and `8a08e61d`; section 8 and section 15 byte-identical to base (row 37 is 4750 bytes, same hash as at `324982e3`); no control, zero-width, BOM or CR characters; round-1 fixes applied correctly; no Builder text presented as an owner decision; PASS attributed to O62; Status `DRAFT`; `Verified` marked static throughout; #648 facts true apart from the count; the three plan validators exit 0.

## Disposition by the Builder

M-1 fixed by rewording the round-1 security record (no literal provider strings; verified with the marker removed: exactly 2 errors, both in the EG3 run record) and by the history wording "at this revision it hides exactly the two findings in the EG3 run record". M-2 fixed (line 1172 in past tense). N-1, N-2, N-3 and N-5 applied; N-4 left as recorded. This record approves nothing.
