#!/usr/bin/env bash
# Schema check for the Temporal worker's manifests (worker plan EG5; the
# policy half is scripts/lint-temporal-workers-manifests.py).
#
# Renders kubernetes/applications/temporal-workers/ with kubectl kustomize as
# Argo CD would (minus the SOPS secrets and their ksops generator, which need
# the cluster key), starts a throwaway single-node k3s at the cluster's pinned
# version, and asks the real API server to validate every object:
# `kubectl apply --dry-run=server --validate=strict` rejects unknown fields,
# wrong types and invalid values, exactly as the cluster would. Nothing is
# created. Then a self-test proves the check bites: an unknown field and a
# wrong type must each be refused.
#
# Needs Docker, kubectl and python3 with PyYAML. Touches no real cluster.
# Exit 0 only if the real manifests pass and both broken ones fail.
#
# Usage: scripts/test-temporal-workers-schema.sh [--keep]
set -u
K3S_IMAGE=rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657  # k3s_version in group_vars/all.yml
NODE=schematest-server
NS=veridex-workers
REPO=$(cd "$(dirname "$0")/.." && pwd)
APP="$REPO/kubernetes/applications/temporal-workers"
PY=$(command -v python3 || command -v python)
KEEP=${1:-}
k() { docker exec -i "$NODE" kubectl "$@"; }
# Git Bash on Windows: native python and kubectl need Windows paths.
if command -v cygpath >/dev/null; then W() { cygpath -m "$1"; }; else W() { printf '%s' "$1"; }; fi
teardown() { docker rm -f "$NODE" >/dev/null 2>&1; }

# --- render ------------------------------------------------------------------
RENDER=$(mktemp -d)
trap 'rm -rf "$RENDER"; [ "$KEEP" = --keep ] || teardown' EXIT
cp "$APP"/*.yaml "$RENDER"/ && rm -f "$RENDER"/*.enc.yaml "$RENDER"/ksops-generator.yaml || exit 2
"$PY" - "$(W "$RENDER/kustomization.yaml")" <<'EOF' || exit 2
import sys, yaml
p = sys.argv[1]
k = yaml.safe_load(open(p))
k.pop("generators", None)
open(p, "w").write(yaml.safe_dump(k, sort_keys=False))
EOF
kubectl kustomize "$(W "$RENDER")" > "$RENDER/rendered.yaml" || { echo "FAIL kustomize render"; exit 1; }
count=$(grep -c '^kind:' "$RENDER/rendered.yaml")
echo "rendered $count objects"
[ "$count" -ge 5 ] || { echo "FAIL rendered only $count objects"; exit 1; }

# Broken copies for the self-test: an unknown field, then a wrong type.
"$PY" - "$(W "$RENDER/rendered.yaml")" "$(W "$RENDER")" <<'EOF' || exit 2
import sys, yaml, copy
docs = [d for d in yaml.safe_load_all(open(sys.argv[1])) if d]
dep = next(d for d in docs if d["kind"] == "Deployment")
a = copy.deepcopy(dep); a["spec"]["template"]["spec"]["containers"][0]["imagePullPolice"] = "Always"
b = copy.deepcopy(dep); b["spec"]["replicas"] = "two"
open(sys.argv[2] + "/bad-unknown-field.yaml", "w").write(yaml.safe_dump(a))
open(sys.argv[2] + "/bad-wrong-type.yaml", "w").write(yaml.safe_dump(b))
EOF

# --- cluster -----------------------------------------------------------------
teardown
docker run -d --name "$NODE" --privileged --tmpfs /run --tmpfs /var/run \
  "$K3S_IMAGE" server --disable=traefik,servicelb,metrics-server >/dev/null || { echo "FAIL k3s start"; exit 2; }
for i in $(seq 90); do k get --raw=/readyz >/dev/null 2>&1 && break; sleep 2; done
k get --raw=/readyz >/dev/null 2>&1 || { echo "FAIL k3s API not ready"; docker logs --tail 30 "$NODE"; exit 2; }
for i in $(seq 30); do k get serviceaccount default -n default >/dev/null 2>&1 && break; sleep 2; done
k create namespace "$NS" >/dev/null || exit 2

fail=0
dry() { k apply --dry-run=server --validate=strict -f - < "$1" 2>&1; }

out=$(dry "$RENDER/rendered.yaml"); rc=$?
if [ $rc -eq 0 ]; then echo "PASS real manifests accepted by the API server"; printf '%s\n' "$out" | sed 's/^/    /'
else echo "FAIL real manifests refused:"; printf '%s\n' "$out" | sed 's/^/    /'; fail=1; fi

for bad in bad-unknown-field bad-wrong-type; do
  out=$(dry "$RENDER/$bad.yaml"); rc=$?
  if [ $rc -ne 0 ]; then echo "PASS $bad refused: $(printf '%s' "$out" | grep -m1 -iE 'unknown|invalid|cannot|error' | cut -c1-160)"
  else echo "FAIL $bad was accepted -- the check does not bite"; fail=1; fi
done

[ $fail -eq 0 ] && echo "RESULT PASS" || echo "RESULT FAIL"
exit $fail
