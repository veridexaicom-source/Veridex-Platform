# PR #635 (EG3 evidence notes 2): Tier 2 review 2 (2026-10-15)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 reviewer (adversarial, read-only). Not the author. |
| Model | `claude-opus-5-5` (self-report) |
| Head reviewed | `5dc48eb6da63ae03562f5fd942e9bacbfcce833e` (matches `gh pr view 635` headRefOid; `refs/pull/635/head` still showed `0f02f896`, so the branch was fetched by name); base `origin/main` `79704cd9f7fbc905cb7bbaf1c5cbb82486fd96f6` (merge-base = base) |
| Target identity | `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2-2026-10-15.md` (subject), plus the copied records `eg3n2-tier2-review-1-2026-10-15.md` and `eg3n2-security-review-1-2026-10-15.md` |
| UTC window | 2026-10-15 10:44:38Z to 10:47:31Z (`date -u`), plus report writing |
| Independence | Author is the Builder `claude-sonnet-5-5`. Different model, fresh session, own new scratch clone (`scratchpad/rv635b`). No contact with other reviewers. No cluster, credential or secret use. |
| Proof class | static |

## Verdict

**REQUEST CHANGES.** One material finding (N-1): the "Temporary control" ranks the planning standard below `AGENTS.md`, the same kind of error R-2 fixed for O18/O19. All other points are non-material.

## Per-check results

