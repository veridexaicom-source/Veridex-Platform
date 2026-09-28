#!/usr/bin/env bash
# Captures Gate 23's live closure evidence, one file per check (G23-C1..C8).
# Read-only: the default (read-only) kubeconfig, the vm-readonly metrics
# route, local git, and -- for C6 -- the node-maintenance playbook's
# "check" action, which changes nothing, run through WSL Ansible.
#
# Run from the repository root, in Git Bash on the operator workstation,
# at the commit on main being closed, with the API tunnel up.
#
# emit() is the Gate 22 capture design (capture-gate22-readonly.sh, 13
# rounds of review): errexit+pipefail, CRs stripped at capture, verdicts
# read from the saved output, negations through none().
set -uo pipefail
OUT=docs/evidence/gates/gate-23/runtime
PLAN="docs/Engineering Documents/Initial Stages Plan.txt"
NS=veridex-object
mkdir -p "$OUT"

REPO=$(git rev-parse HEAD)
PC=$(git log -1 --format=%H -- "$PLAN")
PS=$(git show "$PC:$PLAN" | sha256sum | cut -d' ' -f1)
UID_=$(kubectl get namespace kube-system -o jsonpath='{.metadata.uid}')
API=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
KID="kube-system namespace UID $UID_; API $API"
[ "$UID_" = d7d8a462-c503-49ed-a1e0-899f372f9465 ] || { echo "wrong cluster"; exit 1; }
[[ $REPO =~ ^[0-9a-f]{40}$ ]] || { echo "no repo commit"; exit 1; }
[[ $PC =~ ^[0-9a-f]{40}$ ]] || { echo "plan has no commit"; exit 1; }
[[ $PS =~ ^[0-9a-f]{64}$ && $PS != e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 ]] || { echo "plan hash invalid"; exit 1; }
[ -z "$(git status --porcelain -- "$PLAN")" ] || { echo "plan is modified"; exit 1; }
[ -n "$API" ] || { echo "no API server URL"; exit 1; }
[ -z "$(git status --porcelain -- ansible scripts kubernetes gitops tests)" ] || { echo "tested paths are not clean"; exit 1; }

# emit <check> <limitations> <title> <verdict> <command...>
emit() {
  local check=$1 lim=$2 title=$3 verdict=$4; shift 4
  local f="$OUT/$(echo "$check" | tr 'A-Z' 'a-z').txt" body st res tmp
  body=$(bash -eo pipefail -c "$*" 2>&1 | tr -d '\r'); st=$?
  tmp=$(mktemp); printf '%s\n' "$body" > "$tmp"
  if [ $st -eq 0 ] && B="$tmp" bash -c "grep() { command grep \"\$@\" \"\$B\"; }; none() { command grep \"\$@\" \"\$B\"; [ \$? -eq 1 ]; }; $verdict"; then res=PASS; else res=FAIL; fi
  rm -f "$tmp"
  {
    echo "gate: 23"; echo "check: $check"
    echo "captured_utc: $(date -u +%FT%TZ)"
    echo "repo_commit: $REPO"; echo "plan_commit: $PC"; echo "plan_sha256: $PS"
    echo "target_identity: $KID"; echo "captured_by: agent"
    echo "command: $*"; echo "exit_status: $st"; echo "proof_class: live"
    echo "result: $res"; echo "limitations: $lim"; echo; echo "$title"; echo
    echo "$body"
  } > "$f"
  echo "$check $res (exit $st)"
}

VM="/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?query="
# vmq <promql>: instant query through the read-only route, one value per line.
cat > /tmp/g23-vmq.sh <<'VMQ'
q=$(python -c 'import sys,urllib.parse;print(urllib.parse.quote(sys.argv[1]))' "$1")
kubectl get --raw "/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?query=$q" \
  | python -c 'import json,sys;d=json.load(sys.stdin);r=d["data"]["result"];print("EMPTY" if not r else "\n".join(x["metric"].get("alertname",x["metric"].get("node",""))+"="+x["value"][1] for x in r))'
VMQ

emit G23-C1 "Reads the live object; that CI keeps it at four is C7." \
 "StatefulSet replicas exactly four" \
 'grep -q "^replicas=4 policy=Parallel ready=4 updated=4$"' \
 "kubectl -n $NS get sts minio -o jsonpath='replicas={.spec.replicas} policy={.spec.podManagementPolicy} ready={.status.readyReplicas} updated={.status.updatedReplicas}{\"\\n\"}'"

