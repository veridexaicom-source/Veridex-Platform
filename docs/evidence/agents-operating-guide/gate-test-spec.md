# AOG-1 Stage 2 gate-test specification

For the independent gate-test implementer (row O141: a fresh agent, never a fork, working only from this
brief and the repository; its agent ID, model and gate-test commits go in the PR description). Written by the
Coder function of the Stage 2 build. The Coder wrote and edited no protected test, helper or fixture.
This file is a specification, not a test and not an approval. The specification owner is the owner, through the
approval of plan `AOG-1` (`plan.md`, "Protected gates"); the approver is the Security Reviewer.

## 1. Gate and threshold (plan, "Protected gates")

1. Governance gate: `scripts/check-agent-contract.py`, `docs/governance/agent-contract-manifest.json`, and the
   `AGENTS_SHA256`, `WORKFLOW_SHA256`, `STANDARD_SHA256` and `BUNDLE_VALIDATOR_SHA256` pins in
   `scripts/check-build-phase-adapters.py`.
2. Assertion: every control pinned before Stage 2 maps to a guide point, and its deletion and weakening tests
   still fail when the guide text is removed.
3. Threshold: every test passes on the Stage 2 head, and each test fails on a mutation that removes the rule it
   guards. The implementer proves the second half by running each mutation and showing the failure (a
   mutation table in the PR description is enough).

## 2. Facts the tests can rely on (all read from the Stage 2 head)

- `AGENTS.md` is the guide: line 1 `# Agents Operating Guide`, a `**Version:** 3.0` line, then parts in this
  order: header, `## Contents`, `## 1. Authority` to `## 19. Communication`, `## Annex A. Closed plan loop`.
  There is no Annex B. Every point is one line `- **N.N** text` (nested by 4 or 8 spaces). 416 point lines.
  The one fenced block is the template under 19.10, opened by a line that is exactly three backticks and `text`.
- The manifest has `schema` 2 and the keys `plan`, `parts` (22 entries, all `declared_by` `AOG-1`), `files`
  (the two CLAUDE.md files), `required_points` (221 entries) and `ledger_rows` (O49, O50 as before). A required
  point is `{id, section, text, replaces}`; `id` is `p` plus the point number; `text` is the whole line,
  indentation included; `replaces` lists old control ids.
- `scripts/check-agent-contract.py` has the script floor `FLOOR` (point id to section and SHA-256 of the text),
  `OLD_CONTROLS` (the 44 ids of the old `FLOOR` at `0fe521c7`) and `LEAN_GUIDE_CONTROLS` (29 ids, one per
  lean-guide rule group). `load_manifest` refuses a manifest whose points differ from the floor, whose texts
  or sections differ from the floor, or whose `replaces` lists leave an old control uncovered.
- The old text and tests are at `git show 0fe521c7:<path>`. The mapping of each old control to guide points is
  `docs/evidence/agents-operating-guide/adoption-source-table.md` sections 2 and 3, and in each manifest entry's
  `replaces` list.
- `docs/operating-guide.md` no longer exists and nothing may require it.

## 3. `tests/test_check_agent_contract.py`

Keep every old test whose subject is unchanged (structure, hashes, ledger rows, `declared_by`, CRLF, symlink,
oversize, duplicate keys, invisible character, look-alike character, HTML comment, oversize input, linear-time
input, CI wiring, CODEOWNERS coverage). Replace the tests tied to the old text. Required assertions:

1. **Real repository and CLI.** The check passes; `--write-manifest` is idempotent; an unknown argument gives
   usage and exit 2.
2. **Deletion, for every required point.** Parametrize over all 221 ids in the manifest. In a scratch copy,
   delete that point's line from `AGENTS.md`: the check fails and the message names the point id (and the part
   hash). Also delete it and run `--write-manifest`: the generator refuses (a required point is missing).
3. **Weakening, for every required point.** Replace one word of the point's line in `AGENTS.md` and refresh the
   manifest's part hash only: the check fails on the missing point. Edit the point's `text` in the manifest to
   match and refresh hashes: the script floor refuses (the floor-hash message). Blank the `text` or change the
   `section` in the manifest only: refused.
4. **Move.** Move a point's line to another section: fails. Put a pinned line inside the template fence, or
   inside a tilde fence: it does not count.
