# Draft ledger row for AC-1 plan revision 0.8.7 (PROPOSAL, not a decision)

This file is a proposal written by the Builder (claude-sonnet-5-5). It is **not** a ledger row and binds nothing. A row binds the contract only when it meets the Governing Decisions rule in `AGENTS.md`: merged to `main` under a new ID after the last row, its adding commit edits no earlier row's text, and its "Decided by" cell quotes the owner's own interactive message that names the decision, with its date. A bare assent such as "yes", "go ahead" or "proceed" does not qualify. The owner has not approved 0.8.7 as of this file; the session message "proceed" on 2026-10-13 is a bare assent and is not quoted in the draft below.

## Order of steps (mirrors O51 and PR #612)

1. The owner types an approval of plan 0.8.7 that names the revision and the reviewed head (`2f64b939`), and says whether the section 15 residual below is the owner-approved exception that section 8.8 item 3 requires.
2. A pull request records that approval in the plan's document control (Status `APPROVED`, both Approver cells quoting the message) and merges only on the owner's instruction. Plan blob, commit and the section 8.1 SHA-256 are taken from that merge commit.
3. A ledger-only pull request appends the row below as O54, with the placeholders filled and the owner's quotation inserted verbatim, after step 2 is on `main`.
4. EG3 stays `PENDING`. It can become `PASS` only in a later plan revision that cites the O54 row and is itself independently reviewed.

## Draft row (next free ID O54 at `origin/main` `58546546`; confirm before use)

| ID | Date | Context | Decision | Decided by |
| --- | --- | --- | --- | --- |
| O54 | `<DATE OF OWNER MESSAGE>` | Plan `AGENT-CONTRACT-PLAN` revision 0.8.7 (`docs/agent-contract-consolidation-plan.md`) is a bookkeeping revision of the approved 0.8.6 (O51): it records the Exit Gate results of the closure candidate merged in pull request #619 (EG1, EG2, EG4, EG5, EG6 `PASS`; EG3 `PENDING`), discloses finding F-1, records the D7 cut-off anchor `cc09f9f7`, and proposes one section 15 residual for `docs/Engineering Documents/temporal-worker-service-plan.md:306`. It was reviewed at head `2f64b93968951ad5bdc66c3fc0525f4c71b38c9b` by independent Tier 2 and security reviewers (claude-opus-5-5; the plan was written by claude-sonnet-5-5): both APPROVE WITH NON-MATERIAL FINDINGS, records `plan087-tier2-review-5-2026-10-13.md` and `plan087-security-review-4-2026-10-13.md` under `docs/evidence/agent-contract-ac-1/`. | Plan `AGENT-CONTRACT-PLAN` revision 0.8.7 is approved on `main` at commit `<APPROVAL MERGE COMMIT>` (pull request `<PR NUMBER>`: the reviewed head `2f64b939` plus the record of this approval in the plan's document control), plan file blob `<PLAN BLOB AT THAT COMMIT>`, whose section 8.1 text has SHA-256 `<RE-DERIVE AT THAT COMMIT; 19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853 at 0.8.6 and at the reviewed head>` (reproduced by the extraction command stated in section 8.1). Section 8.1 and the owner decisions OD-1 to OD-11 are unchanged, and so are O49 to O51. This row supersedes the 0.8.6 approval of O51 for the plan text only. `<IF THE OWNER SO DECIDES, ELSE DELETE THIS SENTENCE:>` The section 15 residual for `docs/Engineering Documents/temporal-worker-service-plan.md:306` is approved by name as the owner-approved exception that section 8.8 item 3 requires. This row does not set any Exit Gate result, does not issue a closure verdict, does not authorize any other section 15 residual, and does not release EG3: EG3 stays `PENDING` and can become `PASS` only in a later plan revision that cites this row and is itself independently reviewed. The row takes effect when it is merged to `main`. A recorded decision never authorizes a push, a merge or any other action by itself. | Repository owner, `<DATE>` interactive session: `"<THE OWNER'S OWN MESSAGE, VERBATIM, NAMING PLAN REVISION 0.8.7 AND THIS DECISION>"` |

## Not decided here

- The 2026-10-19 expiry of the review-independence residual and the 2026-10-26 expiries (section 15) are not covered by this row; they need the owner's separate decision.
- Whether the D7 cut-off anchor `cc09f9f7` also needs its own ledger sentence is the owner's call; the draft row does not claim to be "a follow-up ledger row" for that purpose beyond naming the anchor in its Context.
- Known non-material wording points in the reviewed text (listed in the PR #620 body) are left for a revision 0.8.8.

Commit and target identity of this draft: written 2026-10-13 UTC against `origin/main` `58546546` and PR #620 head `ee365197`; result: proposal only; limitation: nothing here is verified against a merged approval, and the placeholders must be filled from the real approval commit.
