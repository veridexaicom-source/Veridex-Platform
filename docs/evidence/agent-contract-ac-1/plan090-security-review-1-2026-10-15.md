# Security review 1: AGENT-CONTRACT-PLAN 0.9.0 (PR #637)

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial |
| Model | `claude-opus-5-5` (self-report; not authenticated) |
| Head reviewed | `d9c1e6bad2039e339a8fa8bdf0b43b39448b2581` (branch `docs/ac1-plan-0-9-0` fetched by name; `gh pr view 637` headRefOid matches) |
| Base | `origin/main` `febdb80118b5260dc3986ee93045f8c5b873e80e` (merge-base = base) |
| Target identity | Repository checkout only (own new scratch clone `scratchpad/sec1-clone`). No cluster, credential, secret, tenant data or break-glass use. |
| UTC window | 2026-10-15 11:08:27 to 11:12:33 (`date -u`), plus report writing |
| Independence | Author is the Builder `claude-sonnet-5-5`. Different model, fresh session, own clone. No contact with the parallel Tier 2 reviewer. Not the owner. |

## Verdict

**REQUEST CHANGES.** Two Medium findings (F-1, F-2). Nothing in the draft authorizes a residual or changes an Exit Gate result. Row 37 is clearly a proposal. Rows 28 and 36 match O59. Section 8 is byte-equal to `main` and the 8.1 hash is intact. But two section 16 changes together cut the `PARTIAL` rows that O59 item (5) says block closure from three to one. One of them (F-1) marks `PASS` on a file whose main claims are withdrawn. The other (F-2) proposes to retire a row that O59 item (3) told the plan to keep `PARTIAL`, and it does not say so.

## Per-check results

1. **Authority laundering.** Mostly clean (`VERIFIED`, word diff and O59 read).
   - Row 37: "proposed, **not authorized**"; Owner, Expiry and Closure cells all "Proposed: ... (the owner's choice)". Closure Readiness says "a proposal and is not authorized". OK.
   - #619 review: kept `PARTIAL`; the quote "I choose the path that closes Ac -1" is stated as not an approval. OK, but see F-2.
   - EG3: Result cell unchanged; conflict reported, not decided. OK (see I-1).
   - Row 28: "2026-11-12 (ledger row O59 replaced the value "none"; authorized by O59)" matches O59 item (1). Rows 1-35 otherwise unchanged (diff shows no other row-1-35 edit).
   - Row 36: Severity Medium, Owner, Expiry 2026-11-12, Closure `AGENT-CONTRACT-AC-2`, temporary control unchanged: match O59 item (2). Wording gaps in L-1.
   - Approver cell: O58 `48b9efd5` #631 and O59 `a48f7f2c` #632 are correct (`git log`).
2. **Weakening.** None found. v1.5 quotes in row 37 match `6f63cc5c:.claude/CLAUDE.md` (blob `777d4768`) lines 58 and 140 word for word. O18/O19 cite "CLAUDE.md Sec.12" (`VERIFIED`, ledger lines 238-239); the Governing Decisions proviso is the right control. Row 37's control leaves out the section 0 stop-and-report duty (L-4).
3. **Evidence honesty.** Model identities are labelled self-report. Problems: F-1, F-2, L-2, L-3.
4. **Section 8 / 8.1.** Section 8 byte-equal (`cmp`). 8.1 SHA-256 at HEAD and at `main` = `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`. Matches.
5. **Row 37 citations.** All real and live on `main` (`VERIFIED`, line reads): minio-network-policy-test-plan.md:57, veridex-derived...:98, veridex-messaging...:113 (break-glass, "emergency mutation (§4)"); unit-3 ...:217 (`.claude/CLAUDE.md` section 4); `docs/Engineering Documents/t1a-tenant-lifecycle-plan.md:374-375` (CLAUDE.md section 12; section 4); minio-operations.md:11-13 and 183; secret-register.yml:290-292; unit-15 lines 16 and 113 (`.claude/CLAUDE.md`/CLAUDE.md section 12); plan-and-phase-standard.md:704; cilium-coredns-ownership.md:25 (prohibition). No stated claim is false. Four paths are basenames only (I-2).
6. **Validators.** All four exit 0 at HEAD. Mutation in scratch: row 37 cells set to "authorized by O59" (3 "Proposed:" removed), #619 row `PARTIAL`->`PASS`, Status `DRAFT`->`APPROVED`: all four still exit 0. Restored; tree clean. VG-1 reconfirmed.
7. **Leaks / hidden characters.** Added lines: one non-ASCII character, U+2014 EM DASH, inside the v1.5 quote (it is in the source). No BOM, no CR, final LF. No secrets, tokens, emails, IPs or names; "secret" hits are file names.

