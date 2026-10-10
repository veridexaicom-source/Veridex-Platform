# Unit 15 D3 — live decrypt path, read-only verification (2026-10-10)

Proof class: `live_runtime`, read-only. Plan: `docs/Engineering Documents/unit-15-sops-age-plan.md` (deliverable D3, exit gate EG3). This is a new record;
it supersedes nothing and rewrites no earlier evidence (`live-verification.md` is the 2026-09-21 record at an older revision). Role: builder, acting for
the repository owner, who authorized D3 on 2026-10-10 ("i authorize it"). The authorization covered the read-only checks below; it did not cover the plan's
negative cases, which were not run.

## Target identity and run record (`VERIFIED`)

| Field | Value |
| --- | --- |
| Target identity | `veridex-netcup` context; kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (matches the plan's target); five nodes `veridex-agent-1`, `veridex-agent-2`, `veridex-server-1`, `veridex-server-2`, `veridex-server-3`, all Ready |
| Operator identity | `system:serviceaccount:veridex-access:veridex-operator` (the default read-only identity). `kubectl auth can-i`: create secrets `no`, get secrets in `argocd` `no`, get applications and deployments in `argocd` `yes`. The break-glass admin config was not used |
| Tested repository commit | `main` at `686746bff69586d568e5accc8022094a7fa86019` (PR 586 merge); `git fetch` showed `origin/main` unchanged after the run |
| Argo CD | `argocd-repo-server` image `quay.io/argoproj/argocd:v3.5.3`; `ksops` sidecar image `quay.io/argoproj/argocd@sha256:dd3f47d5a5e4da563a7a398506e892481b358a7cec50abdf320c71aa55904bfa`; the repo-server pod `argocd-repo-server-68d5845486-kd5wl` had both containers ready and the same image ID for both |
| Command | `python3 scripts/verify-sops-age.py --live --expected-revision 686746bff69586d568e5accc8022094a7fa86019 --output <file>` run from a clean checkout of that revision |
| UTC window | 2026-10-10T06:14:58Z to 2026-10-10T06:15:06Z |
| Result | `PASS`: 24 of 24 checks (details below) |
| Limitation | Read-only and `live_runtime`: no Secret object or key file was read, so the decrypted value was not observed; the plan's negative cases (wrong key, tampered file) were not run; no independent reviewer has reviewed this record |

## Result: 24 of 24 (`VERIFIED`, script output)

| Check | Verdict | Detail |
| --- | --- | --- |
| .sops.yaml has exactly two age recipients | PASS |  |
| canary is encrypted to both configured recipients | PASS | recipients=2 |
| canary contains only encrypted values | PASS |  |
| validation Application explicitly opts into ksops | PASS |  |
| validation Application targets the canary directory | PASS |  |
| validation Application tracks main | PASS |  |
| no unexpected ksops-enabled Application | PASS | [] |
| every reviewed ksops Application is present | PASS | [] |
| ksops discovery is complete and fails closed | PASS |  |
| every Application's kustomize graph stays inside kubernetes/ | PASS |  |
| every reviewed ksops Application matches its reviewed shape | PASS |  |
| every ksops tree runs only the reviewed generator on sealed inputs | PASS |  |
| only the ksops executable is requested | PASS |  |
| generator inputs are existing encrypted YAML files | PASS | ['./canary-secret.enc.yaml'] |
| Service selector matches canary pod labels | PASS |  |
| canary has readiness and liveness probes | PASS |  |
| target cluster identity and node readiness | PASS | ['veridex-agent-1', 'veridex-agent-2', 'veridex-server-1', 'veridex-server-2', 'veridex-server-3'] |
| sops-age-validation Application exists | PASS |  |
| sops-age-validation is Synced and Healthy | PASS | {"sync": {"comparedTo": {"destination": {"namespace": "veridex-policy-test", "server": "https://kubernetes.default.svc"}, "source": {"path": "kubernetes/cluster/sops-age-validation", "plugin": {"name": "ksops"}, "repoURL": "https://github.com/veridexaicom-source/Veridex-Platform.git", "targetRevision": "main"}}, "revision": "686746bff69586d568e5accc8022094a7fa86019", "status": "Synced"}, "health": {"lastTransitionTime": "2026-09-26T08:27:15Z", "status": "Healthy"}} |
| Application reconciles the expected revision | PASS | 686746bff69586d568e5accc8022094a7fa86019 |
| repo-server is available with ksops sidecar | PASS | ['argocd-repo-server', 'ksops'] |
| age key volume is mounted only by ksops | PASS |  |
| canary Deployment is available | PASS |  |
| Service exists with ready EndpointSlice | PASS | endpoints=1 |

## The first run, and why it failed

A run 8 minutes earlier, against the same revision, passed 23 of 24. The one failure was "Application reconciles the expected revision": `sops-age-validation` reported
`0c33aea` (the PR 581 merge commit), last reconciled at 2026-10-10T06:10:01Z, 44 seconds before PR 586 merged (06:10:45Z). Argo CD refreshes each Application every
three to five minutes (the other Applications had already moved to `686746b`), so the canary had not yet compared the newer commit. Nothing else failed. The canary
reconciled onto `686746b` at 06:14:36Z and the rerun passed. That first run's output was not committed; it is described here from the session.

## Wider read-only evidence

All 13 Applications that select `ksops` were read at 2026-10-10T06:15Z: each `Synced` and `Healthy` at `686746b`, with `status.reconciledAt` between
06:12:19Z and 06:14:38Z. They are `sops-age-validation`, `main-cnpg`, `minio`, `nats`, `redis-cache`, `temporal-cnpg`, `temporal`, `monitoring`, `auth-cnpg`,
`auth-redis`, `auth-service`, `temporal-workers` and `temporal-nats-workers`. The two Applications added to the allowlist by PR 581, `temporal-workers` and
`temporal-nats-workers`, are among them.

## What this establishes and what it does not

- Established (`VERIFIED`): at this revision the static controls pass and the sidecar is wired as designed (only `ksops` mounts the age key volume); the canary
  Application is Synced and Healthy, which means Argo CD rendered its manifests through the `ksops` sidecar, decrypted the sealed Secret with the cluster key and found
  the live objects equal to the result; the canary Deployment and Service are available; the other 12 `ksops` Applications render and sync the same way.
- Not read: no Secret object and no key file was read, so the decrypted value itself was not observed. That a Synced Application means the decrypt succeeded is
  an inference from Argo CD's behaviour (`DOCUMENTED`), not an observation of the plaintext.
- Not run: the plan's negative cases for D3 (a wrong key, a tampered file, an unlisted Application). They need a procedure that changes a branch or the cluster,
  which the read-only identity cannot do and which has not been planned or authorized. The static allowlist tests cover the unlisted-Application case
  (`tests/test_verify_sops_age.py`); the other two have no evidence yet.
- Not done: the independent security reviewer the plan names as D3's gate-test owner has not reviewed this record.
- The `health.lastTransitionTime` shown for the canary is 2026-09-26T08:27:15Z: the canary has stayed Healthy since then, and the sync revision moved forward since.

## Maturity (per the plan's table; this file alone does not advance it)

Canary path: Running is evidenced at `686746b` for the read-only checks. `Verified (functional)` is not claimed: it needs the negative cases and the independent
review. D6 and D7 depend on D3 and remain open, as do D5 (independent recovery drill) and the offline dual-custody copy.
