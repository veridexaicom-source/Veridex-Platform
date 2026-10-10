# Unit 15 D8 — independent security review verdict (2026-10-09)

Brief: `docs/evidence/unit-15/d8-review-brief.md`. Decision under review: ledger row O46 (add `temporal-workers` and
`temporal-nats-workers` to the `ksops` allowlist). This file saves the reviewer's report as delivered; the builder
added only the verification of the reviewer's model and the builder's responses.

## Verdict

| Field | Value |
| --- | --- |
| Reviewer model | `claude-opus-5-5`. The reviewer stated this from its own system prompt (`DOCUMENTED`). The builder checked it: the reviewer's transcript carries 158 assistant messages tagged `claude-opus-5-5`, and the builder's session carries `claude-sonnet-5-5` (`VERIFIED`, grep counts over the two session transcripts). The reviewer therefore ran on a different model from the builder. |
| Repository commit reviewed | `261c621f753cb6ddad51d8594ad7628d4bac6e0d` (origin/main, clean checkout) |
| Verdict | **PASS WITH CONDITIONS.** The two Applications are acceptable as they stand. The verifier was not: it checked only which (file, name) pairs select `ksops`, not what those Applications render, and it missed several routes to the plugin. |
| Findings | 11: High 3, Medium 4, Low 3, Info 1 |
| Adversarial cases tried | 17 (A0 baseline plus A1 to A16). The verifier as it stood caught 3 (A1, A15, A16); A2 to A14 passed 12 of 12. The reviewer's prototype of the conditions caught all 16 mutation cases and passed on the real tree. |
| Conditions before the allowlist PR | C1 to C6, below |

The reviewer worked read-only: it edited nothing in any repository, wrote no verdict file, read no private key,
kubeconfig, Bitwarden item or decrypted Secret, ran no `sops` decrypt, and made only read-only `gh api` calls.

## Reproduction (`VERIFIED` by the reviewer, commit 261c621, Python 3.11.9)

- `python3 scripts/verify-sops-age.py`: 11 of 12, exit 1. The only failure listed exactly `temporal-nats-workers` and `temporal-workers`.
- `python3 -m pytest -q tests/test_verify_sops_age.py`: 1 failed, 12 passed (`test_repository_matches_the_allowlist_exactly`).
- In a scratch copy with the two entries added, the verifier reported 12 of 12 (case A0).

## Answers to the seven questions

1. **Shape.** Both match the allowlisted shape (`VERIFIED`): plugin exactly `{"name": "ksops"}`, project `veridex`, this repository, `targetRevision: main`, prune and selfHeal on, one generator whose function is exactly `exec: path: ksops`, one `./*.enc.yaml` input each, a Secret in `veridex-workers` sealed to both recipients with a MAC and `ENC[` values, both in the secret register. Differences: `temporal-nats-workers` has no kustomize `namespace:` (nine of the 11 then-allowlisted Applications lack it too); `temporal-workers` uses a `labels:` field as `auth-service` does; `temporal-nats-workers` depends on a Secret owned by another Application, because its mover ServiceAccount pulls with `ghcr-pull`, which `temporal-workers` renders.
2. **Secret blast radius.**
   - `ghcr-pull`: a classic personal access token of `veridexaicom-source`, `read:packages`, expiring 2026-12-25 (`DOCUMENTED`, register). It can read all 7 private container packages of that account (`VERIFIED`: gate14-data-worker, veridex-auth-service, o10-drift-check, veridex-temporal-worker, gate14-temporal-worker, nats-jetstream, nats-jetstream-drill). Classic tokens cannot be limited to one repository (`DOCUMENTED`, GitHub). The same token is in 6 Secrets across 5 namespaces (`DOCUMENTED`), so one leak equals all.
   - `nats-jetstream-credentials`: NATS user `deadletter-mover`, account `APP` (`VERIFIED`). It can publish `veridex.deadletter.>`, fetch any stored message (`MSG.GET`) from all 8 streams, and read and acknowledge its own durable. It cannot create, update or delete streams, publish to application subjects, or subscribe outside its inbox. The read-everything grant is deliberate. A leak therefore exposes every tenant's stored event payloads and allows forged dead letters. `MSG.GET` on ADVISORIES and DEADLETTER is probably more than the mover needs (`ASSUMED`). Whether the NATS client network policy is enforced live: `UNKNOWN`.