## Findings

| ID | Severity | Material | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- | --- |
| F-1 | Medium | Yes | `VERIFIED` (eg3-notes reviews; eg3-evidence-notes-2 withdrawals; O59 item (5)) | Line 1150 Result and Limitations; line 1165 sentence "The EG3 notes row is `PASS` since..."; history (d) at line 363 | The row turns `PARTIAL`->`PASS` while the same cell says the "failure proof" and "none is missing from the list" claims are withdrawn and the central claim is `NOT CONFIRMED`. "PASS for what they claim" is false: they claimed what is now withdrawn. The two reviews also disagree (Tier 2: no uncorrected live reliance; security: NOT CONFIRMED). This removes one of the three `PARTIAL` rows that O59 item (5) quotes the owner as saying prevent closure. | Line 1150 Result: "`PARTIAL`". Limitations start: "reviewed on 2026-10-15 by the two records named; the counts and the 16-file judgement are confirmed, but the "failure proof" paragraph and the claim "none is missing from the list" are withdrawn by `eg3-evidence-notes-2-2026-10-15.md`, the security review found the claim that line 306 is the only live reliance `NOT CONFIRMED`, and the model check is `UNKNOWN` to a repository reader; the row stays `PARTIAL` as O59 item (5) records". Line 1165: "three rows are `PARTIAL` (the closure candidate; the earlier review record of the closure candidate; and the EG3 notes with the line 306 label correction, now reviewed but with withdrawn claims)". History (d): "re-rows the EG3 notes and correction file in section 16 (now reviewed; still `PARTIAL` because claims are withdrawn)". |
| F-2 | Medium | Yes | `VERIFIED` (O59 items (3), (4)) | Line 1152 added text; history (e) at line 363; line 1165 | The draft proposes to retire the #619 review as required evidence and "replaces it by the fresh independent review ... that ledger row O59 records". O59 item (3) records the owner's direction to keep that row `PARTIAL` and says the fresh review does not turn it to `PASS`; item (4) says the fresh review is Tier 2 only, not a security pass. The draft does not say it would reverse that direction, so an owner approving "0.9.0" could reverse it unknowingly. "that ledger row O59 records" also reads as O59 support. | Replace in line 1152: "revision 0.9.0 (DRAFT) proposes to supersede this review as required evidence (retained as a record, not relied on, independence not recorded as satisfied) and to rely instead on the fresh Tier 2 review `closure-candidate-tier2-review-opus-2026-10-14.md`, which is not a security-specialist pass and covers only part of EG3 (O59 item (4)). This would change the owner's direction recorded in O59 item (3) that this row stay `PARTIAL` and that the fresh review does not turn it to `PASS`; that change is the owner's decision. This row stays `PARTIAL` until the owner approves that change in the owner's own words, naming this row, and a binding ledger row records it; the owner's message "I choose the path that closes Ac -1" of 2026-10-15 (relayed, `UNKNOWN` to a repository reader) is not that approval". Add the same O59 item (3) sentence to history (e). |
| L-1 | Low | No | `VERIFIED` (O59 item (2)) | Line 1106 Risk cell | "on the terms in the cells of this row and no others" makes the plan cells, not O59, the source of the terms; a later cell edit could be read as carrying the authorization. Also drops "register that phase". | "Authorized by ledger row O59 (merged `a48f7f2c`) for this row only, on the terms stated in O59 item (2), which match this row as written at `8844ecb3`; a later change to these cells does not carry that authorization (O59 item (1)). O59 states that the authorization does not itself implement `AGENT-CONTRACT-AC-2`, register that phase or approve its future plan, and does not extend any expiry. Before O59 this row was proposed and unauthorized." |
| L-2 | Low | No | `VERIFIED` (`git diff origin/main...refs/pr636`; `gh pr view 636` OPEN; #635 body) | Line 1021 EG3 evidence cell; line 1153 Limitations; history (c) | The round-3 records `eg3n2-tier2-review-3` and `eg3n2-security-review-3` are not on `main`; they are in open PR #636. Line 1021 and history (c) cite them with no caveat; line 1153's "are added by #636" reads as done, and the row's `PASS` rests on round 3. "merged with the findings ... disclosed" is not accurate: #635's body names no round-3 finding; they are only in the #636 records. | Line 1021: after "`eg3n2-security-review-1`, `-2`, `-3`" add "(the two round-3 records are in open pull request #636 and not on `main`)". Line 1153: replace "which merged with the findings Z-1 to Z-4, R3-1 and R3-2 disclosed and unfixed" by "which merged with the findings Z-1 to Z-4, R3-1 and R3-2 unfixed; those findings are recorded only in the round-3 records" and "the round-3 review records are added by #636" by "the round-3 review records are in open pull request #636 and not on `main` at `febdb801`; until it merges this row's round-3 evidence is not in the repository". |
| L-3 | Low | No | `VERIFIED` (s1-pr633 Tier 2 verdict; `gh` timeline) | Line 1154 | "REQUEST CHANGES to the PR body only, adopted" states as fact a Builder claim no review checked. | "independent Tier 2 (REQUEST CHANGES to the PR body only; the Builder reports the body was changed to adopt it, which no review checked)" |
| L-4 | Low | No | `VERIFIED` (`AGENTS.md` section 0) | Line 1107 Temporary control | "`AGENTS.md` ranks above them" alone suggests a silent resolution. Section 0 requires stop-and-report for any conflict touching Sections 4 or 12. | "For documents that rank below `AGENTS.md`: `AGENTS.md` ranks above them, and an agent that meets one of these lines must stop and report the conflict before acting, because it touches Sections 4 or 12 (section 0);" (rest unchanged) |
| L-5 | Low | No | `VERIFIED` (O59 item (1)) | Line 1164 | The bullet omits O59's limits, so "authorized" can be read as accepting the rows' facts or as covering later edits. | Append: "Authorizing a row accepts its risk on its stated terms and does not adopt its factual statements as verified; a later change to the text, severity, temporary control, owner or expiry of rows 1 to 36, other than to match O59, does not carry the authorization (O59 item (1))." |
| I-1 | Info | No | `VERIFIED` | Line 1021 Result | A reader of the EG3 row sees `PASS` with no pointer to the conflict of evidence. | Append to the Result cell: "; a conflict of evidence about this result is reported in Closure Readiness (revision 0.9.0)". |
| I-2 | Info | No | `VERIFIED` (`git ls-files`) | Line 1107 | `t1a-tenant-lifecycle-plan.md`, `unit-15-sops-age-plan.md`, `minio-operations.md`, `secret-register.yml` are basenames. Each is unique, so no claim is false. | Use full paths: `docs/Engineering Documents/t1a-tenant-lifecycle-plan.md`, `docs/Engineering Documents/unit-15-sops-age-plan.md`, `docs/data-plane/minio-operations.md`, `docs/security/secret-register.yml`. |
| I-3 | Info | No | `VERIFIED` (scratch mutation) | Whole plan | VG-1 reconfirmed: authorizing row 37, `PASS` on the #619 row and `APPROVED` status all pass the four validators. Already section 15 row 36. | None; reviewers must keep checking by hand. |

## Commands

- `git clone --no-checkout <origin> sec1-clone`; `git fetch origin docs/ac1-plan-0-9-0`; `git checkout`; `git rev-parse HEAD origin/main`
- `git diff -U0 --word-diff=plain origin/main...HEAD`
- `sed -n 279p docs/evidence/gate-ledger.md` (O59); lines 238-239 (O18, O19)
- `git show 6f63cc5c...:.claude/CLAUDE.md` + grep (lines 58, 140)
- `git show <rev>:docs/agent-contract-consolidation-plan.md | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for HEAD and `origin/main`; `cmp` of section 8
- `python -I` scan of added lines for non-ASCII and control characters; BOM/CR check; grep for secret patterns
- `python -I scripts/lint-plan-template.py`; `scripts/lint-plan-integrity.py <plan>`; `scripts/check-agent-contract.py`; `scripts/check-build-phase-adapters.py --strict` (HEAD and mutated scratch copy; restored with `git checkout --`)
- `sed -n` line reads of every row 37 citation; `git ls-files`
- `git fetch origin refs/pull/636/head`; `git diff --name-status origin/main...refs/pr636`; `git rev-parse e84bbf60^{tree} febdb801^{tree}` (equal)
- `gh pr view 635/636/637/633` (read only)

## Limitations

- Model identities of every reviewer, including this one, are self-reports.
- The owner's messages of 2026-10-15 are not in the repository; I cannot see them.
- I did not re-derive the eg3-evidence-notes-2 citation table or its completeness.
- I did not check the wording-drift claims in row 37 (unit-15 D6 row vs 14.2) beyond confirming the lines exist.

## Failure proof

The 8.1 hash check would fail on any byte change to section 8.1 (HEAD and `main` give the same digest; a one-byte edit changes SHA-256). The mutation run shows the validators do not catch authority edits, so the checks above were done by hand.
