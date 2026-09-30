# Strengthens G13-C8's heal proof beyond the native metrics
# (minio_cluster_health_erasure_set_healing_drives == 0, which shows nothing
# is CURRENTLY healing but not that a heal ran and finished for the objects
# G13-C4 wrote during the outage). Runs `mc admin heal` for real (this
# pinned image has no --dry-run flag) against the whole gate13-acceptance
# bucket, which is a superset of the outage-window prefix. Healing only
# repairs; it never deletes or overwrites healthy data, so this is safe to
# run any number of times.
#
# Operator-run: needs the MinIO root credentials, which never leave the
# cluster or this script's process -- they are referenced by the Job as
# secretKeyRef (never printed by `kubectl describe`/`get -o yaml`, and never
# passed as a command-line argument, which this image's own banner warns
# gets recorded in container logs) and read by a shell inside the pod only
# to build the MC_HOST_local alias string.
#
# Uses the exact same digest-pinned image as the already-reviewed
# minio-bucket-policy CronJob (kubernetes/platform/object-storage/
# 06-bucket-policy.yaml) rather than introducing a new, unpinned `mc`
# download onto the workstation.
#
# Prerequisite: the API tunnel is up (scripts/start-netcup-kube-tunnel.ps1).
# Run from the repository root at the commit being tested, working tree clean.

#Requires -Version 7
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$ExpectedUID = 'd7d8a462-c503-49ed-a1e0-899f372f9465'
$Breakglass  = Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'
$Namespace   = 'veridex-object'
$JobName     = "gate13-heal-audit-$(Get-Date -Format 'yyyyMMddHHmmss')"
$McImage     = 'quay.io/minio/minio@sha256:14cea493d9a34af32f524e538b8346cf79f3321eff8e708c1e2960462bd8936e'
$PlanPath    = 'docs/Engineering Documents/Initial Stages Plan.txt'
$OutDir      = 'docs/evidence/gates/gate-13/runtime/closure'

function Kube { kubectl --kubeconfig $Breakglass @args }

$dirty = git status --porcelain
if ($LASTEXITCODE) { throw 'git status failed' }
if ($dirty) { throw 'working tree is not clean: evidence must name a commit that holds exactly what ran' }
$repoCommit = git rev-parse HEAD
if ($LASTEXITCODE -or $repoCommit -notmatch '^[0-9a-f]{40}$') { throw 'could not read the HEAD commit' }
$planCommit = git log -1 --format=%H -- $PlanPath
if ($LASTEXITCODE -or $planCommit -notmatch '^[0-9a-f]{40}$') { throw 'the plan has no commit' }
$tmpPlan = New-TemporaryFile
try {
    & cmd /c "git show `"${planCommit}:$PlanPath`" > `"$tmpPlan`""
    if ($LASTEXITCODE) { throw 'could not read the committed plan' }
    $planSha = (Get-FileHash -Algorithm SHA256 $tmpPlan).Hash.ToLower()
} finally { Remove-Item $tmpPlan -Force }

$uid = Kube get namespace kube-system -o jsonpath='{.metadata.uid}'
if ($LASTEXITCODE) { throw 'could not read the kube-system UID: is the API tunnel up?' }
if ($uid -ne $ExpectedUID) { throw "wrong cluster: kube-system UID $uid, expected $ExpectedUID" }
$api = Kube config view --minify -o 'jsonpath={.clusters[0].cluster.server}'

$jobYaml = @"
apiVersion: batch/v1
kind: Job
metadata:
  name: $JobName
  namespace: $Namespace
  labels:
    veridex.io/purpose: gate13-heal-audit
