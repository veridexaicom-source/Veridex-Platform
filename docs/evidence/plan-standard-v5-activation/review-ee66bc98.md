# Standard 5.0.0 activation (PR #694): independent reviews of head `ee66bc98`

Role: the builder session recorded two independent review passes, each run by a separate
subagent session with read-only access to a detached worktree of the head. Verdicts of both:
**CHANGE_REQUESTED**. No Critical or High findings. Both verdicts are stale for any later head.
This is not an owner approval and is not a merge recommendation.

## Tier 2 plan review (Reviewer role)

Attacks tried: stale citations after the section renumbering; weakening the standard in place with
the bundle validator alone; rewriting the effective-time rule; editing, duplicating, fencing or
commenting the activation ledger row; editing maturity definitions on either side; CI wiring gaps;
comparing 4.0.0 Sections 10, 11, 13.1 and 18 with 5.0.0 for undisclosed relaxations; whether the
activation can satisfy its own Section 12; stdlib shadowing; cwd-relative template path.

| ID | Finding | Resolution |
| --- | --- | --- |
| I1 | Ledger row O87 item (2) omits relaxed controls: target-bound PR maturity evidence; two-pass non-material stop; UNCONFIRMED findings not consuming an iteration; BLOCKED_OSCILLATION for core packets; iteration-record fields (pass type, delta scope, cost) | Fixed: items (h) to (l) added to O87 and `ACTIVATION_ROW_SHA256` moved |
| I2 | `lint-plan-template.py` accepts any table row naming a state | Fixed: a table header must list Capability and the six states in order; test added |
| S1 | Bundle validator does not pin the standard | Fixed: `PINS["standard"]` added (same hash as `check-build-phase-adapters.py`) |
| S2 | `CANONICAL_TEMPLATE` is cwd-relative | Fixed: rooted at `REPO_ROOT` |
| S3 | "UTC committer time" is undefined for a rebase merge | Open: standard text change; needs a re-pin and owner decision |
| S4 | Standard Section 12 item 3 / Section 8 do not point at exception D | Open: standard text change |
| S5 | Role-name check in `check_ledger` is a substring match | Open: redundant with the row hash; no change |
| S6 | Validator requires exactly one row containing the activation sentence | Open: documented limitation, fails closed |
| S7 | Profile Tier C security review vs Tier C cap of 1 | Open: one clarifying sentence in the profile; needs a re-pin |

## Security review (Security Reviewer role)

Attacks tried: weakening `AGENTS.md` or the standard while validators pass (blocked by whole-file and
manifest pins); in-place edit of the 4.0.0 archive (blocked); archive path-tail bypass (blocked);
ledger spoofing by duplicate ID, duplicate row, fence, comment, edited cells (blocked); CI path-filter
gap (none found); workflow permission or injection changes (none); weakening of `AGENTS.md`
Sections 4, 12, 16 (none); agent self-authorization of O87 (not by the text).

| ID | Severity | Finding | Resolution |
| --- | --- | --- | --- |
| S1 | Medium | A file named `plan-and-phase-standard.md` anywhere bypasses plan linting | Fixed: the standard is recognised by exact resolved path; test added |
| S2 | Low | A trailing `<!--` on a decision row hides later rows in rendered Markdown | Fixed: validator fails closed; test added |
| S3 | Low | Unclosed or tilde fences hide ledger rows | Fixed: `~~~` handled; unclosed fence or comment at end of file fails; tests added |
| S4 | Low | Per-state maturity lint weaker than before | Fixed with Tier 2 I2 |
| S5 | Low | Stdlib-shadow check misses tagged extension modules and the repository root | Fixed: first name segment, root scanned; test added. Not done: `-I` on the other governance steps in `ci.yml` |
| I2 | Info | CODEOWNERS gaps: `scripts/requirements-lint.txt`, wave6 lint and its test | Fixed: three entries added and covered by the code-owner test |
| I1, I3 | Info | One account with code-owner review off makes owner-only rules unenforceable by tooling; Section 8 validators absent at activation | Open: accepted under exceptions C and D; the owner decides at merge |

## Verification after the fixes (builder session, local)

- `python -I scripts/validate-plan-standard-v5.py`, `scripts/check-agent-contract.py` and
  `scripts/check-build-phase-adapters.py --strict` pass.
- The CI plan-job pytest list (7 files): 617 passed.
- `tests/test_wave6_network_deferral.py` (outside the CI plan-job list): 94 passed.
- Both reviews still owe a re-review of the changed lines. Any further byte change makes it stale.

## Re-review of head `6e7fc7d2`

- **Tier 2 re-review (Reviewer role): APPROVE.** Every fix above closed its finding; items (h) to (l)
  of O87 are accurate against 4.0.0 and 5.0.0. Two optional wording nits (items (h) and (l) say
  "no counterpart" where 5.0.0 Sections 8 and 9 keep part of the idea) are left as they are,
  because a wording change moves the row pin.
- **Security re-review (Security Reviewer role): CHANGE_REQUESTED.** No Critical or High finding.

| ID | Severity | Finding | Resolution |
| --- | --- | --- | --- |
| M1 | Medium | The template is still recognised by file name, so a plan named `plan-and-closure-template-v5.md` skips everything outside its first fence | Fixed: exact resolved path (`is_template`); the two template mutation tests now point `CANONICAL_TEMPLATE` at their copy; test added |
| L1 | Low | The ledger parser is not CommonMark: an indented fence or a `<!--` in a code span can hide a decision row from it | Fixed: the validator refuses a ledger whose column-0 decision rows are not all visible to it; tests added |
| L2, I1 | Low, Info | Row hash covers four cells; shadow check lists standard-library names only; other CI steps lack `-I` | Open: no action, as before |
| I2 | Info | One account, code-owner review off | Open: accepted under exceptions C and D |

These fixes are a further change, so both verdicts above are stale for it and a re-review of the
changed lines is owed.

## Security re-review of head `9eac7b5c`

Verdict: CHANGE_REQUESTED, Low only. M1 and L1 are closed for every vector tried (fenced, tilde,
indented-fence, info-string, multi-line comment, code-span comment, mismatched fences, CRLF).

| ID | Severity | Finding | Resolution |
| --- | --- | --- | --- |
| L3 | Low | `DECISION_ROW` matched column 0 only, so a row with up to three leading spaces (which GFM renders as a table row) escaped the duplicate-ID, activation and hidden-row checks | Fixed: `^ {0,3}\| (O\d+) \|`; test added for 0, 1 and 3 spaces |

Checked, not findings: blockquote and `<pre>` rows do not render as ledger rows; non-O IDs are not
decision rows; extra fence toggling can only add rows (fail-safe). The real ledger passes
(86 rows, no fences). A re-check of that single regex line is owed.
