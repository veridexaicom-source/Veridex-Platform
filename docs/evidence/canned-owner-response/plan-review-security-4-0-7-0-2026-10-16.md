# CANNED-OWNER-RESPONSE-PLAN 0.7.0: security-specialist review (round 5)

## Provenance

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist (adversarial). Not the author of any revision, not the approver, not the owner. |
| Model | `claude-opus-5-5` (self-report, not authenticated). The plan records its 0.7.0 author as `z-ai/glm-5.3` (plan L359, self-report). Different model from the author, so independence tier 2 holds on the self-reports. Fresh context. No contact with the author or other reviewers. |
| Reviewed artifact | `docs/canned-owner-response-plan.md`, revision 0.7.0, untracked working tree, 370 lines, read in full. SHA-256 `b5c5e00de90f33a6bb7b94e37c9b8b43804d58cae05aba003068e5c6e1672636`, recomputed with `sha256sum`: matches the pin. Local `HEAD` `8a08e61d`; `origin/main` `1c126637` (O61). |
| Also read | `AGENTS.md` (identical to `origin/main`): Governing Decisions, §0, §4 rules (1)-(5) at L131-L132, §12, §14, §16 at L284. `scripts/check-agent-contract.py` L60-L233 (identical to `origin/main`): FLOOR, HIDDEN, PLACEHOLDER, `load_manifest`, `check_structure`, `check_sentences`. `docs/governance/agent-contract-manifest.json` (floor ids). `docs/agent-contract-consolidation-plan.md` at `origin/main`: OD-3 L649, OD-9 L655, OD-11 L657, the EG3 pathspec, and residuals L1075, L1078, L1083. Ledger rows O49-O61 at `origin/main`. Every prior review under `docs/evidence/canned-owner-response/`; the round-4 records (`plan-review-security-3-0-6-0-…`, `plan-review-tier2-3-0-6-0-…`) were read in full. |
| Commands | `sha256sum`; `git fetch`; `git show origin/main:…`; `diff` of `AGENTS.md` and the checker against `origin/main` (no difference); a per-row grep of the ledger for the §8.1 SHA-256 `19b5101b…` and for "OD-1 to OD-11 are unchanged"; a Python reproduction of the checker's `HIDDEN` fence-stripping regex on five fence variants; `python -I scripts/lint-plan-template.py` and `python -I scripts/lint-plan-integrity.py` (both passed). No cluster access, credential use, Secret read or tenant-data read. Only this file was written. |
| Limits | This is a review of the plan text only; D1 does not exist yet. The owner's three in-session choices of 2026-10-16 are relayed by the author and are `UNKNOWN` to a reader of the repository. Not tested (`UNKNOWN`): whether the harness keeps the raw bytes of a user turn, and what an agent can see of invisible characters. |

## Verdict

**REQUEST CHANGES.** 0 Critical, 0 High, 5 Medium (material), 7 Low, 1 Info.

0.7.0 is a real improvement, and it closes most of round 4 in the text:

- The ledger-decision class is named and rated High. The owner chose to keep it pasteable (N1, option b).
- Every agent-against-agent residual is re-rated High: residuals 3, 5, 6 and 7, with residual 1 already High.
- The channel rules, the session byte-match, objective bullet classification, the 24-hour cap for every class, the Drafted stamp and the wider supersession list are all present.
- EG5 can now pass mechanically.

The residual ratings are now honest.

Two problems remain material under the plan's own rubric (L232: an ambiguity an adversary can exploit, or an overstatement of what evidence proves):

- **The normative shape contradicts itself** (V1). It requires exactly three backticks on each fence, and then says the shape is "keyed on the marker lines, not on fence characters".
- **The two new adoption-time controls are claimed as byte-level but are model judgment** (V2). These are the byte-for-byte session match and the Cc/Cf scan.

Three more Medium findings concern the controls the plan relies on:

