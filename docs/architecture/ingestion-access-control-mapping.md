# Ingestion Access Control: Control Mapping

| Field | Value |
| --- | --- |
| Status | `PROPOSED`; awaiting review by Daniel Gessel (`gesseld`) |
| Deliverable | D96 control mapping for the Enterprise Ingestion Service plan |
| Source rules | Access model decisions and invariants 13 to 20 in the plan |
| Evidence label | `ASSUMED` |

## Read this first

The control IDs below were written from memory of the public NIST SP 800-53
Rev. 5 and ISO/IEC 27001:2022 Annex A catalogs. They have not been checked
against the catalog text in this repository, so they carry the `ASSUMED` label.
Before anyone relies on this mapping for an audit, check each ID and title
against the published catalogs and record the date here. The mapping shows
intent and coverage. It is not a compliance claim.

## Mapping

| # | Rule | Where it is enforced | NIST SP 800-53 Rev. 5 | ISO/IEC 27001:2022 |
| --- | --- | --- | --- | --- |
| R1 | Five levels, one label per document, no default (invariant 14) | D97 schemas, D99 | RA-2, AC-16 | A.5.12, A.5.13 |
| R2 | Read needs tenant, clearance, department or eyes-only list (invariant 15) | D99 RLS, D102 | AC-3, AC-3(3), AC-6 | A.5.15, A.8.3 |
| R3 | Tenant isolation by database enforcement | D11, D99 | AC-3, AC-4 | A.8.3 |
| R4 | Claims refreshed within the revocation lag; revocation applies on the next read | D16, D98, D102 | AC-2, AC-3 | A.5.18 |
| R5 | A denied read looks like not found; no timing, size, or quota difference | D102, D104 | AC-3, SC-31 | A.8.3 |
| R6 | Client cannot set or lower a label; lowering needs a second approver | D97, D100 | AC-5, AC-16 | A.5.3, A.5.12 |
| R7 | Separation of duties for list changes and break-glass | D100, D105 | AC-5 | A.5.3 |
| R8 | Break-glass is approved, time-boxed, alerted, and logged | D105 | AC-2(2), AC-6, AU-2 | A.5.18, A.8.2 |
| R9 | Each agent is its own identity; no shared credentials; no agent approves | D98 | IA-2, IA-5, AC-2 | A.5.16, A.5.17 |
| R10 | Nothing at Confidential or above goes to an external model service (invariant 20) | D103 | AC-4, SC-7, SA-9 | A.5.19, A.5.20, A.8.12 |
| R11 | Separate storage, credentials, and keys per level | D101 | SC-28, SC-12, SC-13 | A.8.24 |
| R12 | Custody and access records are append-only and hash-chained | D52, D105 | AU-2, AU-3, AU-9, AU-11 | A.8.15 |
| R13 | Scanner reads are logged with document, version, and level | D105 | AU-2, AU-12 | A.8.15 |
| R14 | Events carry only level and department, never owner or list members (invariant 18) | D97, D103 | AC-4, SC-4, PT-2 | A.5.34 |
| R15 | Retention per level, legal hold, and tenant erasure | D6, D26 | SI-12, MP-6 | A.5.33, A.8.10, A.5.34 |
| R16 | Label review date and recorded review decision | D99 | RA-2, CA-7 | A.5.12 |
| R17 | Top Secret not admittable until a second human and a compliance reviewer exist | Access model | PM-2, AC-5 | A.5.31, A.5.3 |

## Schema bounds

These limits appear in the D97 and D98 schemas. All are `ASSUMED`.

| Bound | Value | Where |
| --- | --- | --- |
| Members in one eyes-only change | 50 | `label-management.schema.json` |
| Departments in one set of claims | 50 | `claims.schema.json` |
| Length of a reason | 1 to 500 characters | `label-change.schema.json`, `label-management.schema.json` |

## What the schemas cannot express

JSON Schema cannot compare two fields or do arithmetic. These rules are written
in the schema descriptions and must be enforced and tested in code:

- The approver differs from the requester and from the owner (D100).
- A raise goes up and a lowering goes down (D100).
- The owner belongs to the department (D100).
- `exp` minus `iat` never exceeds the maximum revocation lag, and older claims
  are refused (D16, D102).
- A revocation event with a later `revocation_epoch` invalidates earlier claims
  (D102).

## Open

- Verify every control ID against the published catalogs (see above).
- The compliance reviewer for Top Secret is not named.
- This file is not yet linked from `ingestion-access-model.md` because that
  file is being edited in another pull request. Link it once that merges.
