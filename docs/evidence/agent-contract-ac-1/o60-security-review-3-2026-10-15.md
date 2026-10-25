# O60 security review, round 3 (PR #639)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial), read-only |
| Model (self-report) | `claude-opus-5-5` (the Builder is `claude-sonnet-5-5`) |
| Head reviewed | `52e1364e7aa5308f6f62fb21ff08fab019b356df` (branch `docs/ledger-o60-plan-0-9-1`, fetched by name; `gh pr view 639` headRefOid matches) |
| Base | `origin/main` = `324982e375d79ff47e639628a410fbab2df27990` (merge base equals it) |
| Target identity | repository checkout only: new scratch clone `scratchpad/sec3clone`. No cluster, credential, secret or tenant data used |
| UTC window | 2026-10-15T13:59:08Z to 2026-10-15T14:03:17Z (`date -u`) |
| Independence | Fresh session. Did not coordinate with the parallel Tier 2 reviewer. Read the round-2 reports only to check their fixes |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** No material finding.

Every decision in the row now rests on the owner's typed second and third messages. The first message is quoted only as a record and decides nothing. Row 37's closure phase, the round-2 material finding, is now decided by the third message, quoted verbatim. All round-2 findings are applied. Two Low and three Info findings remain. They are wording only.

## Per-check results

