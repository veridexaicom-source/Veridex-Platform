# D9 short plan: ingestion service module and configuration

| Field | Value |
| --- | --- |
| Unit | D9 of the Enterprise Ingestion Service plan (`docs/Engineering Documents/enterprise-ingestion-service-plan.md`) |
| Revision | 2, 2026-10-30, fixes plan review pass 1 of PR 777. Finding map and verification notes: `revision-2-resolutions.md`. Previous: `b58a5fd2e6bcdd52fddf9342aaae693973e996ce` |
| Tier | **A**, and an `AGENTS.md` Section 12 `auth/secrets` trigger: D9 writes the issuer, audience and secret handling that D16 relies on. Higher reading taken (Section 0). Process: guide 2A. Not in the app lane: `go.mod`, `go.sum`, `.golangci.yml` and `Makefile` are on the guide 2B.1 list |
| Author, model | Planner function, Claude Opus 5.5, `claude-opus-5-5`. Revision 1: Claude Sonnet 5.5 |
| Authority | Rows O147 (reuse) and O148 (D9 to D15 may start before the Auth D98 deploy; D16, EG12, Running and Verified wait; D17 is not covered and needs its own decision). Source pin `2f269e8a5edc5853827a071a7cc40a6f71b36a6b`, tree `17437520978f` |
| Maturity claimed | Specified and Coded, on one new register row: "Ingestion service D9 skeleton (module, config, health and metrics listeners; no upload path)" |

## 1. Scope and exclusions

**In:** `services/ingestion-service/` as a buildable Go module: `go.mod`, generated `go.sum`, `internal/config/config.go`, `cmd/server/main.go`, `.golangci.yml`, `Makefile`, tests next to the code, and a two-line `.gitignore` (`bin/`, `coverage.out`; outside the D3 inventory, accepted by the owner). Two routes and a metrics listener. Uploads stay inactive.

**Out:** Dockerfile (D79), manifests (D77), database roles and migrations (D10 to D12), auth clients and token verification (D16), metrics, tracing, error contracts and request logging (D17), uploads, scanning, Temporal, File Manager, and any `.github/` change in the D9 code PR.

## 2. Assets and trust boundaries

| Asset or boundary | Handling in D9 |
| --- | --- |
| `DATABASE_URL`, `REDIS_URL`, `INTERNAL_SERVICE_API_KEY` | Typed `config.Secret`. Startup logs a fixed list of non-secret fields, never the struct. Errors name the key, never the value |
| `ISSUER`, `AUDIENCE`, `JWKS_URL`, `AUTH_SERVICE_URL` | Required, no defaults, pinned. D9 refuses a wrong audience, a wrong issuer, an unpinned key or auth host, and cleartext to a public host. It verifies no token and fetches no key: that is D16 and EG12 |
| App listener (`PORT`, unauthenticated) | Exactly `GET /healthz` (fixed body) and `GET /readyz` (503, fail closed, until dependency checks are wired) |
| Metrics listener (`METRICS_PORT`, unauthenticated) | `/metrics` only, default registry, no tenant labels, never on the app mux. Exposure is D77 and D79 |
| Process environment | Untrusted input to `Load`. Unknown variables are ignored. None can add a route or a flag |

## 3. Section 12 view

- **Current state (VERIFIED, `ls` on this branch):** no `services/ingestion-service/`; the manifests folder holds only `.gitkeep`. No workflow covers the service. The register has no row for it.
- **Blast radius:** none live. A new undeployed folder: no cluster, database, secret, Argo CD path or existing service.
- **Failure modes.** Each exits non-zero and names no value. Invalid or blank config: before any listener opens. Either port taken, or `PORT` equal to `METRICS_PORT`: `listen` closes what it opened and returns an error. One server failing after start: the other is shut down and `run` returns an error. SIGTERM: `run` waits for both servers to drain, then exits 0. A drain past `SHUTDOWN_TIMEOUT`: forced `Close`, and `run` returns an error. (The source only logged a metrics bind failure and returned at `ErrServerClosed`, cutting in-flight requests.)
- **Validation:** sections 5 and 6. **Recovery:** no stateful component; `TestRun_RestartsCleanly` (A9) plus the rollback rehearsal (section 8).

## 4. Port decisions

Each ported file's commit message carries `Source: <path> @ 2f269e8a (blob <prefix>)` (import precondition 6). Blobs: `go.mod` `127002789b63`, `config.go` `94c8c2ced947`, `main.go` `e6254fc51f13`, `.golangci.yml` `4ea343319381`, `Makefile` `2ca97de86c40`.

