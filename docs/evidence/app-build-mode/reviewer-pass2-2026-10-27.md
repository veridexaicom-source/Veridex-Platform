# PR 766 Reviewer, pass 2 (final full-context)

- Role: Reviewer (fresh agent session, not a fork)
- Tier: A; security-relevant: yes
- Head commit: 48dfa7e782924ed994d11f9e7e6b7d80df139d36
- Date: 2026-10-27
- Verdict: CHANGES REQUIRED (material: R2-1 to R2-5)
- Validators at head: adapters PASS, agent contract PASS, standard bundle PASS

Pass 1 status: R2, S3, R5, S2, S10, R6, S12, R7, S8, R10, R12-R15, S11 closed; R1, S4, R3, R8, S5, R9, R11, S6 partly closed; S7 open (stated residual); S9 closed for auth, token and crypto dependencies.

| ID | Severity | Summary |
|---|---|---|
| R2-1 | medium | Required checks are skipped on `services/` PRs and row O89 forbids an agent merge over a skipped check, so the lane's agent merge cannot happen. |
| R2-2 | medium | A fix that is not a test or control fix gets only confirms; O133 and the AGENTS.md pointer keep a fresh full final pass. |
| R2-3 | medium | The deploy PR is "outside the lane" (2A, owner merge) yet 2B.8 lets an agent merge it; its process is unclear. |
| R2-4 | medium | Destructive migrations are not excluded and no recovery test is named. |
| R2-5 | medium | O141 needs the implementer recorded in build evidence; the lane has no evidence file. |
| R2-6 | low | The authorization removal is framed as a Section 8 exception rather than the AGENTS.md amendment it is. |
| R2-7 | low | "Other four items" should be five; 2B.3 lacks current state, blast radius and failure modes. |
| R2-8 | low | The deploy-note PR must claim the state for the lint to check the note. |
| R2-9 | low | Rollback does not remove the AGENTS.md texts. |
| R2-10 | low | "Both confirm verdicts" fails when pass 1 found nothing; use each role's last verdict. |
| R2-11 | low | 2A.6's same-PR acceptance row conflicts with 2B.10. |
| R2-12 | low | Manifest "Plans and Phases" declared_by should name O142. |
| R2-13 | info | apps/site Dockerfile and nginx.conf in the lane; role mapping meets standard Section 8; new protected tests should force a full pass. |
