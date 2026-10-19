# Tier 2 plan review, pass 3: VERIDEX-REVIEW-RECORD-GATE (Plan B)

| Field | Value |
| --- | --- |
| Reviewed | Commit `ffa5f99c` (plan revision 3, `DRAFT`, Tier A): `docs/governance/review-record-gate-plan.md` and `docs/governance/review-record-gate-plan-id-registry.yaml`. Draft row `docs/evidence/review-record-gate-plan/proposed-ledger-row-o85-draft.md` read at the branch tip `8a02dd5f` (`git rev-parse origin/plan-va-split`; `ffa5f99c` is its ancestor; the tip changes only the draft row) |
| Base | `origin/main` at `abb17cc0` (rows O47, O82, O83). Proposed row O84 read from branch `docs/ledger-o84-va1-split`; pull request #687 is `OPEN` (`gh pr view 687`, 2026-10-19T17:39Z) |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review (standard Section 9.1). Pass 3 of 5 for Plan B (the count holds only if O84 merges; plan line 19) |
| Independence | Fresh Claude Code subagent session, model `claude-opus-5-5`. I did not write Plan B and took no part in passes 1 and 2 or in the closed packet's passes. Earlier sessions probably used the same model family, so Tier 1 holds and Tier 2 is not proven |
| Date | 2026-10-19 (live standing reads at 2026-10-19T17:39:05Z) |
| Verdict | **CHANGES REQUESTED.** 5 material findings (P3-M1 to P3-M5; P3-M5 needs an owner decision), 1 new `UNCONFIRMED` security-area finding (U5), U1 to U4 still open, 18 non-material findings |

Live reads were standing `gh` reads on this repository plus one unauthenticated public read (`https://api.github.com/apps/github-actions`). No credential use, no write, no `.github/` change, no PR opened or commented on. The only repository file changed is this report.

## Mechanical checks (throwaway worktree of `ffa5f99c`, removed afterwards)

| Check | Result |
| --- | --- |
| `lint-plan-template.py --require-canonical <plan>` | Pass (exit 0) |
| `lint-plan-integrity.py <plan>` | Pass (exit 0) |
| `check-agent-contract.py` | Pass (exit 0) |
| `check-build-phase-adapters.py --strict` | Pass (exit 0) |
| Registry cross-check (fenced code stripped) | 16 entries, 0 duplicates, all `active`, all claimed by the plan. Cited but not registered: none. Registered but not cited: none |
| Registry diff `e75926a6..ffa5f99c` | None (unchanged since pass 2) |
| Rule IDs | `RG-1` to `RG-15` each defined once in Section 8.4 and cited; `R1` to `R9`; `OD-B1` to `OD-B6`. Linters pass, but they do not see the cross-reference gaps in P3-M1 to P3-M3 |

## Live state (standing reads, 2026-10-19T17:39:05Z)

`VERIFIED`:
- `branches/main/protection`: `strict: false`; 9 required contexts, all `app_id: 15368`; `required_approving_review_count: 0`; `require_code_owner_reviews: false`; `dismiss_stale_reviews: true`; `require_last_push_approval: false`; `enforce_admins: true`.
- `actions/permissions/workflow`: `default_workflow_permissions: read`, `can_approve_pull_request_reviews: false`.
- App 15368 is GitHub Actions: `GET /apps/github-actions` returns `id 15368, slug github-actions`. The binding is correct, but every Actions workflow shares it, so it only separates Actions from non-Actions sources (user token, other apps).
- No PR exists for `plan-va-split` (`gh pr list --head plan-va-split --state all` is `[]`).
- `.github/CODEOWNERS` on `origin/main`: the "Covered now" column of Section 8.1.1 is right line by line. CODEOWNERS has both `/.claude/` (line 3) and `**/.claude/` (line 19), and the same for `.codex/`, `.kilo/`, `.kilocode/` (see N-P3-4).

## Local git fixtures (scratchpad, removed)

| Test | Observed |
| --- | --- |
| F1: two branches add the same record path with different content, both merged with `--no-ff` | Second merge: add/add conflict. Matches Section 9 row "two evidence PRs" |
| F2: same path, identical content | Merges silently with no conflict. Harmless: that PR's RG-8 run is red because the record already exists on `main` (it is not the next record), and the check is required |
| F3: PR branch behind `main` | `git diff main pr` lists `main`'s newer record; `main...pr` lists only the PR's file. Three-dot is right (NB-1 stays closed) |

## Closure check of earlier findings

### Plan B pass 2

