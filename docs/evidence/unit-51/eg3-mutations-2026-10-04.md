# Unit 51, plan gate EG3: the ceremony tests fail when their control is removed

**Date:** 2026-10-04 (agent, local; no cluster access).
**Code under test:** `origin/main` `7b51012` (`services/auth-service`).
**Environment:** local Postgres 16 and Redis 7 (the CI image digests), CI roles (`authuser` owner, `auth_app` runtime, no superuser, no `BYPASSRLS`), migrations applied as the owner. Command: `go test -tags integration -count=1 -p 1 ./internal/service -run <tests>`. No `-race` (no C compiler locally; CI runs it).
**Proof class:** integration (mutation). It is not live proof.

## Method

Each mutation changes one control, runs the named tests, and is reverted with `git checkout` before the next. The baseline (all 12 tests of `TestWebAuthnCeremony*` and `TestSAMLACS*`) passed on the same database first, and again after the last revert. The working tree was clean afterwards.

The origin and audience checks belong to the libraries (go-webauthn, crewjam/saml); this service only configures what they accept. So a mutation widens or removes that expectation. It does not edit the library.

## Results

| ID | Control | Mutation | Tests that failed (and only those) | Failure message |
|---|---|---|---|---|
| W1 | WebAuthn relying-party origin | `RPOrigins` also allows `https://evil.test` (in the test's RP config, `webauthn_ceremony_integration_test.go`) | `TestWebAuthnCeremony_RegistrationRefusals/wrong_origin`, `TestWebAuthnCeremony_LoginRefusals/wrong_origin` | "registration accepted tampered input"; "login accepted a wrong origin" |
| S1 | SAML audience | the service provider's entity ID set to the attacker's audience (`sso_service.go` `buildServiceProvider`) | `TestSAMLACS_UnsafeResponses…/wrong_audience` | "an unsafe response was accepted: pair true" |
| S2 | SAML request binding | no expected request ID and IdP-initiated allowed (`sso_service.go` `handleSAMLCallback`) | `TestSAMLACS_UnsafeResponses…/InResponseTo_does_not_match_the_request` | "an unsafe response was accepted: pair true" |
| S3 | State bound to its provider | the `st.ProviderID != provider.ID` check disabled (`sso_service.go`) | `TestSAMLACS_StateFromAnotherProviderIsRefused` | test failed |

Every other case in each run still passed, so each mutation was caught by the case named for that control, not by an unrelated failure.

## Limits

- W1 mutates the test's relying-party configuration, which is what the live service reads from `WEBAUTHN_RP_ORIGIN`. It shows the test detects a widened origin list, not that production's list is narrow; the live T9 and T10 checks cover that.
- The WebAuthn registration refusal cases assert only that registration fails and that no credential is stored, not the reason. W1 still fails the wrong-origin case, but the other registration cases (wrong type, wrong RP ID hash, user not present) were not mutated here.
- Not mutated: signature validation, expiry, issuer, destination and recipient checks, the replay check, and the WebAuthn replay and counter checks. Only the controls the plan names (origin, audience) and two more were run.
- Finding 10 (`exit-gate-status.md`): a SAML assertion with no audience restriction at all is accepted. S1 shows that a wrong audience is refused, not that a missing one is.
- The first baseline attempt ran against a database owned by another session (the test ports were already bound). Those results were discarded and everything above was run again on a database created for this run.
