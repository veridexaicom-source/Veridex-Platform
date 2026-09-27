# Break-glass kubeconfig use, 2026-09-26: G14-B3 to B7 checks

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | The repository owner's explicit authorization in session (2026-09-25, "authorize break-glass use for B3–B7"). Run 1 was made by the Claude Code agent |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml` (identity `system:admin`). It was not printed or copied, and the evidence file names it by file name only |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (the ledger's cluster), read by the harness before anything else, through the operator tunnel at `https://127.0.0.1:16443` |
| Why | Acceptance check G14-B6 (`docs/evidence/gates/gate-14/acceptance-spec.md`) lists the Secrets in `cnpg-system`, `veridex-database`, `veridex-messaging` and `veridex-derived`. The default identity is read-only and cannot list Secrets by design |

## Runs

| Run | Window (UTC) | By | Checks | Result | What changed |
|---|---|---|---|---|---|
| 1 | 2026-09-26 00:22:42–00:22:45 | agent | B6 | FAIL | Nothing. The harness (`tools/gate14-data-harness` at `b06ceba`) listed Secret **metadata only** through the metadata API, so no Secret value was transferred. It kept only the `argocd.argoproj.io/tracking-id` annotation and discarded the rest, including `kubectl.kubernetes.io/last-applied-configuration`, which holds a copy of the data of a client-side-applied Secret. The evidence file was checked for that annotation and for key-shaped content: none |
| 2 | 2026-09-26 11:33:46–11:33:48 | agent | B6 | FAIL | Nothing: metadata only, as run 1. The three new `ghcr-pull` Secrets (PR #241) PASS; `cnpg-b2-writer` still FAILs |
| 3 | 2026-09-26 11:33:48–11:34:21 | agent | B3, B4, B5, B7 (`-allow-test-write`) | all PASS | One worker Job per check in `veridex-database`, `veridex-messaging` and `veridex-derived` (image `ghcr.io/veridexaicom-source/gate14-data-worker@sha256:56a649ae…`, pulled through the `ghcr-pull` Secret), each deleted after its log was kept. B4 published one core NATS message on `g14.b4.<nonce>` (not stored). B3 and B5 made failed login attempts by design. B7 ran `psql` as `postgres` on the `main` primary and read database and schema names only. Checked afterwards: no worker Job or pod remains; NATS and Redis pods had 0 restarts |
| 4 | 2026-09-26 13:54:25 | agent | B6 | BLOCKED | Nothing: the operator SSH tunnel (127.0.0.1:16443) was down, so the target identity could not be read. Restarted with `scripts/start-netcup-kube-tunnel.ps1`, which verified the cluster UID |
| 5 | 2026-09-26 14:04:13–14:04:15 | agent | B6 | **PASS** | Nothing: metadata only. After PR #246 (`d97a11d`, owner decision option A) `cnpg-b2-writer` carries `test-only-O10`; all 9 Git-sourced Secrets in the four namespaces pass (25 Secrets read) |
| 6 | 2026-09-26 20:26:54 | agent | B6 (harness with the Tier 2 fix: an empty listing now FAILs) | **PASS** | Nothing: metadata only. Also read the log of drift-check Job `o10-drift-check-29840905` (the B11 addendum) |
| 7 | 2026-09-27 01:25:07–01:25:26 | agent | B4 (`-allow-test-write`), B7, after the second Tier 2 review fixes (PR #262) | both PASS | One worker Job each in `veridex-messaging` (B4, B7 stream listing), image `ghcr.io/veridexaicom-source/gate14-data-worker@sha256:29fde94e…`, deleted after their logs were kept. B4 made failed logins by design and published one core NATS message (not stored); B7 ran read-only `psql` on the `main` primary. Afterwards: no `g14-` Job remains, NATS 3/3 with 0 restarts |

## Outcome

| | |
|---|---|
| Evidence | `docs/evidence/gates/gate-14/g14-b6-20260926t002243z-d98815c1.txt` |
| Finding | `veridex-database/cnpg-b2-writer` is Git-sourced (tracking-id `main-cnpg:/Secret:veridex-database/cnpg-b2-writer`) and does not carry `veridex.io/credential-class=test-only-O10`. It is the production B2 writer key for `veridex-cnpg-backup` (secret register), not a generated test credential, so labelling it would be false. This is a conflict between G14-B6 and the design, reported for an owner decision; nothing was changed to make the check pass |
| Emergency mutation? | No. Read-only use of an admin identity; nothing was written |
| Evidence (runs 2–3) | `g14-b6-20260926t113346z-8e892a94.txt`, `g14-b{3,4,5,7}-20260926t113348z-69e6c1f1.txt`. Harness at `3c606fa`; the evidence files hold no key-shaped content and not the pull token (checked) |
| Not caused by these runs | The Temporal replica failure found afterwards began at 08:22Z, from the host firewall rollout: `2026-09-26-temporal-replica-rebuild.md` |
