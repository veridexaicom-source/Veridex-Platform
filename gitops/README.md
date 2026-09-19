# Veridex GitOps hierarchy

This directory is the Argo CD app-of-apps hierarchy for Veridex. The root
Application recursively discovers manifests below `gitops/`, except
`bootstrap/**`, `policies/**`, `templates/**`, `vendor/**`, and `secrets/**`,
which are deliberately excluded.

## Layout

- `bootstrap/`: the Argo CD namespace and root Application. Ansible owns this sole bootstrap exception.
- `projects/`: the scoped Veridex AppProject and its RBAC policy.
- `infrastructure/`: provider-neutral cluster services. Namespaces use sync wave 0; dependent infrastructure Applications currently use wave 1.
- `platform/`: data services such as storage, databases, messaging, search, and local inference.
- `applications/`: provisional workload groupings pending the Gate 32 namespace map. The `wave-N-*` names are descriptive, not the plan's final rollout-wave numbering.
- `policies/`: CI-time contracts, not Kubernetes manifests.
- `secrets/`: documentation of the SOPS + age boundary; operational policies
  belong under `docs/security/`, and encrypted Kubernetes secret manifests
  require their own explicitly declared Application rather than root recursion.
- `vendor/`: pinned third-party chart or CRD material. Every populated vendor subdirectory must include a `VERSION` file naming the exact upstream release.
- `templates/`: examples and reference manifests only; never live manifests.

## Ownership decisions

Cilium and CoreDNS must not be added under `gitops/`. Cilium is owned by the Ansible bootstrap path and CoreDNS by k3s. Adding either here would create conflicting ownership.

Do not add Velero or a cluster-wide backup Application. Backups are owned by each producer: etcd through its Ansible-managed path, CloudNativePG through Barman Cloud, and MinIO through object-level mirroring. Backblaze B2 resources are provisioned outside the cluster.

## Placeholder status

The empty subdirectories under `platform/` and `applications/` reserve the proposed hierarchy; they do not claim that those workloads are implemented. Likewise, `cert-manager/`, `secrets/`, `vendor/`, and `templates/` remain placeholders until their design decisions or manifests land.
