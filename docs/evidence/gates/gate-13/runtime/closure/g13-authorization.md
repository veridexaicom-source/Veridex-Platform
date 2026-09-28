gate: 13
check: G13-AUTH (destructive-test authorization record, skill Sec.6 / CLAUDE.md Sec.12)
captured_utc: 2026-09-28T00:00:00Z
repo_commit: 46ea6d0032e02f43dc8a2312ddfd93a8c98f2021
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: n/a (transcript record, not a live query)
exit_status: 0
proof_class: live
result: PASS
limitations: Reconstructed from this session's own record of the request and reply. Not an independent capture of the chat transcript by a third system.

# G13-C4 hard-stop: authorization record

Found by the Tier 1 review of this closure package, 2026-09-27: nothing
under docs/evidence/gates/gate-13/ recorded the in-session authorization
for the destructive G13-C4 run, though skill Sec.6 and CLAUDE.md Sec.12
both require one before any destructive test.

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

Scope: this one action, this session, per skill Sec.6 ("Authorization does
not carry over to another action, gate or session"). It did not authorize
any other mutation.

## Execution

Run by the operator via `tools/gate13-minio-acceptance/run-gate13.ps1`.
Per `g13-c4.txt`: pod `minio-3` on node `veridex-server-2` was hard-stopped
at `2026-09-27T21:48:56Z` (grace period 0). 322 writes succeeded after the
kill, 0 errored, 4 cut off at the end of the 30 s window (in-doubt for
G13-C6, reconciled there). Per `g13-c5.txt`, the instance returned and the
set regained write quorum.
