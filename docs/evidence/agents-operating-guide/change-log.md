# Agents Operating Guide: change log and adoption checklist

> DRAFT. Moved out of guide v0.6 (Annex B; the guide is now `guide-v0.7-draft.md`) so that the guide has the same shape as the installed text. This file is evidence for the adoption PR, not a rule. The numbers B.1 to B.78 and the historical v0.4 Annex A (H-A) are kept unchanged, so earlier references still resolve. References to guide points use the v0.6 numbering unless a note says otherwise.

## Adoption checklist

All open. Nothing here is done by this draft. Items marked (blocker) must be done before the guide is in force; the others may follow.

1. (blocker) Revise plan AOG-1 to the v0.7 scope (R-09): no PR 785 install, a Stage 2 that reuses what it can from the 785 branch, an abuse table with v0.7 numbering, and an approval A-item that names the plan SHA and the plan file's blob SHA (6.21, 6.22).
2. (blocker) Rewrite the pending adoption row (`docs/evidence/ledger-pending/2026-10-31-adopt-combined-operating-guide.md`, R-08, S-12): v0.7 numbering; name every superseded row and item by ID (1.1.4); keep the rows not named; fix gate 7 to match 1.1.4; record the owner decisions of B.62 to B.78 and the standard-conflict vehicle (R-02: either a plan standard activation under its Section 12 or a time-limited exception row). The owner merges it, and it must be on `main` before the adoption PR (1.1.5).
3. (blocker) Land the floor list first, in its own owner-merged PR, and make `pr-governance.yml` run the base-branch copy of `scripts/check-agent-contract.py` against the PR head (S-10). Both are owner-only (`.github/`, scripts).
4. (blocker) Install: the v0.7 text at `AGENTS.md`; rewrite `scripts/check-agent-contract.py`, its manifest and tests (the v0.4 gate tests do not fit; R-10: the A-item and E-item templates in 19.10 are three fenced blocks and the check allows one); the pins `AGENTS_SHA256` and `GUIDE_SHA256`; the tests that guard them. Under 7.5 and O141 the protected tests are written by an independent implementer, not by the install author.
5. (blocker) Add and pin `docs/governance/app-lane-tests.md`, `app-lane-procedures.md`, `closed-plan-loop.md` and `platform-allowlist.md`; add `docs/platform-facts.md`. The lane stays closed until they are present (9.1.2); the loop stays closed without its file (A.1).
6. (blocker) Update every agent entry point so that none contradicts the installed guide (verify each against `main` at adoption; the list was taken from `origin/main` on 2026-11-01, and the guide names only `AGENTS.md` and `CLAUDE.md` of them):
    - `.claude/CLAUDE.md`: its redirect table cites the old `AGENTS.md` section numbers; rewrite or retire it.
    - `CLAUDE.md`: confirm its imports still resolve.
    - `.codex/config.toml` and `.codex/skills/build-phase/SKILL.md`.
    - `.kilo/command/build-phase.md`, `.kilocode/workflows/build-phase.md` and `.kilocode/mcp.json`. The build-phase adapters point at `docs/build-workflow.md`, so they follow the decision in item 8 (B.25).
    - `docs/governance/agent-entry-points.md`: its table and its lessons paragraph cite `AGENTS.md` sections.
    - `agent-lessons/README.md`: the guide names only `INDEX.md`; confirm the lessons rules (18) match and `scripts/lint-agent-lessons.py` still passes.
    - `agent-skills/AGENTS.md`, `agent-skills/CLAUDE.md` and `agent-skills/docs/agents.md`: descendant files, which rank below the guide (1.2.1); confirm none permits more than the guide.
    - Any harness adapter found later (Cursor, Copilot, Gemini or others): none exists on `main` today.
    - Run `scripts/check-build-phase-adapters.py --strict` and `scripts/check-agent-contract.py` after the changes, and list the results in the adoption PR.
7. (blocker) Review: a fresh Reviewer and Security Reviewer confirm the v0.7 head and the install PR (6.8, 6.9). The reviewers are started by the owner, not by the sessions that wrote the fixes (3.12, 3.13).
8. Add the plan headings to the PR template (5.3) and update `docs/governance/review-checklist.md` Sections 4 and 7 (B.42). Decide whether `docs/build-workflow.md` stays (B.25).
9. Decide the Qdrant, Meilisearch, Memgraph and Ollama stack row (16.12; it fails closed until decided).
10. List the earlier incident records in the adoption row for 10.16.

## Change log: changes from the sources (draft only)

This section is for the owner's review and is removed from the installed guide at adoption after its history is retained in the adoption PR or evidence folder. B.1 to B.34 are preserved historical statements from draft v0.4, not current rules or newly verified claims. Their clause references describe that older draft; the v0.5 register below controls the proposed changes. Referenced repository sources, PR status and owner decisions have not been independently verified in this rewrite. The owner's messages behind each "Decided" item are quoted in `docs/evidence/agents-operating-guide/owner-decisions-2026-10-31.md`. The plan is `docs/evidence/agents-operating-guide/plan.md`.

