# CANNED-OWNER-RESPONSE-PLAN 0.4.0: Tier 2 adversarial review (round 3)

## Provenance

| Field | Value |
| --- | --- |
| Role | Review agent (independent Tier 2, adversarial). Not the author of any revision. |
| Reviewer model | `claude-opus-5-5` (self-report, not authenticated). The plan records its 0.2.0 to 0.4.0 author as `z-ai/glm-5.3` (plan line 329, self-report), so independence tier 2 holds on the self-reports. The round-2 reviewer was `claude-sonnet-5-5`, so this is also a different model from the round-2 reviewer. |
| Reviewed artifact | `docs/canned-owner-response-plan.md`, revision 0.4.0, untracked working-tree file, 340 lines, read in full. SHA-256 `db42583cbe7939545779e6c06ebb584c82bfa09df3ce39b180768f9f47555d19`, recomputed with `sha256sum`. It matches the pin. |
| Also read | `AGENTS.md` (contract as loaded, line 249); `scripts/check-agent-contract.py` (FLOOR, PINNED_ROWS, check logic, lines 38-330); `docs/governance/agent-contract-manifest.json` (required sentences and ledger pins); `scripts/check-build-phase-adapters.py` (line 45 pin, `--strict` flag); `docs/agent-contract-consolidation-plan.md` at `origin/main` (EG3 row line 1023, section 15 rows at lines 1078 and 1108); ledger rows O49, O50, O55 to O61 at `origin/main` `1c126637`; `docs/plan-and-phase-standard.md` (version, tier table line 692, no-skip rule line 179); the round-2 record `plan-review-0-3-0-tier2-security-2026-10-16.md`. |
| Commands | `sha256sum`; `git fetch`; `git show origin/main:...`; `python scripts/lint-plan-template.py docs/canned-owner-response-plan.md` (passed); `python scripts/lint-plan-integrity.py docs/canned-owner-response-plan.md` (passed); `python scripts/check-build-phase-adapters.py --help`; `grep` and a read-only `python -c` over the manifest. No cluster, credential or tenant-data access. Only this file written. |
| Limitations | One session, one pass: this is a Tier 2 review with adversarial attacks, not a separate security-specialist pass. Round-1 records were not re-read (round 2 checked them). The local checkout is one commit behind `origin/main` (`1c126637`, ledger row O61); `origin/main` was read for the AC-1 plan and ledger. |

## Verdict

**REQUEST CHANGES.** 4 material (R3-M1 to R3-M4), 6 low (R3-L1 to R3-L6). Round-2 findings M1, M3, L1, L2, L4, L5, L6 are closed. M2 and M4 are only partly closed, and the gaps that remain are material (R3-M1, R3-M2). Two material findings are new (R3-M3, R3-M4). No rule lets an agent post its own text as an authorization. The weak point is the human checkpoint: as written, the agent can supply the "typed" line itself.

## Material findings

