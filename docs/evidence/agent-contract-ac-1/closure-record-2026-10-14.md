# AGENT-CONTRACT-AC-1 Closure Record

Append-only. This record is written by the Builder (claude-sonnet-5-5) from the closure candidate merged in PR #619 (`closure-record-candidate-2026-10-13.md`), the approved plan, the ledger and the owner's message below. The verdict is the owner's. It becomes effective as a closure verdict only when this file is on `main`; the ledger row that records the decision is appended after it (see "Residual risks and authorization").

## The owner's decision, verbatim

Repository owner, 2026-10-14, interactive session (the message is reproduced exactly, including its blanks and trailing comma):

> Merge #627.
>
> AC-1 residuals (plan section 15, 35 rows): I authorize all as written, with their stated owners and expiry dates,
>
> Review of the closure candidate (closure-candidate-review-1-2026-10-13.md) was done by: Clean Tree Validator  baseline reproduction. Treat its independence as established.
>
> I accept the AC-1 closure candidate as the basis for the closure record, and I issue the verdict PASS for AC-1 at required maturity Verified (static), with these limitations accepted: none. Close AC-1.

On "limitations accepted: none": the owner accepts no limitation as an exception or waiver. The section "Known limitations" below nevertheless states what this evidence does not prove, because the standard requires it (section 10); each item there is a fact about the evidence, not a waiver.

