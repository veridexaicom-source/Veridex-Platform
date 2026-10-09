<#
.SYNOPSIS
  Operator test: does the SOPS recovery key alone decrypt a committed file?

.DESCRIPTION
  Plan deliverables D4/D5 (docs/Engineering Documents/unit-15-sops-age-plan.md).
  Run by the OPERATOR in a local terminal, never in an agent session and never
  with a screen share. Copy the Bitwarden entry that holds the key(s) to the
  clipboard first. The script reads the clipboard once, clears it, and:

    1. downloads age (pinned SHA-256) and sops (SHA-256 you pass in) to a
       temporary folder, verifies both, runs them from there, deletes them;
    2. derives the PUBLIC recipient of each key found and says only whether it
       matches the cluster or recovery recipient in .sops.yaml;
    3. decrypts one committed .enc.yaml with the RECOVERY key alone, with every
       other key source disabled; sops verifies the file MAC, so success proves
       the key and the file belong together;
    4. runs a control: a freshly generated throwaway key must FAIL on the same
       file, which proves no other key leaked into the test;
    5. prints SHA-256 and byte count of the plaintext, never the plaintext.

  Nothing is written inside the repository. No private key is printed, logged,
  passed as an argument, or written to disk. Needs network access to github.com.

.PARAMETER SopsSha256
  SHA-256 of sops-v3.13.3.amd64.exe, copied from the official release checksums file
  (https://github.com/getsops/sops/releases/tag/v3.13.3, sops-v3.13.3.checksums.txt).
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^[0-9a-fA-F]{64}$')]
    [string]$SopsSha256
)

# 'Continue' on purpose: Windows PowerShell 5.1 turns native stderr output into a
# terminating error under 'Stop'. Real failures below use explicit throw.
$ErrorActionPreference = 'Continue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

# Pins: docs/security/sops-age.md section 3. age publishes no checksum file, so the
# age SHA-256 is the trust-on-first-use value already pinned in scripts/New-SopsAgeKeys.ps1.
$AgeVersion = 'v1.3.2'
$AgeUrl = "https://github.com/FiloSottile/age/releases/download/$AgeVersion/age-$AgeVersion-windows-amd64.zip"
$AgeSha256 = 'f48d8f8f9ebe903ab5027ed067652f2cc1db94bc206976430133b905dcd8e8c7'
$SopsVersion = 'v3.13.3'
$SopsUrl = "https://github.com/getsops/sops/releases/download/$SopsVersion/sops-$SopsVersion.amd64.exe"

# Public recipients from .sops.yaml (public by design).
$ClusterPrefix = 'age1an645'
$RecoveryPrefix = 'age1u9zkv6lw'

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$work = Join-Path ([IO.Path]::GetTempPath()) ('veridex-rk-' + [guid]::NewGuid().ToString('N'))
$secretPattern = 'AGE-SECRET-KEY-1[A-Z0-9]+'

function Get-Clean([string]$text) { return ($text -replace $secretPattern, '[REDACTED]') }

function Invoke-Decrypt([string]$sops, [string]$file, [string]$privateKey, [string]$emptyKeyFile) {
    # Only the key passed here may be used: the default key file and key commands are disabled.
    $env:SOPS_AGE_KEY = $privateKey
    $env:SOPS_AGE_KEY_FILE = $emptyKeyFile
    Remove-Item Env:SOPS_AGE_KEY_CMD -ErrorAction SilentlyContinue
    $errFile = Join-Path $work 'err.txt'
    $out = $null
    try {
        $out = & $sops --decrypt --input-type yaml --output-type yaml $file 2>$errFile
        $code = $LASTEXITCODE
    } finally {
        Remove-Item Env:SOPS_AGE_KEY -ErrorAction SilentlyContinue
        Remove-Item Env:SOPS_AGE_KEY_FILE -ErrorAction SilentlyContinue
    }
    if ($code -ne 0) {
        $msg = ''
        if (Test-Path -LiteralPath $errFile) { $msg = Get-Clean ((Get-Content -LiteralPath $errFile -Raw)) }
        return [pscustomobject]@{ Ok = $false; Hash = $null; Bytes = 0; Note = ($msg -split "`n" | Select-Object -First 2) -join ' ' }
    }
    $bytes = [Text.Encoding]::UTF8.GetBytes((@($out) -join "`n"))
    $sha = [Security.Cryptography.SHA256]::Create()
    $hash = ([BitConverter]::ToString($sha.ComputeHash($bytes)) -replace '-', '').ToLowerInvariant()
    $out = $null
    return [pscustomobject]@{ Ok = $true; Hash = $hash; Bytes = $bytes.Length; Note = '' }
}

