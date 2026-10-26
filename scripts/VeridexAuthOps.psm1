<#
.SYNOPSIS
    Shared helpers for operator-run auth-service account scripts:
    Bitwarden custody, password generation, TOTP, the break-glass port-forward
    to auth-service, and its API.

.DESCRIPTION
    Conventions (docs/security/bitwarden-sops-age.md): the operator logs in to
    Bitwarden interactively once ('bw login'); a script unlocks for its own
    run, keeps the session process-scoped, and locks again in a finally block.
    Secrets move only through variables and native stdin, never through
    command-line arguments (visible to other local processes), files, or
    output. Error messages never include a request body.
#>

Set-StrictMode -Version Latest

# Pinned target: kube-system namespace UID of the netcup production cluster
# (docs/evidence/gates/gate-14, target_identity). A kubeconfig pointing
# anywhere else is refused before any write.
$script:ProductionClusterUid = 'd7d8a462-c503-49ed-a1e0-899f372f9465'
$script:SystemTenantId = '00000000-0000-0000-0000-000000000000'
$script:AuthNamespace = 'veridex-auth'
$script:BwFolderName = 'Veridex Auth'

function Get-VxSystemTenantId { $script:SystemTenantId }

# ---------------------------------------------------------------- passwords

function New-VxPassword {
    <# A random password that satisfies auth.ValidatePasswordStrength (8-72
       bytes, upper, lower, digit) with a wide margin: ASCII only, so bytes
       equal characters. #>
    param([ValidateRange(20, 64)][int]$Length = 32)
    $upper = 'ABCDEFGHJKLMNPQRSTUVWXYZ'
    $lower = 'abcdefghijkmnopqrstuvwxyz'
    $digit = '23456789'
    $symbol = '-_.~!@#%^*+='
    $all = $upper + $lower + $digit + $symbol
    while ($true) {
        $chars = for ($i = 0; $i -lt $Length; $i++) {
            $all[[System.Security.Cryptography.RandomNumberGenerator]::GetInt32($all.Length)]
        }
        $p = -join $chars
        if ($p -cmatch '[A-Z]' -and $p -cmatch '[a-z]' -and $p -match '[0-9]' -and $p -match '[^A-Za-z0-9]') {
            return $p
        }
    }
}

function Test-VxEmail {
    <# Strict on purpose: the address is passed to psql as a quoted variable
       and to JSON, so quotes, backslashes, spaces and control characters are
       refused outright rather than escaped. #>
    param([Parameter(Mandatory)][string]$Email)
    return $Email -cmatch '^[a-z0-9._%+-]+@[a-z0-9-]+(\.[a-z0-9-]+)+\z' -and $Email.Length -le 254
}

# ---------------------------------------------------------------- TOTP

function ConvertFrom-VxBase32 {
    param([Parameter(Mandatory)][string]$Text)
    $alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'
    $clean = $Text.ToUpperInvariant().TrimEnd('=') -replace '\s', ''
    $bits = 0; $value = 0
    $out = [System.Collections.Generic.List[byte]]::new()
    foreach ($c in $clean.ToCharArray()) {
        $idx = $alphabet.IndexOf($c)
        if ($idx -lt 0) { throw 'TOTP secret is not valid base32.' }
        $value = (($value -shl 5) -bor $idx) -band 0xFFFF
        $bits += 5
        if ($bits -ge 8) {
            $bits -= 8
            $out.Add([byte](($value -shr $bits) -band 0xFF))
        }
    }
    return , $out.ToArray()
}

