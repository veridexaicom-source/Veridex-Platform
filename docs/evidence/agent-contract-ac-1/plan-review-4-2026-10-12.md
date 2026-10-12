# Tier 2 Plan Review 4: Agent Contract Consolidation Plan 0.6.0

| Field | Value |
| --- | --- |
| Role | Tier 2 Plan Reviewer (independent, adversarial, read-only), fresh context |
| Reviewer model | Claude Fable 5.1 (`claude-fable-5-1`), self-reported. Review 3 was also Fable 5.1, so this adds no model diversity over it; independence tier 2 holds against the Opus drafting only |
| Target | `docs/agent-contract-consolidation-plan.md` revision 0.6.0, PR #603 head `1c3012026b88b3e0121d0b8f5cd19a030f72587c`, base `origin/main` `81ff5635` |
| Date (UTC) | 2026-10-12 |
| Verdict | **REQUEST CHANGES** (bound to 0.6.0 at the head above): 0 blocking, 9 material, 10 low |
| Recorded by | Builder (condensed from the reviewer's report) |
| Review iteration | 4 of the Tier A cap of 11 |

## Prior findings

B-1 FIXED (one gap, N-5). M-1 PARTIAL (N-1, N-2, N-3). M-2 FIXED with inaccuracies
(N-6, N-8). M-3 PARTIAL (N-10). M-4 FIXED. M-5 FIXED. M-6 PARTIAL (N-12). M-7 FIXED.
M-8 PARTIAL (N-11). L-1 to L-3 and L-5 to L-9 FIXED. L-4 PARTIAL (N-14).

## Material

- **N-1.** OD-3 contradicts itself: the last sentence says no emergency mutation is
  authorized until a complete record exists, while the interim rule lets the owner
  perform it and record it afterwards. State one interim sequence.
- **N-2.** The test-mutation class and the interim rule are not guaranteed to reach
  `AGENTS.md`: LF-2 covers only "the authorizer sentence", while v1.5 section 8 ("never
  grant cluster-admin outside a recorded, expiring emergency mutation") and section 4
  ("emergency mutations allowed only for an authorized emergency"; "reconciled
  resources change through Argo CD, not direct cluster mutation") stay, so read
  literally a break-glass test mutation is forbidden. D6's required sentences omit the
  new class. Widen LF-2, add a section 8 carve-out under LF-4, add the sentences to D6.
- **N-3.** Test mutations have the weakness B4 rejected for emergencies: the agent
  writes the record quoting the owner's chat, there is no signature, nothing bounds
  scope mechanically (the break-glass identity is `system:masters`), and "emergency or
  test" is the agent's own judgment. Name a dated residual; require the owner's message
  to name the exact scope; reject messages such as "yes", "go ahead", "run it".
- **N-5.** D6 does not hash the file header (title, version, scope, supersedes lines);
  the section-splitting rule is unspecified. Add a hashed header pseudo-section, define
  the split rule, add a mutation that edits the scope line.
- **N-6.** The baseline required sentences are not verbatim v1.5: section 9 reads
  "...via both a volume-level restore (e.g. Longhorn backup) and CNPG PITR"; section 15
  reads "Restore overlapping CNPG PVC data via both a volume-level restore and CNPG
  PITR (Section 9)" with no "Never"; "Authorization relayed, summarized or sent by an
  agent is invalid" appears nowhere. Quote exact substrings from the pinned blob or
  `lf-wording.md`.
- **N-7.** The mutation list and stated limit omit D6 self-removal (delete or neuter the
  `ci.yml` step or pytest entry, delete the script and test together) and a heading
  rename to dodge the splitter.
- **N-9.** The section 12 "mutation" definition is partly a tightening, but the plan
  calls the change a relaxation; read literally every feature-branch push needs owner
  authorization. Scope "mutation" or say plainly it is a tightening and exempt
  feature-branch pushes.
- **N-10.** The OD-9 standing-reads list is still ambiguous: the default read-only
  identity cannot reach Loki (incident records used the break-glass kubeconfig), so a
  "standing read" of telemetry is unusable; Secret metadata is vacuous (the default
  identity has no Secret access) and "not retained beyond the reply" is unenforceable;
  non-Secret objects can embed secrets or tenant data with no stop-on-discovery rule;
  `kubectl logs`, `events`, `ssh`, `argocd`, Grafana tokens and `gh auth token` are
  unclassified; "platform and infrastructure namespaces" is undefined.
- **N-11.** The D5 control chain ("the merged contract controls over this row and over
  the plan") exists only in the draft file, not in the plan text; the OD text cited is
  longer than the LF wording and the plan does not say which wins.

## Low

N-4 the OD-3 "Why" omits the 2026-09-26 Temporal replica rebuild (an agent made
break-glass changes to recover from an outage; the record answers "Emergency mutation?
No"), so the interim rule silently changes outage-recovery practice, and
`docs/security/emergency-access-record-template.md` is not referenced; N-8 M7 and M8 do
not "fail" (heading says each must), M8 is vacuous (`/AGENTS.md` and `/docs/governance/`
are already CODEOWNERS-owned) and `docs/governance/*` already matches the classifier's
`plan` filter, so only the script and its test need new entries; N-12 rule (a) contradicts
rule (e) and no gate checks that D1's base `AGENTS.md` equals the D5-reviewed one; N-13
revised-section hashes are not tied to D1's reviewed text or to the `lf-wording.md`
`after` blocks and the D1-to-D6 window is unnamed; N-14 the line-704 residual row's
expiry is not a date; N-15 the 20,630-byte size target is likely unreachable (OD answer
text alone is about 5.9 KB) though it is not a gate; N-16 EG1 says every section 11
scenario is blocked by the text but one needs D6, the glossary omits the section 9 and
15 Cilium-restart authorization, and the section 8 inventory row says "Unchanged" while
LF-4 changes it; N-17 D6 does not hash the `.claude/CLAUDE.md` adapter; N-18 D5 cites a
commit SHA that a squash merge would orphan; N-19 (process) the emergency-authorizer
topic is on its fourth round and `BLOCKED_OSCILLATION` may apply, so the owner may prefer
to narrow OD-3 to the interim rule and defer the rest to SC-1.

## Checks that passed

Carry-over of v1.5 sections 2, 6, 7, 9, 13, 15 and the Governing Principle; every
Revised/Moved/adds row maps to an LF row and back; 17 redirect rows; all
OD/LF/EG/D/INV references defined; no dependency cycle; the section 8.1 extraction
command yields exactly 24 lines and a reproducible hash
(`a541c655ba372775f3f06f1502d883242c37b0534752ad029a54e4543588655e` at the reviewed
head); CI facts (`ci.yml:223`, pin at line 45, `lint-plan-*` CODEOWNERS-owned); the three
linters pass; PR governance passed (Fast validations pending at the time).

## Adversarial scenarios

Weakening PR editing `AGENTS.md`, manifest and pin together: not caught mechanically
(named residual). "Owner-authorized test mutation" from "yes, go ahead": not caught (N-3).
Secret value through an unlisted indirect route: partly caught by text (N-10). A later
ledger row overriding stricter text: not caught (named residual). AL-1 D3 between D5 and
D1: caught only by manual rule (e) (N-12). The append-with-pin-re-bump attack now fails
D6 unless the manifest changes too.

## Limitations

D6 and `lf-wording.md` do not exist and were judged from plan text; no cluster access
(RBAC claims rest on `kubectl-access.md` and the incident records, DOCUMENTED); standards
not fetched; drafter's model unknown.
