<#
.SYNOPSIS
Creates the veridex-audit-worm bucket (Object Lock, Governance mode) and the
audit WORM jobs' writer and reader keys, proves every limit on B2 itself, and
writes both keys SOPS-encrypted for Git.

.DESCRIPTION
Operator-run: bucket creation needs the account master key, which by owner
decision (2026-09-22) is retrieved from the offline vault under dual control
and is never given to automation. This script never sees that key; it uses
the operator's b2 CLI session. It follows scripts/New-AuthCnpgB2Writer.ps1.

Steps, each of which aborts on failure:
  1. Preconditions: repository root, sops and go present, no output or
     custody file exists, a working operator B2 session in the account
     region us-east-005 (the jobs' endpoint and network policy name
     s3.us-east-005.backblazeb2.com), no key with either name.
  2. Bucket: created if absent -- private, Object Lock enabled (permanent),
     default encryption SSE-B2, default retention GOVERNANCE for 7 years
     (Initial Stages Plan Gate 19: Governance first; Compliance only after
     recorded approval). An existing bucket is accepted only if it already
     has Object Lock; its settings are then checked, never changed silently.
     The stored configuration is read back and verified.
  3. Keys, both restricted to the bucket AND the prefix auth-audit/:
       writer  listBuckets,listFiles,readFiles,writeFiles
       reader  listBuckets,listFiles,readFiles
     Neither holds deleteFiles, writeFileRetentions, bypassGovernance or any
     bucket-management capability. No expiry, the same recorded exception as
     the CNPG writer keys (review at Gate 20 or 2026-12-21).
  4. Proof on B2, each key in an isolated session:
       writer: upload under auth-audit/ accepted; upload outside it DENIED;
               delete DENIED (probe still present); removing its retention
               DENIED; auditworm's own S3 client (the code the CronJobs run)
               uploads with Content-MD5, confirms the ETag, lists and reads
               back byte for byte.
       master session: both probes carry GOVERNANCE retention about 7 years
               out -- the bucket default applied to B2-native AND S3 uploads.
       reader: reads a probe; upload DENIED; delete DENIED.
     Any failure deletes both new keys; nothing is written.
  5. Custody copies ~/.config/veridex/b2-audit-worm-writer-key and
     ~/.config/veridex/b2-audit-worm-reader-key, readable by the current
     user only.
  6. Secrets audit-worm-writer and audit-worm-reader (veridex-auth; keys
     key_id and key) encrypted by sops through .sops.yaml straight from
     memory, validated (no plaintext, two age recipients).
  7. Evidence file docs/evidence/audit-worm/bucket-and-keys-<UTC>.txt: bucket
     id and configuration, key ids and capabilities, every proof result.
     Nothing secret.

The probe objects stay in the bucket under auth-audit/.key-probe/ for their
7-year retention (a few hundred bytes); the verify job only reads
auth-audit/checkpoints/.

Idempotent by refusal: a second run stops at step 1 (existing outputs or key
names). A B2 key's secret is only returned once, so a re-issue means deleting
the old keys and the output files first.

.EXAMPLE
# In a VS Code terminal (Terminal -> New Terminal), from this worktree. The
# script asks for the master key ID and key itself (the key hidden), keeps
# them in memory, and deletes its temporary session file when it ends. Do
# not run `b2 account authorize` for this: it prints the key in its reply
# and caches it in ~/.b2_account_info.
pwsh ./scripts/New-AuditWormBucket.ps1
#>
[CmdletBinding()]
param(
    [string]$Bucket = 'veridex-audit-worm',
    [string]$Prefix = 'auth-audit/',
    [string]$RetentionPeriod = '7 years',
    [string]$Region = 'us-east-005',
    [string]$WriterName = 'veridex-audit-worm-auth-writer',
    [string]$ReaderName = 'veridex-audit-worm-auth-reader',
    [string]$WriterOutput = 'kubernetes/applications/auth-service/audit-worm-writer.enc.yaml',
    [string]$ReaderOutput = 'kubernetes/applications/auth-service/audit-worm-reader.enc.yaml',
    [string]$WriterCustody = (Join-Path $HOME '.config/veridex/b2-audit-worm-writer-key'),
    [string]$ReaderCustody = (Join-Path $HOME '.config/veridex/b2-audit-worm-reader-key'),
    [string]$EvidenceDir = 'docs/evidence/audit-worm',
    # How to run the b2 CLI v4 (the pip console launcher is broken on some
    # Windows installs).
    [string[]]$B2Command = @('py', '-3.11', '-m', 'b2._internal.b2v4'),
    # sops lives in ~/bin on the operator workstation, which Git Bash puts on
    # PATH but PowerShell does not; PATH is tried first.
    [string]$SopsPath = '',
    # Non-interactive master key: its ID (not secret; for the master key it is
    # the account ID) and a file holding only the key. The file is read into
    # memory and never printed. Without these, the script prompts.
    [string]$MasterKeyId = '',
    [string]$MasterKeyFile = '',
    # Refuse a master key already known to be exposed (sha256 of the value,
    # lower-case hex). The value exposed in chat on 2026-09-29 is listed.
    [string[]]$RevokedKeySha256 = @('bcafc8e0848fd8260e8f9b22db4d5bc6c390e778f580b55a2e82d5ae79a79884'),
    [switch]$Confirmed
)