| Finding | Result at `ffa5f99c` |
| --- | --- |
| P2-M1 closure depends on the secondary chain; no lapse handling | **Closed in substance.** `D.RRG.8` depends on `D.RRG.1`, `D.RRG.3`, `D.RRG.7` only. B1 to B10 have last-safe dates. Early triggers at B1 and B3. A2 slips are separated (B11 to B14, Section 9 row 3). A failed live test has a contingency or extension route. **Leftover text from revision 2:** `EG.RRG.8` method "repeated after `D.RRG.6`"; Sections 8.1 and 12 still order `D.RRG.8` last; Section 2 still names `D.RRG.1` and `D.RRG.2` as "the primary deliverables" (N-P3-1). U4 placement breaks the closure path (P3-M1) |
| P2-M2 void rules contradict 8.2 | **Partly closed.** Slot, contiguity, cap counting and the ledger-text binding are now in RG-1, RG-4, RG-8 and RG-13, and the worked trace passes RG-1 to RG-8. **Not closed:** (a) the voided record still fails the chain check in RG-9; (b) a record in a loop that has already reached `stop: passing` cannot be voided, which is exactly the bootstrap case; (c) RG-15 failures are not voidable; (d) Section 9 still says "then a new loop" (P3-M2) |
| U4 retarget keeps approval | **Added**, but placed in two Exit Gates with opposite outcomes (P3-M1) |
| N1 admin identity | Closed (Section 2, Section 15 row, `EG.RRG.8` re-read) |
| N2 default workflow permissions | Closed (Section 2; Section 15 row narrowed) |
| N3 app binding, user-token status | Closed in `EG.RRG.7`. The user-token status POST is a write that `OD-B5` does not list (N-P3-9) |
| N4 strict loader for workflows | Closed in RG-12, but the loader is defined two ways (N-P3-6) |
| N5 protected file exemption | Closed as asked, but the blanket exemption opens a new route (P3-M4) |
| N6 `D.RRG.7` closure "passed" only | Closed |
| N7 approval count, away reviewer | **Partly.** OD-B2 still asks whether code-owner review works with zero approvals, which `EG.RRG.1` already rules out. The away-reviewer order in Section 9 cannot be carried out (N-P3-5) |
| N8 bootstrap list | Closed for the list. The "then-available validator" wording is still there and does not exist for `D.RRG.2`, `D.RRG.3`, `D.RRG.7` (N-P3-12) |
| N9 references resolved at current `main` | Closed in intent. "Recorded in the merge commit" cannot be built as worded (N-P3-10) |
| N10 GEN-1 name errors | Closed |
| N11 record-field rules | **Not closed.** RG-15 exists but nothing invokes it (P3-M3) |
| N12 early triggers, B4 to B5 squeeze | Mostly closed. New date defects (N-P3-2) |
| N13 own PR waits for acknowledgement | Closed (Section 2) |
| N14 draft row extends U1 position | Closed by draft flag 4 (an owner decision) |
| N15 registry titles | Closed (no change since pass 2) |
| N16 human SecOps | Closed (both Exit Gates say "human unless the owner records otherwise") |
| N17 non-strict combination | Closed as a Medium residual. No alert added; the owner "watches" the push run |

### Plan B pass 1 (M1 to M5, NB-1 to NB-13)

Pass 2 found these closed except M4 (now P2-M2/P3-M2) and NB-10 (now P2-M1, closed). I re-checked against revision 3. No regression except M4 (P3-M2) and M2. M2 (expression- or matrix-named jobs) stays closed for files other than the protected workflow, but P3-M4 reopens it for the protected file.

### Closed packet (passes 1 to 5)

- **Q1 (O82 conflict):** closed. The plan is rebased on O82 and O83.
- **Q2 (third-loop deadlock):** closed. Loop closure is structural over records. RG-10 matches the bytes on `main` against *some* passing record.
- **Q3 (a reading used instead of an exception):** closed for Section 18; the acknowledgement comes before the code PR. But the same pattern returns in the draft row's "exception A gap" (P3-M5).
- **U1:** hardened, still `UNCONFIRMED`.
- **NB1, NB2 (one `MAIN_SHA`), NB3 (single-file validators, no `importlib`), NB4 (no PR-head test job), NB5 (state-based RG-10), NB6 (validator parses names), NB7 (timeout), NB8 (void plus pre-`D.RRG.5` run), NB10 (one code PR at a time):** closed, except NB8's repair path (P3-M2).

## Answers to the focus items

### 1. Does revision 3 close exception C as the owner defined it?

**Definition.** It matches the relayed decision: `EG.RRG.1` + `EG.RRG.3` + `EG.RRG.7`, then the owner's row (`D.RRG.8`), with `D.RRG.4` to `D.RRG.6` off the closing path (Section 1; `D.RRG.8` "Depends on"; draft row item 3(a)). The split between owner actions and code is honest: the second person, branch protection, the required check, the live tests and the closing row are owner actions; code supplies CODEOWNERS content, the hardening script and the evidence.

**Three defects on the closing path:**
- P3-M1: U4 sits in `EG.RRG.1`, where a failure is accepted with a recorded residual, and in `D.RRG.7`/`EG.RRG.7`, where a failure reopens the deliverable. `EG.RRG.7` is on the closing path, so the same GitHub behaviour both passes and blocks exception C.
- `EG.RRG.8`'s method still waits for `D.RRG.6` (N-P3-1).
- `D.RRG.2` is called "second, subsequent", but `D.RRG.3` depends on it, so it is on the critical path. B3 does schedule it.

**Dates** (weekdays checked with `date -d`):
- **B5 and B6.** B5's last-safe date and B6's due date, 11-14, are a Saturday, although the rules say weekdays only. B7 says "PR opened 11-14".
- **Start of `D.RRG.7`.** `D.RRG.3`'s closure condition says "`D.RRG.7` does not start before this closes", and `EG.RRG.3` checks ancestry against the first `D.RRG.7` candidate. B6 says "drafted in parallel from B3". The first candidate therefore cannot exist before B4 (11-10). That leaves 11-10 to 11-13 for the build, a Tier A loop whose evidence PRs wait up to 2 days each from 11-12, the implementation security pass, and the typed authorizations. That fits only with zero or one material finding.
- **The 11-20 checkpoint.** It catches this and triggers an extension proposal, so the plan is internally safe, but tight (N-P3-2).

