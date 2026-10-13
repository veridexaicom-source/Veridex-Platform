# D6 security-specialist review 1

| Field | Value |
| --- | --- |
| Role | Security-specialist reviewer (not the builder) |
| Model | claude-sonnet-5-5 |
| Candidate SHA | `6d77f028d5d744d8dcf16fd19beb4f59bde01099` (base `cc09f9f7`) |
| Date | 2026-10-13 |
| Verdict | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `6d77f028`. No finding changes EG5. The reviewer recommends fixing SEC-1 in this PR |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged.

## Findings

| ID | Severity | Finding | Attack | Fix proposed by the reviewer |
| --- | --- | --- | --- | --- |
| SEC-1 | Low | `normalise` strips all Unicode trailing whitespace. | Appending NBSP, form feed, U+2028 or U+0085 passes with no manifest change. | `rstrip(" \t")`, a test, and a regenerated manifest. |
| SEC-2 | Low (accepted visibility limit) | Check 4 proves consistency only: any row with the plan-ID substring counts, and the wording files are not pinned in the manifest. | A forged O99 row with a new digest, or a rewritten digest in O49, passes. Both are visible in the diff. | Pin the digests or row IDs, or state that check 4 is a consistency check. |
| SEC-3 | Medium (repository posture, outside D6's diff) | Branch protection on `main` requires 0 approvals and code-owner review is off, so the CODEOWNERS lines are advisory. This was verified with a read-only `gh api` call. | A single PR weakening `AGENTS.md`, the manifest and the checker together has no mechanical block. | Record it in the D6 closure; the owner re-enables code-owner review once a second reviewer exists. D6 itself should not change this. |
| SEC-4 | Info | An empty `required_sentences` list loads. | Delete entries and regenerate. | A floor of IDs. |
| SEC-5 | Info | `scripts/` is first on `sys.path`. | A planted `scripts/json.py`; but that is PR-controlled code anyway and the job holds no secrets. | Optional: `python3 -I`. |
| SEC-6 | Info | Nested and local instruction files are not hashed. | `sub/AGENTS.md`. | None for D6; the adapter checker already forbids shadow files. |

## On the `CHANGE_REQUEST`

The builder's reading is correct. Accepting both IDs is not a security regression. The reviewer prefers the plan correction to `AGENT-CONTRACT-PLAN` with a single ID, which needs no new ledger row. "Do not merge until decided" is procedurally right, but not a security blocker.

## Attacks tried

| Result | Attacks |
| --- | --- |
| Fail, as wanted | an HTML comment appended; a NUL byte; a look-alike letter; a BOM; an NFC/NFD change; heading renames; a reorder; duplicate or undeclared sections; a moved sentence; a symlinked `AGENTS.md`; duplicate JSON keys; a missing manifest; invalid UTF-8; a version downgrade |
| Pass, harmless normalisation | a lone CR; extra blank lines |
| Pass, reported as findings | trailing invisible characters (SEC-1); a forged or rewritten ledger digest (SEC-2) |

- **Generator abuse:** it refreshes hashes only, refuses missing sentences or undeclared sections, is never run by CI, and follows no symlink.
- **CI routing:** no gap found. Matching is case-folded, nested paths and renames are covered, NUL-delimited, and the check fails open to "run everything".
- **`if:` condition:** identical to the adapter step's.
- **Test execution:** an argv-only `git` call and the repository's own classifier run on a fixed scratch repo.
- **Workflow posture:** unchanged (`contents: read`, `pull_request`, no secrets).
- **Supply chain:** no new dependency.

## Checks run

- The checker passes, and its tests pass (32).
- 10 content mutations and 2 ledger forgeries were run in a scratch copy.
- A read-only `gh api` read of branch protection.
- A full read of the diff.
