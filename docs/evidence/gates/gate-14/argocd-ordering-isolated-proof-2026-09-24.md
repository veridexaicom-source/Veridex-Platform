# Argo CD app-of-apps ordering: isolated clean-rebuild proof (2026-09-24)

**Result: PASS, all three scenarios (run 19:55:23–20:12Z).**
**Proof class: isolated.** Real Argo CD 3.5.3 sync code on the pinned k3s
version, in throwaway Docker containers on the operator's workstation. It
says nothing about the live cluster, which is still without the rule. The
live apply is a separate step that needs its own authorization.

Closes the "Isolated" row of the validation table in
`docs/operations/argocd-app-of-apps-ordering.md`.

## What ran

- Harness: `scripts/test-argocd-app-ordering-isolated.py`, from branch
  `test/gate-14-argocd-ordering-proof` based on main `23b1162`.
- k3s `rancher/k3s:v1.36.4-k3s1@sha256:edad48e1…` (the same digest as the
  other isolated tests).
- Argo CD installed from the role's pinned manifest (v3.5.3, sha256
  `7efe2d6b…ba9` checked before use), with the role's command
  (`apply --server-side --force-conflicts`).
- Rule: `ansible/roles/argocd-bootstrap/files/application-health.lua`,
  applied as the role applies it: one key, trailing newline stripped,
  server-side apply with field manager `veridex-app-health`, no
  `--force-conflicts`. The harness then reads `argocd-cm` back (byte-for-byte
  match) and runs `kubectl diff` (no change, so the apply is idempotent).
  sha256 of the applied value: `86f49d0c…a52f`.
- Fixture: a `root` Application with the same wave shape as production.
  `cluster-namespaces` (wave 0) creates the namespaces and a Deployment that
  becomes Available only after 75 s. `wave6-safeguards` (wave 1) holds a
  ResourceQuota and a LimitRange in a wave-0 namespace, with
  `CreateNamespace=false`. `workload` (wave 2) holds a ConfigMap. The
  fixture is served from a local Git server.
- Each scenario uses a fresh cluster.

## Results

| Scenario | Check | Result |
| --- | --- | --- |
| control (no rule) | Gap reproduced: `wave6-safeguards` created 19:56:48, wave 0 Available 19:58:10 | PASS: the harness can see the gap |
| rule | `wave6-safeguards` created only after wave 0 Available (20:01:01 vs 20:01:00) | PASS |
| rule | `workload` created only after wave 1 finished (20:01:03 vs 20:01:02) | PASS |
| rule | Root reported `waiting for healthy state of argoproj.io/Application/cluster-namespaces` | PASS, but **not discriminating**: the control run shows the same message (Tier 2 review 2026-09-25, finding 1) |
| rule | `wave6-safeguards` first sync Succeeded, retryCount 0, one history entry | PASS |
| rule | Root sync Succeeded, retryCount 0, never Failed | PASS |
| held | Wave 0 Degraded: root still Running after 180 s, never Failed | PASS |
| held | Wave 0 Degraded: `wave6-safeguards` not created | PASS |
| held | New root commit (`late-marker`) not applied 150 s after a hard refresh while held | PASS |
| held | After the fix: wave 1 created only after wave 0 Available (20:10:31 vs 20:10:30) | PASS |
| held | After the fix: wave 2 created only after wave 1 finished | PASS |
| held | Root then applied the waiting commit and finished, never Failed | PASS |

Raw observations: `argocd-ordering-isolated-proof-2026-09-24.json`.

## What this settles

- The rule does what it is for. Each wave waits until the previous wave's
  Applications are Synced and Healthy, and no retry is needed on a clean
  rebuild.
- A Degraded child makes the root wait, not fail. Once the child is fixed,
  the root continues by itself.
- The doc's `ASSUMED` trade-off is now confirmed in isolation. While the
  root is held, it applies no new root commit. A stuck child therefore
  holds back every change to the Application set until it is fixed or the
  operation is ended (`argocd app terminate-op root`).

## Runs that did not count

- The first run's control never started. The fixture Git server refused the
  repository ("dubious ownership": CGI runs as `nobody`). This was fixed in
  the harness.
- The first full run and one held rerun failed on a harness bug.
  `late-marker` reused `workload`'s path, so both Applications claimed the
  same ConfigMap and `workload` stayed OutOfSync. The rule behaved correctly
  in both: the root held while wave 0 was broken, and after the fix it
  finished and applied the waiting commit (observed live 19:53–19:55Z).
  The fixture now gives `late-marker` its own path and object.

## Verifier tier

Tier 0: the same agent wrote and ran the check.
