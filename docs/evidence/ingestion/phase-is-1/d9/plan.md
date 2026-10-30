# D9 short plan: ingestion service module and configuration

| Field | Value |
| --- | --- |
| Unit | D9 of the Enterprise Ingestion Service plan (`docs/Engineering Documents/enterprise-ingestion-service-plan.md`; phase file `docs/Engineering Documents/enterprise-ingestion-service-plan-phases/is-1.md`) |
| Tier | **A**. The config carries database, Redis, service-key, issuer and audience settings (auth and secrets). The Reviewer may raise the tier, never lower it. Process: operating guide 2A. D9 is not in the app lane: `go.mod`, `go.sum`, `.golangci.yml` and `Makefile` are on the guide 2B.1 never-in-the-lane list |
| Author, model | Planner function (guide 1A), Claude Sonnet 5.5, model id `claude-sonnet-5-5`, 2026-10-30. Guide 2A replaces the Opus-only planner rule |
| Authority | Rows O147 (reuse and authorship) and O148 (D9 to D15 may start before the Auth D98 deploy; D16, EG12, Running and Verified wait for it). Source pin `2f269e8a5edc5853827a071a7cc40a6f71b36a6b`, tree `17437520978f` for `services/ingestion-service` |
| Maturity claimed | Coded only. Declared, Reconciled, Running and Verified stay empty |

## 1. Scope and exclusions

**In:** `services/ingestion-service/` as a buildable Go module: `go.mod`, generated `go.sum`, `internal/config/config.go`, `cmd/server/main.go`, `.golangci.yml`, `Makefile`, tests next to the code, and a two-line `.gitignore` (`bin/`, `coverage.out`; it is not in the D3 inventory, and nothing ignores those paths today, so the owner accepts it with this plan). The server has two routes and a metrics listener. Uploads stay inactive.

**Out:** Dockerfile (D79), manifests (D77), database roles and migrations (D10 to D12), auth and service-identity clients (D16), metrics, tracing, error contracts and request logging (D17), uploads, scanning, Temporal, File Manager, any change under `.github/` in the D9 code PR, and any claim of Declared or later.

## 2. Assets and trust boundaries

| Asset or boundary | Handling in D9 |
| --- | --- |
| `DATABASE_URL`, `REDIS_URL`, `INTERNAL_SERVICE_API_KEY` (secret-bearing; URLs may hold passwords) | Typed `config.Secret`. It renders `[redacted]` through `String`, `GoString`, `Format`, `MarshalJSON`, `MarshalText` and `slog.LogValuer`. Startup logs a fixed list of non-secret fields, never the struct. Errors name the key, never the value. `Secret.Value()` is the only way out |
| `ISSUER`, `AUDIENCE`, `JWKS_URL`, `AUTH_SERVICE_URL` (decide which tokens D16 trusts) | Required, no defaults. D9 does not verify tokens. It only refuses a config that would let D16 trust the wrong thing |
| App listener (`PORT`, unauthenticated) | Exactly `GET /healthz` (fixed body) and `GET /readyz` (503 until D17 wires dependency checks: fail closed). No other route. No auth middleware yet, because no protected route exists |
| Metrics listener (`METRICS_PORT`, unauthenticated, separate port) | `/metrics` only, default registry (Go and process metrics, no tenant labels; D17 owns cardinality). Never mixed with the app mux. Exposure policy is D77/D79, so nothing is exposed by D9 |
| Process environment | Untrusted input to `Load`. Unknown variables are ignored. None can add a route or a flag |

## 3. Current state, blast radius, failure modes

- **Current state (VERIFIED, `ls services/` and `ls -a kubernetes/applications/ingestion-service/` on this branch):** no `services/ingestion-service/`; the manifests folder holds only `.gitkeep`. No workflow covers the service. The maturity register has no row for it.
- **Blast radius:** none live. A new undeployed folder. It touches no cluster, database, secret, Argo CD path or existing service.
- **Failure modes:** invalid or blank config exits 1 before any listener opens and names the key only. A port already in use, or `PORT` equal to `METRICS_PORT`, exits non-zero (the source only logged a metrics bind failure and kept serving). On SIGTERM the process waits for both servers to finish draining before it exits (the source `main` returned as soon as `ListenAndServe` returned `ErrServerClosed`, which cut in-flight requests; VERIFIED by reading `cmd/server/main.go` at the pin). A drain past `SHUTDOWN_TIMEOUT` closes forcibly and exits non-zero.
- No stateful component and no Section 12 trigger is touched, so no recovery test is needed beyond rollback.

## 4. File-by-file port table

Each ported file's commit message carries `Source: <path> @ 2f269e8a (blob <prefix>)` (import precondition 6). Blobs: `go.mod` `127002789b63`, `config.go` `94c8c2ced947`, `main.go` `e6254fc51f13`, `.golangci.yml` `4ea343319381`, `Makefile` `2ca97de86c40`.

