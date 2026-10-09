# Unit 15 D8 / EG8 — ksops allowlist, shape and tree checks, and CI enforcement (2026-10-09)

Proof class: `static`. Plan: `docs/Engineering Documents/unit-15-sops-age-plan.md` (deliverable D8, exit gate EG8). Owner decision:
ledger row O46. Review: `docs/evidence/unit-15/d8-review-verdict-2026-10-09.md` (PASS WITH CONDITIONS, C1 to C6).
Role: builder. This record is repository inspection and local test output; it proves nothing about the cluster.

## What changed

- `scripts/verify-sops-age.py`
  - `KSOPS_SHAPE` (13 entries) replaces the bare allowlist; `KSOPS_APPLICATIONS` is derived from it. The two
    `veridex-workers` Applications are added. Comments corrected: `temporal` has 3 inputs, `auth-service` has 12.
  - `discover_ksops` (C3): scans `.yaml`, `.yml` and `.json` (extensions case-insensitive) under `gitops/` and
    `kubernetes/`, unwraps `List`, and fails closed on an unparseable file, any ApplicationSet, an Application declared
    outside `gitops/`, a duplicate (file, name), and an Application whose source is not the root `gitops` directory or a
    `kubernetes/` directory.
  - `check_ksops_shapes` (C1): each allowlisted Application must have exactly one source (this repository from the
    AppProject, `targetRevision: main`, the reviewed path, plugin exactly `{"name": "ksops"}`), project `veridex`, and the
    reviewed destination namespace.
  - `check_ksops_trees` (C2): each reviewed tree may use only same-directory generators that are exactly `viaduct.ai/v1`
    `ksops` with fields {apiVersion, kind, metadata, files} and function `exec: path: ksops`; inputs only `./<name>.enc.yaml`
    in the same directory, sealed to both recipients with a MAC and values that are `ENC[` or empty (at least one `ENC[`),
    each a Secret in the destination namespace; no transformers, validators, components, helm charts or remote
    resources; no function annotation in any other file; resource directories only under `kubernetes/`.
  - The libyaml loader is used when present (about ten times faster) and the pure-Python loader otherwise.
  - Static mode now has 16 checks (was 12). The plan and `docs/security/sops-age.md` still say 12; those texts are not
    revised here.
- `tests/test_verify_sops_age.py` (C4): 38 new tests against a copy of the real reviewed trees, one per reviewer case
  A2 to A14 plus A15 and A16, and more (see below). 110 tests in the file: 13 existing, 38 from the first build, 29 from the
  second-review fixes, 6 from the third-review fixes and the rest from the Tier 2 gap closure.
- `.github/workflows/ci.yml` (C5): step "Verify the ksops allowlist and its adversarial tests" in the required
  `Fast validations` job, with no path filter. PyYAML is already installed there by an earlier step.
- `docs/security/secret-register.yml` (C6): the `veridex-workers` `ghcr-pull` entry no longer says no other pod uses it.

## Commands and results (local, Windows, Python 3.11, PyYAML 6.0.2 with libyaml)

| Command | Result |
| --- | --- |
| `python3 scripts/verify-sops-age.py` | 16 of 16 checks passed |
| `python3 -m unittest tests/test_verify_sops_age.py` (the CI command) | 110 tests, OK; 1 to 5 minutes locally depending on machine load |
| the same three cases with the libyaml loader removed | OK (fallback loader behaves the same) |
| `python3 scripts/lint-secret-register.py` | passed |
| `lint-provider-drift.py`, `validate-inventory.py`, `lint-ksops-overlay.py` | passed (17 of 17 for the overlay) |
| `lint-plan-template.py --require-canonical` and `lint-plan-integrity.py` on the new evidence files | passed |

## Adversarial cases

Each reviewer case, run as a test against a copy of the real trees. Before this change the verifier caught only A1, A15
and A16; each case below is now rejected, by the check named.

| Case | Rejected by |
| --- | --- |
| A2 `.json` Application; A3 Application inside `kind: List` | discovery (unexpected Application) |
| A4 Application rendered by a reviewed tree into `argocd` | discovery (declared outside `gitops/`) |
| A5, A6, A7 ApplicationSet variants; any ApplicationSet | discovery (fails closed) |
| A8 retargeted `path`; A9 `targetRevision` to another branch; A13 plugin `env`; A14 second source | shape |
| A10 second executable in the generator; A11 exec transformer; A12 and `./../` input traversal | tree |
| A15 unparseable YAML; broken `.json` | discovery |
| A16 allowlisted Application removed | missing |

