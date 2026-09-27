# Runs Gate 22's live S3 checks (G22-C2, G22-C6, G22-C7) from a workstation
# and writes their evidence files. Operator-run: it uses the break-glass
# kubeconfig for the port-forward and CA read, and the SOPS-encrypted MinIO
# root credentials.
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
$CredFile    = 'kubernetes/platform/object-storage/minio-root-credentials.enc.yaml'

if (git status --porcelain) { throw 'working tree is not clean: evidence must name a commit that holds exactly what ran' }
$repoCommit = git rev-parse HEAD
$planCommit = git log -1 --format=%H -- $PlanPath
if (git status --porcelain -- $PlanPath) { throw 'plan is modified' }
# Hash the blob as stored in Git (skill section 1). PowerShell pipelines
# re-encode text, so the bytes go through cmd's redirection to a file.
$tmpPlan = New-TemporaryFile
try {
    & cmd /c "git show `"${planCommit}:$PlanPath`" > `"$tmpPlan`""
    if ($LASTEXITCODE) { throw 'could not read the committed plan' }
    $planSha = (Get-FileHash -Algorithm SHA256 $tmpPlan).Hash.ToLower()
} finally { Remove-Item $tmpPlan -Force }

# Resolve SOPS and its key before touching the cluster, so a missing tool
# fails here rather than after the port-forward is open. sops.exe is often
# on Git Bash's PATH but not PowerShell's.
$Sops = (Get-Command sops -ErrorAction SilentlyContinue)?.Source
if (-not $Sops -and (Test-Path (Join-Path $HOME 'bin/sops.exe'))) { $Sops = Join-Path $HOME 'bin/sops.exe' }
if (-not $Sops) { throw 'sops not found on PATH or in ~/bin' }
$defaultKey = Join-Path $env:APPDATA 'sops/age/keys.txt'
if (-not $env:SOPS_AGE_KEY_FILE -and -not (Test-Path $defaultKey)) {
    throw "no age key: set `$env:SOPS_AGE_KEY_FILE to the operator cluster key file (or place it at $defaultKey)"
}
if ($env:SOPS_AGE_KEY_FILE -and -not (Test-Path $env:SOPS_AGE_KEY_FILE)) {
    throw "SOPS_AGE_KEY_FILE points to a file that does not exist"
}

$uid = kubectl --kubeconfig $Breakglass get namespace kube-system -o jsonpath='{.metadata.uid}'
if ($uid -ne $ExpectedUID) { throw "wrong cluster: kube-system UID $uid, expected $ExpectedUID" }

$ca = Join-Path ([IO.Path]::GetTempPath()) "minio-ca-$PID.crt"
$pf = $null
try {
    $b64 = kubectl --kubeconfig $Breakglass -n $Namespace get secret minio-tls -o 'jsonpath={.data.ca\.crt}'
    [IO.File]::WriteAllBytes($ca, [Convert]::FromBase64String($b64))

    $pf = Start-Process kubectl -PassThru -NoNewWindow -ArgumentList @(
        '--kubeconfig', $Breakglass, '-n', $Namespace, 'port-forward', 'svc/minio', "${LocalPort}:9000")
    $deadline = (Get-Date).AddSeconds(20)
    while (-not (Test-NetConnection 127.0.0.1 -Port $LocalPort -InformationLevel Quiet -WarningAction SilentlyContinue)) {
        if ((Get-Date) -gt $deadline -or $pf.HasExited) { throw 'port-forward did not come up' }
        Start-Sleep -Milliseconds 500
    }

    $env:MINIO_ROOT_USER     = & $Sops -d --extract '["stringData"]["rootUser"]' $CredFile
    $env:MINIO_ROOT_PASSWORD = & $Sops -d --extract '["stringData"]["rootPassword"]' $CredFile
    if (-not $env:MINIO_ROOT_USER -or -not $env:MINIO_ROOT_PASSWORD) { throw 'could not decrypt the MinIO root credentials' }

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