| ID | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- |
| R3-M1 | `VERIFIED` (plan L106, L116, L180, L248, L257, L31) | INV2; section 8.2 element 1; checklist items 3 and 12 | **The typed-line test still contradicts itself, and the agent can supply the line.** Round-2 M2 asked the plan to choose: if the agent may suggest wording, drop "own words" and rely on the three elements. 0.4.0 lets the agent "show a suggested line for reference" (L180) but keeps INV2's condition "typed by the owner, in the owner's own words" (L106). It also keeps checklist item 3, "reject ... whose adoption statement is pasted rather than typed" (L248). The plan says that is unobservable (L116, L180), and item 12 (L257) forbids any record saying the owner typed the line. A reviewer cannot apply item 3 without breaking item 12. Attack: the agent's reply shows the suggested line `I adopt the block below as my complete decision for <name>` directly above the fenced block, and the owner copies both in one selection. The observable test passes: the line is outside the fence and has all three elements. So the agent has written 100% of the qualifying message. The "deliberate human checkpoint" the owner chose ("the owner personally composes and types", L31) is then only a matter of the owner's habit. Whichever text D1 freezes into `AGENTS.md` and `cor1-adoption-line` will carry this contradiction. | Make one test normative. (a) In INV2 and item 3, replace "typed ... own words" and "pasted rather than typed" with the observable test: a first-person sentence outside the fenced block, with the three elements. (b) Forbid the agent from showing any adoption line, suggested or example, in a recommendation. The block label already tells the owner what to write. This keeps the owner's chosen checkpoint as strong as text allows. If the owner wants suggested lines, record that choice and widen residual row 1 to say the agent may compose the whole qualifying message. |
| R3-M2 | `VERIFIED` (plan L269; AC-1 plan `origin/main` L1023: the EG3 diff is `git diff --name-only <approved commit> <tip> -- . ':(exclude)docs/evidence/**' ':(exclude)**/archive/**' ':(exclude)docs/security/incidents/**' ':(exclude)docs/security/incident-*'`, and "If the diff above prints anything for any `main` commit between the approved commit and the closing row, `PASS` cannot come into force"; ledger O61 at `1c126637`) | Section 12 sequencing; section 2 | **The AC-1 sequencing rule names too few paths.** The plan says D2-D5 touch "files AC-1's EG3 searches cover (`AGENTS.md`, `scripts/`, `docs/governance/`)". The AC-1 diff covers the whole tree except `docs/evidence/**`, archive folders and incident records. So it also covers `tests/test_check_agent_contract.py` (D4) and **this plan file itself** (`docs/canned-owner-response-plan.md`). Merging this plan to `main` as a DRAFT, as AC-1 itself did (O60, O61), before AC-1's closing row would also block AC-1's `PASS`. The section 12 rule binds only "the contract change". The escape clause "unless the owner records ... that AC-1 is accepted as is" matches no route in AC-1. AC-1 says a covered change needs "a new revision with its own approval". Section 2 does not mention O61, which approved AC-1 0.9.2 and fixed the approved commit. | Restate the rule: **no** commit of this plan touches a path outside the AC-1 exclusions on `main` until AC-1's closing row is on `main`. That covers the plan file, D1 if it moves out of `docs/evidence/`, D2-D4 and the tests. Cite the AC-1 pathspec verbatim and cite O61. Replace "accepted as is" with the route AC-1 actually allows (a new AC-1 revision with its own approval), or delete it. |
| R3-M3 | `VERIFIED` (plan L98, L126-L127, L220, L283, L87, L268) | Section 4 Governing-decision process; D5, D6; EG4; section 3.3 | **The gates cannot be run in the stated order.** The Governing-decision process (D5) starts when "EG1-EG4 pass" (L98). EG4 belongs to D6 (L283), and D6 "Depends on D1-D5" (L127). The integration order is D5 then D6 (L220). So D5 needs EG4, EG4 needs D6, and D6 needs D5: a loop. The single-PR rule (L87, L268) makes it worse. EG4 approves "the exact candidate" and must re-run when the "candidate SHA changes". But the D5 row's "Decided by" cell can only be filled after the owner types the confirmation, which is after the review. Adding the quotation changes the SHA, so EG4 goes stale every time. | Split it. EG4 reviews the contract change (D2-D4) plus a draft D5 row that holds no quotation yet. The owner then confirms. A row-only commit adds the quotation, and EG5 checks that the only diff from the EG4 head is the quotation cell. D6 closure then reruns EG1-EG5. Fix the trigger in the section 4 table and the D5/D6 "Depends on" cells to match. |
| R3-M4 | `VERIFIED` (plan L17, L126, L284; ledger O49 and O50 at `origin/main`: O49 records OD-3 "exactly as worded" in AC-1 section 8.1, O50 records OD-3 rules (3) and (5) and OD-11, and each says the amended `AGENTS.md` text from *its own* deliverable (D1 or D7) "controls over this row"; `AGENTS.md` Governing Decisions: "correct or reverse one by appending a superseding entry that names the prior ID"; Section 0 ranks binding ledger decisions above `AGENTS.md`) | D5; EG5 | **The D5 row is not required to supersede O49 and O50.** The plan rewrites the glossary line and OD-3 rule (2). O49 and O50 record those as owner decisions, and they rank above `AGENTS.md` under Section 0. The "controls over this row" clauses in O49 and O50 refer to the text merged by AC-1's D1 and D7, not to a later amendment. D5 (L126) and EG5 (L284) require only "the exact owner decision and the residual acceptance". If the D5 row does not name O49 and O50 as superseded in part, a higher-ranked decision says "generated by another agent ... never qualifies" while the amended contract says it can. Section 0 then requires STOP on every canned adoption. | Make D5 and EG5 require the row to state that it supersedes O49 (OD-3 rule (2), glossary owner-authorization line) and O50 (OD-11 clause (c), as to the quotation's source) in part, prospectively. Also state that the O60 practice is reversed for adopted blocks only. EG5 fails if the row does not name them. |

