<#
.SYNOPSIS
    Unit 52 live ForwardAuth tests (plan D8; gates EG8, EG9, EG10), through
    the real Traefik and the real auth-service, with the unit-52 fixtures.

.DESCRIPTION
    Operator-run with the break-glass kubeconfig. Reads the superadmin and the
    two unit-52 fixture credentials from Bitwarden (never prints them, never
    writes a token to the evidence), logs the fixtures in through a proved
    port-forward to auth-service, and then sends every probe request from a
    short-lived pod in veridex-policy-test labelled forwardauth-probe-client
    (the only label D7's policy lets reach Traefik's internal `probe`
    entrypoint) to http://traefik-probe.kube-system.svc:8446/. The echo
    backend returns the request it received, so each check reads what a bound
    backend actually got.

    "The backend was not called" is read from Traefik's own
    traefik_service_requests_total for the probe route, summed over every
    Traefik pod's metrics endpoint. A control first proves that a good request
    increases it.

      EG8  absent, malformed, signature-tampered, alg=none and user-revoked
           tokens get 401 at Traefik and never reach the backend; with
           -WaitForExpiry, an expired token too (about 15 minutes).
      EG9  a valid token is admitted with its own user and tenant; spoofed
           X-User-ID / X-Tenant-ID / X-Roles / X-PII-Clearance (hyphenated,
           lower-case, duplicated, and the underscore spellings) never reach
           the backend; `Connection: X-User-ID` leaves every identity header
           or none; X-Request-ID is passed on when plain and replaced when not.
      EG10 the echo backend cannot be called around Traefik: from the probe
           client (its policy allows only Traefik) and from a pod in
           `default` (the echo admits only Traefik).

    Writes: one admin token cutoff on fixture member2 (the EG8 revocation),
    two short-lived pods (deleted at the end), and the evidence file. Logs in
    four times (the superadmin once, member1 twice, member2 once). Do not loop
    re-runs (shared per-account login budget).

    Prerequisites: New-Unit52TestFixtures.ps1 has run; D6 and D7 are live.
    Afterwards, when no live run is needed again: Remove-Unit52TestFixtures.ps1
    (plan EG21).

.EXAMPLE
    .\scripts\Test-ForwardAuthLive.ps1
    .\scripts\Test-ForwardAuthLive.ps1 -WaitForExpiry