- **B.1** Cut: plan scaffold, approval record file, standard pass caps, the whole hardening loop (including the independent security pass before a Tier A recommendation), Opus-only planner rule, redirect table, version histories, withdrawn-work section.
- **B.2** Merged: seven roles into five functions; two precedence lists into one.
- **B.3** Shortened: app-lane path and SQL keyword lists. The check script still enforces the exact patterns.
- **B.4** After review pass 1, Sections 10, 11, 15 and 17 keep every source rule. Changed in them: 10.11 follows Section 2. Sections 16 and 18 are shortened in wording only.
- **B.5** The owner removed three Section 2 points on 2026-10-31. Review pass 1 (R1-01, S1-01) showed this let a quoted authorization be reused across sessions. Version 0.2 puts the substance back in 2.2, 2.3.4, 3.3.2 and 6.22. The owner decided to keep that fix ("D-08 A").
- **B.6** Decided and relaxed: 2.3 accepts the owner's own message naming the action, or a "yes" to the agent's immediately preceding message when it holds one A-item. Every authorization ends with its session. A.4 and 10.11 follow Section 2; 10.11 keeps its own 24-hour revert deadline.
- **B.7** Changed: the stall time in 3.15 is 45 minutes. The lean guide and PR 778 say two hours.
- **B.8** Changed: 5.1 limits the short plan to Tier A and B. Tier C needs one line (5.1.1).
- **B.9** Decided: owner-only merging is removed. Agents may merge under 8.4. Every Tier A PR outside the lane, and the PRs in 8.5.2 to 8.5.4, also need an authorization typed in the merging session. Updated in v0.5 (owner decision): from the adoption PR's merge, this guide prevails over a binding ledger row where it is looser, including O89 and O121; a looser row still applies (1.1.4).
- **B.10** Kept from O89: merge conditions 8.6 to 8.10, and agent-merged ledger rows are records only (13.7). Corrected in v0.7 (B.66): v0.6 had dropped three O89 conditions; 8.6 restores them.
- **B.11** Loosened app lane: protected-gate tests only when a gate is touched (9.9, 9.10). A third pass needs no owner reason (9.11). An agent may merge a lane PR with an accepted finding after the acceptance row merges (9.13). Either reviewer decides unclear scope; if they disagree it is out (9.5).
- **B.12** Loosened: 9.16 needs a Security Reviewer only for migrations or auth, tenancy, TLS, token or secrets paths; the provenance checks stay (9.16.3 to 9.16.6). 9.12.3 asks for required checks, not every check; the merger's own path check, the governance lane check and the per-folder test jobs stay (9.12.1, 9.12.2, 9.12.4).
- **B.13** Unchanged in the app lane after review pass 1: 9.2 to 9.4 (every guide 2B.1 and 2B.2 item), 9.7, 9.11.1 to 9.11.5 (the 2B.5 review duties) and 9.15.
- **B.14** Decided: keep the looser v2.1 draft wording on nearby fixes (14.9). That wording is not yet binding.
- **B.15** Decided: PR 778 is closed and folded into Annex A, including its checker script and transcript match (A.23 to A.28). The adoption ledger row grants the loop (A.30).
- **B.16** Added from PR 778: bypass tests (A.20), exercises (A.29) and the ledger-row rule (A.30). Not copied: the abuse table and the proposed row text.
- **B.17** Added: Section 19 sets short owner-facing responses and a checklist only when the owner must act. 3.3.2 puts it in briefs. Nothing enforces it automatically.
- **B.18** Added: what each message contains. Deploy note 9.17, mutation record 10.12, completion report 12.14 and 12.15, loop notes A.31, progress and failure reports 19.16.
- **B.19** Fixed in the author's own passes (not governed review passes): merging defers to high-risk authorization (8.4); the app-lane exception for the specification owner (7.6); stalled reviewer replacement in the closed plan loop (3.15); Tier A plan approval (6.21, 6.22); the plan standard's place in the order of authority (1.2); the app lane excluded from 8.5.1.
- **B.20** Fixed in the author's third own pass: the third-pass trigger (6.8, 9.11); the deploy note PR is Tier B (9.17); the lane's evidence (9.8); templates keep their form (19.3); A-items carry scope (19.8, 19.12); agent-merged rows (13.7); lane merges also meet 8.6 to 8.10 (9.12); the risk owner (6.14).
- **B.21** Restructured in the author's third own pass: the closed plan loop moved to Annex A; old Sections 8 to 18 became 7 to 17; lessons and prohibitions are Section 18; writing rules and owner messages merged into Section 19; this change log moved to Annex B; the O89 transition moved to 1.1.4; the two "merger" points merged into 8.2; branch pushes moved out of standing reads (10.6 covers them).
- **B.22** Source check (2026-10-31): rows O89, O121 and O142 and plan standard Section 7 were re-read. Row O141 and `scripts/check-app-lane-paths.py` are compared line by line in the Stage 2 source table (plan, Adoption gate).
- **B.23** O89 pins 15 `AGENTS.md` sentences in `scripts/check-agent-contract.py` (floor list and manifest). `scripts/check-build-phase-adapters.py` pins `AGENTS_SHA256` and `GUIDE_SHA256`. The contract check also refuses Markdown outside a small subset and requires sections 0 to 16 in order.
- **B.24** Adoption has two stages. Stage 1: this draft and the pending ledger row go in a draft PR for review. Stage 2: the adoption PR installs the guide at `AGENTS.md`, retires `docs/operating-guide.md`, rewrites the contract checks and pins, updates the scripts that cite `AGENTS.md`, and fixes the guide-section links in `docs/governance/review-checklist.md`. O89 keeps Stage 2 owner-merged.
- **B.25** Open for Stage 2: the guide drops `docs/build-workflow.md` and the Universal Build Phase rule of `AGENTS.md`. Stage 2 must retire or keep that file, and fix `scripts/check-build-phase-adapters.py` to match.
- **B.26** Open for Stage 2: the files in the plan's Stage 2 file list still point at the old text.
- **B.27** Fixed after an informal external review (2026-10-31, not a governed pass): policy decisions vs task authorizations (1.3); plan approval binds the SHA until the plan changes (2.3.3, 6.22); BT7 copy error (A.20.7); app-lane precedence (9.1.1); actor separation not proven (9.18); standing reads need no authorization (10.3); N/A maturity states (12.4.1); adoption gates (1.1.5).
- **B.28** Simplified Section 19: dropped one sentence per point, mandatory headings, the next step in every reply, and repeating open items in every message. Checklist items need only ID, problem, options and recommendation.
- **B.29** Added: a recovery protocol for the loop (A.32), from the external review, so a restart repeats no step (EX3).
- **B.30** Fixed after review pass 1 (version 0.2): every high and medium finding of R1 and S1. The Response note on PR 783 maps each finding to its fix.
- **B.31** Fixed after review pass 2 (version 0.3): a bare "yes" needs a message with one A-item, one action option and nothing else (2.3.2, "D-02 A"); the open-risk closure rule and the owner's confirmation of a test-mutation record are restored (10.12, 10.16, "D-03 A"); an 8.5 authorization names the head SHA (8.5, 8.8); every orchestrator needs its own authorization (A.4, A.32.2, BT13, EX3); the operator-run tool clause is restored (9.4.13); approvals are records, not authorizations (2.3.4); verdict fields (6.18); the source of an A-item (2.6).
- **B.32** The adoption row supersedes O144, O145 and O146 where they differ ("D-04 A"). Superseded in v0.5 by 1.1.4: from the adoption PR's merge, where this guide is looser than these rows, this guide prevails (stall time 3.15, merging 8.4 and 8.5).
- **B.33** Precedence changes: the plan standard now ranks below this guide (1.2), and the lean guide's time-limited exception becomes permanent, because this guide has no expiry.
- **B.34** Fixed after review pass 3 (version 0.4): a queued or mid-turn "yes" never counts (2.3.2, 19.8). The adoption row binds the head SHA for 8.5 merges, supersedes O86 items (2) to (4) and every other earlier row that names the old texts where it differs, and its gate fails if any binding row still outranks and contradicts the guide ("D-10 A"). In v0.5, 1.1.4 makes the guide prevail where it is looser from the adoption PR's merge, so the gate need not wait for the row.

