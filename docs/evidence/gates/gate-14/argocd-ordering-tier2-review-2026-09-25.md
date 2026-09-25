# Argo CD app-of-apps ordering: Tier 2 review and closure (2026-09-25)

**Verdict: CLOSE.** Both closure criteria are met, and no defect blocks
closure.

- The owner asked for closure at Tier 2 ("accept closing the Argo ordering
  finding at Tier 2", 2026-09-25).
- **Verifier:** Claude Sonnet, a different model from the author (Claude
  Opus). It ran in a separate agent context with the default read-only
  kubectl identity, with no break-glass and no writes. Tier 2 under the
  veridex-gate skill ("different model or external grader").
- It reviewed `main` at `9981ad5` and the live cluster at about 07:35Z.

## Criteria (from `docs/security/open-remediation-register.md`)

| Criterion | Result | What the verifier checked itself |
| --- | --- | --- |
| Isolated rebuild where `wave6-safeguards` provably starts only after the namespaces exist, with no retry needed | Met | The harness logic, and the fixture against the real `namespaces.yaml` / `wave6-safeguards.yaml` (waves, prune, `CreateNamespace=false`, all matching). That `apply_rule()` matches the role's tasks. The raw JSON: control gap 82 s, rule gap ≤ 1 s, retryCount 0, one history entry, root never Failed. The held scenario. The static test and its CI job |
| Live config matches Git | Met | Read-only `argocd-cm` with managed fields: key present, only owner `veridex-app-health` (00:01:59Z); a byte comparison in Python with the Lua file (trailing newline stripped) matched, 1704 characters each. 19/19 Applications Synced/Healthy; the root's children carry the assumed wave annotations |

## Findings

| # | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| 1 | LOW | The isolated proof's check "root reported waiting on cluster-namespaces" also appears in the control run (without the rule). It is Argo CD's normal wave message, so this check does not tell rule from no-rule. Confirmed by the author from the JSON | Marked as non-discriminating in `argocd-ordering-isolated-proof-2026-09-24.md`. The checks that do discriminate (created-after-Available, no retry) are unaffected |
| 2 | Info | The ~20 min Docker proof was not rerun. The verifier judged the logic, the fixture fidelity and the raw data sufficient | Accepted |
| 3 | Residual | CI job `argocd-app-health` runs on every push but is not a required status check on `main`. The required checks are: Ansible syntax, inventory schema, namespace declarations, provider drift, secret register, YAML lint. Confirmed by the author | Not a closure criterion; left as a residual risk for the owner |
| 4 | Residual | A wave actually waiting has not yet been observed on the live cluster. That happens on the next multi-wave root sync or a clean rebuild | Already stated in the live-apply evidence |

## Result

The register row is set to **Closed 2026-09-25 (Tier 2)**.
