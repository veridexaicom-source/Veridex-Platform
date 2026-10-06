<#
.SYNOPSIS
    T1a tenant lifecycle, live drill (plan docs/Engineering Documents/
    t1a-tenant-lifecycle-plan.md, EG7-EG10 and EG12).

.DESCRIPTION
    Operator-run with the break-glass kubeconfig, like Invoke-Unit51LiveChecks.ps1.
    Reads the superadmin from Bitwarden (never prints it), reaches auth-service through
    a proved port-forward, and writes an evidence file to docs/evidence/t1a/.

    -Step Drill (default):
      L1  a new TEST tenant 't1a-drill-<UTC time>' is created (201)
      L2  its provisioning ran: a lifecycle worker asked auth-service for the active
          tenant list within 60 s of the create (auth-service access log; EG9)
      L3  a superadmin USER token, and no credential at all, are refused on the
          lifecycle routes export, transitions and purge (401), and the tenant's state
          is unchanged (EG8)
      L4  offboarding the System tenant is refused (400 system-tenant) (EG8)
      L5  offboarding the test tenant starts tenant-offboard-<id> (202) (EG7, EG10)
      L6  a second offboarding of it is refused (409 offboarding-exists)
      L7  within 60 s the workflow exported and suspended it: its state history ends
          in 'suspended', set by the superadmin (EG10, up to the 30-day timer)

    -Step ClientOff -TenantId <id>   (after the PR that empties TEMPORAL_HOST, EG12):
      R1  offboarding answers 503 temporal-unavailable, and the tenant's state is
          unchanged

    -Step Status -TenantId <id>   (read only): prints the tenant's state history.

    Writes: one test tenant and its offboarding (Drill). The tenant stays suspended; its
    users are anonymized after the 30-day grace period unless an admin re-activates it
    first (POST /v1/admin/tenants/<id>/transitions {"to_state":"active"}), in which case
    the run fails before any purge. Nothing else is written. Do not loop: the shared
    per-account login budget applies.

.EXAMPLE
    .\scripts\Invoke-T1aLifecycleDrill.ps1
    .\scripts\Invoke-T1aLifecycleDrill.ps1 -Step ClientOff -TenantId 0d9e...
