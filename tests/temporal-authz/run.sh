#!/usr/bin/env bash
# Temporal authorization against auth-service's real tokens (client-auth plan
# TA-3 PR 2). Step 1: auth-service's own code writes a JWKS and tokens
# (services/auth-service/internal/service/temporal_authz_fixtures_test.go).
# Step 2: Temporal v1.31.2's real interceptor, configured from the rendered
# temporal.yaml, decides every case (authz_test.go). Needs Go only.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
DIR="$(mktemp -d)"
trap 'rm -rf "$DIR"' EXIT
if command -v cygpath >/dev/null; then DIR_GO="$(cygpath -m "$DIR")"; else DIR_GO="$DIR"; fi
(cd "$ROOT/services/auth-service" && TEMPORAL_AUTHZ_FIXTURE_DIR="$DIR_GO" go test ./internal/service/ -run '^TestWriteTemporalAuthzFixtures$' -count=1)
(cd "$HERE" && TEMPORAL_AUTHZ_FIXTURE_DIR="$DIR_GO" go test ./... -count=1 -v) | grep -E '^(=== RUN|--- |PASS|FAIL|ok|\s+authz_test)' || true
(cd "$HERE" && TEMPORAL_AUTHZ_FIXTURE_DIR="$DIR_GO" go test ./... -count=1 >/dev/null) && echo "RESULT PASS" || { echo "RESULT FAIL"; exit 1; }
