# Unit 51 (Auth Service): maturity register evidence, 2026-10-30

**Documenter function, Tier B** (lean operating guide Sections 1, 1A and 2: an evidence file that
claims a state is at least Tier B). This file adds the unit's row to
[`docs/evidence/maturity-register.md`](../maturity-register.md). It authorizes nothing and changes no
code, manifest or ledger row.

**Source commit:** `origin/main` `6ac3d29122d7f56e041f0fa19f80ecf7ffd5fa8d`, read 2026-10-30T09:40Z to 09:50Z UTC.
**Target identity:** the netcup production cluster. The repo records its `kube-system` namespace UID as
`d7d8a462-c503-49ed-a1e0-899f372f9465` (`scripts/start-netcup-kube-tunnel.ps1`). That UID was **not**
read in this session (see Section 3).

## 1. Result

| State | Result | Where the evidence is |
| --- | --- | --- |
| Specified | Filled, with checkpoint 1 not performed | Section 2.1 |
| Coded | Filled | Section 2.2 |
| Declared | Filled | Section 2.3 |
| Reconciled | **Empty**: no live read could be taken | Section 3 |
| Running | **Empty**: no live read could be taken | Section 3 |
| Verified | **Empty**: checkpoint 2 not done | Section 4 |

## 2. Repository evidence (VERIFIED by reading `origin/main`, 2026-10-30)

### 2.1 Specified

- Architecture: `docs/Engineering Documents/sequential-service-build-plan-v2.md`, decision row D6 (line 132) lists
  units 51 to 54 with `services/auth-service/`, `kubernetes/applications/auth-service/` and
  `gitops/applications/auth-service.yaml`. The original unit 51 definition is cited by the status file as the
  build plan v1 (`sequential-service-build-plan.md` line 129), which is no longer at that path.
- Ordering decision: ledger row O15 (2026-09-25, `docs/evidence/gate-ledger.md`) lets unit 51 be built and
  deployed into `veridex-auth`, with conditions. Rows O16, O20, O32, O33 and O34 followed.
- **Checkpoint 1 was not performed.** Unit 51 was built and closed before row O78 and before the lean guide
  (rows O132, O133). No plan-review record that confirms a short plan exists for it. The Specified cell therefore
  rests on the architecture document and row O15, as the AC-1 row's cell does, and leaves checkpoint 1 open
  for the reviewer. The nearest review record is `tier2-pr472-2026-10-05.md`, a review of ledger row O34, not of a plan.

### 2.2 Coded

- Source: `services/auth-service/` (Go service, migrations, Dockerfile). First commit `538fac8b`
  (2026-09-24, the verbatim port of the service from the source platform), hardened in `107281e3` (2026-09-24).
