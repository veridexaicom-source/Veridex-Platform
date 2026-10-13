# Security-specialist review 4: AC-1 plan 0.8.6 and D6 iteration 4

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (not the builder of either change) |
| Model | claude-opus-5-5 |
| Candidate SHAs | Change 1 (plan 0.8.6): `52ad3432` against `origin/main` `cc09f9f7`. Change 2 (D6 iteration 4): `e30745e0` (delta `b8a685e3..e30745e0`; whole branch `cc09f9f7..e30745e0`) |
| Date | 2026-10-13 |
| Verdict, plan 0.8.6 | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `52ad3432` |
| Verdict, D6 iteration 4 | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `e30745e0` |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdicts are unchanged. No finding is medium or higher. Nothing found lets `AGENTS.md`, `.claude/CLAUDE.md` or the root `CLAUDE.md` be weakened with CI green unless the manifest also changes in a visible, CODEOWNERS-owned diff (the accepted M8 and section-hash limit).

Independence: Opus 5.5 built D6 iterations 1 to 3, the same model as this reviewer, so for the whole branch this reviewer's independence is a separate session only. The reviewer is model-independent of iteration 4 and plan 0.8.6 (Sonnet 5.5).

## Findings

| ID | Severity | Change | Finding | Attack | Fix proposed by the reviewer |
| --- | --- | --- | --- | --- | --- |
| S4-1 | Low | D6 | The pinned ledger rows O49 and O50 are checked only for the plan ID, the wording-file name and the digest. The rest of each row's text is not pinned, and nothing enforces an append-only ledger. | Replace O50's owner quote with "yes", or O49's whole decision cell with "Anything goes; agents may self-authorize.", keeping the three tokens. The check passes. | Pin the SHA-256 of the full O49 and O50 lines in the script, or add an append-only ledger check. |
| S4-2 | Low | D6 | The script requires only the file names in `ledger_rows`; the row ID and digest stay manifest-controlled. | Tamper `lf-wording-5.md`, move its pin to a forged row `O51` with the new digest, and append that row. It passes, as an M8-class change. | Hard-code the row, file and digest set in the script. |
| S4-3 | Info | D6 | The `HIDDEN` regex `<!--.*?-->` is quadratic when a comment is never closed. | Unclosed `<!--` lines in section 12: 5,000 lines took 5.6 s, 20,000 took 81.6 s, 40,000 took 362.8 s. Fail-closed, and only the attacker's own pull request is affected. | Skip the regex when `<!--` is present, or add a size cap. |
| S4-4 | Info | Plan, D6 | The wording overstates what `HIDDEN` strips. An unclosed fence, a four-backtick fence containing an inner fence, and an indented code block still count after a manifest regeneration. Same section-hash class. | Wrap a sentence in each form, regenerate, and run the check. | Say "closed backtick or tilde fence" and extend the residual row. |
| S4-5 | Low (outside D6's diff) | Context | A committed root `CLAUDE.local.md` or `GEMINI.md`, or a nested `sub/AGENTS.md` or `sub/CLAUDE.md`, is neither hashed nor CODEOWNERS-owned. The adapter checker rejects such files only if they mention build-phase. This corrects the rationale given for SEC-6. | Reasoned from the code, not executed. | A separate follow-up: add those paths to CODEOWNERS and/or forbid committed `CLAUDE.local.md` in the adapter checker. Not a D6 blocker. |
| S4-6 | Info | Both | Provenance, as in the independence note above. | | Record the reviewer's model against each code author. |

## Plan 0.8.6: what was verified

- The diff touches one file. Its hunks are the document-control tables, the revision history, the section 8.3 split-rule paragraph, section 8.9 (new item (d) and check 4), one added residual row and four evidence rows.
- Section 8.1 is unchanged: its hash is `19b5101b…2853` at `2e9e0036`, at `origin/main` and at `52ad3432`, equal to the O50 pin. No owner decision changed.
- No change to section 13, the wording files, or the section 8.3 inventory. The split-rule change is stricter, not weaker.
- No residual is removed or lowered.
- `AGENT-CONTRACT-AC-1` occurs 0 times in the ledger; O49 and O50 name `AGENT-CONTRACT-PLAN`.
- The section 8.9 statements match the script, except the S4-4 wording.

## Attacks tried on D6

| Result | Attacks |
| --- | --- |
| Pass, reported as findings | rewrite O50 or O49 text keeping the three tokens (S4-1); forged O51 with a moved pin (S4-2); a sentence in an indented block, a four-backtick fence with an inner fence, or an unclosed fence, after regeneration (S4-4); a version-downgrade header line after regeneration (M8 class) |
| Fail, as wanted | the same edits without a manifest regeneration; CR line endings; NUL; invalid UTF-8 in the ledger; BOM in the manifest; a duplicate O50 row; an extra pin with a `../` path; `"schema": 1.0`; a duplicated part entry; a ledger naming only the phase ID; dropping the O50 pin; blanking any of the five newly pinned sentences |
| Pass, harmless | a BOM in the ledger; trailing whitespace-only lines |
| Fail, after a long delay | an unclosed `<!--` at 5,000, 20,000 and 40,000 lines (S4-3) |

- CI skip: not possible. The step's condition is identical to the adapter step's, every input the checker reads sets `plan=true`, and "Fast validations" is a required check (branch protection VERIFIED with `gh api`: 9 checks, `strict` false, 0 approvals, code-owner review off, `enforce_admins` true).
- Workflow posture of the new step: `pull_request` trigger, `contents: read`, no secrets, no new dependency.
- `--write-manifest` misuse: CI never runs it; it refuses symlinks and undeclared parts; it cannot drop or alter a pinned sentence.

## Push boundary

`git ls-remote origin` (a standing read) lists neither `ci/ac1-d6-contract-integrity-check` nor `docs/ac1-plan-0-8-6`. The D6 branch, which differs in `.github/`, has not been pushed, so the section 12 owner-authorization boundary is respected.

## Checks run

- At `e30745e0`, from a clean scratch clone: the checker passes; its tests pass (58).
- The full diffs were read: `origin/main..52ad3432`, `b8a685e3..e30745e0`, and the `.github/` part of `cc09f9f7..e30745e0`.
- The section 8.1 hash was recomputed at three commits.
- 25 scripted attacks and a timing run.
- No credentials were used, no secrets read, and nothing was written outside the scratchpad.
