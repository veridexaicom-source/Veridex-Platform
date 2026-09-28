gate: 13
check: G13-AUTH (destructive-test authorization record, skill Sec.6 / CLAUDE.md Sec.12)
captured_utc: 2026-09-28T00:20:00Z
repo_commit: ca44b6532b9cec96a6cfe75a37641c13ba32042f
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent (session transcript reconstruction, not a technical capture)
record_type: authorization
limitations: This is a governance record, not a check result: it has no command, no exit status and no proof class, because nothing here was tested against a live system. It reconstructs an in-session chat exchange from this session's own record of it, not from an independent transcript store, so it cannot be cross-verified by a third system. The request and the reply were consecutive turns in the same conversation; no independent wall-clock timestamp exists for either, only their order and their position before the kill recorded in g13-c4.txt (2026-09-27T21:48:56Z). repo_commit reflects the branch commit in effect when the request was made and the run executed (see g13-commit-note.md for why later evidence in this directory cites a different, tree-equivalent commit after a rebase).

# G13-C4 hard-stop: authorization record

Found missing by the Tier 1 review of this closure package, 2026-09-27:
nothing under docs/evidence/gates/gate-13/ recorded the in-session
authorization for the destructive G13-C4 run, though skill Sec.6 and
CLAUDE.md Sec.12 both require one before any destructive test. A second,
genuinely independent (different-model) review of the first version of
this file, 2026-09-27, found it mislabeled as a live-tested PASS; this
version removes that framing rather than repeating it.

## What was presented before asking (this session, before the run)

- Current state: 4/4 MinIO pods Ready for 6 days, Argo CD Application
  `minio` Synced/Healthy, 0 drives healing. The only bucket in use was the
  test bucket `gate13-acceptance`.
- Blast radius: pod `minio-3` on `veridex-server-2` deleted immediately
  (grace period 0). The other 3 pods keep serving reads and writes. The
  drive and its data stay on disk; the StatefulSet recreates the pod on the
  same local PV.
- Failure modes: `MinIODrivesOffline` / `MinIOPodCountLow` may fire briefly;
  if a second pod failed during the test, writes would stop until one
  returned.
- Rollback: Kubernetes recreates the pod on the same PV; if it did not
  return, the plan was to stop and investigate rather than hand-patch.
- Validation plan: G13-C5, G13-C6, then G13-C8 prove the pod returned, the
  heal finished, and every object still matches its checksum and count.

## Authorization given

User reply, verbatim: "I authorize the G13-C4 hard-stop"

This was the immediate next turn after the request above, in the same
conversation, before `run-gate13.ps1` was run. Scope: this one action,
this session, per skill Sec.6 ("Authorization does not carry over to
another action, gate or session"). It did not authorize any other
mutation.

## Execution (cross-referenced against the technical evidence, which does
## carry its own live PASS verdicts independent of this record)

Run by the operator via `tools/gate13-minio-acceptance/run-gate13.ps1`.
Per `g13-c4.txt`: pod `minio-3` on node `veridex-server-2` was hard-stopped
at `2026-09-27T21:48:56Z` (grace period 0). 322 writes succeeded after the
kill, 0 errored, 4 cut off at the end of the 30 s window (in-doubt for
G13-C6, reconciled there). Per `g13-c5.txt`, the instance returned and the
set regained write quorum.