function Get-VxTotpCode {
    <# RFC 6238: HMAC-SHA1, 30 s step, 6 digits -- pquerna/otp's defaults,
       which auth-service uses (mfa_service.go). #>
    param(
        [Parameter(Mandatory)][string]$Secret,
        [DateTimeOffset]$At = [DateTimeOffset]::UtcNow,
        [int]$Digits = 6
    )
    $key = ConvertFrom-VxBase32 $Secret
    $counter = [long][Math]::Floor($At.ToUnixTimeSeconds() / 30)
    $msg = [byte[]]::new(8)
    for ($i = 7; $i -ge 0; $i--) { $msg[$i] = [byte]($counter -band 0xFF); $counter = $counter -shr 8 }
    $hmac = [System.Security.Cryptography.HMACSHA1]::new($key)
    try { $h = $hmac.ComputeHash($msg) } finally { $hmac.Dispose() }
    $o = [int]$h[19] -band 0x0F
    # Widen to [int] before shifting: -shl on a [byte] stays a byte and
    # truncates to 0.
    $bin = (([int]$h[$o] -band 0x7F) -shl 24) -bor ([int]$h[$o + 1] -shl 16) -bor ([int]$h[$o + 2] -shl 8) -bor [int]$h[$o + 3]
    return ($bin % [int][Math]::Pow(10, $Digits)).ToString().PadLeft($Digits, '0')
}

function Get-VxTotpSecretFromUri {
    param([Parameter(Mandatory)][string]$Uri)
    if ($Uri -notmatch '^otpauth://totp/' -or $Uri -notmatch '[?&]secret=([A-Za-z2-7=]+)') {
        throw 'Not an otpauth://totp URI with a base32 secret.'
    }
    return $Matches[1]
}

function Wait-VxNextTotpStep {
    <# A code is accepted once; wait for a fresh 30 s step before the next use. #>
    $s = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds() % 30
    Start-Sleep -Seconds (31 - $s)
}

# ---------------------------------------------------------------- superadmin SQL

# The write statements New-AuthSuperadmin.ps1 runs, here so tests run exactly
# the same text. Both use psql variables (tenant_id, admin_email, admin_hash,
# admin_name, allow_mfa) set with \set before them; nothing is interpolated.

function Get-VxSuperadminCreateSql {
    <# A new account only: an existing row is left untouched (DO NOTHING), and
       the roles go only to the row holding this hash. #>
    return @"
BEGIN;
INSERT INTO users (id, tenant_id, email, password_hash, display_name, status, created_at, updated_at)
VALUES (gen_random_uuid(), :'tenant_id', :'admin_email', :'admin_hash', :'admin_name', 'active', NOW(), NOW())
ON CONFLICT (tenant_id, email) DO NOTHING;
-- The roles are the System tenant's own is_system rows, matched literally
-- rather than through a psql variable: a tenant may create its own role named
-- 'superadmin', which must never be granted (plan AUTH-ROLE-1, R4).
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u CROSS JOIN roles r
WHERE u.tenant_id = :'tenant_id' AND u.email = :'admin_email' AND u.password_hash = :'admin_hash'
  AND r.tenant_id = '00000000-0000-0000-0000-000000000000' AND r.is_system
  AND r.name IN ('superadmin', 'tenant-admin')
ON CONFLICT (user_id, role_id) DO NOTHING;
-- Fail closed: the new account must hold both system roles. Otherwise this
-- divides by zero, ON_ERROR_STOP stops psql and the transaction rolls back.
SELECT 1 / (count(*) = 2)::int FROM users u
JOIN user_roles ur ON ur.user_id = u.id JOIN roles r ON r.id = ur.role_id
WHERE u.tenant_id = :'tenant_id' AND u.email = :'admin_email' AND u.password_hash = :'admin_hash'
  AND r.tenant_id = '00000000-0000-0000-0000-000000000000' AND r.is_system
  AND r.name IN ('superadmin', 'tenant-admin');
COMMIT;

"@
}

function Get-VxSuperadminResetSql {
    <# A password reset on an active, undeleted account only, and only when MFA
       is off or its TOTP secret is held (allow_mfa = 't'): the script's own
       checks, enforced again at write time. #>
    return @"
BEGIN;
UPDATE users SET password_hash = :'admin_hash', updated_at = NOW()
WHERE tenant_id = :'tenant_id' AND email = :'admin_email' AND status = 'active' AND deleted_at IS NULL
  AND (:'allow_mfa' = 't' OR NOT EXISTS (SELECT 1 FROM user_mfa m WHERE m.user_id = users.id AND m.totp_enabled));
COMMIT;

"@
}