Further cases added by the builder: uppercase extension, empty and templated plugin names, duplicate name in one file,
Application source outside `kubernetes/`, wrong repository, other project or namespace, extra `sourceRepos`, generator with
extra fields or in another directory, function annotation in a sibling file, remote resource, each forbidden kustomize
field, plaintext value, single recipient, missing MAC, input in another namespace, resource directory outside
`kubernetes/`, and a sub-directory input.

## Hardening of the build itself

- Round 1 (builder): attacked the first draft. Found two gaps the reviewer's cases did not cover and fixed both with tests:
  a resource directory outside `kubernetes/` would be walked but never scanned for stray Applications, and extension matching
  was case-sensitive. Also found that a `@dataclass` breaks when the module is loaded by path (as the tests load it), so a
  plain class is used.
- Round 2 (mutation test): 22 mutations, each disabling one check in a copy of the verifier, run against the test file.
  21 were caught on the first run. One survived: the `./../x.enc.yaml` input escaped detection because only the `./` prefix
  test was exercised. A test was added and the mutation is now caught. Result: 22 of 22 caught. The mutation harness is a
  scratch script and is not committed.
- Reviewer's round 1 and 2 (from the verdict): the empty-string rule for sops-unencrypted values, and the completeness of
  the stray-Application scan.

## Second independent review and the fixes (2026-10-09)

The second reviewer (`claude-opus-5-5`, same model as the first, so the two reviews are not independent of each other in
that respect) returned REQUEST CHANGES on commit `1ee0853`: C1, C4, C5 and C6 met, C2 and C3 partly met. Findings and fixes:

| Finding | Fix | Test |
| --- | --- | --- |
| N1 `.jsonnet` and `.libsonnet` files are not scanned | any such file under `gitops/` or `kubernetes/` fails | `test_n1_*` |
| N2 a kustomization base outside the scanned trees under a plain Application; the completeness claim was false | `check_application_graphs` walks every Application's kustomization graph; bases must exist, stay under `kubernetes/`, not be remote, and be manifest files or directories. Also: no kustomization file or `Chart.yaml` under `gitops/` | `test_n2_*`, `test_a_kustomization_under_gitops_*`, `test_a_chart_under_gitops_*` |
| N3 resource files in a ksops tree are never validated | every resource must exist, stay inside the reviewed tree, and be a `.yaml`, `.yml` or `.json` file or a directory | `test_n3_*` |
| N4 scp-style remote resource | a resource that does not exist as a local path fails (covers `git@host:...`, `https://`, non-strings) | `test_n4_*` |
| N5, N6 `replacements` and `patches` copy or move the decrypted Secret | the kustomization check is an allowlist of the seven keys the 13 trees use; any other key fails; a set `namespace` must equal the reviewed destination | `test_n5_*`, `test_n6_*`, `test_a_kustomization_namespace_*`, the forbidden-field test over 21 keys |
| N7 a top-level sequence or scalar document is skipped | an error | `test_n7_*` |
| N8 only one function-annotation key is checked | also `config.k8s.io/function` and `configFn` | `test_n8_*` |
| N10 list-shaped Secret data crashes the verifier | an error, not a crash | `test_n10_*` |
| Low: no test covered the wiring of `static()` and `main()` | CLI tests run the script on a mutated copy and assert exit 1 and the named failing check | `test_n2_the_cli_*`, `test_n3_the_cli_*`, `test_n6_the_cli_*` |
| Low: the PR title overstated the change | the title now says the two entries are added to the allowlist | PR #581 |

Builder hardening on top of the review:

- Parser differential: PyYAML keeps the last value of a repeated key, while other parsers may keep the first or refuse
  the file, so a manifest could read differently to the verifier and to Argo CD. A repeated key in YAML or JSON now fails
  closed (`test_a_repeated_key_*`). The real tree has no repeated key.
- Mutation test of the new controls: 15 mutations, each disabling one control in a copy of the verifier, run against the
  test file. 15 of 15 were caught. The harness is a scratch script and is not committed.
