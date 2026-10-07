<#
.SYNOPSIS
    Creates (or reconciles) the disposable unit-52 test fixtures in production
    auth: one test tenant with two ordinary members, every credential held in
    Bitwarden.

.DESCRIPTION
    Gate-ledger O35 (Q3) allows, for unit 52's live ForwardAuth tests only,
    one synthetic tenant and two ordinary users with no admin role, created
    and removed by script, with credentials in Bitwarden and never printed.
    Everything created here is labelled 'unit52-test' plus a fixture id, uses
    example.com emails, and is removed by Remove-Unit52TestFixtures.ps1.

    Derived from New-Unit51TestFixtures.ps1 (same rules, fewer accounts).
    Operator-run with the break-glass kubeconfig, but it writes only through
    auth-service's audited admin API, logged in as the platform superadmin
    (password + TOTP from Bitwarden). No SQL.

      1. Pin the production cluster; unlock Bitwarden; read the superadmin item.
      2. Port-forward to auth-service (listener owned by kubectl, JWKS proved)
         and log in as the superadmin with MFA.
      3. Tenant 'unit52-test-<id>' (type test): reused if present, created if
         not. The fixture id is chosen on the first run and found again by the
         slug prefix afterwards.
      4. Users member1 and member2: the Bitwarden Login item is created BEFORE
         the account, so no password is ever unrecorded. Every account's
         stored password must log in, and its token must show the fixture
         tenant, exactly the role 'user' and no admin:* scope.

    Login budget: each run logs in 3 times (the superadmin once, each fixture
    once). Do not loop re-runs (shared per-account login budget).

.EXAMPLE
    .\scripts\New-Unit52TestFixtures.ps1
#>
[CmdletBinding(SupportsShouldProcess, ConfirmImpact = 'High')]
param(
    [string]$Kubeconfig = (Join-Path $HOME '.kube/veridex-netcup-breakglass.yaml'),
    [ValidateRange(1024, 65535)][int]$LocalPort = 18081,
    [string]$Bw = 'bw'
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'VeridexAuthOps.psm1') -Force

$superadminItem = 'Veridex Auth - Platform Superadmin'
$folderName = 'Veridex Auth - unit52-test'
$roles = @('member1', 'member2')

if (-not (Get-Command 'kubectl' -ErrorAction SilentlyContinue)) { throw "'kubectl' is required on PATH." }
$context = Connect-VxProductionCluster $Kubeconfig
Write-Host "Target: netcup production cluster (context '$context'), namespace veridex-auth. Creates or reuses the unit-52 test fixtures (ledger O35 Q3)."
if (-not $PSCmdlet.ShouldProcess('unit-52 test fixtures in production auth', 'Create or reconcile')) { return }

function Test-Ok($Response, [int[]]$Codes) { $Response -and $Response.Status -in $Codes }

