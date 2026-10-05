# Phase AUTH-1 — Unit 51 Exit-Gate Items 9 and 10: Test Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `COMPLETE` |
| Owner | Daniel Gessel (`gesseld`) |
| Created | 2026-10-04 |
| Last revised | 2026-10-05 (complete: items 9 and 10 verified on image `3f6e398a`; see section 16) |
| Target | netcup production cluster, namespace `veridex-auth`; GitHub Actions for the CI proof |
| Governing decisions | Sequential build plan unit 51 and standard exit gate (`sequential-service-build-plan.md` section 3); unit 51 ledger decisions O15, O16, O20; `docs/evidence/unit-51/exit-gate-status.md` |
| Supersedes | None |

## 1. Objective

Say exactly what "met" means for unit 51 exit-gate items 9 and 10, build the
missing tests, and retain the evidence. Both items are Partial today. Item 9 is
"unit-specific happy, failure, retry, restart and duplicate tests". Item 10 is
"tenant-isolation and authorization tests". The unit 51 text adds "deny-wins RBAC"
and "supported WebAuthn/SAML behavior".

The plan exists because the obvious next step, re-running the in-cluster script,
would not close either item (see section 8.1).

## 2. Preconditions and Dependencies

- Unit 51 items 1 to 8, 11, 12, 13 are met (`exit-gate-status.md`, 2026-10-04).
  Required state for this plan to start: Running.
- Owner decisions Q1 to Q3 in section 8.1 are answered.
- Bitwarden fixture set 15352174 (ledger O20) still exists, or a new set is made
  with `scripts/New-Unit51TestFixtures.ps1` and recorded.
- Break-glass use for each cluster write is authorized by the owner per action.

## 3. Scope

In: D1-D8. Out: changing Auth Service behavior, and the met unit 51 items. Prohibited:
relaxed-schema proof, superuser database writes, and counting config tests as SAML behavior.

### 3.1 In Scope

- A CI test that runs a full WebAuthn registration and login ceremony with a
  software authenticator against the real Auth Service, Postgres and Redis.
- A CI test that runs the SAML assertion-consumer flow against an in-process test
  identity provider, with the unsafe-input cases named in section 8.3.
- An in-cluster check set for WebAuthn and SAML that needs no database write.
- Deny-wins RBAC proof at the level the owner chooses (Q2).
- Explicit retry, restart and duplicate tests for item 9.

### 3.2 Out of Scope

- Item 6 and the other met items; they are closed and are not re-run.
- Ingestion work. The IS-1 entry conditions are tracked in
  `docs/evidence/ingestion/phase-is-1/entry-conditions.md`.
- Changing Auth Service behavior. A defect found by these tests gets its own change.

### 3.3 Prohibited Shortcuts

- Calling an integration test run against a relaxed schema "production proof".
- Writing the production database as a superuser to make an in-cluster test pass,
  other than the one recorded, owner-authorized fixture write in D8 if Q2 chooses it.
- Counting config-validation tests as SAML behavior.
- Marking item 9 or 10 met from the existing T1 to T8 run.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| WebAuthn ceremony CI test | Daniel Gessel | Pull request touching `services/auth-service` | Software authenticator, test Postgres and Redis | Pass or fail in CI | Failed CI check | `NEW` |
| SAML ACS CI test | Daniel Gessel | Pull request touching `services/auth-service` | In-process test IdP | Pass or fail in CI | Failed CI check | `NEW` |
| In-cluster item 9 and 10 run | Daniel Gessel | Owner runs the script | Fixture credentials from Bitwarden | Evidence file | Evidence file marked FAIL | `MODIFIED` |

## 5. Invariants

1. A passing result is proved by the named mechanism, not by an unrelated failure.
   Each negative check records which control refused it.
2. No secret, token or credential appears in any evidence file.
3. Every cluster write is inside the fixture tenants, recorded in the break-glass
   log, and reversed or deleted by the same run.
