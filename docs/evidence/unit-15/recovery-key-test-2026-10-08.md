# Unit 15 — recovery key single-key decrypt test (2026-10-08)

Role: operator-run test; the builder agent wrote the script and did not see any key material.
Script: `scripts/Test-RecoveryKey.ps1` (pins age v1.3.2 by SHA-256 and sops v3.13.3
`sops-v3.13.3.amd64.exe` a4a9a398858fe8b2ef72d9686d930bf7c5cece9be74ad83ac3b53cfdd70e6b1c).

## What was run

The operator ran the script on `LAPTOP-FT5K9L4J` with the key copied from the Bitwarden note
"SOPS - Emergency Recovery Key". The script waits for a key on the clipboard, keeps only
`AGE-SECRET-KEY-1` tokens, clears the clipboard, and never prints or writes a private key.

## Result (copied from the script's summary output)

| Check | Result |
| --- | --- |
| Keys found on the clipboard | 1 |
| Matches recovery recipient in `.sops.yaml` | True |
| Matches cluster recipient in `.sops.yaml` | False |
| Matches neither | 0 |
| Canary file | `kubernetes/cluster/sops-age-validation/canary-secret.enc.yaml` |
| Recovery key alone decrypts the canary (MAC verified) | True |
| Control: a fresh wrong key is refused | True |
| SHA-256 of plaintext | `19266528d1590365ac7c279a0ecf5f7e5328cbd63c436e90a7b149495c6ba698` (282 bytes) |
| Script verdict | PASS |

## What this proves, and what it does not

- VERIFIED by this run: the key held in the Bitwarden note is the recovery key (its public recipient
  matches `.sops.yaml`), and it alone decrypts a committed encrypted file.
- Not proven: the independent D5 drill. This machine also holds the cluster key file and the
  Bitwarden vault, and no second custodian was present. D5 still needs a machine without the cluster
  key and a second custodian.
- Not proven: that the offline copy (USB `VERIDEX-REC`, see `escrow-media-format-incident.md`) holds
  the same key. Only the Bitwarden copy was tested.

## Setup problems met during the run (no key exposure)

The first four attempts failed before any key was read: a literal placeholder was pasted, the script
downloaded a nonexistent `sops-v3.13.3.exe` (corrected to `.amd64.exe`), and the clipboard held
command text instead of the note. The script now waits up to 180 s for a key. No key material was
printed or stored in any attempt.

## Open items (owner decisions, not made here)

- D8: the two `ksops` Applications not yet on the allowlist.
- Whether Bitwarden is an acceptable interim key home, with the risk accepted in writing.
- Independent D5 drill on a separate machine with a second custodian.
