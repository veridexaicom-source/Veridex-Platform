# Phase IS-1 Entry Conditions

| Field | Value |
| --- | --- |
| Checked | 2026-10-03 |
| Plan | Enterprise Ingestion Service plan, revision v0.13 |
| Proof class | static, plus read-only live reads of the cluster |
| Result | **Phase IS-1 cannot start as the plan is written.** One precondition is not met, one is partly met, and one is open. |
| Method | Repository reads at `origin/main`, the unit 51 evidence file, and read-only `kubectl get` with the default read-only identity. Nothing was changed. |

## Summary

| Condition | Status |
| --- | --- |
| Phase IS-0 Verified | Met (`docs/evidence/ingestion/phase-is-0/audit.md`) |
| The Auth Service reaches Verified maturity (plan Section 2) | **Not met** |
| The Auth contract supplies the D98 claims | **Not met** |
| A production-equivalent PostgreSQL test role is available | Partly met |
| D3 import preconditions | Open |

## Update 2026-10-05

The Auth Service condition in the Summary is now **Met**; the table above is
the record of 2026-10-03 and is left as it was. Unit 51 reached Verified: all 13
standard exit-gate items are met on image `3f6e398a` and the unit is closed
(`docs/evidence/unit-51/exit-gate-status.md`, ledger row O32). The other
conditions are not touched by this update: the D98 claims, the production-equivalent
test role and the D3 import preconditions keep the status shown above. Whether
the tenant-data conditions in decisions O15, O16 and O20 are now satisfied is not
decided by this update: ledger row O32 records that the unit 51 evidence exists and
leaves that decision open. Ingestion adds no real tenant content before Phase IS-8,
so that question does not block it.

## Update 2026-10-26

Recorded by the AUTH-D98 build. It does not change the record above. Plan
AUTH-D98 (`docs/evidence/auth-d98-claims/plan.md`, revision 8, approved
2026-10-26 in PR 757) adds the D98 claims to the Auth Service. The build is in
progress and not yet merged. Until it is merged and deployed, section 2 below
still stands.

- **Token lifetime: decided (OD-3).** Ingestion gets its own tokens through
  `POST /v1/token/exchange`, with audience `ingestion` and at most 240 seconds
  between `iat` and `exp`. Other audiences keep the 15-minute token.
- **Requirement on IS-1 (D16).** Ingestion verifies these tokens with
  60 seconds of clock skew or less. 240 s plus 60 s is the approved 5-minute
  revocation lag. The D98 rule that a revocation applies "on the next read"
  is not met until plan AUTH-D98-B, so IS-1 must not claim it.
- **Requirement on IS-1 (D16): audience and token ID.** The amended D98 v1
  schema leaves `aud` and `jti` optional, because the v1 compatibility guard
  forbids adding a required field. The schema alone therefore does not bind a
  token to ingestion. Ingestion's verifier must check the signature, require
  `aud` to be `ingestion`, and require a non-empty `jti`.
- **Not issued yet.** The approver roles, agent principals and any clearance
  above `internal` wait for plan AUTH-D98-C (OD-7).

## 1. Auth Service maturity

The plan's Section 2 requires the Auth Service and its tenant and user identity
contract to reach Verified maturity.

| Maturity state | Status | Evidence |
| --- | --- | --- |
| Specified, Coded | Yes | Service in `services/auth-service`; unit 51 ledger decision O15 |
| Declared, Reconciled | Yes | Argo applications `auth-service`, `auth-cnpg`, `auth-redis`, and `auth-safeguards` exist |
| Running | Yes | Read-only on 2026-10-03: all four applications Synced and Healthy; CNPG cluster `auth` has 3 of 3 instances ready |
| **Verified** | **No** | `docs/evidence/unit-51/exit-gate-status.md`: verdict NOT PASSED |

The unit 51 exit gate had 13 standard items when the file was last updated on
2026-10-01: 6 met, 4 partial, and 3 open.

- Open: rendered-manifest validation (item 1), the second-sync no-diff check
  (item 12), and the rollback or roll-forward rehearsal (item 13).
- Partial: negative connectivity tests (6), WebAuthn and SAML tests (9),
  deny-wins RBAC proven only in CI (10), and no restore test for the `auth`
  database (11).

