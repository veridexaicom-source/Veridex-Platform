# Auth Service supply-chain controls (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-SC-1`, revision 2, `DRAFT`. Authorizes nothing. Revision 2 answers plan pass 1 (Reviewer R1-01 to R1-11, Security Reviewer S1-01 to S1-10); the map is `revision-2-resolutions.md` in this folder. |
| Tier | A (lean operating guide 2A). It changes `.github/`, workflow permissions, image signing, a `scripts/check-*` validator and the deploy review. Outside the app lane (guide 2B.1). The owner alone merges every pull request below. |
| Author | Planner/Coder session, Claude Sonnet 5.5, 2026-10-30, `origin/main` `6ac3d291`; revision 2 same day. |
| Unit | Additive change to unit 51 (Auth Service); image `ghcr.io/veridexaicom-source/veridex-auth-service`, public, published by digest. |

## What changes and why

`VERIFIED` on `origin/main`: no dependency or vulnerability scan, secret scan, SBOM or signature exists for the Auth Service (nothing under `.github/` matches govulncheck, trivy, gosec, codeql, cosign, syft, grype, gitleaks, sbom, attest or dependabot; no `dependabot.yml`). Nothing proves that the digest in `deployment.yaml` came from a `main` run. Branch protection requires 9 contexts, including `Fast validations`, which runs on every pull request; `Test (unit + integration, -race)` is not required and the workflow is path-filtered.

| Item | Change |
| --- | --- |
| S1 Dependabot | `.github/dependabot.yml`: `gomod` and `docker` for `services/auth-service`, `github-actions` for `/`. Version updates grouped, monthly, low PR limit; security updates immediate. Every `go.mod`/`go.sum` bump is Tier A. The Dockerfile is not changed: if Dependabot cannot update digest-only `FROM` lines (`ASSUMED`), base images are bumped by manual Tier A pull requests that the image scan (S3) prompts. Dependabot bodies fail `lint-pr-governance.py` (required via `Fast validations`); the pull request's author session rewrites the body to the template before ready (BT10). |
| S2 Repo-wide checks, in `Fast validations` | (a) New `scripts/check-workflow-policy.py` with unit tests parses every workflow with PyYAML (quoting and flow style cannot evade it) and fails on: any `uses:` (step or reusable workflow) that is not `./` and not `@<40 hex>`; `docker://` without `@sha256:`; `id-token: write` outside job `sign` of `auth-service.yml`; `packages: write` outside jobs `push` and `sign`; any action other than SHA-pinned `actions/checkout`, `actions/download-artifact` or `actions/upload-artifact` in a job holding a write permission; any `actions/checkout` in such a job without `persist-credentials: false`; `push` or `sign` without a `main`-only `if:`. Its `--base` mode checks that every step of job `test` in the base file is still present, unchanged and in order. (b) `gitleaks` (checksum-pinned release binary) over the pull request's commit range `base..head`, using the full history the job already fetches. Both run on every pull request, whatever paths change. |
| S3 Image pipeline, `auth-service.yml` | Job `test` unchanged. `publish` becomes three jobs. `build-scan` (pull requests and `main`; `contents: read` only; checkout with `persist-credentials: false`): builds the image with the existing command and labels; scans it (`trivy`, fail on fixable high/critical); runs `govulncheck -mode=binary` on `server`, `migrate` and `auditworm` extracted from the image, so findings are judged on the toolchain that builds it; makes a CycloneDX SBOM (`syft`); saves the image as an artifact; records its image ID. `push` (`main` only; `packages: write`; no checkout): loads the artifact, fails unless the image ID equals the scanned one, then `docker push`, prints the digest. `sign` (`main` only; `id-token: write`, `packages: write`; no checkout, no scanner): `docker login` with the job token, then `cosign sign` and `cosign attest --type cyclonedx` by digest only, then `cosign verify` for both with the exact identity `https://github.com/veridexaicom-source/Veridex-Platform/.github/workflows/auth-service.yml@refs/heads/main` and issuer `https://token.actions.githubusercontent.com`. `concurrency` cancels only pull request runs, so a later push cannot stop `push` before `sign`. |
| S4 Digest check for deploy pull requests | New workflow `verify-image-signature.yml`, run on pull requests that change `kubernetes/applications/auth-service/**`. For each changed digest: `cosign verify` (identity and issuer as above, checksum-pinned binary); the signed commit equals the image's `org.opencontainers.image.revision`; and it is a descendant of the revision of the digest pinned on the base (no replay of an older signed image). |
| S5 Guide | Guide 2B.8 deploy review requires the S4 result green or a typed owner reason in the pull request. |

## Who stops what (stated plainly)

