gate: 13
check: G13-C3-SUPP (supplementary to the multipart check)
captured_utc: 2026-09-21T08:30:12Z
repo_commit: 678b173
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; hosts veridex-agent-1/2, veridex-server-1/2 (SSH host keys verified against ansible/files/known_hosts)
captured_by: agent
command: ssh root@<each domain> "du -sh /var/lib/minio/data; ls /var/lib/minio/data"
exit_status: 0
proof_class: live
result: PASS
limitations: Measures on-disk footprint per domain. It does not decode a shard or prove which specific shard landed where; it proves the single object's data is spread across all four domains rather than copied to each.

WHY THIS WAS CAPTURED

The plan (line 72) requires MinIO to be "one distributed deployment of exactly
four server pods, never described as four replicas or four independent
instances." G13-C1 proves the declared topology from the Kubernetes API.
This proves the claim where it actually matters -- on the disks.

AFTER WRITING ONE 48 MiB MULTIPART OBJECT (G13-C3)

  veridex-agent-1    25M   buckets: gate13-acceptance
  veridex-agent-2    25M   buckets: gate13-acceptance
  veridex-server-1   25M   buckets: gate13-acceptance
  veridex-server-2   25M   buckets: gate13-acceptance

READING

  Four replicas of a 48 MiB object would be ~48M on each drive, 192M total.
  Four independent instances would put the whole object on ONE drive and
  nothing on the other three.

  What is actually there is ~25M on each, ~100M total -- roughly twice the
  object, spread evenly across four drives. That is the signature of erasure
  coding with parity: at four drives MinIO's default is EC:2, two data and two
  parity, so the set stores about 2x the object size and no single drive holds
  a complete copy.

  The bucket exists on all four domains, so the erasure set spans the four
  labelled node/storage domains, which is what the gate's End state requires.