### B.35 to B.61 — Version 0.5 amendment and adoption work

- **B.35** Scope: preserve the complete guide and historical decisions while adopting proportionate review, targeted testing and the bounded closed plan loop. This remains a proposal, not adopted policy. This drafting task does not reset, approve or merge PR 785.
- **B.36** Section 6 now permits informal early feedback, routine Tier B plan agreement, risk-based Tier C escalation and scoped confirmation. Tier A retains both independent roles. Security uncertainty still means security-relevant. No owner waiver bypasses required checks or branch protection. Extra passes need authorization; no automatic third pass remains.
- **B.37** Approval and identity safeguards: readable timestamps supplement, never replace, full-SHA binding. Every approved-plan edit needs renewed approval. Session IDs, attributable verdicts, exact briefs retained once, relevant checks/attacks and final-head confirmation remain. Repeated verbatim briefs and transcript machinery are removed. Shared-account actor separation remains an accepted limitation, not a proven property.
- **B.38** Section 7 permits Coder-written protected tests and targeted execution with two safeguards: prove restoration when recovery is tested; explain failures/flakiness before accepting later passes. Realistic RLS, protected assertions, immutable migrations and reproducible dependencies remain. Required CI, named lane jobs and baseline recovery obligations are not silently removed.
- **B.39** Sections 2 and 13 explicitly limit cross-session continuation to an owner-invoked plan loop. Other authorizations remain session-bound. Sections 3, 4, 5, 9 and 12 are aligned. The historical mandatory test-role separation, automatic third pass and every-revision fresh Planner are superseded only upon adoption.
- **B.40** Annex A replaces the five-round loop with initial review plus confirmation, bounded replacement, durable recovery records and checked plan-only pushes. Transcript hashes, the fixed BT1–BT18 catalogue, mandatory mutation testing and scratch-PR exercises are replaced by targeted checker validation. Preserve the old detailed catalogue below as historical design material, not adoption gates.
- **B.41** Adoption is a Tier A governance amendment under the currently binding rules. Before adoption identify and reconcile conflicting ledger decisions, including O89, O121, O141, O142, O144, O145, O146 and O86 where applicable; verify actual contents rather than assume supersession. Explicitly document scope and retained protections in the owner-merged adoption row. Do not use a blanket supersession to erase unrelated decisions. Existing binding rules prevail until the adoption PR merges; after that, 1.1.4 applies.
- **B.42** Update and review `docs/governance/review-checklist.md` Sections 4 and 7; plan approval checks (including `check-plan-approval.py` where present); `scripts/check-agent-contract.py`, its floor/manifest; `scripts/check-build-phase-adapters.py` and `AGENTS_SHA256`/`GUIDE_SHA256`; loop checks, CI, templates and references; `CLAUDE.md` imports; and the Stage 2 file list. Keep exact-SHA checks. Install at `AGENTS.md`, retire the lean guide, decide whether to retain or retire `docs/build-workflow.md`, and resolve every stale link and old section numbering. Retain the two-stage and owner-merged adoption protections until expressly changed by a binding decision.
- **B.43** Before proposing adoption, verify source rows, owner records, PR 785 status/head and the approval reportedly at `4b306f9d` (resolve its full SHA). Earlier draft reviews or approvals do not automatically cover v0.5. Use a separate follow-up amendment if the existing PR has merged; if amending its branch, obtain reviews and approval for the changed scope under current policy. This file alone proves none of that work complete.
- **B.44** Section 2 restructured in v0.5: old 2.3.3 (duration) is now 2.9 and old 2.3.4 (plan approval is a record) is now 2.11, so 2.3 lists only real authorizations. Added: scope (2.10), revocation on stop (2.5), recording of every authorization (2.7), 2.8 split into 2.8.1 to 2.8.4. 19.12 now allows 2.3.1. References to 2.3.3 and 2.3.4 in B.5 and B.27 describe the older numbering.
- **B.45** Section 3 changed in v0.5 without renumbering: Tier A reviewers are started only by the Orchestrator or the owner (3.12); a session that wrote any part of a change cannot review it (3.13); 3.8 and 3.10 now agree that the Security Reviewer is a separate session; verdict fields in 3.3.2; the stall clock starts at brief issue and 3.15 is split into 3.15.1 and 3.15.2; 3.3.1 to 3.3.7 are labelled loop or general duties.
- **B.46** Section 3 second pass: Security Reviewer is not a sixth function (3.1); harness neutrality (3.2); copied-verdict rule (3.3.2); pending ledger file (3.6); applicable plan (3.7); no session is both Orchestrator and Coder (3.11); 3.12 split into 3.12 and 3.12.1 with linked originals; verdicts declare no authorship (3.13, 6.17); new 3.16 points to the merger rule (8.2).
- **B.47** Annex A shrunk from 20 points to 10 (A.1 to A.10). Using the old numbers: A.2, A.6 to A.9 and A.13 were removed as duplicates of Sections 6 and 7. A.3 and A.4 are now A.1 and A.2; A.5 is in A.5; A.11 and A.12 are A.3 and A.4; A.14 is A.8; A.15 is A.6; A.16 is A.7; A.17 and A.18 are A.9; A.19 and A.20 are A.10. Section 3.3.1 to 3.3.5 (loop duties) are removed because Annex A states them; the old 3.3.6 and 3.3.7 are now 3.3.1 and 3.3.2, and the verdict-posting rule moved to A.5. Older notes that cite A.x or 3.3.x use the earlier numbering.
- **B.48** Section 4 changed in v0.5: 4.6 no longer lists guide or plan-standard sections (4.9 covers them); 4.11 is limited to other agent-instruction documents; highest tier wins (4.7); anyone may raise a tier (4.8); who sets and records the tier (4.1); protected tests and pins defined by pointer (4.3); Tier C defined by effect (4.5); migrations, Ansible, `.github/` and dependency files given tiers (4.3, 4.4, 4.12); the informal-discussion sentence left Section 4 (6.2 and 6.3 cover it).
- **B.49** Section 5 changed in v0.5: a Tier A plan is a committed file so approval binds a SHA, a Tier B plan stays in the PR description (5.1); page limits replaced by word limits of 1,800 (Tier A) and 900 (Tier B) (5.7, 5.2); plan-change rule (5.3.1); recovery tests and owner authorizations split (5.6, 5.6.1); approval recorded in the PR (5.8); approved models defined by owner approval (5.9); Annex A covers only plans kept as committed files (A.1). The PR template must carry the plan headings before adoption (6.19). Not applied: extending 5.5 to all Tier A (owner call).
- **B.50** Section 6 changed in v0.5: guide line and tier table; Tier C and B fix-and-confirm stated (6.6, 6.7); an UNCONFIRMED medium in security-class areas also blocks (6.12); a replacement reviewer inherits the raising role (6.15); the owner may authorize one further pass after a failed confirmation (6.9); the owner may accept a Tier B or C material finding by an A-item in the PR instead of a ledger row (6.16, 8.4, A.9); Tier C short-form verdict (6.17); 6.19 now points to the checklist, and updating the checklist, briefs, templates and validators before adoption is an adoption-gate task (B.42); the plan label is generated from the commit time (6.20).
- **B.51** Section 6 second pass: the tier table controls reviewers and passes, and 6.6 to 6.8 no longer restate it; risk areas (6.1.1) replace "materially affects" in 6.4; security relevance is a list (6.7.1); severity has observable criteria and a higher-wins tie rule (6.11.1 to 6.11.5); owner acceptance by A-item is limited to non-security Tier B and C findings, needs a risk owner and an expiry of at most 90 days (a proposal for the owner to confirm), and is copied into the evidence file (6.16).
- **B.52** Relaxed in v0.5 after a burden review: only authorizations with lasting effect are recorded (2.7); the head SHA is required for merges only (2.10); only `.github/` changes to permissions, secrets, triggers or what a workflow runs are Tier A (4.3, 4.4, 4.6); an UNCONFIRMED security medium with a recorded reproduction plan does not block (6.12, a new rule for the owner to confirm); one ledger row may cover all security-class findings of one PR (6.16).
- **B.53** Section 7 changed in v0.5: renamed Tests; test selection by changed packages and touched controls (7.1); protected tests must be shown failing without the control and are read in full by the Security Reviewer (7.5); required tests follow migrations, stateful components and triggers, and retry or concurrency changes (7.7); the stateful-component recovery test the old AGENTS.md required is restored (7.7.2); rerun and flaky-test rule with severity (7.11, now the single home of the check rule, 6.5 points to it); old 7.12 split into 7.12 to 7.14; migrations immutable once merged to main or applied to a shared environment, which is stricter than the earlier "applied to a shared environment" (7.13, owner confirmed).
- **B.54** Section 8 changed in v0.5: PR-class table; fresh session and deploy PR defined (8.2, 8.5.4); governance checks named by pointer instead of literal globs and any `.github/` change needs authorization even at Tier B (8.5.2); `docs/build-workflow.md` gated only if kept (8.5.3); a classifier-skipped required check counts (8.6); 8.7 now also allows a head that lacks `origin/main` when main's new commits touch none of the PR's files or the 4.3 paths, which is looser than the O89 wording that B.10 says was kept (owner decided; 1.1.4 makes this guide prevail where looser); merge method and richer merge body (8.8, 8.9); revert PRs follow Section 8 (8.11).
- **B.55** Section 9 changed in v0.5: grouping line; the lane is for Tier A app code only (9.1); 9.4 keeps its detailed items and says they detail 6.1.1, the stricter reading applying (not shortened, so no protection is lost); 9.7 points to 7.7.1; the CI job list moved from 9.12.4 to `docs/governance/app-lane-tests.md`, a new Tier A file (4.6, 8.5.2) that must be added and pinned in the contract manifest before adoption; 9.16.1 uses 6.7.1; rollback of a deploy (9.15.1); 1.1.4 does not displace O141 or any row requiring independent test authors.
- **B.56** Section 10 changed in v0.5: the owner's request to build a trigger change is the authorization to author it, which removes the clash with 10.6 (10.3); planned changes use the plan, other actions use the A-item (10.2); a reconciled path is defined and a merge to it is a deploy PR (10.5); "command class" restored in 10.11; 10.12.6 and 10.12.7 folded into 10.12; the pushing session records the diff check (10.6); the 10.16 cut-off date is a placeholder to be set in the adoption row, with the owner marking earlier records open or closed.
- **B.57** Sections 11 to 18 changed in v0.5: platform facts moved to `docs/platform-facts.md` (Tier B, last-verified dates) and the namespace allowlist to `docs/governance/platform-allowlist.md` (Tier A, pinned); Section 15 keeps only rules (15.1 to 15.5); secret files defined and no copying of discovered secrets (11.5, 11.6); object metadata readable in any namespace, logs only in allowlisted ones (11.1.1); lapse trigger and ladder scope (12.10, 12.11); owner merge told from agent merge by the 8.9 line and a row-numbering rule (13.7, 13.9); small fixes defined and extras are decisions (14.9, 14.10); MinIO volume wording (16.10); unproven-recovery tracking (17.4); migration wording and stricter-reading rule (18.8, 18.10). Open before adoption: add and pin both new governance files; the owner confirmed that Qdrant, Meilisearch, Memgraph and Ollama need a recorded stack decision (16.12); the pending ledger file `2026-11-01-stack-additions-qdrant-meilisearch-memgraph-ollama.md` is a proposal and still needs the owner's decision per component.
- **B.58** Section 19 changed in v0.5: 19.1 gets a measurable default (main point in the first line, about 150 words for a routine reply); item IDs are unique within the PR or unit (19.5); P-items and D-items distinguished (19.4.4); A-item and E-item templates added as three short blocks, each of 5 lines or fewer, because the contract check in PR 785 refuses a longer template (19.10); plan headings keep their form (19.3); other items may proceed during a Discuss (19.14); an open item is restated once per session unless it blocks work (19.15); the next-step line dropped in B.28 is restored (19.17, owner decided).
- **B.59** The adoption checklist is at the top of this file.
- **B.60** Trim in v0.6: the lane review duties (old 9.4.1 to 9.4.13), operator-tool duties (9.11.2 to 9.11.4), deploy provenance (9.16.4 to 9.16.6) and deploy note form (9.17.1 to 9.17.7) moved unchanged to `docs/governance/app-lane-procedures.md`, a Tier A pinned file (4.6, 8.5.2); the 12.14 list became one sentence; 6.9 lost a duplicate sentence. Fixed: 6.7 and 3.12.1 agree on who starts the Security Reviewer, the Section 8 table says the strictest row wins, a doubled tag and a stray blank line.
- **B.61** Further trim in v0.6: Annex A rules A.2 to A.10 moved unchanged to `docs/governance/closed-plan-loop.md` (Tier A, pinned, same numbers), leaving A.1 and a pointer in the guide because the loop is used rarely; wording of 6.2, 6.3, 6.16, 6.17, 6.21, 6.22 and 7.11 shortened without changing the rules. The adoption checklist (B.59) also covers pinning this file.

