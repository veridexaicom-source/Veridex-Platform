# Gate 14: Tier 2 verifier review of P1 and the O10 bound checks, 2026-09-26

**Tier 2** (veridex-gate skill §6: "different model or external grader").

| | |
|---|---|
| Owner decision | "a" (2026-09-26): run a different-model review rather than accept Tier 0 for P1 and the B-check code |
| Author of the reviewed code | Claude Opus 5.5 |
| Reviewer | Claude **Sonnet 5**, in a fresh context. It was given only the repository, the acceptance spec and the evidence. The first attempt, on Claude Fable 5.1, ended before producing anything: the account had no Fable usage credits (HTTP 429). It contributes nothing to this record |
| Commit reviewed | `dc3636a` (main) |
| Reviewer's limits | Read-only. No cluster, network or key access. It was allowed to run local unit tests and to call the judges with crafted inputs |
| Brief | Find any way a check could report PASS (or NOT_TRIGGERED) when its property is false, or leak a secret into evidence. Prove each claim with an input or a snippet |

## Scope reviewed

- **P1 scheduled drift check (G14-B11; B9 live form, B10 live form):**
  - `tools/o10-drift-check/drift_check.py` and its Dockerfile
  - `kubernetes/infrastructure/monitoring/o10-drift-check.yaml` (CronJob and RBAC)
  - `scripts/check-o10-argocd-config.py` and its tests
- **B1, B2, B8 and B10 runner:** `scripts/gate14-b-checks.py`, `p1-evidence-manifest.yaml`
- **B3 to B7:**
  - `tools/gate14-data-harness/bchecks.go` (judges and runners)
  - `tools/gate14-data-worker/bchecks.go` (partly; see Limits)
- **Secret scripts:** `scripts/sops-set-label.py`, `scripts/new-ghcr-pull-secret.py`

## Findings, fixes and verification

The author reproduced every finding before fixing it.

| # | Severity | Check | Finding | Fix | Verification |
|---|---|---|---|---|---|
| 1 | critical | G14-B9 live form / G14-B11 | The live form never compared the guard's content with Git. It relied on Argo CD's per-object Synced status. Three attacks each still reported PASS: deny expression set to `true`, CiliumNetworkPolicy dropped from `resourceRules`, UPDATE dropped from `operations`. Namespace coverage also ignored `matchLabels` | PR #256. The committed guard file is baked into the image. Every field the file sets must be equal live, item by item. Any live field the file does not set is drift, unless it is a server default the spec allows, with exactly its default value (the allow-list was VERIFIED against the live objects). A missing or incomplete committed file fails closed. PR #258 deployed the image | 16 new tests: a baseline from the real live guard objects passes; 13 attacks fail. Mutation check: 5 of 5 mutants caught. Live: the first run of the new image (`o10-drift-check-29840905`, 2026-09-26T20:25:00Z) pulled the private image and returned PASS against the live guard |
| 2 | medium | G14-B10, P1 branch | The P1 evidence manifest was checked for shape only; the records it cites were never read | PR #256. Each claim must appear in its cited record: a `G14-B11` / `result: PASS` header, the delivery time, every alert field, and `O10DriftCheckMissed` | 6 new tests. The real manifest and B11 record pass: `g14-b10-20260926t202534z-5dbef3a3.txt` |
| 3 | low | G14-B6 | An empty Secret listing passed | PR #256. An empty listing now FAILs, as in B7 | Test inverted. Live: `g14-b6-20260926t202654z-e3fad58a.txt` PASS |

## Found sound by the reviewer

- **B10 evaluator (`check-o10-argocd-config.py`):** the argocd-cm, cmd-params and self-heal timing rules, and the record path-traversal guard.
- **B1 and B2 judges.**
- **Both secret scripts:** no plaintext written or printed, values verified by round trip, recipients checked.
- **The drift check itself:** its exit-code and alert state machine, and its read-only RBAC.

## Limits: what this review does not cover

These parts remain at the author's own verification (Tier 0) until reviewed:

- **The worker probes for B4 and B5** (`tools/gate14-data-worker/bchecks.go`): only partly read. The author's Docker integration tests cover them against hardened and deliberately weakened servers.
- **The harness Job construction and run isolation** (`tools/gate14-data-harness/main.go`, `steps.go`): not read.
- **Lint internals** that B2 and B8 import (`lint-wave6-network-deferral.py`, `lint-network-policy-api-inventory.py`), and `gate14-es-checks.py` helpers: not read.

Gate 14 closure needs either a Tier 2 review of these parts or the owner's explicit acceptance of Tier 0 for them.
