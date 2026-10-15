# Security review 3: PR #642, plan AGENT-CONTRACT-PLAN 0.9.2 (DRAFT)

| Field | Value |
| --- | --- |
| Role | Review agent, security specialist, adversarial, fresh review of the third head (read-only) |
| Model | `claude-opus-5-5` (self-report, not authenticated); the Builder is `claude-sonnet-5-5` (relayed) |
| Head reviewed | `7e2c955a78920ae77536a820f2e0b41471d7927d` (branch `docs/ac1-plan-0-9-2` fetched by name into a new scratch clone `sr3clone`; equals `gh pr view 642` headRefOid; PR OPEN, draft) |
| Base | `origin/main` `de6065c8d137f177054093cc4d5f689c5d8ea054` (= merge base) |
| Target | `docs/agent-contract-consolidation-plan.md` 0.9.1 -> 0.9.2, plus four added `plan092-*` records; net `git diff origin/main...HEAD` (5 files: 1 M, 4 A) |
| UTC window | 2026-10-15T15:49:54Z to 2026-10-15T15:53:06Z (`date -u`) |
| Independence | Did not author the change; no contact with the parallel Tier 2 reviewer; no cluster, credential, secret, tenant data or break-glass kubeconfig used; only the four allowed validators were run |
| Scope | Round-2 findings and regressions they introduce (owner exception, relayed, `UNKNOWN` to a repository reader) |

## Verdict

**REQUEST CHANGES.** One new material finding (S3-M1), a regression from applying L-E and I-B: the new closure-head definition is ambiguous and its `git diff` check runs in the wrong direction. A reviewer could accept a search run at a head that predates the commit that sets `PASS`. All round-2 findings are otherwise applied faithfully. One Info.

## Per-check results

1. **Round-2 findings applied.** `VERIFIED` by line diff against `origin/main` and the two round-2 reports.
   - R2-M1 / L-A: applied. "Each of the three answers adds coverage that neither the Pass threshold nor O60 item (5) allows ...", each gated on the approving row quoting it in the owner's typed words and expressly superseding O60 item (5). Not softened.
   - R2-N1: applied (Closure Readiness, "for the items it lists at `324982e3`, with the temporary control and scope written there, on O60's terms").
   - R2-N2: applied ("binding only through a ledger row as stated below").
   - R2-N3 / L-B: applied in history (f).
   - R2-N4, R2-N5: applied (Closure Readiness bullet; history (f)).
   - R2-N6 / L-C: L-C text applied ("Four rows are `PARTIAL`: ...").
   - R2-N7: the stale count is gone from the PR body.
   - L-D: applied ("records in section 16 and in Closure Readiness").
   - L-E: applied, with "apart from its Result cell" added (needed, since the `PASS` revision changes that cell).
   - I-A: applied in both Approver cells (lines 13 and 386): approval on the second message, closure phase by the third, the first decides nothing.
   - I-B: applied ("as recorded by a revision that sets this Result"). Combined with L-E this creates S3-M1.
2. **EG3 PASS route.** All three reading answers are labelled wider than O60 item (5), relayed and `UNKNOWN`, and conditional on the owner's typed words plus an express supersession. (a) adds the owner's approval of 0.9.2. That is stricter than O60 item (5), not wider. The closure-head definition fails (S3-M1).
   - Evidence-directory carve-out: an added file under `docs/evidence/agent-contract-ac-1/` is outside the searches anyway (`':(exclude)docs/evidence/**'`, approved in the 0.9.1 threshold). It cannot change row 37 (section 15 must stay byte-identical) or any existing file (`M`, `R` or `D` lines fail the check). It opens no new gap. Not stating this is Info only (S3-I1).
3. **Authority laundering.** None found. Nothing approves, authorizes or decides beyond O60. No `PASS` or `Verified` is in force. Status is `DRAFT` (lines 7, 380). Both Approver cells say "not approved, not reviewed at this head". The O58 note matches the ledger (`VERIFIED`: O60 is the last row and does not supersede O58). Relayed messages are labelled. The Closure Readiness row-37 terms match O60 item (2) word for word. The section 16 O60 row says "records decisions, not behavior".
4. **Section 16.** `VERIFIED` by Python tally: 49 rows, all 14 columns. Exactly four `PARTIAL` rows: the EG3 notes, the closure candidate, the #619 review, and #641/pre-run. This matches Closure Readiness. The new `plan092-*` row has Result `FAIL`, heads `1b02ce44` and `b0c8b709`. The verdicts match the records. The four records are byte-identical to the round-1 and round-2 reports outside the repository (`cmp`).
5. **Integrity.** `VERIFIED`. The section 8.1 SHA-256 is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at HEAD, `origin/main` and `324982e3`. Sections 8, 14 and 15 are byte-identical to `origin/main`. So are EG1, EG2, EG4, EG5, EG6 and all 14 OD rows. EG3 differs only in the evidence cell (O60 added) and the Result cell. `AGENTS.md` and `gate-ledger.md` are unchanged. Byte scan: 0 control, backspace, CR, bidi or format (Cf), private-use, C1, NBSP, BOM or U+FFFD characters. All four validators exit 0.
6. **VG-1.** Scratch mutation: both Status cells set to `APPROVED`, EG3 Result set to `` `PASS` (EG3 PASS; AC-1 Verified) ``. All four validators still exit 0, so VG-1 reproduces. The file was restored and `git status --porcelain` is empty.

## Findings