4. No evidence is reused across an image change: items are re-run on the image under test.

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Software authenticator test helper | test | Daniel Gessel | `services/auth-service/internal/testutil/` | None |
| D2 | WebAuthn ceremony integration test | test | Daniel Gessel | `services/auth-service/internal/service/webauthn_ceremony_integration_test.go` | D1 |
| D3 | SAML ACS integration test with a test IdP | test | Daniel Gessel | `services/auth-service/internal/service/sso_saml_acs_integration_test.go` | None |
| D4 | CI wiring: both tests run in the Auth Service workflow | manifest | Daniel Gessel | `.github/workflows/auth-service.yml` | D2, D3 |
| D5 | In-cluster WebAuthn and SAML read-only checks (T9 to T12) | code | Daniel Gessel | `scripts/Invoke-Unit51InClusterTests.ps1` | D2, D3 |
| D6 | Duplicate, retry and restart tests (T13 to T15) | code | Daniel Gessel | `scripts/Invoke-Unit51InClusterTests.ps1` | None |
| D7 | Deny-wins proof at the level chosen in Q2 | test | Daniel Gessel | `services/auth-service/internal/service/` and, if Q2 chooses it, `scripts/Invoke-Unit51InClusterTests.ps1` | None |
| D8 | Retained evidence and a status-file update for items 9 and 10 | evidence | Daniel Gessel | `docs/evidence/unit-51/` | D4 to D7 |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

WebAuthn registration and login, SAML federated login, and deny-wins RBAC are in
the Auth Service design (unit 51). This plan specifies how each is proved.

### 7.2 Coded

The three features are coded. The proof is not: no test runs a WebAuthn ceremony
(`wave_d_batch4_integration_test.go` says a full ceremony needs a virtual
authenticator), and the SAML tests cover provider-config validation only
(`TestValidateProviderConfig_SAML`). `VERIFIED` by reading the test files on `origin/main`.

### 7.3 Declared

Declared. The Auth Service manifests are under
`kubernetes/applications/auth-service`; WebAuthn is configured there
(`WEBAUTHN_RPID` and `WEBAUTHN_RP_ORIGIN` in `configmap.yaml`).

### 7.4 Reconciled

Reconciled. Argo CD `auth-service` is Synced and Healthy at `fdfeb78d0b5c`
(`exit-gate-status.md` item 3).

### 7.5 Running

Running. Two ready pods, seven ready EndpointSlices (items 4 and 5).

### 7.6 Verified

