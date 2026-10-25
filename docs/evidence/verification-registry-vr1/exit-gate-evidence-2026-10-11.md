# Verification Registry VR-1: exit-gate evidence

**Date:** 2026-10-11. **Role:** builder. **Plan:** `docs/Engineering Documents/verification-registry-vr1-plan.md`.
**Tested revision:** `b6b7951af06b62cfbd4cad9f0ecb09ea5df0aa7d` (PR #597, branch `feat/verification-registry-vr1`, on `origin/main` `bc84c05fd8d5af1ee8f99c324059cc4892443ae7`).
**Target identity:** repository only. VR-1 has no runtime, GitOps or cluster target.
**Verification window (UTC):** 2026-10-10T19:43:18Z (CI run 38080920947 start) to 2026-10-11T09:42:52Z (CI run 38127910740 attempt 2 end).
**Result summary:** EG1-EG22 PASS; EG23 open. **Limitations:** see the last section.

This file records gate results. It is not a closure record and gives no verdict.

## Tested inputs (git blob ids at the tested revision)

| Path | Blob |
| --- | --- |
| `docs/verification/units.yaml` | `14648e0591fb7b842204dd1119f6fc7e2341c938` |
| `docs/verification/README.md` | `97b669930cecc71b727ba0c8455bab649dbc7829` |
| `scripts/validate-verification-registry.py` | `c0c24d440f30deb730cd8b32b225ec08a3aa1033` |
| `scripts/generate-verification-dashboard.py` | `8d1249939682caeeef13c8613ba9efeab82e080b` |
| `tests/test_verification_registry.py` | `694515cf4cf023bceddbba38808acb74de958ae7` at `b6b7951a` (59 tests); `e78be28b05420c0c1b563b46230e62ba576f55a7` at the closing revision `0c635620` (60 tests, INV3 test added) |
| Sequence addendum (EC1) | `10106525124a98d40547f22371b0a692dc2b55ab` at `261c621f753cb6ddad51d8594ad7628d4bac6e0d` |

## CI runs on GitHub-hosted runners

| Run | Commit | Result |
| --- | --- | --- |
| [38080920947](https://github.com/veridexaicom-source/Veridex-Platform/actions/runs/38080920947) | `6f9f58e2` (190-test suite) | Success, 13 of 13 checks. "Validate the verification registry" step: success |
| [38127910740](https://github.com/veridexaicom-source/Veridex-Platform/actions/runs/38127910740) | `b6b7951a` (59-test suite) | First attempt: 12 of 13, then 13 of 13 after re-running the failed job. "Validate the verification registry" step: success. "Temporal worker spread rule (isolated k3s)" failed with `cluster not ready` before any test ran (one throwaway k3s server container exited during start-up); the PR changes `ci.yml`, which selects every job. Failed job re-run: see "Re-run" below |

GitHub keeps run logs for the repository's retention period; this file is the durable record.

## Local runs at the tested revision (Windows, Python 3.11.9)

| Command | Result |
| --- | --- |
| `python scripts/validate-verification-registry.py --registry docs/verification/units.yaml --dashboard docs/verification/README.md` | passed: 102 units, 22 anchors, 0 recorded ratifications |
| `python -m unittest tests/test_verification_registry.py` | 59 tests, OK at `b6b7951a`; 60 at the closing revision (INV3 test added after the final-revision review) |
| `python scripts/generate-verification-dashboard.py ...` then `cmp` with the committed README | identical |
| `python scripts/lint-plan-template.py --require-canonical <plan>`; `python scripts/lint-plan-integrity.py <plan>` | both passed |
| `python scripts/lint-provider-drift.py` | no blocking drift |

## Exit-gate results

| EG | Assertion | Proved by (tests in `tests/test_verification_registry.py`, unless stated) | Result |
| --- | --- | --- | --- |
| EG1 | 102 unique IDs | `test_missing_unit_rejected`, `test_duplicate_unit_rejected`, `test_counts_and_disposition_sets`; validator on the committed registry | PASS |
| EG2 | 93 / 2 / 7 | `test_counts_and_disposition_sets` | PASS |
| EG3 | Disposition sets match EC1 | `test_disposition_differs_from_addendum`, `test_withdrawn_or_deferred_unit_keeps_its_decision_state`, `test_blob_mismatch_rejected`, `test_shadowing_working_copy_rejected` | PASS |
| EG4 | One owner per component | `test_component_owned_twice_rejected` | PASS |
| EG5 | Inventories match authority | `test_machine_readable_must_match_packet`; validator (unit 11 matches its approved packet) | PASS |
| EG6 | Unavailable inventories claim no completeness | `test_unavailable_cannot_claim_completeness` | PASS |
| EG7 | Anchors separate from sources | `test_anchor_inside_source_directory_rejected` | PASS |
| EG8 | Anchor hashes match | `test_stale_hash_rejected`, `test_stale_ledger_row_hash_rejected`, `test_crlf_does_not_change_hashes`; validator recomputes all 22 | PASS |
| EG9 | Every asserted state has an anchor | `test_closed_without_anchor_rejected`, `test_orphan_anchor_rejected` | PASS |
| EG10 | Closed states use valid closures | `test_multi_unit_closure_must_name_every_unit`, `test_f3_the_closed_line_and_title_have_one_positive_form`, `test_f3_closure_variants_the_reviewer_got_through`, `test_round5_honest_records_are_not_rejected` | PASS |
| EG11 | Status and decision records never close | `test_status_record_cannot_close`, `test_owner_decision_cannot_close`, `test_round8_ledger_entry_supports_only_closed`, `test_authority_kind_must_match_locator` | PASS |
| EG12 | Historical anchors carry reason, decision, approval, approver | `test_historical_flag_and_approval_fields_required` | PASS |
| EG13 | Owner instructions distinct from proposed rationale | `test_owner_instruction_must_be_quoted_verbatim`, `test_builder_text_must_be_disclosed`, `test_a1_decision_source_pinned_to_the_ledger`, `test_a2_decision_must_name_the_unit`, `test_o5_is_attributed_as_delegated_not_instructed`; Tier 2 rounds 1-9 re-checked O5, O43 and O44 against the ledger | PASS |
| EG14 | Six maturity states per component | `test_every_component_shows_six_states` | PASS |
| EG15 | Historical maturity equals source tables | `test_canonical_tables_are_parsed`, `test_round10_unmatched_maturity_rows_never_leak_into_a_component` | PASS |
| EG16 | Missing tables give UNKNOWN | `test_missing_tables_yield_none` | PASS |
| EG17 | Historical never populates current | `test_historical_maturity_never_reaches_current_view`, `test_committed_current_view_is_all_unknown` | PASS |
| EG18 | README regenerates byte-identically | `test_cli_regenerates_byte_identically`, `test_drift_by_one_byte_rejected`; CI step runs the validator with `--dashboard` | PASS |
| EG19 | CODEOWNERS covers governed paths | `test_codeowners_covers_governed_paths` | PASS |
| EG20 | Verification changes trigger CI | `test_classifier_selects_verification_job`, `test_ci_runs_the_validator_when_selected`; CI runs above selected and ran the step | PASS |
| EG21 | CI rejects a known-bad registry | `test_validator_cli_rejects_known_bad_registry`; the CI step runs the same CLI and fails the job on a non-zero exit | PASS |
| EG22 | Both plan linters pass on the exact plan file | Commands above | PASS (re-run on every plan byte change) |
| EG23 | Independent reviewer approves the exact revision | Not yet: rounds 1-9 reviewed earlier trees; a review of the final tree is required | PENDING |

## Rollback exercise

Performed 2026-10-11 in a throwaway clone. Both VR-1 commits (`b6b7951a`, `6f9f58e2`) were reverted with `git revert --no-edit HEAD 6f9f58e2`. The tree after the revert, `c64ca3d355e5e691d8d2948cc42c78040cb07187`, is identical to the tree of the base commit `bc84c05f` (`git diff --quiet` succeeded; `docs/verification/` is removed). Rollback is therefore a plain revert with no residue. Limitation: the exercise did not push or run CI on the reverted tree.

## Re-run

Run 38127910740 attempt 2 (failed job only) completed with success on 2026-10-11: "Temporal worker spread rule (isolated k3s)" passed in 9m34s. All 13 checks on `b6b7951a` are green. The first-attempt failure was the throwaway cluster not starting (`cluster not ready`), not a test assertion.

## What this does not prove

The limits on the generated dashboard apply: the validator cannot prove a record is true or who wrote it, wording outside the checked forms can pass, and nothing here describes the present cluster or the remote branch-protection settings (VR-3).