- CI: `.github/workflows/auth-service.yml` runs vet, unit and integration tests with `-race` against real
  PostgreSQL 16, Redis 7 (plain and TLS) and Mailpit, then publishes the image to GHCR by digest. Latest run on
  `main`: success, 2026-10-26, commit `ee6301c8` (PR #761),
  <https://github.com/veridexaicom-source/Veridex-Platform/actions/runs/40398010513>.
- Unit 51's closure file records 13 of 13 standard exit items met on 2026-10-05
  ([exit-gate-status.md](exit-gate-status.md), PR #461 merge `39138c5b`); the live in-cluster test captures sit
  beside it in this folder. Those are historical evidence and are not re-run here.

### 2.3 Declared

- Application: `gitops/applications/auth-service.yaml` (`Application auth-service`, project `veridex`,
  sync wave 4, path `kubernetes/applications/auth-service`, plugin `ksops`, destination namespace
  `veridex-auth`, automated sync with prune and self-heal). Added by `b6ca74a2` (2026-09-26), merged in PR #243
  (`96720b2b`).
- Parent: the `root` Application (`gitops/bootstrap/root-application.yaml`, path `gitops`, recurse, excluding
  `bootstrap/**`, `policies/**`, `templates/**`, `vendor/**`, `secrets/**`), so `gitops/applications/` is in scope.
- Manifests: `kubernetes/applications/auth-service/` (Deployment with migrate init container, Service, HPA, PDB,
  ConfigMap, ServiceAccounts, audit-chain and WORM CronJobs, SOPS-encrypted Secrets via `ksops-generator.yaml`).
- Image pin in Git: `ghcr.io/veridexaicom-source/veridex-auth-service@sha256:d95ed931506c75e3cac6d31d924b4fb60566fb780464c0ff7945a4f006b7c710`
  on both the init and main containers. Last changed by `63f30b89` (2026-10-06, "bump to d95ed931").
  `git diff 63f30b89 origin/main -- kubernetes/applications/auth-service/deployment.yaml` is empty.

## 3. Live evidence: not taken (Reconciled and Running left empty)

The default `kubectl` context (`veridex-netcup`) points at `https://127.0.0.1:16443`, an SSH tunnel to the
control plane. No tunnel was running:

```
$ kubectl auth whoami   (2026-10-30T09:42:47Z)
Unable to connect to the server: dial tcp 127.0.0.1:16443: connectex: No connection could be made because the target machine actively refused it.
$ netstat -ano | grep 16443
nothing listening on 16443
```

The only tool that opens the tunnel, `scripts/start-netcup-kube-tunnel.ps1`, runs `ssh` with the netcup
root key. Under `AGENTS.md` Section 12, any use of a credential that is not on the standing-reads list (it names
ssh) needs the owner's authorization, and none was given to this session. So no Argo CD, Deployment,
EndpointSlice or image read was made, and nothing was read from the cluster at all. No Secret, tenant data,
break-glass kubeconfig, exec or port-forward was used. Nothing secret or tenant-related was seen.

**What the owner (or a session the owner authorizes to open the tunnel) must capture to fill these cells,
with the default read-only identity, dated:**

| Cell | Standing read |
| --- | --- |
| Reconciled | `kubectl -n argocd get application auth-service`: sync status, health, synced revision, and the revision's relation to `origin/main` |
| Running | `kubectl -n veridex-auth get deployment auth-service` (available replicas), `get endpointslices -l kubernetes.io/service-name=auth-service`, and the live image digest from `get deployment -o jsonpath` or `describe` |
| Both | The live digest compared with the Git pin `d95ed931...` and, if readable, the image's `org.opencontainers.image.revision` label |

Not claimed: that the Git pin is what runs. The closure's tests ran on image `3f6e398a` (2026-10-05); the Git
pin moved to `d95ed931` on 2026-10-06. Neither the live digest nor Argo CD's state is known today.

## 4. Verified: left empty

The Verified cell needs checkpoint 2: one final review of the evidence for every earlier state by a reviewer who
is not the builder (`AGENTS.md`, Maturity Register). It has not happened, and this session does not start that
reviewer. Reconciled and Running are also empty, and the states are cumulative.

**What the reviewer must recheck:** (1) the Specified cell and whether checkpoint 1 can be accepted on the
evidence in Section 2.1; (2) fresh dated Reconciled and Running reads (Section 3); (3) the unit's functional and
failure tests, which are retained for image `3f6e398a`, not for the code now pinned or the code on `main`;
(4) the residual risks listed in the status file verdict, six of them, including that the WebAuthn counter and
SAML audience fixes (#449) are proved in CI and by mutation, not live.

## 5. Limitations (stated plainly)

- **Closure under the older process.** The 13 of 13 closure (2026-10-05, PR #461) is recorded in the status file
  only. It had no register row, no two-checkpoint review and no gate-ledger entry for the closure itself (row O32
  records it and "does not close Gate 15").
- **Deployed code is older than `main`.** The pinned image is from 2026-10-06 (commit `63f30b89`). The AUTH-D98
  claims code is merged (PR #758, PR #761, 2026-10-26) but not deployed: the Git pin has not changed since.
  Plan: `docs/evidence/auth-d98-claims/plan.md`.
- **Not built:** AUTH-D98-B (revocation event feed, restore and failover check) and AUTH-D98-C (owner-granted
  roles, owner identity and signing key, agent principals, delegation). An open PR, #764 (AUTH-ROLE-1), is also
  unmerged.
- **Recovery is unproven at the platform level.** `docs/data-plane/backup-dr-runbook.md` does not exist
  (`AGENTS.md` Section 2 says the same). A unit-level restore exists: the method
  [auth-restore-method.md](auth-restore-method.md), G14-AR PASS 24 of 24 clauses on 2026-10-03, and the
  post-restore runbook `docs/runbooks/auth-restore.md`. That run covers the database on the 2026-10-03 code, not
  a full-cluster drill.
- **No penetration test and no compliance evidence** (SOC 2, ISO 27001 or similar) is in the repository for this unit.
- **Tenant data:** ledger rows O15, O16 and O32 govern whether tenant data may enter auth. This file decides
  nothing about them.
- **Not enterprise class yet.** This row records where the unit stands. It is not a claim that the goal of an
  enterprise-class Auth Service has been met.

## 6. Rollback

Revert the pull request that adds the register row and this file. They change no code, manifest or live state.
