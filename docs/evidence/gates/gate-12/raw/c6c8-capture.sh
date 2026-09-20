#!/usr/bin/env bash
# Gate 12 scripted capture of C6 (create PVC), C7 (write data), C8 (detach/reschedule),
# C10-equivalent checksum verification, and the C2 adversarial case (4 replicas on 3 storage nodes).
# Every command's output is printed verbatim, prefixed by a UTC timestamp. Uses the break-glass
# kubeconfig for the WRITES (namespace longhorn-acceptance and one temporary StorageClass only).
# Usage: c6c8-capture.sh <kubeconfig>
set -u
BG="$1"
K="kubectl --kubeconfig $BG"
KA="$K -n longhorn-acceptance"
ts() { date -u +%FT%TZ; }
run() { echo; echo "[$(ts)] \$ $*"; "$@" 2>&1; echo "[$(ts)] exit=$?"; }
vol() { $K -n longhorn-system get volumes.longhorn.io "$1" -o jsonpath='volume={.metadata.name} state={.status.state} robustness={.status.robustness} attachedTo={.status.currentNodeID} replicas={.spec.numberOfReplicas}{"\n"}'; }
reps() { $K -n longhorn-system get replicas.longhorn.io -o json | python -c "
import sys,json
for r in json.load(sys.stdin)['items']:
    if r['spec']['volumeName']=='$1': print('  replica', r['metadata']['name'], 'node=', r['spec']['nodeID'] or '(unscheduled)', 'state=', r['status'].get('currentState'), 'diskPath=', r['spec'].get('diskPath'))"; }

echo "=== Gate 12 C6-C8 + C2-adversarial capture  start $(ts)"
echo "cluster: kube-system uid $($K get namespace kube-system -o jsonpath='{.metadata.uid}')  api $($K config view --minify -o jsonpath='{.clusters[0].cluster.server}')"

echo; echo "################ C6: create PVC"
cat <<'EOF' | $KA apply -f - 2>&1
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: acc-c68}
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: longhorn
  resources: {requests: {storage: 1Gi}}
---
apiVersion: v1
kind: Pod
metadata: {name: c68-writer, labels: {app: acc}}
spec:
  restartPolicy: Never
  nodeName: veridex-agent-1
  containers:
    - name: w
      image: docker.io/library/busybox:1.37.0
      command: ["sh","-c","cd /data && dd if=/dev/urandom of=blob bs=1M count=50 conv=fsync 2>&1 && sha256sum blob > blob.sha256 && sync && echo WRITTEN $(cat blob.sha256) && sleep 3600"]
      volumeMounts: [{name: d, mountPath: /data}]
  volumes: [{name: d, persistentVolumeClaim: {claimName: acc-c68}}]
EOF
timeout 150 bash -c "until $KA logs c68-writer 2>/dev/null | grep -q WRITTEN; do sleep 3; done"
run $KA get pvc acc-c68
PV=$($KA get pvc acc-c68 -o jsonpath='{.spec.volumeName}')

echo; echo "################ C7: write data (writer output verbatim)"
run $KA logs c68-writer
echo "[$(ts)] volume after write:"; vol "$PV"; reps "$PV"

echo; echo "################ C8: detach (delete the writer pod), then reschedule to a different node"
run $KA delete pod c68-writer --wait=true
sleep 5
echo "[$(ts)] volume after the writer pod is gone:"; vol "$PV"
cat <<'EOF' | $KA apply -f - 2>&1
apiVersion: v1
kind: Pod
metadata: {name: c68-reader, labels: {app: acc}}
spec:
  restartPolicy: Never
  nodeName: veridex-agent-2
  containers:
    - name: r
      image: docker.io/library/busybox:1.37.0
      command: ["sh","-c","cd /data && sha256sum -c blob.sha256 && cat blob.sha256 && ls -l blob && echo CHECKED && sleep 3600"]
      volumeMounts: [{name: d, mountPath: /data}]
  volumes: [{name: d, persistentVolumeClaim: {claimName: acc-c68}}]
EOF
timeout 150 bash -c "until $KA logs c68-reader 2>/dev/null | grep -q CHECKED; do sleep 3; done"
run $KA get pod c68-reader -o wide
echo "[$(ts)] checksum verification on the NEW node (reader pinned to veridex-agent-2; writer was on veridex-agent-1):"; run $KA logs c68-reader
echo "[$(ts)] volume attached to:"; vol "$PV"
run $KA delete pod c68-reader --wait=true
run $KA delete pvc acc-c68 --wait=true

echo; echo "################ C2 adversarial: 4 replicas requested, only 3 storage nodes exist"
cat <<'EOF' | $K apply -f - 2>&1
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata: {name: acc-four-replica}
provisioner: driver.longhorn.io
reclaimPolicy: Delete
parameters: {numberOfReplicas: "4", staleReplicaTimeout: "30", dataEngine: "v1"}
EOF
cat <<'EOF' | $KA apply -f - 2>&1
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: acc-four}
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: acc-four-replica
  resources: {requests: {storage: 1Gi}}
---
apiVersion: v1
kind: Pod
metadata: {name: four-user}
spec:
  restartPolicy: Never
  nodeName: veridex-agent-1
  containers:
    - name: c
      image: docker.io/library/busybox:1.37.0
      command: ["sh","-c","echo mounted; sleep 3600"]
      volumeMounts: [{name: d, mountPath: /data}]
  volumes: [{name: d, persistentVolumeClaim: {claimName: acc-four}}]
EOF
timeout 90 bash -c "until [ -n \"\$($KA get pvc acc-four -o jsonpath='{.spec.volumeName}')\" ]; do sleep 3; done"
sleep 30
FV=$($KA get pvc acc-four -o jsonpath='{.spec.volumeName}')
echo "[$(ts)] volume $FV:"; vol "$FV"; reps "$FV"
echo "[$(ts)] Scheduled condition and replica node ids:"
$K -n longhorn-system get volumes.longhorn.io "$FV" -o json | python -c "
import sys,json
v=json.load(sys.stdin)
for c in v['status'].get('conditions',[]):
    if c['type']=='Scheduled': print('  Scheduled=',c['status'],'reason=',c.get('reason'),'message=',c.get('message'))"
$K -n longhorn-system get replicas.longhorn.io -o json | python -c "
import sys,json
n=[r['spec']['nodeID'] or '(unscheduled)' for r in json.load(sys.stdin)['items'] if r['spec']['volumeName']=='$FV']
print('  nodeIDs:', sorted(n), '| distinct scheduled nodes:', len({x for x in n if x!='(unscheduled)'}), 'of', len([x for x in n if x!='(unscheduled)']), 'scheduled replicas')"
echo "[$(ts)] pod events:"; $KA describe pod four-user | sed -n '/Events:/,$p'
run $KA delete pod four-user --wait=true
run $KA delete pvc acc-four --wait=true
run $K delete storageclass acc-four-replica
echo; echo "=== end $(ts)"
