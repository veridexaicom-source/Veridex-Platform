# Frozen wording LF-20 (plan AGENT-CONTRACT-PLAN 0.9.8, owner decision on the SC-1 target-state sentence)

This file is the exact replacement wording for one change to `AGENTS.md` Section 4: the
deletion of the target-state sentence that names plan SC-1. Ledger row O69 retired SC-1 and
said that amending the sentence is a separate Tier A change needing its own review and the
owner's decision; O71 item (6) recorded the owner's decision to amend it later; the ledger row
that carries this file's SHA-256 records the owner's decision to delete it. This file is frozen by
that row. A defect found at review is corrected by a new `lf-wording-<n>.md`, never by patching
around this file. It does not change `lf-wording.md` or `lf-wording-5.md`, which stay frozen by
O49 and O50.

Conventions:

- `before` is copied verbatim from `AGENTS.md` at `origin/main` `8e898152`, with LF line endings.
- `after` is the exact wording that must appear in the amended file in place of `before`.
  Each fenced block is one hunk of the word-for-word diff; the block's content is everything
  between the fence lines.
- The deletion removes the sentence and the blank line before it. Rules (1) to (5) of
  Section 4 are not changed.

## LF-20

- LF id: `LF-20`
- Section: 4
- OD or rule implemented: OD-3 as recorded by O49 and O50, whose deferral of the signed-record control to plan SC-1 ended when O69 retired SC-1; the interim rules (1) to (5) stay as merged. The deleted sentence also said that, once SC-1's check passed, an agent might perform an emergency mutation on a signed record; after the deletion no sentence of the contract allows that, and rule (1) (an agent performs none) is unqualified.

### LF-20 block 1

**before**

````text
  - (5) Any use of the break-glass kubeconfig by an agent, even read-only, falls under rule (2) and is recorded under rule (2). The owner's own use is recorded within 24 hours with the fields of `docs/security/emergency-access-record-template.md`; rule (1) applies in full only when that use is an emergency mutation.

  **Target state (plan SC-1; not required by this plan's gates):** a record signed with the owner's hardware-backed key and verified by CI before execution, an allowed-signers file, an append-only check for `docs/security/incidents/`, and a designated second approver; once SC-1's check passes, an agent may perform an emergency mutation only on such a signed pre-execution record.
````

**after**

````text
  - (5) Any use of the break-glass kubeconfig by an agent, even read-only, falls under rule (2) and is recorded under rule (2). The owner's own use is recorded within 24 hours with the fields of `docs/security/emergency-access-record-template.md`; rule (1) applies in full only when that use is an emergency mutation.
````