# ---------------------------------------------------------------- recovery codes

$script:CodesMarker = 'MFA recovery codes'

function Get-VxRecoveryCodes {
    <# The recovery codes from a confirm or regenerate response, or a throw:
       a missing, empty or non-array field is never accepted. #>
    param($Response)
    $codes = if ($Response) { Get-VxField $Response.Json 'recovery_codes' } else { $null }
    if ($codes -isnot [array] -or $codes.Count -eq 0 -or ($codes | Where-Object { $_ -isnot [string] -or $_ -notmatch '^[A-Za-z0-9-]{6,64}\z' })) {
        throw 'The service returned no usable recovery codes.'
    }
    return , [string[]]$codes
}

function Get-VxRecoveryCodeBlock {
    <# The codes block in a vault item's notes: @{ Enrolled; Codes }, or $null.
       CRLF from other Bitwarden clients is normalised first. #>
    param([AllowNull()][string]$Notes)
    if (-not $Notes) { return $null }
    $n = $Notes -replace "`r`n", "`n"
    $i = $n.IndexOf("`n`n$script:CodesMarker")
    if ($i -lt 0) { return $null }
    $lines = $n.Substring($i + 2) -split "`n"
    $enrolled = if ($lines[0] -match 'enrolled ([^;)]+)') { $Matches[1].Trim() } else { '' }
    return @{ Enrolled = $enrolled; Codes = @($lines | Select-Object -Skip 1 | Where-Object { $_ -match '^[A-Za-z0-9-]{6,64}\z' }) }
}

function Set-VxRecoveryCodeBlock {
    <# Notes with any old codes block removed and, when $Codes is given, a new
       one stamped with the enrollment time it belongs to. #>
    param([AllowNull()][string]$Notes, [string[]]$Codes, [string]$EnrolledAt)
    $n = if ($Notes) { $Notes -replace "`r`n", "`n" } else { '' }
    $i = $n.IndexOf("`n`n$script:CodesMarker")
    if ($i -ge 0) { $n = $n.Substring(0, $i) }
    if (-not $Codes) { return $n }
    return "$n`n`n$script:CodesMarker (one use each; enrolled $EnrolledAt; saved $([DateTime]::UtcNow.ToString('yyyy-MM-dd'))):`n" + ($Codes -join "`n")
}

function Get-VxEnrolledStamp {
    <# The status's enrolled_at as round-trip UTC text, independent of locale
       (ConvertFrom-Json turns ISO dates into DateTime). '' when absent. #>
    param($Status)
    $v = Get-VxField $Status 'enrolled_at'
    if ($v -is [datetime]) { return $v.ToUniversalTime().ToString('o') }
    if ($v -is [datetimeoffset]) { return $v.UtcDateTime.ToString('o') }
    if ($v) { return ([datetimeoffset]::Parse([string]$v, [cultureinfo]::InvariantCulture)).UtcDateTime.ToString('o') }
    return ''
}

function Test-VxRecoveryCodesCurrent {
    <# True when the vault's block belongs to the current enrollment and holds
       exactly as many codes as the service says remain. A block from an
       earlier enrollment, or one out of step with the service, is stale. #>
    param($Block, $Status)
    if (-not $Block -or -not $Status) { return $false }
    $remaining = Get-VxField $Status 'recovery_codes_remaining'
    $enrolled = Get-VxEnrolledStamp $Status
    return ($remaining -is [int] -or $remaining -is [long]) -and $remaining -gt 0 -and
        $Block.Codes.Count -eq $remaining -and $enrolled -and $Block.Enrolled -eq $enrolled
}

# ---------------------------------------------------------------- native calls

function Invoke-VxNative {
    <# Runs a native command, optionally feeding $StdIn, and throws
       $FailureMessage (never the input) on a non-zero exit. #>
    param(
        [Parameter(Mandatory)][string]$Executable,
        [Parameter(Mandatory)][string[]]$Arguments,
        [Parameter(Mandatory)][string]$FailureMessage,
        [string]$StdIn
    )
    if ($PSBoundParameters.ContainsKey('StdIn')) {
        $output = $StdIn | & $Executable @Arguments 2>$null
    } else {
        $output = & $Executable @Arguments 2>$null
    }
    if ($LASTEXITCODE -ne 0) { throw "$FailureMessage (exit $LASTEXITCODE)" }
    return ($output -join "`n")
}

