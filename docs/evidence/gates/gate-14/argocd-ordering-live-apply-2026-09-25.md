# Argo CD app-of-apps ordering: live apply (2026-09-25)

**Result: applied and verified. The live `argocd-cm` matches Git.**
Authorized by the owner ("apply the ordering rule live", 2026-09-24). This
is the "Live" row of the validation table in
`docs/operations/argocd-app-of-apps-ordering.md`. The isolated proof it
follows is `argocd-ordering-isolated-proof-2026-09-24.md`.

## Before (read-only identity `veridex-access:veridex-operator`)

- All 19 Applications were Synced / Healthy / Succeeded at `f88b150`.
- `argocd-cm` had no `resource.customizations.health.argoproj.io_Application`.
- ksops is live on `argocd-repo-server`, while the role default is
  `argocd_ksops_enabled: false`. Checked from `managedFields`: the
  `veridex-ksops-overlay` manager owns 60 fields, none shared with the
  install manifest's `kubectl` manager. The play's install re-apply
  (`--force-conflicts`) therefore cannot remove or change the sidecar, and
  the play's ksops block is skipped.

## Apply

`ansible/playbooks/bootstrap-argocd.yml` at `f88b150`, run from WSL with
`ANSIBLE_CONFIG` set explicitly (the pinned `known_hosts` applied).
`ARGOCD_REPO_USERNAME=x-access-token`, with the existing PAT (see the
incident `docs/security/incidents/2026-09-24-argocd-repo-pat-exposed-in-transcript.md`).

| Run | Time (UTC) | Result |
| --- | --- | --- |
| 1 | 00:01:23–00:02:02 | "Apply the Application health rule" **changed** (00:01:59). Credential, install manifest and RBAC overlay unchanged. Then failed at "Fetch the latest origin/main": WSL `git` cannot read a Git worktree's `.git` pointer (control-node quirk, not the cluster) |
| 2 | 00:07:13–00:08:09 | From a plain WSL clone at `f88b150`: `ok=32 changed=11 failed=0`. The rule's diff found nothing to change (apply skipped). Credential, install, RBAC, AppProject and root Application all `ok`; every `changed` was a temporary render file. Admin rotation skipped (the initial admin secret is gone). This run proves the play is idempotent |

## After (read-only identity, 00:08:39Z)

- `argocd-cm` holds the key, byte-identical to
  `ansible/roles/argocd-bootstrap/files/application-health.lua` minus its
  trailing newline. Its only owner is field manager `veridex-app-health`
  (Apply, 00:01:59Z).
- All 19 Applications are Synced / Healthy / Succeeded. The root is Healthy,
  Synced at `f88b150`, reconciled 00:07:58Z.
- No Argo CD pod restarted: the restart counts and start times are unchanged.
- The application controller logged 0 error-level lines in the 10 minutes
  after the apply.

## Rollback

Set `argocd_app_health_ordering: false` and run the same play. Server-side
apply then removes the key.

## Stage reached (CLAUDE.md §10)

Reconciled and workload healthy. Behaviour on the live cluster (a wave
actually waiting) will show only on the next multi-wave root sync or a
clean rebuild. The behaviour itself was proven in isolation.

## Verifier tier

Tier 0: the same agent applied and verified.
