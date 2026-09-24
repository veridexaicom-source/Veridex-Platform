# Break-glass kubeconfig use, 2026-09-24: G14-E5 NATS recovery test

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | The repository owner's explicit authorization in session (2026-09-24, "run E5") for one run with test-write, create and disrupt. The run was made by the Claude Code agent |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml`. It was not printed or copied, and the evidence file names it by file name only. The evidence file contains no key-shaped token (checked) |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (the ledger's cluster). The harness read it before any write. The API was reached through the operator tunnel at `https://127.0.0.1:16443` |
| Why | Gate 14 end-state check G14-E5 (`acceptance-spec.md`). It needs to create a worker Job and delete the NATS stream leader's pod. The default identity is read-only |
| Tooling | `tools/gate14-data-harness` built at `78cee0f` (merge of #208); worker image `ghcr.io/caribrefresh-source/gate14-data-worker@sha256:bd817be33e804af928325c9a9b92cb6e77d1d4202755551c472d37c705f2dd41` (tag `sha-78cee0f…`) |

## Run

| Window (UTC) | Check | Result |
|---|---|---|
| 17:50:52–17:52:18 | E5 | PASS |

What changed, all in `veridex-messaging`:

- Worker Job `g14-e5-nats-e5-20260924t175052z-a9cc4ab4` was created and deleted.
- The worker created stream `G14_E5_20260924T175052Z_a9cc4ab4` (R3) in the NATS `APP` account, published 1422 test messages to it, and deleted it.
- At 17:51:08.810Z the harness deleted pod `nats-2` (uid `52735e76-ec5a-48e4-a734-73126c374286`, node `veridex-agent-2`, the stream leader) with grace period 0, 921 ms after reading the worker's leader line. All three NATS pods were Ready immediately before. The StatefulSet recreated it as uid `939b6915-1d35-40bc-b090-23541b431b73` on the same node and volume.

## Outcome

| | |
|---|---|
| Evidence | `docs/evidence/gates/gate-14/g14-e5-20260924t175052z-a9cc4ab4.txt`: C2, C4, C5 prerequisites PASS; new leader `nats-0` within 1.1 s; `nats-2` back and all 3 replicas current within 2.61 s; 1422 acked, 1422 delivered, 0 missing; `last_seq` 1422 |
| Stop conditions | Built into the harness: wrong cluster UID; a missing `-allow-*` class; an image not pinned by digest; unverified TLS; a prerequisite not PASS; a leader name that is not a NATS pod; fewer than 3 Ready NATS pods at the moment of deletion. None triggered |
| Emergency mutation? | No. This was a test mutation, not a permanent change. Zero drift afterwards, checked with the read-only identity at about 17:53 UTC: <ul><li>StatefulSet `nats` 3/3, every container ready with 0 restarts</li><li>no worker Job or pod remains in any namespace</li><li>all 19 Applications Synced/Healthy</li></ul> |
| Left behind | Nothing. The stream was deleted by the worker (recorded in the evidence) |