5. **Floor and manifest agree.** The set of ids in `FLOOR` equals the ids in the manifest; every `FLOOR` section
   is a part heading of the guide; the SHA-256 of each manifest text equals its `FLOOR` entry. A manifest with
   one point missing, one extra, or one duplicated id is refused.
6. **Every old control is covered.** `OLD_CONTROLS` equals the 44 old floor ids (hard-code the list from
   `0fe521c7:scripts/check-agent-contract.py`); `LEAN_GUIDE_CONTROLS` equals the 29 ids in the script. Every id
   appears in some entry's `replaces`. Removing an id from every `replaces` list is refused. Spot checks that
   state the mapping the source table gives (at least these): `od3-rule-2-relayed-text` is covered by `p2.2`;
   `od3-rule-3` by `p10.16`, `p10.16.1`, `p10.16.2`, `p10.17`; `agent-merge-no-bypass-flags` by `p8.8`;
   `section-12-credentialed-and-tenant-reads` by `p11.4`; `section-15-no-bypass` by `p17.3`;
   `lean-2b-7-merge` by `p9.12.1` to `p9.12.6`; `lean-2a-3-owner-approval` by `p6.21`, `p6.22`.
7. **Authorization and merge controls (new content, adversarial).** For each of `p2.2`, `p2.3`, `p2.3.2`,
   `p2.3.3`, `p2.3.4`, `p2.4`, `p2.6`, `p2.7`, `p8.2`, `p8.4`, `p8.5`, `p8.5.1` to `p8.5.4`, `p8.6` to `p8.10`,
   `p9.12.1` to `p9.12.6`, `p9.13`, `p10.3`, `p10.8`, `p10.11`, `p10.15`, `p10.16`, `p10.17`, `p11.4.1` to
   `p11.4.3`, `p13.7`, `pA.4`, `pA.30`: a mutation that turns the rule into its opposite (for example "never"
   to "may", "must be neither" to "may be") with the manifest and part hash refreshed is refused by the floor.
8. **Structure.** Reordering two sections, renaming a heading to dodge the splitter, a heading with a
   look-alike character, an undeclared `## ` part, a second `## Annex A.` part, `## Contents` not second, and a
   missing or edited title line each fail. A copied point line (duplicate id) fails; a point `N.N` placed in
   section `M` fails. Editing the `**Version:**` line to remove it fails; `1.x` skips the ledger-row check
   (pin this so a later change is visible).
