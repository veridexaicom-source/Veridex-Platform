# GitHub Actions Cost Governance Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `ACTIVE` |
| Owner | Repository owner |
| Created | 2026-10-03 |
| Last revised | 2026-10-03 |
| Target | `veridexaicom-source/Veridex-Platform` GitHub repository |
| Governing decisions | PR #386; `docs/architecture/github-actions-cost-governance.md` |
| Supersedes | None |

## 1. Objective

Reduce avoidable GitHub Actions runner consumption through draft-first pull requests, record authoritative complete-month Actions cost, compare it objectively with an October 2026 baseline, and require review for material increases.

## 2. Preconditions and Dependencies

- PR #386 draft suppression is merged and its retained evidence remains valid.
- GitHub enhanced billing usage API is enabled for the organization.
- A billing administrator provisions `ORG_BILLING_READ_TOKEN` with organization Administration read permission.
- October 2026 must close before the baseline can be observed as a complete month.

## 3. Scope

### 3.1 In Scope

- Draft-first operating policy, monthly billing collection, deterministic comparison, retained report artifacts/issues, and first-month review.

### 3.2 Out of Scope

- Self-hosted runners, changes to product CI tests, other repositories, and allocation of shared organization charges that lack repository identity.

### 3.3 Prohibited Shortcuts

- Do not infer savings from skipped-job counts, estimates, incomplete months, or net invoice cost alone.
- Do not interpret an absent Actions row or failed API request as zero cost.
- Do not claim Reconciled, Running, or live Verified status from repository files or local tests.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Draft-first pull request | PR author | Pull request iteration | Draft status, proposed revision | Suppressed expensive CI until ready | Author correction | `MODIFIED` |
| Monthly cost report | Repository owner | Day 2 schedule/manual dispatch | Billing API, baseline configuration | JSON/Markdown report, issue, artifact | Failed workflow/manual remediation | `NEW` |
| Monthly review | Repository owner | Material increase or first comparison month | Cost report and workflow history | Explanation and corrective decision | Monthly issue | `NEW` |

## 5. Invariants

1. The baseline and comparison are complete UTC calendar months from the same API, organization, repository filter, and product filter.
2. Gross and net amounts are both retained; discounts never substitute for consumption measurement.
3. Missing or malformed billing evidence fails closed.
4. Billing credentials never enter reports, logs, issues, or artifacts.
5. A final ready pull-request revision passes required checks before merge.

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Cost governance architecture | contract | Repository owner | `docs/architecture/github-actions-cost-governance.md` | None |
| D2 | Cost review runbook | runbook | Repository owner | `docs/runbooks/github-actions-cost-review.md` | D1 |
| D3 | Versioned baseline parameters | contract | Repository owner | `.github/actions-cost-baseline.json` | D1 |
| D4 | Billing comparison program | code | Repository owner | `scripts/github-actions-cost-report.py` | D3 |
| D5 | Comparator failure and functional tests | test | Repository owner | `tests/test_github_actions_cost_report.py` | D4 |
| D6 | Scheduled monthly reporter | manifest | Repository owner | `.github/workflows/github-actions-cost-report.yml` | D3, D4 |
| D7 | Local validation record | evidence | Repository owner | `docs/evidence/github-actions-cost-governance/local-validation-2026-10-03.md` | D1-D6 |

## 7. Capability Maturity

Definitions, identical to the repository planning standard:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

The architecture defines accounting boundaries, complete-month semantics, thresholds, security, failure behavior, evidence, and acceptance criteria.

### 7.2 Coded

The workflow, baseline configuration, comparator, and functional/failure tests are substantive source. Local execution can establish only repository-level behavior.

### 7.3 Declared

Not applicable: this capability is declared as a GitHub Actions workflow, not a Kubernetes GitOps resource, and has no parent Argo CD application.

### 7.4 Reconciled

Not applicable: no Argo CD `Application` participates in GitHub billing reporting.

### 7.5 Running

The GitHub-native equivalent is a successful scheduled or manually dispatched workflow using the billing secret. It is not established until the workflow is on the default branch and a complete-month run succeeds. Kubernetes workloads and ready EndpointSlices are not applicable.

### 7.6 Verified