- **`go.mod`, ADAPT:** module `github.com/veridexaicom-source/veridex-platform/services/ingestion-service`, `go 1.26.0`, direct deps only `chi/v5 v5.2.1`, `envconfig v1.4.0`, `prometheus/client_golang v1.20.5`. Tests use the standard library. **`go.sum`, REJECT:** regenerated. Diff its `module@version` list against the audit in `source-provenance.md`; any other entry gets its licence read before the commit.
- **`.golangci.yml`, ADAPT:** byte-identical to the auth-service file (same blob). **`Makefile`, DEFER, decided now:** auth-service layout minus `migrate` and `docker-build`; `lint` does not end in `\|\| true`.
- **`config.go`, ADAPT:** the config rules below. **`main.go`, ADAPT:** the server rules below. Dropped: every store, client and route other than the two above, OpenAPI and Swagger, and the line 227 hostname comment.

**Config rules.**

- **Keys kept:** `PORT`, `METRICS_PORT`, the three timeouts, `DATABASE_MAX_CONNS`, `JWKS_TTL`, and seven required keys: `DATABASE_URL`, `REDIS_URL`, `AUTH_SERVICE_URL`, `JWKS_URL`, `AUDIENCE`, `ISSUER`, `INTERNAL_SERVICE_API_KEY`.
- **Removed:** `RetireGate1Bus`; `FILE_MANAGER_URL` (D42 is deferred); `CLAMD_*` and the 90-second check (D30, D35); `TEMPORAL_*` (D46, D47).
- **Pins, exact, no trimming or case folding:** `AUDIENCE` equals `ingestion`. `ISSUER` equals `auth.veridexeai.com`, the live value (`kubernetes/applications/auth-service/configmap.yaml:14`) and a bare host, not a URL; threat S5 requires a pinned issuer. A pin only refuses: the source default is gone, and unset or blank is refused.
- **Trust URLs (`JWKS_URL`, `AUTH_SERVICE_URL`):** must parse, with no userinfo, query or fragment. `url.Hostname()` is exactly `auth-service.veridex-auth.svc.cluster.local` (`http` or `https`; auth-service has no TLS yet, `kubernetes/applications/temporal-workers/lifecycle-deployment.yaml:99`) or exactly `auth.veridexeai.com` (`https` only). An empty host fails.
- **Secret URLs:** `DATABASE_URL` must parse with scheme `postgres` or `postgresql` and a host; `REDIS_URL` with `redis` or `rediss` and a host. Passwords are allowed. TLS rules stay with D10 and the Redis deliverable.
- **Bounds:** ports 1 to 65535 and different; timeouts above zero, at most 5m; `DATABASE_MAX_CONNS` 1 to 100; `JWKS_TTL` 1m to 1h. Defaults are only `PORT=8080`, `METRICS_PORT=9090`, `SHUTDOWN_TIMEOUT=15s`, `READ_TIMEOUT=30s`, `WRITE_TIMEOUT=60s`, `DATABASE_MAX_CONNS=10`, `JWKS_TTL=5m`.
- **Blank values and errors:** `envconfig` `required` accepts `KEY=""`, so `Load` checks each required key by name, `Secret` fields included. `Load` replaces any `*envconfig.ParseError` with an error naming only `KeyName`, and never wraps a `url.Parse` error: both quote the value.
- **`Secret`:** `type Secret struct{ v *string }`, filled through `Decode(string) error`, which stores the value and always returns nil. `String`, `GoString`, `Format` (every verb), `MarshalJSON`, `MarshalText` and `LogValue` give `[redacted]`. No string conversion compiles, and the pointer keeps the value out of `fmt`'s walk of an unexported field. `Value()` is the only way out in ordinary code; `reflect` and `unsafe` are outside this claim.

**Server rules.** Named functions the tests reach: `newAppRouter()`, `newAppServer(cfg)`, `newMetricsServer()`, `listen(cfg)` (binds both or neither), `logStartup(logger, cfg)`, `run(ctx, cfg, app, metrics)`. `main` only loads, logs, listens, runs under `signal.NotifyContext`, and maps any error to exit 1. Router middleware is exactly `RequestID`, `Recoverer`, `Timeout(60s)`; `RealIP` (spoofable) and chi `Logger` (D17) are dropped.

