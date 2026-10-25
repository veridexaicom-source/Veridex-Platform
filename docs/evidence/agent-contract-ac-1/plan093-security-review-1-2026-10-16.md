# Plan 0.9.3 security review, round 1 (2026-10-16)

Append-only. Independent security-specialist review of `AGENT-CONTRACT-PLAN` revision 0.9.3.

| Field | Value |
| --- | --- |
| Reviewed head | `29489717` (branch `docs/ac1-plan-0-9-3-bookkeeping`, base `origin/main` `5578b864`) |
| Reviewer | Subagent spawned by the Builder with model override `opus`; self-reported `claude-opus-5-5` (identity not authenticated) |
| Builder | `claude-sonnet-5-5` (self-reported) |
| Independence | Different model from the Builder; fresh context; read-only (one `git fetch` of remote refs); worked on `git archive` copies; saw no secret value or tenant data |
| Verdict | REQUEST CHANGES |

## Findings (condensed from the reviewer's report; all labelled VERIFIED by the reviewer)

- **M-1 (material, low severity).** Closure Readiness contradicted itself: the "Mandatory Exit Gates" and "Conflict of evidence" bullets still said EG3 `PENDING` and that no ledger row supersedes O58, while the same block said `READY_FOR_CLOSURE` and the maturity cells said `Verified` (static). Attack: a later agent quotes the unchanged bullet as the gate state. No validator catches it (forged `Status APPROVED` / `Readiness: CLOSED` passed all three linters, confirming VG-1, section 15 row 36).
- **N-1.** The verdict line copied the closure-effective time but not the record's Verdict UTC (2026-10-14T10:12Z).
- **N-2.** The new section 16 row overstated review coverage of the closure record. B-1 to B-5 came from the Opus review of the 2026-10-14 draft (`8889647a`); the final text (`5c24c1a6`, 2026-10-16) was written by the session self-reported as `z-ai/glm-5.3`, the same self-reported identity as the EG3 run-record reviewer (same session: `UNKNOWN`); PR #628 has 0 reviews.
- **N-3 (existed before this change).** The owner's PASS verdict of 2026-10-14 predates the EG3 basis it now rests on; O62 quotes "close ac 1" only as a record and item (5) says the owner accepts the closure record separately; no ledger row quotes acceptance of the final #628 text. The passive "has been accepted" named no acceptor.
- **N-4 (non-material for the plan; medium severity in the repository).** PR #648 is an open-ended blind spot. The marker at the root of `docs/evidence/agent-contract-ac-1/` makes every current and future file in the tree HISTORICAL for `scripts/lint-provider-drift.py`; today it hides exactly 2 findings (a repository slug of the earlier sibling cluster project, at run-record lines 2545 and 2552). Planted scratch files (an `AGENTS.md` naming that earlier project and a retired provider's volume class, a `pvc.yaml` using that volume class, a Python file importing that provider's client library) were all reported HISTORICAL and exited 0; a planted `AGENTS.md` is a descendant instruction file under `AGENTS.md` section 0. Unlike `gates/` (per-gate markers) and `legacy/` (frozen), the AC-1 directory is still active. `scripts/lint-*.py` is a security-controlling path (`AGENTS.md` section 14); #648 had 0 reviews; `scripts/lint-provider-drift.py` has no CODEOWNERS entry; #647 merged under a 6-second owner-authorized removal of the "Fast validations" required check. Recommended owner actions: independent Tier 2 and security review of #648; narrow the exemption to the one record (exact-file allowlist or a marker that lists file names); CODEOWNERS for the validator and `**/.provider-drift-historical`; optionally a dated residual in a later revision (not in section 15 here, because that would touch rows O59 and O60 authorize).

## Checked and clean (reviewer)

- O61 quote in both Approver cells matches O61's "Decided by" cell exactly (typos included), attributed to O61 (merged `1c126637`, #645) with the right commit and blob; 0.9.3 calls itself a DRAFT, bookkeeping only, not approved; Status stays `DRAFT`; no Builder text is presented as an owner decision.
- The EG3 Result is the only EG3 cell that changed; the 0.9.2 wording is kept intact inside it; `PASS` is attributed to O62; `Verified` is marked "(static)" throughout; `READY_FOR_CLOSURE` is the highest Readiness value the standard allows.
- O62 condition (6): `git diff --name-only 8a08e61d 0508ac3b` with the EG3 excludes printed nothing; #648 merged after the closing row.
- Section 8.1 SHA-256 `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` reproduced by the plan's extraction command on the branch, `origin/main` and `8a08e61d`; all of section 8 hashes the same on base and branch.
- Section 15 byte-identical to base; row 37 byte-identical to its text at `324982e3` (4750 bytes, `cmp` equal); expiries unchanged; `AGENTS.md` and evidence files untouched.
- No control, zero-width or BOM characters in the added lines.
- `lint-plan-integrity.py`, `lint-plan-template.py` and `check-agent-contract.py` pass under `python -I` on the branch archive and on base.

## Disposition by the Builder

M-1 and N-1 to N-3 were applied on the same branch (M-1 and N-1 together with the Tier 2 round-1 fixes). N-4: the 0.9.3 history entry now states the directory-wide scope, the unreviewed change to a security-controlling validator and the required-check exception, and leaves the narrowing, CODEOWNERS and review of #648 to the owner; no change to `scripts/` or `.github/` is made in this revision. A fresh review round at the new head is required; this record approves nothing.

Note added at commit `92ecf498` or later: the wording of the N-4 finding in this file was changed in `172bb002` (first reviewed at head `57545914`), before any merge, to replace literal provider strings with descriptions so that the provider-drift linter passes without the #648 exemption; the meaning is unchanged. The change is also recorded in `plan093-security-review-2-2026-10-16.md`.
