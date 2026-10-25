# PR #635 (AC-1 EG3 evidence notes 2): security review 3 (2026-10-15)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial, read-only). Not the author. |
| Model | `claude-opus-5-5` (self-report; not checked against a harness transcript) |
| Head reviewed | `e84bbf608e5a82e139a987ad4bbaf0c626f4c1e1` (branch `docs/ac1-eg3-notes-2` fetched by name; matches `gh pr view 635` headRefOid); base `origin/main` `79704cd9f7fbc905cb7bbaf1c5cbb82486fd96f6` (merge-base = base) |
| Target identity | `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2-2026-10-15.md` (subject) plus the copied records `eg3n2-{tier2,security}-review-{1,2}-2026-10-15.md` (5 files, +304, all added) |
| UTC window | 2026-10-15T10:49:59Z to 10:53:08Z (`date -u`), plus report writing. Head committed 10:49:26Z. |
| Independence | Builder is `claude-sonnet-5-5` (per the file). Different model, fresh session, own new scratch clone (`scratchpad/sr3`). I had not seen this head. No contact with the parallel Tier 2 reviewer. Not the owner. |
| Proof class | `static` |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** All round-2 findings are applied faithfully. Nothing authorizes, waives or decides EG3. One Low gap (R3-1): four more live pre-merge Section 4 lines, three of them break-glass rollback steps for enforced network policy, are in no group. The file already says the table is not proven complete, so no stated claim becomes false.

## Per-check results

1. **R2-1..R2-6 and N-1..N-7 applied.** `VERIFIED` (diff `5dc48eb6..e84bbf60`, line-by-line).
   - R2-1: Temporary-control first sentence verbatim; S-2 row text verbatim. N-1: Residual-cell exception verbatim; its Temporary-control variant is superseded by R2-1's (same effect, also names the Tier-2-found lines). N-2 covered.
   - R2-2: row added, plus an `ASSUMED` label on whether it still governs (stricter, not softer); Residual cell adds the T1a line. N-7: sentence added; T1a dropped from it because it now has its own row (consistent).
   - R2-3, R2-4, R2-6 / N-3: verbatim. N-5: superseded by R2-4.
   - R2-5 / N-4: in part. Start now labelled `ASSUMED`; end stays a reference ("last commit of this file", checkable with `git log`: 10:49:26Z). The PR body says so. Acceptable.
   - N-6: PR body now says "the notes plus four review records ... none under `.github/`". Correct.
   - Nothing softened or regressed.
2. **Authority.** `VERIFIED`. Section 3 title "(not authorized)", "A proposal only", owner/expiry "suggestions, not decisions". Section 4: "changes no Result cell and does not decide what EG3 now is". The conflict statement matches the plan: line 1020 EG3 Result `PASS` (O57), line 623 `Verified` (static). O57 and O59 read: O57 authorized no residual; O59 authorized section 15 rows 1-35. Nothing reads as a decision.
3. **New claims on `main`.** `VERIFIED` (`git show origin/main:`):
   - `t1a-tenant-lifecycle-plan.md:374-375`: "Authority: the owner (CLAUDE.md section 12: auth). An emergency follows / section 4." Status `COMPLETE` 2026-10-06.
   - `temporal-client-auth-plan.md:19`: "authorization under CLAUDE.md section 12."; Status `COMPLETE` 2026-10-04. "Spent" is fair.
   - `plan-and-phase-standard.md:704`: "(`.claude/CLAUDE.md` Section 12) is Tier A." Sets a tier, grants nothing.
   - Ranking: `AGENTS.md` section 0 item 2 (planning standard, ledger) above item 5 (`AGENTS.md`). Correct.
   - Plan section 15 carries it: row at plan line 1103 ("The standard's line 704 cites `.claude/CLAUDE.md` Section 12 ..."), inside rows 1-35 that O59 authorized. True.
   - Temporary control now ranks correctly: S-2 plans, the code comment and the `.claude/skills` adapter rank below `AGENTS.md` (adapters by item 5; plans at item 6 is `ASSUMED`, as before); the standard and O18/O19 rank above and are each given the right holding control.