| File | Decision | Result and how each trap is resolved |
| --- | --- | --- |
| `go.mod` | ADAPT | Module `github.com/veridexaicom-source/veridex-platform/services/ingestion-service`, `go 1.26.0`. Direct deps are only what D9 imports: `chi/v5 v5.2.1`, `envconfig v1.4.0`, `prometheus/client_golang v1.20.5` (all in the 2026-10-26 audit at these versions). Tests use only the standard library. Not carried: pgx, rueidis, jwx, gobreaker, otel, temporal, uuid, x/sync, x/time (each arrives with its deliverable). After `go mod tidy`, diff the `module@version` list in `go.sum` against the audit table in `source-provenance.md`. Any entry not in it gets its licence read before the commit (precondition 2) |
| `go.sum` | REJECT | `go mod tidy`, never copied |
| `internal/config/config.go` | ADAPT | Kept: `PORT`, `METRICS_PORT`, the three timeouts, `DATABASE_URL`, `DATABASE_MAX_CONNS`, `REDIS_URL`, `AUTH_SERVICE_URL`, `JWKS_URL`, `JWKS_TTL`, `AUDIENCE`, `ISSUER`, `INTERNAL_SERVICE_API_KEY`. **Issuer:** the old default hostname is removed; `ISSUER` is required and blank is refused. **Audience:** `AUDIENCE` is required and must equal `ingestion` exactly (no trimming, no case folding; the Auth Service refuses that audience for itself, so the two stay a matched pair). **Blank values:** `envconfig` `required` accepts `KEY=""`, so `Load` also refuses blank required strings (the auth-service pattern). **`RetireGate1Bus`** and its comment: dropped. **`FILE_MANAGER_URL`:** left out entirely (no File Manager packet; D42 is deferred); D42 adds it as its plan decides. **Service key:** carried (the brief allows it) but only as `Secret`; its mechanism stays open for D16/D69. **Database URL:** one field; no owner-role or migration URL; D10 decides the non-owner rule. **Scanner:** `CLAMD_*` and the 90-second bound check move to the scanner deliverable (D30 per the brief; D35 owns the client). **Temporal:** `TEMPORAL_*` move to D46/D47. **New bounds:** ports 1 to 65535 and different from each other; timeouts above zero and at most 5m; `DATABASE_MAX_CONNS` 1 to 100; `JWKS_TTL` 1m to 1h; URL fields must parse, use `http` or `https`, and carry no userinfo. Defaults are only: `PORT=8080`, `METRICS_PORT=9090`, `SHUTDOWN_TIMEOUT=15s`, `READ_TIMEOUT=30s`, `WRITE_TIMEOUT=60s`, `DATABASE_MAX_CONNS=10`, `JWKS_TTL=5m`. Every secret field is a string, so an `envconfig` conversion error cannot echo it. `url.Parse` errors quote the raw URL, so they are never wrapped |
| `cmd/server/main.go` | ADAPT | A testable `run(ctx, cfg, listeners)` plus a thin `main`: load config, start both servers, `signal.NotifyContext`, wait for drain. Dropped: Postgres, Redis, Temporal, ClamAV, circuit breaker, auth client, JWT, and the ingestion, admin, quarantine and internal-document routes; the OpenAPI and Swagger routes (rejected asset); `RealIP` (trusts spoofable forwarding headers; D16/D17 decide proxy trust); chi `Logger` (D17). Kept: `RequestID`, `Recoverer`, `Timeout`. The server sets `ReadHeaderTimeout`, `MaxHeaderBytes` and the config timeouts. The source comment at line 227 that names the old public hostname is not carried, and the old route commentary goes with the routes |
| `.golangci.yml` | ADAPT | Byte-identical to `services/auth-service/.golangci.yml` (VERIFIED: both are blob `4ea343319381`), so it needs no edit |
| `Makefile` | DEFER, decided now | Auth-service layout minus `migrate` and minus `docker-build` (no Dockerfile until D79). `lint` does not end in `\|\| true`, so findings fail it (a local target; CI runs `go vet`, section 6). `bin/` and `coverage.out` are ignored by the `.gitignore` above |

## 5. Abuse cases and named tests (static, then unit, then adversarial)

Static and build: `go mod tidy -diff` clean, `gofmt -l` empty, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, and `python -I scripts/lint-provider-drift.py` with no blocking finding.