function Get-Verified([string]$url, [string]$dest, [string]$expected) {
    Invoke-WebRequest -Uri $url -OutFile $dest -UseBasicParsing -ErrorAction Stop
    $got = (Get-FileHash -Algorithm SHA256 -LiteralPath $dest).Hash.ToLowerInvariant()
    if ($got -ne $expected.ToLowerInvariant()) { throw "Download failed its SHA-256 check: $url (expected $expected, got $got). Nothing was run." }
}

$privateKeys = @()
try {
    # Canary: a committed file under the validation Application, else any committed .enc.yaml.
    $canary = @(& git -C $repoRoot ls-files 'kubernetes/cluster/sops-age-validation/*.enc.yaml')[0]
    if (-not $canary) { $canary = @(& git -C $repoRoot ls-files '*.enc.yaml')[0] }
    if (-not $canary) { throw 'No committed .enc.yaml file found.' }
    & git -C $repoRoot diff --quiet -- $canary
    if ($LASTEXITCODE -ne 0) { throw "$canary has uncommitted changes; test a committed file." }
    $canaryPath = Join-Path $repoRoot $canary

    # Wait up to 3 minutes for a key to appear on the clipboard, so the order of "start the script"
    # and "copy from Bitwarden" does not matter. Anything that is not a key is ignored. As soon as
    # a key is seen it is taken and the clipboard is cleared. An age secret key is the 16-character
    # prefix plus 58 bech32 characters, 74 in all; it may sit inside other text.
    $keyPattern = '(?<![A-Z0-9])AGE-SECRET-KEY-1[A-Z0-9]{58}(?![A-Z0-9])'
    Write-Host 'Waiting up to 180 s for an age secret key on the clipboard. Copy the Bitwarden note now.'
    $deadline = (Get-Date).AddSeconds(180)
    while ($privateKeys.Count -eq 0 -and (Get-Date) -lt $deadline) {
        $raw = Get-Clipboard -Raw
        if ($raw) {
            $privateKeys = @([regex]::Matches($raw, $keyPattern) | ForEach-Object { $_.Value } | Select-Object -Unique)
        }
        $raw = $null
        if ($privateKeys.Count -eq 0) { Start-Sleep -Milliseconds 500 }
    }
    if ($privateKeys.Count -gt 0) { Set-Clipboard -Value ' ' }
    if ($privateKeys.Count -eq 0) { throw 'No age secret key appeared on the clipboard within 180 s.' }
    Write-Host "Key(s) captured: $($privateKeys.Count). Clipboard cleared."

    New-Item -ItemType Directory -Path $work -ErrorAction Stop | Out-Null
    $zip = Join-Path $work 'age.zip'
    $sops = Join-Path $work "sops-$SopsVersion.exe"
    Get-Verified $AgeUrl $zip $AgeSha256
    Get-Verified $SopsUrl $sops $SopsSha256
    Expand-Archive -LiteralPath $zip -DestinationPath $work -ErrorAction Stop
    $keygen = (Get-ChildItem -Path $work -Recurse -Filter 'age-keygen.exe' | Select-Object -First 1).FullName
    if (-not $keygen) { throw 'age-keygen.exe not found in the age download.' }
    $emptyKeyFile = Join-Path $work 'empty-keys.txt'
    New-Item -ItemType File -Path $emptyKeyFile | Out-Null

    # Classify each key by its PUBLIC recipient only.
    $recoveryKey = $null; $clusterKey = $null; $unknown = 0
    foreach ($k in $privateKeys) {
        $pub = (($k | & $keygen -y) | Out-String).Trim()
        if ($LASTEXITCODE -ne 0 -or $pub -notmatch '^age1[0-9a-z]+$') { $unknown++; continue }
        if ($pub.StartsWith($RecoveryPrefix)) { $recoveryKey = $k }
        elseif ($pub.StartsWith($ClusterPrefix)) { $clusterKey = $k }
        else { $unknown++ }
    }

    Write-Host ''
    Write-Host "Keys found on the clipboard : $($privateKeys.Count)"
    Write-Host "Matches recovery recipient  : $([bool]$recoveryKey)"
    Write-Host "Matches cluster recipient   : $([bool]$clusterKey)"
    Write-Host "Matches neither             : $unknown"
    Write-Host "Canary file                 : $canary"

    if (-not $recoveryKey) {
        Write-Host ''
        Write-Host 'RESULT: FAIL. No key on the clipboard derives the recovery recipient in .sops.yaml. This is not the recovery key; re-keying (plan option C) may be needed.' -ForegroundColor Red
        return
    }

    $rec = Invoke-Decrypt $sops $canaryPath $recoveryKey $emptyKeyFile
    $throwaway = (& $keygen 2>$null | Where-Object { $_ -match '^AGE-SECRET-KEY-1' } | Select-Object -First 1)
    $ctl = Invoke-Decrypt $sops $canaryPath $throwaway $emptyKeyFile
    $throwaway = $null

    Write-Host ''
    Write-Host "Recovery key alone decrypts the canary (MAC verified) : $($rec.Ok)"
    Write-Host "Control, a fresh wrong key is refused                 : $(-not $ctl.Ok)"
    if ($rec.Ok) { Write-Host "SHA-256 of plaintext (recovery key)                   : $($rec.Hash)  ($($rec.Bytes) bytes)" }
    if (-not $rec.Ok) { Write-Host "Reason: $($rec.Note)" }

    $same = $null
    if ($clusterKey) {
        $cl = Invoke-Decrypt $sops $canaryPath $clusterKey $emptyKeyFile
        if ($cl.Ok -and $rec.Ok) {
            $same = ($cl.Hash -eq $rec.Hash)
            Write-Host "SHA-256 of plaintext (cluster key)                    : $($cl.Hash)"
            Write-Host "Cluster-key and recovery-key results are identical    : $same"
        }
    }

    Write-Host ''
    if ($rec.Ok -and -not $ctl.Ok) {
        Write-Host 'RESULT: PASS. The recovery key alone decrypts a committed file, and the control proves no other key was in use.' -ForegroundColor Green
        Write-Host 'This run is on the same machine as the Bitwarden vault and the cluster key file, so it proves the key works. It is not the independent D5 drill (a machine without the cluster key, second custodian present).'
    } elseif ($rec.Ok -and $ctl.Ok) {
        Write-Host 'RESULT: INVALID. The wrong-key control also decrypted, so another key source leaked into the test. Do not use this result.' -ForegroundColor Red
    } else {
        Write-Host 'RESULT: FAIL. The key matches the recovery recipient but did not decrypt the canary.' -ForegroundColor Red
    }
}
finally {
    Remove-Item Env:SOPS_AGE_KEY -ErrorAction SilentlyContinue
    Remove-Item Env:SOPS_AGE_KEY_FILE -ErrorAction SilentlyContinue
    $privateKeys = $null; $recoveryKey = $null; $clusterKey = $null
    try { Set-Clipboard -Value ' ' } catch { }
    if (Test-Path -LiteralPath $work) { Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue }
}
