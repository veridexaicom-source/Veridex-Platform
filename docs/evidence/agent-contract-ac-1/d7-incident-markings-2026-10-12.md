# D7 owner marking of the 16 incident records (2026-10-12)

| Field | Value |
| --- | --- |
| Plan | `AGENT-CONTRACT-PLAN` revision 0.8.5, Phase AC-1, D7 and EG6 |
| Inventory | `docs/evidence/agent-contract-ac-1/lf-wording-5.md`, section "D7 review data: open-risk inventory" (16 records at the D7 base) |
| Decided by | The repository owner, in an interactive message of the 2026-10-12 session: "Mark the two open ones as suggested and the other 14 closed" |
| Recorded by | The builder session. The suggested open/closed split and the "closes when" text were proposed by the builder in the preceding turn and adopted by the owner's message |
| Effect | Rule (3) as revised counts only records added to `main` in or after the D7 merge as open risks, so these markings do not change what rule (3) treats as open. They name which earlier records the owner treats as still open, which rule (3) says the owner may do |

## Marking

| # | Record (`docs/security/incidents/`) | Marking | Closes when |
| ---: | --- | --- | --- |
| 1 | `2026-09-18-provider-console-drill.md` | Closed | Not applicable. The record's follow-up (register the root console passwords as a break-glass credential) stays tracked in the secret register work, not as an open risk |
| 2 | `2026-09-22-breakglass-b9-dry-run.md` | Closed | Not applicable (server-side dry runs, nothing mutated) |
| 3 | `2026-09-22-breakglass-read-loki-cert-manager.md` | Closed | Not applicable (read-only) |
| 4 | `2026-09-22-breakglass-read-loki.md` | Closed | Not applicable (read-only; port-forward closed) |
| 5 | `2026-09-23-breakglass-placement-test.md` | Closed | Not applicable (test mutation, zero drift recorded) |
| 6 | `2026-09-23-redis-test-credential-exposed-in-transcript.md` | Closed | Not applicable (rotated before first deployment, register updated) |
| 7 | `2026-09-24-argocd-repo-pat-exposed-in-transcript.md` | **Open** | The Argo CD repository PAT is rotated and the old token revoked, or it expires on 2026-12-14 (per `secret-register.yml`). The owner accepted the risk on 2026-09-24 and declined rotation |
| 8 | `2026-09-24-breakglass-g14-c1-c4.md` | Closed | Not applicable (test mutations, zero drift recorded) |
| 9 | `2026-09-24-breakglass-g14-c5.md` | Closed | Not applicable (test mutation, zero drift recorded) |
| 10 | `2026-09-24-breakglass-g14-e5.md` | Closed | Not applicable (test mutation, zero drift recorded) |
| 11 | `2026-09-25-breakglass-b11-tests.md` | Closed | Not applicable (test alerts only, no drift) |
| 12 | `2026-09-25-breakglass-g14-tr.md` | Closed | Not applicable (test mutation, zero drift recorded) |
| 13 | `2026-09-25-breakglass-p1-receiver-test.md` | Closed | Not applicable (test alerts only, zero drift) |
| 14 | `2026-09-26-breakglass-g14-b6.md` | Closed | Not applicable (read-only admin use, nothing written) |
| 15 | `2026-09-26-breakglass-g14-c5-e5.md` | Closed | Not applicable (test mutations, no `g14-` Job remains) |
| 16 | `2026-09-26-temporal-replica-rebuild.md` | **Open** | The four retained `Released` volumes (temporal-1 data and WAL, temporal-2 data and WAL) are deleted on the owner's decision, or the owner decides to keep them. The re-run of G14-C5 and G14-E5 that the record listed is done (`2026-09-26-breakglass-g14-c5-e5.md`) |

## Limits

- The "closes when" and the closed reasons are the builder's reading of each record as of the D7 base `2e9e0036`. The owner did not restate them; the owner adopted the suggested split.
- Whether the four retained Temporal volumes still exist was not confirmed from the cluster in this session (`UNKNOWN`).
- This file records a marking for the review. It is not a Closeout under rule (3) and it does not edit any incident record.