#>
[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param(
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [ValidateRange(1024, 65535)][int]$LocalPort = 18082,
    [switch]$WaitForExpiry,
    # curlimages/curl 8.9.1, pinned elsewhere in this repository.
    [string]$ProbeImage = 'curlimages/curl@sha256:8addc281f0ea517409209f76832b6ddc2cabc3264feb1ebbec2a2521ffad24e4',
    [string]$Bw = 'bw',
    [string]$EvidenceDir = (Join-Path (Split-Path -Parent $PSScriptRoot) 'docs/evidence/unit-52')
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

$ProbeNs = 'veridex-policy-test'
$ProbeUrl = 'http://traefik-probe.kube-system.svc.cluster.local:8446/'
$EchoUrl = "http://forwardauth-probe-echo.$ProbeNs.svc.cluster.local:8080/"
$Identity = @('X-User-Id', 'X-Tenant-Id', 'X-Roles', 'X-Pii-Clearance')   # as Go prints them

if (-not (Get-Command 'kubectl' -ErrorAction SilentlyContinue)) { throw "'kubectl' is required on PATH." }
$context = Connect-VxProductionCluster $Kubeconfig
$kube = @('--kubeconfig', $Kubeconfig, '--context', $context)
Write-Host "Target: netcup production cluster (context '$context'). Unit-52 live ForwardAuth tests through Traefik's probe entrypoint."
if (-not $PSCmdlet.ShouldProcess('the unit-52 probe route and fixtures in production', 'Run the live ForwardAuth tests (one token cutoff on fixture member2, two short-lived pods)')) { return }

$results = [System.Collections.Generic.List[object]]::new()
function Check([string]$Gate, [string]$Name, [bool]$Ok, [string]$Evidence) {
    $results.Add([pscustomobject]@{ Gate = $Gate; Result = $(if ($Ok) { 'PASS' } else { 'FAIL' }); Check = $Name; Evidence = $Evidence })
    Write-Host ("{0,-4} {1,-5} {2}  [{3}]" -f $(if ($Ok) { 'PASS' } else { 'FAIL' }), $Gate, $Name, $Evidence)
}

function New-ProbePod([string]$Name, [string]$Namespace, [string]$Label) {
    $pod = @{
        apiVersion = 'v1'; kind = 'Pod'
        metadata = @{ name = $Name; namespace = $Namespace; labels = @{ 'app.kubernetes.io/name' = $Label } }
        spec = @{
            restartPolicy = 'Never'; automountServiceAccountToken = $false; activeDeadlineSeconds = 1800
            securityContext = @{ runAsNonRoot = $true; runAsUser = 65534; runAsGroup = 65534; seccompProfile = @{ type = 'RuntimeDefault' } }
            containers = @(@{
                name = 'curl'; image = $ProbeImage; command = @('sleep', '1800')
                securityContext = @{ allowPrivilegeEscalation = $false; readOnlyRootFilesystem = $true; capabilities = @{ drop = @('ALL') } }
                resources = @{ requests = @{ cpu = '10m'; memory = '16Mi' }; limits = @{ cpu = '100m'; memory = '64Mi' } }
            })
        }
    }
    [void](Invoke-VxKubectl @('apply', '-f', '-') "Could not create pod $Namespace/$Name." -StdIn ($pod | ConvertTo-Json -Depth 10) -Write)
    [void](Invoke-VxKubectl @('-n', $Namespace, 'wait', '--for=condition=Ready', "pod/$Name", '--timeout=120s') "Pod $Namespace/$Name did not become ready.")
}

# One request from a probe pod. Never throws: a refused or timed-out request
# is a result. The token travels as a curl argument inside the pod only.
function Send([string]$Pod, [string]$Namespace, [string]$Url, [string]$Token, [string[]]$Headers) {
    $cmd = @('-n', $Namespace, 'exec', $Pod, '--', 'curl', '-sS', '-m', '8', '-o', '-', '-w', "`n__STATUS__%{http_code}")
    if ($Token) { $cmd += @('-H', "Authorization: Bearer $Token") }
    foreach ($h in $Headers) { $cmd += @('-H', $h) }
    $out = (& kubectl @kube @cmd $Url 2>&1) -join "`n"
    $exit = $LASTEXITCODE
    $status = 0
    if ($out -match '__STATUS__(\d{3})\s*$') { $status = [int]$Matches[1]; $out = $out.Substring(0, $out.LastIndexOf('__STATUS__')) }
    $seen = @{}
    if ($status -ge 200 -and $status -lt 300) {
        foreach ($line in ($out -split "`n")) {
            if ($line -match '^([A-Za-z0-9_-]+): (.*)$' -and $Matches[1] -notin 'Hostname', 'IP', 'RemoteAddr') {
                if (-not $seen.ContainsKey($Matches[1])) { $seen[$Matches[1]] = [System.Collections.Generic.List[string]]::new() }
                $seen[$Matches[1]].Add($Matches[2].TrimEnd("`r"))
            }
        }
    }
    return [pscustomobject]@{ Status = $status; Exit = $exit; Seen = $seen }
}

# Traefik's request counter for the probe route, summed over every Traefik pod.
function Get-BackendCalls {
    $pods = (Invoke-VxKubectl @('-n', 'kube-system', 'get', 'pods', '-l', 'app.kubernetes.io/name=traefik', '-o', 'jsonpath={.items[*].metadata.name}') 'Could not list the Traefik pods.') -split '\s+' | Where-Object { $_ }
    if (-not $pods) { throw 'No Traefik pod found.' }
    $total = 0.0
    foreach ($p in $pods) {
        $m = Invoke-VxKubectl @('get', '--raw', "/api/v1/namespaces/kube-system/pods/${p}:8082/proxy/metrics") "Could not read Traefik metrics from $p."
        foreach ($line in ($m -split "`n")) {
            if ($line -like 'traefik_service_requests_total{*' -and $line -like "*service=`"$ProbeNs-forwardauth-probe-*") {
                $total += [double]($line.Trim() -split '\s+')[-1]
            }
        }
    }
    return $total
}
function Expect-Refused([string]$Gate, [string]$Name, [string]$Token, [string[]]$Headers) {
    $before = Get-BackendCalls
    $r = Probe $Token $Headers
    Start-Sleep -Seconds 1
    $after = Get-BackendCalls
    Check $Gate $Name ($r.Status -eq 401 -and $after -eq $before) "status $($r.Status), backend calls $before -> $after"
}
function Identity-Only([hashtable]$Seen, [hashtable]$Want) {
    foreach ($h in $Identity) {
        $got = @($Seen[$h])
        $exp = @($Want[$h] | Where-Object { $null -ne $_ })
        if (($got -join '|') -ne ($exp -join '|')) { return "$h = '$($got -join '|')', expected '$($exp -join '|')'" }
    }
    foreach ($k in $Seen.Keys) {
        if ($k -like '*_*' -and ($k.ToLowerInvariant().Replace('_', '-')) -in ($Identity | ForEach-Object { $_.ToLowerInvariant() })) { return "underscore spelling reached the backend: $k" }
    }
    return ''
}

$previousSession = $env:BW_SESSION
$unlocked = $false
$pods = @()
$failed = $false
try {
    # Credentials and tokens.
    $unlocked = Open-VxBitwarden -Bw $Bw
    $sa = Get-VxBwLoginItem -Name 'Veridex Auth - Platform Superadmin' -Bw $Bw
    if (-not $sa -or -not (Get-VxField $sa.login 'totp')) { throw 'Bitwarden holds no superadmin item with TOTP.' }
    $items = @((Invoke-VxNative $Bw @('list', 'items', '--search', 'unit52-test') 'Could not list fixture items.') | ConvertFrom-Json |
        Where-Object { $_.name -match '^unit52-test (member1|member2) \(([0-9a-f]{8})\)\z' -and [int]$_.type -eq 1 })
    $fx = @($items | ForEach-Object { [regex]::Match($_.name, '\(([0-9a-f]{8})\)').Groups[1].Value } | Sort-Object -Unique)
    if ($items.Count -ne 2 -or $fx.Count -ne 1) { throw "Expected the 2 Bitwarden items of one unit-52 fixture set; found $($items.Count) for set(s) '$($fx -join ',')'. Run New-Unit52TestFixtures.ps1 first." }
    $fx = $fx[0]
    function Cred([string]$Role) { $items | Where-Object name -eq "unit52-test $Role ($fx)" | Select-Object -First 1 }

    Start-VxAuthPortForward -LocalPort $LocalPort
    $saToken = Connect-VxAuth -Port $LocalPort -Email $sa.login.username -Password $sa.login.password -TotpSecret (Get-VxTotpSecretFromUri $sa.login.totp)
    function Login([string]$Role) {
        $c = Cred $Role
        $r = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $c.login.username; password = $c.login.password }
        if ($r.Status -ne 200 -or -not (Get-VxField $r.Json 'access_token')) { throw "Login for $Role failed: $(Get-VxProblem $r)" }
        return $r.Json.access_token
    }
    $m1 = Login 'member1'
    $m2 = Login 'member2'
    $c1 = Get-VxJwtClaims $m1
    $tenant = $c1.tenant_id
    if (-not $tenant -or (Get-VxJwtClaims $m2).tenant_id -ne $tenant) { throw 'The two fixtures are not in one tenant.' }

    # Probe pods.
    $suffix = [guid]::NewGuid().ToString('N').Substring(0, 6)
    $probe = "unit52-probe-$suffix"
    $outsider = "unit52-outsider-$suffix"
    New-ProbePod $probe $ProbeNs 'forwardauth-probe-client'; $pods += , @($probe, $ProbeNs)
    $outsiderReady = $true
    try { New-ProbePod $outsider 'default' 'unit52-outsider' } catch { $outsiderReady = $false; Write-Warning "Outsider pod: $($_.Exception.Message)" }
    $pods += , @($outsider, 'default')
    function Probe([string]$Token, [string[]]$Headers) { Send $probe $ProbeNs $ProbeUrl $Token $Headers }

    # Control: a valid token reaches the backend, and the counter moves.
    $before = Get-BackendCalls
    $ok = Probe $m1 @('X-Request-ID: unit52-rid-1')
    Start-Sleep -Seconds 1
    $after = Get-BackendCalls
    if ($ok.Status -ne 200 -or $after -le $before) {
        Check 'ctrl' 'a valid token reaches the backend and the counter moves' $false "status $($ok.Status), backend calls $before -> $after"
        throw 'The control failed, so no refusal below could be trusted; stopping.'
    }
    Check 'ctrl' 'a valid token reaches the backend and the counter moves' $true "status 200, backend calls $before -> $after"

    # EG9: identity from auth-service only.
    # User and tenant must be the token's own; roles and clearance are taken
    # from the control (auth-service's answer for this user) and must not change.
    $want = @{ 'X-User-Id' = @($c1.sub); 'X-Tenant-Id' = @($tenant); 'X-Roles' = @($ok.Seen['X-Roles']); 'X-Pii-Clearance' = @($ok.Seen['X-Pii-Clearance']) }
    $why = Identity-Only $ok.Seen $want
    Check 'EG9' "admitted with its own user and tenant" ($why -eq '') $(if ($why) { $why } else { "X-User-Id and X-Tenant-Id are the token's own" })
    Check 'EG9' 'a plain X-Request-ID is passed on' ((@($ok.Seen['X-Request-Id']) -join '|') -eq 'unit52-rid-1') "X-Request-Id '$(@($ok.Seen['X-Request-Id']) -join '|')'"

    $spoof = @('X-User-ID: 00000000-0000-0000-0000-00000000dead', 'X-Tenant-ID: 00000000-0000-0000-0000-00000000beef', 'X-Roles: admin:*', 'X-PII-Clearance: 9')
    $cases = [ordered]@{
        'spoofed identity headers' = $spoof
        'lower-case spoofed headers' = @($spoof | ForEach-Object { $_.Substring(0, $_.IndexOf(':')).ToLowerInvariant() + $_.Substring($_.IndexOf(':')) })
        'duplicated spoofed headers' = @($spoof + $spoof)
        'underscore spellings' = @('X_User_ID: 00000000-0000-0000-0000-00000000dead', 'X_Tenant_ID: 00000000-0000-0000-0000-00000000beef', 'X_Roles: admin:*', 'X_PII_Clearance: 9')
    }
    foreach ($name in $cases.Keys) {
        $r = Probe $m1 $cases[$name]
        $why = Identity-Only $r.Seen $want
        Check 'EG9' $name ($r.Status -eq 200 -and $why -eq '') "status $($r.Status)$(if ($why) { "; $why" })"
    }
    $r = Probe $m1 @('Connection: X-User-ID')
    $present = @($Identity | Where-Object { $r.Seen.ContainsKey($_) })
    Check 'EG9' 'Connection: X-User-ID leaves every identity header or none' ($r.Status -ne 200 -or $present.Count -in 0, $Identity.Count) "status $($r.Status); present: $($present -join ',')"
    $r = Probe $m1 @('X-Request-ID: has space;and<junk>')
    $rid = (@($r.Seen['X-Request-Id']) -join '|')
    Check 'EG9' 'an odd X-Request-ID is replaced with a generated one' ($r.Status -eq 200 -and $rid -match '^[0-9a-f-]{36}$') "X-Request-Id '$rid'"

    # EG8: refused at Traefik, never at the backend.
    Expect-Refused 'EG8' 'absent token' $null @()
    Expect-Refused 'EG8' 'malformed token' 'not.a.jwt' @()
    $parts = $m1.Split('.')
    $sig = $parts[2].ToCharArray(); $sig[5] = $(if ($sig[5] -eq 'A') { 'B' } else { 'A' })
    Expect-Refused 'EG8' 'signature-tampered token' "$($parts[0]).$($parts[1]).$(-join $sig)" @()
    $none = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes('{"alg":"none","typ":"JWT"}')).TrimEnd('=').Replace('+', '-').Replace('/', '_')
    Expect-Refused 'EG8' 'alg=none token' "$none.$($parts[1])." @()

    $before2 = Probe $m2 @()
    $m2Id = (Get-VxJwtClaims $m2).sub
    $cut = Invoke-VxApi -Port $LocalPort -Method POST -Path "/v1/admin/users/$m2Id/tokens/revoke" -AccessToken $saToken
    Start-Sleep -Seconds 1
    if ($before2.Status -ne 200 -or $cut.Status -notin 200, 204) {
        Check 'EG8' 'user-revoked token' $false "before the cutoff: status $($before2.Status); cutoff call: $($cut.Status)"
    } else {
        Expect-Refused 'EG8' 'user-revoked token (admin cutoff)' $m2 @()
    }

    # EG10: no way around Traefik.
    $r = Send $probe $ProbeNs $EchoUrl $m1 @()
    Check 'EG10' 'the probe client cannot call the echo backend directly' ($r.Status -lt 200 -or $r.Status -ge 300) "status $($r.Status), curl exit $($r.Exit)"
    if ($outsiderReady) {
        $r = Send $outsider 'default' $EchoUrl $m1 @()
        Check 'EG10' 'a pod in another namespace cannot call the echo backend directly' ($r.Status -lt 200 -or $r.Status -ge 300) "status $($r.Status), curl exit $($r.Exit)"
    } else {
        Check 'EG10' 'a pod in another namespace cannot call the echo backend directly' $false 'the outsider pod could not be created'
    }

    # EG8 (optional): expiry.
    if ($WaitForExpiry) {
        $fresh = Login 'member1'
        $exp = [DateTimeOffset]::FromUnixTimeSeconds((Get-VxJwtClaims $fresh).exp)
        $wait = [int][Math]::Ceiling(($exp - [DateTimeOffset]::UtcNow).TotalSeconds) + 10
        Write-Host "Waiting $wait s for the access token to expire..."
        if ($wait -gt 0) { Start-Sleep -Seconds $wait }
        Expect-Refused 'EG8' "expired token ($wait s after login)" $fresh @()
    }
}
catch {
    Write-Host "STOPPED: $($_.Exception.Message)"
    $failed = $true
}
finally {
    foreach ($p in $pods) {
        try { [void](Invoke-VxKubectl @('-n', $p[1], 'delete', 'pod', $p[0], '--wait=false', '--ignore-not-found') "Could not delete pod $($p[1])/$($p[0])." -Write) }
        catch { Write-Warning "Could not delete pod $($p[1])/$($p[0]); delete it by hand." }
    }
    Stop-VxAuthPortForward
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable m1, m2, saToken, fresh, sa, items -ErrorAction SilentlyContinue
}

