# Break-glass kubeconfig use, 2026-09-26: G14-C5 and G14-E5 re-run

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | The repository owner's explicit instruction in session (2026-09-26, "re-run C5 and E5 now"). Both runs were made by the Claude Code agent |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml` (identity `system:admin`), named by file name only in the evidence |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (the ledger's cluster), read by each harness before any write, through the operator tunnel at `https://127.0.0.1:16443` |
| Why | The previous C5 (2026-09-24) and E5 (2026-09-24) passes predate the 2026-09-26 host firewall incident and the Temporal replica rebuild (`2026-09-26-temporal-replica-rebuild.md`), so they were re-run against the rebuilt cluster before Gate 14 closure |

## Runs

| Run | Window (UTC) | Check | Result | What changed |
|---|---|---|---|---|
| 1 | 14:21:55–14:24:01 | C5 (`tools/gate14-c5-harness` at `a4b3e66`, `-allow-disruption`, image `ghcr.io/caribrefresh-source/gate14-temporal-worker@sha256:443fbcc4…`) | PASS | Created and deleted worker Job `g14-c5-20260926t142155z-0b3598d1` in `veridex-messaging`; one test workflow with a 2-minute durable timer. Deleted the Temporal history (14:22:01), matching (14:22:07) and frontend (14:22:14) pods while the timer was pending; each Deployment had a Ready replacement within 5 s. The workflow completed with the expected result and a gap-free history |
| 2 | 14:24:39–14:26:06 | E5 (`tools/gate14-data-harness` at `a4b3e66`, `-allow-test-write -allow-create -allow-disrupt`, image `ghcr.io/veridexaicom-source/gate14-data-worker@sha256:56a649ae…` via the `ghcr-pull` Secret) | PASS | Prerequisites judged first from evidence: C2 and C4 (2026-09-24) and C5 (run 1). Created a test R3 stream (`G14_` prefix) and a worker Job, both deleted afterwards. Deleted the stream leader's pod `nats-1` (grace 0, UID precondition); `nats-2` became leader after 3.6 s, and `nats-1` rejoined current. 1471 messages published, 1471 acknowledged, 1471 delivered, 0 missing |

## Outcome

| | |
|---|---|
| Evidence | `docs/evidence/gates/gate-14/g14-c5-20260926t142155z-0b3598d1.txt`, `g14-e5-20260926t142440z-b5ea4b8a.txt` |
| Emergency mutation? | No. Test mutations only. Afterwards (checked with the read-only identity and break-glass list): no `g14-` Job remains in any namespace; NATS 3/3 with 0 restarts; Temporal services 1/1 each; all 23 Argo CD Applications Synced/Healthy. The replaced Temporal pods are Deployment-managed, so there is no drift from Git |
| Secrets in evidence | None (checked for key-shaped content) |
