<#
.SYNOPSIS
    Generate the two age key pairs for SOPS + age (docs/security/sops-age.md section 4).

.DESCRIPTION
    Run this yourself, on a trusted operator workstation. Never run it in an agent
    session, a cluster node, a CI job or a synced folder: it writes private keys.

    Produces:
      cluster   - the key the cluster uses to decrypt. Its file feeds the Ansible
                  bootstrap as ARGOCD_KSOPS_AGE_KEY and nothing else.
      recovery  - the offline key that decrypts Git on a rebuilt cluster. It goes
                  to removable, dual-control storage and never into the cluster.

    Prints ONLY the two public keys (age1...). Send those to whoever writes
    .sops.yaml; public keys are safe to share and commit. The private keys are
    written to the two paths you choose and never printed.

    age is downloaded to a temp folder, checked against a pinned SHA-256, run
    from there, and deleted. Nothing is installed.

.PARAMETER RecoveryKeyPath
    Where to write the recovery private key. Required and has no default, so the
    key can only land where you decided: a removable drive or an encrypted
    container, not this machine's home folder. It is refused inside this
    repository or a cloud-synced folder.

.PARAMETER ClusterKeyPath
    Where to write the cluster private key. Default follows the repository's
    existing convention for operator-held secrets.

.PARAMETER AcceptSameDrive
    Skips the confirmation shown when both keys would be on the same drive.

.EXAMPLE
    .\scripts\New-SopsAgeKeys.ps1 -RecoveryKeyPath E:\veridex-recovery\sops-age-recovery.key
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory)]
    [string]$RecoveryKeyPath,

    [string]$ClusterKeyPath = (Join-Path $HOME '.config\veridex\sops-age-cluster.key'),

    # Answers the same-drive warning below with yes, for non-interactive use.
    [switch]$AcceptSameDrive
)

$ErrorActionPreference = 'Stop'

# Pins: docs/security/sops-age.md section 3. age publishes no checksum file, so
# this SHA-256 is trust on first use, computed 2026-09-20 from the release asset.
$AgeVersion = 'v1.3.2'
$AgeUrl = "https://github.com/FiloSottile/age/releases/download/$AgeVersion/age-$AgeVersion-windows-amd64.zip"
$AgeSha256 = 'f48d8f8f9ebe903ab5027ed067652f2cc1db94bc206976430133b905dcd8e8c7'

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$syncedFolder = '(?i)\\(OneDrive|Dropbox|Google Drive|iCloudDrive|Box)(\\|$| )'

function Assert-KeyDestination([string]$Path, [string]$Label) {
    $full = [IO.Path]::GetFullPath($Path)
    if (Test-Path -LiteralPath $full) {
        throw "$Label key path already exists: $full. Refusing to overwrite a key; choose another path."
    }
    if ($full.StartsWith($repoRoot, [StringComparison]::OrdinalIgnoreCase)) {
        throw "$Label key path is inside this repository: $full. A private key must never be in the working tree."
    }
    if ($full -match $syncedFolder) {
        throw "$Label key path looks like a cloud-synced folder: $full. Choose a local or removable location."
    }
    $parent = Split-Path -Parent $full
    if (-not (Test-Path -LiteralPath $parent)) {
        throw "$Label key folder does not exist: $parent. Create it (or mount the drive) first."
    }
    return $full
}

$clusterFull = Assert-KeyDestination $ClusterKeyPath 'cluster'
$recoveryFull = Assert-KeyDestination $RecoveryKeyPath 'recovery'
if ($clusterFull -ieq $recoveryFull) { throw 'The cluster and recovery keys must have different paths.' }
if ((Split-Path -Qualifier $clusterFull) -ieq (Split-Path -Qualifier $recoveryFull)) {
    $drive = Split-Path -Qualifier $clusterFull
    Write-Warning "Both keys are on drive $drive. The recovery key exists so that losing the cluster key is survivable; keeping both on one drive defeats that. Continue only if this is deliberate."
    if (-not $AcceptSameDrive -and (Read-Host 'Type yes to continue') -cne 'yes') { throw 'Aborted.' }
}

$work = Join-Path ([IO.Path]::GetTempPath()) ("veridex-age-" + [guid]::NewGuid().ToString('N'))
try {
    New-Item -ItemType Directory -Path $work | Out-Null
    $zip = Join-Path $work 'age.zip'
    Invoke-WebRequest -Uri $AgeUrl -OutFile $zip -UseBasicParsing
    $got = (Get-FileHash -Algorithm SHA256 -LiteralPath $zip).Hash.ToLowerInvariant()
    if ($got -ne $AgeSha256) { throw "age download failed its SHA-256 check (expected $AgeSha256, got $got)." }
    Expand-Archive -LiteralPath $zip -DestinationPath $work
    $keygen = Get-ChildItem -Path $work -Recurse -Filter 'age-keygen.exe' | Select-Object -First 1
    if (-not $keygen) { throw 'age-keygen.exe not found in the download.' }

    $me = [Security.Principal.WindowsIdentity]::GetCurrent().Name
    $public = [ordered]@{}
    foreach ($entry in @(@('cluster', $clusterFull), @('recovery', $recoveryFull))) {
        $name, $path = $entry
        # -o writes the private key to the file; only the public key is printed, to stderr, and discarded here.
        & $keygen.FullName -o $path 2>$null
        if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $path)) { throw "age-keygen failed for the $name key." }
        # Read plus delete for this user only. Read alone would also block the
        # "delete the local copy" step after the recovery key is moved offline.
        & icacls $path /inheritance:r /grant:r "${me}:(R,D)" | Out-Null
        if ($LASTEXITCODE -ne 0) { throw "Could not restrict permissions on $path." }
        $line = Get-Content -LiteralPath $path | Where-Object { $_ -like '# public key: *' } | Select-Object -First 1
        $pub = ($line -replace '^# public key: ', '').Trim()
        if ($pub -notmatch '^age1[0-9a-z]+$') { throw "Could not read the $name public key." }
        $public[$name] = $pub
    }

    Write-Host ''
    Write-Host 'Public keys (safe to share and commit):'
    foreach ($k in $public.Keys) { Write-Host ("  {0,-9} {1}" -f $k, $public[$k]) }
    Write-Host ''
    Write-Host "Private keys written, readable only by $me :"
    Write-Host "  cluster   $clusterFull"
    Write-Host "  recovery  $recoveryFull"
    Write-Host ''
    Write-Host 'Next:'
    Write-Host '  1. Move the recovery key to its offline, dual-control home NOW, then delete the local copy.'
    Write-Host '  2. Back up the cluster key file too; if both keys are lost, every encrypted secret is unreadable.'
    Write-Host '  3. Send the two public keys above to whoever writes .sops.yaml. Never send a private key file.'
}
finally {
    if (Test-Path -LiteralPath $work) { Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue }
}
