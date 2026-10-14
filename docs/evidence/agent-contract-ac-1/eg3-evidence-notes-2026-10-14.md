# AC-1 EG3: evidence notes of 2026-10-14

Builder record (claude-sonnet-5-5). Append-only. It claims no gate result and no closure verdict; it records two facts that the planning standard and the plan ask to be on record.

| Field | Value |
| --- | --- |
| Target identity | (1) the Tier 2 review `closure-candidate-tier2-review-opus-2026-10-14.md`; (2) rows classed `annotated` in `docs/evidence/agent-contract-ac-1/citation-audit.md` |
| Commit | `5d4e897d7de2240a51a70d0a660251228c1c4457` (`origin/main`, contains O57) |
| UTC window | 2026-10-14, 12:55 to 13:15 (the commit of this note is at 13:15) |
| Proof class | `static` |

## 1. Model identity of the fresh Tier 2 review (Builder verification)

The review report states the reviewer's model as `claude-opus-5-5` by self-report. A model cannot reliably report its own version, so the Builder checked it from the harness record of the reviewer's session.

| Check | Result |
| --- | --- |
| Where | The subagent's own session transcript kept by the harness for the Builder's Claude Code session (not a repository file) |
| Method | Count the `model` fields in the transcript |
| Result | 104 occurrences of `"model":"claude-opus-5-5"` and no other value |
| Builder's own session | `"model":"claude-sonnet-5-5"` (392 occurrences) |
| Conclusion | The reviewer ran as `claude-opus-5-5`, a different model from the Builder `claude-sonnet-5-5` (`VERIFIED` against the harness transcript; the transcript is not in the repository, so a reader of the repository can only take this note's word for it) |
| Review context | Read-only subagent spawned by the Builder's session; not the owner; scratch clones outside the worktree; reviewed head `5d4e897d7de2240a51a70d0a660251228c1c4457`; window 2026-10-14 12:55:19 to 13:05:03 UTC |

Limitation: the earlier review `closure-candidate-review-1-2026-10-13.md` is a Sonnet model in a separate chat whose exact version the owner cannot verify. It is not relied on here, and its Tier 2 independence is not recorded as satisfied.

## 2. Are other `annotated` citations of live plans mislabelled? (resolves an `UNKNOWN`)

The closure candidate, plan 0.8.8 and the closure record draft all said that other `annotated` rows citing live plans "may carry the same wrong reason" (`UNKNOWN`). The Builder checked.

| Fact | Value |
| --- | --- |
| `annotated` rows | 91, in 64 distinct files (parsed from `citation-audit.md`) |
| In files under `docs/evidence/` or an `archive/` directory | 48 files (47 under `docs/evidence/` and 1 archived plan). Classified by path: immutable evidence and archived plans (gate closures, build statuses, procedures). The cited lines were not read one by one. |
| In the other 16 files (outside `docs/evidence/` and `archive/`) | The cited line at the audit's base commit `696a785a` was read for every row |

The 16 other files:

| Files | Cited line | Is "annotated" right? |
| --- | --- | --- |
| `docs/Engineering Documents/temporal-worker-service-plan.md` (line 306) | "Building any deliverable in this plan needs its own authorization under CLAUDE.md §12" | **No.** The plan is `PROPOSED`, so a live plan; the label "historical or immutable record" is wrong. This is the known case: unedited because any edit to the plan fails `lint-plan-template.py`, and approved as an exception by ledger row O55. The correction on the evidence side is `citation-audit-correction-2026-10-14.md`. |
| `docs/Engineering Documents/unit-3-argocd-controller-recovery-drill-plan.md` (line 7) | A quotation of the owner's 2026-10-09 message "I authorize live drill under .claude/CLAUDE.md §12" | Yes. It is a dated quotation of a past authorization, a historical record inside a live plan. |
| `docs/agent-contract-consolidation-plan.md` (4 rows) | Descriptions of the v1.5 `.claude/CLAUDE.md` Section 12 as it stood, written to plan its replacement | Yes. They describe v1.5 as subject matter; they do not rely on it to authorize anything. |
| 12 files under `docs/security/incidents/` | "Recorded per `.claude/CLAUDE.md` §4: who, why, what changed" | Yes. They are records of past break-glass uses made under v1.5 section 4; an incident record is append-only. |
| `docs/security/incidents/2026-09-26-temporal-replica-rebuild.md` | Same, section 4 | Yes, same reason. |

Result: of the 16 files outside `docs/evidence/` and `archive/`, line 306 of the Temporal worker plan is the only `annotated` row whose citation is a live reliance on the v1.5 meaning, and it is the exception O55 approves. Nothing else needed a different label.

Limitations: the 48 files under `docs/evidence/` and `archive/` were classified by path and not read line by line, on the basis that the standard treats evidence, closure records and incidents as immutable; a live reliance inside one of them is therefore `UNKNOWN`, but the audit's own command lists every file naming the contract, so none is missing from the list. The cited lines were read at the audit's base commit, not at today's `main`.

Failure proof: none run; this note records a read-only check. The classification of path versus status was the attack: a live `PROPOSED` or `APPROVED` plan cited by an `annotated` row would have shown up in the 16-file list, and only the known plan did.

Result: no new mislabelled row found. The `UNKNOWN` about other live-plan rows is resolved for the 16 files outside `docs/evidence/` and `archive/` and remains `UNKNOWN` only for the 48 files under those directories, by design of the standard.
