gate: 13
check: G13-C6 (analysis of the FAIL recorded in g13-c6.txt)
captured_utc: 2026-09-21T09:20:00Z
repo_commit: d5b6365
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: hosts veridex-agent-1 (SSH host key verified against ansible/files/known_hosts); bucket gate13-acceptance on the veridex-object server set
captured_by: agent
command: ssh root@veridex-agent-1 "ls /var/lib/minio/data/gate13-acceptance/gate13/20260921T090023Z-53d785bb/g13-c4 | wc -l; ls ... | sort | head -2; ls ... | sort | tail -2"
exit_status: 0
proof_class: live
result: FAIL stands for this run; the cause is a defect in the check, not in MinIO
limitations: This explains the recorded FAIL. It does not convert it into a PASS. G13-C6 needs a rerun against the corrected harness, and a rerun requires G13-C4 and G13-C5 to run again in the same invocation, which is a destructive action needing its own authorization.

WHAT g13-c6.txt RECORDED

  all 89 recorded objects read back byte-identical (sha256)
  FAIL: server lists 90 objects under gate13/20260921T090023Z-53d785bb/,
        the harness wrote 89

WHAT THE DISKS SHOW

  $ ls /var/lib/minio/data/gate13-acceptance/gate13/20260921T090023Z-53d785bb/
    g13-c4
    g13-c5

  $ ls .../g13-c4 | wc -l
    89

  $ ls .../g13-c4 | sort | head -2 ; ls .../g13-c4 | sort | tail -2
    during-io-0000
    during-io-0001
    during-io-0087
    during-io-0088

  $ ls .../g13-c5
    post-heal

  89 during-io objects numbered 0000 through 0088 -- a CONTIGUOUS sequence
  with no gaps -- plus one post-heal object. 90 in total, exactly the number
  the server listed.

RECONCILIATION

  The G13-C4 writer loop numbers each attempt in order. It made 89 attempts
  (0000-0088). g13-c4.txt records 1 errored request. So the harness recorded
  88 during-io objects plus the 1 post-heal object from G13-C5 = 89, and
  treated the errored attempt as an object that was never written.

  The gapless on-disk sequence proves otherwise: the errored attempt IS on
  the server. Its PUT committed, and the acknowledgement was lost when
  minio-3 was killed at grace period 0 with that request in flight.

  89 written + 1 in-doubt = 90 on the server. Every number agrees.

CONCLUSION

  MinIO did not lose or corrupt anything. All 89 acknowledged objects were
  re-read byte-identical, and the 90th is a write that genuinely committed
  before its response was lost. An object store is not required to roll back
  a write whose acknowledgement never reached the client, and on a hard kill
  that is exactly what happens to the in-flight request.

  The defect is in the check. Asserting listed == recorded is the wrong
  assertion for a test whose entire premise is an induced failure: it makes a
  correct system fail whenever the kill lands mid-write, which is the
  behaviour the check is deliberately provoking.

CORRECTION MADE

  G13-C6 now reconciles the count as a RANGE and tracks in-doubt writes:

    listed <  recorded                 -> FAIL, an acknowledged write was lost
    listed >  recorded + inDoubtWrites -> FAIL, unexplained objects
    otherwise                          -> PASS, with the surplus reported and
                                          written into the evidence limitations

  Applied to this run's own numbers: 89 <= 90 <= 89 + 1 passes. That is stated
  as reasoning, NOT as a passing result -- the corrected code has not been run
  against the cluster, so G13-C6 remains FAIL until it is rerun live.

  The durability half of the check was always correct and always passed: every
  recorded object was re-read byte-identical, before and after the failure.
