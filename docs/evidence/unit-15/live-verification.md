# Unit 15 SOPS + age verification

Captured UTC: 2026-09-21T01:44:42.731233+00:00
Expected revision: `f6e3f7be8775afd1240e7d116272c8b092e02aa1`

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
| target cluster identity and node readiness | PASS | ['veridex-agent-1', 'veridex-agent-2', 'veridex-server-1', 'veridex-server-2', 'veridex-server-3'] |
| sops-age-validation Application exists | PASS |  |
| sops-age-validation is Synced and Healthy | PASS | {"sync": {"comparedTo": {"destination": {"namespace": "veridex-policy-test", "server": "https://kubernetes.default.svc"}, "source": {"path": "kubernetes/cluster/sops-age-validation", "plugin": {"name": "ksops"}, "repoURL": "https://github.com/caribrefresh-source/Veridex-Platform.git", "targetRevision": "main"}}, "revision": "f6e3f7be8775afd1240e7d116272c8b092e02aa1", "status": "Synced"}, "health": {"lastTransitionTime": "2026-09-21T01:44:22Z", "status": "Healthy"}} |
| Application reconciles the expected revision | PASS | f6e3f7be8775afd1240e7d116272c8b092e02aa1 |
| repo-server is available with ksops sidecar | PASS | ['argocd-repo-server', 'ksops'] |
| age key volume is mounted only by ksops | PASS |  |
| canary Deployment is available | PASS |  |
| Service exists with ready EndpointSlice | PASS | endpoints=1 |
