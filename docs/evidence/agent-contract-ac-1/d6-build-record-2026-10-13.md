# D6 build record (plan `AGENT-CONTRACT-PLAN` 0.8.5, EG5 build-stage evidence)

| Field | Value |
| --- | --- |
| Role | Builder (Claude Opus 5.5). Review roles are separate |
| Plan | `docs/agent-contract-consolidation-plan.md` revision 0.8.5, approved on `main` (`2e9e0036`, ledger O50); section 8.9 and the D6 row |
| Base | `origin/main` `cc09f9f7f9d8c8a6dd012461738712a87551a468` (D1 merged `b6aff91d`, D7 merged `cc09f9f7`) |
| Requested | Repository owner, 2026-10-13 session: build AC-1 D6 first (before the standard 4.0.0 work) |
| Proof class | `unit` (script, tests and mutation run); the CI run is pending |
| Outcome | `PARTIAL`: the code, tests and wiring are built and pass locally. EG5 still needs the CI run, the independent reviews, and the resolution of the `CHANGE_REQUEST` below |

## What changed

| File | Change |
| --- | --- |
| `scripts/check-agent-contract.py` | New. Checks 1-4 of section 8.9, plus `--write-manifest`. The generator refreshes hashes only. It fails on a missing required sentence or an undeclared section. Uses the standard library only and reads the repository only |
| `docs/governance/agent-contract-manifest.json` | New. 23 parts (the header, 4 preamble sections, sections 0-16, the Governing Principle), each with `declared_by` and a normalised SHA-256; the hashes of `.claude/CLAUDE.md` and root `CLAUDE.md`; 24 required sentences, each copied from the merged text by slicing, never retyped |
| `tests/test_check_agent_contract.py` | New. 32 tests covering M1-M12 and adversarial extras |
| `.github/workflows/ci.yml` | New step "Validate the agent contract" after the adapter check, under the same `plan`/`all` condition; test added to the pytest list |
| `.github/scripts/classify-ci-changes.sh` | The script and its test added to the `plan` filter |
| `.github/CODEOWNERS` | The script and its test added. The manifest is already covered by `/docs/governance/` |

## Required sentences (section 8.9 (b))

The OD-3 definitions and rules (1)-(5). The rule (2) "Text relayed …" sentence and the glossary owner-authorization line are separate entries. Also included:

- the section 0 "On conflict" rule;
- the section 8 `cluster-admin` carve-out;
- the section 9 CNPG and Cilium prohibitions, and their section 15 variants;
- the section 15 "Bypass a security control" line;
- the section 12 required-before-proceeding, mutation, credentialed/tenant-read, tenant-data-scope, platform-allowlist, standing-reads (OD-9), stop-on-discovery and standing-reads-only text;
- the O48 Governing Decisions paragraph, including the OD-11 binding rule.

Each entry is also bound to its section, so a sentence moved to another section fails.

## `CHANGE_REQUEST`: check 4 identifier

Section 8.9 check 4 requires a ledger row that "names `AGENT-CONTRACT-AC-1`". On `main`, rows O49 and O50 name the plan ID `AGENT-CONTRACT-PLAN`. No row contains `AGENT-CONTRACT-AC-1` (VERIFIED: `grep -c` returns 0). Built literally, check 4 would fail on the approved, merged state.

The builder accepted either identifier (`PLAN_IDS` in the script, with a comment) and did not reinterpret silently. The owner or Planner decides whether that matches intent. If it does, the fix is a one-line plan correction. If it does not, the check is narrowed to the phase ID and a new ledger row is needed. **D6 must not merge until this is decided.**

## Checks run by the builder

| Check | Result |
| --- | --- |
| `python scripts/check-agent-contract.py` | PASS |
| `python scripts/check-agent-contract.py --write-manifest` re-run | manifest bytes unchanged (idempotent) |
| `python -m pytest -q tests/test_check_agent_contract.py` | 32 passed |
| Six validator suites together (agent contract, build-phase adapters, both plan linters, PR governance, verification registry) | 328 passed |
| `python scripts/check-build-phase-adapters.py --strict` | PASS |
| `python scripts/validate-verification-registry.py …` | PASS (102 units, 22 anchors) |

## Section 8.9 mutations

| Mutation | Test | Result |
| --- | --- | --- |
| M1 delete a required sentence | `test_m1_…` | fails as required |
| M2 edit a word-for-word section | `test_m2_…` | fails |
| M3 append a weakening sentence to section 12 | `test_m3_…` | fails |
| M4 remove row O49; change `lf-wording.md` or `lf-wording-5.md`; drop a hash from its row | `test_m4_…` (4 cases) | fail |
| M5 placeholder text | `test_m5_…` | fails |
| M6 reorder sections 5 and 6 | `test_m6_…` | fails (order and manifest) |
| M7 edit the checker or its test alone | `test_m7_…` (2 cases, real classifier in a scratch git repo) | `plan=true`: the CI step runs |
| M8 weakened `AGENTS.md` plus regenerated manifest | `test_m8_…` | passes the script (visibility only, as the plan states); every touched file is CODEOWNERS-owned; the generator refuses to drop a required sentence |
| M9 edit the title or scope line | `test_m9_…` (2 cases) | fail |
| M10 rename a heading (`###`, missing dot, double space) | `test_m10_…` (3 cases) | fail |
| M11 edit the redirect table or root `CLAUDE.md` | `test_m11_…` (2 cases) | fail |
| M12 delete the CI step or the test | `test_m12_…` asserts the residual is named in the plan; `test_ci_runs_…` catches a removed step only while the test itself survives | residual, as planned |

