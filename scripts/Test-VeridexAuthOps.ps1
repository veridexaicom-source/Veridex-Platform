<#
.SYNOPSIS
    Offline self-tests for scripts/VeridexAuthOps.psm1. No Bitwarden, cluster
    or network access; exits non-zero on any failure.
#>
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

$script:failures = 0
function Check([string]$Name, [scriptblock]$Test) {
    try {
        if (& $Test) { Write-Host "PASS  $Name" } else { Write-Host "FAIL  $Name"; $script:failures++ }
    } catch { Write-Host "FAIL  $Name ($($_.Exception.Message))"; $script:failures++ }
}
function Throws([scriptblock]$Block) { try { & $Block; return $false } catch { return $true } }

# RFC 6238 appendix B, SHA-1 key "12345678901234567890"; 6-digit codes are the
# last six digits of the 8-digit vectors.
$rfcSecret = 'GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ'
foreach ($v in @(@(59, '287082'), @(1111111109, '081804'), @(1111111111, '050471'), @(1234567890, '005924'), @(2000000000, '279037'), @(20000000000, '353130'))) {
    Check "TOTP RFC 6238 at t=$($v[0])" { (Get-VxTotpCode -Secret $rfcSecret -At ([DateTimeOffset]::FromUnixTimeSeconds($v[0]))) -eq $v[1] }
}
Check 'TOTP: lower-case and padded base32 give the same code' {
    $t = [DateTimeOffset]::FromUnixTimeSeconds(59)
    (Get-VxTotpCode -Secret ($rfcSecret.ToLowerInvariant() + '====') -At $t) -eq '287082'
}
Check 'base32: decodes to the RFC key bytes' {
    [System.Text.Encoding]::ASCII.GetString((ConvertFrom-VxBase32 $rfcSecret)) -ceq '12345678901234567890'
}
Check 'base32: rejects characters outside the alphabet' { Throws { ConvertFrom-VxBase32 'ABC1' } }
Check 'otpauth: extracts the secret' {
    (Get-VxTotpSecretFromUri "otpauth://totp/Veridex:a@b.c?algorithm=SHA1&digits=6&issuer=Veridex&period=30&secret=$rfcSecret") -ceq $rfcSecret
}
Check 'otpauth: refuses a non-TOTP URI' { Throws { Get-VxTotpSecretFromUri "otpauth://hotp/x?secret=$rfcSecret" } }
Check 'otpauth: refuses a URI without a secret' { Throws { Get-VxTotpSecretFromUri 'otpauth://totp/x?issuer=a' } }

Check 'passwords: 200 samples all satisfy the service policy (8-72 bytes, upper, lower, digit)' {
    $ok = $true
    foreach ($i in 1..200) {
        $p = New-VxPassword
        if ($p.Length -ne 32 -or [System.Text.Encoding]::UTF8.GetByteCount($p) -gt 72 -or $p -cnotmatch '[A-Z]' -or $p -cnotmatch '[a-z]' -or $p -notmatch '[0-9]') { $ok = $false }
        if ($p -match "['""\\\s:\$``]") { $ok = $false } # nothing that needs quoting in psql, JSON or a shell
    }
    $ok
}
Check 'passwords: 200 samples are all distinct' { (1..200 | ForEach-Object { New-VxPassword } | Sort-Object -Unique).Count -eq 200 }
Check 'display name: a trailing newline is refused (\z, not $)' {
    $cmd = Get-Command (Join-Path $PSScriptRoot 'New-AuthSuperadmin.ps1')
    $pattern = ($cmd.Parameters['DisplayName'].Attributes | Where-Object { $_ -is [System.Management.Automation.ValidatePatternAttribute] }).RegexPattern
    ('Platform Admin' -match $pattern) -and -not ("Platform Admin`n" -match $pattern)
}
Check 'passwords: length outside 20-64 is refused' { (Throws { New-VxPassword -Length 12 }) -and (Throws { New-VxPassword -Length 100 }) }

foreach ($good in 'admin@example.com', 'first.last+ops@sub.example.org') {
    Check "email accepted: $good" { Test-VxEmail $good }
}
foreach ($bad in "admin@example.com`n", "a'b@example.com", 'a@example.com;DROP', "a@example.com`n\set x", 'A@Example.com', 'no-at.example.com', 'a@b', 'a b@example.com', 'a\@example.com', ('a' * 250 + '@example.com')) {
    Check "email refused: $($bad -replace '\s', '\n')" { -not (Test-VxEmail $bad) }
}

Check 'Bitwarden encoding: base64 JSON round-trips exactly, including non-ASCII' {
    $obj = [ordered]@{ name = 'Veridex Auth - Ünïcode'; login = [ordered]@{ password = 'p"w\d' } }
    $back = [System.Text.Encoding]::UTF8.GetString([Convert]::FromBase64String((ConvertTo-VxBwEncoded $obj))) | ConvertFrom-Json
    $back.name -ceq $obj.name -and $back.login.password -ceq 'p"w\d'
}

