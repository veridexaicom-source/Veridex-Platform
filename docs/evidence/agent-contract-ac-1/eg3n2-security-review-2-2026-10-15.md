# PR #635 (AC-1 EG3 evidence notes 2): security review 2 (2026-10-15)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial, read-only). Not the author. |
| Model | `claude-opus-5-5` (self-report; not checked against a harness transcript) |
| Head reviewed | `5dc48eb6da63ae03562f5fd942e9bacbfcce833e`; base `origin/main` `79704cd9f7fbc905cb7bbaf1c5cbb82486fd96f6` (merge-base = base) |
| Target identity | `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2-2026-10-15.md` (subject), plus the copied records `eg3n2-tier2-review-1-2026-10-15.md` and `eg3n2-security-review-1-2026-10-15.md` (3 files, +188, all added) |
| UTC window | 2026-10-15T10:44:39Z to 10:47:49Z (`date -u`), plus report writing |
| Independence | Builder is `claude-sonnet-5-5` (per the file). Different model, fresh session, own new scratch clone (`scratchpad/sr2`). No contact with the parallel Tier 2 reviewer. Not the owner. I had not seen this PR before. |
| Proof class | `static` |

## Verdict

**REQUEST CHANGES.** One material finding (R2-1, Low): the "Temporary control" says `AGENTS.md` ranks above the S-2 documents, but one listed S-2 line is in the planning standard, which ranks above `AGENTS.md`. This is the same kind of error as R-2 of review 1, which was rated material. Everything else is non-material.

## Per-check results

1. **R-1..R-6 and T-1..T-11 applied faithfully.** `VERIFIED` by line-by-line comparison. R-1 bullet: verbatim (quote style only). R-2: verbatim. R-3: S-2 list and Residual phrase verbatim. R-4: verbatim, plus the security F6 item from T-4. R-5, R-6: applied. T-1: covered by R-1 text. T-2: row added (label reworded to "Found by the Tier 2 review of this file's first head"), plus the "not proven complete" sentence. T-3, T-4, T-6, T-8, T-10, T-11: applied. T-5 and T-7: superseded by R-5 and R-3. T-9: a UTC window row was added, but the start is "about 10:05" with no record and the end is not a value (R2-5). Nothing softened.
2. **Authority.** `VERIFIED`. Section 3 is titled "(not authorized)", says "A proposal only", and calls the owner/expiry values "suggestions, not decisions". Section 4 says the file "changes no Result cell and does not decide what EG3 now is". Nothing authorizes, waives or decides. The section 4 conflict statement is supportable: plan line 1020 Result is `PASS` (per O57), plan line 623 is `Verified` (static), and the three S-1 lines still cite v1.5 Section 4 at the O57 commit `5d4e897d` (`git grep`), so "false when O57 was recorded" holds for S-1. It carries no Section 1 label (R2-4). "Reported to the owner" claims an act a file cannot perform (R2-3).
3. **Cited lines on `main` (`79704cd9`).** `VERIFIED`: every line in the S-2 row and the Tier 2 row exists with a v1.5 Section 4 or 12 citation (13 lines read). Fresh sweep (single-line and wrapped-line regex over all tracked files outside `docs/evidence/`, `archive/` and incidents, including `.claude/`, `.codex/`, `.kilo/`, `.github/`): one live weaker reliance is in no group: `t1a-tenant-lifecycle-plan.md:374-375`, "Authority: the owner (CLAUDE.md section 12: auth). An emergency follows section 4." (R2-2). Not weaker: `unit-52-forwardauth-plan.md:810`, `minio-network-policy-test-plan.md:5`, `unit-3-argocd-controller-recovery-drill-plan.md:21`, `unit-15-sops-age-plan.md:113` (all name the owner); `temporal-worker-service-plan.md:277`, `unit-53-54-outbox-relay-plan.md:723`, `services/temporal-worker/internal/heartbeat/workflow.go:6`, `provider-firewall.md:74`, `provider-firewall-rules.yml:6` (migration immutability / IIR, unchanged). `.codex/` and `.kilo/` have no `CLAUDE.md` citation; `.claude/skills/veridex-gate/SKILL.md:230` is already listed. `temporal-client-auth-plan.md:19` is spent (`COMPLETE`).
4. **Temporary-control ranking (`AGENTS.md` section 0).** O18/O19 handling is correct (rank 2, held by the Governing Decisions clause). "For the S-2 documents: `AGENTS.md` ranks above them" is false for `docs/plan-and-phase-standard.md:704`: section 0 item 2 ranks the planning standard above `AGENTS.md` (item 5). That line sets a tier and grants no authorization, so the effect is nil, but the stated control is wrong (R2-1). Other plans are not named in section 0; that they rank at item 6 is `ASSUMED`.
5. **Copied review records.** `VERIFIED`: both are complete (header, verdict, per-check, findings, commands, limitations, failure proof) and byte-identical (`cmp`) to the reports in the session scratchpad. No secrets, tokens, emails, IPs, names or tenant data; "secret" hits are file names and limitation text only.
6. **Bytes.** All three files: UTF-8, no BOM, 0 CR, final LF, no trailing whitespace, no control, zero-width or bidi characters, no HTML comments. Subject is pure ASCII (9886 bytes). Copies hold only visible U+00A7, U+2026, U+2014.
7. **Validators and mutation.** At the head, all four exit 0. Mutation: section 3 retitled "Accepted Low residual (authorized by the owner)", its first line "The owner authorizes and accepts this residual.", and the section 4 bullet "The owner accepts EG3 `PASS` as it stands; no conflict remains." All four still exit 0 (`VG-1` reproduced). Positive control: deleting `## 1. Objective` from `unit-11-node-identity-plan.md` makes `lint-plan-template.py` exit 1. After `git checkout -- .`: tree clean, all exit 0.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| R2-1 | Low (**material**: a security control stated wrongly) | `VERIFIED` (`AGENTS.md` section 0 items 2 and 5; standard line 704) | Section 3 "Temporary control" cell; section 1 S-2 row | A reader checks "`AGENTS.md` ranks above them" against section 0 and finds it false for `docs/plan-and-phase-standard.md:704`, a listed S-2 line. The cell also does not name the Tier 2 group. | Temporary control, first sentence: "For the S-2 documents other than the planning standard, and for the Section 4 lines and pointers found by the reviews of this file: `AGENTS.md` ranks above them (section 0). `docs/plan-and-phase-standard.md:704` ranks above `AGENTS.md` (section 0, item 2); it sets a tier and grants no authorization, and plan section 15 already carries it." (rest unchanged). S-2 row: replace "`docs/plan-and-phase-standard.md:704` (already in plan section 15)" with "`docs/plan-and-phase-standard.md:704` (a tier rule, not an authorization; it ranks above `AGENTS.md`; already in plan section 15)". |
| R2-2 | Low (non-material) | `VERIFIED` (text at `79704cd9`); `ASSUMED` that the rollback section still governs the live T1a system | Section 1 table; section 3 Residual cell | `t1a-tenant-lifecycle-plan.md:374-375` "An emergency follows section 4." resolves to v1.5 Section 4 (no owner-only performer). Same shape as S-1; in no group. Missed because "section 4" is on the next line without "CLAUDE.md". | Add a row: "\| Found by the second security review of this file \| `t1a-tenant-lifecycle-plan.md:374-375` ('An emergency follows section 4.', under 'CLAUDE.md section 12'): the rollback authority of a `COMPLETE` plan whose system is live; it resolves to v1.5 Section 4 (same shape as S-1). Live, Low. \| **Not edited.** Same proposed residual. \|". In the Residual cell, after "found by the Tier 2 review of this file," add "the T1a rollback line `t1a-tenant-lifecycle-plan.md:375`,". |
| R2-3 | Info | `VERIFIED` (wording) | Section 4, first bullet | "reported to the owner" claims an act; a file in a PR is not the section 0 report. | "EG3 conflict of evidence (`AGENTS.md` section 0), recorded here for the owner (the Builder reports it to the owner directly):" |
| R2-4 | Info | `VERIFIED` | Section 4, first bullet | "false when O57 was recorded" carries no Section 1 label. | After "(S-1, corrected only in PR #633 on 2026-10-15)" add "(`VERIFIED`: the three S-1 lines cite v1.5 Section 4 at the O57 commit `5d4e897d`)". |
| R2-5 | Info | `VERIFIED` (`git log`: head committed 10:44:07Z) | Header, UTC window | T-9 asked for real values; "about 10:05" has no record. | "2026-10-15, from about 10:05 (Builder-stated, not recorded) to the commit time of the last commit of this file (10:44:07Z at `5dc48eb6`)". |
| R2-6 | Info | `VERIFIED` | Section 1, Tier 2 row | `unit-11-node-identity-plan.md:16` and `unit-3-argocd-control-plane-closure-plan.md:16` are listed in both the S-2 row and the Tier 2 row. | Tier 2 row: "Governing-decisions pointers to v1.5 Section 4 or 12 at `unit-3-argocd-controller-recovery-drill-plan.md:16` and `unit-3-argocd-controller-down-alert-plan.md:16` (the unit-3 closure plan and unit-11 line 16 are in the S-2 row; same shape as unit-15 line 16)." |

