# Ingestion Access Model

| Field | Value |
| --- | --- |
| Status | `DECISIONS APPROVED`: the v0.15 amendment was approved by Daniel Gessel (`gesseld`) on 2026-10-26, by typed message naming pull request 754 and `bb287248906aae71042456d79eec42fb5d1c53fc` (https://github.com/veridexaicom-source/Veridex-Platform/pull/754#issuecomment-6406046552) (the `scan-exception-approver` role and decision 22). The earlier decisions were approved 2026-10-02 to 2026-10-03; one open item, the per-level key mechanism (D101), is deferred |
| Approver | Daniel Gessel (`gesseld`), sole approver under the sole-operator exception |
| Deliverable | D96 of the Enterprise Ingestion Service plan |
| Source | Originally moved from plan Section 8.6; maintained here |
| Related | [Control mapping](ingestion-access-control-mapping.md) (D96); schemas in `schemas/ingestion/` (D97, D98) |

### 8.6 Classification and Access Control

The decisions in the Approval record at the end of this document are approved
and binding. Anything marked proposed or `UNKNOWN` remains open.

**Levels.** Five ordered levels. Names are fixed; the harm wording is proposed.

| Level | Name | Harm if disclosed |
| --- | --- | --- |
| 0 | Public | None; approved for release |
| 1 | Internal | Minor operational or reputational harm |
| 2 | Confidential | Material financial, legal, or contractual harm |
| 3 | Restricted | Serious harm, such as regulated personal data or legal privilege |
| 4 | Executive Only (formerly Top Secret) | Severe or irreversible harm; named C-level and board recipients only (decisions 20 and 21) |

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

**Named eyes-only list.** Approved: allowed at Restricted, required at Top
Secret, not allowed below Restricted. Members are user IDs resolved through the
Auth Service. The list size is bounded. A change is made by the owner and
recorded. At Executive Only a change also needs a second approver. The list is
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
- Raising a level needs an authorized actor. Lowering is prohibited until a
  second human approver is named. After that it needs that approver, a reason,
  and a custody record.
- In resumable and bulk uploads the label is fixed when the session or batch is
  created. Finalization ignores any client-supplied label.
- Derived artifacts inherit the source label. A collection takes the highest
  level of its contents.

**Enforcement layers.**
- Database: RLS on level and department, plus a join table for eyes-only. The
  runtime role cannot bypass either (D99).
- Object storage: Confidential, Restricted, and Executive Only use separate raw,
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

**Scan exceptions (v0.15, D107).** The Auth Service issues the
`scan-exception-approver` role only on the platform owner's grant, and only to
named humans: never to an agent and never to a tenant admin, and a tenant admin
cannot grant it. A token that a holder delegates to an agent or a service never
carries the role. Only a holder may create or revoke an allowlist entry or make
a false-positive release, and never for a document or hash they uploaded. For
this check the uploader is every principal in the upload's delegation chain
(the subject and any actor), so a document that an agent or a service uploaded
for a holder counts as the holder's upload. From
Confidential up the holder also needs that level's clearance. Tenant admins
cannot read or create entries, with or without the role, and an ordinary tenant
member cannot release. While the sole-operator exception lasts, the holder is
Daniel Gessel, recorded under threat J1. Every create, revoke and release is an
append-only, hash-chained custody record (D105), also written to the journal,
with an alert. Writing releases to the journal is stricter than annex section 1,
which names creates and revokes only.

**Lifecycle and edge cases.** Approved on 2026-10-02 as recorded below; built in
the deliverables named here.
- **Moving between levels (D101).** Changing a level moves the object
  between per-level storage through a durable workflow with a custody record.
  Until the move completes, the stricter of the old and new labels applies. An
  interrupted move reconciles forward or rolls back; it never leaves the object
  readable at the lower level.
- **Separation of duties (D100, D105).** The second approver on a downgrade or
  a Executive Only list change is never the owner or requester. Break-glass at Top
  Secret needs two approvers, has a maximum duration, and always alerts. Until
  a second human is named, Executive Only cannot be admitted, and break-glass at
  Restricted has a single approver with a mandatory alert, a maximum duration,
  and a tamper-evident log.
- **Orphans (D100).** If the owner leaves, ownership passes to a named
  department role, not to the uploader by default. If a list member is removed,
  access ends on the next read. An empty list on a Executive Only document blocks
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
  applies to Executive Only.

**Agents and external model services.**
- Each agent is its own identity with its own clearance. Credentials are never
  shared, and an agent never approves its own output.
- Content at Confidential and above is never sent to an external model service.
  Only Public and Internal content may be, until a private or contracted option
  is decided.

## Approval record

Approved by Daniel Gessel (`gesseld`) on 2026-10-02, by explicit reply "approve"
in the planning session. No agent review is recorded for this approval.

**Sole-operator exception.** Daniel Gessel is the only human and holds every
role. The exception ends when a second human approver is onboarded (see "Onboarding
conditions for reviewer #2"), and must end
before any real Confidential-or-above content is admitted. Agents are advisors
only: their reviews are kept as evidence (agent, model, date) and never count
as an approver or second approver.

| # | Approved decision |
| --- | --- |
| A | Daniel Gessel is the approver for D1, D6, and D96 under the exception above |
| 1 | Agents are advisors, never approvers or second approvers |
| 2 | Downgrades are prohibited until a second human exists; raising is allowed |
| 3 | Executive Only is defined but cannot be admitted until a second human exists |
| 4 | Restricted break-glass has one approver, a mandatory alert, a maximum duration, and a tamper-evident log; accepted risk with the same expiry |
| 5 | Each agent is its own identity with its own clearance; none approves its own output |
| 6 | No Confidential-or-above content goes to an external model service |
| 7 | Five levels and harm wording as written |
| 8 | Department check from Confidential up; Public and Internal are tenant-wide |
| 9 | Eyes-only allowed at Restricted, required at Executive Only, not allowed below; owner changes it |
| 10 | One label per batch |
| 11 | Separate storage and keys for Confidential and above; key mechanism decided in D101 |
| 12 | An orphaned owner passes to a department role |
| 13 | Clearance and department source is the Auth Service, set by tenant admins |
| 14 | Provisional: maximum revocation lag 5 minutes; label review period 12 months for Confidential and above |
| 15 | Provisional retention per level and data class, set to best practice by Daniel Gessel's delegation on 2026-10-02 (see `ingestion-service-slos.md`); counsel or the product owner confirms before real classified admission |
| 16 | The SLO targets in `ingestion-service-slos.md` are approved as provisional, unmeasured values |
| 17 | The Executive Only compliance reviewer for now is named "Executive Only reviewer #1" (2026-10-03, reply "Change Name to Top Secret reviewer #1"). Naming one slot does not create a second human approver, so Executive Only stays not admittable |
| 18 | The second reviewer slot is named "Executive Only reviewer #2" (2026-10-03, reply "Name second reviewer as Top Secret reviewer #2"). It is the named slot for the second human approver that decisions 2, 3, and 4 require. The holder is not recorded. The requirement is met only when a human other than the holder of "Executive Only reviewer #1", the owner, and the requester holds it, so Executive Only stays not admittable and downgrades stay prohibited until then |
| 19 | Daniel Gessel stated on 2026-10-03 (reply "yes") that a real person other than the holder of "Executive Only reviewer #1" will hold "Executive Only reviewer #2". The holder's name is kept in a private record outside the repository. Executive Only stays not admittable until the onboarding conditions below are met |
| 20 | The top level is for executives only: C-level officers and board directors named on the document's eyes-only list (2026-10-03, reply "instead of top secret we mean C-level or Board of Directors only eyes"). It does not mean government-classified information, and no government accreditation applies |
| 21 | The fifth level, called Top Secret until now, is renamed Executive Only (schema value `executive_only`, was `top_secret`) on 2026-10-03 (reply "you can rename top secret but we rather implement it now rather than later"). The v1 schemas were unreleased, so the value is renamed in place. The reviewer slots become "Executive Only reviewer #1" and "Executive Only reviewer #2". Executive Only stays not admittable under the same conditions |
| 22 | Approved 2026-10-26 with the v0.15 amendment (owner decisions OD-4a and OD-4b of 2026-10-25, pull request 752; approval in pull request 754): a named-signature false positive may be released by a `scan-exception-approver` disposition that cites every detection of a current verdict; at Public and Internal only, unexpired, unrevoked allowlist entries may serve as that disposition when they match every detection of a current all-match verdict by name at or above their ruleset floor and none was created by anyone in the upload's delegation chain; never above Internal. Binding since pull request 754 merged on 2026-10-26 |

**Still open when written. EG63 was treated as passed on 2026-10-03 by the
owner's reply ("treat EG63 as passed with the key mechanism deferred"), recorded
in `ingestion-access-control-mapping.md`; the items below stay open.**
- The control mapping is written, and its IDs and titles were checked against public
  catalog listings on 2026-10-03 (`DOCUMENTED`).
- The D97 and D98 schemas exist and pass their tests.
- The per-level key mechanism is `UNKNOWN` until D101.
- Retention per level is provisional (decision 15) and needs counsel or product confirmation before real classified admission.
- Executive Only's compliance reviewer is "Executive Only reviewer #1" for now (decision 17). "Executive Only reviewer #2" is the named slot
  for the second human approver (decision 18), with no holder recorded. A second human
  approver is still required before Executive Only can be admitted.

## Onboarding conditions for reviewer #2

A second human has been identified (decision 19), but not onboarded. Each
condition below needs retained evidence, and none can be met by a placeholder
name or an agent. Until all hold, Executive Only stays not admittable, downgrades stay
prohibited, and the sole-operator exception stays in force.

| # | Condition | Evidence to keep |
| --- | --- | --- |
| 1 | The person has their own Auth Service identity and multi-factor authentication. No credential, device, or password vault is shared with the holder of "Executive Only reviewer #1". | Identity ID and the date MFA was enrolled, with no secret in the record |
| 2 | The Auth Service issues the `classification-approver` role, and `break-glass-approver` if the holder is to approve break-glass, to that identity only. | A claims capture that validates against the D98 schema |
| 3 | The person has accepted the reviewer duties in writing. | The acceptance, kept privately |
| 4 | The holder's real name and contact are recorded outside the repository. | The location of the private record |
| 5 | A separation test with the real accounts shows that the second approver can approve, and that neither the owner, the requester, nor the holder of "Executive Only reviewer #1" can approve their own change. | The test output, dated |
| 6 | Reviewer #2 is recorded in custody as the second approver of record. | The custody entry |

Meeting these conditions ends the sole-operator exception for the second-approver
rules. Executive Only still needs the other conditions: counsel's confirmation of
retention, the per-level key mechanism (D101), and downstream enforcement (D103).

## Executive Only operationalization checklist

Executive Only is for C-level officers and board directors (decision 20). It can be admitted only when every
item below is done, with its evidence retained.

| # | Item | Status | Owner |
| --- | --- | --- | --- |
| 1 | A second human approver, onboarded (the conditions above) | Open: person identified, not onboarded | Daniel Gessel and that person |
| 2 | An independent compliance reviewer with legal standing, such as outside counsel. Reviewer #1 is held by the only human today, which is not independent | Open | Daniel Gessel |
| 3 | The meaning of the tier | Done: decision 20 | Daniel Gessel |
| 4 | Counsel confirms retention and corporate-law needs: privilege, material non-public information, and board-record retention, which is often longer than the values in `ingestion-service-slos.md` | Open | Daniel Gessel and counsel |
| 5 | The per-level key mechanism (D101). Recommended for this tier: keys held per tenant, so a platform operator cannot read content without the tenant's cooperation | Open | Platform |
| 6 | Downstream enforcement (D103): File Manager, search, embeddings, and workflows enforce the label before any dispatch | Open | Platform |
| 7 | A scanner pool for Executive Only | Done in the scanner sandbox design | Done |
| 8 | The code: required and bounded eyes-only list, label history, two-approver break-glass, hash-chained audit, event partitioning (D99 to D105) | Open: Phases IS-1 to IS-4 | Build |
| 9 | Proof: access tests EG64 to EG67, containment EG69 to EG72, restore drill EG46 and EG57 | Open | Build |
| 10 | Independent security review (EG58), with accepted risks J1 and J3 closed | Open | Independent reviewer |
| 11 | Phase IS-8 closed. No real tenant content before then | Open | Plan owner |
| 12 | No external model path (the model egress design) | Designed | Platform |
| 13 | Handling procedures for people: which devices may open Executive Only, who may see the audit log, how a break-glass event is reviewed | Open | Daniel Gessel |
| 14 | Approver roles split by side. Each tenant names its own two approvers for list changes and downgrades. The platform side handles break-glass, and for this tier break-glass should be disabled unless the tenant releases the key | Open: decision needed | Daniel Gessel |
