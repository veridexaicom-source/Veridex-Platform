#!/usr/bin/env bash
# Scheduler test for the temporal-worker spread rule
# (kubernetes/applications/temporal-workers/deployment.yaml).
#
# Builds a throwaway 5-node k3s in Docker shaped like production (3 nodes
# with the control-plane PreferNoSchedule taint, 2 untainted agents, same
# K3s version), renders the app with kubectl kustomize as Argo CD would
# (minus the SOPS secrets), derives a test Deployment from the rendered one
# (placement fields kept, container swapped for pause), and tries to break
# the rule. Needs Docker, kubectl and python3 with PyYAML. Touches no real
# cluster.
# Exit 0 only if every check passes. Takes about 10 minutes (one check waits
# out the default 300s not-ready eviction).
#
# Usage: scripts/test-temporal-worker-spread.sh [--keep]
# Other apps: SPREAD_APP_DIR=auth-service SPREAD_NS=veridex-auth SPREAD_NAME=auth-service
# scripts/test-temporal-worker-spread.sh (the app's Deployment and PodDisruptionBudget
# must both carry that name; two replicas).
set -u
K3S_IMAGE=rancher/k3s:v1.36.4-k3s1@sha256:edad48e12bf81c3a09ac1c05c0c0ffaaa22145980b989d6fae84543a76b83657  # k3s_version in group_vars/all.yml
NET=spreadtest
NODES="st-server-1 st-server-2 st-server-3 st-agent-1 st-agent-2"
NS=${SPREAD_NS:-veridex-workers}
NAME=${SPREAD_NAME:-temporal-worker}
REPO=$(cd "$(dirname "$0")/.." && pwd)
APP="$REPO/kubernetes/applications/${SPREAD_APP_DIR:-temporal-workers}"
PY=$(command -v python3 || command -v python)
KEEP=${1:-}

k() { docker exec -i st-server-1 kubectl "$@"; }
teardown() { docker rm -f $NODES >/dev/null 2>&1; docker network rm $NET >/dev/null 2>&1; }
# On a cluster start failure: container state, node view and each node's
# last log lines, so a failed CI run can be diagnosed afterwards.
diag() {
  echo "--- diagnostics: containers"
  docker ps -a --filter network=$NET --format '{{.Names}} {{.Status}}'
  echo "--- diagnostics: nodes"
  k get nodes -o wide 2>&1 | head -10
  for n in $NODES; do echo "--- diagnostics: last log lines of $n"; docker logs --tail 25 $n 2>&1; done
}

