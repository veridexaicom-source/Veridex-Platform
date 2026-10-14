# AC-1 plan 0.8.7 - security review 4 (targeted delta)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (round 4, delta only) |
| Model id | claude-opus-5-5 |
| Author of the change | claude-sonnet-5-5 (Builder); independence tier 2 (different model, separate session; I wrote none of the reviewed text) |
| Target identity | Draft PR #620, `docs/agent-contract-consolidation-plan.md` plan revision 0.8.7 |
| Reviewed head commit | `2f64b93968951ad5bdc66c3fc0525f4c71b38c9b` (PR head, draft, confirmed with `gh pr view`) |
| Delta | `d0a4ff28..2f64b939` (plan: 11 added lines; plus review records added in `dc6e2f7e`) |
| Date | 2026-10-13 (local, UTC-4) |
| UTC window | 2026-10-14 01:04Z to 01:20Z |
| Prior round | `plan087-security-review-3-2026-10-13.md` at `d0a4ff28`, findings SR3-1 to SR3-4 |

## Verdict (result)

**APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `2f64b93968951ad5bdc66c3fc0525f4c71b38c9b` only. No material finding. This is a security review of a plan delta; it is not an owner approval, a ledger decision, or a closure verdict. AC-1 stays `OPEN`, EG3 stays `PENDING`.

## Closure of SR3 findings

| ID | State | Evidence (`VERIFIED` by reading the diff and the file at the head) |
| --- | --- | --- |
| SR3-1 | Closed, with SR4-1 | The clause "and then only in a later plan revision that cites the owner's ledger row and is itself independently reviewed" is now in the EG3 Result cell (line 973), history (c) (line 308) and Closure Readiness (line 1103); section 15 (line 1023) says "cites that row". Four places, same meaning. The suggested "binding ledger row (Governing Decisions (a)-(c))" wording was not adopted (SR4-1). |
| SR3-2 | Closed | `citation-audit.md` row (line 1075) is `PARTIAL`; the opening "reviewed" stays, but the limitation now says the regeneration after the Tier 2 approval was never independently reviewed. A parse of the section 16 Result column gives exactly three `PARTIAL` rows (1075, 1096, 1097) and no `PENDING`. History (b), Closure Readiness and the PR body all say three. The new limitation is true: `git diff ec3683a7 b6aff91d -- citation-audit.md` changes the counts from 90/11/70 to 91/10/70 and relabels `:306` from "edited" to "annotated ... historical or immutable record". |
| SR3-3 | Partly closed (SR4-3) | Line 1093 now says "one four-sentence history passage". In `git diff 27d58b74 0021fd90` the passage adds three new sentences; four only if the reflowed, unchanged "No wording ... changes." sentence is counted. The other half of SR3-3 (the passage also made the D6 merge condition stricter, so "records the approval only" is not exact) is not addressed. The tested-commit note was reworded but is now partly wrong (SR4-2). |
| SR3-4 | Open, accepted | Approver cells still do not mention 0.8.7. Status `DRAFT` (lines 7, 330) keeps the state clear. The PR body lists it as open. |

## New findings

| ID | Severity | Label | Where | Attack | Finding | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| SR4-1 | Low | VERIFIED | EG3 Result cell (line 973); history (c) (308); Closure Readiness (1103) | Tried to flip EG3 to `PASS` in a way the clause allows | The clause stops a flip inside 0.8.7 and stops a flip in the commit that only records the ledger row. It does not stop: (a) a 0.8.8 that cites the row and flips EG3 in one PR, with the review done after merge ("is itself independently reviewed" has no "before merge"); (b) citing a ledger row that is only a proposal (no reference to the Governing Decisions binding test (a)-(c)); (c) reading the EG3 cell alone: "it can become `PASS` and then only in ..." has no antecedent for "then", so the owner-approval precondition is not in the cell. Branch protection has 0 required approvals, so all of this is procedural. | Say once (EG3 cell): "only after a binding ledger row (Governing Decisions (a)-(c)) approves that exception by name, and only in a later plan revision that cites that row and whose independent review approves it before merge". |
| SR4-2 | Low | VERIFIED | Tested-commit note (line 1101) | Checked every section 16 row whose tested-commit cell is a bare SHA | New text: "a cell with a bare SHA names the head that its review record states". False for rows 1074 and 1075 (`b6aff91d`, the D1 squash merge on `main`), 1076 (`696a785a`, ledger row, no review record) and 1088 (`cc09f9f7`, D7 merge). For `citation-audit.md` it wrongly implies a review record covers `b6aff91d`, which is exactly the F-1 gap; the row's own `PARTIAL` and limitation correct it, so it is not misleading on its own. Also a comma splice. | "A bare SHA is either the head named in the row's review record or, for rows that cite a merge (`b6aff91d`, `696a785a`, `cc09f9f7`), the commit where the artifact landed on `main`." |
| SR4-3 | Info | VERIFIED | Line 1093 | Counted sentences in `git diff 27d58b74 0021fd90` | Three new sentences, four counting one reflowed unchanged sentence; the passage also changed the D6 merge condition (dropped "on its single-ID form"), which is stricter, not looser. | "a three-sentence history passage that records the approval and makes the D6 merge condition stricter". |
| SR4-4 | Info | VERIFIED | PR body, round 3 bullet | Read the PR body against the current head | "Addressed in this head" in the round-3 bullet means `d0a4ff28`, not the current head. The round-4 bullet's quote "EG3 can become `PASS` only in a later plan revision ..." paraphrases the plan text ("and then only"). Neither claims more than the diff shows. | Say "Addressed in `d0a4ff28`". |

