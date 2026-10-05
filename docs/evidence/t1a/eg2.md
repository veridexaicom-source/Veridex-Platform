# T1a EG2: only the lifecycle worker reaches the lifecycle routes

**Result: PASS (integration).** Plan D3. Not yet live: no image with this code
is deployed, and nothing calls these routes today (VERIFIED: no caller in the
repository).

## Checks

| Check | Method | Result |
| --- | --- | --- |
| The real verifier, with a TLS JWKS stand-in: the lifecycle worker is admitted; the heartbeat worker and a same-named ServiceAccount in another namespace get 403; expired, Temporal-audience, user-issuer, unpublished-key, tampered and non-ServiceAccount tokens get 401; JWKS down gets 503 | `TestRequireWorkloadWithTheRealVerifier` | PASS |
| Through the real router: export, transitions and purge refuse the shared API key, the heartbeat worker, the web UI and no credential | `TestLifecycleWriteRoutesAdmitOnlyTheLifecycleWorker` | PASS |
| `active-ids` takes the key or the lifecycle worker; a wrong key is not rescued by a valid token | router and middleware tests | PASS |
| The lifecycle worker's token opens no other `/internal/v1` route (users, customer-ids, admin-user-ids, gate, audit, service-tokens) | `TestLifecycleWorkerReachesNoOtherInternalRoute` | PASS |
| Workload identity off: the routes fail closed (503), key or not | `TestLifecycleRoutesFailClosedWithoutWorkloadIdentity` | PASS |
| Admitted requests run platform-scoped, like the key path (RLS design phase 3a) | middleware tests | PASS |

## Mutation checks (D1-D3)

Each guard was removed in turn, and the suite failed every time (12 of 12).
The guards removed:
- purge back under the shared key;
- no platform scope;
- any workload admitted;
- a wrong key falling through to the token;
- the self identity in the allowlist;
- an admin self role;
- the reason back in the workflow input;
- duplicate offboarding allowed;
- an unversioned provisioning ID;
- a token sent up to its real expiry;
- TLS verification skipped;
- plaintext allowed by config.

The first run caught one gap: the token-expiry guard had no test. A test was added.

## Limitations

- Live proof is EG8.
