<!-- Saved verbatim from the reviewer's final message (the corrected record; the reviewer's own on-disk copy kept older wording because its edits were denied), 2026-10-21. Only this comment was added. The reviewer ran as a separate headless `claude -p` process (session 0a8546af-67a7-48f2-93d5-a44a4c1ecefa, 40 turns) started from the planner session's shell on the owner's instruction, in its own worktree detached at 272cec4f. The CLI usage report shows `claude-sonnet-5-5` for the review and a few dozen tokens of `claude-haiku-4-5` (a harness helper call, not review work). -->

# Tier 2 adversarial plan review, pass 11 (record 6): CAPABILITY-SPEC-METHOD-PLAN rev 2.3.2

| Field | Value |
| --- | --- |
| Role | Reviewer (independent Tier 2 adversarial plan review, Full Context Review; standard 5.0.0 Section 7; AGENTS.md "Agent Roles"). Not the security pass. Pass 11 of 12 under ledger row O99. |
| Harness / model / session | Claude Code headless `claude -p`; model `claude-sonnet-5-5` (Sonnet 5.5), the id I run as; session `0a8546af-67a7-48f2-93d5-a44a4c1ecefa`. |
| Independence | I took part in no earlier pass and authored none of the plan, its revisions or row O99. I am not a subagent or fork of the planner session and share no context with it. The owner's interactive instruction of 2026-10-21 started me from the planner session's shell, and the only input from that session is the brief. That fits O99 item (3) ("not a subagent or fork"), but the plan text at Section 16 says passes 11 and 12 "must be started outside" the planner session. See R6-5. The brief anchors me on the pass 5 finding list. The model differs from the planner's (Opus 5.5) and from the pass 2 to 5 Tier 2 reviewers (`claude-haiku-5-5`); it is the same model id as Tier 2 pass 1 and security passes 1 to 5, which AGENTS allows ("when practical"). |
| PR / branch | #710 (draft), `docs/capability-spec-plan-rev2` |
| Exact head reviewed | `272cec4fa403e165dff04ed440809deee10f7184` (my worktree `HEAD`, checked with `git rev-parse` after `git fetch origin`). Plan blob `ed25859ed38302ba8e95bb68cb3689f5d061116c` (matches `git rev-parse HEAD:docs/capability-specification-method-plan.md`). If the head moves, this verdict is stale. |
| Date | 2026-10-21 |
| Scope | `docs/capability-specification-method-plan.md` (rev 2.3.2, 873 lines) and `docs/capability-specification-method-plan-id-registry.yaml`, read in full at the head. All ten earlier records under `docs/evidence/capability-spec-cs1/` listed (passes 1 to 5); I read tier2-5 and security-5 in full and the earlier ones only as needed (finding IDs, dispositions). From `origin/main` (`3094f7d7`, the commit the plan cites): `AGENTS.md` (as loaded), `docs/plan-and-phase-standard.md` Section 7, ledger rows O90, O91, O99 (O82 and O84 through their citations in O90), `.github/workflows/ci.yml` lines 1 to 240, `docs/verification/units.yaml`, `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt` (named by the plan and the pass 5 record; not re-read line by line), `docs/evidence/gate-ledger.md` sizes. |
| Actions | Read-only. Standing reads only: `git fetch`, `git show`, grep, one `gh api` GET of `main` branch protection, `python -I scripts/lint-plan-template.py`, one PyYAML load of the registry. No edits other than this record file, no commits, pushes, comments, approvals, merges, secrets, kubeconfig or cluster access. |

## Checks run at the head

| Check | Result |
| --- | --- |
| `python -I scripts/lint-plan-template.py --require-canonical docs/capability-specification-method-plan.md` | Pass: "Plan template check passed." |
| Registry YAML load; every `alias_of` (D1 to D8, EG1 to EG8) appears in the plan | 16 entries; all aliases found. D6 and EG6 `withdrawn`, as the plan says. |
| `lint-plan-integrity.py` | Not re-run. Pass 5 showed it is vacuous for 13-column and 11-column tables (plan Section 15 row, accepted). |
| Branch protection on `main` (`gh api`, GET) | 9 required checks including `Fast validations`; `strict` false; 0 approvals; code-owner review false; `enforce_admins` true. Matches the plan's VERIFIED bullet. |
| `units.yaml` | 102 `position:` lines, of which 9 `null` (93 integers). No block scalar, anchor, alias, merge key or tag found by grep; no non-ASCII byte. All 102 `governing_plan` values are the one shared IS-1 plan. Matches the plan. |
| Ledger size | `gate-ledger.md` is 362,957 bytes, with 9 lines of 8,000 or more characters. See R6-3. |