Local unit and failure tests verify the comparator. Live verification additionally requires retained API responses, derived reports, artifact, and issue tied to a successful workflow run. The October baseline and November comparison remain pending their respective month closures.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Draft-first CI control | Yes | Yes | N/A | N/A | Yes | Yes | `Verified` | PR #386 retained workflow evidence; GitOps states N/A because this is GitHub-native |
| Monthly cost recording and comparison | Yes | Yes | N/A | N/A | No | No | `Verified` | D7 locally; live baseline and comparison pending; GitOps states N/A because this is GitHub-native |
| First-full-month review | Yes | Yes | N/A | N/A | No | No | `Verified` | Runbook and issue automation coded; execution pending November 2026 close |

The states are cumulative within the applicable GitHub-native lifecycle. N/A does not advance maturity; it records that Kubernetes GitOps states do not exist for this control-plane capability.

## 8. Technical Detail

### 8.1 Architecture and Ownership

DOCUMENTED: GitHub's organization billing API is authoritative. The repository owner owns configuration and review; the organization billing administrator owns credential provisioning. Estimates were rejected because they cannot objectively prove invoiced or gross usage.

### 8.2 State and Data Model

DOCUMENTED: Raw monthly API JSON is transformed into repository-filtered Actions totals and per-SKU aggregates. Baseline parameters are versioned; raw and derived artifacts retain for 90 days; issues are durable review records.

### 8.3 API and Event Contracts

DOCUMENTED: The input contract is GitHub `usageItems`; product must be `Actions` and repository must match when identified. Numeric quantity, gross, discount, and net fields are validated. The report schema is version 1.

### 8.4 Transactions, Idempotency, and Ordering

DOCUMENTED: Period plus baseline forms the report identity. Re-runs comment on the exact-title issue instead of creating duplicates. Complete months prevent ordering changes from partial ingestion.

### 8.5 Runtime and Capacity Model

ASSUMED: One five-minute `ubuntu-slim` job monthly is negligible compared with CI usage. API payload and report size are bounded by one organization's monthly usage rows. Live duration will be measured by EG3.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Missing/expired billing token | Failed workflow log | Non-zero | Billing administrator | Rotate/provision then rerun same period | Every occurrence |
| API/schema/no-row failure | Raw response when available and failed log | Non-zero | Repository owner | Diagnose scope/schema and rerun | Every occurrence |
| Material gross increase | Report, artifact, monthly issue | Successful report with review required | Repository owner | Explain and remediate in issue | >10% and >USD 5 |
| Issue publication failure | Report remains in job workspace/log | Non-zero | Repository owner | Fix permissions and rerun | Every occurrence |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Monthly report completion | One successful run by day 3 UTC | Actions workflow conclusion | Failed scheduled run | Workflow history |
| Gross cost variance | Review when >10% and >USD 5 | Derived report | Monthly issue flag | Monthly issue |
| Evidence retention | Four artifact files per successful run | Artifact manifest | Upload step failure | Workflow run summary |

## 11. Security and Privacy

- Authentication and authorization: fine-grained organization Administration read token; repository token limited to contents read and issues write.
- Tenant isolation: organization and repository are fixed in reviewed configuration and filtered in code.
- Network/workload identity: GitHub-hosted runner to GitHub API over TLS; Kubernetes workload identity is not applicable.
- Secrets/encryption: Actions secret masking and storage; token is never persisted in artifacts.
- Data/PII: billing metadata only; no tenant documents or user content; artifacts retain 90 days.
- Abuse controls: monthly schedule, five-minute timeout, one concurrency group.
- Audit/custody: workflow logs, raw response artifacts, derived JSON, and durable issue record.

## 12. Migration and Compatibility

- Current-to-target transition: merge workflow, provision secret, capture October baseline, then run November comparison.
- Database evolution: Not applicable; no database.
- Mixed-version behavior: reports carry schema version; historical reports remain immutable.
- API/event compatibility: fail closed on missing required list/rows or nonnumeric values.
- Backfill and reconciliation: manually dispatch any complete missed period.
- Cutover and point of no return: no irreversible cutover; disable schedule or revert files.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | Comparator handles thresholds, filtering, zero baseline, invalid period, and absent rows | `python -m pytest tests/test_github_actions_cost_report.py -q` | unit | All tests pass | D4, D5, D7 |
| EG2 | Workflow and plan are syntactically and structurally valid | YAML parse; plan template/integrity linters | static | All checks pass | D1-D3, D6, D7 |
| EG3 | October baseline is recorded from authoritative billing | Manual workflow dispatch for `2026-10` after month close | live_runtime | Successful run, zero self-variance, issue and artifact retained | D3, D4, D6; pending workflow run |
| EG4 | First comparison objectively establishes change from baseline | Scheduled/manual report for `2026-11` after month close | live_runtime | Gross/net/quantity/SKU comparison retained and reviewed | D2-D4, D6; pending monthly issue |

