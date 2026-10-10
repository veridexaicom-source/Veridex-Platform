# cert-rotation

Rotate TLS certificates across the Veridex netcup cluster (manual and forced rotation).

## 1. Current Certificate Status
Run /cert-expiry-check first to identify which certs need rotation.

## 2. cert-manager Auto-Renewal (verify)
cert-manager automatically renews 30 days before expiry. Check if auto-renewal is working:
```
kubectl describe certificate -A | grep -E 'Status|Renewal|Not After|Reason'
kubectl get events -A | grep cert-manager | grep -E 'Issued|Renewing|Failed' | tail -20
```
Pass: Renewals happening automatically. No `Failed` renewal events.

## 3. Force Renew a Specific Certificate
```
# Method 1: Delete the TLS secret (cert-manager re-issues immediately)
kubectl delete secret <tls-secret-name> -n <namespace>

# Method 2: Annotate to trigger re-issue
kubectl annotate certificate <cert-name> -n <namespace> cert-manager.io/issue-once="$(date +%s)" --overwrite

# Verify re-issue started
kubectl describe certificate <cert-name> -n <namespace> | grep -A5 'Status\|Message'
```

## 4. Rotate Route 53 DNS-01 Credentials
Both ClusterIssuers (`letsencrypt-staging`, `letsencrypt-prod`) read Secret `route53-credentials` in `cert-manager`. Before unit 15 D6 that Secret was `manual_only`: applied directly, no manifest in Git. After the D6 PR merges and reconciles it is the SOPS-encrypted `kubernetes/infrastructure/cert-manager-credentials/route53-credentials.enc.yaml`, owned by the `cert-manager-credentials` Application (`docs/security/secret-register.yml`), and a rotation is `scripts/new-d6-secrets.py --only route53 --rotate` plus a reviewed GitOps change (`docs/security/d6-sops-migration-runbook.md`), not a direct `kubectl` replacement. Until the D6 PR has merged, the earlier `manual_only` path still applies.
```
kubectl get clusterissuer letsencrypt-prod -o yaml | grep -A2 secretAccessKeySecretRef
# Routine rotation: create the new AWS key, replace the Secret, confirm both issuers Ready=True, then deactivate the old key.
# Suspected exposure: stop and follow docs/security/route53-dns01.md (deactivate first, then replace).
```
After rotation: trigger re-issue on a test cert to verify DNS-01 still works.

## 5. K3s Internal Certificate Rotation
K3s auto-rotates internal certs annually. For manual rotation:
```
ansible k3s_servers -i ansible/inventory/production/hosts.yml -m shell -a \
  "systemctl stop k3s && k3s certificate rotate && systemctl start k3s" \
  --limit <server-node> 2>/dev/null
```
Note: Rolling rotation — one server at a time. Monitor etcd quorum.

## 6. CNPG PostgreSQL TLS
```
kubectl get certificate -n data-plane
kubectl delete secret -n data-plane $(kubectl get certificate -n data-plane -o jsonpath='{.items[0].spec.secretName}')
kubectl wait --for=condition=Ready certificate -n data-plane --all --timeout=120s
```

## 7. Verify Post-Rotation
```
kubectl get certificate -A -o custom-columns='NS:.metadata.namespace,NAME:.metadata.name,READY:.status.conditions[0].status,EXPIRY:.status.notAfter'
# ARGOCD_HOST / HUBBLE_HOST: platform hostnames under veridexeai.com (created at Gates 10 and 15)
echo | openssl s_client -connect "$ARGOCD_HOST:443" -servername "$ARGOCD_HOST" 2>/dev/null | openssl x509 -noout -dates
```
Pass: All certs Ready. Live endpoint TLS not-after is updated.

## Report
Which certs were rotated, pre/post expiry dates, any rotation failures.
