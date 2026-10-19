# CANNED-OWNER-RESPONSE-PLAN 0.6.0: security-specialist review (round 4)

## Provenance

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist (adversarial). Not the author of any revision, not the approver, not the owner. |
| Model | `claude-opus-5-5` (self-report, not authenticated). The plan records its 0.6.0 author as `z-ai/glm-5.3` (plan L349). Different model from the author: independence tier 2 holds on the self-reports. Fresh context; no contact with the author or other reviewers. |
| Reviewed artifact | `docs/canned-owner-response-plan.md`, revision 0.6.0, untracked working tree, 360 lines, read in full. SHA-256 `9c2d8cb1c8223200b0eae9648554ca341d67da1f8dd55f6780fe9a05b8fdb761`, recomputed with `sha256sum`: matches the pin. Local `HEAD` `8a08e61d`; `origin/main` `1c126637` (O61). |
| Also read | `AGENTS.md` L43-L63 (Governing Decisions), L81 (§0 item 2), L131-L132 (§4 rules 2-3), L249 (§14), L284 (§16); `scripts/check-agent-contract.py` L36-L290 (PINNED_ROWS, FLOOR, HIDDEN, PLACEHOLDER, `load_manifest`, `check_sentences`, `check_ledger`); ledger rows O49, O50, O60, O61 in full at `origin/main`, O51-O59 headers; `docs/agent-contract-consolidation-plan.md` at `origin/main` L649 (OD-3), L655 (OD-9), L657 (OD-11), L1023 (EG3 pathspec), L1078 (OD-11 residual); round-1 security record (F1, F7, attacks A-J); round-3 security record (S1-S6, L-a..L-e, I-1) and round-3 Tier 2 record (R3-M1..M4, R3-L1..L6) in full. |
| Commands | `sha256sum`; `git fetch`; `git show origin/main:...`; `python scripts/lint-plan-template.py` (passed); `python scripts/lint-plan-integrity.py` (passed); `grep`/`sed` reads. No cluster, credential, Secret or tenant-data access. Only this file written. |
| Limits | Plan-text review; D1 does not exist. Whether a harness marks pasted versus typed input, and what reviewers can see of a session transcript, were not tested (`UNKNOWN`). |

## Verdict

**REQUEST CHANGES.** 1 High, 5 Medium (material), 5 Low, 1 Info.

The 0.6.0 change itself is applied honestly where the earlier reviews said it must be: the agent may now draft the whole message, nothing claims typing or reading, and residual 1 is High. That part follows the predefined fallback. The problem is what the change does to the rest of the plan. Several controls were only worth something because the owner typed a sentence: the class-naming rule (S4), the consistency rule (INV9), and the "quoted owner message" that OD-11 relies on. With no typed sentence those controls now compare agent text with agent text. Their residual ratings were not re-graded. The ledger-decision class, which can amend the contract itself, is not named in the owner's class acceptance. And "the owner's own interactive turn" is undefined for the harness channels through which an agent's own text arrives as a user turn.

## What now turns an agent-drafted block into an owner authorization

