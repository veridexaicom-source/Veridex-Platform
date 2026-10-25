# Tier 2 plan review, iteration 1: AL-1 plan revision 3 (PR #703)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (adversarial). Not the Builder; I did not write or edit the plan and pushed nothing to its branch |
| Reviewed | PR #703, head `b3b7e5a6102dd451da8326591fe1b7bab30a7f8a` (`origin/docs/al1-plan-rev3` matches the PR `headRefOid`; `VERIFIED`), `docs/governance/agent-lessons-plan.md` revision 3 (`DRAFT`) |
| Plan blob | `75b5f367d2d3735aa6b80aa0d7da69325035dafc` (`git hash-object`, `VERIFIED`). Revision 2 blob at `9b049c4b`: `0dd5c0c019d9a685812f1dfbc41367bb9a4192cc` |
| Base | `9b049c4b7ed45152928c77df0399c5b119499423` (tip of `origin/main` at review time; the head's parent). The PR changes one file (`git diff --name-only 9b049c4b HEAD`): the plan |
| Standard | `VERIDEX-PLAN-STANDARD` 5.0.0, read from the checkout at the base |
| Pass type | Full Context Review of the exact head SHA (first review of revision 3) |
| Reviewer model | `claude-sonnet-5-5` (self-reported, not authenticated) |
| Independence | Separate session from the Builder and from the four revision 2 reviewers (`claude-opus-5-5`); started by another session, not the repository owner. **Not model-independent:** the plan names the revision 3 Builder as Claude Code (Sonnet 5.5), the same model as this reviewer. The task asked for a separate model; I could not provide one. Standard Section 7 asks for a separate session and a fresh final reviewer, and `AGENTS.md` asks for a separate model "when practical". The owner should decide whether a different-model pass is wanted before approval |
| UTC start / end | 2026-10-20T23:18:12Z (`date -u`, run first) / 2026-10-20T23:23:09Z. The sandbox clock may differ from wall time |
| Verdict | **REQUEST CHANGES** (two material findings, M1 and M2) |

## Verdict summary

Revision 3 does what it says on the substance. Sections 5 and 8.2 to 8.4 are byte-identical to revision 2, every Exit Gate assertion, method, threshold, evidence and revalidation cell is unchanged, the Review Manifest rows match the retained records, nothing claims `Specified` or later for revision 3, and the Maturity Register is untouched. All seven checks pass. Two defects block approval: the review counter is reset without support in the standard, and the Unit Register breaks the standard's status rule. Both are small to fix.

## Commands run (venv with `pyyaml==6.0.2` and `pytest`, `python -I`)

| Command | Result |
| --- | --- |
| `git remote get-url origin` | `https://github.com/veridexaicom-source/Veridex-Platform.git` (allowed form) |
| `git fetch origin`; `git rev-parse HEAD origin/main` | HEAD `b3b7e5a6`, `origin/main` `9b049c4b` (not moved; diff base unchanged) |
| `scripts/lint-plan-template.py --require-canonical docs/governance/agent-lessons-plan.md` | passed |
| `scripts/lint-plan-integrity.py docs/governance/agent-lessons-plan.md` | passed |
| `scripts/validate-plan-standard-v5.py` | passed |
| `scripts/check-agent-contract.py` | passed |
| `scripts/check-build-phase-adapters.py --strict` | passed |
| `scripts/lint-agent-lessons.py` | passed (0 active, 0 superseded, index 0/150) |
| `pytest -q tests/test_lint_agent_lessons.py` | 7 passed, 74 subtests passed (matches the Evidence Manifest) |
| scripted section and cell diff of the plan against `9b049c4b` | see attack 1 |
| mutation: Unit Register status `DRAFT` to `BOGUS` in a scratch copy | `lint-plan-template.py --require-canonical` and `lint-plan-integrity.py` both still pass, so neither checks the register (matches exception D of row O90) |
| `gh pr view 693 / 694 / 702 / 703`; `gh api .../branches/main/protection` | #693 merged 2026-10-20T11:32:54Z, merge commit `f23b97ca54c7666f7909e8e78e44c335fe9be164`; #694 merged 2026-10-20T20:56:55Z; #702 open draft; #703 open draft; protection: 9 required checks, 0 approvals, code-owner review off, `strict` false |

## Attacks and results

| # | Attack | Result |
| --- | --- | --- |
| 1 | Did revision 3 change any threshold, invariant, scope, lesson format or Exit Gate threshold? | **Held.** Scripted diff against `9b049c4b`: Section 5 identical; Sections 8.2, 8.3 and 8.4 identical; for EG1 to EG6 the assertion, D/invariant, maturity, method, proof class, threshold, evidence, revalidation and result cells are each equal to revision 2 (the old "Pass threshold" column maps to the new "Threshold"; one new column, "Protected? / owner", is added). Section 6: risk tiers D1 B, D2 B, D3 A, D4 B, D5 C, D6 B are preserved; the old "Type" and "Model class" columns are dropped (model class belongs to the Agent-Team profile the plan does not use). Section 3.1 and 3.2 text unchanged. `VERIFIED` |
| 2 | Is every 4.0.0 citation replaced by a correct 5.0.0 one? | **Mostly held.** Section 8.7: "hardening loop in standard Section 7", Tier A "5 builder and 11 review ... Section 10", final pass "standard Section 7", all correct against the 5.0.0 text. Section 6.1: "Standard 5.0.0 Section 3" (registration, aliases) is correct. Section 15 and Section 2 cite 4.0.0 only to say the exceptions still cite it (correct, row O90). Section 13 line "Standard Section 9 loop" in EG4 is still a 4.0.0 citation; in 5.0.0 Section 9 is Closure and the loop is Section 7 (N1). `grep` for `13.1`, `Section 18`, `Loop Charter` finds none |
| 3 | Do the Review Manifest rows match the four retained records? | **Held.** Rows 1 to 4: candidate SHAs `c00f1ba5…`, `ced10db4…`, `932d64a5…`, `857c96a1…` equal the "Reviewed" cells of the records; verdicts REQUEST CHANGES, REQUEST CHANGES, REQUEST CHANGES, APPROVE WITH NON-MATERIAL FINDINGS match; material counts 5, 2, 1, 0 match the finding tables; UTC 15:55Z, 16:03Z, 16:12Z, 16:28:59Z match the records' "UTC start"; model `claude-opus-5-5` (self-reported) matches. Row 4 packet hash is the revision 2 blob `0dd5c0c0…` (matches the record and row O85). Rows 1 to 3 say `UNKNOWN` for the packet hash, as the records name none. `VERIFIED` |
| 4 | Does anything claim `Specified`, `Coded` or later for revision 3, or touch the Maturity Register? | **Held.** Section 7.1 says revision 3 needs its own review record and the Builder sets no maturity state. Unit Register says "See `docs/evidence/maturity-register.md`". Both Section 7 table rows say `Coded: No`, `Verified: No`. The PR diff touches only the plan. The register's AL-1 row still rests on revision 2 and row O85 (`VERIFIED`). Note N4 on the second capability row |
| 5 | Are Protected Gate Ownership and the independence statements honest for one account? | **Held, with a gap.** EG3 and EG4 rows say `PENDING`, name the one shared account and code-owner review off, and the closing sentence says independence cannot be shown by identity. The Builder claim "`claude-sonnet-5-5`, per row O87" matches row O87 ("The Builder (`claude-sonnet-5-5`) wrote this row"). Gap: EG2 (see N2). I verified branch protection live today: matches Sections 2, 11 and 15 |
| 6 | Is the reading of review caps and the security-pass rule in 8.7 right? | **Partly.** Tier A 5/11 and Tier B 3/5, "independent security review" for Tier A and security-controlling paths, and "Full Context Review by a fresh reviewer" are right (standard Sections 7 and 10; row O90 item 2(g)). 8.7 says the Tier 2 and security reviewers are separate from each other as fact; the standard says "when practical" (stricter than required, harmless). 8.7 omits two rules that decide this very pass: the counts follow the packet across revisions, and a Tier B pass 4 or 5 needs a recorded owner-approved reason. See M1 |
| 7 | Missing failure modes, untestable gates, unsafe rollback, wrong layer, hidden contradictions | One material (M1, M2) and the notes below. Rollback (14.2) unchanged and still consistent with the manifest and pin. Gates are testable. Layer is right (repository files, CI, `AGENTS.md`). Section 2 vs 15 agree in substance (labels differ, N5). Section 6 table vs 6.1 agree (aliases, build state). D3 row points to Section 2 for an authorization that Section 2 no longer states (N3) |
| 8 | Run the seven checks | All pass (table above). They do not check the Unit Register, review counts or the registry (row O90 exception D), so they cannot catch M1 or M2 |

## Findings

### M1 (High, material): the review counter is reset and the plan does not state its review tier

- **Where:** Section 16 Review Manifest, row 5 "Counter" = `Rev 3 review 1`; Section 8.7; the Closure readiness line "a fresh Full Context Review of the final text is required before the owner's approval".
- **Standard:** Section 7 "The counts follow the packet across sessions and reviewers. A packet correction does not reset it. At the cap, stop and report every open finding." Section 12 "counts and finding history carry forward rather than reset." Section 7 "Tier B pass 4 or 5 needs a recorded owner-approved reason." Row O90 item 2 says this pass-4/5 reason "now applies to every packet".
- **Failure scenario:** The plan is one packet (`VERIDEX-AGENT-LESSONS`). Revision 2 used four review passes, and the retained iteration 4 calls itself "iteration 4 of a cap of 5". If the plan-level review is Tier B (cap 5), this review is pass 5 of 5. No owner-approved reason for pass 5 is recorded in Section 16 or the ledger. Any material finding here (M1 and M2 are two) leaves the packet at the cap, and Section 7 then says stop and report to the owner, so the planned loop (revise, then a fresh review) is not available. If instead the plan-level review is Tier A (D3 is Tier A; cap 11), the plan must say so and the counter must read 5 of 11, not 1. The plan states a tier only per deliverable, so a reader cannot tell which cap governs the Specified review of the whole plan. Revision 2 stated "The review cap is 5"; revision 3 dropped that sentence.
- **Fix at the owning layer (the plan):** state in 8.7 which tier and cap govern the plan-level Specified review; write the Review Manifest counter as a carried count (for example `Review 5 of <cap>`, with the revision 2 passes counted) or give the standard-based reason a new revision starts a new count; if the cap is 5, record the owner-approved reason for pass 5 before this pass is relied on. This is the owner's call, not the Builder's or mine.
- **Label:** the standard text is `VERIFIED` (read from `docs/plan-and-phase-standard.md` at the base). Whether a revision of an already approved packet restarts the count is `UNKNOWN`: Section 12's carry-forward sentence is about revisions after activation and "counts ... carry forward", which I read as covering this case. The ambiguity is itself the defect.

### M2 (Medium, material): the Unit Register uses a status and a unit key the standard does not allow

- **Where:** `## Unit Register`, the only row: `Unit` = `AL-1`, `Status` = `DRAFT`.
- **Standard:** Section 3 "Every expanded unit has exactly one positive-integer row ... Status is `PLANNED`, `ACTIVE`, `BLOCKED`, `CLOSED`, or `REOPENED`". `DRAFT` is a Document Control status only. The row's "Packet or record" cell also has no link, and the standard requires "supported by the linked packet".
- **Failure scenario:** `UNKNOWN` to the current linters (mutation `DRAFT` to `BOGUS` still passes both plan linters, `VERIFIED`), but once the validator-alignment work lands (row O90 exception D, expiry 2026-12-11) a validator that enforces Section 3 rejects this row, and the plan would need another revision after the owner has approved it. The plan also cannot say whether AL-1 is a unit or a parent: Section 3 says the unit register lives in the parent packet and the plan says it has no register row.
- **Fix:** use an allowed status (`PLANNED` fits an unapproved revision), link the packet path, and state in one sentence why the key is `AL-1` or use the integer the register convention requires. A one-line change; the Builder should check whether the repository has another unit-register convention I did not find.

### Non-material findings

| ID | Severity | Finding |
| --- | --- | --- |
| N1 | Low | EG4 method still says "Standard Section 9 loop". In 5.0.0 the loop is Section 7; Section 9 is Closure. The revision 3 preface lists only Sections 2, 6.1, 8.7 and 15 as re-cited, so this one slipped through. Changing the method citation changes no threshold. |
| N2 | Medium | `scripts/lint-agent-lessons.py` is a `scripts/lint-*.py` governance validator, a named security-controlling path in `AGENTS.md` Section 14, and standard Section 10 makes every such path Tier A (a path presumption can be rebutted only by independent evidence, and the result is Tier B). The plan keeps D2 at Tier B, EG2 as not protected, and the Protected Gate Ownership table has no EG2 row. Standard Section 8 says the Builder must not author a protected gate test; `git log` shows the D2 linter and its tests were committed together in one commit (`74f5fbe9`). This is inherited from revision 2 (4.0.0 had the same path presumption, and row O85 approved it), so revision 3 did not introduce it, and EG4 already requires an independent security pass of D2. The owner may want a one-line rebuttal recorded or EG2 added to the table. |
| N3 | Low | D3 row, Tests cell, still says "the D3 push carries the owner's typed message (Section 2)", but revision 3 Section 2 no longer says that (D3 is merged; the bullet now covers only a forward-repair push). A dangling cross-reference. |
| N4 | Low | Section 7 table: the second capability row says `Specified: No` while the first row defers to the Maturity Register, where row O85 recorded `Specified` for AL-1 as a whole. The two rows read inconsistently. Under-claiming is the safe direction. |
| N5 | Info | The branch-protection fact is `DOCUMENTED in row O90, read 2026-10-20` in Section 2 and `VERIFIED 2026-10-19` in Sections 11 and 15. I re-read it today (0 approvals, code-owner off, `strict` false, 9 checks): all three are true. Use one label. |
| N6 | Info | `docs/agent-contract-consolidation-plan.md:437` cites `agent-lessons-plan.md:80-81`. The lines already pointed at the wrong text in revision 2 and still do; outside this PR. |
| N7 | Info | The Evidence Manifest "Hash/ID" cell for the D2 test run holds a result string ("7 passed, 74 subtests"), not a hash, and retention is "Session only". Honest, and I reproduced the result; it is not an Exit Gate record. |

## What I could not check

- Whether the revision 3 Builder session was truly separate from the earlier planner sessions: `UNKNOWN` (the plan says Claude Code, Sonnet 5.5, for revisions 2 and 3).
- Whether the owner has approved an exception to the independent-ownership review: row O90 covers it as exception C (read, not tested).
- Model identities of the revision 2 reviewers are self-reported in their records; I did not verify them.

## Residual state

No ledger row, maturity state or approval is recorded or implied by this report. Any byte change to the plan makes this verdict stale (standard Section 7). Next step: the Builder fixes M1 and M2 (and ideally N1 and N3) in a new commit, then a fresh Full Context Review runs on that exact SHA; the owner decides the tier and cap question for M1 and whether a different-model reviewer is required.
