# D1 to D3 build record (plan AGENT-CONTRACT-PLAN 0.7.3, EG1 and EG2)

| Field | Value |
| --- | --- |
| Role | Builder (Claude Sonnet 5.5); not a reviewer and not an approver |
| Base | `origin/main` `696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` (D5 merged: ledger row O49) |
| Frozen wording | `lf-wording.md` SHA-256 `2f436587bed5ad1d80bc88b8349ad13dc667549994bdffc34d4059b77ac29d5f` |
| Base `AGENTS.md` blob | `f1002e1b9a158b147830ea2ac85781ab5c0d62aa` (equals the blob recorded in O49) |
| Proof class | `static` |

## How `AGENTS.md` v2.0 was built (repeatable)

1. Extract v1.5: `MSYS_NO_PATHCONV=1 git show 6f63cc5cd29fd9ecca7c7adb55ee7529a0c3f9ba:.claude/CLAUDE.md`
   (blob `777d476816aa15b6c8fa2ab555e429ea16465b2b`).
2. Replace each of the 23 `before` blocks of `lf-wording.md` (each appears exactly once)
   with its `after` block; insert the LF-14 line after the revised IIR glossary line.
3. Insert the four current `AGENTS.md` sections unchanged between the header and
   section 0, as the plan's section 8.2 requires.
4. Update `AGENTS_SHA256` in `scripts/check-build-phase-adapters.py` to the SHA-256 of
   the LF-normalised merged file: `d675750e764943beed95f80b06c8bb10d01accaed84acdea84adce2ad8caf3ce`.

`carry-over-check.md` re-derives the diff independently of step 2.

## Results

- `python scripts/check-build-phase-adapters.py --strict`: PASS. `pytest tests/test_build_phase_adapters.py`: 168 passed.
- Plan linters (`lint-plan-template.py`, `lint-plan-integrity.py`, `lint-agent-lessons.py`): pass.
- Merged size 29,813 bytes (target 26,000, not a gate); adapter 2,412 bytes.

## Mutation checks (run on the working tree, then restored; `cmp` confirms)

| Mutation | Expected | Observed |
| --- | --- | --- |
| D1: append a line to `AGENTS.md` without bumping the pin | checker fails | exit 1: "AGENTS.md: differs from the pinned revision" |
| D2: add "build-phase" wording to `.claude/CLAUDE.md` | checker fails | exit 1: ".claude/CLAUDE.md: mentions build-phase; only the pinned adapters and AGENTS.md may" |
| Baseline | passes | exit 0 |

## D3 scope

The adapters under `.codex/`, `.kilo/`, `.kilocode/` and `.claude/commands/build-phase.md`
already link `AGENTS.md` and are pinned byte-for-byte by the checker; no change.
`agent-skills/commands/*.toml` hold no contract citation (one generic "read CLAUDE.md or
AGENTS.md" line in a vendored command). `.claude/commands/*.md` hold no section
citations. `.claude/skills/veridex-gate/SKILL.md` lines 11 and 118 now name `AGENTS.md`
and report conflicts to the owner. Other citation edits are listed in `citation-audit.md`.

## Not claimed

No Tier 2 review or security-specialist pass has happened yet (EG1, EG2, EG3 need
them). D6 (the integrity check) is a separate PR. Nothing here is Reconciled, Running
or Verified; the maturity claim is Coded at most, and only after review.
