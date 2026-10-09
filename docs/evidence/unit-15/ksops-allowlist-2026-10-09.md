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
  - Static mode now has 15 checks (was 12). The plan and `docs/security/sops-age.md` still say 12; those texts are not
    revised here.
- `tests/test_verify_sops_age.py` (C4): 38 new tests against a copy of the real reviewed trees, one per reviewer case
  A2 to A14 plus A15 and A16, and more (see below). 51 tests in the file.
- `.github/workflows/ci.yml` (C5): step "Verify the ksops allowlist and its adversarial tests" in the required
  `Fast validations` job, with no path filter. PyYAML is already installed there by an earlier step.
- `docs/security/secret-register.yml` (C6): the `veridex-workers` `ghcr-pull` entry no longer says no other pod uses it.

## Commands and results (local, Windows, Python 3.11, PyYAML 6.0.2 with libyaml)

| Command | Result |
| --- | --- |
| `python3 scripts/verify-sops-age.py` | 15 of 15 checks passed, 1.3 s |
| `python3 -m unittest tests/test_verify_sops_age.py` (the CI command) | 51 tests, OK, 60 s |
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
- The verifier scans `gitops/` and `kubernetes/` only. It stays complete only while every Application source is the root
  `gitops` directory or under `kubernetes/`; the discovery check now fails if one is not.
- Running the verifier needs about 1.3 s locally and the tests about 60 s; the CI duration on a Linux runner is not yet measured.