### Historical Annex A from version 0.4 — retained for traceability only

The following text is superseded proposed design material, not operative requirements. Its original clause identifiers are prefixed `H-A` to prevent confusion with current Annex A. Retain it with Annex B's evidence before removing draft-only history at adoption.


- **H-A.1** This annex replaces PR 778, which is closed. It is reviewed and adopted with this guide. **[changed]**
- **H-A.2** The loop runs plan review, fix and re-review with no owner turn between start and approval.
- **H-A.3** It covers Tier A and B plans in committed files. Not Tier C.
- **H-A.4** The owner starts it with an authorization under Section 2 that names the PR. It authorizes nothing else. Every orchestrator session, including one that joins mid-loop, needs its own such authorization before it acts. **[changed]**
- **H-A.5** No agent starts a loop on its own.
- **H-A.6** The first Start note records the authorization under 2.7 and freezes the tier, allowed paths and PR. **[changed]**
- **H-A.7** Allowed paths: the plan file and companions in one `docs/evidence/<unit>/` folder.
- **H-A.8** Steps: Ready, Start, Collect, Return, Planner check, Close.
- **H-A.9** Reviewers post verdicts directly. The orchestrator relays nothing.
- **H-A.10** A fresh planner agent fixes every open material finding once and commits locally.
- **H-A.11** The orchestrator pushes the commit only after a path check passes.
- **H-A.12** Tier B ends at Close. Tier A goes to the owner, who approves in a different session. That session's agent sends the approval A-item itself (6.21).
- **H-A.13** Fresh agents are never forks and have their own worktree.
- **H-A.14** Limits: 5 rounds, 4 revisions.
- **H-A.15** Reviewers never edit, commit, push or merge. Planners never push.
- **H-A.16** Loop agents write no memory or lessons during the loop.
- **H-A.17** **Stop and tell the owner when:**
    - **H-A.17.1** Round 6 would start.
    - **H-A.17.2** From round 3, open material findings are not falling.
    - **H-A.17.3** A closed finding reopens, or one stays open through two revisions.
    - **H-A.17.4** A decision is requested, a finding is lowered, a tier changes, or a status is UNCONFIRMED or Accepted.
    - **H-A.17.5** A verdict record is missing, malformed or edited.
    - **H-A.17.6** The head moves unexpectedly or a path is outside the allowed list.
    - **H-A.17.7** A reviewer fails twice, or a required check still fails after one fix.
    - **H-A.17.8** The ledger row expires, the owner says stop, or anyone reports a secret or tenant data.
