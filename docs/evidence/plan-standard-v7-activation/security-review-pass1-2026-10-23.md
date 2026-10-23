# Standard 7.0.0 activation: security review, pass 1

| Field | Value |
| --- | --- |
| Role | Security Reviewer (pass 1), independent of the Builder and of the Full Context Reviewer |
| Model | Claude Opus 5.5 (`claude-opus-5-5`), Claude Code desktop |
| Session | `19323152-af4a-4259-aef6-16dc00bcee70`, a side session started by another session; repository-only, no secret, credential or cluster read |
| Pull request | #740, "Activate Plan and Phase Standard 7.0.0" |
| Head reviewed | `22dfa7d8` (base `d1bc7281`); standard blob `1150ea25`, `AGENTS.md` blob `2a4b36e0` |
| Tier | A (governance validators, pins and `AGENTS.md` Governing Decisions are security-controlling paths, `AGENTS.md` Section 14) |
| Verdict | **CHANGES_REQUESTED** |
| Findings | 2 high, 7 medium, 3 low, 2 info |

The verdict is CHANGES_REQUESTED because of SEC-1 and SEC-2. The validators
themselves fail closed for single-file edits (attacks V1 to V9). The weak points
are in the rules: who can produce and publish an approval, and which plans get
the lighter plan review.

## Findings

### SEC-1 (high): an agent can approve and publish a plan with no owner action on GitHub, and the compensating controls cannot detect a forged record

**Where.** `AGENTS.md` Governing Decisions, "Plan approvals and review counts";
`docs/build-workflow.md` §4 step 4 and §5 step 3; ledger row O126 item (3).

**Attack.** One faulty, prompt-injected or compromised agent session:

1. writes or revises a plan with no ledger row in its pull request;
2. gets its review passes (or states them in a review record);
3. writes `docs/evidence/<plan>/owner-approval-<date>.md` with an invented
   quote that names the plan ID, revision and full SHA, a session ID, and
   Created/Revised times copied from document control;
4. merges the pull request under Agent Merges (non-draft, checks green; none of
   the touched paths is on the O89/O121 owner-merge list). Branch protection on
   `main` requires 0 approvals and no code-owner review (VERIFIED with
   `gh api .../branches/main/protection`).

A later build session runs §5 step 3 and finds "an owner approval record on main
that quotes the owner's message and names the packet's revision and commit SHA".
It passes. Under 6.0.0 the same plan needed the owner's merge, which GitHub ties
to the owner's account.

**Why the stated compensating controls do not help.** O126 lists "the exact
quote, SHA and version match rule, the bare-assent ban, and the build preflight".
The forger writes the quote, so it can make every one of these true. None of
them checks who typed the message. The row also describes the risk as
fabrication only. It leaves out that an agent can now finish the whole approval
**and** publication without the owner. So the owner is accepting a risk on a
premise that is wrong.

**Fix (pick one, smallest first).**
- (a) Keep the typed message as the approval. Add a rule that a pull request
  adding an `owner-approval-*` file is owner-merged (add the path to the
  owner-merge list in a row that supersedes O121 item (1)). One owner click
  still replaces the old acknowledgement rows, so most of the saving stays.
- (b) Or require identity evidence next to the record: the owner posts the same
  message, word for word, as a comment on the plan pull request from the owner's
  GitHub account. The record links the comment. Say clearly that the comment is
  evidence of identity only, not an authorization (Section 16 is unchanged).
- Either way, correct O126 item (3): name the agent-merge path in the risk, and
  list only controls that work against a forger.

### SEC-2 (high): the Tier B plan-review exception lowers review of the authorization rules and of validator and pin changes

**Where.** Standard §10, new paragraph "One exception applies to plan review
only"; §11 "subject to the plan-review exception of Section 10"; build workflow
§4 step 2.

**Attack.** The exception makes a plan Tier B for plan review (1 pass, 1
revision, **no security pass**) when its deliverables change only "repository
process documents (this standard, the build workflow, templates, plans, and the
text of `AGENTS.md`)", unless it changes a "live security control" from a closed
list: RBAC, RLS, admission policy, TLS, network policy, workload identity,
secrets custody, CODEOWNERS, branch protection. That list does not include:

