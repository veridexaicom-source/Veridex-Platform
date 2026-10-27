# PR 766 Security Review, pass 5 (owner-allowed fifth pass)

- Role: Security Reviewer (fresh agent session, not a fork); brief quoted in the verdict
- Tier: A
- Head commit: 0b6faa4b1f0fe74e2a059dc157c586d249aca428
- Date: 2026-10-27
- Verdict: CHANGES REQUIRED (material: S5-1 only)
- Checks at head: lane, adapter, agent contract and PR governance tests 502 passed; adapters PASS; agent contract PASS; standard bundle PASS; PR body lint PASS
- Pass 4 status: R4-1, S4-5, S4-7 closed; S4-3, R4-3, R4-4 mostly closed; S4-1, S4-2, S4-6 partly closed; S4-4, R4-2, R4-5 open by design and disclosed.

| ID | Severity | Summary |
|---|---|---|
| S5-1 | medium | Lane code that operator scripts run on the workstation is still in the lane: `internal/livecheck` (run by `scripts/Invoke-Unit51LiveChecks.ps1` with a live token and the break-glass kubeconfig path) with `internal/testutil/softauth`, and `internal/worm` and `internal/model` (imported by the excluded `internal/wormjob`, run locally by `scripts/New-AuditWormBucket.ps1`). |
| S5-2 | low | In `ci.yml` fast-validation, `apps/site` code runs before the plan validators in the same job, so it could fake their results through `GITHUB_PATH`; the readiness run cannot detect a faked result. |
| S5-3 | low | A lane `.gitattributes` (`*.go -diff`) hides added lines from the content tripwire. |
| S5-4 | low | The content tripwire is bypassed by concatenation, binary files and an added line starting with `++ `. |
| S5-5 | low | The marker counts in an indented code block, a fence closed by `~~~`, and text joined with U+2028. |
| S5-6 | low | `eslint.config.js`, postcss configs and `.gitmodules` in lane paths are not excluded. |
| S5-7 | info | `nats-jetstream/cmd/drill` is in the lane; it is an in-cluster Job image, covered by 2B.8. |