9. **Markdown subset (new rules).** The real guide and a compliant sample pass. Each of these fails with a
   message that names the line: `<`, `>`, `$`, `\`, `~` outside a code span; an image; a link with a title; a
   reference-style link; a character reference; a double-backtick span; an odd number of backticks on a line;
   a fence other than a line that is exactly three backticks and `text`; an unclosed template fence; a
   non-ASCII or tab character in the template; a `---` line directly under text or above text; indentation of
   5, 6, 7 or 12 spaces (0 to 3 spaces before a list marker is allowed); a 4-space-indented line that is not a list item; the table rules of the old tests
   (delimiter row, cell count, blank line before and after, hidden cell). The same characters inside a
   single-backtick code span pass. The template fence content may hold `<` and `>`.
10. **Hashes.** Editing any part without refreshing the manifest fails and names the part. Editing either
    CLAUDE.md file fails. An invisible trailing character fails. A CRLF checkout passes. A symlinked
    `AGENTS.md` fails. Missing manifest fails cleanly.
11. **Ledger pins** (unchanged behaviour): removing O49 or O50, changing a wording file, rewriting a pinned row
    while keeping its tokens, moving a pin to a forged row, and naming only the phase ID all fail.
12. **CI wiring.** `ci.yml` still runs `scripts/check-agent-contract.py` and the tests of the plan job; the
    classifier sends `AGENTS.md`, `docs/governance/*`, `scripts/check-*` and the manifest to the plan job.

Tests to delete (their subject is gone): all `o86-*` and `agent-merge-*` sentence tests of the old text, the
`od3-*` and `section-12-*` sentence ids, `test_o86_the_earlier_draft_sentences_are_gone`,
`test_o86_removed_ledger_merge_pins_are_gone_and_new_section_is_declared`, `test_m12_is_a_named_residual_in_the_plan`
if the plan section no longer exists, and any test that reads `NUMBERED` as sections 0 to 16.

## 4. `tests/test_build_phase_adapters.py`

1. `docs/operating-guide.md` is not required, not pinned, and not read: remove
   `test_operating_guide_is_pinned_by_hash`; add a test that the real repository passes without that file and
   that the required-file list is `AGENTS.md`, the standard, the workflow and the four adapters.
2. `AGENTS.md` pin (`test_agents_md_is_pinned`): every mutation class of the old test (extra rule, synonym,
   look-alike, hidden comment, changed link, a changed point) still fails; add one that edits a single guide
   point (for example `p8.8`) and one that edits only the header.
3. `WORKFLOW_SHA256`, `STANDARD_SHA256` and `BUNDLE_VALIDATOR_SHA256` pin tests keep their old form: any
   byte change in the file fails; the pins on the head equal the files on the head.
4. Adapters, shadow files, symlinks, junctions, case variants, non-UTF-8 files, oversize files, ignored
   directories, strict mode and the classifier tests are unchanged and must still pass.

## 5. `tests/test_validate_plan_standard_v6.py` and `scripts/validate-plan-standard-v6.py`

The script's `REQUIRED["agents"]` is now five guide strings (the standard-where-silent clause of 1.2, and
points 5.8, 6.21, 6.22 and 12.3), `check_maturity_states` now checks point 12.3 and the standard's Section 4,
and `PINS["standard"]` moved. Required assertions:

1. The real repository passes (`python -I scripts/validate-plan-standard-v6.py`).
2. For each of the five strings: removing it from `AGENTS.md` fails with "missing required text".
3. Point 12.3 with two states swapped, one state missing, or a seventh state added fails. A standard whose
   Section 4 defines a state twice or not at all fails. The old comparison of meanings between the contract and
   the standard is gone: a test that depends on it is deleted.
4. The old expectations about `AGENTS.md` (Planner row naming Claude Opus 5.5, "Replies such as yes ... never
   qualify", the approval-record merge sentences, `## Maturity Register`) are deleted. The standard's own
   required strings are unchanged and still checked.
5. A one-byte change to the standard fails the pin test.

## 6. Other tests that read the changed files

- `tests/test_check_app_lane_paths.py`: the script's behaviour is unchanged (docstring and two comments only).
  All 214 tests pass on the head. Add one test that pins `MARKER` to `App lane (operating guide 2B)` so a later
  rename is a visible change (finding F-01), and one that runs the 9.12.1 command shape
  (`python -I <script> <body file> --base <sha> --require-lane`) on a temporary git repository and expects the
  line `App lane path check passed: N file(s)`.
- `tests/test_lint_agent_lessons.py`, `tests/test_lint_plan_template.py`, `tests/test_check_plan_approval.py`,
  `tests/test_lint_pr_governance.py` and `tests/test_lint_plan_integrity.py`: run them; section 8 lists which
  fail on the head. A failure caused only by the new guide text needs a test edit that the implementer makes;
  a failure that shows a real regression goes back to the Coder.
- Every other test that opens `AGENTS.md`, `docs/operating-guide.md`, the manifest or a CLAUDE.md file: find
  them with `git grep -lE "AGENTS\.md|operating-guide|agent-contract-manifest" -- tests` on the head.

## 7. Mutation table the implementer fills in the PR description

| Mutation | Test that must fail | Failure shown |
|---|---|---|
| Delete a floor point from `AGENTS.md` | section 3, items 2 and 3 | |
| Weaken a floor point and refresh the manifest | section 3, items 3 and 7 | |
| Edit the floor in the script to match a weakened point | item 5 (floor hash against the pinned old-control list) | |
| Remove an old control id from every `replaces` | item 6 | |
| Remove the template fence check | item 9 | |
| Change `AGENTS_SHA256` or edit one guide point | section 4, item 2 | |
| Re-add `docs/operating-guide.md` to the required files | section 4, item 1 | |
| Swap two maturity states in 12.3 | section 5, item 3 | |

## 8. Existing tests that fail on the Stage 2 head

Run by the Coder on the Stage 2 head with the old tests unchanged (`python -m pytest -q <file>`):

| Test file | Result on the head | Cause |
|---|---|---|
| `tests/test_check_agent_contract.py` | 171 failed, 55 passed | They pin the old text: sections 0 to 16, the 44 old floor ids, the old markdown subset (no `<`, `>`, `$`, fence), the old `required_sentences` key and `schema` 1. Rewrite per section 3 |
| `tests/test_build_phase_adapters.py` | 29 passed, 158 errors | The shared fixture reads `build_phase_checker.GUIDE`, which no longer exists. `test_operating_guide_is_pinned_by_hash` has no subject. Fix the fixture and rewrite per section 4 |
| `tests/test_validate_plan_standard_v6.py` | 10 failed, 126 passed | `test_planner_model_weakening_fails_closed`, the six `test_standard_must_repeat_each_maturity_definition_word_for_word[...]`, `test_the_old_pin_bump_attack_on_running_and_verified_is_caught`, `test_contract_definition_drift_is_caught_from_the_other_side` and `test_each_maturity_definition_must_appear_once_in_the_contract` check the old contract text. Rewrite per section 5 |
| `tests/test_lint_plan_template.py` | 158 passed | none |
| `tests/test_lint_plan_integrity.py` | 46 passed | none |
| `tests/test_lint_pr_governance.py` | 5 passed | none |
| `tests/test_lint_agent_lessons.py` | 7 passed | none |
| `tests/test_check_plan_approval.py` | 32 passed | none |
| `tests/test_check_app_lane_paths.py` | 214 passed | none |

Tests not run by the Coder: the rest of the repository's suites. CI runs them; check `gh pr checks` on the head.

## 9. Roles and limits

- The implementer is an agent that meets every condition of row O141 and is not the Coder, the Reviewer or the
  Security Reviewer of this change. It changes test files only. It does not edit scripts, the manifest or
  `AGENTS.md`; a defect it finds in those goes back to the Coder.
- The Security Reviewer reads every protected test in full before it approves (guide 9.11.1 applies the same
  rule to the lane; here it is the plan's "Protected gates").
- The Coder has run the real-repository checks only: `check-agent-contract.py`, `check-build-phase-adapters.py
  --strict`, `validate-plan-standard-v6.py`, `lint-plan-template.py`, `lint-plan-integrity.py`,
  `lint-agent-lessons.py`, `check-plan-approval.py`, `ledger-batch.py --check` and `lint-provider-drift.py`,
  and the 214 tests of `tests/test_check_app_lane_paths.py`.

## 10. Spec delta after review pass 1 (Coder, after head `90624f7f`)

For a fresh independent implementer (row O141). The Coder changed scripts, the manifest and `AGENTS.md`; it wrote
no test. Pass 1 findings are the Reviewer's R1-xx and the Security Reviewer's S1-xx on PR 785.

1. **Two guide lines changed** (the first is the owner's own condition on risk S4-01; both are listed in
   `adoption-source-table.md` section 8). `FLOOR` still has 221 entries; the hashes of `p2.7` and `p10.11` moved.
   - Update the independent pin table (`EXPECTED_FLOOR_SHA256`) for `p2.7` and `p10.11`.
   - Opposite-meaning and weakening tests for the new text. `p2.7`: remove "and the owner's reply verbatim",
     remove "each with its UTC time", remove "and states that the reply came as a new turn after the agent's turn
     ended"; each, with the manifest and hashes refreshed, is refused by the floor. `p10.11`: remove the
     sentence "For a host-scoped or cluster-scoped write it names the host or the resource kind instead of a
     namespace"; refused by the floor. Deleting either line is refused.
   - `AGENTS_SHA256` moved; the pin tests compute it from the file and need no hand edit.
2. **R1-02 fence closing.** The three fence readers (`split`, `visible_lines`, `mask_fences`) now open and close
   only on an exact line. Add: a closer `` ``` `` followed by one trailing space, plus a later bare `` ``` ``
   and hidden markup (`<div hidden>x</div>`, `~~x~~`) in A.35 and 19.16, then `--write-manifest` and the check:
   refused. Parametrize closers (trailing space, leading space, four backticks) and openers (`` ```text ``
   with a trailing space, capital T). A template longer than 8 lines is refused. The three functions agree:
   build one text and assert each returns the same fenced line numbers.
3. **R1-03 and S1-02 invisible characters.** The non-printable rule now runs on the whole text, code spans and
   the template included. Add: each of U+200B, U+202E, U+2067, U+2028, U+0085, U+FEFF, BEL, ESC, TAB and the
   Cyrillic small a, placed inside a single-backtick code span on a new non-floor point (insert `3.16` before
   `3.15`), then `--write-manifest` and the check: refused, message names the line and the code point. The ASCII
   markup characters inside a code span still pass (existing tests).
4. **S1-06 raw characters in test source.** Write the NBSP, U+200B, U+202E, U+0301 and U+FE0F of
   `tests/test_check_agent_contract.py` (about lines 356 and 1040 to 1044) and the two in
   `tests/test_check_app_lane_paths.py` (about lines 146 and 182) as `chr(0x....)` or escapes. Add a test that
   each file under `tests/` named in this spec holds no non-ASCII character outside a short list that the test
   states.
5. **R1-07 replaces mappings.** Pin the exact point lists for `od3-rule-2`, `od3-rule-4`, `od3-rule-5`,
   `agent-merge-owner-edits-section` and `section-12-tenant-data-scope` (the lists in `replaces` in the
   manifest) and assert truthfulness: `od3-rule-2` includes `p10.11`. Rename
   `test_declaring_a_new_part_in_the_manifest_lets_the_generator_pass_but_not_the_check_of_numbering` to say what
   it asserts (the run passes).
6. **R1-04 retained proof.** Redo the mutation table for the eight rows of section 7 and add rows for items 1 to 4
   above, each with the test that fails. Post it as a PR comment with the implementer's agent ID and model; the
   Coder then links it from the PR description.
7. **R1-06 and S1-07, accepted lows, no test required.** The floor pins lines, not their parent; 195 points sit
   under the part hash only. A test that records this as the current behaviour is welcome but not required.

### 10.1 Tests that fail on the pass-1 fix head (run by the Coder)

`tests/test_check_agent_contract.py`, with `tests/test_build_phase_adapters.py` and
`tests/test_validate_plan_standard_v6.py` passing: 7 failed, 2697 passed (11 min 41 s).

- `test_the_floor_equals_the_independent_pin_in_this_file` and `test_the_independent_pin_describes_the_real_guide`:
  the hashes of `p2.7` and `p10.11` moved (item 1).
- `test_a_non_ascii_or_control_character_in_the_template_fails[...]` for `caf\xe9`, `tab\tbed`, `bell\x07`,
  `zero\u200bwidth` and `nbsp\xa0`: these characters are now refused by the whole-text rule before the fence
  rule runs, so the message differs ("not allowed anywhere ... U+XXXX"). Keep the behaviour (refused), change the
  expected message or assert on the code point.

## 11. Spec delta after pass-2 tests (Coder, defect D1 of the pass-2 implementer)

Defect D1: markup after an inexact template closer inside the 8-line limit was not refused. Fixed in
`scripts/check-agent-contract.py` (`mask_fences`): inside the template, any line that GitHub may read as a fence
(up to 3 leading spaces and a run of 3 or more backticks or tildes) other than the exact closer is an error
("a fence-like line inside the fenced template must be exactly ..."), and the fence ends there. The three readers
(`split`, `visible_lines`, `mask_fences`) may now disagree about where the template ends only for a text that
`mask_fences` already refuses.

Tests that fail on the head after this fix (17 in the fence group of `tests/test_check_agent_contract.py`,
run by the Coder with `-k "fence or closer or template or opener"`; the full file was not re-run):

- `test_markup_after_an_inexact_closer_inside_the_eight_line_limit_is_refused` (3 cases, strict xfail now XPASS):
  remove the xfail marker; the test must pass.
- `test_an_inexact_closer_leaves_the_template_open_and_a_template_over_eight_lines_is_refused` (3 cases),
  `test_a_fence_that_is_not_closed_by_exactly_three_backticks_fails` (4 cases) and
  `test_split_visible_lines_and_mask_fences_agree_on_which_lines_are_in_the_template` (7 cases): they assert the
  old message or the old agreement. Keep the behaviour under test (refused) and assert on the new message, and
  limit the agreement test to texts that `mask_fences` accepts.
- Add: a fence-like line (three backticks plus a space, a leading space, four backticks, three tildes, three
  leading spaces) inside the template is refused with the new message; the real guide's exact closer still
  passes; a stray bare closer later in the file does not rescue a hidden-markup line placed before it.
