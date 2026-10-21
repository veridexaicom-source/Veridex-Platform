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

Use the pinned `sops` v3.13.3 that the repository verifies: file `sops-v3.13.3.amd64.exe` from `https://github.com/getsops/sops/releases/tag/v3.13.3`, SHA-256
`a4a9a398858fe8b2ef72d9686d930bf7c5cece9be74ad83ac3b53cfdd70e6b1c` (from `sops-v3.13.3.checksums.txt` on that release). A copy was downloaded and its hash confirmed on
2026-10-10 at `C:\Users\Daniel\AppData\Local\Temp\kilo\d6-sops\sops-v3.13.3.amd64.exe`; the independent review also reported `~/bin/sops` as v3.13.3. Whichever copy you use, compare
its SHA-256 before first use and pass its path as `--sops`.

```powershell
(Get-FileHash -Algorithm SHA256 -LiteralPath .\sops-v3.13.3.amd64.exe).Hash.ToLower()
```

## Part 1: Route53 (staging first)

1. In AWS, create a **second** access key for the IAM user `veridex-cert-manager-dns01` (account `372083591392`). An IAM user may hold two. Leave the old key active: the owner decided on
   2026-10-10 to keep it ("keep the old aws key"), so this runbook does not deactivate it. An unused active key is exposure, so review whether to retire it after a clean renewal.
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
- `monitoring` must show no ComparisonError: `kubectl -n argocd get application monitoring -o jsonpath='{.status.conditions}'` should print nothing. A ComparisonError means the Grafana
  file failed to decrypt, which freezes the whole Application (see the blast radius under Rollback).
- Route53 proof. A ClusterIssuer showing `Ready` proves only that its ACME account is registered, **not** that the Route53 key works, and a normal renewal may be weeks away. Prove the key
  now with a throwaway **staging** certificate. The IAM policy allows TXT changes on any `_acme-challenge.*` name in the zone, so a made-up host name is enough. As an operator action with the
  break-glass context, apply this temporary resource (it is not part of Git):

  ```yaml
  apiVersion: cert-manager.io/v1
  kind: Certificate
  metadata:
    name: d6-route53-proof
    namespace: cert-manager
  spec:
    secretName: d6-route53-proof-tls
    issuerRef: {name: letsencrypt-staging, kind: ClusterIssuer}
    dnsNames: [d6-proof.veridexeai.com]
  ```

  Wait for `kubectl -n cert-manager get certificate d6-route53-proof` to show `READY True`, then confirm AWS saw the new key doing Route 53 work:
  `aws iam get-access-key-last-used --access-key-id <new id>` must show `ServiceName: route53` and a recent time. (`aws iam list-access-keys --user-name veridex-cert-manager-dns01`
  tells the old key from the new one.) Then delete the temporary certificate and its Secret. The old key is not deactivated by this runbook (owner decision).
- Grafana reads the password from an environment variable, so a running pod uses whatever value it started with. With the existing password kept, the Secret's value is
  unchanged and no restart is required. A mistyped copy would overwrite the live Secret on the first sync without the running pod noticing, so prove it: restart the pod
  as an operator action recorded against this runbook (`kubectl -n monitoring rollout restart deployment/grafana` with the break-glass context) and log in through the public
  URL with the password-manager value, letting curl prompt for the password so it does not enter shell history: it must return `200`. If it does not, the live Secret holds a
  mistyped value: re-run the script with the correct value and `--rotate`, then PR and merge (the password manager entry is the source). Grafana locks the `admin` account for 5 minutes after
  5 failed logins, so do not retry in a loop. If you chose to rotate instead, the restart is required and the old value must return `401`.

```
curl.exe -s -o /dev/null -w "%{http_code}\n" --user admin https://grafana.veridexeai.com/api/org
```

## Rollback (read this before merging)

Both Applications have `prune: true`, and the Secrets live inside **SOPS files whose plaintext metadata is covered by sops' integrity check (MAC)**. Two consequences, found by the
independent review of the D6 PR (2026-10-10):

