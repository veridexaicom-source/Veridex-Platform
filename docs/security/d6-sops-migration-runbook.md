# D6 operator runbook: move `route53-credentials` and `grafana-admin-credentials` under SOPS

Status: written 2026-10-10, **not yet run**. It covers unit 15 deliverable D6 (`docs/Engineering Documents/unit-15-sops-age-plan.md`). Owner decisions of
2026-10-10: the Route53 Secret gets its own small Application (`cert-manager-credentials`) instead of a `ksops` plugin on the `cert-manager` Application; the Route53
key is rotated (a new access key); and the Grafana admin password is **kept**: the owner chose on 2026-10-10 to move the existing password, which the owner trusts, under SOPS
instead of generating a new one. Nothing in this runbook is authorized to run until the owner says so for each part.

## Why rotate Route53, why keep the Grafana password, and why a separate Application

- The read-only operator identity cannot read Secrets, and decoding a live Secret is an operator action. Neither route reads a live value: the new Route53 key is created
  in AWS, and the Grafana password is typed from the operator's password manager, which already holds it.
- Grafana keeps its existing password: the owner trusts it (generated 2026-09-20 as a 32-character password, held in the password manager, never in chat or Git per
  `docs/security/secret-register.yml`), and keeping the value means the running pod needs no restart and no login changes. That trust depends on the password manager
  vault being safe; the owner's notes record that its master password was exposed in a chat on 2026-09-30, and whether it has been changed since is **not recorded here**.
  If it has not, rotating the Grafana password too is the safer choice: generate a new one and treat Part 3 as a rotation (restart needed).
- The `cert-manager` Application is a plain directory with a 1 MB `crds.yaml` and `ServerSideApply=true`. Making it a kustomize or `ksops` Application changes how
  its CRDs are applied, and `scripts/verify-sops-age.py` only accepts the sync options `CreateNamespace=false` and `RespectIgnoreDifferences=true` on a `ksops`
  Application. A separate Application holds only the one encrypted Secret, so a mistake can prune only that Secret.
- Grafana is already served by the `monitoring` Application, which already runs `ksops`; its generator just gains one file.

## What each side does

| Who | What |
| --- | --- |
| Operator (you) | Creates the new AWS key, takes the existing Grafana password from your password manager (or a new one if you choose to rotate it), runs the script in your own terminal, deactivates the old AWS key, restarts Grafana |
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

1. Open the Grafana admin password entry in your password manager. The existing value is a generated 32-character password of letters, digits, `-` and `_`, which fits the
   script's rules. (To rotate it instead, generate a new one of at least 32 characters using only those characters; a new value needs the restart in Part 3.)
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
- Grafana reads the password from an environment variable, so a running pod uses whatever value it started with. With the existing password kept, the Secret's value is
  unchanged and no restart is required. A mistyped copy would overwrite the live Secret on the first sync without the running pod noticing, so prove it: restart the pod
  as an operator action recorded against this runbook (`kubectl -n monitoring rollout restart deployment/grafana` with the break-glass context) and log in through the public
  URL with the password-manager value, letting curl prompt for the password so it does not enter shell history: it must return `200`. If it does not, the old value is still in
  the password manager. If you chose to rotate instead, the restart is required and the old value must return `401`.

```
curl -s -o /dev/null -w "%{http_code}\n" --user admin https://grafana.veridexeai.com/api/org
```

## Rollback (read this before merging)

Both Applications have `prune: true`. **Reverting the PR after the Secrets are managed deletes the live Secrets**, which stops certificate issuance and Grafana login.
Order matters:

1. First stop Argo CD pruning the Secret: set `argocd.argoproj.io/sync-options: Prune=false` on the Secret in Git (a one-line PR) or, in an authorized emergency, re-apply
   the Secret directly.
2. Only then revert the PR.
3. Route53: the old AWS key is kept active until the new one is proven, so reactivating it and re-creating `route53-credentials` from it is the fallback. Grafana (kept): the value is
   unchanged, so rolling back restores nothing new; the password manager entry is the only copy of it. Grafana (if rotated): the old password is not retained by this change.

## What this runbook does not do

- It does not read, copy or compare the current live values.
- It does not change the `cert-manager` Application, the Ansible role or the age keys.
- It does not run the D3 negative cases or the D5 recovery drill.
- It has not been exercised with a real `sops` binary: the script's tests use a fake `sops`, and the encryption method (`--filename-override` so the creation rule seals to both
  recipients) is the one `scripts/new-ghcr-pull-secret.py` already uses in production.
