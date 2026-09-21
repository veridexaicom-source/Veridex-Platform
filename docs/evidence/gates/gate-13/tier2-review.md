gate: 13
check: G13-REVIEW (verifier independence, skill §6)
captured_utc: 2026-09-21T10:45:00Z
repo_commit: 29caadc
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: repository github.com/caribrefresh-source/Veridex-Platform @ 29caadc
captured_by: agent
command: independent review subagent, model claude-sonnet-5, clean context, scope f6e3f7be..origin/main
exit_status: 0
proof_class: isolated
result: REVIEW COMPLETE — verdict: do not close Gate 13
limitations: Tier 2, not higher. A different model in a separate context, not an external grader or human. No Tier 3 (restricted runtime) or Tier 4 (human) review has been obtained.

# Gate 13 — Tier 2 independent review

## Independence achieved

Skill §6 requires **Tier 2 or higher** for a high-risk gate to PASS. Gate 13's
build-time hardening loop was **Tier 0** (the same context that wrote the
change), which is explicitly insufficient. This review discharges that debt.

| Property | Value |
|---|---|
| Tier | **2** — different model |
| Reviewer model | `claude-sonnet-5` (the author was `claude-opus-5`) |
| Context | Clean. No access to the author's reasoning. |
| Scope given | Gate 13's plan text verbatim, the CLAUDE.md constraints, Gate 23's requirements, measured environment facts, and the diff |
| Deliberately withheld | `docs/evidence/gates/gate-13/` and `gate-24/` — the author's own conclusions, which would have biased the verdict |
| Mutation | None. Review only. |

**First attempt failed.** A review was launched on `claude-fable-5-1` and
terminated mid-run (HTTP 429, account out of usage credits for that model)
without delivering a report. Relaunched on `claude-sonnet-5`, which is
likewise a different model from the author and satisfies Tier 2.

**What Tier 2 is not.** Sonnet is a different model but the same vendor and
family. The skill's ladder puts an external grader at the same tier and a
human at Tier 4. This review does not substitute for either.

## Verdict

> **I would not close Gate 13 on this evidence.** The infrastructure and the
> acceptance methodology are strong, but three End State line items are not
> built (not "weakly built" — absent), and the one stop-condition clause most
> likely to fail silently in the future (topology weakening) has no
> enforcement anywhere despite a code comment claiming it does.

## Findings, ranked — and which the author independently re-verified

| # | Finding | Severity | Re-verified |
|---|---|---|---|
| 1 | **Quotas, lifecycle and audit logging are absent** — three of six End State items. Quotas are acknowledged as unenforced pending Gate 18; audit logging has no forward reference at all. | Important | Yes — matches the build record's own §5 |
| 2 | **`scripts/verify-minio-topology.py` does not exist.** `04-statefulset.yaml:12` cites it as the CI enforcement for the four-replica rule. No such file is tracked, and `vmalert`'s `minio` group has no pod-count or node-count alert. Gate 23's two enforcement requirements are unmet while a comment claims otherwise. | Important | **Yes — confirmed by `git ls-tree`** |
| 3 | **`checkTopology` never inspects `nodeAffinity`.** It verifies required pod anti-affinity, then infers domain correctness from where pods *currently* run. A future downgrade of `nodeAffinity` to `preferredDuringScheduling` would still PASS, and per finding 2 nothing else would catch it. | Important | **Yes — no `nodeAffinity` reference in `topology.go`** |
| 4 | AppProject now whitelists `PersistentVolume`/`StorageClass` for the single shared project, with no admission rule constraining `.spec.local.path`. Every future Application under the project inherits the grant. | Important | Yes — grant is real; risk was disclosed in the file's own comment but nothing enforces it |
| 5 | Deleting a PVC against a `Retain` local PV leaves it `Released` with a stale `claimRef`; it will not rebind without manual intervention, and the DR runbook that would document this is not written. | Important | Accepted — standard local-PV behaviour |
| 6 | The harness never deletes the objects C3/C4/C5 write, so every run permanently consumes capacity on filesystems shared with etcd. | Suggestion | **Yes — zero `RemoveObject` calls in `resilience.go`** |
| 7 | `MINIO_HEAL_MAX_SLEEP` may be a legacy env var ignored by the pinned image. | Suggestion | Not yet checked |
| 8 | The "concurrent writer" in `checkHardStopDuringIO` is a single sequential goroutine, so the availability evidence reflects one serialized writer, not concurrent in-flight load. No race — all shared state is correctly mutex-guarded. | Suggestion | Yes — accurate reading of the code |
| 9 | `MINIO_PROMETHEUS_AUTH_TYPE=public` plus **no NetworkPolicy in `veridex-object`** means any pod cluster-wide can read MinIO's metrics unauthenticated, in a namespace labelled `data-classification: restricted`. | Suggestion | **Yes — `kubectl get networkpolicy,ciliumnetworkpolicy -n veridex-object` returns nothing** |

## What the review endorsed

Pod security context is fully restricted-PSS compliant. The TLS chain is
correct and its per-pod SANs match the peer URLs. `minAvailable: 3` over the
arithmetically equivalent `maxUnavailable: 1` was judged a deliberate,
correct choice. SOPS handling is correct with no plaintext leakage.
`-dial-override` was examined specifically and found **not** to weaken the TLS
proof — it redirects only the TCP destination while still verifying against
the real endpoint name. G13-C1's PV source inspection, G13-C3's multipart
ETag assertion and G13-C6's range reconciliation were each singled out as
checks a broken MinIO could not pass by accident.

## One thing the reviewer got wrong

It reported that local `main` was stale at `f6e3f7be`. It was not — local
`HEAD` and `origin/main` were both `29caadc`. The reviewer diffed against
`origin/main` regardless, so the scope it reviewed was correct and no finding
is affected.

## Consequence for closure

Gate 13 already could not close: ordering decision **O1** requires Gates 22,
23 and 24 to close first, and the KMS incident is named in Gate 13's own stop
condition. This review adds substantive blockers of its own:

- Findings 1–3 must be resolved or explicitly accepted as recorded exceptions
  before Gate 13's End state can be claimed satisfied.
- Finding 2 is the one to fix first regardless of gate sequencing: a committed
  comment asserts a control that does not exist, which is worse than an
  acknowledged gap because it reads as coverage.
- Findings 2 and 3 are largely **Gate 23's** scope (CI topology guard, the
  under-four-pods alert). Building Gate 23 is the natural place to close them.
