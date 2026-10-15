# AC-1 EG3 evidence notes and line-306 correction: security review 1 (2026-10-15)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (adversarial, read-only) |
| Model | `claude-opus-5-5` (self-report; not checked against a harness transcript) |
| Independence | Different model from the Builder `claude-sonnet-5-5`; spawned as a subagent of another session; not the owner; no coordination with the parallel Tier 2 reviewer |
| Reviewed commit | `a48f7f2c91b592b0177f44e382508742c8ee5724` (`origin/main`); audit base `696a785a26c17b9ef6fdd6e40306165ee9dfc2e4`; v1.5 text at `6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba` |
| Targets | `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2026-10-14.md` (blob `031bb81e`, PR #629, `314a4f68`); `docs/evidence/agent-contract-ac-1/citation-audit-correction-2026-10-14.md` (blob `a78a1361`, PR #626, `f0152477`). Neither file changed after its merge. |
| UTC window | 2026-10-15 07:38:14 to 07:44:21 (`date -u`), plus report writing |
| Workspace | own scratch clone in a new scratchpad directory; no cluster, credential, secret, tenant data or break-glass use; no push, PR or merge |
| Proof class | `static` |

## Verdicts

- `eg3-evidence-notes-2026-10-14.md`: **APPROVE WITH NON-MATERIAL FINDINGS**. Its counts and its 16-file judgement are correct. Its limits are stated honestly.
- `citation-audit-correction-2026-10-14.md`: **APPROVE WITH NON-MATERIAL FINDINGS**. Arithmetic and citations are correct. The new label "meaning survives" does not fit O55's premise (S-4).

**No live reliance on a weakened meaning other than the O55 exception: NOT CONFIRMED.**

The two files are accurate within their stated scope, which is the `annotated` rows. Other live citations still rely on the weaker v1.5 meaning:
- in `meaning survives` rows, outside the notes' scope (S-1, S-2);
- in binding ledger rows among the 48 evidence files (S-3).

Each one is held back by `AGENTS.md`, which ranks above those documents, is always loaded, and has the §0 stop rule. Each also falls under the redirect table's "do not rely on the v1.5 meaning for new work", §16, and the ledger rule that "a row never replaces an authorization". I found no route by which an agent that follows `AGENTS.md` could authorize itself. Even so, the statement "line 306 is the only live reliance" is false across the repository.

## What v1.5 actually said (`VERIFIED`, `git show 6f63cc5c:.claude/CLAUDE.md`)

- §12, line 140: "explicit authorization from the user". There is no rule that the owner must type the message.
- §4, line 58: emergency mutations are "approved by [named role/on-call process — fill in for this repo]". The authorizer is never named, and an agent is not barred from performing one.
- §8 says less than v2.0 does. v2.0 adds the owner-authorized test-mutation carve-out, so v1.5 is the stricter text and v1.5 reliance on §8 is not a weakening. The audit's "unrevised" label for §8 is inexact (S-6).
- §1 v1.5 covers "every factual claim", which is stricter than v2.0's "material" claims. §11 differs only by additions.

## Files and lines examined

All 91 `annotated` rows were read at the base commit. For each file, current `main` was checked for edits since the base. Only files touched by D1-D4 changed, and none of them is an `annotated` file.

| File:line (§) | Classification | Note |
| --- | --- | --- |
| `docs/Engineering Documents/temporal-worker-service-plan.md:306` (12) | **Live** (PROPOSED plan) | The O55 exception. Low is a fair rating (see below). |
| `docs/Engineering Documents/unit-3-argocd-controller-recovery-drill-plan.md:7` (12) | Historical | Quotes a 2026-10-09 authorization that expired on 2026-10-10. |
| `docs/agent-contract-consolidation-plan.md:91, 229, 630, 863` (12) | Descriptive | Describes v1.5 as its subject. |
| `docs/Engineering Documents/archive/sequential-service-build-plan.md:282` (0) | Historical | Archived plan. |
| 13 × `docs/security/incidents/2026-09-2*.md:4/5` (4) | Historical | Records of past break-glass use. No forward-looking step. |
| `docs/evidence/gate-ledger.md:238` O18 (12) | **Live, binding ledger row** | "each needing its own authorization under CLAUDE.md Sec.12" for Wave 6 enforcement. Some Wave 6 promotions are still open (`docs/architecture/wave5-wave6-resolution.md:95-99`). The row does not say "owner". See S-3. |
| `gate-ledger.md:239` O19 (12) | **Live, binding** | "authorized separately (CLAUDE.md Sec.12)". See S-3. |
| `gate-ledger.md:242` O22 (12) | Live in form, spent in fact | TA-1 to TA-4 are all built (`temporal-client-auth-plan.md` status `COMPLETE`). |
| `gate-ledger.md:255` O35, `:256` O36 (12) | Live, not weaker | Both say "the owner's explicit confirmation" plus the §12 package. |
| `gate-ledger.md:258` O38 (4, 12) | Historical | An after-the-fact acceptance. It already names the owner. |
| `docs/evidence/gap-closure/tls-public/stage-d/procedure.md:43, 65` (1, 4) | Historical | The procedure is a draft, but Stage D was Verified on 2026-09-19 (`build-status.md:27`). |
| `docs/evidence/gates/gate-13/build-status.md:105` (12) | Historical | Gate 13 is closed. |
| `docs/evidence/gates/gate-24/closure-2026-09-27-reclose.md:459` (12) | Historical | Describes the runbook edit. That runbook line was itself `edited` in D4. |
| `docs/evidence/temporal-auth/ta3-build-plan-2026-10-04.md:4, 168` (12, 11) | Historical, not weaker | Says "owner's authorization". TA-3 is complete. |
| `docs/evidence/temporal-auth/tm12-plan-2026-10-05.md:97` (14) | Historical | TM-12 is verified. |
| `docs/evidence/unit-15/d8-review-brief.md:68` (1) | Live, not weaker | v1.5 §1 is stricter. |
| `docs/evidence/gates/gate-00…gate-33/closure.md` and `verifier-package.md`, `verifier-tier-acceptance`, `g13-authorization.md` (11, 12, 4, 5, 10) | Historical | High-risk classification of closed gates. |
| `docs/evidence/auth-service/*`, `unit-3/drill-summary`, `unit-52/d13-live`, `unit-54/plan-review`, `unit-66/*`, `veridex-messaging/*drill*`, `verification-registry-vr1/*`, `plan-standard-2-1-0/*`, `sequential-build/units-3-12-closure`, `gap-closure/alert-fabric-d25/*`, `gap-closure/monitoring-durability/*` (0, 1, 10, 11, 12, 14) | Historical | Status headings, label notes and past authorizations. |
| **Outside the annotated set (spot check of `meaning survives` rows for §4 and §12):** | | |
| `docs/security/secret-register.yml:292` (4) | **Live, weaker** | "each use recorded per .claude/CLAUDE.md §4" for the break-glass kubeconfig. Same content as `kubectl-access.md:90`, which plan §8.8 item 3 named as a live reliance and D4 edited. See S-1. |
| `docs/data-plane/minio-operations.md:11` (4) | **Live, weaker** | "emergency mutations must be authorized". Line 182 of the same file was edited to say the owner performs it. See S-1. |
| `docs/Engineering Documents/unit-15-sops-age-plan.md:105` (4) | **Live, weaker** (PROPOSED plan) | "re-apply the Secrets directly as an authorized emergency mutation". v2.0: an agent performs none. Line 297 of the same plan was edited. See S-1. |
| `temporal-worker-service-plan.md:12`, `temporal-nats-worker-scope.md:4`, `unit-3-argocd-control-plane-closure-plan.md:20`, `unit-11-node-identity-plan.md:23`, `unit-53-54-outbox-relay-plan.md:802`, `docs/architecture/wave5-wave6-resolution.md:73`, `docs/architecture/oidc-sso.md:253`, `docs/security/p1-scheduled-drift-check.md:99`, `docs/data-plane/{temporal-internode-mtls,veridex-derived-…,veridex-messaging-…}-enforcement.md` (12) | Live, same shape as line 306 | Each says "needs authorization under CLAUDE.md §12" without naming the owner. Line 12 of the Temporal plan has the same wording as line 306. See S-2. |
| `minio-network-policy-test-plan.md:5`, `t1a…:374`, `unit-15…:113`, `unit-52…:810`, `unit-3-…-drill-plan.md:21` (12) | Live, not weaker | These already name the owner. |
| Adapters and skills (`.kilo`, `.kilocode`, `.codex`, `agent-skills`, `.claude/commands`, `.claude/skills`) at HEAD | Not weaker | Only `veridex-gate/SKILL.md:230/283/464` cite sections (§12 triggers, §5, §1), and line 11 names `AGENTS.md` as governing. No citation added after the D1 merge relies on v1.5. |

## Line 306: can an agent authorize itself? Is Low fair?

The answer is no, and Low is fair.

- The plan is `PROPOSED` and ranks 6 in §0. `AGENTS.md` ranks 5, and its §12 and §16 apply directly whatever the plan says.
- Line 306 adds a requirement and grants nothing.
- The redirect row for §12 says "Meaning revised in v2.0". The table header says "do not rely on the v1.5 meaning for new work".
- O55's temporary control requires the owner's own message under §16.

One gap remains. Line 12 of the same plan has the same wording, is labelled `meaning survives`, and is covered by no exception (S-2).

## Findings

| ID | Severity | Label | Where | Attack | Recommended fix |
| --- | --- | --- | --- | --- | --- |
| S-1 | Medium (gap in the EG3 basis; exploitability Low) | `VERIFIED` | `docs/security/secret-register.yml:292`; `docs/data-plane/minio-operations.md:11`; `docs/Engineering Documents/unit-15-sops-age-plan.md:105` (audit rows `meaning survives`) | I compared these lines with the lines D4 edited under §8.8 item 3. `kubectl-access.md:90` ("Record each use per `.claude/CLAUDE.md` §4") and `minio-operations.md:182` were edited because they rely on v1.5 §4. These three lines rely on v1.5 §4 in the same way (break-glass record, emergency-mutation authorizer) and were left alone. A reader who follows the secret register or the unit-15 rollback step lands on v1.5 §4, which has no owner-only performer and no named-scope message. | Outside the two reviewed files. In a reviewed revision, re-class these as live reliances, then edit them to `AGENTS.md` §4 (rule (1), (2) or (5)) or list them as owner-approved exceptions. Until then, do not describe line 306 as the only live reliance. |
| S-2 | Low | `VERIFIED` | `meaning survives` §12 rows listed above, including `temporal-worker-service-plan.md:12` | A pre-merge "authorization under CLAUDE.md §12" with no owner named resolves to v1.5 "from the user" through the redirect table's date rule, whatever the audit's label says. Line 12 and line 306 of the same plan have the same wording but get different treatment. | Either cover them with the same reasoning as O55 or edit them when each plan is next revised. Note the inconsistency in the plan's §15 row. |
| S-3 | Low | `VERIFIED` (text); `ASSUMED` (which Wave 6 promotions are still open) | `docs/evidence/gate-ledger.md` O18 (line 238) and O19 (line 239); O22 is spent | These rows bind and rank above `AGENTS.md` in §0. Their requirement of "authorization under CLAUDE.md Sec.12" names no owner. The attempt to use them for self-authorization fails: the Governing Decisions rule says "A row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require from the owner in the current session", and these rows add a requirement and take nothing away. This settles the notes' `UNKNOWN` about the 48 files: there are live forward-looking citations, and they do not weaken anything. | No edit (the ledger is append-only). If the owner wants it, append a row that clarifies O18 and O19 to mean the v2.0 owner message. Otherwise record this conclusion in the next plan revision. |
| S-4 | Low (non-material) | `VERIFIED` | Correction file, "Class as corrected: `meaning survives`" and its quotation of plan 0.8.8 ("the `annotated` label points a reader to the weaker v1.5 meaning") | Which version a reader resolves to is set by the redirect table's date rule, not by the audit's class label. Re-labelling therefore changes nothing for the reader. "Meaning survives" also contradicts the premise of O55 and §15 that the line relies on a weaker meaning. The file does say that O55 controls and that it narrows nothing. | In the next plan revision, say that the re-label is only about vocabulary and that the reliance (and O55) stand. |
| S-5 | Low (non-material) | `VERIFIED` | Notes, "Failure proof" paragraph and "none is missing from the list" | The "attack" would show only live plans outside `docs/evidence/`. Plans and procedures inside it (`ta3-build-plan`, `tm12-plan`, the stage-d `procedure.md` with status "Draft") would not appear. "None is missing" does not follow: the `CITE` regex only matches a section right after `CLAUDE.md`. My proximity scan of all 180 files found 4 such misses, all harmless (`VERIFIED`), and only one "contract section N" form without `CLAUDE.md` (`scripts/netcup-attach-vlan.py:7`, §4 IIR, not weaker). | Treat that claim as superseded by this review's line-by-line pass. |
| S-6 | Info | `VERIFIED` | `citation-audit.md` header "unrevised sections (2, 6, 7, 8, …)" vs. redirect row 8 ("one carve-out added") | §8 did change. The change widens what v2.0 allows, so pre-merge §8 citations are stricter, not weaker. No security effect. | Mention it in the next audit regeneration. |
| S-7 | Info | `UNKNOWN` | Notes, model-check paragraph; UTC window "commit … at 13:15" | The transcript is not in the repository, and the note says so. No security conclusion in either file depends on it; it bears only on Tier 2 independence of a different review. The squash merge `314a4f68` has commit time 15:15 UTC. The branch commit time could not be checked. | None needed. Keep the stated qualification. |
| S-8 | Info | `VERIFIED` | Correction file header "plan 0.8.8 (`APPROVED`, `main` `819634f6`)" | `819634f6` comes before `f0152477`, but the approving ledger row O57 (`5d4e897d`) merged after the correction. "APPROVED" reflects the plan's own status cell, not a binding approval at that time. | None needed. Note it only if the file is ever superseded. |

Other checks, all clean (`VERIFIED`):
- Counts re-derived from `citation-audit.md`: 91 annotated, 10 edited, 70 survive, total 171. The 91 rows sit in 64 files: 48 under `docs/evidence/` or `archive/` (47 + 1) and 16 elsewhere (1 + 1 + 1 + 13 incident files). 90/10/71 = 171.
- The correction's pointer to line 49 is right, and the plan's status is `PROPOSED`.
- Authority: neither file claims a gate result, a verdict or a decision. Both say so, and both identify as Builder records.
- Labels: correct. The notes' `VERIFIED` for the model check is properly qualified.
- Byte scan: UTF-8, no BOM, LF only, final newline present, no HTML comments, no `<`. The only non-ASCII character is U+00A7 `§` (3 times in the notes). No control, zero-width or bidi characters.

## Commands

- `git clone --no-checkout` of the local repository into a new scratch directory, then `git checkout a48f7f2c…`, with `core.longpaths=true` set in that clone.
- `grep '| annotated |' citation-audit.md`, plus counts per class and per distinct file.
- `git show 696a785a:<file>` for each of the 91 rows (lines and context), plus a Python scan of the ledger rows.
- `git show 6f63cc5c:.claude/CLAUDE.md` for §1, §4, §10, §11 and §12.
- A proximity scan (`python -I scan.py`) of all `git grep -l "CLAUDE\.md" 696a785a` files for section numbers that `CITE` misses, plus a `git grep` for "contract §N" forms.
- `git diff b6aff91d HEAD` for citations added after the merge (none outside AC-1 files and O55).
- A Python byte and Unicode scan of both files.
- `python scripts/check-agent-contract.py` gave "Agent contract check passed." (exit 0). `python scripts/check-build-phase-adapters.py --strict` gave PASS (exit 0).

## Failure proof

In my own scratch clone I changed "explicit authorization from the owner" to "…from the user" in `AGENTS.md`. `check-agent-contract.py` then exited 1. I restored the file with `git checkout -- AGENTS.md`, the tree was clean again, and the check exited 0. That shows the checker catches exactly the v2.0 → v1.5 weakening this review is about. It covers `AGENTS.md` only, not citing documents, so it cannot catch S-1 to S-3.

## Limitations

- This was a static review, and I did not re-run the D4 report.
- I spot-checked the `meaning survives` rows only for §4, §11, §12 and §16 (51 rows), not §0, §1, §3, §5, §10 or §14.
- Whether a Wave 6 promotion is still open was inferred from documentation (`ASSUMED`).
- The model identity above is my own self-report.
- The GitHub fetch gave no output. The reviewed commit was present locally and matches the commit named in the task.