| Control | Stops a merge | Stops a publish |
| --- | --- | --- |
| S2 policy check, secret scan | Yes: `Fast validations` is required and `enforce_admins` is on (`VERIFIED`, branch protection), so the owner cannot merge past a failure | n/a |
| S3 `build-scan` | Only an agent merge of a lane pull request (guide 2B.7 needs every check that ran to succeed). The owner is not stopped: the job is not required | Yes (`push` needs it) |
| S4 digest check | No. It is not required (path-filtered); it is a gate in the 2B.8 review and the owner-only deploy merge | n/a |

Editing a check away is stopped only by the owner-only merge of `.github/` and `scripts/check-*`. Code-owner review is not required today (`VERIFIED`: branch protection, approvals 0), so that rule is procedural. Making `build-scan` or S4 required needs a branch-protection change and a skip strategy for path-filtered workflows; it is the owner's call and a separate pull request, not part of this plan.

## Design choices

- **Write-permission jobs hold no scanner.** `push` and `sign` run only the Docker CLI, first-party artifact actions and, in `sign`, checksum-pinned `cosign`. Scanners and the SBOM tool run in `build-scan`, which has no registry write and no OIDC token (BT7).
- **Tools** are fixed-version release binaries (gitleaks, trivy, syft, cosign) with a recorded SHA-256 from the upstream checksum file, and `govulncheck` from its module at a pinned version (Go checksum database). Versions are at least 14 days old and checked against upstream before citation (`ASSUMED` until build). A version table with a "checked on" date sits in the workflow header; Dependabot cannot bump them, so the owner reviews it quarterly (accepted gap).
- **Keyless signing**: no secret, no key custody. Each signature writes a public Rekor entry naming the repository and workflow. The image's source label already names the repository (`VERIFIED`), but the repository is private, so the owner accepts this knowingly at approval. The scanner vulnerability database is downloaded at run time and is outside the checksum pin (accepted trust assumption).
- **Suppression**: a finding is fixed, or listed in `services/auth-service/.trivyignore.yaml` with the CVE, an expiry of at most 30 days and a ledger row; an expired entry fails the scan. `govulncheck` has no ignore path. A scanner outage or an urgent fix that a finding blocks is handled by an owner-merged pull request that makes that one step report-only, with the reason in the pull request.
- **Report-only first.** Until PR-D, the scan steps of `build-scan` carry `continue-on-error: true`; SBOM, signing and S2 are enforced from the start.

## Left out

- Signature enforcement at cluster admission: the cluster uses native `ValidatingAdmissionPolicy` objects, which cannot verify signatures; a verifier is a new operator, outside the approved stack and a Section 12 trigger. It needs its own plan and a stack decision.
- CodeQL and secret-scanning push protection (paid on private repositories, `ASSUMED`); other services; SLSA provenance; reproducible-build proof; pen test and compliance evidence.
- Any change to the Dockerfile, application code, manifests or branch protection.
- Clearing today's baseline. The Reviewer ran `govulncheck` on a different toolchain and saw reachable module findings (`x/net`, `x/text`); the exact list at the image's toolchain is `UNCONFIRMED`. The fixes are `go.mod`/`go.sum` bumps, each its own Tier A pull request outside this plan; PR-D waits for them.

## Assets and trust boundaries

Assets: the image digest, its signature and SBOM; `go.sum`; the repository history. Boundaries: repository to GitHub Actions; each job to the next (artifact); `push`/`sign` to GHCR and Sigstore (Fulcio, Rekor); downloaded binaries to the runner; Dependabot to the repository. No new secret, no cluster access.

## Protected gates and bypass tests

Gates (pass condition): workflow policy check, 0 violations on `main` and every BT4 form rejected; `build-scan`, 0 fixable high/critical after PR-D and BT6 holds; `sign`, `cosign verify` exits 0 and the negative controls of BT1 exit non-zero. The gate tests (unit tests of `check-workflow-policy.py`, BT1 to BT11) are written by an implementer independent of the builder (guide 2A.4). Tests run on throwaway branches that are never merged and push nothing to GHCR: a pull request run never has `push` or `sign`.

