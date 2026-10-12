# Tier 2 Plan Review 2: Agent Contract Consolidation Plan 0.4.0

| Field | Value |
| --- | --- |
| Role | Tier 2 Plan Reviewer (independent, adversarial, read-only), fresh context |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported. The first plan review was also Opus 5.5, so this is independence tier 1 (separate context, same model family), not the "different model" the plan's gates require |
| Target | `docs/agent-contract-consolidation-plan.md` revision 0.4.0, PR #603 head `c4d1ab67047f6deb7b39ec33616ffbb43f8fa28f`, base `origin/main` `81ff5635` |
| Date (UTC) | 2026-10-12 |
| Verdict | **FAIL** (bound to revision 0.4.0 at the head above): 5 blocking, 11 material, 7 low |
| Recorded by | Builder (condensed from the reviewer's report; nothing re-verified except where marked) |
| Prior review | `plan-review-2026-10-11.md` (0.1.0, FAIL) |

## Blocking

- **B1.** EG3 cannot pass as written. The listed-fix table (LF-1 to LF-6) does not cover
  every planned textual change: the section 10 OD-7 sentence, the section 11 "efficient
  by default" text, the section 12 mutation definition and read-only relaxation, new
  section 3 content, and the section 16 note removal. Invariant 2 also refers to
  "unrevised parts of 9" though section 9 has no revision. The v1.5 source is still the
  placeholder `<pinned base commit>`. Fix: one LF row per delta; mark section 12 row 2
  Revised; name v1.5 blob `777d476816aa15b6c8fa2ab555e429ea16465b2b` and an exact
  extraction command.
- **B2.** Section 12 is labelled "Unchanged in effect" while the text relaxes it
  (read-only inspection needs no prior authorization). The wording also contradicts
  itself: a read-only `kubectl get` uses a token, and `kubectl get secret` is arguably
  "not decrypting". "Tenant-data read" is undefined. Fix: mark Revised; define a
  credentialed read as any read of Secret objects or decoded secret material, any use of
  a non-default credential, or any read of tenant rows, objects or logs.
- **B3.** The D5 draft row summarises OD-2, OD-3 and OD-6 lossily, and under Invariant 3
  a ledger decision outranks the contract text. It omits, for example, "relayed or
  agent-sent authorization is invalid" and "no authorization until a complete record
  exists". Fix: quote the OD texts verbatim (or cite plan blob SHA plus section) and
  state that the row takes effect at the D1 merge.
- **B4.** The OD-3 break-glass control cannot be verified under current repository
  settings: branch protection requires 0 approving reviews and no code-owner review
  (VERIFIED by the reviewer through the API), and no script enforces that the ledger or
  `docs/security/incidents/` is append-only. An owner-style record cannot be told apart
  from an agent-authored commit. "Second approver where one exists" is undefined.
  Fix: require the authorization to be recorded outside the agent's write path (signed
  commit, GitHub review by the owner, or an out-of-band record); define "exists" as
  designated in the ledger and onboarded; record the availability gap with a date.
- **B5.** No lasting mechanical guard, and the pin is bumped in the same PR that changes
  the text. The reviewer appended a section 12 block ("sops -d for diagnosis needs no
  authorization"), saw the checker fail, replaced the pin, and the checker passed.
  D5-before-D1 ordering is convention only. Standard section 20 requires a targeted
  mutation for governance-validation gates; none is specified for EG1 or EG3. Fix: add
  a persistent per-section hash or required-sentence check with negative tests, a CI
  check that the D5 row exists before the `AGENTS.md` change, and the mutations.

## Material

- **M1.** Stale false claim: plan lines 61-64 say the latest ledger decision is O46 and
  O47 is on a feature branch; at `81ff5635` O47 and O48 are on main.
- **M2.** Stale size baseline: `AGENTS.md` is 2,798 bytes, not 2,302.
- **M3.** OD-6 sets a Tier C rule weaker than standard section 14 (one independent pass,
  escalation), omits "security review when security-relevant" for Tier B, and the plan
  claims Agent-Team caps (11) while section 8.7 says the profile is not used.
- **M4.** OD-6's path list omits protected acceptance tests and governance validators
  (standard Tier A list), so weakening a validator could be treated as Tier C.
- **M5.** Section 14's nine-part structure is narrowed to section 12 proposals, which
  reopens the earlier gap for admission or RBAC proposals.
- **M6.** Section 11 makes the recovery stage optional ("stages the change's risk
  requires"); "security- and data-critical" is undefined.
- **M7.** OD-2 weak points: "unaffected work may continue" is self-judged with no report
  or acknowledgement required; the repo-vs-documented-design example is missing;
  "say which kind of conflict" is dropped; class (b) cites v1.5 section numbers instead
  of this file's; sections 2, 6 and 7 are not named.
- **M8.** Terraform removal leaves "cloud infra, networks, machines" with no owner.
- **M9.** "User" versus "owner" as authorizer is inconsistent (sections 12 and 14,
  Invariant 3, OD-3).
- **M10.** Overlap is under-scoped: AL-1 (APPROVED) D3 also writes `AGENTS.md` and
  CODEOWNERS, and the governance plan's D1 owns `AGENTS.md` too. No merge order, pin
  conflict handling or rollback interaction is defined.
- **M11.** D5 is rated Tier B but by impact is Tier A (it makes emergency mutations
  operable); EG4's method is "Owner review" of a row the owner authors.

## Low

Phase Document Control and manifest rows still say 0.2.0 and the 0.4.0 history entry
precedes 0.3.0; D1 says it updates a hash in `tests/test_build_phase_adapters.py` but
that file holds no hash (its anchors are `## Universal Build Phase`, "exactly one phase
or unit" and the `docs/build-workflow.md` link); D4 rollback "remove the files" deletes
evidence; several residual-risk expiries are "none"; the standard's line 704 keeps
resolving to v1.5 section 12 forever; the section 12 "five required items" note could
be lost; section 0's "single source of truth" heading becomes inaccurate.

## Standards citations (reviewer's recollection, not fetched: DOCUMENTED at best)

AC-5, SA-8, ISO 27001 A.5.1 and A.8.32, SSDF PW.7 and PW.8 plausible. AC-2(2) fits
only loosely; CM-3(2) is likely misattributed; OWASP ASVS V1 is version-ambiguous.
No rule depends on these citations.

## Carry-over result

About 75 sentence-level obligations of v1.5 traced; about 62 correctly carried with the
stated disposition; the weakened or mislabelled ones are B2, M5, M6, M7, M8, M3/M4 and
M9 above, plus a few dropped details (hardening step 6 for Tier B and C, the
"Complete is a claim under Section 1" line, the `.claude/skills/` check for non-Claude
harnesses).

## Adversarial scenarios not caught by the plan's gates

Unaffected-work continuation during a conflict stop; pin bump in the weakening PR;
a lossy D5 row outranking the contract; Tier self-classification of a validator edit
as Tier C. Caught or partly caught: credential read through the relaxed path (text
ambiguous), redirect to a revised meaning (caught if D4 is done).

## Limitations

pytest not installed locally, so the adapter tests were not run (read only); no live
cluster checks; standards not fetched; independence tier 1 only.

## Recommended by the reviewer

Revise to 0.5.0 fixing B1-B5 and M1-M11, then obtain a different-model Tier 2
re-review of that revision.