## Low findings

| ID | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- |
| R3-L1 | `VERIFIED` (plan L51, L65, L124; `scripts/check-agent-contract.py` L60 `section-12-required-before-proceeding`, L77 `section-12-credentialed-and-tenant-reads`) | Section 2 (`VERIFIED` claim), 3.1, D3 | Section 3.1 lists Section 12's "explicit authorization from the owner" as a site to reword. That phrase sits inside floor entry `section-12-required-before-proceeding`, which D3 and section 2's `VERIFIED` list leave out. Either the site is not reworded (then say so in 3.1), or the list is incomplete. The checker will catch the mismatch, so this is not a safety gap. It is still a wrong `VERIFIED` claim. | Add the entry to D3 and section 2, or mark Section 12 as by-reference in 3.1. |
| R3-L2 | `VERIFIED` (plan L186; `AGENTS.md` Section 4 rule (2) "an expiry of at most 24 hours") | Section 8.2 block | The block now carries an absolute UTC expiry, and the adoption message is its start. But no rule says the expiry must be after the adoption and at most 24 hours after it. A block drafted with "now + 30h" and adopted at once would exceed rule (2). The plan also does not say that a block adopted after its expiry is void. | Add both rules to 8.2, and add one item to the checklist. |
| R3-L3 | `VERIFIED` (plan L204, L122) | Section 8.6 | "The wording artifact and manifest pin the approved text" overstates. The checker pins only the AC-1 wording files through `PINNED_ROWS` and `WORDING_DIR = docs/evidence/agent-contract-ac-1`. Nothing pins `docs/evidence/canned-owner-response/wording.md` unless the D5 row carries its SHA-256 or D3 extends `PINNED_ROWS`. | Require the D5 row to carry the D1 SHA-256, and say whether D3 extends `PINNED_ROWS`. Otherwise drop "pin". |
| R3-L4 | `VERIFIED` (plan L53, L320; AC-1 `origin/main` L1108; O59) | Section 2; residual row 7 | VG-1 as authorized by O59 is about plan Status, Result values, approval text and cited row IDs, and its closure phase is `AGENT-CONTRACT-AC-2`. The plan uses VG-1 to mean "no validator reads chat messages" (a related gap, but not the recorded one) and gives row 7 closure phase SC-1. | Describe the chat-message gap as this plan's own residual and cite VG-1 as related. Or align row 7's closure phase with O59. |
| R3-L5 | `VERIFIED` (plan L109, L75, L204) | INV5 vs. INV2 | INV5 rejects "file-based" text. The owner may paste a template copied from a file, so it is unclear whether that is "file-based". The intended meaning seems to be "authorization that exists only in a file". | Make it explicit: the source of the pasted bytes does not matter. Only the message the owner sends counts. |
| R3-L6 | `VERIFIED` (plan L126, L284; standard L179 "The states cannot be skipped") | D5, EG5 | "Specified to Verified (static)" skips Coded. AC-1 has a precedent (its D4), so this is info-level. | Write "Specified to Coded to Verified (static)" or explain why Coded is met. |

