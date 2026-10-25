# PR #641 security review 1 (2026-10-15)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial, read-only) |
| Model (self-report) | claude-opus-5-5 (Builder was claude-sonnet-5-5) |
| Head reviewed | `ae9b10a59e84c87df540d61a6a92dcf53a8cfc03` (branch `docs/ac1-eg3-two-section12-lines`, PR state OPEN, one commit) |
| Base | merge-base `324982e375d79ff47e639628a410fbab2df27990` (= origin/main at fetch) |
| Target | Repository text only (two plan files). No cluster, credential, secret, tenant data or break-glass use |
| UTC window | 2026-10-15T14:27:38Z to 2026-10-15T14:29:23Z (commands), report written after |
| Independence | Fresh scratch clone; no contact with the Tier 2 reviewer; did not author the change |

## Verdict

**APPROVE WITH NON-MATERIAL FINDINGS.** No material finding. Both edits narrow (make stricter) the old text, and neither widens it. Nothing in them lets an agent authorize itself or reads as a standing authorization.

## Per-check results

1. **Meaning.** Old: "its own section 12 authorization". In these plans, that resolves to v1.5 §12 "explicit authorization from the user". New: "its own `AGENTS.md` section 12 authorization", which is described as the owner's own interactive message (section 16). Who may authorize narrows from the "user" to the owner's own message. The new text matches AGENTS.md §12 (owner authorization before a mutation) and §16 (owner's own typed message; relayed text never counts). It loses nothing, because "`AGENTS.md` section 12" brings in §12 in full, including the five required items. No contradiction found with the plans' own text: "authorizes nothing" (closure :20, alert :20), OD-4 "authorizations are not given in advance" (closure :37), alert :49 (AD-2 is a separate phase). VERIFIED by line reads.
2. **APPROVED plan row (alert :243), compared cell by cell.** Risk text: same. Severity: Medium, same. Controls: same. Owner: Platform Engineering, same. Expiry: "Owner to set", same. Only the closure cell changed, and only by adding the AGENTS.md qualifier and the parenthetical. Phase `AD-2` is unchanged. This is acceptable as a wording-only edit. On the revision bump, see F3.
3. **Diff hygiene.** Exactly 2 files, 2 insertions, 2 deletions. No byte outside printable ASCII, tab and LF in the diff (Python scan). CR count is 0 before and after in both files, and line counts are unchanged. Validators at the head: `lint-plan-template.py` 0, `lint-plan-integrity.py` 0, `check-agent-contract.py` 0, `check-build-phase-adapters.py --strict` 0. **Mutation check:** replacing "the owner's own interactive message" with "the agent's own message" in both lines still passes all four validators (exit 0). That confirms VG-1: no validator guards the meaning of these lines. The mutation was reverted, and the clone is clean at the head.
4. **Coverage (EG3) in the two files.** The regex search (i) and my wrapped sweep (ii) hit closure lines 12, 15, 16, 20, 36, 37, 63, 64, 74, 108, 157, 205, 217, 251, 254 and alert lines 16, 47, 49, 243, 244. I read every hit. The weaker citations still in place are closure :16, :20, :63, :205, :217 and alert :16. Each is named by file and line in row 37 or in a list it cites: :16 in eg3-evidence-notes-2 §1 (S-2 row); :20 in the eg3-notes-security-review-1 §12 spot-check row; :63 and :205 in the "Found by the Tier 2 review" row; :217 directly in row 37; alert :16 in the same Tier 2 row. All are unchanged at the head. The remaining hits are not v1.5 contract citations: plan-internal sections, build plan §4, or numbers. No uncovered weaker line remains in these two files, so the claim that these two files are covered holds. (VERIFIED for these two files only, not repo-wide.)
5. **PR body.** It is stale. See F2.

## Findings

| ID | Severity | Label | Where | Attack / problem | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| F1 | Low (non-material) | VERIFIED | closure plan :36 "under section 16"; alert plan :243 "section 16" | Both plans have their own "## 16. Evidence Manifest", and both use bare "section N" for their own sections (for example alert :49 "(section 15)"). A reader can resolve "section 16" to the Evidence Manifest, so the pointer can mislead. The meaning still holds, because the words "the owner's own interactive message" are written out in full. | closure :36: `...its own \`AGENTS.md\` section 12 authorization, which is the owner's own interactive message under \`AGENTS.md\` section 16)` ; alert :243: `...its own \`AGENTS.md\` section 12 authorization (the owner's own interactive message, \`AGENTS.md\` section 16)` |
| F2 | Low (non-material) | VERIFIED (body text); UNKNOWN (owner confirmation) | PR #641 body, "Authority" and "Independent review" | The body says the authority was an unconfirmed paste, no review round is run, and no cap exception is confirmed. The brief says the owner has since typed a confirmation and a cap exception. If so, the body is stale and the merge record would misstate the authority. | Replace the Authority bullet with the owner's typed message, quoted with its date, and replace "No independent Tier 2 or security review has been run on this head" with the review record paths for this head and their verdicts. |
| F3 | Low (non-material) | VERIFIED (no bump); UNKNOWN (whether one is required) | closure :9 and :30; alert :9 | Neither plan's revision or document control changes. Closure :30 says the OD table is "the agent's wording of what was approved" on 2026-10-10. OD-3 now carries 2026-10-15 wording the owner did not see then. Row 37 already flags the same pattern for unit-15. | Owner's call. Either accept as a wording-only edit (note it in the PR), or add to closure OD-3: ` (citation wording updated 2026-10-15, PR #641; meaning not widened)` and to the alert plan's revision cell: `; 2026-10-15 citation wording of the section 15 AD-2 row, PR #641` |
| F4 | Info (pre-existing) | ASSUMED | both edited lines | AD-2 (a controller outage of about 4 minutes) is likely a direct write with break-glass. Then §4 rules (2) and (5) apply as well: named commands, namespaces and kinds, the identity, an expiry of 24 hours or less, and a record. The lines cite only §12. That is not a widening, because §0 and §4 still govern. | None for this PR; record in AD-2 when it is written. |
| F5 | Info (pre-existing, outside EG3) | VERIFIED text | closure :37 (OD-4 (b)) | "the EG1 failure test is authorized when D1 merges" can be read as a merge event standing in for a §4 rule (2) message. It does not cite §4 or §12, so it is outside EG3, and it is not in row 37. | None for this PR; raise with the owner for the closure plan's next revision. |

## Commands (from the scratch clone)

- `git clone --no-checkout <origin> l2rev641`; `git fetch origin docs/ac1-eg3-two-section12-lines main`; `git checkout ae9b10a5...`
- `git diff --stat / --numstat origin/main...HEAD`; `git diff -U0` piped to a Python non-ASCII and control scan; CR counts with `grep -c $'\r'` on main and the head
- `git grep -nIiE -e '§ ?4\b' -e '§ ?12\b' -e '\bsec(tion)?\.? ?4\b' -e '\bsec(tion)?\.? ?12\b'` and `git grep -nIi 'CLAUDE\.md'` on both files; a Python 200-character wrapped sweep (CLAUDE.md|contract|sectio|sec|§ near 4 or 12) on both files; line reads of every hit
- `git grep` of `docs/evidence/agent-contract-ac-1/` for the two filenames with line numbers; reads of plan row 37 (line 1108) and the EG3 row (line 1022)
- The four allowed validators, before and after the mutation; `gh pr view 641 --json body,title,headRefOid,state,files,commits`

## Limitations

- The coverage check covers these two files only. It does not cover the repo-wide EG3 search.
- The owner's typed confirmation and cap exception are UNKNOWN to me.
- I did not check whether the plan standard requires a revision bump (F3).

## Failure proof

The mutation in check 3 shows that validators cannot fail this class of defect (VG-1). The text review above is the only control.
