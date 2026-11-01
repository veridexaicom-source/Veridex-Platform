# App lane procedures

> DRAFT. Moved out of guide v0.5 Section 9 to shorten the guide. Tier A file: add it and pin it in the agent-contract manifest before adoption. The guide points here (9.4, 9.11, 9.16, 9.17). Text is carried unchanged.

## 1. Lane review duties (guide 9.4)

These are review duties because the path check matches literal strings only. They detail the risk areas in guide 6.1.1; where they differ, the stricter reading applies.

-  Widening who can read, write or act on any row, object, endpoint or message subject, including a new permissive RLS policy.
-  A grant, role, default privilege, ownership change, PostgreSQL schema or view, an `rls-exempt` or `rls-platform-only` marker, `BYPASSRLS`, `SECURITY DEFINER` or a superuser connection.
-  A route or handler outside the auth middleware.
-  Weaker token issue or validation, key handling, password hashing or comparison: a longer lifetime, wider clock skew, changed issuer, audience or algorithm, lower cost, non-constant-time compare, or logging a token or secret.
-  Weaker auth, session, audit, rate-limit, input-validation or tenant-isolation controls: MFA and step-up, lockout, rate limits, trusted-proxy and client-IP handling, CORS, CSRF, cookie flags, redirect allowlists, audit events, quota and entitlement checks, fail-open defaults, logging tenant data, or fetching a URL a user supplies.
-  TLS versions, trust roots, server names, certificate verification, plaintext fallback, or workload-identity verification.
-  Run-time deletion or purge, or a changed retention period or purge scope.
-  Reading or writing CI runner files or variables, changing what a test or build step runs, or a `//go:debug`, `//go:linkname`, cgo or similar directive.
-  Native code, assembly, a prebuilt object, inline cgo, a symlink or a submodule.
-  Deleting, skipping or loosening a protected-gate test, helper or fixture, or an admission test.
-  A migration that drops, truncates, renames or rewrites data, or cannot be reversed without data loss, or an edit to a released migration.
-  Reading or changing secret material.
-  Any tool that a script under `scripts/` or a runbook runs on the operator's machine with live credentials or against a live system.

## 2. Operator-tool duties (guide 9.11)

-  When the change touches a package an operator-run tool imports (today `internal/auth` for `cmd/hashpw`, and `internal/worm` and `internal/model` for `cmd/auditworm`), the Security Reviewer checks the tool's behavior and says so.
-  Both roles treat lane code that a harness under `scripts/tests/` builds and runs as code that runs on the operator's machine.
-  Both roles look for code that runs in CI and could change the result of another step.

## 3. Deploy review provenance (guide 9.16)

-  The diff base is the commit in the pinned digest's revision label.
-  The reviewer confirms the new digest comes from the main publish run for that commit.
-  The reviewer lists every migration in the change and reviews the deploy PR's own diff.

## 4. Deploy note (guide 9.17)

-  The note path is `docs/evidence/<unit>/deploy-<UTC date>.md`.
-  `Commit:` the source commit and the image digest.
-  `Target identity:` the cluster, namespace and Argo CD application.
-  `UTC:` the date and time of the check.
-  `Result:` sync and health status, ready pods, ready EndpointSlices, and one real request that exercises the change.
-  `Limitation:` what the check did not cover.
-  `Failure:` for Verified only, the failure tests and their results.