Verified on 2026-10-05, on image `3f6e398a`, with the evidence in section 16. The WebAuthn counter and SAML audience fixes (#449, deployed by #450) came after the first runs and are proved in CI and by mutation, not live (no fixture WebAuthn credential, no SAML provider).

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| WebAuthn ceremony | Yes | Yes | Yes | Yes | Yes | Yes | `Verified` | Gates EG1, EG3, EG4 |
| SAML federated login | Yes | Yes | Yes | Yes | Yes | Yes | `Verified` | Gates EG2, EG5 (Q1) |
| Deny-wins RBAC | Yes | Yes | Yes | Yes | Yes | Yes | `Verified` | Gates EG6, EG7 (Q2) |
| Retry, restart, duplicate behavior | Yes | Yes | Yes | Yes | Yes | Yes | `Verified` | Gate EG8 |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Findings that shape the plan (all `VERIFIED` by reading `origin/main` and
`exit-gate-status.md` on 2026-10-04):

1. **The existing in-cluster script does not cover items 9 and 10.**
   `Invoke-Unit51InClusterTests.ps1` runs T1 to T8: ForwardAuth, revocation, token
   cutoff, permission revocation, cross-tenant access, connectivity and expiry. It has
   no WebAuthn, SAML or deny-wins test.
2. **No WebAuthn ceremony is tested anywhere, even in CI.** A real ceremony needs a
   software authenticator. D1 builds one (ECDSA P-256, `none` attestation) so the
   test controls the origin and challenge.
3. **SAML is tested only as configuration.** The ACS path (`/auth/sso/{provider_id}/callback`,
   `sp.ParseResponse` in `sso_service.go`) has no test.
4. **No API can create a deny.** The deny-wins integration test sets
   `granted = false` with a superuser seed connection and says "No API sets
   granted = false". Production data can therefore only reach a deny by a direct
   database write. Deny-wins is real code but is reached only through that path.
5. **A live WebAuthn registration is not safe to run.** The registration endpoint requires TOTP to be enabled first (`webauthn.go`, `totp-required`). The fixture users have no TOTP and the only live account with TOTP is the platform superadmin; enrolling a second factor on it is a standing change to the most sensitive account. EG4 was therefore changed on 2026-10-04 from "wrong origin and a reused challenge" to "wrong origin and wrong ceremony type". A reused challenge needs one successful registration, so it is proved in CI by EG1 (`TestWebAuthnCeremony_RegistrationReplayRefused`) against the same code. The owner (Daniel Gessel, `gesseld`) approved this amendment on 2026-10-04, reply "approve the EG4 amendment".
6. **Whether any SAML provider is configured in production is `UNKNOWN`.** Reading
   it needs the database or the admin API. EG5 starts by finding out.

Owner decisions Q1 to Q3 were answered on 2026-10-04 by Daniel Gessel (`gesseld`), reply
"approve the plan with my recommendations": each question takes the recommendation in its row.

Decisions and the recommendation approved for each:

| ID | Question | Recommendation |
| --- | --- | --- |
| Q1 | What does "supported SAML" mean for unit 51? | SAML is supported as "refuses every unsafe assertion and creates no session", proved in CI (D3) and by no-write checks in the cluster (D5). A live federated login needs a real IdP and is deferred until a provider is configured. |
| Q2 | How is deny-wins proved? | CI integration test against the production-equivalent schema and policies (D7), plus one in-cluster check using a single recorded owner write that flips one fixture-tenant permission and flips it back. The alternative, CI only, is cheaper but leaves item 10 without in-cluster proof of this behavior. |
| Q3 | Is a deny-capable admin API intended? | Out of scope here. Record it as a residual risk. If yes, it is its own change with tests. |

### 8.2 State and Data Model

No schema change. The in-cluster checks write only test data inside the O20
fixture tenants: a WebAuthn credential for a fixture user (deleted at the end through
`DELETE /v1/user/mfa/webauthn/credentials/{id}`) and, only if Q2 chooses it, one
`granted` flag on a fixture permission, restored by the same run.

### 8.3 API and Event Contracts

Endpoints under test: `/v1/user/mfa/webauthn/register/{begin,finish}`,
`/auth/mfa/webauthn/{begin,finish}`, `/auth/sso/{provider_id}/{login,callback}`,
`/v1/rbac/check` and ForwardAuth.

SAML negative cases (D3): unsigned assertion, tampered signature, wrong audience,
expired `NotOnOrAfter`, `InResponseTo` that does not match the stored request, a
replayed response (the state is consumed once), and a response for another provider.
Each must return a refusal and create no session.

WebAuthn negative cases (D2): wrong origin, reused challenge, expired challenge,
credential of another user, and an assertion with a lower signature counter.

### 8.4 Transactions, Idempotency, and Ordering

Item 9's three terms, defined so each has one test:

- **Duplicate:** a replayed WebAuthn challenge, a replayed MFA code, and a replayed
  refresh token are each refused the second time (T13).
- **Retry:** the init `migrate` container re-runs on every rollout; it must apply
  nothing and succeed. Existing evidence: the item 13 rollouts. T14 reads the
  migrate logs of the current pods and checks "applied successfully" with no new version.
- **Restart:** an access token minted before one pod is deleted is still accepted by
  the other pod and by the replacement (T15). This deletes one pod, a break-glass
  write; the disruption budget allows one.

### 8.5 Runtime and Capacity Model

Each in-cluster run logs in about a dozen times. The shared per-account login
budget means the script must not be re-run in a loop. `count/pods` is 9 of 16; T15
adds one replacement pod.

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A test step fails midway | A fixture credential or flag may remain | Script exits non-zero and lists leftovers | Owner | Cleanup block runs in `finally`; leftovers named in the evidence | Any leftover |
| Login budget exhausted | None | 429 on login | Owner waits for the window | Do not loop | Not applicable |
| T15 pod deletion leaves one pod not ready | Deployment below desired | Service keeps one endpoint | Argo CD and the Deployment | Item 13 abort rule: revert through Git | Zero ready endpoints |
| In-cluster WebAuthn test cannot reach the RP origin check | None | Test reports FAIL with the reason | Owner | Run D2 first; fix the helper | Not applicable |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Auth Service error rate during the run | No 5xx caused by the test inputs | Pod logs, counts only | Existing `auth-service` rule group | Existing |
| MFA failure counters rise on negative cases | Counters increase by the number of refused attempts | `mfa_metrics.go` counters through `vm-readonly` | Existing | Existing |

## 11. Security and Privacy

- Authentication and authorization: every negative case must be refused by a named
  control, and the evidence records which.
- Tenant isolation: unchanged; the cross-tenant tests of item 10 stay as they are
  (T6a and T6b passed on 2026-10-01). EG9 re-runs them on the image under test.
- Network/workload identity: not changed.
- Secrets/encryption: fixture credentials stay in Bitwarden and are never printed;
  the agent runs no credential-decoding step.
- Data/PII: fixtures only; no real tenant data.
- Abuse controls: login budget respected; no loops.
- Audit/custody: every cluster write has a row in the break-glass log.

## 12. Migration and Compatibility

- Current-to-target transition: add tests, then extend the script. No behavior change.
- Database evolution: None.
- Mixed-version behavior: tests run on the live image only.
- API/event compatibility: unchanged.
- Backfill and reconciliation: Not applicable.
- Cutover and point of no return: None. The only irreversible step would be a leftover
  fixture credential, which the cleanup block removes.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | A full WebAuthn registration and login ceremony succeeds against the real service and database | D2 and D4: the Auth Service CI workflow | integration | Registration and login pass; counter increases | D1, D2, D4: CI run, 90-day artifact |
| EG2 | Every SAML negative case in section 8.3 is refused and creates no session | D3 and D4: the Auth Service CI workflow | integration | All cases refused; zero sessions | D3, D4: CI run |
| EG3 | Both tests fail when the control is removed | Mutation: disable the origin check, then the audience check | integration | Each mutation is caught | D1, D2, D3: CI log of the mutation runs |
| EG4 | The live WebAuthn relying-party configuration refuses a registration for the wrong origin and for the wrong ceremony type, for those reasons, and stores no credential | T9 and T10 | live_runtime | Both refused with the reason named; credential count unchanged | D5: `docs/evidence/unit-51/` |
| EG5 | The live service refuses an unsigned and a malformed SAML response and a login for an unknown provider, with no session and no 5xx | T11 and T12, preceded by reading whether a provider exists | live_runtime | All refused; provider status recorded | D5: `docs/evidence/unit-51/` |
| EG6 | A permission flipped to deny is an explicit deny and flipping back restores the allow | D7 CI test against the production-equivalent schema | integration | Reason is `explicit deny for <resource>:<action>`; restored | D7: CI run |
| EG7 | The same deny-wins behavior holds in the live service (only if Q2 chooses it) | One recorded owner write on a fixture permission, then `/v1/rbac/check` | live_runtime | Explicit deny, then allow after the restore | D7: `docs/evidence/unit-51/` |
| EG8 | Duplicate, retry and restart tests pass | T13 to T15 | live_runtime | All pass; no restart during T13 and T14 | D6: `docs/evidence/unit-51/` |
| EG9 | T1 to T8 pass again on the image under test | `Invoke-Unit51InClusterTests.ps1` | live_runtime | 11 of 11 | D8: `docs/evidence/unit-51/` |
| EG10 | The status file records items 9 and 10 with the image digest and commit | Edit `exit-gate-status.md` | static | Rows cite the evidence files | D8: the status file |

All mandatory Exit Gates must pass before closure. Each gate must advance or
validate a maturity state and must not report a lower proof class as a higher
one.

## 14. Rollback

### 14.1 Triggers and Authority

A test that damages state, or any zero-endpoint event during T15. Authority: the owner.

### 14.2 Application and GitOps Reversal

Test code and CI wiring revert with `git revert`. No manifest changes the service.

### 14.3 Database and Data Handling

The cleanup block deletes the fixture credential and restores the flag. If it
cannot run, the owner removes the named items from the fixture tenant.

### 14.4 Event, Workflow, and Object Handling

Not applicable: no events, workflows or objects are written.

### 14.5 Rollback Verification

Read-only: no fixture credential remains, the permission flag equals its starting
value, two ready pods, `count/pods` back to its starting value.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| No live federated SAML login until a provider exists (still true 2026-10-05: 0 providers) | Medium | SAML refusal proved in CI and live; an assertion with no audience is now refused (#449) | Daniel Gessel | Before any SAML tenant is enabled | Unit 51 follow-up |
| No API creates a deny (Q3) | Medium | Decided 2026-10-04: no deny-capable API for now, accepted. A deny is reachable only by a direct database write, which T16 proved works live | Daniel Gessel | Revisit if a product need appears; a deny API is its own change with tests | None |
| Both replicas share one node (soft spread) | Closed | Fixed 2026-10-04 by a hard spread rule (#443), live; evidence `auth-service-spread-scheduler-test-2026-10-04.md` | Daniel Gessel | Done | Unit 51 closure |
| Item 9 and 10 evidence depends on one operator's fixtures | Closed | The O20 cleanup removed fixture set 15352174 on 2026-10-05 (`fixture-cleanup-20261005T072139Z.txt`); a later live re-run needs a new set and its own authorization | Daniel Gessel | Done | None |
| The WebAuthn counter and SAML audience fixes (#449) are not proved live | Low | CI integration tests and six mutations, each caught; live refusals T9 to T12 still pass on the new image | Daniel Gessel | Before a WebAuthn credential or a SAML provider exists on any tenant | Unit 51 follow-up |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CI: WebAuthn ceremony (PR #415) and SAML ACS (PR #417) integration tests, Auth Service workflow | EG1, EG2 | integration | see the PRs | Not applicable | CI Postgres 16 and Redis 7 | 2026-10-04 | `PASS` |
| `docs/evidence/unit-51/eg3-mutations-2026-10-04.md` | EG3 | integration (mutation) | `7b51012` | Not applicable | local, no cluster | 2026-10-04 | `PASS` (four mutations, each caught) |
| `docs/evidence/unit-51/live-items-9-10-20261005T023042Z.txt` (earlier runs on older images are history) | EG4, EG5, EG8 | live_runtime | `04fc1b77599c8cef53559cd900301681b9bb7ca5` (owner checkout; scripts identical to main) | `sha256:3f6e398a7355308ab821bd12b6695dc52441ebf6059f794812d6351953c8df9d` | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | 2026-10-05 02:30Z | `PASS` (10 of 10) |
| CI: deny-wins as the non-owner runtime role (PR #419) | EG6 | integration | see the PR | Not applicable | CI Postgres 16 | 2026-10-04 | `PASS` |
| `docs/evidence/unit-51/in-cluster-t1-t8-t16-20261005T060534Z.txt` (the 2026-10-04 run on `29af7a62` is history) | EG7, EG9 | live_runtime | `04fc1b77599c8cef53559cd900301681b9bb7ca5` (owner checkout; scripts identical to main) | `sha256:3f6e398a7355308ab821bd12b6695dc52441ebf6059f794812d6351953c8df9d` | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | 2026-10-05 05:49Z to 06:05Z | `PASS` (13 of 13) |
| `docs/evidence/unit-51/exit-gate-status.md` | EG10 | static | `main` at merge | `sha256:3f6e398a7355308ab821bd12b6695dc52441ebf6059f794812d6351953c8df9d` | Not applicable | 2026-10-05 | `RECORDED` (items 9 and 10 met; unit 51 closed 2026-10-05) |

Evidence must be immutable or content-addressed, contain no secrets or tenant
data, and state its limitations.
