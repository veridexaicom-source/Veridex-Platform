# PR #635 (EG3 evidence notes 2): Tier 2 review 3 (2026-10-15)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 reviewer (adversarial, read-only). Not the author. |
| Model | `claude-opus-5-5` (self-report) |
| Head reviewed | `e84bbf608e5a82e139a987ad4bbaf0c626f4c1e1` (branch `docs/ac1-eg3-notes-2` fetched by name; matches `gh pr view 635` headRefOid); base `origin/main` `79704cd9f7fbc905cb7bbaf1c5cbb82486fd96f6` (merge-base = base) |
| Target identity | `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2-2026-10-15.md` (subject), plus copied records `eg3n2-{tier2,security}-review-{1,2}-2026-10-15.md` (5 files, all added) |
| UTC window | 2026-10-15 10:49:59Z to 10:52:17Z (`date -u`), plus report writing |
| Independence | Author is the Builder `claude-sonnet-5-5`. Different model, fresh session, own new scratch clone (`scratchpad/r3clone`). First time I see this PR. No contact with other reviewers. No cluster, credential or secret use. |
| Proof class | static |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** All round-2 findings are applied; no round-1 regression; every cited line checks out. Four non-material findings (one wrong quote in the residual cell, three nits).

## Per-check results

1. **Findings applied (`VERIFIED`, word diff `5dc48eb6..e84bbf60`).** N-1/R2-1: applied (R2-1 text in the control; N-1 text in the Residual cell). N-2: covered. N-3/R2-6: applied word for word. N-4/R2-5: applied in part (start labelled `ASSUMED`; end is "the commit time of the last commit", no value; acceptable, a file cannot hold its own commit time). N-5/R2-4: applied (R2-4 text). N-6: PR body now says the notes plus four review records. N-7: applied in part; only `temporal-client-auth-plan.md:19` is in the spent sentence, because R2-2 lists T1a as live. That resolves a disagreement between the two reviews in favour of the stricter one; fine, but the PR body does not say so (Z-3). R2-2: row added, plus `ASSUMED` on the live-system question; Residual cell updated. R2-3: applied. Round 1: the T/R texts are unchanged between heads except where round-2 findings changed them; round-1 copies unchanged. No regression.
2. **New claims (`VERIFIED`, `git show origin/main`).** `t1a-tenant-lifecycle-plan.md:374` "- **Authority:** the owner (CLAUDE.md section 12: auth). An emergency follows", `:375` "section 4."; Status `COMPLETE` 2026-10-06. `temporal-client-auth-plan.md:19` "authorization under CLAUDE.md section 12."; Status `COMPLETE` 2026-10-04. `plan-and-phase-standard.md:704` "(`.claude/CLAUDE.md` Section 12) is Tier A.", inside its section 14 (Agent-Team risk tiers). `AGENTS.md` section 0: item 2 is the planning standard, item 5 is `AGENTS.md`, so "ranks above `AGENTS.md` (section 0, item 2)" is right. The plan's section 15 (lines 1066-1106) holds row 1103 for line 704; "plan section 15 already holds/carries it" is right. All other section 1 and 3 lines re-read: S-2 list (k3s defaults:61, unit-11:16/:55, unit-3 closure:16, unit-15:16, SKILL.md:230 with "from the user" at :237, standard:704, cilium-coredns:25), Tier 2 row (closure :63/:205, drill :16/:223, alert :16), `minio-operations.md:11-13`/`:183`, `secret-register.yml:290-292`, `temporal-worker-service-plan.md:12`/`:306`. All exist and say what is claimed. The security review's S-2 list has 11 entries (the "(12)" in that row is the section column).
3. **Authority.** Nothing decides, authorizes or changes a Result. Section 3 is "(not authorized)", owner/expiry are "suggestions, not decisions". Section 4 bullet: plan line 1020 EG3 `PASS` (O57), line 623 `Verified` (static); O57 commit is `5d4e897` (2026-10-14); the three S-1 lines cite v1.5 section 4 at `5d4e897` (`git grep`); PR #633 merged 2026-10-15T08:06:35Z (`gh pr view 633`). Accurate.
4. **Internal consistency.** No duplicates: unit-11:16 and closure:16 sit only in the S-2 row; the Tier 2 row cross-refers. "Live, Low, except the drill plan lines, which are spent" matches "the drill is spent" earlier in the cell. Residual cell excludes line 704 and the control covers it separately; the control covers the T1a line ("Section 4 lines ... found by the reviews of this file"). Two small mismatches: the T1a line is ":374-375" in section 1 but ":375" in section 3 (Z-4), and the Residual cell sweeps in `cilium-coredns-ownership.md:25`, which section 1 calls "not weaker" (Z-2). UTC window sane (commits 10:38:17Z, 10:44:07Z, 10:49:26Z).
5. **Linters, CI, PR body.** `lint-plan-template.py`, `lint-plan-integrity.py <notes>`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`: all exit 0; tree clean. Notes: 11315 bytes, ASCII, LF, no BOM, final LF. Four copies byte-identical (`cmp`) to the scratchpad reports and complete (header, verdict, checks, findings, commands, limitations, failure proof). `gh pr checks 635` at 10:52Z: "PR governance contract" pass, "Fast validations" pending. PR body accurate except the N-7 partial (Z-3).
6. **Attack.** `git grep -i -E 'CLAUDE\.md.{0,40}(§|sections?) ?…(4|12)'` outside evidence, archive, incidents and contract files: every hit is listed, in the security review's eleven, names the owner, or is a section 4 IIR/migration use, except `unit-3-argocd-control-plane-closure-plan.md:217` ("authorization is recorded under `.claude/CLAUDE.md` section 4 with an expiry", EG1 test, owner-authorized). It names the owner and the file says the table is not proven complete, so it makes no stated claim false; not a finding. The one claim the attack did make false is the "from the user" quote (Z-1).

## Findings

| ID | Material? | Label | Where | Finding | Exact replacement text |
| --- | --- | --- | --- | --- | --- |
| Z-1 | No | VERIFIED (v1.5 blob `777d4768` line 58: "approved by [named role/on-call process — fill in for this repo]"; line 140: "explicit authorization from the user") | Section 3, Residual cell | Says every item resolves to "the weaker v1.5 wording ("from the user")". That is the v1.5 Section 12 wording. The Section 4 items (Tier 2 group, T1a line) resolve to v1.5 Section 4, which says "approved by [named role/on-call process — fill in for this repo]" and has no owner-only rule. | Replace "resolve to the weaker v1.5 wording ("from the user")" with "resolve to the weaker v1.5 wording (Section 12: "explicit authorization from the user"; Section 4: an emergency mutation "approved by [named role/on-call process — fill in for this repo]", with no rule that only the owner performs it)". |
| Z-2 | No (Info) | VERIFIED | Section 3, Residual cell | "Every ... citation that names no owner (the list in section 1 ...) resolve[s] to the weaker v1.5 wording" includes `cilium-coredns-ownership.md:25`, which section 1 calls "a prohibition, not weaker". | Replace "(the list in section 1, except `docs/plan-and-phase-standard.md:704`, which plan section 15 already holds)" with "(the list in section 1, except `docs/plan-and-phase-standard.md:704`, which plan section 15 already holds, and `docs/security/cilium-coredns-ownership.md:25`, a prohibition that is not weaker)". |
| Z-3 | No (Info) | VERIFIED (`gh pr view 635 --json body`) | PR #635 body, Independent review | "All findings are applied ... except T-9 and R2-5 only in part" omits that N-7 is applied in part (T1a is listed as live under R2-2, not as spent). | "All findings are applied in the third head, except T-9 and R2-5 only in part (the window start is a Builder-stated estimate) and N-7 in part (the T1a line is listed as live under R2-2, not as a spent plan)." |
| Z-4 | No (Info) | VERIFIED | Section 3, Residual cell | Cites `t1a-tenant-lifecycle-plan.md:375`; section 1 cites `:374-375` (the citation "CLAUDE.md section 12" and "An emergency follows" are on 374). | "the T1a rollback line `t1a-tenant-lifecycle-plan.md:374-375`" |

## Commands

- `git clone -q --no-checkout <origin> r3clone`; `git fetch origin docs/ac1-eg3-notes-2 main`; `git checkout origin/docs/ac1-eg3-notes-2`; `git rev-parse`, `git merge-base`, `git diff --stat`, `git log --format='%H %cI'`.
- `git diff --word-diff 5dc48eb6 HEAD -- <notes>`; `git diff --quiet` on round-1 copies; `cmp` of all four copies against the scratchpad reports; Python `-I` byte check.
- `git show origin/main:<path> | sed -n` for every cited line and Status rows; plan lines 623, 1020, 1066-1107; ledger O55-O59; `git log -S'| O57 |'`; `git grep` at `5d4e897`; `git cat-file -p 777d4768` for v1.5 sections 4 and 12.
- `git grep -n -i -E` for CLAUDE.md section 4/12 forms outside evidence/archive/incidents/contract files.
- The four allowed validators; `gh pr checks 635`; `gh pr view 635 --json body,headRefOid`; `gh pr view 633 --json mergedAt,mergeCommit`.

## Limitations

- Static only. Counts (19/91/72/48, eleven) taken from the reviews except the eleven, which I recounted.
- The grep needs "CLAUDE.md" within 40 characters of the section number; line-split and implicit forms may be missed (T1a was found by reading).
- "Fast validations" pending at 10:52Z.
- Copy authenticity checked only against scratchpad files; model identities are self-reports.

## Failure proof

Attack on the residual's wording succeeded in a small way: the quoted "from the user" is false for the Section 4 items (Z-1). Attacks on the new ranking text (line 704, section 0 items 2 and 5, plan row 1103), on the T1a and temporal-client-auth claims, and on the section 4 conflict bullet (O57 commit `5d4e897`, PR #633 merge time) all failed: the claims hold. Grep found no further item that makes a stated claim false.
