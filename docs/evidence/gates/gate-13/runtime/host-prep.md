gate: 13
check: G13-PREP (host preparation, not an acceptance check)
captured_utc: 2026-09-21T03:13:50Z
repo_commit: 86a467d64565af32e1a199a326340b7c81d85b67
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443; hosts veridex-server-1/2/3, veridex-agent-1/2 (SSH host keys verified against the repo-pinned ansible/files/known_hosts)
captured_by: agent
command: ANSIBLE_CONFIG=$PWD/ansible.cfg ansible-playbook playbooks/prepare-minio-nodes.yml
exit_status: 0
proof_class: live
result: PASS
limitations: This is the gate's host prerequisite, not one of the six acceptance checks. It proves the four domains exist and are labelled; it proves nothing about MinIO, which is not deployed.

WHAT WAS CHANGED (authorized in session 2026-09-20, staged option: Ansible only)

  /var/lib/minio/data created on the four MinIO domains, owner 1000:1000, mode 750
  veridex.io/storage-domain=minio applied to exactly those four nodes

RUN 1 (apply)              docs/evidence/gates/gate-13/runtime/prepare-minio-nodes-run1.txt
  veridex-agent-1   ok=3   changed=1  failed=0
  veridex-agent-2   ok=3   changed=1  failed=0
  veridex-server-1  ok=10  changed=2  failed=0
  veridex-server-2  ok=3   changed=1  failed=0
  veridex-server-3  ok=0   changed=0  failed=0   (correctly untouched: Longhorn domain)

RUN 2 (idempotency)        docs/evidence/gates/gate-13/runtime/prepare-minio-nodes-run2-idempotency.txt
  every host: changed=0, failed=0
  -- the plan's requirement that a healthy rerun reports changed equals zero

INDEPENDENT VERIFICATION (not the playbook's own assertions)

  $ kubectl get nodes -l veridex.io/storage-domain=minio
    veridex-agent-1  veridex-agent-2  veridex-server-1  veridex-server-2   (exactly four)

  $ kubectl get node veridex-server-3 -o jsonpath='{.metadata.labels.veridex\.io/storage-domain}'
    (empty -- correctly excluded, it is a Longhorn storage domain)

  $ stat -c '%n owner=%u:%g mode=%a' /var/lib/minio/data ; findmnt -no TARGET --target /var/lib/minio/data
    veridex-server-1  /var/lib/minio/data owner=1000:1000 mode=750   mount: /
    veridex-server-2  /var/lib/minio/data owner=1000:1000 mode=750   mount: /
    veridex-agent-1   /var/lib/minio/data owner=1000:1000 mode=750   mount: /
    veridex-agent-2   /var/lib/minio/data owner=1000:1000 mode=750   mount: /

  The mount is / on every domain, confirming these are dedicated PATHS on the
  root filesystem, not dedicated devices -- the hardware has one disk per node.
  None resolves to a Longhorn mount.

NO SERVICE RESTARTED (plan policy)

  cilium pods          created 2026-09-17, restart counts unchanged
  cilium-envoy         created 2026-09-15, unchanged
  cilium-operator      created 2026-09-15, unchanged
  longhorn-manager     created 2026-09-20 07:52, unchanged
  instance-manager x5  created 2026-09-20 07:53-09:47, restart count 0
  all five nodes Ready

  Every one predates this run. No k3s, Cilium, CoreDNS, kube-vip or storage
  service was restarted.

ENVIRONMENT NOTE

  ansible.cfg's stdout_callback = yaml is the community.general callback,
  REMOVED in community.general 12 / ansible-core 2.20. The playbook cannot run
  on this controller without overriding it (ANSIBLE_STDOUT_CALLBACK=default,
  ANSIBLE_CALLBACK_RESULT_FORMAT=yaml). Not changed here: ansible.cfg is Gate
  7's territory and editing it would widen this gate. Flagged for Gate 7.

  Unlike the Gate 7 run, this one DID load the repository's own ansible.cfg, by
  setting ANSIBLE_CONFIG explicitly -- so host-key checking used the repo-pinned
  ansible/files/known_hosts rather than the operator's WSL ~/.ssh/known_hosts.
  That closes, for this run, the gap Gate 7's closure recorded as a limitation.
