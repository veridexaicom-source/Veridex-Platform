# Frozen wording LF-15 to LF-19 (plan AGENT-CONTRACT-PLAN 0.8.5, decision D7)

This file replaces the 0.8.2 wording (`lf-wording-2.md` on PR #608), the 0.8.3 wording
(`lf-wording-3.md`) and the 0.8.4 wording (`lf-wording-4.md`); none was merged to `main`. It is
the exact replacement wording that the plan's deliverable D7 allows between the
D1-merged `AGENTS.md` (merged by #606, merge commit `b6aff91d`) and the D7 candidate.
It changes LF-15 (findings M1, F2 of the D7 reviews; S1, S2, N3 of the 0.8.3 reviews),
LF-18 (M2; S3, S4, S7, N1, N2, N6; A1 of the 0.8.4 review) and LF-19 (F1; S5), and leaves
LF-16 and LF-17 as worded in PR #608. It is frozen by the D7 superseding ledger row (which carries its
SHA-256). A defect found at D7 review is corrected by a new plan revision and a new
`lf-wording-<n>.md`, never by patching around this file.

Conventions:

- `before` is copied verbatim from `AGENTS.md` at the D7 base `ec3e95fc`
  (no commit changed `AGENTS.md` between the D1 merge `b6aff91d` and the D7 base;
  `git log --oneline b6aff91d..ec3e95fc -- AGENTS.md` is empty, verified
  2026-10-12), with LF line endings.
- `after` is the exact wording that must appear in the amended file in place of
  `before`. Each fenced block is one hunk of the word-for-word diff; the block's
  content is everything between the fence lines.
- The OD texts are verbatim from plan section 8.1 at revision 0.8.5 (the approved
  commit and plan blob are recorded in the D7 ledger row); the `after` wording
  implements them without weakening the `before` text.

## LF-15

- LF id: `LF-15`
- Section: 4
- OD or rule implemented: OD-3 rule (3) as revised in plan 0.8.0-0.8.5 (findings F3, P3, M4, R2, M1, F2, S1, S2, N2, N3): the open-risk definition (a Closeout closes a risk only when it quotes the owner's message naming the record and its outcome; the cut-off is the `main` commit that first added the definition to `AGENTS.md`) and the rule that an outage action is an emergency mutation whatever it is called

### LF-15 block 1

**before**

````text
  - (3) An agent that cannot tell which class an action is in treats it as an emergency mutation and stops.
````

**after**

````text
  - (3) An agent that cannot tell which class an action is in treats it as an emergency mutation and stops. An *open risk* is an incident record under `docs/security/incidents/` added to `main` in or after the `main` commit that first added this open-risk definition to `AGENTS.md` (a later rewording does not move that commit), whose `## Closeout` section is missing, empty, lacks a date or lacks an outcome, or whose outcome the owner has not confirmed (an agent may draft a Closeout; it closes the risk only when the Closeout quotes the owner's own interactive message that names this record and its outcome, dated on or after the Closeout's date; a bare assent such as "yes" or "close them" never qualifies), or a condition the owner or the agent is responding to now; standing items in `docs/security/open-remediation-register.md` and incident records added to `main` before that commit are not open risks in this sense unless the owner names them (the D7 review lists the earlier records that lack a completed closeout, and the owner marks each closed or open). A direct write that touches a system an open risk affects is an emergency mutation whatever it is called.
````

## LF-16

- LF id: `LF-16`
- Section: 4
- OD or rule implemented: OD-3 rule (5) as revised in plan 0.8.0-0.8.1 (findings F3, M3): the break-glass rule applies to agents only; the owner's own use is recorded with the template fields

### LF-16 block 1

**before**

````text
  - (5) Any use of the break-glass kubeconfig, even read-only, falls under rule (2) and is recorded per §4.
````

**after**

````text
  - (5) Any use of the break-glass kubeconfig by an agent, even read-only, falls under rule (2) and is recorded under rule (2). The owner's own use is recorded within 24 hours with the fields of `docs/security/emergency-access-record-template.md`; rule (1) applies in full only when that use is an emergency mutation.
````

## LF-17

- LF id: `LF-17`
- Section: 12
- OD or rule implemented: OD-9 as revised in plan 0.8.0-0.8.2 (findings P1, M1, M2, R1): the workflow-trigger test for agent-caused pushes, pull requests and other events

### LF-17 block 1

**before**

````text
**Mutation** means any write to a live or shared system: a cluster or host write, an Ansible run against hosts, a workflow dispatch, a DNS or cloud change, and a merge to `main` or to any reconciled path. Pushing a feature branch, and opening, editing or commenting on a pull request, is not a mutation. Edits to local working-tree files are not mutations.
````

**after**

````text
**Mutation** means any write to a live or shared system: a cluster or host write, an Ansible run against hosts, a workflow dispatch, a DNS or cloud change, and a merge to `main` or to any reconciled path. Pushing a feature branch, and opening, editing or commenting on a pull request, is not a mutation, unless the standing-reads test below on agent-caused pushes and pull requests applies. Edits to local working-tree files are not mutations.
````

### LF-17 block 2

**before**

````text
pushing a feature branch and opening, editing or commenting on a pull request with the harness's default git and `gh` identity (these are not credential uses for this purpose; see §12); reading the working tree and git history except files that hold secrets.
````

**after**

````text
pushing a feature branch and opening, editing or commenting on a pull request with the harness's default git and `gh` identity (these are not credential uses for this purpose; see §12), except that any push, pull request or other event an agent causes (including a label, comment, review or `workflow_run` chain) is a mutation and a credential use that needs the owner's authorization when (a) the branch differs from `origin/main` in any file under `.github/`, or (b) a workflow job that can run for the event (its trigger and `if:` allow it) uses a secret other than `GITHUB_TOKEN` or a `permissions:` write scope, and the branch differs from `origin/main` in a file that job runs. Check with `git diff --name-only origin/main...HEAD` before pushing; the test applies to every later push to that branch. A job that is skipped for pull requests (for example one limited to `refs/heads/main`) does not count for a pull-request push. Check runs, caches and artifacts that a pull-request run writes to the repository's own Actions are not a write to a shared system for this purpose; reading the working tree and git history except files that hold secrets.
````

## LF-18

- LF id: `LF-18`
- Section: preamble (Governing Decisions)
- OD or rule implemented: OD-11 (new in plan 0.8.0, finding P2; revised in 0.8.3 and 0.8.4, findings M2, S3, S4, S7, N1, N2, N6): a gate-ledger row binds the contract only when it is merged under a new ID, its adding commit edits no earlier row's text, and it quotes the owner's confirmation of that decision; a later edit ends its standing; a row never replaces a per-session owner authorization

### LF-18 block 1

**before**

````text
Record and look up governing decisions in the append-only decision ledger at
`docs/evidence/gate-ledger.md`. Under decision `O48` it is the single
repository-wide ledger, covering `O1`–`O47` and every later decision. The
plan standard's own wording on ADRs is unchanged. Never infer decisions from
code, merged PRs, passing tests, or chat history, and never rewrite an
existing entry — correct or reverse one by appending a superseding entry that
names the prior ID.
````

**after**

````text
Record and look up governing decisions in the append-only decision ledger at
`docs/evidence/gate-ledger.md`. Under decision `O48` it is the single
repository-wide ledger, covering `O1`–`O47` and every later decision. The
plan standard's own wording on ADRs is unchanged. Never infer decisions from
code, merged PRs, passing tests, or chat history, and never rewrite an
existing entry — correct or reverse one by appending a superseding entry that
names the prior ID. A ledger row binds this contract only when (a) it is
merged to `main` under a new ID appended after the last row of the ledger's
decision table, (b) the commit that adds it edits no earlier row's text (a
row that names a prior ID in order to correct or reverse it qualifies), and
(c) its "Decided by" cell quotes the owner's own interactive message that
confirmed that decision, with its date, where the message names the decision
or the row and is not a bare assent such as "yes" or "go ahead". A later
edit to a row's text ends its standing as a binding row. A row that fails
any of these is a proposal and does not outrank this contract, wherever
Section 0 ranks ledger decisions. A row never replaces an authorization that
Sections 4, 8, 9, 12 or 16 require from the owner in the current session.
Rows added to `main` before the `main` commit that first added this
ledger-binding rule to `AGENTS.md` keep their standing and bind this contract,
in the text they had in that commit; a later rewording of the rule does not
move that commit.
````

## LF-19

- LF id: `LF-19`
- Section: 0
- OD or rule implemented: OD-11 as revised in plan 0.8.3 (finding F1 of the D7 Tier 2 review; S5 of the 0.8.3 security review): item 2 of the precedence list ranks only ledger decisions that bind the contract under Governing Decisions

### LF-19 block 1

**before**

````text
2. The planning standard (`docs/plan-and-phase-standard.md`) and gate-ledger decisions (`docs/evidence/gate-ledger.md`), including ADRs recorded as governing decisions
````

**after**

````text
2. The planning standard (`docs/plan-and-phase-standard.md`) and the gate-ledger decisions (`docs/evidence/gate-ledger.md`) that bind this contract under Governing Decisions, including an ADR that such a decision records as a governing decision
````

## D7 review data: open-risk inventory for OD-3 rule (3)

Rule (3) applies the open-risk definition to incident records added to `main` in or after
the `main` commit that first added the open-risk definition to `AGENTS.md` (the D7 merge commit); records added
before it are not open risks unless the owner names them.
Inventory of `docs/security/incidents/` at the D7 base `ec3e95fc` (verified
2026-10-12): 16 incident records plus `README.md`. One record,
`2026-09-18-provider-console-drill.md`, has a `## Closeout` heading but its body
has no date and no outcome. The 16 dated records below (that one and 15 with no
closeout section) lack a completed closeout;
per rule (3) they are not open risks unless the owner names them — the owner marks
each closed or open at D7 review:

- `2026-09-18-provider-console-drill.md` (closeout heading present, no date/outcome)
- `2026-09-22-breakglass-b9-dry-run.md` (no closeout section)
- `2026-09-22-breakglass-read-loki-cert-manager.md` (no closeout section)
- `2026-09-22-breakglass-read-loki.md` (no closeout section)
- `2026-09-23-breakglass-placement-test.md` (no closeout section)
- `2026-09-23-redis-test-credential-exposed-in-transcript.md` (no closeout section)
- `2026-09-24-argocd-repo-pat-exposed-in-transcript.md` (no closeout section)
- `2026-09-24-breakglass-g14-c1-c4.md` (no closeout section)
- `2026-09-24-breakglass-g14-c5.md` (no closeout section)
- `2026-09-24-breakglass-g14-e5.md` (no closeout section)
- `2026-09-25-breakglass-b11-tests.md` (no closeout section)
- `2026-09-25-breakglass-g14-tr.md` (no closeout section)
- `2026-09-25-breakglass-p1-receiver-test.md` (no closeout section)
- `2026-09-26-breakglass-g14-b6.md` (no closeout section)
- `2026-09-26-breakglass-g14-c5-e5.md` (no closeout section)
- `2026-09-26-temporal-replica-rebuild.md` (no closeout section)