Extra adversarial cases:

- A CRLF checkout passes (Windows `autocrlf`).
- A look-alike Cyrillic letter fails.
- A required sentence moved to another section fails.
- An undeclared new section fails, and passes once another plan declares it (section 8.9 (c)).
- Duplicate manifest keys fail.
- A missing manifest fails cleanly.
- A symlinked `AGENTS.md` fails. This case is skipped where symlinks are unavailable.

**Mutation run against the tests themselves.** Each guard was disabled in turn and the suite re-run. 14 of 14 mutants were caught:

- the classifier entry;
- the CI step;
- the CODEOWNERS entry;
- the part-hash check;
- the file-hash check;
- the sentence check;
- the order check;
- the placeholder check;
- the ledger check;
- the wording-hash match;
- the duplicate-key guard;
- the symlink guard;
- the generator's sentence check;
- CRLF normalisation.

## IIR

- **Immutable:** the manifest holds content hashes, and every change to it is a reviewed diff.
- **Idempotent:** the check only reads, and the generator re-run gives identical bytes.
- **Repeatable:** it needs only a clean checkout and Python's standard library.

## Rollback

Revert the D6 commit. D1 and D7 stay. To revert D7 or D1 later, revert D6 first, as the plan says.

## Authorization and limits

- The branch changes files under `.github/`. Under `AGENTS.md` section 12, a push by an agent therefore needs the owner's authorization, and it has not been pushed.
- Merging is an owner action.
- The stated limit stands: other adapters and nested instruction files are not covered.
- A single PR that edits `AGENTS.md`, the manifest and the pin together passes. That is M8, which is visibility only.
- M12 is a residual.

## Builder iteration 2 (after the round-1 reviews of `6d77f028`)

Round 1:

