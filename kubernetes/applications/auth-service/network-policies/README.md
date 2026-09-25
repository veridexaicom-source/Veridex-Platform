# veridex-auth network policies (declared, not enforced)

Not referenced by `../kustomization.yaml` or any Argo CD Application: nothing
here is rendered or applied. They are the reviewed starting point for Gate 33,
which enforces them by moving them under a source path in a reviewed change.

Why they matter now: auth-service trusts `X-Forwarded-For` from
`TRUSTED_PROXY_CIDRS` (the whole pod network). Once enforced, only Traefik and
explicitly labelled callers (`veridex.io/auth-client: "true"`) can reach
auth-service at all, which narrows that trust to exactly those peers.

Label contracts:
- `veridex.io/auth-client: "true"` on any pod in veridex-apps, veridex-workers
  or veridex-ai that calls auth-service (JWKS, internal API, service tokens).