All mandatory Exit Gates must pass before closure. EG1-EG2 establish Coded behavior only; EG3-EG4 establish Running and live Verified status.

## 14. Rollback

### 14.1 Triggers and Authority

Repository owner may revert on incorrect accounting, excessive permissions, API incompatibility, or unreliable evidence.

### 14.2 Application and GitOps Reversal

Revert the workflow and supporting files through a pull request. Argo CD reversal is not applicable.

### 14.3 Database and Data Handling

No database exists. Preserve prior issues and artifacts; correct errors with a new report/comment rather than rewriting evidence.

### 14.4 Event, Workflow, and Object Handling

Cancel an in-flight workflow, revoke the billing token if compromised, and manually rerun the same complete period after repair.

### 14.5 Rollback Verification

Confirm the schedule is absent/disabled, the token is revoked if required, and historical evidence remains readable.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Current CLI credential cannot access organization billing API | High | Dedicated least-privilege secret required; fail closed | Billing administrator | 2026-11-02 | EG3 |
| October is not yet a complete month | Medium | Do not use partial data; wait for closure | Repository owner | 2026-11-02 | EG3 |
| Ninety-day raw artifact retention | Low | Durable derived result in monthly issue | Repository owner | Review 2027-01-02 | Post-EG4 review |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/github-actions-cost-governance/local-validation-2026-10-03.md` | D1-D7, EG1-EG2 | unit/static | Recorded in evidence | N/A | Local repository | 2026-10-03 | `PARTIAL` |
| October baseline workflow run | EG3 | live_runtime | Pending | N/A | `veridexaicom-source/Veridex-Platform` | After 2026-10-31 | `PARTIAL` |
| November comparison workflow run | EG4 | live_runtime | Pending | N/A | `veridexaicom-source/Veridex-Platform` | After 2026-11-30 | `PARTIAL` |

Evidence contains no secrets or tenant data. The local record cannot establish live billing access, scheduled execution, or realized savings.

# Phase IS-1 — GitHub Actions Cost Governance

## 1. Objective

Implement and prove draft-first operation, authoritative monthly recording, baseline comparison, and the first-full-month review.

## 2. Preconditions and Dependencies

PR #386 is merged; D1-D7 are reviewable; a billing administrator is available for EG3.

## 3. Scope

In: D1-D7. Out: self-hosted runners and other repositories. Prohibited: inferred savings, partial-month comparisons, or treating missing evidence as zero.

## 4. Processes Activated

Draft-first pull requests, monthly billing reporting, and monthly cost review.

## 5. Invariants

All plan-wide invariants remain true through failure, retry, rerun, and rollback.

## 6. Deliverables

D1-D7.

## 7. Capability Maturity

EG1-EG2 establish Coded; EG3 establishes the GitHub-native Running equivalent; EG4 establishes live Verified.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Implement the reviewed configuration, comparator, workflow, tests, documentation, and evidence exactly as D1-D7 define.

## 9. Failure Model

Exercise threshold, invalid-period, filtering, missing-row, missing-secret, and API-failure behavior; all ambiguous billing states fail closed.

## 10. Observability and SLOs

Use workflow conclusions, job summaries, artifacts, and monthly issues defined in plan-wide Section 10.

## 11. Security and Privacy

Apply least privilege, secret masking, fixed organization/repository scope, and evidence-residue restrictions from plan-wide Section 11.

## 12. Migration and Compatibility

Merge, provision the secret, capture October after closure, and compare November after closure; backfill missed complete months manually.

## 13. Exit Gates

EG1-EG4.

## 14. Rollback

Revert the workflow and supporting files, revoke the credential when required, and retain historical evidence.

## 15. Residual Risks and Deferred Work

The billing credential and closed-month evidence remain external dependencies until EG3-EG4 pass.

## 16. Evidence Manifest

D7 records EG1-EG2. The October and November workflow runs and issues will record EG3-EG4 without secrets or tenant data.

