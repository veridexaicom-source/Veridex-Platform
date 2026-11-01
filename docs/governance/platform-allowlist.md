# Platform allowlist

Tier A file, pinned in the agent-contract manifest (guide 4.6, 8.5.2). Guide 11.2 points here.

Logs and telemetry streams may be read as a standing read only for these namespaces (guide 11.1.2, 11.1.6):

- `kube-system`
- `argocd`
- `cert-manager`
- `cnpg-system`
- `longhorn-system`
- `site`
- `veridex-policy-test`

`monitoring` is deliberately not listed: its namespace manifest is labelled `veridex.io/data-classification: restricted`, and Loki and Grafana pods can echo tenant data.
