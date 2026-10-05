# O17 remediation tracker

Decision: gate ledger row **O17** (2026-09-28). Owner: `platform-data`
unless stated. Items 1-20 are the namespace and platform remediation; items
21-38 are the tenant-isolation, audit and observability addendum.

An item closes only when the **deployed cluster** passes its check, not when
the repository does (item 20, item 38).

## Status scale

| Status | Meaning |
|---|---|
| Specified | present in the architecture |
| Coded | substantive source exists |
| Declared | GitOps manifests exist and are reachable from a parent Application |
| Reconciled | an Argo CD Application for it exists in the cluster |
| Running | desired workloads are available; Services have ready EndpointSlices |
| Verified | the item's functional and failure tests pass, with retained evidence |

## Items 1-20

| # | Item | Status | Where | Next step |
|---|---|---|---|---|
| 1 | Record decision: `veridex-object` permanent, MinIO stays | Coded | ledger O17 | owner confirms the 2026-10-31 target |
| 2 | Capture live state vs Git | Verified | `docs/evidence/veridex-object/2026-09-28-baseline.md` | repeat at item 20 |
| 3 | Dedicated ServiceAccounts `minio`, `minio-bucket-policy` | Coded | `object-storage/07-serviceaccounts.yaml` | merge PR A |
| 4 | No API tokens; RBAC only if needed | Coded | pod + SA `automountServiceAccountToken: false`; empty Gate 34 Role pair | merge PR A; neither workload needs the API |
| 5 | Harden pod specs | Coded | already compliant; heal-audit Job hardened | merge PR A |
| 6 | Pod Security `restricted` enforce/audit/warn | Coded | namespace labels, v1.36, no exception | merge PR A |
| 7 | LimitRange + ResourceQuota | Coded | `object-safeguards/00-baseline.yaml`; rollover and all-at-once restart tested (isolated) | merge PR A |
| 8 | MinIO network policies | Coded (declared, not enforced) | `network-policy/declared/veridex-object/` | owner captures flows (test plan step 1) |
| 9 | Test and enforce | Specified | `docs/data-plane/minio-network-policy-test-plan.md` | PR B after flow capture; needs owner go-ahead (§12) |
| 10 | Credentials: no root use, scoped users, rotate | Not started | root credentials are used by the CronJob and heal-audit Job (VERIFIED in Git) | PR C: scoped `mc` admin user for the reconciler, then rotate root |
| 11 | Close Gate 33 before 2026-10-31 | Verified (Gate 33 closed 2026-09-28; O10 ended) | `docs/evidence/gates/gate-33/closure.md`; ledger row 33 | enforce the declared Wave 6 policies one namespace at a time, each authorized; fix `20-temporal.yaml` first |
| 12 | Protect `monitoring`; vmsingle `-deleteAuthKey` | Not started | `monitoring` has no network policies (VERIFIED live, 2026-09-28) | PR E |
| 13 | Gate 34 RBAC guard for secret access, all four RBAC kinds | Not started | today's guard covers Role wildcards and RoleBinding roleRef/subjects only | PR F |
| 14 | Rewrite CLAUDE.md §13; duplicate-ownership CI | Not started | | PR G (CLAUDE.md edit needs owner approval) |
| 15 | Planned namespaces out of AppProject destinations; review `kube-system` | Not started | `lint-namespace-contract.py` currently *requires* every mapped namespace as a destination, so the lint changes too | PR G |
| 16 | Align promotion runbook | Not started | | PR G |
| 17 | Document the real repo layout for Gate 34 | Not started | | PR G |
| 18 | Correct stale architecture docs | Not started | | PR G |
| 19 | CI: safeguard disposition for every active namespace | Partly coded | MinIO identity in `verify-minio-topology.py`; admission test `scripts/test-object-safeguards-admission.py` | PR H: one generic lint for all active namespaces |
| 20 | Final exit verification on the deployed cluster | Not started | | after PRs A-H |

## Items 21-38 (addendum)

Not started. Most of this is Gate 15 application work. Known starting
points (from the ledger, `DOCUMENTED`, not re-checked here):

- **O16:** auth-service RLS is not effective in production configuration —
  tenant context is never set, the service connects as table owner, and
  `admin_bypass` policies admit every row. Items 23-25 start here.
- **MinIO audit** already ships every S3 request to Fluent Bit and Loki
  (`MINIO_AUDIT_WEBHOOK_*`, VERIFIED in `04-statefulset.yaml`). Item 29
  builds on it; item 30 (immutable storage for it) is open.
- **No application uses MinIO yet**, so item 26 (per-tenant buckets or
  prefixes, scoped credentials) can be designed before data exists.

**Auth-service portion of items 23 to 25 (2026-10-05, agent, from the unit 51
status file; `DOCUMENTED`, not re-checked against the cluster here):** RLS is
enforced for auth-service by migration 036 with `set_config` per transaction, and
the adversarial tests run in CI as the runtime role and live (cross-tenant T6a
and T6b, 13 of 13 on 2026-10-05). The rows below stay `Not started` because
they cover every service, and an item closes only when the deployed cluster passes
its check for all of them (item 20, item 38).

| # | Item | Status |
|---|---|---|
| 21 | Tenant-isolation contract (`tenant_id` origin, propagation, deny rules) | Not started |
| 22 | Inventory of tenant-owned data, one isolation mechanism each | Not started |
| 23 | PostgreSQL RLS: non-null `tenant_id`, ENABLE + FORCE, four policies, no owner/BYPASSRLS | Not started (see O16) |
| 24 | Tenant context from verified claims, `SET LOCAL`, fail closed | Not started (see O16) |
| 25 | Adversarial RLS tests in CI against real policies | Not started |
| 26 | Tenant isolation in MinIO | Not started |
| 27 | Tenant context through NATS, Temporal and workers | Not started |
| 28 | Unified audit-event standard | Not started |
| 29 | Database and object-storage auditing | Partly running (MinIO S3 audit) |
| 30 | Protected, immutable audit trail with gap alerts | Not started |
| 31 | End-to-end tracing | Not started |
| 32 | Platform and application health monitoring | Partly running (Gate 11, 24 alerts) |
| 33 | Database isolation and health monitoring | Not started |
| 34 | MinIO and Longhorn monitoring | Partly running (Gate 24 MinIO capacity/quorum) |
| 35 | SLOs; owned, runbooked alerts | Not started |
| 36 | Security and isolation dashboards | Not started |
| 37 | Backups that keep isolation; tenant-scoped restore tests | Not started |
| 38 | Tenant-isolation and observability exit gates | Not started |
