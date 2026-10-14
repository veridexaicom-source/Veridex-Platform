# AC-1 plan 0.8.9: Tier 2 review 4 (targeted delta)

| Field | Value |
| --- | --- |
| Role | Review agent (independent Tier 2, adversarial). Not the author; not the security pass |
| Reviewer model | claude-opus-5-5 (self-report) |
| Author | claude-sonnet-5-5 (different model; separate session) |
| Target identity | PR #630, commit `ea78367a04d009dc50cb4e5f5d251b0efe432024`, `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; base `origin/main` `5d4e897d` |
| Delta reviewed | `git diff ff5da133 ea78367a -- docs/agent-contract-consolidation-plan.md` (`ff5da133..0b238b0c` is review records only) |
| Date | 2026-10-14, UTC window 13:51 to 13:58 (`date -u`) |

## Verdict

**result: REQUEST CHANGES**, bound to commit `ea78367a04d009dc50cb4e5f5d251b0efe432024` only.

One material finding (T4-1): row 36 and history (o) state that an owner authorization of 2026-10-14 covers the 35 rows of revision 0.8.8. No repository record says that. O57 and the same head's Closure Readiness say the opposite. Owner items 1 to 4 are closed. Item 5 is closed except for T4-1.

This review is not an owner approval, a ledger decision, a release of any gate or a closure verdict.

## Closure of the five owner-listed items

| # | Item | State | Evidence (`VERIFIED` unless stated) |
| --- | --- | --- | --- |
| 1 | §16 rows `citation-audit.md` and `closure-candidate-review-1` no longer say every 0.8.8 reviewer reproduced D4 byte-identically | Closed | I read every record. `plan088-tier2-review-1` line 27-29: re-ran, "byte-identical (empty `git status`)". `plan088-tier2-review-2` line 98 and `-3` line 94: "I did not re-run". `plan088-security-review-1` line 39: "reproduced identically (under git's line-ending normalization)", counts match, no word "byte-identical". `plan088-security-review-2` line 17: "byte for byte". `plan088-security-review-3` line 17: "byte-identical". Opus review (`origin/docs/ac1-eg3-evidence`, line 22): "byte-identical". Both rows match these. |
| 2 | O57 references separate approval of the 0.8.8 text from evidence for `Verified` | Closed | O57 (ledger line 277) approves 0.8.8 at `819634f6`, says EG3 is `PASS` in the approved text, "sets no other Exit Gate result", and never says `Verified`. §7.6 (line 623), EG3 Result (line 1020), Closure Readiness bullets 1-2 (lines 1156-1157) and history (f), (g), (l) now say exactly that. O55 is cited only for the line 306 exception, which matches O55. |
| 3 | Stale 0.8.2 clause of the parent Approver cell | Closed (nit T4-3) | O50 (ledger line 270) records OD-3 rules (3) and (5), OD-9 and OD-11 as worded in 0.8.5 at `2e9e0036`, takes effect when D7 merges, and is on `main`. `cc09f9f7` is "AC-1 D7 rebuild on plan 0.8.5 (#611)", appends O50, and O54 calls it the "D7 squash merge". The new clause is accurate. |
| 4 | `S5` renamed `VG-1` | Closed (nit T4-4) | `git grep 'VG-1' origin/main`: no hit. At head, `VG-1` appears only at lines 362, 1105, 1159. Bare `S5` remains at line 244 (the unrelated LF-19 finding, `plan083-security-review-1` line 21) and line 654 (§8.1 OD-11 provenance list), and in row 36 / history (n) only as the old name in review records. |
| 5 | Proposed §15 row 36 for `VG-1` | **Open (T4-1)** | Six cells (header has six). Rows 1-35 byte-identical to `origin/main` and in order; row 36 is the only addition. `PINNED_ROWS` = O49 and O50 only (`scripts/check-agent-contract.py` line 52). The four validators named are the ones the mutations ran. `O99` mutation: `plan088-security-review-1` line 50, `-3` line 58. Made-up evidence path: `plan089-security-review-1` line 56 (mutation J), `-2` line 62. Rows 13 and 27: Medium, Owner, 2026-11-12, "repository settings (owner admin)" and "D6 or SC-1", as row 36 says. Governing Decisions summary matches `AGENTS.md`. Owner and severity are marked proposed/`UNKNOWN`; expiry and closure phase are `UNKNOWN`. But the "not authorized" sentence invents an authorization (T4-1). |

