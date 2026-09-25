<#
.SYNOPSIS
Creates the auth CNPG cluster's Backblaze B2 writer key, proves its limits,
and writes it SOPS-encrypted for Git.

.DESCRIPTION
Operator-run (it needs a B2 session that can create keys; this script never
sees that session's credentials). Mirrors how cnpg-b2-writer was made for the
main cluster (docs/security/secret-register.yml), one step stricter: the key is
restricted to the auth/ prefix of veridex-cnpg-backup, so a leaked auth backup
key cannot touch main/ or temporal/ backups (Gate 21: one key per producer).

Steps, each of which aborts on failure:
  1. Preconditions: repo root, sops present, no existing output or custody
     file, operator B2 session works, no key with this name exists.
  2. Create the key: bucket veridex-cnpg-backup, name prefix auth/,
     capabilities listBuckets,listFiles,readFiles,writeFiles -- no deleteFiles,
     no writeFileRetentions, no bypassGovernance. No expiry, matching the
     recorded exception for cnpg-b2-writer (review at Gate 20 or 2026-12-21).
  3. Prove it adversarially with the NEW key, in an isolated B2 session:
       upload under auth/          -> must succeed
       upload under main/          -> must be DENIED (prefix restriction)
       delete the auth/ probe      -> must be DENIED (no deleteFiles)
       the probe still exists      -> must be true
     If any proof fails, the key is deleted again and nothing is written.
  4. Custody copy at ~/.config/veridex/b2-cnpg-backup-auth-writer-key,
     readable by the current user only.
  5. Secret auth-cnpg-b2-writer (veridex-auth; ACCESS_KEY_ID /
     ACCESS_SECRET_KEY) encrypted by sops through .sops.yaml (both age
     recipients) straight from memory; the plaintext never touches disk.

Idempotent by refusal: a second run stops at step 1 instead of creating a
duplicate key. The secret half of a B2 key is only returned once, so a
re-issue means deleting the old key and the two output files first.

.EXAMPLE
b2 account authorize          # once, with a key that has writeKeys
pwsh ./scripts/New-AuthCnpgB2Writer.ps1
#>
[CmdletBinding()]
param(
    [string]$Bucket = 'veridex-cnpg-backup',
    [string]$Prefix = 'auth/',
    [string]$KeyName = 'veridex-cnpg-backup-auth-writer',
    [string]$OutputPath = 'kubernetes/platform/databases/auth/auth-cnpg-b2-writer.enc.yaml',
    [string]$CustodyPath = (Join-Path $HOME '.config/veridex/b2-cnpg-backup-auth-writer-key'),
    # How to run the b2 CLI v4. The default avoids the pip console launcher,
    # which is broken on some Windows installs.
    [string[]]$B2Command = @('py', '-3.11', '-m', 'b2._internal.b2v4'),
    # Test hook: skip the typed confirmation.
    [switch]$Confirmed
)

$ErrorActionPreference = 'Stop'
$Capabilities = 'listBuckets,listFiles,readFiles,writeFiles'

function Invoke-B2 {
    param([string[]]$Arguments, [hashtable]$Environment = @{})
    $psi = [Diagnostics.ProcessStartInfo]::new()
    $psi.FileName = $B2Command[0]
    foreach ($a in ($B2Command | Select-Object -Skip 1)) { [void]$psi.ArgumentList.Add($a) }
    foreach ($a in $Arguments) { [void]$psi.ArgumentList.Add($a) }
    foreach ($k in $Environment.Keys) { $psi.Environment[$k] = $Environment[$k] }
    $psi.UseShellExecute = $false
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $p = [Diagnostics.Process]::Start($psi)
    $out = $p.StandardOutput.ReadToEnd()
    $err = $p.StandardError.ReadToEnd()
    $p.WaitForExit()
    [pscustomobject]@{ Code = $p.ExitCode; Out = $out; Err = $err }
}

$keyId = $null
$appKey = $null
$probeInfo = $null
$created = $false
try {
    # --- 1. Preconditions ------------------------------------------------
    if (-not (Test-Path -LiteralPath '.sops.yaml')) { throw 'Run from the repository root (no .sops.yaml here).' }
    if (-not (Get-Command sops -ErrorAction SilentlyContinue)) { throw "Required command 'sops' is not on PATH." }
    if (-not $Prefix.EndsWith('/')) { throw "Prefix must end with '/': $Prefix" }
    foreach ($path in @($OutputPath, $CustodyPath)) {
        if (Test-Path -LiteralPath $path) {
            throw "Refusing to continue: $path already exists. A B2 key's secret is only returned once; delete the old key and both files to re-issue."
        }
    }
    $session = Invoke-B2 @('account', 'get')
    if ($session.Code -ne 0) {
        throw "No working B2 session. Run 'b2 account authorize' with a key that has writeKeys, then retry."
    }
    $keys = Invoke-B2 @('key', 'list')
    if ($keys.Code -ne 0) { throw "b2 key list failed: $($keys.Err.Trim())" }
    if ($keys.Out -split "`n" | Where-Object { ($_ -split '\s+') -contains $KeyName }) {
        throw "A B2 key named $KeyName already exists. Delete it first to re-issue."
    }

    Write-Host "About to create B2 key '$KeyName': bucket $Bucket, prefix $Prefix, capabilities $Capabilities, no expiry."
    if (-not $Confirmed) {
        if ((Read-Host "Type $KeyName to confirm") -cne $KeyName) { throw 'Confirmation did not match.' }
    }

    # --- 2. Create the key ----------------------------------------------
    $create = Invoke-B2 @('key', 'create', '--bucket', $Bucket, '--name-prefix', $Prefix, $KeyName, $Capabilities)
    if ($create.Code -ne 0) { throw "b2 key create failed: $($create.Err.Trim())" }
    $parts = $create.Out.Trim() -split '\s+'
    if ($parts.Count -ne 2) { throw 'Unexpected b2 key create output; nothing written.' }
    $keyId, $appKey = $parts
    $created = $true
    Write-Host "Created key $KeyName (id $keyId)."

    # --- 3. Adversarial proof with the new key, isolated session ---------
    $probeInfo = Join-Path ([IO.Path]::GetTempPath()) ("b2-probe-" + [guid]::NewGuid() + '.sqlite')
    $probeEnv = @{
        B2_APPLICATION_KEY_ID = $keyId
        B2_APPLICATION_KEY    = $appKey
        B2_ACCOUNT_INFO       = $probeInfo
    }
    $stamp = (Get-Date).ToUniversalTime().ToString('yyyyMMddTHHmmssZ')
    $local = [IO.Path]::GetTempFileName()
    [IO.File]::WriteAllText($local, "auth-cnpg-b2-writer key probe $stamp`n")
    $inside = "$Prefix.key-probe/$stamp.txt"
    $outside = "main/.key-probe-auth-writer/$stamp.txt"

    $up = Invoke-B2 @('file', 'upload', $Bucket, $local, $inside) $probeEnv
    if ($up.Code -ne 0) { throw "PROOF FAILED: upload under $Prefix was refused: $($up.Err.Trim())" }
    $escape = Invoke-B2 @('file', 'upload', $Bucket, $local, $outside) $probeEnv
    if ($escape.Code -eq 0) { throw "PROOF FAILED: the key wrote OUTSIDE $Prefix ($outside)." }
    $del = Invoke-B2 @('rm', "b2://$Bucket/$inside") $probeEnv
    $still = Invoke-B2 @('ls', "b2://$Bucket/$inside") $probeEnv
    if ($still.Code -ne 0 -or $still.Out -notmatch [regex]::Escape($inside)) {
        throw "PROOF FAILED: the key deleted or hid its own upload ($inside); it must not hold deleteFiles."
    }
    Write-Host 'Proof passed: upload under prefix accepted; upload outside prefix denied; delete denied; probe still present.'
    if ($del.Code -eq 0) { Write-Warning 'b2 rm exited 0 but the probe is still present (treated as denied).' }

    # --- 4. Custody copy -------------------------------------------------
    $custodyDir = Split-Path -Parent $CustodyPath
    if (-not (Test-Path -LiteralPath $custodyDir)) { New-Item -ItemType Directory -Path $custodyDir | Out-Null }
    [IO.File]::WriteAllText($CustodyPath,
        "B2_CNPG_AUTH_WRITER_KEY_ID=$keyId`nB2_CNPG_AUTH_WRITER_APP_KEY=$appKey`n",
        [Text.UTF8Encoding]::new($false))
    if ($IsWindows) {
        & icacls $CustodyPath /inheritance:r /grant:r "$($env:USERNAME):(R,W)" | Out-Null
    } else {
        & chmod 600 $CustodyPath
    }

    # --- 5. SOPS-encrypted Secret, from memory ---------------------------
    $secret = [ordered]@{
        apiVersion = 'v1'
        kind       = 'Secret'
        metadata   = [ordered]@{ name = 'auth-cnpg-b2-writer'; namespace = 'veridex-auth' }
        type       = 'Opaque'
        stringData = [ordered]@{ ACCESS_KEY_ID = $keyId; ACCESS_SECRET_KEY = $appKey }
    } | ConvertTo-Json -Depth 8

    $psi = [Diagnostics.ProcessStartInfo]::new()
    $psi.FileName = (Get-Command sops).Source
    foreach ($a in @('encrypt', '--filename-override', $OutputPath, '--input-type', 'json', '--output-type', 'yaml')) {
        [void]$psi.ArgumentList.Add($a)
    }
    $psi.UseShellExecute = $false
    $psi.RedirectStandardInput = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $sops = [Diagnostics.Process]::Start($psi)
    $sops.StandardInput.Write($secret)
    $sops.StandardInput.Close()
    $encrypted = $sops.StandardOutput.ReadToEnd()
    $sopsErr = $sops.StandardError.ReadToEnd()
    $sops.WaitForExit()
    if ($sops.ExitCode -ne 0 -or [string]::IsNullOrWhiteSpace($encrypted)) {
        throw "SOPS encryption failed; no manifest written: $sopsErr"
    }
    $recipients = ([regex]::Matches($encrypted, 'BEGIN AGE ENCRYPTED FILE')).Count
    if ($encrypted -notmatch 'ENC\[' -or $encrypted.Contains($appKey) -or $encrypted.Contains($keyId) -or $recipients -lt 2) {
        throw 'Encrypted output failed validation (plaintext present or fewer than two age recipients); nothing written.'
    }
    $header = @"
# Backblaze B2 application key for the auth CNPG Cluster's Barman Cloud
# ObjectStore (11-objectstore.yaml). Key ${KeyName}: bucket-restricted to
# $Bucket AND name-prefix-restricted to $Prefix; capabilities
# $Capabilities -- no deleteFiles, no writeFileRetentions, no
# bypassGovernance. Written by scripts/New-AuthCnpgB2Writer.ps1, which
# proved the limits at creation.

"@
    [IO.File]::WriteAllText([IO.Path]::GetFullPath($OutputPath, (Get-Location).Path), $header + $encrypted, [Text.UTF8Encoding]::new($false))
    $created = $false  # success: keep the key

    Write-Host "Wrote $OutputPath (encrypted to $recipients age recipients) and custody copy $CustodyPath."
    Write-Host "Key ID (not secret): $keyId"
    Write-Host 'Next: commit the .enc.yaml; the ksops generator and secret-register entry follow in the same change.'
}
finally {
    if ($created -and $keyId) {
        Write-Warning "Deleting key $keyId because the run did not complete."
        [void](Invoke-B2 @('key', 'delete', $keyId))
    }
    if ($probeInfo -and (Test-Path -LiteralPath $probeInfo)) { Remove-Item -LiteralPath $probeInfo -Force }
    $appKey = $null
    $secret = $null
}
