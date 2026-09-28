# MinIO network policy — live test and enforcement plan (O17 items 8-9)

The policies in `kubernetes/cluster/network-policy/declared/veridex-object/`
are declared, not enforced. This is the procedure that moves them to
enforced. It is a high-risk change (CLAUDE.md §12: Cilium/networking and
MinIO persistence), so it needs the repository owner's explicit go-ahead.

On Cilium, any policy that selects a pod puts that direction into
default-deny. There is no dry-run mode for a standard NetworkPolicy, so the
test *is* a controlled enforcement with a fast rollback.

## Before: capture real flows (owner runs, break-glass)

1. For 24 hours, record every flow to and from `veridex-object`:
   `hubble observe --namespace veridex-object --since 24h -o jsonpb`
   through a break-glass port-forward to `hubble-relay`. Also export the
   distinct `remotehost` values from `{job="minio-audit"}` in Loki for 14 days.
2. Compare them with the table in
   `docs/evidence/veridex-object/2026-09-28-baseline.md`. Any flow that is
   not in the table either gets an allow rule (with its reason) or is
   explained. Do not enforce while an unexplained flow remains.

## Enforce

3. Move the two files from `declared/veridex-object/` to
   `kubernetes/cluster/object-safeguards/` in one pull request. The
   `object-safeguards` Application (sync wave 1) then applies them.
4. Merge at a quiet time, with the owner watching.

## Test (all must pass; record each result with a timestamp)

| # | Test | Pass condition |
|---|---|---|
| T1 | Erasure set | `minio-0..3` stay Ready; `minio_cluster_health_status` and the Gate 24 quorum rules stay green |
| T2 | Probes | no probe failures or restarts over 30 min (watch for the `world`-entity probe drops seen on Argo CD) |
| T3 | Reconciler | next `minio-bucket-policy` Job succeeds; its log shows quota and lifecycle read back |
| T4 | Metrics | vmagent target `minio` is up for all four servers |
| T5 | Audit | a new `{job="minio-audit"}` event reaches Loki from each of the four servers |
| T6 | Data path | port-forwarded Gate 13 acceptance: create bucket, upload, download, presigned GET |
| T7 | Pod restart | delete `minio-3`; it rejoins and T1 holds |
| T8 | Rolling update | a no-op template change (annotation) rolls all four in order without a stall |
| T9 | Negative, other namespace | a pod in `veridex-policy-test` cannot connect to `minio.veridex-object:9000` (timeout) |
| T10 | Negative, same namespace | an unlabelled pod in `veridex-object` cannot connect to `:9000` |
| T11 | Negative, egress | a MinIO server cannot reach `1.1.1.1:443` |
| T12 | Negative, console | nothing can reach `:9001` |
| T13 | Hubble | every drop during T1-T8 is explained; T9-T12 show as policy drops |

Recovery (`restore-remirror`) cannot be exercised until the Gate 25 B2
mirror exists. When it is built, its egress rule and a restore test are
added here.

## Rollback

Revert the pull request. Argo CD prunes the policies (prune is on), and
removing every policy that selects a pod restores allow-all. Emergency path,
if Argo CD itself is the problem: delete the four policy objects with the
break-glass kubeconfig, record it as an emergency mutation (§4), and revert
in Git within the hour.
