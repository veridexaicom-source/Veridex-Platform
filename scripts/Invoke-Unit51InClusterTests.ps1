<#
.SYNOPSIS
    Unit 51 (auth-service) in-cluster exit-gate tests, run against the
    production service with the unit-51 test fixtures.

.DESCRIPTION
    Operator-run with the break-glass kubeconfig. Reads the superadmin and the
    fixture credentials from Bitwarden (never prints them), reaches
    auth-service through a proved port-forward, and checks the behaviour the
    unit-51 exit gate names. Each check prints PASS or FAIL with the evidence
    (status codes, header values, timings), never a secret.

      T1  ForwardAuth refuses a missing, malformed, signature-tampered or
          alg=none token, and admits a valid one with its own identity.
      T2  Client-supplied identity headers cannot be spoofed through it.
      T3  A revoked refresh token cannot be refreshed.
      T4  After the admin token cutoff, an existing access token is refused.
      T5  A revoked permission stops applying at the next check (ForwardAuth
          X-Roles and /v1/rbac/check), with no cache wait (#324).
      T6  Cross-tenant: tenant A's admin is refused on tenant B and on the
          platform admin API; a tenant-B user cannot read a tenant-A user's
          permissions through /v1/rbac/check.
      T7  Negative connectivity: a pod in veridex-auth without an allowed
          label cannot reach auth-service:8080.
      T8  (-WaitForExpiry) An access token is refused once it expires.
      T16 (-AllowOwnerSqlWrite) Deny-wins, live. No API can create a deny, so one
          owner-run SQL statement flips `granted` to false on the T5 probe permission
          (tenant A, resource unit51probe-*): /v1/rbac/check must answer not allowed
          with the reason 'explicit deny for <resource>:read'; flipping it back must
          restore the allow. The statement is pinned to one row by id, tenant slug
          (unit51-test-a-<hex>) and probe name, and fails unless it changes exactly one.
          Plan: docs/Engineering Documents/unit-51-items-9-10-test-plan.md (Q2, EG7).

    Writes, all inside the O20 fixture tenants or as a short-lived probe pod:
    a test permission and role in tenant A (role deleted at the end); a role
    assignment on member1 (removed by T5); a token cutoff on member2 (T4);
    one probe pod (deleted at the end). With -AllowOwnerSqlWrite, T16 also runs
    two psql UPDATEs as the postgres superuser on the auth primary (raw SQL, so
    they bypass the audit log: record them in the break-glass log); the flag is
    restored in the same run, and if that fails the script says so, prints the
    statement to run by hand, and exits non-zero. Logs in about 12 times in
    total; do not loop re-runs (shared per-account login budget).

.EXAMPLE
    .\scripts\Invoke-Unit51InClusterTests.ps1
#>
[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param(
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [ValidateRange(1024, 65535)][int]$LocalPort = 18080,
    [switch]$WaitForExpiry,
    [switch]$AllowOwnerSqlWrite,
    [string]$ProbeImage = 'curlimages/curl@sha256:8addc281f0ea517409209f76832b6ddc2cabc3264feb1ebbec2a2521ffad24e4',
    [string]$Bw = 'bw'
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

if (-not (Get-Command 'kubectl' -ErrorAction SilentlyContinue)) { throw "'kubectl' is required on PATH." }
$context = Connect-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster (context '$context'), namespace veridex-auth. Unit-51 in-cluster tests against the O20 fixtures."
if (-not $PSCmdlet.ShouldProcess('auth-service in production, unit-51 fixture tenants', 'Run the unit-51 in-cluster tests (writes test data inside the fixture tenants)')) { return }

$results = [System.Collections.Generic.List[object]]::new()
function Check([string]$Id, [string]$Name, [bool]$Ok, [string]$Evidence) {
    $results.Add([pscustomobject]@{ Id = $Id; Result = $(if ($Ok) { 'PASS' } else { 'FAIL' }); Check = $Name; Evidence = $Evidence })
    Write-Host ("{0,-4} {1,-4} {2}  [{3}]" -f $(if ($Ok) { 'PASS' } else { 'FAIL' }), $Id, $Name, $Evidence)
}
function Call([string]$Method, [string]$Path, $Body, [string]$Token, [string]$Tenant, [hashtable]$Extra) {
    $h = @{}; if ($Token) { $h.Authorization = "Bearer $Token" }; if ($Tenant) { $h['X-Tenant-ID'] = $Tenant }
    if ($Extra) { foreach ($k in $Extra.Keys) { $h[$k] = $Extra[$k] } }
    $a = @{ Uri = "http://127.0.0.1:$LocalPort$Path"; Method = $Method; Headers = $h; SkipHttpErrorCheck = $true; TimeoutSec = 30 }
    if ($null -ne $Body) { $a.Body = ($Body | ConvertTo-Json -Depth 5 -Compress); $a.ContentType = 'application/json' }
    $r = Invoke-WebRequest @a
    $text = if ($r.Content -is [byte[]]) { [System.Text.Encoding]::UTF8.GetString($r.Content) } else { [string]$r.Content }
    $json = $null; if ($text) { try { $json = $text | ConvertFrom-Json } catch { } }
    return [pscustomobject]@{ Status = [int]$r.StatusCode; Json = $json; Headers = $r.Headers }
}
function Set-ProbeGranted([string]$PermissionId, [string]$TenantId, [ValidateSet('t', 'f')][string]$Granted) {
    # The one owner write of T16. Every value is validated, passed as a psql variable
    # (never pasted into SQL text), and the statement must change exactly one row.
    $guid = '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\z'
    if ($PermissionId -notmatch $guid -or $TenantId -notmatch $guid) { throw 'T16: refusing to run SQL with a malformed id.' }
    $sql = @"
\set pid '$PermissionId'
\set tid '$TenantId'
\set g '$Granted'
WITH u AS (
  UPDATE permissions SET granted = (:'g')::boolean
  WHERE id = :'pid' AND tenant_id = :'tid' AND resource_type LIKE 'unit51probe-%'
    AND tenant_id IN (SELECT id FROM tenants WHERE slug ~ '^unit51-test-a-[0-9a-f]{8}$')
  RETURNING 1)
SELECT count(*) FROM u;
"@
    $changed = (Invoke-VxAuthSql -Sql $sql).Trim()
    if ($changed -ne '1') { throw "T16: the statement changed $changed rows; expected exactly 1 (probe permission $PermissionId)." }
}
function Header($Response, [string]$Name) { $v = $Response.Headers[$Name]; if ($v) { return [string]($v | Select-Object -First 1) } return '' }
function Login([string]$Email, [string]$Password) {
    $r = Call POST '/v1/token/create' @{ email = $Email; password = $Password }
    if ($r.Status -ne 200 -or -not (Get-VxField $r.Json 'access_token')) { throw "Login for $Email failed: $(Get-VxProblem $r)" }
    return $r.Json
}

$previousSession = $env:BW_SESSION
$unlocked = $false
$probePod = $null
$testRoleId = $null
$permId = $null
$denyFlipped = $false
$adminA = $null
$tenantA = $null
try {
    # Credentials.
    $unlocked = Open-VxBitwarden -Bw $Bw
    $sa = Get-VxBwLoginItem -Name 'Veridex Auth - Platform Superadmin' -Bw $Bw
    if (-not $sa -or -not (Get-VxField $sa.login 'totp')) { throw 'Bitwarden holds no superadmin item with TOTP.' }
    $fixtureItems = @((Invoke-VxNative $Bw @('list', 'items', '--search', 'unit51-test') 'Could not list fixture items.') | ConvertFrom-Json |
        Where-Object { $_.name -match '^unit51-test [ab] (admin|member1|member2) \(([0-9a-f]{8})\)\z' })
    $fx = @($fixtureItems | ForEach-Object { if ($_.name -match '\(([0-9a-f]{8})\)') { $Matches[1] } } | Sort-Object -Unique)
    if ($fixtureItems.Count -ne 6 -or $fx.Count -ne 1) { throw "Expected the 6 Bitwarden items of one fixture set; found $($fixtureItems.Count) item(s) for set(s) '$($fx -join ',')'. Run New-Unit51TestFixtures.ps1 first." }
    $fx = $fx[0]
    function Cred([string]$Letter, [string]$Role) { $fixtureItems | Where-Object name -eq "unit51-test $Letter $Role ($fx)" | Select-Object -First 1 }

    Start-VxAuthPortForward -LocalPort $LocalPort
    $saToken = Connect-VxAuth -Port $LocalPort -Email $sa.login.username -Password $sa.login.password -TotpSecret (Get-VxTotpSecretFromUri $sa.login.totp)

    $adminA = Login (Cred a admin).login.username (Cred a admin).login.password
    $m1 = Login (Cred a member1).login.username (Cred a member1).login.password
    $m2 = Login (Cred a member2).login.username (Cred a member2).login.password
    $mB = Login (Cred b member1).login.username (Cred b member1).login.password
    $tenantA = (Get-VxJwtClaims $adminA.access_token).tenant_id
    $tenantB = (Get-VxJwtClaims $mB.access_token).tenant_id
    $m1Id = (Get-VxJwtClaims $m1.access_token).sub

    # T1: token validation at ForwardAuth.
    $ok = Call GET '/v1/auth/forward' $null $m1.access_token
    $parts = $m1.access_token.Split('.')
    $sig = $parts[2].ToCharArray(); $sig[5] = $(if ($sig[5] -eq 'A') { 'B' } else { 'A' }); $tampered = "$($parts[0]).$($parts[1]).$(-join $sig)"
    $noneHeader = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes('{"alg":"none","typ":"JWT"}')).TrimEnd('=').Replace('+', '-').Replace('/', '_')
    $algNone = "$noneHeader.$($parts[1])."
    $codes = @(
        (Call GET '/v1/auth/forward').Status,
        (Call GET '/v1/auth/forward' $null 'not-a-token').Status,
        (Call GET '/v1/auth/forward' $null $tampered).Status,
        (Call GET '/v1/auth/forward' $null $algNone).Status)
    Check 'T1a' 'missing, malformed, tampered-signature and alg=none tokens are refused' (-not ($codes | Where-Object { $_ -ne 401 })) "statuses $($codes -join ',')"
    Check 'T1b' 'a valid token is admitted with its own user and tenant' ($ok.Status -eq 200 -and (Header $ok 'X-User-ID') -eq $m1Id -and (Header $ok 'X-Tenant-ID') -eq $tenantA) "status $($ok.Status)"

    # T2: identity headers sent by the client are not passed through.
    $spoof = Call GET '/v1/auth/forward' $null $m1.access_token $null @{ 'X-User-ID' = '00000000-0000-0000-0000-00000000dead'; 'X-Roles' = 'admin:*'; 'X-Tenant-ID' = $tenantB }
    Check 'T2' 'spoofed X-User-ID / X-Tenant-ID / X-Roles are replaced by the token''s own' (
        $spoof.Status -eq 200 -and (Header $spoof 'X-User-ID') -eq $m1Id -and (Header $spoof 'X-Tenant-ID') -eq $tenantA -and (Header $spoof 'X-Roles') -notmatch 'admin:\*') "X-User-ID $(Header $spoof 'X-User-ID'); X-Tenant-ID $(Header $spoof 'X-Tenant-ID')"

    # T3: a revoked refresh token is dead.
    $rv = Call POST '/v1/token/revoke' @{ refresh_token = $m2.refresh_token }
    $rf = Call POST '/v1/token/refresh' @{ refresh_token = $m2.refresh_token }
    Check 'T3' 'a revoked refresh token cannot be refreshed' ($rv.Status -in 200, 204 -and $rf.Status -eq 401) "revoke $($rv.Status), refresh $($rf.Status)"

    # T4: the admin cutoff ends an existing, unexpired access token at ForwardAuth.
    # T3's revoke wrote a user cutoff in whole seconds; a token minted in the same second counts as revoked.
    Start-Sleep -Seconds 1
    $m2b = Login (Cred a member2).login.username (Cred a member2).login.password
    $before = (Call GET '/v1/auth/forward' $null $m2b.access_token).Status
    Start-Sleep -Seconds 1 # the cutoff compares whole seconds against the token's iat
    $cut = Call POST "/v1/admin/users/$((Get-VxJwtClaims $m2b.access_token).sub)/tokens/revoke" $null $saToken
    $after = (Call GET '/v1/auth/forward' $null $m2b.access_token).Status
    Check 'T4' 'after the admin token cutoff, an existing access token is refused' ($before -eq 200 -and $cut.Status -in 200, 204 -and $after -eq 401) "before $before, cutoff $($cut.Status), after $after"

    # T5: a revoked permission stops applying at the next check.
    $res = "unit51probe-$([guid]::NewGuid().ToString('N').Substring(0, 6))"
    $perm = Call POST '/v1/tenant/permissions' @{ resource_type = $res; action = 'read'; name = "$res read (unit-51 test)" } $adminA.access_token $tenantA
    $permId = Get-VxField $perm.Json 'id'
    $role = Call POST '/v1/tenant/roles' @{ name = "$res-role"; description = 'unit-51 test role, deleted at the end'; permissions = @($permId) } $adminA.access_token $tenantA
    $testRoleId = Get-VxField $role.Json 'id'
    if (-not $permId -or -not $testRoleId) { throw "Could not create the T5 permission/role: $(Get-VxProblem $perm) / $(Get-VxProblem $role)" }
    $grant = Call POST "/v1/admin/users/$m1Id/roles" @{ role_id = $testRoleId } $saToken
    $has1 = Header (Call GET '/v1/auth/forward' $null $m1.access_token) 'X-Roles'
    $chk1 = Call POST '/v1/rbac/check' @{ user_id = $m1Id; resource_type = $res; action = 'read' } $m1.access_token $tenantA
    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    $remove = Call DELETE "/v1/admin/users/$m1Id/roles/$testRoleId" $null $saToken
    $has2 = Header (Call GET '/v1/auth/forward' $null $m1.access_token) 'X-Roles'
    $chk2 = Call POST '/v1/rbac/check' @{ user_id = $m1Id; resource_type = $res; action = 'read' } $m1.access_token $tenantA
    $sw.Stop()
    Check 'T5a' 'a granted permission shows in ForwardAuth X-Roles and rbac/check' ($grant.Status -in 200, 201, 204 -and $has1 -split ',' -contains "${res}:read" -and (Get-VxField $chk1.Json 'allowed') -eq $true) "grant $($grant.Status), check allowed=$(Get-VxField $chk1.Json 'allowed')"
    Check 'T5b' 'after the role is removed, both deny at the very next call (no cache wait)' (
        $remove.Status -in 200, 204 -and -not ($has2 -split ',' -contains "${res}:read") -and (Get-VxField $chk2.Json 'allowed') -eq $false) "remove $($remove.Status), check allowed=$(Get-VxField $chk2.Json 'allowed'), $($sw.ElapsedMilliseconds) ms"

    # T6: cross-tenant.
    $x1 = (Call GET '/v1/tenant/users' $null $adminA.access_token $tenantB).Status
    $x2 = (Call GET '/v1/admin/users' $null $adminA.access_token).Status
    Check 'T6a' 'tenant A''s admin is refused on tenant B and on the platform admin API' ($x1 -eq 403 -and $x2 -eq 403) "tenant B $x1, /v1/admin $x2"
    # Make tenant A's member1 hold a permission, cached by a legitimate tenant-A call, then ask as tenant B.
    [void](Call POST "/v1/admin/users/$m1Id/roles" @{ role_id = $testRoleId } $saToken)
    [void](Call POST '/v1/rbac/check' @{ user_id = $m1Id; resource_type = $res; action = 'read' } $m1.access_token $tenantA)
    $leak = Call POST '/v1/rbac/check' @{ user_id = $m1Id; resource_type = $res; action = 'read' } $mB.access_token $tenantB
    $perms = Call GET "/v1/rbac/permissions?user_id=$m1Id" $null $mB.access_token $tenantB
    [void](Call DELETE "/v1/admin/users/$m1Id/roles/$testRoleId" $null $saToken)
    Check 'T6b' 'a tenant-B user cannot learn a tenant-A user''s permissions through /v1/rbac/check' (
        $leak.Status -ne 200 -or (Get-VxField $leak.Json 'allowed') -ne $true) "status $($leak.Status), allowed=$(Get-VxField $leak.Json 'allowed') (permissions endpoint: $($perms.Status))"

    # T16: deny-wins, live. Uses the T5 probe permission and role (all in tenant A).
    if ($AllowOwnerSqlWrite) {
        [void](Call POST "/v1/admin/users/$m1Id/roles" @{ role_id = $testRoleId } $saToken)
        $d0 = Call POST '/v1/rbac/check' @{ user_id = $m1Id; resource_type = $res; action = 'read' } $m1.access_token $tenantA
        $denyFlipped = $true # set before the write: the finally block restores it whatever happens next
        Set-ProbeGranted $permId $tenantA 'f'
        $d1 = Call POST '/v1/rbac/check' @{ user_id = $m1Id; resource_type = $res; action = 'read' } $m1.access_token $tenantA
        Set-ProbeGranted $permId $tenantA 't'
        $denyFlipped = $false
        $d2 = Call POST '/v1/rbac/check' @{ user_id = $m1Id; resource_type = $res; action = 'read' } $m1.access_token $tenantA
        [void](Call DELETE "/v1/admin/users/$m1Id/roles/$testRoleId" $null $saToken)
        $reason = [string](Get-VxField $d1.Json 'reason')
        Check 'T16a' 'a permission flipped to deny is an explicit deny at the very next check' (
            (Get-VxField $d0.Json 'allowed') -eq $true -and $d1.Status -eq 200 -and (Get-VxField $d1.Json 'allowed') -eq $false -and $reason -eq "explicit deny for ${res}:read") "before allowed=$(Get-VxField $d0.Json 'allowed'); after allowed=$(Get-VxField $d1.Json 'allowed'), reason '$reason'"
        Check 'T16b' 'flipping it back restores the allow' ($d2.Status -eq 200 -and (Get-VxField $d2.Json 'allowed') -eq $true) "after the restore allowed=$(Get-VxField $d2.Json 'allowed')"
    } else {
        Write-Host 'SKIP T16  deny-wins live (run with -AllowOwnerSqlWrite; it makes two owner SQL writes on the probe permission)'
    }

    # T7: negative connectivity from an unlabelled pod in veridex-auth.
    $probePod = "unit51-probe-$([guid]::NewGuid().ToString('N').Substring(0, 6))"
    $pod = @{
        apiVersion = 'v1'; kind = 'Pod'
        metadata = @{ name = $probePod; namespace = 'veridex-auth'; labels = @{ 'app.kubernetes.io/name' = 'unit51-probe' } }
        spec = @{
            restartPolicy = 'Never'; automountServiceAccountToken = $false
            securityContext = @{ runAsNonRoot = $true; runAsUser = 65534; runAsGroup = 65534; seccompProfile = @{ type = 'RuntimeDefault' } }
            containers = @(@{
                name = 'probe'; image = $ProbeImage
                command = @('curl', '-sS', '-m', '8', '-o', '/dev/null', '-w', '%{http_code}', 'http://auth-service.veridex-auth.svc:8080/healthz')
                securityContext = @{ allowPrivilegeEscalation = $false; readOnlyRootFilesystem = $true; capabilities = @{ drop = @('ALL') } }
                resources = @{ requests = @{ cpu = '10m'; memory = '16Mi' }; limits = @{ cpu = '50m'; memory = '32Mi' } }
            })
        }
    }
    [void](Invoke-VxKubectl @('apply', '-f', '-') 'Could not create the probe pod.' -StdIn ($pod | ConvertTo-Json -Depth 10) -Write)
    $phase = ''
    $deadline = (Get-Date).AddSeconds(90)
    while ((Get-Date) -lt $deadline -and $phase -notin 'Succeeded', 'Failed') {
        Start-Sleep -Seconds 3
        $phase = Invoke-VxKubectl @('-n', 'veridex-auth', 'get', 'pod', $probePod, '-o', 'jsonpath={.status.phase}') 'Could not read the probe pod.'
    }
    $log = Invoke-VxKubectl @('-n', 'veridex-auth', 'logs', $probePod) 'Could not read the probe log.'
    $exit = Invoke-VxKubectl @('-n', 'veridex-auth', 'get', 'pod', $probePod, '-o', 'jsonpath={.status.containerStatuses[0].state.terminated.exitCode}') 'Could not read the probe exit code.'
    Check 'T7' 'an unlabelled pod in veridex-auth cannot reach auth-service:8080' ($phase -eq 'Failed' -and $log -notmatch '\b200\b' -and $exit -ne '0') "pod $phase, curl exit $exit, output '$(($log -replace '\s+', ' ').Trim())'"

    # T8 (optional): expiry.
    if ($WaitForExpiry) {
        $fresh = Login (Cred a member1).login.username (Cred a member1).login.password
        $exp = [DateTimeOffset]::FromUnixTimeSeconds((Get-VxJwtClaims $fresh.access_token).exp)
        $wait = [Math]::Max(0, ($exp - [DateTimeOffset]::UtcNow).TotalSeconds) + 5
        Write-Host "T8: waiting $([int]$wait) s for the access token to expire..."
        Start-Sleep -Seconds ([int]$wait)
        $status = (Call GET '/v1/auth/forward' $null $fresh.access_token).Status
        Check 'T8' 'an expired access token is refused' ($status -eq 401) "status $status at $([int]$wait) s"
    } else {
        Write-Host 'SKIP T8   expiry (run with -WaitForExpiry; it waits for one access-token lifetime)'
    }
}
finally {
    if ($denyFlipped -and $permId -and $tenantA) {
        try { Set-ProbeGranted $permId $tenantA 't'; $denyFlipped = $false; Write-Host "T16 cleanup: probe permission $permId restored to granted = true." }
        catch {
            Write-Warning "T16 cleanup FAILED: the probe permission may still be a deny. Restore it as the auth owner: UPDATE permissions SET granted = true WHERE id = '$permId';"
            Check 'T16c' 'the probe permission was restored to granted = true' $false "restore failed: $($_.Exception.Message)"
        }
    }
    if ($testRoleId -and $adminA -and $tenantA) {
        try { [void](Call DELETE "/v1/tenant/roles/$testRoleId" $null $adminA.access_token $tenantA) } catch { Write-Warning "Could not delete the T5 test role $testRoleId; the unit-51 cleanup removes it." }
    }
    if ($probePod) {
        try { [void](Invoke-VxKubectl @('-n', 'veridex-auth', 'delete', 'pod', $probePod, '--wait=false', '--ignore-not-found') 'Could not delete the probe pod.' -Write) }
        catch { Write-Warning "Could not delete probe pod $probePod; delete it by hand." }
    }
    Stop-VxAuthPortForward
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable sa, fixtureItems, saToken, adminA, m1, m2, m2b, mB, fresh -ErrorAction SilentlyContinue
}

$failed = @($results | Where-Object Result -eq 'FAIL')
Write-Host ''
Write-Host "Unit-51 in-cluster tests: $($results.Count - $failed.Count) passed, $($failed.Count) failed (fixture set $fx, $([DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ')))."
if ($failed.Count) { exit 1 }
