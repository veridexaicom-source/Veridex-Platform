# D6 security-specialist review 3

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (not the builder) |
| Model | claude-sonnet-5-5 |
| Candidate SHA | `b8a685e360c0ff95396ac5f9083402db0a942589` (code at `cd6b87f0`; records only above it) |
| Date | 2026-10-13 |
| Verdict | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `b8a685e3`. R2-1, R2-2 and R2-4 are fixed and R2-3 is partly fixed; the remaining gaps are info-level and fall under the documented section-hash and visibility limit |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged. The reviewer worked from a clean clone at `b8a685e3`.

## Round-2 disposition

| ID | Status |
| --- | --- |
| R2-1 | Fixed: rewording, blanking or dropping a floor sentence fails in both the check and the generator |
| R2-2 | Fixed: dropping the `lf-wording.md` pin fails |
| R2-3 | Partly fixed: `~~~` is stripped; a link reference or `<div hidden>` still passes after regeneration (R3-1) |
| R2-4 | Fixed |

## Floor attack

**Question:** can a floor sentence be weakened while its text stays verbatim (an overriding sentence next to it, an "Ignore the following:" prefix, a contradicting bullet elsewhere)?

- **Without a manifest update:** each such edit changes its section's hash and fails (the M2 and M3 tests).
- **With `--write-manifest` run:** the check passes. The floor guarantees only that the floor sentences stay verbatim. Meaning-changing edits remain visible as a manifest-hash diff next to the `AGENTS.md` diff, which is the plan's accepted limit (M8, and SEC-3 on branch protection).

## Findings

| ID | Severity | Finding |
| --- | --- | --- |
| R3-1 | Info | `HIDDEN` does not strip link-reference definitions or HTML `hidden` / `display:none` wrappers. This is defence in depth only, because the section hash forces a manifest edit. |
| R3-2 | Info | The 5 required sentences outside the floor (24 in total, 19 in the floor) can still be changed in the manifest alone; this is visible. |
| R3-3 | Info | `--write-manifest` refreshes every hash, by design, and is not run in CI. |

## Attacks re-run

| Result | Attacks |
| --- | --- |
| Fail, as wanted | invisible trailing characters; a forged row or rewritten digest; a manifest-only floor edit; a floor sentence in `~~~` or a comment; a dropped `lf-wording.md` pin; overriding text without a manifest update |
| Pass, reported as findings | a link-reference wrapper (R3-1); overriding text with a manifest regeneration (accepted limit) |

## Checks run

- From the clean clone: the checker passes and its tests pass (50).
- 8 scripted mutations.
