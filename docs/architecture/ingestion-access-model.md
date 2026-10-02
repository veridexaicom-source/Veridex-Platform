# Ingestion Access Model

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Deliverable | D96 of the Enterprise Ingestion Service plan |
| Source | Moved verbatim from plan Section 8.6 |

### 8.6 Classification and Access Control

The values below are proposed. They become binding when D96 is approved.

**Levels.** Five ordered levels. Names are fixed; the harm wording is proposed.

| Level | Name | Harm if disclosed |
| --- | --- | --- |
| 0 | Public | None; approved for release |
| 1 | Internal | Minor operational or reputational harm |
| 2 | Confidential | Material financial, legal, or contractual harm |
| 3 | Restricted | Serious harm, such as regulated personal data or legal privilege |
| 4 | Top Secret | Severe or irreversible harm; named recipients only |

**Read rule (invariant 15).** On every read: tenant must match and reader
clearance must be at or above the document level. At Public and Internal that
is enough. At Confidential and above, if the document has no eyes-only list,
the reader must be in the document's department. If it has a list, the reader
must be on it. List members are exempt from the department check only, never
from clearance or tenant. Claims older than the D6 maximum revocation lag are
refused.

**Uploader and owner visibility.** Being the uploader or owner grants no read
access to content. The uploader may see the admission status of their own
upload (state only, no filename or content). Anyone else who fails the read rule
gets the not-found response.

**Lowering below Restricted.** A document with an eyes-only list cannot be
lowered below Restricted until the list is removed through the same approved
change, so a list never silently disappears.

**Named eyes-only list.** Proposed: allowed at Restricted, required at Top
Secret, not allowed below Restricted. Members are user IDs resolved through the
Auth Service. The list size is bounded. A change is made by the owner and
recorded. At Top Secret a change also needs a second approver. The list is
append-only history and is never copied into events, logs, metrics, or traces.

**Owner, uploader, department.**
- The uploader is the authenticated identity and cannot be changed.
- The owner is the accountable person, set at admission and distinct from the
  uploader where the uploader is a service. Reassignment needs authorization and
  a custody record. The owner must belong to the department.
- The department is a validated identifier from the Auth Service directory,
  never free text. The uploader must be allowed to assign it, or the upload is
  rejected.

**Assignment and change.**
- The client proposes a level. The server validates it against the uploader's
  authority from verified claims (D98). Missing or invalid labels are rejected.
- Raising a level needs an authorized actor. Lowering needs a second approver
  (role named in D96), a reason, and a custody record.
- In resumable and bulk uploads the label is fixed when the session or batch is
  created. Finalization ignores any client-supplied label.
- Derived artifacts inherit the source label. A collection takes the highest
  level of its contents.

**Enforcement layers.**
- Database: RLS on level and department, plus a join table for eyes-only. The
  runtime role cannot bypass either (D99).
- Object storage: Confidential, Restricted, and Top Secret use separate raw,
  quarantine, and trusted locations, credentials, and keys. Public and Internal
  may share. The key mechanism is `UNKNOWN` until D101 decides it within the
  approved stack. Backups inherit the same separation.
- API: a denied read returns the same response as a missing document (D102).
- Events: subjects are partitioned by level so a consumer without clearance
  cannot subscribe. A document is not dispatched to a workflow that does not
  enforce its level (D103).
- Redis and caches never hold an access decision.

**Scanner and operators.** Scanner workers read content as a system action. It
is logged with the document ID, object version, and level, and scanner
credentials are scoped per level. Operators see state and metadata only.
Reading content needs the D105 break-glass step: approved, time-boxed, logged.

**Lifecycle and edge cases.** Proposed; finalized in D96 and built in the
deliverables named here.
- **Moving between levels (D101).** Changing a level moves the object
  between per-level storage through a durable workflow with a custody record.
  Until the move completes, the stricter of the old and new labels applies. An
  interrupted move reconciles forward or rolls back; it never leaves the object
  readable at the lower level.
- **Separation of duties (D100, D105).** The second approver on a downgrade or
  a Top Secret list change is never the owner or requester. Break-glass at Top
  Secret needs two approvers, has a maximum duration, and always alerts.
- **Orphans (D100).** If the owner leaves, ownership passes to a named
  department role, not to the uploader by default. If a list member is removed,
  access ends on the next read. An empty list on a Top Secret document blocks
  all reads until the owner or the department role repairs it. Only owners and
  approvers can see list membership.
- **Time limits (D6, D99).** D6 sets a maximum revocation lag, retention per
  level, and a review period. Each document stores a review date. Review
  produces a recorded keep, raise, or lower decision. Nothing lowers on its own.
- **Batches (D59).** One label applies to a whole batch. A file at a different
  level goes in a different batch.
- **Side channels (D104).** Denied and missing reads are also indistinguishable
  in timing, response size, and quota effects.
- **Tamper evidence (D52, D105).** Custody and access records are append-only
  and hash-chained, so deletion or edits are detectable.
- **Control mapping (D96).** D96 maps each rule to NIST SP 800-53 and ISO/IEC
  27001 controls, and records the compliance reviewer for any regime that
  applies to Top Secret.
