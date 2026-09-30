# Runs Gate 13's acceptance checks G13-C1..C6 in one invocation, then G13-C12
# (audit events reach Loki), and writes their evidence files. Operator-run:
# it uses the break-glass kubeconfig for the port-forwards, the CA, the MinIO
# root credentials (read from the live Secret the StatefulSet uses) and the
# pod deletion G13-C4 performs.
#
# DESTRUCTIVE. G13-C4 deletes pod minio-3 with grace period 0 while writers
# are in flight. Run it only with the authorization given for this action in
# the Gate 13 closure session (skill section 6). The script refuses to start
# unless the set is fully healthy, because killing a pod of a set that is
# already missing one drive would lose write quorum (EC:2 on four drives).
#
# Writes to MinIO: objects under a fresh gate13/<timestamp>-<nonce>/ prefix in
# the gate13-acceptance bucket (5 GiB hard quota, 7-day expiry). Nothing
# outside that prefix is written or deleted.
#
# Why C1..C6 run together: C5 proves the recovery of the instance C4 stopped,
# and C6 reconciles against the writes C4 left in doubt. Both are held in the
# harness process, so a split run cannot pass them.
#
# Why the S3 port-forward targets pod minio-0, not svc/minio: a Service
# port-forward pins one backing pod chosen at start. If that were minio-3,
# C4's kill would cut the test's own connection and fail a set that stayed
# available. The harness stops the last ordinal (minio-3), so minio-0 is
# never the victim; the script asserts that.
#
# Secrets: the root credentials live only in this process's environment and
# are removed in `finally`. Nothing prints them. The C12 query prints event
# counts only, never event bodies, because events carry the root access key
# id. The CA file is a public certificate.
#
# Prerequisite: the API tunnel is up (scripts/start-netcup-kube-tunnel.ps1).
# Run from the repository root at the commit being tested, working tree clean.

#Requires -Version 7
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$ExpectedUID = 'd7d8a462-c503-49ed-a1e0-899f372f9465'
$Breakglass  = Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'
$Namespace   = 'veridex-object'
$S3Pod       = 'minio-0'
$Victim      = 'minio-3'
$S3Port      = 19013
$LokiPort    = 19113
$PlanPath    = 'docs/Engineering Documents/Initial Stages Plan.txt'
$OutDir      = 'docs/evidence/gates/gate-13/runtime/closure'

function Kube { kubectl --kubeconfig $Breakglass @args }