**Unavailable people:**
- **Second reviewer.** Missing at B1 (last safe 10-28): an extension row is proposed at once. Away after B5: Section 9 says "deputy; lowering protection … needs a ledger row first". That is not possible, because the ledger-row PR itself needs the absent reviewer's approval, and `enforce_admins: true` blocks the owner (N-P3-5).
- **SecOps reviewer.** If unavailable, B4's last-safe date (11-12) triggers the generic Section 9 row ("within 2 days"). The schedule says "at once" elsewhere, a small inconsistency.

**Failed live test.** The contingency (a dedicated GitHub App, which adds a secret) contradicts Section 11 ("Secrets: none") and Section 8.3 ("no secret"). It is a Section 12 trigger and a plan redesign that needs its own review. From B9's last-safe date (12-01), it cannot be delivered by 12-11. In practice the fallback is the extension row; the plan should say so (N-P3-8).

**Lapse handling to 12-11.**
- **Covered:** every slot from B1 to B10, plus B10's "propose no later than 12-02".
- **Understated:** O82 item (2) makes the expiry of exception A an owner choice between extension and *rolling back the 4.0.0 activation*. "Exception A2 only; exception C is unaffected" understates an A2 slip (N-P3-7).

### 2. The gate, attacked again

**Holds:**
- `pull_request_target` from `main` with `branches: [main]`, `edited` and RG-14 through `env`.
- Workflow-level `contents: read`, no secret, no cache, no `workflow_dispatch`, no `paths:`.
- Event values in `run:` are integers and SHAs only.
- Per-command `http.extraheader` fetch, `persist-credentials: false`.
- Double-validated `review/*` refspec; names git rejects (`..`, `.lock`) fail closed.
- `-z` with `--no-renames`, the mode rule, the three-dot diff (F3).
- Strict loader in RG-12.
- One `MAIN_SHA`.
- Fork PRs run the base workflow with a read token.
- App 15368 is the right id (`VERIFIED`).

**Weak points:**
- **P3-M4.** The blanket exemption of `.github/workflows/plan-review-gate.yml` from RG-12(a) and (b) lets a PR change that file's own `on:` (for example add `pull_request:`). The PR-head copy then runs and reports a job named `plan-review-gate`, while the `main` copy never inspects the triggers. This contradicts Invariant 7(a). During the shell phase (B7 to B12), the `main` copy has no RG-9, so it is green as well. Only the second reviewer's code-owner approval stands in the way.
- **U5 (new, `UNCONFIRMED`).** A workflow on any branch, with no PR at all and triggered by `push`, can request `statuses: write` or `checks: write` and post `plan-review-gate` to another PR's head SHA. RG-12 reads only the judged PR's diff. Layer 4 (code-owner review) never applies because nothing merges. The app-15368 binding does not separate it, because a `GITHUB_TOKEN` post comes from the GitHub Actions app. The planned U3 live test covers only the same-PR route.
- **Case and lookalike names.** RG-12(a) compares names exactly. Whether GitHub matches required contexts case-insensitively is `UNKNOWN`; compare case-folded (N-P3-11).
- **Where `pull_request_target` check runs attach.** Which SHA they attach to (head or base) is still `UNKNOWN`. That decides whether `plan-review-gate` can ever satisfy a required check. B7 says the owner sets it required "after a green run on `main`", but the PR job never runs on `main` (N-P3-13).
- **Bootstrap.** The first merge of the workflow is honestly review-enforced.

### 3. The record chain

- **Void mechanics (P3-M2).** The worked trace passes RG-1 and RG-8, but the plan never says that a voided record is exempt from RG-1 to RG-6 in RG-9's chain check. Read literally, the chain still fails. The same-loop restriction makes every *later-discovered* defect unrepairable. Bootstrap records are checked by the merged validator only before `D.RRG.5`, and by then their loops have reached `stop: passing` (they had to, for their code PRs to open). A record failing RG-15 cannot be voided at all.
- **Can a void hide an unfavourable pass?** Not a valid one: RG-13 rejects it. A hand-written unfavourable record that is also malformed can be voided, and its findings are then out of machine reach (an unparseable record cannot "count toward finding history"). This needs a merged ledger row or ADR whose text contains the path, so it is bounded by the owner's merge plus R6. The ADR route is weaker, because an agent can author an ADR (N-P3-14).
- **Bounded cap.** Yes: voids take slots, so a void reduces the real passes left before an `owner_reason_ref` is needed.
- **What binds `owner_reason_ref`.** Existence of the row or ADR, plus the path text, at the evidence PR's base. Meaning is R6.
- **RG-1 and RG-8 after the fix.** Consistent with each other and with Section 8.2. Section 9 row "malformed hand-written record" still says "then a new loop".
- **RG-10.** Push-job only and state-based. It never blocks a repair. It compares bytes, so squash, rebase and merge commits are covered. A revert to earlier reviewed bytes is green in RG-10, but RG-9 blocks the revert PR (N-P3-3).
- **Force-push.** Forces a `full` pass. Holds.
- **Concurrent evidence PRs.** F1 and F2: a conflict, or a harmless no-op that RG-8 keeps red. Holds.

