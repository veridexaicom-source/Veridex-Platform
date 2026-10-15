# AC-1 EG3: evidence notes 2 of 2026-10-15 (supersede the notes of 2026-10-14)

Builder record (claude-sonnet-5-5). Append-only. It claims no gate result and no closure verdict. It replaces the reasoning of `eg3-evidence-notes-2026-10-14.md` (PR #629) where two independent reviews found it wrong; the earlier file stays unchanged as a record.

| Field | Value |
| --- | --- |
| Target identity | the EG3 question: is line 306 of `docs/Engineering Documents/temporal-worker-service-plan.md` the only live reliance on the v1.5 meaning of `.claude/CLAUDE.md` Sections 4 and 12? |
| Commit | `main` `79704cd9f7fbc905cb7bbaf1c5cbb82486fd96f6` (contains PR #633 `fd07d818` and the review records of PR #634) |
| Inputs | `eg3-notes-tier2-review-1-2026-10-15.md`; `eg3-notes-security-review-1-2026-10-15.md`; `s1-pr633-tier2-review-1-2026-10-15.md`; `s1-pr633-security-review-1-2026-10-15.md` (all `claude-opus-5-5` by self-report, not authenticated) |
| Proof class | `static` |

## 1. Corrected statement

The earlier notes said line 306 is the only `annotated` row that is a live reliance. That statement holds for the `annotated` rows read at the audit base. The wider claim "line 306 is the only live reliance in the repository" is **false**, per the security review (NOT CONFIRMED). The accurate statement, with the labels the reviews give:

| Group | Result | Handling |
| --- | --- | --- |
| Line 306 (`PROPOSED` Temporal worker plan) | Live reliance on v1.5 Section 12. Low. | Exception of ledger row O55. Unchanged. |
| S-1: three `meaning survives` lines relying on v1.5 Section 4 (`secret-register.yml`, `minio-operations.md`, `unit-15-sops-age-plan.md` D6 row) | Live and weaker (`VERIFIED`) | **Fixed**: edited to cite `AGENTS.md` Section 4 in PR #633 (`fd07d818`), after a Tier 2 review (REQUEST CHANGES to the PR body only, fixed) and a security review (APPROVE WITH NON-MATERIAL FINDINGS) of that head. |
| S-2: about ten `meaning survives` Section 12 lines naming no owner (including line 12 of the Temporal worker plan) | Live, same shape as line 306, Low (`VERIFIED`) | **Not edited.** Proposed as a Low residual for the owner's authorization (section 3). |
| S-3: ledger rows O18 and O19 (binding, append-only) | Live in form, Low (`VERIFIED` text; which Wave 6 promotions are still open is `ASSUMED`) | **Not edited** (the ledger is append-only). Held by the Governing Decisions rule: a row never replaces an owner authorization that Section 12 requires. Proposed in the same residual. |
| Other 48 evidence and archive rows | Tier 2 read all 72 cited lines: 51 historical, 17 descriptive, 4 live rows (all ledger: O18, O19, O35, O36; O35 and O36 already name the owner) | The earlier `UNKNOWN` about these files is resolved by that review. |

## 2. Corrections to the notes of 2026-10-14

| ID | Correction |
| --- | --- |
| F1 | The "failure proof" paragraph is withdrawn. Its claim that a live `PROPOSED` or `APPROVED` plan cited by an `annotated` row would have shown in the 16-file list is false: a `PROPOSED` plan (`docs/evidence/temporal-auth/ta3-build-plan-2026-10-04.md`, spent) lives under `docs/evidence/`. The line-by-line pass of the Tier 2 review replaces it. The claim "none is missing from the list" is also withdrawn (security S-5: the audit pattern misses four harmless forms). |
| F3 | Five `annotated` rows in two live `APPROVED` plans (the agent-contract plan, four rows; the unit 3 drill plan, one row) carry the reason "historical or immutable record", which is untrue for a live plan. The outcome holds: the four describe v1.5 as their subject and the fifth quotes a spent authorization. No class change. |
| F4 | The model check of the Opus review is **Builder-observed, `UNKNOWN` to a repository reader**, not `VERIFIED`: the harness transcript is not in the repository (`AGENTS.md` Section 1). The same holds for every model identity in these records. |
| F5 | The UTC window of the earlier notes is understated: first committed 13:15:25Z, text changed 13:23:36Z, merged 15:15:35Z. |
| F6 | The annotate-only rule for immutable files is plan `docs/agent-contract-consolidation-plan.md` section 8.8 item 2. |
| S-4 | Re-labelling line 306 as `meaning survives` is vocabulary only. Which version a reader resolves to is set by the redirect table's date rule, so the reliance and O55 stand. |
| S-6 | Section 8 did change in v2.0, but only by widening what v2.0 allows, so pre-merge Section 8 citations are stricter, not weaker. The audit's "unrevised" label for it is inexact. No security effect. |

## 3. Proposed Low residual (not authorized)

A section 15 row for the plan's next revision (plan 0.9.0), to be authorized only by a binding ledger row:

| Field | Proposed value |
| --- | --- |
| Residual | S-2 and S-3: live `meaning survives` Section 12 citations without a named owner, and ledger rows O18 and O19, resolve to the weaker v1.5 wording ("from the user"). Also the left-over Low items of PR #633's reviews: `minio-operations.md:11-13` omits the 24-hour expiry limit and the post-incident review; the register entry says "recorded" but not "authorized first"; `unit-15-sops-age-plan.md` lines 16 and 113 still cite `.claude/CLAUDE.md`; wording drift between unit-15 section 14.2 and `minio-operations.md:183`. |
| Severity | Low |
| Temporary control | `AGENTS.md` ranks above these documents, is always loaded, and its Section 16 and Governing Decisions rule bar self-authorization; the redirect table says not to rely on the v1.5 meaning for new work; independent reviews. |
| Owner, expiry, closure phase | the owner's choice (the Builder proposes: Repository owner; 2026-11-12; edit each plan when next revised) |

Until a ledger row authorizes it, this is a proposal and authorizes nothing.

## 4. What this file does and does not establish

- It does not establish that the EG3 manifest row is `PASS`. That is for plan revision 0.9.0 and the closure reviewer; this file only states the corrected facts.
- It was written by the Builder, so it needs its own independent Tier 2 and security review before the manifest cites it.
- Limitations: static; the earlier reviews' `UNKNOWN`s (the 118 unrevised count was not re-derived; Wave 6 status; model identities) are carried over unchanged.

Failure proof: the attack on the earlier notes was "does a live plan or binding rule sit under `docs/evidence/`?". It succeeded (F1, S-3), so the earlier path-based argument is withdrawn and not reused.
