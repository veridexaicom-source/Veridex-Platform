# Secrets boundary

The repository uses SOPS + age for Git-managed secret material. The mechanism
decision was closed on 2026-09-17 in gate-ledger entry O5.

[`docs/security/secret-register.yml`](../../docs/security/secret-register.yml)
is the source of truth for which secrets exist and where they are held. This
directory is excluded from the root Argo CD Application and contains
documentation only: do not place IAM policies, Kubernetes manifests, decrypted
values, or other operational material here.