- Survey before the allowlist was written (read-only, `VERIFIED`): the 13 ksops trees use only `apiVersion`, `kind`,
  `resources`, `generators`, `namespace`, `commonAnnotations` and `labels`; no tree escapes its reviewed directory; no
  `.jsonnet` file exists; every Application's kustomization graph stays under `kubernetes/`.

## Third review (incomplete) and the fixes (2026-10-09)

The third reviewer was asked to red-team the fixes with at least 15 new attacks. It ran none: a safety classifier stopped one of
its turns partway through and it did not go on to the exploit-building part (`claude-opus-5-5`, from its own system prompt). An
earlier attempt on a different model failed on a usage-credit error before reporting. So **no independent reviewer has executed
attacks against commit `57f92e4`**; the builder's own attacks and mutation tests are the only attack evidence for the fixes. The
reviewer's code reading produced these findings:

| Finding | Fix | Test |
| --- | --- | --- |
| 2 (medium): the strict loader was not used for `.sops.yaml`, the project file and the canary files | every repository read in the script uses the strict loader | `test_a_repeated_key_in_sops_yaml_*`, `test_ksops_recipients_rejects_a_repeated_key_on_its_own`, `test_a_repeated_key_in_the_project_file_*` |
| 3 (low): an input Secret without `metadata.namespace` passed | every input must name the reviewed namespace explicitly | `test_an_input_without_an_explicit_namespace_is_rejected` |
| 4 (low, `ASSUMED`): symlinks may differ between Windows and Linux scans | any symlink under `gitops/` or `kubernetes/` fails | `test_a_symlinked_*` |
| 5 (info): the scan covers directories the root Application excludes | none needed; this is stricter than Argo CD | none |
| 1 (high, `ASSUMED`): the `veridex` AppProject allows all namespaced kinds and the `argocd` destination for every Application | **not fixed here**: it is outside this PR and is the repository owner's decision | none |

A mutation test of the three fixes (four mutants) caught three; the survivor was the `.sops.yaml` read inside
`ksops_recipients`, shadowed in the command-line test by an earlier strict read. It now has its own direct test and is caught.

Finding 1 limits what this verifier can claim. Someone who can merge to `main` (0 required approvals) could use an Application
in the `argocd` namespace without selecting `ksops` at all. The verifier controls which Applications may use the `ksops`
plugin and what their trees render; it is not, on its own, a boundary against that person reaching the age key or the decrypted
values. The reviewer's suggestions, none done here: remove `argocd` from the `veridex` project's destinations or give the root
Application its own narrow project; add an admission policy so only the repo-server sidecar can mount the age-key Secret;
require at least one review with code-owner review on `gitops/**`, `kubernetes/**`, `.sops.yaml` and this script.

## Tier 2 adversarial review (incomplete) and the gaps it named (2026-10-09)

The owner asked for a Tier 2 adversarial review on `claude-opus-5-5`. It stopped after the reading phase, again before any attack
was run (a safety classifier ended its response), so **it is the second incomplete red-team pass and no independent reviewer has
executed an attack against these fixes**. It recorded observations from reading only; the builder closed the two that were
actionable. A third model (Fable) had earlier failed on a usage-credit error before reporting.

| Gap named by the reader | Fix | Tests |
| --- | --- | --- |
| `check_ksops_shapes` bound only source, project and `destination.namespace`; `destination.server` or `.name`, the Application's own namespace, annotations, finalizers, `syncPolicy` and `ignoreDifferences` could change unnoticed | `check_application_fields` binds every field of a reviewed Application to the values the 13 Applications use today: top-level, metadata and spec key sets; `metadata.namespace: argocd`; annotations only the sync wave; finalizers only the resources finalizer; `destination` exactly `{server, namespace}`; `syncPolicy` keys, `automated` exactly `{prune: true, selfHeal: true}`, `syncOptions` only `CreateNamespace=false` and `RespectIgnoreDifferences=true`, `retry` exactly the reviewed value; `ignoreDifferences` only on `auth-service` and exactly the replica-count block | `test_the_destination_*`, `test_a_different_*`, `test_an_extra_*`, `test_a_sync_*`, `test_an_added_finalizer_*`, `test_create_namespace_true_*`, `test_changed_*`, `test_ignore_differences_*`, `test_removed_ignore_*`, `test_the_cli_rejects_a_destination_change` |
| `labels` and `commonAnnotations` are allowed kustomization keys but their values were not checked | `labels` must equal the one entry the trees use (`part-of: veridex`, `includeSelectors: false`); `commonAnnotations` may carry only the sync wave | `test_selector_rewriting_*`, `test_extra_label_*`, `test_label_fields_*`, `test_labels_added_*`, `test_common_annotations_*`, `test_the_reviewed_common_annotation_is_accepted` |

