# Platform facts

> DRAFT. Carried from the platform facts of guide v0.5 Section 15 (from `AGENTS.md` 2.1). Tier B file. Each fact is a claim to verify before relying on it (guide 12.12). A fact with no date has not been re-verified.

| Fact | Last verified |
|---|---|
| netcup vLAN: no DHCP. Addresses come from `10.2.0.0/16` with a `/16` mask. | not dated |
| Host / vLAN MTU is 1500. | 2026-09-12 |
| Cilium uses VXLAN. WireGuard encrypts only. | not dated |
| `cilium_mtu` is 0. The Helm key is uppercase `MTU`; `--set mtu=` is accepted and silently discarded. Pods cross nodes at about 1354 bytes, so large single-datagram UDP can be dropped silently. | not dated |
| Cilium needs `k8sServiceHost` and `k8sServicePort: 6443`. | not dated |
| Recovery targets: RPO at most 1 hour, RTO at most 30 minutes. Targets, not measured results. | not dated |
| The recovery runbook `docs/data-plane/backup-dr-runbook.md` is not written. Recovery is unproven until it exists and a drill is recorded. | not dated |