# ---------------------------------------------------------------- Bitwarden

function Open-VxBitwarden {
    <# Returns $true when this call unlocked the vault (the caller must then
       call Close-VxBitwarden). #>
    param([string]$Bw = 'bw')
    if (-not (Get-Command $Bw -ErrorAction SilentlyContinue)) {
        throw "Bitwarden CLI '$Bw' not found. Install the official bw CLI, then run 'bw login' once."
    }
    $status = (Invoke-VxNative $Bw @('status', '--raw') 'Could not read Bitwarden status.') | ConvertFrom-Json
    $state = Get-VxField $status 'status'
    if ($state -eq 'unauthenticated') { throw "Bitwarden CLI is not logged in. Run 'bw login' interactively, then retry." }
    if ($state -eq 'unlocked' -and $env:BW_SESSION) { return $false }
    if ($state -notin @('locked', 'unlocked')) { throw "Unexpected Bitwarden status '$state'." }
    # Interactive: bw prompts for the master password on the console.
    $session = & $Bw unlock --raw
    if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($session) -or $session -match '[\r\n]') {
        throw 'Bitwarden unlock failed.'
    }
    $env:BW_SESSION = $session
    [void](Invoke-VxNative $Bw @('sync', '--quiet') 'Bitwarden sync failed.')
    return $true
}

function Close-VxBitwarden {
    param([string]$Bw = 'bw', [string]$PreviousSession)
    & $Bw lock *> $null
    $env:BW_SESSION = $PreviousSession
}

function ConvertTo-VxBwEncoded {
    param([Parameter(Mandatory)]$Object)
    $json = $Object | ConvertTo-Json -Depth 10 -Compress
    return [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($json))
}

function Get-VxBwFolderId {
    <# The folder's id, creating it when absent. Exact-name match only. #>
    param([string]$Name = $script:BwFolderName, [string]$Bw = 'bw')
    $folders = @((Invoke-VxNative $Bw @('list', 'folders', '--search', $Name) 'Could not list Bitwarden folders.') | ConvertFrom-Json |
        Where-Object { $_.name -ceq $Name })
    if ($folders.Count -gt 1) { throw "More than one Bitwarden folder is named '$Name'." }
    if ($folders.Count -eq 1) { return $folders[0].id }
    $created = (Invoke-VxNative $Bw @('create', 'folder') 'Could not create the Bitwarden folder.' -StdIn (ConvertTo-VxBwEncoded @{ name = $Name })) | ConvertFrom-Json
    return $created.id
}

function Get-VxBwLoginItem {
    <# The one Login item with exactly this name, or $null. More than one is
       an error: the script cannot know which holds the live credential. #>
    param([Parameter(Mandatory)][string]$Name, [string]$Bw = 'bw')
    $items = @((Invoke-VxNative $Bw @('list', 'items', '--search', $Name) 'Could not list Bitwarden items.') | ConvertFrom-Json |
        Where-Object { $_.name -ceq $Name -and [int]$_.type -eq 1 })
    if ($items.Count -gt 1) { throw "More than one Bitwarden Login item is named '$Name'; resolve it by hand first." }
    if ($items.Count -eq 1) { return $items[0] }
    return $null
}

function New-VxBwLoginItem {
    param(
        [Parameter(Mandatory)][string]$Name,
        [Parameter(Mandatory)][string]$FolderId,
        [Parameter(Mandatory)][string]$Username,
        [Parameter(Mandatory)][string]$Password,
        [Parameter(Mandatory)][string]$Notes,
        [switch]$Reprompt,
        [string]$Bw = 'bw'
    )
    $item = [ordered]@{
        organizationId = $null
        folderId       = $FolderId
        type           = 1
        name           = $Name
        notes          = $Notes
        favorite       = $false
        reprompt       = [int][bool]$Reprompt
        login          = [ordered]@{ username = $Username; password = $Password; totp = $null; uris = @() }
    }
    $created = (Invoke-VxNative $Bw @('create', 'item') "Could not create Bitwarden item '$Name'." -StdIn (ConvertTo-VxBwEncoded $item)) | ConvertFrom-Json
    if ($created.name -cne $Name) { throw 'Bitwarden returned an unexpected item.' }
    return $created
}