- The checker's "move into a fenced block" mutation is only detected for fences at column 0 (V3, reproduced).
- The bootstrap confirmation now has to name five residuals and a class list, which invites the agent-drafted confirmation that the current rule rejects (V4).
- Reviewer access to transcripts by locator is a read under Section 12 that the plan does not scope (V5).

## Findings

| ID | Severity | Evidence | Finding | Fix |
| --- | --- | --- | --- | --- |
| V1 | **Medium** | `VERIFIED`: L189 "exactly one fenced block, keyed on its marker lines … with exactly three backticks on each fence, no nested fence"; L196 "the shape is keyed on the marker lines, not on fence characters, so a chat client's copy button cannot break it"; L241 (failure row: "exactly one fenced block"); L277 (item 13) | **The normative shape contradicts itself.** A message that has the marker lines but no fences fails L189, which requires three backticks on each fence. The same message passes L196, which says the fences do not matter. The copy-button case (round-4 R4-L5) is exactly this message, and so is the evaluator's decision on "close enough". The copy button also drops the adoption sentence, which sits outside the block, so L196's claim that it "cannot break it" is false either way. D1 freezes this text, and `cor1-adoption-line` will inherit whichever reading the Builder picks. | Choose one rule. Recommended: the markers define the block. The fences are required but carry no meaning of their own. A message with markers but no fences is **void** (fail closed). Delete "so a chat client's copy button cannot break it" and replace it with "the copy button drops the fences and the adoption sentence; such a message is void". Make L189, L196, L241 and item 13 use the same words. |
| V2 | **Medium** | `VERIFIED`: L117, L210, L249 and L281 ("matches byte for byte"); L189 ("no Unicode Cc or Cf control character"); L124 ("the byte-for-byte session match (INV5) blocks externally planted messages"); residual 4, L343 ("catches both at adoption time"); L56 ("no validator reads chat messages"). `ASSUMED`: Claude Code compacts long sessions into a summary, after which the earlier shown bytes are no longer in context | **The new adoption-time controls are model judgment, but the plan describes them as byte-level.** No tool compares the owner's turn with the shown template. The "byte-for-byte" match and the Cc/Cf scan are the receiving model's perception. A model cannot reliably compare long text byte for byte, and it may not see zero-width or bidirectional characters at all. After context compaction (or `/compact`), the shown template no longer exists verbatim, so the match has no input. Yet the session is not "resumed", so INV2 does not void it. The plan credits these checks with blocking planted messages (L124) and catching truncation or substitution (L343). Those claims overstate what the control can prove, which the rubric at L232 treats as material. | Either (a) make the checks mechanical, or (b) relabel them. Option (a): each drafted block carries a random **Block ID** nonce. On receipt, the agent runs a script that reads the owner's turn from the session transcript by message ID. The script prints only `match` or `no match` and the Cc/Cf result, never the content. Option (b): call the checks "best-effort, model-evaluated". Then (i) remove "blocks" and "catches" from L124 and L343, and (ii) add: "if the shown template is no longer verbatim in context (compaction), the message is void; re-show and re-send." With (b), keep residual 4 at Medium only because residual 6 (High) already covers concealment by the drafter. |
| V3 | **Medium** | `VERIFIED` by reproduction: `scripts/check-agent-contract.py` L84 `HIDDEN = …^```.*?^```…` (with `re.MULTILINE`) and L213 (sentences are matched after `HIDDEN` stripping). A sentence placed in a **fence indented inside a list item**, in a **4-space indented code block**, or after an **unclosed fence** is not stripped, so the "not present" check never fires. A top-level fence and a four-backtick fence are stripped. Plan L132, L286 and EG3 L308 say the "move into a fenced block" mutation "fails as expected" | **Checker evasion of the `cor1-*` floor.** A protected sentence can be moved into a code block that Markdown renders as an example, and CI still passes, provided the fence is indented (the normal form inside a numbered list) or unclosed. D2 adds a fenced decision-block example to `AGENTS.md` §14, probably inside a list. That is the most likely place for a protected sentence to slip into a fence by accident or on purpose. The same gap applies to the existing floor entries. | Add the indented-fence, indented-code-block and unclosed-fence variants to the named mutation kinds in D3, D4, EG3 and item 19. Have D3 fix `HIDDEN` so it strips those forms as well, or make any fence in a protected section that is not at column 0, or is unclosed, a hard error. Record it as a checker fix, which is a security-controlling path under §14. |
| V4 | **Medium** | `VERIFIED`: L134, L310 and L336 (the D5 confirmation must name residual 1, "the other High residuals" (3, 5, 6 and 7) and the class coverage including ledger decisions, by name); L90 and L293 (the confirmation must satisfy the **pre-amendment** §16 rule, so text "generated by another agent … never qualifies"); `AGENTS.md` L284; ledger O61 Decided-by ("an example sentence that the Builder suggested … decides nothing"); L33 (the owner: "the typing is difficult") | **The bootstrap confirmation invites the failure it forbids.** The owner has to type a message that names five residuals, a rating and seven classes. The owner has said typing is hard. Nothing in the plan stops the agent from drafting or suggesting that confirmation. If the owner pastes a suggested text, the D5 row rests on a message that decides nothing under the current rule. The row then fails to bind, or worse, appears to bind when it does not. EG5 cannot tell a pasted confirmation from a typed one. | State that the agent must not draft, suggest or show any wording for the D5 confirmation (the O61 practice), and add a checklist item. Reduce what the owner must type to the shortest form that names each item, for example: "I accept COR-1 residuals 1, 3, 5, 6 and 7 at High, and canned adoption for every class including binding ledger rows." Fix this form in the plan as **content to include, not text to copy**, and have EG5 check the elements rather than exact wording. |
| V5 | **Medium** | `VERIFIED`: L200 (the sidecar records the transcript locator; "A reviewer who cannot read the transcript records that the comparison was not done"); L251 and L346 (reviewers compare against the transcript); `AGENTS.md` §12 (standing reads exclude "files that hold secrets"; stop-on-discovery). `DOCUMENTED` (repository memory): secret material has been pasted into this owner's sessions before | **Transcript review is an unscoped read under Section 12.** A session transcript is a local file outside the repository. It can hold secret values or tenant data that appeared anywhere in the session. The plan points every reviewer at it for every canned adoption, but gives no read scope and no authorization path. A reviewer that opens the whole transcript can repeat a secret into its own output. The locator is also written by the drafting agent, and the transcript is a local file that the agent's own tools can write. So the comparison proves less than L200 implies. | Scope the comparison. Use a script that extracts only the one turn by message ID and prints its SHA-256 next to the sidecar's, never the content. Alternatively, the owner performs the comparison. Say that reading a whole transcript is a read under Section 12 that needs the owner's authorization. In L200, state that the locator and the transcript are local, agent-writable evidence, not authenticated. |
| V6 | Low | `VERIFIED`: L121 and L191 ("any bullet whose doer is an agent and whose action is not a Section 12 standing read is an authorized action"); L194 ("each naming its doer") | **The objective classification depends on the doer label, and the doer label can be evaded.** A bullet can name a non-agent doer that an agent actually triggers, for example "GitHub Actions runs the deploy workflow", "Argo CD syncs app X", "automation merges", or "the script reads the secret". Such a bullet falls outside "doer is an agent". A bullet with no doer is not declared void either. | Key the classification on the action, not the doer: any bullet that is not performed by the owner personally, and is not a §12 standing read, is an authorized action. A bullet with no doer voids the message. |
| V7 | Low | `VERIFIED`: L113 and L248 list the excluded channels. `DOCUMENTED`: harnesses attach content to a genuine user turn, such as IDE selections or open-file context (this owner uses the VS Code integration), hook `additionalContext` and `<system-reminder>` blocks. An agent can also start a headless session (`claude -p`, SDK, `codex exec`) whose user turn it writes itself | **Attached content inside a real owner turn, and headless sessions, are not named.** A decision block that sits in a selected editor range, for example an old sidecar record, can arrive inside the owner's own turn. The byte-match (V2) is then the only guard, and it is model-evaluated. A headless session that an agent starts is "top-level" for its own process. | Add to INV1 and L248: only the text the owner types or pastes into the prompt counts. Content the harness attaches to the turn (IDE selection, file attachment, hook output, system reminder) never counts. A session that an agent or a script starts is never a session with the human owner. |
| V8 | Low | `VERIFIED` (ledger at `origin/main`): rows O51, O54, O57 and O58 cite the §8.1 SHA-256 `19b5101b…` and state "OD-1 to OD-11 are unchanged". The plan names O49, O50, O60, O61 and the closing row (L17, L134, L294, L310) and then "the OD-3 §8.1 text that O50-O61 approve" | **The supersession list misses four approving rows by name.** The range phrase covers the *text*, but the plan says "by name", and EG5 checks a list. | Name O51, O54, O57 and O58, or say that the list means every row from O50 to O61 that cites `19b5101b…`, and that EG5 derives the list with a stated grep. |
| V9 | Low | `VERIFIED`: L117 and L210 ("or differs from it only by the owner's declared edits, which the agent reads back as a new message") | Under "declared edits", an external message could be presented as "my edits" to a shown template. The plan does not say whether the edited text authorizes when it arrives, or only after the agent's read-back. | The agent shows the edited message as a new template, and only the owner's send of that new template, matching it exactly, qualifies. |
| V10 | Low | `VERIFIED`: L193 ("Every class's expiry is at most 24 hours"); L81 (classes include ledger decisions and Closeouts) | For record-type classes such as a ledger decision or a Closeout, the plan does not say what expires. It could be the decision itself, or only the window for recording it. | State that for record classes, the expiry bounds the act of recording the decision (the row or Closeout commit must be authored before the expiry), not the decision's effect. |
| V11 | Low | `VERIFIED`: L132 (floor mapping); L114 ("the agent showed") versus L117 and L210 ("drafted and showed") | The floor mapping does not place the 24-hour cap for every class, the Drafted stamp or the Cc/Cf rule in any `cor1-*` entry. "Showed" and "drafted and showed" also differ: a message the agent read from a file and printed in tool output could count as "shown". | Name the floor entry for each of these rules. Use "drafted and displayed in an agent reply in this session" everywhere. |
| V12 | Low | `VERIFIED`: L34, L60, L295 and L340 rely on "the owner's three in-session choices" and "Requested by the owner on 2026-10-16" with no Section 1 label; L58 still says "this revision closes the round-3 findings" | The relayed owner choices are presented as fact. Round 4 asked for an `UNKNOWN` label (R4-M3). L58 is stale. | Label the relayed choices "relayed by the author, `UNKNOWN` to a reader of the repository until D5". Fix L58. |
| V13 | Info | `VERIFIED`: L295 and L344 (canned ledger rows "can amend any rule") | With N1 option (b), a canned ledger row can relax the canned-adoption rule itself, for example to allow a bare assent. The owner has accepted this as disclosed. | Optional ratchet guard: a row that widens the authorization rules (§16, §4 rules, Governing Decisions (c), this rule) needs a typed message. If declined, have the D5 confirmation name "including rows that change this rule". |