## New findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| T4-1 | **Yes** | VERIFIED (contradiction); UNKNOWN (whether any such owner message exists) | Row 36 cell 1 (line 1105): "the owner's authorization of 2026-10-14 covers the 35 rows of revision 0.8.8 and no more"; history (o) (line 362) | No file on `origin/main` or at this head records an owner authorization of the 35 rows. O57 says it "authorizes no section 15 residual" and that every row other than the O55 and O56 cases "is not authorized". The same head's Closure Readiness (line 1159) says "Every other section 15 row ... is not authorized". The PR body says "no residual authorization". An owner reading only row 36 would think 35 residuals, including the Major ones, are authorized. That is the authority-laundering pattern the reviews look for. | Replace with: "Proposed in revision 0.8.9; not authorized. No section 15 row is authorized except as O55 (line 306 exception) and O56 (expiry only) state; see O57." Same fix in history (o). If the owner did authorize rows in a chat, record it in a ledger row first and cite that row. |
| T4-2 | No | VERIFIED | Row 36 Severity | The review records that named S5 rate it Low (`plan087-security-review-1` line 32) or Info (`plan089-security-review-1` line 40, `-2` line 50). Row 36 proposes Medium "by analogy" and does not mention those ratings. The owner asked for evidence-based drafting. | Add: "the security reviews rated it Low or Info". The owner still rates it. |
| T4-3 | No | VERIFIED | Parent Approver cell (line 13): "the D7 ledger row it names is O50" | "It" reads as the owner's 0.8.2 message, which does not name O50. O50's own message is from 2026-10-13. | "the D7 ledger row is O50, on `main`, ...". |
| T4-4 | No | VERIFIED | Row 36: "`S5` also names an unrelated finding in the document control notes" | The bare `S5` also appears in §8.1 (line 654, OD-11 provenance). | "in the document control notes and section 8.1". |
| T4-5 | No | VERIFIED | PR #630 body | Line 3 says "No change to ... any section 15 row", but row 36 is added (line 38 of the body says so). Line 20 still says "known gap S5". The body becomes the squash commit message. | "No change to any of the 35 existing section 15 rows; adds proposed row 36"; "known gap `VG-1` (formerly S5)". |

Checked and fine: history (k) to (o) match the diff, except (o), which repeats T4-1. Document Control is `DRAFT` / `0.8.9` in both blocks. §16 has three `PARTIAL` rows (up from two on `main`). `git diff --stat origin/main HEAD` shows no change to `AGENTS.md`, `.claude/`, scripts, tests, the ledger or the lf-wording files. §8 and the ODs are unchanged, and no gate Result value changed.

## Failure proof (what I attacked)

| Attack | Result |
| --- | --- |
| Does any row still credit a reviewer who did not re-run D4? | Failed: tier2-review-2/3 are listed as "did not re-run". |
| Does any row call `plan088-security-review-1` byte-identical? | Failed: it is described as "reproduce and the counts match". |
| Does any O57 reference still attribute `Verified` to O57? | Failed: every reference says O57 does not mention `Verified`. |
| Is `cc09f9f7` really the D7 merge, and does O50 say what the cell says? | Failed: confirmed by commit subject, content and O54. |
| Does `VG-1` collide with anything on `main`? | Failed: no hit. |
| Were any of the 35 §15 rows changed or reordered? | Failed: identical and in order; only row 36 added. |
| Does row 36 invent anything? | **Succeeded**: the 35-row owner authorization (T4-1). |
| Is the proposed severity backed by evidence? | Partly: the records say Low or Info (T4-2). |
| Does the PR body match the head? | Partly: two stale statements (T4-5). |

## Commands

`git -C <wt> rev-parse|log|status|fetch`; `git diff --word-diff ff5da133 ea78367a -- <plan>`; `git diff --stat origin/main HEAD -- scripts tests AGENTS.md .claude docs/evidence/gate-ledger.md docs/evidence/agent-contract-ac-1/lf-wording*.md` (empty); `git show origin/main:docs/evidence/gate-ledger.md | grep` rows O49, O50, O54 to O57; `git show --stat cc09f9f7`; grep of the six `plan088-*` records and `git show origin/docs/ac1-eg3-evidence:.../closure-candidate-tier2-review-opus-2026-10-14.md`; `git grep 'VG-1' origin/main` and `HEAD`; `git grep '\bS5\b'` over the review records; a Python comparison of §15 at `origin/main` and `HEAD`, with a cell count of rows 13, 27 and 36; `grep -c '| \`PARTIAL\` |'` (3); `sed` of `PINNED_ROWS`; `python scripts/check-agent-contract.py` (pass), `check-build-phase-adapters.py --strict` (pass), `lint-plan-template.py` (pass), `lint-plan-integrity.py` (pass), `lint-pr-governance.py --root . <body>` (pass); `pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` (250 passed); `git diff --check origin/main HEAD` (clean).

## Scope boundary and limitations

- Included: the plan delta `ff5da133..ea78367a`, the five owner items, §15 against `origin/main`, the PR body, the validators and the tests.
- Excluded: the security-specialist pass, any re-run of the D4 report, and the content of #629 beyond the Opus record's D4 wording.
- Limitations: I cannot see the owner's or the Builder's sessions. Whether the owner said something on 2026-10-14 about the 35 rows is `UNKNOWN` to me. Either way, the plan cannot state it without a record, and it contradicts O57. The validators do not read the text I checked (`VG-1`), so the passes above prove only format. This verdict is stale for any later head, except a commit that only adds review records, which the next reviewer must confirm by diff.