function Set-VxBwItem {
    <# Writes the whole item back (bw edit replaces it). #>
    param([Parameter(Mandatory)]$Item, [string]$Bw = 'bw')
    $saved = (Invoke-VxNative $Bw @('edit', 'item', $Item.id) "Could not update Bitwarden item '$($Item.name)'." -StdIn (ConvertTo-VxBwEncoded $Item)) | ConvertFrom-Json
    if ($saved.id -ne $Item.id) { throw 'Bitwarden returned an unexpected item.' }
    return $saved
}

# ---------------------------------------------------------------- cluster

# Pinned on Connect-VxProductionCluster: the kubeconfig file AND the context
# resolved from it at that moment. Every later kubectl call passes both, so
# switching the file's current-context mid-run cannot redirect a write.
$script:VxKubeArgs = $null
$script:VxForward = $null
$script:VxForwardLogs = @()

function Connect-VxProductionCluster {
    <# Resolves and pins the kubeconfig's current context, then proves it is
       the netcup production cluster. #>
    param([Parameter(Mandatory)][string]$Kubeconfig)
    if (-not (Test-Path -LiteralPath $Kubeconfig)) { throw "Kubeconfig '$Kubeconfig' not found." }
    $context = Invoke-VxNative 'kubectl' @('--kubeconfig', $Kubeconfig, 'config', 'current-context') 'Could not read the kubeconfig current context.'
    if ([string]::IsNullOrWhiteSpace($context) -or $context.Trim() -match '[\r\n"]') { throw 'The kubeconfig has no usable current context (empty, or it contains a quote or line break).' }
    $script:VxKubeArgs = @('--kubeconfig', $Kubeconfig, '--context', $context.Trim())
    Assert-VxProductionCluster
    return $context.Trim()
}

function Assert-VxProductionCluster {
    <# Re-checks the pinned context's cluster identity. Called again right
       before each write, so an edited kubeconfig is caught. #>
    if (-not $script:VxKubeArgs) { throw 'No cluster pinned; call Connect-VxProductionCluster first.' }
    $uid = Invoke-VxNative 'kubectl' ($script:VxKubeArgs + @('get', 'namespace', 'kube-system', '-o', 'jsonpath={.metadata.uid}')) 'Could not read the target cluster identity.'
    if ($uid -ne $script:ProductionClusterUid) {
        throw "Refusing: kubeconfig targets cluster '$uid', not the netcup production cluster."
    }
}

function Invoke-VxKubectl {
    <# kubectl against the pinned cluster and context. With -Write, the
       cluster identity is re-checked first. #>
    param([Parameter(Mandatory)][string[]]$Arguments, [Parameter(Mandatory)][string]$FailureMessage, [string]$StdIn, [switch]$Write)
    if (-not $script:VxKubeArgs) { throw 'No cluster pinned; call Connect-VxProductionCluster first.' }
    if ($Write) { Assert-VxProductionCluster }
    if ($PSBoundParameters.ContainsKey('StdIn')) { return Invoke-VxNative 'kubectl' ($script:VxKubeArgs + $Arguments) $FailureMessage -StdIn $StdIn }
    return Invoke-VxNative 'kubectl' ($script:VxKubeArgs + $Arguments) $FailureMessage
}

function Get-VxAuthPrimaryPod {
    $pod = Invoke-VxNative 'kubectl' ($script:VxKubeArgs + @('-n', $script:AuthNamespace, 'get', 'cluster.postgresql.cnpg.io', 'auth', '-o', 'jsonpath={.status.currentPrimary}')) 'Could not read the auth CNPG primary.'
    if ($pod -notmatch '^auth-[0-9]+\z') { throw "Unexpected auth CNPG primary '$pod'." }
    return $pod
}