- `AGENTS.md` Section 4 (emergency and test mutations), Section 12 (standing
  reads, credentialed reads, tenant-data scope), Section 16 (what counts as an
  owner authorization), Agent Merges, Governing Decisions (how a decision
  binds, this very approval rule), or the Section 14 list of
  security-controlling paths;
- governance validators, pins and the manifest. The last sentence ("A
  deliverable that changes a validator, a pin, a CI workflow, or another
  security-controlling path keeps Tier A for its build review") only makes sense
  if such a plan *can* get Tier B plan review. Every change to `AGENTS.md` or
  the standard has to move pins in `scripts/check-build-phase-adapters.py` and
  the manifest. So in practice the exception covers every governance change.

Reproduction: a plan that adds "`kubectl get secret` in `veridex-auth`" to the
Section 12 standing reads, or that drops "governance validators" from the
Section 14 list, is a "text of `AGENTS.md`" change that touches none of the listed
live controls. Under 7.0.0 it gets one plan-review pass with no security pass.
The Tier A build review that follows checks the build against the approved
design, which is already settled. The standard ranks above `AGENTS.md`
(Section 0 item 2), so this also overrides the `AGENTS.md` Section 14 rule that every
security-controlling path gets the hardening loop plus an independent security
pass. A plan like PR #740 itself would be Tier B for plan review under its own
rule.

Splitting: a planner can split a change so the authorization wording sits in a
"process-document" plan and the pin move sits in a separate Tier A plan. The
exception has no anti-split rule.

**Fix.** Leave the exception out for any plan that changes `AGENTS.md`
Sections 0, 4, 8, 12, 14, 16, Governing Decisions or Agent Merges; standard
Sections 7, 10 or 12; any file under `scripts/` or `.github/`; the manifest; or
any pin. Say "only" strictly: a plan that moves a pin does not qualify. Add an
anti-split sentence: plans that together change one control are tiered as one
plan. Keep the security pass for every Tier A plan review.

### SEC-3 (medium): the Status change added after approval makes the build preflight reject every approved plan, or teaches builders to ignore mismatches

**Where.** `AGENTS.md`: "The agent adds the record, with the plan's Status
change, to the plan's pull request"; build workflow §5 step 3 ("The approved
packet is its file content at the commit SHA the approval record names") and
step 4 ("The packet's current blob ... must equal the approved blob from step 3").

**Attack.** The approval names the reviewed SHA *X*. Then the agent commits
Status `DRAFT` → `APPROVED` (template line 19, Document control), and probably a
new Revised time, as commit *Y*. On main the plan blob is the blob at *Y*, not
at *X*. Step 4 fails for every plan approved this way. In practice builders will
then accept "Status-only" differences on their own judgement. Nothing defines
which differences are allowed, so a substantive edit can ride along with the
Status edit and be built as "approved".

**Fix.** Pick one: (a) the Status change is not made in the plan file; the
approval record alone carries the approved state; or (b) the record names both
*X* and the plan blob after the Status edit, and step 4 allows only a diff
between them that is exactly the Status line (and the Revised cell). A script
checks this, not judgement.

### SEC-4 (medium): no check reads the approval record, so most of its "security" fields can be wrong or vague

**Where.** `AGENTS.md` approval paragraph; build workflow §5 steps 3 and 4;
O126 item (3) "build preflight that checks the record against the plan file".

**Attack.** Preflight step 4 compares one blob. Nothing checks that:

- the quote contains the plan ID, the revision and the SHA, or that it is not
  a bare assent;
- the Created/Revised times in the record match document control at the SHA;
- "created or revised" is right (a revised plan sold as "created" has prior
  approved revision "none", which hides the change list);
- the diff range equals `<prior approved SHA>..<SHA>` and the change list
  matches it ("see PR" or a vague list passes);
- the SHA is the one the last review record names (approval of an unreviewed
  head passes);
- the message time is after the last review pass.

The rule "A record whose version, date and time or SHA does not match ... is not
an approval" exists only as text that a builder agent is asked to apply.

**Fix.** Add a small checker (for example `scripts/check-plan-approval.py`,
owner-merged under O89, run in CI on every `owner-approval-*` file) that checks
the points above mechanically against git. Pin its sentence in the bundle
validator. Name it in O126 as the compensating control.

### SEC-5 (medium): at the plan-review cap the last revision is never reviewed, and security fixes are never re-checked by the security role

**Where.** Standard §7: "Tier A 2 review passes plus the required security
pass, with 2 Planner revisions; Tier B 1 pass and 1 revision; Tier C 1 pass and
1 revision".

**Attack.** Tier A: pass 1 (plus the security pass) → revision 1 → pass 2 →
revision 2 → cap. Revision 2 has no review, and Tier B's single revision has
none either. The AGENTS rule needs "the commit SHA of the reviewed plan", so
either the owner approves the older, reviewed SHA (and the build uses text that
lacks the fixes), or a record names the unreviewed SHA. There is one security
pass, so a fix for a security finding is checked only by the Full Context
Reviewer, never by the security role. Also, "plus the required security pass"
conflicts with the next sentence, "Every required security-specialist pass is
inside the applicable review cap" (see SEC-14).

**Fix.** Make the number of revisions one less than the number of passes, or
require the last revision to get a review pass. For Tier A, require the security
role to confirm that every security finding it raised is fixed (a short delta
pass) before approval.

### SEC-6 (medium): severity can be gamed to keep a security finding out of the blocking set

**Where.** Standard §7, severity and owner-report paragraphs.

**Attack.**
- The standard does not define high, medium, low or info, and does not say who
  sets or changes a severity. A reviewer, or a planner writing the owner
  report, marks an authorization bypass "low". It then does not block. For a
  plan, the approval acknowledges it as one line in a long report.
- The build-candidate rule still requires acknowledgement of "every finding
  involving security ..." whatever its severity. The plan rule does not.
- A high finding that a reviewer cannot reproduce in the time it has becomes
  `UNCONFIRMED` and is not "material", so it never blocks.
- The Planner writes the owner report. Nothing requires its severities and
  statuses to match the review records.

**Fix.** Define the four levels in one line each. Set a floor of medium for any
finding about security, authorization, tenancy, secrets, data loss or a
Section 12 trigger. Only the reviewer who raised the finding, or a later
reviewer, can lower it, with a reason in its record. The owner report copies
severity and status from the review records and links them. An `UNCONFIRMED`
finding at high severity blocks until the owner accepts it.

### SEC-7 (medium): O126's expiry and terms can be changed by an agent-mergeable pull request that passes every check

**Where.** `scripts/validate-plan-standard-v6.py` `ACTIVATION_ROW_SHA256`;
`docs/evidence/gate-ledger.md`; O121 item (1) owner-merge list.

**Attack (reproduced, V4).** Change "Expiry **2027-01-31**" to "2027-12-31" in
row O126 and move `ACTIVATION_ROW_SHA256` to the new hash. All three checks
pass. Neither file is on the O89/O121 owner-merge list (`.github/`,
`scripts/lint-*`, `scripts/check-*`, manifest, CODEOWNERS, branch protection).
CODEOWNERS lists both, but branch protection requires no code-owner review. So
an agent can merge the change. Editing a merged row breaks the append-only rule,
but no check stops it. The same applies to O107, whose pin (`PRIOR_ACTIVATION_ROWS`)
lives in the same file. The class of weakness was already there under 6.0.0.
7.0.0 makes it matter more, because O126's expiry is now the main limit on
SEC-1.

**Fix.** Pin the SHA-256 of `scripts/validate-plan-standard-v6.py` in
`scripts/check-build-phase-adapters.py`, which is owner-merged, or add
`scripts/validate-*` and the gate ledger to the owner-merge list by a row that
supersedes O121 item (1).

### SEC-8 (medium): the acknowledged findings live in a mutable PR description that the record does not capture

**Where.** Standard §7 owner report; `AGENTS.md` "The approval acknowledges
every finding listed in the owner report in that pull request's description".

**Attack.** The PR description is not in git and anyone with write access can
edit it after approval. An agent can add a finding after the approval so that
it counts as acknowledged, or remove one so that nobody can later show it was
open. The record does not say which findings it acknowledged.

**Fix.** The approval record holds a copy of the owner report at the time of
approval (or the finding IDs with severity and status), and the owner's message
covers that list.

### SEC-9 (medium): "a plan whose pull request adds a ledger row still needs the owner's merge" is not enforced, and an approval can bind while its acceptance rows do not

**Where.** `AGENTS.md` approval paragraph and Agent Merges; O89/O121; build
workflow §5 step 3.

**Attack.** At a plan-review cap the owner picks "approve with the open findings
accepted". The acceptance rows go in the plan pull request. Agent Merges and O89
allow an agent to merge a pull request that adds ledger rows; the rows then are
"a record only". The approval record is binding by itself ("The record is the
approval"). The plan is now approved with material findings whose acceptance
does not bind. Preflight step 3 checks closed decisions, not accepted findings,
so the build starts.

**Fix.** Add a sentence: an approval whose report lists open material findings
is valid only after each acceptance row binds. Preflight step 3 checks this.
Better, put pull requests that add `owner-approval-*` together with a ledger row
on the owner-merge list (see SEC-1 (a)).

### SEC-10 (low): the O126 expiry and closure have no mechanism and leave a gap in the rule

**Where.** O126 item (3).

**Problem.** Owner (repository owner) and a near expiry (2027-01-31, about 100
days) are right. But: (1) on lapse, the pinned `AGENTS.md` text still says the
record is the approval. Nothing changes the text or fails CI, so builders keep
accepting records. (2) It does not say whether records written before the lapse
stay valid. (3) "A mechanism that proves the owner's identity" is too vague to
close against. (4) The compensating control is not effective (SEC-1, SEC-4).

**Fix.** Add a date check to the bundle validator that fails CI after
2027-01-31 unless a successor row is pinned. State that records made before the
lapse stay valid only for packets already being built. Name example closure
mechanisms (owner-merged approval, an owner-signed commit, an owner PR comment).

### SEC-11 (low): relationship to Section 16 is not stated

**Problem.** The new paragraph cites Section 16 for the relay ban. A later build
session then relies on the owner's message relayed through a file, which
Section 16 says "never qualifies" as an owner authorization. This works only
because a plan approval is not one of the Section 16 authorizations. The text
does not say so, and an agent may read an approval record as authorizing the
work the plan describes (for example Section 12 trigger work).

**Fix.** Add one sentence: an approval record approves the plan text only. It is
not an owner authorization under Section 16 and authorizes no action (build
workflow §5 step 6 already says planning text authorizes nothing).

### SEC-12 (low): SHA form and reachability are not fixed

**Problem.** Owners in this repository usually type an 8-character SHA. The rule
says "the commit SHA" and does not require the record to expand it to the full
40-character SHA, or the SHA to be an ancestor of the merged branch. After a
force-push or a squash merge the named commit may not exist in main's history,
so the preflight cannot read "the file content at the commit SHA".

**Fix.** The record holds the full SHA. The SHA must be an ancestor of the
pull request's merge commit. The checker in SEC-4 tests both.

### SEC-13 (info): the manifest `declared_by` value is not checked against the ledger

`docs/governance/agent-contract-manifest.json` now declares Governing Decisions
by `O126`. `check-agent-contract.py` only checks that the value is a string.
O126 item (6) already plans a manual renumber. No fix needed for this pull
request. A later check could look up the row.

### SEC-14 (info): unclear wording on the security pass and the cap

"Tier A 2 review passes plus the required security pass" reads as a pass
outside the cap. The next sentence puts every security pass inside the cap.
State whether Tier A plan review is 2 passes in total, or 2 plus 1.

## Attacks tried

| # | Attack | Result |
| --- | --- | --- |
| A1 | Forged approval record by an agent, a tool, a relayed message, a PR comment or a file | **Not blocked.** The text bans relayed messages and bare assent, but nothing can tell an agent-written quote from a real one (SEC-1). |
| A2 | Reuse an old record after the plan changes | Blocked by preflight step 4 (blob compare), because the old record names an older SHA. But the same check also rejects every honest approval (SEC-3). |
| A3 | Fake or vague "created or revised", Created/Revised times, prior revision, diff range | **Not blocked.** No check reads these fields (SEC-4). |
| A4 | Does preflight step 3 reject a mismatched record? | Only the blob is compared (step 4). Version, times, quote content and diff range are not checked (SEC-4). |
| A5 | Agent merges a plan PR that carries a ledger row, accepted risk, tier change or exception | **Not blocked.** The merge is allowed. The rows do not bind, but the approval does (SEC-9). |
| A6 | Conflict with Section 16 and Agent Merges | No direct contradiction, because plan approval is not a Section 16 authorization. That should be said (SEC-11). With Agent Merges, approval plus publication needs no owner (SEC-1). |
| A7 | Use the Tier B plan-review exception for a validator, pin, CI, CODEOWNERS, branch protection, RBAC, RLS, admission, TLS, network policy, workload identity or secrets custody | Listed live controls: blocked by text. Validators, pins, CI and `AGENTS.md` authorization text: **not blocked** at plan review (SEC-2). |
| A8 | Split a plan so a security change hides in a process-document plan | **Not blocked.** No anti-split rule (SEC-2). |
| A9 | Mark a security finding low or info | **Not blocked** for plans. The build-candidate acknowledgement keeps security findings at any severity (SEC-6). |
| A10 | Last revision at the plan-review cap goes unreviewed | Possible by the cap arithmetic (SEC-5). |
| A11 | Edit the owner report after approval | **Not blocked** (SEC-8). |
| V1 | Drop "CODEOWNERS" from the Tier B live-control list in the standard | Blocked: validator rc=1 (pinned standard hash), adapters rc=1; contract check rc=0 (not its file). |
| V2 | Drop the bare-assent sentence from `AGENTS.md` | Blocked by all three: validator rc=1 (required text), contract rc=1 (Governing Decisions hash), adapters rc=1. |
| V3 | Extend O126 expiry to 2027-12-31 | Blocked: validator rc=1 (activation row hash). Others rc=0. |
| V4 | V3 plus moving `ACTIVATION_ROW_SHA256` to match | **Passes all three (rc=0).** Neither file is owner-merge-only (SEC-7). |
| V5 | Edit the pinned 6.0.0 activation row O107 | Blocked: validator rc=1 (earlier activation row pinned). |
| V6 | Remove the build-workflow mismatch sentence | Blocked: validator rc=1 (required text), adapters rc=1 (workflow pin). |
| V7 | Duplicate the 7.0.0 activation row as O127 | Blocked: validator rc=1 ("exactly one decision row ... found 2"). |
| V8 | Hide the activation row in an HTML comment | Blocked: validator rc=1 (row inside comment, unclosed comment). |
| V9 | Add "The Planner may lower a severity." to the standard | Blocked: validator rc=1 (standard pin), adapters rc=1. |

Every mutation was reverted with `git checkout -- .`. `git status` was clean after
the run.

## Commands run

```text
git fetch origin; git checkout 22dfa7d8
git diff --stat d1bc7281...22dfa7d8
git diff d1bc7281...22dfa7d8 -- . (all files; archive skimmed by stat only)
python -I scripts/validate-plan-standard-v6.py          -> "Standard 7.0.0 activation bundle passed." rc=0
python scripts/check-agent-contract.py                  -> "Agent contract check passed." rc=0
python scripts/check-build-phase-adapters.py --strict   -> "build-phase adapters: PASS" rc=0
python -m pytest -q tests/test_validate_plan_standard_v6.py tests/test_check_agent_contract.py tests/test_build_phase_adapters.py -> 526 passed
gh api repos/veridexaicom-source/Veridex-Platform/branches/main/protection -> 0 required approvals, code-owner reviews off, 9 required checks, enforce_admins on
python -I <scratchpad>/mutate.py <root> <mutation>      -> V1..V9 above, each followed by git checkout -- .
grep of .github/CODEOWNERS, ledger rows O89, O107, O121, the v6 template and profile
```

Python 3.11.9 was used; `python` stands for `python3` on this Windows host.
The mutation harness lives in the session scratchpad and is not committed.

## Out of scope

The Full Context Review, review-record edits and fixes are not part of this
pass. No secret, credential or cluster state was read.
