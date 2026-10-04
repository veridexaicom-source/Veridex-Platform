<#
.SYNOPSIS
    Unit 51 exit-gate items 9 and 10, live checks (plan "Phase AUTH-1", D5 and D6):
    WebAuthn and SAML refusals, refresh-token replay, migration retry, pod restart.

.DESCRIPTION
    Operator-run with the break-glass kubeconfig, like Invoke-Unit51InClusterTests.ps1.
    Reads the superadmin and the unit-51 fixture credentials from Bitwarden (never
    prints them), reaches auth-service through a proved port-forward, and writes an
    evidence file to docs/evidence/unit-51/.

      T9   WebAuthn: a registration answered for the wrong origin is refused (HTTP 400,
           reason names the origin) and stores no credential. (Go, scripts' D1 authenticator)
      T10  WebAuthn: a registration for the wrong ceremony type is refused the same way.
      T11  SAML: an unknown provider cannot start a login (4xx), and an unsigned SAML
           response posted to its callback is refused (401) with no 5xx and no internal detail.
      T12  SAML: reads the SSO providers of the system tenant and both fixture tenants
           (read only) and records what exists; if an enabled SAML provider exists, an
           unsigned response with an unissued RelayState to it is refused (401).
      T13  Duplicate: a refresh token used twice. The second use is refused, and the
           replacement issued by the first use is refused too (reuse detection).
      T14  Retry: the init container `migrate` of every current pod ran, applied
           successfully, and logged no error. Read only.
      T15  Restart: one auth-service pod is deleted. An access token minted before it is
           still accepted afterwards, the Service never has zero ready endpoints, and no
           container restarts. (Writes: deletes one pod; the disruption budget allows it.)

    Writes: sessions for fixture logins; one transient WebAuthn ceremony session on the
    superadmin (expires by itself, stores no credential); T15 deletes one pod.
    NOT covered, on purpose: a replayed WebAuthn challenge (needs a successful
    registration; WebAuthn requires TOTP, and only the superadmin has it) and a replayed
    TOTP code. Both are stated in the evidence limitations.

    Run it from a checkout that contains this script (the Go checks live next to it).
    Do not loop: the shared per-account login budget applies.

.EXAMPLE
    $env:KUBECONFIG is not used; pass the kubeconfig if it is not the default:
    .\scripts\Invoke-Unit51LiveChecks.ps1
#>
[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param(
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [ValidateRange(1024, 65535)][int]$LocalPort = 18080,
    [string]$RpId = 'veridexeai.com',
    [string]$RpOrigin = 'https://app.veridexeai.com',
    [string]$EvidenceDir = (Join-Path (Split-Path -Parent $PSScriptRoot) 'docs/evidence/unit-51'),
    [string]$Bw = 'bw',
    # Run a subset, e.g. -Checks T9,T10, so a re-run does not repeat the pod deletion or spend logins.
    [ValidateSet('T9', 'T10', 'T11', 'T12', 'T13', 'T14', 'T15')][string[]]$Checks = @('T9', 'T10', 'T11', 'T12', 'T13', 'T14', 'T15')
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

foreach ($tool in 'kubectl', 'go', 'git') {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) { throw "'$tool' is required on PATH." }
}
$repoRoot = Split-Path -Parent $PSScriptRoot
$goDir = Join-Path $repoRoot 'services/auth-service'
if (-not (Test-Path (Join-Path $goDir 'internal/livecheck/webauthn_live_test.go'))) { throw 'Run this from a checkout that contains services/auth-service/internal/livecheck (this one is stale).' }

$context = Connect-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster (context '$context'), namespace veridex-auth. Unit-51 items 9 and 10, live checks."
if (-not $PSCmdlet.ShouldProcess('auth-service in production, unit-51 fixture tenants and the platform superadmin', 'Run the live checks (fixture logins, one transient WebAuthn session, one pod deletion)')) { return }

$results = [System.Collections.Generic.List[object]]::new()
function Want([string]$Id) { return $Checks -contains $Id }
function Check([string]$Id, [string]$Name, [bool]$Ok, [string]$Evidence) {
    $results.Add([pscustomobject]@{ Id = $Id; Result = $(if ($Ok) { 'PASS' } else { 'FAIL' }); Check = $Name; Evidence = $Evidence })
    Write-Host ("{0,-4} {1,-5} {2}  [{3}]" -f $(if ($Ok) { 'PASS' } else { 'FAIL' }), $Id, $Name, $Evidence)
}
function Call([string]$Method, [string]$Path, $Body, [string]$Token) {
    return Invoke-VxApi -Port $LocalPort -Method $Method -Path $Path -Body $Body -AccessToken $Token
}
function PostForm([string]$Path, [hashtable]$Form) {
    $r = Invoke-WebRequest -Uri "http://127.0.0.1:$LocalPort$Path" -Method POST -Body $Form -SkipHttpErrorCheck -TimeoutSec 30
    $text = if ($r.Content -is [byte[]]) { [System.Text.Encoding]::UTF8.GetString($r.Content) } else { [string]$r.Content }
    return [pscustomobject]@{ Status = [int]$r.StatusCode; Text = $text }
}
function GetPlain([string]$Path) {
    $r = Invoke-WebRequest -Uri "http://127.0.0.1:$LocalPort$Path" -Method GET -SkipHttpErrorCheck -MaximumRedirection 0 -TimeoutSec 30
    $text = if ($r.Content -is [byte[]]) { [System.Text.Encoding]::UTF8.GetString($r.Content) } else { [string]$r.Content }
    return [pscustomobject]@{ Status = [int]$r.StatusCode; Text = $text }
}
function Login([string]$Email, [string]$Password) {
    $r = Call POST '/v1/token/create' @{ email = $Email; password = $Password }
    if ($r.Status -ne 200 -or -not (Get-VxField $r.Json 'access_token')) { throw "Login for $Email failed: $(Get-VxProblem $r)" }
    return $r.Json
}
# Strings that mean an internal error leaked into a response.
$leakPattern = 'panic|stack|goroutine|no rows|pool|sql|pgx|runtime error'
function Kube([string[]]$A, [string]$Fail) { return Invoke-VxKubectl $A $Fail }
function AuthPods {
    $j = (Kube @('-n', 'veridex-auth', 'get', 'pods', '-l', 'app.kubernetes.io/name=auth-service', '-o', 'json') 'Could not list the auth-service pods.') | ConvertFrom-Json
    return @($j.items | Where-Object { -not $_.metadata.deletionTimestamp })
}
function ReadyEndpoints {
    $j = (Kube @('-n', 'veridex-auth', 'get', 'endpointslices', '-l', 'kubernetes.io/service-name=auth-service', '-o', 'json') 'Could not read the auth-service EndpointSlices.') | ConvertFrom-Json
    $n = 0
    foreach ($s in $j.items) { foreach ($e in @($s.endpoints)) { if ($e -and $e.conditions.ready) { $n++ } } }
    return $n
}

$previousSession = $env:BW_SESSION
$unlocked = $false
$goOutput = ''
$goExit = -1
$evidenceExtra = [System.Collections.Generic.List[string]]::new()
try {
    # Credentials.
    $unlocked = Open-VxBitwarden -Bw $Bw
    $sa = Get-VxBwLoginItem -Name 'Veridex Auth - Platform Superadmin' -Bw $Bw
    if (-not $sa -or -not (Get-VxField $sa.login 'totp')) { throw 'Bitwarden holds no superadmin item with TOTP.' }
    $fixtureItems = @((Invoke-VxNative $Bw @('list', 'items', '--search', 'unit51-test') 'Could not list fixture items.') | ConvertFrom-Json |
        Where-Object { $_.name -match '^unit51-test [ab] (admin|member1|member2) \(([0-9a-f]{8})\)\z' })
    $fx = @($fixtureItems | ForEach-Object { if ($_.name -match '\(([0-9a-f]{8})\)') { $Matches[1] } } | Sort-Object -Unique)
    if ($fixtureItems.Count -ne 6 -or $fx.Count -ne 1) { throw "Expected the 6 Bitwarden items of one fixture set; found $($fixtureItems.Count) item(s) for set(s) '$($fx -join ',')'." }
    $fx = $fx[0]
    function Cred([string]$Letter, [string]$Role) { $fixtureItems | Where-Object name -eq "unit51-test $Letter $Role ($fx)" | Select-Object -First 1 }

    Start-VxAuthPortForward -LocalPort $LocalPort
    $saToken = Connect-VxAuth -Port $LocalPort -Email $sa.login.username -Password $sa.login.password -TotpSecret (Get-VxTotpSecretFromUri $sa.login.totp)
    $tenantA = (Get-VxJwtClaims (Login (Cred a admin).login.username (Cred a admin).login.password).access_token).tenant_id
    $tenantB = (Get-VxJwtClaims (Login (Cred b member1).login.username (Cred b member1).login.password).access_token).tenant_id
    $systemTenant = Get-VxSystemTenantId

    $unsigned = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes('<samlp:Response xmlns:samlp="urn:oasis:names:tc:SAML:2.0:protocol" ID="_x" Version="2.0"/>'))

    if ((Want 'T9') -or (Want 'T10')) {
        # T9, T10: WebAuthn refusals, driven by the Go live checks with the software authenticator.
        $env:LIVE_BASE_URL = "http://127.0.0.1:$LocalPort"
        $env:LIVE_TOKEN = $saToken
        $env:LIVE_RP_ID = $RpId
        $env:LIVE_RP_ORIGIN = $RpOrigin
        $env:LIVE_TENANT_ID = (Get-VxJwtClaims $saToken).tenant_id
        Push-Location $goDir
        try { $goOutput = (& go test -tags livecheck -count=1 -v -run '^TestLive_' ./internal/livecheck/ 2>&1 | Out-String); $goExit = $LASTEXITCODE }
        finally { Pop-Location; Remove-Item Env:LIVE_TOKEN, Env:LIVE_BASE_URL, Env:LIVE_RP_ID, Env:LIVE_RP_ORIGIN, Env:LIVE_TENANT_ID -ErrorAction SilentlyContinue }
        $t9 = $goOutput -match '--- PASS: TestLive_WebAuthn_WrongOriginIsRefused'
        $t10 = $goOutput -match '--- PASS: TestLive_WebAuthn_WrongCeremonyTypeIsRefused'
        Check 'T9' 'WebAuthn: a registration for the wrong origin is refused for that reason and stores nothing' ($t9 -and $goExit -eq 0) "go test exit $goExit"
        Check 'T10' 'WebAuthn: a registration for the wrong ceremony type is refused for that reason and stores nothing' ($t10 -and $goExit -eq 0) "go test exit $goExit"

    }

    if (Want 'T11') {
        # T11: SAML, no write.
        $unknown = [guid]::NewGuid().ToString()
        $login = GetPlain "/v1/auth/sso/$unknown/login"
        $cb = PostForm "/v1/auth/sso/$unknown/callback" @{ SAMLResponse = $unsigned; RelayState = 'never-issued' }
        Check 'T11' 'SAML: an unknown provider cannot start a login, and an unsigned response to its callback is refused with no internal detail' (
            $login.Status -ge 400 -and $login.Status -lt 500 -and $cb.Status -eq 401 -and $login.Text -notmatch $leakPattern -and $cb.Text -notmatch $leakPattern) "login $($login.Status), callback $($cb.Status)"
    }

    if (Want 'T12') {
        # T12: SAML provider inventory (read only) and, if one exists, a refusal against it.
        $inventory = @()
        $listOk = $true
        foreach ($t in @(@('system', $systemTenant), @('fixture A', $tenantA), @('fixture B', $tenantB))) {
            $r = Call GET "/v1/admin/sso/providers?tenant_id=$($t[1])" $null $saToken
            if ($r.Status -ne 200) { $listOk = $false; $inventory += "$($t[0]): HTTP $($r.Status)"; continue }
            $items = @($r.Json | Where-Object { $_ }) # an empty JSON array parses to $null
            $inventory += "$($t[0]): $($items.Count) provider(s)" + $(if ($items.Count) { " ($((@($items | ForEach-Object { "$($_.provider_type)/$(if ($_.enabled) { 'enabled' } else { 'disabled' })" })) -join ', '))" } else { '' })
            foreach ($p in $items) {
                if ($p.provider_type -eq 'saml' -and $p.enabled) {
                    $against = PostForm "/v1/auth/sso/$($p.id)/callback" @{ SAMLResponse = $unsigned; RelayState = 'never-issued' }
                    if ($against.Status -ne 401) { $listOk = $false; $inventory += "  enabled SAML provider answered an unsigned response with HTTP $($against.Status), not 401" }
                }
            }
        }
        Check 'T12' 'SAML: the provider inventory is readable, and any enabled SAML provider refuses an unsigned response' $listOk ($inventory -join '; ')
        $evidenceExtra.Add("sso inventory (system tenant and both fixture tenants only; other tenants not read): $($inventory -join '; ')")
    }

    if (Want 'T13') {
        # T13: refresh-token replay.
        $m2 = Login (Cred a member2).login.username (Cred a member2).login.password
        $first = Call POST '/v1/token/refresh' @{ refresh_token = $m2.refresh_token }
        $newRefresh = Get-VxField $first.Json 'refresh_token'
        $second = Call POST '/v1/token/refresh' @{ refresh_token = $m2.refresh_token }
        $third = if ($newRefresh) { Call POST '/v1/token/refresh' @{ refresh_token = $newRefresh } } else { [pscustomobject]@{ Status = 0 } }
        Check 'T13a' 'a refresh token used twice: the first use works and the second is refused' ($first.Status -eq 200 -and $newRefresh -and $second.Status -eq 401) "first $($first.Status), second $($second.Status)"
        Check 'T13b' 'after the reuse is detected, the replacement token is refused too' ($third.Status -eq 401) "replacement $($third.Status)"
    }

    if (Want 'T14') {
        # T14: retry. The init container ran for every current pod and applied nothing wrong.
        $pods = AuthPods
        $bad = @()
        foreach ($p in $pods) {
            $log = Kube @('-n', 'veridex-auth', 'logs', $p.metadata.name, '-c', 'migrate') "Could not read the migrate log of $($p.metadata.name)."
            if ($log -notmatch 'migrations applied successfully' -or $log -match '(?i)\b(error|fatal|failed)\b') { $bad += $p.metadata.name }
        }
        Check 'T14' 'every current pod''s init container `migrate` applied successfully and logged no error' ($pods.Count -ge 1 -and -not $bad) "$($pods.Count) pod(s) read$(if ($bad) { "; problem in $($bad -join ', ')" })"
    }

    if (Want 'T15') {
        # T15: restart. The last check: it restarts the port-forward.
        $m2b = Login (Cred a member2).login.username (Cred a member2).login.password
        $beforeStatus = (Invoke-VxApi -Port $LocalPort -Method GET -Path '/v1/auth/forward' -AccessToken $m2b.access_token).Status
        $podsBefore = AuthPods
        $restartsBefore = ($podsBefore | ForEach-Object { $_.status.containerStatuses | ForEach-Object { $_.restartCount } } | Measure-Object -Sum).Sum
        $victim = $podsBefore | Select-Object -First 1
        Stop-VxAuthPortForward # the forward may be bound to the pod about to go
        [void](Invoke-VxKubectl @('-n', 'veridex-auth', 'delete', 'pod', $victim.metadata.name, '--wait=false') "Could not delete pod $($victim.metadata.name)." -Write)
        $minReady = [int]::MaxValue
        $deadline = (Get-Date).AddSeconds(240)
        $converged = $false
        while ((Get-Date) -lt $deadline) {
            Start-Sleep -Seconds 2
            $minReady = [Math]::Min($minReady, (ReadyEndpoints))
            $now = AuthPods
            $ready = @($now | Where-Object { @($_.status.conditions | Where-Object { $_.type -eq 'Ready' -and $_.status -eq 'True' }).Count -eq 1 })
            if ($now.Count -eq $podsBefore.Count -and $ready.Count -eq $podsBefore.Count -and -not ($now | Where-Object { $_.metadata.name -eq $victim.metadata.name })) { $converged = $true; break }
        }
        Start-VxAuthPortForward -LocalPort $LocalPort
        $afterStatus = (Invoke-VxApi -Port $LocalPort -Method GET -Path '/v1/auth/forward' -AccessToken $m2b.access_token).Status
        $podsAfter = AuthPods
        $restartsAfter = ($podsAfter | ForEach-Object { $_.status.containerStatuses | ForEach-Object { $_.restartCount } } | Measure-Object -Sum).Sum
        Check 'T15a' 'an access token minted before the pod deletion is still accepted after it' ($beforeStatus -eq 200 -and $afterStatus -eq 200) "before $beforeStatus, after $afterStatus"
        Check 'T15b' 'the Service never had zero ready endpoints and the Deployment converged' ($converged -and $minReady -ge 1) "minimum ready endpoints $minReady, converged $converged"
        Check 'T15c' 'no container restarted (the deleted pod was replaced, not restarted)' ($restartsAfter -eq 0 -and $restartsBefore -eq 0) "restart count before $restartsBefore, after $restartsAfter"
        $evidenceExtra.Add("T15 deleted pod: $($victim.metadata.name); pods after: $((@($podsAfter | ForEach-Object { $_.metadata.name })) -join ', ')")
    }

    # Evidence.
    $images = (Kube @('-n', 'veridex-auth', 'get', 'deploy', 'auth-service', '-o', 'jsonpath={range .spec.template.spec.containers[*]}{.image}{"\n"}{end}') 'Could not read the image.').Trim()
    $uid = Kube @('get', 'namespace', 'kube-system', '-o', 'jsonpath={.metadata.uid}') 'Could not read the cluster identity.'
    $stamp = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')
    $failed = @($results | Where-Object Result -eq 'FAIL')
    $lines = @(
        'gate: unit-51', 'check: items 9 and 10 live checks (T9 to T15)', "captured_utc: $stamp",
        "repo_commit: $((& git -C $repoRoot rev-parse HEAD).Trim())", "target_identity: kube-system namespace UID $uid",
        "image: $($images -replace '\s+', ' ')", "fixture_set: $fx",
        'captured_by: owner (break-glass), script scripts/Invoke-Unit51LiveChecks.ps1', "checks_run: $($Checks -join ',')", 'proof_class: live',
        "result: $(if ($failed.Count) { 'FAIL' } else { 'PASS' })",
        'limitations: no WebAuthn credential was registered (needs TOTP; only the superadmin has it), so a replayed WebAuthn challenge is proved in CI only; a replayed TOTP code is not tested; SAML providers were read for the system tenant and the two fixture tenants only; availability during T15 is judged from EndpointSlices, not HTTP requests.',
        ''
    )
    $lines += $results | ForEach-Object { "{0}  {1}  {2}  [{3}]" -f $_.Result, $_.Id, $_.Check, $_.Evidence }
    $lines += ''
    $lines += $evidenceExtra
    $lines += ''
    $lines += '--- go test output (T9, T10) ---'
    $lines += ($goOutput -split "`r?`n")
    New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null
    $out = Join-Path $EvidenceDir "live-items-9-10-$stamp.txt"
    Set-Content -Path $out -Value $lines -Encoding utf8
    Write-Host "wrote $out"
}
finally {
    Remove-Item Env:LIVE_TOKEN, Env:LIVE_BASE_URL, Env:LIVE_RP_ID, Env:LIVE_RP_ORIGIN, Env:LIVE_TENANT_ID -ErrorAction SilentlyContinue
    Stop-VxAuthPortForward
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable sa, fixtureItems, saToken, m2, m2b -ErrorAction SilentlyContinue
}

$failed = @($results | Where-Object Result -eq 'FAIL')
Write-Host ''
Write-Host "Unit-51 live checks: $($results.Count - $failed.Count) passed, $($failed.Count) failed (fixture set $fx, $([DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ')))."
if ($failed.Count) { exit 1 }