emit G23-C2 "Proves the constraint in the live spec, not that the scheduler would refuse a fifth node; the four pods on four nodes (C3) are the observed outcome." \
 "Required pod anti-affinity using kubernetes.io/hostname" \
 'grep -q "^required_topologyKeys=kubernetes.io/hostname$" && grep -q "^preferred=$"' \
 "kubectl -n $NS get sts minio -o jsonpath='required_topologyKeys={.spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution[*].topologyKey}{\"\\n\"}preferred={.spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution}{\"\\n\"}'"

emit G23-C3 "Node labels are applied by Ansible (roles/minio-node-labels); this reads their live state." \
 "Exactly four eligible labelled nodes; one MinIO server pod per node" \
 'grep -q "^labelled: veridex-agent-1 veridex-agent-2 veridex-server-1 veridex-server-2$" && grep -q "^pod nodes: veridex-agent-1 veridex-agent-2 veridex-server-1 veridex-server-2$" && grep -q "^distinct pod nodes: 4$"' \
 "echo \"labelled: \$(kubectl get nodes -l veridex.io/storage-domain=minio -o jsonpath='{.items[*].metadata.name}' | tr ' ' '\\n' | sort | tr '\\n' ' ' | sed 's/ \$//')\"; echo \"pod nodes: \$(kubectl -n $NS get pods -l app.kubernetes.io/name=minio -o jsonpath='{.items[*].spec.nodeName}' | tr ' ' '\\n' | sort | tr '\\n' ' ' | sed 's/ \$//')\"; echo \"distinct pod nodes: \$(kubectl -n $NS get pods -l app.kubernetes.io/name=minio -o jsonpath='{.items[*].spec.nodeName}' | tr ' ' '\\n' | sort -u | wc -l)\""

emit G23-C4 "Local PVs share one path string on four different nodes; each (node, path) pair is unique. Does not inspect the host filesystems." \
 "PersistentVolume node affinity; four unique local devices or paths" \
 'grep -q "^minio PVs: 4, unique node/path pairs: 4, retain: 4, csi: 0, bound: 4$"' \
 "kubectl get pv -o json | python -c 'import json,sys
