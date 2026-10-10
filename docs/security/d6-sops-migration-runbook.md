# D6 operator runbook: move `route53-credentials` and `grafana-admin-credentials` under SOPS

Status: written 2026-10-10, **not yet run**. It covers unit 15 deliverable D6 (`docs/Engineering Documents/unit-15-sops-age-plan.md`). Owner decisions of
2026-10-10: the Route53 Secret gets its own small Application (`cert-manager-credentials`) instead of a `ksops` plugin on the `cert-manager` Application, and both
values are rotated, not copied. Nothing in this runbook is authorized to run until the owner says so for each part.

## Why rotate and why a separate Application

- The read-only operator identity cannot read Secrets, and decoding a live Secret is an operator action. Rotation avoids reading either live value.
- The `cert-manager` Application is a plain directory with a 1 MB `crds.yaml` and `ServerSideApply=true`. Making it a kustomize or `ksops` Application changes how
  its CRDs are applied, and `scripts/verify-sops-age.py` only accepts the sync options `CreateNamespace=false` and `RespectIgnoreDifferences=true` on a `ksops`
  Application. A separate Application holds only the one encrypted Secret, so a mistake can prune only that Secret.
- Grafana is already served by the `monitoring` Application, which already runs `ksops`; its generator just gains one file.

## What each side does

| Who | What |
| --- | --- |
| Operator (you) | Creates the new AWS key, generates the new Grafana password in your password manager, runs the script in your own terminal, deactivates the old AWS key, restarts Grafana |
| Builder (Claude) | Writes the Application, trees, verifier and tests, register and doc changes; never sees a value; opens the PR after you commit the two encrypted files |
| Independent reviewer | Reviews the PR before merge (gate-test owner for D6) |

Never paste a value into chat, a command argument, a file other than the script's prompt, or Git. The script writes ciphertext only.

## Part 0: one-time tool check

The workstation has no `sops`. Use the pinned version the repository already verifies: `sops` v3.13.3, file `sops-v3.13.3.amd64.exe` from
`https://github.com/getsops/sops/releases/tag/v3.13.3`, SHA-256 `a4a9a398858fe8b2ef72d9686d930bf7c5cece9be74ad83ac3b53cfdd70e6b1c`
(from `sops-v3.13.3.checksums.txt` on that release). Download it into an empty folder outside the repository, compare the hash before first use, and pass its path as
`--sops`.

```powershell
(Get-FileHash -Algorithm SHA256 -LiteralPath .\sops-v3.13.3.amd64.exe).Hash.ToLower()
```

## Part 1: Route53 (staging first)

1. In AWS, create a **second** access key for the IAM user `veridex-cert-manager-dns01` (account `372083591392`). An IAM user may hold two. Leave the old key active.
2. In the PR branch checkout (the builder will name it), run in your own terminal, answering the two prompts without echo:

   ```
   python3 scripts/new-d6-secrets.py --sops <path to sops.exe> --only route53
   ```

   It writes `kubernetes/infrastructure/cert-manager-credentials/route53-credentials.enc.yaml` and prints that path. It refuses to run without a terminal, refuses a key
   that is not `AKIA...` or a secret that is not 40 characters, and refuses output that is not sealed to both `.sops.yaml` recipients or that contains either value.
3. Commit only that file and push the branch. Tell the builder the path was written; send no value.

## Part 2: Grafana

1. In your password manager generate a new password of at least 32 characters using letters, digits, `-` and `_` only.
2. In the same checkout run, answering the prompt without echo:

   ```
   python3 scripts/new-d6-secrets.py --sops <path to sops.exe> --only grafana
   ```

   It writes `kubernetes/infrastructure/monitoring/grafana-admin-credentials.enc.yaml`. Commit only that file.

## Part 3: after the PR is reviewed and merged (merge is deployment)

Check with the read-only identity (no value is read):

```
kubectl -n argocd get application cert-manager-credentials monitoring
kubectl get clusterissuer letsencrypt-staging letsencrypt-prod
kubectl get certificate -A
```

- `cert-manager-credentials` and `monitoring` should be `Synced` and `Healthy`; both ClusterIssuers `Ready`; certificates `Ready`.
- Route53 proof: wait for the next renewal or request a staging certificate, and confirm the staging ClusterIssuer solves a DNS-01 challenge with the new key. Only then
  deactivate the old AWS key (`aws iam update-access-key --user-name veridex-cert-manager-dns01 --access-key-id <old id> --status Inactive`), and delete it after one clean
  renewal.
- Grafana reads the password from an environment variable, so a running pod keeps the old one until it restarts. Restart it as an operator action recorded against this
  runbook (`kubectl -n monitoring rollout restart deployment/grafana` with the break-glass context), then check through the public URL, letting curl prompt for the password
  so it does not enter shell history: new value returns `200`, old value returns `401`.

```
curl -s -o /dev/null -w "%{http_code}\n" --user admin https://grafana.veridexeai.com/api/org
```

## Rollback (read this before merging)

Both Applications have `prune: true`. **Reverting the PR after the Secrets are managed deletes the live Secrets**, which stops certificate issuance and Grafana login.
Order matters:

1. First stop Argo CD pruning the Secret: set `argocd.argoproj.io/sync-options: Prune=false` on the Secret in Git (a one-line PR) or, in an authorized emergency, re-apply
   the Secret directly.
2. Only then revert the PR.
3. Route53: the old AWS key is kept active until the new one is proven, so reactivating it and re-creating `route53-credentials` from it is the fallback. Grafana: the old
   password is not retained by this change; the password manager entry is the only copy.

## What this runbook does not do

- It does not read, copy or compare the current live values.
- It does not change the `cert-manager` Application, the Ansible role or the age keys.
- It does not run the D3 negative cases or the D5 recovery drill.
- It has not been exercised with a real `sops` binary: the script's tests use a fake `sops`, and the encryption method (`--filename-override` so the creation rule seals to both
  recipients) is the one `scripts/new-ghcr-pull-secret.py` already uses in production.
