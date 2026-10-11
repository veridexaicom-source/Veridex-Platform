# VERIDEX-VERIFICATION-REGISTRY-VR1 Closure Record

| Field | Value |
| --- | --- |
| Artifact and plan revision | `docs/Engineering Documents/verification-registry-vr1-plan.md`, `VERIDEX-VERIFICATION-REGISTRY-VR1`, revision 0.7 (results; closed at 0.8 by this record), `VERIDEX-PLAN-STANDARD` 2.0.1 |
| Tested repository revision | `0c635620c03fe1479d2da7edcd909ac00a2b09cf` (tree `2f019a6d12ddc89455a2bb5535c12535bf7e33ec`), the head of PR #597; merged to `main` as `2880e4352cf7ea6c9379c9f132643e8ded8eea8d` on 2026-10-11T10:59:23Z. No image digests: VR-1 has no runtime |
| Target identity | N/A: repository-only capability; no cluster, GitOps or runtime target |
| Verification window | 2026-10-10T19:43:18Z (CI run 38080920947) to 2026-10-11T10:59:23Z (merge) |
| Closure authority | Repository owner |
| Reviewer independence | Tier 2. Nine rounds on earlier trees by fresh Claude Opus review agents (the substantive code, `6f9f58e2`, was authored on Claude Sonnet). Final-revision reviews for EG23: `97ab879f` FAIL (2 blocking findings, fixed in `d0f82613`), `0c635620` PASS. The last commits were authored on Claude Opus and reviewed by a separate Claude Opus session: separate context, same model |
| Prior closure/reopen record | None |

## Capability maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Unit/component inventory | Yes | Yes | N/A | N/A | N/A | Yes | `Verified` | `Verified` | `exit-gate-evidence-2026-10-11.md` (EG1-EG6) |
| Companion-anchor mechanism | Yes | Yes | N/A | N/A | N/A | Yes | `Verified` | `Verified` | same (EG7-EG13) |
| Historical derivation | Yes | Yes | N/A | N/A | N/A | Yes | `Verified` | `Verified` | same (EG15-EG17) |
| Generated dashboard | Yes | Yes | N/A | N/A | N/A | Yes | `Verified` | `Verified` | same (EG14, EG18) |
| Local validation/enforcement | Yes | Yes | N/A | N/A | N/A | Yes | `Verified` | `Verified` | same (EG19-EG22); CI run 38131153961 on the tested revision |

`Declared`, `Reconciled` and `Running` are `N/A`: VR-1 is not a GitOps workload. Its stand-in controls are version control, CODEOWNERS, the validator and CI (plan section 7). `Verified` is a repository-only claim and says nothing about the cluster.

## Exit Gate results

| EG | Result | Evidence |
| --- | --- | --- |
| EG1-EG21 | PASS | `exit-gate-evidence-2026-10-11.md` (tests named per gate); CI runs 38080920947, 38127910740 (attempt 2) and 38131153961 |
| EG22 | PASS | Both plan linters on the plan file |
| EG23 | PASS | Independent review of `0c635620`, 2026-10-11: no blocking findings (`tier2-review-2026-10-09.md`, section "Final-revision review for EG23 (second)") |

## Evidence Manifest

Plan section 16 (revision 0.8), complete: every row `PASS`. CI on the tested revision: run 38131153961, success, 13 checks, "Validate the verification registry" ran 60 tests. CI on the merge commit `2880e435`: run 38133918721, success (12 of 12 jobs).

## Rollback or forward-repair result

`git revert --no-edit bc84c05f..0c635620` gives tree `c64ca3d355e5e691d8d2948cc42c78040cb07187`, identical to the base `bc84c05f`, with `docs/verification/` removed. Reproduced by the builder (at `b6b7951a`) and by the EG23 reviewer (at `0c635620`). After the merge the equivalent is `git revert -m 1 2880e435`. Not pushed or run in CI.

## Adversarial hardening and review

Nine Tier 2 rounds on earlier trees (rounds 1-6 DO NOT MERGE; rounds 7-9 MERGE WITH FIXES with 4, 2 and 1 Low findings), then two final-revision reviews (FAIL, then PASS). The final review ran 60 tests and the validator, regenerated the dashboard byte-identically, recomputed all 22 anchor hashes and the EC1 blob, checked every exit-gate row against its tests, and ran 42 mutants: 33 killed, 9 survivors shown to be redundant checks or edge cases. Full record and builder dispositions: `tier2-review-2026-10-09.md`.

## Residual risks and authorization

All seven accepted by the repository owner on 2026-10-11 ("risk accepted", after the builder's risk report, recorded in the build session).

| Risk | Owner | Expiry | Authorization |
| --- | --- | --- | --- |
| The checker cannot prove a record is true or who wrote it; wording outside the checked forms can pass | Repository owner | Standing | Accepted 2026-10-11 |
| Some honest closure wording is rejected (listed in the build report) | Verification owner | Standing | Accepted 2026-10-11 |
| Owner decisions support only DEFERRED and WITHDRAWN; ledger-entry anchors cite only unit closure records | Verification owner | VR-2 | Accepted 2026-10-11 |
| Test suite cut to 60 critical tests; removed edge cases have no test | Repository owner | Standing | Accepted 2026-10-11 |
| No anchor is ratified | Repository owner | Before registry states are used for promotion | Accepted 2026-10-11 |
| Remote CODEOWNERS and required-check enforcement is UNKNOWN | Repository owner | VR-3 | Accepted 2026-10-11 |
| Registry incomplete: 80 units unanchored, unit 51 has no separate closure record, no per-unit current-state view | Verification owner | VR-2 | Accepted 2026-10-11 |

## Known limitations

- Every registry result is historical. Nothing here shows the present cluster state.
- The validator exits non-zero with a Python traceback, not a message, on some type-malformed registries (for example a quoted unit id). It still fails closed.
- The owner's approvals ("i approve", "pass", "merge 597", "risk accepted") are the builder's record of chat replies in the build session; the merge of PR #597 by the owner's account is the durable trace.
- The EG23 reviewer for the last commits ran on the same model as their author.

## Verdict

`PASS` — all mandatory exit gates pass at their proof class, the five capabilities reach their required `Verified` state as a repository-only claim, rollback is exercised, the residual risks are authorized, and the evidence is bound to the tested revision.

Verdict UTC: 2026-10-11T11:04:31Z (recorded when the owner's final authorization arrived)
Approver: Repository owner (verdict "pass"; residual risks "risk accepted"; merge "merge 597")