# Evidence (no token, no credential).
$fails = @($results | Where-Object Result -eq 'FAIL').Count
if ($fails -gt 0 -or $results.Count -eq 0) { $failed = $true }
$stamp = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')
$lines = [System.Collections.Generic.List[string]]::new()
$lines.Add('gate: unit-52')
$lines.Add('check: plan D8, live ForwardAuth through Traefik (EG8, EG9, EG10)')
$lines.Add("captured_utc: $stamp")
$lines.Add("repo_commit: $((& git -C (Split-Path -Parent $PSScriptRoot) rev-parse HEAD 2>$null) -join '')")
$lines.Add("target_identity: kube-system namespace UID $(Invoke-VxKubectl @('get', 'namespace', 'kube-system', '-o', 'jsonpath={.metadata.uid}') 'Could not read the cluster identity.')")
$lines.Add("auth_service_image: $(Invoke-VxKubectl @('-n', 'veridex-auth', 'get', 'deploy', 'auth-service', '-o', 'jsonpath={.spec.template.spec.containers[0].image}') 'Could not read the auth-service image.')")
$lines.Add("traefik_image: $(Invoke-VxKubectl @('-n', 'kube-system', 'get', 'ds', 'traefik-ingress-ds', '-o', 'jsonpath={.spec.template.spec.containers[0].image}') 'Could not read the Traefik image.')")
$lines.Add("fixture_set: $(if ($fx) { "unit52-test-$fx" } else { 'not found' })")
$lines.Add('captured_by: owner (break-glass), script scripts/Test-ForwardAuthLive.ps1')
$lines.Add('proof_class: live_runtime')
$lines.Add("result: $(if ($failed) { 'FAIL' } else { 'PASS (every check)' })")
$lines.Add('limitations: JTI revocation is not exercised live (it needs an admin impersonation fixture, excluded by O35 Q3; handler tests cover it, EG15); expiry only with -WaitForExpiry; "backend not called" is Traefik''s per-service counter for the probe route, read from every Traefik pod; requests come from inside the cluster on the internal entrypoint, so public-entrypoint behaviour (TLS, HTTP/2) is not covered (unit 98).')
$lines.Add('')
foreach ($r in $results) { $lines.Add(("{0} {1,-5} {2}  [{3}]" -f $r.Result, $r.Gate, $r.Check, $r.Evidence)) }
$lines.Add('')
$lines.Add($(if ($failed) { "FAIL  $fails check(s) failed or the run stopped early" } else { "PASS  all $($results.Count) checks passed" }))
New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null
$evidence = Join-Path $EvidenceDir "d8-live-$stamp.txt"
[System.IO.File]::WriteAllText($evidence, (($lines -join "`n") + "`n"), [System.Text.UTF8Encoding]::new($false))
Write-Host ($lines -join "`n")
Write-Host "wrote $evidence"
if ($failed) { exit 1 }