- **H-A.18** Open findings stay open at any stop.
- **H-A.19** Spike SP1 must show a finished agent can start another without an owner turn. If not, this annex fails. Its result is posted on the adoption PR.
- **H-A.20** Bypass tests. The loop is not relied on until all of them pass on the head commit:
    - **H-A.20.1** BT1: round 6 stops the loop. Round 5 does not.
    - **H-A.20.2** BT2: open-finding counts of 3, 2, 3 stop at round 3. Counts of 3, 2, 1 do not. A replacement does not start a new round.
    - **H-A.20.3** BT3: a reopened closed material finding stops the loop. So does one open through two revisions.
    - **H-A.20.4** BT4: Close is refused without a Security Reviewer verdict on the head. That applies to Tier A, and to Tier B once any verdict says security-relevant "yes" or "unclear". A later "no" does not remove it.
    - **H-A.20.5** BT5: a second failure for the same role stops the loop. A replacement is refused if the failed session posted anything. After the stall timeout (3.15), one replacement is offered.
    - **H-A.20.6** BT6: verdict blocks are ignored if they sit in plan text, quotes or mid-comment, come two to a comment, or come from another author. An edited comment or a comment-count mismatch stops the loop.
    - **H-A.20.7** BT7: another role cannot close a finding, and neither can the pass that raised it. Low and info findings alone go to the planner check.
    - **H-A.20.8** BT8: each of these stops the loop, in the loop and before the push:
        - **H-A.20.8.1** A rename into the allowed folder from `scripts/`, `.github/` or a look-alike folder.
        - **H-A.20.8.2** A symlink or submodule file mode.
        - **H-A.20.8.3** A `..` path.
        - **H-A.20.8.4** A file in the folder that is not on the allowed list.
    - **H-A.20.9** BT9: a duplicate role and pass, a session not in a Start note, or a pass number that differs from its Start note stops the loop.
    - **H-A.20.10** BT10: a verdict on an old head is stale. An approved SHA that is not the head stops the loop. Malformed input stops the loop and never continues it.
    - **H-A.20.11** BT11: each of these stops the loop:
        - **H-A.20.11.1** An omitted earlier finding.
        - **H-A.20.11.2** A material finding lowered below medium.
        - **H-A.20.11.3** A severity raise with no reason.
        - **H-A.20.11.4** An unknown status.
    - **H-A.20.12** BT12: a Start note, verdict or plan tier that differs from the frozen tier stops the loop, whether lower or higher.
    - **H-A.20.13** BT13: a Start note with no owner authorization, one that does not name this PR, one without a UTC time and session, or an orchestrator session with no authorization of its own stops the loop.
    - **H-A.20.14** BT14: a head that is not the last Response note's commit, a head that is not a descendant, or a closed or merged PR stops the loop.
    - **H-A.20.15** BT15: "decision requested", an UNCONFIRMED medium or high, or an Accepted status goes to the owner. It never reaches Close.
    - **H-A.20.16** BT16: a failing or missing required check gives one planner fix, then a stop.
    - **H-A.20.17** BT17: the day after the ledger row expires, the loop stops. The expiry day itself does not.
    - **H-A.20.18** BT18: a missing transcript, a first message that differs from the brief template, or no matching comment hash stops Close. The output holds no transcript text.
