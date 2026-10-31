# D9 plan revision 2: finding resolutions

Planner function, Claude Opus 5.5 (`claude-opus-5-5`), 2026-10-30. Maps each finding of plan review pass 1 on PR 777 (head `b58a5fd2e6bcdd52fddf9342aaae693973e996ce`) to `plan.md`. This is the author's claim, not a closure: a finding closes only by the raising role's confirm pass.

## Medium findings

| Finding | Resolved in | How |
| --- | --- | --- |
| S1-01, R1-01 | Header Tier row, 3, 7 | D9 is treated as the `auth/secrets` trigger. Section 3 holds the Section 12 items, section 7 the authoring authorizations and the merge, and A9 plus section 8 the recovery test and rollback rehearsal |
| S1-02, R1-02 | 6, Sequence | The D9 PR leaves GitHub draft first, so `ready_for_review` runs the job on the head. CI comes before the orchestrator's Ready step and review. No `workflow_dispatch` |
| S1-03, R1-04 | 7 | The OK is typed in the session that pushes the workflow branch. The recorded "yes" carries nothing |
| S1-04 | 2, 4 Config rules, A3, A5 | Fields are named per rule. A non-empty pinned host is required. `ISSUER` is pinned. `ISSUER=evil.example` with `JWKS_URL=http://evil.example/jwks` is a named refused case on both keys. Token verification stays with D16 and EG12, and section 2 says so |
| S1-05 | 4 Secret, A4 | Shape, loading and the limit of the claim are named. A4 adds the unexported-field case |
| S1-06 | 5 | A1 auth keys (PG-3), A4 (PG-4), the trust-URL part of A5 (PG-5) and A6 (PG-6) are protected, each with an assertion, threshold and mutation. A8 (PG-7) is added too. A4 lists the verbs, and `Format` covers every verb |
| S1-07 | 4 server table, A8 | Both servers are named with values, and `TestServer_Hardened` asserts them on both |
| R1-03 | A8 | `TestServer_NoForwardedTrust` reads `newAppRouter().Middlewares()`, so adding `RealIP` fails it. Removing a server field fails `TestServer_Hardened` |
| R1-05 | 3, 4 Server rules, A9 | Binding is in the named `listen`. Named tests cover drain past timeout, either port taken and failure after start in each direction |

## Low and info findings

| Finding | Status | Where or why |
| --- | --- | --- |
| S1-08 | Fixed, one part deferred | The `gofmt` output check and `go build` are in the job. Own-path gap: D10's workflow change adds the path, because with no `go.mod` the job would fail on the workflow PR |
| S1-09 | Fixed | Same as R1-05 |
| S1-10, R1-13 | Fixed | "The brief" is gone. Sources are the master plan table, threat S3, reuse-matrix R10 and the owner's quoted answer |
| S1-11, R1-06 | Fixed | Specified and Coded, with the row's scope named |
| R1-07 | Fixed | Each URL rule lists its fields. `ISSUER` is outside them. A5 and A5b hold valid and invalid cases |
| R1-08 | Fixed | Same as S1-05 |
| R1-09 | Fixed | Protected files named, with their own helpers |
| R1-10 | Fixed | Section 8: the evidence precedes review, verdicts stay as comments, and the CI run binds to the last code commit. Head E's checks are read on the PR |
| R1-11 | Fixed, one part left | The job steps equal section 5, and provider drift runs in `ci.yml`. Left: no `golangci-lint` in CI. No service runs it there, so adding an action is a separate choice; `make lint` output goes in the evidence |
| R1-12 | Fixed | Section 9 is removed. The answers and assumptions are in section 7 |
| R1-14 | Fixed | Authority row and hand-over state O148's D17 line |
| R1-15 | Left over target | About 2,460 words, against revision 1's 2,129. The fixes add rules and tests the findings ask for. Verification notes moved here to limit it |
| R1-16 | Fixed | Hand-over |

## Verification notes

- **Probe,** scratch module outside the repository, `envconfig v1.4.0`, chi `v5.2.1`, Go 1.26.4. VERIFIED: an unset `required` `Secret` is refused; blank is accepted, hence the check by name; `Decode` fills the value; `*envconfig.ParseError` quotes the value and gives `KeyName` through `errors.As`. No canary appeared under 16 `fmt` verbs, `slog` text or JSON, or `json.Marshal`, for exported, unexported, slice and map fields. `url.Hostname()` is empty for `https://`, `https:///x` and `http:foo`. A handler wrapped with `Mux.Middlewares().Handler` keeps `RemoteAddr` without `RealIP`, and it changes with `RealIP`.
- **Issuer pin:** the Auth Service signs with its `ISSUER`, including the ingestion exchange (`services/auth-service/internal/service/ingestion_exchange.go:172`); the live value is in the configmap. `ansible/inventory/staging/hosts.yml` has no hosts, so one value fits. DOCUMENTED only: a pin means any later domain change edits code.
- **Trust hosts:** stricter than the temporal-worker rule (`services/temporal-worker/internal/config/config.go:147`), which accepts any `.svc` suffix: any namespace can create such a name. The in-cluster key path is used today (`gitops/vendor/temporal/values.yaml:84`). UNKNOWN: whether the public host serves `/.well-known/jwks.json` through Traefik; D77 picks the value.
- **Values not from the source:** `ReadHeaderTimeout` 5s follows `services/temporal-worker/cmd/worker/main.go:66`. `MaxHeaderBytes` 16 KiB is this plan's choice (Go's default is 1 MiB). Other server values are from `cmd/server/main.go` at the pin, lines 237 to 242 and 294 to 299.
- **CI:** no workflow names `golangci`. `lint-provider-drift.py` runs at `.github/workflows/ci.yml:90`. That a `pull_request` run reads the workflow from the merge ref is DOCUMENTED (GitHub), not tested here.
- **Rejected:** `ci.yml` steps (wider blast radius on a required workflow); a step that skips when `go.mod` is missing (a skip could read as green).