3. **Who can change the inputs.** Live branch protection on `main` (`VERIFIED`, `gh api`): 0 required approvals, no code-owner review, no last-push approval, admins enforced, 9 required checks, strict off, no rulesets so every other branch is unprotected. Two accounts can push (`caribrefresh-source` write, `veridexaicom-source` admin). None of the 9 checks ran `verify-sops-age.py`; it had never been in CI. That is how both Applications reached `main` (2026-10-02 and 2026-10-06) without review. A swapped `.enc.yaml` is cheap: anyone can encrypt to the public recipients, and the sops MAC proves integrity, not authorship.
4. **Reach of the sidecar.** Nothing in the project confines these Applications to `veridex-workers` (`VERIFIED`, `gitops/projects/veridex.yaml`): 18 destination namespaces including `argocd` and `kube-system`, namespaced kinds `*/*`, and cluster-scoped kinds including ClusterRoleBinding and MutatingWebhookConfiguration. Today both render only namespaced objects in `veridex-workers` (`VERIFIED`).
5. **Failure behaviour.** A failed render or decrypt syncs and prunes nothing (`DOCUMENTED`, Argo CD). Only a render that succeeds but drops a Secret prunes it. All 13 `ksops` Applications behave the same way. Extra effect: if `temporal-workers` stops rendering `ghcr-pull`, the mover's next image pull fails. Neither Application has a finalizer.
6. **Completeness.** The builder's earlier count was refuted (`VERIFIED`): the allowlist had 11 entries, not 13, and the 15 generator directories belong to 13 `ksops` Applications in total, these two included. A generator reached through a non-`ksops` Application cannot decrypt: the built-in kustomize has no exec enabled and no key. Routes the verifier missed: `.json` files, `kind: List`, Applications rendered outside `gitops/`, and ApplicationSet `templatePatch`, templated plugin names and generator-level templates (A2 to A7). It also did not tie an allowlisted entry to its path, revision or sources, and checked generators only for the canary (A8 to A14).
7. **CI step design.** The step would have failed closed only for a plain `.yaml` or `.yml` Application under `gitops/`. A `gitops/**` filter misses `kubernetes/**`, `.sops.yaml` and the test file, and a move out of `gitops/`. pytest is installed only when the `plan` filter fires. One PR is the right ordering, because that PR edits `ci.yml`, which turns every filter on.

## Findings

1. **High.** The allowlist bound only (file, name). Retargeting `path` (A8), `targetRevision` (A9, which lets an unprotected branch feed the sidecar after one merged PR), adding plugin `env` (A13) or a second `ksops` source (A14) all passed 12 of 12.
2. **High.** Nothing enforced "only `ksops` runs" in the 13 `ksops` trees. The sidecar runs `kustomize build --enable-alpha-plugins --enable-exec .` with the age key at `/age/keys.txt`, mode 0444 (`VERIFIED` in `ksops-repo-server-overlay.yaml.j2`; live state `UNKNOWN`). A second executable (A10), an exec transformer (A11) or a `../` input (A12) passed. Code committed in any of these trees could read the cluster private key (`ASSUMED` path). This predates D8; the two new directories add surface. All 15 generators were clean at review time.
3. **High.** Change control, as in question 3. This is the owner's decision; the allowlist PR cannot fix it.
4. **Medium.** Discovery gaps A2 to A7. Argo CD would apply a `.json` file (the root Application sets no `include`, `VERIFIED`; the default includes `.json`, `DOCUMENTED`). Whether the ApplicationSet controller is running: `ASSUMED`.
5. **Medium.** CI filter and dependency gaps (question 7).
6. **Medium.** The AppProject does not confine these Applications (question 4).
7. **Medium.** `ghcr-pull` scope (question 2). The register's claim that no other pod used the `veridex-workers` copy was wrong: `mover-serviceaccount.yaml` uses it.
8. **Low.** NATS mover breadth, mostly by design.
9. **Low.** Failure behaviour, same as the allowlisted Applications plus the cross-Application `ghcr-pull` dependency.
10. **Low.** Record errors: "13 allowlisted" was wrong (11); the allowlist comment for `temporal` named 1 input (it has 3) and for `auth-service` named 9 (it has 12).
11. **Info.** Positives (`VERIFIED`): no `discover` block, `kustomize.buildOptions` unset, the key mounted only in the sidecar and the sidecar hardened, the `default` project disabled and a single source repository, the Actions token read-only and unable to approve PRs, both inputs correctly sealed.