| ID | Case | Test | Expected |
| --- | --- | --- | --- |
| BT1 | Foreign or unsigned image accepted | After the first `main` run: `cosign verify` and attestation verify on its digest pass. Negative controls: wrong ref, wrong workflow path, wrong issuer each exit non-zero. S4 on a pull request that sets an unsigned digest, and on a signed digest older than the pinned one | Controls fail; S4 fails both |
| BT2 | Vulnerable dependency or stdlib | Branch pinning a module with a known reachable CVE; compare `go version -m` of each shipped binary with the Dockerfile builder version | `build-scan` fails (once blocking); versions equal |
| BT3 | Secret committed, then removed | Pull request events: secret in commit 1, removed in commit 2; a pull request touching only `docs/`. Push event with all-zero `before` | First two fail; the push event is skipped with a message (the pull request scan is the gate) |
| BT4 | Unpinned action | Unit tests: tag, branch, short SHA, quoted key, flow style, `docker://image:tag`, reusable workflow `@v1`; `./` allowed. A pull request changing only `ci.yml` | Each rejected; `ci.yml`-only pull request fails |
| BT5 | Tampered tool | Wrong SHA-256 for each downloaded binary | Fails before the binary runs |
| BT6 | SBOM omits dependencies | Linked set from `go list -deps -f '{{with .Module}}{{.Path}}{{end}}' ./cmd/server ./cmd/migrate ./cmd/auditworm` (the Reviewer counted 71 today; recorded, not hard-coded) against SBOM components | Linked set is a subset of the SBOM |
| BT7 | Excess token scope | Policy check rules of S2; an assertion step in `build-scan` fails if `ACTIONS_ID_TOKEN_REQUEST_URL` is set or `.git/config` holds a token | 0 violations; assertions pass |
| BT8 | Vulnerable image pushed | Pull request pinning an old base digest | `build-scan` fails; `push` and `sign` never run on a pull request |
| BT9 | Existing test weakened | `check-workflow-policy.py --base` on job `test` | Base steps all present, unchanged, in order |
| BT10 | Dependabot body | Run `lint-pr-governance.py` on a Dependabot-shaped body, then on the rewritten body | Fails, then passes |
| BT11 | Cancel or re-run | Second push to `main` during `publish`; re-run of the same SHA | First run completes; `sign` reference matches `@sha256:[0-9a-f]{64}$`, never a tag |

## Section 12 view

- **Current state:** `auth-service.yml` has `test` (`contents: read`) and `publish` (`packages: write`); no other workflow publishes the image; the pinned digest predates signing and stays unsigned until replaced.
- **Blast radius:** the Auth Service workflow, `Fast validations` (every pull request, a few seconds to a minute more), one new workflow. No cluster object. Main risk: a broken scanner stops publishing, so a security fix cannot ship until the owner merges a report-only pull request.
- **Failure modes:** scanner database unreachable (fails closed after one retry; re-run or report-only pull request); Sigstore down after `push` (unsigned public digest; S4 refuses it; re-run signs the digest it pushes); cancelled run (handled by `concurrency`); Dependabot volume (grouping, limit); a new finding on an unchanged tree (the scan working).
- **Validation:** BT1 to BT11; green draft-pull-request run and `main` run; `actionlint` if available locally (`ASSUMED`).
- **Recovery test:** none; no stateful component. Signatures and Rekor entries are append-only; a revert leaves them, harmlessly.
- **Rollback:** revert in reverse order: PR-F, PR-E, then PR-D, PR-C, PR-B, PR-A. Reverting PR-C or PR-D before PR-E leaves S4 refusing digests that no longer get signed. An unsigned urgent deploy needs the owner's typed reason in the deploy pull request.

## Cost

`ASSUMED` until the first run: `Fast validations` +<1 minute; `build-scan` 4 to 7 minutes on each Auth Service pull request (a Docker build and scans, new) and on `main`; `push` and `sign` about 2 minutes on `main`. Dependabot pull requests each run CI. The first runs record real figures; the monthly cost report tracks them.

## Rollout (each its own Tier A pull request, owner-merged)

- **PR-A** `dependabot.yml`. Needs the owner to enable Dependabot alerts and security updates.
- **PR-B** `check-workflow-policy.py` + tests, and S2 in `Fast validations`. Policy check blocks at once (the tree passes today, `VERIFIED` by reviewers); the secret scan stays report-only until a full-history baseline is triaged, then blocks in this pull request. A real secret found is rotated by the owner.
- **PR-C** `auth-service.yml` split (S3), scan steps report-only, SBOM and signing enforced; first signed digest verified and BT1 recorded.
- **PR-D** scans blocking, after the baseline is fixed by separate bumps or each leftover has a ledger row and an expiring ignore entry.
- **PR-E** `verify-image-signature.yml` (S4). **PR-F** guide 2B.8 (S5; check that its "main publish job" wording still fits the three jobs).

## Owner authorizations needed

- A typed OK before any branch changing `.github/` is pushed (AGENTS.md Section 12). This plan's branch is docs only.
- Owner merge of PR-A to PR-F. Enabling Dependabot alerts. Acceptance of the public Rekor entry and of the run-time database trust.
- A ledger row for each accepted finding or ignore entry; later, a stack decision for admission enforcement.
- No credentialed read, tenant-data read or cluster mutation.

## Maturity claim

None. After the reviews confirm the plan, Specified may be dated for unit 51's supply-chain capability. Verified needs BT1 to BT11 recorded and a reviewer who is not the builder.