## Status of pass 5 findings against 2.3.2

| Finding | Status | Evidence |
| --- | --- | --- |
| R5-1 (P5 docs-file route) | **Closed as to the route; see R6-1 and R6-2 for what the narrower P5 leaves** | P5 accepts a base-ledger decision-table row only, plus a packet line for a function. The docs-file route is gone. A test for "a docs file instead of a ledger row" exists. Document Control item 4 now reads the owner's words as three conditions. |
| R5-2 (EG2 threshold) | Closed | EG2 names four variants, each with the check it must fail, and the threshold is "4 of 4 variants fail, each at its named check". |
| R5-3 (Markdown reach) | Closed | P1 defines closed-form values and free text, names title, `open` reason, external source reference and owner source, and applies the Markdown refusal to each; P7 tests each field and the rendering code directly. |
| R5-4 (`units.yaml` typing) | Closed | P1: only `id`, `state`, `governing_plan` and `component_inventory.packets` are interpreted; every other scalar is an uninterpreted string; the real file is a clean baseline test. I checked the real file's forms (above). |
| R5-5 (EG3/EG4 order) | Closed | EG3 and EG4 run on the D5 head and on the first push run on `main` after D5; D3 and D4 stay Coded until then (D3, D4 rows, Section 7, Section 14). |
| R5-6 (authority contradiction; canary merge) | Closed | Preflight row, D5 row, EG5 and Section 3.4 all say: every EG5 mutation branch is pushed and dispatched only with the owner's authorization, no pull request, never merged, deleted after its run. |
| R5-7 (acknowledgement scope and timing) | Closed | Section 2 quotes Section 7, extends the row to every material and every security finding of all passes, records that the timing was missed, and adds OD-6. |
| R5-8 (Invariant 8) | Closed | Invariant 8 excludes `units.yaml`, the ledger and the unit packets, and points to Section 15. |
| R5-9 to R5-17 (non-material) | Closed or justified | R5-9 labelled ASSUMED and added to OD-5; R5-10 left with a correct reason; R5-11 to R5-17 each applied (checked by reading the text named in the Section 15 disposition table). |
| R5-18 (model separation) | Disclosed | Review Manifest and Section 16 note it. |
| SEC5-1 (root-level shadow of bootstrap and comparer) | Closed (design) | P11 and P12 require every step before the pins to be a shell, `git` or `sha256sum` command, or a `.github/` script by path under `python -I`; attack tests for root `hashlib.py`, `venv.py`, `json.py`, `pip.py`; same cases in EG5. See R6-8 for a wording gap. |
| SEC5-2 to SEC5-6 | Closed | P5 route narrowed; OD-5 and Section 6.2 carry exception C scope and the expiry return; acknowledgement widened; `-X pycache_prefix`, symlink and gitlink inputs, blob read with `-diff` test, decision-table-only IDs added; two residual rows added (lines 719 and 720). |

## New findings

| ID | Severity | Material | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| R6-1 | Medium | Yes | P5 (Section 8.2); Section 8.1 "Flow for one unit"; Section 4 row 1; Section 2 pilot-packet precondition and OD-1; Section 9 row 3; D7; EG7 | P5 requires, for a new function with an adopted owner, a `change_ref` that is a decision row of the **base** ledger whose text names the **function's ID**. A new function's ID is minted in the same change, so the row must already exist and name an ID that is not yet in the catalog. Nothing in the plan creates that row or reserves the ID: Section 8.1's flow says the planner "adds missing functions with the method, reruns the selector"; Section 4 lists the outputs of Capability expansion as the map and "new catalog functions", with no ledger step; the pilot packet (D7 precondition) is written "as ordinary work under that unit's own plan"; the Section 9 recovery for a P5 failure is "Cite a base-ledger decision row and name the function" by the "Pull request author", who cannot add a row to the base. ID patterns are left to D2 and D3, so how a planner learns a free ID before the row merges is undefined, and two concurrent planners can reserve the same ID. Reproduction: the pilot planner follows Sections 2, 4 and 8.1 as written and opens a packet pull request adding adopted functions for unit 57. P5 fails for every new function; no instruction in the plan lets the author pass it, and EG7 (map accepted, 100% traced) cannot be reached. | Add the missing step to Section 4, Section 8.1 and the pilot precondition: who writes and merges the ledger row that names the new function IDs, in which order relative to the catalog change, and how IDs are allocated without a collision. Or state that P5 for a new function takes the row from a decision that names the unit's feature or the unit. Add a P5 test: a new adopted function whose ID is in no base-ledger row fails; one named by a merged base row passes. |
| R6-2 | Medium | Yes | Document Control owner direction item 4; Invariant 5; P5 ("differs from its base value") | Item 4 says revision 2.3.2 reads "a fresh `change_ref` per change" as a condition that applies: the `change_ref` "is new for each change". P5 enforces only that the new value "differs from its base value". A row used earlier can come back: entry X is changed with `change_ref` O50, then with O60 (differs from base O50, passes), then again with O50 (differs from base O60, passes). One decision row naming X can also back an unlimited number of unrelated later changes to other entries that it names. The tests list "unchanged change_ref" only. The plan states a reading of the owner's words that its own property does not enforce, and that reading is the owner's third condition. | Either define "fresh" as a testable rule (for example: the cited row appears later in the base ledger than the entry's base `change_ref` row, and appears in no other entry's `change_ref` in the base catalog), add the recycle attack tests, or change item 4 and Section 15 to say P5 checks "differs from base" only and ask the owner to accept that narrower reading in OD-4b. |

