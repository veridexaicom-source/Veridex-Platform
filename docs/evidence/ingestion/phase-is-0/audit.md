# Phase IS-0 Audit (EG8)

| Field | Value |
| --- | --- |
| Plan | Enterprise Ingestion Service plan, revision v0.13 |
| Gates | EG1 to EG8 and EG63 |
| Proof class | static |
| Tested commit | `82bd653daeb8a778dd5442526b5808d8cca42e57` (head of `main` at the audit), plus the fixes in the change that adds this file |
| Target identity | repository documents and schemas; no cluster or image |
| UTC window | 2026-10-03 14:17 UTC |
| Command | `python scripts/audit-ingestion-phase-is0.py` |
| Result | **PASS**, with the accepted deferrals below |
| Authorized by | Daniel Gessel (`gesseld`), reply "treat EG63 as passed with the key mechanism deferred", 2026-10-03 |

## Result per gate

| Gate | Assertion | Evidence | Result |
| --- | --- | --- | --- |
| EG1 | The reuse inventory pins a retrievable commit and classifies every imported behavior | `docs/evidence/ingestion/reuse-matrix.md`, `source-provenance.md`; pinned commit confirmed retrievable with `git ls-remote`; 74 of 74 files classified | Pass |
| EG2 | Architecture resolves ownership, state transitions, the raw and trusted boundary, relay ownership, and rescan semantics | `docs/architecture/ingestion-service-architecture.md` (D1), approved 2026-10-02; per-service relay approved; no `UNKNOWN` left in D1 | Pass (judgment 1) |
| EG3 | Threat model covers the required topics, with every threat controlled or rejected | `docs/security/ingestion-threat-model.md` (D4): 86 threats, 82 `SPECIFIED`, 4 `ACCEPTED` with owners and expiries, 0 `OPEN`, 5 rejected; C10 and G3 designs approved 2026-10-03 | Pass |
| EG4 | Contracts validate and breaking changes are rejected | `schemas/ingestion/` (7 schemas) and `tests/test_ingestion_classification_schemas.py`: 68 tests pass, including the v1 compatibility guard and the old-level-name rejection | Pass |
| EG5 | SLO, capacity, and retention values have accountable approval as provisional values | `docs/architecture/ingestion-service-slos.md` (D6): SLO targets, retention, capacity numbers, and state-age thresholds each confirmed by Daniel Gessel | Pass |
| EG6 | The failure matrix covers every external-call and transaction boundary | `docs/testing/ingestion-failure-matrix.md` (D7), approved 2026-10-02: 22 boundaries each with at least one of 58 rows, every row with an owner | Pass |
| EG7 | Migration and rollback design preserves admitted bytes and identities | `docs/architecture/ingestion-migration.md` (D8), approved 2026-10-02: rollback-by-layer and data-preserved tables, mixed-version rules, O1 to O3 resolved | Pass (design review) |
| EG63 | The access model is approved: levels, eyes-only rules, fail-closed default, approver rules, and clearance source | `docs/architecture/ingestion-access-model.md` decisions 1 to 21; `ingestion-access-control-mapping.md` with 28 NIST and 18 ISO IDs verified; D97 and D98 schemas validate | Pass with one deferral |
| EG8 | The phase reaches its required maturity with no capability claimed beyond it | Plan maturity matrix: architecture and contracts record Specified, Coded, and Verified for the contract schemas only; every other row claims nothing past Specified | Pass |

## Audit output

```text
EG1: PASS
EG2: PASS
EG3: PASS
EG4: PASS
EG5: PASS
EG6: PASS
EG7: PASS
EG63: PASS
EG8: PASS
Phase IS-0 audit: PASS
```

The first run on `main` failed EG8. The matrix row for architecture and contracts
still showed Coded and Verified as "No" although the schemas and their tests exist.
It also found two stale status lines, in the access model and the control mapping.
All three were fixed in the same change, and the rerun passed. Eight deliberate
breakages of the documents (an unapproved status, an `OPEN` threat, a matrix row
claiming Running or Verified, a missing decision, a boundary with no failure row,
an unresolved open decision, and a lost inventory row) were each caught.

## Accepted deferrals

| Deferral | Owner | Due |
| --- | --- | --- |
| Per-level key mechanism (D101) | Daniel Gessel | Before Phase IS-2 |
| Workload mTLS mechanism | Daniel Gessel | Before Phase IS-7 |
| Retention confirmed by counsel | Daniel Gessel | Before any real Confidential-or-above admission |
| Sole-operator exception: reviewer #2 onboarding | Daniel Gessel | Before any real Confidential-or-above admission |
| Executive Only not admittable | Daniel Gessel | Until the onboarding conditions, counsel, D101, and D103 are met |
| Source authorship confirmation and dependency license audit | Daniel Gessel | Before any code is imported |

## Judgments to review

1. **EG2 and the key mechanism.** EG2 allows only the mTLS mechanism as a deferral.
   I judged the key mechanism outside EG2's five topics (ownership, state
   transitions, the raw and trusted boundary, relay ownership, rescan semantics), so
   it does not make EG2 fail. The owner's instruction named only EG63.
2. **EG63 and independence.** The compliance reviewer slot is named, but both slots
   trace to the one human who holds every role until reviewer #2 is onboarded.

## What this audit does not show

- It checks that the evidence the gates name exists and says what the plan requires.
  It does not judge whether a design is sound. That is the approver's job.
- Every approval is by one human. An advisory LLM review of D1, D4, D7, and D8 is kept
  as evidence in those documents and is not an approval.
- No control has run and no code or manifest exists. The schemas are unit-tested only.
  Nothing here is Declared, Reconciled, or Running.

## Entry conditions for Phase IS-1

| Condition | Status |
| --- | --- |
| IS-0 Verified | Met by this audit |
| A production-equivalent PostgreSQL test role is available | Partly met; checked 2026-10-03 in `phase-is-1/entry-conditions.md` |
| The Auth Service and its identity contract are Verified (plan Section 2) | **Not met**; checked 2026-10-03 in `phase-is-1/entry-conditions.md` |
| D3 import preconditions: authorship confirmed, dependency licenses audited, module path rewritten, provider strings removed | Open |
| No real tenant content before Phase IS-8 closes | In force |

## Provenance

The documents were merged by pull requests #352, #355, #359, #362, #364, #366,
#369, #371, #375, #377, #378, and #381 on 2026-10-02 and 2026-10-03.
