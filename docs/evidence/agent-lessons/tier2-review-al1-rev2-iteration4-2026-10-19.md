# Tier 2 plan review, iteration 4: AL-1 plan revision 2 (PR #688)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (adversarial). Fresh session. I did not run iterations 1 to 3 and did not write the plan |
| Head reviewed | `857c96a1ba01fbaeea7bedccf791113f65ed3111`. Matches `origin/docs/al-1-plan-rev2` and the PR `headRefOid` (`VERIFIED`) |
| Base | `d643602e2d722c3c64663b7df1cca7629c215e63`, still the tip of `origin/main` at 16:34Z (`VERIFIED`) |
| Blobs at head | Plan `0dd5c0c019d9a685812f1dfbc41367bb9a4192cc`; registry `bc941678b032211a1eb6e3c0a7f702bae859d858` |
| Model | `claude-opus-5-5` (self-reported). The planner is `claude-sonnet-5-5`, so this is tier 2 by self-report |
| Date | 2026-10-19 |
| UTC start | 2026-10-19T16:28:59Z (from `date -u`, run first). Ended at about 16:35Z |
| Pass type | Full Context Review on the exact candidate SHA |
| Standard | `VERIDEX-PLAN-STANDARD` 4.0.0. This review began after it took effect (13:56:13Z) |

## VERDICT: APPROVE WITH NON-MATERIAL FINDINGS

R1 and L1 to L5 are closed or reduced to notes, and I found no new material finding. Under standard Section 18, a fresh Full Context Review with zero material findings ends the loop with a pass. This is iteration 4 of a cap of 5.

Two things are still owed before the owner merges an approval:
- CI on `857c96a1` was still pending at 16:34Z.
- The approval row must carry the readings listed under "Owed before approval".

## Closure table (iteration 3 findings)

| ID | Status | Evidence (new text quoted) |
| --- | --- | --- |
| R1 | Closed, with a caveat | Reports 1 and 2 gained "UTC start … (approximate: the time the review was launched, taken from the session transcript)" and a "Pass type" row. Report 3 was added with the same fields. Each claimed start falls 5 to 65 s after the committer time of the SHA it reviewed (c00f1ba5 at 15:54:55Z vs 15:55Z; ced10db4 at 16:02:40Z vs 16:03Z; 932d64a5 at 16:11:55Z vs 16:12Z), so the times are consistent (`VERIFIED` against git). The transcripts themselves are outside the repo and I could not read them, so the times are `DOCUMENTED` only. Caveat: see N4 |
| L1 | Closed in the plan, open in the registry | The D3 closure condition now reads "the `origin/main`-only read rule". The EG3 assertion now reads "read (`origin/main` only), rank and write rules". The registry title of `EG.AL.3` still says "stale-checkout rules". See N5 |
| L2 | Closed | Lapse row: "may revert … (ledger row O82 item 4; the validator pin is named there, `AGENTS.md` and the manifest only if the approval row reads exception C that way)" |
| L3 | Closed, but adds N1 | EG1 now says "EG1 is recorded on the README as it stands after D3 merges, because D3 edits its 'Reading lessons' text" |
| L4 | Closed, but adds N3 | Section 8.3 now says "`origin` means the canonical repository (the D6 drill clone is the named exception). If the fetch fails … use the last fetched `origin/main` and say so, or continue without lessons and report it" |
| L5 | Closed, but adds N2 | Section 8.3 now says "The binding row for the D3 wording is added in the D3 pull request itself … that row's ID is the `declared_by` value, and the row names the SHA-256 of the new section". The O78 precedent is real: #674 (`2468f590`) added both row O78 and the `## Maturity Register` section (`VERIFIED`) |
| S1 | Unchanged (Info) | Section 8.7 still sets tier 1 as the minimum for EG3 and EG4. Section 18 is part of the Agent-Team profile, which this plan does not use (standard Section 14: Sections 1–13 suffice). Acceptable |
| S2 | Closed | D4 now attacks "the README 'Reading lessons' text itself (the linter exempts `README.md` …)". The exemption is real: `lint-agent-lessons.py` line 462 skips README (`VERIFIED`) |

