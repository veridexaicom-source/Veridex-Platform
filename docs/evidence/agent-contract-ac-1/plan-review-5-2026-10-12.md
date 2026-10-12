# Tier 2 Plan Review 5: Agent Contract Consolidation Plan 0.7.0

| Field | Value |
| --- | --- |
| Role | Tier 2 Plan Reviewer (independent, adversarial, read-only), fresh context |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported |
| Target | `docs/agent-contract-consolidation-plan.md` revision 0.7.0, PR #603 head `cff63ffe9a3aa2e2946398713ec950973e49c98b`, base `origin/main` `81ff5635` |
| Date (UTC) | 2026-10-12 |
| Verdict | **REQUEST CHANGES** (bound to 0.7.0 at the head above): 0 blocking, 2 material, 12 low |
| Recorded by | Builder (condensed from the reviewer's report) |
| Review iteration | 5 of the Tier A cap of 11 |
| Independence caveat | The commit trailers on every PR commit say "Claude Sonnet 5.5"; the plan's section 15 row and review 4 said the drafting was Opus. The drafter's model for revisions 0.2.0 to 0.7.0 is Claude Sonnet 5.5 (the session that wrote them); the drafter of 0.1.0 is not recorded. Opus and Fable reviews are therefore independence tier 2 against 0.2.0 to 0.7.0 |

## Review 4 findings N-1 to N-19

All FIXED except N-10 (PARTIAL, repeated for the third round as an incomplete fix, not
oscillation): N-1, N-2, N-3, N-4 (with an inaccuracy, L-2), N-5, N-6, N-7, N-8, N-9
(partly reopened, L-3), N-11 to N-19.

## Material

- **M-A.** The OD-9 standing-reads list and tenant scope are still inaccurate and
  ambiguous. The tenant list names components, not namespaces: file-manager,
  ingestion-service, qdrant, meilisearch, memgraph and ollama have no namespace yet;
  the live namespaces are veridex-auth, veridex-database, veridex-object,
  veridex-derived, veridex-messaging, cnpg-system and veridex-workers, and
  veridex-workers (which processes tenant documents) is not named. The fallback "a
  namespace not listed as platform or infrastructure is treated as tenant" depends on a
  list that does not exist, so read literally every namespace is tenant. Telemetry
  standing reads have no namespace limit although Loki holds tenant-namespace logs.
  Fix: explicit tenant set and explicit standing-read allowlist; anything not on the
  allowlist is tenant; limit telemetry to allowlisted namespaces.
- **M-B.** Owner-authorized test mutations have no zero-drift or revert-by-expiry rule,
  and "command class" can be a whole class. v1.5 section 4 requires non-GitOps
  mutations to reach "zero drift by that expiry"; in 0.7.0 that applies only to the
  owner's emergency mutations. With a `system:masters` identity a drill could leave
  drift with no deadline. Fix: reconcile to Git or revert by the expiry and say so in
  the record; any action outside the named scope or any drift after the expiry is
  unauthorized drift; "command class" must name namespaces and resource kinds.

## Low

L-1 the section 15 OD-3 residual row is stale (lists owner-signed records and relayed
records, neither in force); L-2 the template claim in OD-3 rule (1) is false (the
template has no blast-radius, rollback or expiry field and is built for SSH key
access); L-3 OD-9 conflicts with the section 12 push exemption (`git push` and
`gh pr create` are not on the standing-reads list) and the "two additions" summary
omits "a merge to main counted as a mutation"; L-4 "yes ... to an unspecific question"
implies a "yes" to a specific question counts, and "command class" is broad; L-5 LF-4's
quoted wording ends "(§4)" where v1.5 reads "(Section 4)"; L-6 two split methods in
the section 8.3 paragraph (numbered `## N.` headings vs any `## ` line); L-7 D6 hashes
`.claude/CLAUDE.md` but not root `CLAUDE.md` and does not cover nested descendant
files, and the stated limit does not say so; L-8 stale cross-references ("reworked in
0.6.0"; section 3.3 vs OD-3's target state); L-9 drafter model evidence conflicts; L-10
the approval step is not sequenced (the approval commit must leave section 8.1
byte-unchanged and the transition order omits "approval merged to main"); L-11
stop-on-discovery acts only after the value is already exposed (residual not named);
L-12 section 8.9(b) labels section 9 text as "section 9 and 15 prohibitions" and omits
section 15's own variant.

## Checks that passed (VERIFIED)

The section 8.1 extraction command prints exactly section 8.1 (26 lines), reproducibly
(`f240c6f38b9a1b2739ca7def0a50fb6090e41cdc80f3bffd56cdf34636eb16f0` at the reviewed
head), and a Document Control change alters the blob but not that hash; the v1.5 blob
and last-change commit; CODEOWNERS owns `/AGENTS.md`, `/CLAUDE.md`, `/.claude/`,
`/.github/`, `/docs/governance/` and has no entry for `docs/evidence/` or the new
script; the classifier `plan` filter matches `docs/governance/*`, `.claude/*` and
`docs/*.md` (so the ledger and `lf-wording.md`) but not the new script or its test;
every Revised/Moved/adds row maps to an LF row and back; D, EG, OD, LF and M numbering
consistent; all dates real ISO dates with owners; D6 design buildable and non-circular;
the three linters pass; PR governance passed (Fast validations pending at the time).

## Adversarial scenarios

An emergency mislabelled as a test mutation: blocked by definition and rule (3), not
mechanically; the missing zero-drift rule widened the gap (M-B). A Secret value leaking
through a standing read: not prevented, and the namespace ambiguity (M-A) lets an agent
treat veridex-workers or tenant Loki streams as standing reads. One PR editing
`AGENTS.md`, the manifest and the pin together, or removing D6: passes D6, named Major
residual. Attacks that did not break it: appends to a revised section or the header,
heading rename, undeclared section, removing the ledger row or swapping `lf-wording.md`,
an `AGENTS.md` edit between D5 review and D1 (base-blob check), an orphaned squash SHA
(blob citation), `AGENTS.override.md`.

## Limitations

D6, `lf-wording.md` and the D5 row do not exist; no cluster access (RBAC and Loki
reachability DOCUMENTED); tenant scope checked against manifests, not the live cluster;
standards not fetched.