- **Never hand-edit a `.enc.yaml` file**, not even its plaintext `metadata`. The MAC covers every value unless the file sets `mac_only_encrypted`, and neither of these files does
  (read from the sops v3.13.3 source; not run). A hand edit makes ksops fail to decrypt, and the Application then shows a ComparisonError. CI would still pass: the verifier does not
  check the MAC.
- **The earlier advice, "set `Prune=false` on the Secret in Git, then revert", does not work.** The verifier rejects the clean ways to do it in Git (`commonAnnotations`, an Application
  `syncOptions` entry, `automated.prune: false`), the hand edit breaks decryption, and "re-apply the Secret directly" does not stop a prune while `selfHeal: true` is on the child and
  the root (assumed for Argo CD v3.5.3, not tested).

What to do instead, by situation:

1. **A problem before the first successful sync** (for example a ksops ComparisonError on the new files): a plain revert is safe, because Argo CD tracks nothing yet. Confirm
   `kubectl -n argocd get application cert-manager-credentials monitoring` shows nothing was ever Synced for the new inputs, then revert.
2. **A wrong value after sync: roll forward, do not revert.** Run `scripts/new-d6-secrets.py --only <route53|grafana> --rotate` with the correct value, open a PR, merge. For Grafana,
   restart the Deployment and log in again.
3. **Removing Argo CD's ownership of Route53 on purpose:** `cert-manager-credentials` has no `resources-finalizer`, so deleting the Application leaves its Secret in place (documented
   Argo CD behaviour, untested on v3.5.3). First confirm the Application still has no finalizer, revert, wait for the sync, then **confirm the Secret still exists**
   (`kubectl -n cert-manager get secret route53-credentials`). Do not add a finalizer to it: that turns a revert into a cascade delete of the Secret.
4. **Removing Argo CD's ownership of Grafana on purpose** (the Secret is inside the `monitoring` Application, so removing the input prunes it):
   - (a) the operator runs `sops edit` on the file (this decrypts; it recomputes the MAC), adds the annotation `argocd.argoproj.io/sync-options: Prune=false` under `metadata`, merges
     that, confirms the annotation is live on the Secret, and only then removes the input; or
   - (b) as a recorded emergency mutation with the break-glass context: `kubectl -n monitoring annotate secret grafana-admin-credentials argocd.argoproj.io/sync-options=Prune=false`,
     then revert, then remove the annotation. Whether client-side apply keeps an annotation that exists only on the live object is assumed, not tested.

   After either route, **confirm the Secret still exists** (`kubectl -n monitoring get secret grafana-admin-credentials`) before restarting Grafana.
5. **The Route53 fallback:** the old AWS key stays **active** (owner decision 2026-10-10: "keep the old aws key"). But the first sync overwrites the only copy of the old key's *secret* in
   the cluster, and AWS never shows an access secret again. The fallback (re-create `route53-credentials` from the old key) therefore works only if you hold the old secret value. The owner stated on 2026-10-10 that
   they do (ledger O98; where it is held is not recorded and no value was seen). Restore it by running the script with that value and `--rotate`, then PR and merge, not by a direct `kubectl` change (which `selfHeal` would revert).
6. **Grafana (kept):** the value is unchanged, so rolling back restores nothing new; the password manager entry is the only copy of it.

**Blast radius to know before merging:** the Grafana file is part of the `monitoring` Application. A bad file (MAC or recipient problem) makes manifest generation fail for the **whole**
Application (Grafana, Alertmanager, Loki, VictoriaMetrics, Fluent Bit), freezing every monitoring change until it is fixed. It is not destructive by itself. Whether ksops fails closed live on
a tampered file is untested (the D3 negative cases have not been run).

## What this runbook does not do

- It does not read, copy or compare the current live values.
- It does not change the `cert-manager` Application, the Ansible role or the age keys.
- It does not run the D3 negative cases or the D5 recovery drill. The plan's D6 row depends on D3; the owner decided on 2026-10-10 that D6 may merge before those cases have run (ledger O98), accepting that a bad Grafana file would freeze the `monitoring` Application and that ksops failing closed on a tampered file is untested live.
- It has not been exercised with a real `sops` binary: the script's tests use a fake `sops`, and the encryption method (`--filename-override` so the creation rule seals to both
  recipients) is the one `scripts/new-ghcr-pull-secret.py` already uses in production.
