# Runs Gate 22's live S3 checks (G22-C2, G22-C6, G22-C7) from a workstation
# and writes their evidence files. Operator-run: it uses the break-glass
# kubeconfig for the port-forward, the CA and the MinIO root credentials,
# which it reads from the live Secret the StatefulSet itself uses, so they
# are the credentials actually deployed. No SOPS key is needed.
#
# Writes to MinIO: exactly one 512 KiB object (G22-C7) under a fresh
# gate13/<timestamp>-<nonce>/ prefix in the gate13-acceptance bucket. G22-C2
# and G22-C6 only read. Nothing is deleted.
#
# Secrets: the root credentials live only in this process's environment and
# are removed in `finally`. Nothing prints them. The CA file is a public
# certificate.
#
# Prerequisite: the API tunnel is up (scripts/start-netcup-kube-tunnel.ps1).
# Run from the repository root at the commit being tested, working tree clean.

#Requires -Version 7
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$ExpectedUID = 'd7d8a462-c503-49ed-a1e0-899f372f9465'
$Breakglass  = Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'
$Namespace   = 'veridex-object'
$LocalPort   = 19010
$PlanPath    = 'docs/Engineering Documents/Initial Stages Plan.txt'
$OutDir      = 'docs/evidence/gates/gate-22/runtime'

# Native commands do not stop on failure under ErrorActionPreference, so each
# git result is checked: an empty commit would otherwise reach the evidence.
$dirty = git status --porcelain
if ($LASTEXITCODE) { throw 'git status failed' }
if ($dirty) { throw 'working tree is not clean: evidence must name a commit that holds exactly what ran' }
$repoCommit = git rev-parse HEAD
if ($LASTEXITCODE -or $repoCommit -notmatch '^[0-9a-f]{40}$') { throw 'could not read the HEAD commit' }
$planCommit = git log -1 --format=%H -- $PlanPath
if ($LASTEXITCODE -or $planCommit -notmatch '^[0-9a-f]{40}$') { throw 'the plan has no commit' }
$planDirty = git status --porcelain -- $PlanPath
if ($LASTEXITCODE) { throw 'git status failed' }
if ($planDirty) { throw 'plan is modified' }
# Hash the blob as stored in Git (skill section 1). PowerShell pipelines
# re-encode text, so the bytes go through cmd's redirection to a file.
$tmpPlan = New-TemporaryFile
try {
    & cmd /c "git show `"${planCommit}:$PlanPath`" > `"$tmpPlan`""
    if ($LASTEXITCODE) { throw 'could not read the committed plan' }
    $planSha = (Get-FileHash -Algorithm SHA256 $tmpPlan).Hash.ToLower()
} finally { Remove-Item $tmpPlan -Force }
if ($planSha -eq 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855') { throw 'the plan hashed as empty' }

$uid = kubectl --kubeconfig $Breakglass get namespace kube-system -o jsonpath='{.metadata.uid}'
if ($LASTEXITCODE) { throw 'could not read the kube-system UID: is the API tunnel up?' }
if ($uid -ne $ExpectedUID) { throw "wrong cluster: kube-system UID $uid, expected $ExpectedUID" }

$ca = Join-Path ([IO.Path]::GetTempPath()) "minio-ca-$PID.crt"
$pf = $null
try {
    $b64 = kubectl --kubeconfig $Breakglass -n $Namespace get secret minio-tls -o 'jsonpath={.data.ca\.crt}'
    if ($LASTEXITCODE -or -not $b64) { throw 'could not read ca.crt from Secret minio-tls' }
    [IO.File]::WriteAllBytes($ca, [Convert]::FromBase64String($b64))

    $pf = Start-Process kubectl -PassThru -NoNewWindow -ArgumentList @(
        '--kubeconfig', $Breakglass, '-n', $Namespace, 'port-forward', 'svc/minio', "${LocalPort}:9000")
    $deadline = (Get-Date).AddSeconds(20)
    while (-not (Test-NetConnection 127.0.0.1 -Port $LocalPort -InformationLevel Quiet -WarningAction SilentlyContinue)) {
        if ((Get-Date) -gt $deadline -or $pf.HasExited) { throw 'port-forward did not come up' }
        Start-Sleep -Milliseconds 500
    }

    # Decoded straight into this process's environment; never printed.
    foreach ($pair in @(@('MINIO_ROOT_USER', 'rootUser'), @('MINIO_ROOT_PASSWORD', 'rootPassword'))) {
        $v = kubectl --kubeconfig $Breakglass -n $Namespace get secret minio-root-credentials -o "jsonpath={.data.$($pair[1])}"
        if ($LASTEXITCODE -or -not $v) { throw "could not read $($pair[1]) from Secret minio-root-credentials" }
        Set-Item "Env:$($pair[0])" ([Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($v)))
        Remove-Variable v
    }
    if (-not $env:MINIO_ROOT_USER -or -not $env:MINIO_ROOT_PASSWORD) { throw 'the MinIO root credentials decoded empty' }

    New-Item -ItemType Directory -Force $OutDir | Out-Null
    Push-Location tools/gate13-minio-acceptance
    try {
        go run . -check 'G22-C2,G22-C6,G22-C7' `
            -kubeconfig $Breakglass `
            -ca-cert $ca -dial-override "127.0.0.1:$LocalPort" `
            -out (Join-Path '..' '..' $OutDir) `
            -repo-commit $repoCommit -plan-commit $planCommit -plan-sha256 $planSha `
            -captured-by operator-captured
        $code = $LASTEXITCODE
    } finally { Pop-Location }
    Write-Host "harness exit status: $code; evidence in $OutDir"
    exit $code
} finally {
    Remove-Item Env:MINIO_ROOT_USER, Env:MINIO_ROOT_PASSWORD -ErrorAction SilentlyContinue
    if ($pf -and -not $pf.HasExited) { Stop-Process -Id $pf.Id -Force }
    Remove-Item $ca -Force -ErrorAction SilentlyContinue
}