### 4. Standard conformance, Governing Decisions, draft row

- **Sections 6, 9, 9.1, 13.1, 18 and 19.** Conformant in structure. The Section 18 acknowledgement comes before the PR (Section 2). The plan opts out of Agent-Team, yet RG-5 and RG-15 enforce Section 18 and 19 rules while Section 8.2 says only "the Section 9, 9.1 and 9.2 rules apply". This is stricter, not weaker, but inconsistent (N-P3-15).
- **Governing Decisions.** No ledger edit. Every relayed decision is marked `DOCUMENTED` and "binds only when a ledger row merges".
- **The draft row:**
  - *Exception A successor.* A1, A2 and A3 cover every deterministic rule of Sections 6, 9, 11, 14 and 18. They do **not** cover deterministic rules elsewhere (for example Section 7 "every Exit Gate MUST define evidence validity and revalidation triggers", Section 20 "every software-enforceable invariant MUST map to a named negative test", Section 10 closure-record contents). The row records the owner's acceptance of that gap with no scope list and no expiry, and calls it "covered under the current exception framework". The standard's Document control says an exception "MUST be recorded with its scope, reason, expiry, and affected Exit Gates", and Plan B Section 3.3 forbids exactly this (P3-M5).
  - *The two "unapproved" options.* Flag 1 is still accurate. Option 2 is the one a read-only validator can carry out.
  - *U1 position extended to U2 to U4.* Flagged (flag 4). But item (1)'s heading still says "U1, U2, U3" and "any of the three routes", and the "Decided by" cell lists "acknowledgement of U1, U2, U3", not U4 (N-P3-16).
  - *Dates.* 2027-01-31 is honestly marked as the planner's date approved by the owner. 2027-01-15 appears only in the plan, as the planner's suggestion; it is not in the row. Correct.
  - *Text beyond the owner's decision.* A2 "is extended by a separate row if the record-chain deliverables slip" pre-commits an owner decision. The A2 sentence is also garbled: the "meaning …" clause now follows the inserted text. A2's end says "U1 to U4" while Plan B Section 1 says "U1, U2 and U3". Plan B claims that "the sibling plan … carry the same wording", but Plan A at `8a02dd5f` says "that plan's workflow Exit Gate … U1, U2 and U3" and has no A2 extension text (N-P3-16). "Sources" omits the pass 2 reports that revision 3 relies on.

### 5. Internal consistency, Exit Gates, rollback

**Edit damage found** (a full read of the 920 lines):
- U4 in two Exit Gates with conflicting outcomes, and undefined in Section 8.3 layer 6 and in `D.RRG.7`'s Tests column (P3-M1).
- RG-15 missing from the `EG.RRG.4` threshold and from RG-9 (P3-M3).
- Section 9 "then a new loop" (P3-M2).
- `EG.RRG.8` "repeated after `D.RRG.6`"; Section 8.1 merge order and Section 12 order put `D.RRG.8` last; Section 2 "primary deliverables `D.RRG.1` and `D.RRG.2`"; Section 3.1 lists only `D.RRG.1`, `D.RRG.8` for closing (N-P3-1).
- Section 8.3 trigger bullet garbled ("types opened … `edited` and `converted_to_draft`/`labeled` are not used"); `EG.RRG.7` makes the intent clear (N-P3-6).
- Section 1 "leaves unenforced … U1 to U3"; Section 14.1 "failed U1, U2 or U3 test"; the Section 15 U-row closure phase omits `D.RRG.1` for U4 (N-P3-1).
- Saturday dates (N-P3-2).

**Exit Gates.** They are falsifiable, except that `EG.RRG.7`'s "U4" has no defined procedure (P3-M1).

**Rollback.** 14.2's owner-first order for the required check is correct. But "`D.RRG.2` to `D.RRG.4` revert normally" is false once `D.RRG.5` makes RG-9 required: a revert PR touches gated paths with no matching passing record and stays red (N-P3-3). The away-reviewer order cannot be carried out (N-P3-5).

### 6. Owner decisions versus planner defects

**Owner decisions:**
- Acceptance of the exception A gap. If kept, give it scope and an expiry, or merge it into A3's 2027-01-31 (P3-M5).
- Which "unapproved" option.
- Confirm or strike the extension of U1 to U2 to U4.
- Acknowledge U5 (and U4) in the ledger before this plan's PR opens.
- Whether a U4 failure is acceptable as a residual (P3-M1 needs one answer).
- A deputy reviewer designated *in* CODEOWNERS at `D.RRG.1`.
- Whether the SecOps reviewer must be human, and whether it may be the second reviewer.
- Pre-approval of an A2 extension at 11-20.
- The dedicated-App contingency, which adds a secret.
- Every `.github/` push, live test and status POST.
- Whether the admin-identity residual is acceptable.

Note for the owner: O82's literal "gap" is the branch-protection gap, which `EG.RRG.1` alone closes. The relayed route adds `EG.RRG.3` and `EG.RRG.7`, which puts GitHub's answers to the live U tests on the lapse path. That is a legitimate owner choice, but it is the main schedule risk.

**Planner defects:** P3-M1 to P3-M4 and the non-material items below.

## Findings

