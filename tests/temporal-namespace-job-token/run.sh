#!/usr/bin/env bash
# Adversarial test of the temporal-namespace-init Job's token script (Temporal
# client-auth plan TA-2, D10). Runs the script exactly as committed in
# kubernetes/applications/temporal-workers/namespace-job.yaml, in the pinned
# admin-tools image, against a fake auth-service and a fake TLS Temporal
# frontend that records every call and its Authorization header.
#
# Needs: bash, docker, python3 with PyYAML. Usage: tests/temporal-namespace-job-token/run.sh
# Exit 0 only when every case matches its expected outcome.
set -euo pipefail
export MSYS_NO_PATHCONV=1

HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
JOB_YAML="$ROOT/kubernetes/applications/temporal-workers/namespace-job.yaml"
GOLANG=golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59
PYTHON=python:3.12-alpine@sha256:0687a6bc9716edc2a6ee0fbfb0f87e7ee358b262b67c9215de91bc9b2d38ba71
ALPINE=alpine:3.22@sha256:5291449c3df73caf6ed85e649dec1b9e818b39a5d8c871e97afc13e9cd5e8fa8
FAKE_JWT=eyJhbGciOiJSUzI1NiJ9.TEMPORALTOKEN.c2lnbmF0dXJl

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
if command -v cygpath >/dev/null; then W() { cygpath -m "$1"; }; else W() { printf '%s' "$1"; }; fi

# The Job's image and script, read from the manifest so the test cannot drift.
python3 - "$(W "$JOB_YAML")" "$(W "$WORK")" <<'PY'
import sys, yaml
c = yaml.safe_load(open(sys.argv[1]))["spec"]["template"]["spec"]["containers"][0]
assert c["command"] == ["/bin/sh", "-c"], c["command"]
open(sys.argv[2] + "/script.sh", "w", newline="\n").write(c["args"][0])
open(sys.argv[2] + "/image", "w").write(c["image"])
PY
JOB_IMAGE="$(cat "$WORK/image")"

mkdir -p "$WORK/bin"
docker run --rm -v "$(W "$HERE/fakefrontend"):/src:ro" -v "$(W "$WORK/bin"):/out" -w /src \
  -e CGO_ENABLED=0 -e GOFLAGS=-mod=readonly -e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod \
  "$GOLANG" go build -o /out/fakefrontend . >/dev/null