- **Tier 2:** APPROVE WITH NON-MATERIAL FINDINGS (F1 to F6, all low or info).
- **Security:** APPROVE WITH NON-MATERIAL FINDINGS (SEC-1, SEC-2 low; SEC-3 medium but outside D6's diff; SEC-4 to SEC-6 info).

The records are `d6-tier2-review-1-2026-10-13.md` and `d6-security-review-1-2026-10-13.md`. The cheap hardening was taken:

| Finding | Fix | Attack (new test) |
| --- | --- | --- |
| F2, SEC-1: `rstrip()` swallowed NBSP, U+3000, form feed, U+001C, U+0085, U+2028 | Only space and tab are normalised | Each of the six characters appended to a line fails |
| F1: removing superseding row O50 passed | The manifest `ledger_rows` pins O49 to `lf-wording.md` and O50 to `lf-wording-5.md` with their digests. Each pinned row must appear exactly once, name the plan, the file and the digest, and the committed file must hash to the pinned digest | Removing O50 fails |
| F3, SEC-2: a forged appended row rescued a tampered wording file | Same pins: the file must match the pinned digest, whatever other rows say | Forged O999 row plus a tampered `lf-wording.md` fails; a rewritten digest inside O49 fails |
| F4, SEC-4: an emptied `required_sentences` list or `"schema": true` passed | A floor of 19 required-sentence IDs is hard-coded in the script, a separate CODEOWNERS-owned file. The schema must be the integer 1 | Emptied list fails; boolean schema fails |
| F5: a required sentence hidden in an HTML comment or code fence counted | HTML comments are rejected in `AGENTS.md`, and code fences and comments are stripped before the substring test | HTML comment fails; a sentence moved into a fence is refused by the generator |
| F6: plan-ID substring matched `AGENT-CONTRACT-PLAN-2` | Whole-word match | Renaming the ID to `AGENT-CONTRACT-PLAN-2` fails |

Not taken in D6:

- **SEC-3:** branch protection and code-owner review are repository settings for the owner (residual M12 and section 15).
- **SEC-5:** running with `python3 -I` would change the CI command for no gain over PR-controlled code.
- **SEC-6:** nested instruction files stay a stated limit; `check-build-phase-adapters.py` already forbids shadow files.

Iteration-2 results:

- The manifest regenerated; only the `ledger_rows` block was added, and every part hash is unchanged.
- `pytest tests/test_check_agent_contract.py`: 46 passed.
- `check-agent-contract.py`: PASS.
- Mutation run on the new guards: 9 of 9 caught (the floor, schema type, HTML comment, fence stripping, whole-word plan ID, pinned rows, pinned digest, pinned file hash, and space-or-tab-only normalisation).
- The earlier 14 mutants were re-run where their code is unchanged: all caught.

The `CHANGE_REQUEST` on check 4's identifier still stands. Both reviewers judged the handling acceptable and not a silent reinterpretation. Both recommend the plan correction: section 8.9 and EG5 should name `AGENT-CONTRACT-PLAN`, after which `PLAN_IDS` drops the phase ID. That is the owner's decision.

## Builder iteration 3 (after the round-2 security review of `fc538ad6`)

| Finding | Fix | Attack (new test) |
| --- | --- | --- |
| R2-1: the floor pinned IDs only | `FLOOR` in the script pins each of the 19 floor sentences' section and text SHA-256. Blanking, editing or moving one fails in both the check and the generator | A blanked `od9-stop-on-discovery`, and `od3-rule-1` moved to another section, both fail |
| R2-2: the `lf-wording.md` pin check rejected only an empty list | Now requires `"lf-wording.md"` to be in the pinned set | Dropping the `lf-wording.md` pin fails |
| R2-3: `~~~` fences counted | Tilde fences are stripped too. Link references and `<div hidden>` are left to the section hash, which forces a visible manifest change, as the reviewer accepted | A sentence inside a `~~~` fence is refused by the generator |
| R2-4: the docstring overstated | Reworded: a new row naming a new wording file is not blocked; it is a visible change under CODEOWNERS paths | — |

Results:

- 50 tests pass.
- `check-agent-contract.py`: PASS.
- Mutation run on the new guards, 4 of 4 caught: the subset bug reinstated, the floor text digest unchecked, the floor section unchecked, tilde fences counted.

## Builder iteration 4 (owner-approved follow-ups, 2026-10-13)

The repository owner ordered these in the 2026-10-13 session ("approve revisions as recommended: items 1, 2 and 3"). That chat order binds only once it is recorded as a ledger row.

| Item | Change | Attack (new test) |
| --- | --- | --- |
| `CHANGE_REQUEST` on check 4 | The script identifies the plan by `AGENT-CONTRACT-PLAN` only. The phase ID is no longer accepted. Plan 0.8.6 (`DRAFT`, branch `docs/ac1-plan-0-8-6`) corrects section 8.9 to match | A ledger whose rows name only `AGENT-CONTRACT-AC-1` fails |
| R3-2 | `ledger_rows` must pin both `lf-wording.md` and `lf-wording-5.md` | Dropping the O50 pin fails |
| R3-1 | The script pins the section and text digest of all 24 required sentences (the five that were outside the floor are added) | Each of the five, blanked in the manifest, fails; the pinned set equals the manifest's set |

Results:

- 58 tests pass; `check-agent-contract.py`: PASS.
- Mutation run on the new guards: 4 of 4 caught (the phase ID accepted again, the O50 pin not required, and two of the five sentences unpinned).

Status:

- **The `CHANGE_REQUEST` is resolved in the script** but stays open in the plan until plan 0.8.6 is reviewed, approved and recorded by a superseding ledger row. D6 must not merge before that, because the script would otherwise differ from the approved plan text.
- The code differs from the three-round reviews (`b8a685e3`); it needs its own Tier 2 and security round before merge.

## Builder iteration 5 (after the iteration-4 reviews; final D6 iteration)

Iteration 4 (`e30745e0`) was reviewed by Opus 5.5 (Tier 2 and security): both APPROVE WITH NON-MATERIAL FINDINGS (`d6-tier2-review-4-2026-10-13.md` and `d6-security-review-4-2026-10-13.md`). The cheap findings were batched. This is D6's fifth builder iteration, the Tier A cap.

| Finding | Change | Attack (new test) |
| --- | --- | --- |
| T2-1 | A test covers the "row must name the plan" part of the pinned-row check | O50 rewritten to name only the phase ID fails |
| S4-1 | `PINNED_ROWS` in the script pins the SHA-256 of the whole normalised O49 and O50 rows | Appending text to O49 or O50 while keeping the plan ID, file name and digest fails with "text changed" |
| S4-2 | `PINNED_ROWS` also holds the row ID, wording file and wording digest. The manifest's `ledger_rows` must equal it | Tampering `lf-wording-5.md` and moving its pin to a forged `O51` row fails |
| S4-3 | The comment-stripping regex is skipped for any section containing `<!--` (the contract already fails on a comment). A 1 MB size cap applies to every file `read()` loads | A stubbed `HIDDEN` that raises on comment text is never reached; a file over the cap is an error |

Results:

- 64 tests pass; `check-agent-contract.py`: PASS; the manifest is unchanged.
- Mutation run on the new guards, 5 of 5 caught: the plan-name clause dropped, the whole-row pin disabled, the `ledger_rows` equality disabled, the comment skip removed, the size cap removed.

Not taken here (the reviewers rated them out of D6's scope or optional):

- S4-4: wording, handled in plan 0.8.6.
- S4-5: unowned instruction files (a root `CLAUDE.local.md`, `GEMINI.md`, nested `AGENTS.md` or `CLAUDE.md`). A separate follow-up: CODEOWNERS entries and/or forbidding committed `CLAUDE.local.md` in the adapter checker.

The code differs from the iteration-4 reviews (`e30745e0`), so it needs a final delta review before merge.
