# Unit 15 — owner decisions on D8 and recovery-key custody (2026-10-08)

Authoritative record: ledger row O46 in `docs/evidence/gate-ledger.md`. This file is the readable summary.

## Instruction

The repository owner, in the 2026-10-08 session: "accept D8 and Bitwarden, record both". It answered the
builder's two recommendations. The owner did not add conditions beyond them.

## D8 — the two `ksops` Applications

- Decision: `temporal-workers` and `temporal-nats-workers` are to be security-reviewed by an independent
  reviewer and, if the review passes, added to `KSOPS_APPLICATIONS`. The opt-in is not removed, because
  both render `.enc.yaml` inputs and removal would delete their Secrets.
- Not done: the security review, the allowlist change, and putting `verify-sops-age.py` static and
  `tests/test_verify_sops_age.py` into CI. D8 and EG8 stay open until those are built and evidenced.
- State of evidence: `static-reverification-2026-10-08.md` check 4 still fails (11 of 12).

## Recovery-key custody — Bitwarden as interim home

- Evidence: `recovery-key-test-2026-10-08.md`. The Bitwarden recovery key matches the recovery recipient
  and alone decrypts the committed canary; a wrong-key control was refused.
- Decision: Bitwarden is accepted as the interim home of the recovery key, with the risk accepted in
  writing. This is the plan's D4 option A path (no re-key).
- Risk accepted: the vault is cloud-synced and has one holder, which contradicts `sops-age.md` section 4.5
  (offline, dual control). Per the owner's statement of 2026-10-08 (unverified), the same vault also holds
  the cluster key, so one compromised vault would expose both.
- Conditions still owed: an independent offline copy under dual control, and the independent D5 drill on a
  machine without the cluster key with a second custodian present. The plan proposes 2026-11-08.
- Not claimed: D5 is not met, and the USB escrow copy was not tested.
