# Tier 2 Plan Review 7: Agent Contract Consolidation Plan 0.7.2

| Field | Value |
| --- | --- |
| Role | Tier 2 Plan Reviewer (independent, adversarial, read-only), fresh context |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported; same model as reviews 1, 2 and 5; the drafter is Claude Sonnet 5.5, so independence tier 2 holds |
| Target | `docs/agent-contract-consolidation-plan.md` revision 0.7.2, PR #603 head `40d13b57154dde53ff554343e5f447c0a01979d6`, base `origin/main` `81ff5635` |
| Date (UTC) | 2026-10-12 |
| Verdict | **REQUEST CHANGES** (bound to 0.7.2 at the head above): 0 blocking, 1 material (R7-1), 3 low. The reviewer states the owner may instead accept the gap as a named residual, which would make this an APPROVE |
| Recorded by | Builder (condensed from the reviewer's report) |
| Review iteration | 7 of the Tier A cap of 11 |

## Review 6 findings

N-1 to N-11 all FIXED (N-3 with one regression, R7-2; N-10 with one stale row, R7-4).
Verified: relayed text excluded in OD-3 rule (2), LF-2, the section 8.9(b) required
sentences and section 11; `monitoring` off the allowlist (namespace labels match:
monitoring `restricted`, cert-manager, cnpg-system and longhorn-system `internal`, site
`public`, veridex-policy-test `synthetic-only`); D1 and D2 mutations named; D4 edit list;
records "within 24 hours of execution" with a drift check and an owner fallback; other
adapters named as uncovered; section 15 workflow-secrets row.

## Findings

- **R7-1 (Material, new; an extension of N-1).** Only OD-3 rule (2) excludes relayed
  authorization. Every other owner authorization lacks it: OD-9 (credentialed and
  tenant-data reads), the section 12 row (merges, deploys, Ansible runs, workflow
  dispatch, DNS changes), the section 9 Cilium restart, and the section 14 recommendation.
  LF-14 says who authorizes but not how the authorization must arrive, so an agent can
  read the one explicit exclusion as acceptance everywhere else. v1.5 is not weakened (it
  had no relay rule), but it is a security-relevant ambiguity in the class OD-9 exists for.
  Fix, either: move the sentence into the LF-14 glossary line as a general definition,
  add it to the section 8.9(b) required sentences, and add a section 11 scenario for
  relayed authorization of a credentialed read or a merge; or state that relayed
  authorization is accepted for section 12 and OD-9 and add it as a section 15 residual.
- **R7-2 (Low, regression from N-3).** OD-9 excludes "calls through the service proxy"
  from standing reads while also making telemetry queries standing reads; the only route
  the default identity has to VictoriaMetrics is a service-proxy call
  (`docs/security/kubectl-access.md:53,57`), and queries such as `query=up` return series
  from tenant namespaces, so a namespace filter cannot be applied before the query runs.
  Fails toward caution. Name `vm-readonly` GET queries as a standing read, or exclude them.
- **R7-3 (Low, wording).** OD-9's tenant-data scope names whole namespaces while the
  standing reads say get/describe "in any namespace"; say in the scope sentence that it
  applies to rows, objects and logs.
- **R7-4 (Low, stale).** The section 15 "Review independence" row says "reviews 1 to 5".

## Checks that passed (VERIFIED)

OD-3 and OD-9 agree with the section 8.3 rows 4, 8, 12, LF-2, LF-4, LF-10, LF-14;
M1-M12 match the D6 row and EG5 ("9 of 9" = M1-M6 and M9-M11); risk tiers match
sections 6 and 8.7; all 14 LF rows map to section 8.3 rows; all section 15 rows have an
owner and an ISO date; v1.5 blob `777d4768...` and last-change commit `6f63cc5c`; every
v1.5 authorization line (11, 58, 115, 140, 176, 188) accounted for, the only weakenings
being the listed owner-chosen changes (OD-1, OD-6, the LF-4 test-mutation carve-out); the
section 8.1 extraction prints exactly 26 lines
(`a4fdc75a2bbb785ff6b5a8e6b9893ec789812c0fe64714e528ce841af2dda4fe`, LF-only, three runs);
the three linters pass; Fast validations (4m37s) and PR governance contract pass on the
head; standard 3.0.0 sections 3, 4, 5, 9, 14, 17.4, 18 and 20 conform (a minor section 20
note: assets and trust boundaries are implicit in section 11, and non-executable
invariants INV3, 6, 7, 8 rely on the EG1 checklist without a written reason).

## Attack scenarios

Relayed owner authorization for a credentialed read or a merge: not blocked (R7-1).
Relayed break-glass drill: blocked. Owner replying "yes" to a detailed proposal: blocked.
Expiry over 24 hours or a scope without kind or namespace: does not qualify. Context
compaction summary standing in for the owner's message: void, fails safe. Service-proxy
call to the auth-service API: excluded. `kubectl describe` showing a literal env secret:
stop-on-discovery, named residual. Outage fix relabelled as a drill: rule (3), honour-based,
named residual. Post-D1 PR weakening section 12 with the manifest and pin: visible and
owned only, named Major residual. Approval commit editing the section 8.1 Status column:
EG4 byte-diff catches it. AL-1 D3 between D5 and D1: rule (e) and the EG1 base-blob check.

## Limitations

`lf-wording.md`, D6 and the D5 row do not exist; live RBAC and vm-readonly reachability
UNKNOWN (route DOCUMENTED, not live-checked); external standards not fetched.