| # | Abuse case | Named test | Pass condition |
| --- | --- | --- | --- |
| A1 | Required key missing, `""` or only spaces | `TestLoad_RequiredMissingOrBlank` | Each of the 7 required keys fails; the error names the key, not the value |
| A2 | Audience other than `ingestion` (`""`, `Ingestion`, ` ingestion `, `auth-service`, `ingestion,x`) | `TestLoad_AudienceMustBeIngestion` (**PG-1**) | All refused; exactly `ingestion` loads |
| A3 | Issuer unset or blank; a hidden default | `TestLoad_IssuerRequiredNoDefault` (**PG-2**) | Unset and blank are refused with every other key valid; the source holds no issuer literal (the provider-drift lint also checks) |
| A4 | Secret disclosure | `TestSecret_NeverRendered`, `TestLoad_ErrorsDoNotEchoValues`, `TestStartup_LogsNoSecret` | A canary in each secret field, with other fields invalid, never appears in `%v`, `%+v`, `%#v`, `%s`, `json.Marshal`, `slog` JSON output or any `Load` error |
| A5 | Credentials in a URL field, bad scheme, bad port, bad duration | `TestLoad_RejectsBadValues` | Refused, value not echoed; the defaults table equals the list in section 4 |
| A6 | Environment turns on an upload or other route (for example `UPLOAD_ENABLED`, `RETIRE_GATE1_BUS=true`) | `TestRoutes_ExactSetAndEnvCannotAdd` | `chi.Walk` yields only `GET /healthz` and `GET /readyz`; `POST /healthz` and any other path return 405 or 404 with a fixed body |
| A7 | Wrong listener exposure | `TestListeners_Separated` | `/metrics` on the app port is 404; `/healthz` on the metrics port is 404 |
| A8 | Spoofed forwarding header; slow or oversized headers | `TestServer_NoForwardedTrust`, `TestServer_Hardened` | `X-Forwarded-For` does not change what handlers see; `ReadHeaderTimeout` and `MaxHeaderBytes` are set |
| A9 | Shutdown and bind failures | `TestRun_DrainsInflightOnShutdown`, `TestRun_MetricsBindFailureIsFatal`, `TestLoad_PortsMustDiffer` | An in-flight request completes after cancel; a taken metrics port makes `run` return an error |

**Protected gates touched.** No existing gate test is changed. PG-1 (A2) and PG-2 (A3) are named as auth-category protected tests. Assertion: no `AUDIENCE` other than exactly `ingestion`, and no unset `ISSUER`, ever loads. Threshold: 100% of the listed cases, plus a mutation check (remove the check and the test must fail). The classification is ASSUMED, and the Reviewer may widen it. Under guide 2A.4 the owner's approval of this plan is the specification; an independent gate-test implementer (not the builder, Reviewer or Security Reviewer) writes PG-1 and PG-2 from these lines; the Security Reviewer approves them. The builder writes A1 and A4 to A9.

## 6. CI test job: decision

No workflow covers `services/ingestion-service`, the guide 2B.7 list does not name it, and D9 is done only when `go build`, `go vet` and `go test -race` are green in CI. A workflow under `.github/` needs the owner's OK before any branch is pushed (AGENTS.md Section 12) and the owner's merge.

**Recommended (option 1): a separate small workflow PR that the owner merges before D9's PR is marked ready.** The file is `.github/workflows/ingestion-service.yml`, modelled on `auth-service.yml` and `nats-jetstream.yml`: `permissions: contents: read`, no secrets, no publish job, no service containers (D10 adds PostgreSQL in its own PR), the same pinned `checkout` and `setup-go` commit SHAs, `go-version-file` pointing at the module's `go.mod`, draft PRs skipped, and one job named `Test (tidy, fmt, vet, unit -race)` that runs `go mod tidy -diff`, `gofmt -l`, `go vet ./...` and `go test -race -count=1 ./...`. In this first PR the workflow file is not in its own `pull_request` paths, so it does not run (and fail) before a `go.mod` exists. It triggers on `services/ingestion-service/**`, so D9's PR is its first run. The workflow PR is Tier A by path, carries its own short plan in its description, gets an independent Reviewer and Security Reviewer, and is written by a different session from D9's builder.

Option 2, add the steps to `ci.yml`: edits a required workflow, wider blast radius; rejected. Option 3, wait for a different route to CI: no benefit.

**Dependency.** D9 is built and reviewed on the approved plan without the workflow, but its PR is not marked ready, and Coded is not claimed, until the job has run green on the D9 head commit (quote each step's conclusion, never "skipped"). After D9, an agent cannot merge lane PRs for this folder until guide 2B.7 names its job. That is a later Tier A guide change, not a D9 dependency, and the lane already excludes `go.mod` and `Makefile`.

## 7. Owner authorizations and ledger

None for D9: no cluster, database, secret, credential or tenant-data access, no mutation, no Section 12 action. The plan approval (guide 2A.3) is not an authorization. Separate owner acts are the OK to push the workflow branch, the merge of the workflow PR and the merge of the D9 PR (Tier A). No ledger row is needed.

## 8. Rollback and evidence

Rollback: revert the D9 merge commit. It is undeployed code with no data, migration or manifest, so there is nothing to restore. The workflow PR reverts the same way. Evidence goes in `docs/evidence/ingestion/phase-is-1/d9/evidence.md` (commands, test output, the CI run, the PG-1 and PG-2 mutation checks, the licence diff, reviewer verdicts), plus a new maturity-register row for the ingestion service with Coded only.

## 9. Open questions for the owner

1. OK to push a `.github/` workflow branch (section 6), with that PR at Tier A by path?
2. Accept the added `services/ingestion-service/.gitignore`?
3. Carry `INTERNAL_SERVICE_API_KEY` now, as this plan does, or leave it to D16/D69?
4. Keep `AUDIENCE` as an environment variable that must equal `ingestion` (this plan), or make it a constant with no variable?