| # | Sev | Finding | Evidence (label) | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| P3-M1 | Medium | **U4 is in two Exit Gates with opposite outcomes, and one of them is on the exception C closing path.**<br>**Trace.** (1) `EG.RRG.1` threshold: if the approval survives a retarget, "the result is `LAPSE` unless the owner records the residual that the second reviewer re-checks the base before approving, U4". A failure is therefore passable. (2) `D.RRG.7` closure: "the U1, U2, U3, U4 live tests passed (a failure reopens this deliverable)". `EG.RRG.7` method lists "U4"; its threshold says "live test pull requests show blocked merge in every case, otherwise … `FAIL` and `D.RRG.7` reopens". (3) Section 8.3 layer 6 and `D.RRG.7`'s Tests column define only U1, U2 and U3 procedures, so `EG.RRG.7`'s U4 has no defined test. (4) Draft row item (1) assigns U4 to `D.RRG.1` only. The row's item (4) and Section 1 say "the U1 to U4 live tests must pass" before `D.RRG.4`.<br>**Scenario.** GitHub keeps the approval on a retarget. The owner records the residual and `EG.RRG.1` passes. `EG.RRG.7` (U4 not blocked) is `FAIL`, `D.RRG.7` reopens, and exception C (which needs `EG.RRG.7`) cannot close. That forces an extension or a lapse over a behaviour the plan elsewhere accepts | `VERIFIED`: plan lines 128, 266, 602-613, 833, 839; draft row items (1), (4). Re-runnable by reading those lines | Put U4 in exactly one Exit Gate (`EG.RRG.1`, where its test is defined) with one failure rule. Remove U4 from `D.RRG.7`'s closure, from `EG.RRG.7`, from B9 and from the "before `D.RRG.4`" text, or define the U4 procedure there and use the same outcome. Align draft row items (1), (2) and (4) | Yes (two Exit Gates on the closing path contradict; `EG.RRG.7` names an undefined test) |
| P3-M2 | Medium | **The void repair still cannot repair the case it exists for.**<br>**(a) Voided record still fails the chain.** RG-9: "the chain on `--main-sha` must pass RG-1 to RG-7". No rule exempts a voided record. RG-13 even requires that it *fails* RG-1 to RG-7. Read literally, after a valid void the chain still fails RG-9, and the pre-`D.RRG.5` run over all records still fails.<br>**(b) Closed loops cannot be repaired.** RG-13: a void "takes the next slot" and names a record "of the same loop". RG-1: a loop ends at `stop: passing`. Trace: hand-written `D.RRG.2/L1-01` (full, `changes_requested`, a verifier `session` equal to the Builder's, so it fails RG-6) and `L1-02` (full, `stop: passing`) merge. The `D.RRG.2` code PR merges. At the pre-`D.RRG.5` run (Bootstrap, line 725), the merged validator flags `L1-01`. The next slot of the chain is `L2-01` (loop 1 is closed), which may not name a loop 1 record, and no `L1-03` may follow a passing stop. No repair is possible, and RG-9 then blocks every later `D.RRG.2` change. Every bootstrap record found invalid at `D.RRG.5` time is in exactly this state, so the worked trace (defect found mid-loop) covers the unlikely case only.<br>**(c) RG-15 not voidable.** RG-13 accepts voids only for RG-1 to RG-7 failures, so a record failing RG-15 can never be repaired.<br>**(d)** Section 9 row "A hand-written record is malformed" still says "then a new loop", contradicting Section 8.2 ("does not end and does not restart") | `VERIFIED`: plan lines 238-241, 419-436, 626-634, 676-683, 704-707, 724-728, 784. Step trace re-runnable from those lines | (a) State that a voided record is excluded from RG-1 to RG-6 and RG-15 (it stays under RG-7 and counts for RG-4, and for RG-6 when it parses). (b) Allow a void to name any earlier record of the same deliverable's chain, in any loop, taking the next chain slot. Say what happens to a closed loop whose voided record was its passing record (the loop reopens and needs a new `full` passing record). (c) Include RG-15 in the voidable set. (d) Fix the Section 9 row. Add (b)'s trace as an `EG.RRG.4` fixture | Yes (Invariant 4's only repair route fails; `EG.RRG.4`'s void fixture is unspecified for the bootstrap case; this is the pass 1 M4 failure again) |
| P3-M3 | Medium | **RG-15 (the N11 fix) is orphaned.** `EG.RRG.4`'s pass threshold requires "one failing mutation per rule `GEN-1`, `RG-1` to `RG-11` and `RG-13`": RG-15 is missing, although `D.RRG.4`'s Tests column lists it. RG-9's chain check covers RG-1 to RG-7 only, and RG-8 does not say which rules apply when a record is added. Scenario: a validator built to the Exit Gate omits RG-15. A passing record with `different_model_from_builder: false` and a final-pass reviewer session reused from pass 1 merges, and the code PR's RG-9 run is green. Then A2 ends at `EG.RRG.5`/`EG.RRG.7` with the Section 9.1 "fresh reviewer" and Section 18 "different model" rules unenforced and under no exception | `VERIFIED`: plan lines 267, 676-683, 711-715, 836; standard Sections 9.1, 11 ("every validator change MUST include … at least one mutation/negative test"), 18, 20 | Add RG-15 to the `EG.RRG.4` threshold. State that RG-2 to RG-6, RG-13 and RG-15 run when a record is added (the RG-8 evidence PR), and that RG-9's chain check includes RG-15 | Yes (Section 11 MUST; A2's end condition would pass with a deterministic rule unenforced) |
| P3-M4 | Medium | **The blanket exemption of the protected workflow from RG-12(a)/(b) reopens the U1 route through that file and contradicts Invariant 7(a).**<br>**Trace.** A PR edits `.github/workflows/plan-review-gate.yml` to add `pull_request:` to `on:`. (1) The `main` copy runs under `pull_request_target`. RG-12 exempts this exact path from (a) and (b). (c) is not triggered (no `statuses`/`checks` write). The "other workflow" clause excludes this file. During the shell phase (`D.RRG.7` merged, `D.RRG.4`/RG-9 not yet built) nothing else fails, so the `main` copy is green. After `D.RRG.5`, RG-9 makes the `main` copy red. (2) Under `pull_request` GitHub runs the PR-head copy (`DOCUMENTED`, GitHub events docs), which reports a job named `plan-review-gate` whose steps the PR controls. That is the U1 condition (a second same-named check), with RG-12 deliberately silent. Invariant 7(a) says such a PR "fails the gate". The `EG.RRG.7` greps check only the merged file, not a PR-head version | `VERIFIED` (plan lines 246-255, 573-591, 703, 839); GitHub `pull_request` runs the head workflow (`DOCUMENTED`); whether GitHub then accepts the green is U1 (`UNCONFIRMED`) | Replace the blanket exemption with a structural check of the PR-head version of the protected file: its `on:` must be exactly `pull_request_target` (`branches: [main]`, the listed types) and `push` (`branches: [main]`), its job ids and names exactly the two protected names, no `${{` in names, no added permissions. Otherwise RG-12 fails. Add a mutation test and a `D.RRG.6`/`D.RRG.3` attack. Reword Invariant 7(a) to match | Yes (violates Invariant 7(a); reopens a closed route M2/U1 by construction) |
| P3-M5 | Medium (owner decision) | **The "exception A gap" in the draft row is a deviation from a MUST, recorded with no scope list and no expiry.** Standard Section 11 requires every deterministic rule to be enforced. A1 to A3 cover Sections 6, 9, 11, 14 and 18 only. The row records that the gap "is covered under the current exception framework and O82 is not reopened", and Plan B Section 15 gives it "Expiry n/a". Document control: an exception "MUST be recorded with its scope, reason, expiry, and affected Exit Gates". Plan B Section 3.3 forbids calling a change to a MUST anything other than a scoped exception row. Scenario: the owner merges the row as drafted. Rules such as Section 7's revalidation-trigger rule or Section 20's negative-test rule stay unenforced indefinitely under a decision that the standard says cannot be an exception. That is the closed-packet Q3 pattern again | `VERIFIED`: draft row item (2); plan lines 90-94, 897; standard Document control and Sections 7, 11, 20 | Owner decision (AGENTS.md Section 0: a conflict between a ledger decision and the standard is reported, not silently resolved). Planner: draft the gap as a scoped exception (scope: deterministic rules outside Sections 6, 9, 11, 14, 18 that no validator checks; reason; expiry, for example A3's 2027-01-31 or a 4.1.0 change; affected Exit Gates: none), or fold it into A3, and present that to the owner beside the current wording | Yes (breaches a Document control MUST if merged as drafted); the resolution is the owner's |
| U5 | `UNCONFIRMED` (security, Tier A) | **A workflow outside the judged PR can post `plan-review-gate`.** A `push`-triggered workflow on any branch (no PR, so no RG-12 run and no code-owner review) that requests `statuses: write` or `checks: write` can post a green `plan-review-gate` status or check run to another PR's head SHA. A `GITHUB_TOKEN` post is attributed to the GitHub Actions app (15368), so the source binding does not separate it. RG-12 reads only the judged PR's diff, and layer 4 applies only to merges. The U3 live test covers only the same-PR route | `DOCUMENTED`: GitHub statuses and check-runs APIs accept any SHA in the repository; `GITHUB_TOKEN` permissions per workflow file. Not demonstrated: a test needs a `.github/` push and owner authorization | Add a cross-branch variant to the U3 live test (a branch with no PR posts to the test PR's head SHA). Name it in Section 8.3 "what stays review-enforced" and in Section 15. Note that a dedicated App source (the contingency) or a push ruleset restricting `.github/workflows/**` (availability `UNKNOWN` on a user-owned repository) are the only structural controls. Owner acknowledgement in the ledger before the plan's PR opens (Section 18) | No (needs owner acknowledgement) |
| U1-U4 | `UNCONFIRMED` (carried) | Hardened as listed. Still undemonstrated. Acknowledged only in unmerged drafts (O84, O85) | Plan Sections 8.3, 15 | Keep them until the live tests | No (needs owner acknowledgement) |

Non-material (fix in the next revision):

| # | Finding | Evidence | Suggested change |
| --- | --- | --- | --- |
| N-P3-1 | Revision 2 leftovers: `EG.RRG.8` method "repeated after `D.RRG.6`" (that read cannot happen before the closing row merges); Section 8.1 merge order and Section 12 order put `D.RRG.8` after `D.RRG.6`; Section 2 "primary deliverables `D.RRG.1` and `D.RRG.2`"; Section 3.1 lists only `D.RRG.1`, `D.RRG.8` for closing; Section 1 "unenforced … U1 to U3"; 14.1 "U1, U2 or U3"; Section 15 U-row closure phase omits `D.RRG.1`; OD-B1 closure phase omits `D.RRG.3`; `D.RRG.2` labelled "second, subsequent" though `D.RRG.3` depends on it | Plan lines 76, 181-182, 189, 341-344, 822-823, 840, 846-848, 885, 891 | Align them with the decoupled order. Move the post-`D.RRG.6` re-read to Section 10 or a Section 15 control |
| N-P3-2 | B5's last-safe date and B6's due date (11-14) are a Saturday, against the "weekdays only" rule. "Drafted in parallel from B3" contradicts "`D.RRG.7` does not start before" `D.RRG.3` closes and the `EG.RRG.3` ancestry test. Evidence-PR waits for `D.RRG.7`'s review passes after B5 are not budgeted. Section 9 says "within 2 days" where the schedule says "at once" | `date -d`; plan lines 113-133, 265, 775, 835 | Use weekdays. Say that drafting before 11-10 is local only and the first candidate follows the `EG.RRG.3` merge. Budget the evidence-PR waits. Use one trigger wording |
| N-P3-3 | 14.2 "`D.RRG.2` to `D.RRG.4` revert normally" is false once `D.RRG.5` is required: the revert PR touches gated paths whose head snapshot matches no latest passing record, so RG-9 is red | Plan lines 676-683, 862-864 | Apply the owner-first order (remove the required check, revert, run the records loop, restore) or a review loop of the reverted bytes |
| N-P3-4 | CODEOWNERS is last-match-wins (`DOCUMENTED`). `main` has `/.claude/` and later `**/.claude/` (same for `.codex/`, `.kilo/`, `.kilocode/`). Adding the second reviewer only to the earlier line leaves the effective owner as the author alone. `tests/test_codeowners_review_gate.py` ("a literal CODEOWNERS line for each path") and `EG.RRG.1` ("a CODEOWNERS line naming the second account") would still pass. Effect: those PRs are blocked (author-only code owner), or worse if GitHub waives that case (`UNKNOWN`) | `VERIFIED` CODEOWNERS lines 3, 11-13, 19-22 | Test the *effective* owners per path (the last matching pattern names the second account), in the test and in `EG.RRG.1` |
| N-P3-5 | After `D.RRG.1`, "Owner designates a deputy … lowering protection … needs a ledger row first" cannot be done: the deputy's CODEOWNERS PR and the ledger-row PR both need the absent reviewer's approval, and `enforce_admins: true` blocks the owner | Plan lines 774, 777, 893 | Designate the deputy in CODEOWNERS at `D.RRG.1` (OD-B2). Otherwise state that the owner lowers protection first and records the row afterwards |
| N-P3-6 | The strict loader is defined two ways. 8.2 says "anchors … and implicit typing are rejected" (Plan A: BaseLoader, every scalar a string). RG-12 lists only duplicate keys, merge keys and tags. Layer 2 says the key `on` becomes `True`, which is false under BaseLoader. The 8.3 trigger bullet is garbled. GitHub Actions accepts YAML anchors (`ASSUMED`), so rejecting anchors blocks such workflow PRs repository-wide (fail-closed, but every PR is gated) | Plan lines 494-495, 536-543, 579-581, 703 | One definition in the contract. Fix the `on` note and the types sentence |
| N-P3-7 | "Exception A2 only; exception C is unaffected" understates an A2 slip: under O82 item (2), at expiry the owner either extends or rolls back the 4.0.0 activation | O82 item (2); plan lines 99-101, 776 | Say so in Section 1 and Section 9 |
| N-P3-8 | The dedicated-App contingency adds a secret (contrary to Section 11 and 8.3), is a Section 12 trigger, and needs a plan revision and review. It cannot land between B9's last-safe date (12-01) and 12-11 | Plan lines 128, 775, 810 | State that the practical fallback for a failed live test is the extension row, and that the App route is a later revision |
| N-P3-9 | The U3 user-token status POST, a write to a shared system and a credential use, is not in OD-B5's authorization list (pushes only) | Plan lines 266, 889 | Add it (or record that the owner performs it personally) |
| N-P3-10 | "That result is recorded in the merge commit": nothing the read-only gate does writes into a merge commit | Plan lines 438-442 | Define it as: resolve at the first-parent commit before the commit that added the record (`git log --diff-filter=A`), deterministic across merge methods |
| N-P3-11 | RG-12(a) compares names exactly. Case or Unicode variants of `plan-review-gate` could match GitHub's context matching (`UNKNOWN`) | Plan lines 578-583 | Compare case-folded, NFKC-normalised names. Add mutation tests |
| N-P3-12 | Bootstrap still says "the reviewer runs the then-available validator locally", which does not exist for `D.RRG.2`/`D.RRG.3`/`D.RRG.7` | Plan lines 724-726 | "Checked by hand against the contract" until `D.RRG.4` merges |
| N-P3-13 | B7, OD-B6 and `D.RRG.7`'s closure say "after a green run on `main`", but `plan-review-gate` is the PR job and never runs on `main`. Which SHA `pull_request_target` check runs attach to is `UNKNOWN` | Plan lines 126, 266, 890 | Say "after a green and a red run on test PRs". Add an attach-to-head check before the owner makes it required |
| N-P3-14 | The `owner_reason_ref` for a void may be an ADR, which an agent can author. The ledger route binds only through the owner's merge | Plan lines 427-430, 704-707 | For voids, accept only `O<n>` ledger rows |
| N-P3-15 | Section 8.2 says only Section 9, 9.1 and 9.2 rules apply to the chain, but RG-5 and RG-15 enforce Section 18 and 19 rules | Plan lines 490-493, 655-663, 711 | Say "Sections 9, 9.1, 9.2 and the Section 18/19 record-field rules named in RG-5 and RG-15" |
| N-P3-16 | Draft row: item (1)'s heading and "three routes" omit U4. The "Decided by" cell lists the acknowledgement of U1 to U3 only. The A2 sentence is garbled ("… without affecting exception C, meaning the gate is …") and pre-commits an extension ("is extended"). A2 says "U1 to U4", while Plan B Section 1 says U1 to U3. Plan B claims Plan A carries the same A2 wording, which it does not. "Sources" omits the pass 2 reports | Draft row at `8a02dd5f`; Plan A at `8a02dd5f` lines 66-87; plan lines 96-102 | Fix before any copy into the ledger, since the ledger is append-only and a merged garble needs a correcting row |
| N-P3-17 | `--draft-void` is record-chain logic placed in the hardening script (`D.RRG.7`, on the closing path) and tested by no Exit Gate | Plan lines 433-436 | Move it to `D.RRG.4`'s script or a separate untested-by-gate helper, and test it |
| N-P3-18 | OD-B2 still asks whether code-owner review works with zero approvals, which `EG.RRG.1` (at least 1) has already decided | Plan lines 168-170, 886 | Drop or reword |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| PR edits the validator or workflow | `main` copy under `pull_request_target`. Blocked for the validator |
| PR edits the protected workflow's `on:` to add `pull_request` | RG-12 exempt. The head copy reports `plan-review-gate`. Open (P3-M4) |
| Same-named, expression- or matrix-named job in another workflow | RG-12(a)/(b). Blocked at the gate. GitHub's resolution is U1 |
| Branch-only push workflow posting a status or check run to another PR's SHA | Not seen by RG-12; binding does not separate it. U5 |
| User-token status post | Rejected if bound to app 15368 (`DOCUMENTED`); in the `EG.RRG.7` live list |
| Retarget after green / after approval | RG-14 for the check; U4 for the approval, with conflicting outcomes (P3-M1) |
| Expression injection (base ref, branch, file names) | `env`, integer/SHA allow-list, `-z`, double regex. Blocked |
| Hostile ref names (`..`, `.lock`, option-like) | Pattern plus git refusal. Fails closed |
| Duplicate key, merge key, tag in an added workflow | Strict loader. Fails closed (N-P3-6 on anchors) |
| Case variant of the protected name | Exact compare; GitHub matching `UNKNOWN` (N-P3-11) |
| Void of a valid unfavourable record | RG-13 rejects |
| Void of a malformed unfavourable hand-written record | Possible with a ledger row naming the path. Bounded by the owner's merge |
| Void after the loop passed (bootstrap discovery) | No legal slot. Chain dead (P3-M2) |
| Void to reset the cap | Voids take slots. Blocked |
| Record failing RG-15 reaches `stop: passing` | Not checked by RG-9 or by the `EG.RRG.4` threshold (P3-M3) |
| Two evidence PRs, same pass (F1, F2) | Conflict, or a no-op that RG-8 keeps red. Holds |
| Force-push between passes | Forces `full`. Holds |
| Branch behind `main` (F3) | Three-dot diff. Holds |
| Revert of `D.RRG.4` once required | RG-9 red. 14.2 says "normally" (N-P3-3) |
| Second reviewer away after closure | No mergeable path without lowering protection (N-P3-5) |
| CODEOWNERS line order shadows the second reviewer | Literal-line test passes; effective owner wrong (N-P3-4) |
| U4 failure on the closing path | `EG.RRG.1` passes, `EG.RRG.7` fails (P3-M1) |
| Live U test fails late | Contingency infeasible before 12-11; extension is the real route (N-P3-8) |

## Not proven by this review

- **GitHub behaviour.** U1 to U5; duplicate-context resolution; whether approvals survive a base change; which SHA `pull_request_target` check runs attach to; whether contexts are matched case-insensitively; anchor support in Actions; whether an author-only code owner blocks or is waived; rulesets and push rules on a user-owned private repository.
- **The planner's model.** Unknown, so Tier 2 independence is not proven.
- **Verifier.** No separate Verifier session re-ran my traces.
- **Code.** None exists yet.
- **Relayed owner decisions.** All are `DOCUMENTED`. Whether the owner typed them is `UNKNOWN`.

## Count

Pass 3 of 5 for Plan B, if O84 merges.

- **Material:** 5 (P3-M1 to P3-M4 are planner defects; P3-M5 is a MUST conflict whose resolution is the owner's).
- **`UNCONFIRMED`, security area:** 5 open (U1 to U4 carried, U5 new). Each needs the owner's ledger acknowledgement before the plan's PR opens.
- **Non-material:** 18 (N-P3-1 to N-P3-18).

The plan must not be marked `Specified`. Passes left under the default cap: 2.
