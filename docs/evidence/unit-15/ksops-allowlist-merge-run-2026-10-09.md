# Unit 15 D8 / EG8 — CI run on the merge commit (2026-10-09)

Proof class: `static`. Plan: `docs/Engineering Documents/unit-15-sops-age-plan.md` (deliverable D8, exit gate EG8). This is a new record; it
supersedes nothing and rewrites no earlier evidence. The change it evidences is PR 581, squash-merged to `main` as `0c33aea9f0da6db5f7a31dc6c758d59141aa10b9`
at 2026-10-09T18:57:31Z. Owner decision: ledger row O46. Role: builder.

## What was observed (`VERIFIED`, read from the GitHub Actions API with `gh run view`)

| Field | Value |
| --- | --- |
| Run | CI run `37976894612`, event `push`, head `0c33aea9f0da6db5f7a31dc6c758d59141aa10b9`, created 2026-10-09T18:57:34Z |
| Run result | `completed`, `success` |
| Jobs | 12 of 12 `success`, including `Fast validations` and the eleven isolated or integration jobs |
| Step | "Verify the ksops allowlist and its adversarial tests" in `Fast validations`: `success`, 2026-10-09T18:59:12Z to 19:00:23Z (71 s) |
| Step commands | `python3 scripts/verify-sops-age.py` and `python3 -m unittest tests/test_verify_sops_age.py`, as in `.github/workflows/ci.yml` |

The step has no path filter and no `continue-on-error`, so a failing verifier or test would have failed the required job.

## What this does and does not establish

- It establishes the EG8 condition the plan names: a CI run on the merge commit executes the verifier (16 checks) and its tests (110) and passes.
  Together with the owner decision in O46, that meets the closure condition written for D8 in the plan. The plan itself is `PROPOSED` and is not
  revised here, so its EG8 row still reads `PENDING` until the owner updates it.
- It does not establish that the control stops a determined attacker. No independent reviewer has executed an attack against the fixes
  (`d8-review-3-pr581-2026-10-09.md` and `d8-review-4-pr581-2026-10-09.md` both stopped before the attack phase); the attack evidence is the
  builder's own (`ksops-allowlist-2026-10-09.md`).
- The AppProject `veridex` still allows any Application to deploy any namespaced kind into `argocd`, and `main` requires no approval, so the verifier
  is not a boundary against someone who can merge to `main`. Both are owner decisions outside PR 581.
- The plan and `docs/security/sops-age.md` still say 12 checks; the verifier has 16.
- Proof is `static`: nothing here shows what the cluster runs. D3 live revalidation is a separate deliverable and still owed, as are D5, D6 and D7.

## Maturity (per the plan's table, not advanced by this file alone)

The `ksops` opt-in allowlist and its CI enforcement moves from `Specified` to `Coded` (PR 581) and `Declared` (validated by the merge-commit run). Reconciled and
Running are `N/A` (a script and a CI step, no workload). Verified (`Verified` requires the independent review the plan's Gate-test owner column names) is not claimed.
