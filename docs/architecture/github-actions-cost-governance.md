# GitHub Actions Cost Governance

## Decision

Veridex uses draft-first pull requests, an authoritative monthly billing report, and a review after each complete billing month. The accounting boundary is GitHub organization `veridexaicom-source`, repository `veridexaicom-source/Veridex-Platform`, and product `Actions`.

October 2026 is the first complete post-optimization baseline month. Comparisons use complete UTC calendar months only. `grossAmount` measures economic consumption before discounts; `netAmount` is the invoiced amount. Both are retained so free allowances or discounts cannot hide increased runner consumption.

## Controls

1. Pull requests remain drafts while revisions are being pushed. They become ready only when the revision intended for review should run the full CI suite.
2. On the second day of each month, the reporting workflow queries GitHub's organization billing usage API for the baseline and previous month, filters to this repository and Actions, and publishes JSON, Markdown, raw API responses, a job summary, and a GitHub issue.
3. A cost review is required when monthly gross cost rises by both more than 10 percent and more than USD 5 relative to the baseline. Any material workflow or runner change still requires review even below that threshold.
4. The workflow fails closed when the billing credential is absent, the API is unavailable, or no matching Actions records exist.

The baseline configuration is versioned at `.github/actions-cost-baseline.json`. Billing responses and derived reports are retained as workflow artifacts for 90 days; the GitHub issue retains the durable monthly comparison.

## Security and deployment boundary

`ORG_BILLING_READ_TOKEN` must be a fine-grained token with organization Administration read permission only. The workflow's repository token has only `contents: read` and `issues: write`.

This is a GitHub control-plane capability. Kubernetes, GitOps, Argo CD Applications, workloads, Services, and EndpointSlices are not applicable to its deployment or runtime state.

