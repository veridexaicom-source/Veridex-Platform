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
