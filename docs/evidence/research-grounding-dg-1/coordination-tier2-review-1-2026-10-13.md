# Tier 2 review 1: standard 4.0.0 plan coordination

| Field | Value |
| --- | --- |
| Role | Tier 2 reviewer (independent; did not author the change) |
| Model | claude-sonnet-5-5 (author of the change: claude-opus-5-5) |
| Candidate SHA | `667e2da280187b136cdc55e512a3dbdd3220d7b2` (branch `docs/standard-4-plan-coordination`) |
| Base | `cc09f9f7` (origin/main); delta reviewed: `git diff 015e7fb8 667e2da2` |
| Files | `docs/capability-specification-method-plan.md` 1.3.0; `docs/context7-doc-grounding-plan.md` 0.6.0 |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to `667e2da2`: six medium findings |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged. Line numbers refer to the candidate SHA.

## Findings

| ID | Severity | Location | Finding | Required fix |
| --- | --- | --- | --- | --- |
| F1 | medium | grounding D1 row (closure condition, paths), EG1, section 12 | D1's closure condition, "EG1 passes and 4.0.0 is activated", and its activation row contradict EG1 and section 12. Those defer activation to D9, which depends on D1, so neither can close first. | D1 closes on EG1. The activation row belongs to D9 only. |
| F2 | medium | grounding sections 2 and 12, EG1; standard section 13.1 | "Not active before D9" clashes with standard section 13.1: a version takes effect at its merge commit. `AGENTS.md` text also loads at merge. The pins make 4.0.0 the hashed baseline at merge. | State that 4.0.0 merges as `PROPOSED`, with its new obligations explicitly gated on the D9 activation row (or address section 13.1). Say what the `AGENTS.md` wording does until D9. Check that the gating text exists. |
| F3 | medium | grounding section 2; capability coordination section | No deliverable or step creates, owns or times the ledger row that makes the 2026-10-13 decisions binding, so neither plan can lawfully start. | Add an owned step: a ledger row merged before D1 and CS-3 with the owner's dated quote (OD-11 clause (c)), cited in both Document Control tables. |
| F4 | medium | capability CS-1 section 2 vs EG4 | CS-1 says the candidate's semantic changes are checked in EG4, but EG4 checks only the pointer hunk. By the plan's own rule, 4.0.0's lifecycle and evidence changes invalidate P1 and P2 evidence. | Re-compare the method's dependent sections against the candidate in EG4 and repeat P1 and P2 if needed, or state the invalidation. |
| F5 | medium | grounding residual-risk row | The claim that `CAPABILITY-SPEC-METHOD-PLAN` is the only plan in conflict is false. AL-1 D3 edits `AGENTS.md`, and the multi-agent governance plan D1 edits `AGENTS.md` and the standard. | Give a checked list of in-flight plans that touch the standard or `AGENTS.md`, with the rebase and re-pin order. |
| F6 | medium | capability fallback and rollback wording; grounding risk row | Version classification is inconsistent ("3.0.x" vs "4.0.x" clarification) and arguably wrong. A pointer to a new document is additive guidance (minor), not a patch. The decoupled fallback has no pin owner. | Let the reviewed classification set the version under the standard's rule. Use one wording in both plans, and name the pin owner in the decoupled case. |
| F7 | low | grounding D1 paths; `check-build-phase-adapters.py` `STATE_SECTIONS`; `lint-plan-template.py` | D1 may edit only the pins. If 4.0.0 renames a heading the validators match by name, or changes the scaffold, D1's CI fails, and no path covers that. The pin re-audit sits in D3. | Move the base re-audit into D1, and forbid renaming validator-matched headings (or allow the validator edits). |
| F8 | low | grounding section 3.2, EG1 | Section 3.2 and EG1 say 4.0.0 adds only the planned breaking obligations, but the candidate also carries the pointer hunk. | Name the pointer hunk in section 3.2 and align EG1. |
| F9 | low | grounding evidence manifest | It cites a "0.5.0 review" that does not exist and has no row for the 0.6.0 review. | Reword, and add the 0.6.0 review rows. |
| F10 | low | capability CS-3 section 7.6 | Two near-duplicate sentences about `Verified`. | Merge them. |
| F11 | info | capability phase headings | `CS-n (Pn)` headings next to P1-P3 prose invite mistakes. | Optional: add a mapping note. |
| F12 | info | grounding section 2 | No one owns scheduling the AC-1 D6 build. | Optional: name who triggers it. |

## Answers to the review questions

- **Coordination.** The order works: D6, then the pointer hunk inside the grounding D1 candidate with one pin bump. Grounding D1 correctly owns both pins. Adding manifest entries is plausible and correct. EG1 now requires both checkers to pass, which is plausible: `--strict` passes at base today. The gaps are F1, F2, F3, F5 and F7.
- **Conformance.** Chat decisions are correctly not binding until recorded (OD-11). No `Reconciled`, `Running` or live `Verified` claims. The scaffold and maturity tables conform, and the linters pass.
- **Verified claims rechecked and true:**
  - The standard's SHA-256 at `cc09f9f7` is `ef9e624f…`.
  - 3.0.0 is `ACTIVE` under O47.
  - The checker files are absent.
  - Context7 configuration files exist.
  - The capability-inventory context sits in standard Section 3.

## Checks run

| Command | Result |
| --- | --- |
| `python scripts/lint-plan-template.py --require-canonical` on both plans | passed |
| `python scripts/lint-plan-integrity.py` on both plans | passed |
| `python scripts/check-build-phase-adapters.py --strict` | passed |
| `git show cc09f9f7:docs/plan-and-phase-standard.md \| sha256sum` | `ef9e624f…a861b3`, matches the pin |
| `git cat-file -e cc09f9f7:scripts/check-agent-contract.py` | not found |
| `git grep` for edits to `AGENTS.md` or the standard in other plans | AL-1 D3 and multi-agent plan D1 (basis for F5) |

Not run: the full pytest suite and CI. No live systems were touched and no secrets were involved.