#>
[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param(
    [ValidateSet('Drill', 'ClientOff', 'Status')][string]$Step = 'Drill',
    [string]$TenantId,
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [ValidateRange(1024, 65535)][int]$LocalPort = 18081,
    [string]$EvidenceDir = (Join-Path (Split-Path -Parent $PSScriptRoot) 'docs/evidence/t1a'),
    [string]$Bw = 'bw'
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force
foreach ($tool in 'kubectl', 'git') {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) { throw "'$tool' is required on PATH." }
}
$uuidPattern = '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
if ($Step -ne 'Drill' -and $TenantId -notmatch $uuidPattern) { throw "-Step $Step needs -TenantId <the drill tenant's UUID>." }
if ($Step -eq 'Drill' -and $TenantId -and $TenantId -notmatch $uuidPattern) { throw '-TenantId must be a tenant UUID.' }
if ($TenantId -and $TenantId -eq (Get-VxSystemTenantId)) { throw 'The System tenant is never a drill target.' }

$repoRoot = Split-Path -Parent $PSScriptRoot
$context = Connect-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster (context '$context'), auth-service. T1a lifecycle drill, step $Step."
$what = switch ($Step) {
    'Drill' { 'create one TEST tenant and start its offboarding (suspends it now; purges its users after 30 days unless re-activated)' }
    'ClientOff' { "check that offboarding tenant $TenantId is refused while the Temporal client is off (no write)" }
    'Status' { "read tenant $TenantId's state history (no write)" }
}
if ($Step -eq 'Drill' -and -not $PSCmdlet.ShouldProcess('auth-service in production', $what)) { return }

$results = [System.Collections.Generic.List[object]]::new()
$notes = [System.Collections.Generic.List[string]]::new()
function Add-DrillResult([string]$Id, [string]$Name, [bool]$Ok, [string]$Evidence) {
    $results.Add([pscustomobject]@{ Id = $Id; Result = $(if ($Ok) { 'PASS' } else { 'FAIL' }); Check = $Name; Evidence = $Evidence })
    Write-Host ("{0,-4} {1,-3} {2}  [{3}]" -f $(if ($Ok) { 'PASS' } else { 'FAIL' }), $Id, $Name, $Evidence)
}
function Invoke-DrillApi([string]$Method, [string]$Path, $Body, [string]$Token) {
    return Invoke-VxApi -Port $LocalPort -Method $Method -Path $Path -Body $Body -AccessToken $Token
}
function Get-DrillProblem($r) { return (Get-VxField $r.Json 'title') }
function Get-DrillHistory([string]$Id, [string]$Token) {
    $r = Invoke-DrillApi GET "/v1/admin/tenants/$Id/transitions" $null $Token
    if ($r.Status -ne 200) { throw "Could not read tenant $Id's state history: $(Get-VxProblem $r)" }
    return @($r.Json)
}
function Get-DrillLastState($h) { if ($h.Count) { return (Get-VxField $h[-1] 'to_state') } else { return 'active (no transition)' } }
# Lifecycle-worker calls to active-ids in the auth-service access logs since $Since.
function ActiveIdsCallsSince([DateTime]$Since) {
    $workers = (Invoke-VxKubectl @('-n', 'veridex-workers', 'get', 'pods', '-l', 'app.kubernetes.io/name=temporal-worker-lifecycle', '-o', 'jsonpath={.items[*].status.podIP}') 'Could not list the lifecycle worker pods.').Trim() -split '\s+'
    $pods = (Invoke-VxKubectl @('-n', 'veridex-auth', 'get', 'pods', '-l', 'app.kubernetes.io/name=auth-service', '-o', 'jsonpath={.items[*].metadata.name}') 'Could not list the auth-service pods.').Trim() -split '\s+'
    $n = 0
    foreach ($p in $pods) {
        $log = Invoke-VxKubectl @('-n', 'veridex-auth', 'logs', $p, '-c', 'auth-service', "--since-time=$($Since.ToString('yyyy-MM-ddTHH:mm:ssZ'))") "Could not read $p's log."
        foreach ($line in ($log -split "`r?`n")) {
            # The access log records the client IP, usually with no port.
            if ($line -match 'GET \S+/internal/v1/tenants/active-ids HTTP/1\.1" from ([0-9a-fA-F:.]+?)(?::\d+)? - 200 ') {
                if ($workers -contains $Matches[1]) { $n++ }
            }
        }
    }
    return $n
}

$previousSession = $env:BW_SESSION
$unlocked = $false
try {
    $unlocked = Open-VxBitwarden -Bw $Bw
    $sa = Get-VxBwLoginItem -Name 'Veridex Auth - Platform Superadmin' -Bw $Bw
    if (-not $sa -or -not (Get-VxField $sa.login 'totp')) { throw 'Bitwarden holds no superadmin item with TOTP.' }
    Start-VxAuthPortForward -LocalPort $LocalPort
    $token = Connect-VxAuth -Port $LocalPort -Email $sa.login.username -Password $sa.login.password -TotpSecret (Get-VxTotpSecretFromUri $sa.login.totp)
    $actor = (Get-VxJwtClaims $token).sub

    switch ($Step) {
        'Status' {
            $h = Get-DrillHistory -Id $TenantId -Token $token
            $h | ForEach-Object { Write-Host ("{0}  {1} -> {2}  by {3}  grace ends {4}" -f (Get-VxField $_ 'created_at'), (Get-VxField $_ 'from_state'), (Get-VxField $_ 'to_state'), (Get-VxField $_ 'transitioned_by'), (Get-VxField $_ 'grace_period_ends_at')) }
            return
        }
        'ClientOff' {
            $before = Get-DrillLastState (Get-DrillHistory -Id $TenantId -Token $token)
            $r = Invoke-DrillApi POST "/v1/admin/tenants/$TenantId/offboard" @{} $token
            $after = Get-DrillLastState (Get-DrillHistory -Id $TenantId -Token $token)
            Add-DrillResult 'R1' 'with the Temporal client off, offboarding answers 503 and changes nothing' ($r.Status -eq 503 -and $before -eq $after) "HTTP $($r.Status) $(Get-DrillProblem $r); state $before -> $after"
        }
        'Drill' {
            # L1, L2: create a test tenant; its provisioning starts at once.
            # With -TenantId, resume with that (existing, active) drill tenant.
            if ($TenantId) {
                $hist = Get-DrillHistory -Id $TenantId -Token $token
                if ((Get-DrillLastState $hist) -ne 'active (no transition)') { throw "Tenant $TenantId is not a fresh active tenant; create a new one instead." }
                $notes.Add("resumed with existing drill tenant $TenantId (L1, L2 recorded by the earlier run)")
            } else {
            $stamp = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmss').ToLowerInvariant()
            $created = [DateTime]::UtcNow.AddSeconds(-2)
            $r = Invoke-DrillApi POST '/v1/admin/tenants' @{ name = "T1a drill $stamp"; slug = "t1a-drill-$stamp"; type = 'test' } $token
            $TenantId = Get-VxField $r.Json 'id'
            Add-DrillResult 'L1' 'a TEST tenant is created' ($r.Status -eq 201 -and $TenantId -match $uuidPattern -and (Get-VxField $r.Json 'type') -eq 'test') "HTTP $($r.Status), id $TenantId, slug t1a-drill-$stamp"
            if ($r.Status -ne 201) { throw 'Tenant creation failed; stopping before any lifecycle step.' }
            $notes.Add("drill tenant: $TenantId (slug t1a-drill-$stamp)")
            $calls = 0
            for ($i = 0; $i -lt 12 -and $calls -lt 1; $i++) { Start-Sleep -Seconds 5; $calls = ActiveIdsCallsSince $created }
            Add-DrillResult 'L2' 'its provisioning ran: a lifecycle worker checked the active tenants within 60 s' ($calls -ge 1) "$calls active-ids call(s) from lifecycle worker pods since the create"
            }

            # L3: a user token, even a superadmin's, and no credential are refused on the
            # lifecycle routes; nothing changes.
            $refused = @()
            foreach ($route in 'export', 'transitions', 'purge') {
                $body = if ($route -eq 'transitions') { @{ to_state = 'suspended'; reason = 'drill'; actor_user_id = $actor } } else { @{} }
                $u = Invoke-DrillApi POST "/internal/v1/tenants/$TenantId/$route" $body $token
                $n = Invoke-DrillApi POST "/internal/v1/tenants/$TenantId/$route" $body $null
                $refused += "$route user $($u.Status) $(Get-DrillProblem $u), none $($n.Status) $(Get-DrillProblem $n)"
                $ok = $u.Status -eq 401 -and $n.Status -eq 401
                if (-not $ok) { break }
            }
            $state = Get-DrillLastState (Get-DrillHistory -Id $TenantId -Token $token)
            Add-DrillResult 'L3' 'a superadmin user token and no credential are refused on export, transitions and purge; state unchanged' ($ok -and $state -eq 'active (no transition)') "$($refused -join '; '); state $state"

            # L4: the System tenant is never offboarded.
            $r = Invoke-DrillApi POST "/v1/admin/tenants/$(Get-VxSystemTenantId)/offboard" @{} $token
            Add-DrillResult 'L4' 'offboarding the System tenant is refused' ($r.Status -eq 400 -and (Get-DrillProblem $r) -eq 'system-tenant') "HTTP $($r.Status) $(Get-DrillProblem $r)"

            # L5, L6: offboarding starts once.
            $r = Invoke-DrillApi POST "/v1/admin/tenants/$TenantId/offboard" @{ reason = 'T1a live drill' } $token
            $wf = Get-VxField $r.Json 'workflow_id'
            Add-DrillResult 'L5' 'offboarding the test tenant starts its workflow' ($r.Status -eq 202 -and $wf -eq "tenant-offboard-$TenantId") "HTTP $($r.Status), workflow $wf, run $(Get-VxField $r.Json 'run_id')"
            $r2 = Invoke-DrillApi POST "/v1/admin/tenants/$TenantId/offboard" @{} $token
            Add-DrillResult 'L6' 'a second offboarding of it is refused' ($r2.Status -eq 409 -and (Get-DrillProblem $r2) -eq 'offboarding-exists') "HTTP $($r2.Status) $(Get-DrillProblem $r2)"

            # L7: the worker exported and suspended it (through the worker's own identity).
            $h = @()
            for ($i = 0; $i -lt 12; $i++) { Start-Sleep -Seconds 5; $h = Get-DrillHistory -Id $TenantId -Token $token; if ((Get-DrillLastState $h) -eq 'suspended') { break } }
            $last = if ($h.Count) { $h[-1] } else { $null }
            $ok7 = $last -and (Get-VxField $last 'to_state') -eq 'suspended' -and (Get-VxField $last 'transitioned_by') -eq $actor -and (Get-VxField $last 'reason') -eq 'tenant offboarding'
            Add-DrillResult 'L7' 'within 60 s the workflow suspended it, as the requesting admin, with the fixed reason' ([bool]$ok7) "state $(Get-DrillLastState $h); by $(if ($last) { Get-VxField $last 'transitioned_by' }); reason '$(if ($last) { Get-VxField $last 'reason' })'; grace ends $(if ($last) { Get-VxField $last 'grace_period_ends_at' })"
        }
    }

    # Evidence.
    $images = (Invoke-VxKubectl @('-n', 'veridex-auth', 'get', 'deploy', 'auth-service', '-o', 'jsonpath={.spec.template.spec.containers[0].image}') 'Could not read the auth-service image.').Trim()
    $wimage = (Invoke-VxKubectl @('-n', 'veridex-workers', 'get', 'deploy', 'temporal-worker-lifecycle', '-o', 'jsonpath={.spec.template.spec.containers[0].image}') 'Could not read the worker image.').Trim()
    $uid = Invoke-VxKubectl @('get', 'namespace', 'kube-system', '-o', 'jsonpath={.metadata.uid}') 'Could not read the cluster identity.'
    $stampOut = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')
    $failed = @($results | Where-Object Result -eq 'FAIL')
    $lines = @(
        'plan: T1a tenant lifecycle', "step: $Step", "captured_utc: $stampOut",
        "repo_commit: $((& git -C $repoRoot rev-parse HEAD).Trim())", "target_identity: kube-system namespace UID $uid",
        "auth_service_image: $images", "lifecycle_worker_image: $wimage",
        'captured_by: owner (break-glass), script scripts/Invoke-T1aLifecycleDrill.ps1', 'proof_class: live_runtime',
        "result: $(if ($failed.Count) { 'FAIL' } else { 'PASS' })",
        'limitations: provisioning is observed through its active-ids call (the worker metrics are not scraped yet, D10); the 30-day timer and the purge are proven in CI (simulated time and dev server), not live; the shared internal API key is not tried live (it is not readable without break-glass Secret access), only in the router tests.',
        ''
    )
    $lines += $results | ForEach-Object { "{0}  {1}  {2}  [{3}]" -f $_.Result, $_.Id, $_.Check, $_.Evidence }
    $lines += ''
    $lines += $notes
    New-Item -ItemType Directory -Force -Path $EvidenceDir | Out-Null
    $out = Join-Path $EvidenceDir "drill-$($Step.ToLowerInvariant())-$stampOut.txt"
    Set-Content -Path $out -Value $lines -Encoding utf8
    Write-Host "wrote $out"
}
catch {
    # A credential must never reach the console through an error message
    # (2026-10-06: a parameter-binding error printed the access token).
    $m = $_.Exception.Message
    foreach ($secret in @($token, $sa.login.password)) { if ($secret) { $m = $m.Replace([string]$secret, '<redacted>') } }
    throw $m
}
finally {
    Stop-VxAuthPortForward
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable sa, token -ErrorAction SilentlyContinue
}

$failed = @($results | Where-Object Result -eq 'FAIL')
Write-Host ''
Write-Host "T1a drill ($Step): $($results.Count - $failed.Count) passed, $($failed.Count) failed."
if ($TenantId) { Write-Host "Drill tenant: $TenantId" }
if ($failed.Count) { exit 1 }
