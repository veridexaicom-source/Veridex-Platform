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

## Correction after the Tier 2 review (plan revision 4, 2026-10-08)

`docs/evidence/unit-11/tier2-review-d1-d2-2026-10-08.md` (Fable 5.1) found that the record above
overstated the result. "19 of 19 mutants killed", "tests are tight" and the one-bypass finding are
superseded by this section. The 19-mutant list lived in an uncommitted scratch script and could not be
repeated; the reviewer's own mutants left 12 survivors in the lint, and it found two holes the record
did not list (a host address with a prefix, and one stray byte hiding a file).

Findings fixed in this revision (builder fixes in response to Tier 2 round 1; each has a test):

| Tier 2 | Fix |
| --- | --- |
| T2-5 | `a.b.c.d/nn` is exempt only when it is a real network (`ip_network` strict, prefix below 32). A host address followed by `/16`, `/24` or `/32` now fails. A `/31` that is a valid two-address network is still exempt (disclosed) |
| T2-6 | Files are read as bytes and scanned in two views (UTF-8 with replacement, and NUL-stripped), so a stray invalid byte, a NUL, or UTF-16 with or without a mark cannot hide a file. Only known binary extensions are skipped. An unreadable tracked file is now a failure, not a skip. My earlier byte-order-mark view turned out to be redundant (the NUL-stripped view reads the same text), so it was removed |
| T2-7 | `register_vip()` is called once at the top of `main()`, before authentication or any write; a bad line raises the script's own error. YAML needs a space after the colon, so the regex now requires one |
| T2-12 | A literal preceded by a letter and a dot (`host.<addr>`) is matched; zero-padded octets are matched; a reason needs three distinct words of three or more letters; `CODEOWNERS` now covers the lint, the allowlist, the checker, their tests and `tests/mutation/` |
| T2-8 | A test for every surviving mutant |
| T2-9 | Committed runners: `python3 tests/mutation/run_mutants.py lint_address_register` reports 79 mutants, 79 killed, 0 survived; `... netcup_set_nicknames` reports 19, 19, 0 (both run on the working tree on top of `dbbc51b`) |

Tests: 66 in `tests/test_lint_address_register.py` and 10 in `tests/test_netcup_set_nicknames.py`, all
passing. The lint takes about 0.6 to 0.9 s on a warm disk (one cold run took 13 s).

Still open: T2-10 (Test Designer or owner waiver, plan OD-5); a Tier 2 re-review is required before EG6
can pass. Not covered, by design: hex, integer, concatenated, URL-encoded and IPv6 spellings; `docs/`
content of every file type (history and evidence); a `test_*` file name anywhere is allowlistable (PR
review and CODEOWNERS are the control); a version string that looks like a vLAN address in a non-test file
needs an owner exception.