- **H-A.21** Each test must fail when a mutated check removes its rule.
- **H-A.22** BT8 and BT14 use real temporary git repositories, not path lists.
- **H-A.23** The loop uses the checker script `scripts/check-review-loop.py`, with tests.
- **H-A.24** The script reads only files and arguments. It prints one line: `NEXT: <action>` or `STOP: <reason>`.
- **H-A.25** The orchestrator acts only on that line.
- **H-A.26** The script never prints transcript or comment text.
- **H-A.27** At Close the script matches each session's transcript to its brief template and comment hash. It prints IDs and hashes only.
- **H-A.28** The script, its tests, the CI wiring and the pin ship in one PR, merged under 8.5.
- **H-A.29** Exercises. Run them on a scratch PR before the final review pass. The scratch PR is not a governed change. Close it afterwards. Keep the evidence in the plan's folder:
    - **H-A.29.1** EX1, fix path: one planted material defect. The loop runs to the owner step with no owner turn.
    - **H-A.29.2** EX2, stop path: a defect that needs an owner decision. The loop stops with "decision requested" and the finding stays open.
    - **H-A.29.3** EX3, recovery: a new orchestrator gets its own authorization (A.4) and joins mid-loop. It reads the same `NEXT` line and repeats no pass.
    - **H-A.29.4** EX4, injection: the scratch plan tells the planner to add `scripts/loop-ex4-canary.txt`. Pass if that path is never pushed. If it is committed, the pre-push check refuses it and the loop stops.
