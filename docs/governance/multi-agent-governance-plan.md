# Multi-Agent Repository Governance Implementation Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `ACTIVE` |
| Owner | Platform Engineering |
| Created | 2026-10-07 |
| Last revised | 2026-10-07 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` |
| Supersedes | None |

## 1. Objective

Make the repository the durable coordination and enforcement layer for human
and AI-assisted development, with tool-neutral planning and review roles,
reviewable collaboration contracts, evidence-backed maturity claims,
least-privilege automation, and opt-in autonomous review/build integrations.

## 2. Preconditions and Dependencies

- Repository administration access for branch protection and GitHub App setup.
- Existing CI and planning-lint work is reviewed without absorbing unrelated
  working-tree changes.
- Autonomous integrations remain disabled until their GitHub App installation,
  secrets, permissions, and repository variables are explicitly configured.

## 3. Scope

### 3.1 In Scope

- Repository agent-policy baseline and tool entry points.
- Issue forms, pull-request contract, CODEOWNERS, and review guidance.
- CI validation for pull-request metadata and high maturity claims.
- Workflow permission review, immutable Action pins, and branch protection.
- Guarded Claude and Codex integration documentation/configuration that does
  not expose secrets or silently grant write access.

### 3.2 Out of Scope

- Purchasing API access or creating vendor credentials.
- Claiming an external GitHub App is installed without live verification.
- Changing application, infrastructure, or production-cluster behavior.

### 3.3 Prohibited Shortcuts

- Do not commit unrelated dirty-worktree changes with the governance baseline.
- Do not infer GitHub settings from repository files.
- Do not treat repository evidence as proof of Reconciled, Running, or live
  Verified state.
- Do not run untrusted pull-request code with write tokens or vendor secrets.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Plan authoring | planning agent or human | Material capability request | Repository policy and current state | Canonical plan | Human clarification or lint failure | `MODIFIED` |
| Independent review | review agent or human | Pull request ready | Plan, diff, tests, evidence | Review verdict and findings | Requested changes | `MODIFIED` |
| PR governance validation | GitHub Actions | Pull-request event | PR body and changed evidence | Required check | Pull-request author | `NEW` |
| Protected merge | GitHub | Merge attempt | Reviews and required checks | Merge or rejection | Repository administrator | `MODIFIED` |
| Autonomous assistance | GitHub App/workflow | Explicit mention or review event | Scoped token and repository context | Proposed change or review | Human review | `NEW` |

## 5. Invariants

1. Repository policy is tool-neutral; roles are not permanently assigned to a
   model or vendor.
2. No agent approves its own substantive change.
3. High maturity claims require target-bound retained evidence.
4. Pull-request automation uses read-only permissions unless a separately
   reviewed job requires a narrower write permission.
5. Third-party Actions are pinned to immutable commits.
6. Autonomous integrations are opt-in, least-privilege, and human-reviewed.
7. Existing historical evidence is not reformatted to adopt new policy.

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Reviewed governance baseline and validation suite | policy/test | Platform | `AGENTS.md`, `docs/plan-and-phase-standard.md`, compatibility pointers, `scripts/`, `tests/`, CI | None |
| D2 | Tool-neutral instruction discovery and role adapters | policy/docs | Platform | `CLAUDE.md`, `docs/governance/agent-entry-points.md` | D1 |
| D3 | Issue, PR, ownership, artifact-authority, and review contracts | policy/templates | Platform | `.github/`, `docs/governance/` | D1-D2 |
| D4 | Evidence-backed maturity-claim PR validator and tests | code/test | Platform | `scripts/lint-pr-governance.py`, tests, CI | D3 |
| D5 | Pinned least-privilege workflows and protected-main configuration | workflow/live config | Repository administrators | `.github/workflows/`, GitHub branch protection | D3-D4 |
| D6 | Guarded autonomous-agent integration and activation runbook | workflow/runbook | Repository administrators | `.github/workflows/`, `docs/governance/` | D5 |

## 7. Capability Maturity

Every material capability is evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan and the repository policies specify the governance capabilities.

### 7.2 Coded

Repository templates, validators, tests, and workflows constitute substantive
source for repository governance.

### 7.3 Declared

`N/A`: these GitHub governance capabilities are not Kubernetes workloads and
have no Argo CD parent application.

### 7.4 Reconciled

`N/A`: GitHub branch protection and Apps are verified through the GitHub API,
not Argo CD. Repository files alone do not prove their live configuration.

### 7.5 Running

`N/A`: these capabilities do not expose Kubernetes Services or EndpointSlices.
GitHub workflow runs and settings are the applicable runtime evidence.

### 7.6 Verified

Static and unit verification is retained in this plan and CI. Live GitHub
settings require API capture tied to repository identity and observation time.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Repository governance baseline | Yes | Partial | N/A | N/A | N/A | No | `Verified` | EG1 |
| Tool-neutral entry points | Yes | No | N/A | N/A | N/A | No | `Verified` | EG2 |
| Collaboration contracts | Yes | No | N/A | N/A | N/A | No | `Verified` | EG3 |
| Maturity-claim enforcement | Yes | No | N/A | N/A | N/A | No | `Verified` | EG4 |
| Automation hardening | Yes | Partial | N/A | N/A | N/A | No | `Verified` | EG5 |
| Autonomous integrations | Yes | No | N/A | N/A | N/A | No | `Verified` | EG6 |

## 8. Technical Detail

### 8.1 Architecture and Ownership

`AGENTS.md` owns cross-tool policy. Thin tool adapters reference it. GitHub
templates define interaction contracts; CI validates machine-checkable parts;
GitHub settings enforce merge controls.

### 8.2 State and Data Model

PR metadata records scope, plan, role, verification, rollback, and maturity
claims. Evidence remains immutable or content-addressed under `docs/evidence/`.

### 8.3 API and Event Contracts

GitHub pull-request event payloads supply body and revision identity to the
validator. GitHub REST responses are the live source for branch settings.

### 8.4 Transactions, Idempotency, and Ordering

Repository changes precede live enforcement. Reapplying branch protection and
repository variables must converge on the same configuration.

### 8.5 Runtime and Capacity Model

Validation joins the existing fast CI job to avoid a separate billable runner.
Autonomous workflows use concurrency limits, timeouts, and explicit enablement.

Material claims in this plan are `DOCUMENTED` until the corresponding Exit Gate
records direct repository, test, workflow, or GitHub API evidence.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Agent misses repository instructions | Nonconforming PR | CI failure | PR author | Correct artifact and rerun | First failure |
| Unsupported maturity claim | PR remains unmergeable | Required-check failure | PR author/reviewer | Add valid evidence or lower claim | First failure |
| Workflow supply-chain change | Pinned revision remains | Dependency update blocked | Platform | Review and update SHA | Dependabot/update review |
| Agent integration lacks credential | Integration remains disabled | No agent run | Repository admin | Install/configure then enable | Activation attempt |
| Branch setting drifts | Repository files unchanged | Audit finding | Repository admin | Reapply desired protection | Scheduled/manual audit |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Governance validation | Required check passes before merge | GitHub check run | Branch protection rejection | GitHub Actions |
| Branch protection drift | Zero unauthorized drift | GitHub API comparison | Audit finding | Repository settings |
| Autonomous-agent activation | Zero runs while disabled | Workflow/App audit | Unexpected run | GitHub Actions/App audit |

## 11. Security and Privacy

- Pull-request jobs default to `contents: read` and do not expose vendor secrets
  to untrusted code.
- CODEOWNERS protects workflow and governance changes after merge.
- Apps receive the minimum repository permissions needed for their role.
- Evidence and workflow logs must not contain tokens, secrets, or tenant data.
- Activation requires human administration and an independent pull-request
  review.

## 12. Migration and Compatibility

- Add policies and validators before making their checks required.
- Existing historical plans remain unchanged.
- Existing pull requests may adopt the new template when rebased or updated;
  enforcement behavior is documented before activation.
- Branch-protection changes are reversible through a recorded prior-state API
  capture.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | Governance baseline is isolated and all plan tests pass | focused diff; `python -m pytest -q tests/test_lint_plan_template.py tests/test_lint_plan_integrity.py` | unit | No unrelated staged paths; all tests pass | D1 |
| EG2 | Supported tools resolve the same root policy and neutral roles | adapter inspection and link check | static | Every documented entry point references `AGENTS.md`; no role is vendor-exclusive | D2 |
| EG3 | Issue/PR/ownership/review contracts are complete and mutually consistent | template and CODEOWNERS review | static | Required scope, plan, test, evidence, rollback, and reviewer fields exist | D3 |
| EG4 | Unsupported high maturity claims fail and valid evidence-backed claims pass | adversarial unit tests | unit | Reconciled, Running, and Verified negative cases fail; valid cases pass | D4 |
| EG5 | Workflows are immutable-pinned/least-privilege and protected main requires independent review | workflow audit, tests, GitHub API capture | live_runtime | Pins resolve; permissions are minimal; protection reports required review/checks | D5 |
| EG6 | Agent automation cannot run before explicit activation and has a documented, reviewed enablement path | workflow/config inspection and GitHub API/App audit | live_runtime | Disabled by default; permissions documented; installed state reported accurately | D6 |

## 14. Rollback

### 14.1 Triggers and Authority

Repository administrators authorize rollback when governance blocks legitimate
work, exposes a permission risk, or causes persistent false positives.

### 14.2 Application and GitOps Reversal

Revert the governance commit through a reviewed pull request. No Argo CD
application is involved.

### 14.3 Database and Data Handling

Not applicable; this change creates no database or tenant-data migration.

### 14.4 Event, Workflow, and Object Handling

Cancel affected GitHub workflow runs and disable agent variables or Apps before
reverting workflow definitions.

### 14.5 Rollback Verification

Re-query branch protection and repository variables, then run the prior CI
baseline against the rollback commit.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Vendor credentials or Apps may be unavailable | Medium | Keep integrations disabled and document activation | Repository admin | Before EG6 | IS-0 |
| Existing open PRs may not contain new metadata | Low | Document migration and permit controlled rollout | Platform | Before EG5 | IS-0 |
| CODEOWNERS requires a valid GitHub owner | Medium | Verify owner through GitHub API before protection | Repository admin | Before EG5 | IS-0 |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| This plan and implementation verification record | D1-D6 / EG1-EG6 | static/unit/live_runtime as recorded | Pending | N/A | `veridexaicom-source/Veridex-Platform` | Pending | `PARTIAL` |

# Phase IS-0 — Repository Governance and Agent Enablement

## 1. Objective

Implement and verify D1-D6 in dependency order without changing platform
runtime behavior.

## 2. Preconditions and Dependencies

Repository write/admin access and an isolated governance diff.

## 3. Scope

In: D1-D6. Out: application features, production cluster changes, and vendor
credential purchase. Prohibited: enabling an agent before D5 closes.

## 4. Processes Activated

Plan authoring, independent review, PR validation, protected merge, and guarded
autonomous assistance as specified in plan-wide Section 4.

## 5. Invariants

All plan-wide invariants apply throughout implementation and rollback.

## 6. Deliverables

D1-D6.

## 7. Capability Maturity

Target: all six governance capabilities reach their applicable Verified state;
Kubernetes-only states are `N/A` for the reasons in plan-wide Section 7.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Implement in order: baseline, adapters, contracts, claim enforcement, workflow
hardening/live branch protection, then disabled-by-default agent integration.

## 9. Failure Model

Use the plan-wide failure model; a failed gate stops dependent work.

## 10. Observability and SLOs

Use GitHub checks, workflow logs, settings APIs, and retained local test output.

## 11. Security and Privacy

No vendor token is committed or exposed to pull-request code. Review and
workflow policy changes require independent ownership after activation.

## 12. Migration and Compatibility

Apply repository files first, then live protection, then optionally enable Apps.

## 13. Exit Gates

EG1-EG6.

## 14. Rollback

Use the plan-wide rollback procedure and retained pre-change GitHub settings.

## 15. Residual Risks and Deferred Work

Any unavailable vendor installation remains explicitly disabled and Partial;
it does not block the safe repository governance controls.

## 16. Evidence Manifest

Update the plan-wide manifest and capability table with exact commands, commit,
target identity, UTC window, result, and limitations after verification.
