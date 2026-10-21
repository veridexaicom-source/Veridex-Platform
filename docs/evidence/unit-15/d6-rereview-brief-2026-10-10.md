# Unit 15 D6 — brief for the second review of PR 591 (2026-10-10)

For a person or a model other than the earlier reviewers. The repository owner asked for this review of their own change. It is read-only: nothing here needs the cluster, AWS, a key or a decrypted value, and nobody should decrypt, print or quote the contents of either `.enc.yaml` file.

## Status of the earlier review attempts

- First Tier 2 review (`claude-opus-5-5`, on commit `11900e3`): REQUEST CHANGES, findings F1 to F8. Saved in `docs/evidence/unit-15/d6-review-1-pr591-2026-10-10.md`.
- Re-review of the fixes (`claude-opus-5-5`, on `ac89028`): **did not run.** The agent hit a session usage limit before reporting. No independent reviewer has looked at the fixes.
- The earlier D8 reviews and this one share a model; that is the reason to use a person or a different model here.

## What PR 591 does

`route53-credentials` (the AWS key cert-manager uses for DNS-01) and `grafana-admin-credentials` (Grafana's admin password) were created by hand with `kubectl`. The PR makes Argo CD own them as SOPS-encrypted files decrypted by the `ksops` plugin. Route53 gets a new Application `cert-manager-credentials` and a new AWS key (the old key stays active; the owner holds its secret). Grafana's file joins the existing `monitoring` Application's generator and keeps the existing password. Both Applications use `prune: true`. **Merging deploys.**

Target: branch `feat/unit-15-d6-sops-migration`, the PR head. The PR's own changes are `git diff origin/main...HEAD`; commit `3c8e247` is a merge of `main`, so unrelated changes appear in a naive diff against an older base. Fixes since the first review: commits `84db1a1` and `ac89028`.

## Where to look, in priority order

1. **The rewritten Rollback section** of `docs/security/d6-sops-migration-runbook.md`. It was wrong once and is the most expensive thing to get wrong. For each numbered situation, ask: followed literally, can it delete a Secret, lock the owner out, break certificate issuance or stop the `monitoring` Application rendering? Questions:
   - Is "a plain revert before the first sync is safe" true, given that the `monitoring` Application and the live Grafana Secret already exist?
   - Is `sops edit` a safe way to add `argocd.argoproj.io/sync-options: Prune=false` to a Secret's metadata? It decrypts: who runs it, and what can it leave in editor temp files? Does `scripts/verify-sops-age.py` accept the result (the first review found it accepts a plaintext-metadata annotation)?
   - Does a break-glass `kubectl annotate` survive client-side apply and `selfHeal`? (The runbook says this is assumed, not tested.)
   - Is "deleting an Application that has no finalizer leaves its Secret in place" right for Argo CD v3.5.3?
2. **The Route53 proof step** in runbook Part 3: a temporary staging `Certificate` for `d6-proof.veridexeai.com` plus `aws iam get-access-key-last-used`. Is the YAML valid? `docs/security/route53-iam-policy.json` allows TXT changes on `_acme-challenge.*` in one hosted zone: does the made-up name work? Does the staging issuer in `kubernetes/infrastructure/cert-manager/clusterissuers.yaml` really use `route53-credentials`? Is cleanup complete (certificate, Secret, leftover TXT records)? Is applying it with `kubectl` under the break-glass context consistent with `.claude/CLAUDE.md` sections 4 and 15 (emergency mutations), and is it labelled as such?
3. **Ledger rows O97 and O98** in `docs/evidence/gate-ledger.md`. The ledger is append-only. Do the rows quote the owner accurately and claim nothing the owner did not say? O98 records two answers: the owner holds the old Route53 secret value, and D6 may merge before the D3 negative cases have run. Is the waiver wording honest about the risk it accepts?
4. **The verifier's new rule** (`APPLICATIONS_WITH_FINALIZER` and `check_application_fields` in `scripts/verify-sops-age.py`): only `sops-age-validation` may carry a finalizer. The builder's 8 mutations were all caught; try to find one that passes.
5. **Consistency.** The same facts appear in the runbook, the Application comment in `gitops/infrastructure/cert-manager-credentials.yaml`, the register entries, the PR body, and rows O97 and O98. Find any contradiction or stale statement.
6. **Command correctness** in the runbook: PowerShell versus bash quoting, the `aws iam` commands, the sops hash step, the Grafana login check (the admin account locks for 5 minutes after 5 failed logins).

## Reproduce the builder's checks

Run from a clean checkout of the PR head: `python3 scripts/verify-sops-age.py` (expect 16 of 16), `python3 -m unittest tests/test_verify_sops_age.py` (113 tests), `python3 -m unittest tests/test_new_d6_secrets.py` (23), `python3 scripts/lint-secret-register.py`, `python3 scripts/lint-kustomization-complete.py`, `python3 scripts/lint-appproject-resource-permissions.py`, `python3 scripts/lint-namespaces.py`, `python3 scripts/lint-provider-drift.py`, and `python3 scripts/lint-plan-template.py` plus `python3 scripts/lint-plan-integrity.py` on each changed `.md`. CI on the PR head should show all 13 checks green. Two older test files (`tests/test_new_ghcr_pull_secret.py`, `tests/test_rotate_auth_jwt_key.py`) fail on Windows against unmodified `main` because of a `fake_sops.cmd` shim; they pass in Linux CI.

To mutate: copy `gitops/`, `kubernetes/`, `.sops.yaml` and `scripts/verify-sops-age.py` to a temporary directory outside the repository, make one small edit, run the verifier there. `tests/test_verify_sops_age.py` (class `KsopsSecondReviewAdversarial`) shows the approach.

## Rules

Edit, commit and push nothing in the repository. Do not decrypt anything and do not run `sops decrypt` or `sops edit` against the real files. Label every claim `VERIFIED` (you observed it), `DOCUMENTED`, `ASSUMED` or `UNKNOWN`. State your own model or role.

## Verdict format

| Field | Value |
| --- | --- |
| Reviewer (model, or person's role) | |
| Commit reviewed | |
| Verdict | `APPROVE`, `APPROVE WITH CONDITIONS` (list them) or `REQUEST CHANGES` (list why) |
| F1 to F8 | each `FIXED`, `PARTLY FIXED` or `NOT FIXED`, with evidence |
| New findings | numbered, with severity, evidence label and a concrete fix |
| Attacks or checks tried | list, with result |
| Not tested, and why | list |

This brief is not a review and advances no maturity state.