function Invoke-VxAuthSql {
    <# Runs SQL on the auth primary as the local postgres superuser, the SQL
       (and any values set with \set) on stdin only. Returns psql's
       unaligned, tuples-only output. Re-checks the cluster first. #>
    param([Parameter(Mandatory)][string]$Sql)
    Assert-VxProductionCluster
    $pod = Get-VxAuthPrimaryPod
    return Invoke-VxNative 'kubectl' ($script:VxKubeArgs + @('-n', $script:AuthNamespace, 'exec', '-i', $pod, '-c', 'postgres', '--',
        'psql', '-d', 'authdb', '-X', '-q', '-t', '-A', '-v', 'ON_ERROR_STOP=1')) 'SQL on the auth primary failed.' -StdIn $Sql
}

function Test-VxPortFree {
    param([Parameter(Mandatory)][int]$Port)
    $client = [System.Net.Sockets.TcpClient]::new()
    try { $client.Connect('127.0.0.1', $Port); return $false } catch { return $true } finally { $client.Dispose() }
}

function Test-VxListenerOwnedBy {
    <# True when the only process listening on local port $Port is
       $ProcessId or one of its descendants (kubectl may run behind a shim). #>
    param([Parameter(Mandatory)][int]$Port, [Parameter(Mandatory)][int]$ProcessId)
    $owners = @(Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -ExpandProperty OwningProcess -Unique)
    if ($owners.Count -ne 1) { return $false }
    $current = [int]$owners[0]
    for ($depth = 0; $depth -lt 6 -and $current -gt 0; $depth++) {
        if ($current -eq $ProcessId) { return $true }
        $proc = Get-CimInstance Win32_Process -Filter "ProcessId = $current" -ErrorAction SilentlyContinue
        if (-not $proc) { return $false }
        $current = [int]$proc.ParentProcessId
    }
    return $false
}

