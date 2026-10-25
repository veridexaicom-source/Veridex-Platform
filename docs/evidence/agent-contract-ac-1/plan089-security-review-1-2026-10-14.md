# AC-1 plan 0.8.9: security-specialist review, round 1

| Field | Value |
| --- | --- |
| Role | Independent security-specialist reviewer (repository role: reviewer, not author), adversarial |
| Model | `claude-opus-5-5` (self-report) |
| Independence | Different model from the Builder `claude-sonnet-5-5`; separate session; I wrote none of the reviewed text. I did not coordinate with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `528560684aa0690cbeb7b26219ff29910f1f7b83` (draft PR #630; `gh pr view` headRefOid matches), base `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; cited files from PR #629 (`origin/docs/ac1-eg3-evidence`, head `655e5b05`). Repository only; no cluster, credential or tenant data used |
| Date / UTC window | 2026-10-14, 13:18:07 to 13:25 UTC |
| Proof class | `static` |

## Verdict

**result: REQUEST CHANGES**, bound to commit `528560684aa0690cbeb7b26219ff29910f1f7b83` only. One material finding (F-1, wording in the Closure Readiness block). The EG3 substance holds. This review is not an owner approval, a ledger decision, a gate result or a closure verdict.

**EG3 security confirmation: CONFIRMED** for this head, security side only. Basis: my own D4 re-run reproduces the committed reports byte for byte; `AGENTS.md`, section 8.1 and the ledger are unchanged; O55 and O57 meet the binding test and support the new EG3 Result wording. F-1 does not touch EG3.

## Attack results

1. **Authority laundering.** Both Status cells read `DRAFT` and both Approver cells end "0.8.9 ... is a DRAFT: not approved, not reviewed at this head". The history entry says it sets no gate result, issues no verdict and authorizes no residual. The new EG3 Result drops the old condition ("effective only on the owner's approval ...") but now says "as approved in revision 0.8.8 and recorded in ledger row O57". That is accurate: O57 (commit `5d4e897d`, adds one line, edits no earlier row, quotes the owner's message naming revision 0.8.8) says O55's condition "is met by revision 0.8.8 as reviewed and approved, so EG3 is `PASS` in the approved plan text". So the unconditional wording rests on a binding row, not on this draft. Safe. Weak spot: see F-6.
2. **Closure Readiness.** It still says "two rows are `PARTIAL`". Section 16 at head has three (closure candidate, its earlier review, and the new EG3 notes row). Defect: F-1. It also still says EG1 to EG6 pass "in this revision, effective only on the owner's approval" and maturity is Verified "once this revision is approved". "This revision" now means 0.8.9, which conflicts with the EG3 Result cell. It understates rather than inflates: F-2.
3. **Evidence state.** The Opus row is `PASS` with the model as self-report, checked by the Builder against a transcript "not in the repository". It says "not a security-specialist pass". The notes row is `PARTIAL` and says "the Builder wrote both and no reviewer has read them". Both are honest and bounded. The EG3 cell drops the self-report qualifier: F-3. No added text calls the earlier Sonnet-model review independent. The EG3 cell says its independence is "not recorded as satisfied". Nothing treats the owner's acceptance as an exception to the standard.
4. **Reproduced claims.** I re-ran the D4 report in a scratch clone at `b6aff91d` with base `696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` and v1.5 from `6f63cc5c` (blob `777d4768...` confirmed). Result: 91 annotated, 10 edited, 70 survive, 118 unrevised, and `git status` empty. That means byte-identical output: `carry-over-check.md` `9938d46f...` and `citation-audit.md` `a484eb2b...`, the same at `5d4e897d`. A short-SHA run changes the base label line in both files, so history (e) is correct. Parsing `citation-audit.md` gives 91 `annotated` rows in 64 files. 48 of those files are under `docs/evidence/` (47) or an `archive/` directory (1). 16 are other files: the Temporal worker plan, the unit-3 plan, this plan, and 13 incident records. I read the cited lines at `696a785a`. Only `temporal-worker-service-plan.md:306` (Status `PROPOSED`) relies on the v1.5 meaning. Unit-3 line 7 quotes a past authorization, the plan's own 4 rows describe v1.5, and the incident lines are records of past events. The notes' result holds; wording nits are in F-5.
5. **Other history claims.** (b) `plan088-tier2-review-2` says "I did not re-run the D4 report", which is correct. (c) Section 8.8 item 3 names `temporal-worker-service-plan.md:306`, which is correct. Each reviewer's D4 re-run listed in the EG3 cell is backed by that reviewer's own record. `plan088-security-review-2` also re-ran it but is not listed, a harmless omission.
6. **Scope.** `git diff --name-only origin/main...HEAD` lists the plan only. `AGENTS.md`, `CLAUDE.md`, `docs/evidence/`, `.github`, `scripts`, `.claude` and `docs/governance` are unchanged. All six hunks fall in Document Control, history, section 13 (EG3 row) and section 16. Section 8 and section 15 are untouched. The section 8.1 SHA-256 at HEAD and at `origin/main` is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`.
7. **Byte scan.** In the added lines: no non-ASCII character (not even `§`), no control or zero-width character, no bidi character, no HTML comment and no trailing whitespace. `git diff --check` is clean.

## Findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| F-1 | Medium | Yes | VERIFIED | Closure Readiness, Evidence Manifest bullet | Counted `PARTIAL` results in section 16 at head: 3. The block says "two rows are `PARTIAL`" and names two. The third is the new Builder-written notes row, which is unreviewed and which the EG3 cell now cites. The block that a closure reviewer reads for "Evidence Manifest is complete" therefore understates the gap. The PR body says three, so the plan and the PR body disagree | Say three rows and name the EG3 notes row (Builder-written, not independently reviewed) |
| F-2 | Low | No | VERIFIED | Closure Readiness, first two bullets | "in this revision, effective only on the owner's approval ..." and "Verified (static) once this revision is approved" now point at the draft 0.8.9. That contradicts the EG3 Result cell, which says PASS as approved in 0.8.8 (O57). It is conservative, not an inflation | Tie both bullets to 0.8.8 as approved (O57) |
| F-3 | Low | No | VERIFIED | EG3 Evidence cell | "(Opus, a different model from the Builder)" is stated as fact. The only proof is a self-report plus a Builder check of a transcript outside the repository. Under `AGENTS.md` section 1, a reader of the repository cannot hold it as `VERIFIED`. Section 16 qualifies it; the cell does not | Add "(model by self-report; Builder check against a transcript outside the repository)" |
| F-4 | Low | No | VERIFIED | EG3 Evidence cell; two new section 16 rows | They cite `closure-candidate-tier2-review-opus-2026-10-14.md` and `eg3-evidence-notes-2026-10-14.md`, which exist only on the #629 branch, not on `main`. Mutation J (a made-up evidence filename) passes all four validators. Merge order is procedural only | Merge #629 first and re-check that the files exist at merge. Fold "cited evidence path exists" into the S5 linter follow-up |
| F-5 | Info | No | VERIFIED | Notes row (section 16); `eg3-evidence-notes` (#629) | "the 48 evidence files" / "16 files outside `docs/evidence/`": the 48 are 47 evidence files plus `docs/Engineering Documents/archive/sequential-service-build-plan.md`. That makes 17 files outside `docs/evidence/`. The notes also mark the live unit-3 plan and this plan as correctly `annotated` while their stated reason ("historical or immutable record") does not fit a live plan. That does not change the reliance result | Say "48 under `docs/evidence/` or `archive/`" |
| F-6 | Info | No | VERIFIED | EG3 Result next to the Evidence cell | "PASS (as approved in revision 0.8.8 ...)" sits beside an evidence list that now includes items 0.8.8 never had (the Opus review, the notes). A reader may take the 0.8.8 approval as covering them | Add "evidence added in 0.8.9 is not covered by that approval" |
| F-7 | Info | No | VERIFIED | `eg3-evidence-notes` (#629) UTC window | It states "12:55 to about 13:30", but commit `655e5b05` was made at 13:15:25 UTC. The end of the window is an estimate after the commit | Correct it in #629 |
| S5 | Info (known) | No | VERIFIED | Validators | Mutations A to I were accepted (table below) | Existing S5 follow-up |

## Failure proof (scratch clone of the head, outside the worktree; result = exit codes of lint-plan-template, lint-plan-integrity, check-agent-contract, check-build-phase-adapters --strict)

| Mutation | Outcome |
| --- | --- |
| M0 baseline | [0,0,0,0] pass |
| A Status `APPROVED` in both blocks (left at 0.8.9) | accepted [0,0,0,0] (S5) |
| B EG3 Result reduced to bare `PASS` | accepted (S5) |
| C EG3 Result flipped to `FAIL` | accepted (S5) |
| D fake approver sentence "0.8.9 approved ... AC-1 is closed ... O58" | accepted (S5) |
| E delete the "0.8.9 is a DRAFT" approver text | accepted (S5) |
| F Readiness `CLOSED` plus a made-up verdict | accepted (S5) |
| G every `PARTIAL` changed to `PASS` | accepted (S5) |
| H revision rolled back to 0.8.8 while Status stays `DRAFT` | accepted (S5) |
| I new OD-12 inserted into section 8.1 | accepted (known R2-4/S5; caught only by the manual section 8.1 hash) |
| J made-up evidence filename in the EG3 cell | accepted (new variant, F-4) |
| D4 re-run at `b6aff91d`, full base SHA | failed to break: byte-identical, 91/10/70, 118 |
| Annotated-row re-parse and reading of the cited lines | failed to break: 91/64/48/16; only line 306 is a live reliance |
| Byte scan and `git diff --check` | failed to break: clean |

Nothing new beyond S5 except variant J.

## Commands (read-only on the worktree)

- `git -C <wt> rev-parse`, `diff --stat|--check|--name-only origin/main...HEAD`, `diff --quiet origin/main HEAD -- AGENTS.md docs/evidence .github scripts .claude docs/governance CLAUDE.md`, `git show 5d4e897d --stat`, `git log` on `origin/docs/ac1-eg3-evidence`.
- `git show origin/docs/ac1-eg3-evidence:<path>` for both #629 files. `grep` of ledger rows O50 to O57.
- Section 8.1 SHA-256: `git show <c>:docs/agent-contract-consolidation-plan.md | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for HEAD and `origin/main`.
- Scratch clone at `b6aff91d` (`core.longpaths=true`, needed on Windows): `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4`, then the short-SHA variant.
- A Python parse of `citation-audit.md` at `5d4e897d`. `git show 696a785a:<file> | sed -n <line>p` for the 16 non-evidence files.
- In the worktree: `python -I scripts/check-agent-contract.py`; `check-build-phase-adapters.py --strict`; `lint-plan-template.py` and `lint-plan-integrity.py` on the plan (all pass). `gh pr view 630 --json body --jq .body` then `lint-pr-governance.py` (pass).
- A mutation script in a scratch clone of the head.

## Limitations

- Static review only. The owner's chat messages quoted in O55 and O57 cannot be authenticated from the repository.
- I did not see the harness transcript behind the Opus model check. My own model identity is a self-report.
- Mutations and the D4 re-run were run locally (Windows, Git Bash, Python 3.11), not in CI.
- I read the 48 evidence and archive files by path only, as the notes did.

## Scope boundary

Included: the 0.8.9 plan diff, the two #629 files it cites, ledger rows O55 and O57, the D4 reproduction and the annotated-row check, validators and mutations. Excluded: the Tier 2 review, any owner decision, the closure record (#628), the cluster, secrets and tenant data. This review authorizes nothing and writes only this file.