pv=[p for p in json.load(sys.stdin)[\"items\"] if p[\"spec\"].get(\"storageClassName\")==\"minio-local\"]
pairs={(p[\"spec\"][\"nodeAffinity\"][\"required\"][\"nodeSelectorTerms\"][0][\"matchExpressions\"][0][\"values\"][0],p[\"spec\"].get(\"local\",{}).get(\"path\")) for p in pv}
for p in sorted(pv,key=lambda x:x[\"metadata\"][\"name\"]): print(p[\"metadata\"][\"name\"],p[\"spec\"][\"nodeAffinity\"][\"required\"][\"nodeSelectorTerms\"][0][\"matchExpressions\"][0][\"values\"],p[\"spec\"].get(\"local\",{}).get(\"path\"),p[\"spec\"][\"persistentVolumeReclaimPolicy\"],(p[\"spec\"].get(\"claimRef\") or {}).get(\"name\"),p[\"status\"][\"phase\"])
print(\"minio PVs: %d, unique node/path pairs: %d, retain: %d, csi: %d, bound: %d\" % (len(pv),len(pairs),sum(p[\"spec\"][\"persistentVolumeReclaimPolicy\"]==\"Retain\" for p in pv),sum(\"csi\" in p[\"spec\"] for p in pv),sum(p[\"status\"][\"phase\"]==\"Bound\" for p in pv)))'"

emit G23-C5 "Shows the toleration matches the servers' taint and pods run there; PreferNoSchedule would not block scheduling on its own, which is why the plan wants it explicit." \
 "Explicit control-plane tolerations for the selected server nodes" \
 'grep -q "node-role.kubernetes.io/control-plane" && grep -q "^minio-2 veridex-server-1 true$" && grep -q "^minio-3 veridex-server-2 true$"' \
 "kubectl -n $NS get sts minio -o jsonpath='tolerations={.spec.template.spec.tolerations}{\"\\n\"}'; kubectl get node veridex-server-1 veridex-server-2 -o jsonpath='{range .items[*]}{.metadata.name} taints={.spec.taints}{\"\\n\"}{end}'; kubectl -n $NS get pods -l app.kubernetes.io/name=minio -o jsonpath='{range .items[*]}{.metadata.name} {.spec.nodeName} {.status.containerStatuses[0].ready}{\"\\n\"}{end}'"

emit G23-C6 "The guard's refusal path (412, second drain, healing wait) is proven by tests/test_node_maintenance.py against a fake cluster, not by a live disruption; this run proves the live guard reaches MinIO's maintenance check and gets MinIO's answer for every domain." \
 "PodDisruptionBudget and a MinIO-aware maintenance guard" \
 'grep -q "^pdb minAvailable=3 currentHealthy=4 desiredHealthy=3 disruptionsAllowed=1$" && [ "$(grep -c "MinIO allows taking veridex-")" = 4 ] && grep -q "veridex-server-3 is not a MinIO domain" && [ "$(grep -c "changed=0 .*failed=0")" = 5 ] && none -q "MinIO refuses"' \
 "kubectl -n $NS get pdb minio -o jsonpath='pdb minAvailable={.spec.minAvailable} currentHealthy={.status.currentHealthy} desiredHealthy={.status.desiredHealthy} disruptionsAllowed={.status.disruptionsAllowed}{\"\\n\"}'; for n in veridex-agent-1 veridex-agent-2 veridex-server-1 veridex-server-2 veridex-server-3; do echo \"== check \$n\"; wsl -e bash -lc \"cd /mnt/c\$(pwd | sed 's#^/c##')/ansible && ANSIBLE_CONFIG=\\\$PWD/ansible.cfg ansible-playbook playbooks/maintain-node.yml -e maintain_node=\$n -e maintain_action=check\" | grep -E 'msg:|MinIO|not a MinIO|changed=' | sed 's/^ *//'; done"

emit G23-C7 "CI is static: it cannot see live drift (C8 does). The guard's accepted boundary: it cannot stop a committer who edits a manifest and the guard together (P2 review, deferred under O14)." \
 "CI/admission rule preventing topology weakening" \
 'grep -q "^MinIO topology OK" && grep -q "^OK$" && grep -q "^weakenings: 4[0-9]$"' \
 "python scripts/verify-minio-topology.py; python tests/test_verify_minio_topology.py 2>&1 | tail -1; echo \"weakenings: \$(python -c 'import importlib.util as u;s=u.spec_from_file_location(\"t\",\"tests/test_verify_minio_topology.py\");m=u.module_from_spec(s);s.loader.exec_module(m);print(len(m.WEAKENINGS))')\""

emit G23-C8 "Not exercised by removing a pod or a node; the absent() branch is proven by evaluating the live expression against series that do not exist." \
 "Alert if fewer than four pods or four distinct nodes exist" \
 'grep -q "^rules in live ConfigMap: 2$" && grep -q "^absent branch in live ConfigMap: 1$" && grep -q "^pods ready: =4$" && grep -q "^distinct nodes: =4$" && grep -q "^domain alert on healthy set: EMPTY$" && grep -q "^domain alert with series gone: =1$" && grep -q "^rule errors last 1h: .*MinIOPodCountLow=0" && none -qE "^rule errors last 1h: .*=[0-9.]*[1-9]" && grep -q "^firing now: EMPTY$"' \
 "Q=/tmp/g23-vmq.sh; E='count(count by (node) (kube_pod_info{namespace=\"veridex-object\", pod=~\"minio-[0-9]+\"})) < 4 or absent(kube_pod_info{namespace=\"veridex-object\", pod=~\"minio-[0-9]+\"})'; echo \"rules in live ConfigMap: \$(kubectl -n monitoring get configmap vmalert-rules -o jsonpath='{.data.rules\\.yml}' | grep -cE 'alert: MinIO(Pod|Domain)CountLow')\"; echo \"absent branch in live ConfigMap: \$(kubectl -n monitoring get configmap vmalert-rules -o jsonpath='{.data.rules\\.yml}' | grep -c 'or absent(kube_pod_info{namespace=\"veridex-object\"')\"; echo \"pods ready: \$(bash \$Q 'count(kube_pod_status_ready{namespace=\"veridex-object\", pod=~\"minio-[0-9]+\", condition=\"true\"} == 1)')\"; echo \"distinct nodes: \$(bash \$Q 'count(count by (node) (kube_pod_info{namespace=\"veridex-object\", pod=~\"minio-[0-9]+\"}))')\"; echo \"domain alert on healthy set: \$(bash \$Q \"\$E\")\"; echo \"domain alert with series gone: \$(bash \$Q \"\${E//veridex-object/no-such-namespace}\")\"; echo \"rule errors last 1h: \$(bash \$Q 'increase(vmalert_alerting_rules_errors_total{alertname=~\"MinIO(Pod|Domain)CountLow\"}[1h])' | sort | tr '\\n' ' ' | sed 's/ \$//')\"; echo \"seconds since vmalert rule reload: \$(bash \$Q 'time() - vmalert_config_last_reload_success_timestamp_seconds')\"; echo \"firing now: \$(bash \$Q 'ALERTS{alertname=~\"MinIO(Pod|Domain)CountLow\"}')\""
