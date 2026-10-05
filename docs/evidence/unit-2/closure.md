# Unit 2 (Architecture reconciliation decision) — closure

**Closed:** 2026-10-05, on the repository owner's instruction ("draft the PR to close unit 2").
**Unit definition:** `docs/Engineering Documents/sequential-service-build-plan.md` unit 2 (§4, Stage A).
**Repository revision checked:** `origin/main` `138af15`.
**Source repository checked:** `github.com/caribrefresh-source/k3s-ha` `main` @ `2f269e8a5edc5853827a071a7cc40a6f71b36a6b`, full history (3,684 commits, not shallow). <!-- provider-drift-ok: historical source platform comparison -->

Unit 2 is a decision unit. It deploys nothing, so the §3 runtime exit-gate
items (Argo, rollout, EndpointSlices, metrics, restore, second sync) do not
apply. Each of its five parts is closed by a recorded decision or a
repository fact below. Closure is recorded in this file only; no gate-ledger
row was added, as with unit 51. The plan itself is not edited:
`scripts/lint-plan-template.py` (added 2026-10-02, `b457f77`) runs on every
changed plan and requires the full plan template, which this older plan does
not have. Its §8 rule already counts a unit as done when the unit's own
evidence exists, which this file is.

## Parts

| # | Part (plan wording) | Result | Evidence |
|---|---|---|---|
| 1 | SOPS/age versus Sealed Secrets | **Decided** | Gate ledger ordering decision O5 (2026-09-17): SOPS + age only, Sealed Secrets not adopted. Built under Gate 22 (closed 2026-09-27). |
| 2 | Document VictoriaMetrics rather than legacy Prometheus Operator ownership | **Documented** | `docs/evidence/gates/gate-11/closure.md` "Decision rationale": "VictoriaMetrics (not Prometheus Operator) and Fluent Bit (not Promtail)". Gate 11 closed 2026-09-16. |
| 3 | Mark the 78-application inventory as historical for the current context | **Done** | The plan's §1 states it is "historical/stale for this context and must not be used as deployment proof"; §7 repeats it as a prohibited shortcut. |
| 4 | Select `docintel` or `data-plane` as the one canonical namespace | **Superseded** | Gate 32 (closed 2026-09-19) replaced this choice with the wave-based namespace map (deliverables D105, the maps, and D110, the fail-closed validator: `docs/evidence/gates/gate-32/build-status.md`). The forbidden-name list was added in `4e0b3c8` (2026-09-18). `docs/architecture/namespace-map.yaml` lists both names under `spec.forbiddenNames`, and `docs/architecture/namespace-map.md` states they are forbidden. `scripts/lint-namespace-contract.py` enforces this in CI (`.github/workflows/ci.yml`). Neither option is selected, by design. |
| 5 | Correct the `v4.4.docx` filename / internal `v4.3` mismatch | **Not actionable: the file does not exist in Git** | No `.docx` file and no path containing `v4.4` exists in either repository's `main` history (`git log -- '*.docx' '*v4.4*'` over the full, unshallowed history is empty in both: 1,553 commits here, 3,684 in `k3s-ha`). The source design in `k3s-ha` is `eng-design/Document Intelligence Platform v4.3.txt`; its title, document ID (`DOC-INTEL-ARCH-v4.3`) and footer all say v4.3, so it has no mismatch. <!-- provider-drift-ok: historical source platform comparison --> |

## Checks run (2026-10-05)

- `python3 scripts/lint-namespace-contract.py` on `138af15`: pass.
- Adversarial: a complete namespace entry named `docintel` was added to
  `namespace-map.yaml` in a throwaway worktree. The lint failed with
  `'docintel': forbidden namespace name appears in map` (exit 1). The worktree
  was removed.
- Both repositories searched with the full history, as above.

## Residual risks

1. Part 5: if a `v4.4.docx` exists outside Git (a local disk or a shared
   drive), it was not checked and remains untracked. It is not a source of
   truth for this repository either way.
2. Part 4 rests on Gate 32's namespace map. If that map is ever reopened,
   this part should be re-checked.
3. The plan's unit 2 text still says "select `docintel` or `data-plane`".
   Read it together with part 4 above. It can be corrected when the plan is
   next moved to the current template.
4. The plan's §1 current-cluster baseline (dated 2026-09-15) is still stale.
   That is unit 1's scope, not unit 2's.

## Rollback

Revert the commit that added this file. Nothing in
the cluster changes.
