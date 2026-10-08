# Unit 11 D2 — builder hardening record (2026-10-08)

- **Plan:** `docs/Engineering Documents/unit-11-node-identity-plan.md`, revision 3
  (approved by the repository owner 2026-10-08; authorizes building D1 and D2).
- **Deliverable:** D2, `scripts/lint-address-register.py`,
  `scripts/address-register-allowlist.txt`, `tests/test_lint_address_register.py`,
  CI step in `.github/workflows/ci.yml`, and removal of the three production
  literals (`scripts/netcup-set-nicknames.py`, `ansible/roles/common/tasks/main.yml`,
  `ansible/roles/k3s-server/defaults/main.yml`).
- **Role:** builder. Provenance: Claude Code (Sonnet 5.5). Independence tier 0
  (self-check). This is not the EG6 Tier 2 review, which is still owed.
- **Proof class:** `unit`. Nothing here is live evidence.
- **Loop cap:** risk tier B, 3 builder iterations (standard Section 14).

## Iterations

| # | Finding | Path | Fix | Attack | Result | Remaining |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Baseline: three production literals and three test fixtures sit outside the register | repo | Production sites read the register (`register_vip()`), drop the `default()` fallback, or name the host by its inventory variable; fixtures go on the allowlist with reasons | Ran the lint against an unfixed clone of the D1 commit | Fails on exactly the three originals, passes on the fixed tree | — |
| 1 | Allowlist could become a blanket escape | `load_allowlist` | Entries need a tab-separated reason of 3+ distinct words, a test-file path, an in-network literal, no duplicates, and must still match (stale entries fail) | 11 rule-10 tests, including production path, wildcard, duplicate, stale literal and stale file | All fail as intended | A file named `test_*.py` can be allowlisted; the PR diff and CODEOWNERS review are the control |
| 2 | Mutation run on the lint itself: 18 mutants (one per rule, boundary and exit path) | `tests/test_lint_address_register.py` | None needed | 18 of 18 killed | Tests are tight | — |
| 2 | UTF-16 bypass. PowerShell redirection writes UTF-16 with a byte-order mark; its NUL bytes made the lint skip the file as binary, so an address passed | `read_text` | Decode files that start with a UTF-16 mark; other NUL files stay binary | Reproduced the pass before the fix; `test_utf16_file_is_scanned` for both byte orders; new mutant that skips the branch | Fails after the fix; 19 of 19 mutants killed | UTF-16 without a mark is treated as binary (git itself treats it so) |
| 3 | Re-read the changed surface and the CI step; nothing new | all | — | — | No new finding | See residual list |

The loop stopped at iteration 3 with no open material finding.

## Residual (not covered, by design)

- `docs/` is excluded because it holds dated evidence that quotes live addresses.
  A copy in a doc is history, not configuration.
- Only dotted IPv4 literals are matched. An address built by string concatenation,
  written in hex or as an integer, or an IPv6 form is not. The vLAN is IPv4 only.
- Network ranges (`a.b.c.d/nn`) are allowed: they describe a network, not a host.

## Commands and results

- `python3 -m unittest tests/test_lint_address_register.py`: 35 tests, OK.
- `python3 scripts/lint-address-register.py`: PASS in about 0.6 s.
- Lint mutation run (scratch script, not committed): 19 mutants, 19 killed.
- `python3 scripts/lint-provider-drift.py`: 0 errors. `scripts/validate-inventory.py`: valid.
- `ansible-playbook --syntax-check` on the playbooks that load the two edited roles: passes (WSL).
- Clean-checkout run and CI result: recorded in the PR.

## IIR

- **Immutable:** standard library only; CI runs the merged SHA; the allowlist is versioned.
- **Idempotent:** read-only; it opens `git ls-files` and reads files, nothing else.
- **Repeatable:** the two commands above from a clean checkout; no chat or
  workstation state.
