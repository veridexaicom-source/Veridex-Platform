# Security review (second pass): PR #684 at head 59e072fc

Reviewer `claude-opus-5-5` (self-reported, separate session from builder and Tier 2 reviewer). Base `ad79a7e4`. Date 2026-10-19. **Verdict: APPROVE WITH NON-MATERIAL FINDINGS.** F1-F5 closed; F6 unchanged by design.

Per-item security approval: Exception A APPROVE; B APPROVE; C APPROVE with F7, F8; transition APPROVE; O53 narrowing APPROVE (no CI rule checks activation rows; Section 22 and Researcher role do not exist).

| ID | Sev | Finding | Material |
| --- | --- | --- | --- |
| F7 | Medium | Exception C's lapse clause is undefined and cannot be enforced as written (undefined "unapproved"; one review cannot close a standing branch-protection requirement; no wall-clock validator allowed). Suggested for the #679 revision: closed = dated `gh api` read showing required approvals >= 1 plus code-owner review for the standard, validators and governance adapters; on lapse 4.0.0 stays in force and no PR touching those paths merges until a new row records the remedy | No |
| F8 | Low | C said "build-phase adapters", Section 11 and O47 say "governance adapters" | No |
| F9 | Low | Evidence link d3a006b9 holds only one report; branch can be rewritten | No |
| F10 | Info | One relayed message lacked the UNKNOWN label | No |
| F11 | Info | A future DOC-GROUNDING CI rule must exempt only this 4.0.0 / O82 | No |

Attacks that held: hidden changes (none; 3 files; nothing under .github/); pin recomputation and mutations (all fail closed except CRLF, by design); ledger pure-insertion byte comparison; column count; Decided-by link; no fabricated owner statement; workflow secret-exposure test (AGENTS.md Section 12). Residual: self-merge not technically blocked (one account, 0 approvals); the pin detects change only; relayed owner messages are not verifiable.