Check 'json field: a one-item array stays an array; a missing field is $null (not a 1-item list)' {
    $j = '{"keys":[{"kty":"RSA"}],"n":null}' | ConvertFrom-Json
    $one = Get-VxField $j 'keys'; $missing = Get-VxField $j 'absent'; $nul = Get-VxField $j 'n'
    ($one -is [array]) -and $one.Count -eq 1 -and $null -eq $missing -and $null -eq $nul -and -not ($missing -is [array])
}
Check 'api: a JSON body served as application/jwk-set+json (bytes to PowerShell) is still parsed' {
    $l = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0); $l.Start(); $port = $l.LocalEndpoint.Port
    # A raw TCP server (HttpListener needs a URL reservation on Windows).
    $server = Start-ThreadJob -ArgumentList $l -ScriptBlock {
        param($l)
        try {
            $c = $l.AcceptTcpClient(); $st = $c.GetStream()
            $reader = [System.IO.StreamReader]::new($st)
            while (($line = $reader.ReadLine()) -ne '') { }
            $body = '{"keys":[{"kty":"RSA"}]}'
            $resp = "HTTP/1.1 200 OK`r`nContent-Type: application/jwk-set+json`r`nContent-Length: $($body.Length)`r`nConnection: close`r`n`r`n$body"
            $bytes = [System.Text.Encoding]::ASCII.GetBytes($resp); $st.Write($bytes, 0, $bytes.Length); $st.Flush(); $c.Close()
        } finally { $l.Stop() }
    }
    try {
        Start-Sleep -Milliseconds 500
        $r = Invoke-VxApi -Port $port -Method GET -Path '/.well-known/jwks.json'
        $k = Get-VxField $r.Json 'keys'
        $r.Status -eq 200 -and $k -is [array] -and (Get-VxField $k[0] 'kty') -eq 'RSA'
    } finally { $server | Wait-Job -Timeout 5 | Out-Null; $server | Remove-Job -Force }
}
function Resp([string]$Json) { [pscustomobject]@{ Status = 201; Json = ($Json | ConvertFrom-Json) } }
Check 'recovery codes: a missing field is refused (re-review F3)' { Throws { Get-VxRecoveryCodes (Resp '{"other":1}') } }
Check 'recovery codes: an empty list is refused' { Throws { Get-VxRecoveryCodes (Resp '{"recovery_codes":[]}') } }
Check 'recovery codes: a non-list value is refused' { Throws { Get-VxRecoveryCodes (Resp '{"recovery_codes":"abcdef-123456"}') } }
Check 'recovery codes: malformed entries are refused' { Throws { Get-VxRecoveryCodes (Resp '{"recovery_codes":["ok-123456","bad code"]}') } }
Check 'recovery codes: no response at all is refused' { Throws { Get-VxRecoveryCodes $null } }
Check 'recovery codes: a one-code list is returned as a list' { $c = Get-VxRecoveryCodes (Resp '{"recovery_codes":["abcd-1234"]}'); $c -is [array] -and $c.Count -eq 1 }
Check 'codes block: round-trips, replaces an old block, survives CRLF notes' {
    $n = Set-VxRecoveryCodeBlock -Notes "desc`r`n`r`nMFA recovery codes (old):`r`nold-11111" -Codes @('aaaa-1111', 'bbbb-2222') -EnrolledAt '2026-09-30T10:00:00.0000000Z'
    $b = Get-VxRecoveryCodeBlock $n
    $n.StartsWith('desc') -and $n -notmatch 'old-11111' -and $b.Enrolled -eq '2026-09-30T10:00:00.0000000Z' -and ($b.Codes -join ',') -eq 'aaaa-1111,bbbb-2222'
}
Check 'codes block: removing it leaves the description only' { (Set-VxRecoveryCodeBlock -Notes "desc`n`nMFA recovery codes (x):`nabcd-1234") -eq 'desc' }
$status = '{"totp_enabled":true,"enrolled_at":"2026-09-30T10:00:00Z","recovery_codes_remaining":2}' | ConvertFrom-Json
$stamp = Get-VxEnrolledStamp $status
Check 'enrolled stamp: the same instant gives the same text whatever the input form' {
    $stamp -eq (Get-VxEnrolledStamp ([pscustomobject]@{ enrolled_at = '2026-09-30T12:00:00+02:00' })) -and $stamp -eq '2026-09-30T10:00:00.0000000Z'
}
Check 'codes current: matching stamp and count' { Test-VxRecoveryCodesCurrent (Get-VxRecoveryCodeBlock (Set-VxRecoveryCodeBlock -Notes 'd' -Codes @('aaaa-1111', 'bbbb-2222') -EnrolledAt $stamp)) $status }
Check 'codes current: a block from another enrollment is stale (re-review finding 1)' {
    -not (Test-VxRecoveryCodesCurrent (Get-VxRecoveryCodeBlock (Set-VxRecoveryCodeBlock -Notes 'd' -Codes @('aaaa-1111', 'bbbb-2222') -EnrolledAt '2001-01-01T00:00:00.0000000Z')) $status)
}
Check 'codes current: a count out of step with the service is stale' {
    -not (Test-VxRecoveryCodesCurrent (Get-VxRecoveryCodeBlock (Set-VxRecoveryCodeBlock -Notes 'd' -Codes @('aaaa-1111') -EnrolledAt $stamp)) $status)
}
Check 'codes current: no block, or none remaining, is stale' {
    -not (Test-VxRecoveryCodesCurrent $null $status) -and
    -not (Test-VxRecoveryCodesCurrent @{ Enrolled = $stamp; Codes = @() } ([pscustomobject]@{ enrolled_at = '2026-09-30T10:00:00Z'; recovery_codes_remaining = 0 }))
}
Check 'cluster guard: a context name with a quote is refused' {
    $kc = Join-Path $env:TEMP "vx-kc-$([guid]::NewGuid().ToString('N')).yaml"
    Set-Content $kc "apiVersion: v1`nkind: Config`ncurrent-context: 'bad`"ctx'`ncontexts: []`nclusters: []`nusers: []"
    try { try { [void](Connect-VxProductionCluster $kc); $false } catch { $_.Exception.Message -match 'quote' } } finally { Remove-Item $kc -Force }
}
Check 'jwt claims: payload decoded (base64url, unpadded), roles and scopes read back' {
    $payload = '{"sub":"u1","tenant_id":"t1","roles":["tenant-admin","user"],"scopes":["user:*"]}'
    $b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($payload)).TrimEnd('=').Replace('+', '-').Replace('/', '_')
    $c = Get-VxJwtClaims "eyJhbGciOiJSUzI1NiJ9.$b64.sig"
    $c.tenant_id -eq 't1' -and ($c.roles -join ',') -eq 'tenant-admin,user' -and ($c.scopes -join ',') -eq 'user:*'
}
Check 'jwt claims: a non-JWT is refused' { Throws { Get-VxJwtClaims 'not-a-token' } }
Check 'native: a failing command throws the given message, never its stdin' {
    try { [void](Invoke-VxNative 'pwsh' @('-NoProfile', '-Command', '$input | Out-Null; exit 3') 'expected failure' -StdIn 'SECRET-VALUE'); $false }
    catch { $_.Exception.Message -eq 'expected failure (exit 3)' -and $_.Exception.Message -notmatch 'SECRET' }
}
Check 'native: stdin reaches the command' {
    (Invoke-VxNative 'pwsh' @('-NoProfile', '-Command', '$input | ForEach-Object { $_.ToUpper() }') 'x' -StdIn 'abc') -ceq 'ABC'
}

