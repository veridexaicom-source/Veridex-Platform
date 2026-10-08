# Unit 15 plan: Tier 2 review record, passes 3 and 4 (2026-10-08)

New artifact. It supersedes nothing. Passes 1 and 2 are summarized in the PR history and the ledger rows O43 to O45; they were not saved as files.

| Field | Value |
| --- | --- |
| Subject | PR #573, `docs/Engineering Documents/unit-15-sops-age-plan.md` and the files listed in the PR |
| Roles | Builder: Claude Code session. Reviewer: separate read-only subagents (Opus), one per pass. Neither reviewer edited anything. |
| Pass 3 target | `be9ec836e734730403fc213a9929b8768f47ff28` |
| Pass 4 target | `bad62f169039895b0a5ba21ba3bf643012996713` |
| Verdicts | Pass 3: `FINDINGS` (2 High, 7 Medium, 5 Low). Pass 4: `FINDINGS` (0 High, 6 Medium, 4 Low, 1 optional). No `BLOCK`. |
| Proof class | `static` (repository inspection and offline script runs). No cluster, vault or key was accessed. |
| Limits | Reviewer statements are model output. The builder re-checked the CI cause, `selfHeal`/`prune` settings, the cert-manager directory contents and the `conditions[0]` pattern against the files. The sops `updatekeys` behaviour and the Argo CD `selfHeal` interaction are `DOCUMENTED`, not run. |

## Pass 3 findings and disposition (fixed in `bad62f1`)

| # | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| 1 | High | Maturity overstated after EG2 was narrowed | Fixed in `bad62f1`: rows split, unit-level maturity is the lowest capability. Pass 4 confirmed. |
| 2 | High | Conflicting evidence about key custody | Partly fixed in `bad62f1`; the remainder is pass 4 finding 6 |
| 3 | Medium | Ledger O45 still offered "remove the opt-in" | Fixed; pass 4 confirmed |
| 4 | Medium | Evidence manifest merged two commits and windows | Fixed; the evidence file header remained inconsistent (pass 4 finding 9) |
| 5 | Medium | D3 lacked the D8 dependency and the full live command | Fixed; pass 4 confirmed |
| 6 | Medium | Section 8.6 overstated what the verifier checks | Fixed; pass 4 confirmed |
| 7 | Medium | Alerts and CI controls cited do not exist | Partly fixed; the plaintext row overcorrected (pass 4 finding 1) |
| 8 | Medium | Disabled-role rebuild risk had no owner | Fixed as a deferral with owner and proposed expiry |
| 9 | Medium | D6 dependency and unsafe rollback | Partly fixed; rollback still ineffective under `selfHeal` (pass 4 finding 4) |
| 10 to 14 | Low | Option letters undefined, Verified conditions, attribution, `conditions[0]`, re-key wording | Fixed except as noted in pass 4 findings 5, 7 and 10 |

## Pass 4 findings and disposition (fixed in the commit after `bad62f1`, pending pass 5)

| # | Severity | Finding | Disposition |
| --- | --- | --- | --- |
| 1 | Medium | The "plaintext secret committed" row understated CI: `lint-secret-register` does run in CI | Row rewritten; the remaining gap is values outside its patterns |
| 2 | Medium | "Unlisted Application is refused" is not a live property | Negative case split: live (not opted in) and static (unlisted opt-in, EG8); stated that no live control blocks it |
| 3 | Medium | The objective was not covered by any gate for the other 12 `ksops` Applications | EG3 threshold and D3 now require a read-only capture of all `ksops` Applications |
| 4 | Medium | D6 rollback fails under `selfHeal` | `Prune=false` ships with D6; rollback order rewritten |
| 5 | Medium | Re-key wording overstated revocation | Option C adds `sops rotate -i`; history stays decryptable by the old key |
| 6 | Medium | Bitwarden wording mixed the owner's statement with unverified claims; Option A conflicted with D5 | Sync and holder count labeled `ASSUMED`; D5 under Option A on a machine without the cluster key; common-mode risk stated; acceptance artifact named |
| 7 | Low | "both statements" and Section 7.6 disagreed with closure | Fixed |
| 8 | Low | D6 scope understated | D6 paths extended; re-triggers EG8; dedicated Application suggested |
| 9 | Low | The evidence file contradicted itself on times and reviewers | Fixed |
| 10 | Low | `cert-rotation.md` still read `conditions[0]` | Fixed |
| 11 | Low | Pointer to the owner statement in `sops-age.md`; "Section 10" ambiguity; addendum rows 17 and 18 | Fixed |

## CI failure found after `bad62f1` was pushed

`Fast validations` failed because the plan referenced a deliverable `D9` that does not exist (`lint-plan-integrity.py`: "reference D9 points outside D1-D8"). The builder's local run and pass 4 ran the linter without the changed-file arguments CI uses, so neither caught it. The reference is removed; the linter was rerun with the changed files, as CI does, and passes.

## What this record does not prove

- Not that the fixes are correct: pass 5 by a fresh reviewer has not run.
- Not Reconciled, Running or Verified for anything. No cluster was read.
- Not that the recovery key works or where it is held. The only source is the owner's chat statement of 2026-10-08.