# case <name> <auth MODE> <frontend MODE> <token file: yes|no|empty>
#      <want rc: 0|1> <want frontend calls, all carrying the token: N>
#      <want auth-service calls> <want text in Job output>
fails=0
lines() { if [ -f "$1" ]; then wc -l < "$1" | tr -d ' '; else echo 0; fi; }
run_case() {
  local name=$1 am=$2 fm=$3 tf=$4 want_rc=$5 want_fe=$6 want_auth=$7 want_text=$8
  local L="$WORK/$name" net="nsjob-$name-$$"
  mkdir -p "$L/sa" "$L/certs" "$L/log"; chmod -R 777 "$L"
  case $tf in
    yes) printf 'SA-PROJECTED-TOKEN-%s' "$name" > "$L/sa/token" ;;
    empty) : > "$L/sa/token" ;;
  esac
  docker network create "$net" >/dev/null
  docker run -d --rm --name "$net-auth" --network "$net" --network-alias auth-service.veridex-auth.svc.cluster.local \
    -e MODE="$am" -v "$(W "$HERE"):/app:ro" -v "$(W "$L/log"):/log" "$PYTHON" python /app/fake_auth.py >/dev/null
  docker run -d --rm --name "$net-fe" --network "$net" --network-alias temporal-frontend.veridex-messaging.svc \
    -e MODE="$fm" -v "$(W "$WORK/bin"):/bin2:ro" -v "$(W "$L/certs"):/certs" -v "$(W "$L/log"):/log" "$ALPINE" /bin2/fakefrontend >/dev/null
  for _ in $(seq 50); do [ -s "$L/certs/ca.crt" ] && break; sleep 0.2; done
  sleep 1
  local rc=0
  docker run --rm --network "$net" --user 1000:1000 --read-only --tmpfs /tmp \
    -e TEMPORAL_ADDRESS=temporal-frontend.veridex-messaging.svc:7233 \
    -e TEMPORAL_TLS_SERVER_CA_CERT_PATH=/etc/temporal-ca/ca.crt \
    -e TEMPORAL_AUTH_TOKEN_URL=http://auth-service.veridex-auth.svc.cluster.local:8080/v1/workload/temporal-token \
    -v "$(W "$L/certs"):/etc/temporal-ca:ro" -v "$(W "$L/sa"):/var/run/secrets/veridex-auth:ro" \
    -v "$(W "$WORK/script.sh"):/script.sh:ro" --entrypoint /bin/sh "$JOB_IMAGE" \
    -c 'sh /script.sh; rc=$?; ls /tmp/pwned* >/dev/null 2>&1 && echo PWNED; exit $rc' >"$L/out" 2>&1 || rc=$?
  docker rm -f "$net-auth" "$net-fe" >/dev/null 2>&1 || true
  docker network rm "$net" >/dev/null

  local fe auth fe_tok problems=""
  fe=$(lines "$L/log/calls.log")
  fe_tok=$(grep -c $'\tBearer '"$FAKE_JWT"'$' "$L/log/calls.log" 2>/dev/null || true)
  auth=$(lines "$L/log/auth.log")
  [ "$rc" = "$want_rc" ] || problems+=" rc=$rc want $want_rc;"
  [ "$fe" = "$want_fe" ] || problems+=" frontend calls=$fe want $want_fe;"
  [ "${fe_tok:-0}" = "$want_fe" ] || problems+=" calls with token=${fe_tok:-0} want $want_fe;"
  [ "$auth" = "$want_auth" ] || problems+=" auth calls=$auth want $want_auth;"
  grep -qF -- "$want_text" "$L/out" || problems+=" output lacks '$want_text';"
  ! grep -q "TEMPORALTOKEN\|SA-PROJECTED-TOKEN" "$L/out" || problems+=" a token was printed;"
  ! grep -q PWNED "$L/out" || problems+=" shell injection ran;"
  if [ -n "$problems" ]; then
    fails=$((fails + 1)); echo "FAIL $name:$problems"; sed 's/^/    /' "$L/out" | head -20
  else
    echo "PASS $name"
  fi
}

#        name           auth        frontend tokenfile rc fe auth text
run_case missing        ok          missing  yes   0  4  1 "Namespace veridex successfully registered"
run_case exists         ok          exists   yes   0  2  1 "NamespaceInfo.Name"
run_case pretty-json    pretty      missing  yes   0  4  1 "successfully registered"
run_case two-tokens     multi       missing  yes   0  4  1 "successfully registered"
run_case authz-denied   ok          deny     yes   1  2  1 "Request unauthorized"
run_case auth-403       forbidden   missing  yes   1  0  1 "403"
run_case no-token-field notoken     missing  yes   1  0  1 "returned no Temporal token"
run_case empty-token    emptytoken  missing  yes   1  0  1 "returned no Temporal token"
run_case shell-inject   inject      exists   yes   1  0  1 "malformed Temporal token"
run_case crlf-inject    crlf        missing  yes   1  0  1 "malformed Temporal token"
run_case auth-hangs     hang        missing  yes   1  0  1 "timed out"
run_case auth-down      down        missing  yes   1  0  0 "bad address"
run_case no-sa-token    ok          missing  no    1  0  0 "can't open"
run_case empty-sa-token ok          missing  empty 1  0  0 "token is empty"

echo "---"
if [ "$fails" -ne 0 ]; then echo "RESULT FAIL: $fails case(s)"; exit 1; fi
echo "RESULT PASS: 14 cases"
