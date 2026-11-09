# Ingestion Service Threat Model (D4)

| Field | Value |
| --- | --- |
| Deliverable | D4 of the Enterprise Ingestion Service plan; evidence for EG3 |
| Proof class | static (adversarial review) |
| Status | `APPROVED`: the v0.15 amendment was approved by Daniel Gessel (`gesseld`) on 2026-10-26, by typed message naming pull request 754 and `bb287248906aae71042456d79eec42fb5d1c53fc` (https://github.com/veridexaicom-source/Veridex-Platform/pull/754#issuecomment-6406046552) (A10, C17, C18, G9). The earlier text was approved by Daniel Gessel (`gesseld`) on 2026-10-02, by explicit reply "Approve D1, D4, D7 and D8"; EG3 was met as a design review: the C10 and G3 designs were approved on 2026-10-03 and no threat is `OPEN`. No control has run. |
| Depends on | D1 architecture, D96 access model |
| Evidence label | Analysis of the plan plus the D2 and D3 source findings. Statuses are `SPECIFIED`, not `VERIFIED`: nothing here has run. |

## How to read this

Each threat has a control that the plan already names, a test that will prove
the control, and one status:

- `SPECIFIED`: a control is designed and a named gate will test it.
- `ACCEPTED`: the risk is kept on purpose, with an owner and an expiry.
- `OPEN`: no control is designed yet. An `OPEN` threat blocks EG3.
- `REJECTED`: out of scope, with a reason.

A threat leaves `SPECIFIED` only when its gate passes with retained evidence.
This document does not claim any control works.

## Assets and handling

| Asset | Handling class | Rule |
| --- | --- | --- |
| Raw object (uploaded bytes) | Inherits the document level; also untrusted until scanned | Raw zone only; deletion per the D6 retention table |
| Quarantined bytes | Inherits the document level; treated as hostile | Separate credentials, never readable by ordinary paths |
| Trusted object | Inherits the document level | Written only after a clean verdict and promotion |
| Document metadata (filename, owner, department) | Classified | Not in logs, metrics, or traces. Events may carry `department_id` only |
| Label history and approvals | Confidential or above | Append-only; owner and approver IDs stay inside the service |
| Eyes-only list | Restricted or above | Visible only to the owner and approvers; never leaves the service |
| Events | Level, department, and document ID only | Never owner, list members, filename, or content |
| Custody and access records | Confidential or above | Append-only and hash-chained |
| Service tokens, API keys, signing keys | Secret | SOPS only; rotation with negative tests |
| Logs, metrics, traces | Public-safe | No secret, content, PII, or classified field |
| Evidence files | Public-safe | No secret or content; residue scan before closure |

## Actors and trust boundaries

Actors: an external client; a tenant user at a given clearance; a malicious
uploader; a malicious or compromised tenant user; a scanner worker; File
Manager; Temporal and NATS consumers; the Auth Service; a platform operator
(currently one person); an agent; and an attacker with network access inside
the cluster.

Boundaries that matter:

1. Client to admission API (all input untrusted).
2. API to raw zone (bytes untrusted until a verdict exists).
3. Raw zone to scanner (hostile parser input).
4. Scanner verdict to trusted promotion (the only door to trusted storage).
5. Service to Auth Service (identity and claims).
6. Service to File Manager, Temporal, and NATS (downstream enforcement).
7. Operator and agent to the service (privileged and delegated access).

## Threat register

### A. Tenant isolation

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| A1 | Client spoofs the tenant through a header, query, or object key | Tenant comes only from the verified identity (invariant 1); client values are ignored | EG9, EG12 | `SPECIFIED` |
| A2 | Runtime database role bypasses row-level security | Non-owner, no-bypass role, forced RLS, separate migration role (D10, D11) | EG9 through the real code path | `SPECIFIED` |
| A3 | Tenant context leaks between requests (the old service sets it session-wide) | Transaction-local tenant context; session-wide settings are rejected | EG9, EG10 | `SPECIFIED` |
| A4 | Cross-tenant session or batch enumeration, resume, or finalize | Tenant-scoped sessions; denial looks like not found (invariant 17) | EG35 to EG38 | `SPECIFIED` |
| A5 | Idempotency key or workflow ID collides across tenants | Keys include the tenant; one shared workflow-ID package (D46) | EG11, EG30 | `SPECIFIED` |
| A6 | Cache key without a tenant serves another tenant's data | Tenant in every key; Redis is never an authority | D104 cache audit | `SPECIFIED` |
| A7 | A worker acts on a document without tenant context (confused deputy) | Workers take the tenant from the work item and open tenant-scoped transactions | EG9, EG64 | `SPECIFIED` |
| A8 | An event reaches another tenant's consumer | Tenant in the envelope; consumers verify it and are idempotent | EG31, EG67 | `SPECIFIED` |
| A9 | One tenant starves the others | Per-tenant concurrency and byte-rate limits (D23) | EG17, EG43 | `SPECIFIED` |
| A10 | Upload-session URL abuse through a hook-based upload server: another tenant's session URL addressed, a forged or lost hook, or another level's uploads read from a shared staging area | Every request authorized against the session row; tenant and label from verified claims only; each level its own instance, staging prefix, credential and key, with no shared staging bucket; lost hooks recovered by the reconciler (D112) | EG35 to EG38, EG65 | `SPECIFIED` |

### B. Access-control abuse

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| B1 | Client sets or lowers its own label | Server sets the label; schemas reject extra fields (D97); lowering needs an approver | Schema tests, EG64 | `SPECIFIED` |
| B2 | Uploader assigns a level or department beyond their authority | Server checks verified claims (D98) | EG64 | `SPECIFIED` |
| B3 | Read-up: a reader below the document level | Read rule on every read (invariant 15) | EG64, EG65 | `SPECIFIED` |
| B4 | A list member below the required clearance, or from another department, reads more than allowed | Clearance is always required; list members skip only the department check | EG64 | `SPECIFIED` |
| B5 | Existence oracle through status, errors, timing, size, or quota | Same not-found response; indistinguishable timing and size (invariant 17) | EG65 (D104) | `SPECIFIED` |
| B6 | Eyes-only list enumerated or disclosed | Visible only to the owner and approvers; never in events or logs (invariant 18) | D104, EG67 | `SPECIFIED` |
| B7 | Owner reassignment used to escalate or to orphan a document | Authorized, recorded, and orphans pass to a department role (D100) | EG64 | `SPECIFIED` |
| B8 | A revoked user keeps access on a stale token | Claims never older than the revocation lag; revocation events apply on the next read (D98, D102) | EG64 | `SPECIFIED` |
| B9 | One person approves their own downgrade | Second approver is not the owner or requester (invariant 16); downgrades are prohibited until a second human exists | EG64 | `SPECIFIED` |
| B10 | Thumbnails, extracted text, or embeddings leak at a lower level | Derived artifacts inherit the label (invariant 19) | EG67 | `SPECIFIED` |
| B11 | A label changes between the check and the read, or during a level move | Stricter label applies during a move; check at read time | EG65 | `SPECIFIED` |
| B12 | Break-glass abused to read content | Approved, time-boxed, alerted, and hash-chained (D105) | EG66 | `SPECIFIED` |
| B13 | An agent holds an approver role or shares credentials | Schema forbids it; each agent has its own identity (invariant 20) | Schema tests, EG64 | `SPECIFIED` |
| B14 | The department ID in events reveals organization structure | Department ID is an opaque UUID; nothing else about it is published | None | `ACCEPTED` (low) |

### C. Content and malware

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| C1 | Executable or script disguised by its extension | Magic-byte block regardless of extension (D31) | EG21 | `SPECIFIED` |
| C2 | Polyglot file, or a MIME and extension mismatch | Mismatch policy (D32) | EG21, D41 | `SPECIFIED` |
| C3 | Macro-enabled or malformed container | Macro and container inspection (D34) | EG22 | `SPECIFIED` |
| C4 | Archive bomb: expansion ratio, entry count, nesting | Bounded parser with CPU, time, and memory limits (D33) | EG22 | `SPECIFIED` |
| C5 | Path traversal, zip-slip, or symlink inside an archive | Archives are inspected in memory, never extracted by entry path; traversal entries are rejected | EG22 | `SPECIFIED` |
| C6 | Encrypted archive hides a payload | Encrypted archives are rejected or quarantined by policy | EG22 | `SPECIFIED` |
| C7 | Malware is uploaded | Quarantine; nothing unscanned or infected reaches trusted storage (invariant 4) | EG23, EG28, EG69 | `SPECIFIED` |
| C8 | A scanner error or timeout is read as clean or as malware | Four-way mapping: OK, FOUND, ERROR, unknown (D35) | EG23 | `SPECIFIED` |
| C9 | Stale signatures or a scanner outage fail open | Fail closed with retained evidence (D36) | EG24 | `SPECIFIED` |
| C10 | A scanner exploit reaches data or the cluster | Per-level scanner pools, hardened pods, deny-first network, scoped credentials, inspection limits, and tripwires (design: `ingestion-scanner-sandbox-design.md`; D37, D38) | EG72 | `SPECIFIED` |
| C11 | Bytes change between the scan and promotion | Verdict is bound to an immutable object version and checksum (invariant 5) | EG28, EG29 | `SPECIFIED` |
| C12 | Verdict spoofed, or a rescan recorded without scanning | Rescan reads retained bytes, scans, and records after the outcome (invariant 11) | EG25 | `SPECIFIED` |
| C13 | Scan bypassed through the bulk, resumable, or internal path | One inspection library wired into every path (D30) | EG21 on each path | `SPECIFIED` |
| C14 | Deceptive filename: right-to-left override, double extension, control characters | Normalization and escaping on display; double-extension check | D41 | `SPECIFIED` |
| C15 | Poisoned signature mirror or scanner image | Pinned, verified source; images pinned by digest; YARA rules in Git, compiled in CI, pinned by digest and verified at load (D108) | EG56, EG58, EG75 | `SPECIFIED` |
| C17 | Allowlist poisoning or revival: an entry forged, broadened, replayed, made by an agent, uploader, ordinary user or tenant admin, or revived by a restore after revocation; a false-positive release citing only some detections or an old verdict | `scan-exception-approver` role only, granted by the platform owner and never to an agent or a tenant admin; named signatures only, per tenant and level, hash-pinned, expiring; append-only journal outside the database; restore suspends entries; unreadable journal honours none (D107) | EG74, EG71 | `SPECIFIED` |
| C18 | Rule tampering, an empty ruleset, or an engine switched off makes a file pass | Rules pinned by digest and verified at load; zero rules is an error; clean only when every engine returns OK (invariant 22, D108); only the owner merges a change that turns an engine off, removes, replaces or narrows a ruleset, or loosens a ClamAV setting; the paths are on the owner-only merge list; CI refuses such a change unless a naming ledger row is already on the base branch from an earlier pull request | EG75, EG24 | `SPECIFIED` |

### S. Spoofing and service identity

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| S1 | Forged or replayed token | Verify signature, expiry, and audience; short lifetime | EG12 | `SPECIFIED` |
| S2 | A failed service-token mint downgrades to the caller's token (the old service does this) | No fallback; fail closed and retryable (D16) | EG12 | `SPECIFIED` |
| S3 | A static shared key leaks or is compared in variable time | Constant-time compare, interim only, SOPS, rotation (D70) | D16 unit test; EG45 | `SPECIFIED` |
| S4 | East-west impersonation inside the cluster | Deny-first network policy and authenticated transport (D69); the mTLS mechanism is undecided | EG45 | `ACCEPTED` (expires before IS-7) |
| S5 | Signing-key endpoint poisoned or down | Pinned issuer, bounded key cache, fail closed | EG12 | `SPECIFIED` |
| S6 | An agent credential is stolen | Per-agent identity, short-lived tokens, no ambient credentials | EG45 | `SPECIFIED` |

### E. Tampering and repudiation

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| E1 | Custody or access record edited or deleted | Append-only and hash-chained (D52, D105) | D104 tamper test | `SPECIFIED` |
| E2 | Outbox row altered or an event forged | Same-transaction write, authenticated relay, schema validation (D14, D49) | EG10, EG31 | `SPECIFIED` |
| E3 | Replay causes duplicate effects | Idempotent consumers and deterministic workflow IDs (invariant 9) | EG30, EG32 | `SPECIFIED` |
| E4 | Label history rewritten | Append-only history (invariant 16) | EG64 | `SPECIFIED` |
| E5 | The service runs with the owner database role | Separate migration role; runtime role is non-owner | EG9 | `SPECIFIED` |
| E6 | An operator override leaves no trace | Overrides are custody records (D105) | EG66 | `SPECIFIED` |

### F. Resource exhaustion

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| F1 | Oversize body exhausts memory (the old service buffers the whole file) | Streaming with bounded buffers and ceilings (D19) | EG15 | `SPECIFIED` |
| F2 | Slow uploads or floods of small files | Timeouts, per-user concurrency, byte-rate limits (D23) | EG17 | `SPECIFIED` |
| F3 | Raw capacity exhausted | Global backpressure with 429 or 503 and Retry-After (D24) | EG17 | `SPECIFIED` |
| F4 | Scanner queue saturated or starved | Independent pools and backlog scaling (D37, D67) | EG43 | `SPECIFIED` |
| F5 | Parser CPU bombs | Limits in D33 | EG22 | `SPECIFIED` |
| F6 | Abandoned sessions or batches hold quota | Expiry workflows (D61) | EG39 | `SPECIFIED` |
| F7 | Dead-letter or event flood | Bounded DLQ and alerts (D50, D66) | EG32, EG42 | `SPECIFIED` |
| F8 | Expensive access checks through large eyes-only lists | List capped at 50, indexed join (D99); cost test (D73) | EG43 | `SPECIFIED` |
| F9 | A Redis loss resets rate limits | A database ceiling backs Redis (plan Section 8.5) | EG17 | `SPECIFIED` |
| F10 | Orphan raw objects accumulate | Reconciler and retention (D25, D26) | EG18 | `SPECIFIED` |

### G. Information disclosure

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| G1 | Secrets, PII, or content in logs, metrics, traces, or errors | Redaction and telemetry review (invariant 12, D17) | EG13 | `SPECIFIED` |
| G2 | The tenant as a metric label (the old service does this) discloses tenants and inflates cardinality | Review and replace in D17 | EG13 | `SPECIFIED` |
| G3 | Classified content sent to an external model service | Agent clearance cap, a model gateway, deny-first egress, and label propagation (design: `ingestion-model-egress-design.md`; invariant 20, D98, D103) | EG70, EG64 | `SPECIFIED` |
| G4 | Temporal histories or the web UI expose payloads | Payload encryption and visibility rules for Restricted and above (D103) | EG67 | `SPECIFIED` |
| G5 | Backups expose classified data | Per-level keys and encrypted backups (D70, D71) | EG46 | `SPECIFIED` |
| G6 | Quarantine bytes readable through ordinary paths | Separate credentials, deny by default (D38) | EG26 | `SPECIFIED` |
| G7 | Error messages leak internals | Sanitized RFC 7807 responses (D17) | EG13 | `SPECIFIED` |
| G8 | Evidence files carry secrets or content | Residue scan before closure (Phase IS-8) | EG58 | `SPECIFIED` |
| G9 | Status or usage events leak names, owners, existence or size | Fixed field lists, level partitioning of status events, usage rounding, a 5-document floor, and Restricted and Executive Only left out of usage totals (D109); the remaining hint at the floor is accepted by ledger row O136 | EG76, EG67 | `SPECIFIED` |

### H. Recovery and rollback

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| H1 | A restore overlaps a volume restore with point-in-time recovery | One restore mechanism per dataset (repository rule) | EG46 | `SPECIFIED` |
| H2 | A restore resurrects erased or expired data | Erasure and retention are re-applied after a restore; tombstones survive | EG71 | `SPECIFIED` |
| H3 | Raw bytes restored without database rows, or the reverse | Reconciler matches identity and checksum (D25) | EG18, EG46 | `SPECIFIED` |
| H4 | Replay duplicates effects | Idempotent effects | EG32, EG57 | `SPECIFIED` |
| H5 | Rollback widens access or lowers labels | Rollback never lowers a label; the old version enforces labels or admission stays off (plan Section 14) | EG53 | `SPECIFIED` |
| H6 | Mixed versions disagree on labels | Expand and contract migrations; compatibility tests | EG53 | `SPECIFIED` |
| H7 | Key loss makes data unreadable | Key backup and loss procedure (D70) | EG46 | `SPECIFIED` |
| H8 | A legal hold is bypassed by a purge or a restore | A hold suspends deletion and survives restores (D6) | EG71 | `SPECIFIED` |

### I. Supply chain and ported code

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| I1 | Ported code carries the old behaviors: session-wide tenant, token fallback, metadata-only rescan, full buffering | D2 rejects or adapts each; a test per behavior | EG9, EG12, EG25, EG15 | `SPECIFIED` |
| I2 | Dependencies with unknown licenses or known vulnerabilities | License audit before import (D3); pinned versions | Import precondition | `SPECIFIED` |
| I3 | A vendored third-party bundle | Rejected in D3 | None | `SPECIFIED` |
| I4 | Unpinned images | Digest pinning (D79) | EG56 | `SPECIFIED` |
| I5 | Old-platform module paths or provider strings arrive with the code | Rewrite; the provider-drift lint is a required check | CI | `SPECIFIED` |

### J. Operator and agent

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| J1 | One human holds every role | Downgrades prohibited; Executive Only not admittable; alerts and a tamper-evident log | EG64, EG66 | `ACCEPTED` (expires before any real Confidential-or-above admission) |
| J2 | An agent acts beyond its task or leaks content | Agents are advisors with their own identity and clearance; no classified content to external models; reviews kept as evidence | EG64, EG67 | `SPECIFIED` |
| J3 | Break-glass at Restricted has one approver | Alert, maximum duration, tamper-evident log | EG66 | `ACCEPTED` (same expiry as J1) |

### K. Downstream enforcement

| ID | Threat | Control | Test | Status |
| --- | --- | --- | --- | --- |
| K1 | File Manager, search, embeddings, or workflows do not enforce labels | No dispatch of Restricted or above until enforcement is proven (D103) | EG67 | `SPECIFIED` |
| K2 | `AVAILABLE` is inferred without a completion event | Only the completion event sets it (plan Section 8.2, D1) | EG68 | `SPECIFIED` |

## Rejected as out of scope

| ID | Threat | Reason |
| --- | --- | --- |
| X1 | Compromise of the hypervisor, a node, or physical access to the provider | Platform-level threat covered by the cluster gates, not by this service |
| X2 | Compromise of the provider account or DNS | Platform-level threat covered elsewhere |
| X3 | Network-layer volumetric denial of service | Handled at the ingress and provider edge; this model covers application-level exhaustion |
| X4 | Social engineering of the operator | Not defendable in software; covered by the second-approver rule once a second human exists |
| X5 | CPU or microarchitectural side channels | Not defendable at this layer |

## Coverage against EG3

| EG3 topic | Threats |
| --- | --- |
| Tenant escape | A1 to A10 |
| Malware | C7 to C13, C17, C18 |
| Archive bombs | C4 to C6, F5 |
| Polyglots | C2, C14 |
| Spoofing | S1 to S6, B1, B2 |
| Exhaustion | F1 to F10, A9 |
| Access-control abuse | B1 to B14, K1 |
| Recovery | H1 to H8 |

## Counts

90 threats in the register: 86 `SPECIFIED`, 4 `ACCEPTED`, 0 `OPEN`. IDs C16 and C19 are reserved for the retro-rescan plan. 5 further threats are `REJECTED` as out of scope (X1 to X5).

## Accepted risks

| Risk | Owner | Expiry |
| --- | --- | --- |
| B14: department ID visible in events | Daniel Gessel | 2027-04-02 (proposed, six months) |
| S4: mTLS mechanism undecided | Daniel Gessel | Before Phase IS-7 |
| J1, J3: sole operator | Daniel Gessel | Before any real Confidential-or-above admission |
| RA-1: no retro rescan (outside the register; plan v0.15, ledger row O137) | Daniel Gessel | First of 2027-01-31, IS-8 or real-tenant admission, or the retro-rescan plan Verified |

## Open items

- This model needed the owner's approval; it was approved on 2026-10-02 and
  again for the v0.15 amendment on 2026-10-26 (see Status). EG3 passes only when
  every threat is controlled or explicitly rejected and the review is approved.
- C10 and G3 have designs (`ingestion-scanner-sandbox-design.md`,
  `ingestion-model-egress-design.md`), approved on 2026-10-03.
- The workload identity mechanism (S4) is undecided.
- A private or contracted model option for classified content (G3) is undecided.
- No threat here has been tested. Each moves to `VERIFIED` only through its gate.

## Review history

- 2026-10-02: advisory LLM review by a fresh-context general-purpose subagent
  (Sonnet 5.5), kept as evidence and not an approval. It reported 15 findings
  against D1, D4, D7, and D8. Daniel Gessel approved the recommended fixes the
  same day. This revision applies them. The document stayed `PROPOSED` until
  Daniel Gessel approved it on 2026-10-02 (see Status).
- 2026-10-25: v0.15 build step adds A10, C17, C18 and G9 and extends C15, as
  approved in plan v0.15 (pull request 752). It went back to `PROPOSED` until the
  owner approved this amendment on 2026-10-26 (see Status).