Iteration 1 and 2 findings re-checked at head. All still hold:
- M1: the ID registry field is present.
- M2/EG3: the diff checks are intact.
- M3: D4 attacks the D3 policy text.
- M4/F1: the read rule is `origin/main` only, and the D3 path list includes the README text.
- M5: rank is "not a level of the Section 0 ordering".
- F2: EG6 has two negative cases, and the drill clone makes case (2) passable.
- N-A to N-H: no regression.

## Findings

| ID | Severity | Finding | Evidence | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| N1 | Low | Maturity sequencing is unclear after the L3 fix. D1's "Maturity transition: Specified" is gated by EG1, and EG1 is now recorded only after D3 merges. Section 7.1, however, has the Specified cell of the Maturity Register filled in the approval PR. The register and the plan table ("Lessons store and linter: Specified No") would then disagree | Plan Section 6 row D1, EG1, Section 7.1 | Approval row: state that the AL-1 register Specified cell rests on the plan review (`AGENTS.md` reviewer checkpoint 1) and claims neither EG1 nor D1's deliverable-level Specified. A plan edit would also work, but it costs iteration 5 | No. It touches a maturity claim, so it is not deferrable under the Section 18 test; resolve it in the row |
| N2 | Low | Section 8.3 says the D3 wording row is added in the D3 PR itself. EG3 also accepts a row whose Decided-by cell links "an earlier merged pull request". The two do not match | Plan 8.3 vs EG3 pass threshold | Approval row: the 8.3 same-PR rule controls, or the D3 builder follows 8.3 | No |
| N3 | Low | The read rule defines `origin` but gives no check. In a fork or a mis-remoted clone, `git show origin/main:…` reads an unreviewed main. If the "drill clone" exception appears in the `AGENTS.md` text, a prompt could claim it to get a non-canonical lesson read. Lessons stay `DOCUMENTED` and below policy, which limits the impact | Plan 8.3 | D3 text: tell the agent to compare `git remote get-url origin` with the canonical URL, and keep the drill exception in the drill procedure, not in `AGENTS.md`. Add both to D4's attack list | No |
| N4 | Low | The retained review records were written by the planner, the party under review, as summaries. Records 1 and 2 were edited in place at 857c96a1 to add the fields. Standard Section 7 asks for an "unedited result and verdict" and says in-place edits invalidate evidence under an append-only path. Nothing declares this folder append-only yet, and the branch is unmerged. The full reviewer outputs exist only in transcripts outside the repo | `git diff 932d64a5..857c96a1 -- docs/evidence/` | Approval row: accept the records as planner-transcribed summaries with approximate, transcript-derived start times (`DOCUMENTED`). Retain this report verbatim and do not edit records 1 to 4 again; any correction becomes a new, linked file | No |
| N5 | Low | The registry title of `EG.AL.3` still says "stale-checkout rules". The registry is new in this PR and unpublished, so it could still be fixed without breaking the append-only rule. Once merged, the stale title is permanent. `alias_of` direction (the scoped entry points to `D1`) has no repo precedent to compare against | Registry line 54 | Fix the title before merge (needs iteration 5), or have the approval row record that the title is stale and the alias ID governs | No |
| N6 | Info | The preface "all listed here" leaves out the EG1 change and the 8.3 `origin`, fetch-failure and `declared_by` additions | Plan lines 36–44 | Optional | No |
| N7 | Info | The PR body says "Risk: documentation (Tier C)". The plan itself governs Tier A D3 work | PR body | Optional wording | No |
| N8 | Info | Two Section 15 rows from revision 1 have the expiry "None". Section 10 needs residual risks "dated" at closure | Plan Section 15 rows 5 and 7 | Settle at closure | No |

## Attacks tried

