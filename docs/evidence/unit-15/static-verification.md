# Unit 15 SOPS + age verification

Captured UTC: 2026-09-21T01:01:40.590680+00:00
Expected revision: `static-only`

| Check | Verdict | Detail |
| --- | --- | --- |
| .sops.yaml has exactly two age recipients | PASS |  |
| canary is encrypted to both configured recipients | PASS | recipients=2 |
| canary contains only encrypted values | PASS |  |
| validation Application explicitly opts into ksops | PASS |  |
| validation Application targets the canary directory | PASS |  |
| validation Application tracks main | PASS |  |
| ksops opt-in is allowlisted to one reviewed Application | PASS | ['gitops/infrastructure/sops-age-validation.yaml'] |
| only the ksops executable is requested | PASS |  |
| generator inputs are existing encrypted YAML files | PASS | ['./canary-secret.enc.yaml'] |
| Service selector matches canary pod labels | PASS |  |
| canary has readiness and liveness probes | PASS |  |