Non-material findings (take in the next revision or in the D2 to D5 pull requests):

| ID | Severity | Material | Location | Finding |
| --- | --- | --- | --- | --- |
| R6-3 | Low | No | P1 limits; P1 attack list | The real `docs/verification/units.yaml` is a clean-baseline test, but the real ledger is not. The ledger is 363 KB with lines of 8,000+ characters, and it grows with every decision row. P1 sets "size and line-length limits" without numbers or headroom. A limit below the real maximum fails closed on every pull request (the job is unconditional); a limit set too close needs a `.github/` or D3 change later. Add the real ledger as a clean baseline and require headroom for growth. |
| R6-4 | Low | No | Section 16 Review Manifest; Section 2 | Seq 9 and 10 sit below a blank line, so the table breaks and they render as plain text. The OD-5 bullet in Section 2 is indented as a child of OD-4b. Cosmetic. |
| R6-5 | Low | No | Section 16 (passes 11 and 12 "must be started outside" the planner session); O99 item (3) | This pass was started from the planner session's shell. It is a separate headless process with no shared context, so it is not a subagent or fork, but the plan's sentence can be read either way. The owner should state in the acknowledgement row that this launch method satisfies O99 item (3), or the Manifest sentence should be reworded to match the row. |
| R6-6 | Low | No | P4 (pull request base) | "The merge commit's first parent ... must equal the pull request base SHA from the event." Whether `github.event.pull_request.base.sha` equals the first parent of the checked-out merge commit when `main` advanced after the last push to the pull request is `ASSUMED`, not verified here. If they differ, the check fails closed on healthy pull requests, which matters because `strict` is off and parallel sessions merge often. D3 and D5 should test it on a pull request that is behind `main`, not only on the D5 head. |
| R6-7 | Low | No | P3 | "Each function has exactly one existing, non-withdrawn owning unit" does not say whether it applies to functions whose own `status` is `withdrawn` or `deferred`. If a unit becomes `WITHDRAWN` in `units.yaml` (a change outside the catalog process), the unconditional validator would then fail every pull request until governed catalog changes are merged. State the exemption or the deliberate coupling. |
| R6-8 | Low | No | P11 | The first clause ("a shell, `git` or `sha256sum` command, or a script file under `.github/` ...") is satisfied by any command line run in a shell, including `python3 -m venv` from the root; the real constraint is the second clause (`-I` for every `-m`, `-c` and stdin Python). The root `venv.py` test would catch a bad build. Reword so that the second clause is the rule. |
| R6-9 | Info | No | Section 15, disposition of review 4, SEC4-6 | The 2.3.1 disposition still says "non-draft DO NOT MERGE pull requests". Review 5 and the 2.3.2 table supersede it, but the old row reads as current. Mark it superseded. |

## Attacks tried and results

