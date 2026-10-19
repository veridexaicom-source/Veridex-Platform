# Tier 2 plan review, iteration 3: AL-1 plan revision 2

| Field | Value |
| --- | --- |
| Reviewed | PR #688, head `932d64a5bc2dd7136a25475177e3a1b3568122c1` (fresh session; not the iteration 1 or 2 reviewer) |
| Base | `d643602e` |
| Role | Tier 2 plan reviewer (adversarial) |
| Reviewer | Separate session, model `claude-opus-5-5` (self-reported); the planner was `claude-sonnet-5-5`. Independence tier 2 by self-report |
| Date | 2026-10-19 |
| UTC start | 2026-10-19T16:12Z (approximate: the time the review was launched, taken from the session transcript; the session was interrupted by a rate limit and resumed) |
| Pass type | Full Context Review |
| Verdict | **REQUEST CHANGES** (one material finding R1, about the retained records, not the plan text) |

Iteration 2 findings F1, F2 and N-A to N-H are closed in the plan text. A simulation showed a real D3 can meet every EG3 clause together: a new `## Shared Lessons` section before `## Governing Principle`, a manifest part with a hand-written `declared_by`, an added required sentence, the README "Reading lessons" edit and three CODEOWNERS lines pass `check-agent-contract.py`, change no existing part hash and leave the header untouched. The README edit trips neither the linter nor its tests (they use a stub README).

| ID | Severity | Finding | Material |
| --- | --- | --- | --- |
| R1 | Medium | The retained review records lack the UTC start time and pass type that standard Sections 9 and 9.1 require | Yes |
| L1 | Low | "Stale-checkout rule" still named in the D3 closure condition, EG3 and the registry title of `EG.AL.3` (registry is append-only; note only) | No |
| L2 | Low | The exception C lapse row states as fact that `AGENTS.md` reverts while Section 2 leaves it open | No |
| L3 | Low | EG1's validity trigger is tripped by the D3 README edit; order not stated | No |
| L4 | Low | The read rule does not say what to do if the fetch fails or what `origin` means | No |
| L5 | Low | `declared_by` ordering not stated | No |
| S1 | Info | Section 8.7 allows tier 1 as minimum for EG4; standard Section 18 wording says tier 2 | No |
| S2 | Info | The linter exempts `README.md` from the authority-phrase tripwire, so D4 must attack the README read text too | No |

Owed: fix R1 and L1 to L5, retain this report, then iteration 4 (a fresh Full Context Review of the new exact SHA; cap 5), green CI. The approval row must name the exact approved SHA and links to iterations 1 to 4, record the OQ-1 and OQ-2 readings, accept the new Section 15 rows, decide whether `AGENTS.md` falls under exception C, accept any `UNKNOWN` times, and must not authorize any D3 push, D3 wording, branch-protection change, or maturity state beyond recording Specified. Ordering: a separate approval PR adds the ledger row and the Maturity Register row (Planned links the plan; Specified links this review chain and the row); the D3 wording row goes in the D3 pull request itself.