1. **Findings applied.** T-1 is covered by R-1's text (adopted word for word; T-1's "unchanged in 0.8.9" dropped, acceptable). T-2, T-3, T-4/R-4 (plus security F6), T-5/R-5, T-6, T-7/R-3 (both cells), T-8, T-10, T-11, R-2, R-6: applied faithfully. T-9: applied only in part; the start "about 10:05" is an unlabelled estimate (N-4). Nothing applied wrongly, but R-2's ranking fix was not carried to the S-2 list, which now includes the planning standard (N-1).
2. **Review copies.** Both are byte-identical (SHA-256 `a63e7dbc...` and `05324a4d...`) to the reports in the session scratchpad (written 10:42Z, two minutes before the commit). Both are complete reports (header, verdict, checks, findings, commands, limitations, failure proof). The notes' description of them (heads `0f02f896`, REQUEST CHANGES, Opus by self-report) is accurate. Whether the scratchpad copies are what the reviewers wrote is `UNKNOWN` to me beyond that.
3. **New S-2 lines (`VERIFIED`, `git show origin/main`).** `k3s-server/defaults/main.yml:61` "high-risk under CLAUDE.md Section 12"; `unit-11:16` Governing decisions "`.claude/CLAUDE.md` Sections 2, 5, 12"; `unit-11:55` "CLAUDE.md Section 12"; `unit-3 closure:16` "sections 4, 5, 9, 10, 12"; `unit-15:16` "sections 6, 8, 9, 12"; `SKILL.md:230` "CLAUDE.md §12 triggers" (line 237 says authorization "from the user"); `plan-and-phase-standard.md:704` "(`.claude/CLAUDE.md` Section 12) is Tier A" (plan section 15 row exists, line 1103); `cilium-coredns-ownership.md:25` "CLAUDE.md §12/§15" in a "Never" bullet. All exist and say what is claimed.
4. **Tier 2 group (`VERIFIED`).** closure plan (`DRAFT`) :63 "recorded as a `.claude/CLAUDE.md` section 4 mutation with an expiry", :205 break-glass "(`.claude/CLAUDE.md` section 4)"; drill plan (`APPROVED`, drill done) :223 same wording, :16 "sections 4, 9, 10, 12"; alert plan :16 "sections 4, 5, 10" (section 4 only, matches "4 or 12"); unit-11 :16. All exist. Two nits: drill plan rows are called "Live" though the drill is spent, and unit-11:16 and unit-3 closure:16 appear in both the S-2 row and this row (N-3).
5. **"Eleven".** Security review S-2 row on `main` lists 11 entries (8 named lines plus three data-plane files). Count matches (`VERIFIED`).
6. **Section 4 conflict bullet.** Plan line 1020 EG3 Result `PASS` "in the approved text" (O57); line 623 `Verified` (static) resting on EG1-EG6. O57 is dated 2026-10-14; PR #633 merged 2026-10-15T08:06:35Z. So "false when O57 was recorded" is supportable on the security review's S-1 classification; "on the assertion" compresses "on EG3, whose criterion is the assertion" but is fair. The bullet decides nothing and changes no Result cell. The claim lacks a Section 1 label (N-5, Info).
7. **Temporary control vs section 0.** O18/O19 now correct (rank 2, held by the Governing Decisions clause). Wrong for `docs/plan-and-phase-standard.md:704`: the planning standard is rank 2, above `AGENTS.md` (rank 5) (N-1). The Tier-2-found documents are not named in the control (folded into N-1).
8. **No "only line 306" / no gate decision left.** None found. Line 306 is one row among groups; section 3 is a proposal; section 4 leaves EG3 to the owner.
9. **Window, labels, linters, CI, PR body.** Commits: `0f02f896` 10:38:17Z, `5dc48eb6` 10:44:07Z; "about 10:05" start is plausible but unevidenced (N-4). Linters: `lint-plan-template.py`, `lint-plan-integrity.py` on the notes file, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`: all exit 0. Notes file 9886 bytes, LF, no BOM, ASCII, final LF. `gh pr checks 635`: "PR governance contract" pass, "Fast validations" pending at 10:47Z. PR body: "one file under `docs/evidence/agent-contract-ac-1/`" is stale (three files) (N-6).
10. **Attack (grep for further live v1.5 section 4/12 reliance).** Single-line and line-split `git grep` outside evidence, archive, incidents and the contract files. All live hits are in a group, name the owner (unit-52:810, minio-network-policy-test-plan:5, t1a:374), or are unrevised-meaning section 4 uses (migration immutability, IIR). Not in any group: `t1a-tenant-lifecycle-plan.md:374-375` "An emergency follows section 4" (v1.5 section 4 emergency rules; plan `COMPLETE`, spent) and `temporal-client-auth-plan.md:19` (`COMPLETE`, spent; named by the security review). Both spent, so Info only (N-7); the file already says the table is not proven complete.

## Findings

| ID | Material? | Label | Where | Finding | Exact replacement text |
| --- | --- | --- | --- | --- | --- |
| N-1 | **Yes** | VERIFIED (`AGENTS.md` section 0 ranks the planning standard at 2, `AGENTS.md` at 5; S-2 row lists `docs/plan-and-phase-standard.md:704`) | Section 3, Temporary control cell (and S-2 row, Residual cell) | "For the S-2 documents: `AGENTS.md` ranks above them" is false for line 704 of the planning standard, which ranks above `AGENTS.md`. Same error class as R-2. The Tier-2-found documents are not named. | Temporary control: "For the S-2 documents other than `docs/plan-and-phase-standard.md:704`, and for the documents found by the Tier 2 review: `AGENTS.md` ranks above them (section 0). The planning standard ranks above `AGENTS.md` (section 0); its line 704 is held by its own plan section 15 row (the redirect row keeps it resolving to the same trigger list) and is not part of this residual. For ledger rows O18 and O19, which rank above `AGENTS.md`: the Governing Decisions rule that a row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require from the owner in the current session. For all: Section 16 (only the owner's own typed message authorizes) bars self-authorization; the redirect table says not to rely on the v1.5 meaning for new work; independent text review (no validator checks these lines, `VG-1`)." Residual cell: replace "(the list in section 1)" with "(the list in section 1, except `docs/plan-and-phase-standard.md:704`, which plan section 15 already holds)". |
| N-2 | No | VERIFIED | (folded into N-1) | Temporary control omits the Tier-2-found group. | Covered by N-1 text. |
| N-3 | No | VERIFIED | Section 1, "Found by the Tier 2 review" row | Drill plan lines are labelled "Live" although the drill is spent (the security review calls drill :16 spent); unit-11:16 and unit-3 closure:16 are listed twice. | Replace "Governing-decisions pointers to v1.5 Section 4 or 12 at `unit-3-argocd-control-plane-closure-plan.md:16`, `unit-3-argocd-controller-recovery-drill-plan.md:16`, `unit-3-argocd-controller-down-alert-plan.md:16`, `unit-11-node-identity-plan.md:16` (same shape as unit-15 line 16). Live, Low." with "Governing-decisions pointers to v1.5 Section 4 or 12 at `unit-3-argocd-controller-recovery-drill-plan.md:16` and `unit-3-argocd-controller-down-alert-plan.md:16` (same shape as unit-15 line 16; `unit-3-argocd-control-plane-closure-plan.md:16` and `unit-11-node-identity-plan.md:16` are in the S-2 row). Live, Low, except the drill plan lines, which are spent." |
| N-4 | No | VERIFIED (commit times 10:38:17Z and 10:44:07Z) | Header, UTC window | Start time is an unlabelled estimate. | "2026-10-15, about 10:05 (start, Builder's estimate, `ASSUMED`) to the commit time of this file (`date -u`; first head committed 10:38:17Z)" |
| N-5 | No (Info) | VERIFIED | Section 4, first bullet | "false" carries no Section 1 label. | Replace "Section 1 shows that assertion was false" with "Section 1 shows (`VERIFIED` by the security review's line reads; PR #633 merged 2026-10-15, after O57 of 2026-10-14) that assertion was false". |
| N-6 | No | VERIFIED (`gh pr view 635`) | PR #635 body, Verification | Says one file; the head has three. "All findings are applied" overstates T-9. | "- `git diff --name-only origin/main...HEAD`: three files under `docs/evidence/agent-contract-ac-1/` (the notes and the two review records), none under `.github/`." and "All findings are applied in the new head (T-9 in part: the window start is an estimate)". |
| N-7 | No (Info) | VERIFIED (`git grep`) | Section 1 table | Spent plans citing v1.5 section 4/12 not in the table: `t1a-tenant-lifecycle-plan.md:374-375` ("An emergency follows section 4"; `COMPLETE`) and `temporal-client-auth-plan.md:19` (`COMPLETE`). No live effect. | Optional, after the table: "Spent plans that still cite v1.5 Sections 4 or 12 (for example `t1a-tenant-lifecycle-plan.md:375`, `temporal-client-auth-plan.md:19`) are not listed; they authorize nothing new." |

## Commands

- `git clone -q --no-checkout <local repo> rv635b`; `git fetch origin main docs/ac1-eg3-notes-2`; `git checkout 5dc48eb6`; `git log`, `git diff --stat`, `git merge-base`.
- Read the notes file and both copied reviews; `sha256sum`/`cmp` against scratchpad copies.
- `git show origin/main:<path> | sed -n` for every cited line and plan status lines; `grep` in the security review on `main` for the S-2 list.
- Plan lines 7, 623, 1020, 1103, section 8.8; ledger O55-O59; `gh pr view 633 --json mergedAt,mergeCommit`.
- `git grep -n -E` for CLAUDE.md section 4/12 forms (single-line and line-split) outside evidence/archive/incidents/contract files.
- The four allowed validators; Python `-I` byte scan; `gh pr checks 635`; `gh pr view 635 --json body,headRefOid`.

## Limitations

- Static only. Counts 72/91 and the security review's eleven entries taken from the reviews, not re-derived.
- Grep may miss wording that names Sections 4/12 without "CLAUDE.md" nearby.
- "Fast validations" pending at 10:47Z.
- Review-copy authenticity checked only against scratchpad files.

## Failure proof

Attack on the control's ranking succeeded: the S-2 list includes the planning standard, which section 0 ranks above `AGENTS.md`, so the stated control is false for that line (N-1). Grep attack found only spent omissions (N-7).