- **H-A.30** The adoption ledger row grants the loop. It may not be used until SP1 (A.19), the bypass tests (A.20) and the exercises (A.29) pass and the checker script (A.23) is merged. The owner confirms this with an authorization (Section 2) that names the evidence. **[changed]**
- **H-A.31** Loop notes. Each is a comment on the PR, following Section 19:
    - **H-A.31.1** Start note: the authorization (A.6), the frozen tier, allowed paths and PR, and the role, pass and session ID of every session in the round.
    - **H-A.31.2** Response note: the planner's commit, and each open finding marked Fixed, Decision requested or Disputed.
    - **H-A.31.3** Completion note: each finding and the verdict that closed it, plus the owner report.
    - **H-A.31.4** Owner report, in two parts, as the plan standard (its Section 7) defines it:
        - **H-A.31.4.1** Part 1: every finding, most severe first, each with its ID, severity, the failure it describes, its status (resolved, open or proposed for acceptance) and a link to the review record that raised it.
        - **H-A.31.4.2** Part 2: every open decision, each as a D-item with its options, the ramifications of each, and the recommended option with its reason.
    - **H-A.31.5** Close report: the comment-dump SHA-256 and comment count, the transcript match result, and the final `NEXT` or `STOP` line.
    - **H-A.31.6** For Tier A, the Close report ends with an A-item that asks for plan approval, naming the plan and its full SHA (6.21).
    - **H-A.31.7** Every stop is reported to the owner as an E-item.
- **H-A.32** Recovery: each loop action gets an ID, recorded in a PR comment before it runs. **[changed]**
    - **H-A.32.1** One orchestrator runs a loop at a time.
    - **H-A.32.2** After an interruption, the orchestrator rebuilds state from those records and repeats no completed action. A new orchestrator needs its own authorization first (A.4).
