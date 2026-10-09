# Unit 15 D8 — independent security review brief (2026-10-08)

Role: this brief is written by the builder for an independent reviewer. The reviewer must not be the
builder's session. When practical, use a different model; state the real model in the verdict.
The reviewer is read-only: no cluster access, no secret files, no key material, no decryption.

Governing records: ledger row O46 (owner decision), `docs/Engineering Documents/unit-15-sops-age-plan.md`
deliverable D8 and exit gate EG8, and `docs/governance/review-checklist.md`.

## Decision under review

Whether two Argo CD Applications may be added to `KSOPS_APPLICATIONS` in `scripts/verify-sops-age.py`:

| Application | Manifest | Path it renders | Its one encrypted input |
| --- | --- | --- | --- |
| `temporal-workers` | `gitops/applications/temporal-workers.yaml` | `kubernetes/applications/temporal-workers` | `ghcr-pull.enc.yaml` (image pull token) |
| `temporal-nats-workers` | `gitops/applications/temporal-nats-workers.yaml` | `kubernetes/applications/temporal-nats-workers` | `nats-jetstream-credentials.enc.yaml` (dead-letter mover NATS password) |

Adding an entry is a security review, not a convenience edit: `ksops` is the only way an Application makes
`argocd-repo-server` decrypt with the cluster age key. Removing the opt-in is not an option, because both
render `.enc.yaml` inputs and their Secrets would disappear (`prune: true`). The question is only whether
these two are safe to allow.

## What the builder already checked (read-only, on `main` at 2026-10-08; re-check, do not trust)

- Plugin is exactly `{"name": "ksops"}`, project `veridex`, `targetRevision: main`, no env or parameters.
- Each `ksops-generator.yaml` requests only `exec: path: ksops` and lists one input file.
- Each kustomization has `generators: [ksops-generator.yaml]` and no transformers or patches.
- Each input is a `Secret` in `veridex-workers`, sealed to both `.sops.yaml` recipients, has a MAC, and
  every value under `stringData` starts with `ENC[`.
- Both inputs have entries in `docs/security/secret-register.yml`.
- `python3 scripts/verify-sops-age.py` passes 11 of 12; the one failure is exactly these two Applications.
  `pytest tests/test_verify_sops_age.py` has one failure, the same cause.

These are the same controls applied to the 13 Applications already on the allowlist. Passing them is
necessary, not sufficient.

## Questions the reviewer must answer, each with evidence

1. **Shape.** Does each Application match the reviewed shape of the allowlisted ones (see the comment
   block above `KSOPS_APPLICATIONS`)? Name any difference.
2. **Secret blast radius.** What can each Secret do if it leaks?
   - `ghcr-pull`: a GitHub classic token, `read:packages` only, expiry per `docs/security/secret-register.yml`.
     Which packages can it read, and is the account scoped to this repository's images?
   - `nats-jetstream-credentials`: which NATS user, which subjects and streams, and does the NATS user
     configuration limit it to the dead-letter mover's needs?
3. **Who can change the inputs.** Both Applications track `main` with automated sync. What stops a
   changed generator, or a swapped encrypted file, from reaching the repo-server sidecar? Check the
   branch protection and required checks live (`gh api`), not from memory; the builder's notes say
   required approvals were set to 0 on 2026-10-08, which is `DOCUMENTED` only.
4. **Reach of the sidecar.** The `veridex` AppProject (`gitops/projects/veridex.yaml`) allows sources from
   this repo only. Does anything in it let these two Applications place secrets outside `veridex-workers`
   or create cluster-scoped objects they do not need?
5. **Failure behaviour.** With `prune: true` and `selfHeal: true`, what is deleted if a render fails or
   the cluster key is unavailable? Is that already true of the allowlisted Applications?
6. **Completeness of the allowlist check.** Does `ksops_applications()` in `scripts/verify-sops-age.py`
   find every route to the plugin (Application `source` and `sources`, ApplicationSet templates)? Is a
   route through a kustomize generator inside a non-`ksops` Application covered or not? The builder
   counted 15 directories containing a `viaduct.ai/v1` generator against 13 allowlisted Applications plus
   these two; confirm or refute.
7. **CI step design (for the later build PR).** Will the proposed CI step (verifier plus its test, path
   filtered on `gitops/**` and `scripts/verify-sops-age.py`) fail closed on a new unlisted Application?
   Is the allowlist-then-CI ordering safe (the allowlist entries and the CI step must ship in one PR, or
   CI goes red)?

## Rules for the review

- Label every claim `VERIFIED`, `DOCUMENTED`, `ASSUMED` or `UNKNOWN` per `.claude/CLAUDE.md` section 1.
- Reproduce, do not trust: on your own checkout of `main`, run these and state the commit:

  ```
  python3 scripts/verify-sops-age.py
  python3 -m pytest -q tests/test_verify_sops_age.py
  ```
- Do not read `.sops.yaml` private keys, `*.key` files, Bitwarden, or any decrypted Secret. Reading
  encrypted files and their `sops` metadata is allowed.
- Try to break it: propose at least two adversarial cases (for example a third unlisted Application, a
  generator that requests a second executable) and say whether the verifier would catch each.
- Do not edit the repository. Report findings only.

## Verdict format

Write the verdict to `docs/evidence/unit-15/d8-review-verdict-<UTC date>.md` (the builder commits it):

| Field | Value |
| --- | --- |
| Reviewer model (verified, not assumed) | |
| Repository commit reviewed | |
| Verdict | `PASS` (add both) / `PASS WITH CONDITIONS` (list them) / `FAIL` (list why) |
| Findings | numbered, each with label and evidence |
| Adversarial cases tried | list, with result |
| Conditions before the allowlist PR | list, or none |

A `PASS` lets the builder open the single build PR (two allowlist entries citing the verdict, the CI step,
and `docs/evidence/unit-15/ksops-allowlist-<date>.md`). A `FAIL` leaves D8 open and the owner decides:
fix the Application, or move its secret elsewhere first.

This brief is not a review and records no maturity state.