| # | Attack or check | Method | Result |
| --- | --- | --- | --- |
| 1 | Head and blob identity | `git rev-parse HEAD`, blob of the plan | Match the brief. |
| 2 | Plan template lint | `python -I`, as above | Pass. |
| 3 | Every pass 5 finding (R5-1 to R5-18, SEC5-1 to SEC5-6) against the 2.3.2 text | Read the cited sections; compared with the Section 15 disposition table | All closed or justified. R5-1 closes the route but leaves R6-1 and R6-2. |
| 4 | P5 bypass: docs file as `change_ref`; catalog as `change_ref`; head-only ledger row; closed-gates-table ID; substring; packet line in the wrong file; `-diff` attribute | Read P5 and its attack list | Each has a named test. Stopped. |
| 5 | P5 bypass: self-supplied record (same-PR packet line; earlier agent-merged record-only row) | Read P5, OD-4b, Section 15 | Not stopped; disclosed as the accepted residual of OD-4b. |
| 6 | P5 recycling of an old row (A to B to A) | Read the P5 rule and test list | Passes P5 (R6-2). |
| 7 | P5 for a new function: row must name an ID not yet in the catalog | Walked Section 8.1, Section 4 and the D7 precondition through P5 | No path for the author (R6-1). |
| 8 | Root-level shadow of bootstrap and comparer (`hashlib.py`, `venv.py`, `json.py`, `pip.py`) | Read P11, P12, EG5 | Covered by the rule and by named tests (SEC5-1). Wording note R6-8. |
| 9 | Change validator, selector, tests, schema, requirements or fixtures without a `.github/` change | Read P12, Section 11 | Stopped by the pins; also an owner-merge path under AGENTS for `scripts/lint-*` and `scripts/check-*` (matches D3 and D4 names). |
| 10 | Weaken the comparer | Read P12 | The comparer lives under `.github/` or inline; a `.github/` change. |
| 11 | Skip or condition the D5 steps | Read P13 and `ci.yml` (job `if:` skips drafts only; `cache: pip` in `setup-python`) | Covered; draft skip and the pip cache are Section 15 residuals. |
| 12 | Mutation-branch merge route | Read D5 row, EG5, preflight row, AGENTS agent-merge rules | Closed by the `workflow_dispatch` design: no pull request, no merge path. |
| 13 | Earlier-step poisoning before the D5 slot | Read `ci.yml` lines 46 to 87 | Checkout, a `.github/` script, `setup-python`, then the first install; job `env` has only `ANSIBLE_ROLES_PATH`. Not reachable. |
| 14 | Real `units.yaml` against P1 | Grep for block scalars, anchors, tags, merge keys, non-ASCII | None found; the clean-baseline test should pass. |
| 15 | Real ledger against P1 limits | Size and line-length counts | Limits undefined, no baseline (R6-3). |
| 16 | Owner-merge and agent-merge rows of Section 6.2 and the preflight table against AGENTS | Read both | Consistent; text-only holds are disclosed (Section 15). |
| 17 | EG2 variants | Read EG2 | Falsifiable; each variant names its check. |
| 18 | EG3, EG4, EG5 order and dependencies | Read D3, D4, D5, Section 14 | Consistent: D3 and D4 stay Coded until the D5 run; D5's revert goes first. |
| 19 | Acknowledgement and OD preconditions against standard Section 7 | Read Section 7 text on `origin/main` and Section 2 | Quotation correct; the late timing is recorded and put to the owner (OD-6). |
| 20 | O99 limits and Manifest count | Read O99 (items 1 to 5) and Section 16 | 10 passes used, 2 left; the Manifest sentence matches, except the "started outside" wording (R6-5). |
| 21 | Residual table dates | Read Section 15 | Every row has a calendar expiry; closure needs the owner's acceptance. |
| 22 | Registry against plan | Loaded the YAML; checked aliases | Consistent. |

## Left open

- The independent security pass (pass 12) on this head, and the Tier 2 and security passes on D3, D4, D5 and D8 code.
- Every owner decision: OD-1 to OD-6, the acknowledgement row, OD-4a and OD-4b.
- The P-properties cannot be tested before the D3 to D5 code exists; this review judges the text only.
- Not re-run: IS-1 Section 8.7 content (F5, F22, F26, F32, F33, proposed owners) and the IS-1 approval status; they are `DOCUMENTED` for this review.
- I did not re-run `lint-plan-integrity.py` or open `scripts/requirements-*.txt` line by line; the plan's statements about them are `DOCUMENTED` from the pass 5 record for this review.
- `origin/main` may move; I read it at `3094f7d7`.

## Verdict

Material findings: R6-1 and R6-2. Every pass 5 finding is closed as Section 15 claims. Under O99 item (4), a material finding at the last Tier 2 pass stops the packet, and every open finding goes to the owner.

REQUEST CHANGES
