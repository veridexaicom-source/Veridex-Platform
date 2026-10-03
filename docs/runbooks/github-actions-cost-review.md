# GitHub Actions Cost Review Runbook

## Draft-first pull requests

Open or convert a pull request to draft while pushing iterative revisions. Mark it ready only when the intended review revision should consume the full CI suite. The final ready revision must pass all required checks before merge.

## One-time setup

1. Create a fine-grained GitHub token owned by an organization billing administrator with organization Administration read permission.
2. Store it as the repository Actions secret `ORG_BILLING_READ_TOKEN`.
3. After October 2026 closes, manually run **GitHub Actions monthly cost report** with period `2026-10`.
4. Confirm the baseline self-comparison reports zero variance and retains an artifact and issue.

Do not claim the reporter is Running or live Verified before these steps succeed.

## Monthly review

The scheduled run on day 2 compares the previous complete UTC month with the October 2026 baseline. Review the issue and artifact, checking gross cost, invoiced net cost, billed quantity, SKU changes, and the threshold decision.

Run a manual comparison with:

```shell
gh workflow run github-actions-cost-report.yml -f period=2026-11
```

Investigate a required review by correlating the changed SKUs with workflow run counts, runner labels, duration, and recent workflow changes. Record the explanation and corrective action in the monthly issue.

After the first comparison month closes, decide whether the baseline remains representative. Change it only through review, preserving the prior monthly issues as historical evidence.

## Failure handling

- Missing secret: provision or rotate `ORG_BILLING_READ_TOKEN`; do not substitute estimated runner minutes.
- HTTP/API failure: verify enhanced billing access and token scope, then rerun the same period.
- No matching Actions rows: verify organization/repository identity and API schema; treat this as missing evidence, not zero cost.
- Partial current month: wait until the month closes and rerun.

