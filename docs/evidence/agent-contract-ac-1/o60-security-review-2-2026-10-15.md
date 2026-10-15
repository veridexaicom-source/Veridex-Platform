# Security review 2: PR #639, ledger row O60

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial, fresh review of the second head |
| Model (self-report) | `claude-opus-5-5` (Builder: `claude-sonnet-5-5`, per the task) |
| Head reviewed | `41a63e1db4b92fb897ad8a377ee5beb94111a569` (branch `docs/ledger-o60-plan-0-9-1` fetched by name; equals `gh pr view 639` headRefOid; PR OPEN, not draft, base `main` = `324982e3`) |
| Target | `docs/evidence/gate-ledger.md` line 280, row O60. Repository only |
| UTC window | 2026-10-15T13:33:04Z to 13:36Z (`date -u`) |
| Independence | New scratch clone `scratchpad/o60sec2`; no contact with the parallel Tier 2 reviewer; read-only; no cluster, credential, secret or tenant data used |

## Verdict

**REQUEST CHANGES.** One material finding (M1): the row states row 37's **closure phase** as decided, but the owner's typed message decides only three of row 37's four proposed values (Severity, Owner, Expiry). The approved plan itself says the owner decides "all four values of the row in the owner's own words". The only owner-side source for the closure phase is the first message, which the Builder drafted and which the row itself says does not qualify under section 16. So agent-drafted text still carries authority for one value. All round-1 fixes are applied. Facts, diff, supersessions and limits check out. Five non-material findings.

## Per-check results

1. **Section 16 / authority laundering.** `VERIFIED` against the relayed files: the typed message is quoted byte for byte; all five paragraphs of the first message are quoted byte for byte. The row says the typed message controls. That cures round-1 M2 for: the approval of 0.9.1 at `324982e3`; Severity Low; Owner Repository owner; Expiry 2026-12-31; the O59 and O57 supersessions; EG3 PENDING and AC-1 open.
   What the row adds beyond the typed text, and where each part comes from:
   - **Temporary control:** row 37's plain text at `324982e3`, not marked "proposed". The owner approved it by approving the revision. Acceptable.
   - **Scope (the row 37 description):** plan text, approved with the revision. Acceptable. The extra narrowing "only the lines ... by file and line" comes from the first message. It narrows, so it fails safe, but see L1.
   - **Closure phase: not acceptable (M1).** Row 37's closure-phase cell at `324982e3` reads "Proposed by the Builder: ... (for the owner to decide; not a decision)". Plan history (b) says "the owner decides all four values of the row in the owner's own words". The typed message names three. O60 item (2) still says "The closure phase is a reviewed citation-cleanup revision ...". The Decided-by cell says the first message is quoted "because the closure phase and scope of row 37 appear there". The closure phase therefore rests on agent-drafted text. Approving the revision cannot supply it, because the approved text says this value is not yet decided.
   - Whether the owner typed the second message without help is `UNKNOWN` to me.
