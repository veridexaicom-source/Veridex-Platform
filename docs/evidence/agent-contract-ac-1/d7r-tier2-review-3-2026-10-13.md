# D7 rebuild targeted Tier 2 re-review 3 (PR #611, plan 0.8.5)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #611, D7 of `AGENT-CONTRACT-PLAN` revision 0.8.5; scope `git diff 66fdfb7c b27b8bb5` |
| Head reviewed | `b27b8bb5a32e54e2768a9b80615a4fedd0da5ed5` (base `2e9e0036f7ebca2a7c285751bf5f72b81eb2084b`) |
| Reviewer | Independent Tier 2 adversarial reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-13 |
| Verdict | **APPROVE**, bound to head `b27b8bb5`. F1 is fixed; three low findings and one info item; none blocking |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file |
| Bar | Full bar for an executable-path change |

## Findings

| ID | Severity | Location | Defect | Scenario |
| --- | --- | --- | --- | --- |
| G1 | low | `d7-build-record-2026-10-12.md`, S2 row | The F2 fix says O50 records "the branch, the expiry and the CODEOWNERS scope"; O50's authorization sentence names only the branch and the expiry; CODEOWNERS appears in O50 only as a file change | A reader thinks the ledger records the `.github/CODEOWNERS` scope of the push authorization |
| G2 | low | `d7r-security-review-1-2026-10-12.md` disposition | Still says the push authorization is "(quoted in O50)", the claim F2 fixed in the build record, left in a second place | Same as the original F2 |
| G3 | low (fails closed) | `gate-ledger.md` O50 Decided-by (end) | "The merged tree differs from that head only by review-record files" fails if `main` moves before the merge; with strict branch protection off, a squash onto a newer `main` brings in files the reviewers never saw; O50 then stays a proposal, and after merge only a new row can fix it | Another PR merges first and O50 silently never binds; at this head `origin/main` equals the base `2e9e0036`, so it holds today |
| G4 | info | Merge procedure | The approving records must go in as new files only; editing an existing record breaks "added"; that push must land before 22:00 UTC on 2026-10-13 or needs a new owner message under OD-9 | |

## Merge sequence walked through (reviewer)

Both reviewers APPROVE `b27b8bb5`. A records-only commit adds the new `d7r-*-3` files. Squash merge onto `2e9e0036`. The merged tree equals `b27b8bb5` plus the added records, so the condition holds. It does not ask anyone to approve the records-only commit itself, so it cannot loop.

## Loophole tests (reviewer)

A REQUEST CHANGES record does not count (APPROVE is required). One reviewer only does not count ("from both reviewers"). Records for different heads do not count ("on one PR head"). A smuggled non-record file fails the "only review-record files" test; no script, CI job or CODEOWNERS glob reads that directory apart from `lf-wording*.md`, which is hash-pinned.

## Status of earlier findings (reviewer)

F1 and D7-S6 closed. F2 closed in the build record (see G1 and G2). F3 closed (line 90 matches rule (2) and rule (5)). F4 closed (`lf-wording-5.md` line 150 lists LF-19 as "OD or rule implemented: OD-11 as revised", matching the O50 sentence). D7-S7 closed (the only change to the two round-1 records is the heading retitle).

## Checks run (reviewer-reported)

- Diff scope: exactly the seven expected files.
- `AGENTS.md`, `scripts/check-build-phase-adapters.py`, `.github/CODEOWNERS` and `lf-wording-5.md` byte-identical to `66fdfb7c` and to `1b8dfb80`; `lf-wording-5.md` SHA-256 `2868329f…6e1f` matches O50.
- `AGENTS.md` rebuilt from base `2e9e0036` plus the six frozen hunks equals HEAD byte for byte.
- `check-build-phase-adapters.py --strict` PASS; `pytest tests/test_build_phase_adapters.py` 168 passed.
- Ledger: against `66fdfb7c` only the O50 line changed; against `origin/main` one line added, none removed; no duplicate IDs; date, citations and "supersedes O49 in part" intact.
- PR body: the push authorization is quoted word for word, the binding condition matches O50, review status stated correctly.
- `lint-plan-template.py` and `lint-plan-integrity.py` exit 0 on the changed files and repository-wide.

The plan section 15 limits are not made worse.

## Builder disposition (not part of the review)

The builder did not edit any existing record in response to G1 and G2, because O50's condition requires the merged tree to differ from the reviewed head only by added files. G1 and G2 are recorded here as low wording inaccuracies: the build record's S2 row and the round-1 security record's disposition overstate what O50 records of the push authorization; the authorization is quoted word for word in the PR body, and O50 records the branch and expiry. G3 is handled by the merge procedure (the owner confirms `origin/main` equals `2e9e0036` immediately before merging; if it has moved, O50's condition needs a recorded decision before merge). G4 is satisfied by adding this record as a new file inside the authorization window.
