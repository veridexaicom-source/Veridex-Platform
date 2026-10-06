# OIDC single sign-on: verification (2026-10-06)

**Result: every rule in `docs/architecture/oidc-sso.md` passes its automated
tests, and every guard tested by mutation was caught. Not verified live:** no
sign-in through a real IdP has been done, and none can be until auth-service
has a public route (gap G1).

- **Code:** `main` `e939432`, plus this change: tests and docs only, no
  behavior change.
- **Environment:** local Docker, this session's own containers: PostgreSQL 16
  and Redis 7 at the CI digests, plus Mailpit, on ports 55432/56379/58025/51025.
- **Database:** migrated as the non-superuser owner, exactly as CI does.
- **Not run with `-race`:** there is no C compiler on this machine. CI runs
  `-race`.

## Suite

| Step | Result |
| --- | --- |
| `go mod tidy -diff` | pass |
| `go vet ./...`, `go vet -tags integration ./...` | pass |
| Unit tests (all 18 packages) | pass |
| Integration tests (all 18 packages) | pass |
| OIDC/SSO tests, verbose (`-run 'OIDC\|SSO\|ClientSecret\|ValidateProviderConfig\|WithClientSecretKeys\|ParseSSOSecretKey'`) | 40 top-level PASS, 0 FAIL, 0 SKIP |

One integration test needed a second run.
`TestPhase13c_Invite_MigrationDownHandlesInvitedRowsDeterministically`
connects to `localhost:15432` directly and ignores `TEST_DATABASE_URL`.

- It failed while nothing listened there.
- It passed when re-run against this session's own container on 15432.

This is a test-harness finding: on a machine where another session's
container holds 15432, the test creates its scratch database there.

## New tests in this change

| File | Tests |
| --- | --- |
| `internal/service/sso_oidc_verify_integration_test.go` | ID token integrity (6 cases); state single-use and provider-bound; state cannot cross to another tenant's provider on the same IdP; code injection fails PKCE; missing callback parameters (5 cases); account rules (provisioning; suspended, inactive and invited accounts refused; no cross-tenant match); provider lifecycle (disabled, deleted, tenant-bound admin operations) |
| `internal/router/sso_route_test.go` | Admin SSO routes need a JWT, then platform admin; the login and callback routes are public |
| `internal/testutil/oidcidp` | A `SignWithForeignKey` option for forged-signature tests |

## Mutation checks

Each guard was removed in turn, and a named test had to fail.

| Date | Guard removed | Caught by |
| --- | --- | --- |
| 2026-10-06 | `AdminGuard` on the admin group | `TestSSOAdminRoutesNeedPlatformAdmin` |
| 2026-10-06 | ID token signature check | `TestOIDCVerify_IDTokenIntegrityIsEnforced/signed_by_a_key…` |
| 2026-10-06 | Audience check | `…/audience_is_another_client` |
| 2026-10-06 | Expiry check | `…/expired` |
| 2026-10-06 | Issuer check | `…/issuer_is_not_the_configured_issuer` |
| 2026-10-06 | State bound to its provider | `TestOIDCVerify_StateCannotCrossToAnotherTenantsProviderOnTheSameIdP` |
| 2026-10-06 | Empty email refused | `…/empty_email` |
| 2026-10-05 (#474) | 10 guards: empty secret at exchange, row-bound AAD, issuer change, strict config, https issuer, pre-redirect secret check, key version, SAML secret, compare-and-set, AAD (integration) | the `TestOIDCSecret_*` and unit tests |
| 2026-10-05 (#488) | 5 guards: nonce check, nonce-less state, `email_verified` check, loose `email_verified`, nonce sent to the IdP | the `TestOIDCClaims_*` tests |

The state-binding mutant at first survived. The first cross-provider test
used a different IdP, which refused the code on its own. The test was
rewritten so the state binding is the only defense: another tenant's
provider, on the same IdP and client. It then failed as it should.

## Live state (read only)

| Check | Result | Source |
| --- | --- | --- |
| Argo CD `auth-service` | Synced/Healthy | `kubectl` read-only, 2026-10-06 |
| Pods | 2/2 on `66e0a62f` (contains #474 and #488) | same |
| Schema and RLS | version 41; O16 audit 11 PASS | `../unit-51/o16-live-audit-20261006T113048Z.txt` |
| `SSO_SECRET_KEY_HEX` | from `auth-sso-key` | Deployment spec |
| Public route to `/v1/auth/sso/*` | **none**: no IngressRoute or Ingress for `api.veridexeai.com` | `kubectl get ingressroute,ingress -A` |

## Behaviour found by probes (now spec gaps)

Two probe tests were run and then removed, so they would not lock the
behaviour in.

| Probe | Observed | Spec gap |
| --- | --- | --- |
| A login started, then the provider disabled, then the callback | The callback **succeeded** | G2 |
| The tenant's `status` set to `suspended`, then sign-in | Sign-in **succeeded**. No code path checks the tenant's status (search of `internal/`) | G3, platform-wide |

## Not checked

- A sign-in through a real IdP (Okta, Google, Entra); blocked by G1.
- Behaviour under `-race`, locally.
- Load, rate-limit and abuse behaviour (G4 says there is no limit).
- The SAML protocol rules; they are covered by `TestSAMLACS_*` and are not part of this specification.