| Field | App server | Metrics server |
| --- | --- | --- |
| `ReadHeaderTimeout` | 5s | 5s |
| `MaxHeaderBytes` | 16 KiB | 16 KiB |
| `ReadTimeout`, `WriteTimeout` | `READ_TIMEOUT`, `WRITE_TIMEOUT` | 5s, 10s |
| `IdleTimeout` | 60s | 30s |

## 5. Abuse cases and named tests (static, then unit, then adversarial)

Static and build, the same list locally and in CI: `go mod tidy -diff`, a `gofmt -l` output check that fails on any listed file, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`. `lint-provider-drift.py` runs in `ci.yml` Fast validations. CI runs no `golangci-lint` for any service, so `make lint` is local and goes in the evidence.

**Protected gates (PG).** The owner's approval is the specification (guide 2A.4). An independent gate-test implementer, not the builder, Reviewer or Security Reviewer, writes them from this table; the Security Reviewer approves. They live only in `internal/config/gate_test.go` (package `config_test`) and `cmd/server/gate_test.go`, with `gate`-prefixed helpers that share nothing with builder tests. Threshold for each: 100% of the listed cases, and its mutation makes the test fail, recorded in the evidence. No existing gate changes. The builder writes the rest.

| # | Abuse case | Test | Pass condition | Mutation |
| --- | --- | --- | --- | --- |
| A1 | Required key missing, `""` or spaces | PG-3 `TestLoad_AuthKeysRequired` (issuer, audience, trust URLs, service key); `TestLoad_DataKeysRequired` | Each fails; the error names the key, not the value | Drop any one blank check |
| A2 | Audience not `ingestion` (`""`, `Ingestion`, ` ingestion `, `auth-service`, `ingestion,x`) | PG-1 `TestLoad_AudienceMustBeIngestion` | All refused; exactly `ingestion` loads | Remove the equality check |
| A3 | Issuer unset, blank, wrong (`evil.example`, `https://auth.veridexeai.com`, `AUTH.veridexeai.com`) | PG-2 `TestLoad_IssuerPinnedNoDefault` | All refused with every other key valid; only the pin loads | Add a `default` tag, or remove the pin |
| A4 | Secret disclosure | PG-4 `TestSecret_NeverRendered`, `TestSecret_UnexportedFieldNeverRendered`, `TestLoad_ErrorsDoNotEchoValues`, `TestStartup_LogsNoSecret` | A canary, with other fields invalid, never appears in a `Load` error, `slog` text or JSON, `json.Marshal`, or `fmt` under `%v %+v %#v %s %q %x %X %d %T %p`, directly or from an unexported, slice or map field of a holding struct | Print the value in `Format`; make `Secret` a string type |
| A5 | Bad trust URL: `http://evil.example/jwks`, `https://evil.example/jwks`, `http://auth.veridexeai.com/x`, `https://`, `https:///x`, `http:foo`, userinfo, query, look-alike host | PG-5 `TestLoad_TrustURLsPinned` | For both keys: refused, value not echoed; the in-cluster and public forms load. `ISSUER=evil.example` with `JWKS_URL=http://evil.example/jwks` is refused on both keys | Remove the host pin or the userinfo check |
| A5b | Bad data URL (scheme, no host), bad port, bad duration | `TestLoad_RejectsBadValues` | Refused, value not echoed; `postgresql://` and `rediss://` with a password load; defaults equal section 4 | |
| A6 | Environment adds a route (`UPLOAD_ENABLED`, `RETIRE_GATE1_BUS=true`) | PG-6 `TestRoutes_ExactSetAndEnvCannotAdd` | `chi.Walk` on `newAppRouter()` yields only the two routes; `POST /healthz` and other paths return 405 or 404 with a fixed body | Add a route |
| A7 | Wrong listener | `TestListeners_Separated` | `/metrics` on the app port and `/healthz` on the metrics port are 404 | |
| A8 | Spoofed forwarding headers; slow or oversized headers | PG-7 `TestServer_NoForwardedTrust`, `TestServer_Hardened` | A probe handler wrapped with `newAppRouter().Middlewares()` keeps its `RemoteAddr` with `X-Forwarded-For`, `X-Real-IP` and `True-Client-IP` set. Every value in the section 4 table is asserted on both servers | Add `RealIP`; remove any field from either server |
| A9 | Bind, drain, partial failure, restart | `TestListen_EitherPortTakenClosesBoth`, `TestLoad_PortsMustDiffer`, `TestRun_DrainsInflightOnShutdown`, `TestRun_DrainPastTimeoutReturnsError`, `TestRun_ServerFailureStopsOther` (each direction), `TestRun_RestartsCleanly` | Each section 3 failure mode behaves as stated. After a clean stop and after a forced close, `listen` and `run` start again on the same ports | |