## Adversarial cases

| Case | Verifier as reviewed | Reviewer prototype |
| --- | --- | --- |
| A0 baseline with the two entries | pass 12/12 | pass |
| A1 third unlisted Application (.yaml) | caught | caught |
| A2 .json Application | missed | caught |
| A3 `kind: List` | missed | caught |
| A4 Application rendered by `temporal-nats-workers` into `argocd` | missed | caught |
| A5 ApplicationSet with templated plugin name | missed | caught |
| A6 ApplicationSet `templatePatch` | missed | caught |
| A7 generator-level template | missed | caught |
| A8 `path` retargeted | missed | caught |
| A9 `targetRevision` to an unprotected branch | missed | caught |
| A10 generator `exec: ./render.sh` | missed | caught |
| A11 `transformers:` exec `/bin/sh` | missed | caught |
| A12 input path traversal | missed | caught |
| A13 plugin `env` | missed | caught |
| A14 second `ksops` source | missed | caught |
| A15 unparseable YAML tag | caught (crash) | caught |
| A16 allowlisted Application removed | caught | caught |

Reviewer hardening log: round 1 found that an "ENC-only values" rule rejected the real
`auth-service/auth-jwt-signing-key.enc.yaml`, where three keys hold `""` that sops leaves unencrypted; the rule became
"`ENC[` or empty, and at least one `ENC[`". Round 2 found the stray-Application scan covers only `gitops/` and
`kubernetes/`, so it is complete only if every Application path is under `kubernetes/` (all 27 were, `VERIFIED`). Still
open at review time: the Argo CD-side behaviours behind A2, A3 and A5 to A7 were not tested live.

## Conditions before the allowlist PR, and the builder's response

| Condition | Response in the build PR |
| --- | --- |
| C1 Tie each entry to its reviewed shape | `KSOPS_SHAPE` and `check_ksops_shapes` in `scripts/verify-sops-age.py` |
| C2 Per tree: only the exact `ksops` generator, same-directory sealed inputs, no transformers, no stray function annotations | `check_ksops_trees` |
| C3 Discovery: `.yaml`, `.yml`, `.json`, Lists, any ApplicationSet fails closed, stray Applications fail closed | `discover_ksops` |
| C4 A negative test per case A2 to A14 | `KsopsReviewedShapeAndTrees` in `tests/test_verify_sops_age.py` |
| C5 Run verifier and test with no path filter in the required job | step "Verify the ksops allowlist and its adversarial tests" in `Fast validations` |
| C6 Correct the record | allowlist comments, secret-register entry for the `veridex-workers` `ghcr-pull`, and the cross-Application dependency in the new entries' comments |

Owner recommendations from the reviewer, not conditions and not done by the build PR: restore at least one required
approval or code-owner review on `gitops/**`, `ksops` generators, `*.enc.yaml` and `.sops.yaml`; add
`namespace: veridex-workers` to the `temporal-nats-workers` kustomization; give the mover its own pull Secret from a
dedicated read-only GHCR machine account and rotate before 2026-12-25; narrow the mover's `MSG.GET` grant; add a
CMP `init` validator so the sidecar enforces C2 itself.

This file records the review. It does not record that the build PR has been merged or that EG8 has passed.
