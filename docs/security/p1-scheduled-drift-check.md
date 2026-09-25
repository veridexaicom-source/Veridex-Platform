# P1: scheduled drift check for the O10 guard (G14-B11)

**State: receiver PASS, drift check NOT BUILT** (2026-09-25). Previously
BLOCKED, no human notification receiver (2026-09-22).

The receiver now exists: P0 alerts reach the owner's phone through Grafana
IRM, tested live on 2026-09-25
(`docs/evidence/gates/gate-14/p1-receiver-test-2026-09-25.md`). The next
section describes the state before that. What remains is the decided design
below: the CronJob, its read-only identity, the missed-run alert and the
interval. G14-B11 stays open until they are built and tested.

P1 is a Gate 14 closure prerequisite and the alert branch of decision O11:
within 600 seconds of unauthorized guard drift, either the guard is restored
and that restoration is verified, or a high-severity actionable incident alert
is **successfully delivered**.

## Why it is blocked

`VERIFIED` 2026-09-22, read-only, from the live `monitoring/alertmanager-config`
ConfigMap: all five receivers (`default`, `page`, `ops-urgent`, `ops`,
`review`) deliver to one webhook, `http://alert-sink.monitoring.svc:9095/`,
which writes each alert as a JSON line to stdout, collected by Fluent Bit into
Loki. The configuration says so itself: the receivers are deliberately no-op,
because no external notification channel is approved or configured.

A firing alert is therefore visible in Alertmanager's API and searchable in
Loki, but **nothing reaches a human**. O11 requires delivery, so P1 cannot be
satisfied by scheduling a check against the current alert path.

Per the owner's instruction, no destination was created or assumed.

## Decided design, to build once a receiver exists (owner decision, 2026-09-22)

- **Where it runs: an in-cluster CronJob.** A self-hosted runner would make
  monitoring depend on the operator workstation, the SSH tunnel and the runner
  being up. A CronJob queries the API server locally and keeps working while
  the workstation is offline.
- **Identity:** a dedicated ServiceAccount, read-only and narrowly scoped to
  what B9 and B10 read (the admission policies and bindings, the guard's
  Application, `argocd-cm` and `argocd-cmd-params-cm`, NetworkPolicies and
  CiliumNetworkPolicies in the four namespaces). Evidence must include a
  **denied** write attempt by that identity.
- **What it runs:** G14-B9 and G14-B10 while O10 is active.
- **Failure path:** through the existing monitoring and Alertmanager path to
  the human receiver configured at that time. Not a new, parallel channel.
- **Dead-man detection:** an alert when no successful run reports within the
  interval.
- **Acceptance (G14-B11) needs all five recorded:** where it runs and why that
  is independent of what it checks; the read-only identity with its recorded
  denied write; the alert destination with a **received** test alert; the
  missed-run detection with a recorded test that it fires; and the interval.
  The test alert must reach the verified receiver within 600 seconds.

## What unblocks it

An approved human notification channel with its credential, wired into
Alertmanager as a receiver, and proven by a test alert that a person
actually receives. That is its own change and needs its own authorization.

Until then G14-B10 stays `FAIL` (its alert branch cannot be satisfied), O10's
guard drift is detected only when someone runs B9 and B10 by hand, and Gate 14
cannot close.
