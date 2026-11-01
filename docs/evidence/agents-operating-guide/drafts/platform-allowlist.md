# Platform allowlist

> DRAFT. Carried from the namespace list in guide point 11.2. Tier A file: add it and pin it in the agent-contract manifest before adoption.

Logs and telemetry streams may be read as a standing read only for these namespaces (guide 11.1.2, 11.1.6):

- `kube-system`
- `argocd`
- `cert-manager`
- `cnpg-system`
- `longhorn-system`
- `site`
- `veridex-policy-test`

`monitoring` is deliberately not listed: its namespace manifest is labelled `veridex.io/data-classification: restricted`, and Loki and Grafana pods can echo tenant data.