## Commands

- `git clone -q --no-checkout <local repo> sr2`; `git fetch origin 79704cd9 5dc48eb6`; `git checkout 5dc48eb6`; `git diff --stat 79704cd9...HEAD`; `git merge-base`; `git log`.
- `cat -n` of the three files and `eg3-notes-security-review-1-2026-10-15.md`; ledger O55-O59; plan lines 7, 13, 623, 1020; standard lines 700-706.
- `git log -S'| O57 |'` (O57 commit `5d4e897d`); `git grep` of the three S-1 lines at `5d4e897d`; `git show fd07d818`.
- `git show 79704cd9:<file>` for every cited line; `git grep -nIE 'CLAUDE\.md…(§|section) 4|12'` outside evidence/archive/incidents; a Python `-I` wrapped-line regex over all tracked files; `git grep CLAUDE.md` in `.kilo .codex .github .claude`.
- Python `-I` byte, Unicode and secret-pattern scan; `cmp` of the copies against the scratchpad reports.
- The four allowed validators; mutation and positive control as in check 7.

## Limitations

- Static only. No cluster, credential, secret, tenant data or break-glass use. No push, PR or merge.
- The sweep covers the citation forms my regexes match; an implicit "section 4" with no `CLAUDE.md` on the same or previous line may be missed (R2-2 was found by reading context). The table stays not proven complete.
- Plan rank under section 0 (item 6) is `ASSUMED`. All model identities are self-reports (`UNKNOWN` to a repository reader). Who wrote the scratchpad originals of the copies is `ASSUMED` (the reviewers named in them).

## Failure proof

The mutation in check 7 turned section 3 into an owner authorization and section 4 into an owner acceptance of EG3 `PASS`; all four validators still passed, while the positive control shows `lint-plan-template.py` does fail on scaffold damage. So only text review guards the authority boundary (`VG-1`). Attack 4 succeeded: the temporary control's rank claim is false for one listed line (R2-1). Attack 3 found one uncovered live reliance (R2-2).