# Native commands do not stop on failure under ErrorActionPreference, so each
# git result is checked: an empty commit would otherwise reach the evidence.
$dirty = git status --porcelain
if ($LASTEXITCODE) { throw 'git status failed' }
if ($dirty) { throw 'working tree is not clean: evidence must name a commit that holds exactly what ran' }
$repoCommit = git rev-parse HEAD
if ($LASTEXITCODE -or $repoCommit -notmatch '^[0-9a-f]{40}$') { throw 'could not read the HEAD commit' }
$planCommit = git log -1 --format=%H -- $PlanPath
if ($LASTEXITCODE -or $planCommit -notmatch '^[0-9a-f]{40}$') { throw 'the plan has no commit' }
# Hash the blob as stored in Git (skill section 1). PowerShell pipelines
# re-encode text, so the bytes go through cmd's redirection to a file.
$tmpPlan = New-TemporaryFile
try {
    & cmd /c "git show `"${planCommit}:$PlanPath`" > `"$tmpPlan`""
    if ($LASTEXITCODE) { throw 'could not read the committed plan' }
    $planSha = (Get-FileHash -Algorithm SHA256 $tmpPlan).Hash.ToLower()
} finally { Remove-Item $tmpPlan -Force }
if ($planSha -eq 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855') { throw 'the plan hashed as empty' }

$uid = Kube get namespace kube-system -o jsonpath='{.metadata.uid}'
if ($LASTEXITCODE) { throw 'could not read the kube-system UID: is the API tunnel up?' }
if ($uid -ne $ExpectedUID) { throw "wrong cluster: kube-system UID $uid, expected $ExpectedUID" }
$api = Kube config view --minify -o 'jsonpath={.clusters[0].cluster.server}'
if ($LASTEXITCODE -or -not $api) { throw 'could not read the API server URL' }

# Health gate before anything destructive: four pods Ready on one revision,
# and the Argo CD Application Synced/Healthy (no rollout in progress).
$sts = Kube -n $Namespace get statefulset minio -o json | ConvertFrom-Json
if ($LASTEXITCODE) { throw 'could not read StatefulSet minio' }
$st = $sts.status
if ($st.replicas -ne 4 -or $st.readyReplicas -ne 4 -or $st.updatedReplicas -ne 4 -or $st.currentRevision -ne $st.updateRevision) {
    throw "MinIO is not fully healthy (replicas=$($st.replicas) ready=$($st.readyReplicas) updated=$($st.updatedReplicas)); refusing to stop an instance"
}
$app = Kube -n argocd get application minio -o 'jsonpath={.status.sync.status}/{.status.health.status}'
if ($LASTEXITCODE -or $app -ne 'Synced/Healthy') { throw "Argo CD Application minio is '$app', not Synced/Healthy; refusing to stop an instance" }
$pods = (Kube -n $Namespace get pods -l app.kubernetes.io/name=minio -o json | ConvertFrom-Json).items | Sort-Object { $_.metadata.name }
if (@($pods).Count -ne 4 -or $pods[-1].metadata.name -ne $Victim -or $pods[0].metadata.name -ne $S3Pod) {
    throw "expected pods minio-0..minio-3 with $Victim last (the harness's victim) and $S3Pod first"
}
# Readiness is /minio/health/cluster, which reports write quorum, not a heal
# still running from an earlier outage. Stopping an instance mid-heal leaves
# objects written during that outage one shard closer to loss, so a heal in
# progress, an offline drive or a missing metric refuses the run.
function VmOne($expr) {
    $raw = Kube get --raw ("/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?query=" + [Uri]::EscapeDataString($expr))
    if ($LASTEXITCODE) { throw "metrics query failed: $expr" }
    $r = ($raw | ConvertFrom-Json).data.result
    if (@($r).Count -eq 0) { throw "metrics query returned nothing: $expr" }
    return [double]$r[0].value[1]
}
$healing = VmOne 'max(minio_cluster_health_erasure_set_healing_drives)'
$offline = VmOne 'max(minio_cluster_drive_offline_total)'
$online  = VmOne 'min(minio_cluster_drive_online_total)'
if ($healing -ne 0 -or $offline -ne 0 -or $online -ne 4) {
    throw "MinIO drives not settled (healing=$healing offline=$offline online=$online); refusing to stop an instance"
}

$ca = Join-Path ([IO.Path]::GetTempPath()) "minio-ca-$PID.crt"
$pfS3 = $null; $pfLoki = $null
function Wait-Port($port, $proc) {
    $deadline = (Get-Date).AddSeconds(20)
    while (-not (Test-NetConnection 127.0.0.1 -Port $port -InformationLevel Quiet -WarningAction SilentlyContinue)) {
        if ((Get-Date) -gt $deadline -or $proc.HasExited) { throw "port-forward on $port did not come up" }
        Start-Sleep -Milliseconds 500
    }
}
try {
    $b64 = Kube -n $Namespace get secret minio-tls -o 'jsonpath={.data.ca\.crt}'
    if ($LASTEXITCODE -or -not $b64) { throw 'could not read ca.crt from Secret minio-tls' }
    [IO.File]::WriteAllBytes($ca, [Convert]::FromBase64String($b64))

    $pfS3 = Start-Process kubectl -PassThru -NoNewWindow -ArgumentList @(
        '--kubeconfig', $Breakglass, '-n', $Namespace, 'port-forward', "pod/$S3Pod", "${S3Port}:9000")
    Wait-Port $S3Port $pfS3

    # Started before the credential decode below, not after: a process
    # started once MINIO_ROOT_USER/PASSWORD are already in this process's
    # environment inherits them by default. Neither kubectl nor Go needs
    # them, and Loki's own port-forward has no reason to see them at all.
    # Found by the Tier 1 review of this script, 2026-09-27.
    $pfLoki = Start-Process kubectl -PassThru -NoNewWindow -ArgumentList @(
        '--kubeconfig', $Breakglass, '-n', 'monitoring', 'port-forward', 'svc/loki', "${LokiPort}:3100")
    Wait-Port $LokiPort $pfLoki

    # Decoded straight into this process's environment; never printed.
    foreach ($pair in @(@('MINIO_ROOT_USER', 'rootUser'), @('MINIO_ROOT_PASSWORD', 'rootPassword'))) {
        $v = Kube -n $Namespace get secret minio-root-credentials -o "jsonpath={.data.$($pair[1])}"
        if ($LASTEXITCODE -or -not $v) { throw "could not read $($pair[1]) from Secret minio-root-credentials" }
        Set-Item "Env:$($pair[0])" ([Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($v)))
        Remove-Variable v
    }
    if (-not $env:MINIO_ROOT_USER -or -not $env:MINIO_ROOT_PASSWORD) { throw 'the MinIO root credentials decoded empty' }

    New-Item -ItemType Directory -Force $OutDir | Out-Null
    $started = (Get-Date).ToUniversalTime()
    Push-Location tools/gate13-minio-acceptance
    try {
        go run . -check 'G13-C1,G13-C2,G13-C3,G13-C4,G13-C5,G13-C6' -allow-disruption `
            -kubeconfig $Breakglass `
            -ca-cert $ca -dial-override "127.0.0.1:$S3Port" `
            -out (Join-Path '..' '..' $OutDir) `
            -repo-commit $repoCommit -plan-commit $planCommit -plan-sha256 $planSha `
            -captured-by operator-captured
        $code = $LASTEXITCODE
    } finally { Pop-Location }
    Write-Host "harness exit status: $code"

    # G13-C12: MinIO's audit events reach Loki, with signatures redacted.
    # Counts only. The window starts at the harness start, so every event
    # counted is one this run caused or observed. The port-forward itself
    # was started earlier, above, before the credentials existed.
    Start-Sleep -Seconds 15   # Fluent Bit flush interval, so the tail of the run is ingested
    $startNs = ([DateTimeOffset]$started).ToUnixTimeMilliseconds() * 1000000
    $endNs = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds() * 1000000
    function LokiCount($logql) {
        $u = "http://127.0.0.1:$LokiPort/loki/api/v1/query_range?limit=5000&direction=forward&start=$startNs&end=$endNs&query=" + [Uri]::EscapeDataString($logql)
        $r = Invoke-RestMethod -Uri $u
        if ($r.status -ne 'success') { throw "Loki query failed: $logql" }
        $n = 0; foreach ($s in $r.data.result) { $n += @($s.values).Count }
        return $n
    }
    $qAll    = '{job="minio-audit"}'
    $qPut    = '{job="minio-audit"} |= "PutObject"'
    # Two forms of a raw signature: the query-string form (Signature=<hex>)
    # and the header/JSON-map form ("X-Amz-Signature":"<hex>"), which the
    # Fluent Bit filter redacts separately. Checking only the first form was
    # flagged by the Tier 1 review of this script as leaving the second
    # untested; both are checked here even though the acceptance harness
    # never issues a presigned request that would exercise the second form.
    $qRaw    = '{job="minio-audit"} |~ "(Signature=|X-Amz-Signature\":\")[0-9a-f]{16,}"'
    $qRedact = '{job="minio-audit"} |= "Signature=REDACTED"'
    $nAll = LokiCount $qAll; $nPut = LokiCount $qPut; $nRaw = LokiCount $qRaw; $nRedact = LokiCount $qRedact
    $c12 = if ($nAll -gt 0 -and $nPut -gt 0 -and $nRaw -eq 0 -and $nRedact -gt 0) { 'PASS' } else { 'FAIL' }
    $lines = @(
        'gate: 13'
        'check: G13-C12'
        "captured_utc: $((Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'))"
        "repo_commit: $repoCommit"
        "plan_commit: $planCommit"
        "plan_sha256: $planSha"
        "target_identity: kube-system namespace UID $uid; API $api"
        'captured_by: operator-captured'
        "command: Loki query_range via break-glass port-forward svc/loki, window $($started.ToString('yyyy-MM-ddTHH:mm:ssZ')) to capture time; queries: $qAll | $qPut | $qRaw | $qRedact"
        "exit_status: $(if ($c12 -eq 'PASS') { 0 } else { 1 })"
        'proof_class: live'
        "result: $c12"
        'limitations: Counts only; event bodies are not recorded because they carry the root access key id. Proves events for this run reached Loki with signatures redacted; not that no event is ever dropped (MinIO queues in memory while Fluent Bit is unreachable, no queue_dir). Loki returns at most 5000 lines per query, so a count at 5000 is a lower bound. PutObject events are not filtered to this run''s key prefix. Attribution to this run rests on observation, not a proof: a same-window requery scoped to the run''s own prefix (2026-09-28) found 375 of 378 PutObject events under it, and the minio-bucket-policy CronJob''s recorded config-management calls (endstate-quota-lifecycle-audit.md; a live requery also found one SetConfigKV in this same window) never include PutObject. A future producer added to this bucket would inflate the unscoped count without this check noticing.'
        ''
        'Audit logging: events reach Loki during the acceptance run'
        ''
        "audit events in window:                $nAll"
        "  PutObject events:                    $nPut"
        "  raw 64-hex signature present:        $nRaw"
        "  Signature=REDACTED present:          $nRedact"
    )
    Set-Content -Path (Join-Path $OutDir 'g13-c12.txt') -Value $lines -Encoding utf8NoBOM
    Write-Host "G13-C12 $c12 (events=$nAll put=$nPut raw=$nRaw redacted=$nRedact)"
    Write-Host "evidence in $OutDir"
    if ($code -ne 0) { exit $code }
    if ($c12 -ne 'PASS') { exit 1 }
    exit 0
} finally {
    Remove-Item Env:MINIO_ROOT_USER, Env:MINIO_ROOT_PASSWORD -ErrorAction SilentlyContinue
    foreach ($p in @($pfS3, $pfLoki)) { if ($p -and -not $p.HasExited) { Stop-Process -Id $p.Id -Force } }
    Remove-Item $ca -Force -ErrorAction SilentlyContinue
}
