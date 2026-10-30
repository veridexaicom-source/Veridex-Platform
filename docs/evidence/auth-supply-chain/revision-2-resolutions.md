# AUTH-SC-1 revision 2: where each plan pass 1 finding is answered

Planner note, not a review. It says what the planner changed and where, so the confirming passes can check it. It rates nothing and closes nothing: only the raising role closes a finding, by a later pass. Findings are those posted on pull request 776 for head `9d80dfe98dfd079c6f67310fcc1ce6e16f74dcbb`. Section names refer to `plan.md` revision 2.

| Finding | Change in revision 2 |
| --- | --- |
| R1-01, S1-02 | New "Who stops what" table: `Fast validations` (required, `enforce_admins` on) blocks the merge for S2; `build-scan` blocks publishing and an agent merge, not the owner; S4 is a review gate. "Blocking" claims removed. Making a job required is left to the owner. |
| R1-02, S1-03, S1-09 | Repo-wide checks moved to `Fast validations` (runs on every pull request). Pin check is `check-workflow-policy.py`, a PyYAML parser, not a grep. BT3 and BT4 gain a docs-only pull request and a `ci.yml`-only pull request, plus evasion forms. Editing the check away: owner-only merge, stated as procedural. Residual (a 40-hex SHA from a fork) is not claimed closed. |
| R1-03 | BT6 compares the SBOM with the linked module set of the three shipped binaries. |
| R1-04 | `govulncheck -mode=binary` on the binaries extracted from the image; BT2 compares `go version -m` with the Dockerfile builder version. Baseline clearing is stated as separate Tier A bumps that PR-D waits for. |
| R1-05 | S1 and BT10: author session rewrites the Dependabot body to the template; test shows fail then pass. A lint change is not proposed. |
| R1-06 | "Suppression" design choice: fix, expiring ignore entry with a ledger row, or an owner-merged report-only pull request. |
| R1-07 | BT7 and BT9 are scripted. BT1 and BT8 use no production or scratch image: negative controls with `cosign verify` and a pull request run that never has `push` or `sign`. |
| R1-08 | Dockerfile is unchanged; manual base bumps replace "add the tag". |
| R1-09, S1-06 | Heading removed; rollout says report-only first. `sign` authenticates with `docker login` in its own job. `concurrency` cancels only pull request runs; `sign` uses the digest only (BT11). |
| R1-10 | Plan is still longer than two pages (about 2,260 words); reviewers may judge whether that matters. |
| R1-11 | gitleaks, trivy, syft, cosign named; verify states the issuer; the tool version table has a quarterly owner review. |
| S1-01 | `publish` split into `build-scan` (no write, no OIDC), `push` (`packages: write` only) and `sign` (`id-token` and `packages`, only checksum-pinned `cosign`). `persist-credentials: false`. BT7 includes assertions inside `build-scan`. |
| S1-04 | New S4 workflow checks changed digests; BT1 covers an unsigned digest and an older signed digest. It is not a required check, and the plan says so. |
| S1-05 | Rollback lists the reverse order and the owner's typed reason for an urgent unsigned deploy. |
| S1-07 | Tool named; range is `base..head` on pull request events; the push event with an all-zero `before` is skipped; the scan runs in `Fast validations`, whose working directory is the repository root, with full history. |
| S1-08 | A "Protected gates" paragraph states each gate's pass condition; the contradicting heading is gone. |
| S1-10 | Database trust stated as an accepted assumption; replay handled by the descendant check in S4. |