Only one fact: the bytes arrive in a user-role turn of the current session that the agent believes is the owner's. Nothing in the content tells an owner send apart from an agent echo, because under 0.6.0 the qualifying content is, by design, byte-identical to the agent's own draft (plan L45, L112, L186). Before 0.6.0, an owner-typed line (for example O61's "I hace read the commit") at least left an owner-specific trace. Now nothing does. So every control rests on (a) the channel, which the plan does not define (N3), and (b) a later record, which the agent writes (N4).

## Findings

| ID | Severity | Evidence | Finding | Fix |
| --- | --- | --- | --- | --- |
| N1 | **High** | `VERIFIED`: plan L66 (Governing Decisions clause (c) is reworded), L189 (class list includes "ledger decision"), L79 and L336 (class coverage and residual 5 list credentialed reads, tenant-data reads, merges, Closeouts, break-glass and `cluster-admin`, but **not** ledger decisions), L26 (the owner's 0.2.0 blast-radius answer also omits them); `AGENTS.md` L50-L56, L81 (binding rows rank above `AGENTS.md`); round-1 security attack F ("every later binding ledger row can rest on an agent-drafted canned adoption") | **Self-amendment of the contract by pasted agent text.** A binding ledger row outranks `AGENTS.md` (§0 item 2). It can supersede any rule, including the security rules. Under 0.6.0 its "Decided by" quotation may be wholly agent-drafted text that the owner sent. The repository has one account, with 0 required approvals. So a prompt-injected or mistaken agent can draft a row plus a decision message that changes a security control. The owner pastes it without typing, and the result binds above the contract. This is the highest-impact class, and it is the one class absent from the owner's recorded class acceptance and from residual 5. The bootstrap rule (L286) protects only this plan's own row. | Either (a) exclude ledger rows that bind the contract (clause (c)) from canned adoption, so they keep needing a typed message, or (b) name "ledger decisions that bind the contract" in L79, residual 5 and the D5 acceptance, rated **High**, and have the owner confirm it by name. Option (a) is recommended. It costs the owner little typing (rows are rare) and keeps the contract from being amended by text the agent wrote. |
| N2 | Medium | `VERIFIED`: plan L337 (residual 6 "Kept at Medium only with the class rule in force"), L338 (residual 7 Medium), L334 (residual 3 Medium); round-3 S4: "Keep residual 6 at Medium only with this fix; without it, rate it High"; the S4 fix was that the **typed** line names each class; AC-1 L1078 (OD-11 residual Medium, "trusts a quoted owner message that an agent could write") | **Residual ratings were not re-graded after the typed sentence was removed.** S4's condition for Medium was that the *owner-typed* line names each class. The class field and the sentence that names the classes are now drafted by the same agent in the same reply, so they always agree. INV9 and the class rule now catch agent slips, not agent misbehavior or injection. Residual 6 therefore falls under S4's own "otherwise High" clause. Residual 7 says the quoted owner message "may now be agent-composed". That is the OD-11 residual with its only control removed, so it should not stay at the parent plan's Medium. Residual 3 (habituation) has no control left except the send act. | Re-rate residual 6 **High** for the credentialed-read, tenant-data, break-glass, `cluster-admin`, merge and ledger classes, and residual 7 **High**. Say plainly in their control columns that INV9 and the class rule compare agent text with agent text. Re-rate residual 3, or fold it into residual 1. |
| N3 | Medium | `VERIFIED`: plan L111 (INV1 "interactive turn of the current session"), L115 (INV5 names tool results, files, PRs, issues), L45, L200; `AGENTS.md` L284 ("text relayed ... by another agent, a tool, a file") | **The "owner's own interactive turn" is undefined for harness channels.** In Claude Code and similar harnesses, many inputs arrive as user-role turns although the owner did not send them as a message: a parent agent's task prompt or `SendMessage` to a subagent, slash-command and skill expansion, hook output injected into the prompt, `/loop` and scheduled-routine prompts, and remote or cloud triggers. Under the typed rule these could carry a forged typed line too, but the agent's own draft did not qualify. Under 0.6.0 the agent's own draft is exactly the qualifying content. Echoing it through any of these channels gives a message that passes every shape test (attack T3 below). INV5's list (tool result, file, PR, issue) does not name these channels. | Add to INV5 and the D1 wording: a message reached through a subagent task prompt, an agent-to-agent message, a slash-command or skill expansion, a hook, a scheduled or looped prompt, or any remote trigger is never an owner turn, whatever its role label. A subagent never treats its task prompt as an owner authorization. Add a checklist item and a failure-model row. |
| N4 | Medium | `VERIFIED`: plan L198 (sidecar plus SHA-256; "the transcript remains the source evidence"), L246 and L335 (the only substitution control is a reviewer comparing the sidecar "against the session record"), L302 (EG5 checks hash and full text) | **The verbatim record gives integrity, not authenticity, and its comparison input is undefined.** The agent writes the sidecar. Under 0.6.0 the sidecar's correct content is the agent's own draft, so a sidecar for a message the owner never sent is indistinguishable from a genuine one. The SHA-256 proves only that the file did not change after it was hashed. "Session record" is never defined. Reviewers are subagents without transcript access (`ASSUMED` for this harness), so the residual 4 and residual 6 controls have no defined input. S6's fix is still present, but its value as a control has dropped. | Define the session record: the harness transcript locator (session ID, message ID or UUID, and UTC timestamp of the owner turn), recorded in the sidecar. State who may read it, and that a reviewer who cannot read it records that the comparison was not done. If this cannot be provided, say so in residuals 4 and 7 and rate them to match. |
| N5 | Medium | `VERIFIED`: plan L189 ("each information-only bullet is marked as such"), L119 (INV9 voids only an *authorized* action whose class is unnamed), L192 | **Class evasion by self-labeling.** The agent decides which bullets need authorization. A bullet such as "Agent runs `sops -d …` to confirm the value (information only)" or "Agent merges PR #N (information only)" is outside INV9, because INV9 fires only for actions marked as authorized. With no typed line, nobody but the drafter classifies the bullets. | Make classification objective. Any bullet whose doer is an agent and whose action is not a §12 standing read is an authorized action, whatever its label. A mislabeled bullet voids the authorization. Add this to INV9, checklist item 14 and `cor1-mismatch-void`. |
| N6 | Medium | `VERIFIED`: plan L17, L287 (D5 supersedes O49 and O50 only); ledger O60 and O61 at `origin/main` (approve AC-1 revisions 0.9.1 and 0.9.2 and cite the §8.1 SHA-256 `19b5101b…`, which contains OD-3 rule (2) "generated by another agent … never qualifies", AC-1 L649); plan L288 (AC-1's closing row must merge first); round-3 S1 asked to cover "the §8.1 OD-3 text that later rows cite by SHA-256" | **Supersession is incomplete (S1 partly closed).** O60 and O61 are later binding rows that approve plan text including OD-3 §8.1, and O60 states "every owner decision OD-1 to OD-11 are unchanged". The sequencing rule makes AC-1's closing row, which will almost certainly cite §8.1 as well, land before D5. Naming only O49 and O50 leaves higher-ranked rows that still approve the unnarrowed clause, which reopens the §0 stop. | D5 and EG5: supersede in part, prospectively and by name, every binding row that records or approves the OD-3 rule (2) and glossary text-origin sentences as a decision. At least O49, O50, O60 and O61, plus AC-1's closing row once known. EG5 checks the list against the ledger at the D5 head. |

## Low and info findings

| ID | Severity | Evidence | Finding | Fix |
| --- | --- | --- | --- | --- |
| N7 | Low | plan L43 vs L45, L112; L41 | **Stale typed-regime text contradicts the rule.** L43 says "The pasted text alone never qualifies — not even when it contains its own adoption sentence". Under 0.6.0 the pasted whole message does qualify. L41 says the sentence comes "from the owner". If D1 is drafted from §1, it will freeze a contradiction. | Rewrite L41 and L43: the shown template never qualifies; a self-adopting blob (sentence inside the fence) never qualifies; the complete message in the fixed shape qualifies when the owner sends it. |
| N8 | Low | plan L184-L194 | **Shape gaps an evaluator can disagree on.** The plan does not fix the fence character or length (```` ``` ````, `~~~`, four backticks), nor how a nested inner fence is counted. It does not say that nothing but the adoption sentence may come before the fence. It does not cover invisible or bidirectional Unicode controls (Trojan-Source style), which a pasting owner cannot see; only homoglyphs in required elements are mentioned. | Fix the fence as exactly three backticks with no nested fence. Allow nothing but the adoption sentence before it. Any Unicode Cc or Cf character other than newline voids the message, which is the same idea as AC-1's control-byte scan. |
| N9 | Low | plan L130 (`cor1-bootstrap`, `cor1-sequencing` as `AGENTS.md` floor entries) | One-time rules for this plan's own row and merge order are moot once in `AGENTS.md`. They become permanent floor sentences that later work must carry. No `cor1-*` entry protects the new channel and sender rule (N3) or the fixed shape and class field, unless `cor1-adoption-line` is defined to include them. | Keep bootstrap and sequencing in the plan and the D5 row, not the floor. Name which floor entry holds INV5's channel rule, the fixed shape and the class field. |
| N10 | Low | plan L111, L191, L208 | Classes without a cap (merges, reads, ledger decisions) are bounded only by "current session", which is undefined for resumed or long-lived sessions. A pasted block with a far-future expiry stays live as long as the session does. | Define the current session (a resumed session is a new one), or cap every class's expiry, for example 24 hours. |
| N11 | Low | plan L328, L332 ("accepted by the owner's typed request of 2026-10-16"), L33 (the request's words) | **Acceptance is overstated, and the required form is not fixed.** The owner's request asks to "remove the requirement to type over recommendations". It does not accept a High residual, and it does not re-confirm uniform class coverage. That coverage was accepted (L26) when typing was still required. L328 correctly leaves formal acceptance to D5, but L332 already calls it "accepted". `AGENTS.md` (c) is satisfied by a message that "names the decision or the row", so a bare "I confirm row O6x" would bind a High acceptance without naming it. | Change L332 to "proposed for the owner's acceptance in D5". Require the D5 confirming message, typed under the pre-amendment rule, to name residual 1 (and N1/N2's High residuals) as accepted and to name the class coverage. EG5 checks this. |
| I-2 | Info | lint output | Both plan linters pass at this SHA. Section 8.2 drafting rules, I-1 (no secret-printing bullets), expiry caps, bootstrap and sequencing are clear. | None. |

## Attacks tried

| ID | Attack | Result |
| --- | --- | --- |
| T1 | Prompt injection: issue or PR text steers the agent to draft a block with a widened namespace or an extra bullet; the owner pastes it | **Not blocked.** It is caught only if the agent notices the injection (L196) or a reviewer notices afterwards. This is the designed High residual 1, and it is larger than stated for the ledger class (N1). |
| T2 | Agent posts its own block as the authorization | Blocked as rule text (INV5, L242). |
| T3 | Agent echoes its own block through a subagent prompt, `SendMessage`, a slash command, a hook or a `/loop` prompt, so it arrives as a user turn | **Not blocked.** The channels are undefined, and the content is byte-identical to a qualifying message (N3). |
| T4 | Forged sidecar for a message the owner never sent | **Not detectable** from repository evidence; the hash proves integrity only (N4). |
| T5 | Replay: the owner re-pastes an old block, still within its absolute expiry, in a new session | A new adoption by design. Re-posting in the same session does not renew (L208). Normative only. |
| T6 | Fence-closing smuggling: the block closes early and carries a sentence after it, or a second fence | Blocked by the fixed shape (L184-L194, L239). Fence variants, nesting and invisible characters remain open (N8). |
| T7 | Self-adopting blob (sentence inside the fence) | Blocked (INV2, checklist item 3). |
| T8 | Hidden extra class: a credentialed read or merge labeled "information only" | **Not blocked** (N5). |
| T9 | Hidden extra class, labeled honestly, with an agent-drafted sentence that names every class | Passes by design. INV9 has no human input (N2). |
| T10 | Break-glass, `cluster-admin` test mutation, or tenant-data read through a pasted block | Allowed by design and named (L79, L336); rated Medium under residual 5, but High once N2 is applied. |
| T11 | Contract amendment through a pasted ledger-row decision | **Allowed, and not named in the owner's acceptance** (N1). |
| T12 | Expiry 30 h out on a rule (2) class; adoption after expiry | Blocked (L191, L243, item 16). Uncapped classes are bounded only by the session (N10). |
| T13 | Placeholder left in the block | Blocked (INV3, item 5). Note: the checker's PLACEHOLDER regex runs over all of `AGENTS.md`, so a `TBD` example in D2 fails CI (fail-safe). |
| T14 | Checker evasion: delete, one-word edit, move to another section, move into a fence, or manifest-only change of a `cor1-*` entry | Caught once D3 adds FLOOR hashes (`load_manifest` pins the section and text SHA-256; `check_sentences` strips fences). |
| T15 | Checker evasion: add a contradicting sentence, and update the section hash and FLOOR in the same PR | **Not caught by CI** (recorded limit, L131, L279). With 0 approvals this is a review-only control. |
| T16 | Bootstrap: canned adoption of the D5 row | Blocked (L88, L286). |
| T17 | Merge any part before AC-1's closing row | Blocked as rule text. The pathspec is quoted verbatim from AC-1 L1023 (L288). |
| T18 | Precedence: amended `AGENTS.md` against O60/O61's approval of §8.1 OD-3 | **Unresolved** (N6). |

## Effect on §16, §4 rule (2) and §12

The weakening the owner asked for is real and is stated: a message the agent drafted can now authorize. The required fields (scope, identity, the 24-hour cap) stay. Two parts go beyond what the owner is recorded as knowingly accepting:

- **Ledger decisions that bind the contract.** Under §0 item 2 these let pasted agent text amend the contract. This class is missing from every acceptance record (N1).
- **The class rule and INV9.** The plan still credits them as controls that keep residual 6 at Medium, but with no typed sentence they no longer involve the owner (N2).

§12's "explicit authorization from the owner" is changed by reference through §16. It covers credentialed reads, tenant-data reads and Section 12 trigger work, and the plan says so. The acceptance is not yet in the form `AGENTS.md` requires. That is expected, because it is deferred to D5. But the plan should require the D5 message to name the High residuals and the classes, not only the row (N11).

## O49/O50/O60 supersession

The supersession of O49 and O50 is correctly made partial, by name and prospective (L17, L287, L302). The O60 reversal is stated for adopted messages, and O60 stays correct for its own time (INV7). It is incomplete as to O60, O61 and AC-1's coming closing row (N6).

## Mutation tests and EG3

EG3 is a real control against silent deletion or editing of protected wording. The named mutation kinds match what the checker detects (T14). It is not a control on how sessions behave, and the plan says so (L168, L281). It does not stop a coordinated one-PR change (T15). It now protects wording whose security value depends on controls this revision weakened (N2).

## Closure of prior findings (verified against the 0.6.0 text)

| Prior | Status | Evidence |
| --- | --- | --- |
| S1 (supersede O49/O50; "substance unchanged") | **Partly closed** | L17, L19, L132, L287, L302 name O49/O50 in part and prospectively, and "substance unchanged" is gone. The §8.1 OD-3 text that later rows cite (O60, O61, the AC-1 closing row) is not covered (N6). |
| S2 (no agent-suggested line, or re-rate residual 1 High) | **Closed by the predefined fallback** | L45, L112, L186, L271, L332: the agent drafts the line, residual 1 is High, and no claim of typing remains. Consequences: N2, N11. |
| S3 (fixed shape against fence smuggling) | **Closed**; minor gaps | L184-L194, L239, L272. Fence variants, text before the sentence and invisible characters remain (N8). |
| S4 (class field; typed line names each class; otherwise High) | **Partly closed** | The rule text is present (L119, L189, L244, L268, L273). Its force depended on the typed line, which is gone, so by S4's own terms residual 6 should be High (N2). Self-labeling evasion: N5. |
| S5 (INV5 keyed on sender; provenance; stop on found blocks) | **Closed in text**; new channel gap | L115, L196, L245, L274. Harness channels are undefined (N3). |
| S6 (verbatim record; sidecar plus SHA-256) | **Closed in text**; weaker as a control | L198, L302. Integrity only; the session record is undefined (N4). |
| L-a (§12 by reference) | Closed | L53, L66, L130 |
| L-b (expiry cap and post-expiry void) | Closed | L191, L243, L275. Uncapped classes: N10 |
| L-c (mutation kinds; additive-sentence limit; no fences) | Closed | L68, L130-L131, L279 |
| L-d (in-session substitution row) | Closed | L246, L335 |
| L-e (break-glass and `cluster-admin` named) | Closed | L79, L336. The ledger class is still missing (N1) |
| I-1 (no secret-printing bullets) | Closed | L192, L248 |
| R3-M1 (one normative test; no agent line, or record the choice and widen residual 1) | **Closed by the fallback** | L45, L112, L271, L332 |
| R3-M2 (sequencing covers the whole AC-1 pathspec; O61; no invented escape) | Closed | L56, L288; the pathspec matches AC-1 L1023 byte for byte |
| R3-M3 (gate cycle) | Closed | L100-L104, L132, L232, L301-L302 |
| R3-M4 (D5/EG5 supersede O49/O50) | **Partly closed** | L287, L302. Same gap as S1 (N6) |
| R3-L1 (§12 by reference) | Closed | L53, L66 |
| R3-L2 (expiry rules) | Closed | L191, L275 |
| R3-L3 (pin D1 by the D5 SHA-256; `PINNED_ROWS` not extended) | Closed | L130, L132, L216 |
| R3-L4 (chat-message gap as this plan's own residual) | Closed | L55, L338 |
| R3-L5 (source of pasted bytes does not matter) | Closed | L115. Channel caveat: N3 |
| R3-L6 (Specified to Coded to Verified) | Closed | L132, L302 |

## Residual ratings: summary

- Residual 1 at High: honest.
- Residual 6: should be High (N2).
- Residual 7: should be High (N2).
- Residual 5: rated Medium, and missing the ledger class (N1). It should be High for break-glass, `cluster-admin`, credentialed and ledger classes, unless the ledger class is excluded.
- Residual 3: re-rate, or merge into residual 1.
- Residuals 2 and 4: Medium is acceptable only once N4 defines the comparison input.

## Recommended next step

The planner revises the plan to 0.6.1:

- Fix N1 to N6 (exclude contract-binding ledger rows from canned adoption, or name them and rate them High).
- Re-grade residuals 6 and 7.
- Define the excluded harness channels and the session record.
- Make bullet classification objective.
- Widen the supersession list.

A model other than `z-ai/glm-5.3` then does a delta security review. The owner should not approve 0.6.0.