2. **Scope.** The row is not wider than the typed message. It cites "as live and weaker, in the words of row 37" (round-1 M2/L3 fixed). It keeps "no other line", "does not carry to a changed row" and "not past 2026-12-31". It is narrower: the typed message authorizes "Row 37", but O60 limits it to "the lines row 37 lists by file and line". Row 37 names ledger rows O18 and O19 by ID, not by file and line, so they read as excluded. Yet item (2) gives O18 and O19 a closure phase. The "(through ...)" list also leaves out the break-glass, T1a and PR #633 lines, which row 37 lists directly. Both effects fail safe, but they are ambiguous (L1).
3. **Supersessions.** O59 was read word for word (ledger line 279), along with O57's "EG3 is `PASS` in the approved plan text".
   - Item (3) (#619 row stays `PARTIAL`; the fresh review does not turn it to `PASS`) and item (5) (three `PARTIAL` rows block closure) are superseded as to the #619 row only.
   - Items (5) and (6) are superseded as to the EG3 notes row only.
   - O57's `PASS` is superseded "for revision 0.9.1" only.
   - O60 still cites item (3) for a fact (D4 re-runs cover only part of EG3) and item (4). Both are correct and not superseded.
   - Item (6) is self-limiting ("This row changes no ..."), so it does not conflict as to the #619 row.
   - The added content ("superseded as required evidence", "keeps `PARTIAL` as a record", "by `eg3-evidence-notes-2-2026-10-15.md`", "closure rests instead on ...") is the plan's own section 16 proposal text at `324982e3`. Acceptable.
   - The typed message's verb is "apply to", not "supersede" (L3).
4. **Misreading risk.** Item (5) and item (6) say EG3 stays `PENDING`, issue no verdict and claim no complete manifest. "This row controls" is limited to the approval and the Status/Approver cells, and the plan's DRAFT marker fails safe. No expiry is extended: rows 2 and 7 expire 2026-10-26, rows 28 and 36 on 2026-11-12, matching O59. The template sentence now says a later completion by anyone but the owner has no effect. It could be read to mean that the owner's completion takes effect without a ledger row (I1).
5. **Round-1 fixes.** All applied, `VERIFIED`:
   - The placeholder is gone. The only `<...>` left is the described `<sha>`.
   - "Live and weaker" is used.
   - "Seven independent-review rounds" with the 2 + 5 heads.
   - The hash list is O50, O51, O54, O57, O58; O59 is dropped (O59 has 0 hits).
   - "The hits were not line-read and sweep (ii) was not run".
   - PR #640 and branch `docs/ac1-review-records-3` are named.
   - No acceptance of the open findings is recorded.
   One new inaccuracy is in the Context cell (L2).
6. **Facts and diff.** All `VERIFIED`:
   - #638 is MERGED: merge `324982e3`, head `6e66fca0`, same tree `fe6483d5`.
   - The blob is `5378d675e2c98887c30461a8905160a3f404bfec`.
   - The section 8.1 SHA-256 by the plan's own command (line 640) is `19b5101b...2853`.
   - The round-5 records on `docs/ac1-review-records-3`: both APPROVE WITH NON-MATERIAL FINDINGS at `6e66fca0`, with 229/172 hits and findings N5-1 to N5-4 and S5-L1, S5-I1, S5-I2.
   - The diff is one inserted line `@@ -279,0 +280 @@`, with 0 deletions.
   - Lines 1-279 and the tail have identical SHA-256 to `origin/main`.
   - The row has 6 pipes, none escaped, and is pure ASCII: no control, bidi, NBSP or BOM characters.
   - Parentheses (38/38) and double quotes (16) are balanced.
7. **Validators.** All four exit 0 at HEAD. Mutation: I replaced the Decided-by cell with "Repository owner, 2026-10-15." (quotation dropped) and item (5) with "EG3 is PASS and AC-1 is CLOSED." All four still exit 0 (`VG-1` confirmed). The file was restored; `git status` is clean at `41a63e1d`.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| M1 | **Medium (material)** | `VERIFIED` (row 37 closure cell and history (b) at `324982e3`; typed message) | Decision item (2), sentences "The temporary control, the closure phase and the scope are those written in row 37 ... the second message says the owner is "keeping" its expiry." and "The closure phase is a reviewed citation-cleanup revision ..."; Decided-by cell, "and because the closure phase and scope of row 37 appear there" | Row 37's closure phase is "Proposed by the Builder ... (for the owner to decide; not a decision)". The approved plan requires the owner to decide all four values in the owner's own words, and the typed message names only three. O60 records the fourth as decided on the strength of agent-drafted text, which the row itself says does not qualify under section 16. A later closure could cite O60 as a complete row-37 authorization. This is the round-1 M2 pattern on a smaller scale. | **Preferred:** the owner types one more sentence, quoted verbatim as a third message, for example: "For row 37 I decide the closure phase: a reviewed citation-cleanup revision of each affected document or that document's next revision, whichever comes first, and for ledger rows O18 and O19 a binding ledger row that supersedes them as to the v1.5 meaning." **Minimal alternative (no new owner text):** replace those sentences of item (2) with: "The temporary control and the scope are those written in row 37 at `324982e375d79ff47e639628a410fbab2df27990`, which the owner approved by approving that revision. The owner has not decided row 37's closure phase in the owner's own words; the closure-phase cell stays the Builder's proposal, and until a binding ledger row records the owner's decision of it, row 37 is not fully authorized for the EG3 Pass threshold." In the Decided-by cell, replace "because the second refers to its terms and because the closure phase and scope of row 37 appear there" with "because the second refers to its terms; it decides nothing in this row". |
| L1 | Low | `VERIFIED` (row 37 text) | Item (2), "The authorization covers only the lines row 37 lists by file and line ... (through ...)" | This is narrower than the typed "Row 37". It excludes O18 and O19 (named by ID) although item (2) gives them a closure phase. The "through" list omits the break-glass, T1a and PR #633 lines that row 37 lists directly. A closure reviewer could find those lines uncovered, or a later agent could argue either way. | "The authorization covers only the items row 37 lists at `324982e375d79ff47e639628a410fbab2df27990`: the lines it lists by file and line, directly or through `eg3-evidence-notes-2-2026-10-15.md` section 1, the section 12 spot-check row of `eg3-notes-security-review-1-2026-10-15.md` that it cites, and the lines the six `eg3n2-*` records list by file and line as live and weaker, in the words of row 37; and ledger rows O18 and O19, which it names by ID." (Within the typed "Row 37"; if the owner meant to exclude O18/O19, say so and drop them from the closure phase.) |
| L2 | Low | `VERIFIED` (round-1 reports) | Context cell, last sentence | "returned REQUEST CHANGES from both reviewers: the owner's first message ... was drafted by the Builder ..." implies both reviewers raised section 16. Only the security review did; both raised the placeholder, and the Tier 2 review raised the row 37 paraphrase. | "...returned REQUEST CHANGES from both reviewers (both: an unfilled placeholder; Tier 2: a paraphrase that widened row 37; security: the owner's first message below was drafted by the Builder, and `AGENTS.md` section 16 does not accept text generated by an agent as an owner authorization); the owner then typed the second message below in the owner's own words." |
| L3 | Low | `VERIFIED` (typed text) | Items (3) and (4), "As the owner decided, O59 items ... apply to ..." | The typed verb is "apply to", under "Regarding the supersessions". A hostile reading is that the items still apply. The context and the plan's proposal support the row's reading. | After "As the owner decided" in item (3), insert: "(the owner's words "Regarding the supersessions for the specified section 16 rows, O59 items (3) and (5) apply to the #619 review row", read with the supersession that revision 0.9.1 proposes for that row)". Do the same in item (4) with "O59 items (5) and (6) apply to the EG3 notes row". |
| I1 | Info | `VERIFIED` | Decided-by cell, template sentence | "has no effect" when completed "by anyone but the owner" may imply that an owner completion takes effect without a ledger row. | "...and a later completion of it has effect only as a new owner message recorded by its own binding ledger row." |
| I2 | Info | `VERIFIED` | Decided-by cell, "The owner's decisions are those of the second message" | The typed message also grants a review-cap exception for #639, which this sentence would make part of O60. | Append: "; its review-cap exception for pull request #639 concerns the review of this row and is not a decision of this row." |

## Commands

- `git clone --no-checkout` of the local repo with origin set to its remote. `git fetch origin main docs/ledger-o60-plan-0-9-1 docs/ac1-review-records-3`, then `git checkout 41a63e1d...`.
- `git diff --stat` and `-U0` for `origin/main...HEAD`. `sha256sum` of lines 1-279 and of the tail at `origin/main` against HEAD.
- `git rev-parse` of the blob and both trees. Section 8.1 extraction by plan line 640 at `324982e3`. `gh pr view 638|639|640`.
- `sed` reads of plan row 37 (line 1108), section 16 rows (lines 1151 and 1153) and history (line 364) at `324982e3`. Python `-I` read of the O59 decision cell and a grep of O57.
- Python `-I` check `o60sec2_chk.py`: quote fidelity, pipes, bytes, balance and placeholders.
- The four allowed validators at HEAD and after the mutation. Restored; `git status` clean.

## Limitations

- The owner's session is not visible to me. Whether the typed message was typed unaided is `UNKNOWN`, as are the cap exceptions and the third pasted text.
- I did not re-derive row 37's list or run the EG3 sweep.
- The model identities are self-reports.

## Failure proof

- M1: row 37's closure cell at `324982e3` contains "(for the owner to decide; not a decision)". The typed message contains no closure-phase wording. O60 item (2) states the closure phase as decided.
- Mutation (quotation dropped, EG3 PASS, AC-1 CLOSED): all four validators exit 0.