$previousSession = $env:BW_SESSION
$unlocked = $false
try {
    # 1. Superadmin credentials.
    $unlocked = Open-VxBitwarden -Bw $Bw
    $admin = Get-VxBwLoginItem -Name $superadminItem -Bw $Bw
    if (-not $admin -or -not (Get-VxField $admin.login 'totp')) {
        throw "Bitwarden holds no '$superadminItem' item with a TOTP secret; run New-AuthSuperadmin.ps1 first."
    }
    $folderId = Get-VxBwFolderId -Name $folderName -Bw $Bw

    # 2. Admin session.
    Start-VxAuthPortForward -LocalPort $LocalPort
    $token = Connect-VxAuth -Port $LocalPort -Email $admin.login.username -Password $admin.login.password -TotpSecret (Get-VxTotpSecretFromUri $admin.login.totp)
    function Api([string]$Method, [string]$Path, $Body) {
        if ($null -eq $Body) { return Invoke-VxApi -Port $LocalPort -Method $Method -Path $Path -AccessToken $token }
        return Invoke-VxApi -Port $LocalPort -Method $Method -Path $Path -AccessToken $token -Body $Body
    }

    # 3. Tenant. The fixture id is taken from the tenant if it already exists.
    $tenantList = Api GET '/v1/admin/tenants'
    if (-not (Test-Ok $tenantList 200)) { throw "Could not list tenants: $(Get-VxProblem $tenantList)" }
    $existing = @($tenantList.Json | ForEach-Object { $_ } | Where-Object { (Get-VxField $_ 'slug') -match '^unit52-test-[0-9a-f]{8}\z' })
    if ($existing.Count -gt 1) { throw "More than one unit-52 fixture tenant exists; remove the extra with Remove-Unit52TestFixtures.ps1 first." }
    $fixtureId = if ($existing.Count -eq 1) { ($existing[0].slug -split '-')[-1] } else { [guid]::NewGuid().ToString('N').Substring(0, 8) }
    $slug = "unit52-test-$fixtureId"
    if ($existing.Count -eq 1) {
        $t = $existing[0]
        if ((Get-VxField $t 'deleted_at') -or (Get-VxField $t 'status') -ne 'active' -or (Get-VxField $t 'type') -ne 'test') {
            throw "Tenant '$slug' exists but is not an active test tenant (status $($t.status), type $($t.type)); resolve it with the cleanup."
        }
        $tenant = $t
        Write-Host "Tenant $slug`: reused ($($t.id))."
    } else {
        $created = Api POST '/v1/admin/tenants' @{ name = "unit52-test ($fixtureId) - disposable, ledger O35"; slug = $slug; type = 'test' }
        if (-not (Test-Ok $created 200, 201) -or -not (Get-VxField $created.Json 'id')) { throw "Could not create tenant '$slug': $(Get-VxProblem $created)" }
        $tenant = $created.Json
        Write-Host "Tenant $slug`: created ($($tenant.id))."
    }

    # 4. Users.
    $listed = Api GET "/v1/admin/users?tenant_id=$($tenant.id)&limit=100"
    if (-not (Test-Ok $listed 200)) { throw "Could not list users of ${slug}: $(Get-VxProblem $listed)" }
    $tenantUsers = @(Get-VxField $listed.Json 'data') | ForEach-Object { $_ } | Where-Object { $_ }
    $strangers = @($tenantUsers | Where-Object { (Get-VxField $_ 'email') -notmatch "^unit52-(member1|member2)-$fixtureId@example[.]com\z" })
    if ($strangers.Count -gt 0) { throw "$slug holds $($strangers.Count) account(s) that are not unit-52 fixtures; inspect it before re-running." }

    $summary = foreach ($role in $roles) {
        $email = "unit52-$role-$fixtureId@example.com"
        $itemName = "unit52-test $role ($fixtureId)"
        $user = @($tenantUsers | Where-Object { (Get-VxField $_ 'email') -eq $email })
        $item = Get-VxBwLoginItem -Name $itemName -Bw $Bw
        if ($user.Count -eq 1 -and -not $item) {
            throw "$email exists but Bitwarden holds no '$itemName' item, and the API cannot reset its password. Remove it with Remove-Unit52TestFixtures.ps1, then re-run."
        }
        if ($item -and $item.login.username -cne $email) { throw "Bitwarden item '$itemName' is for '$($item.login.username)', not '$email'." }
        if (-not $item) {
            $notes = "Disposable unit-52 test account (gate ledger O35 Q3): tenant $slug ($($tenant.id)), $role, no admin role. " +
                "Created $([DateTime]::UtcNow.ToString('yyyy-MM-dd')) by scripts/New-Unit52TestFixtures.ps1; removed by Remove-Unit52TestFixtures.ps1."
            $item = New-VxBwLoginItem -Name $itemName -FolderId $folderId -Username $email -Password (New-VxPassword) -Notes $notes -Bw $Bw
        }
        if ($user.Count -eq 0) {
            $created = Api POST '/v1/admin/users' @{ tenant_id = $tenant.id; email = $email; password = $item.login.password; display_name = "unit52-test $role" }
            if (-not (Test-Ok $created 200, 201) -or -not (Get-VxField $created.Json 'id')) { throw "Could not create $email`: $(Get-VxProblem $created)" }
            $userId = $created.Json.id
            $action = 'created'
        } else {
            if ((Get-VxField $user[0] 'status') -ne 'active' -or (Get-VxField $user[0] 'deleted_at')) { throw "$email exists but is not active; resolve it with the cleanup." }
            $userId = $user[0].id
            $action = 'reused'
        }
        $login = Invoke-VxApi -Port $LocalPort -Method POST -Path '/v1/token/create' -Body @{ email = $email; password = $item.login.password }
        if (-not (Test-Ok $login 200) -or -not (Get-VxField $login.Json 'access_token')) {
            throw "$email does not log in with its Bitwarden password: $(Get-VxProblem $login). Remove it with Remove-Unit52TestFixtures.ps1, then re-run."
        }
        $claims = Get-VxJwtClaims $login.Json.access_token
        $gotRoles = (@(Get-VxField $claims 'roles') | ForEach-Object { $_ } | Sort-Object) -join ','
        $adminScopes = @(@(Get-VxField $claims 'scopes') | ForEach-Object { $_ } | Where-Object { $_ -like 'admin:*' })
        if ((Get-VxField $claims 'tenant_id') -ne $tenant.id -or $gotRoles -ne 'user' -or $adminScopes.Count -gt 0) {
            throw "$email has tenant '$(Get-VxField $claims 'tenant_id')', roles '$gotRoles' and admin scopes '$($adminScopes -join ',')'; expected tenant $($tenant.id), roles 'user', none."
        }
        [pscustomobject]@{ Tenant = $slug; Role = $role; Email = $email; User = $userId; Account = $action }
    }
    $summary | Format-Table -AutoSize | Out-String | Write-Host
    Write-Host "Verified: both fixture accounts log in with their Bitwarden passwords. Items are in folder '$folderName'."
}
finally {
    Stop-VxAuthPortForward
    if ($unlocked) { Close-VxBitwarden -Bw $Bw -PreviousSession $previousSession }
    Remove-Variable token, admin, item, login -ErrorAction SilentlyContinue
}