spec:
  backoffLimit: 0
  ttlSecondsAfterFinished: 3600
  template:
    metadata:
      labels:
        # O17: admitted to MinIO by the veridex-object network policy.
        veridex.io/minio-client: admin
    spec:
      restartPolicy: Never
      # O17: veridex-object enforces Pod Security `restricted` and has no
      # use for an API token. `default` there carries none.
      automountServiceAccountToken: false
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        runAsGroup: 1000
        seccompProfile: { type: RuntimeDefault }
      containers:
        - name: mc
          image: $McImage
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities: { drop: [ALL] }
          resources:
            requests: { cpu: 50m, memory: 64Mi }
            limits: { memory: 256Mi }
          volumeMounts:
            - { name: tmp, mountPath: /tmp }
          command: ['/bin/sh', '-c']
          args:
            - |
              set -eu
              export MC_CONFIG_DIR=/tmp/.mc
              export MC_HOST_local="https://`${MINIO_ROOT_USER}:`${MINIO_ROOT_PASSWORD}@minio.veridex-object.svc.cluster.local:9000"
              mc admin heal --force --json --insecure local/gate13-acceptance
          env:
            - name: MINIO_ROOT_USER
              valueFrom: { secretKeyRef: { name: minio-root-credentials, key: rootUser } }
            - name: MINIO_ROOT_PASSWORD
              valueFrom: { secretKeyRef: { name: minio-root-credentials, key: rootPassword } }
      volumes:
        - { name: tmp, emptyDir: {} }
"@

New-Item -ItemType Directory -Force $OutDir | Out-Null
$manifestFile = Join-Path ([IO.Path]::GetTempPath()) "$JobName.yaml"
try {
    Set-Content -Path $manifestFile -Value $jobYaml -Encoding utf8NoBOM
    Kube apply -f $manifestFile | Out-Null
    if ($LASTEXITCODE) { throw 'could not create the Job' }

    $deadline = (Get-Date).AddMinutes(5)
    $phase = ''
    while ((Get-Date) -lt $deadline) {
        $phase = Kube -n $Namespace get job $JobName -o jsonpath='{.status.succeeded}{.status.failed}'
        if ($phase -match '1') { break }
        Start-Sleep -Seconds 5
    }
    $succeeded = (Kube -n $Namespace get job $JobName -o jsonpath='{.status.succeeded}')
    $log = Kube -n $Namespace logs "job/$JobName" 2>&1
    Write-Host "Job $JobName succeeded=$succeeded"
    Write-Host $log

    # The log is mc's --json heal report: object/drive state, never a
    # credential (MC_HOST_local is exported, not printed; set -e without -x
    # means the shell does not echo the command line either).
    if ($log -match 'MINIO_ROOT_PASSWORD' -or $log -match 'rootPassword') {
        throw 'refusing to write evidence: the captured log appears to reference a credential name/value unexpectedly'
    }

    $result = if ($succeeded -eq '1') { 'PASS' } else { 'FAIL' }
    $lines = @(
        'gate: 13'
        'check: G13-C8-HEAL-AUDIT (strengthens the native-metrics heal proof)'
        "captured_utc: $((Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'))"
        "repo_commit: $repoCommit"
        "plan_commit: $planCommit"
        "plan_sha256: $planSha"
        "target_identity: kube-system namespace UID $uid; API $api"
        'captured_by: operator-captured'
        "command: kubectl apply -f <Job manifest running 'mc admin heal --force --json --insecure local/gate13-acceptance', credentials via secretKeyRef>"
        "exit_status: $(if ($succeeded -eq '1') { 0 } else { 1 })"
        'proof_class: live'
        "result: $result"
        'limitations: This image has no --dry-run flag for admin heal, so it ran for real; healing only repairs objects already found broken and never deletes or overwrites healthy data, so this is safe regardless of outcome. Scoped to the whole gate13-acceptance bucket (a superset of the outage-window prefix), not exhaustively to that one prefix, because the pinned mc image''s admin heal usage was not confirmed to accept a sub-prefix target beyond alias/bucket. --insecure is used because this Job has no CA mounted; TLS is still exercised end-to-end by G13-C2/C3, which do verify against the CA, so this run does not weaken that proof, only this one heal-status check.'
        ''
        'mc admin heal --force --json --insecure local/gate13-acceptance'
        ''
        $log
    )
    Set-Content -Path (Join-Path $OutDir 'g13-c8-heal-audit.txt') -Value $lines -Encoding utf8NoBOM
    Write-Host "evidence in $OutDir/g13-c8-heal-audit.txt"
    if ($result -ne 'PASS') { exit 1 }
} finally {
    Kube -n $Namespace delete job $JobName --ignore-not-found=true --wait=false | Out-Null
    Remove-Item $manifestFile -Force -ErrorAction SilentlyContinue
}