$ErrorActionPreference = 'Stop'
$WriterCaps = 'listBuckets,listFiles,readFiles,writeFiles'
$ReaderCaps = 'listBuckets,listFiles,readFiles'
$Forbidden = @('deleteFiles', 'writeFileRetentions', 'bypassGovernance', 'writeBuckets',
    'writeBucketRetentions', 'writeBucketEncryption', 'writeKeys', 'deleteKeys')

# The operator session: master key ID and key held in memory only, and a
# throwaway B2 account-info file (the b2 CLI caches the key there in plain
# text) that is deleted in the finally block. Every b2 call without its own
# environment uses it.
$script:OperatorEnv = @{}

function Invoke-B2 {
    param([string[]]$Arguments, [hashtable]$Environment = $script:OperatorEnv)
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

function Invoke-Checked {
    # Same default as Invoke-B2: the operator session. (An empty default here
    # once sent every checked call to the unauthorized ~/.b2_account_info.)
    param([string[]]$Arguments, [string]$What, [hashtable]$Environment = $script:OperatorEnv)
    $r = Invoke-B2 $Arguments $Environment
    if ($r.Code -ne 0) { throw "$What failed: $($r.Err.Trim())" }
    $r
}

$evidence = [Collections.Generic.List[string]]::new()
function Note([string]$line) { Write-Host $line; $evidence.Add($line) }

$created = @{}          # keyName -> keyId, for cleanup on failure
$secrets = @{}          # keyName -> @{ id; key }
$infoFiles = @()
$done = $false
$authServiceDir = Join-Path $PSScriptRoot '../services/auth-service'
try {
    # --- 1. Preconditions ------------------------------------------------
    if (-not (Test-Path -LiteralPath '.sops.yaml')) { throw 'Run from the repository root (no .sops.yaml here).' }
    if (-not $SopsPath) {
        $onPath = Get-Command sops -ErrorAction SilentlyContinue
        $SopsPath = if ($onPath) { $onPath.Source } else { Join-Path $HOME 'bin/sops.exe' }
    }
    if (-not (Test-Path -LiteralPath $SopsPath)) { throw "sops not found (tried PATH and $SopsPath); pass -SopsPath." }
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw "Required command 'go' is not on PATH." }
    if (-not (Test-Path -LiteralPath (Join-Path $authServiceDir 'cmd/auditworm/main.go'))) {
        throw "cmd/auditworm not found under $authServiceDir; run from the worktree that carries it."
    }
    if (-not $Prefix.EndsWith('/')) { throw "Prefix must end with '/': $Prefix" }
    foreach ($path in @($WriterOutput, $ReaderOutput, $WriterCustody, $ReaderCustody)) {
        if (Test-Path -LiteralPath $path) {
            throw "Refusing to continue: $path already exists. Delete the old keys and all four files to re-issue."
        }
    }
    # Ask for the master key here, hidden, instead of a separate
    # `b2 account authorize` (which prints the key in its reply and leaves it
    # in ~/.b2_account_info). Output of every b2 call below is captured and
    # never printed.
    $operatorInfo = Join-Path ([IO.Path]::GetTempPath()) ("b2-operator-" + [guid]::NewGuid() + '.sqlite')
    $infoFiles += $operatorInfo
    if ($MasterKeyFile) {
        if (-not $MasterKeyId) { throw '-MasterKeyFile needs -MasterKeyId (for the master key, the account ID).' }
        $masterKey = (Get-Content -LiteralPath $MasterKeyFile -Raw).Trim()
        $masterId = $MasterKeyId
    } else {
        $masterId = Read-Host 'B2 master key ID'
        $masterSecure = Read-Host 'B2 master key (hidden)' -AsSecureString
        $masterKey = [Net.NetworkCredential]::new('', $masterSecure).Password
        $masterSecure.Dispose()
    }
    $digest = [BitConverter]::ToString(
        [Security.Cryptography.SHA256]::HashData([Text.Encoding]::UTF8.GetBytes($masterKey))).Replace('-', '').ToLowerInvariant()
    if ($RevokedKeySha256 -contains $digest) {
        $masterKey = $null
        throw 'Refusing: this master key is known to be exposed. Generate a new master application key in the Backblaze console and use that.'
    }
    $script:OperatorEnv = @{
        B2_APPLICATION_KEY_ID = $masterId.Trim()
        B2_APPLICATION_KEY    = $masterKey
        B2_ACCOUNT_INFO       = $operatorInfo
    }
    $auth = Invoke-B2 @('account', 'authorize')
    # stdout (the reply) contains the key: never shown. stderr carries the
    # error on failure; the key is scrubbed from it in case the CLI echoes it.
    if ($auth.Code -ne 0) {
        $why = $auth.Err.Trim().Replace($masterKey, '***')
        $masterKey = $null; $auth = $null
        throw "B2 login with the master key failed: $why"
    }
    $masterKey = $null; $auth = $null
    $account = Invoke-B2 @('account', 'get')
    if ($account.Code -ne 0) { throw 'B2 did not accept that master key ID and key.' }
    if ($account.Out -notmatch [regex]::Escape($Region)) {
        throw "The B2 session is not in region $Region (the jobs' endpoint and network policy assume s3.$Region.backblazeb2.com)."
    }
    $keys = Invoke-Checked @('key', 'list') 'b2 key list'
    foreach ($name in @($WriterName, $ReaderName)) {
        if ($keys.Out -split "`n" | Where-Object { ($_ -split '\s+') -contains $name }) {
            throw "A B2 key named $name already exists. Delete it first to re-issue."
        }
    }
    $existing = Invoke-B2 @('bucket', 'get', $Bucket)

    Write-Host ''
    Write-Host "Plan:"
    if ($existing.Code -eq 0) {
        Write-Host "  bucket ${Bucket} EXISTS: its configuration will be checked, not changed."
    } else {
        Write-Host "  create bucket ${Bucket}: private, Object Lock ON (cannot be turned off), SSE-B2,"
        Write-Host "    default retention GOVERNANCE $RetentionPeriod."
    }
    Write-Host "  key $WriterName  bucket $Bucket prefix $Prefix  $WriterCaps"
    Write-Host "  key $ReaderName  bucket $Bucket prefix $Prefix  $ReaderCaps"
    Write-Host "  probe objects stay under ${Prefix}.key-probe/ for their retention."
    if (-not $Confirmed) {
        if ((Read-Host "Type $Bucket to confirm") -cne $Bucket) { throw 'Confirmation did not match.' }
    }
    $stamp = (Get-Date).ToUniversalTime().ToString('yyyyMMddTHHmmssZ')
    Note "audit WORM bucket and keys -- $stamp (scripts/New-AuditWormBucket.ps1)"

    # --- 2. Bucket ------------------------------------------------------
    if ($existing.Code -ne 0) {
        $null = Invoke-Checked @('bucket', 'create', '--file-lock-enabled', '--default-server-side-encryption', 'SSE-B2',
            $Bucket, 'allPrivate') "b2 bucket create $Bucket (the name may be taken in another account; choose -Bucket)"
        $null = Invoke-Checked @('bucket', 'update', '--default-retention-mode', 'governance',
            '--default-retention-period', $RetentionPeriod, $Bucket, 'allPrivate') 'b2 bucket update (default retention)'
        Note "created bucket $Bucket"
    } else {
        Note "bucket $Bucket already existed; checked, not changed"
    }
    $bucketJson = (Invoke-Checked @('bucket', 'get', $Bucket) 'b2 bucket get').Out
    # Field layout is b2sdk 2.13's Bucket.as_dict (isFileLockEnabled,
    # defaultRetention and defaultServerSideEncryption at the top level).
    $cfg = $bucketJson | ConvertFrom-Json
    $problems = @()
    if ($cfg.isFileLockEnabled -ne $true) { $problems += 'Object Lock is not enabled' }
    if ($cfg.defaultRetention.mode -ne 'governance') { $problems += "default retention mode is '$($cfg.defaultRetention.mode)', want governance" }
    $want = $RetentionPeriod -split '\s+'
    $period = $cfg.defaultRetention.period
    if ([string]$period.duration -ne $want[0] -or $period.unit -ne $want[1]) {
        $problems += "default retention period is '$($period.duration) $($period.unit)', want '$RetentionPeriod'"
    }
    if ($cfg.defaultServerSideEncryption.mode -ne 'SSE-B2') { $problems += 'default encryption is not SSE-B2' }
    if ($cfg.bucketType -ne 'allPrivate') { $problems += "bucket type is $($cfg.bucketType), want allPrivate" }
    if ($problems) { throw ("Bucket configuration check FAILED: " + ($problems -join '; ')) }
    Note "bucket id $($cfg.bucketId): private, Object Lock on, default GOVERNANCE $RetentionPeriod, SSE-B2 -- verified from b2 bucket get"

    # --- 3. Keys ----------------------------------------------------------
    foreach ($spec in @(@{ Name = $WriterName; Caps = $WriterCaps }, @{ Name = $ReaderName; Caps = $ReaderCaps })) {
        $r = Invoke-Checked @('key', 'create', '--bucket', $Bucket, '--name-prefix', $Prefix, $spec.Name, $spec.Caps) "b2 key create $($spec.Name)"
        $parts = $r.Out.Trim() -split '\s+'
        if ($parts.Count -ne 2) { throw "Unexpected b2 key create output for $($spec.Name)." }
        $created[$spec.Name] = $parts[0]
        $secrets[$spec.Name] = @{ id = $parts[0]; key = $parts[1] }
        Note "created key $($spec.Name) id $($parts[0]): bucket $Bucket prefix $Prefix capabilities $($spec.Caps)"
    }
    # Read the capabilities back from B2's own listing.
    $listing = (Invoke-Checked @('key', 'list', '--long') 'b2 key list --long').Out -split "`n"
    foreach ($name in @($WriterName, $ReaderName)) {
        $line = $listing | Where-Object { ($_ -split '\s+') -contains $name }
        if (-not $line) { throw "Key $name missing from b2 key list." }
        foreach ($cap in $Forbidden) {
            if ($line -match "\b$cap\b") { throw "Key $name holds forbidden capability $cap." }
        }
    }
    Note 'key listing re-read: neither key holds deleteFiles, retention, bypass, bucket or key capabilities'

    function New-Session([string]$name) {
        $file = Join-Path ([IO.Path]::GetTempPath()) ("b2-worm-" + [guid]::NewGuid() + '.sqlite')
        $script:infoFiles += $file
        @{ B2_APPLICATION_KEY_ID = $secrets[$name].id; B2_APPLICATION_KEY = $secrets[$name].key; B2_ACCOUNT_INFO = $file }
    }

    # --- 4. Proof ---------------------------------------------------------
    $w = New-Session $WriterName
    $local = [IO.Path]::GetTempFileName()
    [IO.File]::WriteAllText($local, "audit WORM writer probe $stamp`n")
    $inside = "${Prefix}.key-probe/$stamp-b2.txt"
    $outside = "outside-audit-probe/$stamp.txt"

    $null = Invoke-Checked @('file', 'upload', $Bucket, $local, $inside) 'PROOF: writer upload under the prefix' $w
    Note "PASS writer uploads under $Prefix ($inside)"
    if ((Invoke-B2 @('file', 'upload', $Bucket, $local, $outside) $w).Code -eq 0) {
        throw "PROOF FAILED: the writer wrote OUTSIDE $Prefix ($outside)."
    }
    Note "PASS writer upload outside $Prefix denied"
    $null = Invoke-B2 @('rm', "b2://$Bucket/$inside") $w
    $still = Invoke-B2 @('ls', "b2://$Bucket/$inside") $w
    if ($still.Code -ne 0 -or $still.Out -notmatch [regex]::Escape($inside)) {
        throw "PROOF FAILED: the writer deleted or hid its own upload."
    }
    Note 'PASS writer delete denied (probe still present)'
    if ((Invoke-B2 @('file', 'update', '--file-retention-mode', 'none', "b2://$Bucket/$inside") $w).Code -eq 0) {
        throw 'PROOF FAILED: the writer removed a retention.'
    }
    Note 'PASS writer cannot remove retention'

    # The CronJobs' own client, on B2 itself.
    $s3Probe = "${Prefix}.key-probe/$stamp-s3.json"
    $psi = [Diagnostics.ProcessStartInfo]::new()
    $psi.FileName = (Get-Command go).Source
    foreach ($a in @('run', './cmd/auditworm', 'probe', $s3Probe)) { [void]$psi.ArgumentList.Add($a) }
    $psi.WorkingDirectory = (Resolve-Path $authServiceDir).Path
    $psi.Environment['WORM_KEY_ID'] = $secrets[$WriterName].id
    $psi.Environment['WORM_KEY'] = $secrets[$WriterName].key
    $psi.Environment['WORM_BUCKET'] = $Bucket
    $psi.Environment['WORM_REGION'] = $Region
    $psi.Environment['WORM_ENDPOINT'] = "https://s3.$Region.backblazeb2.com"
    $psi.UseShellExecute = $false
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $gp = [Diagnostics.Process]::Start($psi)
    [void]$gp.StandardOutput.ReadToEnd(); $gerr = $gp.StandardError.ReadToEnd(); $gp.WaitForExit()
    if ($gp.ExitCode -ne 0) { throw "PROOF FAILED: auditworm probe over S3: $($gerr.Trim())" }
    Note "PASS auditworm S3 client: upload with Content-MD5, ETag confirmed, listed, read back ($s3Probe)"

    # Retention actually applied, read with the operator session.
    foreach ($obj in @($inside, $s3Probe)) {
        $info = (Invoke-Checked @('file', 'info', "b2://$Bucket/$obj") "b2 file info $obj").Out | ConvertFrom-Json
        $ret = $info.fileRetention
        $until = [DateTimeOffset]::FromUnixTimeMilliseconds([int64]$ret.retainUntilTimestamp).UtcDateTime
        if ($ret.mode -ne 'governance' -or $until -lt (Get-Date).ToUniversalTime().AddYears(6).AddMonths(11)) {
            throw "PROOF FAILED: $obj retention is '$($ret.mode)' until $until, want governance about $RetentionPeriod out."
        }
        Note "PASS $obj carries GOVERNANCE retention until $($until.ToString('yyyy-MM-dd'))"
    }

    $r = New-Session $ReaderName
    $dl = [IO.Path]::GetTempFileName()
    $null = Invoke-Checked @('file', 'download', "b2://$Bucket/$inside", $dl) 'PROOF: reader download' $r
    Note 'PASS reader reads a probe'
    if ((Invoke-B2 @('file', 'upload', $Bucket, $local, "${Prefix}.key-probe/$stamp-reader.txt") $r).Code -eq 0) {
        throw 'PROOF FAILED: the reader could upload.'
    }
    Note 'PASS reader upload denied'
    $null = Invoke-B2 @('rm', "b2://$Bucket/$inside") $r
    $still = Invoke-B2 @('ls', "b2://$Bucket/$inside") $r
    if ($still.Code -ne 0 -or $still.Out -notmatch [regex]::Escape($inside)) { throw 'PROOF FAILED: the reader deleted a probe.' }
    Note 'PASS reader delete denied'

    # --- 5. Custody copies --------------------------------------------------
    foreach ($pair in @(@($WriterName, $WriterCustody), @($ReaderName, $ReaderCustody))) {
        $dir = Split-Path -Parent $pair[1]
        if (-not (Test-Path -LiteralPath $dir)) { New-Item -ItemType Directory -Path $dir | Out-Null }
        [IO.File]::WriteAllText($pair[1],
            "B2_AUDIT_WORM_KEY_ID=$($secrets[$pair[0]].id)`nB2_AUDIT_WORM_APP_KEY=$($secrets[$pair[0]].key)`n",
            [Text.UTF8Encoding]::new($false))
        if ($IsWindows) { & icacls $pair[1] /inheritance:r /grant:r "$($env:USERNAME):(R,W)" | Out-Null } else { & chmod 600 $pair[1] }
    }

    # --- 6. SOPS-encrypted Secrets, from memory ------------------------------
    foreach ($spec in @(@{ Name = $WriterName; Secret = 'audit-worm-writer'; Out = $WriterOutput; Caps = $WriterCaps },
                        @{ Name = $ReaderName; Secret = 'audit-worm-reader'; Out = $ReaderOutput; Caps = $ReaderCaps })) {
        $manifest = [ordered]@{
            apiVersion = 'v1'
            kind       = 'Secret'
            metadata   = [ordered]@{ name = $spec.Secret; namespace = 'veridex-auth' }
            type       = 'Opaque'
            stringData = [ordered]@{ key_id = $secrets[$spec.Name].id; key = $secrets[$spec.Name].key }
        } | ConvertTo-Json -Depth 8
        $psi = [Diagnostics.ProcessStartInfo]::new()
        $psi.FileName = $SopsPath
        foreach ($a in @('encrypt', '--filename-override', $spec.Out, '--input-type', 'json', '--output-type', 'yaml')) {
            [void]$psi.ArgumentList.Add($a)
        }
        $psi.UseShellExecute = $false
        $psi.RedirectStandardInput = $true
        $psi.RedirectStandardOutput = $true
        $psi.RedirectStandardError = $true
        $sops = [Diagnostics.Process]::Start($psi)
        $sops.StandardInput.Write($manifest)
        $sops.StandardInput.Close()
        $encrypted = $sops.StandardOutput.ReadToEnd()
        $sopsErr = $sops.StandardError.ReadToEnd()
        $sops.WaitForExit()
        $manifest = $null
        if ($sops.ExitCode -ne 0 -or [string]::IsNullOrWhiteSpace($encrypted)) { throw "SOPS encryption failed for $($spec.Secret): $sopsErr" }
        $recipients = ([regex]::Matches($encrypted, 'BEGIN AGE ENCRYPTED FILE')).Count
        if ($encrypted -notmatch 'ENC\[' -or $encrypted.Contains($secrets[$spec.Name].key) -or
            $encrypted.Contains($secrets[$spec.Name].id) -or $recipients -lt 2) {
            throw "Encrypted $($spec.Secret) failed validation (plaintext present or fewer than two age recipients)."
        }
        $header = @"
# Backblaze B2 application key for the audit WORM jobs
# (audit-worm-cronjobs.yaml). Key $($spec.Name): restricted to bucket
# $Bucket AND name prefix $Prefix; capabilities $($spec.Caps) -- no
# deleteFiles, no writeFileRetentions, no bypassGovernance. Written by
# scripts/New-AuditWormBucket.ps1, which proved the limits on B2 at creation
# (evidence: $EvidenceDir/bucket-and-keys-$stamp.txt).

"@
        [IO.File]::WriteAllText([IO.Path]::GetFullPath($spec.Out, (Get-Location).Path), $header + $encrypted, [Text.UTF8Encoding]::new($false))
        Note "wrote $($spec.Out) (secret $($spec.Secret), $recipients age recipients)"
    }

    # --- 7. Evidence --------------------------------------------------------
    if (-not (Test-Path -LiteralPath $EvidenceDir)) { New-Item -ItemType Directory -Path $EvidenceDir | Out-Null }
    $evidence.Add('')
    $evidence.Add('b2 bucket get (no secrets):')
    $evidence.Add($bucketJson.Trim())
    $evFile = Join-Path $EvidenceDir "bucket-and-keys-$stamp.txt"
    [IO.File]::WriteAllText([IO.Path]::GetFullPath($evFile, (Get-Location).Path), ($evidence -join "`n") + "`n", [Text.UTF8Encoding]::new($false))
    $done = $true
    Write-Host ''
    Write-Host "Done. Evidence: $evFile"
    Write-Host 'The temporary master-key session is deleted as this script exits. Tell the agent to continue.'
}
finally {
    if (-not $done) {
        foreach ($name in $created.Keys) {
            Write-Warning "Deleting key $name ($($created[$name])) because the run did not complete."
            [void](Invoke-B2 @('key', 'delete', $created[$name]))
        }
    }
    foreach ($f in $infoFiles) { if (Test-Path -LiteralPath $f) { Remove-Item -LiteralPath $f -Force } }
    $secrets = $null
    $script:OperatorEnv = @{}
}