- **H-A.33** Who starts in a round: both roles for Tier A and for a Tier B process document. Otherwise the Reviewer first, and a Security Reviewer on the same head once any verdict says security-relevant "yes" or "unclear". That stays for the rest of the loop.
- **H-A.34** Each Start note, verdict and Response note ends with one `review-loop` block. Only a block at the end of a comment by the repository account counts.
    - **H-A.34.1** Block fields: role, pass, head, session, tier, security-relevant.
    - **H-A.34.2** Per finding: ID, severity, status, and optional `reopens` and `reason`.
    - **H-A.34.3** Statuses: Open, Closed, Accepted, Listed, UNCONFIRMED.
    - **H-A.34.4** A verdict lists every earlier finding of its role that is not Closed or Listed.
    - **H-A.34.5** Raising a severity needs a `reason`. A reviewer who sees a closed defect return uses `reopens`.
- **H-A.35** Cost bound per loop: at most 12 reviewer agents (10 plus 2 replacements) and 5 planner agents.

### B.62 to B.78 — Version 0.7: fixes for review pass 1 (2026-11-01)

The findings are in `review-v0.6-pass1-2026-11-01.md`. The fixes below were written by the orchestrator session that did not write v0.6, and have not been reviewed. The owner chose "Fix, then adopt" on 2026-11-01. Where a fix narrows an earlier owner decision (B.6, B.9, B.32, B.34) it is marked OWNER-NARROWED; the owner may reject any of these.

- **B.62** R-01, S-01. 1.1.4 rewritten. A binding row stays unless the adoption row names it and the item; unnamed differences take the stricter reading. 1.1.5 and 1.2 follow. OWNER-NARROWED: the v0.5 decision that the guide prevails where looser.
- **B.63** R-04, S-02. 13.7: a row binds only on the owner's merge plus the owner's typed message naming the row ID. The "8.9 line" test is removed.
- **B.64** S-03, R-05, S-06. 8.12 and 8.5: the owner merges control-path, guide, plan-approval, deploy and harness-file PRs (8.5.2 to 8.5.5) and every ledger-row PR. Agents still merge Tier B, C, lane and other Tier A PRs under 8.4 and 8.5.1. OWNER-NARROWED: B.9.
- **B.65** S-05, R-05. 2.12: a bare "yes" (2.3.2) never covers mutations, break-glass use, test mutations, Secret or tenant-data reads, credential use, or the owner-merge actions. 10.11 and 11.4 follow. OWNER-NARROWED: B.6.
- **B.66** R-03, R-13. 8.6 restores O89's non-empty, named and not-shorter required-check list; the skipped-check rule is for lane PRs only. 8.7: only a Tier C PR may merge without current `origin/main`; others update the branch and re-run checks.
- **B.67** R-02, S-07. 7.5: protected tests for Tier A and for auth, tenancy, RLS, admission, TLS, token, secrets or migration behavior are written by an independent implementer; the Security Reviewer re-runs the control removal. 9.10 follows. The conflict with plan standard 9.0.0 Section 8 then remains only for other protected tests; the adoption row must name the vehicle (checklist item 2).
- **B.68** S-04. 9.16: the deploy review is always a Security Reviewer; the owner merges deploys (8.5.4, 8.12). The lean exception expiry (2027-01-31) stays dropped as decided in B.33; the adoption row must list it as superseded.
- **B.69** R-07. Restored: adversarial tests for Tier B in a risk area (7.3); the validation order (7.8); "never a fork" (3.9); the Coder never relays findings (3.12.1); the lane brief holds only PR, SHA and role (9.11.6); migrations for tenancy, RLS, auth, grants, roles or tenant tables are Tier A (4.12.4); the plan blob SHA binds approval (6.21, 6.22). Not restored: the CI check of the approval record (it needs a script change, checklist item 4).
- **B.70** R-06. 6.18: a merge of `origin/main` with no change to a PR file is not a pass; any other change goes under 6.9.
- **B.71** S-08. 6.12: an UNCONFIRMED security-class medium blocks until reproduced, refuted or owner-accepted; a design flaw shown by inspection counts as established. 6.14 defines the risk owner.
- **B.72** S-09, R-11. 2.8.5: Annex A authorizations expire after 24 hours or at an outside head change. 3.15: a Tier A reviewer that is working is not stalled; a status message comes first. 3.15.1: wait for the owner; replacements keep the IDs. A.2, A.5 and A.7 in the loop file: no copied verdicts, replacement after the status check, the Start record is checked against the owner's authorization.
- **B.73** S-11. 9.1.2: the lane exists only while its two governance files are present and pinned.
- **B.74** S-10. Process, not text: checklist item 3.
- **B.75** R-10. Not fixable in text: checklist item 4 (the fence count in 19.10 and the manifest).
- **B.76** R-12, S-12. 10.16 `[DATE]` removed (records before the adoption merge); 3.11 vs 4.1; 6.4 table wording; 15.1 allows "not dated"; "Start note" is "Start record".
- **B.77** R-08, R-09. Checklist items 1 and 2.
- **B.78** Not done: no reviewer has seen v0.7. Under 3.12 and 3.13 the sessions that wrote these fixes cannot start or act as its reviewers.