A mutation test of these controls (15 mutants, each disabling one rule in a copy of the verifier, run against the new tests) caught all 15. The
harness is a scratch script and is not committed.

Why the values matter, checked with real kustomize (`kubectl kustomize`, embedded v5.7.1, `VERIFIED` on plain Secret and Deployment
resources): `commonAnnotations` and `labels` are written onto every resource including a Secret, `includeSelectors: true` rewrites a
Deployment's `matchLabels`, and an annotation such as `argocd.argoproj.io/hook: PreSync` or `sync-options: Prune=false,Delete=false`
lands on the resource, where Argo CD reads it. That the same holds for the output of the ksops generator is `ASSUMED`: the
generator's output is a kustomize resource like any other, but it was not run (running it needs the age key).

Survey before writing the rules (read-only, `VERIFIED`): the 13 Applications use only `project`, `source`, `destination`, `syncPolicy`
and one `ignoreDifferences`; `destination` has exactly `server` and `namespace`; the only annotation is the sync wave; one has the
resources finalizer; 2 of the 13 have no `syncOptions` and 2 have no `retry`, so those are optional, not required. Of the 13 trees,
three carry `labels` or `commonAnnotations`, all with the reviewed values.

Parser-differential attacks run by the builder against `c4ccb61` (15 cases, throwaway copies, same result under the pure-Python YAML
loader): 11 caught; 4 missed and judged not exploitable (`ASSUMED`, Argo CD matches plugin names and `kind` exactly): plugin name
`'ksops '`, `KSOPS`, a list-valued name, and `kind: application`. A 6000-deep nested-bracket file crashes the libyaml C parser (process
death, a non-zero exit, so fail-closed but with no message).

## Limits and what remains

- EG8 is not yet `PASS`. It needs a CI run that executes both commands on the merge commit, and the owner's recorded
  decision (O46 records it). This file is not that CI run.
- The verifier is static. It does not prove what the cluster runs; D3 revalidation covers that. Argo CD-side behaviour
  behind discovery routes A2, A3 and A5 to A7 was not tested live (the reviewer's note stands).
- The checks do not stop a reviewed input being replaced by a different file sealed to the public recipients: the MAC proves
  integrity, not authorship. Change control on `main` (0 required approvals) is the owner's decision and is unchanged.
- Owner recommendations from the review that this change does not do: restore a required approval or code-owner review on
  `gitops/**`, `ksops` generators, `*.enc.yaml` and `.sops.yaml`; add `namespace: veridex-workers` to the
  `temporal-nats-workers` kustomization; give the mover its own pull Secret; narrow its `MSG.GET` grant; add a CMP
  `init` validator so the sidecar enforces the tree rules itself.
- Discovery scans `gitops/` and `kubernetes/`, and now also walks every kustomization reachable from ANY Application
  (not only the `ksops` ones) and fails if a base or resource leaves `kubernetes/`, is remote or missing, or is not a
  scanned manifest. The first version of this file claimed discovery was complete without that walk; the second review
  showed the claim was false (N2), and this paragraph replaces it. Completeness still depends on Argo CD and kustomize
  reading the same files the verifier reads, which is tested only through the cases below, not live.
- A directory holding two kustomization files (B5) is not flagged: kustomize refuses to build it (`VERIFIED` on the
  kubectl-embedded kustomize v5.7.1). The sidecar's kustomize is the one bundled in the pinned `viaductoss/ksops` image
  and its version is `UNKNOWN`.
- The sidecar runs `kustomize build --enable-alpha-plugins --enable-exec .` without `--load-restrictor`
  (`ansible/roles/argocd-bootstrap/templates/ksops-repo-server-overlay.yaml.j2`), so kustomize's default restriction on
  files outside the build root applies. The verifier no longer relies on that for ksops trees: resource files and
  directories must stay inside the reviewed tree.
- The tests copy `gitops/` and `kubernetes/` (about 4 MB) per case and take 57 s to 171 s locally depending on load; the CI
  duration on a Linux runner for the previous commit was 7 m 46 s for the whole required job, which has a 15-minute timeout.