# --- render ------------------------------------------------------------------
# Test what Argo CD deploys, so a kustomize patch that overrides the rule is
# caught too. The SOPS secrets and their ksops generator are left out (no
# key here); they carry no placement.
RENDER=$(mktemp -d)
trap 'rm -rf "$RENDER"; [ "$KEEP" = --keep ] || teardown' EXIT
cp "$APP"/*.yaml "$RENDER"/ && rm -f "$RENDER"/*.enc.yaml "$RENDER"/ksops-generator.yaml || exit 2
"$PY" - "$RENDER/kustomization.yaml" <<'EOF' || exit 2
import sys, yaml
p = sys.argv[1]
k = yaml.safe_load(open(p))
k.pop("generators", None)
open(p, "w").write(yaml.safe_dump(k, sort_keys=False))
EOF
kubectl kustomize "$RENDER" > "$RENDER/rendered.yaml" || { echo "kustomize render failed"; exit 2; }
pick() {
  "$PY" - "$RENDER/rendered.yaml" "$1" "$NAME" <<'EOF'
import sys, yaml
docs = [d for d in yaml.safe_load_all(open(sys.argv[1]))
        if d and d.get("kind") == sys.argv[2] and d["metadata"]["name"] == sys.argv[3]]
if len(docs) != 1:
    sys.exit(f"rendered app has {len(docs)} {sys.argv[2]} {sys.argv[3]}, expected 1")
print(yaml.safe_dump(docs[0], sort_keys=False))
EOF
}
pick Deployment > "$RENDER/out-deployment.yaml" && pick PodDisruptionBudget > "$RENDER/out-pdb.yaml" || exit 2

PASS=0; FAIL=0
check() { if [ "$2" = 0 ]; then echo "  PASS $1"; PASS=$((PASS+1)); else echo "  FAIL $1"; FAIL=$((FAIL+1)); fi; }

# --- cluster -----------------------------------------------------------------
teardown
TAINT=node-role.kubernetes.io/control-plane=true:PreferNoSchedule
docker network create $NET >/dev/null || exit 2
# The throwaway server generates its own join token; agents read it from the
# server container. No credential enters or leaves the test cluster. The path
# sits inside sh -c so Git Bash on Windows does not rewrite it.
docker run -d --name st-server-1 --hostname st-server-1 --network $NET --privileged \
  $K3S_IMAGE server --disable traefik,servicelb,metrics-server,local-storage \
  --node-taint $TAINT >/dev/null || { diag; exit 2; }
for _ in $(seq 1 40); do k get nodes >/dev/null 2>&1 && break; sleep 3; done
for n in st-server-2 st-server-3 st-agent-1 st-agent-2; do
  extra=""; case $n in st-server-*) extra="--node-taint $TAINT";; esac
  docker run -d --name $n --hostname $n --network $NET --privileged $K3S_IMAGE agent \
    --server https://st-server-1:6443 \
    --token "$(docker exec st-server-1 sh -c 'cat /var/lib/rancher/k3s/server/node-token')" \
    $extra >/dev/null || { diag; exit 2; }
done
for _ in $(seq 1 60); do [ "$(k get nodes --no-headers 2>/dev/null | grep -c ' Ready')" = 5 ] && break; sleep 3; done
[ "$(k get nodes --no-headers | grep -c ' Ready')" = 5 ] || { echo "cluster not ready"; diag; exit 2; }
k get nodes -o custom-columns=NAME:.metadata.name,TAINT:.spec.taints[*].effect,VERSION:.status.nodeInfo.kubeletVersion

# --- helpers -----------------------------------------------------------------
# Nodes of the current revision's Running, non-terminating pods, sorted.
nodes() { k -n $NS get pods -l app.kubernetes.io/name=$NAME,pod-template-hash --no-headers \
  -o custom-columns=P:.status.phase,N:.spec.nodeName,D:.metadata.deletionTimestamp \
  | awk '$1=="Running" && $3=="<none>" {print $2}' | sort | tr '\n' ' '; }
pending() { k -n $NS get pods -l app.kubernetes.io/name=$NAME,pod-template-hash \
  --field-selector=status.phase=Pending --no-headers 2>/dev/null | wc -l; }
distinct() { local n; n=$(nodes); [ "$(echo $n | wc -w)" = "$1" ] && [ "$(echo $n | tr ' ' '\n' | sort -u | grep -c .)" = "$1" ]; }
settle() { k -n $NS rollout status deploy/$NAME --timeout=${1:-120s} >/dev/null 2>&1; sleep 3; }
restart() { k -n $NS rollout restart deploy/$NAME >/dev/null; settle ${1:-120s}; }
uncordon_all() { for n in $NODES; do k uncordon $n >/dev/null; done; }
# Test Deployment from the real manifest; "old" restores the pre-fix rule.
deploy() {
  "$PY" - "$RENDER/out-deployment.yaml" "$1" <<'EOF' | k apply -f - >/dev/null
import sys, yaml
d = yaml.safe_load(open(sys.argv[1]))
t = d["spec"]["template"]["spec"]
keep = {k: t[k] for k in ("topologySpreadConstraints", "affinity", "nodeSelector",
                          "tolerations", "terminationGracePeriodSeconds") if k in t}
if sys.argv[2] == "old":
    c = keep["topologySpreadConstraints"][0]
    c["whenUnsatisfiable"] = "ScheduleAnyway"
    c.pop("matchLabelKeys", None)
keep["containers"] = [{"name": "worker", "image": "registry.k8s.io/pause:3.10@sha256:ee6521f290b2168b6e0935a181d4cff9be1ac3f505666ef0e3c98fae8199917a",
                       "resources": t["containers"][0]["resources"]}]
d["spec"]["template"]["spec"] = keep
d["metadata"].pop("annotations", None)
print(yaml.safe_dump(d, sort_keys=False))
EOF
  settle
}

k create ns $NS >/dev/null
k apply -f - >/dev/null < "$RENDER/out-pdb.yaml"

# --- checks ------------------------------------------------------------------
echo "== Decoys: 3 completed Job pods with the worker name label, all on st-agent-1"
for i in 1 2 3; do k apply -f - >/dev/null <<EOF
apiVersion: batch/v1
kind: Job
metadata: {name: decoy-$i, namespace: $NS}
spec:
  template:
    metadata: {labels: {app.kubernetes.io/name: $NAME}}
    spec: {nodeName: st-agent-1, restartPolicy: Never, containers: [{name: c, image: "busybox:1.37.0@sha256:7a3ebe5bfd1a4a19797d20b0c0bb39d44393e9a03fd852c0865b0f540d868df0", command: ["true"]}]}
EOF
done
k -n $NS wait --for=condition=complete job --all --timeout=120s >/dev/null; check "decoys completed" $?

for variant in old new; do
  echo "== [$variant rule] 6 rollouts with decoys present"
  deploy $variant
  same=0; cp=0
  for r in 1 2 3 4 5 6; do
    restart; n=$(nodes); echo "    rollout $r: $n"
    distinct 2 || same=$((same+1))
    echo "$n" | grep -q st-server && cp=$((cp+1))
  done
  echo "    rollouts with both replicas on one node: $same/6; with a control-plane node: $cp/6"
  if [ $variant = new ]; then
    check "never co-located across 6 rollouts" $same
    check "agents preferred: no control-plane node while agents are free" $cp
  fi
done

echo "== Selectors"
sel=$(k -n $NS get pod -l app.kubernetes.io/name=$NAME,pod-template-hash -o jsonpath='{.items[0].spec.topologySpreadConstraints[0].labelSelector}')
echo "    pod: $sel"
echo "$sel" | grep -q '"key":"pod-template-hash"'; check "API server merged pod-template-hash into the pod selector" $?
dep=$(k -n $NS get deploy $NAME -o jsonpath='{.spec.template.spec.topologySpreadConstraints[0]}')
echo "    deployment: $dep"
! echo "$dep" | grep -q matchExpressions && echo "$dep" | grep -q '"matchLabelKeys":\["pod-template-hash"\]'
check "Deployment spec stored as written (no Argo drift)" $?

echo "== Scale to 3"
k -n $NS scale deploy/$NAME --replicas=3 >/dev/null; settle; echo "    $(nodes)"
distinct 3; check "3 replicas on 3 distinct nodes" $?
k -n $NS scale deploy/$NAME --replicas=2 >/dev/null; settle

echo "== One agent cordoned, its pod deleted"
a=$(nodes | tr ' ' '\n' | grep st-agent | head -1); k cordon $a >/dev/null
p=$(k -n $NS get pods -l app.kubernetes.io/name=$NAME,pod-template-hash --field-selector spec.nodeName=$a -o name | head -1)
k -n $NS delete $p --wait=false >/dev/null; sleep 2; settle; echo "    cordoned $a -> $(nodes)"
distinct 2 && ! nodes | grep -q $a; check "replacement on a new distinct node" $?
uncordon_all

echo "== Both agents cordoned, rollout"
k cordon st-agent-1 st-agent-2 >/dev/null; restart; n=$(nodes); echo "    $n"
distinct 2 && ! echo "$n" | grep -q st-agent; check "two distinct control-plane nodes" $?
uncordon_all

echo "== Only one schedulable node, rollout"
k cordon st-server-1 st-server-2 st-server-3 st-agent-2 >/dev/null
k -n $NS rollout restart deploy/$NAME >/dev/null
min=9; for _ in $(seq 1 20); do r=$(k -n $NS get deploy $NAME -o jsonpath='{.status.availableReplicas}'); r=${r:-0}; [ $r -lt $min ] && min=$r; sleep 3; done
echo "    nodes: $(nodes); pending new pods: $(pending); min available over 60s: $min"
[ "$(pending)" -ge 1 ]; check "second new replica stays Pending (DoNotSchedule holds)" $?
[ $min -ge 2 ]; check "maxUnavailable 0 kept 2 available throughout" $?
uncordon_all; settle 180s; echo "    after uncordon: $(nodes)"
distinct 2; check "recovers to 2 distinct nodes after uncordon" $?

echo "== Node failure: stop a node running a replica"
victim=$(nodes | tr ' ' '\n' | grep . | head -1)
docker stop -t 0 $victim >/dev/null; t0=$(date +%s); echo "    stopped $victim, survivor on $(nodes | tr ' ' '\n' | grep -v "^$victim$" | grep .)"
ok=1; for _ in $(seq 1 80); do if distinct 2 && ! nodes | grep -q $victim; then ok=0; break; fi; sleep 10; done
echo "    after $(( $(date +%s) - t0 ))s: $(nodes)"
check "replacement on a third node, distinct from the survivor" $ok

echo "RESULT: $PASS pass, $FAIL fail"
[ $FAIL = 0 ]