function Start-VxAuthPortForward {
    <# Forwards 127.0.0.1:$LocalPort to svc/auth-service:8080. Credentials may
       be sent only after it proves both that kubectl itself owns the local
       listener (not a process that raced for the port) and that the far end
       serves auth-service's JWKS. #>
    param([int]$LocalPort = 18080)
    if (-not (Test-VxPortFree $LocalPort)) { throw "Local port $LocalPort is already in use; refusing to send credentials to an unknown listener." }
    Assert-VxProductionCluster
    $log = [System.IO.Path]::GetTempFileName()
    $script:VxForwardLogs = @($log, "$log.err")
    $quoted = @($script:VxKubeArgs | ForEach-Object { if ($_ -match '\s') { "`"$_`"" } else { $_ } })
    # Tracked at module level from the moment it starts, so Stop-VxAuthPortForward
    # in the caller's finally also catches a Ctrl+C during the wait below.
    $script:VxForward = Start-Process -FilePath 'kubectl' -PassThru -WindowStyle Hidden -RedirectStandardOutput $log -RedirectStandardError "$log.err" -ArgumentList (
        $quoted + @('-n', $script:AuthNamespace, 'port-forward', '--address', '127.0.0.1', 'svc/auth-service', "$($LocalPort):8080"))
    $deadline = (Get-Date).AddSeconds(30)
    $last = 'port never bound'
    while ((Get-Date) -lt $deadline) {
        if ($script:VxForward.HasExited) { $last = "kubectl exited ($($script:VxForward.ExitCode))"; break }
        if (-not (Test-VxPortFree $LocalPort)) {
            if (-not (Test-VxListenerOwnedBy -Port $LocalPort -ProcessId $script:VxForward.Id)) {
                Stop-VxAuthPortForward
                throw "Another process is listening on port $LocalPort; refusing to send credentials to it."
            }
            try { $jwks = Invoke-VxApi -Port $LocalPort -Method GET -Path '/.well-known/jwks.json' } catch { $jwks = $null }
            $keys = if ($jwks -and $jwks.Status -eq 200) { Get-VxField $jwks.Json 'keys' } else { $null }
            if ($keys -is [array] -and $keys.Count -gt 0 -and -not ($keys | Where-Object { -not (Get-VxField $_ 'kty') })) { return }
            $last = if ($jwks) { "JWKS answered HTTP $($jwks.Status) without a key list" } else { 'JWKS request failed' }
        }
        Start-Sleep -Milliseconds 500
    }
    $err = if ($script:VxForwardLogs) { (Get-Content -LiteralPath $script:VxForwardLogs[1] -Tail 3 -ErrorAction SilentlyContinue) -join ' ' } else { '' }
    Stop-VxAuthPortForward
    throw "The port-forward did not reach auth-service: $last. kubectl: $err"
}

function Stop-VxAuthPortForward {
    <# Kills the port-forward and any child (shim) processes, and removes its logs. #>
    if ($script:VxForward -and -not $script:VxForward.HasExited) {
        & taskkill.exe /PID $script:VxForward.Id /T /F *> $null
        if (-not $script:VxForward.HasExited) { Stop-Process -Id $script:VxForward.Id -Force -ErrorAction SilentlyContinue }
    }
    $script:VxForward = $null
    foreach ($f in $script:VxForwardLogs) { Remove-Item -LiteralPath $f -Force -ErrorAction SilentlyContinue }
    $script:VxForwardLogs = @()
}

# ---------------------------------------------------------------- API

function Set-VxField {
    <# Sets a property whether or not the object already has it. The real bw
       CLI omits empty fields (an item without TOTP has no login.totp at all),
       and assigning a missing property throws. #>
    param([Parameter(Mandatory)]$Object, [Parameter(Mandatory)][string]$Name, $Value)
    if ($Object.PSObject.Properties[$Name]) { $Object.$Name = $Value }
    else { $Object | Add-Member -NotePropertyName $Name -NotePropertyValue $Value }
}

function Get-VxField {
    <# A property of a parsed JSON object, or $null when the object or the
       property is absent (StrictMode throws on a missing property). #>
    param($Object, [Parameter(Mandatory)][string]$Name)
    if ($null -eq $Object -or $Object -isnot [psobject]) { return $null }
    $p = $Object.PSObject.Properties[$Name]
    # The leading comma stops PowerShell unrolling an array value: a one-item
    # JSON array must come back as an array, not as its single item.
    if ($p) { return , $p.Value }
    return $null
}

function Invoke-VxApi {
    <# One call to auth-service through the local port-forward. Returns
       Status and parsed Json; never throws on an HTTP error status, and
       never includes the request body in any error. #>
    param(
        [Parameter(Mandatory)][int]$Port,
        [Parameter(Mandatory)][ValidateSet('GET', 'POST', 'PUT', 'PATCH', 'DELETE')][string]$Method,
        [Parameter(Mandatory)][ValidatePattern('^/')][string]$Path,
        $Body,
        [string]$AccessToken,
        [string]$TenantId
    )
    $headers = @{}
    if ($AccessToken) { $headers['Authorization'] = "Bearer $AccessToken" }
    if ($TenantId) { $headers['X-Tenant-ID'] = $TenantId }
    $params = @{ Uri = "http://127.0.0.1:$Port$Path"; Method = $Method; Headers = $headers; SkipHttpErrorCheck = $true; TimeoutSec = 30 }
    if ($null -ne $Body) {
        $params['Body'] = ($Body | ConvertTo-Json -Depth 10 -Compress)
        $params['ContentType'] = 'application/json'
    }
    try { $r = Invoke-WebRequest @params } catch { throw "Request $Method $Path failed to connect." }
    # A content type PowerShell does not treat as text (auth-service serves
    # JWKS as application/jwk-set+json) arrives as bytes, not a string.
    $text = if ($r.Content -is [byte[]]) { [System.Text.Encoding]::UTF8.GetString($r.Content) } else { [string]$r.Content }
    $json = $null
    if ($text) { try { $json = $text | ConvertFrom-Json } catch { $json = $null } }
    return [pscustomobject]@{ Status = [int]$r.StatusCode; Json = $json }
}

function Get-VxProblem {
    <# A one-line summary of an RFC 7807 error response, safe to print. #>
    param($Response)
    $t = Get-VxField $Response.Json 'type'
    $d = Get-VxField $Response.Json 'detail'
    return "HTTP $($Response.Status) $t $d".Trim()
}

function Get-VxJwtClaims {
    <# The payload of a JWT, decoded but NOT verified. Use it only to read back
       what auth-service put in a token it just issued over the proved
       port-forward (a self-check of roles and scopes), never to trust a
       token from anywhere else. #>
    param([Parameter(Mandatory)][string]$Token)
    $parts = $Token.Split('.')
    if ($parts.Count -ne 3) { throw 'Not a JWT.' }
    $b64 = $parts[1].Replace('-', '+').Replace('_', '/')
    $b64 = $b64.PadRight($b64.Length + (4 - $b64.Length % 4) % 4, '=')
    return [System.Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($b64)) | ConvertFrom-Json
}

function Connect-VxAuth {
    <# Logs in, answering an MFA challenge from $TotpSecret. Returns the
       access token, or throws. #>
    param(
        [Parameter(Mandatory)][int]$Port,
        [Parameter(Mandatory)][string]$Email,
        [Parameter(Mandatory)][string]$Password,
        [string]$TotpSecret
    )
    # Two attempts at most: auth-service refuses a TOTP code already used in
    # its 30 s step (replay protection), which a run started right after
    # another one hits. The second attempt waits for a fresh step and starts
    # a new login; a wrong secret still fails it.
    for ($attempt = 1; $attempt -le 2; $attempt++) {
        $login = Invoke-VxApi -Port $Port -Method POST -Path '/v1/token/create' -Body @{ email = $Email; password = $Password }
        if ($login.Status -ne 200) { throw "Login for $Email failed: $(Get-VxProblem $login)" }
        if (-not (Get-VxField $login.Json 'mfa_required')) { break }
        if (-not $TotpSecret) { throw "Login for $Email requires MFA, and no TOTP secret is held for it." }
        $verify = Invoke-VxApi -Port $Port -Method POST -Path '/v1/auth/mfa/verify' -Body @{ challenge_id = (Get-VxField $login.Json 'challenge_id'); code = (Get-VxTotpCode $TotpSecret) }
        $token = Get-VxField $verify.Json 'access_token'
        if ($verify.Status -eq 200 -and $token) { return $token }
        if ($attempt -eq 2 -or $verify.Status -ne 401) { throw "MFA verification for $Email failed: $(Get-VxProblem $verify)" }
        Wait-VxNextTotpStep
    }
    $token = Get-VxField $login.Json 'access_token'
    if (-not $token) { throw "Login for $Email returned no token." }
    return $token
}

Export-ModuleMember -Function Invoke-VxKubectl, Get-VxJwtClaims, Set-VxField, Get-VxSuperadminCreateSql, Get-VxSuperadminResetSql, Get-VxField, Get-VxRecoveryCodes, Get-VxRecoveryCodeBlock, Set-VxRecoveryCodeBlock,
    Test-VxRecoveryCodesCurrent, Get-VxEnrolledStamp, New-VxPassword, Test-VxEmail, ConvertFrom-VxBase32, Get-VxTotpCode, Get-VxTotpSecretFromUri,
    Wait-VxNextTotpStep, Invoke-VxNative, Open-VxBitwarden, Close-VxBitwarden, ConvertTo-VxBwEncoded, Get-VxBwFolderId,
    Get-VxBwLoginItem, New-VxBwLoginItem, Set-VxBwItem, Connect-VxProductionCluster, Assert-VxProductionCluster,
    Get-VxAuthPrimaryPod, Invoke-VxAuthSql, Test-VxPortFree, Test-VxListenerOwnedBy, Start-VxAuthPortForward, Stop-VxAuthPortForward, Invoke-VxApi, Get-VxProblem, Connect-VxAuth,
    Get-VxSystemTenantId