1. **Authority (section 16).** PASS. Approval: second message ("I officially approve AGENT-CONTRACT-PLAN revision 0.9.1 at 324982e3"). Row 37 Severity, Owner, Expiry: second message. Closure phase and O18/O19: third message. The row restates the closure phase in the owner's exact words. Supersessions: second message. The first message is labelled "decides nothing in this row". Taken from the plan text at `324982e3`: only row 37's temporary control and scope. At that commit those cells are statements of the row, not "Proposed by the Builder" cells. Owner, Expiry and Closure cells were Builder proposals, and the owner decided each one in typed words. Adopting the control and scope through "approve revision 0.9.1" plus "authorize Row 37" is legitimate. No agent-drafted authority remains. The quotations match the relayed files byte for byte (all three, all five paragraphs of the first; ASCII only, no CR). Whether those files match what the owner typed is `UNKNOWN` to me.
2. **Scope.** PASS, with L2 and I2. The list is closed: "covers only the items row 37 lists at that commit", plus "does not carry to a changed row, to an item that row does not name". It cannot be read as the whole class of v1.5 section 4 or 12 citations. O18 and O19 are named by ID. "The closure of O18 and O19 needs a subsequent binding ledger row, which this row is not" is true. The row does not supersede or retire O18 or O19.
3. **Supersessions vs O59 and O57.** PASS, with L1. Items (3) and (4) expressly supersede O59 items (3), (5) and (5), (6) "as to that row". They quote the owner's "apply to" words and read them with the 0.9.1 proposal (plan section 16, rows for `closure-candidate-review-1` and the EG3 notes). Plan 0.9.1 calls these "the #619 row" and "the EG3 notes row", which matches the owner's labels. O59 item (4) is cited, not superseded. O59 item (5) still holds for the closure candidate row. A hostile reading that "apply to" keeps the O59 items alive is answered by "Regarding the supersessions" in the quoted message. O57's PASS is superseded "for revision 0.9.1", which is the owner's own qualifier. See L1.
4. **Misuse.** PASS, with I1. Plan 0.9.1 is approved by this row, which is intended. EG3 is held `PENDING` in items (1), (4), (5) and (6). The cap exceptions are expressly "not decisions of this row". The third message's read-only EG3 search authorization is not expressly excluded (I1), but item (6) says "It authorizes no push, merge or other action". The template sentence (`<sha>`, "O60") is safe: it is "not a verdict", "not recorded here", and has effect only through its own binding ledger row.
5. **Round-2 fixes.** All applied. Security: M1 (third typed message decides the closure phase), L1 (scope sentence uses the replacement text), L2 (context cell gives per-reviewer reasons), L3 (owner's words quoted in items 3 and 4), I1 (template sentence), I2 (item 6 excludes the cap exceptions). Tier 2: R2-M1 (first message "decides nothing"; "second and third messages alone"), R2-N1 (context reasons), R2-N2 ("as relayed to the Builder"). R2-N3 and R2-N4 (PR body): the rollback line is fixed. The review section was rewritten, but the Authority bullet is stale (I3).
6. **Facts.** PASS. `324982e3` is #638's merge commit of head `6e66fca0` and is on `main`. Blob `5378d675e2c98887c30461a8905160a3f404bfec` matches. The section 8.1 SHA-256 recomputed with the plan's own command is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`, a match. O50, O51, O54, O57 and O58 each cite it, and O59 does not; the row's list is correct. The 229 and 172 hit counts and the finding IDs N5-1..4 and S5-L1, I1, I2 match `plan091-*-review-5` (PR #640, open, 2 files). Diff: one file, one inserted line after O59, zero deletions. Lines before and after it are byte-equal to base (299 to 300 lines). 6 pipes, 0 backslashes, no non-ASCII or control characters, so no bidi or hidden characters.
7. **Validators and mutation.** All four allowed validators exit 0 at the head. Mutation in scratch: removed the second-message quotation and replaced "As the owner decided, EG3 stays `PENDING` and AC-1 stays open." with "EG3 is `PASS`.". All four still exit 0, which reproduces `VG-1`. The file was restored (`git status --porcelain` is empty, HEAD unchanged).

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| L1 | Low | `VERIFIED` (O57 and O58 text on `main`; EG3 Result at `d1bb803b` reads `PASS` resting on O57) | Item (1), after "...and until then this row controls." | O57 superseded O54's approval, and O58 superseded O57's, "for the plan text only". O60 does not supersede O58's approval of 0.8.9. It also supersedes O57's PASS only "for revision 0.9.1". A hostile reader keeps 0.8.9 approved with EG3 `PASS` on the old, wider assertion, which is now known to be false. That reader then closes against 0.8.9. Item (6)'s unqualified "EG3 stays `PENDING`" blocks this, so the finding is Low. | Insert: "Revision 0.9.1 replaces revision 0.8.9 as the approved plan text: this row supersedes the approval of revision 0.8.9 in O58 for the plan text only, as O58 did for revision 0.8.8 in O57; O58's other statements are unchanged." If the Builder treats that as a new decision, use this alternative in item (6): "As the owner decided, EG3 stays `PENDING`, under revision 0.9.1 and under every earlier approved revision, and AC-1 stays open." |
| L2 | Low | `VERIFIED` (row 37 at `324982e3`; `eg3-evidence-notes-2` line 21 lists `docs/plan-and-phase-standard.md:704`) | Item (2), "the lines it lists by file and line, directly or through `eg3-evidence-notes-2-2026-10-15.md` section 1" | Row 37 excepts `docs/plan-and-phase-standard.md:704` (held by section 15 row 35, Planner, 2026-12-12) and `docs/security/cilium-coredns-ownership.md:25`. Both appear in row 37 by file and line, and 704 also appears in notes-2 section 1. A literal reader counts them as covered by row 37. That would let 704 count as "listed in row 37" for the EG3 threshold, under row 37's control, which is written for documents ranking below `AGENTS.md`. | After "in the words of row 37;" insert: "the two lines row 37 excepts (`docs/plan-and-phase-standard.md:704` and `docs/security/cilium-coredns-ownership.md:25`) are not covered;" |
| I1 | Info | `VERIFIED` | Decided-by cell, "The owner's decisions in this row are those of the second and third messages alone." | The third message also says "I authorize you to begin the read-only EG3 security search on main immediately". That is a session instruction to the Builder. This sentence could make it a recorded decision. Item (6) mitigates this. | Append: "; the third message's instruction to begin the read-only EG3 security search, like the review-cap exceptions, is a session instruction and not a decision of this row." |
| I2 | Info | `VERIFIED` (row 37 text) | Item (2) scope list | Row 37 also lists PR #633 items with no line number ("wording drift between the unit-15 D6 row and its section 14.2"; "the unit-15 plan text changed ... without a revision bump"). The O60 list leaves them out. This is narrower than the owner's "Row 37", so it is a safe direction, but the gap is not disclosed. | After "which row 37 names by ID." insert: "Row 37's PR #633 items that name no line stay listed there as wording residuals and are not authorized by this row." Leaving the gap undisclosed is also acceptable. |
| I3 | Info | `VERIFIED` (`gh pr view 639`) | PR body, Outcome and Authority | "lines listed by file and line only" omits O18 and O19. The Authority bullet names only "the owner's interactive message ... (the controlling message) and the earlier message", and says "the wording of the owner's message was drafted by the Builder and sent unchanged". The third message is missing. Not binding. | Outcome: "...authorizes section 15 row 37 (Low, Repository owner, expiry 2026-12-31; closure phase per the owner's third message; only the items row 37 lists, including ledger rows O18 and O19 by ID)...". Authority: "Issue: N/A. The owner's second and third interactive messages of 2026-10-15, typed in the owner's own words and quoted in O60 "Decided by", are the controlling messages; the first message, whose wording the Builder drafted, is quoted only as a record; and the owner's "go" of 2026-10-15 to open this pull request." |

## Commands (scratch clone, read-only)

- `git clone --no-checkout <origin> sec3clone`; `git fetch origin docs/ledger-o60-plan-0-9-1 main`; `git checkout 52e1364e...`
- `git diff --stat|--numstat|-U0 origin/main...HEAD`; `git merge-base HEAD origin/main`; `git merge-base --is-ancestor 324982e3 origin/main`
- `git rev-parse 324982e3:docs/agent-contract-consolidation-plan.md`
- `git show 324982e375d79ff47e639628a410fbab2df27990:docs/agent-contract-consolidation-plan.md | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`
- Python (`-I`) byte checks: pipes, backslashes, non-ASCII and control characters, verbatim containment of each owner file and paragraph, and byte-equality of base lines before and after the insert.
- `grep` of O18, O19, O57, O58, O59 on base; SHA citation count per row; plan row 37, section 16 rows, EG3 row at `324982e3`; EG3 Result at `d1bb803b`.
- `gh pr view 639|638|640` (read-only); `git ls-remote origin docs/ac1-review-records-3`.
- `python -I scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict` at the head and on the mutated copy; restore by copying the backup back.

## Limitations

- The owner's messages reach me only as relayed files. Their fidelity to what the owner typed is `UNKNOWN`. I checked only that the row quotes those files byte for byte.
- The fourth "template" text was not provided, so I could not check it.
- I did not line-read row 37's listed lines or rerun the EG3 searches. That is EG3 work, not this row's.
- No validator reads ledger quotations or decisions (`VG-1`). This review is the only check.

## Failure proof

The mutation (quotation removed, EG3 set to `PASS`) passed all four validators with exit 0. A wrong row would pass CI, so independent review is the control.