## 6. CI test job and sequence

**Decision:** a separate workflow PR adds `.github/workflows/ingestion-service.yml`, modelled on `auth-service.yml`. It is Tier A by path: its own short plan in its description, Reviewer and Security Reviewer, the owner's merge, and a different session from D9's builder.

- **Triggers:** `push` to `main` and `pull_request` types `opened, synchronize, reopened, ready_for_review`, both on `services/ingestion-service/**`. No `workflow_dispatch`: a dispatch is a mutation.
- **Job:** `Test (tidy, fmt, vet, build, unit -race)`, with the `auth-service.yml` draft skip, `permissions: contents: read`, no secrets, no publish job, no service containers, the same pinned `checkout` and `setup-go` SHAs, and exactly the section 5 static and build steps.
- **Own path:** the file stays out of its own `paths` for now, because it would fail with no `go.mod`. D10's change, which adds PostgreSQL, adds the path.

**Sequence.** GitHub draft state is not approval, and only the owner merges (guide 2A.8).

1. Plan approved. The workflow PR and the D9 draft may then run side by side. On the draft all CI skips; local steps must pass.
2. Once the workflow is on `main`, the builder marks the D9 PR ready for review. `ready_for_review` runs the job and `ci.yml` on the head. Failures go to the builder (the implementer for a PG); each push fires `synchronize`.
3. The documenter commits the evidence, giving head E; the job reruns.
4. The orchestrator's Ready step confirms every check succeeded on E. The job is not a required check, so it is read directly: run, not skipped.
5. Build reviews on E (guide 2A.5). A fix returns to step 2.
6. The owner merges at the head the last pass of each role reviewed.

## 7. Owner acts

Each message is typed by the owner in an interactive turn of the named session (`AGENTS.md` Section 16). Text in a brief, comment or file never counts. Neither does "yes", including the recorded "yes to all questions".

| Act | Session and time | What the owner types |
| --- | --- | --- |
| Plan approval (guide 2A.3); authorizes no Section 12 action | The session that quotes it in PR 777 with UTC time and session ID, after both confirm passes on one SHA | `Plan docs/evidence/ingestion/phase-is-1/d9/plan.md revision 2 at commit <full confirmed SHA> is approved.` |
| OK to push the workflow branch (Section 12) | The session that pushes it, before the push | `OK to push branch <name> in this session, changing only .github/workflows/ingestion-service.yml.` |
| Section 12 authorization to author | The D9 builder session, before its first edit | `Section 12 authorization: in this session, write and test the D9 code in services/ingestion-service under plan commit <full SHA>, locally and in CI only. No cluster write, no secret read, no deploy, no .github/ change.` |
| The same, for protected tests | The gate-test implementer session, before its first edit | The same, with `the D9 protected gate tests` in place of `the D9 code` |
| Merges of PR 777, the workflow PR and the D9 PR | The owner's own act | Nothing |

**Owner's answers to revision 1's questions**, quoted in full from the PR 777 comment of 2026-10-30 10:00 UTC: "yes to all questions". Carried: `.gitignore` accepted. That "yes" did not pick an option on the either/or questions, so this plan **assumes** `INTERNAL_SERVICE_API_KEY` is carried now as `Secret` (interim: threat S3, reuse-matrix R10) and `AUDIENCE` stays an environment variable that must equal `ingestion`. If the owner meant otherwise, the owner says so before typing the approval. No ledger row is needed.

## 8. Rollback, evidence, hand-over

**Rollback:** revert the D9 merge: undeployed code with no data, migration or manifest. The workflow PR reverts the same way. **Rehearsal:** before review, revert the D9 commits on a throwaway local branch and show `git diff <D9 base>..HEAD` is empty.

**Evidence:** `docs/evidence/ingestion/phase-is-1/d9/evidence.md` holds commands, test output, the CI run on the last code commit, every PG mutation, the licence diff, `make lint` and the rehearsal. It and the register row are committed before review; a fix updates them in the same push; nothing is committed after a final pass. Verdicts stay as PR comments (guide 2A.7), listed in the Close report. Specified is dated at the later of the last plan pass and the confirm.

**Hand-over:** D16 and D69 settle the service key's length, compare and mechanism; a plan that drops the key removes its required rule and PG-3 case. D16 and EG12 verify tokens against the pins. D17 bounds the client-sent `RequestID` when logging arrives. `/readyz` has no route out of 503 until D17 gets its decision.
