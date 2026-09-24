# Gate 14: owner acceptance of verifier Tier 0 for G14-C1 to G14-C5

**Decision (2026-09-24):** the repository owner accepts **Tier 0** verifier independence for acceptance checks G14-C1 to G14-C5. The owner's words in session were "accept Tier 0 for C1–C5".

## Why this record exists

Gate 14 is high-risk under CLAUDE.md §12, because it covers CNPG, Temporal and Redis persistence, operators, and secrets. The veridex-gate skill (§6) says a high-risk gate needs Tier 2 or higher to PASS, "unless the user explicitly accepts a lower tier; record that acceptance in the closure record". The closure record does not exist yet, because Gate 14 cannot close until Gate 13 does. This file is the dated acceptance, and the closure record must cite it.

## What Tier 0 means here

The same agent (Claude Code) wrote the check tooling, ran or supervised the runs, and reviewed the results:

- **The tooling:** `tools/gate14-c5-harness`, `tools/gate14-temporal-worker`, `tools/gate14-data-harness` and `tools/gate14-data-worker`.
- **The adversarial review:** also done by that agent.
- **Who ran each check:** the owner ran C1, C2 and C4 in their own shell, and the agent ran C3 and C5. The owner running a check does not make its review independent.

## Scope

| Check | Evidence |
|---|---|
| G14-C1 | `g14-c1-20260924t130442z-1b12c03a.txt` |
| G14-C2 | `g14-c2-20260924t130442z-1b12c03a.txt` |
| G14-C3 | `g14-c3-20260924t125925z-3632c326.txt` |
| G14-C4 | `g14-c4-20260924t130442z-1b12c03a.txt` |
| G14-C5 | `g14-c5-20260924t001044z-004d7562.txt` |

This acceptance covers only these five checks and only these runs. It does not cover:

- the E-checks, B-checks or S-assertions
- any later rerun of C1–C5
- any other gate

## Risk accepted

No independent party has looked for a defect in the harnesses that would make a check pass when it should fail. These safeguards reduce that risk but do not remove it:

- Every PASS clause is written out with its measured values in the evidence.
- The harness tests include a failing case for each clause.
- The worker's integration tests run against the real server software, including adversarial cases.

A Tier 2 review can still be done later. If it finds a defect, the affected checks are rerun, and this acceptance does not stand in the way.
