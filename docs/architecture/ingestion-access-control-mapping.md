# Ingestion Access Control: Control Mapping

| Field | Value |
| --- | --- |
| Status | `ACCEPTED` for EG63 by Daniel Gessel on 2026-10-03 (reply "treat EG63 as passed with the key mechanism deferred"); IDs and titles verified against public listings |
| Deliverable | D96 control mapping for the Enterprise Ingestion Service plan |
| Source rules | Access model decisions and invariants 13 to 20 in the plan |
| Evidence label | `DOCUMENTED`: IDs and titles match public listings; the fit of each control to each rule is judgment |

## Read this first

On 2026-10-03 every control ID below was checked against public listings of the
NIST SP 800-53 Rev. 5 and ISO/IEC 27001:2022 Annex A catalogs. All 28 NIST IDs
and all 18 ISO IDs exist, and their titles are in the tables at the end.

Limits of that check:

- NIST titles came from pages on `csf.tools`, a secondary site that mirrors the
  NIST catalog (its pages carry Rev. 5.2.0 labels). The NIST machine-readable
  catalog was too large for the fetch tool to read in full, so it was not used.
- ISO titles came from the `dataguard.com` Annex A overview. The standard's own
  text is paywalled and was not read.
- The check confirms that each ID exists with the stated title. Whether a control
  fits a rule is judgment. Rows with a weaker fit are listed under "Loose fits".

The mapping shows intent and coverage. It is not a compliance claim.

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
| R17 | Executive Only not admittable until a second human and a compliance reviewer exist | Access model | AC-5 | A.5.31, A.5.3 |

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

## Loose fits

These pairs are kept for a reviewer to accept or drop:

- SC-4 and PT-2 for R14 (events carry no owner or list members): AC-4 and
  ISO A.5.34 fit better.
- CA-7 for R16 (label review): continuous monitoring is a stretch for a
  periodic review.
- SC-31 for R5 (timing and size side channels): covert channel analysis is the
  nearest NIST control.
- PM-2 was removed from R17. It is verified (Information Security Program
  Leadership Role) but does not describe a compliance reviewer.

## Verified titles

### NIST SP 800-53 Rev. 5

| ID | Title |
| --- | --- |
| AC-2 | Account Management |
| AC-2(2) | Automated Temporary and Emergency Account Management |
| AC-3 | Access Enforcement |
| AC-3(3) | Mandatory Access Control |
| AC-4 | Information Flow Enforcement |
| AC-5 | Separation of Duties |
| AC-6 | Least Privilege |
| AC-16 | Security and Privacy Attributes |
| AU-2 | Event Logging |
| AU-3 | Content of Audit Records |
| AU-9 | Protection of Audit Information |
| AU-11 | Audit Record Retention |
| AU-12 | Audit Record Generation |
| CA-7 | Continuous Monitoring |
| IA-2 | Identification and Authentication (Organizational Users) |
| IA-5 | Authenticator Management |
| MP-6 | Media Sanitization |
| PM-2 | Information Security Program Leadership Role (not used) |
| PT-2 | Authority to Process Personally Identifiable Information |
| RA-2 | Security Categorization |
| SA-9 | External System Services |
| SC-4 | Information in Shared System Resources |
| SC-7 | Boundary Protection |
| SC-12 | Cryptographic Key Establishment and Management |
| SC-13 | Cryptographic Protection |
| SC-28 | Protection of Information at Rest |
| SC-31 | Covert Channel Analysis |
| SI-12 | Information Management and Retention |

### ISO/IEC 27001:2022 Annex A

| ID | Title |
| --- | --- |
| A.5.3 | Segregation of duties |
| A.5.12 | Classification of information |
| A.5.13 | Labelling of information |
| A.5.15 | Access control |
| A.5.16 | Identity management |
| A.5.17 | Authentication information |
| A.5.18 | Access rights |
| A.5.19 | Information security in supplier relationships |
| A.5.20 | Addressing information security within supplier agreements |
| A.5.31 | Legal, statutory, regulatory and contractual requirements |
| A.5.33 | Protection of records |
| A.5.34 | Privacy and protection of PII |
| A.8.2 | Privileged access rights |
| A.8.3 | Information access restriction |
| A.8.10 | Information deletion |
| A.8.12 | Data leakage prevention |
| A.8.15 | Logging |
| A.8.24 | Use of cryptography |

## Open

- The compliance reviewer for Executive Only is "Executive Only reviewer #1" for now (named 2026-10-03). "Executive Only reviewer #2" is the
  named slot for the second human approver, with no holder recorded.
  Executive Only still cannot be admitted until a second human approver exists.
- Replace the secondary sources with the NIST catalog and the ISO text if an
  audit ever relies on this mapping.