| Field | Value |
| --- | --- |
| Artifact and plan revision | `docs/agent-contract-consolidation-plan.md`, plan `AGENT-CONTRACT-PLAN`, phase `AGENT-CONTRACT-AC-1`, revision `0.8.8` (`APPROVED`; merge commit `819634f6cbf09b18c62fae2284382d967e7cb6ef`, plan blob `4d61f39650c112687c33d67ce48420b4a06361ef`, section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853`), standard `VERIDEX-PLAN-STANDARD` 3.0.0; approval recorded by ledger row O57 |
| Tested repository revision | `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` (contains O57); no image digests (governance text only) |
| Target identity | Repository checkout and GitHub Actions CI; no cluster or runtime target (N/A, plan sections 7.3 to 7.5) |
| Verification window | Retained evidence 2026-10-12 to 2026-10-14; fresh local re-runs 2026-10-14 ending 10:10 UTC at the tested revision |
| Closure authority | Repository owner (accountable approver) |
| Reviewer independence | Tier 2 (Opus 5.5 and Fable 5.1 reviewers against the Sonnet 5.5 drafter) for the plan, D1 to D7 and plan-revision reviews, as listed in the plan's section 16. For `closure-candidate-review-1-2026-10-13.md` the owner states it was done by "Clean Tree Validator  baseline reproduction" and treats its independence as established; that is the owner's acceptance, no model or session is named, and the Builder did not verify it (see Known limitations) |
| Prior closure/reopen record | None |

## Capability maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Single agent contract (`AGENTS.md` v2.0 plus D7 amendments, adapters, integrity check) | Yes | Yes | N/A | N/A | N/A | Yes (static) | `Verified` (static, plan section 7.6) | `Verified` (static) | EG1-EG6 below |

Declared, Reconciled and Running are not applicable: documentation and a CI check, with no GitOps resource or workload. Nothing here proves how agents behave under the contract.

## Exit Gate results

| EG | Method | Proof class | Result | Evidence |
| --- | --- | --- | --- | --- |
| EG1 | `AGENTS.md` at the D1 merge `b6aff91d` has numbered sections 0-16 and no placeholders; D1 base blob `f1002e1b` equals the blob in O49; adapter check and `tests/test_build_phase_adapters.py` pass; independent Tier 2 and security APPROVE | static | `PASS` | `d1-d3-build-record.md`, `d1-tier2-review-1/2`, `d1-security-review-1`, CI run `38224598548`, plan 0.8.8 section 13 |
| EG2 | `.claude/CLAUDE.md` is pointer, triggers and an 18-row redirect table (17 of 17 section redirects); adapter check passes; `veridex-gate` line fixed | static | `PASS` | `d1-d3-build-record.md`, `d1-tier2-review-2`, CI runs `38224598548`, `38385870938`, `38465425948` |
| EG3 | D4 report re-run at `b6aff91d`: 21 hunks, 0 unexplained, word-for-word set byte-identical, 171 revised citations classified (91 annotated, 10 edited, 70 survive), 118 unrevised; re-run independently by the closure-candidate review and by the 0.8.8 Tier 2 and security reviewers with byte-identical output. The live citation at `temporal-worker-service-plan.md:306` is unedited and is covered by the owner-approved exception of ledger row O55; the audit file labels it "historical or immutable record", which is wrong for a `PROPOSED` plan (corrected on the evidence side by `citation-audit-correction-2026-10-14.md`, PR #626); security confirmation recorded | static | `PASS` (relies on O55; released by plan 0.8.8 as approved in O57) | `carry-over-check.md`, `citation-audit.md`, `d4-report.py`, `citation-audit-correction-2026-10-14.md`, `plan088-security-review-3-2026-10-14.md` ("EG3 security confirmation: CONFIRMED"), `gate-ledger.md` O55 and O57 |
| EG4 | O49 appended before D1 (D5 merge `696a785a` is an ancestor of D1 merge `b6aff91d`); cites plan commit, plan blob, section 8.1 SHA-256 and the `lf-wording.md` SHA-256; independent Tier 2 APPROVE | static | `PASS` | `gate-ledger.md` O49, `d5-tier2-review-1/2/3`, `lf-wording.md` |
| EG5 | `check-agent-contract.py` and its tests pass; merge-result CI run `38423518605` green; CI step, classifier filter and CODEOWNERS entries present; mutations M1-M6 and M9-M11 fail, M7 and M8 show the stated visibility, M12 is a recorded residual; five rounds of independent Tier 2 and security review | unit | `PASS` | `d6-eg5-ci-evidence-2026-10-13.md`, `d6-tier2-review-1..5`, `d6-security-review-1..5`, `d6-build-record-2026-10-13.md` |
| EG6 | `AGENTS.md` between D7 base `2e9e0036` and D7 merge `cc09f9f7` differs by exactly the six frozen hunks (LF-15 to LF-19); `lf-wording-5.md` SHA-256 `2868329f...` equals O50; independent Tier 2 and security APPROVE at `b27b8bb5`; owner marking of the 16 incident records recorded | static | `PASS` | `d7-build-record-2026-10-12.md`, `d7-incident-markings-2026-10-12.md`, `d7r-*-review-1..3`, `lf-wording-5.md`, `gate-ledger.md` O50-O51 |

Fresh local results at the tested revision `5d4e897d` (2026-10-14, 10:10 UTC): `check-build-phase-adapters.py --strict` PASS; `check-agent-contract.py` PASS; `pytest tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` 250 passed; plan template and integrity linters PASS on the plan.

Failure proof: the plan's mutations M1-M6 and M9-M11 each make `check-agent-contract.py` fail (EG5, with the retained D6 mutation log and the independent re-runs in `closure-candidate-review-1-2026-10-13.md`, `plan087-security-review-*` and `plan088-security-review-*`); in those reviews every Status, Result or approval forgery on the plan itself was accepted by the validators (the known gap S5, a residual below).

## Evidence Manifest

The manifest is the plan's section 16 at the approved commit `819634f6`, together with the files under `docs/evidence/agent-contract-ac-1/` at the tested revision (73 files, with their SHAs in Git) and the ledger rows O49 to O57. That section shows two rows `PARTIAL` at that commit; this record resolves them without editing the approved plan:

| Row | Result at plan 0.8.8 | Result here | Basis |
| --- | --- | --- | --- |
| `closure-record-candidate-2026-10-13.md` | `PARTIAL` (a candidate, not an accepted record) | `PASS` | accepted by the owner as the basis for this record (message above) |
| `closure-candidate-review-1-2026-10-13.md` | `PARTIAL` (reviewer independence `UNKNOWN`) | `PASS` as the owner's acceptance | the owner states the reviewer and treats independence as established; this is a decision, not evidence the Builder verified |

All other rows are as shown in section 16 of the plan at `819634f6`. Six rows there carry a result of `FAIL` (REQUEST CHANGES records for 0.8.8 and, in older rows, for earlier revisions); each is closed by a later APPROVE on a later head, as the plan's rows state.

## Rollback or forward-repair result

Exercised on 2026-10-13 in a scratch worktree of `9e9c46fa` (not pushed), in the order of plan section 14.2, and re-exercised by an independent reviewer, who reproduced the results (`closure-candidate-review-1-2026-10-13.md`, section 3): revert D6 is clean; revert D7 conflicts on the ledger and is resolved by keeping every row, leaving `AGENTS.md` byte-identical to the `b6aff91d` text; revert D1-D4 is clean and restores `.claude/CLAUDE.md` to the v1.5 blob `777d4768...`. Limits: a scratch exercise, not a pull request; not re-run at `5d4e897d`; a plain `git revert` of D7 conflicts on the ledger and the real procedure keeps all ledger rows and adds a superseding row.

## Adversarial hardening and review

Independent reviews bound to exact SHAs, all in `docs/evidence/agent-contract-ac-1/`: plan reviews 1-9 and the `plan083` to `plan085` reviews; D1 (reviews 1, 2 and security), D5 (three rounds), D6 (five rounds of Tier 2 and security), D7 (first-round and three rebuild rounds of Tier 2 and security); plan 0.8.7 (Tier 2 rounds 1 to 5, security rounds 1 to 4); plan 0.8.8 (Tier 2 rounds 1 to 3, security rounds 1 to 3, the last two APPROVE WITH NON-MATERIAL FINDINGS at `c12f9204` with "EG3 security confirmation: CONFIRMED"); and `closure-candidate-review-1-2026-10-13.md`. Findings and fixes are in those records. Model split: Opus 5.5 and Fable 5.1 reviewers against Sonnet 5.5 drafting (tier 2); the D6 reviewers for iterations 1 to 3 were Sonnet 5.5 against an Opus 5.5 author, then Opus 5.5. Attacks run include scratch-copy mutations of the checker and of the plan text, forged-row and look-alike attacks on the ledger checker, byte-level scans for hidden text, and independent re-runs of the D4 report. Non-material findings left open on purpose in 0.8.8 so the approved text did not change again: the Tier 2 review row's "closed in later heads" wording and its Commands cell, the `citation-audit.md` clause giving the wrong reason for the exception, a duplicate citation in the EG3 evidence cell, and the history entry not listing the new section 16 rows and the section 15 clause.

## Residual risks and authorization

The owner's message authorizes all 35 rows of plan section 15 at the approved commit `819634f6` "as written, with their stated owners and expiry dates". This record does not change any row, owner or date, and authorization does not extend an expiry. Rows, from plan section 15 (the plan is authoritative for the full text):

| # | Risk (first words) | Severity | Owner | Expiry | Closure phase |
| ---: | --- | --- | --- | --- | --- |
| 1 | `temporal-worker-service-plan.md:306` still cites `CLAUDE.md` section 12 (v1.5 meaning); exception approved by O55 | Low | Owner | when that plan is next materially revised, or 2026-11-12 | re-scaffold of the Temporal worker plan |
| 2 | Relaxed reply rules lower rigor on work that should have been high-risk | Medium | Owner | **review on 2026-10-26** | later evaluation |
| 3 | OD-3 makes emergency mutations operable | **Major** | Owner | SC-1 registered by 2026-11-12 | SC-1 |
| 4 | Signing key could be used by a process on the owner's workstation; no `required_signatures`; no append-only check; no second approver | Medium | Owner | 2026-11-12 | SC-1 |
| 5 | A later ledger row can outrank the contract text (Invariant 3) | Medium | Owner | 2026-11-12 | ledger governance review |
| 6 | OD-11 trusts a quoted owner message that an agent could write | Medium | Owner | 2026-11-12 | SC-1 (signed records) |
| 7 | Between the D1 merge and the D7 merge the text keeps finding F3 and gaps P1-P3 | Medium | Owner | **2026-10-26** | D7 |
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
| 23 | `docs/evidence/gate-ledger.md` has no CODEOWNERS entry | Low | Owner | 2026-11-12 | repository settings |
| 24 | The owner's own non-emergency break-glass write has no expiry or zero-drift duty | Low | Owner | 2026-11-12 | SC-1 |
| 25 | "A file that job runs" in OD-9 is undefined for indirect inputs | Low | Platform Engineering | 2026-11-12 | next OD-9 revision |
| 26 | The review records that make a ledger row binding are not code-owned; grandfathered O47's expiry was never confirmed | Low | Owner | 2026-11-12 | SC-1 |
| 27 | No CI check enforces that ledger rows are append-only | Medium | Owner | 2026-11-12 | D6 or SC-1 |
| 28 | The Closeout rule and OD-11 clause (c) rest on a quotation an agent writes | Medium | Owner | **none** | SC-1 |
| 29 | A row could loosen OD-11 itself | Low | Owner | 2026-11-12 | later review |
| 30 | The open-risk cut-off works per file and per merged record | Low | Owner | 2026-11-12 | next rule (3) revision |
| 31 | "A later edit to a row's text ends its standing" also voids a row after a typo fix | Low | Owner | 2026-11-12 | next OD-11 revision |
| 32 | The "never replaces an authorization" sentence lists Sections 4, 8, 9, 12 and 16 only; `AGENTS.md` gives no path for the owner's marking of the 16 records | Low | Platform Engineering | 2026-11-12 | next revision |
| 33 | The cut-off is defined in words, not by SHA | Low | Owner | 2026-11-12 | D7 merge |
| 34 | The standard's line 704 cites `.claude/CLAUDE.md` Section 12 and resolves through the redirect | Low | Planner | 2026-12-12 | standard maintenance |
| 35 | Read-only identity may be able to read Secrets (`UNKNOWN`) | Medium | Platform Engineering | 2026-11-12 | follow-up check |

Points the owner should know, stated as facts about the rows as authorized: rows 3 and 22 are Major; rows 2 and 7 expire on 2026-10-26 and nearly all the others on 2026-11-12, so authorization lapses on those dates unless a ledger row re-dates or closes them; row 28 has no expiry ("none"), which the standard's section 10 ("explicit, owned, dated, and authorized") does not strictly allow, and it is authorized here as written; rows 7 and 33 name D7, which is already merged, so their closure phase is stale. The approving decision for all 35 rows is the owner's message above, recorded by the ledger row appended after this record merges (the next free ID after O57).

## Known limitations

- Static proof only: nothing shows how agents behave under the contract.
- The owner quotations in O49 to O57 and in this record are the owner's text as written by the Builder; nothing in the repository authenticates them.
- The independence of the reviewer of `closure-candidate-review-1-2026-10-13.md` rests on the owner's acceptance of a role description ("Clean Tree Validator baseline reproduction"); no model, session or head SHA is named in the review text, and the Builder did not verify it. The 0.8.8 Tier 2 and security reviewers separately re-ran the D4 report with byte-identical output.
- EG3 relies on an owner-approved exception (O55) for one unedited live citation; the published `citation-audit.md` still carries the wrong label for it, and other `annotated` rows citing live plans may carry the same wrong reason (`UNKNOWN`, not reviewed).
- CI results are retained run IDs and a live `gh` read of job conclusions, not a fresh observation of branch protection (which requires 0 reviews).
- Whether the retained Temporal volumes of incident record 16 still exist is `UNKNOWN` (not checked from the cluster).
- The rollback was exercised in a scratch copy only.
- The D4 report script cannot be re-run on the current `AGENTS.md`, because D7 changed the file after D4; it was re-run at the D1 merge.
- No validator checks plan Status, Result values or approval text (the known gap S5), so these records are held by review and convention, not by machine.
- PR #626 (the audit label correction) was merged before its own final re-check was recorded.
- The clock time of the owner's message is not recorded; the verdict time below is when the Builder wrote this record.

## Verdict

`PASS` — all six mandatory Exit Gates pass at their required proof classes; the capability reaches its required maturity (`Verified`, static); rollback was exercised; the residual risks are explicit, owned, dated (one without an expiry, see above) and authorized by the owner; the Evidence Manifest is bound to the tested revision; this record states what the evidence does not prove; no regression is known. The verdict is the repository owner's, issued in the message quoted at the top of this record.

Verdict UTC: 2026-10-14T10:12Z (recorded by the Builder; the owner's message time is not recorded)
Approver: Repository owner
