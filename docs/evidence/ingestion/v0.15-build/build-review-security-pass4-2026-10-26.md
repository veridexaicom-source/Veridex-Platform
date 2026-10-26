# Security review, fourth full-context pass (owner-allowed): PR 754 (v0.15 build step)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.5), a fresh subagent session: no earlier pass, authored none of the change, read no Reviewer file |
| Pass | Fourth full-context pass, allowed by the owner's typed reason (PR 754 comment, 2026-10-26 00:30 UTC) |
| Head reviewed | `bb287248906aae71042456d79eec42fb5d1c53fc` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **PASS WITH NON-MATERIAL FINDINGS**: BS1 to BS17 resolved; two new low findings; no text weaker than the approved annex |

Recorded by the builder from the reviewer's report; wording condensed, IDs, statuses and severities unchanged.

## Finding history

BS1 to BS17: resolved. BS15 re-attacks: a ledger row in the same pull request is refused; a pull request labelled Tier B fails because the owner-merge rule is defined by effect and the path list makes it explicit; rules kept outside the repository are excluded by the text; a row merged by an agent in a separate pull request just before still passes the CI backstop (residual, BS19). The text calls the CI check a backstop and claims no enforcement it cannot give. D98 is byte-identical to `origin/main`, so IS-0 is untouched.

## New findings

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| BS18 | low | D108, sandbox 4b, EG75 | "Their paths" names the rule and settings files only. A later agent pull request could change a GitOps overlay, Helm value, environment variable or scanner image pin that turns YARA off or sets `AllMatchScan no`, touching no listed path. The effect-based owner-merge rule still forbids it, and each verdict records its engines, so this is a backstop gap, not an open path. | Cover every file that sets the engine set, rulesets or D111 values (overlays, values, image pins); have the check read rendered config; add an overlay-override case to EG75. |
| BS19 | low | D108, sandbox 4b, C18 | `VERIFIED` by the reviewer with `gh api`: branch protection on main has code-owner reviews off, 0 required approvals and one GitHub account, so a CODEOWNERS entry blocks nothing; the CI check cannot tell an owner-merged row from an agent-merged one; and the text does not say the check becomes a required status check. Not stated as a residual. | State the residual: owner-only is process-enforced; the check cannot tell who merged a row; it must be made a required check, which only the owner can do. |

Rows O134 and O135: closure conditions met in the text; both close only when the owner approves the amended records.

## Attacks that found nothing

Self-release on a delegated token, holder as actor, two-agent chain; entries above Internal, partial coverage, below-floor and non-all-match verdicts; heuristics and Go rejections; tenant admins and the role; journal down on create or revoke; restore revival; status and usage event fields; Restricted documents in usage totals; forged or lost hooks and shared staging; protected list includes EG76; nothing weaker than annex sections 2, 3, 5 or 8.

## Not checked

CI results at this head; how the Auth Service records the actor (`UNKNOWN`); ClamAV `AllMatchScan` and heuristic precedence behaviour (`DOCUMENTED`); the IS-0 audit re-run (taken as reported); the Reviewer's records; whether YARA `global` rules count as narrowing (a D108 build detail).