## Adversarial attacks tried

| Attack | Result |
| --- | --- |
| Agent shows the suggested line above the block; owner copies both | **Passes the observable test** (R3-M1). The checkpoint is defeated by how the agent presents the line. |
| Self-adopting blob (adoption sentence inside the fence) | Blocked (INV2, L184, item 3). |
| Agent or tool posts the block as an authorization | Blocked (INV5, INV10, failure row L230). |
| Statement and body differ (scope or expiry) | Blocked by INV9, fail closed. |
| Block expiry 30h after drafting, adopted at once | Not blocked (R3-L2). |
| Replay of an earlier adopted message | Blocked as rule text (8.4). |
| Bootstrap: canned adoption of the D5 row | Blocked (L86, L268). |
| Merge this plan as a DRAFT before AC-1's closing row | Not blocked; it breaks AC-1 `PASS` (R3-M2). |
| Amend `AGENTS.md` without superseding O49/O50 | Leaves a higher-ranked contradiction (R3-M4). |
| Mutate a new `cor1-*` sentence | Would fail the checker once D3 adds FLOOR entries (D3, EG3). |
| Fenced example placed inside `AGENTS.md` | Info: the checker's `HIDDEN` regex (L84) strips fenced blocks before matching required sentences. D2 must not put protected wording inside a fence. |
| Paste-launder via relayed or PR text | Blocked (INV5; section 8.2 L184, "records ... cannot create, relay, or repair authorization"). |

## Closure of prior findings (round 2, 0.3.0)

| Prior | Claimed fix | Status | Evidence |
| --- | --- | --- | --- |
| M1 | Honest Document Control; "generated by" clause named; O60 reversal stated; INV5 keyed on poster | **Closed** | L17, L84, L109, L188 |
| M2 | Observable test defined; typed-vs-pasted unobservable; suggested line allowed | **Partly closed**: observable test and residual added (L116, L180, L314); INV2 "own words", item 3 "pasted rather than typed" remain, and the suggested line defeats the checkpoint | R3-M1 |
| M3 | Four `cor1-*` floor entries, each with a mutation test; EG3 requires them | **Closed** | L124, L261, L282 |
| M4 | Merge after AC-1 closing row; adapters pin in D2/EG2 | **Partly closed**: adapters pin added (L123, L281, `--strict` flag exists); the sequencing names too few paths and an escape clause AC-1 does not offer | R3-M2 |
| L1 | Section 14 code-block sentence amended | **Closed** | L67, L123 (`AGENTS.md` L249 is the target) |
| L2 | Scope aligned | **Closed** | L31, L45, L67, L186 |
| L3 | Absolute UTC expiry | **Closed as asked**; follow-on gap R3-L2 | L186 |
| L4 | Expiry semantics stated | **Closed** | L270 |
| L5 | Closure Readiness corrected | **Closed** | L337 |
| L6 | Citation-sweep commands in D2 | **Closed** | L123 |

## What is good

- Document Control now says plainly that an agent may draft the whole adopted body, and that this reverses the O60 practice for adopted blocks.
- The bootstrap rule, the INV9 fail-closed rule, and the live-pathway ceiling at `Specified` are clear and honest.
- The residuals do not overclaim. Item 12 bans any claim that the transcript proves authorship or comprehension.
- Both plan linters pass at this hash.

## Recommended next step

- The planner revises the plan to 0.5.0 and fixes R3-M1 to R3-M4 (the low items too, if convenient).
- A reviewer on a model other than `z-ai/glm-5.3` reviews the 0.5.0 delta.
- The owner does not approve or merge 0.4.0, and nothing from this plan merges to `main` before AC-1's closing row.