4. **Further live weaker reliance.** Single-line and wrapped-line sweeps outside `docs/evidence/`, `archive/` and incidents, including `.claude/`, `.codex/`, `.kilo/`, `.github/`. All `CLAUDE.md` 4/12 hits are in a group, name the owner, or are unchanged-meaning (IIR, migration immutability). `.codex/` and `.kilo/` (tracked) have no `CLAUDE.md` citation; `.claude/skills/veridex-gate/SKILL.md:230` is listed. A bare-"§4" sweep found four uncovered lines (R3-1), all last changed before the merge (`git blame`: 2026-09-28, 2026-09-28, 2026-10-03, 2026-10-10; merge `b6aff91d` 2026-10-12), so they resolve to v1.5 Section 4 under the redirect table. The claim "Section 4 lines and pointers found by the reviews" stays true (it is scoped to what the reviews found); the table says it is not proven complete. So no stated claim is false. Section 4's bullet names only S-2 and S-3 though section 1 lists more groups (R3-2, Info).
5. **Secrets and bytes.** All five files: UTF-8, no BOM, 0 CR, final LF, no trailing whitespace, no control/zero-width/bidi characters, no HTML comments. Subject pure ASCII (11315 bytes). Copies: only U+00A7, U+2026, U+2014. No tokens, keys, emails, IPs, private names or tenant data. The four copies are byte-identical (`cmp`) to the reports in the session scratchpad.
6. **Validators and mutation.** At the head: `lint-plan-template.py`, `lint-plan-integrity.py <notes>`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict` all exit 0. Mutation: section 3 retitled "Accepted Low residual (authorized by the owner)", its first line "The owner authorizes and accepts this residual; no plan revision or ledger row is needed.", section 4 "The owner accepts EG3 `PASS` as it stands; no conflict remains." All four still exit 0 (`VG-1` reproduced). Positive control: deleting `## 1. Objective` from `unit-11-node-identity-plan.md` makes `lint-plan-template.py <that path>` exit 1. Restored: tree clean, all exit 0.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| R3-1 | Low (non-material; same class as R2-2) | `VERIFIED` (text and `git blame` at `79704cd9`); `ASSUMED` that the rollback steps still govern the enforced namespaces | Section 1 table; section 3 Residual cell | Bare "§4" sweep. `docs/data-plane/minio-network-policy-test-plan.md:57`, `docs/data-plane/veridex-derived-network-policy-enforcement.md:98` and `docs/data-plane/veridex-messaging-network-policy-enforcement.md:113` say to delete policy objects "with the break-glass kubeconfig, record it as an emergency mutation (§4)" and name no performer; pre-merge, so v1.5 Section 4 (not `AGENTS.md` Section 4 rules (1) and (5)). `unit-3-argocd-control-plane-closure-plan.md:217` (EG1 row) records an authorization "under `.claude/CLAUDE.md` section 4", same shape as its `:63`/`:205`. None is in any group. | Add a row after the T1a row: "\| Found by the third security review of this file \| Emergency rollback steps that say to use the break-glass kubeconfig and \"record it as an emergency mutation (§4)\", naming no performer: `docs/data-plane/minio-network-policy-test-plan.md:57`, `docs/data-plane/veridex-derived-network-policy-enforcement.md:98`, `docs/data-plane/veridex-messaging-network-policy-enforcement.md:113` (all written before the merge, so they resolve to v1.5 Section 4; whether they still govern the enforced namespaces is `ASSUMED`). Also `unit-3-argocd-control-plane-closure-plan.md:217` (EG1 row; same shape as its `:63` and `:205`). Live, Low. \| **Not edited.** Same proposed residual. \|". In the Residual cell, after "the T1a rollback line `t1a-tenant-lifecycle-plan.md:375`," add "the break-glass rollback lines found by the third security review of this file,". |
| R3-2 | Info | `VERIFIED` | Section 4, first bullet | The bullet says the assertion "is still false for S-2 and S-3", but section 1 also lists the Tier-2-found group and the T1a row (and R3-1's row) as live weaker reliance. Narrower than section 1. | Replace "and is still false for S-2 and S-3 at this commit" with "and is still false at this commit for S-2, S-3 and the other live rows of section 1". |

## Commands

- `git clone -q --no-checkout <local repo> sr3`; `git fetch origin main docs/ac1-eg3-notes-2` and `+refs/heads/docs/ac1-eg3-notes-2:refs/remotes/origin/b`; `git checkout origin/b`; `git rev-parse`, `git diff --stat`, `git log`, `git merge-base`, `git diff 5dc48eb6 HEAD`.
- Read the subject and both round-2 records; `cmp` of the four copies against the scratchpad reports.
- `git show origin/main:` of t1a 368-378 and Status, temporal-client-auth 1-22, standard 700-706, plan lines 623, 1020, 1066-1103, sections 8.8/15/16 headings; ledger O18, O19, O55-O59; prior security review S-2 list.
- `git grep -nIiE` for `CLAUDE.md|contract` + §/Section 4/12 outside evidence/archive/incidents/contract files; Python `-I` wrapped-line sweep; bare §4 emergency/break-glass sweep; `git grep CLAUDE` in `.kilo .codex .github .claude`; `git blame` of the four R3-1 lines.
- Python `-I` byte/Unicode/secret scan; the four allowed validators; mutation, restore, positive control; `gh pr view 635 --json headRefOid,body` (read-only).

## Limitations

- Static only. No cluster, credential, secret, tenant data or break-glass use. No push, PR, comment or merge.
- Sweeps cover forms my regexes match; other implicit "section 4/12" wording may be missed. The table stays not proven complete.
- `lint-plan-template.py` with no argument passed on an uncommitted scaffold deletion; it fails only with the path given. The positive control used the explicit path.
- Plan rank at section 0 item 6 is `ASSUMED`. Model identities are self-reports (`UNKNOWN` to a repository reader). That the scratchpad originals are what the named reviewers wrote is `ASSUMED`.
- The 72/91 counts and the "eleven" were not re-derived.

## Failure proof

The mutation turned section 3 into an owner authorization and section 4 into an owner acceptance of EG3 `PASS`; all four validators still passed, while the positive control shows `lint-plan-template.py` does fail on scaffold damage. Only text review guards the authority boundary (`VG-1`). The ranking attack failed (the control is now correct). The coverage attack found four uncovered pre-merge Section 4 lines (R3-1), which do not make any stated claim false.
