# AGENT-CONTRACT-AC-1 Closure Record

Append-only. Drafted by the Builder (claude-sonnet-5-5) 2026-10-14 from the closure candidate merged in PR #619 (`closure-record-candidate-2026-10-13.md`), and finalized 2026-10-16 by the commissioning session (`z-ai/glm-5.3` by harness self-report, not authenticated) with the closure-head run record, ledger rows O58 to O62, and the merge of PR #647. The verdict is the owner's. This record is effective on `main`; the residual authorizations it rests on are already in the ledger (O59, O60 — resolving the draft's B-1), and the closing row O62 is merged.

## The owner's decisions, verbatim and by reference

Repository owner, 2026-10-14, interactive session (the message is reproduced exactly, including its blanks and trailing comma):

> Merge #627.
>
> AC-1 residuals (plan section 15, 35 rows): I authorize all as written, with their stated owners and expiry dates,
>
> Review of the closure candidate (closure-candidate-review-1-2026-10-13.md) was done by: Clean Tree Validator  baseline reproduction. Treat its independence as established.
>
> I accept the AC-1 closure candidate as the basis for the closure record, and I issue the verdict PASS for AC-1 at required maturity Verified (static), with these limitations accepted: none. Close AC-1.

Completion decisions recorded in the ledger between the draft and this finalization, each quoting the owner's own typed message (see `docs/evidence/gate-ledger.md`): **O58** (approves 0.8.9; its EG3 statement is later superseded in part by O62), **O59** (authorizes section 15 rows 1-35 of revision 0.8.9 as written, plus row 36 `VG-1`; sets row 28's expiry to 2026-11-12; records the closure-candidate review facts), **O60** (approves 0.9.1, narrows the EG3 assertion to `PENDING`, authorizes row 37, keeps the #619 review superseded as required evidence), **O61** (approves revision 0.9.2 at approved commit `8a08e61d` and fixed the closure route), and **O62** (the closing row, merged as `0508ac3b` at 2026-10-16T17:38:40Z: sets the EG3 Result of revision 0.9.2 to `PASS` on the closure-head run record, and supersedes O58's EG3 statement in part, prospectively).

On "limitations accepted: none": the owner accepts no limitation as an exception or waiver. "Known limitations" below nevertheless states what this evidence does not prove, because the standard requires it (section 10); each item there is a fact about the evidence, not a waiver.

| Field | Value |
| --- | --- |
| Artifact and plan revision | `docs/agent-contract-consolidation-plan.md`, plan `AGENT-CONTRACT-PLAN`, phase `AGENT-CONTRACT-AC-1`. Gate evidence below was captured against revision 0.8.8 (`APPROVED`; merge `819634f6`, plan blob `4d61f39650c112687c33d67ce48420b4a06361ef`, section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`, approval O57); the closure is executed under revision 0.9.2 (`APPROVED` by O61 at `8a08e61d`), with its EG3 `PASS` set by the closing row O62. Standard `VERIDEX-PLAN-STANDARD` 3.0.0 |
| Tested repository revision | Gate evidence at `5d4e897d` (2026-10-14 re-runs) and at the approved commit `8a08e61d`; the closure-head run at run head `1c126637`; closure state `0508ac3b` (O62 merged). No image digests (governance text only) |
| Target identity | Repository checkout and GitHub Actions CI; no cluster or runtime target (N/A, plan sections 7.3 to 7.5) |
| Verification window | Retained evidence 2026-10-12 to 2026-10-16; fresh re-runs 2026-10-14 ending 10:10 UTC (draft) and 2026-10-16 (closure-head run, recorded in `eg3-closure-head-run-record-2026-10-16.md`) |
| Closure authority | Repository owner (accountable approver) |
| Reviewer independence | Tier 2 (Opus 5.5 and Fable 5.1 reviewers against the Sonnet 5.5 drafter) for the plan, D1 to D7 and plan-revision reviews, as listed in the plan's section 16. For `closure-candidate-review-1-2026-10-13.md` the owner states it was done by "Clean Tree Validator  baseline reproduction" and accepts its independence; that acceptance is the owner's decision, no model or session is named, and the Builder did not verify it. The closure-head run record's reviewer is `z-ai/glm-5.3` (self-report), not an AC-1 Builder, a different model from every AC-1 builder, with its interest disclosed inside the record |
| Prior closure/reopen record | None |

## Capability maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Single agent contract (`AGENTS.md` v2.0 plus D7 amendments, adapters, integrity check) | Yes | Yes | N/A | N/A | N/A | Yes (static) | `Verified` (static, plan section 7.6) | `Verified` (static) | EG1-EG6 below |

Declared, Reconciled and Running are not applicable: documentation and a CI check, with no GitOps resource or workload. Nothing here proves how agents behave under the contract.

## Exit Gate results

| EG | Method | Proof class | Result | Evidence |
| --- | --- | --- | --- | --- |
| EG1 | `AGENTS.md` at the D1 merge `b6aff91d` has numbered sections 0-16 and no placeholders; D1 base blob `f1002e1b` equals the blob in O49; adapter check and `tests/test_build_phase_adapters.py` pass; independent Tier 2 and security APPROVE | static | `PASS` | `d1-d3-build-record.md`, `d1-tier2-review-1/2`, `d1-security-review-1`, CI run `38224598548` |
| EG2 | `.claude/CLAUDE.md` is pointer, triggers and an 18-row redirect table (17 of 17 section redirects); adapter check passes; `veridex-gate` line fixed | static | `PASS` | `d1-d3-build-record.md`, `d1-tier2-review-2`, CI runs `38224598548`, `38385870938`, `38465425948` |
| EG3 | Under revision 0.9.2 as approved by O61: the narrowed assertion ("every live reliance on a weakened meaning is corrected by an edit, covered by the owner-approved exception of ledger row O55, or listed in section 15 row 37") was tested by the independent closure-head run recorded in `eg3-closure-head-run-record-2026-10-16.md` (clean checkout at run head `1c126637`; window diff from the approved commit empty; searches (i)(a) 228 hits and (i)(b) 172 hits plus the wrapped-line sweeps, every hit read and dispositioned; verdict THRESHOLD MET); the `PASS` came into force by the closing row O62, merged as `0508ac3b`, after the pre-merge tip diff and the post-merge first-parent diff (`8a08e61d` → `0508ac3b`, with the EG3 excludes) both printed nothing | static | `PASS` (set by O62; the only EG3 PASS in force; O58's earlier EG3 statement superseded in part, prospectively) | `eg3-closure-head-run-record-2026-10-16.md`, `gate-ledger.md` O55, O57-O62, PR #647 record (including the required-check exception sequence) |
| EG4 | O49 appended before D1 (D5 merge `696a785a` is an ancestor of D1 merge `b6aff91d`); cites plan commit, plan blob, section 8.1 SHA-256 and the `lf-wording.md` SHA-256; independent Tier 2 APPROVE | static | `PASS` | `gate-ledger.md` O49, `d5-tier2-review-1/2/3`, `lf-wording.md` |
| EG5 | `check-agent-contract.py` and its tests pass; merge-result CI run `38423518605` green; CI step, classifier filter and CODEOWNERS entries present; mutations M1-M6 and M9-M11 fail, M7 and M8 show the stated visibility, M12 is a recorded residual; five rounds of independent Tier 2 and security review | unit | `PASS` | `d6-eg5-ci-evidence-2026-10-13.md`, `d6-tier2-review-1..5`, `d6-security-review-1..5`, `d6-build-record-2026-10-13.md` |
| EG6 | `AGENTS.md` between D7 base `2e9e0036` and D7 merge `cc09f9f7` differs by exactly the six frozen hunks (LF-15 to LF-19); `lf-wording-5.md` SHA-256 `2868329f...` equals O50; independent Tier 2 and security APPROVE at `b27b8bb5`; owner marking of the 16 incident records recorded | static | `PASS` | `d7-build-record-2026-10-12.md`, `d7-incident-markings-2026-10-12.md`, `d7r-*-review-1..3`, `lf-wording-5.md`, `gate-ledger.md` O50-O51 |

Fresh local results at the tested revision `5d4e897d` (2026-10-14, 10:10 UTC): `check-build-phase-adapters.py --strict` PASS; `check-agent-contract.py` PASS; `pytest tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` 250 passed; plan template and integrity linters PASS on the plan.

Failure proof: the plan's mutations M1-M6 and M9-M11 each make `check-agent-contract.py` fail (EG5, with the retained D6 mutation log and the independent re-runs in `closure-candidate-review-1-2026-10-13.md`, `plan087-security-review-*` and `plan088-security-review-*`); in those reviews every Status, Result or approval forgery on the plan itself was accepted by the validators (the known gap S5, residual row 36 below).

## Evidence Manifest

The manifest is the plan's section 16 at the approved commit `819634f6` (0.8.8), together with the files under `docs/evidence/agent-contract-ac-1/` at the tested revisions and the ledger rows O49 to O62. That section showed two rows `PARTIAL`; this record resolves them without editing the approved plan:

| Row | Result at plan 0.8.8 | Result here | Basis |
| --- | --- | --- | --- |
| `closure-record-candidate-2026-10-13.md` | `PARTIAL` (a candidate, not an accepted record) | `PASS` | accepted by the owner as the basis for this record (message above) |
| `closure-candidate-review-1-2026-10-13.md` | `PARTIAL` (reviewer independence `UNKNOWN`) | `PASS` as the owner's acceptance | the owner accepts the reviewer's independence as a decision, not evidence the Builder verified; O59 keeps this row `PARTIAL` in later revisions, and O60 supersedes the #619 review as required closure evidence |

All other rows are as shown in section 16 of the plan at `819634f6`. At that commit, nine rows there carry a result of `FAIL` (six plain `FAIL` plus three "FAIL (iteration n)"), and five more read `REQUEST CHANGES`; each is closed by a later APPROVE on a later head, as the plan's rows state. The later manifests (0.9.0 to 0.9.2) added rows for the 0.9.x review records, the EG3 evidence notes and their reviews; O61 records that the 0.9.2 round-6 records are not on `main` and that the closing row does not depend on them. This record adds the row `eg3-closure-head-run-record-2026-10-16.md` (THRESHOLD MET, bound to run head `1c126637`, full outputs in the file).

## Rollback or forward-repair result

Exercised on 2026-10-13 in a scratch worktree of `9e9c46fa` (not pushed), in the order of plan section 14.2, and re-exercised by a reviewer the owner accepts as independent, whose re-run at head reproduced the results (`closure-candidate-review-1-2026-10-13.md`, section 3) — and independently by the 0.9.x review chain (`plan091-security-review-5` reproduced the rollback and the D4 re-run at its head, with A-2 noted): revert D6 is clean; revert D7 conflicts on the ledger and is resolved by keeping every row, leaving `AGENTS.md` byte-identical to the `b6aff91d` text; revert D1-D4 is clean and restores `.claude/CLAUDE.md` to the v1.5 blob `777d4768...`. Limits: a scratch exercise, not a pull request; not re-run at the closure state; a plain `git revert` of D7 conflicts on the ledger and the real procedure keeps all ledger rows and adds a superseding row (as O62 itself demonstrates for the EG3 route).

## Adversarial hardening and review

Independent reviews bound to exact SHAs, all in `docs/evidence/agent-contract-ac-1/`: plan reviews 1-9 and the `plan083` to `plan085` reviews; D1 (reviews 1, 2 and security), D5 (three rounds), D6 (five rounds of Tier 2 and security), D7 (first-round and three rebuild rounds); plan 0.8.7 (Tier 2 rounds 1 to 5, security rounds 1 to 4); plan 0.8.8 (three rounds each, the last APPROVE WITH NON-MATERIAL FINDINGS at `c12f9204` with "EG3 security confirmation: CONFIRMED"); plan 0.8.9 through 0.9.2 review rounds as recorded in the plan's section 16 at `8a08e61d`; `closure-candidate-review-1` and the Opus Tier 2 closure review (`closure-candidate-tier2-review-opus-2026-10-14.md`, APPROVE with findings A-1 to A-6 and B-1 to B-5); and the closure-head run record. Attacks run include scratch-copy mutations of the checker and the plan text, forged-row and look-alike attacks on the ledger checker, byte-level scans for hidden text (including the six backspace bytes found in the 0.9.1 threshold), and independent re-runs of the D4 report and the EG3 searches.

## Residual risks and authorization

The residual authorization rests on the ledger, not on any chat message: **O59** authorizes section 15 rows 1 to 35 of revision 0.8.9 as written (and row 36, `VG-1`), and sets row 28's expiry to 2026-11-12; **O60** authorizes row 37. This record changes no row, owner or date, and no authorization extends an expiry.

| # | Risk (first words) | Severity | Owner | Expiry | Closure phase |
| ---: | --- | --- | --- | --- | --- |
| 1 | `temporal-worker-service-plan.md:306` still cites `CLAUDE.md` section 12 (v1.5 meaning); exception approved by O55 | Low | Owner | when that plan is next materially revised, or 2026-11-12 | re-scaffold of the Temporal worker plan |
| 2 | Relaxed reply rules lower rigor on work that should have been high-risk | Medium | Owner | **review on 2026-10-26** | later evaluation |
| 3 | OD-3 makes emergency mutations operable | **Major** | Owner | SC-1 registered by 2026-11-12 | SC-1 |
| 4 | Signing key could be used by a process on the owner's workstation; no `required_signatures`; no append-only check; no second approver | Medium | Owner | 2026-11-12 | SC-1 |
| 5 | A later ledger row can outrank the contract text (Invariant 3) | Medium | Owner | 2026-11-12 | ledger governance review |
| 6 | OD-11 trusts a quoted owner message that an agent could write | Medium | Owner | 2026-11-12 | SC-1 (signed records) |
| 7 | Between the D1 merge and the D7 merge the text keeps finding F3 and gaps P1-P3 | Medium | Owner | **2026-10-26** | D7 (merged; closure phase stale) |
| 8 | Test mutations rest on the owner's chat message and an agent-written record | Medium | Owner | 2026-11-12 | SC-1 |
| 9 | Stop-on-discovery acts only after a secret value or tenant data has been displayed | Medium | Owner | 2026-11-12 | follow-up RBAC check and tooling review |
| 10 | A feature-branch push or pull request runs branch-defined workflows, and some use repository secrets while branch protection requires 0 reviews | Medium | Owner | 2026-11-12 | repository settings |
| 11 | OD-3 rule (2) hard-codes the break-glass kubeconfig and names namespaces and kinds | Low | Owner | 2026-11-12 | SC-1 |
| 12 | Outage recovery by an agent becomes owner-only until SC-1 | Medium | Owner | 2026-11-12 | SC-1 |
| 13 | D6 can be removed by deleting its CI step or test (M12) | Medium | Owner | 2026-11-12 | repository settings (owner admin) |
| 14 | Hidden-text wrappers other than HTML comments and closed column-0 fences | Low | Owner | 2026-11-12 | EG5 review |
| 15 | Citations of revised sections in files outside the audit's reach | Low | Platform Engineering | 2026-11-12 | D4 |
| 16 | Standard 3.0.0 changed passages this plan cites | Medium | Planner | 2026-11-12 | this plan |
| 17 | Overlap with multi-agent governance plan D1/D2 and AL-1 D3 | Medium | Owner | 2026-11-12 | this plan |
| 18 | Stale descriptions in `agent-entry-points.md:9` and `artifact-authority.md:5` | Low | Platform Engineering | 2026-12-12 | that plan |
| 19 | Review independence (Sonnet 5.5 drafting, Opus 5.5 / Fable 5.1 review) | Medium | Owner | 2026-11-12 (re-dated by O56) | this plan |
| 20 | Kilo, Cursor, Copilot loading behavior unverified | Low | Platform Engineering | 2026-12-12 | later adoption check |
| 21 | Single-account setup means CODEOWNER review may not be independent | Medium | Owner | 2026-11-12 | repository settings review |
| 22 | Branch protection requires 0 reviews and no code-owner review | **Major** | Owner | 2026-11-12 | repository settings (owner admin) |
| 23 | `docs/evidence/gate-ledger.md` has no CODEOWNERS entry — **stale**: D7 (`cc09f9f7`) added the entry; like rows 7 and 33, the closure phase is stale, not the risk | Low | Owner | 2026-11-12 | repository settings |
| 24 | The owner's own non-emergency break-glass write has no expiry or zero-drift duty | Low | Owner | 2026-11-12 | SC-1 |
| 25 | "A file that job runs" in OD-9 is undefined for indirect inputs | Low | Platform Engineering | 2026-11-12 | next OD-9 revision |
| 26 | The review records that make a ledger row binding are not code-owned; grandfathered O47's expiry was never confirmed | Low | Owner | 2026-11-12 | SC-1 |
| 27 | No CI check enforces that ledger rows are append-only | Medium | Owner | 2026-11-12 | D6 or SC-1 |
| 28 | The Closeout rule and OD-11 clause (c) rest on a quotation an agent writes | Medium | Owner | **2026-11-12** (set by O59; the plan cell reads "none" until the next plan revision) | SC-1 |
| 29 | A row could loosen OD-11 itself | Low | Owner | 2026-11-12 | later review |
| 30 | The open-risk cut-off works per file and per merged record | Low | Owner | 2026-11-12 | next rule (3) revision |
| 31 | "A later edit to a row's text ends its standing" also voids a row after a typo fix | Low | Owner | 2026-11-12 | next OD-11 revision |
| 32 | The "never replaces an authorization" sentence lists Sections 4, 8, 9, 12 and 16 only; `AGENTS.md` gives no path for the owner's marking of the 16 records | Low | Platform Engineering | 2026-11-12 | next revision |
| 33 | The cut-off is defined in words, not by SHA — **stale**: O50 pins the anchor commit | Low | Owner | 2026-11-12 | D7 merge (merged; closure phase stale) |
| 34 | The standard's line 704 cites `.claude/CLAUDE.md` Section 12 and resolves through the redirect | Low | Planner | 2026-12-12 | standard maintenance |
| 35 | Read-only identity may be able to read Secrets (`UNKNOWN`) | Medium | Platform Engineering | 2026-11-12 | follow-up check |
| 36 | `VG-1`: no validator reads plan Status, Result cells, approval text or ledger/evidence citations — every forged mutation passed in every review round | Medium | Owner | 2026-11-12 (authorized by O59) | AGENT-CONTRACT-AC-2 |
| 37 | The live, weaker v1.5 §12 and §4 citations listed by file and line (eleven §12 lines, the §4 break-glass and rollback lines, the governing-decision pointers, and the PR #633 leftover wording items) | Low | Owner | 2026-12-31 (authorized by O60) | SC-1 |

Points the owner should know, stated as facts about the rows as authorized: rows 3 and 22 are Major; rows 2 and 7 expire on 2026-10-26 and most of the others on 2026-11-12, so authorization lapses on those dates unless a ledger row re-dates or closes them; rows 7, 23 and 33 name closure phases that are already merged and are recorded stale by this record; row 28's expiry was "none" in the approved plan text and is 2026-11-12 by O59.

## Dispositions of the Opus closure-review findings (B-1 to B-5)

- **B-1 (material):** the draft rested the residual authorization and verdict on a chat message not yet in the ledger. Resolved: O59 and O60 record the residual authorizations; O62 is the closing row. This record now cites the ledger, and the "Residual risks and authorization" section states it.
- **B-2:** "Six rows there carry a result of `FAIL`" was wrong. Corrected above: nine rows read `FAIL` (six plain `FAIL` plus three "FAIL (iteration n)") and five more read `REQUEST CHANGES` at `819634f6`.
- **B-3:** residual row 23's basis was stale (D7 added the gate-ledger CODEOWNERS entry). Row 23 above now names it stale, like rows 7 and 33.
- **B-4:** row 28's undated expiry did not meet section 10. Resolved by O59, which sets it to 2026-11-12; row 28 above records both the plan cell and the ledger value.
- **B-5:** the rollback section called the closure-candidate reviewer "an independent reviewer". Corrected above: the owner accepts its independence as a decision; the reproducers are named.

## Known limitations

- Static proof only: nothing shows how agents behave under the contract.
- The owner quotations in O49 to O62 and in this record are the owner's text as relayed by the Builder sessions; nothing in the repository authenticates them. Model identities everywhere in this chain (including the run-record reviewer's) are self-reported.
- The closure-head run record's limitations apply here: the three 2026-10-15 reading answers were not applied (O61 does not quote them); the excluded paths (including the ledger rows O18/O19 that row 37 lists) were not searched, per the EG3 pathspec; the sweep's cross-line reading is the fail-safe variant.
- The 0.9.2 round-6 review records and the #644 review records were not on `main` at closure; O61 records that the closing row does not depend on them.
- EG3's live-citation residual (row 37) is authorized, not eliminated: the listed lines still carry the weaker wording until edited.
- CI results are retained run IDs and a live `gh` read of job conclusions, not a fresh observation of branch protection.
- Whether the retained Temporal volumes of incident record 16 still exist is `UNKNOWN` (not checked from the cluster).
- The rollback was exercised in a scratch copy only.
- The D4 report script cannot be re-run on the current `AGENTS.md`, because D7 changed the file after D4; it was re-run at the D1 merge.
- No validator checks plan Status, Result values or approval text (VG-1, residual row 36), so these records are held by review and convention, not by machine.
- The required-status-check exception used to merge the closing row (PR #647, 2026-10-16 17:38:36Z-17:38:42Z) is recorded with timestamps and the owner's authorization on PR #647; the provider-drift finding it bypassed is quoted evidence, disclosed there; the historical-marker mechanism extension is the first change merged after the closing row.
- The clock times of the owner's messages are as recorded by the sessions that wrote them.

## Verdict

`PASS` — all six mandatory Exit Gates pass at their required proof classes, EG3's `PASS` in force by the closing row O62 under the O61-approved route; the capability reaches its required maturity (`Verified`, static); rollback was exercised; the residual risks are explicit, owned, dated (row 28's expiry set by O59) and authorized by the ledger (O59, O60); the Evidence Manifest is bound to the tested revisions; this record states what the evidence does not prove; no regression is known. The verdict is the repository owner's, issued in the message quoted at the top of this record and completed by the ledger decisions O58 to O62.

Verdict issued (owner message): 2026-10-14 (draft basis); Verdict UTC: 2026-10-14T10:12Z (recorded by the Builder at the draft).
Closure effective: 2026-10-16T17:38:40Z (closing row O62 merged as `0508ac3b`; its condition verified — the post-merge diff from the approved commit `8a08e61d` printed nothing).
Approver: Repository owner.