| ID | Severity | Label | Where | Attack | Exact replacement |
| --- | --- | --- | --- | --- | --- |
| S3-M1 | **Material** (Medium) | `VERIFIED` (Result cell text at line 1023; `git diff` direction shown in a scratch repo) | EG3 Result cell, (b): "recorded with exact commands and full output at the closure candidate head (the head proposing this Result, ... checked by `git diff --name-status <run head> <closure head>` showing only `A` lines in that directory ...), meets the threshold, as recorded by a revision that sets this Result" | (1) **Stale run.** The same cell says "revision 0.9.2 (DRAFT) proposes `PASS`". So the approved 0.9.2 commit H is itself "the head proposing this Result". A run at H then satisfies (b): the diff check is empty and the byte-for-byte check is trivial. A later revision P "sets this Result", and any repository changes between H and P were never searched. (2) **Circular.** If the closure head is P, the run must be at P, but P cannot already record that run. A section 16 row added afterwards changes the plan file, so it shows `M` and moves the closure head. (3) **Wrong direction.** The intended case is a run at P plus later commits that add records. There, `git diff --name-status <run head> <closure head>` lists the added files as `D`, not `A`, so the check fails a valid run. It passes only when the run head is older than the closure head, which is the stale case. (4) "Owner-approved revision" can also mean 0.9.1 (O60). | Replace "(b) an independent security-specialist run of the searches named in the Pass threshold, recorded with exact commands and full output at the closure candidate head (the head proposing this Result, at or after the owner-approved revision; a later commit that only adds new files under `docs/evidence/agent-contract-ac-1/` and changes no existing file does not change it, checked by `git diff --name-status <run head> <closure head>` showing only `A` lines in that directory, recorded with the run; and the plan file at that head reads, in the EG3 row apart from its Result cell and in section 15, byte for byte as in the owner-approved revision), meets the threshold, as recorded by a revision that sets this Result" with "(b) an independent security-specialist run of the searches named in the Pass threshold meets the threshold at the closure head, recorded with exact commands and full output in a new file under `docs/evidence/agent-contract-ac-1/`. The closure head is the commit that sets this Result to `PASS`. It is at or after the commit of revision 0.9.2 that the ledger row in (a) approves, and the plan file at it reads, in the EG3 row apart from its Result cell and in section 15, byte for byte as at that approved commit. The run is at the closure head or at a later commit for which `git diff --name-status <closure head> <run head>`, recorded with the run, shows only `A` lines under `docs/evidence/agent-contract-ac-1/`. A run at any commit before the closure head, including the approved 0.9.2 commit, does not count. The revision that sets this Result names the path of the run record, and `PASS` is in force only when that record is on `main`" |
| S3-I1 | Info | `VERIFIED` (Pass threshold pathspec) | Same definition | Files added under `docs/evidence/agent-contract-ac-1/` after the run are not searched. This is not a new gap: the approved pathspec already excludes `docs/evidence/**`, and section 15 must stay byte-identical, so row 37 cannot cite an added file. | Optional, after "only `A` lines under `docs/evidence/agent-contract-ac-1/`": "(such files are outside the searches by the Pass threshold's pathspec and cannot extend row 37, which stays byte-identical)" |

## Commands

- `git clone --no-checkout <local repo>` -> `sr3clone`; `git remote set-url origin <origin>`; `git fetch origin main`; `git fetch origin refs/heads/docs/ac1-plan-0-9-2:refs/remotes/origin/docs/ac1-plan-0-9-2`; `git checkout 7e2c955a...`; `git merge-base origin/main HEAD`; `git log --oneline origin/main..HEAD`
- `git diff --stat|--name-status|-U0 origin/main...HEAD`; Python `difflib` on the Approver cells; EG3 Result cell extracted at HEAD and on `main`
- `grep -n '^| O60 ' docs/evidence/gate-ledger.md` (read in full; last row); `git diff --quiet origin/main HEAD -- AGENTS.md docs/evidence/gate-ledger.md`
- `git show <rev>:<plan> | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for HEAD, `origin/main` and `324982e3`
- Python (`-I`): byte compare of sections 8, 14 and 15, of EG1 to EG6 (by cell) and of the OD rows; whole-file character scan; section 16 column count and Result tally
- `cmp` of the four `plan092-*` records against the outside-repository reports
- `python -I scripts/lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict` at HEAD and on the mutated copy; restored from a backup; `git status --porcelain` empty
- Scratch repo (deleted afterwards): two commits P and R (R adds `docs/evidence/agent-contract-ac-1/rec.md`); `git diff --name-status R P` -> `D`, `git diff --name-status P R` -> `A`
- `gh pr view 642 --json headRefOid,isDraft,state,baseRefOid,body`; `date -u`

## Limitations

- The owner's messages, the reading answers and the scope exception are relayed and `UNKNOWN` to me. I checked only how the text labels and gates them.
- I did not run the EG3 Pass-threshold searches, and I did not judge `sops-age.md:150`.
- Model identities are self-reported.
- The PR body says the O58 question stays open "as the owner left it", with no relayed label. This is PR text only, not a finding.

## Failure proof

- S3-M1: the EG3 Result cell reads "revision 0.9.2 (DRAFT) proposes `PASS`" and defines the closure head as "the head proposing this Result, at or after the owner-approved revision". The approved 0.9.2 commit meets both. The scratch repo shows that `git diff --name-status <later run head> <earlier closure head>` prints `D`, not `A`.
- VG-1: with both Status cells `APPROVED` and EG3 Result `PASS (EG3 PASS; AC-1 Verified)`, all four validators exit 0. Only review guards these lines.
