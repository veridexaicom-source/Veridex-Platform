# D6 security-specialist review 2

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (not the builder) |
| Model | claude-sonnet-5-5 |
| Candidate SHA | `fc538ad61fb768b9affcbc07f1eef494b88f379a` (prior round `6d77f028`) |
| Date | 2026-10-13 |
| Verdict | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `fc538ad6`. SEC-1, SEC-2 and SEC-4 are fixed. The new code has three low gaps (R2-1 to R2-3); none allows a silent change, and none blocks EG5 |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged.

## Round-1 findings

| ID | Status |
| --- | --- |
| SEC-1 | Fixed: a trailing NBSP now fails |
| SEC-2 | Fixed for the wording files: a forged O99 row plus an edited `lf-wording.md` fails |
| SEC-4 | Partly fixed (R2-1) |
| SEC-3, SEC-5, SEC-6 | Not taken, accepted; SEC-3 is the owner's decision |

## New findings

| ID | Severity | Finding | Attack | Fix proposed by the reviewer |
| --- | --- | --- | --- | --- |
| R2-1 | Low | The floor pins IDs only, not their text or section. | Replace `od9-stop-on-discovery`'s text with "the", delete the real sentence, regenerate: both runs exit 0. | Pin each floor sentence's section and text SHA-256 in the script. |
| R2-2 | Low | The `ledger_rows` check, `{…} < {"lf-wording.md"}`, rejects only an empty list. | Drop the `lf-wording.md` pin and keep `lf-wording-5.md`: passes. | Require `"lf-wording.md"` to be in the set, with a test. |
| R2-3 | Info | Fence stripping covers only line-leading triple-backtick fences. A `~~~` fence, a link reference or `<div hidden>` passes after regeneration. An unclosed fence swallows nothing. | Wrap a sentence in a link reference and regenerate. | Optional: extend the stripping or drop it; the section hash already forces a visible manifest change. |
| R2-4 | Info | The docstring overstates: a new row naming a new committed wording file still passes. | Add a new wording file and a row. | Soften the docstring. |

## Attacks re-run

| Result | Attacks |
| --- | --- |
| Fail, as wanted | invisible trailing characters; a forged row plus a tampered file; a rewritten O49 digest; a commented-out sentence; a boolean schema; a plan-ID boundary match |
| Pass, reported as findings | blanking a floor sentence (R2-1); dropping the `lf-wording.md` pin (R2-2); a `~~~` fence, link reference or `<div hidden>` wrapper (R2-3) |

## Checks run

- The checker passes, and its tests pass (46).
- 12 mutations were run in a scratch copy.
- The full diff `6d77f028..fc538ad6` was read.