## PR-body claims vs the diff

Every claim in the PR body's "Head 2f64b939" bullet is in `git diff d0a4ff28 HEAD`: clause in the EG3 cell, history (c) and Closure Readiness; citation-audit row `PARTIAL`; three `PARTIAL`; plan-0.8.6 row Method and "four-sentence" wording; tested-commit note. No reported fix is missing this time. "Next free ID O54" is right (`origin/main` ledger ends at O53).

## Authority laundering and evidence state

- `git diff origin/main HEAD` on `docs/evidence/gate-ledger.md`, `AGENTS.md`, `.github/`, `scripts/`, `.claude/`, `docs/governance/`: empty.
- `git diff --name-status origin/main...HEAD`: only the plan and seven added `plan087-*` records.
- Section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at `d0a4ff28`, `2f64b939` and `origin/main`; equals O50.
- Nothing added reads as an owner approval or ledger decision for 0.8.7. Status `DRAFT` in both blocks; EG3 `PENDING`; maturity `Coded`; Readiness `OPEN`; verdict "not established".

## Byte scan

11 added plan lines since `d0a4ff28`. No non-ASCII at all (not even U+00A7), no control, tab, CR, zero-width or bidi characters, no HTML comments. `git diff --check d0a4ff28 HEAD` and `git diff --check origin/main...HEAD`: clean.

## Failure proof (mutations)

Scratch copy from `git archive HEAD` in my scratchpad, outside the worktree. Return codes are [lint-plan-template, lint-plan-integrity, check-agent-contract, check-build-phase-adapters --strict].

| Mutation | Result |
| --- | --- |
| baseline (clause count 4) | accepted [0,0,0,0] |
| EG3 Result set to `PASS` | accepted [0,0,0,0] |
| clause removed from all four places | accepted [0,0,0,0] |
| Status `APPROVED` (both blocks) | accepted [0,0,0,0] |
| fake 0.8.7 approver sentence that "releases EG3 to `PASS`" | accepted [0,0,0,0] |
| `citation-audit.md` row back to `PASS` | accepted [0,0,0,0] |
| combined: all of the above except the citation row | accepted [0,0,0,0] |

Nothing newly caught, nothing newly accepted. Every forgery passes, as in round 3. This is the known, pre-existing S5 gap: no validator reads plan Status, Result cells or approval sentences. The clause is text only; it binds a careful reader, not a tool.

## Commands

- `git -C <worktree>`: `rev-parse HEAD`, `log --oneline d0a4ff28..HEAD`, `diff d0a4ff28 HEAD -- <plan>`, `diff 27d58b74 0021fd90 -- <plan>`, `diff ec3683a7 b6aff91d -- citation-audit.md d4-report.py`, `diff --name-status origin/main...HEAD`, `diff --check`, `merge-base --is-ancestor`, `show <c>:<plan> | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`.
- `gh pr view 620 --json body,headRefOid,isDraft`.
- At the head: `python scripts/check-agent-contract.py` (0), `python scripts/check-build-phase-adapters.py --strict` (0), `python scripts/lint-plan-template.py <plan>` (passed), `python scripts/lint-plan-integrity.py <plan>` (passed), `python scripts/lint-pr-governance.py <PR body>` (passed).
- `python -I` scripts: section 16 bare-SHA and Result-column parse, byte scan of added lines, scratch mutation runner.

## Limitations and scope boundary

- Scope: delta only, `d0a4ff28..2f64b939` of the plan, plus the PR body at that head. Not a Tier 2 completeness review; not a re-review of EG1, EG2, EG4 to EG6 content.
- Not re-run: `d4-report.py`, D6 mutations, rollback.
- Not checked: whether owner quotes in the plan and PR body are authentic; reviewer models in cited records are self-reported.
- The UTC window falls on 2026-10-14; the header date 2026-10-13 is local time.
- Not used: any live system, cluster, credential, secret, tenant data or break-glass kubeconfig. I found no secret value or tenant data.
- Not done: editing the plan, staging, committing, pushing or merging. This file is the only file I wrote in the worktree.