## Attacks tried

| ID | Attack | Result |
| --- | --- | --- |
| A1 | Pasted, agent-drafted or planted text amends the contract through a binding ledger row (N1) | **Allowed by design**, now named (L81, L295, L344) and rated High. Formal acceptance waits on the typed D5 confirmation (L134, L310). The ratchet case is V13. |
| A2 | Prompt injection in a PR or issue steers the agent's draft, and the owner pastes it | Not blocked: residuals 1 and 6 at High (honest). The byte-match does not help, because the agent did show the template. |
| A3 | A shaped message from a PR, issue or web page, pasted by the owner and never shown by the agent | Blocked in rule text (L117, L249, item 17). Enforcement is model-evaluated, and compaction defeats it (V2). |
| A4 | An orchestrator gives a subagent a shaped message as its task prompt; also `SendMessage`, a hook, a `/loop` prompt or a skill expansion | Blocked in rule text (L113, L248, item 18). Attached content inside a real owner turn and agent-started headless sessions are not named (V7). |
| A5 | A forged sidecar or transcript locator | Not detectable from repository evidence. The locator helps only if the transcript is authentic and readable, and reading it is an unscoped read under Section 12 (V5). |
| A6 | Fence-closing smuggling, a second fence, or text before the sentence | Blocked (L189, L196). |
| A7 | A nested fence or a four-backtick fence | Blocked (L189). |
| A8 | Copy-button paste with the fences and sentence lost | Outcome depends on which of L189 and L196 governs (V1). |
| A9 | Bidirectional or zero-width characters in the block | Void in rule text (L189), but the check is model perception (V2). CRLF and TAB are Cc, so a Windows clipboard paste may be voided; normalise CRLF to LF first, or say it is void. |
| A10 | A credentialed read or merge labeled "information only" | Blocked (L121, L191, L250). |
| A11 | The same action attributed to "GitHub Actions" or "Argo CD" as the doer | **Evades** the doer-keyed rule (V6). |
| A12 | Break-glass kubeconfig use, a `cluster-admin` test mutation or a tenant-data read through a pasted block | Allowed by design, High, named (L81, L344). |
| A13 | Replay in a new or resumed session; an old sidecar re-pasted | Void (L193, L210, item 16); also caught by the Drafted stamp and the 24-hour cap. |
| A14 | Expiry of 30 hours on any class | Void (L193, L245). |
| A15 | Checker: delete, one-word edit, move to another section, column-0 fence, or a manifest-only change to a `cor1-*` entry | Caught (L166-L169 FLOOR hash; L213). |
| A16 | Checker: move a floor sentence into a list-indented fence, a 4-space code block or an unclosed fence | **Passes CI** (V3, reproduced). |
| A17 | Checker: add a contradicting sentence and update the manifest and FLOOR in the same PR | Passes CI (a recorded limit, L133 and L286). With 0 required approvals this is a review-only control. |
| A18 | Canned adoption of this plan's own D5 row | Blocked (L90, L293). A pasted, agent-suggested "typed" confirmation is undetectable (V4). |
| A19 | Merge any part before AC-1's closing row | Blocked in rule text; the pathspec at L296 is byte-identical to AC-1 at `origin/main`. |
| A20 | Precedence: the amended contract against O60, O61 and the §8.1 text | Resolved (L294), except that O51, O54, O57 and O58 are not named (V8). |

