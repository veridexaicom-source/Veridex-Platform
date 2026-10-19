# Security review: PR #684 at head d5312910

Reviewer `claude-opus-5-5` (self-reported, separate session from builder and Tier 2 reviewer; a first attempt on another model stopped on a usage limit with no report). Base `ad79a7e4`. Date 2026-10-19. **Verdict: REQUEST CHANGES.**

| ID | Sev | Finding | Material |
| --- | --- | --- | --- |
| F1 | Medium | The independent-review exception (O47) is not carried forward to 4.0.0 Section 11; branch protection has 0 required approvals and code-owner review off; the Status text implied the listed exceptions were the only ones | Yes |
| F2 | Low (blocks merge) | Required CI red: PR body lacked required sections | Yes |
| F3 | Low | Body rollback "revert this PR" breaks append-only | No |
| F4 | Low | Nothing says what happens when exception A expires without D.VA.7 | No |
| F5 | Low | Exception B wording confusing; does not say the 4.0.0 Tier B rule overrides stale AGENTS.md wording meanwhile | No |
| F6 | Info | CRLF is accepted by design (checker normalizes; `.gitattributes` forces LF) | No |

Attacks that held: hidden changes in the diff (none; no mode/rename changes; nothing under `.github/`); pin recomputation; pin mutations (BOM, trailing newline, Cyrillic lookalike, zero-width space, lone CR, invalid UTF-8 all fail closed); ledger append-only byte comparison; binding link; no fabricated owner statement; no scope creep in O82; no secrets-using workflow can run on this change; validators and 308 tests pass.

Not blocked: self-merge. enforce_admins true, 9 required checks, strict off, approvals 0, one account; only the AGENTS.md rule and harness permissions stop an agent merge. Residual: the pin detects change only; review-enforced rules until D.VA.7 or 2026-12-11.
