# Auth Service supply-chain controls (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-SC-1`, revision 1, `DRAFT`. This plan authorizes nothing. |
| Tier | A (lean operating guide Section 2A). It changes `.github/`, workflow permissions and image signing. It is not in the app lane (guide 2B.1 excludes `.github/`, `go.mod`, `go.sum`, `Dockerfile`). The owner alone merges every pull request below. |
| Author | Planner/Coder session, Claude Sonnet 5.5, 2026-10-30, on `origin/main` `6ac3d291`. Written under the guide's rule that the planner function may be any approved model. |
| Unit | An additive change to unit 51 (Auth Service). The image is `ghcr.io/veridexaicom-source/veridex-auth-service`, public, published by digest. |

## What changes and why

A review of `origin/main` found no dependency or vulnerability scanning, no secret scanning, no SBOM and no image signature for the Auth Service (`VERIFIED`: no match for govulncheck, trivy, gosec, codeql, cosign, syft, grype, gitleaks, sbom, attest or dependabot under `.github/`; no `dependabot.yml`). Today nothing proves that the digest in `kubernetes/applications/auth-service/deployment.yaml` came from the `main` publish run, and a vulnerable dependency reaches the image unseen.

| Item | Change |
| --- | --- |
| S1 Dependabot | New `.github/dependabot.yml` for `gomod` and `docker` in `services/auth-service` and for `github-actions` in `/`. Version updates are grouped and monthly with a low open-PR limit, because every `go.mod`/`go.sum` bump is outside the app lane and is a Tier A pull request. Security updates arrive at once. The Dockerfile pins base images by digest without a tag, which Dependabot may not update (`ASSUMED`; the build checks and, if so, adds the tag next to the digest). |
| S2 Source checks (in the existing `test` job) | After `go mod tidy -diff`: `govulncheck ./...` (pinned version, reachable findings only); a secret scan of the pull request's commit range (not only the head commit), so a secret added and later removed is still found; an action-pin check that fails when any `uses:` in `.github/workflows/` is not a 40-character commit SHA. The job name and every existing step stay exactly as they are (guide 2B.7 names this job). |
| S3 Image checks (in `publish`, before the push) | Scan the locally built image for vulnerabilities and fail on fixable high or critical findings. Generate a CycloneDX SBOM from the same local image. Both run before `docker push`, so a failing image is never published. |
| S4 Signature (in `publish`, after the push) | Keyless-sign the pushed digest and attach the SBOM as a signed attestation, with the GitHub OIDC identity of `auth-service.yml` at `refs/heads/main`. The job gains `id-token: write`. The step summary prints the digest, signature and SBOM reference. |
| S5 Verify before deploy | A separate process-document change adds `cosign verify` with that exact identity to the deploy review of guide 2B.8, so a digest with no valid signature is not deployed. |

Design choices, so the build need not ask:

- **No third-party action in the job that holds `packages: write` or `id-token: write`.** The workflow header states that rule, and a compromised action in such a job could mint tokens. Cosign, the scanner and the SBOM tool are fixed-version release binaries downloaded in a `run` step and checked against a SHA-256 recorded in the workflow; a mismatch fails the step. Only `actions/checkout`, already pinned, is used. `govulncheck` runs from its module at a pinned version, which the Go checksum database verifies.
- **Versions** are chosen at build, at least 14 days old, and checked against upstream release pages before they are cited (`ASSUMED` until then). The SHA-256 comes from the upstream checksum file.
- **Keyless, not a stored key.** It adds no secret and no key custody. Cost: each signature writes a public Rekor entry that names the repository and workflow. The image's source label already names the repository publicly (`VERIFIED`: `auth-service.yml`), so the owner accepts this at approval.
- **Blocking from the first merge, except while the baseline is unknown.** Findings that exist today are not known. The first build runs the tools on `main`, records the results, and fixes or lists them. Each step starts with `continue-on-error: true` and a dated TODO. The owner-merged pull request that removes it is the point at which the control starts to block (see Rollout).

## Left out

- **Admission enforcement of signatures.** The cluster admits with native `ValidatingAdmissionPolicy` objects (`VERIFIED`: `kubernetes/cluster/policies/`), which cannot verify signatures. A verifier such as Kyverno, Sigstore policy-controller or Ratify is a new operator with CRDs. It is not in the approved stack (AGENTS.md Section 6) and is an `AGENTS.md` Section 12 trigger. It needs its own plan and a stack decision row. Until then S5 is the control, and it is a review step, not an automatic one.
- Code scanning with CodeQL and GitHub secret-scanning push protection. On a private repository they need a paid plan (`ASSUMED`).
- The other services (`temporal-worker`, `nats-jetstream`). They reuse this pattern in later plans.
- Build provenance (SLSA), reproducible-build proof, and external pen test or compliance evidence.
- Any change to the Dockerfile, the application code, the manifests or branch protection.

## Assets and trust boundaries

- **Assets:** the published image digest and its signature; the Go dependency set (`go.sum`); the secret-free repository history; the GitHub OIDC identity.
- **Boundaries:** repository to GitHub Actions; the `publish` job to GHCR and to the Sigstore public services (Fulcio, Rekor); Dependabot's access to the repository; downloaded release binaries to the runner.
- No new repository secret, no cluster access, no change to who can push to GHCR beyond the existing job.