Check 'port-forward: refuses when the local port is already taken' {
    $l = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0); $l.Start()
    try {
        $port = $l.LocalEndpoint.Port
        try { Start-VxAuthPortForward -LocalPort $port; $false }
        catch { $_.Exception.Message -match 'already in use' }
    } finally { $l.Stop() }
}
Check 'cluster guard: a missing kubeconfig is refused before kubectl runs' {
    try { Connect-VxProductionCluster (Join-Path $env:TEMP "no-such-$([guid]::NewGuid()).yaml"); $false } catch { $_.Exception.Message -match 'not found' }
}
Check 'cluster guard: a write-path call without a pinned cluster is refused' {
    try { [void](Invoke-VxAuthSql -Sql 'SELECT 1'); $false } catch { $_.Exception.Message -match 'No cluster pinned' }
}
Check 'listener owner: a listener in this process is owned by this process' {
    $l = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0); $l.Start()
    try { Test-VxListenerOwnedBy -Port $l.LocalEndpoint.Port -ProcessId $PID } finally { $l.Stop() }
}
Check 'listener owner: the same listener is NOT owned by an unrelated process (impostor case)' {
    $other = Start-Process pwsh -ArgumentList '-NoProfile', '-Command', 'Start-Sleep 30' -PassThru -WindowStyle Hidden
    $l = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0); $l.Start()
    try { -not (Test-VxListenerOwnedBy -Port $l.LocalEndpoint.Port -ProcessId $other.Id) } finally { $l.Stop(); Stop-Process -Id $other.Id -Force }
}
Check 'listener owner: a port nobody listens on is not owned' {
    $l = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0); $l.Start(); $p = $l.LocalEndpoint.Port; $l.Stop()
    -not (Test-VxListenerOwnedBy -Port $p -ProcessId $PID)
}

if ($script:failures) { Write-Host "$script:failures check(s) failed."; exit 1 }
Write-Host 'All checks passed.'
