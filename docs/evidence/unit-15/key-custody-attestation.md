# Unit 15 — age-key custody attestation

Date: 2026-09-20

The operator, Gessl Daniel, generated the production cluster and recovery age
key pairs with `scripts/New-SopsAgeKeys.ps1`. No private-key content was placed
in chat, evidence, or Git.

- Cluster key: operator-only path
  `C:\Users\Daniel\.config\veridex\sops-age-cluster.key` on
  `LAPTOP-FT5K9L4J`; ACL observed as `LAPTOP-FT5K9L4J\Daniel:(R,D)` only.
- Recovery key: removable USB labelled `VERIDEX-REC`, stored offline in the
  office vault.
- Dual-control custodians: Gessl Daniel and Natasha Daniel.
- Dropbox was closed during the custody operation.
- The superseded OneDrive cluster key was removed locally and from OneDrive's
  cloud recycle-bin/history before the new recipients were promoted.
- Repository inventory found no files encrypted to the superseded recipients,
  so no ciphertext rewrap or retained old-key recovery path was required.

This attests custody, not recoverability. Recovery remains unverified until the
offline recovery key independently decrypts the committed canary and dated
evidence is retained.
