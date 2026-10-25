# Security-specialist review 5: D6 iteration 5 and AC-1 plan 0.8.6 wording

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (did not build either change) |
| Model | claude-opus-5-5 |
| Candidate SHAs | D6 iteration 5: `ad049350` (delta `e30745e0..ad049350`; whole branch `cc09f9f7..ad049350`). Plan 0.8.6 wording: `27d58b74` (delta `52ad3432..27d58b74`; whole change `origin/main..27d58b74`, one file) |
| Date | 2026-10-13 |
| Verdict, D6 iteration 5 | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `ad049350` |
| Verdict, plan 0.8.6 wording | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `27d58b74` |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdicts are unchanged. No finding is medium or higher.

Independence: Sonnet 5.5 wrote the iteration-5 delta and the plan wording, so this review is model-independent of both. Opus 5.5, the same model as this reviewer, built D6 iterations 1 to 3, so for the whole branch the reviewer is independent by separate session only.

No new path lets `AGENTS.md`, the `CLAUDE.md` files, the O49 or O50 rows or the pinned wording files change with CI green, unless a CODEOWNERS-owned script or manifest also changes in a visible diff (the accepted M8 class).

## Round-4 dispositions

| ID | Disposition |
| --- | --- |
| S4-1 | Closed: rewriting O49 or O50 while keeping the plan ID, file name and digest now fails with "text changed". A trailing NBSP, U+2028 and in-row double spaces also fail. |
| S4-2 | Closed: the manifest's `ledger_rows` must equal the script's set, and a duplicated pin is rejected. A forged O51 with a moved pin, an extra pin and a duplicated pin all fail. |
| S4-3 | Closed: 40,000 unclosed `<!--` lines took 362.8 s before and now take 0.2 s. The skip applies only where the contract already fails on a comment. The 1 MB cap covers every file `read()` loads. |
| S4-4 | Closed (wording): plan 0.8.6 now says "closed column-0 backtick or tilde fence", and the residual row lists the remaining forms. |
| S4-5 | Open, deferred: out of D6's scope. A separate follow-up (CODEOWNERS entries and/or forbidding committed `CLAUDE.local.md`, `GEMINI.md` and nested instruction files). |
| S4-6 | Addressed: the evidence rows record reviewer and author models per round. |

## New findings

| ID | Severity | Change | Finding | Attack | Fix proposed by the reviewer |
| --- | --- | --- | --- | --- | --- |
| S5-1 | Low | D6 | The whole-row pin matches the exact prefix `\| O49 \|`. A lookalike row that renders as O49 or O50 but does not match the prefix is not caught, and the ledger allows HTML comments that could hide the real row. | (a) A fake `\| O49  \| … \|` with two spaces after the real row; (b) the real row wrapped in a comment with a fake visible; (c) a fake with a leading space. All three passed. Each needs a diff to `gate-ledger.md`, which CODEOWNERS owns. | Require exactly one line matching `^\s*\|\s*O(49\|50)\s*\|` for each pinned row, and optionally reject comments in the ledger; or record it as a residual next to M8. |
| S5-2 | Low (availability) | D6 | The 1 MB cap applies to the ledger, which only grows. It is 123,112 bytes now and grew about 4.5 KB a day, so it passes 1 MB in roughly 6 to 7 months. From then on every pull request that triggers the plan filter fails the required check. Fail-closed with a clear error; a script pull request raising the cap runs its own new cap. | Appending about 900 KB of rows fails with "larger than 1000000 bytes". | A larger cap for the ledger (its regex runs are linear), or a dated residual row with a size alert. |
| S5-3 | Info | Plan, D6 | The pinned and named wording files are read with `read_bytes()` and hashed without the cap. Hashing is linear, so no denial of service; the plan sentence "any input over 1 MB" overstates. | Not exploitable. | Say "any file it parses as text", or apply the cap in both places. |
| S5-4 | Info | D6 | `strict_json` duplicate-key detection is quadratic in the number of keys, and unknown top-level manifest keys are accepted. 20,000 junk keys took 3.2 s and 60,000 took 35.1 s. Bounded by the cap and the job's 15-minute timeout, and only the attacker's own pull request is affected. | See the timings. | Optional: use a set-length comparison and reject unknown top-level keys. |

## Attacks tried

All runs used fresh scratch copies of `ad049350`.

| Result | Attacks |
| --- | --- |
| Fail, as wanted | O49 or O50 rewritten with the tokens kept; a tampered `lf-wording-5.md` with a forged O51 and a moved pin; an extra or duplicated manifest pin; a tampered wording file alone; a trailing NBSP, U+2028 or a double space inside O50; a forged O49 row before the real one; a copy of O50 inside a code fence; a plan row naming a missing wording file; a ledger or manifest over 1 MB; a comment anywhere (after regeneration); 40,000 unclosed comment lines (0.2 s); 950 KB of fence patterns (0.6 to 0.8 s each) |
| Pass, harmless or legitimate | trailing spaces and tabs on O50; a CRLF ledger; a distinct `\| O500 \|` row; a superseding O51 row; an O51 row with a committed `lf-wording-6.md` and its digest; 349 ordinary rows after O50; an entity-encoded or zero-width-split comment (renders visibly); a `<details>` block after regeneration (visible diff, M8 class) |
| Pass, reported | the S5-1 lookalike and hidden-row variants; S5-4 junk manifest keys |

Legitimate append-only growth after O50 passes. The only growth limit is S5-2.

## Plan 0.8.6 wording (`52ad3432..27d58b74`)

- One file, five hunks: the revision-history paragraph, the D6 dependency cell, the section 8.9 paragraph, one residual row and the evidence rows.
- Section 8.1 is untouched; no hunk falls in its range, so the O50-pinned section hash is unchanged.
- No control is lowered. "Hidden text is closed" became "narrowed, not closed", D6 gains a stricter dependency (0.8.6 approved by a ledger row first), the residual row grows, and the evidence rows mark rounds 1 to 4 stale and add pending rows. No contract wording, OD, wording-file or section 13 text changed.
- The text matches the script, apart from the "any input" overstatement (S5-3).

## Push boundary

`git ls-remote origin` (a standing read) lists neither `ci/ac1-d6-contract-integrity-check` nor `docs/ac1-plan-0-8-6`. Neither branch has been pushed, so the section 12 owner-authorization boundary is respected.

## Checks run

- On a scratch clone at `ad049350`: the checker passes; its tests pass (64).
- The full delta and the whole script were read. The whole-branch diff has no unexpected files, and the `.github/` changes are limited to `ci.yml` and `classify-ci-changes.sh`.
- CODEOWNERS covers the script, the test, the manifest, the ledger and the wording files. The CI job has `timeout-minutes: 15`.
- 31 scripted functional attacks and 8 timing attacks. No credentials were used and no secrets were read.