## Abuse cases and bypass tests

Each case must be refused or caught. The bypass tests are the protected gate tests (their implementer is a session other than the builder, guide 2A.4) and run on throwaway branches that are never merged.

| ID | Abuse case | Test | Expected |
| --- | --- | --- | --- |
| BT1 | An image not built by `main` is presented as the Auth Service | `cosign verify` with the real identity against (a) the signed digest and (b) a digest signed from a branch `workflow_dispatch` or not signed at all | (a) passes, (b) fails. Also: `publish` is skipped on a non-`main` ref (`if:` unchanged). |
| BT2 | A known-vulnerable dependency is added | Branch that pins a module version with a known reachable CVE | `govulncheck` fails the job once blocking |
| BT3 | A secret is committed, then removed | Branch with a fake token in commit 1 and its removal in commit 2 | The range scan reports commit 1 |
| BT4 | A workflow action is referenced by tag or branch | Branch with `uses: actions/checkout@v4` | The action-pin check fails; the current tree passes |
| BT5 | A tampered scanner or signing binary | Change the recorded SHA-256 of each downloaded binary | The download step fails before the binary runs |
| BT6 | The SBOM omits dependencies | Compare module paths in `go list -m all` with SBOM components | Every module is present |
| BT7 | Excess token scope | Reviewer reads the diff of every `permissions:` block | `id-token: write` appears in `publish` only; `test` stays `contents: read` |
| BT8 | A vulnerable image is pushed | Image scan on a locally built image with a vulnerable base layer | The job fails before `docker push` |
| BT9 | An existing test is weakened | `git diff` of the workflow shows only added steps in `test`, and the `go test -race` integration step is unchanged | No existing line removed or loosened |

## Section 12 view

- **Current state:** `auth-service.yml` has `test` (`contents: read`) and `publish` (`packages: write`). No other workflow publishes this image. The last published digest is pinned in `deployment.yaml` on both containers, and a contract test enforces that they match (`VERIFIED`).
- **Blast radius:** the Auth Service workflow only; no cluster object. If the new steps break `publish`, no new image is published, so a security fix cannot ship until the owner reverts or fixes the step. This is the main risk.
- **Failure modes:** scanner database download fails (the step fails closed after one retry; re-run; if it persists the owner merges a pull request that makes that one step report-only, with the reason in the PR); Sigstore is down after the push (the image is public but unsigned, and S5 says do not deploy it; re-run signs the digest, and a re-run that rebuilds gives a new digest that gets its own signature); Dependabot opens many pull requests (limit and grouping); a new finding appears on an unchanged tree (the scan is the control working; triage it).
- **Validation:** the bypass tests above; the workflow runs green on a draft pull request and on a `main` run; `actionlint` if available locally (`ASSUMED`).
- **Recovery test:** none needed. No stateful component changes. Signatures and Rekor entries are append-only, so a revert does not remove them, which is harmless.
- **Rollback:** revert the pull request. Dependabot: delete the file. Signed images stay valid. A step that must stop blocking is made report-only by an owner-merged pull request.

## CI cost

Estimates, `ASSUMED` until the first run: source checks add 1 to 2 minutes to the `test` job, whose integration suite dominates (timeout 45 minutes); image scan, SBOM and signing add 3 to 5 minutes to `publish`, which runs only on `main` pushes that touch the service. Dependabot pull requests each run the workflow. The first run records the real figures, and the monthly cost report (`docs/runbooks/github-actions-cost-review.md`) tracks them.

## Rollout (each step is its own Tier A pull request, owner-merged)

1. **PR-A, `.github/dependabot.yml`.** Needs the owner to enable Dependabot alerts and security updates in repository settings (an account setting, owner-only).
2. **PR-B, S2 in report-only mode** (`continue-on-error: true`), plus the baseline results recorded in `docs/evidence/auth-supply-chain/`.
3. **PR-C, S3 and S4** with scan failures report-only for the first main run; first signed digest verified by `cosign verify` and BT1 recorded.
4. **PR-D, flip to blocking** after the baseline is fixed or each remaining finding is an owner-accepted risk with an expiry (a ledger row, in the same pull request, guide 2A.6).
5. **PR-E, S5** in the operating guide (a Tier A process-document change; it touches the deploy review procedure and so pins and rows must move with it).

## Owner authorizations needed

- A typed message OK before any branch that changes `.github/` is pushed (AGENTS.md Section 12). A docs-only branch carrying this plan needs none.
- Owner merge of PR-A to PR-E, as each changes `.github/` or the guide.
- Enabling Dependabot alerts and security updates (repository setting).
- Acceptance of the public Rekor entry (S4), at plan approval.
- A ledger row for each finding accepted instead of fixed, and, later, a stack decision for admission enforcement. Neither is part of this plan.
- No credentialed read, tenant-data read or cluster mutation is needed.

## Maturity claim

None. After the plan review confirms it, the Specified cell of unit 51's supply-chain capability may be dated. Coded and later states follow the pull requests above; Verified needs BT1 to BT9 recorded and a reviewer who is not the builder.