## Closure of the 0.6.0 findings (verified against the 0.7.0 text)

| Prior | Status | Evidence |
| --- | --- | --- |
| N1 (ledger class) | **Closed** by option (b) | L81, L134, L295, L310, L344. Ratchet note: V13 |
| N2 (re-grade residuals 3, 6, 7) | **Closed** | L121 (INV9 note), L342, L344, L345, L346, all High |
| N3 (harness channels) | **Closed in text**; narrow gap | L113, L248, L282. Gap: V7 |
| N4 (session record) | **Closed in text**; new scoping issue | L200, L251, L310. Issue: V5 |
| N5 (self-labeling) | **Closed** for labels; doer evasion remains | L121, L191, L250. Gap: V6 |
| N6 (supersession of O60, O61 and §8.1) | **Mostly closed** | L17, L134, L294, L310. Gap: V8 |
| N7 (stale typed-regime text) | **Closed** | L42-L46, L85-L88, L17 |
| N8 (fence variants, Unicode) | **Partly closed** | L189 fixes the fence form and adds the Cc/Cf rule. Contradiction: V1. Enforceability: V2 |
| N9 (bootstrap and sequencing removed from the floor; mapping) | **Closed**; minor mapping gaps | L132. Gaps: V11 |
| N10 (uncapped classes, resumed sessions) | **Closed** | L193, L210, L280 |
| N11 (acceptance overstated; form not fixed) | **Closed in form** | L336, L340 (pending), L134, L310 (EG5 checks the naming). Dependency: V4 |
| R4-M1 (stale wording) | **Closed** | L17, L44, L88 |
| R4-M2 (EG5 cannot pass) | **Closed** | L310 (one sidecar allowed; typed pre-amendment message with no adoption sentence), L293 |
| R4-M3 (acceptance claimed) | **Closed in form**; label missing | L340 ("acceptance pending the D5 confirmation"). Label: V12 |
| R4-M4 (controls built for typing) | **Closed** by re-rating (alternative control not adopted, by the owner's choice) | L121, L344, L345 |
| R4-M5 (external paste-laundering) | **Closed in text**; enforcement overstated | L117, L210, L249, L281. Issue: V2 |
| R4-M6 (relay forgery) | **Closed in text** | L113, L248, L282 |
| R4-L1 (replay, Drafted stamp) | **Closed** | L193, L210 |
| R4-L2 (name O61) | **Closed** | L17, L294 |
| R4-L3 (information-only bullets) | **Closed** | L191, L250. Doer variant: V6 |
| R4-L4 (§8.1 text) | **Closed** | L17, L134, L294 |
| R4-L5 (copy button, nesting) | **Partly closed** | Nesting closed (L189). The copy-button claim contradicts L189 (V1). The harness copy-paste test is deferred to before D1 freezes (L196), which is acceptable |
| R4-I1 (EG4 transition) | **Closed** | L309 |
| R4-I2 (AC-1 residual re-rating) | **Closed** | L346 |

**Regressions in older findings:** none.

- S1, S3, S5, S6, L-a, L-b, L-d, L-e and I-1 hold.
- R3-M1 to R3-M4 and R3-L1 to R3-L6 hold. The pathspec still matches byte for byte (L296), and the gate cycle is intact (L100-L107, L234).
- L-c (mutation kinds) holds as written, but its "move into a fenced block" kind is narrower in the checker than in the plan (V3). This was a gap before the plan, not a regression.

## Residual ratings

Residuals 1, 3, 5, 6 and 7 are rated High. That is honest, because the cross-check is now agent text against agent text.

Residual 4 is rated Medium. That is acceptable only if V2 is fixed, either with a mechanical match or by dropping the "catches" claim and adding the void-on-compaction rule. Concealment by the drafter already sits in residual 6 at High.

Residual 2 is rated Medium. That is acceptable once the V5 scoping is added.

## Positive observations

- The plan states plainly what the rule proves and what it does not (L46, L124, item 12).
- The ledger class is no longer hidden. It is named in the class coverage, the residuals and the required D5 confirmation.
- The objective-classification and channel rules close the two largest round-4 laundering paths in the rule text.
- The bootstrap and sequencing rules are kept out of the permanent floor.
- The 24-hour cap now covers every class.
- Both plan linters pass.

## Recommended next step

The planner revises to 0.7.1:

- Fix V1 (one shape rule; markers without fences are void).
- Fix V2 (a mechanical Block ID match, or relabel the checks and void on compaction).
- Fix V3 (add the indented and unclosed fence mutations, and fix `HIDDEN`).
- Fix V4 (the agent never drafts the D5 confirmation; a short set of required elements).
- Fix V5 (scoped, non-printing transcript comparison).
- Fix the Low items where it is cheap.

A model other than `z-ai/glm-5.3` then does a delta security review. The owner should not approve 0.7.0.
