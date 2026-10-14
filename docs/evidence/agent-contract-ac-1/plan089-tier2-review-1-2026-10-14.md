# Tier 2 review 1: AC-1 plan revision 0.8.9 (PR #630)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (adversarial, read-only); not the author |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Author of the change | `claude-sonnet-5-5` (Builder); independence tier 2 (different model, separate session; I wrote none of the reviewed text) |
| Commit (reviewed head) | `528560684aa0690cbeb7b26219ff29910f1f7b83` (draft PR #630; `gh pr view` headRefOid matches), base `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; delta `git diff origin/main...HEAD`; PR #630 title and body; cited files on `main` and in PR #629 (`origin/docs/ac1-eg3-evidence`, head `655e5b05`) |
| Date and UTC window | 2026-10-14, 13:18 to 13:22 UTC (plus report writing) |
| Scope boundary | The 0.8.9 delta, the PR body, the files it cites, ledger rows O55 to O57. Not the security-specialist pass, not the contract wording, not a closure decision. |

## Result

**REQUEST CHANGES**, bound to `528560684aa0690cbeb7b26219ff29910f1f7b83` only. One material
finding (M1): the Closure Readiness bullet still says "two rows are `PARTIAL`", but this
revision adds a third `PARTIAL` row and the PR body says three. The fix is one bullet. The rest
of the delta is accurate in substance; eight non-material findings below. This is not an owner
approval, a ledger decision or a closure verdict. AC-1 stays `OPEN`.

Claims checked and true (`VERIFIED` unless noted):

- (a) Scope: only the plan changes. Hunks fall in Document Control, the history list, section 13
  (EG3 row) and section 16. Section 8.1 SHA-256 is `19b5101b...` at base and head. No section 8
  or section 15 line, no `AGENTS.md`, OD or lf-wording file is touched. No gate Result changes.
- (b) Every file named in the EG3 cell exists on `main` or in #629. Re-runs at `b6aff91d`:
  `closure-candidate-tier2-review-opus` (EG3 row, byte-identical, SHA-256 `9938d46f`/`a484eb2b`),
  `plan088-tier2-review-1` (line 27-29), `plan088-security-review-3` (line 17) say so explicitly;
  `plan088-security-review-1` says "determinism claim is real (I re-ran the D4 report myself)",
  not literally "byte-identical" (inherited from 0.8.8). The EG3 Result cell is not a new
  unconditional PASS: it says PASS "as approved in revision 0.8.8 and recorded in ledger row
  O57", which matches O57.
- (c) Tier 2 row correction is right: round 2 says "I did not re-run the D4 report". New rows:
  heads `c12f9204` and `5d4e897d`, verdicts, date, "independence tier 2" wording, the Opus
  header (self-report, window 12:55:19 to 13:05:03 UTC, head `5d4e897d`), 13 own attacks: all
  match the records. Exactly three `PARTIAL` rows in section 16; no `PENDING` Result. The
  citation-audit reason "section 8.8 item 3 names this line and it was not edited" is true
  (plan line 844; line 306 still reads "CLAUDE.md §12").
- (d) History 0.8.9 (e): the short-SHA point matches Opus finding A-3; "18 retained evidence
  files" matches Opus finding A-2. The entry says #629 must merge first.
- (e) Status `DRAFT` and revision `0.8.9` in both blocks; both Approver cells say 0.8.9 is a
  DRAFT, not approved.
- The notes file's claim of 104 `claude-opus-5-5` model fields rests on a harness transcript I
  cannot see: `UNKNOWN` to me, not a defect.

## Findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| M1 | Yes | VERIFIED | Closure Readiness, "Evidence Manifest" bullet (line 1162) | Says "two rows are `PARTIAL`" and names two. Section 16 now has three (`awk` count: 3; the new EG3 notes and correction row). The PR body says three. This is the bullet a closure reviewer reads for manifest completeness, and the plan now contradicts itself. | Say three rows and name the notes and correction row. |
| N1 | No | VERIFIED | EG3 Evidence cell | "(EG3 security confirmation: CONFIRMED)" follows a list of three security passes. Only `plan088-security-review-3` carries that line; `d1-security-review-1` and `plan087-security-review-4` (EG3 then `PENDING`) do not. | Attach it to `plan088-security-review-3` only. |
| N2 | No | VERIFIED | EG3 Evidence cell; history (a) | `plan088-security-review-2` is dropped, though it re-ran D4 at `b6aff91d` byte for byte and recorded "EG3 security confirmation: CONFIRMED" (line 17). History (a) reads as a full list. | Add it, or say "including". |
| N3 | No | VERIFIED (plan) / DOCUMENTED (PR #626 body) | Section 16 notes and correction row | "the Builder wrote both and no reviewer has read them". PR #626's body records two Opus review rounds of the correction file (round 2: "file correct"); the correction file says "Review state is recorded in PR #626". No review record is in the repository. | Say the correction was reviewed only in PR #626, with no record in the repository. `PARTIAL` can stay. |
| N4 | No | VERIFIED | Section 7.6 table; Closure Readiness bullets 1 and 2 | "effective only on the owner's approval ... of the head that carries it" and "`Verified` (static) once this revision is approved" now read as 0.8.9 (a DRAFT), while the EG3 cell says PASS from 0.8.8 and O57. | Name 0.8.8 / O57 in place of "this revision". |
| N5 | No | VERIFIED | History 0.8.9 (d) | "which the 0.8.8 history entry did not list" is ambiguous: the 0.8.8 entry does name `plan088-tier2-review-3` and `plan088-security-review-3`. Only section 16 lacked rows. | Say "which section 16 did not list". |
| N6 | No | VERIFIED | Section 16 Opus row | "one owner decision (B-1) and four wording points": the Opus report also marks B-4 "No (owner decision)". | "two owner-decision points (B-1, B-4) and three wording points", or quote the report. |
| N7 | No | VERIFIED | Section 16 notes row | "the 48 evidence files": the notes say 48 files "under `docs/evidence/` or an `archive/` directory". | Use the notes' wording. |
| N8 | No | VERIFIED | Parent Approver cell; history 0.8.8 | 0.8.8 is still "to be recorded by a superseding ledger row" / "(not yet appended)", though O57 is on `main`. Earlier revisions corrected this kind of thing. | Note that O57 records it. |

## Failure proof

| Attack | Outcome |
| --- | --- |
| Look for edits outside the stated scope (`git diff -U0` hunk lines vs section headings; section 8.1 SHA at base and head) | Failed to break: only Document Control, history, EG3 row, section 16 |
| Check each named file exists (`git ls-tree origin/main`, `git diff --name-status origin/main...origin/docs/ac1-eg3-evidence`) | Failed to break: all exist; two only in #629 |
| Check each "re-ran D4, byte-identical" attribution in the source records | Mostly held; security-review-1 wording weaker (noted above); security-review-2 omitted (N2) |
| Check the "CONFIRMED" attribution against each security record | Broke wording: applies to one of three (N1) |
| Look for a new unconditional EG3 PASS, compared with O55 and O57 | Failed to break: Result cites 0.8.8 and O57 |
| Count `PARTIAL` rows in section 16 and compare every place that states the count | Broke: Closure Readiness says two (M1) |
| Check the section 16 claims against PR #626 | Broke wording: "no reviewer has read them" (N3) |
| Byte scan of added lines (non-ASCII other than §, `git diff --check`) | Failed to break: clean |
| Owner reads only the PR body | Body is accurate (three `PARTIAL`, EG3 stays PASS from 0.8.8, depends on #629). The quoted owner message "fix all issues to close EG3" could suggest AC-1 is closer to closure than it is, but the body excludes any verdict. |
| Owner reads only Closure Readiness | Would think two `PARTIAL` rows (M1) and might read EG3 as pending 0.8.9 approval (N4) |

## Commands

`git -C <wt> rev-parse`, `merge-base`, `fetch`, `diff --stat|--check|-U0 origin/main...HEAD`,
`ls-tree origin/main`, `diff --name-status origin/main...origin/docs/ac1-eg3-evidence`,
`show origin/docs/ac1-eg3-evidence:<path>`, `log origin/main`, `merge-base --is-ancestor`;
`grep` on the review records, the closure candidate and ledger rows O55 to O57; the section 8.1
extraction at base and head; `gh pr view 630` and `626`; in the worktree:
`python scripts/check-agent-contract.py` (pass), `check-build-phase-adapters.py --strict`
(PASS), `lint-plan-template.py` and `lint-plan-integrity.py` on the plan (pass),
`lint-pr-governance.py --root . <PR body>` (pass), `pytest -q tests/test_build_phase_adapters.py
tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` (250 passed).

## Limitations

- Static review only. I cannot see the Builder's or owner's sessions or the harness transcript
  (the 104 model fields are `UNKNOWN` to me). I did not re-run the D4 report; I checked only
  that the records say what the cell says.
- PR #626's review rounds are known only from its body (`DOCUMENTED`).
- Not a security-specialist pass. The validators do not check Result or count wording (known
  gap S5).