Limit: the file was last updated on 2026-10-01 and its items 2 to 7 predate the
latest image. The live read on 2026-10-03 confirms health, not the exit gate.

The ledger (decisions O15, O16, and O20) already bars tenant data from the Auth
database until unit 51's exit-gate evidence exists. Ingestion adds no real
tenant content before Phase IS-8, so that bar does not conflict.

## 2. Does the Auth contract supply the D98 claims

The `UserClaims` structure in `services/auth-service/internal/auth/jwt.go` issues
`sub`, `tenant_id`, `email`, `roles`, `scopes`, `pii_clearance` (an integer),
`iat`, `exp`, `jti`, `iss`, `aud`, and break-glass impersonation fields.

| D98 claim | Auth Service today |
| --- | --- |
| `iss`, `sub`, `tenant_id`, `iat`, `exp` | Present |
| `roles` | Present, but no `classification-approver` or `break-glass-approver` role exists |
| `clearance_level` (five levels) | **Missing.** `pii_clearance` is a different scale with different meaning |
| `department_ids` | **Missing from the token.** Departments exist as stored data with an admin API (`admin_department.go`) |
| `actor_type` (user, service, agent) | **Missing** |
| `max_assignable_level` | **Missing** |
| `model_locality` | **Missing** |
| `revocation_epoch` and a revocation event feed | **Missing.** JTI revocation and an RBAC cache generation (migration 039) exist, which is nearby but is not this contract |

The D98 claims therefore need an additive Auth Service change, which is its own
piece of work with its own tests.

**Token lifetime.** The access token lives about 905 seconds (unit 51 test T8). The
plan refuses claims older than the 5-minute maximum revocation lag. Either the
Auth Service issues shorter-lived tokens for the ingestion audience, or ingestion
checks a live revocation signal. This needs a decision before D16.

## 3. PostgreSQL test role

- **Pattern exists.** The Auth Service CI (`.github/workflows/auth-service.yml`) starts a
  digest-pinned Postgres 16 container and creates an owner role and a non-owner
  runtime role `auth_app`, both `NOSUPERUSER NOBYPASSRLS`, then runs the
  tests as the runtime role. That is the production-equivalent approach the plan
  requires, and it can be copied for ingestion.
- **Not created for ingestion.** There is no ingestion database, role, or CNPG
  declaration yet. D10 creates them.
- **In cluster.** Healthy CNPG clusters `auth`, `main`, and `temporal` exist. Which
  one hosts the ingestion database is not decided.

## 4. D3 import preconditions and authorship

Facts from the source repository (read-only, `git log` and `git shortlog`):

| Finding | Label |
| --- | --- |
| On the service's path, 24 commits come from the `caribrefresh-source` account and 10 from automation accounts named `ci-bot`. No other human account appears. | `VERIFIED` |
| The `caribrefresh-source` commit email matches the owner's email on this session. | `VERIFIED` |
| Many commits carry `Co-Authored-By: Claude` trailers (Claude Sonnet 5 and Claude Opus 5, about 60 trailers across the history of the path). Much of the code was written with an LLM under the owner's account. | `VERIFIED` |
| Elsewhere in that repository other accounts commit, including `gesseld`; none touches the service's path. | `VERIFIED` |

These facts support that the owner's account produced the code. They do not settle
the legal position. The owner must confirm it. A suitable statement:

> I confirm that the commits by the `caribrefresh-source` account in the K3s-HA <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
> repository, including the portions co-authored with Claude models under that
> account, are my work, and that I hold the rights to reuse them in
> Veridex-Platform.

Until the owner gives that statement, authorship stays `ASSUMED` in D3. The
dependency license audit and the other import preconditions in D3 remain open.

## 5. What can start, and what cannot

D9 to D15 (service module, database roles, tenant-scoped transactions, schema, policy
stores, outbox, and finalization) do not call the Auth Service. D16 and EG12 do.

Proposed, for the owner to decide: allow D9 to D15 to start once the import
preconditions in section 4 are met, and gate D16 and EG12 on the Auth Service
reaching Verified and supplying the D98 claims. The plan's Section 2 is worded
as a whole-plan precondition, so this needs an explicit amendment.
