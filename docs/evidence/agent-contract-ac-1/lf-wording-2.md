# Frozen wording LF-15 to LF-18 (plan AGENT-CONTRACT-PLAN 0.8.2, decision D7)

This file is the exact replacement wording that the plan's deliverable D7 allows
between the D1-merged `AGENTS.md` (merged by #606, merge commit `b6aff91d`) and the
D7 candidate. It is frozen by the D7 superseding ledger row (which carries its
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
- The OD texts are verbatim from plan section 8.1 at approved revision 0.8.2
  (`ec3e95fc`, plan file blob `4ba50afc0ca534d15bd1e4e29a63db5ad299425a` — verify
  with `git rev-parse ec3e95fc:docs/agent-contract-consolidation-plan.md`); the
  `after` wording implements them without weakening the `before` text.

## LF-15

- LF id: `LF-15`
- Section: 4
- OD or rule implemented: OD-3 rule (3) as revised in plan 0.8.0-0.8.2 (findings F3, P3, M4, R2): the open-risk definition and the rule that an outage action is an emergency mutation whatever it is called

### LF-15 block 1

**before**

````text
  - (3) An agent that cannot tell which class an action is in treats it as an emergency mutation and stops.
````

**after**

````text
  - (3) An agent that cannot tell which class an action is in treats it as an emergency mutation and stops. An *open risk* is an incident record under `docs/security/incidents/` dated after the D7 merge whose `## Closeout` section is missing, empty, or lacks a date and an outcome, or a condition the owner or the agent is responding to now; standing items in `docs/security/open-remediation-register.md` and incident records dated before the D7 merge are not open risks in this sense unless the owner names them (the D7 review lists the earlier records that lack a completed closeout, and the owner marks each closed or open). A direct write that touches a system an open risk affects is an emergency mutation whatever it is called.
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
- OD or rule implemented: OD-11 (new in plan 0.8.0, finding P2): a gate-ledger row binds the contract only when the owner recorded or confirmed it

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
names the prior ID. A ledger row binds this contract only when its "Decided
by" cell quotes the owner's own interactive message that confirmed it and
gives its date. A row without that quotation is a proposal and does not
outrank this contract. Rows already on `main` when this rule took effect keep
their standing.
````

## D7 review data: open-risk inventory for OD-3 rule (3)

Rule (3) applies the open-risk definition to incident records dated after the D7
merge; records dated before it are not open risks unless the owner names them.
Inventory of `docs/security/incidents/` at the D7 base `ec3e95fc` (verified
2026-10-12): 16 incident records plus `README.md`. One record,
`2026-09-18-provider-console-drill.md`, has a `## Closeout` heading but its body
has no date and no outcome. The 15 dated records below lack a completed closeout;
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
