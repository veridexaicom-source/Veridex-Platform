# Agent Contract Consolidation Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `COMPLETE` (2026-10-17): AC-1 closure verdict `PASS` in `closure-record-2026-10-14.md` (#628), ledger rows O62 and O63; decided by the owner in ledger row O64 (merged `f87329fd`, #653), which quotes the owner's message of 2026-10-17; recorded in this file by revision 0.9.4, which the owner approved in ledger row O65 (merged `2b13898e`, #654), and carried by revision 0.9.5, which the owner approved in ledger row O67 (merged `9e5bce5e`, #657), and by revision 0.9.6 (DRAFT, not approved by a ledger row) |
| Plan ID | `AGENT-CONTRACT-PLAN` |
| Plan revision | `0.9.6` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE` on `origin/main`, #600/#601, ledger O47); re-checked in Phase AC-1 §2 |
| Profile | `Full` |
| Owner | Platform Engineering |
| Approver | Repository owner; revision `0.7.3` was approved on 2026-10-12 (owner's chat message "confirm all as written", recorded by ledger row O49); revision `0.8.2` approved on 2026-10-12 (owner's chat message "confirm OD-3, OD-9 and OD-11 as written in 0.8.2"; that message names no ledger row); the plan provided that a ledger row added with D7 would record these decisions, and that row is O50, on `main`, which records them as revised through revision 0.8.5; they are in force for the contract from the D7 merge `cc09f9f7`; revision `0.8.5` approved on 2026-10-12 (the owner's own chat message "I approve plan 0.8.5 as merged at 55f57eda", given after the Tier 2 and security re-reviews recorded in the evidence manifest); this approval supersedes the 0.8.2 approval for OD-3 rule (3), OD-11 and LF-19, and the revised answers take effect as decisions only when the D7 row records them, citing section 8.1 at the approved commit, and are in force for the contract only from the D7 merge; revision `0.8.6` (the D6 check 4 plan identifier and the D6 review hardening, no change to the contract text) approved on 2026-10-13 (owner's chat message "I approve AC-1 plan revision 0.8.6 as in PR #612"), to be recorded by a superseding ledger row; the approved text is the PR #612 head `27d58b74` plus this record of the approval, and the rules of 0.8.6 are in force for the contract-integrity check only from the merge of that ledger row; revision `0.8.7` approved on 2026-10-13 (owner's chat message "I approve AC-1 plan revision 0.8.7 at reviewed head 2f64b939."; the same message left the line 306 exception choice and the 2026-10-19 residual choice as unfilled template text, which this record treats as not decided, so EG3 stays `PENDING` and no section 15 residual is authorized), to be recorded by a superseding ledger row; the approved text is the reviewed head `2f64b939` plus this record of the approval; revision `0.8.8` approved on 2026-10-14 (owner's chat message "I approve AC-1 plan revision 0.8.8 at reviewed head c12f9204."; the same message added that the owner "also answer 306 in another chat", which the repository cannot see and which this record does not treat as a decision; the line 306 exception is already approved by ledger row O55, and the open question about who reviewed the closure candidate is not answered by this message); the owner approved the 0.8.8 text and ledger row O57, which is on `main`, records that approval (O57 does not authorize any section 15 residual); the approved text is the reviewed head `c12f9204` plus this record of the approval (the 0.8.6 and 0.8.7 approvals "to be recorded by a superseding ledger row" are recorded by O51 and O54); revision `0.8.9` approved on 2026-10-14 (owner's chat message "I approve plan AGENT-CONTRACT-PLAN revision 0.8.9 at the exact reviewed plan head 8844ecb314afba7adb0808ffac5f07dbcf19393e, accepting the disclosed non-material findings."); the approved text is that reviewed head plus this record of the approval (Status, both Approver cells and one history sentence; no review covers that record); the approval is recorded by ledger row O58 (merged `48b9efd5`, #631); the owner's separate message of the same day that authorizes section 15 row 36 is recorded by ledger row O59 (merged `a48f7f2c`, #632), together with the authorization of section 15 rows 1 to 35; revision `0.9.0` (2026-10-15) was merged as a DRAFT (#637, `55f69d22`) and is not approved; revision `0.9.1` (2026-10-15) was merged as a DRAFT (#638, `324982e3`) and was approved by the owner on the owner's second typed message of 2026-10-15, with the closure phase of row 37 decided by the third, both relayed to the Builder and quoted in ledger row O60 (merged `354ff39e`, #639; the first, Builder-drafted message decides nothing); the plan file's own Status stayed `DRAFT` until a revision updates it; revision `0.9.2` (2026-10-15) was merged as a DRAFT (#642, `2eca1973`) and was approved by the owner's controlling typed message of 2026-10-15 (relayed to the Builder, quoted in ledger row O61), "in agent-contrct-plan revision 0.9.2 the commit 8a08e61d I hace read the commit and approve and authorize the work to be done", at `main` commit `8a08e61d5158ac3d58f0436f416d827e9f751236` (plan blob `1d88227ce4a4dbb320cc5dd5ecce99391975ce1f`), recorded by ledger row O61 (merged `1c126637`, #645); revision `0.9.3` (2026-10-16) was merged as a DRAFT (#649, `3858c399`; bookkeeping only) and the owner has not approved it in a ledger row; revision `0.9.4` (2026-10-17) was merged as a DRAFT (#652, `22a48750`) and was approved by the owner in ledger row O65 (merged `2b13898e`, #654), which quotes the owner's message of 2026-10-17 in the owner's own words (relayed to the Builder; `UNKNOWN` to a repository reader beyond the relay), "revision 0.9.4 I approve this plan,", and records that the approved commit `22a487508e52926082e2270b5d20227e949a2733` is the Builder's reading and that the merged text includes a commit that no independent review covered before the owner's message (the review of the O65 row later inspected its plan changes and found them accurate); before that approval it was bookkeeping only and independently reviewed in two rounds (`plan094-review-1-2026-10-17.md`, `plan094-review-2-2026-10-17.md`), and the commit that records round 2 is not independently reviewed; its Status cells read `COMPLETE` because the owner decided so in ledger row O64 (merged `f87329fd`, #653), which quotes the owner's message of 2026-10-17 in the owner's own words (relayed to the Builder; `UNKNOWN` to a repository reader beyond the relay), "i have reviewed and AGENT-CONTRACT-PLAN is COMPLETE set plan to complete document and verify"; O64 records that the Builder reads "plan" as covering both Document Control tables and that the owner's earlier confirmation, which repeated the Builder's example, decides nothing; `COMPLETE` is a state the standard lists without defining it and the repository uses for plans closed with a `PASS`, for example the VR-1 and T1a plans; O64 did not approve revision 0.9.4 (O65 did); revision `0.9.5` (2026-10-17) was merged as a DRAFT (#656, `936fc644`) and was approved by the owner in ledger row O67 (merged `9e5bce5e`, #657), which quotes the owner's message of 2026-10-17 "I approve 0.9.5 and I authorize and approve all other issues to fix to close off AC1" (relayed to the Builder; `UNKNOWN` to a repository reader beyond the relay); O67 records the approved commit `936fc644d1db40924920a810b9318e65ac92ae42` as the Builder's reading and treats the second clause of the message as an instruction, not a decision; before that approval it recorded O66 (merged `55668f9e`, #655), in which the owner closed section 15 rows 2 and 7 ("2 to 7 close"); revision `0.9.6` (2026-10-17) is a DRAFT revision: it records ledger row O68 (merged `09aa77b0`, #658), in which the owner approved the stop of the 0.9.3 reviews at five rounds, accepted the #647 required-status-check exception and decided to leave code-owner review OFF, and ledger row O69 (merged `3d1da439`, #659), in which the owner accepted the risks of section 15 rows 3, 4, 6 and 8 without the SC-1 build, included row 5, and the Builder reads that as retiring plan SC-1, and, per O69 item (2), as closing rows 3, 4, 5, 6 and 8 (the message itself never uses the word "close"; that reading is the Builder's) (quoting the owner's message "I approve and authorize  and accept SC-1, rows 3, 4, 6 and 8, risks without the SC-1 build row 5 is included  merge 658", relayed to the Builder; `UNKNOWN` to a repository reader beyond the relay). Revision 0.9.6 is not approved by a ledger row, and the commit that adds the section 16 row for its review records, once made, is not independently reviewed |
| Created | 2026-10-11 |
| Last revised | 2026-10-17 |
| Target | Repository governance documents; no runtime target |
| Governing decisions | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (`O48`) |
| Parent plan/register | None. Overlaps `docs/governance/multi-agent-governance-plan.md` (see Phase AC-1 §2 and OD-8) |
| Supersedes | `.claude/CLAUDE.md` v1.5 as the operating contract (that file stays as an adapter) |

This plan merges the operating rules from `.claude/CLAUDE.md` v1.5 into the
root `AGENTS.md`, so that every agent tool reads one contract. It cuts routine
process for low-risk work and keeps every safety, GitOps, recovery, lifecycle
and evidence rule. It does not change the planning standard's maturity states,
lifecycle, review or closure rules.

Material claim labels (re-derived from `origin/main` 81ff5635 on 2026-10-12; the earlier labels came from 5f0eedd3):

- **VERIFIED:** root `AGENTS.md` has four sections on `main`: Plans and
  Phases, Agent Roles Are Tool-Neutral, Governing Decisions (ledger authority
  under O48, merged by #602), and Universal Build Phase.
- **VERIFIED:** root `CLAUDE.md` contains only `@AGENTS.md` and
  `@.claude/CLAUDE.md`.
- **VERIFIED:** `git grep -l "CLAUDE.md §"` on `origin/main` matches 61 files
  at the time of this revision. The Tier 2 review counted 84 (27 evidence, 57
  other) and 125 including "Section/section/Sec." forms. **The counts differ
  because the pattern and the base commit differ**, so D4 must record its exact
  command and base commit rather than reuse any number here. The review also
  found 15 ledger rows that cite `CLAUDE.md` (O5, O12, O13, O16, O18, O19, O22,
  O23, O35-O38, O40, O43, O44) and Python scripts that cite it
  (`scripts/lint-ksops-overlay.py:7`,
  `scripts/test-object-safeguards-admission.py:280`).
- **VERIFIED:** `scripts/check-build-phase-adapters.py:45` pins the SHA-256 of
  `AGENTS.md`; CI runs it with `--strict` (`ci.yml:223`); its test is
  `tests/test_build_phase_adapters.py`. Changing `AGENTS.md` or adding
  build-phase wording to `.claude/CLAUDE.md` fails it until the pin or rule is
  updated.
- **VERIFIED:** these adapter files exist on `main`:
  `.codex/skills/build-phase/SKILL.md`, `.codex/config.toml`,
  `.kilo/command/build-phase.md`, `.kilocode/workflows/build-phase.md`,
  `.kilocode/mcp.json`, `.claude/commands/build-phase.md`, and
  `agent-skills/commands/*.toml` (8 files). `.codex/config.toml` and
  `.kilocode/mcp.json` are MCP configuration, not instruction adapters. No
  Copilot or Cursor adapter exists on `main`.
- **VERIFIED:** the standard says it controls when it conflicts with an
  adapter, prompt or chat instruction; defines IIR's third property as
  **Repeatable**; and its independence tiers are 0 (same context), 1 (separate
  context, same model), 2 (different model), 3 (restricted runtime), 4 (human or
  external authority). `docs/build-workflow.md` closes work only through "a
  separate append-only closure record."
- **VERIFIED:** the latest ledger decision on `origin/main` at `81ff5635` is
  O48 (the repository-wide ledger rule, #602); O47 activated standard 3.0.0.
  This plan's D5 row therefore takes the next free ID on `main` at merge (O49
  at the time of writing), never an assumed number.
- **VERIFIED:** the ledger on `main` has no mention of Terraform. The
  2026-09-13 decision to drop Terraform is known only from private agent
  memory, so D5 needs a fresh owner confirmation.

Revision history:

- `0.1.0` initial draft.
- `0.2.0` responds to the Tier 2 review of 0.1.0 (`docs/evidence/agent-contract-ac-1/plan-review-2026-10-11.md`,
  verdict FAIL, findings F1-F20). Blocking and major findings F1-F12 are
  addressed in the body; minor findings F13-F20 are also addressed where cheap.
  Changes: authorization keeps "before proceeding" for authoring, merging and
  deploying, and credentialed or tenant-data reads (F1); citations are audited
  for meaning, not just pointers (F2); the "word for word" claim now matches
  its coverage (F3); the emergency authorizer is written, append-only and
  expiring (F4); the adapter checker pin is in scope (F5); precedence keeps
  descendant instruction files and repo policies, and adapter wording is
  consistent (F6); "minor conflict" is defined (F7); hardening applies to
  security-controlling paths, not only literal §12 triggers (F8); the ledger
  row merges before the contract (F9); risk tier is A with a security pass
  (F10); rollback is corrected (F11); overlap with the multi-agent governance
  plan is recorded (F12).
- `0.3.0` sets OD-2, OD-3, OD-6 and OD-8 to industry best-practice answers on the owner's instruction (2026-10-11, chat). They still take effect only when D5 records them. Also corrects the ledger-authority citation from `O17` to `O48` (to be recorded): `O17` on `origin/main` is the MinIO namespace decision (Tier 2 review of PR #602, `docs/evidence/agent-contract-ac-1/pr602-tier2-review-2026-10-11.md`, finding 1). Standard 3.0.0 is now `ACTIVE` on `main` (#600, #601): the passages this plan cites must be re-checked against it before D1.
- `0.4.0` rebases the plan onto `origin/main` `81ff5635` after #602 and #601. Changes: the
  Governing Decisions prerequisite is met (#602, ledger row O48), so D1 may not
  re-add it; standard 3.0.0 is `ACTIVE`, so the standard dependency is re-checked
  (§2); the citation audit (§8.8; it was §8.5 before this revision, and the Runtime, IIR and Loop Charter sections moved to 8.5, 8.6 and 8.7 to match the canonical scaffold) also covers `docs/plan-and-phase-standard.md`
  line 704, which cites `.claude/CLAUDE.md` Section 12 by name; D5 uses the next
  free ledger ID after O48 (O49 at the time of writing). No owner decision
  changed. Status stays `DRAFT`; the plan needs a Tier 2 re-review of 0.4.0 and
  the owner's approval.
- `0.5.0` responds to the Tier 2 plan review of 0.4.0
  (`docs/evidence/agent-contract-ac-1/plan-review-2-2026-10-12.md`, FAIL: B1-B5,
  M1-M11 and seven low findings). Changes: every textual delta now has its own
  listed-fix row, with the exact wording frozen before D1 (B1); section 12 is
  marked Revised and credentialed and tenant-data reads are defined (B2, OD-9);
  D5 cites the frozen plan text instead of summarising it, takes effect at the D1
  merge, and is Tier A with an independent review (B3, M11); emergency
  authorization must be recorded outside an agent's write path, with a fail-closed
  interim rule, and the signature check is deferred to its own plan SC-1 (B4,
  OD-3, OD-10); a persistent contract-integrity check, D6 with EG5, is added
  with mutation tests, and its limit is stated (B5); stale facts corrected
  (M1, M2); OD-2 and OD-6 tightened and aligned with the standard's tiers (M3,
  M4, M7); the nine-part reply structure and the validation stages follow the
  same scope (M5, M6); Terraform ownership, the user/owner term, and the overlap
  with AL-1 and the governance plan are resolved or made explicit (M8-M10); the
  low findings are fixed. OD-9 and OD-10 are new and, like the revised ODs, take
  effect only when D5 records them. Status stays `DRAFT`.
- `0.6.0` responds to the Tier 2 plan review of 0.5.0
  (`docs/evidence/agent-contract-ac-1/plan-review-3-2026-10-12.md`, FAIL, Fable
  5.1: B-1, M-1 to M-8, L-1 to L-9). Changes: D6 now hashes every section and has
  one authoritative mutation list that includes the append-to-a-revised-section
  attack, a named manifest location and complete CI wiring, and ships as its own
  PR after D1 (B-1, M-2, M-7); "emergency mutation" is defined, the owner-performs
  interim rule is made consistent, and owner-authorized test mutations are a
  separate named class (OD-3, owner choice "option A", 2026-10-12) (M-1); the
  section 12 definitions are scoped (M-3); the user/owner term is fixed by one
  glossary line (M-4); `lf-wording.md` has a format, a review step and a revision
  path, and D5 cites a plan commit plus an extracted section hash (M-5); the AL-1
  landing and rollback interactions are closed (M-6); the D5 control chain is
  objective and the ledger-outranks-contract hole is a named residual (M-8); the
  lows are fixed. Status stays `DRAFT`.
- `0.7.0` responds to the Tier 2 plan review of 0.6.0
  (`docs/evidence/agent-contract-ac-1/plan-review-4-2026-10-12.md`, REQUEST
  CHANGES, Fable 5.1: 0 blocking, N-1 to N-3, N-5 to N-7, N-9 to N-11 material).
  Because the emergency-authorizer topic had been through four review rounds
  (review 4, N-19), OD-3 is **narrowed to the interim rule** and the signed-record
  control stays with plan SC-1; the test-mutation class carries a message-quality
  rule and a named residual (N-1 to N-4). The §4 and §8 text changes are listed
  fixes and the D6 required sentences include them (N-2). D6 hashes the header
  and the `.claude/CLAUDE.md` adapter, defines the split rule, quotes exact
  substrings, corrects its CODEOWNERS and classifier statements, and lists
  twelve mutations with the undetectable one named (N-5 to N-8, N-13, N-17). The
  section 12 mutation definition is stated as a clarification plus two additions
  (N-9); the standing-reads list is rewritten with a stop-on-discovery rule and
  break-glass reads routed to OD-3 (N-10); the post-D1 control chain and the
  main-commit and blob citation are in the plan text (N-11, N-18); rules (a) and
  (e) are reconciled and tested by a base-blob check (N-12); lows fixed.
  Status stays `DRAFT`.
- `0.7.1` responds to the Tier 2 plan review of 0.7.0
  (`docs/evidence/agent-contract-ac-1/plan-review-5-2026-10-12.md`, REQUEST
  CHANGES, Opus 5.5: 0 blocking, M-A, M-B material, L-1 to L-12). OD-9 now names
  the tenant namespaces and a platform allowlist explicitly and limits telemetry
  to allowlisted namespaces (M-A); OD-3 rule (2) requires reconciliation or
  revert by the expiry, names namespaces and resource kinds, and treats
  out-of-scope action or leftover drift as unauthorized drift (M-B); the stale
  residual row, template claim, push exemption, "yes" loophole, quoted LF-4
  wording, split rule, root `CLAUDE.md` coverage, stale cross-references, drafter
  evidence, approval sequencing, stop-on-discovery residual and section 8.9
  labels are fixed (L-1 to L-12). Status stays `DRAFT`.
- `0.7.2` responds to the Tier 2 plan review of 0.7.1
  (`docs/evidence/agent-contract-ac-1/plan-review-6-2026-10-12.md`, REQUEST
  CHANGES, Fable 5.1: 0 blocking, N-1 material, N-2 to N-11 low). OD-3 rule (2)
  now requires the owner's own interactive message and excludes relayed text
  (N-1), names an anchored 24-hour record, a drift check and an owner fallback,
  and notes host-scoped writes (N-6, N-8); OD-9 drops `monitoring` from the
  allowlist, allows `get`/`describe`/`events` of non-Secret objects in any
  namespace and keeps `logs` to the allowlist (N-2, N-3); mutations are named for
  D1 and D2, the other adapters are named as uncovered, and M11 covers both
  `CLAUDE.md` files (N-5, N-9); D4's edit list, the section 11 scenarios, two new
  residual rows, the status columns, the manifest labels and the check 4
  successor path are corrected (N-4, N-7, N-10, N-11). Status stays `DRAFT`.
- `0.7.3` responds to the Tier 2 plan review of 0.7.2
  (`docs/evidence/agent-contract-ac-1/plan-review-7-2026-10-12.md`, REQUEST
  CHANGES, Opus 5.5: 0 blocking, R7-1 material, R7-2 to R7-4 low). The rule that
  only the owner's own interactive message authorizes anything is now a general
  definition in the LF-14 glossary line, a required D6 sentence and a section 11
  scenario, so it applies to OD-9, section 12, the section 9 Cilium restart and
  section 14, not only to OD-3 rule (2) (R7-1); the vm-readonly service-proxy
  query is named as the one standing proxy read (R7-2); the tenant-data scope
  sentence says it applies to rows, objects and logs (R7-3); the independence row
  is current (R7-4). Status stays `DRAFT`.
- `0.8.0` responds to the review findings recorded after the D1 to D4 merge (#606,
  merge `b6aff91d`): Tier 2 finding F3 and security-specialist findings P1 to P3
  (`docs/evidence/agent-contract-ac-1/d1-tier2-review-2-2026-10-12.md`,
  `d1-security-review-1-2026-10-12.md`). It revises OD-3 rules (3) and (5) (an
  outage action is an emergency mutation whatever it is called; the break-glass
  rule (5) applies to agents only), adds to OD-9 that a push or pull request that
  starts a workflow run using a repository secret, writing to a shared system or
  running workflow code changed by the push is a mutation and a credential use,
  adds OD-11 (a ledger row binds the contract only when the owner recorded or
  confirmed it; CODEOWNERS covers the ledger and the frozen wording files),
  updates Invariant 3 and the section 8.3 precedence row, adds deliverable D7 with
  Exit Gate EG6 (the wording file `lf-wording-2.md`, the `AGENTS.md` amendment, the
  superseding ledger row and the CODEOWNERS paths), makes D6 depend on D7, and adds
  one residual row. Nothing already merged changes: until D7 merges, ledger row O49
  and the merged `AGENTS.md` control. Status is `DRAFT`; the revised ODs need a
  Tier 2 plan review and the owner's fresh confirmation.
- `0.8.1` responds to the Tier 2 plan review of 0.8.0
  (`docs/evidence/agent-contract-ac-1/plan-review-9-2026-10-12.md`, REQUEST CHANGES,
  Opus 5.5: 0 blocking, M1 to M6 material, low findings). OD-9's workflow clause is
  now a test an agent can run before pushing (the branch differs from `origin/main`
  in any file under `.github/` or any file a workflow step runs, or a triggered
  workflow uses a secret other than `GITHUB_TOKEN` or a write permission; any event
  an agent causes counts) and says which writes do not count (M1, M2); OD-3 rule (5)
  separates the owner's non-emergency break-glass use (record fields within 24 hours)
  from an emergency mutation (M3); OD-3 rule (3) defines an open risk (M4); OD-11
  puts an owner-confirmation field on new ledger rows, keeps existing rows, and says
  CODEOWNERS adds nothing on a single account (M5); D7 is threaded through sections
  3.1, 4, 7, 8.1, 8.6, 8.7, 14 and 15 and the evidence manifest, and D6's check 4
  requires both wording-file hashes (M6); stale text is corrected. Status stays
  `DRAFT`.
- `0.8.2` responds to the Tier 2 re-review of 0.8.1 (REQUEST CHANGES, Opus 5.5:
  0 blocking, R1 and R2 material, three low; recorded in
  `docs/evidence/agent-contract-ac-1/plan-review-9-2026-10-12.md`). OD-9's test is
  narrowed so that ordinary code pushes do not need authorization: test (a) covers
  files under `.github/`, test (b) covers only a job that can run for the event and
  holds a secret other than `GITHUB_TOKEN` or a write permission, and only when the
  branch changes a file that job runs (R1). OD-3's "closure entry" is defined as a
  completed `## Closeout` section with a date and an outcome, applies to incident
  records dated after the D7 merge, and the D7 review lists which earlier records
  are open (R2). One owner message may cover all pushes to a named branch until a
  stated expiry of at most 24 hours; EG6 cites the approved revision; one residual
  row records that OD-11 trusts a quoted message. Status stays `DRAFT`.
- `0.8.3` responds to the two independent reviews of D7 (PR #608 head `9c95c335`;
  `docs/evidence/agent-contract-ac-1/d7-tier2-review-1-2026-10-12.md`, APPROVE with
  F1 material, and `d7-security-review-1-2026-10-12.md`, REQUEST CHANGES with M1 and
  M2 material). OD-3 rule (3): a `## Closeout` closes an open risk only when the owner
  confirmed it, "lacks a date and an outcome" becomes "lacks a date or lacks an
  outcome", and the date test includes the D7 merge date (M1, F2). OD-11: a row binds
  only when merged to `main` under a new appended ID, changing no earlier row, and
  quoting the owner's confirmation of that decision (M2). New LF-19 qualifies item 2
  of the precedence list so it ranks only ledger decisions that bind the contract
  (F1). D7's frozen wording file is now `lf-wording-3.md`; `lf-wording-2.md` was
  never merged. Residual rows are added for findings L1, L3, L5, F3, F4 and F7.
  Status is `DRAFT`; D7 (PR #608) is not merged and must be rebuilt on this revision.
- `0.8.4` responds to the independent reviews of 0.8.3 at `70033b97`
  (`plan083-tier2-review-1-2026-10-12.md`, REQUEST CHANGES, N1 and N2 material; and
  `plan083-security-review-1-2026-10-12.md`, REQUEST CHANGES, S1 to S4 material),
  both in `docs/evidence/agent-contract-ac-1/`. Rule (3): the Closeout must quote
  the owner's message that names the record and its outcome, dated on or after
  the Closeout, and a bare assent never qualifies (S1, N3); "dated" is replaced by
  "added to `main` in or after the earliest `main` commit that contains this
  sentence" so a file name cannot backdate a record (S2, N2). OD-11: (b) means the
  adding commit edits no earlier row's text and a superseding row that names the
  prior ID qualifies (N1); a later edit to a row ends its standing; grandfathered
  rows keep their standing and bind the contract in the text they had at that
  commit (S3, N6); "last row" means the ledger's decision table (S7); a bare
  assent does not qualify clause (c); a row never replaces a per-session owner
  authorization under Sections 4, 8, 9, 12 or 16 (S4). LF-19 covers an ADR only when
  a binding decision records it (finding S5 of `plan083-security-review-1-2026-10-12.md`). Invariant 3 and the Section 8.3 row for
  Section 0 now use the same test as LF-19 (N5); EG6 requires the owner's
  closed/open marking of the 16 listed records (N4); the evidence manifest is
  corrected (N7); residual rows are added for the unchecked append-only ledger
  (S3), forged quotations and a row loosening OD-11 (S6). Finding L2 (the
  semicolon-list readability of the OD-9 hunk) is accepted as is. The wording file
  is now `lf-wording-4.md`; `lf-wording-3.md` was never merged. Status is `DRAFT`.
- `0.8.5` responds to the final-round reviews of 0.8.4 at `91a4201e`
  (`plan084-tier2-review-1-2026-10-12.md`, REQUEST CHANGES, one medium finding A1;
  `plan084-security-review-1-2026-10-12.md`, APPROVE, low findings only), both in
  `docs/evidence/agent-contract-ac-1/`. A1: the cut-off "earliest `main` commit that
  contains this sentence" named no file and moved when the sentence was reworded;
  it is now "the `main` commit that first added this rule to `AGENTS.md`" and a
  later rewording does not move it, in rule (3) and OD-11. Nothing else in the
  wording changes. The low findings (V1 to V7, A2 to A4) are recorded as residuals
  in section 15 per the owner's acceptance gate; stale text (A5) is corrected. The
  wording file is now `lf-wording-5.md`; `lf-wording-4.md` was never merged.
  Targeted re-reviews of the changed hunks at `79994eec` (`plan085-tier2-review-1-2026-10-12.md`
  and `plan085-security-review-1-2026-10-12.md`) both APPROVE with low findings only; the
  findings (B1, L1, L2, L3) are recorded as residuals or an EG6 check and change no wording.
  Status is `DRAFT`.
- `0.8.6` (2026-10-13) corrects section 8.9 to match what D6 can verify and records
  the hardening its three independent review rounds added
  (`d6-tier2-review-1..3-2026-10-13.md` and `d6-security-review-1..3-2026-10-13.md`,
  all APPROVE WITH NON-MATERIAL FINDINGS on the D6 branch). Check 4 named
  `AGENT-CONTRACT-AC-1`, which is this phase's ID and appears in no ledger row
  (VERIFIED: 0 matches in `docs/evidence/gate-ledger.md` at `cc09f9f7`); rows O49
  and O50 name the plan ID `AGENT-CONTRACT-PLAN`, so check 4 now names that ID, as
  both D6 reviewers recommended. The manifest also pins ledger rows O49 and O50 and
  their wording-file digests, and the script pins each required sentence's section
  and text, so a manifest-only edit cannot drop, blank or move them. Hidden text is
  narrowed, not closed: HTML comments are rejected in `AGENTS.md` and a required
  sentence inside a closed column-0 backtick or tilde fence does not count (the
  residual row in section 15 lists the forms that still do). Trailing normalisation is limited to
  spaces and tabs, so an invisible trailing character is a change. No wording of
  `AGENTS.md`, the ODs or the lf-wording files changes. The owner approved this
  revision on 2026-10-13 (chat message "I approve AC-1 plan revision 0.8.6 as in PR #612"), and the only change made
  after the reviewed head `27d58b74` is this record of the approval (Status,
  both Approver cells and this sentence; section 8.1 is untouched). Status is
  `APPROVED`. It is recorded by a superseding ledger row (not yet appended);
  D6 does not merge before that row is on `main`.
- `0.8.7` (2026-10-13) is a bookkeeping revision. It changes no wording of `AGENTS.md`,
  the ODs, the lf-wording files or section 8; section 15 gains one proposed residual row
  (item (c)); nothing in section 15 is authorized by this revision. It (a) sets the section
  13 Result cells for EG1, EG2, EG4, EG5 and EG6 to `PASS` and holds EG3 at `PENDING`, from the
  Exit Gate results of the closure candidate
  `docs/evidence/agent-contract-ac-1/closure-record-candidate-2026-10-13.md` and the
  review record `closure-candidate-review-1-2026-10-13.md` (both merged in PR #619 as
  `58546546`); the candidate proposes EG3 as met, this revision does not, and the review's
  reviewer model and session are not recorded, so its independence is `UNKNOWN`; (b) replaces the EG1 and EG2 evidence path `review.md`, a file that was never
  created, and the shorthand evidence cells with the real `d1-*` record names and CI run IDs,
  and updates the stale section 16 rows from facts in the repository (three rows are `PARTIAL`: the
  closure candidate, which is not an accepted record, its review record, whose reviewer
  independence is `UNKNOWN`, and `citation-audit.md`, whose post-approval regeneration is not
  independently reviewed); (c) discloses finding F-1: the D1-D4 PR's final
  delta after the Tier 2 APPROVE at `ec3683a7` (merged as `b6aff91d`) left the citation at
  `temporal-worker-service-plan.md:306` unedited, so it is "annotated" and not "edited", and
  regenerated `citation-audit.md` and `d4-report.py`; the EG3 counts are 91 annotated, 10
  edited, 70 survive, not the 90/11/70 that review 2 approved, and no independent review
  covers that delta. The audit labels that citation "historical or immutable record", which is
  wrong for a `PROPOSED` plan. Restoring the edit is not a one-line change, because any edit to
  that plan makes the plan-template lint fail, so the gap is recorded as a proposed section 15
  residual; section 8.8 item 3 names that line and requires an edit in the same PR or an
  owner-approved exception in D4, so EG3 stays `PENDING` until the owner approves that residual
  by name in the ledger row that approves 0.8.7, and then only in a later plan revision that cites the owner's ledger row and is itself independently reviewed (the exception is the owner's to give; the
  reason for leaving the line unedited is stated in commit `64b7ec95` of PR #606); (d) records
  the D7 cut-off anchor `cc09f9f7` (D7 squash merge, 2026-10-13); the section 15 row that
  mentions it requires "the D7 review or a follow-up ledger row", which this plan revision is
  not, so a ledger row is still the owner's decision; (e) updates the section 7.6 maturity row
  to `Coded` (not `Verified`, because EG3 is `PENDING`) and "Closure Readiness". It does not issue a verdict or close the phase. The owner approved this revision on 2026-10-13 (chat message "I approve AC-1 plan revision 0.8.7 at
  reviewed head 2f64b939."; the same message left the line 306 exception and the 2026-10-19 residual
  choices unfilled, so they are not decided), and the only change made after the reviewed head
  `2f64b939` is this record of the approval (both Status cells, both Approver cells and this
  sentence; no review covers that change). Status is `APPROVED`. It is recorded by a superseding ledger row
  (not yet appended); the revision is not in force as a ledger decision until that row is on `main`.
- `0.8.8` (2026-10-14) is the revision that O55 allows to release EG3. It changes no wording of
  `AGENTS.md`, the ODs, the lf-wording files or section 8. It (a) sets EG3 to `PASS`, effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it: the owner
  approved the section 15 residual for `temporal-worker-service-plan.md:306` by name as the
  section 8.8 item 3 exception in ledger row O55 (2026-10-14), and the 0.8.8 Tier 2 and security
  reviewers each re-ran the D4 report at `b6aff91d` and got byte-identical output (the
  closure-candidate review reports the same, but its reviewer's independence is `UNKNOWN`); (b) sets section 7.6 to
  `Verified` (static), because all six gates are then `PASS`; this is not a closure verdict;
  (c) updates the section 15 review-independence expiry from 2026-10-19 to 2026-11-12, as
  ledger row O56 (2026-10-14) decided; (d) records the owner's message of 2026-10-14 ("draft 0.8.8 review done by tier 2 adversarial
  opus 5.5"), which followed the Builder's question who produced the closure-candidate review but
  can also be read as an instruction for reviewing 0.8.8; the review row therefore stays
  `PARTIAL` and the statement is `ASSUMED` (`closure-candidate-review-1-provenance-2026-10-14.md`); (e) corrects wording
  in the 0.8.7 text that three reviewers found inaccurate, without editing the 0.8.7 entry
  above: its "(not yet appended)" ledger row is O54; the approval-only change
  `27d58b74..0021fd90` added a history passage of three sentences that also made the D6 merge
  condition stricter (the 0.8.7 text says "one four-sentence history passage", which is also wrong); `carry-over-check.md` was not
  regenerated after the Tier 2 approval (only `citation-audit.md` and `d4-report.py` were); and
  a bare SHA in a section 16 tested-commit cell names a reviewed or tested head where a review
  record exists and otherwise the commit where the artifact landed on `main`; (f) updates
  "Closure Readiness". It does not issue a verdict, authorize any other section 15 residual
  or close the phase. The owner approved this revision on 2026-10-14 (chat message "I approve AC-1 plan revision 0.8.8 at reviewed head
  c12f9204."), after independent Tier 2 and security reviews of that head (both APPROVE WITH NON-MATERIAL FINDINGS;
  `plan088-tier2-review-3-2026-10-14.md`, `plan088-security-review-3-2026-10-14.md`), and the only change made after
  the reviewed head `c12f9204` is this record of the approval (both Status cells, both Approver cells and this
  sentence; no review covers that change). Status is `APPROVED`. It is recorded by a
  superseding ledger row (not yet appended); the revision is not in force as a ledger decision until that row is
  on `main`.
- `0.8.9` (2026-10-14) is a wording and evidence-reference revision aimed at EG3's open points; it
  changes no wording of `AGENTS.md`, the ODs, the lf-wording files or section 8, and no section 15
  row. It (a) rewrites the EG3 evidence cell: the ungrammatical wording and the duplicate citation of
  `plan088-tier2-review-1-2026-10-14.md` are gone, and the cell now lists the D4 report re-runs,
  the security passes, the line 306 correction and the check of the other `annotated` rows, and
  O57 (the owner approved the 0.8.8 text and O57 records that approval; O57 authorizes no section 15 residual); the closure-candidate review is listed with its independence not recorded as satisfied;
  (b) corrects the Tier 2 review row of section 16, whose Commands cell wrongly said that both Tier 2
  records re-ran the D4 report (only round 1 did) and whose limitation spoke of findings "closed in
  later heads" without naming the approving round; (c) corrects the reason given in the
  `citation-audit.md` row for the line 306 exception (section 8.8 item 3 names the line and it was
  not edited; the label is a second, separate problem); (d) adds section 16 rows for the 0.8.8
  approving reviews, for the fresh Opus review of the closure candidate and for the EG3 evidence
  notes and the correction file (the 0.8.8 entry names the approving reviews but not the later Opus review, the notes or the correction file); (e) records, without editing any merged
  evidence file, that the closure candidate's short-SHA statement was slightly wrong (a re-run of the
  D4 report with a short base SHA changes the label line of `carry-over-check.md` as well as that of
  `citation-audit.md`) and that its rollback table does not say that plain reverts delete 18
  retained evidence files; (f) rewrites the Closure Readiness block: it now says three section 16 rows are `PARTIAL`, and that the gate results and `Verified` (static) are in the text approved as revision 0.8.8, not approved by this draft; (g) corrects section 7.6 to distinguish the owner's approval of the 0.8.8 text, which ledger row O57 records, from approval of this draft; (h) corrects the parent Approver cell, which still said that 0.8.8 was "to be recorded" although ledger row O57, which records the owner's approval of the 0.8.8 text, is on `main`; (i) records on the notes and correction row what the body of pull request #626 says about its reviewers (subagents of the author's session, not the owner) and its pending re-check; (j) lists `plan088-security-review-1` as a D4 re-run whose record does not use the words "byte-identical", instead of among the byte-identical ones; (k) corrects the two section 16 rows (`citation-audit.md` and the review record of the closure candidate) that said every 0.8.8 reviewer reproduced the D4 report byte-identically, and now state what each record supports (`plan088-tier2-review-2` and `plan088-tier2-review-3` did not re-run it); (l) distinguishes, in section 7.6, the EG3 Result cell and Closure Readiness, the owner's approval of the 0.8.8 text, which ledger row O57 records (O57 states only that EG3 is `PASS` in the approved text, authorizes no section 15 residual and does not mention `Verified`) from the evidence for the `Verified` (static) wording, which is the EG1 to EG6 results and the independent reviews in section 16; (m) replaces the stale 0.8.2 clause of the parent Approver cell ("to be recorded by a superseding ledger row (D7)"): the D7 row is O50, on `main`; (n) names the validator gap `VG-1` (it was called S5 in the review records of 0.8.7 to 0.8.9, an identifier that also names an unrelated finding of the plan 0.8.3 security review, cited in the revision notes of the parent document control and in the OD-11 row of section 8.1); (o) adds it to section 15 as row 36 with the values from the owner's interactive messages of 2026-10-14 for that row only (owner: Repository owner; severity: Medium, although the security reviews rated instances of the gap Low or Info and none above Low (the ratings are listed in row 36; `plan088-security-review-1` F-7 rated an invisible-character variant, not the cited-ID variant itself); expiry: 2026-11-12) and the closure phase `AGENT-CONTRACT-AC-2`, a future phase to be registered and planned under the planning standard and limited to closing `VG-1` through referential-integrity checks for cited ledger-row IDs and evidence files (no existing phase covers it: D6 checks the `AGENTS.md` text and two pinned ledger rows and is merged, and plan SC-1 is the not yet registered signed-record plan; naming `AGENT-CONTRACT-AC-2` does not authorize its implementation or approve its future plan); row 36 is not authorized. Only the line 306 residual is authorized, by ledger row O55. O56 re-dates the review-independence residual to 2026-11-12 and does not authorize it. The owner approved the text of revision 0.8.8, which included 35 residual-risk rows, but that approval did not authorize those residuals. O57 records the text approval and expressly authorizes no section 15 residual. The values of row 36 and the review-cap exceptions (the cap of five iterations for this plan was increased to six and then to seven by the owner's interactive messages of 2026-10-14) come from those messages and are not binding ledger authorizations; (p) makes the other smaller accuracy corrections of the round-4 reviews: O57 records the owner's approval and does not itself approve; the 0.8.2 clause no longer implies that the owner's 0.8.2 message named O50; row 36 lists `lint-pr-governance.py` and states precisely where `O99` was used; the bare `S5` in the revision notes of the parent document control is disambiguated; the bare `S5` in the OD-11 row sits inside section 8.1, whose text is pinned by the SHA-256 that ledger rows O50, O51, O54 and O57 cite, so this revision does not edit it and records here that it also means finding S5 of the plan 0.8.3 security review. The Opus review report and the notes file named in (d) are in pull request #629, which must be merged first; the correction file `citation-audit-correction-2026-10-14.md` is on `main` through pull request #626. The 0.8.8 and 0.8.7 entries above describe their approvals as "to be recorded" or "(not yet appended)", and the 0.8.8 entry says its reviewers each re-ran the D4 report byte-identically; those rows are O57 (which records the owner's approval of the 0.8.8 text and authorizes no section 15 residual) and O54 on `main`, and the byte-identical claim is narrowed in (j) and (k). (q) in the round-7 corrections, replaces every summary of the current residual authorization with one statement ("Only the line 306 residual is authorized, by ledger row O55. O56 re-dates the review-independence residual to 2026-11-12 and does not authorize it."), removes the Closure Readiness wording that said neither O55 nor O56 authorizes a residual (O55 approves the line 306 residual by name), states the historical ratings of the validator gap conservatively, and says that the values of row 36 and the review-cap exceptions come from the owner's interactive messages and are not binding ledger authorizations. It does not set any gate result, issue a verdict, authorize a residual or close the phase. The owner approved this revision on 2026-10-14 (chat message "I approve plan AGENT-CONTRACT-PLAN revision 0.8.9 at the exact reviewed plan head 8844ecb314afba7adb0808ffac5f07dbcf19393e, accepting the disclosed non-material findings."), after independent Tier 2 and security reviews of that head (iteration 7: both APPROVE WITH NON-MATERIAL FINDINGS; `plan089-tier2-review-7-2026-10-14.md`, `plan089-security-review-7-2026-10-14.md`); the only change made after the reviewed head is this record of the approval (both Status cells, both Approver cells and this sentence) and the round-7 review records. Status is `APPROVED`. The approval is recorded by a superseding ledger row that is not yet appended; the revision is not in force as a ledger decision until that row is on `main`. Row 36 stays unauthorized in this plan text until a binding ledger row authorizes it.
- `0.9.0` (2026-10-15) is a DRAFT revision that corrects the evidence record after the reviews of 2026-10-15 and updates cells to match ledger row O59. It changes no wording of `AGENTS.md`, the ODs, the lf-wording files or section 8 (so the section 8.1 SHA-256 recorded by O50, O51, O54, O57 and O58 is unchanged), and it sets no gate result and issues no verdict. It: (a) updates the cells of section 15 row 28 (expiry 2026-11-12) and row 36 (`VG-1`) and the Closure Readiness residual bullet to match O59, which authorized section 15 rows 1 to 35 as written (row 28 with expiry 2026-11-12) and row 36 on the terms in O59; (b) adds section 15 row 37, a Low residual for the live v1.5 Section 4 and 12 citations that the reviews of 2026-10-15 found (`eg3-evidence-notes-2-2026-10-15.md` sections 1 and 3); row 37 is a proposal and is not authorized until a binding ledger row authorizes it; (c) adds the EG3 evidence of 2026-10-15 to the EG3 evidence cell and to section 16: the two reviews of the EG3 notes (the security review found the claim that line 306 is the only live reliance NOT CONFIRMED), PR #633 (`fd07d818`, which edited the three live Section 4 lines S-1) with its two reviews, `eg3-evidence-notes-2-2026-10-15.md` with its three review rounds, and the review records of O58 and O59; (d) re-rows the EG3 notes and correction file in section 16 (now independently reviewed; still `PARTIAL` because claims are withdrawn and the central claim is `NOT CONFIRMED`; it records that the correction file's re-label of line 306 to `meaning survives` is only about vocabulary and the reliance and O55 stand, finding S-4) and the O58 and O59 rows; (e) proposes to supersede the earlier review of the closure candidate (`closure-candidate-review-1-2026-10-13.md`, merged in #619) as required evidence: it stays in the repository as a record, is not relied on, and its independence is not recorded as satisfied; the row stays `PARTIAL` until the owner approves that change in the owner's own words, naming the row, and a binding ledger row that expressly supersedes O59 item (3)'s direction (that the row stay `PARTIAL` and that the fresh review does not turn it to `PASS`) records it; that change is the owner's decision, and the owner's message "I choose the path that closes Ac -1" of 2026-10-15 chose the path that does this but is not itself an approval of this text and no ledger row records it; (f) reports a conflict of evidence under `AGENTS.md` section 0 in Closure Readiness: the text approved as 0.8.8 and recorded by O57 sets EG3 `PASS` on the assertion "no live reliance on a weakened meaning left uncorrected", and the reviews of 2026-10-15 show that assertion was false when O57 was recorded (S-1) and is still false for S-2, S-3 and the other live rows listed in `eg3-evidence-notes-2-2026-10-15.md`. This draft changes no EG3 Result and does not decide what EG3 now is; that decision is the owner's, through the approval of a reviewed revision and a binding ledger row. Status is `DRAFT`: it needs independent Tier 2 and security reviews, the owner's approval in the owner's own words, and a ledger row that records it.
- `0.9.1` (2026-10-15) is a DRAFT revision that carries out the owner's two choices of 2026-10-15, given in the message "Decision 1 Option A, Decision 2 option A" (relayed to the Builder, `UNKNOWN` to a repository reader; it chose option A of each decision as the Builder had explained them; it is not an approval of this text and no ledger row records it). It changes no wording of `AGENTS.md`, the ODs, the lf-wording files or section 8 (so the section 8.1 SHA-256 recorded by O50, O51, O54, O57 and O58 is unchanged). It: (a) **narrows the EG3 assertion** (decision 2, option A): every citation of a revised section is classified, and every live reliance on a weakened meaning is corrected by an edit, covered by the owner-approved exception of ledger row O55 (`temporal-worker-service-plan.md:306` only) or listed in section 15 row 37 as a Low residual that a binding ledger row has authorized, with its controls, where the wording approved as 0.8.8 said "with no live reliance on a weakened meaning left uncorrected", which the reviews of 2026-10-15 showed false; the EG3 Result under the narrowed assertion is `PENDING` until the owner approves this revision, a binding ledger row authorizes section 15 row 37, and an independent security-specialist review records the run of the searches named in the Pass threshold; (b) keeps section 15 row 37 a proposal and proposes the values 2026-12-31 and a reviewed citation-cleanup revision of each affected document, because the narrowed EG3 depends on the row and the date of 0.9.0 (2026-11-12) did not fit "edit each document when it is next revised"; the owner decides all four values of the row in the owner's own words; (c) proposes to supersede the #619 review (`closure-candidate-review-1-2026-10-13.md`) as required evidence (decision 1, option A) and, as a separate Builder proposal that the owner did not choose in that message, the EG3 notes and correction file of 2026-10-14 as required evidence, because the narrowed EG3 relies on `eg3-evidence-notes-2-2026-10-15.md`; both rows keep the Result `PARTIAL` as records; the #619 row is superseded only after the owner approves this revision in the owner's own words, naming that row, and a binding ledger row that expressly supersedes O59 item (3) and O59 item (5) as to that row records it; the EG3 notes row is superseded only after the owner decides this separate proposal in the owner's own words, naming that row, and a binding ledger row that expressly supersedes O59 items (5) and (6) as to that row records it; (d) records the round-1 and round-2 review records of revision 0.9.0 (`plan090-*`, added by the pull request that carries this revision) in section 16, and applies the wording findings left open when 0.9.0 merged that concern the plan's cells (the O59 item attributions of the EG3 notes and #619 rows, the #636 dependency now satisfied by `7add3b83`, the section 0 stop-and-report clause for O18 and O19 in row 37); findings about the 0.9.0 history entry (R2-1, R2-2, N2-3, N2-5 and the history part of R2-4) are not applied, the 0.9.0 history entry stays as written, and its sentence "chose the path that does this" states a relayed message's intent and is superseded by this entry. (e) records the round-1 to round-4 reviews of 0.9.1 (`plan091-*`, Result `FAIL`, at `897836c3`, `285ec313`, `093b0c32` and `495248c0`) in section 16 and applies their findings. It sets no gate result other than the EG3 `PENDING` above, issues no verdict and authorizes no residual. Status is `DRAFT`: it needs independent Tier 2 and security reviews, the owner's approval in the owner's own words, and a ledger row that records it; that row should state that it supersedes, for revision 0.9.1, O57's statement that EG3 is `PASS`.
- `0.9.2` (2026-10-15) is a DRAFT revision that records ledger row O60 in the plan's Approver cells, Closure Readiness and section 16, and states the conditions under which the EG3 Result may become `PASS`; the Result stays `PENDING`. It changes no wording of `AGENTS.md`, the ODs, the lf-wording files or section 8 (so the section 8.1 SHA-256 recorded by O50, O51, O54, O57, O58 and O60 is unchanged), and it changes no part of section 15 row 37. It: (a) records in both Approver cells that revision 0.9.1 was approved by the owner in typed messages of 2026-10-15, recorded by ledger row O60; (b) leaves section 15 row 37 byte-identical to revision 0.9.1 (verified by `git diff` against `main`), because O60 states that its authorization does not carry to a changed row and, unlike O59 item (1), has no exception for updating cells to match; O60's terms for row 37 (Severity Low, Owner Repository owner, Expiry 2026-12-31, and the owner's closure phase quoted in O60) are recorded in Closure Readiness, and the row's own cells keep reading as the Builder's proposals and as not authorized; the authorization is O60's and covers the items the row lists at `324982e3`; the ledger row that approves 0.9.2 must state expressly whether O60's authorization of row 37 carries to the row as it then reads; (c) records in section 16 and in Closure Readiness that O60 superseded the #619 review row (O59 items (3) and (5)) and the EG3 notes row (O59 items (5) and (6)) as required evidence, both kept `PARTIAL` as records, and that O60 superseded O57's EG3 `PASS` for revision 0.9.1; (d) states the conditions under which the EG3 Result may be `PASS`: the owner's own approval of 0.9.2 recorded by a binding ledger row, and an independent security-specialist run of the Pass-threshold searches at the closure candidate head, recorded with exact commands and full output; until that approval no commit holding the 0.9.2 text is a closure candidate head; the owner's three reading answers of 2026-10-15 stay proposals that apply to the run only if the approving ledger row quotes each in the owner's own typed words and expressly supersedes O60 item (5) as to them; (e) adds section 16 rows for O60 with its reviews, for PR #641 and the read-only pre-run of 2026-10-15, and for the round-5 reviews of 0.9.1; (f) rewrites the Closure Readiness bullets that O60 made stale, and records that O58's approval of revision 0.8.9, whose text read EG3 `PASS`, is not superseded by any ledger row; this draft relies on no EG3 `PASS` of any earlier revision, and whether to supersede O58 is the owner's decision, which the owner left open on 2026-10-15 (relayed to the Builder; `UNKNOWN` to a repository reader); (g) marks the figures of the read-only pre-run as Builder-reported; (h) records the round-1 and round-2 reviews of 0.9.2 (`plan092-*`, Result `FAIL`) in section 16 and applies their findings; (i) replaces the definition of the closure candidate head in the EG3 Result cell after the round-3 reviews found it ambiguous, circular and checked in the wrong direction, and after the round-4 reviews found the "record's own commit" ambiguous for merge commits and a sentence about excluded paths false: the head is the approved commit named by SHA, the run record is added afterwards as a new file, the check is that no file the searches cover changed between the approved commit and the `main` tip, and `PASS` comes into force only by a closing ledger row that quotes the owner's typed decision and after the round-5 reviews found the post-merge check unpinned (the `main` tip moves) and a route to `PASS` before approval under the 0.9.1 text; tested in scratch repositories: a record then closing row passes; the merge-commit trap (empty at the branch commit, non-empty at the `main` tip), a covered change before the closing row, a stale run and a run from a subdirectory fail or are shown invalid; a later plan edit after the closing row does not affect a check pinned to the commit that adds the row). It sets the EG3 Result to `PENDING` with a stated route to `PASS`; it issues no verdict and does not close AC-1. Status is `DRAFT`: it needs independent Tier 2 and security reviews, the closure-head run, the owner's approval in the owner's own words, and a ledger row that records it.
- `0.9.3` (2026-10-16) is a DRAFT revision that records the closure of phase AC-1 in the plan's own cells, as ledger row O62 item (6) permits ("The plan's own Status, Approver and EG3 cells change only in a later revision"). It changes no wording of `AGENTS.md`, the ODs, the lf-wording files or section 8 (so the section 8.1 SHA-256 recorded by O50, O51, O54, O57, O58, O60 and O61 is unchanged), no part of section 15 and no Exit Gate assertion. It: (a) records in both Approver cells that revision 0.9.2 was approved by the owner, recorded by ledger row O61; (b) records the EG3 Result `PASS`, in force by ledger row O62 (not by this revision), and keeps the 0.9.2 Result wording in that cell as the record of the route; (c) updates the capability maturity cells and the Closure Readiness block to the closure record (#628, `5578b864`; the owner's acceptance of its final text is not recorded in a ledger row, O62 item (5); verdict `PASS`, closure effective 2026-10-16T17:38:40Z, approver the repository owner); (d) adds one section 16 row for the closure record; (e) adds a section 16 row for the 0.9.3 review records (rounds 1 to 5; the Tier B cap of 5 is reached). It adds no row for the EG3 run record, because the EG3 Result cell says that record is listed in the closure record's Evidence Manifest and not in section 16. It leaves the plan `Status` cell at `DRAFT`, because this revision is not approved and moving the plan to another status is the owner's decision. It does not review or accept pull request #648, which no independent review covers: #648 marks every current and future file under `docs/evidence/agent-contract-ac-1/` as historical for `scripts/lint-provider-drift.py` (at this revision it hides exactly the two findings in the EG3 run record, lines 2545 and 2552) and changes a security-controlling validator (`AGENTS.md` section 14) without review; the closure record discloses that #647 was merged under an owner-authorized required-status-check exception (the PR #647 comments describe a temporary removal of one required check for about 6 seconds, restored at 17:38:42Z; the authorization is known from those comments, which quote the owner). Narrowing the exemption to the one record and adding CODEOWNERS entries for the validator and the marker files are for the owner, outside this revision.
- `0.9.4` (2026-10-17) is a DRAFT revision that carries out the owner's instruction of 2026-10-17, "proceed fixing issued change status based ac 1 completion", (read by the Builder as: fix the open wording issues of revision 0.9.3 and set the Status cells to the state that matches AC-1 completion), and the owner's decision of the same day in ledger row O64. It changes no wording of `AGENTS.md`, the ODs, the lf-wording files or section 8 (so the section 8.1 SHA-256 is unchanged), no part of section 15 and no Exit Gate assertion or Result. It: (a) sets the `Status` cell of both Document Control tables to `COMPLETE`, a state the standard lists without defining it and the repository uses for plans closed with a `PASS`, for example the VR-1 and T1a plans (`DRAFT` / `PROPOSED` / `APPROVED` / `ACTIVE` / `COMPLETE` / `SUPERSEDED`), on the basis of the closure record (#628, verdict `PASS`) and ledger rows O62 and O63, and the owner's decision recorded by ledger row O64 (merged `f87329fd`, #653; the owner's message is relayed to the Builder and `UNKNOWN` to a repository reader beyond the relay) (open and not decided by this revision or by O64: the review-cap tier for 0.9.3, code-owner review in branch protection, the #647 required-check exception that O63 item (2) does not cure, and the section 15 expiries of 2026-10-26, 2026-11-12, 2026-12-12 and 2026-12-31); AC-1 is the only phase of this plan, section 15 residuals continue under their own owners and expiries (for example rows 2 and 7 expire 2026-10-26), and the follow-on plans (COR-1, SC-1) are separate plans; the Status change rests on ledger row O64, and revision 0.9.4 itself is not approved by a ledger row; (b) replaces the live statements that the owner's acceptance of the closure record's final text is not recorded in a ledger row with the record of it, ledger row O63 (merged `3536e899`, #651); the 0.9.3 entry above keeps its original wording as history; (c) corrects the section 16 row for the 0.9.3 review records: round 5 has its own result, the stale clause "later rounds are recorded in later files" is removed, the later review of commit `9d0c2f75` is listed (`pd648-review-1-2026-10-17.md`), and the limitations state that the cap of 5 review rounds was the Builder's choice and that the plan's own tier is A (builder 5, Tier 2 review 11); no record states the basis for the cap of 5; (d) states in the closure-candidate row that the accepted closure record is `closure-record-2026-10-14.md` (#628, ledger row O63). It leaves the Closure Readiness value at `READY_FOR_CLOSURE` (the highest value the standard allows a plan) and gives the Evidence Manifest no complete/incomplete value of its own; the closure record states the manifest conclusion.
- `0.9.5` (2026-10-17) is a DRAFT revision that carries out the procedure that ledger row O66 (merged `55668f9e`, #655) describes as the Builder's proposal, and records the approval of revision 0.9.4 by ledger row O65 (merged `2b13898e`, #654). It changes no wording of `AGENTS.md`, the ODs, the lf-wording files or section 8 (so the section 8.1 SHA-256 is unchanged), no Exit Gate assertion or Result and no maturity state. It: (a) marks section 15 rows 2 and 7 as closed in place, citing O66, in their Expiry cell only ("CLOSED 2026-10-17 by ledger row O66", followed by the original expiry), keeping every other cell and the row text visible and deleting and renumbering no row; row 2 is closed on the owner's evaluation with no new evidence and the plan does not say the risk is mitigated, and row 7 is closed because D7 is merged (the remaining parts of P1 and P2, which depend on following a rule or on enforcement that is off, stay tracked by other open section 15 rows, for example rows 10 and 25 for P1 and rows 5, 6 and 28 for P2, which are not closed); row 2's continuing controls are OD-2 and OD-6; (b) leaves every other section 15 row byte-identical, row 37 included, because O60's authorization does not carry to a changed row; rows 2 and 7 are changed under O66 item (3), and O59's authorization no longer applies to them because they are closed; (c) updates the Approver cells and the Status cells to record O65 and O66, the Closure Readiness sentence that listed rows 2 and 7 among the expiring authorizations, and the Limitations cell of the section 16 row for the 0.9.4 review records, which no longer says 0.9.4 is unapproved; (d) adds, after review, a section 16 row for the 0.9.5 review records. It leaves the plan `Status` at `COMPLETE` (O64). Revision 0.9.5 is not approved by a ledger row. Not decided here: the review-cap tier for 0.9.3, code-owner review in branch protection, the #647 required-check exception, and every other section 15 row and expiry.
- `0.9.6` (2026-10-17) is a DRAFT revision that carries out the procedure that ledger row O69 (merged `3d1da439`, #659) describes as the Builder's proposal, and records ledger row O68 (merged `09aa77b0`, #658) and the owner's approval of revision 0.9.5 by ledger row O67 (merged `9e5bce5e`, #657). It changes no wording of `AGENTS.md`, the ODs, the lf-wording files or section 8 (so the section 8.1 SHA-256 is unchanged; OD-10 and OD-3's deferral of the signed-record control to SC-1 stay in section 8.1 as pinned, and O69 supersedes the ledger rows O49 and O50 in part as to OD-10's answer and that deferral), no Exit Gate assertion or Result and no maturity state. It: (a) marks section 15 rows 3, 4, 5, 6 and 8 as closed in place, citing O69, in their Expiry cell only ("CLOSED 2026-10-17 by ledger row O69", followed by the original expiry), keeping every other cell and the row text visible and deleting and renumbering no row; the risks are accepted by the owner and no mitigation is claimed (row 3 is Major; rows 3 and 5 close without the SC-1 build and without a ledger governance review; the interim OD-3 rules, OD-11 and the Governing Decisions rule remain the only controls); (b) leaves every other section 15 row byte-identical, row 37 included; rows 3, 4, 5, 6 and 8 are changed under O69 item (5), and O59's authorization no longer applies to them because they are closed; rows 11, 12, 24, 26, 27 and 28 still name SC-1 as their closure phase (row 27: "D6 or SC-1"), which O69 retires, and are not decided here: each keeps its 2026-11-12 expiry and needs the owner's decision or lapses on its date; (c) records O68's three decisions (the stop of the 0.9.3 reviews at five rounds, which the owner approved; the #647 exception, which the owner accepted; code-owner review left OFF, which changes nothing and closes nothing), and the correction that O69 gives for O68's row numbers (the code-owner, branch-protection and second-account rows are rows 21 to 23, the Major row being row 22, not rows 25 to 27) in the Builder's record, not stated by the owner; (d) updates the Status and Approver cells, the Closure Readiness sentence about the expiries and the Limitations cell of the section 16 row for the 0.9.3 review records (the review-cap tier is now decided); (e) adds, after review, a section 16 row for the 0.9.6 review records. `AGENTS.md` is not amended: its Section 4 target-state sentence naming SC-1 and the sentence pinned in `docs/evidence/agent-contract-ac-1/lf-wording.md` (line 103) stay, and the prohibited-shortcut line above (no emergency mutation by an agent "until plan SC-1 ... builds its check") now means never, which fails closed; amending them is a separate Tier A change that needs the owner's decision. It leaves the plan `Status` at `COMPLETE` (O64). Revision 0.9.6 is not approved by a ledger row.
- **Owner decisions changed by revision 0.2.0** (OD-9 and OD-10 were added in 0.5.0
  and OD-3 was reworked in 0.6.0 and narrowed in 0.7.0, see section 8.1): OD-2, OD-3, OD-6 and the new
  OD-8 differ from what the owner confirmed on 2026-10-11 (chat, "i approve").
  They need the owner's fresh confirmation. OD-1, OD-4, OD-5 and OD-7 keep the
  previously confirmed answers.

---

# Phase AC-1 — Merge the Operating Contract into AGENTS.md

## Document Control

| Field | Value |
| --- | --- |
| Status | `COMPLETE` (2026-10-17): AC-1 closure verdict `PASS` in `closure-record-2026-10-14.md` (#628), ledger rows O62 and O63; decided by the owner in ledger row O64 (merged `f87329fd`, #653), which quotes the owner's message of 2026-10-17; recorded in this file by revision 0.9.4, which the owner approved in ledger row O65 (merged `2b13898e`, #654), and carried by revision 0.9.5, which the owner approved in ledger row O67 (merged `9e5bce5e`, #657), and by revision 0.9.6 (DRAFT, not approved by a ledger row) |
| Plan ID | `AGENT-CONTRACT-AC-1` |
| Plan revision | `0.9.6` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (see §2) |
| Profile | `Full` |
| Owner | Platform Engineering |
| Approver | Repository owner; `0.8.2` approved on 2026-10-12; `0.8.5` approved on 2026-10-12 (see the parent document control above); `0.8.6` approved on 2026-10-13 (owner's chat message "I approve AC-1 plan revision 0.8.6 as in PR #612"; see the parent document control above); `0.8.7` approved on 2026-10-13 (owner's chat message "I approve AC-1 plan revision 0.8.7 at reviewed head 2f64b939."; see the parent document control above); revision `0.8.8` approved on 2026-10-14 (owner's chat message "I approve AC-1 plan revision 0.8.8 at reviewed head c12f9204."; see the parent document control above); revision `0.8.9` approved on 2026-10-14 (owner's chat message "I approve plan AGENT-CONTRACT-PLAN revision 0.8.9 at the exact reviewed plan head 8844ecb314afba7adb0808ffac5f07dbcf19393e, accepting the disclosed non-material findings."; see the parent document control above); revision `0.9.0` (2026-10-15) was merged as a DRAFT (#637, `55f69d22`) and is not approved; revision `0.9.1` (2026-10-15) was merged as a DRAFT (#638, `324982e3`) and was approved by the owner on the owner's second typed message of 2026-10-15, with the closure phase of row 37 decided by the third, both relayed to the Builder and quoted in ledger row O60 (merged `354ff39e`, #639; the first, Builder-drafted message decides nothing); the plan file's own Status stayed `DRAFT` until a revision updates it; revision `0.9.2` (2026-10-15) was merged as a DRAFT (#642, `2eca1973`) and was approved by the owner's controlling typed message of 2026-10-15 (relayed to the Builder, quoted in ledger row O61), "in agent-contrct-plan revision 0.9.2 the commit 8a08e61d I hace read the commit and approve and authorize the work to be done", at `main` commit `8a08e61d5158ac3d58f0436f416d827e9f751236` (plan blob `1d88227ce4a4dbb320cc5dd5ecce99391975ce1f`), recorded by ledger row O61 (merged `1c126637`, #645); revision `0.9.3` (2026-10-16) was merged as a DRAFT (#649, `3858c399`; bookkeeping only) and the owner has not approved it in a ledger row; revision `0.9.4` (2026-10-17) was merged as a DRAFT (#652, `22a48750`) and was approved by the owner in ledger row O65 (merged `2b13898e`, #654), which quotes the owner's message of 2026-10-17 in the owner's own words (relayed to the Builder; `UNKNOWN` to a repository reader beyond the relay), "revision 0.9.4 I approve this plan,", and records that the approved commit `22a487508e52926082e2270b5d20227e949a2733` is the Builder's reading and that the merged text includes a commit that no independent review covered before the owner's message (the review of the O65 row later inspected its plan changes and found them accurate); before that approval it was bookkeeping only and independently reviewed in two rounds (`plan094-review-1-2026-10-17.md`, `plan094-review-2-2026-10-17.md`), and the commit that records round 2 is not independently reviewed; its Status cells read `COMPLETE` because the owner decided so in ledger row O64 (merged `f87329fd`, #653), which quotes the owner's message of 2026-10-17 in the owner's own words (relayed to the Builder; `UNKNOWN` to a repository reader beyond the relay), "i have reviewed and AGENT-CONTRACT-PLAN is COMPLETE set plan to complete document and verify"; O64 records that the Builder reads "plan" as covering both Document Control tables and that the owner's earlier confirmation, which repeated the Builder's example, decides nothing; `COMPLETE` is a state the standard lists without defining it and the repository uses for plans closed with a `PASS`, for example the VR-1 and T1a plans; O64 did not approve revision 0.9.4 (O65 did); revision `0.9.5` (2026-10-17) was merged as a DRAFT (#656, `936fc644`) and was approved by the owner in ledger row O67 (merged `9e5bce5e`, #657), which quotes the owner's message of 2026-10-17 "I approve 0.9.5 and I authorize and approve all other issues to fix to close off AC1" (relayed to the Builder; `UNKNOWN` to a repository reader beyond the relay); O67 records the approved commit `936fc644d1db40924920a810b9318e65ac92ae42` as the Builder's reading and treats the second clause of the message as an instruction, not a decision; before that approval it recorded O66 (merged `55668f9e`, #655), in which the owner closed section 15 rows 2 and 7 ("2 to 7 close"); revision `0.9.6` (2026-10-17) is a DRAFT revision: it records ledger row O68 (merged `09aa77b0`, #658), in which the owner approved the stop of the 0.9.3 reviews at five rounds, accepted the #647 required-status-check exception and decided to leave code-owner review OFF, and ledger row O69 (merged `3d1da439`, #659), in which the owner accepted the risks of section 15 rows 3, 4, 6 and 8 without the SC-1 build, included row 5, and the Builder reads that as retiring plan SC-1, and, per O69 item (2), as closing rows 3, 4, 5, 6 and 8 (the message itself never uses the word "close"; that reading is the Builder's) (quoting the owner's message "I approve and authorize  and accept SC-1, rows 3, 4, 6 and 8, risks without the SC-1 build row 5 is included  merge 658", relayed to the Builder; `UNKNOWN` to a repository reader beyond the relay). Revision 0.9.6 is not approved by a ledger row, and the commit that adds the section 16 row for its review records, once made, is not independently reviewed |
| Created | 2026-10-11 |
| Last revised | 2026-10-17 |
| Target | Repository governance documents; no runtime target |
| Governing decisions | Parent document control above |
| Parent plan/register | `docs/agent-contract-consolidation-plan.md` |
| Supersedes | None |

## 1. Objective

Every agent harness reads one repository contract, the root `AGENTS.md`. It
holds every current rule in full text, ranks below the planning standard and
the gate ledger, keeps strict rules for safety, lifecycle and evidence, and
needs less ceremony for routine work. Every existing "`CLAUDE.md` §N" citation
either keeps its meaning or is audited and corrected where the meaning changed.

## 2. Preconditions and Dependencies

- The repository owner approves this plan and confirms OD-2, OD-3, OD-6, OD-8
  (set to best practice in 0.3.0, tightened in 0.5.0) and the new OD-9 and
  OD-10; OD-1, OD-4, OD-5 and OD-7 stay as confirmed. The owner delegated OD-9
  and OD-10 to the builder on 2026-10-12 ("proceed as you deem fit"); they are
  proposals until D5 records them.
- **Ledger first (F9).** D5, the ledger row recording the owner's decisions,
  merges **before** D1 is built. Chat approval is not a system of record.
- **Governing Decisions first (F11): met.** The section and ledger row O48 are
  on `main` (#602, merge `81ff5635`, 2026-10-12). D1 must not carry them, so a
  rollback of D1 never deletes the O48 ledger-authority rule. D1's merged
  `AGENTS.md` must keep that section's text and `O48` citation unchanged.
- **Standard dependency: re-checked against 3.0.0 (`ACTIVE`).** The Tier A
  caps (builder 5, Tier 2 review 11) and the Tier B and C rows in Section 14 are
  unchanged in effect; Tier C material findings now escalate with the Tier B
  cap. New for this plan: Section 14 says every high-risk trigger in
  `.claude/CLAUDE.md` Section 12 is Tier A, so the merged contract must keep
  Section 12's trigger list (or its replacement) citable by that name. The
  Builder re-reads the cited passages again at build time and revises this plan
  if any changed.
- **Overlap (F12, M10).** `docs/governance/multi-agent-governance-plan.md` is
  `ACTIVE`; its D1 and D2 own `AGENTS.md`, `CLAUDE.md` and
  `docs/governance/agent-entry-points.md`. The AL-1 agent-lessons plan is
  `APPROVED`; its D3 also writes `AGENTS.md` (a lessons section with a rank
  rule) and CODEOWNERS, and defers lesson precedence to `AGENTS.md`
  (`docs/governance/agent-lessons-plan.md:80-81`). Rules: (a) any section another plan adds
  to `AGENTS.md` **before D5 is reviewed** is carried unchanged into the preamble
  and listed in section 8.3 as part of the frozen text; D1's base `AGENTS.md`
  blob must equal the blob recorded in the D5 row (EG1), which is what makes
  rule (e) testable;
  (b) if AL-1 D3 has not merged, D1 does not add a lessons section and
  Invariant 3 gets no lessons rank until AL-1 D3 adds it; (c) the later of the
  two PRs re-pins `AGENTS.md` and re-runs the other's gate; (d) a revert of D1
  after AL-1 D3 lands must keep AL-1's section (section 14.2); (e) if AL-1 D3 or
  any other `AGENTS.md` edit merges **after D5 and before D1**, D1 is not built:
  the Planner issues a new plan revision that adds the section to section 8.3
  and the invariants, the owner re-freezes it, and D5 is superseded by a new row
  naming the old one (stop code `STALE_REVIEW`). The Builder reads
  both plans first and stops with a recorded conflict if this plan contradicts
  either (OD-8).
- **Owner settings (not changed by this plan).** Branch protection currently
  requires 0 approving reviews and no code-owner review (VERIFIED through the
  GitHub API by the Tier 2 reviewer, 2026-10-12). The binding control on
  contract changes is therefore independent review done by convention. Turning
  on code-owner review is an owner action recorded as a residual risk (section
  15). Code-owner review cannot be satisfied by the single owner account, so
  enabling it also means adding a second reviewing account or accepting that it
  is unavailable; branch protection also has `required_signatures` false
  (`VERIFIED`, 2026-10-12). Neither is changed by this plan.
- **Stale checkout.** The owner's checkout is well behind `origin/main`. This
  revision was rebased onto `origin/main` `81ff5635`; the build starts from the
  then-current `origin/main`.
- No runtime, cluster, secret or GitOps-reconciled object is touched.

## 3. Scope

### 3.1 In Scope

- D5 (first): a gate-ledger row recording the owner's answers to OD-1 to OD-10,
  the superseded v1.5, and the Terraform decision. It cites the frozen plan text
  (blob SHA and section 8.1) and `lf-wording.md` instead of summarising them.
  Uses the next free ID on `main` at merge. Takes effect for the contract when D1
  merges. Until then the current text (v1.5 and the current `AGENTS.md`) controls. From the D1 merge the merged contract text controls over the row and over this plan: the OD text in section 8.1 is the decision, `lf-wording.md` is its implementation, and EG4 fails if the two differ.
- D7 (own PR, after the owner confirms the revised ODs): `lf-wording-5.md`, the
  `AGENTS.md` amendment for OD-3 rules (3) and (5), the OD-9 test, OD-11 and the Section 0 qualifier (LF-19), a
  superseding ledger row and the CODEOWNERS paths. D6 and D7 edit `.github/**`
  (`ci.yml`, the classifier script, CODEOWNERS), so under the OD-9 test every push of
  those branches needs the owner's authorization. One owner message that names the
  branch and an expiry of at most 24 hours covers all pushes to that branch until it
  expires.
- D6 (own PR, immediately after D7): a persistent contract-integrity check
  (`scripts/check-agent-contract.py`, its test, a manifest and the CI and
  CODEOWNERS wiring) so the contract cannot lose or gain text later without
  failing a check (section 8.9).
- D1: one root `AGENTS.md` merging all current `AGENTS.md` sections and every
  v1.5 rule in full text, with only the revisions listed in §8.3. Also updates
  the pinned hash in `scripts/check-build-phase-adapters.py`. The test
  `tests/test_build_phase_adapters.py` holds no hash but asserts anchors that D1
  must keep: the `## Universal Build Phase` heading, the "exactly one phase or
  unit" sentence and the `docs/build-workflow.md` link.
- D2: `.claude/CLAUDE.md` becomes a thin adapter: a pointer to `AGENTS.md`, the
  `/graphify` trigger and `.claude/skills/` lookup note, and a section-redirect
  table. The table must not contain build-phase wording (checker rule).
- D3: every other adapter references `AGENTS.md` and redefines nothing; the one
  stale line in `.claude/skills/veridex-gate/SKILL.md` that calls
  `.claude/CLAUDE.md` "the repository contract" (line 11) is corrected, and line
  118 is edited or annotated per the citation audit. The roughly 60 files under
  `.claude/commands/` were scanned by the Tier 2 reviewer and cite no
  `CLAUDE.md` section (`VERIFIED`, 2026-10-12); D3 repeats that scan. Its
  stricter per-action rule stays (stricter is allowed).
- D4: a carry-over check **and a citation audit** (F2): every v1.5 and
  `AGENTS.md` rule mapped; word-for-word sections diffed mechanically; every
  citation of a revised section classified as "meaning survives", "edited" or
  "annotated" with the classification retained.
- A security-specialist review pass over D1 and D2 (F10; see EG1 and EG3).

### 3.2 Out of Scope

- Rewriting ledger rows or evidence files. Both are immutable; citations in them
  keep their v1.5 meaning, and the redirect table says so.
- Editing citing files whose reliance survives unchanged. Files whose reliance
  depends on a revised meaning are edited or annotated (D4), but no other file.
- Changing `docs/plan-and-phase-standard.md` or `docs/build-workflow.md`.
- Changing any platform value in v1.5 §2, or the stack, data-plane, security,
  recovery or prohibited rules, beyond the listed revisions.
- Private agent memory files.
- The stale text in `docs/governance/agent-entry-points.md:9` and
  `docs/governance/artifact-authority.md:5` that describe `.claude/CLAUDE.md`'s
  old role. Recorded as a residual risk and left to the multi-agent governance
  plan.

### 3.3 Prohibited Shortcuts

- No "[Unchanged]" placeholders in the merged text. Every rule appears in full.
- Do not renumber sections 0-16.
- Do not rank the contract above the planning standard or the ledger.
- Do not let the author of D1 approve it.
- Do not claim any security, GitOps or recovery rule is unchanged without the
  D4 mechanical diff against the pinned v1.5 blob.
- Do not build D1 before the D5 ledger row and the frozen `lf-wording.md` are
  on `main`.
- Do not perform an emergency mutation as an agent under OD-3 until plan SC-1
  (to be registered when written) builds its check; the owner performs it and
  records it instead; after that, only on a signed pre-execution record (the OD-3
  target state).

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Agent instruction loading | Each harness | Session start | Root `CLAUDE.md`, `AGENTS.md`, adapters | One contract in context | Adapter check fails in CI | `MODIFIED` |
| Contract change review | Independent reviewer (independence tier 2) plus security-specialist pass | D1-D4, D6 and D7 candidate | Frozen plan, diff, D4 report | Findings and verdict | Back to Builder | `MODIFIED` |
| Governing decision | Repository owner, reviewed by an independent reviewer | D5, D7 | OD-1 to OD-11 answers, frozen plan text | Ledger row | Plan stays `DRAFT` | `MODIFIED` |

## 5. Invariants

1. Every rule in v1.5 and in all current `AGENTS.md` sections is present after
   the change, unchanged or revised exactly as listed in §8.3. None is silently
   dropped.
2. **Word-for-word set:** v1.5 sections 2, 6, 7, 9, 13 and 15 and the Governing
   Principle are byte-identical in the merged file. Section 8 is byte-identical
   apart from LF-4. Sections 0, 1, 3, 4, 5, 10, 11, 12, 14, 16 and the header
   contain listed revisions; their **unrevised sentences** are diffed too. Every
   difference must be one row of the section 8.3 listed-fix table, and the exact
   replacement wording is frozen in
   `docs/evidence/agent-contract-ac-1/lf-wording.md` before D1 is built. The
   security, GitOps and recovery rules are claimed unchanged only to the extent
   of this diff.
3. **Precedence** (highest first): safety, security and legal; the planning
   standard and the gate-ledger decisions that bind the contract under OD-11
   (including an ADR that such a decision records as governing); the owner's explicit requirements; descendant instruction files
   (may add, must not weaken repo-wide security, GitOps or recovery rules);
   this file; other repo policies; vendor documentation; general practice.
4. Section numbers 0-16 keep their numbers and titles. Citations dated before
   the D1 merge refer to the v1.5 text at the pinned base commit; the redirect
   table says so. No later citation may rely on v1.5 meaning.
5. Adapters, skills and descendant files may add tool paths and **stricter**
   procedure. They never redefine or weaken lifecycle, maturity, evidence,
   review, authorization, closure, security, GitOps or recovery rules.
6. Material claims carry the four labels. A claim is material when a decision,
   Exit Gate or evidence record relies on it.
7. Tests alone never mean "complete"; closing work needs the build-workflow
   closure record.
8. Credentialed reads (including any read of a Secret's values) and tenant-data
   reads need the owner's authorization (the §12 row of section 8.3, OD-9), and a mutation
   includes merging a change to a reconciled path.
9. The contract-integrity check (D6) keeps running after it merges, so a later
   edit to any section of `AGENTS.md` (an append, a deletion, a reorder or a
   removed required sentence) fails CI unless the manifest is edited too, and a
   manifest edit is visible in the diff and owned by CODEOWNERS.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D5 | The owner's decisions are on record before the contract changes | evidence | Repository owner (row), independent reviewer (check) | `docs/evidence/gate-ledger.md` (next free ID on `main` at merge); `docs/evidence/agent-contract-ac-1/lf-wording.md` | Plan approved at a frozen revision; OD-1 to OD-10 answered | A | L | Independent reviewer (independence tier 2, different model) | row cites the `main` commit holding the approved plan, the plan file's blob SHA there, and the SHA-256 of its section 8.1 text (extraction command in section 8.1) and the `lf-wording.md` SHA-256, names the superseded v1.5 and the Terraform decision, says it takes effect at the D1 merge, records the blob SHA of the `AGENTS.md` that was reviewed (D1's base must equal it), and states that from the D1 merge the merged contract text controls over the row and the plan; mutation: a row that summarises instead of citing, or cites a hash that does not match the committed file, is rejected by the reviewer checklist | Specified to Verified (static) | EG4 | ledger row; review record; `static` | append a superseding row | EG4 passes |
| D1 | One merged contract with every rule in full text, plus the checker pin | documentation | Platform Engineering | `AGENTS.md`; `scripts/check-build-phase-adapters.py` (pin only) | D5 merged; Governing Decisions merged (met, #602) | A | L | Independent reviewer (independence tier 2, different model) plus security-specialist pass | carry-over check; placeholder scan; precedence text; numbering; adapter check passes in CI; mutation: append to `AGENTS.md` without bumping the pin and show the checker fails (scratch copy) | Specified to Coded | EG1 | D4 report; review record; `static` | revert the commit (pin reverts with it) | EG1 passes |
| D2 | `.claude/CLAUDE.md` is a thin adapter with a section-redirect table | documentation | Platform Engineering | `.claude/CLAUDE.md` | D1 | A | L | Independent reviewer (tier 2) plus security-specialist pass | every v1.5 section number maps to an `AGENTS.md` section; no build-phase wording; checker passes; mutation: add build-phase wording to the adapter and show the checker fails (scratch copy) | Specified to Coded | EG2 | review record; checker output; `static` | revert the commit | EG2 passes |
| D3 | All other adapters reference `AGENTS.md` and redefine nothing | documentation | Platform Engineering | `.codex/`, `.kilo/`, `.kilocode/`, `.claude/commands/build-phase.md`, `agent-skills/commands/*.toml`, `.claude/skills/veridex-gate/SKILL.md` (lines 11 and 118) | D1 | B | M | Independent reviewer (tier 2) | adapter check passes; manual scan for redefined or weakened rules; scan of `.claude/commands/*.md` for `CLAUDE.md` section citations | Specified to Coded | EG2 | script output; review record; `static` | revert the commit | EG2 passes |
| D4 | Proof that nothing was lost and no citation silently weakened | evidence | Platform Engineering | `docs/evidence/agent-contract-ac-1/carry-over-check.md`; `docs/evidence/agent-contract-ac-1/citation-audit.md`; and, in the same PR, the files the audit classifies as "edited" (at least `docs/security/route53-dns01.md` and `docs/security/kubectl-access.md`; edits to the temporal-worker and unit-52 plan files are limited to the citation wording and are annotated instead if they would change scope, standard section 1) | D1, D2 | A | M | Independent reviewer (tier 2) | one row per rule; mechanical diff empty outside listed fixes; every citation of a revised section classified; mutation: delete one section 9 sentence from a scratch copy and show the diff flags it | Specified to Verified (static) | EG3 | the two reports with exact commands and base commit; `static` | supersede with a new dated evidence file; the originals stay | EG3 passes |
| D7 | The contract text and the decision record close findings F3 and P1-P3 | documentation | Platform Engineering | `AGENTS.md`; `scripts/check-build-phase-adapters.py` (pin only); `docs/evidence/agent-contract-ac-1/lf-wording-5.md`; `docs/evidence/gate-ledger.md` (superseding row); `.github/CODEOWNERS` (two paths); `docs/security/kubectl-access.md` (line 90) | D1 merged; owner confirmation of OD-3, OD-9 and OD-11 as revised in 0.8.0 and of OD-3 rule (3), OD-11 and LF-19 as revised in 0.8.5; this revision approved and merged to `main` | A | L | Independent reviewer (independence tier 2, different model) plus security-specialist pass | each `before` block of `lf-wording-5.md` is the current `AGENTS.md` text and appears once; a word-for-word diff against the D1 merge commit shows only the `lf-wording-5.md` hunks; adversarial scenarios the text must block: an outage action relabelled a drill, a branch pull request whose workflow uses a repository secret, an agent-added ledger row, an agent-written Closeout that would close an open risk, and a row that sits on a branch, edits an earlier row or reuses an ID; mutation: append to `AGENTS.md` without bumping the pin and show the checker fails (scratch copy) | Specified to Coded | EG6 | review records; checker output; diff; `static` | revert the D7 PR (the D1 text returns) and append a superseding ledger row | EG6 passes |
| D6 | The contract cannot silently lose or gain text after D1 | code + test | Platform Engineering | `scripts/check-agent-contract.py`; `tests/test_check_agent_contract.py`; `docs/governance/agent-contract-manifest.json`; `.github/workflows/ci.yml` (step and pytest list); `.github/scripts/classify-ci-changes.sh` (plan filter, two paths); `.github/CODEOWNERS` (script and test) | D1 and D7 merged; plan 0.8.6 approved and recorded by a superseding ledger row | A | L | Independent reviewer (independence tier 2, different model) plus security-specialist pass | passing baseline; mutations M1-M11 per section 8.9 (M1-M6 and M9-M11 fail; M7 and M8 show visibility); M12 recorded as a residual | Specified to Coded | EG5 | script, tests, manifest, CI run; `unit` | revert the D6 PR (D1 and D7 stay); to revert D7 or D1, revert D6 first | EG5 passes |

## 7. Capability Maturity

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan, once approved with OD-1 to OD-11 confirmed and the D5 row (and, for the revised answers, the D7 row) on `main`.

### 7.2 Coded

The merged `AGENTS.md`, the adapter `.claude/CLAUDE.md`, the updated adapters,
the updated checker pin, (D7) the amended `AGENTS.md` wording, and (D6) `scripts/check-agent-contract.py`, its test and
manifest.

### 7.3 Declared

Not applicable: governance text only; no GitOps resource.

### 7.4 Reconciled

Not applicable: no Argo CD application.

### 7.5 Running

Not applicable: no workload.

### 7.6 Verified

Static proof only. In the text approved as revision 0.8.8 (O57), the D4 reports, the independent review and the security pass
confirm that no rule was lost, the precedence is correct and no citation lost
its meaning without being corrected or covered by an owner-approved exception (line 306 of the Temporal worker plan, ledger row O55). The reviews of 2026-10-15 found the last part false (see the conflict of evidence in Closure Readiness and section 15 row 37); revision 0.9.1 narrows the EG3 assertion, which the owner approved and ledger row O60 records together with the authorization of section 15 row 37; the `Verified` (static) state holds only when EG3 is shown `PASS` against its Pass threshold. This proves nothing about how agents
behave under the new contract; that needs a later check after real sessions.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Single agent contract | Yes | Yes | N/A | N/A | N/A | Yes (static) by ledger row O62 and the closure record (#628), recorded in revision 0.9.3; earlier wording, with its capitalisation changed: yes (static) in the text approved as revision 0.8.8, not in revisions 0.9.1 and 0.9.2 while EG3 was `PENDING`: the EG1 to EG6 results of the text approved as revision 0.8.8 (the owner approved that text and ledger row O57 records the approval) | `Verified` (static) | `Verified` (static) by ledger row O62 (EG3 `PASS`) and the closure record (#628), which issues the verdict `PASS` (the owner accepted its final text, ledger row O63); recorded in revision 0.9.3 and updated in revision 0.9.4; earlier wording kept: `Coded` in revisions 0.9.1 and 0.9.2 while EG3 was `PENDING`; `Verified` (static) in the text approved as revision 0.8.8: this wording is in that text, which the owner approved and ledger row O57 records; the evidence for it is the EG1 to EG6 results and the independent reviews listed in section 16, not O57, which does not mention `Verified` and sets no gate result except that EG3 is `PASS` in the approved text; revision 0.8.9 (approved, ledger row O58) changed wording and evidence references only, revision 0.9.0 (DRAFT) changed no Result, and in revisions 0.9.1 and 0.9.2 EG3 was `PENDING` under its narrowed assertion, so in those drafts the effective maturity was `Coded`, not `Verified`, until EG3 was `PASS` (now superseded by O62, above); see the conflict of evidence in Closure Readiness; phase closure is separate and needs the accepted closure record, authorized residuals and the owner's verdict | D1-D7 / EG1-EG6; `closure-record-candidate-2026-10-13.md`; closure record `closure-record-2026-10-14.md` (#628) |

## 8. Technical Detail

### 8.1 Owner Decisions

Answers marked **confirmed** were confirmed by the owner in chat on 2026-10-11.
Answers marked **revised** or **new** need fresh confirmation. In every case a
chat statement is not a decision: it takes effect only when D5 records it (for the
answers revised in 0.8.0 and 0.8.1, when the D7 row records them, citing this
section's SHA-256 at the approved revision), and
D5 cites the approved plan as it stands on `main`: the `main` commit that holds
it, the plan file's blob SHA there, and the SHA-256 of the section 8.1 text (a
squash or rebase merge keeps the blob; a pull-request-branch commit can be
orphaned). Extraction command (repeatable from a clean checkout):
`git show <main-commit>:docs/agent-contract-consolidation-plan.md | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum`. The standards named below are informative
background (`DOCUMENTED`, not fetched for this plan); no rule depends on a
citation being exact.

| ID | Question | Answer | Status | Why |
| --- | --- | --- | --- | --- |
| OD-1 | Evidence labels | Required on **material** claims, where material means a decision, Exit Gate or evidence record relies on the claim | confirmed (definition added) | Keeps labels where they matter. Not claimed to be required by the standard: standard line 492 is scaffold placeholder text, not a general rule |
| OD-2 | Conflicts | **Fail closed, stop and report.** Precedence is the §0 ordering. The report says which kind of conflict it is (an instruction conflict or an evidence conflict) and is posted before any other work continues. Stop and report to the owner for any conflict that (a) is between evidence sources (repo vs live, ledger vs evidence, repo state vs documented design), (b) touches security, legal, tenancy or recovery controls (this file's §2, §4, §6, §7, §8, §9, §13, §15, a §12 trigger, RLS, RBAC, admission policy, TLS, Argo CD/GitOps ownership), or (c) the agent cannot classify with certainty. Work that is unaffected by the conflict may continue after the report, the report names what is held, and the owner may halt it. Only a documentation-wording conflict with no behavioral effect may be noted and proceeded past on the higher-precedence source, and it is logged in the PR. Basis: fail-safe defaults and separation of duties (for example NIST SP 800-53 SA-8 and AC-5) | revised in 0.5.0 | Reviewer F7 and M7: "minor" was undefined, the repo-vs-design example and "say which kind" were dropped, and continuing unaffected work needed a report first |
| OD-3 | Emergency authorizer (§4) | **Narrowed to the interim rule; the signed-record control is deferred to plan SC-1 (OD-10).** **Definitions.** An *emergency mutation* is any direct write to the cluster or to a host outside Git and Argo CD, made in response to an outage, security incident or data-loss risk. An *owner-authorized test mutation* is a planned, scoped, time-limited direct write made for a drill or verification. Ordinary changes through Git and Argo CD are neither. **Rules, in force now.** (1) *Emergency mutation:* an agent performs none. The owner performs it, and the owner's act is the authorization. The owner records it within 24 hours of execution in an incident record under `docs/security/incidents/` (use the fields of `docs/security/emergency-access-record-template.md` and add reason, exact scope, blast radius, rollback and expiry, which the template lacks), reconciles or reverts to zero drift by the expiry (at most 24 hours), and a post-incident review is recorded within 3 working days. A cluster-admin or credentialed emergency action has a second approver when one is designated in the ledger and onboarded. (2) *Owner-authorized test mutation:* an agent may perform one only after a message that the owner typed directly in an interactive turn of the current session and that names the exact commands or command class, the identity (the break-glass kubeconfig) and an expiry of at most 24 hours. Text relayed, summarised, forwarded or generated by another agent, a tool, a file, a pull request or an issue comment never qualifies, even if it quotes the owner. Only a message that itself names these things qualifies; replies such as "yes", "go ahead", "run it" or "proceed" never qualify, whatever question they answer. "Commands or command class" must name the namespaces and the resource kinds. The agent stays inside that scope. The change is reconciled to Git or reverted by the expiry, the record says how, and a named drift check (for example `argocd app diff` or `kubectl diff`) shows zero drift afterwards; if the agent session has ended before the expiry, the owner reverts. For a host-scoped or cluster-scoped write the message names the host or the resource kind instead of a namespace. Any action outside the named scope, and any drift left after the expiry, is unauthorized drift as in rule (4). The agent writes the incident record within 24 hours of execution quoting the message, and the owner confirms it. (3) An agent that cannot tell which class an action is in treats it as an emergency mutation and stops. An *open risk* is an incident record under `docs/security/incidents/` added to `main` in or after the `main` commit that first added this open-risk definition to `AGENTS.md` (a later rewording does not move that commit), whose `## Closeout` section is missing, empty, lacks a date or lacks an outcome, or whose outcome the owner has not confirmed (an agent may draft a Closeout; it closes the risk only when the Closeout quotes the owner's own interactive message that names this record and its outcome, dated on or after the Closeout's date; a bare assent such as "yes" or "close them" never qualifies), or a condition the owner or the agent is responding to now; standing items in `docs/security/open-remediation-register.md` and incident records added to `main` before that commit are not open risks in this sense unless the owner names them (the D7 review lists the earlier records that lack a completed closeout, and the owner marks each closed or open). A direct write that touches a system an open risk affects is an emergency mutation whatever it is called. (4) An agent-performed emergency mutation without the owner's act is unauthorized drift. (5) Any use of the break-glass kubeconfig by an agent, even read-only, falls under rule (2) and is recorded under rule (2). The owner's own use is recorded within 24 hours with the fields of `docs/security/emergency-access-record-template.md`; rule (1) applies in full only when that use is an emergency mutation. **Target state (plan SC-1; not required by this plan's gates):** a record signed with the owner's hardware-backed key and verified by CI before execution, an allowed-signers file, an append-only check for `docs/security/incidents/`, and a designated second approver; once SC-1's check passes, an agent may perform an emergency mutation only on such a signed pre-execution record | revised in 0.7.2 (owner choice A, 2026-10-12; narrowed after Tier 2 review 4; confirmed 2026-10-12, row O49); revised again in 0.8.0, 0.8.1 and 0.8.2 for rules (3) and (5) (F3, P3, M3, M4, R2; needs fresh confirmation); rule (3) revised again in 0.8.3, 0.8.4 and 0.8.5 (M1, F2, S1, S2, N2, N3, A1; needs fresh confirmation) | Reviewers F4, B4, M-1, N-1 to N-4, N-19. The repository already runs owner-authorized, agent-performed break-glass drills (`docs/security/incidents/*-breakglass-*.md`, `docs/security/kubectl-access.md`) and one agent-performed outage recovery (`docs/security/incidents/2026-09-26-temporal-replica-rebuild.md`, which answers "Emergency mutation? No"). Under these definitions that recovery is an emergency mutation, so the interim rule moves outage recovery to the owner (a dated availability residual in section 15). The standard's scoped-exception power does not cover bypassing authorization or platform safety constraints |
| OD-4 | Terraform in §5 | Remove it; the example becomes "Ansible". D5 records the owner's fresh confirmation | confirmed | Ledger on `main` has no Terraform mention; source is private memory only |
| OD-5 | Next step per reply | Keep v1.5: every reply ends with one next step and its owner | confirmed | Matches the owner's plain-explanation preference |
| OD-6 | Hardening and question cap | **Risk-based, matching standard Sections 9, 14 and 18, and deliberately applied to all agent work, not only opted-in packets.** Tier A work, every §12 trigger and every **security-controlling path** run the full loop. Security-controlling paths: RBAC, RLS, admission policy, TLS, network policy, workload identity, secrets and their custody, GitOps ownership, CODEOWNERS and branch-protection settings, protected acceptance tests, and governance validators with their pins, hashes and manifests (for example `scripts/lint-*.py`, `scripts/check-build-phase-adapters.py`, `scripts/check-agent-contract.py` and its manifest, tests that guard RLS or admission). Full loop: up to 5 builder iterations, an independent Tier 2 review up to the standard's cap, an independent security pass, and a report of every finding, fix and attack. Tier B: up to 3 builder and 5 review iterations, plus a security review when the work is security-relevant. Tier C: one independent pass; any material finding escalates to the full loop with the Tier B cap. For ad hoc work with no plan, the agent takes the higher tier when unsure and states the tier in its reply so the owner can raise it. The one-question cap is dropped: ask when genuinely blocked, after gathering the facts yourself. D5 records that applying the tiers to ad hoc work is a deliberate choice stricter than the standard | revised in 0.6.0 | Reviewer M3, M4, L-8 |
| OD-7 | §10 status ladder vs six states | Ladder for ad hoc status claims; six states for plans, phases and units | confirmed | Two vocabularies; say where each applies |
| OD-8 | Overlap with `multi-agent-governance-plan.md` D1/D2 and AL-1 | **Single source of truth with a stop on contradiction.** `AGENTS.md` is the one canonical contract and every adapter derives from it. The Builder reads both overlapping plans first and follows the §2 overlap rules (carry in added sections, later PR re-pins, a revert keeps AL-1's section). Any contradiction is a recorded stop for the owner, and this plan does not absorb or supersede either plan. The adapter checker (`scripts/check-build-phase-adapters.py`) and the new D6 check are the mechanical guards. Basis: one source for policy, and change control for governance documents (for example ISO/IEC 27001 Annex A change management) | revised in 0.5.0 | Reviewer F12 and M10 |
| OD-9 | Credentialed and tenant-data reads (§12) | **The owner's authorization is required before:** any read of a Kubernetes Secret's values or decoded secret material by any path (`kubectl get secret -o yaml/jsonpath`, `sops -d`, `b2 account authorize`, a password-manager unlock, a plaintext secret file, a process or pod environment, or an Argo CD or Helm render that includes Secret values); any use of a credential or token that is not on the standing-reads list (including `ssh`, `argocd`, Grafana tokens, `gh auth token`, and any use of the break-glass kubeconfig, which also falls under OD-3 rule 5); and any read of tenant rows, objects or logs, whichever identity is used. **Tenant-data scope (explicit, as of `81ff5635`; it applies to reading rows, objects and logs, not to `get`, `describe` or `events` of ordinary objects):** the namespaces `veridex-auth`, `veridex-access`, `veridex-database`, `veridex-object`, `veridex-derived`, `veridex-messaging` and `veridex-workers`, and any namespace that is not on the platform allowlist below, including future application and data-store namespaces (file-manager, ingestion-service, Qdrant, Meilisearch, Memgraph, Ollama) until the owner lists them. **Platform allowlist (for `logs` and telemetry streams):** `kube-system`, `argocd`, `cert-manager`, `cnpg-system`, `longhorn-system`, `site` and `veridex-policy-test`. `monitoring` is deliberately not on it: its namespace manifest is labelled `veridex.io/data-classification: restricted` and Loki and Grafana pods can echo tenant data. **Standing reads (no prior authorization; the harness's default identity only):** `kubectl get`, `describe` and `events` of non-Secret objects in any namespace, and `kubectl logs` in allowlisted namespaces, all with the default read-only identity (calls through the service proxy other than the `vm-readonly` GET above, `exec`, `port-forward` and any POST are not standing reads); read-only `gh` reads on this repository (PRs, runs, checks, branch protection, contents); pushing a feature branch and opening, editing or commenting on a pull request with the harness's default git and `gh` identity (these are not credential uses for this purpose; see §12), except that any push, pull request or other event an agent causes (including a label, comment, review or `workflow_run` chain) is a mutation and a credential use that needs the owner's authorization when (a) the branch differs from `origin/main` in any file under `.github/`, or (b) a workflow job that can run for the event (its trigger and `if:` allow it) uses a secret other than `GITHUB_TOKEN` or a `permissions:` write scope, and the branch differs from `origin/main` in a file that job runs. Check with `git diff --name-only origin/main...HEAD` before pushing; the test applies to every later push to that branch. A job that is skipped for pull requests (for example one limited to `refs/heads/main`) does not count for a pull-request push. Check runs, caches and artifacts that a pull-request run writes to the repository's own Actions are not a write to a shared system for this purpose; reading the working tree and git history except files that hold secrets. The one standing service-proxy read is a GET query of VictoriaMetrics through the `vm-readonly` service (`docs/security/kubectl-access.md`); results that show series or alerts from a tenant namespace are metric names and numbers only, and any value that looks like tenant data triggers stop-on-discovery. Loki queries are standing reads only where the default identity can reach them and only for log streams whose namespace is on the platform allowlist; where only the break-glass kubeconfig can reach them, OD-3 rule 5 applies. **Stop on discovery:** if any read, including a standing read, shows a secret value or tenant data (for example a literal in a ConfigMap, a pod environment value or an Argo CD Application value), the agent stops, does not repeat or quote the value, and tells the owner, saying that the value may already be in the transcript so rotation can be considered. A follow-up item settles what the read-only identity's RBAC can read with `kubectl auth can-i` (`DOCUMENTED` today: `docs/security/kubectl-access.md` says no Secrets) | revised in 0.7.2 (builder, delegated 2026-10-12; confirmed 2026-10-12, row O49); revised again in 0.8.0, 0.8.1 and 0.8.2 for workflow-triggering pushes (P1, M1, M2, R1; needs fresh confirmation) | Past exposures (the B2 master key, a GitHub token, a password-manager password) all came through agent-directed reads; the standing-reads list removes the ambiguity that made routine reads look like violations; the 2026-09-22 incident records show telemetry reads needed the break-glass kubeconfig (N-10) |
| OD-10 | Where the signature check lives | **Plan SC-1 (to be registered in the plan register when written)** builds the allowed-signers file, a hardware-backed or touch-required key requirement, the CI check and its mutation tests (unsigned and agent-signed records rejected), and an append-only check for `docs/security/incidents/`. This plan keeps the interim rule in OD-3 and records the gaps as dated residual risks | revised in 0.6.0 (builder, delegated 2026-10-12) | Keeps this plan documentation-led; the signature check is a new control with its own Tier A review. Reviewer B4, M-1 |
| OD-11 | Who can add a binding ledger row | **From the D7 merge, a gate-ledger row binds the contract only when (a) it is merged to `main` under a new ID appended after the last row of the ledger's decision table, (b) the commit that adds it edits no earlier row's text (a row that names a prior ID in order to correct or reverse it qualifies), and (c) its "Decided by" cell quotes the owner's own interactive message that confirmed that decision, with its date, where the message names the decision or the row and is not a bare assent such as "yes" or "go ahead".** A later edit to a row's text ends its standing as a binding row. A row that fails any of these is a proposal and does not outrank the contract, wherever Section 0 ranks ledger decisions. A row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require from the owner in the current session. Rows added to `main` before the `main` commit that first added the ledger-binding rule to `AGENTS.md` keep their standing and bind the contract, in the text they had in that commit; a later rewording of the rule does not move that commit. `docs/evidence/gate-ledger.md` and `docs/evidence/agent-contract-ac-1/lf-wording*.md` are added to `.github/CODEOWNERS`. The only code owner is one account that agents also use, so CODEOWNERS adds a review gate only when code-owner review is enabled and never tells the owner from an agent: the quoted confirmation is the control, and a reviewer checks that it exists | new in 0.8.0; revised in 0.8.3, 0.8.4 and 0.8.5 (M2, F1, S3, S4, S5, S7, N1, N2, N6, A1; needs fresh confirmation) | Security review P2: Invariant 3 ranks ledger decisions above the contract but nothing said who may add a row |

### 8.2 Target Structure of the Merged `AGENTS.md`

Sections 0-16 keep their v1.5 numbers and titles. The current `AGENTS.md`
sections come first as an unnumbered preamble (Governing Decisions is already on
`main` by §2).

1. Title, version 2.0, scope (all harnesses), supersedes line for v1.5.
2. Preamble A: Plans and Phases. B: Agent Roles Are Tool-Neutral. C: Governing
   Decisions. D: Universal Build Phase. Full text each.
3. §0-§16 and the Governing Principle (§8.3).

### 8.3 Carry-Over Inventory

**Current `AGENTS.md` (all four sections moved unchanged):**

| Source | Rule | Disposition |
| --- | --- | --- |
| Plans and Phases | New and materially revised plans follow the standard's scaffold and lifecycle | Unchanged |
| Plans and Phases | Six exact cumulative maturity states; never infer Reconciled, Running or live Verified from files or local tests | Unchanged |
| Plans and Phases | Don't reformat immutable historical evidence; superseding plans use the scaffold and link the prior record | Unchanged |
| Agent Roles | Roles are not vendors or models; any compatible harness may do either | Unchanged |
| Agent Roles | Planning agent inspects the repo and writes plans from the scaffold | Unchanged |
| Agent Roles | Review agent independently checks plan, rules, tests, security, failure modes, rollback and maturity claims | Unchanged |
| Agent Roles | Identify by role; tool or model is optional provenance | Unchanged |
| Agent Roles | No reviewer approves its own change; prefer a separate session or model | Unchanged |
| Agent Roles | Adapters reference repository policy, never redefine it | Unchanged |
| Governing Decisions | Single append-only repository-wide ledger (O48); never infer decisions from code, PRs, tests or chat; correct only by a superseding row naming the prior ID | Unchanged |
| Universal Build Phase | Build requests use the Builder role and `docs/build-workflow.md`, which inherits the standard | Unchanged |
| Universal Build Phase | Exactly one phase or unit per request; adapters are thin discovery layers | Unchanged |

**`.claude/CLAUDE.md` v1.5 (every rule, in order):**

| § | Rule | Disposition |
| --- | --- | --- |
| Header | Version 1.5 and history 1.3, 1.4 | **Revised:** becomes a v2.0 history line naming 1.3-1.5; scope line keeps "analysis, changes, and validation" (LF-13) |
| 0 | Seven-level precedence | **Revised** per Invariant 3 (adds the standard and ledger above the owner's requirements; keeps descendant files and repo policies; a ledger decision ranks only when it binds the contract under OD-11, LF-19) |
| 0 | "Do not restate this ordering elsewhere in this file; reference this section" | Unchanged |
| 0 | On conflict, stop and report; say whether it is an instruction or evidence conflict | **Revised** per OD-2 (stop rule kept for the listed classes; the report says which kind of conflict it is and precedes any continued work; evidence conflicts always stop) |
| 1 | Four labels and definitions; only code, rendered config or live systems earn VERIFIED; docs never upgrade past DOCUMENTED; checking docs never clears ASSUMED | Unchanged definitions |
| 1 | Every factual claim carries a label | **Revised** per OD-1 (material claims only: a decision, Exit Gate or evidence record relies on them) |
| 1 | Never present ASSUMED or UNKNOWN as fact; §2 values are claims to re-verify | Unchanged |
| 2 | netcup vLAN rules, MTU, Cilium, `cilium_mtu`, `k8sServiceHost`/`k8sServicePort`, no routine Cilium restarts, recovery order, RPO/RTO targets, stop on conflicting repo evidence | Unchanged (word for word) |
| 3 | `/graphify` trigger and `.claude/skills/` lookup note | **Moved** to the `.claude/CLAUDE.md` adapter. `AGENTS.md` §3 keeps one sentence: skills and commands never redefine these rules, and harnesses without `.claude/skills/` check their own skill directory before assuming a request has no tool (LF-12) |
| 4 | IIR definition | **Revised:** Immutable, Idempotent, **Repeatable**, citing the standard; the "(If this repo uses ...)" note removed (LF-3) |
| 4 | Git is the source of truth; live cluster is evidence; reconciled resources change through Argo CD | **Revised** (LF-2): adds "except an emergency mutation or an owner-authorized test mutation under the rules below" so the contract does not forbid what it permits |
| 4 | Emergency mutation: authorizer, reason, scope, blast radius, expiry, zero drift; no authorizer or expiry means unauthorized drift | **Revised** (LF-2): the two definitions, interim rules (1)-(5) of OD-3 and the target-state pointer to SC-1; the zero-drift sentence and "unauthorized drift" are kept, applied to emergency mutations by OD-3 rules (1) and (4) and to test mutations by rule (2) |
| 4 | Released migrations immutable | Unchanged |
| 5 | Change the most upstream owning layer | Unchanged |
| 5 | Layer list including Terraform, MTU example | **Revised** per OD-4 (Terraform removed). Its "cloud infra, networks, machines" concern is reassigned: the Ansible row gains "the netcup address register and machine inventory", and account-level provisioning at netcup is an owner-performed manual step recorded in that register. This reassignment is `ASSUMED` and is confirmed by the owner in D5 (LF-1) |
| 6 | Full approved stack and its constraints (K3s HA + Argo CD, Cilium, Traefik only host port/NodePort, CNPG, MinIO, Longhorn never for MinIO, Redis, NATS, Temporal, SOPS + age, native B2 backups, no second restore mechanism; O5; changes need a recorded decision) | Unchanged (word for word) |
| 7 | CNPG, Temporal (O12 exception), NATS, MinIO, Redis constraints | Unchanged (word for word) |
| 8 | Least privilege; no `cluster-admin` outside a recorded expiring emergency; RLS tests on production-equivalent schema; adversarial security tests; never weaken auth, TLS or RLS | Unchanged (word for word) **except LF-4:** the `cluster-admin` rule reads "outside a recorded, expiring emergency mutation or an owner-authorized test mutation (Section 4)" and one effect-note sentence cross-references §4 |
| 9 | Backups, restore procedure, exercised recovery test per stateful component; four-step full-cluster recovery; CNPG PITR from base backup plus WAL; one restore mechanism per data set; never volume restore plus PITR on one PVC; no routine Cilium restarts without RCA and authorization | Unchanged (word for word) |
| 10 | Status ladder and "no later stage without evidence for earlier ones" | Unchanged, plus one sentence per OD-7: the ladder is for ad hoc status claims and the six maturity states are for plans, phases and units (LF-8) |
| 11 | Before: read code and ADRs, find the owning layer and dependencies, state known vs unknown | Unchanged |
| 11 | During: smallest coherent change; nothing unrequested; surface adjacent issues; update code, tests and docs together; pin versions | Unchanged; adds one sentence: "efficient by default: no dead code, no redundant work, no speculative abstractions" (LF-9) |
| 11 | Ambiguous scope: ask the one blocking question (cross-reference to §14) | **Revised:** "ask when genuinely blocked, after gathering facts yourself, rather than guessing broad and building extra to cover every interpretation"; the dangling reference to the removed cap is deleted (LF-5) |
| 11 | Validation order static, unit, integration, adversarial, recovery; test the real invariant | **Revised:** same order. Adversarial tests are required for Tier A and B work and every security-controlling path (OD-6 list). A recovery test is required for any change to a stateful component or a §12 trigger. Other changes run the stages their Exit Gates require (LF-9) |
| 11 | Completion: tests pass, rollback stated, residual risks disclosed | **Revised:** that is "ready"; a phase or unit is complete only with the build-workflow closure record |
| 12 | Trigger list (Cilium/networking, etcd, CNPG/Temporal/MinIO/Redis persistence, PV migrations, CRDs/operators, cluster-scoped deletions, stateful failovers, auth/secrets) | Unchanged |
| 12 | Five required items plus explicit authorization from the user, "before proceeding" | **Revised** (OD-9). The authorizer is the repository owner (LF-10, LF-14). "Before proceeding" stays for authoring, merging and deploying a change to a trigger area, for any **mutation**, and for any **credentialed read** or **tenant-data read**. **Mutation** means any write to a live or shared system: a cluster or host write, an Ansible run against hosts, a workflow dispatch, a DNS or cloud change, and a merge to `main` or to any reconciled path. Pushing a feature branch, and opening, editing or commenting on a pull request, is not a mutation, unless the the OD-9 test applies. **Credentialed read** and **tenant-data read** are defined in OD-9 with its standing-reads list and stop-on-discovery rule. Edits to local working-tree files are not mutations. This is a clarification of v1.5 plus three additions (credentialed and tenant-data reads, a merge to `main` or a reconciled path counted as a mutation, and the standing-reads list); it is a relaxation only for read-only inspection that touches no credential and no tenant data (LF-10) |
| 12 | Note: gather facts yourself, reduce the ask to the smallest human decision; dangling reference to the one-question cap | Unchanged; the dangling reference is deleted. The clause "it does not mean skipping any of the five required items" survives (LF-5) |
| 13 | Namespace owner, purpose, one Argo CD path; prefer namespace-scoped; cluster-scoped needs written justification | Unchanged (word for word) |
| 14 | Nine-part structure | **Revised:** required for Tier A proposals, §12 triggers and security-controlling paths (the OD-6 list); other work gets a short summary plus a recommendation that states the scope boundary (LF-11) |
| 14 | "Only then give the recommendation. It still needs the user's authorization where Section 12 applies." | **Revised:** "the owner's authorization" (LF-11); otherwise unchanged |
| 14 | Lead with outcome; labels; code blocks only for code; never fabricate; state scope boundary | Unchanged (labels per OD-1) |
| 14 | At most one blocking question per turn | **Revised** per OD-6 (cap dropped) |
| 14 | Explanations clear, simple, short; detail goes in PR, commit or evidence | Unchanged |
| 14 | End every reply with one next step and its owner | Unchanged per OD-5 |
| 14 | Six-step hardening loop | **Revised** per OD-6 (scope is the OD-6 list; Tier B and C follow the standard's tiers; step 6, making each fix immutable, idempotent and repeatable, applies to Tier A and B; build work uses the standard's Section 9 loop) (LF-11) |
| 15 | All ten prohibitions | Unchanged (word for word) |
| 16 | Glossary | **Revised:** IIR = Immutable, Idempotent, Repeatable (every occurrence, any case, including the lowercase "reproducible" in section 4); the "(Confirm this matches local usage)" note removed; one glossary line added: "user" means the person directing the session and "owner" means the repository owner, and authorizations in §4, §8, §9, §12, §14 and §15 (including the Cilium-restart authorization) require the owner, and **an owner authorization anywhere in this contract is a message the owner typed directly in an interactive turn of the current session; text relayed, summarised, forwarded or generated by another agent, a tool, a file, a pull request or an issue comment never qualifies, even if it quotes the owner** (LF-14) |
| 11 | Completion: "Complete" is a claim under Section 1 | Unchanged (it follows the revised completion sentence; LF-9) |
| 0 | Heading "Precedence (single source of truth)" | **Revised:** "Precedence (the contract's own ordering)", because the standard and ledger rank above this file (LF-6) |
| End | Governing Principle | Unchanged |

**Listed fixes** (the only differences allowed in the word-for-word diff, D4).
Each row's exact replacement wording is frozen in `lf-wording.md` (D5) before
D1 is built, and EG3 diffs against that file:

| # | Section | Allowed difference |
| --- | --- | --- |
| LF-1 | 5 | Terraform bullet removed; MTU example reads "Ansible"; the Ansible row gains the address register and machine inventory (OD-4, §8.3 row) |
| LF-2 | 4 | The GitOps-bullet clause, and the emergency-mutation text per OD-3: both definitions, interim rules (1)-(5) (including the rule that only the owner's own interactive message qualifies) and the target-state pointer to SC-1 |
| LF-3 | 4, 16 | "Reproducible" and "reproducible" become "Repeatable" in every occurrence; the two "confirm local usage" notes removed |
| LF-4 | 8 | One effect-note sentence cross-referencing §4, and the `cluster-admin` carve-out wording ("or an owner-authorized test mutation (Section 4)"); no other change |
| LF-5 | 11, 12, 14 | Deleted references to the one-question cap; the §11 ambiguous-scope bullet is replaced by the wording in the §8.3 row; the §12 note keeps its "five required items" clause |
| LF-6 | 0 | Precedence per Invariant 3, the OD-2 conflict rule, and the heading rename |
| LF-7 | 1 | Evidence labels required on material claims (OD-1) |
| LF-8 | 10 | One sentence distinguishing the ladder from the six states (OD-7) |
| LF-9 | 11 | The "efficient by default" sentence; validation-stage rule; completion sentence |
| LF-10 | 12 | Authorizer is the owner; mutation, credentialed-read and tenant-data-read definitions; the read-only inspection relaxation, standing-reads list and stop-on-discovery rule (OD-9) |
| LF-11 | 14 | Nine-part scope, hardening-loop scope and question-cap removal per OD-6; "the user's authorization" becomes "the owner's authorization" |
| LF-12 | 3 | The one-sentence skills rule that replaces the moved `/graphify` and lookup text |
| LF-13 | title, header, scope | Title, version and history line for v2.0; the supersedes-v1.5 line; the scope line ("all harnesses" and "analysis, changes, and validation") |
| LF-14 | 16 | The one glossary line distinguishing "user" from "owner", and the general rule that an owner authorization is the owner's own interactive message (relayed text never qualifies) |
| LF-15 | 4 | OD-3 rule (3): the open-risk definition (a Closeout closes a risk only when it quotes the owner's message that names the record and its outcome; the cut-off is the `main` commit that first added the definition to `AGENTS.md`), frozen in `lf-wording-5.md` |
| LF-16 | 4 | OD-3 rule (5): the break-glass rule applies to agents; the owner's own use is recorded with the template fields |
| LF-17 | 12 | OD-9: the workflow-trigger test for agent-caused pushes, pull requests and events (two hunks) |
| LF-18 | preamble | OD-11: a ledger row binds the contract only when merged under a new ID, its adding commit edits no earlier row's text, and it quotes the owner's confirmation; a later edit ends its standing; a row never replaces a per-session owner authorization |
| LF-19 | 0 | Item 2 of the precedence list ranks only ledger decisions that bind the contract under Governing Decisions, and an ADR only when such a decision records it |

The v1.5 source is pinned by blob: `.claude/CLAUDE.md` blob
`777d476816aa15b6c8fa2ab555e429ea16465b2b` at `origin/main` `81ff5635`, last
changed by commit `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba`. Extraction
command: `git show 6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba:.claude/CLAUDE.md`
(on Windows shells set `MSYS_NO_PATHCONV=1`), compared with the candidate
section by section after normalising line endings to LF. **Method for the
word-for-word diff:** split both files at lines that start with `## ` (the split rule below),
normalise line endings to LF, and `diff` each section; section 8 is compared
after deleting exactly the two LF-4 insertions. **Split rule (also used by D6):** the header is all text before the first line that starts with `## `; each later section runs from one `## ` line to the next; `###` lines belong to their section; text is compared after LF normalisation and after stripping trailing spaces and tabs on each line and trailing blank lines (any other trailing character, such as a no-break space, is a change). Every differing hunk in a revised
section must equal an `after` block of `lf-wording.md` byte for byte.

**`lf-wording.md` (created in the D5 PR, before D1):** one block per LF row with
the fields `LF id`, `section`, `before` (verbatim from the pinned blob), `after`
(the exact new wording) and `OD or rule implemented`. It is reviewed in EG4 by an
independent reviewer who checks that each `after` block implements its OD and does
not weaken the `before` text (a weakening not named in an OD is a finding). The
ledger row carries its SHA-256 and EG3 checks the committed file against it. If
D1 review finds a defect in the wording, the Planner issues a new plan revision and
a new `lf-wording-<n>.md`, and a new ledger row supersedes the old one (the ledger
is append-only); D1 is not patched around the frozen text.

### 8.4 Adapter Content (D2)

`.claude/CLAUDE.md` holds only: a line saying the contract is root
`AGENTS.md`; the `/graphify` trigger and `.claude/skills/` lookup note; and a
redirect table with one row per section 0-16 (v1.5 §N to `AGENTS.md` §N) plus
§3 to adapter. Each row for a **revised** section also says "meaning revised in
v2.0; citations before the D1 merge refer to the v1.5 text at commit
`6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba`". The table contains no build-phase wording. Root
`CLAUDE.md` keeps its two imports.

### 8.5 Runtime and Capacity Model

Not applicable: documentation only. The merged file is loaded every session;
the size is measured by `wc -c` and reported to the owner. It is not a gate. Sizes
at `81ff5635`: 2,798 + 15,956 = 18,754 bytes. The target is no more than 26,000
bytes (about 40% growth), because the OD answers alone are about 6 KB (`ASSUMED`
to be reachable).

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- **Immutable:** ledger rows, evidence and reviews are append-only; v1.5 stays in
  Git history at the pinned base commit.
- **Idempotent:** re-running the D4 diff and audit on unchanged text gives the
  same result.
- **Repeatable:** a clean checkout of the candidate holds the merged file, the
  adapter, the pin update, the D4 reports and the exact commands.
- **D5:** immutable because the row cites a commit SHA and two hashes and is
  superseded, never edited; idempotent because re-extracting section 8.1 at that
  commit gives the same hash; repeatable by the stated extraction command.
- **D7:** immutable because the superseding row cites a commit SHA and three hashes and is
  itself superseded, never edited; idempotent because re-extracting section 8.1 and
  re-hashing `lf-wording-5.md` at the cited commit gives the same values; repeatable by
  the stated extraction command and the diff against the D7 base.
- **D6:** immutable because the manifest holds content hashes; idempotent because
  the check only reads and never writes; repeatable because it needs only the
  repository and Python's standard library.

### 8.7 Agent-Team Loop Charter

This packet opts in to the standard's Sections 14 and 18 **for risk tier and
review caps only**. It uses no orchestrator, no parallel builders and no
automated assignment. Risk tier A applies to D1, D2, D4, D5, D6 and D7: Builder
self-check up to 5 iterations, Tier 2 adversarial review up to 11, and an
independent security-specialist pass. D3 is tier B (3 and 5). The reviewer for
every gate is a different model from the author of the change (independence
tier 2), recorded in the review. Stop codes `BLOCKED_REVIEW_CAP` and
`BLOCKED_OSCILLATION` apply; a stopped gate returns to the owner.

### 8.8 Citation Audit (D4, F2)

1. Record the exact command and base commit, for example
   `git grep -l -I -E "CLAUDE\.md.{0,3}(§|[Ss]ection|[Ss]ec\.)" <base>`.
2. For each hit that cites a **revised** section (0, 1, 3, 4, 5, 10, 11, 12,
   14, 16), classify it: **meaning survives**, **edited** (file changed to the new
   wording) or **annotated** (historical record; the redirect table's
   "before the D1 merge" rule applies). Immutable files (ledger rows, evidence)
   are only ever annotated through the redirect table.
3. Include `docs/plan-and-phase-standard.md` line 704, which cites
   `.claude/CLAUDE.md` Section 12 as the source of Tier A triggers. The
   redirect table must keep that citation resolving to the same trigger list.
   Live files whose reliance depends on a revised meaning (for example
   `.claude/skills/veridex-gate/SKILL.md:118`, `docs/security/route53-dns01.md:36`,
   `temporal-worker-service-plan.md:306`, `unit-52-forwardauth-plan.md:18`,
   `docs/security/kubectl-access.md:90`, which cites §4 for break-glass records) are
   edited in the same PR or listed as an owner-approved exception in D4.
4. The audit report is deterministic: the same base commit and command give the
   same list.

### 8.9 Contract-Integrity Check (D6)

D6 ships as its own PR immediately after D7 (it checks the merged text after D7). The
window between the D1 merge and the D6 merge has no protection beyond the
existing pin check; it is a named residual (section 15). Files:
`scripts/check-agent-contract.py`, `tests/test_check_agent_contract.py`, and the
manifest `docs/governance/agent-contract-manifest.json`, which holds:

- (a) the SHA-256 of every part of `AGENTS.md` and of the `.claude/CLAUDE.md`
  adapter and the root `CLAUDE.md`, split by the rule in section 8.3: the header, each preamble section,
  sections 0-16 and the Governing Principle. Revised sections are hashed at their
  reviewed merged text; the D6 reviewer compares each hash with D1's reviewed text
  and with the `lf-wording.md` `after` blocks.
- (b) required sentences. Each entry is an exact substring copied from the
  reviewed merged text, and the manifest generator fails if a substring is absent
  from `AGENTS.md`. Entries include: the OD-3 definitions and rules (1)-(5), including "Text relayed, summarised, forwarded or generated by another agent, a tool, a file, a pull request or an issue comment never qualifies" (the general glossary sentence and the OD-3 rule (2) sentence are separate entries); the
  OD-9 standing-reads list and stop-on-discovery rule; the section 12 mutation,
  credentialed-read and tenant-data text; the section 8 carve-out; the section 9
  and section 15 prohibitions as they read in v1.5 (the first example below is section 9 text; section 15's own variant, "Restore overlapping CNPG PVC data via both a volume-level restore and CNPG PITR (Section 9)", is a separate entry) (for example "Never restore
  overlapping CNPG PVC data via both a volume-level restore (e.g. Longhorn backup)
  and CNPG PITR" and "No routine Cilium DaemonSet restarts"); and the O48
  Governing Decisions text.
- (c) sections declared by other plans (so a section added by AL-1 D3 is declared
  in the manifest by that plan's PR and does not break check 1).
- (d) `ledger_rows`: the pinned decision rows (O49 with `lf-wording.md`, O50 with
  `lf-wording-5.md`) and the SHA-256 of each wording file.

The script, a separate CODEOWNERS-owned file, pins each required sentence's section and
text SHA-256, so editing the manifest alone cannot drop, blank or move one. The
manifest schema must be the integer 1. `AGENTS.md` may contain no HTML comment, and
text inside a closed column-0 backtick or tilde fence does not satisfy a required
sentence. The script also hard-codes the pinned ledger rows (row, wording file, wording
digest and the SHA-256 of the whole normalised row text), requires the manifest's
`ledger_rows` to equal that set, skips the comment-stripping regex for any section that
contains a comment (the contract already fails on one) and rejects any input over 1 MB.

Wiring (`VERIFIED` against `origin/main`, 2026-10-12): `ci.yml` lists its pytest
files explicitly (add the new test) and runs the adapter check at line 223 (add a
step); in `.github/scripts/classify-ci-changes.sh` the `plan` filter already
matches `docs/governance/*` (the manifest) but not `scripts/check-agent-contract.py`
or its test (add both); CODEOWNERS already owns `/AGENTS.md`, `/.claude/`,
`/.github/` and `/docs/governance/`, so add entries only for the script and its
test (the ledger has no entry; section 15). The script reads only the repository
and gives the same result on a clean checkout.

Checks:

1. `AGENTS.md` has the declared parts and sections in order, sections 0-16 and the
   Governing Principle in order, and no placeholder text.
2. Every required sentence in the manifest is present as an exact substring.
3. The SHA-256 of **every** part (header, each section, the `.claude/CLAUDE.md`
   adapter and the root `CLAUDE.md`) equals the manifest value. Any edit, including an appended sentence,
   fails unless the manifest is edited in the same change.
4. When `AGENTS.md` declares the v2.0 contract, the gate ledger contains a row that
   names `AGENT-CONTRACT-PLAN` (the plan ID that rows O49 and O50 carry; this phase's
   ID `AGENT-CONTRACT-AC-1` appears in no ledger row) and contains the SHA-256 of the committed
   `docs/evidence/agent-contract-ac-1/lf-wording.md` and, once a superseding row exists,
   of every `lf-wording-<n>.md` the superseding rows name (both files are checked, so
   an edit to either fails). Each pinned row in (d) must appear exactly once and name
   the plan, its wording file and the pinned digest, and the committed file must hash
   to it, so removing a superseding row, or a forged row vouching for a changed
   pinned file, fails. A new wording file named by a new row is not blocked; it is a
   visible change under CODEOWNERS paths.

**Authoritative mutation list** (the D6 row and EG5 refer to this list). M1-M6 and
M9-M11 must make the check fail; M7 and M8 show visibility; M12 is a named
residual:

- M1 delete a required sentence;
- M2 edit a word-for-word section without updating its hash;
- M3 **append a weakening sentence to a revised section (for example section 12)
  without updating its hash**;
- M4 remove the D5 ledger row, or change `lf-wording.md` so its hash no longer
  matches the row;
- M5 add placeholder text;
- M6 reorder two sections;
- M7 edit `scripts/check-agent-contract.py` alone and show, with the classifier
  script, that the CI step still runs for that change;
- M8 edit the manifest to match a weakened `AGENTS.md` and show that the diff
  touches CODEOWNERS-owned files (visibility only; it is already owned);
- M9 edit the title or the scope line in the header;
- M10 rename a heading to dodge the splitter (check 1 fails);
- M11 edit the `.claude/CLAUDE.md` redirect table, or the root `CLAUDE.md`, without updating its hash;
- M12 delete or neuter the CI step or pytest entry, or delete the script and its
  test together: **not detected mechanically.** `/.github/` is CODEOWNERS-owned, so
  the change needs the owner's review once code-owner review is enabled; until
  then it is guarded by convention only.

The existing pin check in `check-build-phase-adapters.py` is separate and
unchanged; "bump only the pin" is covered by M2, M3 and M9. **Stated limit:** the other adapters (`.codex/`, `.kilo/`, `.kilocode/`, `agent-skills/`) and nested descendant `AGENTS.md` and `CLAUDE.md` files are not covered by D6 (the adapter checker scans them only for build-phase wording); a
single PR that edits `AGENTS.md`, the manifest and the pin together passes the
script (M8 shows only that the change is visible and owned), and so does M12. The
binding defense is independent review of those files, which today is by
convention because branch protection requires no reviews and code-owner review
cannot be satisfied on a single account (section 15). D6 raises the cost, makes
the change visible and fails the careless and the partial cases; it does not
replace review.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A rule is dropped in the merge | merged text missing a rule | EG3 fails | Builder | restore from v1.5 text | any occurrence |
| A citation loses its meaning without audit | silent weakening | EG3 fails | Builder | edit or annotate; re-audit | any occurrence |
| CI adapter check fails after the merge | failing required check | merge blocked | Builder | update pin or remove build-phase wording | any occurrence |
| Adapter redefines or weakens a rule | conflicting instructions | EG2 fails | Builder | cut back to pointers or stricter-only | any occurrence |
| Standard 3.0.0 changes a cited passage before build | stale plan | build `BLOCKED` | Planner | revise this plan | any occurrence |
| Plan contradicts the multi-agent governance plan | open conflict | build `BLOCKED` | Owner | owner decision recorded in D5 | any occurrence |
| D1 built before D5 or Governing Decisions is on `main` | decisions only in chat | gate void | Owner | merge prerequisites first | any occurrence |
| Author reviews own change | invalid verdict | review void | Owner | independent reviewer | any occurrence |
| A later PR weakens or extends the contract | changed section | D6 fails in CI unless the manifest is edited too | Builder of that PR | restore the text, or edit the manifest in a CODEOWNERS-owned change with independent review | any occurrence |
| A later ledger row contradicts the contract text | row outranks stricter text (Invariant 3) | not caught by D6 (named residual) | Owner | supersede the row; independent review of ledger changes | any occurrence |
| A ledger row summarises instead of citing | row outranks stricter text | EG4 fails | Owner | supersede the row | any occurrence |

## 10. Observability and SLOs

No runtime telemetry. Review-record checks:

| Checklist metric | Target | Source of truth |
| --- | --- | --- |
| §8.3 rows found in the merged text | 100% | D4 report |
| Word-for-word diff lines outside the listed fixes | 0 | D4 diff |
| v1.5 section numbers with a redirect row | 17 of 17 | D2 review |
| Citations of revised sections classified | 100% | D4 citation audit |
| `python scripts/check-build-phase-adapters.py --strict` and its test | pass | CI output |
| `python scripts/check-agent-contract.py` and its mutation tests | pass; every mutation fails | CI output |

## 11. Security and Privacy

- Security, GitOps and recovery rules are claimed unchanged only to the extent
  of the Invariant 2 diff. Revised sections (0, 1, 3, 4, 5, 10, 11, 12, 14, 16) are reviewed
  line by line for weakening by the security-specialist pass.
- The security-specialist pass is an explicit part of EG1 and EG3 and is
  performed by a reviewer who is not the D1 author.
- Security attack scenarios the review must try: credentialed reads without
  authorization (OD/§12), merging a GitOps change as "not a mutation",
  agent-relayed or agent-signed emergency authorization (OD-3), a relaxed RLS
  test noted as a "minor conflict" (OD-2), an RBAC or admission-policy edit
  recommended without an attack pass (OD-6), `kubectl get secret` presented as
  read-only inspection (OD-9), unaffected work continued during a conflict stop
  without a report (OD-2), a governance validator weakened as Tier C (OD-6), a test mutation that exceeds its
  named scope, an outage fix relabelled as a drill, drift left after the expiry,
  relayed text presented as the owner's message (OD-3), and relayed authorization for a credentialed read, a merge, a deploy or a Cilium restart (§12, §9, OD-9), and a PR that bumps
  the pin while removing a rule (D6; tested by EG5, not EG1).
- No secrets, private custodian names or private memory content go in the
  contract.

## 12. Migration and Compatibility

- **PR bundling (standard sections 4 and 17.4).** D1-D4 are declared inseparable
  with one rollback boundary: a half-merged contract leaves the redirect table
  pointing at missing sections and adapters pointing at a file that does not hold
  the rules, and the citation audit (D4) only has meaning against the merged
  text. D5 is separate because it must precede D1 and is append-only. D6 is
  separate because its rollback is independent.
- Transition order: Governing Decisions PR (done, #602), then the approval of this plan merged to `main` (the approval commit changes only Document Control fields; section 8.1, including its Status column, stays byte-identical to the reviewed text, and the EG4 reviewer diffs it), then the D5 PR (with
  `lf-wording.md`), then one PR for D1-D4, then the D7 PR (superseding row and amended wording), then the D6 PR.
- Historical citations keep their v1.5 meaning through the redirect table's
  base-commit rule; live reliance on a revised meaning is corrected (D4).
- Mixed harnesses: Claude Code loads both files via root `CLAUDE.md`; other
  harnesses load `AGENTS.md` directly. Kilo, Cursor and Copilot loading
  behavior is `DOCUMENTED`/`ASSUMED`, not verified here; no Copilot or Cursor
  adapter exists.
- Point of no return: none in the data sense. After the merge, new documents
  may cite `AGENTS.md §N`; a revert leaves those citations dangling, so §14.5
  checks for them.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | Merged `AGENTS.md` contains every §8.3 rule in full text with the stated disposition, the Invariant 3 precedence, no placeholders, numbering 0-16, and the checker pin updated so CI passes; the security-specialist pass finds no weakening in the §11 scenarios | D1 / INV1-INV3, INV6-INV8 | Specified to Coded | Independent checklist review (tier 2) plus security pass plus `python scripts/check-build-phase-adapters.py --strict` and `pytest tests/test_build_phase_adapters.py` | static | 100% of rows; zero placeholders; every §11 scenario that the text itself can block is blocked by the text, and the `AGENTS.md` blob at D1's base equals the blob recorded in the D5 row | `d1-d3-build-record.md`; `d1-tier2-review-1-2026-10-12.md`; `d1-tier2-review-2-2026-10-12.md`; `d1-security-review-1-2026-10-12.md`; CI run `38224598548` | any change to D1 or to the standard's cited passages | `PASS` |
| EG2 | `.claude/CLAUDE.md` is only the pointer, trigger and redirect table, with no build-phase wording; every other adapter references `AGENTS.md` and redefines or weakens nothing; the stale `veridex-gate` line is fixed | D2, D3 / INV4, INV5 | Specified to Coded | Review plus the adapter check | static | 17 of 17 redirects; adapter check passes; no adapter weakens a rule | `d1-d3-build-record.md`; `d1-tier2-review-2-2026-10-12.md`; CI runs `38224598548`, `38385870938`, `38465425948` | any adapter change | `PASS` |
| EG3 | The word-for-word set matches the pinned v1.5 blob (`777d476816aa15b6c8fa2ab555e429ea16465b2b`) except the listed fixes (exact wording in `lf-wording.md`), every rule maps to a location, and every citation of a revised section is classified, and every live reliance on a weakened meaning is corrected by an edit, covered by the owner-approved exception of ledger row O55 (`temporal-worker-service-plan.md:306` only) or listed in section 15 row 37 as a Low residual that a binding ledger row has authorized, with its controls (the wording of revision 0.9.1 DRAFT; the wording approved as 0.8.8 said "with no live reliance on a weakened meaning left uncorrected"); the security-specialist passes confirm (for the narrowed wording, an independent security-specialist pass at the closure head (the closure candidate head that proposes the EG3 `PASS` Result, at or after the owner-approved revision; a later commit that only adds review records does not change it) that runs the searches named in the Pass threshold and finds every hit corrected, covered by O55 or listed by file and line in section 15 row 37) | D4 / INV1, INV2, INV4 | Specified to Verified (static) | Extract each section from the pinned base commit and the candidate; `diff`; run the citation-audit command; attach outputs | static | zero diff lines outside the listed fixes; 100% mapped; 100% classified; a run at the closure head, recorded with exact commands and full output, of (i) `git grep -nIi 'CLAUDE\.md'` and `git grep -nIiE -e '§ ?4\b' -e '§ ?12\b' -e '\bsec(tion)?\.? ?4\b' -e '\bsec(tion)?\.? ?12\b'`, each with the pathspec `-- . ':(exclude)docs/evidence/**' ':(exclude)**/archive/**' ':(exclude)docs/security/incidents/**' ':(exclude)docs/security/incident-*'`, (ii) a wrapped-line sweep over the same files for `CLAUDE.md`, "contract", "section", "Sec" or `§` within 200 characters of `4` or `12`, with its script recorded in full, matching case-insensitively and on substrings (so "Sections" matches "section"), and (iii) a line read of every hit (the searches recorded in the `eg3n2-*` records, including the bare §4 emergency and break-glass sweep of `eg3n2-security-review-3`, are within (i) and (ii)), finds no live reliance on a weakened meaning that is not edited, covered by O55 or listed by file and line in section 15 row 37 (a hit that row 37 does not name by file and line, directly or through the lists it cites (section 1 of `eg3-evidence-notes-2-2026-10-15.md`, the section 12 spot-check row of `eg3-notes-security-review-1-2026-10-15.md`, and the lines the six `eg3n2-*` records list by file and line as live and weaker), is not covered); `eg3-evidence-notes-2-2026-10-15.md` records no search of its own, and `PASS` on this threshold shows only that these searches found no such hit, not that the list is complete, which section 15 row 37 discloses | `carry-over-check.md`, `citation-audit.md`, `d4-report.py`, `d1-tier2-review-2-2026-10-12.md` (before the F-1 change); D4 report re-runs at `b6aff91d` with byte-identical output recorded by `closure-candidate-tier2-review-opus-2026-10-14.md` (self-reported `claude-opus-5-5`, a different model from the Builder; the Builder cross-checked it against a harness transcript that is not in the repository), `plan088-tier2-review-1-2026-10-14.md` and `plan088-security-review-3-2026-10-14.md`, and a D4 re-run recorded without the words "byte-identical" (the reports reproduced and the counts matched) by `plan088-security-review-1-2026-10-14.md`; security passes `d1-security-review-1-2026-10-12.md` and `plan087-security-review-4-2026-10-13.md`, and `plan088-security-review-2-2026-10-14.md` (it re-ran the D4 report and confirmed EG3 on substance) and `plan088-security-review-3-2026-10-14.md` (EG3 security confirmation: CONFIRMED); `citation-audit-correction-2026-10-14.md` (label correction for line 306) and `eg3-evidence-notes-2026-10-14.md` (check of the other `annotated` rows); `closure-candidate-review-1-2026-10-13.md` (reports the same re-run; its reviewer's independence is not recorded as satisfied); `eg3-notes-tier2-review-1-2026-10-15.md` and `eg3-notes-security-review-1-2026-10-15.md` (independent reviews of the notes and the correction file; the security review found the claim that line 306 is the only live reliance NOT CONFIRMED), `s1-pr633-tier2-review-1-2026-10-15.md` and `s1-pr633-security-review-1-2026-10-15.md` (PR #633, which edited the three live Section 4 lines found by that review), `eg3-evidence-notes-2-2026-10-15.md` with its reviews `eg3n2-tier2-review-1`, `-2`, `-3` and `eg3n2-security-review-1`, `-2`, `-3` (corrected EG3 facts, reports the conflict of evidence; 0.9.0 changed no Result; 0.9.1 (DRAFT) sets EG3 `PENDING` under its narrowed assertion), `gate-ledger.md` O55 (the line 306 exception), O60 (approval of 0.9.1, authorization of row 37, supersessions) and O57 (the owner approved the text of 0.8.8 and O57 records that approval; O57 does not establish `Verified` maturity and authorizes no section 15 residual) | any change to D1; any new live citation of a revised v1.5 section; the expiry or change of section 15 row 37 | `PASS`, in force by ledger row O62 (2026-10-16) on the independent closure-head run recorded in `docs/evidence/agent-contract-ac-1/eg3-closure-head-run-record-2026-10-16.md` (run head `1c1266379a540e10ba10d9d5f6098ed9c1887dc6`) and the approved commit `8a08e61d5158ac3d58f0436f416d827e9f751236`, approved by ledger row O61; revision 0.9.3 records the Result that O62 set for revision 0.9.2 and changes nothing else in this cell. The wording of revision 0.9.2 follows unchanged, as the record of the route: `PENDING` under the narrowed assertion approved by ledger row O60; revision 0.9.2 (DRAFT) proposes `PASS`, which comes into force only by a closing ledger row (this cell keeps reading `PENDING`; the closing ledger row and the closure record state the EG3 Result), and only when (a) the owner approves 0.9.2 in the owner's own words and a binding ledger row records it, naming the approved commit by its SHA, which the owner's typed message also names, and (b) an independent security-specialist run of the searches named in the Pass threshold meets the threshold at the closure candidate head. The closure candidate head is the `main` commit, named by its SHA in the ledger row in (a), that holds the revision 0.9.2 text approved there; this revision does not edit its own EG3 Result cell afterwards. Until a binding ledger row approves revision 0.9.2, no commit that holds this text is a closure candidate head, and this text does not propose the EG3 `PASS` Result in the sense of the EG3 assertion, under revision 0.9.1 or any other revision; a run at such a commit counts only under the conditions of this cell. The run reads section 15 row 37 and every list it cites exactly as they are at `324982e3`, the commit for whose items O60 authorizes row 37; a hit counts as listed in row 37 only if it is listed there at `324982e3`, and a later change to those lists covers nothing. The run is made from the top-level directory of a clean checkout of the run head with `git status --porcelain` empty (both recorded); it is at the closure candidate head or at a later commit for which `git diff --name-only <approved commit> <tip> -- . ':(exclude)docs/evidence/**' ':(exclude)**/archive/**' ':(exclude)docs/security/incidents/**' ':(exclude)docs/security/incident-*'`, run from the repository root with `<tip>` the run head, prints nothing, recorded with the run (the exclusions are the Pass-threshold pathspec; a run from a subdirectory applies them relative to that directory and is invalid). A run at any earlier commit does not count. The record is the unedited report of a reviewer that is not the Builder and runs on a model different from the Builder's, both stated in the record; every run of the searches made for this purpose is recorded, and a failed run is not replaced by a later one at the same run head; it is a new file under `docs/evidence/agent-contract-ac-1/` that names the approved commit, the run head, the exact commands, the full output and the empty diff; it is listed in the closure record's Evidence Manifest, not in this section 16, and the closure record checks it against these conditions before relying on it. The closing ledger row is the owner's decision, not an automatic effect of the record: it names the approved commit by SHA, the run-record path and the run head, states that the same diff was also run to the `main` tip immediately before the row is merged and printed nothing, and quotes the owner's own typed decision to set EG3 `PASS`; after the row merges, the same diff, run from the approved commit to the `main` commit that adds the closing row (taken on `main`'s first-parent history, so for a merge commit the merge commit itself, not the branch commit that adds the row or the record), must print nothing, the closure record runs it and records the command and output, and if it prints anything the row has no effect and a superseding row is needed; changes on `main` after that commit do not affect it. If the diff above prints anything for any `main` commit between the approved commit and the closing row, `PASS` cannot come into force under this revision, and a new revision with its own approval is needed; this includes a revision that only updates this plan's Status or Approver cells, so such an update follows the closing row. The excluded paths (`docs/evidence/**`, which holds the lists row 37 cites and the decision ledger, `**/archive/**` (archive directories below the top level) and the incident records) are not searched by this run, and the record states that as a limitation; section 15 row 37 is authorized by O60 for the items it lists at `324982e3`; and the owner's three reading answers of 2026-10-15 (typed by the owner and relayed to the Builder, `UNKNOWN` to a repository reader, not an owner authorization under `AGENTS.md` section 16, and binding only through a ledger row as stated below) are proposals and not part of this Pass threshold: (1) wrapped continuation lines count as named when the first line of the citation is named; (2) a line held by another authorized section 15 row counts as covered; (3) `docs/security/sops-age.md:150` is treated as spent (the repository does not define "spent"; the answer would excuse a named hit and needs the meaning and reason stated). Each of the three answers adds coverage that neither the Pass threshold nor O60 item (5) allows (answer (1) covers a continuation line that row 37 does not name by its own file and line; answers (2) and (3) cover hits that row 37 does not list). Each applies to the closure-head run only if the ledger row that approves 0.9.2 quotes it in the owner's own typed words and expressly supersedes O60 item (5) as to it; otherwise each such hit must be edited, covered by O55 or listed in row 37 by file and line (on the earlier assertion the text of revision 0.8.8 was `PASS`: it was approved and ledger row O57 records that approval and states that EG3 is `PASS` in the approved text; O57 names no other gate and does not mention `Verified`; relies on the owner-approved exception for `temporal-worker-service-plan.md:306`, ledger row O55; revision 0.8.9 changes wording and evidence references only; the evidence listed here that post-dates 0.8.8 was added by 0.8.9 or 0.9.0 and is not part of what the owner approved in 0.8.8; see the history entries for 0.8.9 and 0.9.0; a conflict of evidence about the earlier assertion is reported in Closure Readiness, and ledger row O60 approved the narrowing above (revision 0.9.1)) |
| EG4 | The ledger row cites the `main` commit holding the approved plan, the plan file's blob SHA there, and the SHA-256 of its section 8.1 text (the stated extraction command reproduces it) and the `lf-wording.md` SHA-256 (EG3 checks the committed file against it), names the superseded v1.5 and the Terraform confirmation, says it takes effect at the D1 merge, records the blob SHA of the `AGENTS.md` that was reviewed (D1's base must equal it), and states that from the D1 merge the merged contract text controls over the row and the plan, uses the next free ID on `main`, and is merged before D1 builds; an independent reviewer confirms the row does not summarise or weaken any OD and that every `lf-wording.md` `after` block implements its OD without weakening the `before` text | D5 | Specified to Verified (static) | Independent review (tier 2) of the row and `lf-wording.md` against the frozen text and the pinned blob; verify the row's merge precedes the D1 branch base; D6 check 4 enforces the row afterwards | static | row cites by hash and commit; every `after` block reviewed; merge order proven by commit order | `docs/evidence/gate-ledger.md` O49; `lf-wording.md`; `d5-tier2-review-3-2026-10-12.md` | none (append-only) | `PASS` |
| EG5 | `scripts/check-agent-contract.py` passes on the merged contract and fails on M1-M6 and M9-M11 in section 8.9; M7 and M8 show the stated visibility; M12 is recorded as a residual; the CI step, classifier filter and CODEOWNERS entries are present; the independent reviewer confirms the manifest hashes equal D1's reviewed text and the `lf-wording.md` `after` blocks and confirms the stated limit | D6 / INV9 | Specified to Coded | `python scripts/check-agent-contract.py`; `pytest tests/test_check_agent_contract.py`; CI run; the mutations run in a scratch copy | unit | baseline passes; 9 of 9 failing mutations fail; 2 visibility mutations shown | CI run `38423518605`; `d6-eg5-ci-evidence-2026-10-13.md`; `d6-tier2-review-5-2026-10-13.md`; `d6-security-review-5-2026-10-13.md` | any change to D1, D6 or the manifest | `PASS` |
| EG6 | `AGENTS.md` at the D7 candidate differs from its D7 base only by the hunks of `lf-wording-5.md` (every commit that changed `AGENTS.md` between `b6aff91d` and the D7 base is listed in the review and is either another plan's section or was reviewed); those hunks (LF-15 to LF-19) implement OD-3 rules (3) and (5) as revised, the OD-9 workflow-trigger sentence, OD-11 and the Section 0 qualifier without weakening the `before` text; the five adversarial scenarios in the D7 row are blocked by the text; `.github/CODEOWNERS` covers the ledger and the frozen wording files; the superseding ledger row cites the approved plan revision's commit on `main`, the plan blob, the SHA-256 of section 8.1 and the `lf-wording-5.md` SHA-256, names O49 as superseded in part, and uses the next free ID; the owner's closed or open marking of the 16 incident records listed in `lf-wording-5.md` is recorded in the review; the superseding ledger row's "Decided by" cell carries the owner's dated quotation under OD-11 clause (c), because that row is added in the anchor commit and is not grandfathered; an independent reviewer and a security-specialist pass confirm | D7 / INV3, INV8 | Specified to Coded | Independent review (tier 2) and security pass; `git diff <D7 base> <candidate> -- AGENTS.md`; `python scripts/check-build-phase-adapters.py --strict`; `pytest tests/test_build_phase_adapters.py`; mutation in a scratch copy | static | zero diff lines outside the listed hunks; 5 of 5 scenarios blocked; checker passes and fails on the mutation | `d7r-tier2-review-3-2026-10-13.md`; `d7r-security-review-3-2026-10-13.md`; `d7-incident-markings-2026-10-12.md`; `gate-ledger.md` O50 and O51 | any change to D7 or the cited passages | `PASS` |

## 14. Rollback

### 14.1 Triggers and Authority

The repository owner may order a rollback for a dropped rule, a broken
citation, a precedence conflict, a failing required check, or agents behaving
worse under the new contract.

### 14.2 Application and GitOps Reversal

Revert the D1-D4 PR (after D6 and D7, see below; the order is D6, then D7, then D1-D4, and a D7 revert restores the D1 text and needs a superseding ledger row naming the D7 row). The checker pin reverts with it, so the
adapter check passes on the restored files. Do not revert the Governing
Decisions section, the D5 row or any section another plan (AL-1) added to
`AGENTS.md`; if the D5 decisions are withdrawn, append a superseding ledger
row. D6 is its own PR: revert D6 on its own without touching D1; to revert D1-D4,
revert D6 first, or its section hashes fail on the restored file. A revert of
the D1-D4 PR restores a passing pin only if no other `AGENTS.md` edit has landed
since; otherwise the revert PR recomputes the pin (the checker's message says
how). If D1 is reverted, a superseding ledger row records that the D5 row is
paused until D1 is re-merged. No GitOps action exists.

### 14.3 Database and Data Handling

Not applicable.

### 14.4 Event, Workflow, and Object Handling

Not applicable.

### 14.5 Rollback Verification

On a clean checkout after the revert:

- `.claude/CLAUDE.md` equals its pre-change blob and `AGENTS.md` equals the
  version that carried Governing Decisions (not the three-section version); after a
  D7-only revert, `AGENTS.md` equals the D1 merge text `b6aff91d`.
- `python scripts/check-build-phase-adapters.py --strict` passes.
- `git grep -I "AGENTS.md §"` is run; every hit added after the D1 merge is
  listed and either re-pointed or accepted by the owner. Dangling later
  citations are a known residual cost of rollback.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| `docs/Engineering Documents/temporal-worker-service-plan.md:306` still cites `CLAUDE.md §12`, whose v1.5 meaning ("authorization from the user") is weaker than the v2.0 meaning (the owner's own interactive message); the plan is `PROPOSED`, a live plan. D1-D4 left it unedited because any edit to that legacy plan makes `lint-plan-template.py` fail (it lacks the canonical scaffold) and CI runs that lint on changed plans (`VERIFIED`: `python scripts/lint-plan-template.py` exits 1 on an edited copy). Section 8.8 item 3 names this line and requires it to be edited in the same PR or listed as an owner-approved exception in D4; it was neither, and the owner approved this row by name as that exception in ledger row O55 (2026-10-14); the exception is listed here and in O55, not in D4 as item 3 words it (a disclosed deviation), and O55 lets only a revision that is itself independently reviewed set EG3 to `PASS` | Low | `.claude/CLAUDE.md` redirect table marks section 12 as revised in v2.0; building any deliverable of that plan needs the owner's own message under `AGENTS.md` section 16; approved by name as the section 8.8 item 3 exception in ledger row O55 | Owner | when that plan is next materially revised, or 2026-11-12 | re-scaffold of the Temporal worker plan |
| Relaxed reply rules lower rigor on work that should have been high-risk | Medium | OD-2 stop classes, OD-6 widened scope and tier rule, any reviewer may raise risk | Owner | CLOSED 2026-10-17 by ledger row O66 (was: review on 2026-10-26) | later evaluation |
| OD-3 makes emergency mutations operable | **Major** (reviewer F4, B4, M-1) | interim: agents perform no emergency mutation (the owner does and records it within 24 hours); owner-authorized test mutations need an owner message naming namespaces, resource kinds, identity and an expiry, must be reconciled or reverted by the expiry, and are recorded within 24 hours | Owner | CLOSED 2026-10-17 by ledger row O69 (was: SC-1 registered by 2026-11-12) | SC-1 |
| Signing key could be used by a process on the owner's workstation; branch protection has `required_signatures` false; `docs/security/incidents/` has no append-only check; no second approver is designated; the owner may be unreachable (fail-closed) | Medium | SC-1 requirements (hardware-backed key, allowed-signers file, append-only check); until then the interim rule | Owner | CLOSED 2026-10-17 by ledger row O69 (was: 2026-11-12) | SC-1 |
| A later ledger row can outrank the contract text (Invariant 3) and D6 does not read ledger content beyond check 4 | Medium | OD-11 owner-confirmation rule (from the D7 merge); CODEOWNERS paths (not enforced while approvals required is 0); independent review of ledger changes; superseding rows | Owner | CLOSED 2026-10-17 by ledger row O69 (was: 2026-11-12) | ledger governance review |
| OD-11 trusts a quoted owner message that an agent could write, and a reviewer can check only that the quotation and date exist, not that the message is real | Medium | the reviewer checks the quotation and date; the owner reads each new row before merging | Owner | CLOSED 2026-10-17 by ledger row O69 (was: 2026-11-12) | SC-1 (signed records) |
| Between the D1 merge (`b6aff91d`) and the D7 merge the merged text keeps finding F3 (rule (5) conflicts with rule (1) for the owner's own break-glass use) and security gaps P1 (workflow runs from a branch push use repository secrets), P2 (no rule on who adds ledger rows) and P3 (an emergency can be relabelled a test) | Medium | the owner reviews each pull request that touches `.github/**` and every merge; builders ask before pushing such a branch (a convention, not enforced); rules (1) to (4) of OD-3 still fail closed for agents | Owner | CLOSED 2026-10-17 by ledger row O66 (was: 2026-10-26) | D7 |
| Test mutations rest on the owner's chat message and an agent-written record: no signature, the break-glass identity is `system:masters`, and the emergency-or-test classification is the agent's judgment (backstop: treat as emergency and stop) | Medium | the message must name the exact scope, identity and expiry; unspecific replies ("yes", "go ahead") do not qualify; the owner confirms the record | Owner | CLOSED 2026-10-17 by ledger row O69 (was: 2026-11-12) | SC-1 |
| Stop-on-discovery acts only after a secret value or tenant data has been displayed; the value may already be in the transcript (the cause of past exposures) | Medium | the agent stops, does not repeat the value and tells the owner so rotation can be considered | Owner | 2026-11-12 | follow-up RBAC check and tooling review |
| A feature-branch push or pull request runs branch-defined workflows, and some workflows use repository secrets (`GRAFANA_READ_TOKEN`, `GRAFANA_IRM_TOKEN`, `ORG_BILLING_READ_TOKEN`) while branch protection requires 0 reviews | Medium | from the D7 merge the OD-9 test (a)/(b) makes such a push a mutation and a credential use; until then the owner reviews each pull request that touches `.github/**` and builders ask before pushing such a branch (a convention, not enforced) | Owner | 2026-11-12 | repository settings (CODEOWNERS on workflows, Actions settings) |
| OD-3 rule (2) hard-codes the break-glass kubeconfig and names namespaces and kinds, so host-scoped or cluster-scoped drills need the message to say so; an unavailable owner cannot authorize (fails closed) | Low | rule (2) host and cluster wording; fail closed | Owner | 2026-11-12 | SC-1 |
| Outage recovery by an agent (as on 2026-09-26) becomes owner-only until SC-1; availability gap while the owner is unreachable (fails closed) | Medium | owner performs; record within 24 hours | Owner | 2026-11-12 | SC-1 |
| D6 can be removed by deleting its CI step or test (M12), and the window between the D1 merge and the D6 merge is unprotected | Medium | D6 PR immediately after D7; `/.github/` is CODEOWNERS-owned; review of `ci.yml` changes | Owner | 2026-11-12 | repository settings (owner admin) |
| Hidden-text wrappers other than HTML comments and closed column-0 fences (an unclosed fence, a fence that contains an inner fence, an indented code block, link-reference comments, HTML `hidden` or `display:none`) can hold a required sentence after a manifest regeneration | Low | the section hash forces a visible manifest and `AGENTS.md` diff to CODEOWNERS-owned files; independent review | Owner | 2026-11-12 | EG5 review |
| Citations of revised sections in files outside the audit's reach | Low | redirect table base-commit rule; D4 audit | Platform Engineering | 2026-11-12 | D4 |
| Standard 3.0.0 changed passages this plan cites | Medium | section 2 re-check done for 0.4.0 (caps unchanged; Section 12 citation added to the audit); redo at build time | Planner | 2026-11-12 | this plan |
| Overlap with multi-agent governance plan D1/D2 and AL-1 D3 | Medium | OD-8 and the section 2 overlap rules (a)-(e) | Owner | 2026-11-12 | this plan |
| Stale descriptions in `agent-entry-points.md:9` and `artifact-authority.md:5` | Low | out of scope; owned by the multi-agent governance plan | Platform Engineering | 2026-12-12 | that plan |
| Review independence: revisions 0.2.0 to 0.8.x were drafted by Claude Sonnet 5.5 (this session; the commit trailers record it); the 0.1.0 drafter is not recorded; every review to date (reviews 1 to 9) used Opus 5.5 or Fable 5.1, so independence tier 2 holds for 0.2.0 onward; the exception is the closure-candidate review record (section 16), whose reviewer's independence is `UNKNOWN` | Medium | every later review uses a model different from the drafter's | Owner | 2026-11-12 (re-dated from 2026-10-19 by ledger row O56) | this plan |
| Kilo, Cursor, Copilot loading behavior unverified | Low | `DOCUMENTED`/`ASSUMED` only | Platform Engineering | 2026-12-12 | later adoption check |
| Single-account setup means CODEOWNER review may not be independent | Medium | independent reviewer is a separate model/session | Owner | 2026-11-12 | repository settings review |
| Branch protection requires 0 reviews and no code-owner review, so contract changes are guarded only by convention and D6; code-owner review cannot be satisfied on a single owner account | **Major** | D6 plus independent review recorded per change; owner to add a second reviewing account or accept the gap, then turn on code-owner review for `AGENTS.md`, D6 files and the ledger | Owner | 2026-11-12 | repository settings (owner admin) |
| `docs/evidence/gate-ledger.md` has no CODEOWNERS entry | Low | D7 adds one; it takes effect only when code-owner review is enabled | Owner | 2026-11-12 | repository settings |
| The owner's own non-emergency break-glass write has no expiry or zero-drift duty; rule (2) binds only agents (finding L1) | Low | The owner records each use within 24 hours with the template fields (rule (5)) | Owner | 2026-11-12 | SC-1 |
| "A file that job runs" in OD-9 is undefined for indirect inputs, and the OD-9 check command uses a three-dot diff that compares against the merge base, not `origin/main` (findings L3, F3, F4) | Low | No current `pull_request` workflow uses a secret other than `GITHUB_TOKEN`; the owner reads each push that touches `.github/` | Platform Engineering | 2026-11-12 | next OD-9 revision |
| The review records that make a ledger row binding are not code-owned (finding L5), and rows grandfathered at the D7 merge include O47, whose expiry the owner never confirmed (finding F7) | Low | The owner reads each new row before merge; O47's expiry is named in its own row | Owner | 2026-11-12 | SC-1 |
| No CI check enforces that ledger rows are append-only or that a grandfathered row keeps the text it had at the D7 merge commit (finding S3). OD-11 ends the standing of an edited row by text only | Medium | The owner reads each ledger diff. Design option for D6, not built: the manifest holds the SHA-256 of every grandfathered row and a new check 5 fails if one changed, with its own mutation; an owner decision | Owner | 2026-11-12 | D6 or SC-1 |
| The Closeout rule and OD-11 clause (c) rest on a quotation an agent writes; nothing authenticates it (findings N3, S1) | Medium | The quote must name the record or decision and is never a bare assent; the owner reads each Closeout and row | Owner | 2026-11-12 (ledger row O59 replaced the value "none"; authorized by O59) | SC-1 |
| A row could loosen OD-11 itself, and the planning standard ranks at item 2 with no binding test (finding S6) | Low | After the D1 merge the merged contract text controls over a row and over this plan (section 8.3); a standard change needs a reviewed pull request | Owner | 2026-11-12 | later review |
| The open-risk cut-off works per file and per merged record: new content written into an old closed record, or a record only on an unmerged branch, is not an open risk (findings V1, V2, A2) | Low | The "responding to now" clause covers a live condition; rule (2) still needs the owner's scoped message for any test mutation | Owner | 2026-11-12 | next rule (3) revision |
| "A later edit to a row's text ends its standing" also voids a row after a typo fix or table reformat, recovered by a superseding row with a fresh owner quote (findings V4, A3); an ADR recorded by a binding row can be edited without a new row (finding V6) | Low | Fails closed by design; nine past commits edited existing rows, so the owner reads each ledger diff | Owner | 2026-11-12 | next OD-11 revision |
| The "never replaces an authorization" sentence lists Sections 4, 8, 9, 12 and 16 while the Glossary also names 14 and 15 (findings V5, A4); `AGENTS.md` does not give the path of the owner's closed/open marking of the 16 records (finding V7) | Low | Sections 14 and 15 point back to 12 and 9, and Section 16 covers any owner authorization; the marking is recorded in the D7 review (EG6) | Platform Engineering | 2026-11-12 | next revision |
| The cut-off is defined in words, not by SHA: a naive `git log -S` on the current text or a shallow clone finds a later commit, and with a merge commit "first added" is the branch commit, not the merge, so rows merged while the D7 PR is open sit in an unclear position (findings L1, L2, B1) | Low | Both errors move the cut-off earlier and fail closed; EG6 lists every commit between the D7 base and D7; after D7 merges the anchor SHA is recorded in the D7 review or a follow-up ledger row (the row cannot hold its own merge SHA); squash-merging D7 removes the ambiguity | Owner | 2026-11-12 | D7 merge |
| The standard's line 704 cites `.claude/CLAUDE.md` Section 12 and keeps resolving through the redirect row, so later §12 trigger changes in `AGENTS.md` do not reach it | Low | redirect row; revisit when the standard next changes | Planner | 2026-12-12 | standard maintenance |
| Read-only identity may be able to read Secrets (UNKNOWN) | Medium | OD-9 requires authorization whichever identity is used; follow-up RBAC check | Platform Engineering | 2026-11-12 | follow-up check |
| Validator gap `VG-1` (called S5 in the security review records of revisions 0.8.7 to 0.8.9; renamed here because `S5` also names an unrelated finding of the plan 0.8.3 security review, cited in the revision notes of this plan's parent document control and in the OD-11 row of section 8.1): no validator reads plan Status, Result values or approval text, or checks that a ledger row ID or evidence file name cited in a plan or a pull request body exists. A fabricated ledger row ID or file name therefore passes `check-agent-contract.py`, `check-build-phase-adapters.py --strict`, `lint-plan-template.py` and `lint-plan-integrity.py` on a plan, and `lint-pr-governance.py` on a pull request body (`VERIFIED` in scratch-copy mutations recorded in the review records: `plan088-security-review-1`, `-2` and `-3` replaced `O55` by a non-existent `O99` and it was accepted; `plan089-security-review-3` did the same for `O57`; `plan089-security-review-4` had the EG3 cell cite a non-existent `O99`, and a pull request body citing `O99` and a made-up evidence file passed `lint-pr-governance.py`). Authorized by ledger row O59 (merged `a48f7f2c`) for this row only, on the terms O59 item (2) states (Severity Medium; the temporary control, owner, expiry 2026-11-12 and closure phase `AGENT-CONTRACT-AC-2` that these cells state, which match this row as written at `8844ecb3`), and no others; a later change to these cells does not carry that authorization (O59 item (1)). O59 states that the authorization applies specifically to this row, does not itself implement `AGENT-CONTRACT-AC-2`, register that phase or approve its future plan, and extends no expiry. Before O59 this row was proposed and unauthorized. | Medium (authorized by O59; the security reviews rated instances of the gap Low or Info and none above Low: Low in `plan087-security-review-1-2026-10-13.md` ("S5 Low (pre-existing)") and in `plan089-security-review-1` F-4; Info in `plan088-security-review-1` F-7 (an invisible-character variant, not the cited-ID variant itself), `plan088-security-review-2` R2-4, `plan088-security-review-3` R3-4, and `plan089-security-review-1` and `plan089-security-review-2` ("S5 Info (known)")) | independent Tier 2 and security review of every plan revision, in which reviewers check cited ledger rows and files by hand (`VERIFIED`: the review records for revisions 0.8.7 to 0.8.9); the Governing Decisions rule of `AGENTS.md` (a ledger row binds only when merged under a new ID, without editing an earlier row, quoting the owner's message); `check-agent-contract.py` pins ledger rows O49 and O50 only (`VERIFIED`: `PINNED_ROWS` in the script) | Repository owner (O59) | 2026-11-12 (O59) | `AGENT-CONTRACT-AC-2` (O59): a future phase, to be registered and planned under `docs/plan-and-phase-standard.md`, with scope limited to closing `VG-1` through referential-integrity checks for cited ledger-row IDs and evidence files; naming it here does not authorize its implementation or approve its future plan |
| Live v1.5 Section 4 and 12 citations outside the line 306 exception (proposed, **not authorized**): the live `meaning survives` Section 12 citations outside `docs/evidence/` that name no owner and are listed by file and line in `eg3-evidence-notes-2-2026-10-15.md` section 1 or in the section 12 spot-check row of `eg3-notes-security-review-1-2026-10-15.md` that section 1 cites as "the eleven the security review lists" (that row names three files without a line; for this row they are `docs/data-plane/temporal-internode-mtls.md:4-5`, `docs/data-plane/veridex-derived-network-policy-enforcement.md:7` and `docs/data-plane/veridex-messaging-network-policy-enforcement.md:9`, confirmed by line reads in `plan091-security-review-4-2026-10-15.md` and `plan091-tier2-review-4-2026-10-15.md`) (no other line; a newly found line needs a revised row and its own binding ledger row, and an authorization of this row does not carry to a changed row), except `docs/plan-and-phase-standard.md:704`, which the section 15 row for that line already holds, and `docs/security/cilium-coredns-ownership.md:25`, a prohibition that is not weaker; the Section 4 citations and Governing-decisions pointers listed by file and line in the rows "Found by the Tier 2 review of this file's first head" and "Found by the second security review of this file" of section 1 of that file, and in the lines that `eg3n2-tier2-review-1`, `-2`, `-3` and `eg3n2-security-review-1`, `-2`, `-3` list by file and line as live and weaker (the no-other-line rule above applies to every item of this row); ledger rows O18 and O19; the break-glass rollback lines `docs/data-plane/minio-network-policy-test-plan.md:57`, `docs/data-plane/veridex-derived-network-policy-enforcement.md:98`, `docs/data-plane/veridex-messaging-network-policy-enforcement.md:113` and `docs/Engineering Documents/unit-3-argocd-control-plane-closure-plan.md:217`; the T1a rollback line `docs/Engineering Documents/t1a-tenant-lifecycle-plan.md:374-375`; and the Low wording items left open by PR #633 (`docs/data-plane/minio-operations.md:11-13` omits the 24-hour expiry limit, the incident-record location, the post-incident review and the second approver; `docs/security/secret-register.yml:290-292` says "recorded" but not "authorized first" and does not say that emergency mutations are the owner's; `docs/Engineering Documents/unit-15-sops-age-plan.md` lines 16 and 113 still cite `.claude/CLAUDE.md`; wording drift between the unit-15 D6 row and its section 14.2, and between `minio-operations.md` lines 11 and 183; the unit-15 plan text changed on 2026-10-15 without a revision bump, `UNKNOWN` whether required). These resolve to the weaker v1.5 wording (Section 12: "explicit authorization from the user"; Section 4: an emergency mutation "approved by [named role/on-call process — fill in for this repo]", with no rule that only the owner performs it) (`VERIFIED` by the line reads of `eg3-notes-security-review-1-2026-10-15.md` and the reviews of `eg3-evidence-notes-2-2026-10-15.md`; the four break-glass lines and `unit-3-argocd-control-plane-closure-plan.md:217` come from finding R3-1 of `eg3n2-security-review-3-2026-10-15.md`, which is in the repository since PR #636 (`7add3b83`), and the bare "section 4" lines resolve to v1.5 Section 4 because they predate the D1 merge; whether the steps still govern the live systems is `ASSUMED`; the list is not proven complete) | Proposed for authorization: Low | For documents that rank below `AGENTS.md`: `AGENTS.md` ranks above them, and an agent that meets one of these lines must stop and report the conflict before acting, because it touches Sections 4 or 12 (section 0); for ledger rows O18 and O19, which rank above `AGENTS.md`: the Governing Decisions rule that a row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require from the owner in the current session, and an agent that would rely on either row for an authorization must stop and report under section 0; for all: Section 16 (only the owner's own typed message authorizes) bars self-authorization, the redirect table says not to rely on the v1.5 meaning for new work, and independent text review (no validator checks these lines, `VG-1`) | Proposed by the Builder: Repository owner (for the owner to decide; not a decision) | Proposed by the Builder: 2026-12-31 (for the owner to decide; not a decision) | Proposed by the Builder: a reviewed citation-cleanup revision of each affected document, or that document's next revision, whichever comes first, and for ledger rows O18 and O19, which cannot be edited, a binding ledger row that supersedes them as to the v1.5 meaning; the owner decides whether to register a phase for it (for the owner to decide; not a decision) |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/agent-contract-ac-1/plan-review-2026-10-11.md` | plan | 0.1.0 | static | N/A (plan review) | N/A | repository checkout | 2026-10-11 | Tier 2 Plan Reviewer (Opus 5.5; independence tier 1 or 2, the 0.1.0 drafter's model is not recorded) | review of plan SHA-256 `e9e603e2...d024` | in file | repository lifetime | FAIL (iteration 1) | drafter's model not recorded; applies to 0.1.0 only |
| `docs/evidence/agent-contract-ac-1/plan-review-2-2026-10-12.md` | plan | 0.4.0 | static | N/A (plan review) | N/A | repository checkout | 2026-10-12 | Tier 2 Plan Reviewer (Opus 5.5; independence tier 2 vs the Sonnet drafting of 0.4.0) | review of PR #603 head `c4d1ab67` | in file | repository lifetime | FAIL (iteration 2) | same model as review 1; applies to 0.4.0 only |
| `docs/evidence/agent-contract-ac-1/plan-review-3-2026-10-12.md` | plan | 0.5.0 | static | N/A (plan review) | N/A | repository checkout | 2026-10-12 | Tier 2 Plan Reviewer (Fable 5.1; independence tier 2 vs the Sonnet drafting) | review of PR #603 head `b32e8a6e` | in file | repository lifetime | FAIL (iteration 3) | applies to 0.5.0 only; D6 and `lf-wording.md` judged from plan text |
| `docs/evidence/agent-contract-ac-1/plan-review-4-2026-10-12.md` | plan | 0.6.0 | static | N/A (plan review) | N/A | repository checkout | 2026-10-12 | Tier 2 Plan Reviewer (Fable 5.1; same model as review 3) | review of PR #603 head `1c301202` | in file | repository lifetime | REQUEST CHANGES (iteration 4) | applies to 0.6.0 only; no new model diversity over review 3 |
| `docs/evidence/agent-contract-ac-1/plan-review-5-2026-10-12.md` | plan | 0.7.0 | static | N/A (plan review) | N/A | repository checkout | 2026-10-12 | Tier 2 Plan Reviewer (Opus 5.5; independence tier 2 vs the Sonnet drafting) | review of PR #603 head `cff63ffe` | in file | repository lifetime | REQUEST CHANGES (iteration 5) | applies to 0.7.0 only; D6 and `lf-wording.md` judged from plan text |
| `docs/evidence/agent-contract-ac-1/plan-review-6-2026-10-12.md` | plan | 0.7.1 | static | N/A (plan review) | N/A | repository checkout | 2026-10-12 | Tier 2 Plan Reviewer (Fable 5.1; independence tier 2 vs the Sonnet drafting) | review of PR #603 head `b5aa9be7` | in file | repository lifetime | REQUEST CHANGES (iteration 6) | applies to 0.7.1 only; D6 and `lf-wording.md` judged from plan text |
| `docs/evidence/agent-contract-ac-1/plan-review-7-2026-10-12.md` | plan | 0.7.2 | static | N/A (plan review) | N/A | repository checkout | 2026-10-12 | Tier 2 Plan Reviewer (Opus 5.5; independence tier 2 vs the Sonnet drafting) | review of PR #603 head `40d13b57` | in file | repository lifetime | REQUEST CHANGES (iteration 7) | applies to 0.7.2 only; D6 and `lf-wording.md` judged from plan text |
| `docs/evidence/agent-contract-ac-1/lf-wording.md` | D5 / EG3-EG4 | 0.7.3 | static | `696a785a` (D5 merge) | N/A | repository checkout | 2026-10-12 | Planner; reviewed by independent reviewer | block-per-LF format in section 8.3 | `2f436587...` (O49) | repository lifetime | `PASS` | committed and frozen by the hash in O49 |
| `d5-tier2-review-1-2026-10-12.md`, `d5-tier2-review-2-2026-10-12.md`, `d5-tier2-review-3-2026-10-12.md` (APPROVE in round 3) | D5 / EG4 | 0.7.3 | static | `786ea59e` (reviewed head; the artifact landed in `696a785a`) | N/A | repository checkout | 2026-10-12 | Independent reviewer (tier 2) | checklist against the frozen text and pinned blob | recorded in Git | repository lifetime | `PASS` | static |
| `d6-eg5-ci-evidence-2026-10-13.md`; `d6-build-record-2026-10-13.md` | D6 / EG5 | 0.7.3 | unit | `8918c64d` (D6 merge) | N/A | CI | 2026-10-13 | CI and Builder | mutations M1-M12 in section 8.9 | CI run `38423518605` | repository lifetime | `PASS` | M7 and M8 show visibility, not prevention; M12 is not detected mechanically |
| `d1-d3-build-record.md`; `d1-tier2-review-1-2026-10-12.md`; `d1-tier2-review-2-2026-10-12.md`; `d1-security-review-1-2026-10-12.md` (the file `review.md` was never created) | D1-D3 / EG1-EG2 | 0.7.3 | static | `b6aff91d` (D1 merge) | N/A | repository checkout | 2026-10-12 | Independent reviewer (tier 2) and security-specialist | checklist, adapter check, pytest; exact invocations | recorded in Git | repository lifetime | `PASS` | does not prove agent behavior |
| `docs/evidence/agent-contract-ac-1/carry-over-check.md` | D4 / EG3 | 0.7.3 | static | `b6aff91d` (D1 merge; the Tier 2 review covered `ec3683a7`) | N/A | repository checkout | 2026-10-12 | Builder; checked by reviewer | section extract and `diff` against the pinned base commit | recorded in Git | repository lifetime | `PASS` | mapping is manual; diff covers the word-for-word set |
| `docs/evidence/agent-contract-ac-1/citation-audit.md` | D4 / EG3 | 0.7.3 | static | `b6aff91d` (D1 merge; the Tier 2 review covered `ec3683a7`) | N/A | repository checkout | 2026-10-12 | Builder; checked by reviewer | citation `git grep` command and classification | recorded in Git | repository lifetime | `PASS` | classification of meaning is a judgement, reviewed; counts are 91 annotated, 10 edited, 70 survive after the post-approval decision to leave the `temporal-worker-service-plan.md:306` citation unedited (finding F-1; the regeneration after the Tier 2 approval was not reviewed at the time; re-runs of the report at `b6aff91d` are recorded by `plan088-tier2-review-1-2026-10-14.md` (output identical, empty `git status`), `plan088-security-review-2-2026-10-14.md` (both reports reproduced byte for byte), `plan088-security-review-3-2026-10-14.md` (byte-identical) and the Opus review of the closure candidate (byte-identical); `plan088-security-review-1-2026-10-14.md` records a re-run in which the reports reproduce and the counts match; `plan088-tier2-review-2-2026-10-14.md` and `plan088-tier2-review-3-2026-10-14.md` did not re-run it; a re-run checks determinism and not the classification; the file labels that citation "historical or immutable record", which is wrong for a `PROPOSED` plan; the line should have been classed `meaning survives`, as line 12 of the same plan is, section 8.8 item 3 names this line and it was not edited, which is why the exception is needed, and the `annotated` label points a reader to the weaker v1.5 meaning; ledger row O55 approves the section 15 residual for the line and does not mention the label) |
| Ledger row (next free ID) | D5 / EG4 | 0.7.3 | static | `696a785a` | N/A | repository | 2026-10-12 | Owner | N/A | row O49 | permanent | `PASS` | records decisions, not behavior |
| `docs/evidence/agent-contract-ac-1/plan-review-9-2026-10-12.md` | plan | 0.8.0 | static | N/A (plan review) | N/A | repository checkout | 2026-10-12 | Tier 2 Plan Reviewer (Opus 5.5; independence tier 2 vs the Sonnet drafting) | review of PR #607 head `97529eb8` | in file | repository lifetime | REQUEST CHANGES (iteration 9) | applies to 0.8.0 only |
| `docs/evidence/agent-contract-ac-1/plan083-tier2-review-1-2026-10-12.md` | plan / EG6 | 0.8.3 | static | `70033b97` | N/A | repository checkout | 2026-10-12 | Independent Tier 2 plan reviewer (Opus 5.5; independence tier 2) | hunk script, OD-text comparison, linters, manifest column check | in file | repository lifetime | `FAIL` | REQUEST CHANGES at `70033b97`: N1 and N2 material, closed in 0.8.4; stale for any wording change |
| `docs/evidence/agent-contract-ac-1/plan083-security-review-1-2026-10-12.md` | plan / EG6 | 0.8.3 | static | `70033b97` | N/A | repository checkout | 2026-10-12 | Independent security-specialist reviewer (Opus 5.5; independence tier 2) | attacks on the Closeout rule, OD-11 and Section 0 on a scratch copy | in file | repository lifetime | `FAIL` | REQUEST CHANGES at `70033b97`: S1 to S4 material, closed or recorded in 0.8.4; stale for any wording change |
| `docs/evidence/agent-contract-ac-1/plan084-tier2-review-1-2026-10-12.md` | plan / EG6 | 0.8.4 | static | `91a4201e` | N/A | repository checkout | 2026-10-12 | Independent Tier 2 plan reviewer (Opus 5.5; independence tier 2) | hunk script, OD-text comparison, linters, manifest column check | in file | repository lifetime | `FAIL` | REQUEST CHANGES at `91a4201e`: A1 medium, closed in 0.8.5; changed hunks need a targeted re-review |
| `docs/evidence/agent-contract-ac-1/plan084-security-review-1-2026-10-12.md` | plan / EG6 | 0.8.4 | static | `91a4201e` | N/A | repository checkout | 2026-10-12 | Independent security-specialist reviewer (Opus 5.5; independence tier 2) | attacks on the amended text on a scratch copy | in file | repository lifetime | `PASS` | APPROVE at `91a4201e`, low findings V1 to V7 only; recorded as residuals; does not cover the 0.8.5 anchor change |
| `docs/evidence/agent-contract-ac-1/plan085-tier2-review-1-2026-10-12.md` | plan / EG6 | 0.8.5 | static | `79994eec` | N/A | repository checkout | 2026-10-12 | Independent Tier 2 reviewer (Opus 5.5; independence tier 2), targeted to the changed hunks | diff of the 0.8.4 and 0.8.5 wording, hunk script, OD-text comparison, linters | in file | repository lifetime | `PASS` | APPROVE at `79994eec`, A1 closed, B1 low residual; scope is the changed hunks; stale for any wording change |
| `docs/evidence/agent-contract-ac-1/plan085-security-review-1-2026-10-12.md` | plan / EG6 | 0.8.5 | static | `79994eec` | N/A | repository checkout | 2026-10-12 | Independent security-specialist reviewer (Opus 5.5; independence tier 2), targeted to the changed hunks | anchor attacks on a scratch repository, hunk application on scratch copies | in file | repository lifetime | `PASS` | APPROVE at `79994eec`, A1 closed, L1 to L3 low; scope is the changed hunks; stale for any wording change |
| `d7r-tier2-review-1-2026-10-12.md`, `d7r-tier2-review-2-2026-10-13.md`, `d7r-tier2-review-3-2026-10-13.md` and the three `d7r-security-review-*` records (Tier 2: rounds 1 and 2 REQUEST CHANGES, round 3 APPROVE; security: round 1 REQUEST CHANGES, rounds 2 and 3 APPROVE) | D7 / EG6 | 0.8.5 | static | `b27b8bb5` | N/A | repository checkout | 2026-10-12 to 2026-10-13 | Independent reviewer (tier 2) and security-specialist | checklist, diff against the D7 base, checker | recorded in Git | repository lifetime | `PASS` | does not prove agent behavior |
| `docs/evidence/agent-contract-ac-1/d7-tier2-review-1-2026-10-12.md` | D7 / EG6 | 0.8.2 | static | `9c95c335` | N/A | repository checkout | 2026-10-12 | Independent Tier 2 reviewer (Opus 5.5; independence tier 2) | hunk script, hash reproduction, checker, pytest, four mutations | in file | repository lifetime | `PASS` | APPROVE bound to the 0.8.2 wording at `9c95c335`; finding F1 is material and is closed by LF-19; stale for any wording change |
| `docs/evidence/agent-contract-ac-1/d7-security-review-1-2026-10-12.md` | D7 / EG6 | 0.8.2 | static | `9c95c335` | N/A | repository checkout | 2026-10-12 | Independent security-specialist reviewer (Opus 5.5; independence tier 2) | six attack scenarios, workflow-trigger map, CODEOWNERS glob check, scratch mutation | in file | repository lifetime | `FAIL` | REQUEST CHANGES at `9c95c335`: M1 and M2 are closed by LF-15 and LF-18 in `lf-wording-5.md`; the wording was re-reviewed at 0.8.3 and 0.8.4 (see the `plan083` and `plan084` records) |
| `docs/evidence/agent-contract-ac-1/lf-wording-5.md` | D7 / EG6 | 0.8.5 | static | `55f57eda` (added); frozen by O50 at `cc09f9f7` | N/A | repository checkout | 2026-10-12 | Planner; reviewed by independent reviewer | block-per-LF format in section 8.3; hunks dry-run against `AGENTS.md` on `main` | `2868329f...` (O50) | repository lifetime | `PASS` | committed and frozen by the hash in O50 |
| Superseding ledger row (next free ID) | D7 / EG6 | 0.8.0 | static | `cc09f9f7` | N/A | repository | 2026-10-13 | Owner | N/A | row O50 | permanent | `PASS` | records decisions, not behavior |
| `docs/evidence/agent-contract-ac-1/d6-tier2-review-1-2026-10-13.md`, `d6-tier2-review-2-2026-10-13.md`, `d6-tier2-review-3-2026-10-13.md` | D6 / EG5 | 0.8.5 | unit | `6d77f028`, `fc538ad6`, `b8a685e3` | N/A | repository checkout (D6 branch) | 2026-10-13 | Independent Tier 2 reviewer (claude-sonnet-5-5; author claude-opus-5-5) | mutation runs on clean clones; independent hash recompute | recorded in Git | repository lifetime | `PASS` | three rounds, each APPROVE WITH NON-MATERIAL FINDINGS; stale for `e30745e0` and later; the CI run ID and the 0.8.6 approval are still owed |
| `docs/evidence/agent-contract-ac-1/d6-security-review-1-2026-10-13.md`, `d6-security-review-2-2026-10-13.md`, `d6-security-review-3-2026-10-13.md` | D6 / EG5 | 0.8.5 | unit | `6d77f028`, `fc538ad6`, `b8a685e3` | N/A | repository checkout (D6 branch) | 2026-10-13 | Independent security-specialist reviewer (claude-sonnet-5-5; author claude-opus-5-5) | attacks on the script, manifest and CI wiring | recorded in Git | repository lifetime | `PASS` | three rounds, each APPROVE WITH NON-MATERIAL FINDINGS; stale for `e30745e0` and later; SEC-3 (branch protection) is an owner decision |
| `docs/evidence/agent-contract-ac-1/d6-tier2-review-4-2026-10-13.md`, `d6-security-review-4-2026-10-13.md` | D6 / EG5 and plan 0.8.6 | 0.8.6 | unit | `e30745e0` (plan `52ad3432`) | N/A | repository checkout (D6 branch; plan branch) | 2026-10-13 | Independent Tier 2 and security-specialist reviewers (claude-opus-5-5; authors claude-sonnet-5-5 for the delta and the plan, claude-opus-5-5 for iterations 1 to 3) | delta reviews, 8 and 25 scripted attacks, independent hash recompute | recorded in Git | repository lifetime | `PASS` | both APPROVE WITH NON-MATERIAL FINDINGS; independent only for the iteration-4 delta and plan 0.8.6; stale for the iteration-5 commit |
| `d6-tier2-review-5-2026-10-13.md`; `d6-security-review-5-2026-10-13.md` | D6 / EG5 | 0.8.6 | unit | `ad049350` | N/A | repository checkout (D6 branch) | 2026-10-13 | Independent reviewers (independence tier 2) | delta review of the iteration-5 commit | recorded in Git | repository lifetime | `PASS` | covers the final D6 SHA |
| `d6-tier2-review-5-2026-10-13.md`; `d6-security-review-5-2026-10-13.md` (plan 0.8.6 wording, delta `52ad3432..27d58b74`; the `-4` records cover the earlier head `52ad3432`) | plan | 0.8.6 | static | `27d58b74` (reviewed head) | N/A | repository checkout | 2026-10-13 | Independent reviewers (independence tier 2) | diff of `52ad3432` to `27d58b74` (the 0.8.6 wording) | recorded in Git | repository lifetime | `PASS` | both APPROVE WITH NON-MATERIAL FINDINGS bound to `27d58b74`; the later change `27d58b74..0021fd90` records the approval only (Status, two Approver cells, a history passage of three sentences that also made the D6 merge condition stricter) and is not separately reviewed |
| Superseding ledger row approving 0.8.6 (next free ID) | plan | 0.8.6 | static | `5b7694a7` (O51 merge) | N/A | repository | 2026-10-13 | Owner | N/A | row O51 | permanent | `PASS` | records decisions, not behavior |
| CI run IDs for the adapter check | D1, D2 / EG1-EG2 | 0.7.3 | static | `b6aff91d`, `cc09f9f7`, `9e9c46fa` | N/A | CI | 2026-10-12 to 2026-10-13 | CI | `check-build-phase-adapters.py --strict` | CI runs `38224598548`, `38385870938`, `38465425948` | repository lifetime | `PASS` | CI runs on push to `main` for these merges (live `gh` read recorded in the closure candidate) |
| `docs/evidence/agent-contract-ac-1/plan088-tier2-review-1-2026-10-14.md`, `plan088-tier2-review-2-2026-10-14.md` | plan / EG3 | 0.8.8 | static | `5e989264`, `8f65fd7d` (reviewed heads) | N/A | repository checkout | 2026-10-14 | Independent Tier 2 reviewer (claude-opus-5-5; independence tier 2 vs the Sonnet 5.5 Builder) | diff review and line-by-line check of the PR body and history, linters, pytest; round 1 also re-ran the D4 report at `b6aff91d` (round 2 did not) | recorded in Git | repository lifetime | `FAIL` | REQUEST CHANGES at both heads (wording and attribution findings); the findings were closed by later commits and the approving round is `plan088-tier2-review-3-2026-10-14.md` (APPROVE WITH NON-MATERIAL FINDINGS at `c12f9204`); stale for any later head |
| `docs/evidence/agent-contract-ac-1/plan088-security-review-1-2026-10-14.md`, `plan088-security-review-2-2026-10-14.md` | plan / EG3 | 0.8.8 | static | `5e989264`, `8f65fd7d` (reviewed heads) | N/A | repository checkout | 2026-10-14 | Independent security-specialist reviewer (claude-opus-5-5; independence tier 2 vs the Sonnet 5.5 Builder) | attacks on authority, evidence state and the O55 exception, scratch-copy mutations, D4 report re-run at `b6aff91d` | recorded in Git | repository lifetime | `FAIL` | REQUEST CHANGES at both heads; round 2 CONFIRMED EG3 on substance for the security side and asked for wording fixes only; stale for any later head |
| `docs/evidence/agent-contract-ac-1/plan088-tier2-review-3-2026-10-14.md`, `plan088-security-review-3-2026-10-14.md` | plan / EG3 | 0.8.8 | static | `c12f9204` (reviewed head) | N/A | repository checkout | 2026-10-14 | Independent Tier 2 and security-specialist reviewers (claude-opus-5-5; independence tier 2 vs the Sonnet 5.5 Builder) | wording-delta review, D4 report re-run at `b6aff91d` (security), scratch-copy mutations, linters, pytest | recorded in Git | repository lifetime | `PASS` | both APPROVE WITH NON-MATERIAL FINDINGS at `c12f9204`; security: EG3 CONFIRMED; stale for any later head |
| `docs/evidence/agent-contract-ac-1/closure-candidate-tier2-review-opus-2026-10-14.md` | closure / EG1-EG6 | 0.8.8 | static | `5d4e897d` (reviewed head) | N/A | repository checkout | 2026-10-14 | Independent Tier 2 reviewer; model `claude-opus-5-5` (self-report, cross-checked by the Builder against the harness transcript in `eg3-evidence-notes-2026-10-14.md`) | re-derivation of EG1 to EG6 including the D4 report and the rollback, the plan's mutation battery and 13 attacks of its own | recorded in Git | repository lifetime | `PASS` | APPROVE WITH NON-MATERIAL FINDINGS on the closure candidate, no material finding; it also reviewed a draft closure record (#628) and found two owner decisions (B-1 and B-4) and three wording points; not a security-specialist pass; the model check rests on a transcript that is not in the repository |
| `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2026-10-14.md`, `citation-audit-correction-2026-10-14.md` | plan / EG3 | 0.8.8 | static | `5d4e897d` | N/A | repository checkout | 2026-10-14 | Builder (claude-sonnet-5-5); independently reviewed on 2026-10-15 by `eg3-notes-tier2-review-1-2026-10-15.md` (notes: APPROVE WITH NON-MATERIAL FINDINGS; correction file: APPROVE) and `eg3-notes-security-review-1-2026-10-15.md` (both files: APPROVE WITH NON-MATERIAL FINDINGS), `claude-opus-5-5` by self-report | read-only check of the 91 `annotated` rows; evidence-side correction of the line 306 label | recorded in Git | repository lifetime | `PARTIAL` | reviewed on 2026-10-15 by the two records named; the counts and the 16-file judgement are confirmed, but the files' reasoning is superseded by `eg3-evidence-notes-2-2026-10-15.md`: the "failure proof" paragraph and the claim "none is missing from the list" are withdrawn, and the model check is Builder-observed and `UNKNOWN` to a repository reader, and the claim that line 306 is the only live reliance in the repository is `NOT CONFIRMED` (live Section 4 and 12 citations remain; see section 15 row 37); O59 item (5) recorded this row as `PARTIAL` because no review record covered the notes; the two reviews close that gap, and the row stays `PARTIAL` because claims are withdrawn and the central claim is `NOT CONFIRMED`; the body of pull request #626 still names review rounds with no record in the repository; revision 0.9.1 (DRAFT) proposes that this row is superseded as required evidence by the `eg3-evidence-notes-2-2026-10-15.md` row, because the narrowed EG3 assertion relies on the latter (this supersession is the Builder's proposal and was not among the owner's choices; the owner's message "Decision 1 Option A, Decision 2 option A" of 2026-10-15, relayed and `UNKNOWN` to a repository reader, chose decision 2 option A and named no row; the owner may refuse it; the message is not an approval of this text); this row keeps `PARTIAL` as a record, and the supersession takes effect only after the owner decides this separate proposal in the owner's own words, naming this row, and a binding ledger row that expressly supersedes O59 items (5) and (6) as to this row records it (done by O60); it is superseded as required evidence by `eg3-evidence-notes-2-2026-10-15.md` through ledger row O60 (merged `354ff39e`, #639), which expressly supersedes O59 items (5) and (6) as to this row, and O57's EG3 `PASS` for revision 0.9.1, on the owner's second typed message of 2026-10-15 (relayed to the Builder, quoted in O60); this row keeps the Result `PARTIAL` as a record and is not required for closure |
| `docs/evidence/agent-contract-ac-1/closure-record-candidate-2026-10-13.md` | closure / EG1-EG6 | 0.8.6 | static | `58546546` (merge of #619; written against `9e9c46fa`) | N/A | repository checkout | 2026-10-13 | Builder (claude-sonnet-5-5) | clean-worktree re-runs of the checker, adapter check, tests, D4 report and rollback, as listed in the file | recorded in Git | repository lifetime | `PARTIAL` | a candidate, not itself the closure record or a verdict (the accepted closure record is `closure-record-2026-10-14.md`, #628, the owner's acceptance is recorded by ledger row O63); it proposes EG3 as met, which 0.8.7 held at `PENDING` and 0.8.8 sets to `PASS`, effective only on the owner's approval after independent Tier 2 and security reviews of the head that carries it; ledger row O55 approves only the line 306 exception and does not release EG3; static proof only |
| `docs/evidence/agent-contract-ac-1/closure-candidate-review-1-2026-10-13.md` | closure / EG1-EG6 | 0.8.6 | static | `58546546` (merge of #619; reviews `9e9c46fa`) | N/A | repository checkout | 2026-10-13 | Review agent; model and session not recorded in the record (the owner's message of 2026-10-14 may name a Tier 2 adversarial Opus 5.5 reviewer, but it is ambiguous) | pasted report recorded verbatim by the Builder with a provenance table | recorded in Git | repository lifetime | `PARTIAL` | independence is `UNKNOWN` (ledger row O56 says so too); the owner's message "draft 0.8.8 review done by tier 2 adversarial opus 5.5" followed the Builder's question who produced this review but can also be read as an instruction for reviewing 0.8.8, so it is `ASSUMED`, not evidence; the row becomes `PASS` only on an owner message, quoted in a ledger row, that names this record and its reviewer, or on a new independent re-derivation (the re-runs of the D4 report at `b6aff91d` recorded by `plan088-tier2-review-1`, `plan088-security-review-2`, `plan088-security-review-3` and the Opus review of the closure candidate are byte-identical, and `plan088-security-review-1` records a re-run whose reports reproduce and counts match; they cover only part of EG3); see `closure-candidate-review-1-provenance-2026-10-14.md`; revision 0.9.1 (DRAFT) proposes to supersede this review as required evidence (decision 1 option A; the owner's message "Decision 1 Option A, Decision 2 option A" of 2026-10-15, relayed and `UNKNOWN` to a repository reader, chose it but is not an approval of this text and names no row): this review stays in the repository as a record and is not relied on, and its independence is not recorded as satisfied; closure would rely instead on the fresh Tier 2 review `closure-candidate-tier2-review-opus-2026-10-14.md`, which is not a security-specialist pass (O59 item (4)) and whose D4 report re-run, like the other re-runs, covers only part of EG3 (O59 item (3)); it found EG3 `PASS` before the reviews of 2026-10-15. This would change O59 item (3) (the owner's direction that this row stay `PARTIAL`, and the ledger row's treatment of the fresh review as not turning it to `PASS`) and O59 item (5) as to this row (the owner's statement that the three `PARTIAL` rows, this one among them, prevent closure). This row keeps the Result `PARTIAL` as a record. It is superseded as required evidence by ledger row O60 (merged `354ff39e`, #639), which expressly supersedes O59 items (3) and (5) as to this row on the owner's second typed message of 2026-10-15 (relayed to the Builder, quoted in O60); this row keeps the Result `PARTIAL` as a record and is not required for closure |
| `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2-2026-10-15.md`; `eg3n2-tier2-review-1-2026-10-15.md`, `eg3n2-tier2-review-2-2026-10-15.md`, `eg3n2-tier2-review-3-2026-10-15.md`; `eg3n2-security-review-1-2026-10-15.md`, `eg3n2-security-review-2-2026-10-15.md`, `eg3n2-security-review-3-2026-10-15.md` | plan / EG3 | 0.8.9 | static | `febdb801` (merge of #635; reviewed heads `0f02f896`, `5dc48eb6`, `e84bbf60`) | N/A | repository checkout | 2026-10-15 | Builder (claude-sonnet-5-5); independent Tier 2 and security-specialist reviewers (claude-opus-5-5 by self-report, not authenticated) | grep of live Section 4 and 12 citations, line reads on `main`, validators, scratch-copy mutations | recorded in Git | repository lifetime | `PASS` | rounds 1 and 2 REQUEST CHANGES (findings applied), round 3 APPROVE WITH NON-MATERIAL FINDINGS at `e84bbf60`, which merged with the findings Z-1 to Z-4, R3-1 and R3-2 unfixed; those findings are recorded only in the round-3 records; the file corrects the EG3 facts and reports a conflict of evidence; it sets no gate result and authorizes nothing; the round-3 review records were added by PR #636 (`7add3b83`); the table of live citations is not proven complete |
| PR #633 `fd07d818`; `s1-pr633-tier2-review-1-2026-10-15.md`; `s1-pr633-security-review-1-2026-10-15.md` | plan / EG3 | 0.8.9 | static | `fd07d818` (merge; reviewed head `8002add9`) | N/A | repository checkout | 2026-10-15 | Builder (claude-sonnet-5-5); independent Tier 2 (REQUEST CHANGES to the PR body only; the Builder reports the body was changed to adopt it, which no review checked) and security-specialist reviewer (APPROVE WITH NON-MATERIAL FINDINGS), claude-opus-5-5 by self-report | diff review, validators, scratch-copy mutation | recorded in Git | repository lifetime | `PASS` | edits three live v1.5 Section 4 citations (`secret-register.yml`, `minio-operations.md`, `unit-15-sops-age-plan.md` D6 row) to cite `AGENTS.md` Section 4; no review covers the PR body as changed after the Tier 2 review; Low items left open are in section 15 row 37; no validator checks the meaning of these lines |
| `ledger-o58-tier2-review-1-2026-10-14.md`, `ledger-o58-tier2-review-2-2026-10-14.md`, `ledger-o58-security-review-1-2026-10-14.md`, `ledger-o58-security-review-2-2026-10-14.md`; `ledger-o59-tier2-review-1-2026-10-14.md` to `-4`, `ledger-o59-security-review-1` to `-3`, `ledger-o59-pr632-tier2-review-1-2026-10-15.md`, `ledger-o59-pr632-security-review-1-2026-10-15.md` | plan / EG3 | 0.8.9 | static | `48b9efd5` (O58, #631), `a48f7f2c` (O59, #632) | N/A | repository checkout | 2026-10-14 to 2026-10-15 | independent Tier 2 and security-specialist reviewers (claude-opus-5-5 by self-report) | wording and quotation checks of the ledger rows against the owner's messages | recorded in Git (added by #634) | repository lifetime | `PASS` | reviews of the ledger rows O58 (plan 0.8.9 approval) and O59 (residual authorization, row 36, reviewer facts); the rows themselves are ledger evidence, not behavior; the quoted owner messages are relayed text to the reviewers and `UNKNOWN` to them |
| `plan090-tier2-review-1-2026-10-15.md`, `plan090-tier2-review-2-2026-10-15.md`, `plan090-security-review-1-2026-10-15.md`, `plan090-security-review-2-2026-10-15.md` | plan | 0.9.0 | static | `55f69d22` (merge of #637; reviewed heads `d9c1e6ba`, `411cc7d7`) | N/A | repository checkout | 2026-10-15 | Builder (claude-sonnet-5-5); independent Tier 2 and security-specialist reviewers (claude-opus-5-5 by self-report, not authenticated) | line-by-line diff review, O59 attribution checks, section 8.1 hash recompute, scratch-copy mutations | recorded in Git (added by the pull request that carries revision 0.9.1) | repository lifetime | `PASS` | round 1 REQUEST CHANGES (applied); round 2 APPROVE WITH NON-MATERIAL FINDINGS at `411cc7d7`, which merged with findings N2-1 to N2-7 and R2-1 to R2-6 unfixed; 0.9.1 applies N2-1, N2-2, R2-3, R2-4 (section 16 rows) and R2-5; R2-6, N2-4 and N2-6 are moot because #636 merged; N2-7 was about the #637 body; R2-1, R2-2, N2-3, N2-5 and the history part of R2-4 concern the 0.9.0 history entry, which 0.9.1 leaves as written; the reviews cover 0.9.0 only, not 0.9.1; no validator checks Status, Result or ledger citations (`VG-1`) |
| `plan091-tier2-review-1-2026-10-15.md`, `plan091-security-review-1-2026-10-15.md`, `plan091-tier2-review-2-2026-10-15.md`, `plan091-security-review-2-2026-10-15.md`, `plan091-tier2-review-3-2026-10-15.md`, `plan091-security-review-3-2026-10-15.md`, `plan091-tier2-review-4-2026-10-15.md`, `plan091-security-review-4-2026-10-15.md` | plan | 0.9.1 | static | `897836c3`, `285ec313`, `093b0c32`, `495248c0` (reviewed heads of #638; not yet on `main` at the time of writing) | N/A | repository checkout | 2026-10-15 | Independent Tier 2 and security-specialist reviewers (claude-opus-5-5 by self-report, not authenticated) | line-by-line diff review, O59 attribution checks, section 8.1 hash recompute, scratch-copy mutations | recorded in Git (added by the pull request that carries revision 0.9.1) | repository lifetime | `FAIL` | round 1 REQUEST CHANGES at `897836c3` (Tier 2: M-1 to M-3; security: M-1, M-2, L-1 to L-3), applied in `285ec313`; round 2 at `285ec313`: Tier 2 APPROVE WITH NON-MATERIAL FINDINGS (Q-1 to Q-6) and security REQUEST CHANGES (M-1, M-2, L-1, L-2), applied in `093b0c32`; round 3 at `093b0c32`: Tier 2 REQUEST CHANGES (T3-1 material, T3-2 to T3-9) and security REQUEST CHANGES (M-1 material, L-1, L-2, I-1), applied in `495248c0`; round 4 at `495248c0` (one owner-authorized exception round): Tier 2 and security both REQUEST CHANGES for one material finding (M4-1: six backspace bytes replaced the word-boundary escape in a search command, introduced by `495248c0`) plus wording findings, applied in the next head; a further round needs the owner's review-cap exception; stale for any later head |
| Ledger row O60 (merged `354ff39e`, #639); reviews `o60-tier2-review-1-2026-10-15.md`, `o60-tier2-review-2-2026-10-15.md`, `o60-tier2-review-3-2026-10-15.md`, `o60-security-review-1-2026-10-15.md`, `o60-security-review-2-2026-10-15.md`, `o60-security-review-3-2026-10-15.md` | plan / EG3 | 0.9.1 | static | `354ff39e` (merge; reviewed heads `831c37a9`, `41a63e1d`, `52e1364e`) | N/A | repository | 2026-10-15 | Owner (typed messages); independent Tier 2 and security-specialist reviewers (claude-opus-5-5 by self-report, not authenticated) | quotation, O59 attribution, hash and scope checks; scratch-copy mutations | row O60; the six review reports are in the repository (PR #643, `de6065c8`) | permanent (row); repository lifetime (records) | `PASS` | round 3 APPROVE WITH NON-MATERIAL FINDINGS from both reviewers; rounds 1 and 2 REQUEST CHANGES (placeholder, a paraphrase widening row 37, agent-drafted wording, closure phase); open wording findings are listed in the #639 body; records decisions, not behavior |
| PR #641 (`ae9b10a5`; merged as `4ca9e487`); `l2-pr641-tier2-review-1-2026-10-15.md`, `l2-pr641-security-review-1-2026-10-15.md`; the read-only EG3 pre-run of 2026-10-15 at `324982e3` | plan / EG3 | 0.9.1 | static | `ae9b10a5` (reviewed head); `324982e3` (pre-run) | N/A | repository checkout | 2026-10-15 | Builder (claude-sonnet-5-5) ran the pre-run (not independent); independent Tier 2 and security-specialist reviewers reviewed #641 (claude-opus-5-5 by self-report) | two `git grep` commands, wrapped-line sweep, line read of hits (Builder-reported: 360 hits read; no repository record; `UNKNOWN` to a repository reader); diff review | the #641 review records are in the repository (PR #643, `de6065c8`); the pre-run report has no repository record (returned as text; working files outside the repository) | repository lifetime | `PARTIAL` | the pre-run reported (Builder-reported; no repository record; `UNKNOWN` to a repository reader) 2 uncovered lines, edited by #641 (both reviews APPROVE WITH NON-MATERIAL FINDINGS); the pre-run is not the closure-head run the EG3 Pass threshold requires; not `PASS` until the closure-head run is recorded; #641 is merged as `4ca9e487` |
| `plan091-tier2-review-5-2026-10-15.md`, `plan091-security-review-5-2026-10-15.md` | plan | 0.9.1 | static | `6e66fca0` (reviewed head; merged in #638 as `324982e3`) | N/A | repository checkout | 2026-10-15 | Independent Tier 2 and security-specialist reviewers (claude-opus-5-5 by self-report) | byte-for-byte run of the two EG3 `git grep` commands, control-byte scan, table checks | recorded in Git (PR #640, merged `2757f393`) | repository lifetime | `PASS` | both APPROVE WITH NON-MATERIAL FINDINGS (N5-1 to N5-4, S5-L1, S5-I1, S5-I2 left open); the records were added by PR #640 (`2757f393`); covers revision 0.9.1 only |
| `plan092-tier2-review-1-2026-10-15.md`, `plan092-security-review-1-2026-10-15.md`, `plan092-tier2-review-2-2026-10-15.md`, `plan092-security-review-2-2026-10-15.md`, `plan092-tier2-review-3-2026-10-15.md`, `plan092-security-review-3-2026-10-15.md`, `plan092-tier2-review-4-2026-10-15.md`, `plan092-security-review-4-2026-10-15.md`, `plan092-tier2-review-5-2026-10-15.md`, `plan092-security-review-5-2026-10-15.md` | plan | 0.9.2 | static | `1b02ce44`, `b0c8b709`, `7e2c955a`, `dc041217`, `ae2e3d56` (reviewed heads of #642) | N/A | repository checkout | 2026-10-15 | Independent Tier 2 and security-specialist reviewers (claude-opus-5-5 by self-report, not authenticated) | line-by-line diff review, O60 attribution checks, section 8.1 hash recompute, scratch-copy mutations | recorded in Git (added by the pull request that carries revision 0.9.2) | repository lifetime | `FAIL` | round 1 at `1b02ce44`: both REQUEST CHANGES (row 37 changed although O60 does not carry to a changed row; relayed reading answers placed in the EG3 Result cell); round 2 at `b0c8b709`: security APPROVE WITH NON-MATERIAL FINDINGS, Tier 2 REQUEST CHANGES for one material finding (answer (1) not labelled as wider than O60 item (5)); applied in `7e2c955a`; round 3 at `7e2c955a`: both REQUEST CHANGES for one material finding (the closure candidate head definition was ambiguous, circular and checked in the wrong direction), applied in `dc041217`; round 4 at `dc041217`: both REQUEST CHANGES for one material finding each (security: a sentence claiming that changes under the excluded paths cannot extend row 37 was false; Tier 2: the record's own commit is ambiguous for merge commits), applied in `ae2e3d56`, which replaces the activation mechanism by a closing ledger row; round 5 at `ae2e3d56`: both REQUEST CHANGES for one material finding each (Tier 2: the post-merge check was pinned to the moving `main` tip; security: the approved 0.9.1 route could give `PASS` at a merged draft of 0.9.2 before any approval), applied in the next head with scratch-repository tests; a further round must review that head; stale for any later head |
| `docs/evidence/agent-contract-ac-1/closure-record-2026-10-14.md` | closure / EG1-EG6 | 0.9.2 | static | `5578b864` (merge of #628) | N/A | repository checkout | 2026-10-14 to 2026-10-16 | Builder (claude-sonnet-5-5) draft; finalized by a commissioning session (self-reported `z-ai/glm-5.3`, not authenticated) | see the record | git blob `a9ceb5e126ca2389c17553b4448acc84191172c0` | repository lifetime | `PASS` (the record's verdict, issued by the repository owner) | closure record merged in #628 (the owner accepted the final text, ledger row O63); lists the EG3 run record in its own Evidence Manifest; findings B-1 to B-5 come from the Opus Tier 2 review of the draft at head `8889647a` (`closure-candidate-tier2-review-opus-2026-10-14.md`, factual accuracy only); their dispositions and the 2026-10-16 finalization were written by the finalizing session and no independent review of the merged text is on record (finalization at `5c24c1a6` was by the same self-reported identity as the EG3 run-record reviewer; whether it is the same session is `UNKNOWN`); this row restates the record and adds no evidence |
| `plan093-tier2-review-1-2026-10-16.md`, `plan093-security-review-1-2026-10-16.md`, `plan093-tier2-review-2-2026-10-16.md`, `plan093-security-review-2-2026-10-16.md`, `plan093-tier2-review-3-2026-10-16.md`, `plan093-security-review-3-2026-10-16.md`, `plan093-tier2-review-4-2026-10-16.md`, `plan093-security-review-4-2026-10-16.md`, `plan093-review-5-2026-10-16.md` | plan | 0.9.3 | static | `29489717` (round 1), `9bbf9935` (round 2), `57545914` (round 3), `92ecf498` (round 4), `d228ef92` (round 5) (reviewed heads on branch `docs/ac1-plan-0-9-3-bookkeeping`) | N/A | repository checkout | 2026-10-16 | Independent Tier 2 and security-specialist reviewers (subagents with model override `opus`; self-reported `claude-opus-5-5`; Builder `claude-sonnet-5-5`; identities not authenticated) | see each record | recorded in Git (added by the pull request that carries revision 0.9.3) | repository lifetime | `FAIL` for rounds 1 to 4, then `PASS` for round 5 (rounds 1 and 2: REQUEST CHANGES from both reviewers in each round; round 3: Tier 2 APPROVE WITH NON-MATERIAL FINDINGS, security REQUEST CHANGES; round 4: REQUEST CHANGES from both reviewers; round 5: APPROVE WITH NON-MATERIAL FINDINGS from both reviewers); the findings were applied in later commits; the wording edits after round 5 (commit `9d0c2f75`) were reviewed afterwards by a security-specialist reviewer, APPROVE WITH NON-MATERIAL FINDINGS, recorded in `pd648-review-1-2026-10-17.md` | records are condensed summaries of the reviewers' reports; no round approves anything; the reviewers were commissioned by the Builder; `ASSUMED`: the cap of 5 review rounds was the Builder's choice (no record says who chose it; the choice is inferred from the 0.9.3 text "the Tier B cap of 5 is reached"; ledger row O63 item (4) left the review-cap tier for 0.9.3 to the owner, who approved the stop at five rounds in ledger row O68 item (1)), the plan's own tier is A (builder 5, Tier 2 review 11) and no record states the basis for the cap of 5, so a higher cap would have allowed further rounds; round 5 had no material finding |
| `plan094-review-1-2026-10-17.md` | plan | 0.9.4 | static | `9813d54f` (round 1 reviewed head; a pre-rebase commit that is on no branch now, so the record's text is the evidence) | N/A | repository checkout | 2026-10-17 | Independent Tier 2 and security-specialist reviewers (subagents with model override `opus`; self-reported `claude-opus-5-5`; Builder `claude-sonnet-5-5`; identities not authenticated) | see the record | recorded in Git (added by the pull request that carries revision 0.9.4) | repository lifetime | Tier 2 REQUEST CHANGES; security APPROVE WITH NON-MATERIAL FINDINGS; the findings were applied in later commits that are not re-reviewed | the record approves nothing; the owner's decision of `COMPLETE` was recorded afterwards by ledger row O64; the reviewers were commissioned by the Builder |
| `plan094-review-2-2026-10-17.md` | plan | 0.9.4 | static | `8ae7505a` (round 2 reviewed head on branch `docs/ac1-plan-0-9-4-status`, after the rebase onto `f87329fd`) | N/A | repository checkout | 2026-10-17 | Independent combined Tier 2 and security-specialist reviewer (one subagent with model override `opus`; self-reported `claude-opus-5-5`; Builder `claude-sonnet-5-5`; identity not authenticated) | see the record | recorded in Git (added by the pull request that carries revision 0.9.4) | repository lifetime | `PASS` (APPROVE WITH NON-MATERIAL FINDINGS; no material finding); the findings were applied in the next commit, which is not independently reviewed | the record approves nothing; revision 0.9.4 was not approved by a ledger row when this record was made (ledger row O65, merged `2b13898e`, #654, approved it later); the reviewer was commissioned by the Builder |
| `plan095-review-1-2026-10-17.md` | plan | 0.9.5 | static | `ab8ec327` (round 1), `cc891765` (round 2), `4ddf0603` (round 3, delta check) (reviewed heads on branch `docs/ac1-plan-0-9-5`) | N/A | repository checkout | 2026-10-17 | Independent Tier 2 and security-specialist reviewers (subagents with model override `opus`; self-reported `claude-opus-5-5`; Builder `claude-sonnet-5-5`; identities not authenticated) | see the record | recorded in Git (added by the pull request that carries revision 0.9.5) | repository lifetime | `FAIL` for rounds 1 and 2 (REQUEST CHANGES, one material wording finding each), then `PASS` for round 3 (APPROVE, no findings); the findings were applied in later commits | the record approves nothing; revision 0.9.5 is not approved by a ledger row; the commit that adds this row and the record is not independently reviewed; the reviewers were commissioned by the Builder |
| `plan096-review-1-2026-10-17.md` | plan | 0.9.6 | static | `5a549b87` (round 1), `c84bacf6` (round 2, delta check) (reviewed heads on branch `docs/ac1-plan-0-9-6`) | N/A | repository checkout | 2026-10-17 | Independent Tier 2 and security-specialist reviewers (subagents with model override `opus`; self-reported `claude-opus-5-5`; Builder `claude-sonnet-5-5`; identities not authenticated) | see the record | recorded in Git (added by the pull request that carries revision 0.9.6) | repository lifetime | `PASS` (round 1: APPROVE WITH NON-MATERIAL FINDINGS from both reviewers, no material finding; round 2: APPROVE, no findings); the findings were applied in `c84bacf6` | the record approves nothing; revision 0.9.6 is not approved by a ledger row; the commit that adds this row and the record is not independently reviewed; the reviewers were commissioned by the Builder |

The tested-commit cells of the rows above name either the reviewed or tested head (a branch commit that may no longer exist as a separate commit after the squash merge) or the commit where the artifact landed on `main`; a bare SHA is a reviewed or tested head where a review record exists and otherwise the commit where the artifact landed on `main`, and each review record states the exact head it reviewed.

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1, EG2 and EG4 to EG6 `PASS` at their stated proof classes (EG1 to EG6 `PASS` in the text approved as revision 0.8.8; O57 records that approval, states that EG3 is `PASS` in it and sets no other Exit Gate result; revision 0.9.1 set EG3 `PENDING`, which O60 approved, superseding O57's EG3 `PASS` for that revision). EG3 is `PASS` for revision 0.9.2 at the approved commit `8a08e61d5158ac3d58f0436f416d827e9f751236`, in force by ledger row O62 (merged `0508ac3b`, #647); the 0.9.2 wording that follows is kept as the historical record of the route, not as the present state: it was `PENDING` under its narrowed assertion; revision 0.9.2 (DRAFT) proposed `PASS`, which comes into force only by a closing ledger row that quotes the owner's typed decision, and only when the owner approves 0.9.2 in the owner's own words, a binding ledger row records it naming the approved commit by SHA, and the independent closure-head run of the Pass-threshold searches meets the threshold under the conditions in the EG3 row; until that approval no commit holding the 0.9.2 text is a closure candidate head. EG3 relies on the owner-approved exception of ledger row O55 for line 306 and on row 37 as authorized by O60 for the items it lists at `324982e3`. Revision 0.8.9, approved by O58, also read EG3 `PASS` on the earlier assertion, which the reviews of 2026-10-15 showed false; at the 0.9.2 wording no ledger row superseded O58's approval; ledger row O62 item (4) then superseded O58's EG3 statement in part and prospectively, so the only EG3 `PASS` in force is the one O62 sets, and this plan relies on no EG3 `PASS` of any earlier revision.
- Required capability maturity: `Verified` (static) is the target and, by ledger row O62 and the closure record #628, the effective maturity (recorded in revision 0.9.3). It was claimed in the text approved as revision 0.8.8 (ledger row O57 records that approval; it does not mention `Verified`); in revisions 0.9.1 and 0.9.2 (DRAFT) EG3 was `PENDING`, so `Verified` (static) was not claimed until O62 set EG3 `PASS` under its narrowed assertion; not a closure verdict.
- Rollback viability: exercised in a scratch worktree (closure candidate, "Rollback or forward-repair result"); not exercised in a pull request.
- Residual-risk authorization: ledger row O59 (merged `a48f7f2c`) authorizes section 15 rows 1 to 35 as written (row 28 with expiry 2026-11-12) and row 36 (`VG-1`) on the terms O59 states, and ledger row O60 (merged `354ff39e`) authorizes section 15 row 37 for the items it lists at `324982e3`, with the temporary control and scope written there, on O60's terms (Severity Low; Owner Repository owner; Expiry 2026-12-31; closure phase: every affected document receives a reviewed citation cleanup at its next scheduled revision or via a dedicated cleanup revision, whichever occurs first, and the owner explicitly includes ledger rows O18 and O19 within row 37's scope so that they can be formally retired by a subsequent binding ledger row superseding their v1.5 meaning; only the items row 37 lists at `324982e3`; the row's own cells still read as proposals, and O60, not the cells, states these terms); authorizing a row accepts its risk on its stated terms and does not adopt its factual statements as verified; a later change to the text, severity, temporary control, owner or expiry of rows 1 to 36, other than to match O59, does not carry the authorization (O59 item (1)); O60's authorization of row 37 does not carry to a changed row (O60 item (2)), so row 37 is kept byte-identical to its text at `324982e3`; O55 approved the line 306 residual by name and O56 re-dated the review-independence residual to 2026-11-12. Authorization of each row ends on its stated expiry and does not extend it: section 15 rows 2 and 7 would have expired on 2026-10-26; the owner closed them on 2026-10-17 in ledger row O66; rows 3, 4, 5, 6 and 8 would have expired on 2026-11-12 (row 3: "SC-1 registered by 2026-11-12"); the owner closed them on 2026-10-17 in ledger row O69, with their risks accepted and no mitigation claimed.
- Evidence Manifest: no section 16 row reads `PENDING`. Ledger row O60 superseded, as required evidence, the earlier review record of the closure candidate (`closure-candidate-review-1-2026-10-13.md`) and the EG3 notes with the line 306 label correction; both keep `PARTIAL` as records and are not required for closure. Four rows are `PARTIAL` (as of revision 0.9.2; revisions 0.9.3 to 0.9.6 change none of their Results, and the closure record #628 now exists): the two superseded rows above, kept as records; the closure candidate (`closure-record-candidate-2026-10-13.md`), required and resolved only by an accepted closure record; and the row for PR #641 and the pre-run, which stays `PARTIAL` in this plan; the closure-head run record, added as a new file, is the evidence that replaces it for closure (#641 merged as `4ca9e487`). The closure record (#628) now exists and the owner accepted its final text (ledger row O63, 2026-10-17); the closure record states that it resolves the closure candidate row, and by this revision's reading, since O63 records the acceptance, that row is resolved; it stays `PARTIAL` as a record, and O63 item (3) leaves that Result to a plan revision the owner approves. The closure record states the manifest conclusion; this plan gives no complete/incomplete value of its own.
- Conflict of evidence (`AGENTS.md` section 0), recorded here for the owner and resolved in approach by ledger row O60: the text approved as revision 0.8.8 (O57) set EG3 `PASS` and the capability `Verified` (static) on the assertion "no live reliance on a weakened meaning left uncorrected", which the reviews of 2026-10-15 showed false. The owner approved the narrowed EG3 assertion (O60). The read-only pre-run at `324982e3` (run by the Builder, not independent; no repository record; `UNKNOWN` to a repository reader) reported two uncovered lines, edited by PR #641 (merged `4ca9e487`). At the 0.9.2 wording the EG3 Result under the narrowed assertion was `PENDING` until the conditions in the EG3 row were met. Ledger row O62 (merged `0508ac3b`, #647) resolved it: the conditions were met on the closure-head run record, EG3 is `PASS`, and O62 item (4) superseded O58's EG3 statement in part. Revision 0.9.3 decides nothing by itself.
- Readiness: `READY_FOR_CLOSURE`. The closure record was merged in #628 (`5578b864`, merged by the shared repository account `veridexaicom-source`, which agent sessions also use, so who performed the merge is not recorded; 0 reviews); the verdict is the owner's message of 2026-10-14 quoted in the record; ledger row O62 item (5) says the owner accepts the closure record separately, and ledger row O63 (2026-10-17) records that acceptance of the final text.
- Closure record: candidate merged in #619 (`58546546`); closure record `docs/evidence/agent-contract-ac-1/closure-record-2026-10-14.md` merged in #628 (`5578b864`, 2026-10-16; the owner accepted its final text, ledger row O63, 2026-10-17).
- Closure verdict/UTC/approver: `PASS`; Verdict UTC 2026-10-14T10:12Z (verdict issued 2026-10-14, draft basis, as the record states); closure effective 2026-10-16T17:38:40Z (ledger row O62 merged as `0508ac3b`, #647; its condition (6) diff printed nothing, per the closure record); approver: repository owner. This line states what the closure record says; the closure record, not this plan, is the source.
