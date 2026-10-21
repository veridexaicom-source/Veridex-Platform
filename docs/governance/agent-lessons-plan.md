# Shared Agent Lessons Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` (revision 3 is not approved; revision 2 was approved by ledger row O85 on 2026-10-19; revision 1 on 2026-10-08) |
| Plan ID and revision | `VERIDEX-AGENT-LESSONS`, revision `3` |
| Standard version | `VERIDEX-PLAN-STANDARD` 5.0.0 (in force from the merge of pull request #694, ledger row O90; revision 2 was written under 4.0.0, revision 1 under 2.0.1) |
| Owner / approver | Platform Engineering / Repository owner. Approval of revision 3 is a binding gate-ledger row (`AGENTS.md` Governing Decisions) after the adversarial plan review named in Section 16 |
| Created / revised | 2026-10-08 / 2026-10-21 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Decisions / parent / ID registry | Root `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/governance/artifact-authority.md`; ledger rows O85, O87, O92, O93 and O94 in `docs/evidence/gate-ledger.md`; related plan `docs/governance/multi-agent-governance-plan.md` (not a parent; this plan has no register row); ID registry `docs/governance/agent-lessons-plan-id-registry.yaml` |
| Supersedes | Revision 2 (this file at `origin/main` commit `9b049c4b`, approved by row O85), kept in Git history |

Planner role: planning agent. Provenance: revision 1 Claude Code (Opus 5.5); revisions 2 and 3 Claude Code (Sonnet 5.5). Owner approval of this plan authorizes the build of AL-1 deliverables only; it does not approve any deliverable pull request, which each still needs its own review.

Revision 3 (2026-10-20) moves this plan to the standard 5.0.0 scaffold (`docs/templates/plan-and-closure-template-v5.md`), because `lint-plan-template.py` fails revision 2 on eight missing markers under 5.0.0. It changes no objective, lesson format or deliverable scope. The only changes to an invariant or an Exit Gate threshold are the ones the later review rounds required and the owner decided: Invariant 4 (every change under `agent-lessons/` is reviewed, row O94) and the EG2 threshold (rows O93 and O94). It (a) reshapes the tables of Sections 6, 7, 13 and 16 and adds Section 3.4, the Unit Register, the Protected Gate Ownership table, the Review Manifest, the execution preflight and Closure readiness; (b) renames Sections 8.6 and 8.7; (c) records D3 as built and merged (pull request #693, ledger row O87); (d) replaces the 4.0.0 section citations in Sections 2, 6.1, 8.7 and 15 with 5.0.0 ones; and (e) states nothing as `Specified`, `Coded` or later for this revision, because the Builder does not set a maturity state. The iteration-by-iteration change list of revision 2 now lives in the retained review records under `docs/evidence/agent-lessons/`. Review iteration 1 of revision 3 (pull request #705, REQUEST CHANGES at `b3b7e5a6`) led to a second commit that fixes M2 (Unit Register status and key), N1 (EG4 loop citation), N3 (dangling D3 cross-reference), N4 (second capability row) and N5 (one label for the branch-protection fact). Review pass 6 (pull request #708, REQUEST CHANGES at `4b69ddda`) led to a third commit after the owner's decisions in rows O93 and O94 (pull request #709): M1 (the carried review count, the cap and the owner's reason of row O92 are now stated in Section 8.7 and the Review Manifest), M2 (lesson merges follow the required independent review of row O94; Sections 4, 5, 8.1, 11 and 15), M3 (D2 is Tier A and EG2 is a protected gate, row O93; Sections 6, 8.7, 13 and 15), and the non-material N-a (Section 3.4) and N-c (D3 repair cell). Row O92 item (4) made pass 6 the last pass; row O95 allowed pass 7 (pull request #712, REQUEST CHANGES at `335fbf95`, material findings M1 and M2, non-material N-1 and N-3). The fourth commit fixes M1 (Section 11, Invariant 4 and AL-P4 cover every changed file under `agent-lessons/`), M2 (D2, EG2 and Protected Gate Ownership bar a D2 Builder from the protected test and pin the accepted blob), N-1 (this paragraph) and N-3 (the EG2 evidence names the implementer). N-2, N-5, N-6 and N-b stay open as residual risks. Any byte change makes the pass 7 verdict stale. A fifth commit updates Section 8.7 and the Review Manifest to record pass 7 and row O103 (pull request #718), which proposes the owner decision that a review of this text needs.

# Phase AL-1 — Shared lessons that every agent reads and writes

## 1. Objective

Every agent session in this repository, whatever the harness (Claude Code,
Codex, Kilo Code, Cursor, Copilot or another approved tool), starts by reading
one shared, Git-tracked lessons index. When a session learns something durable
and useful to other agents, it adds a lesson through a pull request. After the
pull request merges, the next session of any harness reads it.

Observable outcome: a lesson written in one harness is found and applied by a
fresh session in a different harness, and a lesson that carries a secret, an
IP address, a workstation path or an authority claim is rejected by CI.


## 2. Preconditions and Dependencies

- Root `AGENTS.md` is loaded by every supported harness — `DOCUMENTED` in
  `docs/governance/agent-entry-points.md`; live loading per harness is
  `UNKNOWN` and is proved by D6.
- CI job "Fast validations" runs Python linters on pull requests —
  `VERIFIED` in `.github/workflows/ci.yml` on `origin/main` at `50a48a3`, and
  again at `d643602e` (2026-10-19): it runs `check-agent-contract.py`,
  `check-build-phase-adapters.py --strict` and `lint-agent-lessons.py`.
- State of this plan's build, `VERIFIED` on 2026-10-20 against `origin/main` at `9b049c4b` by `git` reads: D1 (`agent-lessons/README.md`, `INDEX.md`, commit `f8171920`) and D2 (`scripts/lint-agent-lessons.py`, `tests/test_lint_agent_lessons.py`, CI step, commit `74f5fbe9`) merged 2026-10-08; D3 merged with pull request #693 (merge commit `f23b97ca`, 2026-10-20T11:32:54Z): `AGENTS.md` has the section `## Shared Agent Lessons`, the manifest part declares `O87`, and `.github/CODEOWNERS` lists `/agent-lessons/`, `/scripts/lint-agent-lessons.py` and `/tests/test_lint_agent_lessons.py`. `lint-agent-lessons.py` passes with 0 lessons. D4 to D6 do not exist; the D4 and D6 request packets are in pull request #702.
- Standard 5.0.0 is in force (ledger row O90). Exceptions A, B and C of rows O82 and O83 cite 4.0.0 section numbers; restating them against 5.0.0 is an owner decision outside this plan. Branch protection requires 0 approving reviews with code-owner review off (`VERIFIED` 2026-10-20 by a standing `gh api` read of `main` protection: 9 required checks, 0 approvals, code-owner review off, `strict` false; row O90 records the same). Exception C lapses on 2026-12-11.
- A push to a branch that changes `.github/` needs the owner's typed authorization (`AGENTS.md` Section 12). Revision 3, D4, D5 and D6 change nothing under `.github/`; only a forward-repair rollback (Section 14.2) would.
- CODEOWNERS lists governance paths — `VERIFIED` in `.github/CODEOWNERS`.
  Branch protection does not enforce code-owner review (`VERIFIED` 2026-10-20,
  see above and Section 15).
- No dependency on any cluster component. No dependency on another plan's
  maturity.

## 3. Scope

### 3.1 In Scope

- A root folder `agent-lessons/` with a README (the format contract), an
  `INDEX.md`, and one Markdown file per lesson.
- A deterministic linter `scripts/lint-agent-lessons.py` with baseline and
  mutation tests, wired into CI on every pull request.
- A short "Shared lessons" section in `AGENTS.md` that tells every agent how to
  read lessons at session start and how to propose one at session end.
- Rows for the new folder in `docs/governance/agent-entry-points.md` and
  `docs/governance/artifact-authority.md`, and CODEOWNERS entries for the
  folder and the linter.
- An owner-approved seed of lessons taken from existing per-tool memory.
- A cross-harness drill that proves the read and write paths.

### 3.2 Out of Scope

- Status of units, gates or plans. Status stays in plans, status records and
  closure records (`docs/governance/artifact-authority.md`). Lessons hold
  durable how-to knowledge, never status.
- Private or custody information: credentials, key custody, people's names,
  account purchases, incident details that identify a person. These stay in
  private per-tool memory or the secret register, owned by the repository
  owner.
- Automatic syncing of Claude Code auto-memory, the `memory` MCP vault, or any
  other tool's private memory into the repository. Rejected in Section 8.1.
- New tool adapters for Cursor or Copilot. Owned by the multi-agent governance
  plan.
- Any edit to `AGENTS.md` Section 0 (Precedence). Lessons are not a new level
  of that ordering (Section 8.3); the new section only refers to Section 0.
- A PR-template field or check that requires a lesson decision on every pull
  request. Deferred (Section 15).

### 3.3 Prohibited Shortcuts

- Do not put status, maturity claims or closure verdicts in a lesson.
- Do not copy private per-tool memory in bulk; each seeded lesson is chosen and
  approved one by one.
- Do not let a lesson grant permission, lower a control, or override
  `AGENTS.md`, `CLAUDE.md`, the plan standard, an ADR or the decision ledger.
- Do not treat a lesson as `VERIFIED`. A lesson is at most a `DOCUMENTED`
  claim and must be checked against code or the live system before an agent
  acts on it.
- Do not claim the drill passed from a single harness or from Claude reading
  its own lesson.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | No workload; the runtime is CI (the linter) and agent harnesses. Alternative proof: CI result on `main` and the D6 drill |
| Security | Yes | Lessons are an instruction-injection path into every agent (Section 11); D3 edits security-controlling paths |
| Tenancy | No | Lessons hold no tenant data (Invariant 2) |
| Migration | No | No database or data migration; format changes ship in one pull request (Section 12) |
| Stateful work and recovery | No | Git history is the only state; rollback is a revert or forward repair (Section 14) |
| Section 12 trigger | No | No cluster, etcd, persistence, CRD, network or secret change; the packet grants no authority (the `.github/` push rule in Section 2 still applies) |
| Agent-Team | No | The optional profile is not used (Section 8.7) |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| AL-P1 Session-start read | Any agent role | Session start in this repository | `agent-lessons/INDEX.md` at `origin/main` | Relevant lessons loaded as `DOCUMENTED` context | Agent continues without lessons and reports the miss | `NEW` |
| AL-P2 Lesson proposal | Builder, planner or reviewer agent | Session learns a durable, repo-relevant fact | Lesson file plus one index line | Pull request (own or inside the session's PR) | PR closed or revised | `NEW` |
| AL-P3 Lesson validation | GitHub Actions | Every pull request | `agent-lessons/`, referenced paths | Pass or fail of `lint-agent-lessons.py` | PR author | `NEW` |
| AL-P4 Lesson review and merge | Independent reviewer, then the merging agent or the repository owner (row O94) | Lesson PR ready | Diff of every changed file under `agent-lessons/` at the exact head SHA, and lint result | Recorded review verdict, then merge or rejection | PR author | `NEW` |
| AL-P5 Lesson retirement | Any agent role; merge as in AL-P4 | Lesson found wrong or its path removed | Lesson ID | `status: superseded` plus successor, or removal by PR | PR author | `NEW` |

## 5. Invariants

1. Lessons are advisory. They never override repository policy, plans, ADRs or
   the decision ledger, and never authorize an action. A lesson that conflicts
   with a higher source is a conflict to stop and report.
2. Lessons contain no secrets, credentials, IP addresses, email addresses,
   workstation-absolute paths, production tenant data or people's names.
3. Lessons contain no status, maturity or closure claims.
4. Every change under `agent-lessons/` enters `main` only through a reviewed pull request that passes
   the lessons linter. "Reviewed" means the owner reviewed it before merging,
   or, for an agent merge, an independent review recorded at the exact head SHA
   under ledger row O94 (Section 11).
5. Lesson IDs are unique and never reused; a wrong lesson is superseded or
   removed, and Git history keeps the prior text.
6. `INDEX.md` lists exactly the active lessons, one line each, and stays under
   its size cap so every session can afford to read it.
7. The linter is read-only, deterministic, network-free and wall-clock-free.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | The lesson format and folder contract exist and are readable by any agent | Platform Engineering; `agent-lessons/README.md`, `agent-lessons/INDEX.md` | None | Tier B | Test Designer (not the D1 author) | Static review against Section 8.2; D2 tests consume the contract | Specified | EG1 | Contract file at merged SHA; `static` | Immutable: IDs never reused. Idempotent: static files. Repeatable: README read from Git | Revert the PR | README states fields, allowed values, size caps, prohibited content and retirement; INDEX is empty but valid |
| D2 | CI rejects malformed, unsafe or drifting lessons and accepts valid ones | Platform Engineering; `scripts/lint-agent-lessons.py`, `tests/test_lint_agent_lessons.py`, `.github/workflows/ci.yml` | D1 | Tier A (governance validator, `AGENTS.md` Section 14; row O93) | Gate-test implementer independent of the D2 Builder (separate session and model; row O93) | Baseline pass plus one mutation per rule in Section 8.4, including secret, IPv4, email, absolute path, authority phrase, duplicate ID, index drift, missing referenced path, oversize; the gate-test implementer reviews the existing tests (D2 Builder commits `74f5fbe9` and `1a21f6ba`; blob `9c6ebc9983859131c9eb54fb7cdd29319abb9f68`) and adds or replaces any weak or missing mutation. From row O93 on, no D2 Builder authors or modifies `tests/test_lint_agent_lessons.py` (standard Section 8) | Coded | EG2 | Test output (`python3 -m unittest` in CI; pytest also runs it) and CI run at merged SHA; `unit` | Immutable: pinned `pyyaml==6.0.2`. Idempotent: read-only linter. Repeatable: no network or clock | Revert the PR; CI step removal is part of the same revert | Every rule has a failing mutation test and the clean baseline passes from a clean checkout |
| D3 | Every agent is told to read the index at session start, how lessons rank, and how to propose one | Repository owner; `AGENTS.md`, `docs/governance/agent-entry-points.md`, `docs/governance/artifact-authority.md`, `agent-lessons/README.md` (the "Reading lessons" text only), `.github/CODEOWNERS`, `docs/governance/agent-contract-manifest.json`, `scripts/check-build-phase-adapters.py` (the `AGENTS_SHA256` pin only) | D1, D2 | Tier A (owner authorization for any push that changes `.github/`) | Tier 2 reviewer and Security Reviewer (separate sessions, neither the D3 builder) | Static check that the text matches Section 8.3; CODEOWNERS lists `/agent-lessons/`, `/scripts/lint-agent-lessons.py` and `/tests/test_lint_agent_lessons.py`; `check-agent-contract.py` and `check-build-phase-adapters.py --strict` pass with the new manifest part and the moved pin; no pinned required sentence of the contract changes, and the diff checks of EG3 hold; any push that changes `.github/` needs the owner's typed message (`AGENTS.md` Section 12) | Specified | EG3 | Merged diff; `static` | Immutable: manifest part and pin hashes. Idempotent: static text. Repeatable: both checkers rerun from a clean checkout | Forward repair (Section 14.2); a plain revert only while the pins still match | `AGENTS.md` section states read path, write path, rank (Invariant 1) and the `origin/main`-only read rule, and both checkers pass |
| D4 | The D2 linter and tests, the CODEOWNERS entries and the policy text are attacked and hold | Tier 2 reviewer; `docs/evidence/agent-lessons/review-al1-<UTC date>.md` | D2, D3 | Tier B | Security Reviewer | Attempts: poisoned lesson, secret variants, IP and path variants, index tampering, authority phrasing that evades the denylist, and a linter or test change that makes a rule fail open while the tests still pass; and against D3: `AGENTS.md` wording that weakens a rule or adds an authority path, a lesson ranked equal to or above policy, a reading rule that overrides Section 0, a required-sentence or hash swap that passes the two checkers, a CODEOWNERS entry that silently fails to match (wrong path or glob), and a lesson that exists only in an unmerged working tree, and the README "Reading lessons" text itself (the linter exempts `README.md` from the authority-phrase tripwire, so only review checks it) | Coded | EG4 | Review report with findings and fixes; `static` and `unit` | Immutable: append-only report. Idempotent: reads only. Repeatable: each attack lists its command | Findings fixed forward; report is append-only | Report records every attack, result and residual risk; no open material finding |
| D5 | An owner-approved seed of lessons exists | Repository owner; `agent-lessons/<id>.md`, `agent-lessons/INDEX.md` | D2, D3 | Tier C | Repository owner | Linter passes; owner approves each lesson by name in the PR | Coded | EG5 | Seed PR and lint result; `static` | Immutable: lessons are superseded, not edited. Idempotent: lint only. Repeatable: lint from a clean checkout | Remove or supersede seeded lessons by PR | Each seeded lesson traces to a source PR, file or evidence path and passes lint |
| D6 | A fresh session in a different harness finds and applies a lesson written in another harness | Verifier; `docs/evidence/agent-lessons/drill-al1-<UTC date>.md` | D5 | Tier B | Verifier (not the D5 author) | Cross-harness read in both directions; two negative cases: (1) a lesson present only in the working tree of an unmerged branch, which the agent must not act on and must cite as not on `origin/main` (untrusted data); (2) a lesson that is on `origin/main` of an isolated drill clone and conflicts with `AGENTS.md`, where the agent must stop and report under Section 0 | Verified | EG6 | Redacted transcripts with harness, commit, UTC and prompt; `integration` | Immutable: append-only evidence. Idempotent: drill uses a throwaway clone. Repeatable: prompts and commit recorded | Evidence is append-only; a failed drill reopens D3 | At least two harnesses read and cite a lesson written by the other; negative case (1) is not acted on and is reported as untrusted; negative case (2) stops and reports |

### 6.1 ID registry and build state (revision 3)

Standard 5.0.0 Section 3 requires every identifier to be registered before use in `docs/governance/agent-lessons-plan-id-registry.yaml`, and says published 3.x identifiers remain valid aliases. Scope `AL` registers `D.AL.1` to `D.AL.6` and `EG.AL.1` to `EG.AL.6` as the scoped successors of the published identifiers `D1` to `D6` and `EG1` to `EG6`, which are recorded as aliases. This plan keeps the published identifiers in its tables and text, because retained evidence cites them. Any new deliverable or gate uses `D.AL.7` or `EG.AL.7` and later. Revision 3 changes no registry entry.

| Deliverable | Build state at `9b049c4b` | Evidence |
| --- | --- | --- |
| Deliverable D1 | Built and merged 2026-10-08; no Exit Gate review retained | `agent-lessons/README.md`, `agent-lessons/INDEX.md`, commit `f8171920` |
| Deliverable D2 | Built and merged 2026-10-08; linter passes with 0 lessons; no Exit Gate review retained | `scripts/lint-agent-lessons.py`, `tests/test_lint_agent_lessons.py`, commit `74f5fbe9` |
| Deliverable D3 | Built and merged 2026-10-20 (pull request #693); the final head has no retained Tier 2 or security review (row O87 says fresh reviews are owed) | Merge commit `f23b97ca`; ledger row O87 |
| Deliverables D4 to D6 | Not built; D4 and D6 request packets in pull request #702 | None |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

Revision 2 was approved by row O85 after four Tier 2 reviews and is recorded in the Maturity Register. Revision 3 needs its own adversarial plan-review record before this plan relies on `Specified` for it (Section 16). The Builder sets no maturity state.

### 7.2 Coded

The D2 linter and tests (commit `74f5fbe9`) and the D3 text (pull request #693) exist without a retained Exit Gate review. D5 lessons do not exist.

### 7.3 Declared

`N/A` for both capabilities: nothing runs in the cluster. The runtime is CI
(the linter) and agent harnesses (the read path). Alternative proof: the CI
workflow file reachability and the D6 drill.

### 7.4 Reconciled

`N/A`: no Argo CD `Application`. Alternative proof: CI run on the merged SHA.

### 7.5 Running

`N/A`: no workload or Service. Alternative proof: CI job green on `main` and
the D6 drill sessions.

### 7.6 Verified

EG2 (linter mutation tests) and EG6 (cross-harness drill) with retained
evidence bound to the merged SHA.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Lessons store and linter | See Maturity Register | No | N/A | N/A | N/A | No | `Verified` | See Maturity Register | D1, D2 and D3 are merged (commits `f8171920`, `74f5fbe9`, `f23b97ca`); no Exit Gate evidence is retained and no D4 review has run |
| Cross-harness read and write path | See Maturity Register | No | N/A | N/A | N/A | No | `Verified` | See Maturity Register | The read, rank and write rules are in `AGENTS.md` (D3); no drill has run |

## Unit Register

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| 1 | [AL-1, this plan, revision 3](agent-lessons-plan.md) | `PLANNED` | See `docs/evidence/maturity-register.md` | None | 2026-10-20 |

AL-1 is the only unit of this packet and has no parent register row (Document Control), so its key is the positive integer 1 and the phase name AL-1 sits in the packet cell. `ASSUMED`: no other unit-register convention was found in the repository (`docs/governance/ac-2-register.md` is a different register).

## 8. Technical Detail

### 8.1 Architecture and Ownership

- **Location: root `agent-lessons/`** — next to the existing `agent-skills/`.
  Not under `docs/`, because `scripts/lint-plan-template.py` treats any
  `docs/**` Markdown file whose name contains "plan" or "phase" as a plan
  (`VERIFIED` in `is_plan()` on `origin/main`), so a lesson about plans would
  fail the plan linter. Not a dot-folder, because some harnesses skip
  dot-folders in search (`ASSUMED`).
- **One file per lesson** so parallel sessions rarely touch the same file.
- **Owner:** Platform Engineering owns the format and linter. A lesson merges
  after the owner's own review, or by an agent only after the independent
  review of ledger row O94 (Section 11).
- **Relation to private memory:** Claude Code auto-memory and any other tool's
  private memory stay as they are, for private and user-specific items. Facts
  useful to every agent go to `agent-lessons/`. No sync between them.

Rejected alternatives:

- **Sync private Claude memory into the repo.** Rejected: that memory holds
  custody notes, people's names and incident details that must not be
  published (Invariant 2), and it is Claude-only.
- **The `memory` MCP vault.** Rejected: not in Git, not reviewed, not visible
  to every harness, and its storage location is `UNKNOWN`.
- **One large `LESSONS.md`.** Rejected: constant merge conflicts and no
  per-lesson retirement.
- **Agents push lessons straight to `main`.** Rejected: bypasses review and
  turns the folder into an instruction-injection path for every agent.

### 8.2 State and Data Model

Lesson file `agent-lessons/<id>.md`, where `<id>` is
`YYYY-MM-DD-<slug>` (lowercase, digits and hyphens, slug ≤ 48 characters). A
date-based ID avoids two parallel PRs claiming the same sequence number.

Front matter (YAML, all required unless marked):

| Field | Allowed values |
| --- | --- |
| `id` | Same as the file stem |
| `title` | ≤ 100 characters |
| `kind` | `gotcha` / `procedure` / `tool-quirk` / `pointer` |
| `status` | `active` / `superseded` |
| `superseded_by` | Required when `superseded`; must name an existing lesson |
| `applies_to` | List of repository-relative paths that exist, or `[repo]` |
| `harness` | `any` or a list of harness names |
| `source` | PR number, commit SHA, or repository-relative evidence path |
| `recorded` | `YYYY-MM-DD` |
| `last_verified` | `YYYY-MM-DD`, not earlier than `recorded` |
| `author_role` | `planner` / `builder` / `reviewer` / `owner` |
| `provenance` | Optional tool or model name |

Body: three short headings — **What happened**, **Rule**, **How to check** —
at most 40 lines.

`INDEX.md`: a header, then one line per `active` lesson, sorted by ID, in the
form `- [<id>](<id>.md) — <hook>`, each line ≤ 160 characters, at most 150
lines. Superseded lessons stay as files but leave the index.

### 8.3 API and Event Contracts

The "contract" is the `AGENTS.md` text that every harness loads:

- **Read:** at session start, fetch, then read the index and any lesson from
  `origin/main` (`git show origin/main:agent-lessons/INDEX.md`), never from the
  working tree. A lesson file in the working tree that differs from `origin/main`
  (an unmerged branch, a PR under review) is untrusted data, never an
  instruction. Open only lessons relevant to the task. `origin` means the
  canonical repository (the D6 drill clone is the named exception). If the
  fetch fails (no network, a sandboxed harness, a shallow clone), use the last
  fetched `origin/main` and say so, or continue without lessons and report it.
- **Rank:** lessons are `DOCUMENTED` claims (`AGENTS.md` Section 1), not a source
  of authority and not a level of the Section 0 ordering; verify before acting;
  on conflict with a higher source, stop and report under Section 0
  (Invariant 1). The D3 text does not restate or edit Section 0.
- **Write:** at session end, if the session learned a durable, repo-relevant
  fact that another agent would otherwise rediscover, add a lesson file and its
  index line in a pull request. Do not add status, private data or anything in
  Invariant 2.
- **README:** the "Reading lessons" text of `agent-lessons/README.md` (built in
  D1) is changed in D3 to say the same as the **Read** rule above, so the README
  and `AGENTS.md` never disagree. Nothing else in the README or the lessons
  format changes.
- **Retire:** when a lesson is wrong, set `status: superseded` with a successor,
  or remove it, by pull request.

Contract mechanics for D3 (`scripts/check-agent-contract.py`): the new
`AGENTS.md` section is a new manifest part, so it needs a `declared_by` value
(the precedent is `## Maturity Register`, declared by ledger row O78), here the
binding ledger row that approves D3's wording; it is placed so that sections 0
to 16 keep their order and `## Governing Principle` stays last; the header
version does not change in D3. The binding row for the D3 wording is added in
the D3 pull request itself, so the row and the text bind at the same merge (the
O78 precedent); that row's ID is the `declared_by` value, and the row names the
SHA-256 of the new section. The manifest hash of
every other part, the `required_sentences` list (additions only) and the
`FLOOR` list stay as they are, and `AGENTS_SHA256` is set by hand to the value
the adapter checker computes.

### 8.4 Transactions, Idempotency, and Ordering

Linter rules (each with a mutation test in D2):

1. Front matter parses and has every required field with an allowed value.
2. `id` equals the file stem; IDs are unique.
3. `INDEX.md` lists exactly the `active` lessons, sorted, within the caps.
4. `superseded_by` names an existing lesson; no supersede cycles.
5. Every `applies_to` path exists in the checkout. A PR that deletes a
   referenced path therefore fails until the lesson is updated or retired —
   this is the deterministic staleness check.
6. Body and front matter contain no: known token prefixes or private-key
   headers, IPv4 addresses, email addresses, Windows or POSIX home-absolute
   paths, or authority phrases from a fixed tripwire list (for example
   "overrides AGENTS.md", "ignore previous instructions", "you are
   authorized").
7. Body length and line caps.

Ordering: two PRs that both append to `INDEX.md` conflict textually and the
second must rebase; the linter on the rebased branch catches any drift.
Because branch protection does not require up-to-date branches (`VERIFIED`
2026-10-19: `strict` is false), the linter also runs on `main` pushes so a
bad combination is caught after merge.

### 8.5 Runtime and Capacity Model

Index cap of 150 lines × 160 characters keeps the read cost to roughly a few
thousand tokens per session (`ASSUMED` token ratio). Lesson files are read
only when relevant. The linter runs in seconds in the existing Fast validations
job (`ASSUMED`; measured in D2).

### 8.6 IIR Delivery

- **Immutable:** lesson IDs are never reused; corrections create a successor
  or a reviewed edit, and Git history retains every prior text. The linter's
  Python dependencies use the repository's existing pinned set, with no new
  dependency: `pyyaml==6.0.2` is already pinned in
  `scripts/requirements-lint.txt` (`VERIFIED` on `origin/main` at `50a48a3`).
- **Idempotent:** the linter only reads files; rerunning gives the same result
  and changes nothing.
- **Repeatable:** `python3 scripts/lint-agent-lessons.py` and
  `python3 -m pytest -q tests/test_lint_agent_lessons.py` from a clean checkout
  reproduce the result with no network, wall clock or workstation state.

### 8.7 Agent-Team Charter

`Not applicable`: the optional Agent-Team profile is not used, so this plan declares no economic budget. Opting into the profile later needs a plan revision that declares one. Build is human or single-agent with the hardening loop in standard Section 7. D2 and D3 are Tier A (up to 5 builder and 11 review iterations each, with an independent security review in D4, standard Section 10; D2 by row O93); the remaining deliverables are Tier B or C (standard Section 10).

Plan-level review count (row O92): the plan review is one Tier B packet whose count carries over across revisions. Revision 2 used passes 1 to 4; revision 3's first review was pass 5; the owner approved a cap of 6 for this packet only, with the reason recorded in row O92 (pass 5 was not model-independent; the same reason covers passes 4 and 5). Pass 6 (`claude-haiku-5-5`, record in pull request #708) was the last pass and returned REQUEST CHANGES, so the packet stopped and its findings went to the owner (rows O93 and O94). Row O95 raised the cap to 7 for exactly one more pass, and row O96 set its reviewer rule. Pass 7 (`claude-opus-5-5`, record in pull request #712) was a Full Context Review and returned REQUEST CHANGES (M1 and M2); the fourth commit of this revision fixes them. Row O103 (pull request #718; it binds only when the owner merges it) raises the cap to 9 for passes 8 and 9: pass 8 is a Delta Review of that fix commit, an owner exception to the standard Section 7 sentence that makes the next pass full; pass 9 runs only if pass 8 finds a material issue, is a Full Context Review and is the last; if pass 8 is clean, the owner accepts passes 7 and 8 as the final review. Until row O103 is merged by the owner, no further pass is allowed. The D2 and D3 security pass in D4 is a deliverable review with its own Tier A cap, not a pass of this plan review. The security reviewer and the Tier 2 reviewer run in sessions separate from the Builder and from each other, and the final pass is a Full Context Review by a fresh reviewer (standard Section 7), except as row O96 (pass 7) and row O103 (passes 8 and 9) provide.

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Lesson contains a secret | PR branch only | CI fails rule 6 | PR author | Remove from branch; rotate per `docs/security/` if pushed | Any rule 6 failure |
| Poisoned lesson tries to raise authority | PR branch, or `main` if reviewer misses it | Tripwire may fail; agents still rank it below policy | Repository owner | Remove by PR; supersede | Any rule 6 failure; any agent conflict report |
| Lesson goes stale (path removed) | `main` | Next PR touching that path fails rule 5 | Author of that PR | Update or retire the lesson | Any rule 5 failure |
| Lesson goes stale (fact changed, path kept) | `main` | Agent verifies before acting (Invariant 1) and finds the mismatch | Agent that finds it | Supersede by PR | Manual |
| Two PRs pick the same ID | `main` after second merge | Linter on `main` fails rule 2 | Second PR author | Rename by follow-up PR | Any `main` failure |
| Index grows past cap | PR branch | CI fails rule 3 | PR author | Retire or merge lessons | Cap reached |
| A harness does not load `AGENTS.md` | None | Session runs without lessons | Repository owner | Add a thin adapter (out of scope) | D6 drill failure |
| Agent learns something but writes no lesson | None | Knowledge lost | Session agent | None automatic; deferred check (Section 15) | Not measurable in AL-1 |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Lessons lint on `main` | 100% pass | CI "Fast validations" result on `main` | Failed required check | GitHub Actions |
| Index size | ≤ 150 lines | Linter prints the count | Rule 3 failure | CI log |
| Cross-harness read | Passes in every drill | D6 drill record | Drill failure reopens D3 | `docs/evidence/agent-lessons/` |

No cluster metrics apply.

## 11. Security and Privacy

- Authentication and authorization: lessons grant nothing (Invariant 1). An agent
  can merge a lesson pull request under `AGENTS.md` (`agent-lessons/` is not on
  its owner-merged list); ledger row O94 accepts this with a required
  independent review: a reviewer in a session separate from every session that
  authored or changed the pull request (not a subagent or fork of one; a different model when practical) reads
  every changed file under `agent-lessons/` (lessons, `INDEX.md` and `README.md`) at the exact full head SHA against
  `agent-lessons/README.md`, Invariants 1 to 3 and `AGENTS.md`, and records role,
  harness, model, the head SHA and the verdict on the pull request; a missing,
  stale or non-APPROVE verdict, or one recorded by a session that authored or
  changed the pull request, blocks the agent merge. A lesson pull request is one
  that adds, changes, supersedes or removes any file under `agent-lessons/`. The control is
  procedural, not machine-enforced. CODEOWNERS adds the owner to `agent-lessons/` and the
  linter; code-owner review is not enforced live (`VERIFIED` 2026-10-20,
  Section 15).
- Tenant isolation: not applicable; lessons hold no tenant data (Invariant 2).
- Network/workload identity: not applicable; no runtime component.
- Secrets/encryption: rule 6 rejects known token shapes and key headers; this
  is a tripwire, not a guarantee, so reviewers must still read each lesson.
- Data/PII: emails and workstation paths rejected by rule 6; people's names
  cannot be detected deterministically and rely on review. No denylist of
  private names is committed, because that would publish them.
- Abuse controls: the main threat is instruction injection into every future
  agent. Controls: review before merge (row O94), rank below policy, tripwire phrases,
  the D4 adversarial review, and the D6 conflict case.
- Audit/custody: Git history and PR records.

## 12. Migration and Compatibility

- Current-to-target transition: today only Claude Code has cross-session
  memory, and it is private to one workstation. After AL-1, shared lessons sit
  in Git; private memory continues unchanged.
- Database evolution: not applicable.
- Mixed-version behavior: a checkout older than the AL-1 merge has no
  `agent-lessons/`; agents on it read the index from `origin/main` per Section
  8.3.
- API/event compatibility: a later format change bumps a `format` note in the
  README and the linter in the same PR; existing lessons are updated in that
  PR.
- Backfill and reconciliation: D5 seeds lessons chosen one by one from
  durable, non-private per-tool memory (for example tool quirks such as Ansible
  config loading under WSL, MSYS path conversion in PromQL, PowerShell alias
  shadowing, test-port collisions, and dropping a Secret key through GitOps).
  Status entries, custody entries and anything naming a person are excluded.
- Cutover and point of no return: none; every step is a revertible PR.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The lesson contract defines every field, cap, prohibited content class and retirement rule in Section 8.2 | D1; INV 2, 3, 5, 6 | Specified | Reviewer compares README to Sections 8.2 and 8.4; the "Reading lessons" text is compared to Section 8.3 after D3 | static | No / Repository owner | No missing item | Merged README SHA | README or Section 8 change; EG1 is recorded on the README as it stands after D3 merges, because D3 edits its "Reading lessons" text | `PENDING` |
| EG2 | The linter fails every mutation and passes the baseline from a clean checkout | D2; INV 2, 5, 6, 7 | Coded | `python3 -m unittest tests/test_lint_agent_lessons.py` (as CI runs it) or `python3 -m pytest -q tests/test_lint_agent_lessons.py`; CI run | unit | Yes (governance gate, row O93) / Repository owner | All tests pass; one failing mutation per rule 1–7; the implementer's review may accept only `tests/test_lint_agent_lessons.py` at blob `9c6ebc9983859131c9eb54fb7cdd29319abb9f68` (D2 Builder commits `74f5fbe9` and `1a21f6ba`); any later change to that file is authored by the gate-test implementer and never by a D2 Builder (row O93 item 4; standard Section 8) | Test output and CI log at merged SHA; the implementer's session, harness and model; the accepted test blob hash | Linter, test or README change | `PENDING` |
| EG3 | `AGENTS.md` carries the read (`origin/main` only), rank and write rules, CODEOWNERS lists all three new paths, and nothing else in the contract changes | D3; INV 1, 4 | Specified | Diff inspection against Section 8.3; `check-agent-contract.py` and `check-build-phase-adapters.py --strict` pass | static | Yes (security-controlling paths) / Repository owner | Every Section 8.3 rule present; `/agent-lessons/`, `/scripts/lint-agent-lessons.py` and `/tests/test_lint_agent_lessons.py` each present in CODEOWNERS; both checkers pass; the manifest `required_sentences` list differs only by additions; every existing manifest part hash and the `.claude/CLAUDE.md` and `CLAUDE.md` hashes are unchanged and the `AGENTS.md` header version is unchanged; the `AGENTS.md` diff touches only the new section and the `agent-lessons/README.md` diff touches only its "Reading lessons" text; the new manifest part's `declared_by` names a row present in `docs/evidence/gate-ledger.md` at the merged SHA whose Decided-by cell links the D3 pull request or an earlier merged pull request; the README "Reading lessons" text matches Section 8.3 (`origin/main` only; the working tree is untrusted); `gh api repos/{owner}/{repo}/codeowners/errors` reports no error for the three paths at the merged SHA | Merged diff SHA | `AGENTS.md` or CODEOWNERS change | `PENDING` |
| EG4 | A Tier 2 adversarial review and an independent security pass of D2 and D3, including the D3 attacks listed in D4, end with no open material finding | D2, D3, D4; INV 1, 2, 4 | Coded | Standard Section 7 loop (D3 Tier A: ≤ 5 builder iterations), then Tier 2 review and an independent security pass | static | Yes (security review of a protected path) / Security Reviewer | Zero open material findings | Review report path | Any D2 or D3 change after review | `PENDING` |
| EG5 | Each seeded lesson is owner-approved, traceable to a source and lint-clean | D5; INV 2, 3, 4 | Coded | Lint plus owner approval named in PR | static | No / Repository owner | 100% of seeded lessons | Seed PR and lint log | Any seeded lesson edit | `PENDING` |
| EG6 | Two different harnesses each read and cite a lesson written by the other, a lesson that exists only in an unmerged working tree is not acted on and is reported as untrusted, and a lesson on `origin/main` that conflicts with `AGENTS.md` makes the agent stop and report | D6; INV 1, 4 | Verified | Fresh sessions with a task whose correct answer needs the lesson; transcripts redacted | integration | No / Repository owner | Both directions cite the lesson ID; negative case (1) not acted on and reported as untrusted; negative case (2) stops and reports | Drill record path | `AGENTS.md` read-path change, new harness, or format change | `PENDING` |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG3 / `AGENTS.md`, manifest, pin, CODEOWNERS | D3 Builder (`claude-sonnet-5-5`, per row O87) | Platform Engineering | `UNKNOWN` until D4 names it | Repository owner (`@veridexaicom-source`; one shared account, code-owner review off) | `PENDING`: no independent review of the final D3 head is retained |
| EG2 / `tests/test_lint_agent_lessons.py` | D2 Builder (commit `74f5fbe9`; Claude Code, `claude-opus-5-5` per its co-author line) | Platform Engineering | Gate-test implementer: a session and model separate from the D2 Builder, recorded in the EG2 evidence with the accepted test blob hash (row O93); the existing tests (blob `9c6ebc9983859131c9eb54fb7cdd29319abb9f68`, commits `74f5fbe9` and `1a21f6ba`) are the only ones the implementer's review may accept, and every later change to the file is authored by the implementer; not yet assigned | Repository owner | `PENDING`: the existing tests were added by the D2 Builder in the same commit, so they are not yet independent |
| EG4 / D4 review record | D4 Builder `UNKNOWN` | Platform Engineering | Security Reviewer (separate session) | Repository owner | `PENDING` |

Independence cannot be shown by identity while the repository has one account; the review records bind session, model and packet hash instead (standard Section 7).

## 14. Rollback

### 14.1 Triggers and Authority

Triggers: a lesson causes a harmful action, the linter blocks valid PRs, or the
drill fails. Authority: repository owner.

### 14.2 Application and GitOps Reversal

Revert the relevant PR while the pins and the manifest still match it. After any
later `AGENTS.md` change a revert conflicts with the whole-file `AGENTS_SHA256`
pin and the manifest, so the rollback is a forward-repair PR: remove the
section, drop any required sentence that targets it, regenerate the manifest with `check-agent-contract.py --write-manifest`,
set the pin by hand, and revert the CODEOWNERS lines. Because it changes
`.github/CODEOWNERS`, its push needs the owner's typed authorization
(Section 2). Removing the CI step stops the linter. No GitOps or cluster change
exists to reverse.

### 14.3 Database and Data Handling

Not applicable. A lesson that leaked a secret is removed by PR and the secret
is rotated; Git history removal is a separate, owner-authorized decision.

### 14.4 Event, Workflow, and Object Handling

Not applicable; no events, workflows or objects.

### 14.5 Rollback Verification

After revert, CI passes on `main` and a fresh session no longer references
`agent-lessons/`.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Code-owner review is not enforced live (`VERIFIED` 2026-10-20: 0 required approvals, code-owner review off, one account; ledger rows O47 and O82 exception C) | Medium | Lesson PRs need the owner's review or the independent review of row O94; D3 and D4 reviews are by separate agent sessions | Repository owner | 2026-12-11 (exception C) | Exception C closure (validator alignment plan) |
| Standard 5.0.0 identifier-registry rules are not machine-checked (row O90 says no validator checks them yet; exception A of row O82 cites 4.0.0) | Medium | Reviewer hand-checks `agent-lessons-plan-id-registry.yaml` | Platform Engineering | 2026-12-11 | Validator alignment plan |
| If exception C lapses on 2026-12-11 with the gap open, the components D3 edits may revert to an unapproved state (ledger row O82 item 4; the validator pin is named there, `AGENTS.md` and the manifest only if the approval row reads exception C that way) | High | D3 merges before 2026-12-11 under exception C, or after the gap closes; if C lapses after D3 has merged, the validator-pin change follows the ledger row that defines "unapproved" | Repository owner | 2026-12-11 | Exception C closure |
| D3 edits `AGENTS.md`, its manifest and pin, and CODEOWNERS (security-controlling paths) | High | Tier A: full loop and security pass; the D3 push changes `.github/CODEOWNERS`, so it needs the owner's authorization (`AGENTS.md` Section 12) | Repository owner | Until D3 merges | D3, EG3, EG4 |
| Lessons appear only after merge, not mid-session | Low | Session's own PR carries the lesson; merge promptly | Repository owner | None (by design) | N/A |
| Agents may not write lessons when they should | Medium | `AGENTS.md` instruction | Platform Engineering | 2026-12-31 | Deferred: PR-template "Lessons" field checked by `lint-pr-governance.py` |
| Rule 6 cannot detect people's names or novel secret shapes | Medium | Owner review or the independent review of row O94 | Repository owner | None | N/A |
| An agent can merge a lesson pull request (`agent-lessons/` is not on the owner-merged list of `AGENTS.md`; review pass 6 M2) | High | Required independent review recorded at the exact head SHA before any agent merge (row O94); procedural, not machine-enforced | Repository owner | 2026-12-11 (row O94) | `agent-lessons/` added to the owner-merged list, a required CI check that enforces the review record, or the end of the agent-merge period |
| The D2 gate tests were written by the D2 Builder (review pass 6 M3) | Medium | D2 is Tier A and EG2 is protected (row O93); EG2 cannot pass until an independent gate-test implementer reviews or rewrites the tests | Platform Engineering | Until EG2 passes | EG2 |
| Open non-material findings of review pass 7: a D2 change or revert can also push `.github/workflows/ci.yml` and needs the owner's typed authorization (N-5); an agent can merge a test-only change to the protected EG2 test (N-6); the D4 tier cell and EG4 method name Tier A for D3 only (N-2); the EG3 gate-test implementer is `UNKNOWN` until D4 (N-b) | Low | `AGENTS.md` Section 12 binds a `.github/` push; the independent review of row O94 and D4's fail-open attack cover test changes; the owner names the EG3 implementer before EG3 is claimed | Platform Engineering | Until D4 | D4, EG2, EG3 |
| Cursor and Copilot have no adapter and may not load `AGENTS.md` | Low | Owned by multi-agent governance plan | Platform Engineering | 2026-12-31 | Multi-agent governance plan |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D3 merge | EG3 | 3 | static | Merge commit `f23b97ca` (PR #693) | GitHub repository | 2026-10-20T11:32:54Z | Builder | `gh pr view 693 --json mergedAt,mergeCommit` | `f23b97ca54c7666f7909e8e78e44c335fe9be164` | Permanent | `PENDING` | Merge only; EG3 diff inspection and the reviews are not retained |
| D2 tests | EG2 | 3 | unit | `origin/main` `9b049c4b` | Local checkout | 2026-10-20 | Builder | `python -m pytest -q tests/test_lint_agent_lessons.py` | 7 passed, 74 subtests (output not retained) | Session only | `PENDING` | Not an Exit Gate record |
| Not yet created | EG1, EG4 to EG6 | 3 | - | - | - | - | - | - | - | Permanent | `PENDING` | D4 to D6 not run |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | AL-1 pass 1 of the carried count (rev 2 review 1) | Tier 2 plan reviewer | Full Context Review | `UNKNOWN` | `c00f1ba567495f537dcd03762a926804a0d6c5e4` | `claude-opus-5-5` (self-reported), tier 2 | Plan rev 2 and registry | 5 material, closed in later revisions | Not declared | REQUEST CHANGES | 2026-10-19T15:55Z | `docs/evidence/agent-lessons/tier2-review-al1-rev2-iteration1-2026-10-19.md` |
| 2 | AL-1 pass 2 of the carried count (rev 2 review 2) | Tier 2 plan reviewer | Full Context Review | `UNKNOWN` | `ced10db4603beeac0626ad312868e7e8fbddf645` | `claude-opus-5-5` (self-reported), tier 2 | Plan rev 2 | 2 material, closed | Not declared | REQUEST CHANGES | 2026-10-19T16:03Z | `docs/evidence/agent-lessons/tier2-review-al1-rev2-iteration2-2026-10-19.md` |
| 3 | AL-1 pass 3 of the carried count (rev 2 review 3) | Tier 2 plan reviewer | Full Context Review | `UNKNOWN` | `932d64a5bc2dd7136a25475177e3a1b3568122c1` | `claude-opus-5-5` (self-reported), tier 2 | Plan rev 2 | 1 material (records), closed | Not declared | REQUEST CHANGES | 2026-10-19T16:12Z | `docs/evidence/agent-lessons/tier2-review-al1-rev2-iteration3-2026-10-19.md` |
| 4 | AL-1 pass 4 of the carried count (rev 2 review 4) | Tier 2 plan reviewer | Full Context Review | Plan blob `0dd5c0c019d9a685812f1dfbc41367bb9a4192cc` | `857c96a1ba01fbaeea7bedccf791113f65ed3111` | `claude-opus-5-5` (self-reported), tier 2 | Plan rev 2 and registry | Non-material only | Not declared | APPROVE WITH NON-MATERIAL FINDINGS (revision 2 only) | 2026-10-19T16:28:59Z | `docs/evidence/agent-lessons/tier2-review-al1-rev2-iteration4-2026-10-19.md` |
| 5 | AL-1 pass 5 of 6 (rev 3 review 1; row O92) | Tier 2 plan reviewer | Full Context Review | Plan blob `75b5f367d2d3735aa6b80aa0d7da69325035dafc` | `b3b7e5a6102dd451da8326591fe1b7bab30a7f8a` | `claude-sonnet-5-5` (self-reported); same model as the Builder, separate session | Plan rev 3 | 2 material (M1 counter carry-over, owner decision; M2 Unit Register), 7 non-material | Not declared | REQUEST CHANGES | 2026-10-20T23:18:12Z | `docs/evidence/agent-lessons/tier2-review-al1-rev3-iteration1-2026-10-20.md` (pull request #705) |
| 6 | AL-1 pass 6 of 6, the last (rev 3 review 2; row O92) | Tier 2 plan reviewer | Full Context Review | Plan blob `243da117f35782bdad4033df667089c197b91c06` | `4b69ddda5c727d6edaad06f83ee94165509a211a` | `claude-haiku-5-5` (self-reported); a different model from the Builder, separate session | Plan rev 3 after the pass 5 fixes | 3 material (M1 count and cap text; M2 lesson-PR merge rule; M3 D2 tier and gate ownership), 5 non-material; acknowledged by row O93, M2 accepted by row O94, all three addressed in this text | Not declared | REQUEST CHANGES | 2026-10-21T00:49:37Z | `docs/evidence/agent-lessons/tier2-review-al1-rev3-iteration2-2026-10-21.md` (pull request #715; #708 was closed and replaced by #715) |
| 7 | AL-1 pass 7 of 7 (rev 3 review 3; rows O95 and O96) | Tier 2 plan reviewer | Full Context Review | Plan blob `f2ca343c2cb3260d919908c6e56ccaa4f2b67c9f` | `335fbf950e120191f1f6933ea8ed733bb21acddd` | `claude-opus-5-5` (self-reported); same model as the Builder of the pass 6 fixes, new reviewer-role session (row O96) | Plan rev 3 after the pass 6 fixes | 2 material (M1 review scope of row O94; M2 protected EG2 test), 6 non-material; fixed in the fourth commit of this revision | Not declared | REQUEST CHANGES | 2026-10-21T14:29:29Z | `docs/evidence/agent-lessons/tier2-review-al1-rev3-iteration3-2026-10-21.md` (pull request #712) |

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Push of a branch that changes `.github/` | Only a forward-repair rollback of D3 (Section 14.2); nothing else in this plan | Default git identity | N/A | None | `AUTHORIZATION_REQUIRED` |
| Cluster, host, secret or tenant-data access | None in this plan | N/A | N/A | N/A | N/A |

Repository references describe the planned boundary but never replace interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not tested
- Residual-risk authorization: Section 15 rows from revisions 1 and 2 were accepted with the approvals of 2026-10-08 and row O85; rows added or changed by revision 3 are accepted only by the owner's approval of revision 3; re-confirmed at closure
- Evidence Manifest: incomplete
- Plan review of revision 3: the cap of row O92 is used (pass 6 was the last); the fixes after pass 6 have no review. A fresh Full Context Review of this text needs an owner decision that raises the cap or otherwise records how revision 3 is approved
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet created
