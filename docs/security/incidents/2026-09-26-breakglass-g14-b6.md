# Break-glass kubeconfig use, 2026-09-26: G14-B6 Secret metadata check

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

## Outcome

| | |
|---|---|
| Evidence | `docs/evidence/gates/gate-14/g14-b6-20260926t002243z-d98815c1.txt` |
| Finding | `veridex-database/cnpg-b2-writer` is Git-sourced (tracking-id `main-cnpg:/Secret:veridex-database/cnpg-b2-writer`) and does not carry `veridex.io/credential-class=test-only-O10`. It is the production B2 writer key for `veridex-cnpg-backup` (secret register), not a generated test credential, so labelling it would be false. This is a conflict between G14-B6 and the design, reported for an owner decision; nothing was changed to make the check pass |
| Emergency mutation? | No. Read-only use of an admin identity; nothing was written |
| Pending | B3, B4, B5 and B7 need the worker image that CI publishes from `main` once `b06ceba` is merged. Their runs will be appended here |