| Attack | Result |
| --- | --- |
| Are approximate, launch-time UTC starts enough for Section 9? | The standard sets no precision. Each start is consistent with the git committer times. Acceptable as `DOCUMENTED`; the row must accept it (N4) |
| New inconsistencies in 932d64a5..857c96a1 | Found N1, N2 and N5. The rest of the edit is consistent |
| `declared_by` ordering vs the `AGENTS.md` binding rule and the checker | Consistent: the row binds when the owner merges the D3 PR. The checker only requires `declared_by` to be a string (lines 158–159) and checks part order, sections 0–16, and that Governing Principle is last; an unnumbered new section passes. Risk: if the D3 row names `AGENT-CONTRACT-PLAN`, `check_ledger` requires lf-wording hashes in it. That is for the D3 builder to avoid |
| Fetch-failure sentence vs Invariants 1 and 4 | Consistent: the fallback is still a merged main or no lessons |
| Section 15 rows and expiries | 2026-12-11 for exceptions A and C matches O82 (`VERIFIED`). The lapse row is now hedged correctly |
| Maturity table | All cells No or N/A with reasons. Effective maturity is "Not started". Conservative and correct, apart from N1 |
| Registry | PyYAML loads 12 entries, scope AL, IDs contiguous, status active, filename follows `<plan-stem>-id-registry.yaml` |
| Undeclared substance changes vs base | Only N6 |
| Facts | All `VERIFIED`: f8171920 and 74f5fbe9 are on main; CODEOWNERS and `AGENTS.md` have no "lesson" match; branch protection (standing `gh api` read) shows approvals 0, code-owner false, strict false; `ci.yml` runs the lessons linter on every PR and on main pushes, together with the adapter and contract checks |

## Mechanics

All passed: `lint-plan-integrity.py`, `lint-plan-template.py --require-canonical` on the plan, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`, `lint-agent-lessons.py` (0 lessons), the unittest suite (7 OK), and `lint-pr-governance.py` on the PR body.

`lint-plan-template.py` also passes on the three reports, but only vacuously: their file names do not contain "plan" or "phase", so it does not treat them as plans.

No file under `.github/` is in the diff. `gh pr checks 688`: Fast validations and PR governance contract were both pending at 16:34Z.

## Owed before approval

1. Green CI on `857c96a1`.
2. Retain this report verbatim. Committing it to #688 moves the head. Either put it in the separate approval PR, or have the approval row name the plan and registry blobs above and confirm that `git diff --name-only 857c96a1..<merge head>` lists only the new report.
3. The owner's approval row, added in a separate PR. It must say:
   - It approves AL-1 revision 2 at `857c96a1` (the plan and registry blobs above).
   - It links the iteration 1 to 4 records.
   - It records the OQ-1 reading (no budget unless the plan opts into Agent-Team, despite the last bullet of 13.1) and the OQ-2 reading.
   - It accepts the new and changed Section 15 rows.
   - It decides whether `AGENTS.md` and the manifest fall inside exception C.
   - It accepts N1 to N5 as worded above.
   - It accepts the approximate start times.

   It must NOT authorize:
   - any D3 push (each one needs a typed owner message, because it changes CODEOWNERS);
   - any D3 wording (that is a separate row in the D3 PR);
   - any branch-protection change;
   - Coded or any later maturity state;
   - any merge by an agent.
4. The Maturity Register row, in the same approval PR: Planned links the plan; Specified links the review chain and the approval row, dated at merge. Coded stays empty.

Order: CI green, then the approval PR (ledger row, register row, iteration 4 report), then the owner merges. D3 comes after that, with its own wording row.

## Residual risks

- Reviewer identities and independence are self-reported, and the records are planner-transcribed (N4).
- Exceptions A and C expire 2026-12-11. If C lapses after D3 merges, what "unapproved" means is still undefined.
- If the planner edits anything to fix N1 to N5, the next pass is iteration 5, the last under the cap.

Worktree and ref `pr688-t2d` deleted. Nothing was pushed, commented on, merged or edited.
